package execute

import (
	"fmt"
	"os"
	"os/exec"
)

// Runner executes resolved commands
// This is Sub-phase 4 of the EXECUTE phase
type Runner struct{}

// NewRunner creates a new command runner
func NewRunner() *Runner {
	return &Runner{}
}

// Run executes the resolved command
func (r *Runner) Run(cmd *ResolvedCommand) string {
	switch cmd.Type {
	case BuiltinCommand:
		return r.runBuiltin(cmd)
	case ExternalCommand:
		return r.runExternal(cmd)
	case UnknownCommand:
		return fmt.Sprintf("%s: command not found", cmd.Name)
	default:
		return ""
	}
}

func (r *Runner) runBuiltin(cmd *ResolvedCommand) string {
	output, err := cmd.Builtin(cmd.Args)
	if err != nil {
		return err.Error()
	}
	return output
}

func (r *Runner) runExternal(cmd *ResolvedCommand) string {
	execCmd := exec.Command(cmd.Name, cmd.Args...)
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr

	if err := execCmd.Run(); err != nil {
		return fmt.Sprintf("Error executing %s: %v", cmd.Name, err)
	}

	return ""
}


