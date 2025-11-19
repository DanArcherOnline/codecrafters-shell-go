package execute

import "os/exec"

type CommandFailure struct {
	Message string
}

type ProcessManager struct{}

func NewProcessManager() *ProcessManager {
	return &ProcessManager{}
}

func (p *ProcessManager) exec(executable ExecutableCommand) *CommandFailure {
	var err error
	defer func() {
		err = executable.Close()
	}()

	executable.Execute()
	if err != nil {

		if _, ok := err.(*exec.ExitError); ok {
			return nil
		}
		return &CommandFailure{
			Message: err.Error(),
		}
	}

	return nil
}
