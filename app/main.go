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
	reader, err := read.NewReader(cmds)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing reader:", err)
		os.Exit(1)
	}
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
