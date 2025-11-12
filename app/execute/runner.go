package execute

import (
	"bytes"
	"fmt"
	"os/exec"
)

// RunResult contains stdout and stderr from command execution
type RunResult struct {
	StdOut string
	StdErr string
}

// Runner executes resolved commands
// This is Sub-phase 4 of the EXECUTE phase
type Runner struct{}

// NewRunner creates a new command runner
func NewRunner() *Runner {
	return &Runner{}
}

// Run executes the resolved command
func (r *Runner) Run(cmd *ResolvedCommand) *RunResult {
	switch cmd.Type {
	case BuiltinCommand:
		return r.runBuiltin(cmd)
	case ExternalCommand:
		return r.runExternal(cmd)
	case UnknownCommand:
		return &RunResult{
			StdOut: "",
			StdErr: fmt.Sprintf("%s: command not found", cmd.Name),
		}
	default:
		return &RunResult{}
	}
}

func (r *Runner) runBuiltin(cmd *ResolvedCommand) *RunResult {
	output, err := cmd.Builtin(cmd.Args)
	if err != nil {
		return &RunResult{
			StdOut: "",
			StdErr: err.Error(),
		}
	}
	return &RunResult{
		StdOut: output,
		StdErr: "",
	}
}

func (r *Runner) runExternal(cmd *ResolvedCommand) *RunResult {
	execCmd := exec.Command(cmd.Name, cmd.Args...)

	var stdout, stderr bytes.Buffer
	execCmd.Stdout = &stdout
	execCmd.Stderr = &stderr

	execCmd.Run()

	return &RunResult{
		StdOut: stdout.String(),
		StdErr: stderr.String(),
	}
}
