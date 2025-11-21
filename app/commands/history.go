package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ReadFlag  = "-r"
	WriteFlag = "-w"
)

func (c *Commands) History(args []string) (string, error) {
	if len(args) > 2 {
		return "", fmt.Errorf("history: too many arguments")
	}

	if len(args) == 2 {
		return "", c.handleHistoryFile(args[0], args[1])
	}

	return c.displayHistory(args)
}

func (c *Commands) handleHistoryFile(flag, filePath string) error {

	if flag == ReadFlag {
		return c.loadHistoryFromFile(filePath)
	}

	if flag == WriteFlag {
		return c.saveHistoryToFile(filePath)
	}

	return fmt.Errorf("history: invalid flag: %s", flag)
}

func (c *Commands) saveHistoryToFile(filePath string) error {
	err := ensureFilePathExists(filePath)
	if err != nil {
		return err
	}

	history := c.historyManager.GetHistory()

	if err := os.WriteFile(filePath, []byte(strings.Join(history, "\n")+"\n"), 0644); err != nil {
		return fmt.Errorf("history: could not write file: %s", err)
	}

	return nil
}

func ensureFilePathExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("history: could not create directory: %s", err)
		}
	}
	return nil
}

func (c *Commands) loadHistoryFromFile(filePath string) error {
	if err := validateFilePath(filePath); err != nil {
		return err
	}

	history, err := parseHistoryFile(filePath)
	if err != nil {
		return fmt.Errorf("history: could not read file: %s", err)
	}

	c.historyManager.LoadHistory(history)
	return nil
}

func validateFilePath(filePath string) error {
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
