package execute

import (
	"os"
	"strings"
)

// Expander handles quote removal and tilde expansion
type Expander struct{}

// NewExpander creates a new expander
func NewExpander() *Expander {
	return &Expander{}
}

// Expand processes all tokens, removing quotes and expanding tildes
func (e *Expander) Expand(tokens []string) []string {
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
