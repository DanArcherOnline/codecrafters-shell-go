package print

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// StdPrinter defines the interface for different printing strategies
type StdPrinter interface {
	Print(output string) error
}

// Printer orchestrates the PRINT phase of REPL
// Sub-phases: Format → Output
type Printer struct {
	strategy StdPrinter
}

// NewPrinter creates a new printer with a specified output strategy
func NewPrinter(outputStrategy StdPrinter) *Printer {
	return &Printer{
		strategy: outputStrategy,
	}
}

// Print executes the complete PRINT phase using the configured strategy
func (p *Printer) Print(output string) {
	// Skip empty output
	if output == "" {
		return
	}

	if err := p.strategy.Print(output); err != nil {
		fmt.Fprintf(os.Stderr, "Error printing: %v\n", err)
	}
}

// ConsolePrinter implements PrintStrategy for console output
type ConsolePrinter struct{}

// NewConsolePrinter creates a new ConsolePrinter
func NewConsolePrinter() *ConsolePrinter {
	return &ConsolePrinter{}
}

// Print outputs to console using fmt.Println
func (c *ConsolePrinter) Print(output string) error {
	fmt.Println(strings.TrimRight(output, "\n"))
	return nil
}

// FilePrinter implements PrintStrategy for file output
type FilePrinter struct {
	filePath string
}

// NewFilePrinter creates a new FilePrinter with the specified file path
func NewFilePrinter(filePath string) *FilePrinter {
	return &FilePrinter{
		filePath: filePath,
	}
}

// Print writes output to the configured file
func (f *FilePrinter) Print(output string) error {
	// Create directory path if it doesn't exist
	dir := filepath.Dir(f.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	file, err := os.OpenFile(f.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", f.filePath, err)
	}
	defer file.Close()

	// Trim trailing newlines to avoid extra empty lines
	trimmedOutput := strings.TrimRight(output, "\n")
	_, err = file.WriteString(trimmedOutput)
	if err != nil {
		return fmt.Errorf("failed to write to file %s: %w", f.filePath, err)
	}

	return nil
}
