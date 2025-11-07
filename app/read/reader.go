package read

import (
	"bufio"
	"fmt"
	"os"
)

// Reader orchestrates the READ phase of REPL
type Reader struct {
	input *Input
}

// NewReader creates a new reader for the READ phase
func NewReader() *Reader {
	return &Reader{
		input: NewInput(bufio.NewReader(os.Stdin)),
	}
}

// Read executes the complete READ phase
func (r *Reader) Read() (string, error) {
	fmt.Fprint(os.Stdout, "$ ")
	return r.input.Capture()
}
