package execute

import (
	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/execute/ast"
	"github.com/codecrafters-io/shell-starter-go/app/files"
)

// CommandLookup determines whether a command is builtin or external
// This is Sub-phase 3 of the EXECUTE phase
type CommandLookup struct {
	commands    *commands.BuiltInCommandRegistry
	fileService *files.FileService
}

// NewCommandLookup creates a new command resolver
func NewCommandLookup(cmds *commands.BuiltInCommandRegistry, fileService *files.FileService) *CommandLookup {
	return &CommandLookup{
		commands:    cmds,
		fileService: fileService,
	}
}

// DetermineCommandType determines the type and location of commands in the AST
func (r *CommandLookup) DetermineCommandType(astTree *ast.AbstractSyntaxTree) {
	switch root := astTree.Root.(type) {
	case *ast.PipelineStatement:
		for _, command := range root.Commands {
			r.determineCommandType(command)
		}
	case *ast.CommandNode:
		r.determineCommandType(root)
	}
}

func (r *CommandLookup) determineCommandType(command *ast.CommandNode) {
	commandName := command.Name

	if _, exists := r.commands.Get(commandName); exists {
		command.Type = ast.BuiltinCommand
		command.FilePath = commandName
		return
	}

	if path, found := r.fileService.FindExecutableInPath(commandName); found {
		if !r.fileService.IsFileExecutable(path) {
			command.Type = ast.CommandNotFound
			return
		}

		command.Type = ast.ExternalCommand
		command.FilePath = path
		return
	}

	command.Type = ast.CommandNotFound
}
