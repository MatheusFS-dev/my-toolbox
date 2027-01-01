package execution

import (
	"bytes"
	"fmt"
	"github.com/MatheusFS-dev/my-toolbox/internal/catalog"
	"github.com/MatheusFS-dev/my-toolbox/internal/protocol"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type unusedBuiltins struct{}

func (unusedBuiltins) Run(string, []string) error {
	return nil
}

func TestInteractiveCatalogCommandIsReadyWithoutDefaultArguments(t *testing.T) {
	catalog, err := catalog.LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	command, exists := catalog.Find("copy-default-agents-files")
	if !exists {
		t.Fatal("copy-default-agents-files is missing")
	}
	executor := ProcessExecutor{Builtins: unusedBuiltins{}}
	response, err := executor.Questions(command, map[string]any{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if response.Status != "ready" {
		t.Fatalf("response = %#v, want ready", response)
	}
}

func TestPreflightAggregatesMissingCapabilitiesWithExactRemediation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test controls a POSIX PATH")
	}
	t.Setenv("PATH", t.TempDir())
	command := Command{
		Name: "setup", Protocol: "interactive-script", Elevation: "sudo",
		Environments: []string{"linux-native"},
	}
	executor := ProcessExecutor{Platform: "linux-amd64", Environment: "linux-native", Builtins: unusedBuiltins{}}
	err := executor.Preflight(command)
	if err == nil {
		t.Fatal("Preflight() succeeded")
	}
	for _, text := range []string{"- Bash", "Install Bash and ensure 'bash' is on PATH.", "- sudo", "Install sudo and ensure 'sudo' is on PATH."} {
		if !strings.Contains(err.Error(), text) {
			t.Fatalf("Preflight() error = %q, want containing %q", err, text)
		}
	}
}

func TestInteractiveCommandRejectsDirectUserArguments(t *testing.T) {
	command := testInteractiveCommand(nil)
	executor := ProcessExecutor{Builtins: unusedBuiltins{}}
	if _, err := executor.Questions(command, map[string]any{}, []string{"unexpected"}); err == nil || !strings.Contains(err.Error(), "does not accept arguments") {
		t.Fatalf("Questions() error = %v", err)
	}
}

func TestInteractiveCommandRequestsAndValidatesDefaultModeConfirmation(t *testing.T) {
	command := testInteractiveCommand([]string{"--defaults"})
	executor := ProcessExecutor{Builtins: unusedBuiltins{}}
	response, err := executor.Questions(command, map[string]any{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if response.Status != "question" || response.Question == nil {
		t.Fatalf("response = %#v, want question", response)
	}
	if response.Question.ID != "use-default-arguments" || response.Question.Type != "confirm" || response.Question.Title != "Use all default values for setup?" {
		t.Fatalf("question = %#v", response.Question)
	}
	answers := map[string]any{response.Question.ID: "yes"}
	if _, err := executor.Questions(command, answers, nil); err == nil || !strings.Contains(err.Error(), "boolean") {
		t.Fatalf("Questions() error = %v, want boolean validation", err)
	}
	for _, confirmed := range []bool{false, true} {
		response, err := executor.Questions(command, map[string]any{"use-default-arguments": confirmed}, nil)
		if err != nil || response.Status != "ready" {
			t.Fatalf("Questions(%t) = %#v, %v, want ready", confirmed, response, err)
		}
	}
}

func TestInteractiveCommandForwardsDefaultArgumentsOnlyWhenConfirmed(t *testing.T) {
	root := t.TempDir()
	writeInteractiveTestScript(t, root)
	command := testInteractiveCommand([]string{"--defaults"})

	for _, test := range []struct {
		name   string
		answer bool
		want   string
	}{
		{name: "confirmed", answer: true, want: "arguments=--defaults\n"},
		{name: "declined", answer: false, want: "arguments=\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			executor := ProcessExecutor{
				Root:     root,
				Platform: "linux-amd64",
				Builtins: unusedBuiltins{},
				Input:    strings.NewReader("input\n"),
				Output:   stdout,
				Error:    io.Discard,
			}
			answers := map[string]any{"use-default-arguments": test.answer}
			if err := executor.Run(command, answers, nil); err != nil {
				t.Fatal(err)
			}
			output := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
			if !strings.Contains(output, test.want) {
				t.Fatalf("stdout = %q, want containing %q", stdout.String(), test.want)
			}
		})
	}
}

func TestInteractiveCommandUsesAttachedStandardStreams(t *testing.T) {
	root := t.TempDir()
	writeInteractiveTestScript(t, root)
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	executor := ProcessExecutor{
		Root:     root,
		Platform: "linux-amd64",
		Builtins: unusedBuiltins{},
		Input:    strings.NewReader("terminal input\n"),
		Output:   stdout,
		Error:    stderr,
	}
	if err := executor.Run(testInteractiveCommand(nil), map[string]any{}, nil); err != nil {
		t.Fatal(err)
	}
	standardOutput := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
	standardError := strings.ReplaceAll(stderr.String(), "\r\n", "\n")
	if !strings.Contains(standardOutput, "stdin=terminal input") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(standardOutput, "arguments=\n") {
		t.Fatalf("stdout contains unexpected script arguments: %q", stdout.String())
	}
	if standardError != "script stderr\n" {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestInteractiveBashScriptForwardsArgumentsAndAttachedStreams(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test requires a POSIX Bash executable")
	}
	root := t.TempDir()
	script := filepath.Join(root, "script.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nread value\nprintf 'stdin=%s\\n' \"$value\"\nprintf 'arguments=%s\\n' \"$*\"\nprintf 'script stderr\\n' >&2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	command := Command{Name: "script", Protocol: "interactive-script", Entrypoints: map[string][]string{"linux-amd64": {"bash-script", "script.sh"}}}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	executor := ProcessExecutor{Root: root, Platform: "linux-amd64", Builtins: unusedBuiltins{}, Input: strings.NewReader("terminal input\n"), Output: stdout, Error: stderr}

	if err := executor.Run(command, map[string]any{}, []string{"one", "two words"}); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "stdin=terminal input\narguments=one two words\n" || stderr.String() != "script stderr\n" {
		t.Fatalf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
	}
}

func TestInteractiveSudoScriptUsesSudoBashSeparator(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake sudo executable is a POSIX shell script")
	}
	root := t.TempDir()
	bin := t.TempDir()
	recorder := filepath.Join(root, "arguments.txt")
	if err := os.WriteFile(filepath.Join(bin, "sudo"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$RECORDER\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("RECORDER", recorder)
	command := Command{Name: "script", Protocol: "interactive-script", Elevation: "sudo", Entrypoints: map[string][]string{"linux-amd64": {"bash-script", "script.sh"}}}
	executor := ProcessExecutor{Root: root, Platform: "linux-amd64", Builtins: unusedBuiltins{}, Input: strings.NewReader(""), Output: io.Discard, Error: io.Discard}

	if err := executor.Run(command, map[string]any{}, []string{"argument"}); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(recorder)
	if err != nil {
		t.Fatal(err)
	}
	want := "--\nbash\n" + filepath.Join(root, "script.sh") + "\nargument\n"
	if string(content) != want {
		t.Fatalf("sudo arguments = %q, want %q", content, want)
	}
}

func TestInteractivePowerShellScriptUsesPortableInvocation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake PowerShell executable is a POSIX shell script")
	}
	root := t.TempDir()
	bin := t.TempDir()
	recorder := filepath.Join(root, "arguments.txt")
	if err := os.WriteFile(filepath.Join(bin, "powershell.exe"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$RECORDER\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("RECORDER", recorder)
	command := Command{Name: "script", Protocol: "interactive-script", Entrypoints: map[string][]string{"windows-amd64": {"powershell-script", "script.ps1"}}}
	executor := ProcessExecutor{Root: root, Platform: "windows-amd64", Builtins: unusedBuiltins{}, Input: strings.NewReader(""), Output: io.Discard, Error: io.Discard}

	if err := executor.Run(command, map[string]any{}, []string{"argument"}); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(recorder)
	if err != nil {
		t.Fatal(err)
	}
	want := "-NoLogo\n-NoProfile\n-ExecutionPolicy\nBypass\n-File\n" + filepath.Join(root, "script.ps1") + "\nargument\n"
	if string(content) != want {
		t.Fatalf("PowerShell arguments = %q, want %q", content, want)
	}
}

func TestInteractiveCommandSelectsPlatformInterpreterAndFallbackScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Python launchers are POSIX shell scripts")
	}
	root := t.TempDir()
	bin := t.TempDir()
	interpreter := []byte("#!/bin/sh\n[ \"$1\" = -c ] && exit 0\n[ \"$2\" = -c ] && exit 0\nprintf 'arguments=%s\\n' \"$*\"\n")
	for _, name := range []string{"python3", "py"} {
		if err := os.WriteFile(filepath.Join(bin, name), interpreter, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	command := testInteractiveCommand(nil)
	command.Entrypoints["windows-amd64"] = []string{"python-script", "windows.py"}

	for _, test := range []struct {
		name     string
		platform string
		want     string
	}{
		{name: "Linux python3", platform: "linux-amd64", want: filepath.Join(root, "script.py") + "\n"},
		{name: "Windows py launcher", platform: "windows-amd64", want: "-3 " + filepath.Join(root, "windows.py") + "\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			executor := ProcessExecutor{
				Root:     root,
				Platform: test.platform,
				Builtins: unusedBuiltins{},
				Input:    strings.NewReader(""),
				Output:   stdout,
				Error:    io.Discard,
			}
			if err := executor.Run(command, map[string]any{}, nil); err != nil {
				t.Fatal(err)
			}
			if stdout.String() != "arguments="+test.want {
				t.Fatalf("stdout = %q, want %q", stdout.String(), "arguments="+test.want)
			}
		})
	}
}

func TestSelectPythonPrefersSupportedPython3OnLinux(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Python interpreters are POSIX shell scripts")
	}
	bin := t.TempDir()
	writePythonProbe(t, bin, "python3", 3, 9)
	t.Setenv("PATH", bin)

	interpreter, err := selectPython("linux-amd64")
	if err != nil {
		t.Fatal(err)
	}
	if interpreter[0] != filepath.Join(bin, "python3") || len(interpreter) != 1 {
		t.Fatalf("selectPython() = %v, want supported Python 3", interpreter)
	}
}

func TestSelectPythonIgnoresPython27(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Python interpreters are POSIX shell scripts")
	}
	bin := t.TempDir()
	writePythonProbe(t, bin, "python2.7", 2, 7)
	t.Setenv("PATH", bin)

	if interpreter, err := selectPython("linux-amd64"); err == nil {
		t.Fatalf("selectPython() = %v, want Python 2.7 rejected", interpreter)
	}
}

