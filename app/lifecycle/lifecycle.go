package lifecycle

import (
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/codecrafters-io/shell-starter-go/app/read"
)

type LifeCycle struct {
	historyManager *read.HistoryManager
}

func NewLifeCycle(historyManager *read.HistoryManager) *LifeCycle {
	return &LifeCycle{
		historyManager: historyManager,
	}
}

func (b *LifeCycle) OnEnter() {
	b.loadHistory()
	b.listenForTerminationSignal()
}

func (b *LifeCycle) listenForTerminationSignal() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		b.OnExit()
		os.Exit(128 + int(sig.(syscall.Signal)))
	}()
}

func (b *LifeCycle) loadHistory() {
	histFile := os.Getenv("HISTFILE")
	if histFile == "" {
		return
	}

	if _, err := os.Stat(histFile); os.IsNotExist(err) {
		return
	}

	rawHistory, err := os.ReadFile(histFile)
	if err != nil {
		return
	}

	content := strings.TrimRight(string(rawHistory), "\n")
	if content == "" {
		return
	}

	history := strings.Split(content, "\n")
	b.historyManager.LoadHistory(history)
}

func (b *LifeCycle) OnExit() {
	histFile := os.Getenv("HISTFILE")
	if histFile == "" {
		return
	}

	history := b.historyManager.GetHistory()
	content := strings.Join(history, "\n") + "\n"
	os.WriteFile(histFile, []byte(content), 0644)
}
