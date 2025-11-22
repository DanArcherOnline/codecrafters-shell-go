package read

import (
	"github.com/chzyer/readline"
)

// Reader orchestrates the READ phase of REPL
type Reader struct {
	input          *Input
	historyManager *HistoryManager
}

// NewReader creates a new reader for the READ phase with the provided readline instance and completer
func NewReader(rl *readline.Instance, completer readline.AutoCompleter, historyManager *HistoryManager) *Reader {
	return &Reader{
		input:          NewInput(rl, completer),
		historyManager: historyManager,
	}
}

// Read executes the complete READ phase
func (r *Reader) Read() (string, error) {
	line, err := r.input.Capture()
	if err != nil {
		return "", err
	}

	r.historyManager.SaveHistory([]string{line})

	return line, nil
}

// Close closes the reader and its underlying input
func (r *Reader) Close() error {
	if r.input != nil {
		return r.input.Close()
	}
	return nil
}
