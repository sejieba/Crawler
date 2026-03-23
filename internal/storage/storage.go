package storage

import "crawler/internal/model"

// Storage is the interface for persisting articles.
type Storage interface {
	Save(article *model.Article) error
	Close() error
}