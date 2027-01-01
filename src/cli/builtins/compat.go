package builtins

import (
	"github.com/MatheusFS-dev/my-toolbox/src/cli/catalog"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/execution"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/output"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/protocol"
	"io"
	"os/exec"
	"time"
)

type Command = catalog.Command
type Catalog = catalog.Catalog
type Question = protocol.Question

var ErrCancelled = protocol.ErrCancelled

func questionRequired(value bool) *bool { return protocol.QuestionRequired(value) }

type toolOutput = output.ToolOutput
type toolColorMode = output.ColorMode

const colorModeNever = output.ColorModeNever

func newToolOutput(destination io.Writer, tool string, now func() time.Time, color toolColorMode) *toolOutput {
	return output.New(destination, tool, now, color)
}
func detectToolColor(destination io.Writer) toolColorMode { return output.DetectColor(destination) }
func supportedPowerShellPath() (string, bool)             { return execution.SupportedPowerShellPath() }
func configureNonInteractive(command *exec.Cmd)           { execution.ConfigureNonInteractive(command) }
func LoadCatalogFile(path string) (Catalog, error)        { return catalog.LoadCatalogFile(path) }

func ResolveRequirements(command Command, environment string) ([]catalog.Capability, error) {
	return catalog.ResolveRequirements(command, environment)
}
