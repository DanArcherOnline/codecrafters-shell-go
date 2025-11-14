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
	OutputRedirection
	ErrRedirection
	OutputAppend
	ErrAppend
)

// QuotingStatus defines how a contiguous block of text should be interpreted during expansion.
type QuotingStatus int

const (
	Unquoted       QuotingStatus = iota // Subject to all expansions (globbing, splitting, var, etc.)
	SingleQuoted                        // Literal value, no expansions or escaping
	DoubleQuoted                        // Allows var/command/arithmetic expansion, prevents globbing/splitting
	EscapedContent                      // Content protected by an initial backslash
)

// Fragment represents a contiguous block of text within a word token
// that shares the same quoting status.
type Fragment struct {
	Value  string
	Status QuotingStatus
}

// Token represents a single, meaningful unit parsed from the shell input.
// For a 'Word' token, the Value is constructed by joining the Fragments.
type Token struct {
	Type      TokenType
	Fragments []Fragment
	RawValue  string
}

// Value returns the value of all fragments combined
func (t *Token) Value() string {
	var result strings.Builder
	for _, fragment := range t.Fragments {
		result.WriteString(fragment.Value)
	}
	return result.String()
}

// Tokenizer handles splitting input into tokens while respecting quotes and escapes
// This is Sub-phase 1 of the EXECUTE phase
type Tokenizer struct {
	input           string
	position        int
	tokens          []Token
	currentToken    Token
	currentFragment strings.Builder
	currentStatus   QuotingStatus
	inEscape        bool
}

// NewTokenizer creates a new tokenizer for the given input
func NewTokenizer(input string) *Tokenizer {
	return &Tokenizer{
		input:         input,
		currentStatus: Unquoted,
	}
}

// Tokenize processes the input and returns a slice of tokens
func (t *Tokenizer) Tokenize() []Token {
	for t.position = 0; t.position < len(t.input); t.position++ {
		char := rune(t.input[t.position])
		t.processChar(char)
	}
	t.commitFragment()
	t.commitToken()

	return t.tokens
}

func (t *Tokenizer) processChar(char rune) {
	switch {
	case t.shouldStartEscape(char):
		t.commitFragment()
		t.inEscape = true

	case t.inEscape:
		t.handleEscapedChar(char)

	case t.shouldEnterQuote(char):
		t.enterQuote(char)

	case t.shouldExitQuote(char):
		t.exitQuote()

	case t.isWordDelimiter(char):
		t.commitFragment()
		t.commitToken()

	default:
		t.currentFragment.WriteRune(char)
	}
}

func (t *Tokenizer) commitFragment() {
	if t.currentFragment.Len() == 0 {
		return
	}

	fragment := Fragment{
		Value:  t.currentFragment.String(),
		Status: t.currentStatus,
	}
	t.currentToken.Fragments = append(t.currentToken.Fragments, fragment)
	t.currentFragment.Reset()
}

func (t *Tokenizer) commitToken() {
	if len(t.currentToken.Fragments) == 0 {
		return
	}

	//TODO: Refactor to Parser object after tokenization
	t.parseTokenType()

	t.tokens = append(t.tokens, t.currentToken)
	t.currentToken = Token{}
}

func (t *Tokenizer) parseTokenType() {
	t.currentToken.Type = TokenWord
	if len(t.currentToken.Fragments) == 1 {
		frag := t.currentToken.Fragments[0].Value
		switch frag {
		case ">", "1>":
			t.currentToken.Type = OutputRedirection
		case "2>":
			t.currentToken.Type = ErrRedirection
		case ">>":
			t.currentToken.Type = OutputAppend
		case "1>>":
			t.currentToken.Type = OutputAppend
		case "2>>":
			t.currentToken.Type = ErrAppend
		}
	}
}

func (t *Tokenizer) shouldEnterQuote(char rune) bool {
	return t.currentStatus == Unquoted && t.isQuoteChar(char)
}

func (t *Tokenizer) shouldExitQuote(char rune) bool {
	switch t.currentStatus {
	case SingleQuoted:
		return char == singleQuoteChar
	case DoubleQuoted:
		return char == doubleQuoteChar
	default:
		return false
	}
}

func (t *Tokenizer) enterQuote(char rune) {
	t.commitFragment()

	switch char {
	case singleQuoteChar:
		t.currentStatus = SingleQuoted
	case doubleQuoteChar:
		t.currentStatus = DoubleQuoted
	}
}

func (t *Tokenizer) exitQuote() {
	t.commitFragment()
	t.currentStatus = Unquoted
}

func (t *Tokenizer) isQuoteChar(char rune) bool {
	return char == singleQuoteChar || char == doubleQuoteChar
}

func (t *Tokenizer) shouldStartEscape(char rune) bool {
	if char != backslashChar || t.inEscape {
		return false
	}

	if t.currentStatus == SingleQuoted {
		return false
	}

	if t.currentStatus == DoubleQuoted {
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
	fragment := Fragment{
		Value:  string(char),
		Status: EscapedContent,
	}
	t.currentToken.Fragments = append(t.currentToken.Fragments, fragment)
	t.inEscape = false
}

func (t *Tokenizer) isWordDelimiter(char rune) bool {
	return char == spaceChar && t.currentStatus == Unquoted
}
