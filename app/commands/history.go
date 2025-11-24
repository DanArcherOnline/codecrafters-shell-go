package commands

import (
	"fmt"
	"os"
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
	commands *BuiltInCommandRegistry
}

// Execute runs the history command
func (h *HistoryCommand) Execute(args []string) int {
	if len(args) > 2 {
		fmt.Fprintf(os.Stderr, "history: too many arguments\n")
		return 1
	}

	if len(args) == 2 {
		err := h.handleHistoryFile(args[0], args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "history: %v\n", err)
			return 1
		}
		return 0
	}

	err := h.displayHistory(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "history: %v\n", err)
		return 1
	}
	return 0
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

func (h *HistoryCommand) displayHistory(args []string) error {
	history := h.commands.historyManager.GetHistory()
	count, err := determineCommandCount(args, len(history))
	if err != nil {
		return fmt.Errorf("history: %v", err)
	}

	startIndex := calculateStartIndex(len(history), count)
	fmt.Fprintf(os.Stdout, "%s", formatHistoryOutput(history, startIndex))
	return nil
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
	return output.String()
}
