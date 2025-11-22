package read

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/files"
)

const (
	fileMode = 0644
	dirMode  = 0755
)

type HistoryManager struct {
	history           []string
	fileService       *files.FileService
	lastAppendedIndex map[string]int
}

func NewHistoryManager(fileService *files.FileService) *HistoryManager {
	return &HistoryManager{
		fileService:       fileService,
		lastAppendedIndex: make(map[string]int),
	}
}

func (h *HistoryManager) SaveHistory(history []string) {
	h.history = append(h.history, history...)
}

func (h *HistoryManager) GetHistory() []string {
	return h.history
}

func (h *HistoryManager) LoadHistory(history []string) {
	h.history = append(h.history, history...)
}

func (h *HistoryManager) AppendHistory(history []string) {
	h.history = append(history, h.history...)
}

func (h *HistoryManager) LoadHistoryFromFile(filePath string) error {
	if !h.fileService.FileExists(filePath) {
		return fmt.Errorf("history: file does not exist: %s", filePath)
	}

	history, err := h.parseHistoryFile(filePath)
	if err != nil {
		return h.wrapError("could not read file", err)
	}

	h.LoadHistory(history)
	return nil
}

func (h *HistoryManager) SaveHistoryToFile(filePath string) error {
	if err := h.ensureDirectoryExists(filePath); err != nil {
		return err
	}

	if err := h.writeEntriesToFile(filePath, h.history, false); err != nil {
		return h.wrapError("could not write file", err)
	}

	h.updateLastAppendedIndex(filePath)
	return nil
}

func (h *HistoryManager) AppendHistoryToFile(filePath string) error {
	if err := h.ensureDirectoryExists(filePath); err != nil {
		return err
	}

	startIndex := h.getAppendStartIndex(filePath)
	newEntries := h.history[startIndex:]

	if len(newEntries) == 0 {
		return nil
	}

	if err := h.writeEntriesToFile(filePath, newEntries, true); err != nil {
		return h.wrapError("could not write file", err)
	}

	h.updateLastAppendedIndex(filePath)
	return nil
}

func (h *HistoryManager) ensureDirectoryExists(filePath string) error {
	if err := h.fileService.EnsureDirectoryExists(filePath, dirMode); err != nil {
		return h.wrapError("could not ensure file path exists", err)
	}
	return nil
}

func (h *HistoryManager) updateLastAppendedIndex(filePath string) {
	h.lastAppendedIndex[filePath] = len(h.history)
}

func (h *HistoryManager) getAppendStartIndex(filePath string) int {
	if lastIndex := h.lastAppendedIndex[filePath]; lastIndex > 0 {
		return lastIndex
	}

	if !h.fileService.FileExists(filePath) {
		return 0
	}

	existingHistory, err := h.parseHistoryFile(filePath)
	if err != nil {
		return 0
	}

	startIndex := findLastMatchingIndex(existingHistory, h.history)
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

func (h *HistoryManager) writeEntriesToFile(filePath string, entries []string, append bool) error {
	data := formatHistoryForFile(entries)

	if append {
		file, err := h.fileService.OpenFileForWriting(filePath, true, fileMode)
		if err != nil {
			return err
		}
		defer file.Close()
		_, err = file.WriteString(data)
		return err
	}

	return h.fileService.WriteToFile(filePath, []byte(data), fileMode)
}

func formatHistoryForFile(entries []string) string {
	if len(entries) == 0 {
		return ""
	}
	return strings.Join(entries, "\n") + "\n"
}

func (h *HistoryManager) parseHistoryFile(filePath string) ([]string, error) {
	rawHistory, err := h.fileService.ReadFromFile(filePath)
	if err != nil {
		return nil, err
	}

	content := strings.TrimRight(string(rawHistory), "\n")
	if content == "" {
		return []string{}, nil
	}

	return strings.Split(content, "\n"), nil
}

func (h *HistoryManager) wrapError(context string, err error) error {
	return fmt.Errorf("history: %s: %s", context, err)
}
