package stressgpu

import (
	"os/exec"

	"github.com/MatheusFS-dev/my-toolbox/src/cli/execution"
)

func regularFile(path string) bool              { return execution.RegularFile(path) }
func configureNonInteractive(command *exec.Cmd) { execution.ConfigureNonInteractive(command) }
func stressGPUPython(platform string) ([]string, error) {
	return execution.StressGPUPython(platform)
}
