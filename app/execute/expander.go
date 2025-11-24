package execute

import (
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/execute/ast"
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
func (e *Expander) Expand(astTree *ast.AbstractSyntaxTree) {
	switch root := astTree.Root.(type) {
	case *ast.PipelineStatement:
		for _, command := range root.Commands {
			e.expandArgs(command.Args)
			e.expandRedirectionNodes(command.Redirections)
		}
	case *ast.CommandNode:
		e.expandArgs(root.Args)
		e.expandRedirectionNodes(root.Redirections)
	}
}

func (e *Expander) expandRedirectionNodes(redirectionNodes []*ast.RedirectionNode) {
	for _, node := range redirectionNodes {
		if e.shouldExpandTilde(node.Target) {
			node.Target = e.expandTilde(node.Target)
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
