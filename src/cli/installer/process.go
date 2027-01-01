package installer

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/MatheusFS-dev/my-toolbox/src/cli/execution"
)

// RunClosedInput runs a program found on PATH with no terminal input.
func RunClosedInput(name string, arguments, environment []string, output io.Writer) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("required command %s is unavailable", name)
	}
	return RunClosedPath(path, name, arguments, environment, output)
}

// RunClosedPath runs one program path with no terminal input.
func RunClosedPath(path, displayName string, arguments, environment []string, output io.Writer) error {
	command := exec.Command(path, arguments...)
	execution.ConfigureNonInteractive(command)
	command.Env = append(os.Environ(), environment...)
	command.Stdin = strings.NewReader("")
	command.Stdout = output
	command.Stderr = output
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", displayName, err)
	}
	return nil
}
