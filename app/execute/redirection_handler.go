package execute

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/execute/ast"
)

type RedirectionHandler struct {
	redirectionConfigurator *RedirectionConfigurator
	commandFactory          *CommandFactory
}

func NewRedirectionHandler(redirectionConfigurator *RedirectionConfigurator, commandFactory *CommandFactory) *RedirectionHandler {
	return &RedirectionHandler{
		redirectionConfigurator: redirectionConfigurator,
		commandFactory:          commandFactory,
	}
}

func (r *RedirectionHandler) HandleRedirections(astTree *ast.AbstractSyntaxTree) (*ExecutableCommand, error) {
	switch root := astTree.Root.(type) {
	case *ast.PipelineStatement:
		return r.createPipeline(root)
	case *ast.CommandNode:
		return r.createSingleCommand(root)
	default:
		return nil, fmt.Errorf("unexpected AST root type: %T", astTree.Root)
	}
}

func (r *RedirectionHandler) createSingleCommand(commandNode *ast.CommandNode) (*ExecutableCommand, error) {
	resourceManager := NewResourceManager()
	resources := resourceManager.CreateCommandResources(os.Stdin, os.Stdout, os.Stderr)

	_, err := r.redirectionConfigurator.ConfigureRedirections(commandNode, resources, resourceManager)
	if err != nil {
		resourceManager.Cleanup()
		return nil, err
	}

	executableCommandNode, err := r.commandFactory.CreateExecutableCommandNode(commandNode, resources)
	if err != nil {
		resourceManager.Cleanup()
		return nil, err
	}

	return &ExecutableCommand{
		executableCommandNodes: []ExecutableCommandNode{executableCommandNode},
		redirectionFiles:       resourceManager.GetRedirectionFiles(),
		pipeWriters:            resourceManager.GetPipeWriters(),
	}, nil
}

func (r *RedirectionHandler) createPipeline(pipeline *ast.PipelineStatement) (*ExecutableCommand, error) {
	builder := NewPipelineBuilder(r.redirectionConfigurator, r.commandFactory)
	return builder.Build(pipeline)
}
