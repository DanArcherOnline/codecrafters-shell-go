package execute

import (
	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/files"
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
	commands    *commands.Commands
	fileService *files.FileService
}

// NewCommandLookup creates a new command resolver
func NewCommandLookup(cmds *commands.Commands, fileService *files.FileService) *CommandLookup {
	return &CommandLookup{
		commands:    cmds,
		fileService: fileService,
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

	if path, found := r.fileService.FindExecutableInPath(commandName); found {
		if !r.fileService.IsFileExecutable(path) {
			ast.Type = CommandNotFound
			return
		}

		ast.Type = ExternalCommand
		ast.FilePath = path
		return
	}

	ast.Type = CommandNotFound
}
