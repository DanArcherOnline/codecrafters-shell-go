package execute

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/execute/ast"
	"github.com/codecrafters-io/shell-starter-go/app/files"
)

const (
	StdinFD  = 0
	StdoutFD = 1
	StderrFD = 2

	defaultFilePerm = 0644
)

type RedirectionConfigurator struct {
	fileService *files.FileService
}

func NewRedirectionConfigurator(fileService *files.FileService) *RedirectionConfigurator {
	return &RedirectionConfigurator{
		fileService: fileService,
	}
}

func (rc *RedirectionConfigurator) ConfigureRedirections(command *ast.CommandNode, resources *CommandResources, rm *ResourceManager) (bool, error) {
	result := &redirectionResult{}

	for _, redirectionNode := range command.Redirections {
		file, err := rc.openRedirectFile(redirectionNode)
		if err != nil {
			result.cleanup()
			return false, err
		}

		result.files = append(result.files, file)

		switch redirectionNode.FD {
		case StdoutFD:
			result.closePreviousStdout()
			result.stdoutFile = file
			rc.handleStdoutRedirection(resources, file)
		case StderrFD:
			result.closePreviousStderr()
			result.stderrFile = file
			resources.stderr = file
		}
	}

	if result.stdoutFile != nil {
		rm.AddRedirectionFile(result.stdoutFile)
	}
	if result.stderrFile != nil {
		rm.AddRedirectionFile(result.stderrFile)
	}

	return result.stdoutFile != nil, nil
}

func (rc *RedirectionConfigurator) openRedirectFile(redirectionNode *ast.RedirectionNode) (*os.File, error) {
	if err := rc.validateRedirectionOperation(redirectionNode.Op); err != nil {
		return nil, err
	}

	shouldAppend := redirectionNode.Op == ast.RedirAppend
	file, err := rc.fileService.OpenFileForWriting(redirectionNode.Target, shouldAppend, defaultFilePerm)
	if err != nil {
		return nil, fmt.Errorf("failed to open '%s' for %s redirection: %w",
			redirectionNode.Target,
			rc.fdName(redirectionNode.FD),
			err)
	}
	return file, nil
}

func (rc *RedirectionConfigurator) handleStdoutRedirection(resources *CommandResources, file *os.File) {
	if resources.pipeWriter != nil {
		resources.pipeWriter.Close()
		resources.pipeWriter = nil
	}
	resources.stdout = file
}

func (rc *RedirectionConfigurator) validateRedirectionOperation(op ast.RedirectionType) error {
	if op != ast.RedirOverwrite && op != ast.RedirAppend {
		return fmt.Errorf("redirection error: unknown redirection operation: %v", op)
	}
	return nil
}

func (rc *RedirectionConfigurator) fdName(fd int) string {
	switch fd {
	case StdinFD:
		return "stdin"
	case StdoutFD:
		return "stdout"
	case StderrFD:
		return "stderr"
	default:
		return fmt.Sprintf("fd%d", fd)
	}
}

type redirectionResult struct {
	stdoutFile *os.File
	stderrFile *os.File
	files      []*os.File
}

func (rr *redirectionResult) closePreviousStdout() {
	if rr.stdoutFile != nil {
		rr.stdoutFile.Close()
	}
}

func (rr *redirectionResult) closePreviousStderr() {
	if rr.stderrFile != nil {
		rr.stderrFile.Close()
	}
}

func (rr *redirectionResult) cleanup() {
	rr.closePreviousStdout()
	rr.closePreviousStderr()
}
