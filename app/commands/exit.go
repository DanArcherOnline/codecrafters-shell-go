package commands

import (
	"fmt"
	"os"
	"strconv"
)

// Exit terminates the shell with an optional exit code.
// 0 for success, 1 for failure.
func (c *Commands) Exit(args []string) (string, error) {
	exitCode := 0

	if len(args) > 0 {
		code, err := strconv.Atoi(args[0])
		if err != nil || (code != 0 && code != 1) {
			return "", fmt.Errorf("exit: invalid exit code: %s", args[0])
		}
		exitCode = code
	}

	os.Exit(exitCode)
	return "", nil
}
