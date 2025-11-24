package commands

import (
	"fmt"
	"os"
)

// PwdCommand implements the pwd builtin command
type PwdCommand struct{}

// Execute prints the current working directory
func (p *PwdCommand) Execute(args []string) int {
	if len(args) > 0 {
		fmt.Fprintf(os.Stderr, "pwd: too many arguments\n")
		return 1
	}

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "pwd: %v\n", err)
		return 1
	}

	fmt.Fprintf(os.Stdout, "%s\n", dir)
	return 0
}
