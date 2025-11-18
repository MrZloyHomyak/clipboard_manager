package service

import (
	"clipman/internal/domain"
	"strings"
	"sync"
	"time"
)

type HistoryService struct {
	repo      domain.HistoryRepository
	items     []*domain.ClipItem
	maxSize   int
	currentID int
	mu        sync.RWMutex
}

func NewHistoryService(repo domain.HistoryRepository, maxSize int) *HistoryService {
	service := &HistoryService{
		repo:    repo,
		items:   make([]*domain.ClipItem, 0),
		maxSize: maxSize,
	}

	if items, err := repo.Load(); err == nil {
		service.items = items
		if len(items) > 0 {
			service.currentID = items[0].ID
		}
	}
	return service
}

func (s *HistoryService) Add(content string) {
	if strings.TrimSpace(content) == "" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.items) > 0 && s.items[0].Content == content {
		return
	}

	s.currentID++
	preview := content
	if len(preview) > 30 {
		preview = preview[:30] + "..."
	}

	newItem := &domain.ClipItem{
		ID:        s.currentID,
		Content:   content,
		Timestamp: time.Now(),
		Preview:   preview,
	}

	s.items = append([]*domain.ClipItem{newItem}, s.items...)

	if len(s.items) > s.maxSize {
		s.items = s.items[:s.maxSize]
	}
}
func (s *HistoryService) GetByIndex(index int) *domain.ClipItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if index < 0 || index >= len(s.items) {
		return nil
	}
	return s.items[index]
}

func (s *HistoryService) Clear() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.items = make([]*domain.ClipItem, 0)
}

func (s *HistoryService) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.repo.Save(s.items)
}

func (s *HistoryService) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}

func (s HistoryService) GetAll() []*domain.ClipItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*domain.ClipItem, len(s.items))
	copy(result, s.items)
	return result
}
