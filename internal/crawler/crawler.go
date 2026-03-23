package crawler

import (
	"context"
	"log"
	"sync"

	"crawler/internal/config"
	"crawler/internal/model"
	"crawler/internal/storage"
)

// Crawler is the interface every source crawler must implement.
type Crawler interface {
	Name() string
	Crawl(ctx context.Context) ([]*model.Article, error)
}

// Manager orchestrates multiple crawlers concurrently.
type Manager struct {
	sources []Crawler
	store   storage.Storage
}

// NewManager builds a Manager from configuration, skipping disabled sources.
func NewManager(cfg *config.Config, store storage.Storage) *Manager {
	m := &Manager{store: store}
	for _, sc := range cfg.Sources {
		if !sc.Enabled {
			log.Printf("[manager] source %q is disabled, skipping", sc.Name)
			continue
		}
		switch sc.Type {
		case "html":
			m.sources = append(m.sources, NewHTMLCrawler(sc))
		default:
			log.Printf("[manager] unknown source type %q for %q, skipping", sc.Type, sc.Name)
		}
	}
	return m
}

// Run launches all crawlers concurrently and saves every article they produce.
func (m *Manager) Run(ctx context.Context) error {
	if len(m.sources) == 0 {
		log.Println("[manager] no enabled sources")
		return nil
	}

	resultCh := make(chan *model.Article, 200)
	var wg sync.WaitGroup

	for _, src := range m.sources {
		wg.Add(1)
		go func(c Crawler) {
			defer wg.Done()
			log.Printf("[manager] starting crawler: %s", c.Name())
			articles, err := c.Crawl(ctx)
			if err != nil {
				log.Printf("[%s] crawl error: %v", c.Name(), err)
				return
			}
			for _, a := range articles {
				select {
				case resultCh <- a:
				case <-ctx.Done():
					return
				}
			}
		}(src)
	}

	// Close the channel once all crawlers finish.
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var total int
	for article := range resultCh {
		if err := m.store.Save(article); err != nil {
			log.Printf("[manager] save error: %v", err)
			continue
		}
		total++
		log.Printf("[%s] ✓ %s", article.Source, article.Title)
	}

	log.Printf("[manager] done — %d articles saved", total)
	return nil
}