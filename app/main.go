package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/execute"
	"github.com/codecrafters-io/shell-starter-go/app/lifecycle"
	"github.com/codecrafters-io/shell-starter-go/app/print"
	"github.com/codecrafters-io/shell-starter-go/app/read"
)

func main() {
	historyManager := read.NewHistoryManager()
	lifecycle := lifecycle.NewLifeCycle(historyManager)
	//TODO: refactor lifecycle.OnExit DI
	cmds := commands.NewCommands(historyManager, lifecycle.OnExit)

	rl, err := read.NewReadline()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing readline:", err)
		os.Exit(1)
	}

	completer := read.NewAutoCompleter(cmds, rl)
	reader := read.NewReader(rl, completer, historyManager)
	defer reader.Close()
	defer lifecycle.OnExit()

	lexer := execute.NewLexer()
	parser := execute.NewParser()
	expander := execute.NewExpander()
	commandLookup := execute.NewCommandLookup(cmds)
	redirectionHandler := execute.NewRedirectionHandler()
	processManager := execute.NewProcessManager()
	executor := execute.NewExecutor(lexer, parser, expander, commandLookup, redirectionHandler, processManager, cmds)
	printer := print.NewPrinter()

	lifecycle.OnEnter()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		lifecycle.OnExit()
		os.Exit(128 + int(sig.(syscall.Signal)))
	}()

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
