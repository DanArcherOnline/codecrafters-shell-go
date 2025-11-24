package commands

import (
	"fmt"
	"os"
	"strings"
)

// EchoCommand implements the echo builtin command
type EchoCommand struct{}

// Execute runs the echo command
func (e *EchoCommand) Execute(args []string) int {
	output := strings.Join(args, " ")
	fmt.Fprintf(os.Stdout, "%s\n", output)
	return 0
}
