package boot

import (
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/read"
)

type Boot struct {
	historyManager *read.HistoryManager
}

func NewBoot(historyManager *read.HistoryManager) *Boot {
	return &Boot{
		historyManager: historyManager,
	}
}

func (b *Boot) Initialize() {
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
