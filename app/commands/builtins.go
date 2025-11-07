package commands

import (
	"os"
	"path/filepath"
	"strings"
)

// CommandFunc is the signature for builtin command functions
type CommandFunc func([]string) (string, error)

// Commands manages the builtin command registry
type Commands struct {
	registry map[string]CommandFunc
}

// NewCommands creates a new commands registry with all builtins registered
func NewCommands() *Commands {
	c := &Commands{
		registry: make(map[string]CommandFunc),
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

// GetExecutablesPath checks if a command exists as an external executable.
// Returns the executables path, along with a boolean indicating if the command was found.
func GetExecutablesPath(name string) (string, bool) {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	for _, dir := range pathDirs {
		fullPath := filepath.Join(dir, name)
		if isExecutable(fullPath) {
			return fullPath, true
		}
	}

	return "", false
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}