func TestSelectPythonRejectsPython38(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Python interpreters are POSIX shell scripts")
	}
	bin := t.TempDir()
	writePythonProbe(t, bin, "python3", 3, 8)
	t.Setenv("PATH", bin)

	_, err := selectPython("linux-amd64")
	if err == nil || !strings.Contains(err.Error(), "install Python 3.9 or newer") {
		t.Fatalf("selectPython() error = %v, want Python 3.8 rejected", err)
	}
}

func TestSelectPythonReportsAcceptedLinuxVersions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Python interpreter is a POSIX shell script")
	}
	bin := t.TempDir()
	writePythonProbe(t, bin, "python3", 3, 8)
	t.Setenv("PATH", bin)

	_, err := selectPython("linux-amd64")
	if err == nil || !strings.Contains(err.Error(), "install Python 3.9 or newer") {
		t.Fatalf("selectPython() error = %v, want accepted Linux versions", err)
	}
}

func TestSelectPythonAcceptsPython39OnWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Python launchers are POSIX shell scripts")
	}
	bin := t.TempDir()
	writePythonProbe(t, bin, "py", 3, 9)
	t.Setenv("PATH", bin)

	interpreter, err := selectPython("windows-amd64")
	if err != nil {
		t.Fatal(err)
	}
	if interpreter[0] != filepath.Join(bin, "py") || !reflect.DeepEqual(interpreter[1:], []string{"-3"}) {
		t.Fatalf("selectPython() = %v, want Windows Python 3.9", interpreter)
	}
}

