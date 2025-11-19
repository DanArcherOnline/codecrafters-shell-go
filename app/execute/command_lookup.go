package execute

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

// CommandType represents the type of command
type CommandType int

const (
	CommandNotFound CommandType = iota
	BuiltinCommand
	ExternalCommand
)

// CommandLookup determines whether a command is builtin or external
// This is Sub-phase 3 of the EXECUTE phase
type CommandLookup struct {
	commands *commands.Commands
}

// NewCommandLookup creates a new command resolver
func NewCommandLookup(cmds *commands.Commands) *CommandLookup {
	return &CommandLookup{
		commands: cmds,
	}
}

// Resolve determines the type and location of a command
func (r *CommandLookup) DetermineCommandType(ast *AbstractSyntaxTree) {

	commandName := ast.Name

	if _, exists := r.commands.Get(commandName); exists {
		ast.Type = BuiltinCommand
		ast.FilePath = commandName
		return
	}

	if path, found := FindExecutablesPath(commandName); found {
		if !isExecutable(path) {
			ast.Type = CommandNotFound
			return
		}

		ast.Type = ExternalCommand
		ast.FilePath = path
		return
	}

	ast.Type = CommandNotFound
}

// FindExecutablesPath checks if a command exists as an external executable.
// Returns the executables path, along with a boolean indicating if the command was found.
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

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}
