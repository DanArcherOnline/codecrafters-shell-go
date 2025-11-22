package commands

import "github.com/codecrafters-io/shell-starter-go/app/files"

// Command defines the interface for builtin commands
type Command interface {
	Execute(args []string) (out string, err error)
}

// HistoryProvider defines the interface for accessing command history
type HistoryProvider interface {
	GetHistory() []string
	LoadHistory(history []string)
	SaveHistory(history []string)
	AppendHistory(history []string)
	LoadHistoryFromFile(filePath string) error
	SaveHistoryToFile(filePath string) error
	AppendHistoryToFile(filePath string) error
}

// Commands manages the builtin command registry
type Commands struct {
	registry       map[string]Command
	historyManager HistoryProvider
	fileService    *files.FileService
}

// NewCommands creates a new commands registry with all builtins registered
func NewCommands(historyManager HistoryProvider, fileService *files.FileService, onExit func()) *Commands {
	c := &Commands{
		registry:       make(map[string]Command),
		historyManager: historyManager,
		fileService:    fileService,
	}
	c.registerBuiltins(onExit)
	return c
}

func (c *Commands) registerBuiltins(onExit func()) {
	c.registry["exit"] = &ExitCommand{onExit: onExit}
	c.registry["echo"] = &EchoCommand{}
	c.registry["type"] = &TypeCommand{commands: c, fileService: c.fileService}
	c.registry["pwd"] = &PwdCommand{}
	c.registry["cd"] = &CdCommand{fileService: c.fileService}
	c.registry["history"] = &HistoryCommand{
		commands: c,
	}
}

// Get retrieves a builtin command by name
func (c *Commands) Get(name string) (Command, bool) {
	cmd, exists := c.registry[name]
	return cmd, exists
}

// Exists checks if a command is a builtin
func (c *Commands) Exists(name string) bool {
	_, exists := c.registry[name]
	return exists
}

// GetAll returns a list of all builtin command names
func (c *Commands) GetAll() []string {
	names := make([]string, 0, len(c.registry))
	for name := range c.registry {
		names = append(names, name)
	}
	return names
}