func TestSelectPythonReportsPython39RequirementOnWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Python launchers are POSIX shell scripts")
	}
	bin := t.TempDir()
	writePythonProbe(t, bin, "py", 3, 8)
	writePythonProbe(t, bin, "python", 3, 8)
	t.Setenv("PATH", bin)

	_, err := selectPython("windows-amd64")
	if err == nil || !strings.Contains(err.Error(), "Python 3.9 or newer") {
		t.Fatalf("selectPython() error = %v, want Windows Python 3.9 requirement", err)
	}
}

func testInteractiveCommand(defaultArguments []string) Command {
	return Command{
		Name:             "setup",
		Package:          "test",
		Visibility:       "list",
		Protocol:         "interactive-python",
		DefaultArguments: defaultArguments,
		Entrypoints: map[string][]string{
			"linux-amd64": {"python-script", "script.py", "script.py"},
		},
	}
}

func writeInteractiveTestScript(t *testing.T, root string) {
	t.Helper()
	script := []byte("import sys\nvalue = input()\nprint('stdin=' + value)\nprint('arguments=' + ' '.join(sys.argv[1:]))\nprint('script stderr', file=sys.stderr)\n")
	if err := os.WriteFile(filepath.Join(root, "script.py"), script, 0o644); err != nil {
		t.Fatal(err)
	}
}

