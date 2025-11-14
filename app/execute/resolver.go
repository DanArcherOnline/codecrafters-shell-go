package execute

import (
	"fmt"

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
	if len(tokens) == 0 {
		return &ResolvedCommand{
			Type:   UnknownCommand,
			StdOut: print.NewConsolePrinter(),
			StdErr: print.NewConsolePrinter(),
		}
	}

	commandName := tokens[0].Value()

	// Find the first redirection token index (excluding command name)
	firstRedirIndex := r.findFirstRedirect(tokens)

	// Split tokens into args and redirection tokens
	var args []string
	var redirectionTokens []Token

	// Determine upper bound for args extraction
	upperBound := len(tokens)
	if firstRedirIndex >= 0 {
		upperBound = firstRedirIndex
		redirectionTokens = tokens[firstRedirIndex:]
	}

	// Extract args (from index 1 to upperBound)
	for i := 1; i < upperBound; i++ {
		args = append(args, tokens[i].Value())
	}

	// Process redirection tokens to determine stdout and stderr printers
	stdOutStrategy, stdErrStrategy, err := r.processRedirections(redirectionTokens)
	if err != nil {
		// On error, default to console printers
		stdOutStrategy = print.NewConsolePrinter()
		stdErrStrategy = print.NewConsolePrinter()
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

func (*Resolver) findFirstRedirect(tokens []Token) int {
	firstRedirIndex := -1
	for i := 1; i < len(tokens); i++ {
		if tokens[i].Type == OutputRedirection || tokens[i].Type == ErrRedirection || tokens[i].Type == OutputAppend || tokens[i].Type == ErrAppend {
			firstRedirIndex = i
			break
		}
	}
	return firstRedirIndex
}

// processRedirections processes redirection tokens to determine stdout and stderr printers
// Redirection tokens should always come in pairs: redirection operator + file path
// Returns stdout printer, stderr printer, and error if invalid pair found
func (r *Resolver) processRedirections(redirectionTokens []Token) (print.StdPrinter, print.StdPrinter, error) {
	var stdOutPrinter print.StdPrinter = print.NewConsolePrinter()
	var stdErrPrinter print.StdPrinter = print.NewConsolePrinter()

	// Loop through tokens in pairs (redirection operator + file path)
	for i := 0; i < len(redirectionTokens); i += 2 {
		// Check if we have a complete pair
		if i+1 >= len(redirectionTokens) {
			return nil, nil, fmt.Errorf("redirection operator '%s' missing file path", redirectionTokens[i].Value())
		}

		redirToken := redirectionTokens[i]
		filePathToken := redirectionTokens[i+1]

		// Verify the first token is a redirection operator
		if redirToken.Type != OutputRedirection && redirToken.Type != ErrRedirection && redirToken.Type != OutputAppend && redirToken.Type != ErrAppend {
			return nil, nil, fmt.Errorf("expected redirection operator, got token: %s", redirToken.Value())
		}

		filePath := filePathToken.Value()

		switch redirToken.Type {
		case OutputRedirection:
			stdOutPrinter = print.NewFilePrinter(filePath, false)
		case ErrRedirection:
			stdErrPrinter = print.NewFilePrinter(filePath, false)
		case OutputAppend:
			stdOutPrinter = print.NewFilePrinter(filePath, true)
		case ErrAppend:
			stdErrPrinter = print.NewFilePrinter(filePath, true)
		}
	}

	return stdOutPrinter, stdErrPrinter, nil
}
