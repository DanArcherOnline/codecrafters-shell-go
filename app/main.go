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

type Tokenizer struct {
	input         string
	parts         []string
	token         strings.Builder
	inSingleQuote bool
	inDoubleQuote bool
	inEscape      bool
}

func newTokenizer(input string) *Tokenizer {
	return &Tokenizer{
		input: input,
	}
}

func (t *Tokenizer) tokenize() []string {
	for _, char := range t.input {
		t.processChar(char)
	}
	t.commitToken()
	return t.parts
}

func (t *Tokenizer) processChar(char rune) {
	switch {
	case t.shouldToggleEscape(char):
		t.inEscape = !t.inEscape
	case t.inEscape:
		t.token.WriteRune(char)
		t.inEscape = false
	case t.shouldToggleQuote(char):
		t.token.WriteRune(char)
		t.toggleQuote(char)
	case t.isDelimiter(char):
		t.commitToken()
	default:
		t.token.WriteRune(char)
	}
}

func (t *Tokenizer) shouldToggleEscape(char rune) bool {
	return char == '\\' && !t.inEscape && !t.inSingleQuote && !t.inDoubleQuote
}

func (t *Tokenizer) shouldToggleQuote(char rune) bool {
	return (char == '\'' && !t.inDoubleQuote) || (char == '"' && !t.inSingleQuote)
}

func (t *Tokenizer) toggleQuote(char rune) {
	switch char {
	case '\'':
		t.inSingleQuote = !t.inSingleQuote
	case '"':
		t.inDoubleQuote = !t.inDoubleQuote
	}
}

func (t *Tokenizer) isDelimiter(char rune) bool {
	return char == ' ' && !t.inSingleQuote && !t.inDoubleQuote
}

func (t *Tokenizer) commitToken() {
	if t.token.Len() > 0 {
		t.parts = append(t.parts, t.token.String())
		t.token.Reset()
	}
}

type Expander struct{}

func newExpander() *Expander {
	return &Expander{}
}

func (e *Expander) expand(tokens []string) []string {
	expanded := make([]string, 0, len(tokens))
	for _, token := range tokens {
		expanded = append(expanded, e.expandToken(token))
	}
	return expanded
}

func (e *Expander) expandToken(token string) string {
	if len(token) == 0 {
		return token
	}

	var result strings.Builder
	i := 0

	for i < len(token) {
		if e.isQuoteChar(token[i]) {
			i = e.processQuotedSection(token, i, &result)
		} else {
			i = e.processUnquotedSection(token, i, &result)
		}
	}

	return result.String()
}

func (e *Expander) isQuoteChar(char byte) bool {
	return char == '\'' || char == '"'
}

func (e *Expander) processQuotedSection(token string, startIdx int, result *strings.Builder) int {
	quoteChar := token[startIdx]
	closeIdx := e.findClosingQuote(token, startIdx, quoteChar)

	if closeIdx == -1 {
		result.WriteByte(quoteChar)
		return startIdx + 1
	}

	content := token[startIdx+1 : closeIdx]

	if quoteChar == '\'' {
		result.WriteString(content)
	} else {
		result.WriteString(content)
	}

	return closeIdx + 1
}

func (e *Expander) processUnquotedSection(token string, startIdx int, result *strings.Builder) int {
	endIdx := e.findNextQuote(token, startIdx)
	unquotedPart := token[startIdx:endIdx]

	expandedPart := e.expandTilde(unquotedPart)
	result.WriteString(expandedPart)

	return endIdx
}

func (e *Expander) findClosingQuote(token string, startIdx int, quoteChar byte) int {
	for i := startIdx + 1; i < len(token); i++ {
		if token[i] == quoteChar {
			return i
		}
	}
	return -1
}

func (e *Expander) findNextQuote(token string, startIdx int) int {
	for i := startIdx; i < len(token); i++ {
		if e.isQuoteChar(token[i]) {
			return i
		}
	}
	return len(token)
}

func (e *Expander) expandTilde(token string) string {
	if len(token) == 0 || token[0] != '~' {
		return token
	}

	if token == "~" {
		return os.Getenv("HOME")
	}

	if len(token) > 1 && token[1] == '/' {
		return os.Getenv("HOME") + token[1:]
	}

	return token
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

	tokens := s.tokenize(input)
	if len(tokens) == 0 {
		return ""
	}

	expandedTokens := s.expandTokens(tokens)

	return s.executeCommand(expandedTokens)
}

func (s *Shell) print(output string) {
	if output != "" {
		fmt.Println(output)
	}
}

func (s *Shell) tokenize(input string) []string {
	t := newTokenizer(input)
	return t.tokenize()
}

func (s *Shell) expandTokens(tokens []string) []string {
	e := newExpander()
	return e.expand(tokens)
}

func (s *Shell) executeCommand(tokens []string) string {
	commandName := tokens[0]
	args := tokens[1:]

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
