package execute

import (
	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

// Executor orchestrates the EXECUTE phase of REPL
// Pipeline: Tokenize → Parse → Expand → Resolve → Run
type Executor struct {
	lexer              *Lexer
	parser             *Parser
	expander           *Expander
	commandLookup      *CommandLookup
	redirectionHandler *RedirectionHandler
	processManager     *ProcessManager
	commands           *commands.Commands
}

// NewExecutor creates a new executor for the EXECUTE phase.
func NewExecutor(
	lexer *Lexer,
	parser *Parser,
	expander *Expander,
	commandLookup *CommandLookup,
	redirectionHandler *RedirectionHandler,
	processManager *ProcessManager,
	cmds *commands.Commands,
) *Executor {
	return &Executor{
		lexer:              lexer,
		parser:             parser,
		expander:           expander,
		commandLookup:      commandLookup,
		redirectionHandler: redirectionHandler,
		processManager:     processManager,
		commands:           cmds,
	}
}

// Execute runs the complete EXECUTE phase pipeline.
func (e *Executor) Execute(input string) *CommandFailure {
	// Step 1: Tokenization - Parse input into structured tokens
	tokens := e.lexer.Tokenize(input)
	if len(tokens) == 0 {
		return nil
	}

	// Step 2: Parsing - Create CommandNode AST from tokens
	ast, err := e.parser.Parse(tokens)
	if err != nil {
		return &CommandFailure{
			Message: err.Error(),
		}
	}

	// Step 3: Expansion - Expand tildes
	e.expander.Expand(ast)

	// Step 4: Command Lookup - Determine the type of command and its path
	e.commandLookup.DetermineCommandType(ast)

	executable, err := e.redirectionHandler.HandleRedirections(ast, e.commands)
	if err != nil {
		return &CommandFailure{
			Message: err.Error(),
		}
	}

	return e.processManager.exec(executable)

}
