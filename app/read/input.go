package read

import (
	"io"
	"strings"

	"github.com/chzyer/readline"
)

// Input handles capturing and processing user input
type Input struct {
	rl *readline.Instance
}

// NewInput creates a new input handler with the provided readline instance and completer
func NewInput(rl *readline.Instance, completer readline.AutoCompleter) *Input {
	rl.Config.AutoComplete = completer
	return &Input{
		rl: rl,
	}
}

// Capture reads and processes a line of input
func (i *Input) Capture() (string, error) {
	line, err := i.rl.Readline()
	if err == readline.ErrInterrupt {
		return i.handleInterrupt(line)
	}
	if err == io.EOF {
		return "", io.EOF
	}
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

func (*Input) handleInterrupt(line string) (string, error) {
	if len(line) == 0 {
		return "", io.EOF
	}
	return "", nil
}

// Close closes the readline instance
func (i *Input) Close() error {
	return i.rl.Close()
}
