package main

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/execute"
	"github.com/codecrafters-io/shell-starter-go/app/print"
	"github.com/codecrafters-io/shell-starter-go/app/read"
)

func main() {
	reader := read.NewReader()
	executor := execute.NewExecutor()
	printer := print.NewPrinter()

	// REPL: Read → Execute → Print Loop
	for {
		// Phase 1: READ
		input, err := reader.Read()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		// Phase 2: EXECUTE
		failure := executor.Execute(input)

		// Phase 3: PRINT
		if failure != nil {
			printer.Print(failure.Message)
		}
	}
}
