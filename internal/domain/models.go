package domain

import "time"

type ClipItem struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	Preview   string    `json:"preview"`
}

type HistoryRepository interface {
	Save(items []*ClipItem) error
	Load() ([]*ClipItem, error)
}

type ClipboardMonitor interface {
	Start() error
	Stop() error
	Write(text string) error
	Read() (string, error)
}
