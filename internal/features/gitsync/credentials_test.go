package gitsync

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type inputCall struct {
	arguments []string
	input     string
}

type recordingInputRunner struct {
	helper string
	calls  [][]string
	inputs []inputCall
}

func (runner *recordingInputRunner) Run(_ context.Context, _ string, _ []string, arguments ...string) (string, error) {
	runner.calls = append(runner.calls, append([]string(nil), arguments...))
	if strings.Join(arguments, " ") == "config --get credential.helper" {
		return runner.helper + "\n", nil
	}
	return "", nil
}

func (runner *recordingInputRunner) RunInput(_ context.Context, _ string, _ []string, input string, arguments ...string) (string, error) {
	runner.inputs = append(runner.inputs, inputCall{arguments: append([]string(nil), arguments...), input: input})
	return "", nil
}

func TestCredentialEnvironmentAnswersCredentialFill(t *testing.T) {
	home := t.TempDir()
	marker := filepath.Join(home, "called")
	script := filepath.Join(home, "global-helper.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ntouch '"+filepath.ToSlash(marker)+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(home, ".gitconfig")
	if err := os.WriteFile(config, []byte("[credential]\n\thelper = "+filepath.ToSlash(script)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	environment := CredentialEnvironment("https://git.overleaf.com/abc", SessionCredential{Username: "git", Token: "s3cret"})
	for _, extra := range [][]string{nil, {"-c", "credential.useHttpPath=true"}} {
		arguments := append(append([]string{}, extra...), "credential", "fill")
		command := exec.Command("git", arguments...)
		command.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_GLOBAL="+config, "GIT_CONFIG_SYSTEM=/dev/null")
		command.Env = append(command.Env, environment...)
		command.Stdin = strings.NewReader("protocol=https\nhost=git.overleaf.com\npath=abc\n\n")
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", arguments, err, output)
		}
		if !strings.Contains(string(output), "username=git\n") || !strings.Contains(string(output), "password=s3cret\n") {
			t.Fatalf("args %v: output = %q", extra, output)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the global credential helper was called")
	}
}

func TestCredentialEnvironmentKeepsTokenOutOfKeysAndValuesExceptTokenVariable(t *testing.T) {
	environment := CredentialEnvironment("https://git.overleaf.com/abc", SessionCredential{Username: "git", Token: "s3cret"})
	for _, entry := range environment {
		if strings.Contains(entry, "s3cret") && !strings.HasPrefix(entry, "TB_GIT_SYNC_TOKEN=") {
			t.Fatalf("token leaked into %q", entry)
		}
	}
	if environment[0] != "GIT_TERMINAL_PROMPT=0" {
		t.Fatalf("environment = %v", environment)
	}
	empty := CredentialEnvironment("https://git.overleaf.com/abc", SessionCredential{})
	if len(empty) != 1 || empty[0] != "GIT_TERMINAL_PROMPT=0" {
		t.Fatalf("empty = %v", empty)
	}
}

func TestIsAuthenticationFailure(t *testing.T) {
	for _, text := range []string{
		"fatal: Authentication failed for 'https://git.overleaf.com/x/'",
		"fatal: could not read Username for 'https://git.overleaf.com': terminal prompts disabled",
		"The requested URL returned error: 403",
	} {
		if !IsAuthenticationFailure(text) {
			t.Fatalf("%q must be an authentication failure", text)
		}
	}
	if IsAuthenticationFailure("fatal: couldn't find remote ref main") {
		t.Fatal("unrelated error classified as authentication failure")
	}
}

func TestRememberCredentialSecureRequiresSecureHelper(t *testing.T) {
	runner := &recordingInputRunner{helper: "cache"}
	err := RememberCredential(context.Background(), runner, "/repo", GitRemote{Name: "overleaf", PushURL: "https://git.overleaf.com/abc"}, SessionCredential{Username: "git", Token: "s3cret"}, RememberSecure)
	want := "no secure Git credential manager is configured; configure Git Credential Manager or libsecret, then rerun"
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v", err)
	}
	if len(runner.inputs) != 0 {
		t.Fatal("credential approve must not run")
	}
}

func TestRememberCredentialPassesTokenOnStandardInput(t *testing.T) {
	runner := &recordingInputRunner{helper: "manager"}
	remote := GitRemote{Name: "overleaf", PushURL: "https://git.overleaf.com/abc"}
	if err := RememberCredential(context.Background(), runner, "/repo", remote, SessionCredential{Username: "git", Token: "s3cret"}, RememberSecure); err != nil {
		t.Fatal(err)
	}
	if len(runner.inputs) != 1 || strings.Join(runner.inputs[0].arguments, " ") != "credential approve" {
		t.Fatalf("inputs = %#v", runner.inputs)
	}
	want := "protocol=https\nhost=git.overleaf.com\nusername=git\npassword=s3cret\n\n"
	if runner.inputs[0].input != want {
		t.Fatalf("input = %q", runner.inputs[0].input)
	}
	for _, call := range append(append([][]string{}, runner.calls...), runner.inputs[0].arguments) {
		if strings.Contains(strings.Join(call, " "), "s3cret") {
			t.Fatalf("token in arguments: %v", call)
		}
	}
}

func TestRememberCredentialSessionWritesNothing(t *testing.T) {
	runner := &recordingInputRunner{}
	if err := RememberCredential(context.Background(), runner, "/repo", GitRemote{Name: "o", PushURL: "https://git.overleaf.com/a"}, SessionCredential{Username: "git", Token: "t"}, RememberSession); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 0 || len(runner.inputs) != 0 {
		t.Fatalf("calls = %v, inputs = %v", runner.calls, runner.inputs)
	}
}

func TestRememberCredentialPlaintextConfiguresStoreThenApproves(t *testing.T) {
	runner := &recordingInputRunner{}
	remote := GitRemote{Name: "o", PushURL: "https://git.overleaf.com/a"}
	if err := RememberCredential(context.Background(), runner, "/repo", remote, SessionCredential{Username: "git", Token: "t"}, RememberPlaintext); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 1 || strings.Join(runner.calls[0], " ") != "config --global credential.https://git.overleaf.com/a.helper store" || len(runner.inputs) != 1 {
		t.Fatalf("calls = %v, inputs = %v", runner.calls, runner.inputs)
	}
}
