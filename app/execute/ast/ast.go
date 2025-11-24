package ast

// RedirectionType represents the type of I/O operation
type RedirectionType int

const (
	RedirOverwrite RedirectionType = iota
	RedirAppend
)

// CommandType represents the type of command
type CommandType int

const (
	UnknownCommand CommandType = iota
	CommandNotFound
	BuiltinCommand
	ExternalCommand
)

// ASTNode is the base interface for all AST nodes
type ASTNode interface {
	// Common interface for all AST nodes
}

// AbstractSyntaxTree is the root of the AST
// It represents a complete shell command/statement
type AbstractSyntaxTree struct {
	Root StatementNode
}

// StatementNode represents a shell statement
type StatementNode interface {
	ASTNode
}

// PipelineStatement represents a pipeline of commands connected by pipes
type PipelineStatement struct {
	Commands []*CommandNode
}

// CommandNode represents a single command with its arguments and redirections
type CommandNode struct {
	Name         string      // The command name (e.g., "echo", "ls")
	Args         []string    // The list of arguments, post-tokenization
	Type         CommandType // The type of command (e.g., Builtin, External, Unknown)
	FilePath     string      // The path to the command file (for external commands)
	Redirections []*RedirectionNode
}

// RedirectionNode represents a single I/O redirection rule
type RedirectionNode struct {
	FD     int             // File Descriptor being redirected (0, 1, or 2)
	Op     RedirectionType // The type of operation (e.g., Append, Overwrite)
	Target string          // The filename or path specified by the user
}
