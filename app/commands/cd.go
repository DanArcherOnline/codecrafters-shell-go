package commands

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/files"
)

// CdCommand implements the cd builtin command
type CdCommand struct {
	fileService *files.FileService
}

// Execute changes the current working directory
func (c *CdCommand) Execute(args []string) int {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "cd: missing directory argument\n")
		return 1
	}

	if len(args) > 1 {
		fmt.Fprintf(os.Stderr, "cd: too many arguments\n")
		return 1
	}

	targetPath := args[0]

	exists := c.fileService.FileExists(targetPath)
	if !exists {
		fmt.Fprintf(os.Stderr, "cd: %s: No such file or directory\n", targetPath)
		return 1
	}

	if !c.fileService.IsDirectory(targetPath) {
		fmt.Fprintf(os.Stderr, "cd: %s: Not a directory\n", targetPath)
		return 1
	}

	if err := c.fileService.ChangeWorkingDirctory(targetPath); err != nil {
		fmt.Fprintf(os.Stderr, "cd: %s: %v\n", targetPath, err)
		return 1
	}

	return 0
}
