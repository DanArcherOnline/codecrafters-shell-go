package execute

import (
	"strings"
)

const (
	singleQuoteChar = '\''
	doubleQuoteChar = '"'
	backslashChar   = '\\'
	spaceChar       = ' '
	dollarChar      = '$'
	backtickChar    = '`'
)

type TokenType int

const (
	TokenWord TokenType = iota
	RedirectionOut
	RedirectionErr
	AppendOut
	AppendErr
)

// QuotingState is used internally during tokenization to track quoting state
type QuotingState int

const (
	Unquoted QuotingState = iota
	SingleQuoted
	DoubleQuoted
)

// Token represents a single, meaningful unit parsed from the shell input.
type Token struct {
	Type   TokenType
	Lexeme string
}

// Tokenizer handles splitting input into tokens while respecting quotes and escapes
type Tokenizer struct {
	input         string
	position      int
	tokens        []Token
	currentLexeme strings.Builder
	quotingState  QuotingState
	inEscape      bool
}

// NewLexer creates a new tokenizer for the given input
func NewLexer() *Tokenizer {
	return &Tokenizer{
		quotingState: Unquoted,
	}
}

// Tokenize processes the input and returns a slice of tokens
func (t *Tokenizer) Tokenize(input string) []Token {
	t.resetState()

	t.input = input
	for t.position = 0; t.position < len(t.input); t.position++ {
		char := rune(t.input[t.position])
		t.processChar(char)
	}

	t.commitCurrentToken()
	return t.tokens
}

func (t *Tokenizer) resetState() {
	t.tokens = []Token{}
	t.currentLexeme.Reset()
	t.quotingState = Unquoted
	t.inEscape = false
}

func (t *Tokenizer) processChar(char rune) {
	switch {
	case t.shouldStartEscape(char):
		t.inEscape = true

	case t.inEscape:
		t.handleEscapedChar(char)

	case t.shouldEnterQuote(char):
		t.enterQuote(char)

	case t.shouldExitQuote(char):
		t.exitQuote()

	case t.isPotentialRedirectionChar(char):
		if found := t.parsePotentialRedirection(); !found {
			t.currentLexeme.WriteRune(char)
		}

	case t.isWordDelimiter(char):
		t.commitCurrentToken()
	default:
		t.currentLexeme.WriteRune(char)
	}
}

func (t *Tokenizer) isPotentialRedirectionChar(char rune) bool {
	return (char == '>' || char == '1' || char == '2') && t.quotingState == Unquoted && !t.inEscape
}

func (t *Tokenizer) parsePotentialRedirection() bool {
	if t.position >= len(t.input) {
		return false
	}

	remaining := t.input[t.position:]

	operators := []struct {
		pattern   string
		tokenType TokenType
		advanceBy int
	}{
		{"2>>", AppendErr, 2},
		{"1>>", AppendOut, 2},
		{">>", AppendOut, 1},
		{"2>", RedirectionErr, 1},
		{"1>", RedirectionOut, 1},
		{">", RedirectionOut, 0},
	}

	for _, op := range operators {
		if strings.HasPrefix(remaining, op.pattern) {
			t.commitRedirectionOperator(op.tokenType, op.pattern, op.advanceBy)
			return true
		}
	}

	return false
}

func (t *Tokenizer) commitRedirectionOperator(tokenType TokenType, lexeme string, advanceBy int) {
	if t.currentLexeme.Len() > 0 {
		t.commitCurrentToken()
	}
	t.tokens = append(t.tokens, Token{Type: tokenType, Lexeme: lexeme})
	t.position += advanceBy
}

func (t *Tokenizer) commitCurrentToken() {
	if t.currentLexeme.Len() == 0 {
		return
	}

	t.tokens = append(t.tokens, Token{
		Type:   TokenWord,
		Lexeme: t.currentLexeme.String(),
	})
	t.currentLexeme.Reset()
}

func (t *Tokenizer) shouldEnterQuote(char rune) bool {
	return t.quotingState == Unquoted && t.isQuoteChar(char)
}

func (t *Tokenizer) shouldExitQuote(char rune) bool {
	switch t.quotingState {
	case SingleQuoted:
		return char == singleQuoteChar
	case DoubleQuoted:
		return char == doubleQuoteChar
	default:
		return false
	}
}

func (t *Tokenizer) enterQuote(char rune) {
	switch char {
	case singleQuoteChar:
		t.quotingState = SingleQuoted
	case doubleQuoteChar:
		t.quotingState = DoubleQuoted
	}
}

func (t *Tokenizer) exitQuote() {
	t.quotingState = Unquoted
}

func (t *Tokenizer) isQuoteChar(char rune) bool {
	return char == singleQuoteChar || char == doubleQuoteChar
}

func (t *Tokenizer) shouldStartEscape(char rune) bool {
	if char != backslashChar || t.inEscape {
		return false
	}

	if t.quotingState == SingleQuoted {
		return false
	}

	if t.quotingState == DoubleQuoted {
		return t.isEscapableInDoubleQuotes()
	}

	return true
}

func (t *Tokenizer) isEscapableInDoubleQuotes() bool {
	if t.position+1 >= len(t.input) {
		return false
	}

	nextChar := rune(t.input[t.position+1])
	return t.canEscapeInDoubleQuotes(nextChar)
}

func (t *Tokenizer) canEscapeInDoubleQuotes(char rune) bool {
	switch char {
	case doubleQuoteChar, backslashChar, dollarChar, backtickChar:
		return true
	default:
		return false
	}
}

func (t *Tokenizer) handleEscapedChar(char rune) {
	t.currentLexeme.WriteRune(char)
	t.inEscape = false
}

func (t *Tokenizer) isWordDelimiter(char rune) bool {
	return char == spaceChar && t.quotingState == Unquoted
}
