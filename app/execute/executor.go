package execute

import (
	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

// Executor orchestrates the EXECUTE phase of REPL
// Pipeline: Tokenize → Expand → Resolve → Run
type Executor struct {
	expander *Expander
	resolver *Resolver
	runner   *Runner
}

// NewExecutor creates a new executor for the EXECUTE phase.
func NewExecutor() *Executor {
	return &Executor{
		expander: NewExpander(),
		resolver: NewResolver(commands.NewCommands()),
		runner:   NewRunner(),
	}
}

// Execute runs the complete EXECUTE phase pipeline.
func (e *Executor) Execute(input string) string {
	// Step 1: Tokenization - Parse input into structured tokens
	tokens := e.tokenize(input)
	if len(tokens) == 0 {
		return ""
	}

	// Step 2: Expansion - Process quotes, tildes, and variables
	expandedTokens := e.expander.Expand(tokens)

	// Step 3: Resolution - Determine command type and location
	resolvedCommand := e.resolver.Resolve(expandedTokens)

	// Step 4: Execution - Run the command and capture output
	output := e.runner.Run(resolvedCommand)

	return output
}

func (e *Executor) tokenize(input string) []Token {
	tokenizer := NewTokenizer(input)
	return tokenizer.Tokenize()
}
