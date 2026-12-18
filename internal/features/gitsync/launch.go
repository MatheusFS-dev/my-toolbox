package gitsync

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"time"

	terminaloutput "github.com/MatheusFS-dev/my-toolbox/internal/output"
)

// GraphicalSessionAvailable reports whether a browser can open on this machine.
//
// Args:
//   - environment: Toolbox environment, linux-native, linux-wsl, or windows.
//   - getenv: Environment variable lookup.
//
// Returns:
//   - bool: True on Windows and WSL, and on native Linux with DISPLAY or WAYLAND_DISPLAY set.
func GraphicalSessionAvailable(environment string, getenv func(string) string) bool {
	switch environment {
	case "windows", "linux-wsl":
		return true
	case "linux-native":
		return getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != ""
	}
	return false
}

// BrowserCommand chooses the program that opens an address in the default browser.
//
// Args:
//   - environment: Toolbox environment.
//   - lookPath: Executable lookup, exec.LookPath in production.
//   - address: Page address.
//
// Returns:
//   - string: Program name.
//   - []string: Program arguments.
func BrowserCommand(environment string, lookPath func(string) (string, error), address string) (string, []string) {
	switch environment {
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", address}
	case "linux-wsl":
		if _, err := lookPath("wslview"); err == nil {
			return "wslview", []string{address}
		}
		return "explorer.exe", []string{address}
	}
	return "xdg-open", []string{address}
}

// OpenBrowser returns a function that starts the default browser without waiting for it.
func OpenBrowser(environment string) func(address string) error {
	return func(address string) error {
		name, arguments := BrowserCommand(environment, exec.LookPath, address)
		command := exec.Command(name, arguments...)
		if err := command.Start(); err != nil {
			return err
		}
		go func() { _ = command.Wait() }()
		return nil
	}
}

// RunGitSyncGUI serves the git-sync page until it is closed.
//
// Args:
//   - ctx: Cancellation context. Ctrl+C also stops the server.
//   - runner: Git process boundary with standard input.
//   - directory: Invocation directory.
//   - environment: Toolbox environment.
//   - output: Terminal output.
//   - open: Starts the browser. A failure only produces a warning.
//
// Returns:
//   - error: No repository, listener, or server failure.
func RunGitSyncGUI(ctx context.Context, runner InputGitRunner, directory, environment string, output io.Writer, open func(address string) error) error {
	_ = environment
	messages := terminaloutput.New(output, "git-sync", time.Now, terminaloutput.DetectColor(output))
	if err := messages.Info("Checking the repository and configured remotes..."); err != nil {
		return err
	}
	if _, err := InspectRepository(ctx, runner, directory); err != nil {
		return err
	}
	key, err := NewSessionKey()
	if err != nil {
		return fmt.Errorf("create session key: %w", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen on 127.0.0.1: %w", err)
	}
	defer listener.Close()
	address := fmt.Sprintf("http://%s/%s/", listener.Addr().String(), key)
	if err := messages.Info("Opening git-sync in your browser: " + address); err != nil {
		return err
	}
	if openErr := open(address); openErr != nil {
		if err := messages.Warn("Could not open a browser; open the address above by hand."); err != nil {
			return err
		}
	}
	if err := messages.Info("Press Ctrl+C to stop."); err != nil {
		return err
	}
	session := NewSession(runner, directory, messages)
	server := NewGUIServer(session, key, guiPage)
	stopCtx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	if err := server.Serve(stopCtx, listener); err != nil {
		return err
	}
	syncs, last := session.Summary()
	if syncs == 0 {
		return messages.Info("Closed without synchronizing.")
	}
	if len(last) > 7 {
		last = last[:7]
	}
	return messages.Success(fmt.Sprintf("Synchronized %d time(s); last commit %s.", syncs, last))
}
