package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"crawler/internal/model"
)

// JSONStorage writes each article as a JSON line to a per-category file.
type JSONStorage struct {
	dir   string
	mu    sync.Mutex
	files map[string]*os.File
}

// NewJSONStorage creates the output directory and returns a JSONStorage.
func NewJSONStorage(dir string) (*JSONStorage, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create output dir %s: %w", dir, err)
	}
	return &JSONStorage{
		dir:   dir,
		files: make(map[string]*os.File),
	}, nil
}

func (s *JSONStorage) file(category string) (*os.File, error) {
	if f, ok := s.files[category]; ok {
		return f, nil
	}
	name := fmt.Sprintf("%s_%s.jsonl", category, time.Now().Format("20060102"))
	path := filepath.Join(s.dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	s.files[category] = f
	return f, nil
}

// Save appends the article as a JSON line.
func (s *JSONStorage) Save(article *model.Article) error {
	data, err := json.Marshal(article)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.file(article.Category)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%s\n", data)
	return err
}

// Close flushes and closes all open files.
func (s *JSONStorage) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.files {
		_ = f.Close()
	}
	return nil
}