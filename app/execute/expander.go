package execute

import (
	"os"
	"strings"
)

const (
	tildeChar  = '~'
	homeEnvVar = "HOME"
)

// Expander handles quote removal and tilde expansion
type Expander struct{}

// NewExpander creates a new expander
func NewExpander() *Expander {
	return &Expander{}
}

// Expand processes all tokens, expanding tildes
// Modifies the AST in place for efficiency
func (e *Expander) Expand(ast *AbstractSyntaxTree) {
	e.expandArgs(ast.Args)
	e.expandRedirections(ast.Redirections)
}

func (e *Expander) expandRedirections(redirections []Redirection) {
	for i := range redirections {
		if e.shouldExpandTilde(redirections[i].Target) {
			redirections[i].Target = e.expandTilde(redirections[i].Target)
		}
	}
}

func (e *Expander) expandArgs(args []string) {
	for i := range args {
		if e.shouldExpandTilde(args[i]) {
			args[i] = e.expandTilde(args[i])
		}
	}
}

func (e *Expander) expandTilde(text string) string {
	homeDir := os.Getenv(homeEnvVar)
	return strings.Replace(text, string(tildeChar), homeDir, 1)
}

func (e *Expander) shouldExpandTilde(text string) bool {
	return strings.HasPrefix(text, string(tildeChar))
}
