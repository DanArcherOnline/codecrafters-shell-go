package commands

import "strings"

// EchoCommand implements the echo builtin command
type EchoCommand struct{}

// Execute runs the echo command
func (e *EchoCommand) Execute(args []string) (string, error) {
	output := strings.Join(args, " ")
	return output, nil
}
