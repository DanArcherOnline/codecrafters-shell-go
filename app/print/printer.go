package print

import "fmt"

// Printer orchestrates the PRINT phase of REPL
// Sub-phases: Format → Output
type Printer struct{}

// NewPrinter creates a new printer for the PRINT phase
func NewPrinter() *Printer {
	return &Printer{}
}

// Print executes the complete PRINT phase
func (p *Printer) Print(output string) {
	// Skip empty output
	if output == "" {
		return
	}

	fmt.Println(output)
}
