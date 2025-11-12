package execute

import (
	"os"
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
func (e *Expander) Expand(tokens []Token) []Token {
	expanded := make([]Token, 0, len(tokens))
	for _, token := range tokens {
		expandedToken := e.expandToken(token)
		expanded = append(expanded, expandedToken)
	}
	return expanded
}

func (e *Expander) expandToken(token Token) Token {
	expandedToken := token
	expandedToken.Fragments = make([]Fragment, 0, len(token.Fragments))

	for _, fragment := range token.Fragments {
		expandedFragment := e.expandFragment(fragment)
		expandedToken.Fragments = append(expandedToken.Fragments, expandedFragment)
	}

	return expandedToken
}

func (e *Expander) expandFragment(fragment Fragment) Fragment {
	if fragment.Status == Unquoted {
		expandedValue := e.expandTilde(fragment.Value)
		//TODO: Refactor Fragment instantiation into expandTilde function
		return Fragment{
			Value:  expandedValue,
			Status: fragment.Status,
		}
	}
	return fragment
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
