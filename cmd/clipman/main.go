package main

import (
	"clipman/internal/repository"
	"clipman/internal/service"
	"clipman/internal/ui"
	"clipman/pkg/clipboard"
	"log"
)

func main() {
	log.Println("Запуск Clipboard Manager...")

	historyRepo := repository.NewJSONHistoryRepository("history.json")
	historyService := service.NewHistoryService(historyRepo, 20)

	clipboardMonitor := clipboard.NewMonitor(historyService.Add)

	clipboardService := service.NewClipBoardService(historyService, clipboardMonitor)

	if err := clipboardMonitor.Start(); err != nil {
		log.Fatalf("Ошибка запуска монитора: %v\n", err)
	}

	cli := ui.NewCLI(historyService, clipboardService)
	cli.Run()

	clipboardMonitor.Stop()
}
