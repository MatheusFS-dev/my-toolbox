package builtins

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// superpowersFixture puts one fake agent file in its vendor install folder, with an empty PATH.
func superpowersFixture(t *testing.T, binary string, listings []string, fail string) (*ToolboxBuiltins, *bytes.Buffer, *[]string) {
	t.Helper()
	home := t.TempDir()
	platform := "linux-amd64"
	folder := filepath.Join(home, ".local", "bin")
	if runtime.GOOS == "windows" {
		platform = "windows-amd64"
		binary, folder = binary+".exe", map[string]string{
			"codex":  filepath.Join(home, "local", "Programs", "OpenAI", "Codex", "bin"),
			"claude": folder,
			"agy":    filepath.Join(home, "local", "agy", "bin"),
			"":       folder,
		}[binary]
	}
	t.Setenv("PATH", "")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
	if listings != nil {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, binary), []byte("fake"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	output := &bytes.Buffer{}
	calls := &[]string{}
	builtins := NewToolboxBuiltins(home, platform, "3.0.0", output)
	builtins.agentRun = func(path string, arguments []string) (string, error) {
		call := strings.Join(arguments, " ")
		*calls = append(*calls, call)
		if call == "plugin list" {
			listing := listings[0]
			if len(listings) > 1 {
				listings = listings[1:]
			}
			return listing, nil
		}
		if fail != "" && strings.HasPrefix(call, fail) {
			return "", errors.New("exit status 1")
		}
		return "", nil
	}
	return builtins, output, calls
}

func TestSuperpowersInstallsOnlyWhenNotActive(t *testing.T) {
	const claudeDisabled = "  > superpowers@claude-plugins-official\n    Status: x disabled\n"
	const claudeLoaded = "  > superpowers@anthropic-plugin-directory\n    Status: x disabled\n\n  > superpowers@synced\n    Status: v loaded\n"
	for _, test := range []struct {
		name, agent, binary string
		listings, calls       []string
	}{
		{"codex active", "codex", "codex",
			[]string{"superpowers@openai-curated-remote   installed, enabled  7.1.0"},
			[]string{"plugin list"}},
		{"codex listed but not installed", "codex", "codex",
			[]string{"superpowers@openai-curated-remote   not installed  7.1.0"},
			[]string{"plugin list", "plugin add superpowers@openai-curated-remote"}},
		{"codex unlisted", "codex", "codex",
			[]string{""},
			[]string{"plugin list", "plugin add superpowers@openai-curated"}},
		{"claude loaded copy", "claude", "claude",
			[]string{claudeLoaded},
			[]string{"plugin list"}},
		{"claude disabled copy", "claude", "claude",
			[]string{claudeDisabled},
			[]string{"plugin list", "plugin install superpowers@claude-plugins-official --scope user", "plugin list", "plugin enable superpowers@claude-plugins-official"}},
		{"antigravity active", "antigravity", "agy",
			[]string{"Installed plugins:\n- superpowers (enabled, 6.3.0)\n"},
			[]string{"plugin list"}},
		{"antigravity absent", "antigravity", "agy",
			[]string{"Installed plugins:\n"},
			[]string{"plugin list", "plugin install https://github.com/obra/superpowers"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			builtins, output, calls := superpowersFixture(t, test.binary, test.listings, "")
			if err := builtins.Run("install-superpowers", []string{test.agent}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(*calls, test.calls) {
				t.Fatalf("calls = %q, want %q", *calls, test.calls)
			}
			if strings.Count(output.String(), "SUCCESS") != 1 {
				t.Fatalf("output = %q", output)
			}
		})
	}
}

func TestSuperpowersFailureNamesTheRetryCommand(t *testing.T) {
	builtins, _, _ := superpowersFixture(t, "agy", []string{""}, "plugin install")
	err := builtins.Run("install-superpowers", []string{"antigravity"})
	if err == nil || !strings.Contains(err.Error(), "agy plugin install https://github.com/obra/superpowers") {
		t.Fatalf("error = %v", err)
	}
}

// addAgent puts one more fake agent in its vendor install folder of the fixture home.
func addAgent(t *testing.T, binary string) {
	t.Helper()
	home, local := os.Getenv("HOME"), os.Getenv("LOCALAPPDATA")
	path := filepath.Join(home, ".local", "bin", binary)
	if runtime.GOOS == "windows" {
		switch binary {
		case "codex":
			path = filepath.Join(local, "Programs", "OpenAI", "Codex", "bin", binary)
		case "agy":
			path = filepath.Join(local, "agy", "bin", binary)
		}
		path += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestSuperpowersSkipsAMissingAgent(t *testing.T) {
	const claudeLoaded = "  > superpowers@synced\n    Status: v loaded\n"
	builtins, output, calls := superpowersFixture(t, "claude", []string{claudeLoaded}, "")
	if err := builtins.Run("install-superpowers", []string{"claude", "codex"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"INFO] Claude: Superpowers is already installed.",
		"WARN] Codex is not installed, so it was skipped. Run tb setup-agents first.",
	} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("output missing %q: %q", want, output)
		}
	}
	if strings.Count(output.String(), "SUCCESS") != 1 || !reflect.DeepEqual(*calls, []string{"plugin list"}) {
		t.Fatalf("output = %q, calls = %q", output, *calls)
	}
}

func TestSuperpowersFailsWhenNoAgentIsInstalled(t *testing.T) {
	builtins, output, calls := superpowersFixture(t, "codex", nil, "")
	err := builtins.Run("install-superpowers", []string{"claude", "codex"})
	if err == nil || !strings.Contains(err.Error(), "tb setup-agents") || len(*calls) != 0 {
		t.Fatalf("error = %v, calls = %q", err, *calls)
	}
	if strings.Contains(output.String(), "SUCCESS") {
		t.Fatalf("output = %q", output)
	}
}

func TestSuperpowersContinuesAfterOneFailure(t *testing.T) {
	builtins, output, calls := superpowersFixture(t, "claude", []string{""}, "plugin install")
	addAgent(t, "codex")
	// The order is fixed, whatever order the names arrive in.
	err := builtins.Run("install-superpowers", []string{"codex", "claude"})
	want := "claude plugin install superpowers@claude-plugins-official --scope user"
	if err == nil || !strings.Contains(err.Error(), "Claude") || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "Codex") {
		t.Fatalf("error = %v", err)
	}
	wantCalls := []string{"plugin list", "plugin install superpowers@claude-plugins-official --scope user", "plugin list", "plugin add superpowers@openai-curated"}
	if !reflect.DeepEqual(*calls, wantCalls) {
		t.Fatalf("calls = %q", *calls)
	}
	if !strings.Contains(output.String(), "INFO] Codex: adding Superpowers...") || strings.Contains(output.String(), "SUCCESS") {
		t.Fatalf("output = %q", output)
	}
}

func TestSuperpowersRejectsBadAgentNames(t *testing.T) {
	builtins, _, calls := superpowersFixture(t, "codex", []string{""}, "")
	for _, names := range [][]string{nil, {"cursor"}, {"codex", "cursor"}} {
		if err := builtins.Run("install-superpowers", names); err == nil {
			t.Fatalf("Run(%q) succeeded", names)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("calls = %q", *calls)
	}
}
