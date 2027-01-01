package app

import (
	"github.com/MatheusFS-dev/my-toolbox/src/cli/builtins"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/semver"
	"github.com/MatheusFS-dev/my-toolbox/src/tb/monitor"
	"github.com/MatheusFS-dev/my-toolbox/src/tb/stress-gpu"
	"io"
)

type ToolboxBuiltins = builtins.ToolboxBuiltins

func NewToolboxBuiltins(root, platform, version string, output io.Writer) *ToolboxBuiltins {
	return builtins.NewToolboxBuiltins(root, platform, version, output)
}
func runPlatformCleanup() (bool, error) { return builtins.RunPlatformCleanup() }
func runMonitorCLI(root, version string, arguments []string, input io.Reader, output, errorOutput io.Writer) int {
	return monitor.RunCLI(root, version, arguments, input, output, errorOutput)
}
func monitorInstalled() (bool, error)                  { return monitor.Installed() }
func monitorUpdateNeeded(root string) (bool, error)    { return monitor.UpdateNeeded(root) }
func stressGPUInstalled(platform string) (bool, error) { return stressgpu.Installed(platform) }

func toolboxDataRoot(platform string) (string, error) { return builtins.ToolboxDataRoot(platform) }
func parseVersion(version string) ([3]int, error)     { return semver.Parse(version) }

const linuxToolboxWrapper = builtins.LinuxToolboxWrapper
const toolboxLinuxInstallerURL = builtins.ToolboxLinuxInstallerURL