func writePythonProbe(t *testing.T, bin, name string, major, minor int) {
	t.Helper()
	script := []byte(fmt.Sprintf(`#!/bin/sh
case "$*" in
  *"(3, 11)"*) [ %d -gt 3 ] || { [ %d -eq 3 ] && [ %d -ge 11 ]; } ;;
  *"(3, 9)"*) [ %d -gt 3 ] || { [ %d -eq 3 ] && [ %d -ge 9 ]; } ;;
  *"(2, 7)"*) [ %d -eq 2 ] && [ %d -eq 7 ] ;;
  *toml*) exit 0 ;;
  *) exit 1 ;;
esac
`, major, major, minor, major, major, minor, major, minor))
	if err := os.WriteFile(filepath.Join(bin, name), script, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestOverleafSyncWithoutGraphicalSessionUsesTerminalWorkflow(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Chdir(t.TempDir())
	var output bytes.Buffer
	executor := ProcessExecutor{Environment: "linux-native", Builtins: unusedBuiltins{}, Input: strings.NewReader("1\n"), Output: &output, Error: &output}
	err := executor.Run(Command{Name: "overleaf-sync"}, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "no Git working tree was found") {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(output.String(), " overleaf-sync INFO] No graphical session was found; using the terminal workflow.") {
		t.Fatalf("output = %q", output.String())
	}
	if !strings.HasPrefix(output.String(), "\n[") || strings.Contains(output.String(), "\n\n") {
		t.Fatalf("output has stray empty lines: %q", output.String())
	}
}

func TestOverleafSyncRejectsArguments(t *testing.T) {
	executor := ProcessExecutor{Environment: "linux-native", Builtins: unusedBuiltins{}}
	err := executor.Run(Command{Name: "overleaf-sync"}, nil, []string{"extra"})
	if err == nil || err.Error() != "overleaf-sync does not accept arguments" {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestSetupAgentsAsksForAgentsWithAllChecked(t *testing.T) {
	catalog, err := catalog.LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	command, exists := catalog.Find("setup-agents")
	if !exists {
		t.Fatal("setup-agents is missing")
	}
	response, err := ProcessExecutor{Builtins: unusedBuiltins{}}.Questions(command, map[string]any{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := &Question{
		ID:    "agents",
		Type:  "multiple",
		Title: "Which agents do you want to set up?",
		Options: []protocol.Option{
			{Value: "claude", Label: "Claude"},
			{Value: "codex", Label: "Codex"},
			{Value: "antigravity", Label: "Antigravity"},
		},
		Default:  []any{"claude", "codex", "antigravity"},
		Required: questionRequired(true),
	}
	if response.Status != "question" || !reflect.DeepEqual(response.Question, want) {
		t.Fatalf("response = %#v, question = %#v", response, response.Question)
	}
	response, err = ProcessExecutor{Builtins: unusedBuiltins{}}.Questions(command, map[string]any{"agents": []string{"codex"}}, nil)
	if err != nil || response.Status != "ready" {
		t.Fatalf("response = %#v, error = %v", response, err)
	}
}

func TestSetupAgentsPassesTheChosenAgents(t *testing.T) {
	root := t.TempDir()
	script := "import sys\nprint(','.join(sys.argv[1:]))\n"
	if err := os.WriteFile(filepath.Join(root, "install_agents.py"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	platform := runtime.GOOS + "-amd64"
	command := Command{
		Name: "setup-agents", Protocol: "interactive-python",
		Entrypoints: map[string][]string{platform: {"python-script", "install_agents.py"}},
	}
	stdout := &bytes.Buffer{}
	executor := ProcessExecutor{
		Root: root, Platform: platform, Builtins: unusedBuiltins{},
		Input: strings.NewReader(""), Output: stdout, Error: io.Discard,
	}
	if err := executor.Run(command, map[string]any{"agents": []string{"codex", "claude"}}, nil); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(stdout.String()); got != "claude,codex" {
		t.Fatalf("script arguments = %q, want claude,codex", got)
	}
	for _, answers := range []map[string]any{{}, {"agents": []string{}}, {"agents": []string{"cursor"}}} {
		if err := executor.Run(command, answers, nil); err == nil {
			t.Fatalf("Run(%v) succeeded", answers)
		}
	}
}

type recordingBuiltins struct {
	name      string
	arguments []string
}

func (builtins *recordingBuiltins) Run(name string, arguments []string) error {
	builtins.name, builtins.arguments = name, arguments
	return nil
}

func TestInstallSuperpowersAsksForAgentsWithAllChecked(t *testing.T) {
	catalog, err := catalog.LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	command, exists := catalog.Find("install-superpowers")
	if !exists {
		t.Fatal("install-superpowers is missing")
	}
	response, err := ProcessExecutor{Builtins: unusedBuiltins{}}.Questions(command, map[string]any{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	question := response.Question
	if response.Status != "question" || question.Type != "multiple" || question.Title != "Which agents should get Superpowers?" ||
		!reflect.DeepEqual(question.Options, agentOptions) || len(question.Options) != 3 ||
		!reflect.DeepEqual(question.Default, []any{"claude", "codex", "antigravity"}) || !*question.Required {
		t.Fatalf("response = %#v, question = %#v", response, question)
	}
}

func TestInstallSuperpowersPassesTheChosenAgents(t *testing.T) {
	builtins := &recordingBuiltins{}
	command := Command{Name: "install-superpowers", Protocol: "builtin"}
	executor := ProcessExecutor{Builtins: builtins}
	if err := executor.Run(command, map[string]any{"agents": []string{"codex", "claude"}}, nil); err != nil {
		t.Fatal(err)
	}
	if builtins.name != "install-superpowers" || !reflect.DeepEqual(builtins.arguments, []string{"claude", "codex"}) {
		t.Fatalf("builtin = %q %q", builtins.name, builtins.arguments)
	}
	if err := executor.Run(command, map[string]any{}, nil); err == nil {
		t.Fatal("Run without an answer succeeded")
	}
}
