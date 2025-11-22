package commands

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/files"
)

// TypeCommand implements the type builtin command
type TypeCommand struct {
	commands    *Commands
	fileService *files.FileService
}

// Execute describes the type of a command (builtin or external)
func (t *TypeCommand) Execute(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}

	commandName := args[0]

	if t.commands.Exists(commandName) {
		return fmt.Sprintf("%s is a shell builtin", commandName), nil
	}

	if execPath, found := t.fileService.FindExecutableInPath(commandName); found {
		return fmt.Sprintf("%s is %s", commandName, execPath), nil
	}

	return fmt.Sprintf("%s: not found", commandName), nil
}
