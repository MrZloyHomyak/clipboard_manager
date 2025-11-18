package service

import "clipman/internal/domain"

type ClipboardService struct {
	historyService *HistoryService
	monitor        domain.ClipboardMonitor
}

func NewClipBoardService(
	historyService *HistoryService,
	monitor domain.ClipboardMonitor,
) *ClipboardService {
	service := &ClipboardService{
		historyService: historyService,
		monitor:        monitor,
	}
	return service
}

func (s *ClipboardService) StartMonitoring() error {
	s.monitor = domain.ClipboardMonitor(nil)
	return s.monitor.Start()
}

func (s *ClipboardService) StopMonitoring() error {
	return s.monitor.Stop()
}

func (s *ClipboardService) CopyFromHistory(index int) error {
	item := s.historyService.GetByIndex(index)
	if item == nil {
		return domain.ErrItemNotFound
	}
	return s.monitor.Write(item.Content)
}

func (s *ClipboardService) OnClipboardChange(content string) {
	s.historyService.Add(content)
}
