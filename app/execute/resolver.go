package execute

import (
	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/print"
)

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
	StdOut  print.StdPrinter
	StdErr  print.StdPrinter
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
func (r *Resolver) Resolve(tokens []Token) *ResolvedCommand {
	stdOutStrategy, stdoutRedirectionIndex := r.detectPrintStrategy(tokens)
	stdErrStrategy := print.NewConsolePrinter()

	if len(tokens) == 0 {
		return &ResolvedCommand{
			Type:   UnknownCommand,
			StdOut: stdOutStrategy,
			StdErr: stdErrStrategy,
		}
	}

	commandName := tokens[0].Value()
	args := make([]string, 0)

	for i := 1; i < len(tokens); i++ {
		//TODO: Refactor for readability
		// Skip the redirection token and file token
		if stdoutRedirectionIndex >= 0 && (i == stdoutRedirectionIndex || i == stdoutRedirectionIndex+1) {
			continue
		}
		args = append(args, tokens[i].Value())
	}

	if builtinFunc, exists := r.commands.Get(commandName); exists {
		return &ResolvedCommand{
			Name:    commandName,
			Args:    args,
			Type:    BuiltinCommand,
			Builtin: builtinFunc,
			StdOut:  stdOutStrategy,
			StdErr:  stdErrStrategy,
		}
	}

	if path, found := commands.GetExecutablesPath(commandName); found {
		return &ResolvedCommand{
			Name:   commandName,
			Args:   args,
			Type:   ExternalCommand,
			Path:   path,
			StdOut: stdOutStrategy,
			StdErr: stdErrStrategy,
		}
	}

	return &ResolvedCommand{
		Name:   commandName,
		Args:   args,
		Type:   UnknownCommand,
		StdOut: stdOutStrategy,
		StdErr: stdErrStrategy,
	}
}

// TODO: Refactor for readability.
// detectPrintStrategy checks for output redirection tokens and returns the appropriate print strategy
// Returns the print strategy and the index of the OutputRedirection token (-1 if not found)
func (r *Resolver) detectPrintStrategy(tokens []Token) (print.StdPrinter, int) {
	for i, token := range tokens {
		if token.Type == StdOutRedirection {
			// Check if there is exactly 1 token after the OutputRedirection token
			if i+1 < len(tokens) && i+2 >= len(tokens) {
				// Get the expanded file path from the next token
				filePath := tokens[i+1].Value()
				// Return FilePrinter with the file path and the redirection index
				return print.NewFilePrinter(filePath), i
			}
		}
	}
	// Default to ConsolePrinter
	return print.NewConsolePrinter(), -1
}
