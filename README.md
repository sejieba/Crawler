# Crawler — 多源文章采集器

基于 Go + Colly 实现的多协程文章采集器，通过 YAML 配置文件驱动，支持爆料站点、科技媒体等任意 HTML 站点的文章抓取。

---

## 功能特性

- **配置驱动**：所有采集源均通过 `config.yaml` 配置，无需修改代码
- **多协程并发**：每个采集源独立协程运行，源内部也支持并发请求（可配置并发数）
- **通用 HTML 爬虫**：基于 CSS 选择器，适配任意 HTML 结构的网站
- **分页支持**：自动跟随"下一页"链接，支持配置最大页数
- **正文采集**：列表页 + 详情页两级采集，可获取文章完整正文
- **优雅退出**：捕获 `Ctrl+C` / `SIGTERM`，安全终止所有协程
- **结构化输出**：按分类保存为 JSON Lines 文件，便于后续处理
- **随机 UA**：自动轮换 User-Agent，降低被封风险
- **可扩展**：实现 `Crawler` 接口即可接入新的采集类型（如 JSON API）

---

## 目录结构

```
crawler/
├── main.go                      # 程序入口
├── config.yaml                  # 采集源配置（主要编辑此文件）
├── go.mod
├── go.sum
├── output/                      # 采集结果输出目录（自动创建）
│   ├── gossip_20260323.jsonl
│   └── tech_20260323.jsonl
└── internal/
    ├── config/
    │   └── config.go            # 配置加载与默认值填充
    ├── model/
    │   └── article.go           # Article 数据结构
    ├── crawler/
    │   ├── crawler.go           # Crawler 接口 + Manager（并发调度）
    │   └── html_crawler.go      # 通用 HTML 采集实现
    ├── storage/
    │   ├── storage.go           # Storage 接口
    │   └── json_storage.go      # JSON Lines 文件存储
    └── util/
        └── util.go              # 日期解析、URL 工具
```

---

## 快速开始

### 环境要求

- Go 1.22+

### 安装依赖

```bash
go mod tidy
```

### 运行

```bash
# 使用默认配置文件 config.yaml
go run .

# 指定配置文件
go run . -config /path/to/my-config.yaml
```

### 编译后运行

```bash
go build -o crawler .
./crawler -config config.yaml
```

---

## 配置说明

所有采集行为均通过 `config.yaml` 控制。

### 顶层配置

```yaml
output:
  dir: output      # 输出目录，不存在时自动创建
  format: json     # 目前仅支持 json（JSON Lines 格式）

sources:
  - ...            # 采集源列表
```

### 采集源字段

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | ✓ | 源名称，用于日志和文件命名 |
| `type` | string | ✓ | 采集类型，目前支持 `html` |
| `enabled` | bool | ✓ | `false` 时跳过此源 |
| `base_url` | string | ✓ | 站点根域名，用于解析相对路径 |
| `list_url` | string | ✓ | 文章列表页 URL（爬取起点） |
| `category` | string | ✓ | 文章分类，影响输出文件名 |
| `concurrency` | int | | 源内并发请求数，默认 2 |
| `delay` | string | | 请求间隔，如 `"1s"` `"500ms"`，默认 `"1s"` |
| `max_articles` | int | | 最多采集文章数，默认 50 |
| `max_pages` | int | | 最多翻页数，默认 3 |
| `user_agent` | string | | 固定 UA（不填则随机轮换） |
| `headers` | map | | 自定义请求头，如 `Accept-Language` |
| `selectors` | object | ✓ | CSS 选择器配置，见下表 |

### 选择器字段（`selectors`）

| 字段 | 说明 | 示例 |
|------|------|------|
| `article_list` | 列表页中每篇文章的卡片容器 | `.post-card` |
| `title` | 相对于卡片，文章标题 | `.channel-name` |
| `link` | 相对于卡片，文章链接元素（取 `href`） | `a.post-card-link` |
| `summary` | 相对于卡片，文章摘要 | `.post-content` |
| `date` | 相对于卡片，发布时间 | `.post-time` |
| `content` | 详情页正文选择器（留空则不抓取详情页） | `.article-content` |
| `author` | 详情页作者 | `.author-name` |
| `tags` | 详情页标签（每个匹配元素的文本都会收集） | `.tag-item` |
| `next_page` | 下一页链接元素（取 `href`） | `a.next` |

