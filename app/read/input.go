package read

import (
	"io"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

// Input handles capturing and processing user input
type Input struct {
	rl *readline.Instance
}

// NewInput creates a new input handler with readline support
func NewInput(cmds *commands.Commands) (*Input, error) {
	completer := NewAutoCompleter(cmds)
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    completer,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return nil, err
	}

	return &Input{
		rl: rl,
	}, nil
}

// Capture reads and processes a line of input
func (i *Input) Capture() (string, error) {
	line, err := i.rl.Readline()
	if err == readline.ErrInterrupt {
		if len(line) == 0 {
			return "", io.EOF
		}
		return "", nil
	} else if err == io.EOF {
		return "", io.EOF
	} else if err != nil {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

// Close closes the readline instance
func (i *Input) Close() error {
	if i.rl != nil {
		return i.rl.Close()
	}
	return nil
}
