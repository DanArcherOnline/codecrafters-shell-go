package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ReadFlag   = "-r"
	WriteFlag  = "-w"
	AppendFlag = "-a"

	fileMode = 0644
	dirMode  = 0755
)

// HistoryCommand implements the history builtin command
type HistoryCommand struct {
	commands          *Commands
	lastAppendedIndex map[string]int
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
		return h.loadHistoryFromFile(filePath)
	case WriteFlag:
		return h.saveHistoryToFile(filePath)
	case AppendFlag:
		return h.appendHistoryToFile(filePath)
	}

	return fmt.Errorf("history: invalid flag: %s", flag)
}

func (h *HistoryCommand) appendHistoryToFile(filePath string) error {
	if err := ensureDirectoryExists(filePath); err != nil {
		return wrapError("could not ensure file path exists", err)
	}

	currentHistory := h.commands.historyManager.GetHistory()
	startIndex := h.getAppendStartIndex(filePath, currentHistory)

	if startIndex >= len(currentHistory) {
		return nil
	}

	newEntries := currentHistory[startIndex:]
	if len(newEntries) == 0 {
		return nil
	}

	if err := h.writeEntriesToFile(filePath, newEntries, true); err != nil {
		return wrapError("could not write file", err)
	}

	h.lastAppendedIndex[filePath] = len(currentHistory)
	return nil
}

func (h *HistoryCommand) getAppendStartIndex(filePath string, currentHistory []string) int {
	if lastIndex := h.lastAppendedIndex[filePath]; lastIndex > 0 {
		return lastIndex
	}

	if !fileExists(filePath) {
		return 0
	}

	existingHistory, err := parseHistoryFile(filePath)
	if err != nil {
		return 0
	}

	startIndex := findLastMatchingIndex(existingHistory, currentHistory)
	h.lastAppendedIndex[filePath] = startIndex
	return startIndex
}

func findLastMatchingIndex(existingHistory, currentHistory []string) int {
	if len(existingHistory) == 0 {
		return 0
	}

	lastEntryInFile := existingHistory[len(existingHistory)-1]

	for i := len(currentHistory) - 1; i >= 0; i-- {
		if currentHistory[i] == lastEntryInFile {
			return i + 1
		}
	}

	return 0
}

func (h *HistoryCommand) saveHistoryToFile(filePath string) error {
	if err := ensureDirectoryExists(filePath); err != nil {
		return wrapError("could not ensure file path exists", err)
	}

	history := h.commands.historyManager.GetHistory()

	if err := h.writeEntriesToFile(filePath, history, false); err != nil {
		return wrapError("could not write file", err)
	}

	h.lastAppendedIndex[filePath] = len(history)
	return nil
}

func (h *HistoryCommand) writeEntriesToFile(filePath string, entries []string, append bool) error {
	data := formatHistoryForFile(entries)

	if append {
		file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, fileMode)
		if err != nil {
			return err
		}
		defer file.Close()
		_, err = file.WriteString(data)
		return err
	}

	return os.WriteFile(filePath, []byte(data), fileMode)
}

func formatHistoryForFile(entries []string) string {
	if len(entries) == 0 {
		return ""
	}
	return strings.Join(entries, "\n") + "\n"
}

func ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}
	return nil
}

func fileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return err == nil
}

func (h *HistoryCommand) loadHistoryFromFile(filePath string) error {
	if !fileExists(filePath) {
		return fmt.Errorf("history: file does not exist: %s", filePath)
	}

	history, err := parseHistoryFile(filePath)
	if err != nil {
		return wrapError("could not read file", err)
	}

	h.commands.historyManager.LoadHistory(history)
	return nil
}

func wrapError(context string, err error) error {
	return fmt.Errorf("history: %s: %s", context, err)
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
