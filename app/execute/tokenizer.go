package execute

import "strings"

// Tokenizer handles splitting input into tokens while respecting quotes and escapes
// This is Sub-phase 1 of the EXECUTE phase
type Tokenizer struct {
	input         string
	parts         []string
	token         strings.Builder
	inSingleQuote bool
	inDoubleQuote bool
	inEscape      bool
}

// NewTokenizer creates a new tokenizer for the given input
func NewTokenizer(input string) *Tokenizer {
	return &Tokenizer{
		input: input,
	}
}

// Tokenize processes the input and returns a slice of tokens
func (t *Tokenizer) Tokenize() []string {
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


