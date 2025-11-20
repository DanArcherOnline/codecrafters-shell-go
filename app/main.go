package main

import (
	"fmt"
	"io"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/execute"
	"github.com/codecrafters-io/shell-starter-go/app/print"
	"github.com/codecrafters-io/shell-starter-go/app/read"
)

func main() {
	cmds := commands.NewCommands()

	rl, err := read.NewReadline()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing readline:", err)
		os.Exit(1)
	}

	completer := read.NewAutoCompleter(cmds, rl)
	reader := read.NewReader(rl, completer)
	defer reader.Close()

	executor := execute.NewExecutor()
	printer := print.NewPrinter()

	// REPL: Read → Execute → Print Loop
	for {
		// Phase 1: READ
		input, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		// Phase 2: EXECUTE
		failure := executor.Execute(input)

		// Phase 3: PRINT (Command Failure)
		if failure != nil {
			printer.Print(failure.Message)
		}
	}
}
