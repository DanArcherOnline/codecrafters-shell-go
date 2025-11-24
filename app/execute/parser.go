package execute

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/execute/ast"
)

// Parser converts tokens into a CommandNode AST
type Parser struct{}

// NewParser creates a new parser
func NewParser() *Parser {
	return &Parser{}
}

// Parse converts tokens into an Abstract Syntax Tree (AST)
func (p *Parser) Parse(tokens []Token) (*ast.AbstractSyntaxTree, error) {
	if len(tokens) == 0 {
		return nil, fmt.Errorf("no tokens to parse")
	}

	pipelineIndexes := p.findPipelineOperatorIndexes(tokens)
	if len(pipelineIndexes) == 0 {
		commandNode, err := p.parseCommand(tokens)
		if err != nil {
			return nil, err
		}
		return &ast.AbstractSyntaxTree{
			Root: commandNode,
		}, nil
	}

	commandTokenGroups := p.splitTokensAtIndexes(tokens, pipelineIndexes)

	var commands []*ast.CommandNode
	for _, commandTokens := range commandTokenGroups {
		commandNode, err := p.parseCommand(commandTokens)
		if err != nil {
			return nil, err
		}
		commands = append(commands, commandNode)
	}

	pipeline := &ast.PipelineStatement{
		Commands: commands,
	}

	astTree := &ast.AbstractSyntaxTree{
		Root: pipeline,
	}
	return astTree, nil
}

func (p *Parser) findPipelineOperatorIndexes(tokens []Token) []int {
	var indexes []int
	for i, token := range tokens {
		if token.Type == PipelineOperator {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

func (p *Parser) splitTokensAtIndexes(tokens []Token, pipelineIndexes []int) [][]Token {
	var segments [][]Token
	start := 0

	for _, index := range pipelineIndexes {
		segments = append(segments, tokens[start:index])
		start = index + 1
	}

	segments = append(segments, tokens[start:])
	return segments
}

func (p *Parser) parseCommand(tokens []Token) (*ast.CommandNode, error) {
	firstRedirIndex := p.findFirstRedirect(tokens)

	if tokens[0].Type != TokenWord {
		return nil, fmt.Errorf("expected command name as first token, got: %v", tokens[0].Type)
	}

	commandName := tokens[0].Lexeme

	args, err := p.extractArgs(tokens, firstRedirIndex)
	if err != nil {
		return nil, err
	}

	redirectionNodes, err := p.extractRedirectionNodes(firstRedirIndex, tokens)
	if err != nil {
		return nil, err
	}

	return &ast.CommandNode{
		Name:         commandName,
		Args:         args,
		Redirections: redirectionNodes,
	}, nil
}

func (p *Parser) extractRedirectionNodes(firstRedirIndex int, tokens []Token) ([]*ast.RedirectionNode, error) {
	var redirectionNodes []*ast.RedirectionNode
	if firstRedirIndex >= 0 {
		redirectionTokens := tokens[firstRedirIndex:]
		parsedNodes, err := p.parseRedirectionNodes(redirectionTokens)
		if err != nil {
			return nil, err
		}
		redirectionNodes = parsedNodes
	}
	return redirectionNodes, nil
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

func (p *Parser) parseRedirectionNodes(redirectionTokens []Token) ([]*ast.RedirectionNode, error) {
	var redirectionNodes []*ast.RedirectionNode

	for i := 0; i < len(redirectionTokens); i += 2 {
		if i+1 >= len(redirectionTokens) {
			return nil, fmt.Errorf("redirection operator '%s' missing file path", redirectionTokens[i].Lexeme)
		}

		redirToken := redirectionTokens[i]
		filePathToken := redirectionTokens[i+1]

		redirectionNode, err := p.createRedirectionNode(redirToken, filePathToken)
		if err != nil {
			return nil, err
		}

		redirectionNodes = append(redirectionNodes, redirectionNode)
	}

	return redirectionNodes, nil
}

func (p *Parser) validateRedirectionData(redirToken Token, filePathToken Token) error {
	if !p.isRedirectionToken(redirToken.Type) {
		return fmt.Errorf("expected redirection operator, got token: %s", redirToken.Lexeme)
	}

	if filePathToken.Type != TokenWord {
		return fmt.Errorf("expected file path after redirection operator, got: %v", filePathToken.Type)
	}
	return nil
}

func (p *Parser) createRedirectionNode(redirToken Token, filePathToken Token) (*ast.RedirectionNode, error) {
	err := p.validateRedirectionData(redirToken, filePathToken)
	if err != nil {
		return nil, err
	}

	filePath := filePathToken.Lexeme

	redirectionNode, err := p.tokenToRedirectionNode(redirToken.Type, filePath)
	if err != nil {
		return nil, err
	}
	return redirectionNode, nil
}

func (p *Parser) tokenToRedirectionNode(tokenType TokenType, target string) (*ast.RedirectionNode, error) {
	var fd int
	var op ast.RedirectionType

	switch tokenType {
	case RedirectionOut:
		fd = 1
		op = ast.RedirOverwrite
	case AppendOut:
		fd = 1
		op = ast.RedirAppend
	case RedirectionErr:
		fd = 2
		op = ast.RedirOverwrite
	case AppendErr:
		fd = 2
		op = ast.RedirAppend
	default:
		return nil, fmt.Errorf("unsupported redirection token type: %v", tokenType)
	}

	return &ast.RedirectionNode{
		FD:     fd,
		Op:     op,
		Target: target,
	}, nil
}
