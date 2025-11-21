package commands

// CommandFunc is the signature for builtin command functions
type CommandFunc func(args []string) (out string, err error)

// HistoryProvider defines the interface for accessing command history
type HistoryProvider interface {
	GetHistory() []string
	LoadHistory(history []string)
	SaveCommand(history string)
	SaveHistory(history []string)
}

// Commands manages the builtin command registry
type Commands struct {
	registry       map[string]CommandFunc
	historyManager HistoryProvider
}

// NewCommands creates a new commands registry with all builtins registered
func NewCommands(historyManager HistoryProvider) *Commands {
	c := &Commands{
		registry:       make(map[string]CommandFunc),
		historyManager: historyManager,
	}
	c.registerBuiltins()
	return c
}

func (c *Commands) registerBuiltins() {
	c.registry["exit"] = c.Exit
	c.registry["echo"] = c.Echo
	c.registry["type"] = c.Type
	c.registry["pwd"] = c.Pwd
	c.registry["cd"] = c.Cd
	c.registry["history"] = c.History
}

// Get retrieves a builtin command by name
func (c *Commands) Get(name string) (CommandFunc, bool) {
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
