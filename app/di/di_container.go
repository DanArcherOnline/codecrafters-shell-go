package di

import (
	"fmt"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/execute"
	"github.com/codecrafters-io/shell-starter-go/app/files"
	"github.com/codecrafters-io/shell-starter-go/app/lifecycle"
	"github.com/codecrafters-io/shell-starter-go/app/print"
	"github.com/codecrafters-io/shell-starter-go/app/read"
)

type DependencyInjectionContainer struct {
	HistoryManager     *read.HistoryManager
	Lifecycle          *lifecycle.LifeCycle
	Commands           *commands.BuiltInCommandRegistry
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

func NewDependencyInjectionContainer() (*DependencyInjectionContainer, error) {
	di := &DependencyInjectionContainer{}

	fileService := files.NewFileService()
	di.HistoryManager = read.NewHistoryManager(fileService)
	di.Lifecycle = lifecycle.NewLifeCycle(di.HistoryManager, fileService)
	di.Commands = commands.NewBuiltInCommandRegistry(di.HistoryManager, fileService, di.Lifecycle.OnExit)

	rl, err := read.NewReadline()
	if err != nil {
		return nil, fmt.Errorf("error initializing readline: %w", err)
	}
	di.Readline = rl

	di.Completer = read.NewAutoCompleter(di.Commands, di.Readline, fileService)
	di.Reader = read.NewReader(di.Readline, di.Completer, di.HistoryManager)

	di.Lexer = execute.NewLexer()
	di.Parser = execute.NewParser()
	di.Expander = execute.NewExpander()
	di.CommandLookup = execute.NewCommandLookup(di.Commands, fileService)

	redirectionConfigurator := execute.NewRedirectionConfigurator(fileService)
	commandFactory := execute.NewCommandFactory(di.Commands)
	di.RedirectionHandler = execute.NewRedirectionHandler(redirectionConfigurator, commandFactory)

	di.ProcessManager = execute.NewProcessManager()
	di.Executor = execute.NewExecutor(
		di.Lexer,
		di.Parser,
		di.Expander,
		di.CommandLookup,
		di.RedirectionHandler,
		di.ProcessManager,
		di.Commands,
	)
	di.Printer = print.NewPrinter()

	return di, nil
}

func (di *DependencyInjectionContainer) Close() error {
	if di.Reader != nil {
		return di.Reader.Close()
	}
	return nil
}
