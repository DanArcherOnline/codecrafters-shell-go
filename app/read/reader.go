package read

import (
	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

// Reader orchestrates the READ phase of REPL
type Reader struct {
	input *Input
}

// NewReader creates a new reader for the READ phase
func NewReader(cmds *commands.Commands) (*Reader, error) {
	input, err := NewInput(cmds)
	if err != nil {
		return nil, err
	}
	return &Reader{
		input: input,
	}, nil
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
