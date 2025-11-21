package commands

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func (c *Commands) History(args []string) (string, error) {
	if len(args) > 2 {
		return "", fmt.Errorf("history: too many arguments")
	}

	if len(args) == 2 {
		return c.loadHistoryFromFile(args[0], args[1])
	}

	return c.displayHistory(args)
}

func (c *Commands) loadHistoryFromFile(flag, filePath string) (string, error) {
	if err := validateLoadHistoryArgs(flag, filePath); err != nil {
		return "", err
	}

	history, err := parseHistoryFile(filePath)
	if err != nil {
		return "", fmt.Errorf("history: could not read file: %s", err)
	}

	c.historyManager.LoadHistory(history)
	return "", nil
}

func validateLoadHistoryArgs(flag, filePath string) error {
	if flag != "-r" {
		return fmt.Errorf("history: invalid flag: %s", flag)
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("history: file does not exist: %s", filePath)
	}

	return nil
}

func parseHistoryFile(filePath string) ([]string, error) {
	rawHistory, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	content := strings.TrimRight(string(rawHistory), "\n")
	if content == "" {
		return []string{}, nil
	}

	return strings.Split(content, "\n"), nil
}

func (c *Commands) displayHistory(args []string) (string, error) {
	history := c.historyManager.GetHistory()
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
