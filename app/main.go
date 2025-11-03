package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type CommandFunc func([]string) (string, error)

type Shell struct {
	builtins map[string]CommandFunc
	reader   *bufio.Reader
}

func NewShell() *Shell {
	s := &Shell{
		reader: bufio.NewReader(os.Stdin),
	}
	s.initBuiltins()
	return s
}

func (s *Shell) initBuiltins() {
	s.builtins = map[string]CommandFunc{
		"exit": s.exitCommand,
		"echo": s.echoCommand,
		"type": s.typeCommand,
		"pwd":  s.pwdCommand,
		"cd":   s.cdCommand,
	}
}

func (s *Shell) REPL() {
	for {
		input := s.read()
		if input == "" {
			continue
		}

		output := s.eval(input)
		s.print(output)
	}
}

func (s *Shell) read() string {
	fmt.Fprint(os.Stdout, "$ ")

	input, err := s.reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}
	return strings.TrimSpace(input)
}

func (s *Shell) eval(input string) string {
	parts := s.parseCommand(input)
	if len(parts) == 0 {
		return ""
	}

	commandName := parts[0]
	args := parts[1:]

	if builtinFunc, exists := s.builtins[commandName]; exists {
		output, err := builtinFunc(args)
		if err != nil {
			return err.Error()
		}
		return output
	}

	if output, ok := s.executeExternalCommand(commandName, args); ok {
		return output
	}

	return fmt.Sprintf("%s: command not found", commandName)
}

func (s *Shell) print(output string) {
	if output != "" {
		fmt.Println(output)
	}
}

func (s *Shell) parseCommand(input string) []string {
	var parts []string
	var current strings.Builder
	inQuote := false

	for _, char := range input {
		if char == '\'' {
			// Toggle quote mode, don't add the quote itself
			inQuote = !inQuote
		} else if char == ' ' && !inQuote {
			// Space outside quotes = word boundary
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		} else {
			// Everything else gets added to current word
			current.WriteRune(char)
		}
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	// Expand tilde
	homeDir := os.Getenv("HOME")
	for i, part := range parts {
		if part == "~" {
			parts[i] = homeDir
		}
	}

	return parts
}

func (s *Shell) executeExternalCommand(commandName string, args []string) (string, bool) {
	_, found := findExecutablePath(commandName)
	if !found {
		return "", false
	}

	cmd := exec.Command(commandName, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Sprintf("Error executing %s: %v", commandName, err), true
	}

	return "", true
}

func (s *Shell) exitCommand(args []string) (string, error) {
	exitCode := 0

	if len(args) > 0 {
		code, err := strconv.Atoi(args[0])
		if err != nil || (code != 0 && code != 1) {
			return "", fmt.Errorf("exit: invalid exit code: %s", args[0])
		}
		exitCode = code
	}

	os.Exit(exitCode)
	return "", nil
}

func (s *Shell) echoCommand(args []string) (string, error) {
	output := strings.Join(args, " ")
	return output, nil
}

// typeCommand handles the 'type' command
func (s *Shell) typeCommand(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}

	commandName := args[0]

	if _, exists := s.builtins[commandName]; exists {
		return fmt.Sprintf("%s is a shell builtin", commandName), nil
	}

	if execPath, found := findExecutablePath(commandName); found {
		return fmt.Sprintf("%s is %s", commandName, execPath), nil
	}

	return fmt.Sprintf("%s: not found", commandName), nil
}

func (s *Shell) pwdCommand(args []string) (string, error) {
	if len(args) > 0 {
		return "", fmt.Errorf("pwd: too many arguments")
	}

	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("pwd: %v", err)
	}

	return dir, nil
}

func (s *Shell) cdCommand(args []string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("cd: missing directory argument")
	}

	if len(args) > 1 {
		return "", fmt.Errorf("cd: too many arguments")
	}

	targetPath := args[0]

	// Validate path exists and is a directory
	info, err := os.Stat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("cd: %s: No such file or directory", targetPath)
		}
		return "", fmt.Errorf("cd: %s: %v", targetPath, err)
	}

	if !info.IsDir() {
		return "", fmt.Errorf("cd: %s: Not a directory", targetPath)
	}

	// Change directory
	if err := os.Chdir(targetPath); err != nil {
		return "", fmt.Errorf("cd: %s: %v", targetPath, err)
	}

	return "", nil
}

func findExecutablePath(commandName string) (string, bool) {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	for _, dir := range pathDirs {
		fullPath := filepath.Join(dir, commandName)
		if isExecutable(fullPath) {
			return fullPath, true
		}
	}

	return "", false
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}

func main() {
	shell := NewShell()
	shell.REPL()
}
