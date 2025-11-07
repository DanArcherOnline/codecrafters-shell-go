package read

import (
	"bufio"
	"strings"
)

// Input handles capturing and processing user input
type Input struct {
	scanner *bufio.Reader
}

// NewInput creates a new input handler
func NewInput(scanner *bufio.Reader) *Input {
	return &Input{
		scanner: scanner,
	}
}

// Capture reads and processes a line of input
func (i *Input) Capture() (string, error) {
	line, err := i.scanner.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

