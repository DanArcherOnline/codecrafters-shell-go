package commands

import "fmt"

// Type describes the type of a command (builtin or external)
func (c *Commands) Type(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}

	commandName := args[0]

	if c.Exists(commandName) {
		return fmt.Sprintf("%s is a shell builtin", commandName), nil
	}

	if execPath, found := GetExecutablesPath(commandName); found {
		return fmt.Sprintf("%s is %s", commandName, execPath), nil
	}

	return fmt.Sprintf("%s: not found", commandName), nil
}
