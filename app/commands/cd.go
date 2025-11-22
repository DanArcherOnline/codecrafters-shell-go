package commands

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/files"
)

// CdCommand implements the cd builtin command
type CdCommand struct {
	fileService *files.FileService
}

// Execute changes the current working directory
func (c *CdCommand) Execute(args []string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("cd: missing directory argument")
	}

	if len(args) > 1 {
		return "", fmt.Errorf("cd: too many arguments")
	}

	targetPath := args[0]

	exists := c.fileService.FileExists(targetPath)
	if !exists {
		return "", fmt.Errorf("cd: %s: No such file or directory", targetPath)
	}

	if !c.fileService.IsDirectory(targetPath) {
		return "", fmt.Errorf("cd: %s: Not a directory", targetPath)
	}

	if err := c.fileService.ChangeWorkingDirctory(targetPath); err != nil {
		return "", fmt.Errorf("cd: %s: %v", targetPath, err)
	}

	return "", nil
}
