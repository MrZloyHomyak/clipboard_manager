package ui

import (
	"clipman/internal/service"
	"fmt"
)

type CLI struct {
	historyService   *service.HistoryService
	clipboardService *service.ClipboardService
}

func NewCLI(historyService *service.HistoryService, clipboardService *service.ClipboardService) *CLI {
	return &CLI{
		historyService:   historyService,
		clipboardService: clipboardService,
	}
}

func (c *CLI) Run() {
	fmt.Println(`
Clipboard Manager

Команды:
h - показать историю
c [номер] - скопировать элемент из истории
clear - очистить историю
s - сохранить историю
q - выход
	`)
	for {
		fmt.Print("\nВведите команду: ")
		var command string
		var param int

		fmt.Scanln(&command, &param)

		switch command {
		case "h":
			c.showHistory()
		case "c":
			c.copyFromHistory(param)
		case "clear":
			c.clearHistory()
		case "s":
			c.saveHistory()
		case "q":
			c.exit()
			return
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func (c *CLI) showHistory() {
	items := c.historyService.GetAll()
	fmt.Println("\n=== История буфера обмена ===")
	if len(items) == 0 {
		fmt.Println("История пуста")
		return
	}
	for i, item := range items {
		fmt.Printf("%d. [%s] %s\n", i+1, item.Timestamp.Format("15:04:05"), item.Preview)
	}
	fmt.Printf("Всего элементов: %d\n", c.historyService.Size())
}

func (c *CLI) copyFromHistory(index int) {
	if index <= 0 {
		fmt.Println("Неверный номер элемента")
		return
	}

	item := c.historyService.GetByIndex(index - 1)
	if item == nil {
		fmt.Println("Элемент не найден")
		return
	}
	fmt.Printf("Скопировано: %s\n", item.Preview)
}

func (c *CLI) clearHistory() {
	c.historyService.Clear()
	fmt.Printf("История очищена")
}

func (c *CLI) saveHistory() {
	if err := c.historyService.Save(); err != nil {
		fmt.Printf("Ошибка сохранения: %v\n", err)
	} else {
		fmt.Printf("История сохранена")
	}
}

func (c *CLI) exit() {
	fmt.Println("До свидания!")
}
