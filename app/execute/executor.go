package execute

import (
	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/print"
)

// ExecutionResult contains the output and print strategy from command execution
type ExecutionResult struct {
	Output        string
	StdOutPrinter print.StdPrinter
	StdErr        string
	StdErrPrinter print.StdPrinter
}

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
func (e *Executor) Execute(input string) *ExecutionResult {
	// Step 1: Tokenization - Parse input into structured tokens
	tokens := e.tokenize(input)
	if len(tokens) == 0 {
		return &ExecutionResult{
			Output:        "",
			StdOutPrinter: print.NewConsolePrinter(),
			StdErr:        "",
			StdErrPrinter: print.NewConsolePrinter(),
		}
	}

	// Step 2: Expansion - Process quotes, tildes, and variables
	tokens = e.expander.Expand(tokens)

	// Step 3: Resolution - Determine command type and location
	resolvedCommand := e.resolver.Resolve(tokens)

	// Step 4: Execution - Run the command and capture output
	runResult := e.runner.Run(resolvedCommand)

	return &ExecutionResult{
		Output:        runResult.StdOut,
		StdOutPrinter: resolvedCommand.StdOut,
		StdErr:        runResult.StdErr,
		StdErrPrinter: resolvedCommand.StdErr,
	}
}

func (e *Executor) tokenize(input string) []Token {
	tokenizer := NewTokenizer(input)
	return tokenizer.Tokenize()
}
