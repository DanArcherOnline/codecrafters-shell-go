package commands

import (
	"fmt"
	"strings"
)

func (c *Commands) History(args []string) (string, error) {
	history := c.historyManager.GetHistory()
	var output strings.Builder

	for i, entry := range history {
		fmt.Fprintf(&output, "%d %s\n", i+1, entry)
	}

	return strings.TrimRight(output.String(), "\n"), nil
}
