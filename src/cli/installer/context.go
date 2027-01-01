// Package installer holds what every toolbox installer receives from the program.
package installer

import (
	"fmt"
	"io"

	"github.com/MatheusFS-dev/my-toolbox/src/cli/output"
)

// Context is the installed toolbox an installer works on.
type Context struct {
	Root, Platform string
	Output         io.Writer
	Messages       *output.ToolOutput
}

// Info reports one progress line.
func (context Context) Info(message string) error {
	if context.Messages != nil {
		return context.Messages.Info(message)
	}
	_, err := fmt.Fprintln(context.Output, message)
	return err
}

// Warn reports one warning line.
func (context Context) Warn(message string) error {
	if context.Messages != nil {
		return context.Messages.Warn(message)
	}
	_, err := fmt.Fprintln(context.Output, message)
	return err
}
