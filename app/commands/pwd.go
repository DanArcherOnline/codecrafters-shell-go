package commands

import (
	"fmt"
	"os"
)

// Pwd prints the current working directory
func (c *Commands) Pwd(args []string) (string, error) {
	if len(args) > 0 {
		return "", fmt.Errorf("pwd: too many arguments")
	}

	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("pwd: %v", err)
	}

	return dir, nil
}

