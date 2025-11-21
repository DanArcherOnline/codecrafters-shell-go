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

	history := c.historyManager.GetHistory()

	var err error
	n := len(history)
	if len(args) > 0 {
		n, err = strconv.Atoi(args[0])
		if err != nil {
			return "", fmt.Errorf("history: n_commands arg is not an int: %s", args[0])
		}

		if n < 0 {
			return "", fmt.Errorf("history: n_commands arg is not positive: %s", args[0])
		}
	}

	var output strings.Builder

	for i := len(history) - n; i < len(history); i++ {
		fmt.Fprintf(&output, "    %d %s\n", i+1, history[i])
	}

	return strings.TrimRight(output.String(), "\n"), nil
}