> **提示**：`content` 留空时，采集器只抓列表页数据（标题、摘要、日期），不访问详情页，速度更快。

---

## 内置采集源

`config.yaml` 已预置以下采集源，可按需开启/关闭：

| 名称 | 类型 | 默认状态 | 说明                             |
|------|------|----------|--------------------------------|
| `rgwex` | gossip | ✅ 开启 | [爆料吃瓜](https://rgwex.com)      |
| `ithome` | tech | ✅ 开启 | [IT之家科技资讯 ](https://tech.com ) |
| `36kr` | tech | ✅ 开启 | [36氪科技新闻](https://36kr.com)    |
| `huxiu` | tech | ❌ 关闭 | [虎嗅网科技分析    ]()                |
| `cnbeta` | tech | ❌ 关闭 | [cnBeta 科技新闻 ]()               |

---

## 添加新采集源

只需在 `config.yaml` 的 `sources` 列表中追加一项，使用浏览器开发者工具找到对应 CSS 选择器即可：

```yaml
sources:
  - name: my-site
    type: html
    enabled: true
    base_url: https://example.com
    list_url: https://example.com/news
    category: tech
    concurrency: 2
    delay: "1s"
    max_articles: 50
    max_pages: 3
    selectors:
      article_list: ".news-item"
      title: "h3 a"
      link: "h3 a"
      summary: ".desc"
      date: ".time"
      content: ".article-body"
      next_page: "a.page-next"
```

**找选择器的步骤：**
1. 打开目标网站，按 F12 打开开发者工具
2. 用元素选择器点击文章卡片，找到重复的容器元素 → `article_list`
3. 在容器内找标题、链接、摘要、时间对应的元素 → 填入对应选择器
4. 进入一篇文章详情页，找正文容器 → `content`
5. 找翻页按钮的"下一页"链接 → `next_page`

---

## 输出格式

每次运行后，结果保存在 `output/` 目录，按 `分类_日期.jsonl` 命名。

每行是一篇文章的 JSON 对象：

```jsonc
{
  "id": "a3f8c2d1...",          // URL 的 MD5，用于去重
  "title": "文章标题",
  "url": "https://rgwex.com",
  "summary": "文章摘要...",
  "content": "正文内容...",
  "author": "作者名",
  "category": "gossip",
  "source": "rgwex",
  "tags": ["娱乐", "爆料"],
  "published_at": "2026-03-23T10:00:00Z",
  "crawled_at": "2026-03-23T12:34:56Z"
}
```

### 读取输出示例

```bash
# 统计采集数量
wc -l output/tech_20260323.jsonl

# 用 jq 查看所有标题
cat output/gossip_20260323.jsonl | jq -r '.title'

# 筛选指定来源
cat output/tech_20260323.jsonl | jq 'select(.source == "36kr")'
```

---

## 并发架构

```
main
 └── Manager.Run()
      ├── goroutine: HTMLCrawler("rgwex").Crawl()
      │    ├── colly listCollector  (并发 N 个请求)
      │    └── colly detailCollector (并发 N 个请求)
      ├── goroutine: HTMLCrawler("ithome").Crawl()
      │    └── ...
      └── goroutine: HTMLCrawler("36kr").Crawl()
           └── ...

所有 Crawl() 并行执行，结果通过 channel 汇聚到主协程统一写入磁盘
```

- **源间并发**：每个采集源在独立 goroutine 中运行，互不阻塞
- **源内并发**：colly 的 `Async` 模式 + `LimitRule.Parallelism` 控制每源的并发请求数
- **写入安全**：存储层使用 `sync.Mutex` 保证并发写文件安全

---

## 注意事项

- 请遵守目标网站的 `robots.txt` 和使用条款
- 建议设置合理的 `delay`（≥ 1s），避免对目标站造成压力
- 部分网站有反爬机制，可通过 `headers` 添加 `Referer`、`Cookie` 等字段绕过
- 选择器需根据目标网站实际 HTML 结构调整，网站改版后可能需要更新

---

## 依赖

| 依赖 | 用途 |
|------|------|
| [gocolly/colly](https://github.com/gocolly/colly) | HTML 爬取、并发控制、UA 随机化 |
| [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3) | YAML 配置解析 |
