package commands

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/files"
)

// TypeCommand implements the type builtin command
type TypeCommand struct {
	commands    *BuiltInCommandRegistry
	fileService *files.FileService
}

// Execute describes the type of a command (builtin or external)
func (t *TypeCommand) Execute(args []string) int {
	if len(args) == 0 {
		return 0
	}

	commandName := args[0]

	if t.commands.Exists(commandName) {
		fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", commandName)
		return 0
	}

	if execPath, found := t.fileService.FindExecutableInPath(commandName); found {
		fmt.Fprintf(os.Stdout, "%s is %s\n", commandName, execPath)
		return 0
	}

	fmt.Fprintf(os.Stdout, "%s: not found\n", commandName)
	return 0
}
