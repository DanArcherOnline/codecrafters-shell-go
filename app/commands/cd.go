package commands

import (
	"fmt"
	"os"
)

// CdCommand implements the cd builtin command
type CdCommand struct{}

// Execute changes the current working directory
func (c *CdCommand) Execute(args []string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("cd: missing directory argument")
	}

	if len(args) > 1 {
		return "", fmt.Errorf("cd: too many arguments")
	}

	targetPath := args[0]

	info, err := os.Stat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("cd: %s: No such file or directory", targetPath)
		}
		return "", fmt.Errorf("cd: %s: %v", targetPath, err)
	}

	if !info.IsDir() {
		return "", fmt.Errorf("cd: %s: Not a directory", targetPath)
	}

	if err := os.Chdir(targetPath); err != nil {
		return "", fmt.Errorf("cd: %s: %v", targetPath, err)
	}

	return "", nil
}
