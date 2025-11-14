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
	if output == "" {
		return nil
	}
	fmt.Println(strings.TrimRight(output, "\n"))
	return nil
}

// FilePrinter implements PrintStrategy for file output
type FilePrinter struct {
	filePath string
	append   bool
}

// NewFilePrinter creates a new FilePrinter with the specified file path
// If append is true, content will be appended to the file; otherwise, it will overwrite existing content
func NewFilePrinter(filePath string, append bool) *FilePrinter {
	return &FilePrinter{
		filePath: filePath,
		append:   append,
	}
}

// Print writes output to the configured file
func (f *FilePrinter) Print(output string) error {
	// Create directory path if it doesn't exist
	dir := filepath.Dir(f.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Determine file open flags based on append setting
	flags := os.O_CREATE | os.O_WRONLY
	if f.append {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}

	file, err := os.OpenFile(f.filePath, flags, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", f.filePath, err)
	}
	defer file.Close()

	// Trim trailing newlines to avoid extra empty lines
	trimmedOutput := strings.TrimRight(output, "\n")

	if f.append && trimmedOutput != "" {
		fileInfo, err := os.Stat(f.filePath)
		if err == nil && fileInfo.Size() > 0 {
			// File exists and has content, prepend newline
			trimmedOutput = "\n" + trimmedOutput
		}
	}

	_, err = file.WriteString(trimmedOutput)
	if err != nil {
		return fmt.Errorf("failed to write to file %s: %w", f.filePath, err)
	}

	return nil
}
