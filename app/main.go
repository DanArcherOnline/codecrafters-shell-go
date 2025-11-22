package main

import (
	"fmt"
	"io"
	"os"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/execute"
	"github.com/codecrafters-io/shell-starter-go/app/files"
	"github.com/codecrafters-io/shell-starter-go/app/lifecycle"
	"github.com/codecrafters-io/shell-starter-go/app/print"
	"github.com/codecrafters-io/shell-starter-go/app/read"
)

type Container struct {
	HistoryManager     *read.HistoryManager
	Lifecycle          *lifecycle.LifeCycle
	Commands           *commands.Commands
	Readline           *readline.Instance
	Completer          readline.AutoCompleter
	Reader             *read.Reader
	Lexer              *execute.Lexer
	Parser             *execute.Parser
	Expander           *execute.Expander
	CommandLookup      *execute.CommandLookup
	RedirectionHandler *execute.RedirectionHandler
	ProcessManager     *execute.ProcessManager
	Executor           *execute.Executor
	Printer            *print.Printer
}

func NewContainer() (*Container, error) {
	c := &Container{}

	fileService := files.NewFileService()
	c.HistoryManager = read.NewHistoryManager(fileService)
	c.Lifecycle = lifecycle.NewLifeCycle(c.HistoryManager, fileService)
	c.Commands = commands.NewCommands(c.HistoryManager, fileService, c.Lifecycle.OnExit)

	rl, err := read.NewReadline()
	if err != nil {
		return nil, fmt.Errorf("error initializing readline: %w", err)
	}
	c.Readline = rl

	c.Completer = read.NewAutoCompleter(c.Commands, c.Readline, fileService)
	c.Reader = read.NewReader(c.Readline, c.Completer, c.HistoryManager)

	c.Lexer = execute.NewLexer()
	c.Parser = execute.NewParser()
	c.Expander = execute.NewExpander()
	c.CommandLookup = execute.NewCommandLookup(c.Commands, fileService)
	c.RedirectionHandler = execute.NewRedirectionHandler(fileService)
	c.ProcessManager = execute.NewProcessManager()
	c.Executor = execute.NewExecutor(
		c.Lexer,
		c.Parser,
		c.Expander,
		c.CommandLookup,
		c.RedirectionHandler,
		c.ProcessManager,
		c.Commands,
	)
	c.Printer = print.NewPrinter()

	return c, nil
}

func (c *Container) Close() error {
	if c.Reader != nil {
		return c.Reader.Close()
	}
	return nil
}

func main() {
	container, err := NewContainer()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer container.Close()
	defer container.Lifecycle.OnExit()

	container.Lifecycle.OnEnter()

	for {
		// Phase 1: READ
		input, err := container.Reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		// Phase 2: EXECUTE
		failure := container.Executor.Execute(input)

		// Phase 3: PRINT (Command Failure)
		if failure != nil {
			container.Printer.Print(failure.Message)
		}
	}
}
