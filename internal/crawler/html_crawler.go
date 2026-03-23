package crawler

import (
	"context"
	"crypto/md5"
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/gocolly/colly/v2/extensions"

	"crawler/internal/config"
	"crawler/internal/model"
	"crawler/internal/util"
)

// HTMLCrawler crawls an HTML website driven entirely by CSS selectors from config.
type HTMLCrawler struct {
	cfg config.SourceConfig
}

// NewHTMLCrawler returns an HTMLCrawler for the given source config.
func NewHTMLCrawler(cfg config.SourceConfig) *HTMLCrawler {
	return &HTMLCrawler{cfg: cfg}
}

// Name returns the source name.
func (h *HTMLCrawler) Name() string { return h.cfg.Name }

// Crawl fetches article listings and their detail pages, returning all articles.
func (h *HTMLCrawler) Crawl(ctx context.Context) ([]*model.Article, error) {
	sel := h.cfg.Selectors

	var (
		articles []*model.Article
		mu       sync.Mutex
		count    atomic.Int64
		pages    atomic.Int64
	)

	// ── List-page collector ──────────────────────────────────────────────────
	listC := colly.NewCollector(colly.Async(true))
	if err := listC.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: h.cfg.Concurrency,
		Delay:       h.cfg.DelayDuration,
		RandomDelay: h.cfg.DelayDuration / 2,
	}); err != nil {
		return nil, err
	}
	extensions.RandomUserAgent(listC)
	applyHeaders(listC, h.cfg)

	// ── Detail-page collector (cloned, same rate-limit) ──────────────────────
	detailC := listC.Clone()

	// Detail: extract full content and optional metadata.
	detailC.OnHTML("html", func(e *colly.HTMLElement) {
		a, ok := e.Request.Ctx.GetAny("article").(*model.Article)
		if !ok || a == nil {
			return
		}
		if sel.Content != "" {
			a.Content = strings.TrimSpace(e.ChildText(sel.Content))
		}
		if sel.Author != "" && a.Author == "" {
			a.Author = strings.TrimSpace(e.ChildText(sel.Author))
		}
		if sel.Tags != "" {
			e.ForEach(sel.Tags, func(_ int, el *colly.HTMLElement) {
				if tag := strings.TrimSpace(el.Text); tag != "" {
					a.Tags = append(a.Tags, tag)
				}
			})
		}
		mu.Lock()
		articles = append(articles, a)
		mu.Unlock()
	})
	detailC.OnError(func(r *colly.Response, err error) {
		log.Printf("[%s] detail error %s: %v", h.cfg.Name, r.Request.URL, err)
	})

	// List: extract article cards.
	listC.OnHTML(sel.ArticleList, func(e *colly.HTMLElement) {
		if h.cfg.MaxArticles > 0 && count.Load() >= int64(h.cfg.MaxArticles) {
			return
		}

		title := strings.TrimSpace(e.ChildText(sel.Title))
		link := e.ChildAttr(sel.Link, "href")
		if link == "" {
			// Maybe the card itself is the link
			link = e.Attr("href")
		}
		link = e.Request.AbsoluteURL(link)

		if title == "" || link == "" {
			return
		}

		count.Add(1)
		a := &model.Article{
			ID:        articleID(link),
			Title:     title,
			URL:       link,
			Source:    h.cfg.Name,
			Category:  h.cfg.Category,
			CrawledAt: time.Now(),
		}
		if sel.Summary != "" {
			a.Summary = strings.TrimSpace(e.ChildText(sel.Summary))
		}
		if sel.Date != "" {
			a.PublishedAt = util.ParseDate(strings.TrimSpace(e.ChildText(sel.Date)))
		}

		// If no content selector is configured, save immediately without detail fetch.
		if sel.Content == "" {
			mu.Lock()
			articles = append(articles, a)
			mu.Unlock()
			return
		}

		cctx := colly.NewContext()
		cctx.Put("article", a)
		if err := detailC.Request("GET", link, nil, cctx, nil); err != nil {
			log.Printf("[%s] queue detail %s: %v", h.cfg.Name, link, err)
		}
	})

	// Pagination: follow "next page" links up to MaxPages.
	if sel.NextPage != "" {
		listC.OnHTML(sel.NextPage, func(e *colly.HTMLElement) {
			if h.cfg.MaxPages > 0 && pages.Load() >= int64(h.cfg.MaxPages) {
				return
			}
			next := e.Request.AbsoluteURL(e.Attr("href"))
			if next != "" {
				pages.Add(1)
				_ = listC.Visit(next)
			}
		})
	}

	listC.OnError(func(r *colly.Response, err error) {
		log.Printf("[%s] list error %s: %v", h.cfg.Name, r.Request.URL, err)
	})

	// Start crawling.
	if err := listC.Visit(h.cfg.ListURL); err != nil {
		return nil, fmt.Errorf("[%s] visit %s: %w", h.cfg.Name, h.cfg.ListURL, err)
	}

	// Wait for both collectors or context cancellation.
	done := make(chan struct{})
	go func() {
		listC.Wait()
		detailC.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		log.Printf("[%s] context cancelled", h.cfg.Name)
	}

	log.Printf("[%s] done — crawled %d articles", h.cfg.Name, len(articles))
	return articles, nil
}

func applyHeaders(c *colly.Collector, cfg config.SourceConfig) {
	if len(cfg.Headers) == 0 && cfg.UserAgent == "" {
		return
	}
	c.OnRequest(func(r *colly.Request) {
		if cfg.UserAgent != "" {
			r.Headers.Set("User-Agent", cfg.UserAgent)
		}
		for k, v := range cfg.Headers {
			r.Headers.Set(k, v)
		}
	})
}

func articleID(link string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(link)))
}