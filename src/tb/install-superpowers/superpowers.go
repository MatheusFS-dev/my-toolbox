// Package superpowers adds the Superpowers plugin to the installed agents.
package superpowers

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/installer"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	codexActive       = regexp.MustCompile(`(?m)^\s*superpowers@\S+\s+installed, enabled`)
	codexListed       = regexp.MustCompile(`(?m)^\s*(superpowers@\S+)`)
	claudeEntry       = regexp.MustCompile(`(\S+@\S+)\s*$`)
	antigravityActive = regexp.MustCompile(`(?m)^\s*-\s*superpowers \(enabled`)
)

// superpowersAgents lists the supported agents in the order they are handled.
var superpowersAgents = []struct{ name, title, binary string }{
	{"claude", "Claude", "claude"},
	{"codex", "Codex", "codex"},
	{"antigravity", "Antigravity", "agy"},
}

// setup is one run of the installer.
type setup struct {
	installer.Context
	// agentRun replaces the agent programs in tests.
	agentRun func(path string, arguments []string) (string, error)
}

// Install adds the Superpowers plugin to each chosen agent.
//
// An agent that is not installed is skipped with a warning, and a failure for one
// agent does not stop the others.
//
// Args:
//   - names: Agent names: claude, codex, or antigravity.
//
// Returns:
//   - error: No or unknown names, no chosen agent installed, or the failed plugin
//     commands with their retry commands.
func Install(context installer.Context, agents []string) error {
	return (&setup{Context: context}).install(agents)
}

func (run *setup) install(names []string) error {
	chosen := map[string]bool{}
	for _, name := range names {
		chosen[name] = true
	}
	known := 0
	for _, agent := range superpowersAgents {
		if chosen[agent.name] {
			known++
		}
	}
	if known == 0 || known != len(chosen) {
		return fmt.Errorf("install-superpowers needs one or more of claude, codex, and antigravity, got %q", names)
	}
	installed := 0
	failures := []error{}
	for _, agent := range superpowersAgents {
		if !chosen[agent.name] {
			continue
		}
		path := run.findAgent(agent.binary)
		if path == "" {
			if err := run.Warn(agent.title + " is not installed, so it was skipped. Run tb setup-agents first."); err != nil {
				return err
			}
			continue
		}
		installed++
		if err := run.addSuperpowers(agent.title, agent.binary, path); err != nil {
			failures = append(failures, err)
		}
	}
	if installed == 0 {
		return fmt.Errorf("none of the chosen agents is installed; run tb setup-agents first")
	}
	return errors.Join(failures...)
}

// addSuperpowers adds the plugin to one installed agent unless it is already active.
//
// Args:
//   - title: Agent name shown to the user.
//   - binary: Agent executable name: codex, claude, or agy.
//   - path: Resolved agent path.
//
// Returns:
//   - error: A failed plugin command with its retry command.
func (run *setup) addSuperpowers(title, binary, path string) error {
	listing := run.pluginListing(path)
	if superpowersActive(binary, listing) {
		return run.Info(title + ": Superpowers is already installed.")
	}
	if err := run.Info(title + ": adding Superpowers..."); err != nil {
		return err
	}
	var add []string
	switch binary {
	case "codex":
		// The marketplace name depends on how the user signed in.
		plugin := "superpowers@openai-curated"
		if listed := codexListed.FindStringSubmatch(listing); listed != nil {
			plugin = listed[1]
		}
		add = []string{"plugin", "add", plugin}
	case "claude":
		add = []string{"plugin", "install", "superpowers@claude-plugins-official", "--scope", "user"}
	default:
		add = []string{"plugin", "install", "https://github.com/obra/superpowers"}
	}
	_, err := run.runAgent(path, add)
	// An installed but disabled Claude Code copy is not enabled by `install`.
	if err == nil && binary == "claude" && !superpowersActive(binary, run.pluginListing(path)) {
		_, err = run.runAgent(path, []string{"plugin", "enable", "superpowers@claude-plugins-official"})
	}
	if err != nil {
		return fmt.Errorf("could not add Superpowers to %s; retry with: %s %s: %w", title, binary, strings.Join(add, " "), err)
	}
	return nil
}

// findAgent returns the agent path from PATH or from its vendor install folder, or "".
func (run *setup) findAgent(binary string) string {
	if path, err := exec.LookPath(binary); err == nil {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	candidate := filepath.Join(home, ".local", "bin", binary)
	if strings.HasPrefix(run.Platform, "windows") {
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			local = filepath.Join(home, "AppData", "Local")
		}
		switch binary {
		case "codex":
			candidate = filepath.Join(local, "Programs", "OpenAI", "Codex", "bin", binary)
		case "agy":
			candidate = filepath.Join(local, "agy", "bin", binary)
		}
		candidate += ".exe"
	}
	// LookPath on a full path also checks that the file can be executed.
	if path, err := exec.LookPath(candidate); err == nil {
		return path
	}
	return ""
}

func (run *setup) pluginListing(path string) string {
	listing, err := run.runAgent(path, []string{"plugin", "list"})
	if err != nil {
		return ""
	}
	return listing
}

// runAgent captures `plugin list` and streams every other command, with closed input.
func (run *setup) runAgent(path string, arguments []string) (string, error) {
	if run.agentRun != nil {
		return run.agentRun(path, arguments)
	}
	if arguments[len(arguments)-1] != "list" {
		return "", installer.RunClosedPath(path, filepath.Base(path), arguments, nil, run.Output)
	}
	listing := &bytes.Buffer{}
	err := installer.RunClosedPath(path, filepath.Base(path), arguments, nil, listing)
	return listing.String(), err
}

func superpowersActive(binary, listing string) bool {
	switch binary {
	case "codex":
		return codexActive.MatchString(listing)
	case "agy":
		return antigravityActive.MatchString(listing)
	}
	name := ""
	for _, line := range strings.Split(listing, "\n") {
		if entry := claudeEntry.FindStringSubmatch(line); entry != nil {
			name = entry[1]
		} else if strings.HasPrefix(name, "superpowers@") && strings.Contains(line, "Status:") &&
			!strings.Contains(line, "disabled") &&
			(strings.Contains(line, "enabled") || strings.Contains(line, "loaded")) {
			return true
		}
	}
	return false
}
