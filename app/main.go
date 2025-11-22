package main

import (
	"fmt"
	"io"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/di"
)

func main() {
	di, err := di.NewDependencyInjectionContainer()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer di.Close()
	defer di.Lifecycle.OnExit()

	di.Lifecycle.OnEnter()

	for {
		// Phase 1: READ
		input, err := di.Reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		// Phase 2: EXECUTE
		failure := di.Executor.Execute(input)

		// Phase 3: PRINT (Command Failure)
		if failure != nil {
			di.Printer.Print(failure.Message)
		}
	}
}
