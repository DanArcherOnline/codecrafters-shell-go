package execute

import "github.com/codecrafters-io/shell-starter-go/app/commands"

// CommandType represents the type of command
type CommandType int

const (
	BuiltinCommand CommandType = iota
	ExternalCommand
	UnknownCommand
)

// ResolvedCommand contains information about a resolved command
type ResolvedCommand struct {
	Name    string
	Args    []string
	Type    CommandType
	Builtin commands.CommandFunc
	Path    string // For external commands
}

// Resolver determines whether a command is builtin or external
// This is Sub-phase 3 of the EXECUTE phase
type Resolver struct {
	commands *commands.Commands
}

// NewResolver creates a new command resolver
func NewResolver(cmds *commands.Commands) *Resolver {
	return &Resolver{
		commands: cmds,
	}
}

// Resolve determines the type and location of a command
func (r *Resolver) Resolve(tokens []string) *ResolvedCommand {
	if len(tokens) == 0 {
		return &ResolvedCommand{
			Type: UnknownCommand,
		}
	}

	commandName := tokens[0]
	args := tokens[1:]

	// Check if it's a builtin command
	if builtinFunc, exists := r.commands.Get(commandName); exists {
		return &ResolvedCommand{
			Name:    commandName,
			Args:    args,
			Type:    BuiltinCommand,
			Builtin: builtinFunc,
		}
	}

	// Check if it's an external command
	if path, found := commands.GetExecutablesPath(commandName); found {
		return &ResolvedCommand{
			Name: commandName,
			Args: args,
			Type: ExternalCommand,
			Path: path,
		}
	}

	// Command not found
	return &ResolvedCommand{
		Name: commandName,
		Args: args,
		Type: UnknownCommand,
	}
}
