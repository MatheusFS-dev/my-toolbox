package builtins

import (
	"encoding/json"
	"fmt"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/installer"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/semver"
	"os"
	"path/filepath"
	"strings"
)

const toolboxRepository = "MatheusFS-dev/my-toolbox"

const (
	toolboxLinuxInstallerURL   = "https://matheusfs-dev.github.io/my-toolbox/install.sh"
	toolboxWindowsInstallerURL = "https://matheusfs-dev.github.io/my-toolbox/install.ps1"
)

// update checks for a newer release and stages it through the bootstrap installer.
// The active version remains available while the installer validates and publishes
// its replacement, including on Windows where the running executable is locked.
//
// Args: None.
//
// Returns:
//   - error: Release lookup, version validation, installer download, managed
//     path validation, installer execution, or status-output failure.
func (builtins *ToolboxBuiltins) update() error {
	var release struct {
		TagName string `json:"tag_name"`
	}
	metadata, err := builtins.download("https://api.github.com/repos/" + toolboxRepository + "/releases/latest")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(metadata, &release); err != nil {
		return fmt.Errorf("decode latest toolbox release: %w", err)
	}
	if release.TagName == "" {
		return fmt.Errorf("latest toolbox release is missing tag_name")
	}
	latest := strings.TrimPrefix(release.TagName, "v")
	localInstall := strings.Contains(builtins.version, "-local.")
	if !localInstall {
		comparison, err := semver.Compare(latest, builtins.version)
		if err != nil {
			return err
		}
		if comparison == 0 {
			return builtins.info(fmt.Sprintf("Toolbox %s is already current.", latest))
		}
		if comparison < 0 {
			return fmt.Errorf("latest release %s is older than installed version %s", latest, builtins.version)
		}
	}

	installerURL := toolboxLinuxInstallerURL
	extension := ".sh"
	if builtins.platform == "windows-amd64" {
		installerURL = toolboxWindowsInstallerURL
		extension = ".ps1"
	} else if builtins.platform != "linux-amd64" && builtins.platform != "linux-arm64" {
		return fmt.Errorf("unsupported update platform %s", builtins.platform)
	}
	script, err := builtins.download(installerURL)
	if err != nil {
		return err
	}
	installerPath, err := writeTemporaryInstaller(script, extension)
	if err != nil {
		return err
	}
	if localInstall {
		// Local builds are replaced by a clean uninstall followed by a fresh
		// release install. On Windows the detached helper owns the installer file.
		if err := builtins.info(fmt.Sprintf("Replacing local version %s with release %s.", builtins.version, latest)); err != nil {
			os.Remove(installerPath)
			return err
		}
		_, err := builtins.remove(installerPath)
		if err != nil || builtins.platform != "windows-amd64" {
			os.Remove(installerPath)
		}
		return err
	}
	defer os.Remove(installerPath)
	if err := builtins.validateUpdateInstallation(); err != nil {
		return err
	}
	environment := []string{"TOOLBOX_UPDATE=1", "TOOLBOX_EXPECTED_VERSION=" + latest}
	if builtins.platform == "windows-amd64" {
		powershell, exists := supportedPowerShellPath()
		if !exists {
			return fmt.Errorf("required Windows PowerShell 5.1 or PowerShell 7 is unavailable")
		}
		return installer.RunClosedPath(powershell, "PowerShell", []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", installerPath}, environment, builtins.output)
	}
	return installer.RunClosedInput("bash", []string{installerPath}, environment, builtins.output)
}

// validateUpdateInstallation checks installation ownership without removing files.
func (builtins *ToolboxBuiltins) validateUpdateInstallation() error {
	dataRoot, err := ToolboxDataRoot(builtins.platform)
	if err != nil {
		return err
	}
	expectedRoot, err := filepath.Abs(filepath.Join(dataRoot, "versions", builtins.version))
	if err != nil {
		return fmt.Errorf("resolve installed version directory: %w", err)
	}
	actualRoot, err := filepath.Abs(builtins.root)
	if err != nil {
		return fmt.Errorf("resolve executable root: %w", err)
	}
	pathsMatch := actualRoot == expectedRoot
	wrapper := filepath.Join(dataRoot, "bin", "tb.cmd")
	expectedWrapper := windowsToolboxWrapper
	if builtins.platform == "windows-amd64" {
		pathsMatch = strings.EqualFold(actualRoot, expectedRoot)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		wrapper = filepath.Join(home, ".local", "bin", "tb")
		expectedWrapper = linuxToolboxWrapper
	}
	if !pathsMatch {
		return fmt.Errorf("refusing to update outside installed version directory %s", expectedRoot)
	}
	owned, err := isOwnedToolboxWrapper(wrapper, expectedWrapper)
	if err != nil {
		return err
	}
	if !owned {
		return fmt.Errorf("refusing to update with unrecognized wrapper %s", wrapper)
	}
	return nil
}

// toolboxDataRoot resolves the managed data directory for one platform.
//
// Args:
//   - platform: Validated platform key. windows-amd64 uses LOCALAPPDATA;
//     Linux platforms use XDG_DATA_HOME when set or ~/.local/share otherwise.
//
// Returns:
//   - string: Absolute or home-derived my-toolbox data directory.
//   - error: Missing LOCALAPPDATA or user-home lookup failure.
func ToolboxDataRoot(platform string) (string, error) {
	if platform == "windows-amd64" {
		root := os.Getenv("LOCALAPPDATA")
		if root == "" {
			return "", fmt.Errorf("LOCALAPPDATA is not set")
		}
		return filepath.Join(root, "my-toolbox"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home: %w", err)
	}
	if root := os.Getenv("XDG_DATA_HOME"); root != "" {
		return filepath.Join(root, "my-toolbox"), nil
	}
	return filepath.Join(home, ".local", "share", "my-toolbox"), nil
}

const ToolboxLinuxInstallerURL = toolboxLinuxInstallerURL
