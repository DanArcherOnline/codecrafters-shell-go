package commands

// Command defines the interface for builtin commands
type Command interface {
	Execute(args []string) (out string, err error)
}

// HistoryProvider defines the interface for accessing command history
type HistoryProvider interface {
	GetHistory() []string
	LoadHistory(history []string)
	SaveCommand(history string)
	SaveHistory(history []string)
	AppendHistory(history []string)
}

// Commands manages the builtin command registry
type Commands struct {
	registry       map[string]Command
	historyManager HistoryProvider
}

// NewCommands creates a new commands registry with all builtins registered
func NewCommands(historyManager HistoryProvider, onExit func()) *Commands {
	c := &Commands{
		registry:       make(map[string]Command),
		historyManager: historyManager,
	}
	c.registerBuiltins(onExit)
	return c
}

func (c *Commands) registerBuiltins(onExit func()) {
	c.registry["exit"] = &ExitCommand{onExit: onExit}
	c.registry["echo"] = &EchoCommand{}
	c.registry["type"] = &TypeCommand{commands: c}
	c.registry["pwd"] = &PwdCommand{}
	c.registry["cd"] = &CdCommand{}
	c.registry["history"] = &HistoryCommand{
		commands:          c,
		lastAppendedIndex: make(map[string]int),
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
