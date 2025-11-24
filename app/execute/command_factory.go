package execute

import (
	"fmt"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/execute/ast"
)

type CommandFactory struct {
	builtinRegistry *commands.BuiltInCommandRegistry
}

func NewCommandFactory(builtinRegistry *commands.BuiltInCommandRegistry) *CommandFactory {
	return &CommandFactory{
		builtinRegistry: builtinRegistry,
	}
}

func (cf *CommandFactory) CreateExecutableCommandNode(command *ast.CommandNode, resources *CommandResources) (ExecutableCommandNode, error) {
	switch command.Type {
	case ast.BuiltinCommand:
		return cf.createBuiltinCommandNode(command, resources)
	case ast.ExternalCommand:
		return cf.createExternalCommandNode(command, resources), nil
	case ast.CommandNotFound:
		return nil, fmt.Errorf("%s: command not found", command.Name)
	default:
		return nil, fmt.Errorf("unknown command type: %v", command.Type)
	}
}

func (cf *CommandFactory) createBuiltinCommandNode(command *ast.CommandNode, resources *CommandResources) (*BuiltinCommandNode, error) {
	cmd, exists := cf.builtinRegistry.Get(command.Name)
	if !exists {
		return nil, fmt.Errorf("builtin command not found: %s", command.Name)
	}

	return &BuiltinCommandNode{
		command: cmd,
		args:    command.Args,
		stdin:   resources.stdin,
		stdout:  resources.stdout,
		stderr:  resources.stderr,
	}, nil
}

func (cf *CommandFactory) createExternalCommandNode(command *ast.CommandNode, resources *CommandResources) *ExternalCommandNode {
	cmd := exec.Command(command.Name, command.Args...)
	cmd.Stdin = resources.stdin
	cmd.Stdout = resources.stdout
	cmd.Stderr = resources.stderr
	return &ExternalCommandNode{cmd: cmd}
}
