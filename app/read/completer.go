package read

import (
	"fmt"
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/files"
)

// AutoCompleter handles tab completion for builtin and external commands
type AutoCompleter struct {
	cache      *AutoCompleterCache
	lastPrefix string
	rl         *readline.Instance
}

// NewReadline creates a readline instance with default configuration
func NewReadline() (*readline.Instance, error) {
	return readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
}

// NewAutoCompleter creates a new autocompleter with access to builtin commands
func NewAutoCompleter(cmds *commands.BuiltInCommandRegistry, rl *readline.Instance, fileService *files.FileService) *AutoCompleter {
	return &AutoCompleter{
		cache: NewAutoCompleterCache(cmds, fileService),
		rl:    rl,
	}
}

// Do is called by readline when Tab is pressed
func (ac *AutoCompleter) Do(line []rune, cursorPosition int) ([][]rune, int) {
	wordStart := ac.findWordStart(cursorPosition, line)

	if !ac.isFirstWord(line, wordStart) {
		ac.resetPrefixState()
		return [][]rune{}, 0
	}

	prefix := string(line[wordStart:cursorPosition])
	matches := ac.cache.FindMatches(prefix)

	return ac.handleCompletion(prefix, matches)
}

func (ac *AutoCompleter) handleCompletion(prefix string, matches []string) ([][]rune, int) {
	if len(matches) == 0 {
		ac.beep()
		ac.resetPrefixState()
		return [][]rune{}, len(prefix)
	}

	if len(matches) == 1 {
		ac.resetPrefixState()
		return ac.createCompletionSuffix(matches[0], prefix, true), len(prefix)
	}

	return ac.handleMultipleMatches(prefix, matches)
}

func (ac *AutoCompleter) handleMultipleMatches(prefix string, matches []string) ([][]rune, int) {
	if prefix == "" {
		ac.beep()
		ac.resetPrefixState()
		return [][]rune{}, 0
	}

	longestPrefix := ac.cache.FindLongestCommonPrefix(prefix)

	if ac.canCompleteToLongestPrefix(longestPrefix, prefix) {
		ac.resetPrefixState()
		return ac.createCompletionSuffix(longestPrefix, prefix, false), len(prefix)
	}

	return ac.handleNoCompletionPossible(prefix, matches)
}

func (ac *AutoCompleter) canCompleteToLongestPrefix(longestPrefix, currentPrefix string) bool {
	return len(longestPrefix) > len(currentPrefix)
}

func (ac *AutoCompleter) handleNoCompletionPossible(prefix string, matches []string) ([][]rune, int) {
	if prefix != ac.lastPrefix {
		ac.beep()
		ac.lastPrefix = prefix
		return [][]rune{}, len(prefix)
	}

	ac.displaySuggestions(matches)
	ac.rl.Refresh()
	ac.resetPrefixState()
	return [][]rune{}, len(prefix)
}

func (ac *AutoCompleter) createCompletionSuffix(match string, prefix string, addSpace bool) [][]rune {
	suffix := match[len(prefix):]
	if addSpace {
		suffix += " "
	}
	return [][]rune{[]rune(suffix)}
}

func (ac *AutoCompleter) resetPrefixState() {
	ac.lastPrefix = ""
}

func (*AutoCompleter) findWordStart(pos int, line []rune) int {
	wordStart := pos
	for wordStart > 0 && line[wordStart-1] != ' ' {
		wordStart--
	}
	return wordStart
}

func (*AutoCompleter) isFirstWord(line []rune, wordStart int) bool {
	for i := range wordStart {
		if line[i] == ' ' {
			return false
		}
	}
	return true
}

func (*AutoCompleter) displaySuggestions(matches []string) {
	fmt.Fprintf(os.Stderr, "\n%s\n", strings.Join(matches, "  "))
}

func (*AutoCompleter) beep() {
	os.Stderr.WriteString("\a")
}

// Verify that AutoCompleter implements readline.AutoCompleter interface
var _ readline.AutoCompleter = (*AutoCompleter)(nil)
