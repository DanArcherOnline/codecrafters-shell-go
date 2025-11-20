package read

import (
	"github.com/chzyer/readline"
)

// Reader orchestrates the READ phase of REPL
type Reader struct {
	input *Input
}

// NewReader creates a new reader for the READ phase with the provided readline instance and completer
func NewReader(rl *readline.Instance, completer readline.AutoCompleter) *Reader {
	return &Reader{
		input: NewInput(rl, completer),
	}
}

// Read executes the complete READ phase
func (r *Reader) Read() (string, error) {
	return r.input.Capture()
}

// Close closes the reader and its underlying input
func (r *Reader) Close() error {
	if r.input != nil {
		return r.input.Close()
	}
	return nil
}
