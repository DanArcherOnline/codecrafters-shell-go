package execute

import "os"

type CommandResources struct {
	stdin      *os.File
	stdout     *os.File
	stderr     *os.File
	pipeWriter *os.File
	pipeReader *os.File
}

func NewCommandResources(stdin, stdout, stderr *os.File) *CommandResources {
	return &CommandResources{
		stdin:  stdin,
		stdout: stdout,
		stderr: stderr,
	}
}
