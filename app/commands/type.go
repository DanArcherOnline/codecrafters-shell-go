package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TypeCommand implements the type builtin command
type TypeCommand struct {
	commands *Commands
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

	if execPath, found := FindExecutablesPath(commandName); found {
		return fmt.Sprintf("%s is %s", commandName, execPath), nil
	}

	return fmt.Sprintf("%s: not found", commandName), nil
}

// TODO duplicate function in resolver.go
func FindExecutablesPath(name string) (string, bool) {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	for _, dir := range pathDirs {
		fullPath := filepath.Join(dir, name)
		if isExecutable(fullPath) {
			return fullPath, true
		}
	}

	return "", false
}

// TODO duplicate function in resolver.go
func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}
