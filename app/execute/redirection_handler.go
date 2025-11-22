package execute

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/files"
)

type ExecutableCommand interface {
	Execute()
	Close() error
}

type ExternalExecutable struct {
	cmd         *exec.Cmd
	fileHandles []*os.File
}

func (e *ExternalExecutable) Execute() {
	err := e.cmd.Run()
	if _, ok := err.(*exec.ExitError); ok {
		return
	}
	if err != nil {
		//Phase 3: Print (Command Stderr)
		fmt.Fprintf(os.Stderr, "%s\n", err.Error())
	}
}

func (e *ExternalExecutable) Close() error {
	for _, file := range e.fileHandles {
		if err := file.Close(); err != nil {
			return err
		}
	}
	return nil
}

type BuiltinExecutable struct {
	command     commands.Command
	args        []string
	stdout      io.Writer
	stderr      io.Writer
	fileHandles []*os.File
}

func (b *BuiltinExecutable) Execute() {
	output, err := b.command.Execute(b.args)
	if err != nil {
		//Phase 3: Print (Command Stderr)
		fmt.Fprintf(b.stderr, "%s\n", err.Error())
		return
	}
	if output != "" {
		trimmedOutput := strings.TrimRight(output, "\n")
		if trimmedOutput != "" {
			//Phase 3: Print (Command Stdout)
			fmt.Fprintf(b.stdout, "%s\n", trimmedOutput)
		}
	}
}

func (b *BuiltinExecutable) Close() error {
	for _, file := range b.fileHandles {
		if err := file.Close(); err != nil {
			return err
		}
	}
	return nil
}

type RedirectionHandler struct {
	fileService *files.FileService
}

func NewRedirectionHandler(fileService *files.FileService) *RedirectionHandler {
	return &RedirectionHandler{
		fileService: fileService,
	}
}

func (r *RedirectionHandler) HandleRedirections(ast *AbstractSyntaxTree, builtinRegistry *commands.Commands) (ExecutableCommand, error) {
	stdout := os.Stdout
	stderr := os.Stderr
	var fileHandles []*os.File

	for _, redirection := range ast.Redirections {
		file, err := r.openRedirectFile(redirection)
		if err != nil {
			for _, f := range fileHandles {
				err := f.Close()
				if err != nil {
					return nil, err
				}

			}
			return nil, fmt.Errorf("redirection error: cannot open file: %w", err)
		}

		fileHandles = append(fileHandles, file)

		switch redirection.FD {
		case 1:
			stdout = file
		case 2:
			stderr = file
		}
	}

	switch ast.Type {
	case BuiltinCommand:
		return r.setupBuiltInCmdRedirections(builtinRegistry, ast, fileHandles, stdout, stderr)

	case ExternalCommand:
		return r.setupExternalCmdRedirections(ast, stdout, stderr, fileHandles)

	case CommandNotFound:
		for _, f := range fileHandles {
			f.Close()
		}
		return nil, fmt.Errorf("%s: command not found", ast.Name)

	default:
		for _, f := range fileHandles {
			f.Close()
		}
		return nil, fmt.Errorf("cannot handle redirections for command type: %v", ast.Type)
	}
}

func (r *RedirectionHandler) openRedirectFile(redirection Redirection) (*os.File, error) {
	var append bool
	switch redirection.Op {
	case RedirOverwrite:
		append = false
	case RedirAppend:
		append = true
	default:
		return nil, fmt.Errorf("redirection error: unknown redirection operation: %v", redirection.Op)
	}

	file, err := r.fileService.OpenFileForWriting(redirection.Target, append, 0644)
	return file, err
}

func (*RedirectionHandler) setupExternalCmdRedirections(ast *AbstractSyntaxTree, stdout *os.File, stderr *os.File, fileHandles []*os.File) (ExecutableCommand, error) {
	cmd := exec.Command(ast.Name, ast.Args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return &ExternalExecutable{
		cmd:         cmd,
		fileHandles: fileHandles,
	}, nil
}

func (*RedirectionHandler) setupBuiltInCmdRedirections(builtinRegistry *commands.Commands, ast *AbstractSyntaxTree, fileHandles []*os.File, stdout *os.File, stderr *os.File) (ExecutableCommand, error) {
	command, exists := builtinRegistry.Get(ast.Name)
	if !exists {
		for _, f := range fileHandles {
			err := f.Close()
			if err != nil {
				return nil, err
			}
		}
		return nil, fmt.Errorf("builtin command not found: %s", ast.Name)
	}
	return &BuiltinExecutable{
		command:     command,
		args:        ast.Args,
		stdout:      stdout,
		stderr:      stderr,
		fileHandles: fileHandles,
	}, nil
}
