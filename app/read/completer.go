package read

import (
	"os"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

// AutoCompleter handles tab completion for builtin and external commands
type AutoCompleter struct {
	cache *AutoCompleterCache
}

// NewAutoCompleter creates a new autocompleter with access to builtin commands
func NewAutoCompleter(cmds *commands.Commands) *AutoCompleter {
	return &AutoCompleter{
		cache: NewAutoCompleterCache(cmds),
	}
}

// Do is called by readline when Tab is pressed
// line: The entire line of text currently in the buffer
// pos: The current cursor position (index) in that line
// returns:
//   - [][]rune: A list of possible completions (candidates)
//   - int: The length of the prefix being replaced (offset)
func (ac *AutoCompleter) Do(line []rune, pos int) ([][]rune, int) {
	wordStart := ac.findCurrentWordStartIndex(pos, line)

	if !ac.isCompletingFirstWord(line, wordStart) {
		return [][]rune{}, 0
	}

	partialWord := string(line[wordStart:pos])

	matches := ac.cache.FindMatches(partialWord)
	var suggestions [][]rune
	for _, command := range matches {
		suggestions = append(suggestions, []rune(command[len(partialWord):]+" "))
	}

	if len(suggestions) == 0 {
		ac.beep()
		return [][]rune{}, len(partialWord)
	}

	return suggestions, len(partialWord)
}

func (*AutoCompleter) findCurrentWordStartIndex(pos int, line []rune) int {
	wordStart := pos
	for wordStart > 0 && line[wordStart-1] != ' ' {
		wordStart--
	}
	return wordStart
}

func (*AutoCompleter) isCompletingFirstWord(line []rune, wordStart int) bool {
	for i := 0; i < wordStart; i++ {
		if line[i] == ' ' {
			return false
		}
	}
	return true
}

func (*AutoCompleter) beep() {
	os.Stderr.WriteString("\a")
}

// Verify that AutoCompleter implements readline.AutoCompleter interface
var _ readline.AutoCompleter = (*AutoCompleter)(nil)
