package commands

import "strings"

// Echo prints arguments separated by spaces
func (c *Commands) Echo(args []string) (string, error) {
	output := strings.Join(args, " ")
	return output, nil
}

