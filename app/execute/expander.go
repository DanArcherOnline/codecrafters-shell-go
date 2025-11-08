package execute

import (
	"os"
	"strings"
)

const (
	tildeChar       = '~'
	pathSeparator   = '/'
	homeEnvVar      = "HOME"
	minTildePathLen = 2
)

// Expander handles quote removal and tilde expansion
type Expander struct{}

// NewExpander creates a new expander
func NewExpander() *Expander {
	return &Expander{}
}

// Expand processes all tokens, removing quotes and expanding tildes
func (e *Expander) Expand(tokens []Token) []string {
	expanded := make([]string, 0, len(tokens))
	for _, token := range tokens {
		expanded = append(expanded, e.expandToken(token))
	}
	return expanded
}

func (e *Expander) expandToken(token Token) string {
	var result strings.Builder

	for _, fragment := range token.Fragments {
		expanded := e.expandFragment(fragment)
		result.WriteString(expanded)
	}

	return result.String()
}

func (e *Expander) expandFragment(fragment Fragment) string {
	if fragment.Status == Unquoted {
		return e.expandTilde(fragment.Value)
	}
	return fragment.Value
}

func (e *Expander) expandTilde(text string) string {
	if !e.shouldExpandTilde(text) {
		return text
	}

	homeDir := os.Getenv(homeEnvVar)

	if text == string(tildeChar) {
		return homeDir
	}

	if e.isTildePath(text) {
		return homeDir + text[1:]
	}

	return text
}

func (e *Expander) shouldExpandTilde(text string) bool {
	return len(text) > 0 && text[0] == tildeChar
}

func (e *Expander) isTildePath(text string) bool {
	return len(text) >= minTildePathLen && text[1] == pathSeparator
}
