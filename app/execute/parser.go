package execute

import (
	"fmt"
)

// RedirectionType represents the type of I/O operation
type RedirectionType int

const (
	RedirOverwrite RedirectionType = iota
	RedirAppend
)

// Redirection defines a single I/O redirection rule
type Redirection struct {
	FD     int             // File Descriptor being redirected (0, 1, or 2)
	Op     RedirectionType // The type of operation (e.g., Append, Overwrite)
	Target string          // The filename or path specified by the user
}

// AbstractSyntaxTree represents a single simple command unit in the AST.
// This is the primary output structure of the Parser.
type AbstractSyntaxTree struct {
	Name         string        // The command name (e.g., "echo", "ls")
	Args         []string      // The list of arguments, post-tokenization
	Type         CommandType   // The type of command (e.g., Builtin, External, Unknown)
	FilePath     string        // The path to the command file (for external commands)
	Redirections []Redirection // A list of all I/O redirections for this command
}

// Parser converts tokens into a CommandNode AST
type Parser struct{}

// NewParser creates a new parser
func NewParser() *Parser {
	return &Parser{}
}

// Parse converts tokens into an Abstract Syntax Tree (AST)
func (p *Parser) Parse(tokens []Token) (*AbstractSyntaxTree, error) {
	if len(tokens) == 0 {
		return nil, fmt.Errorf("no tokens to parse")
	}

	firstRedirIndex := p.findFirstRedirect(tokens)

	if tokens[0].Type != TokenWord {
		return nil, fmt.Errorf("expected command name as first token, got: %v", tokens[0].Type)
	}
	commandName := tokens[0].Lexeme

	args, err := p.extractArgs(tokens, firstRedirIndex)
	if err != nil {
		return nil, err
	}

	redirections, err := p.extractRedirections(firstRedirIndex, tokens)
	if err != nil {
		return nil, err
	}

	return &AbstractSyntaxTree{
		Name:         commandName,
		Args:         args,
		Redirections: redirections,
	}, nil
}

func (p *Parser) extractRedirections(firstRedirIndex int, tokens []Token) ([]Redirection, error) {
	var redirections []Redirection
	if firstRedirIndex >= 0 {
		redirectionTokens := tokens[firstRedirIndex:]
		parsedRedirs, err := p.parseRedirections(redirectionTokens)
		if err != nil {
			return nil, err
		}
		redirections = parsedRedirs
	}
	return redirections, nil
}

func (*Parser) extractArgs(tokens []Token, firstRedirIndex int) ([]string, error) {
	var args []string
	upperBound := len(tokens)
	if firstRedirIndex >= 0 {
		upperBound = firstRedirIndex
	}

	for i := 1; i < upperBound; i++ {
		if tokens[i].Type != TokenWord {
			return nil, fmt.Errorf("expected word token for argument, got: %v", tokens[i].Type)
		}
		args = append(args, tokens[i].Lexeme)
	}
	return args, nil
}

func (p *Parser) findFirstRedirect(tokens []Token) int {
	for i := 1; i < len(tokens); i++ {
		if p.isRedirectionToken(tokens[i].Type) {
			return i
		}
	}
	return -1
}

func (p *Parser) isRedirectionToken(tokenType TokenType) bool {
	return tokenType == RedirectionOut || tokenType == RedirectionErr ||
		tokenType == AppendOut || tokenType == AppendErr
}

func (p *Parser) parseRedirections(redirectionTokens []Token) ([]Redirection, error) {
	var redirections []Redirection

	for i := 0; i < len(redirectionTokens); i += 2 {
		if i+1 >= len(redirectionTokens) {
			return nil, fmt.Errorf("redirection operator '%s' missing file path", redirectionTokens[i].Lexeme)
		}

		redirToken := redirectionTokens[i]
		filePathToken := redirectionTokens[i+1]

		redirection, err := p.createRedir(redirToken, filePathToken)
		if err != nil {
			return nil, err
		}

		redirections = append(redirections, redirection)
	}

	return redirections, nil
}

func (p *Parser) createRedir(redirToken Token, filePathToken Token) (Redirection, error) {
	err := p.validateRedirData(redirToken, filePathToken)
	if err != nil {
		return Redirection{}, err
	}

	filePath := filePathToken.Lexeme

	redirection, err := p.tokenToRedirection(redirToken.Type, filePath)
	if err != nil {
		return Redirection{}, err
	}
	return redirection, nil
}

func (p *Parser) validateRedirData(redirToken Token, filePathToken Token) error {
	if !p.isRedirectionToken(redirToken.Type) {
		return fmt.Errorf("expected redirection operator, got token: %s", redirToken.Lexeme)
	}

	if filePathToken.Type != TokenWord {
		return fmt.Errorf("expected file path after redirection operator, got: %v", filePathToken.Type)
	}
	return nil
}

func (p *Parser) tokenToRedirection(tokenType TokenType, target string) (Redirection, error) {
	switch tokenType {
	case RedirectionOut:
		return Redirection{FD: 1, Op: RedirOverwrite, Target: target}, nil
	case AppendOut:
		return Redirection{FD: 1, Op: RedirAppend, Target: target}, nil
	case RedirectionErr:
		return Redirection{FD: 2, Op: RedirOverwrite, Target: target}, nil
	case AppendErr:
		return Redirection{FD: 2, Op: RedirAppend, Target: target}, nil
	default:
		return Redirection{}, fmt.Errorf("unsupported redirection token type: %v", tokenType)
	}
}
