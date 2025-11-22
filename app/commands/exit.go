package commands

import (
	"fmt"
	"os"
	"strconv"
)

// ExitCommand implements the exit builtin command
type ExitCommand struct {
	onExit func()
}

// Execute terminates the shell with an optional exit code.
// 0 for success, 1 for failure.
func (e *ExitCommand) Execute(args []string) (string, error) {
	exitCode := 0

	if len(args) > 0 {
		code, err := strconv.Atoi(args[0])
		if err != nil || (code != 0 && code != 1) {
			return "", fmt.Errorf("exit: invalid exit code: %s", args[0])
		}
		exitCode = code
	}

	e.onExit()
	os.Exit(exitCode)
	return "", nil
}
