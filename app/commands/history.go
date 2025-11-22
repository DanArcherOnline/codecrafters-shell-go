package commands

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	ReadFlag   = "-r"
	WriteFlag  = "-w"
	AppendFlag = "-a"
)

// HistoryCommand implements the history builtin command
type HistoryCommand struct {
	commands *Commands
}

// Execute runs the history command
func (h *HistoryCommand) Execute(args []string) (string, error) {
	if len(args) > 2 {
		return "", fmt.Errorf("history: too many arguments")
	}

	if len(args) == 2 {
		return "", h.handleHistoryFile(args[0], args[1])
	}

	return h.displayHistory(args)
}

func (h *HistoryCommand) handleHistoryFile(flag, filePath string) error {
	switch flag {
	case ReadFlag:
		return h.commands.historyManager.LoadHistoryFromFile(filePath)
	case WriteFlag:
		return h.commands.historyManager.SaveHistoryToFile(filePath)
	case AppendFlag:
		return h.commands.historyManager.AppendHistoryToFile(filePath)
	}

	return fmt.Errorf("history: invalid flag: %s", flag)
}

func (h *HistoryCommand) displayHistory(args []string) (string, error) {
	history := h.commands.historyManager.GetHistory()
	count, err := determineCommandCount(args, len(history))
	if err != nil {
		return "", err
	}

	startIndex := calculateStartIndex(len(history), count)
	return formatHistoryOutput(history, startIndex), nil
}

func determineCommandCount(args []string, totalHistoryCount int) (int, error) {
	if len(args) == 0 {
		return totalHistoryCount, nil
	}

	requestedCount, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("history: n_commands arg is not an int: %s", args[0])
	}

	if requestedCount < 0 {
		return 0, fmt.Errorf("history: n_commands arg is not positive: %s", args[0])
	}

	if requestedCount > totalHistoryCount {
		return totalHistoryCount, nil
	}

	return requestedCount, nil
}

func calculateStartIndex(totalCount, requestedCount int) int {
	if requestedCount >= totalCount {
		return 0
	}
	return totalCount - requestedCount
}

func formatHistoryOutput(history []string, startIndex int) string {
	var output strings.Builder
	for i := startIndex; i < len(history); i++ {
		fmt.Fprintf(&output, "    %d %s\n", i+1, history[i])
	}
	return strings.TrimRight(output.String(), "\n")
}
