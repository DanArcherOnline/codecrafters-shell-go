package print

import (
	"fmt"
	"os"
)

// Printer orchestrates the PRINT phase of REPL
// Sub-phases: Format → Output
type Printer struct{}

// NewPrinter creates a new printer with a specified output strategy
func NewPrinter() *Printer {
	return &Printer{}
}

// Print writes any command failure and prints the prompt
func (p *Printer) Print(output string) {
	fmt.Fprintln(os.Stdout, output)
}
