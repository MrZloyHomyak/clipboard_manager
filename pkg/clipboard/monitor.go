package clipboard

import (
	"github.com/atotto/clipboard"
	"time"
)

type Monitor struct {
	onChange    func(string)
	lastContent string
	isRunning   bool
	interval    time.Duration
}

func NewMonitor(onChange func(string)) *Monitor {
	return &Monitor{
		onChange: onChange,
		interval: 500 * time.Millisecond,
	}
}

func (m *Monitor) Start() error {
	if m.isRunning {
		return nil
	}

	content, err := clipboard.ReadAll()
	if err != nil {
		return err
	}
	m.lastContent = content

	m.isRunning = true
	go m.monitor()
	return nil
}

func (m *Monitor) Stop() error {
	m.isRunning = false
	return nil
}

func (m *Monitor) Write(text string) error {
	return clipboard.WriteAll(text)
}

func (m *Monitor) Read() (string, error) {
	return clipboard.ReadAll()
}

func (m *Monitor) monitor() {
	for m.isRunning {
		content, err := clipboard.ReadAll()
		if err == nil && content != m.lastContent && content != "" {
			m.lastContent = content
			m.onChange(content)
		}
		time.Sleep(m.interval)
	}
}
