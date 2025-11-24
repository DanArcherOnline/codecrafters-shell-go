package execute

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/execute/ast"
)

type PipelineBuilder struct {
	redirectionConfigurator *RedirectionConfigurator
	commandFactory          *CommandFactory
	resourceManager         *ResourceManager
	commands                []ExecutableCommandNode
	previousReader          *os.File
}

func NewPipelineBuilder(redirectionConfigurator *RedirectionConfigurator, commandFactory *CommandFactory) *PipelineBuilder {
	return &PipelineBuilder{
		redirectionConfigurator: redirectionConfigurator,
		commandFactory:          commandFactory,
		resourceManager:         NewResourceManager(),
		commands:                make([]ExecutableCommandNode, 0),
	}
}

func (pb *PipelineBuilder) Build(pipeline *ast.PipelineStatement) (*ExecutableCommand, error) {
	for i, command := range pipeline.Commands {
		if err := pb.addCommand(i, command, pipeline.Commands); err != nil {
			return nil, err
		}
	}

	return &ExecutableCommand{
		executableCommandNodes: pb.commands,
		redirectionFiles:       pb.resourceManager.GetRedirectionFiles(),
		pipeWriters:            pb.resourceManager.GetPipeWriters(),
	}, nil
}

func (pb *PipelineBuilder) addCommand(index int, command *ast.CommandNode, allCommands []*ast.CommandNode) error {
	resources, err := pb.setupCommandResources(index, allCommands)
	if err != nil {
		pb.resourceManager.Cleanup()
		return err
	}

	hasStdoutRedirection, err := pb.redirectionConfigurator.ConfigureRedirections(command, resources, pb.resourceManager)
	if err != nil {
		pb.cleanupResources()
		return err
	}

	pb.configurePipeConnections(resources, hasStdoutRedirection)

	commandNode, err := pb.commandFactory.CreateExecutableCommandNode(command, resources)
	if err != nil {
		pb.cleanupResources()
		return err
	}

	pb.commands = append(pb.commands, commandNode)
	return nil
}

func (pb *PipelineBuilder) setupCommandResources(index int, allCommandNodes []*ast.CommandNode) (*CommandResources, error) {
	stdin := pb.determineStdin()
	stdout := os.Stdout
	var pipeWriter, pipeReader *os.File

	isLastCommandNode := index == len(allCommandNodes)-1
	if !isLastCommandNode {
		reader, writer, err := os.Pipe()
		if err != nil {
			return nil, fmt.Errorf("error creating pipe: %w", err)
		}
		pipeWriter = writer
		pipeReader = reader
		stdout = writer
	}

	resources := pb.resourceManager.CreateCommandResources(stdin, stdout, os.Stderr)
	resources.pipeWriter = pipeWriter
	resources.pipeReader = pipeReader

	return resources, nil
}

func (pb *PipelineBuilder) determineStdin() *os.File {
	if pb.previousReader != nil {
		return pb.previousReader
	}
	return os.Stdin
}

func (pb *PipelineBuilder) configurePipeConnections(resources *CommandResources, hasStdoutRedirection bool) {
	if hasStdoutRedirection {
		pb.closePipeReader(resources)
	} else {
		pb.passPipeReaderToNext(resources)
	}

	if pb.shouldTrackPipeWriterForCleanup(resources, hasStdoutRedirection) {
		pb.resourceManager.AddPipeWriter(resources.pipeWriter)
	}
}

func (pb *PipelineBuilder) shouldTrackPipeWriterForCleanup(resources *CommandResources, hasStdoutRedirection bool) bool {
	return !hasStdoutRedirection && resources.pipeWriter != nil
}

func (pb *PipelineBuilder) closePipeReader(resources *CommandResources) {
	if resources.pipeReader != nil {
		resources.pipeReader.Close()
		resources.pipeReader = nil
		pb.previousReader = nil
	}
}

func (pb *PipelineBuilder) passPipeReaderToNext(resources *CommandResources) {
	if resources.pipeReader != nil {
		pb.previousReader = resources.pipeReader
	}
}

func (pb *PipelineBuilder) cleanupResources() {
	pb.resourceManager.Cleanup()
}
