package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the root configuration.
type Config struct {
	Output  OutputConfig   `yaml:"output"`
	Sources []SourceConfig `yaml:"sources"`
}

// OutputConfig controls where/how articles are stored.
type OutputConfig struct {
	Dir    string `yaml:"dir"`
	Format string `yaml:"format"` // json (default)
}

// SourceConfig describes one crawl source.
type SourceConfig struct {
	Name        string            `yaml:"name"`
	Type        string            `yaml:"type"`    // html | api
	Enabled     bool              `yaml:"enabled"`
	BaseURL     string            `yaml:"base_url"`
	ListURL     string            `yaml:"list_url"`
	Category    string            `yaml:"category"`
	Concurrency int               `yaml:"concurrency"`
	Delay       string            `yaml:"delay"`       // e.g. "1s", "500ms"
	MaxArticles int               `yaml:"max_articles"`
	MaxPages    int               `yaml:"max_pages"`
	UserAgent   string            `yaml:"user_agent"`
	Headers     map[string]string `yaml:"headers"`
	Selectors   SelectorConfig    `yaml:"selectors"`

	// Parsed delay (filled by Load)
	DelayDuration time.Duration `yaml:"-"`
}

// SelectorConfig holds CSS selectors for an HTML source.
type SelectorConfig struct {
	ArticleList string `yaml:"article_list"` // repeating card element
	Title       string `yaml:"title"`
	Link        string `yaml:"link"`
	Summary     string `yaml:"summary"`
	Content     string `yaml:"content"`
	Author      string `yaml:"author"`
	Date        string `yaml:"date"`
	Tags        string `yaml:"tags"`
	NextPage    string `yaml:"next_page"`
}

// Load reads and validates a YAML config file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	applyDefaults(&cfg)
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Output.Dir == "" {
		cfg.Output.Dir = "output"
	}
	if cfg.Output.Format == "" {
		cfg.Output.Format = "json"
	}
	for i := range cfg.Sources {
		s := &cfg.Sources[i]
		if s.Type == "" {
			s.Type = "html"
		}
		if s.Concurrency <= 0 {
			s.Concurrency = 2
		}
		if s.MaxArticles <= 0 {
			s.MaxArticles = 50
		}
		if s.MaxPages <= 0 {
			s.MaxPages = 3
		}
		d, err := time.ParseDuration(s.Delay)
		if err != nil || d <= 0 {
			d = time.Second
		}
		s.DelayDuration = d
	}
}