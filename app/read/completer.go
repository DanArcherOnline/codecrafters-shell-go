package read

import (
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

// AutoCompleter handles tab completion for builtin commands
type AutoCompleter struct {
	commands *commands.Commands
}

// NewAutoCompleter creates a new autocompleter with access to builtin commands
func NewAutoCompleter(cmds *commands.Commands) *AutoCompleter {
	return &AutoCompleter{
		commands: cmds,
	}
}

// Do is called by readline when Tab is pressed
// line: The entire line of text currently in the buffer
// pos: The current cursor position (index) in that line
// returns:
//   - [][]rune: A list of possible completions (candidates)
//   - int: The length of the prefix being replaced (offset)
func (c *AutoCompleter) Do(line []rune, pos int) ([][]rune, int) {
	wordStart := c.findCurrentWordStartIndex(pos, line)

	partialWord := string(line[wordStart:pos])

	builtins := c.commands.GetAll()
	var suggestions [][]rune
	for _, command := range builtins {
		if strings.HasPrefix(command, partialWord) {
			suggestions = append(suggestions, []rune(command[len(partialWord):]+" "))
		}
	}

	if len(suggestions) == 0 {
		c.beep()
		return [][]rune{}, len(partialWord)
	}

	return suggestions, len(partialWord)
}

func (*AutoCompleter) beep() {
	os.Stderr.WriteString("\a")
}

func (*AutoCompleter) findCurrentWordStartIndex(pos int, line []rune) int {
	wordStart := pos
	for wordStart > 0 && line[wordStart-1] != ' ' {
		wordStart--
	}
	return wordStart
}

// Verify that AutoCompleter implements readline.AutoCompleter interface
var _ readline.AutoCompleter = (*AutoCompleter)(nil)
