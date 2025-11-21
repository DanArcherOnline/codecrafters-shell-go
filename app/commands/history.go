package commands

import (
	"fmt"
	"strconv"
	"strings"
)

func (c *Commands) History(args []string) (string, error) {
	if len(args) > 1 {
		return "", fmt.Errorf("history: too many arguments")
	}

	n, err := strconv.Atoi(args[0])
	if err != nil {
		return "", fmt.Errorf("history: n_commands arg is not an int: %s", args[0])
	}

	if n < 0 {
		return "", fmt.Errorf("history: n_commands arg is not positive: %s", args[0])
	}

	history := c.historyManager.GetHistory()
	var output strings.Builder

	if n > 0 {
		history = history[len(history)-n:]
	}

	for i, entry := range history {
		fmt.Fprintf(&output, "%d %s\n", i+1, entry)
	}

	return strings.TrimRight(output.String(), "\n"), nil
}
