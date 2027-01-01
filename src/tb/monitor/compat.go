package monitor

import (
	"io"
	"time"

	"github.com/MatheusFS-dev/my-toolbox/src/cli/execution"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/output"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/protocol"
)

var ErrCancelled = protocol.ErrCancelled

type toolOutput = output.ToolOutput
type toolColorMode = output.ColorMode

const colorModeNever = output.ColorModeNever

func newToolOutput(destination io.Writer, tool string, now func() time.Time, color toolColorMode) *toolOutput {
	return output.New(destination, tool, now, color)
}
func detectToolColor(destination io.Writer) toolColorMode { return output.DetectColor(destination) }
func regularFile(path string) bool                        { return execution.RegularFile(path) }
func supportsPythonVersion(path string, prefixArguments []string, condition string) bool {
	return execution.SupportsPythonVersion(path, prefixArguments, condition)
}
