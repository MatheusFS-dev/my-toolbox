package builtins

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ToolboxBuiltins implements the built-in installers, uninstallers, and self-update.
type ToolboxBuiltins struct {
	root     string
	platform string
	version  string
	output   io.Writer
	client   *http.Client
	now      func() time.Time
	color    toolColorMode
	messages *toolOutput
	agentRun func(path string, arguments []string) (string, error)
}

// NewToolboxBuiltins constructs the production builtin executor.
//
// Args:
//   - root: Installed version payload root.
//   - platform: Validated catalog platform key.
//   - version: Current toolbox version.
//   - output: Status destination.
//
// Returns:
//   - *ToolboxBuiltins: Ready builtin executor.
func NewToolboxBuiltins(root, platform, version string, output io.Writer) *ToolboxBuiltins {
	return &ToolboxBuiltins{
		root:     root,
		platform: platform,
		version:  version,
		output:   output,
		client:   &http.Client{Timeout: 2 * time.Minute},
		now:      time.Now,
		color:    detectToolColor(output),
	}
}

// SetHTTPClient sets the client used for release requests.
func (builtins *ToolboxBuiltins) SetHTTPClient(client *http.Client) { builtins.client = client }

// Run executes one builtin command with no unmanaged terminal input.
//
// Args:
//   - name: Builtin command name, including update.
//   - arguments: Direct arguments; builtin commands currently accept none.
//
// Returns:
//   - error: Unsupported arguments, download, verification, or process failure.
func (builtins *ToolboxBuiltins) Run(name string, arguments []string) error {
	// install-superpowers receives the agents chosen in its question.
	if name == "install-superpowers" {
		return builtins.withToolOutput(name, func() error {
			return builtins.installSuperpowers(arguments)
		})
	}
	if len(arguments) != 0 {
		return fmt.Errorf("%s does not accept arguments", name)
	}
	return builtins.withToolOutput(name, func() error {
		switch name {
		case "install-stress-gpu":
			return builtins.installStressGPU()
		case "install-monitor":
			return builtins.installMonitor()
		case "uninstall-monitor":
			return builtins.uninstallMonitor()
		case "uninstall-stress-gpu":
			return builtins.uninstallStressGPU()
		case "update":
			return builtins.update()
		case "uninstall":
			return builtins.uninstall()
		default:
			return fmt.Errorf("unsupported builtin command %q", name)
		}
	})
}

func (builtins *ToolboxBuiltins) withToolOutput(name string, action func() error) error {
	color := builtins.color
	if builtins.now == nil {
		builtins.now = time.Now
		color = detectToolColor(builtins.output)
	}
	builtins.messages = newToolOutput(builtins.output, name, builtins.now, color)
	progress := "Installing..."
	if strings.HasPrefix(name, "uninstall") || name == "uninstall" {
		progress = "Removing..."
	} else if name == "update" {
		progress = "Checking for updates..."
	}
	if err := builtins.messages.Info(progress); err != nil {
		return err
	}
	if err := action(); err != nil {
		return err
	}
	return builtins.messages.Success("Completed successfully.")
}

func (builtins *ToolboxBuiltins) info(message string) error {
	if builtins.messages != nil {
		return builtins.messages.Info(message)
	}
	_, err := fmt.Fprintln(builtins.output, message)
	return err
}

func (builtins *ToolboxBuiltins) warn(message string) error {
	if builtins.messages != nil {
		return builtins.messages.Warn(message)
	}
	_, err := fmt.Fprintln(builtins.output, message)
	return err
}

// writeTemporaryInstaller writes a downloaded installer outside the managed toolbox root.
//
// Args:
//   - script: Complete installer bytes downloaded before any installed files are removed.
//   - extension: Platform script extension, either .sh or .ps1.
//
// Returns:
//   - string: Temporary installer path. The caller owns its removal.
//   - error: Temporary-file creation, write, or close failure.
func writeTemporaryInstaller(script []byte, extension string) (string, error) {
	temporaryFile, err := os.CreateTemp("", "toolbox-installer-*"+extension)
	if err != nil {
		return "", fmt.Errorf("create installer file: %w", err)
	}
	path := temporaryFile.Name()
	if _, err := temporaryFile.Write(script); err != nil {
		temporaryFile.Close()
		_ = os.Remove(path)
		return "", fmt.Errorf("write installer file: %w", err)
	}
	if err := temporaryFile.Close(); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("close installer file: %w", err)
	}
	return path, nil
}

func runClosedInput(name string, arguments, environment []string, output io.Writer) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("required command %s is unavailable", name)
	}
	return runClosedPath(path, name, arguments, environment, output)
}

func runClosedPath(path, displayName string, arguments, environment []string, output io.Writer) error {
	command := exec.Command(path, arguments...)
	configureNonInteractive(command)
	command.Env = append(os.Environ(), environment...)
	command.Stdin = strings.NewReader("")
	command.Stdout = output
	command.Stderr = output
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", displayName, err)
	}
	return nil
}

func (builtins *ToolboxBuiltins) download(url string) ([]byte, error) {
	response, err := builtins.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: HTTP %s", url, response.Status)
	}
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", url, err)
	}
	return content, nil
}

func checksumFor(content []byte, filename string) (string, error) {
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == filename {
			if _, err := hex.DecodeString(fields[0]); err != nil || len(fields[0]) != sha256.Size*2 {
				return "", fmt.Errorf("invalid SHA-256 for %s", filename)
			}
			return strings.ToLower(fields[0]), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read checksums: %w", err)
	}
	return "", fmt.Errorf("checksum for %s is missing", filename)
}

func verifyChecksum(content []byte, expected string) error {
	actual := sha256.Sum256(content)
	if hex.EncodeToString(actual[:]) != strings.ToLower(expected) {
		return fmt.Errorf("SHA-256 mismatch")
	}
	return nil
}
