package execute

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/app/commands"
)

type ExecutableCommand struct {
	executableCommandNodes []ExecutableCommandNode
	redirectionFiles       []*os.File
	pipeWriters            []*os.File
}

func (e *ExecutableCommand) Close() error {
	allFiles := append(e.redirectionFiles, e.pipeWriters...)

	var firstErr error
	for _, file := range allFiles {
		if file != nil {
			if err := file.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}

	e.redirectionFiles = nil
	e.pipeWriters = nil
	return firstErr
}

func (e *ExecutableCommand) Execute() {
	defer e.Close()

	for _, executableCommandNode := range e.executableCommandNodes {
		if err := executableCommandNode.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting command: %v\n", err)
			return
		}
	}

	e.Close()

	for _, executableCommandNode := range e.executableCommandNodes {
		err := executableCommandNode.Wait()
		if err != nil {
			if _, ok := err.(*exec.ExitError); !ok {
				fmt.Fprintf(os.Stderr, "Error waiting for command: %v\n", err)
			}
		}
	}
}

type ExecutableCommandNode interface {
	Start() error
	Wait() error
}

type ExternalCommandNode struct {
	cmd *exec.Cmd
}

func (e *ExternalCommandNode) Start() error {
	return e.cmd.Start()
}

func (e *ExternalCommandNode) Wait() error {
	return e.cmd.Wait()
}

type BuiltinCommandNode struct {
	command commands.Command
	args    []string
	stdin   *os.File
	stdout  *os.File
	stderr  *os.File
}

func (b *BuiltinCommandNode) Start() error {
	originalStdin := os.Stdin
	originalStdout := os.Stdout
	originalStderr := os.Stderr

	defer func() {
		os.Stdin = originalStdin
		os.Stdout = originalStdout
		os.Stderr = originalStderr
	}()

	if b.stdin != nil {
		os.Stdin = b.stdin
	}
	if b.stdout != nil {
		os.Stdout = b.stdout
	}
	if b.stderr != nil {
		os.Stderr = b.stderr
	}

	b.command.Execute(b.args)
	return nil
}

func (b *BuiltinCommandNode) Wait() error {
	return nil
}
