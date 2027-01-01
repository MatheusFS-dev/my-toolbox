package macros

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func writeTestMacro(t *testing.T, root, relative, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadMacroExpandsHomeAndCopiesOnlyScript(t *testing.T) {
	home := t.TempDir()
	sourceRoot := t.TempDir()
	writeTestMacro(t, sourceRoot, "macro.ahk", "script\n")
	ui := &fakeUI{answers: map[string]any{"macro-download-directory": "~"}}
	output := &bytes.Buffer{}
	workflow := DefaultMacroWorkflow{UI: ui, Home: home, Output: output}
	if err := workflow.Execute(MacroSelection{Macro: Macro{Title: "Macro", SourcePath: filepath.Join(sourceRoot, "macro.ahk")}, Action: MacroActionDownload}); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(home, "macro.ahk"))
	if err != nil || string(content) != "script\n" {
		t.Fatalf("download = %q, %v", content, err)
	}
	if _, err := os.Stat(filepath.Join(home, "macro.json")); !os.IsNotExist(err) {
		t.Fatalf("metadata was copied: %v", err)
	}
}

func TestProbeAutoHotkeyRejectsV1AndAcceptsV2(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is Unix-only")
	}
	root := t.TempDir()
	v1 := filepath.Join(root, "v1")
	v2 := filepath.Join(root, "v2")
	if err := os.WriteFile(v1, []byte("#!/bin/sh\nprintf 1.1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(v2, []byte("#!/bin/sh\nprintf 2.0.26\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ProbeAutoHotkeyV2(v1); err == nil {
		t.Fatal("v1 accepted")
	}
	if err := ProbeAutoHotkeyV2(v2); err != nil {
		t.Fatal(err)
	}
}

func TestRunMacroUsesOrderedArgumentsAndDetachedProcess(t *testing.T) {
	ui := &fakeUI{answers: map[string]any{"macro-key": "Space", "macro-delay": "25"}}
	var gotRuntime, gotScript string
	var gotArguments []string
	workflow := DefaultMacroWorkflow{UI: ui, GOOS: "windows", GOARCH: "amd64", Output: &bytes.Buffer{}, FindRuntime: func(string, string) (string, error) { return "/bin/ahk", nil }, StartDetached: func(runtimePath, scriptPath string, arguments []string) (int, error) {
		gotRuntime = runtimePath
		gotScript = scriptPath
		gotArguments = append([]string(nil), arguments...)
		return 42, nil
	}}
	macro := Macro{Subpackage: "autohotkey", Title: "Timer", SourcePath: "/macros/timer.ahk", Arguments: []MacroArgument{{ID: "key", Prompt: "Key", Type: "text", Default: "Enter"}, {ID: "delay", Prompt: "Delay", Type: "non_negative_integer", Default: "100"}}}
	if err := workflow.Execute(MacroSelection{Macro: macro, Action: MacroActionRun}); err != nil {
		t.Fatal(err)
	}
	if gotRuntime != "/bin/ahk" || gotScript != "/macros/timer.ahk" || !reflect.DeepEqual(gotArguments, []string{"Space", "25"}) {
		t.Fatalf("launch = %q %q %#v", gotRuntime, gotScript, gotArguments)
	}
}

func TestRunMacroInstallsThenRequiresRerun(t *testing.T) {
	ui := &fakeUI{answers: map[string]any{"install-autohotkey": true}}
	probes := 0
	installs := 0
	starts := 0
	output := &bytes.Buffer{}
	workflow := DefaultMacroWorkflow{UI: ui, GOOS: "windows", GOARCH: "amd64", Output: output, FindRuntime: func(string, string) (string, error) {
		probes++
		if probes == 1 {
			return "", os.ErrNotExist
		}
		return "/bin/ahk", nil
	}, InstallRuntime: func(string, string, string) error { installs++; return nil }, StartDetached: func(string, string, []string) (int, error) { starts++; return 1, nil }}
	if err := workflow.Execute(MacroSelection{Macro: Macro{Subpackage: "autohotkey", Title: "X"}, Action: MacroActionRun}); err != nil {
		t.Fatal(err)
	}
	if probes != 2 || installs != 1 || starts != 0 || !strings.Contains(output.String(), "again") {
		t.Fatalf("probes=%d installs=%d starts=%d output=%q", probes, installs, starts, output.String())
	}
}

func TestLoadMacrosDiscoversRegisteredAHKRecursivelyAndSorts(t *testing.T) {
	root := t.TempDir()
	writeTestMacro(t, root, "unregistered/ignored.ahk", "ignored")
	writeTestMacro(t, root, "autohotkey/nested/z_last.ahk", "z")
	writeTestMacro(t, root, "autohotkey/a_first.AHK", "a")
	macros, err := LoadMacros(root, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(macros) != 2 || macros[0].Title != "A First" || macros[1].RelativePath != "autohotkey/nested/z_last.ahk" {
		t.Fatalf("macros = %#v", macros)
	}
	if len(macros[0].Arguments) != 0 {
		t.Fatalf("sidecar-free arguments = %#v", macros[0].Arguments)
	}
}

func TestLoadMacrosUsesStrictSidecarsAndSkipsInvalidEntries(t *testing.T) {
	root := t.TempDir()
	writeTestMacro(t, root, "autohotkey/good.ahk", "good")
	writeTestMacro(t, root, "autohotkey/good.json", `{"title":"Good macro","description":"Does good.","arguments":[{"id":"delay","prompt":"Delay","type":"non_negative_integer","default":"0"}]}`)
	writeTestMacro(t, root, "autohotkey/bad.ahk", "bad")
	writeTestMacro(t, root, "autohotkey/bad.json", `{"title":"Bad","unknown":true}`)
	warnings := &bytes.Buffer{}
	macros, err := LoadMacros(root, warnings)
	if err != nil {
		t.Fatal(err)
	}
	if len(macros) != 1 || macros[0].Title != "Good macro" || macros[0].Arguments[0].Default != "0" {
		t.Fatalf("macros = %#v", macros)
	}
	if !strings.Contains(warnings.String(), "warning: skip macro autohotkey/bad.ahk") {
		t.Fatalf("warnings = %q", warnings.String())
	}
}

func TestLoadMacrosRejectsInvalidArgumentMetadata(t *testing.T) {
	cases := []string{
		`{"title":"X","arguments":[{"id":"a","prompt":"A","type":"text","default":""}]}`,
		`{"title":"X","arguments":[{"id":"a","prompt":"A","type":"wat","default":"x"}]}`,
		`{"title":"X","arguments":[{"id":"a","prompt":"A","type":"text","default":"x"},{"id":"a","prompt":"B","type":"text","default":"y"}]}`,
		`{"title":"X","arguments":[{"id":"a","prompt":"A","type":"non_negative_integer","default":"-1"}]}`,
	}
	for index, metadata := range cases {
		root := t.TempDir()
		writeTestMacro(t, root, "autohotkey/x.ahk", "x")
		writeTestMacro(t, root, "autohotkey/x.json", metadata)
		if _, err := LoadMacros(root, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "contains no valid macros") {
			t.Fatalf("case %d error = %v", index, err)
		}
	}
}

func TestValidateMacroArgument(t *testing.T) {
	if err := ValidateMacroArgument(MacroArgument{Type: "text"}, " "); err == nil {
		t.Fatal("empty text accepted")
	}
	if err := ValidateMacroArgument(MacroArgument{Type: "non_negative_integer"}, "12"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateMacroArgument(MacroArgument{Type: "non_negative_integer"}, "-1"); err == nil {
		t.Fatal("negative integer accepted")
	}
}

func TestMacroRejectsUnsupportedOSBeforeRuntimeLookup(t *testing.T) {
	for _, item := range []struct{ driver, goos string }{{"autohotkey", "linux"}, {"vscode", "darwin"}, {"unknown", "linux"}} {
		workflow := DefaultMacroWorkflow{GOOS: item.goos, FindRuntime: func(string, string) (string, error) { t.Fatal("looked up runtime for unsupported OS"); return "", nil }}
		if err := workflow.Execute(MacroSelection{Macro: Macro{Subpackage: item.driver}, Action: MacroActionRun}); err == nil {
			t.Fatal("unsupported macro allowed")
		}
	}
}

func TestRepositoryMacrosAreTheSupportedSet(t *testing.T) {
	macros, err := LoadMacros(filepath.Join("..", "..", "..", "assets", "payload", "packages", "macros"), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, macro := range macros {
		got = append(got, macro.RelativePath)
		if want := macro.Subpackage == "vscode"; MacroSupportsOS(macro, "linux") != want {
			t.Errorf("%s runs on linux = %t, want %t", macro.RelativePath, !want, want)
		}
	}
	sort.Strings(got)
	want := []string{
		"autohotkey/Lightshot-keys.ahk",
		"autohotkey/paste_screenshot_path.ahk",
		"autohotkey/sync_presentation_windows.ahk",
		"vscode/split_terminal.sh",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("macros = %v, want %v", got, want)
	}
}

func TestLoadScreenshotPathPasteMacro(t *testing.T) {
	macros, err := LoadMacros(filepath.Join("..", "..", "..", "assets", "payload", "packages", "macros"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, macro := range macros {
		if macro.RelativePath != "autohotkey/paste_screenshot_path.ahk" {
			continue
		}
		if macro.Title != "Paste Screenshot Path" {
			t.Fatalf("title = %q", macro.Title)
		}
		if macro.Description != "Automatically copy the newest screenshot file path to the clipboard." {
			t.Fatalf("description = %q", macro.Description)
		}
		if len(macro.Arguments) != 0 {
			t.Fatalf("arguments = %#v", macro.Arguments)
		}
		return
	}
	t.Fatal("bundled screenshot path paste macro missing")
}

func TestLoadLightshotKeysMacro(t *testing.T) {
	macros, err := LoadMacros(filepath.Join("..", "..", "..", "assets", "payload", "packages", "macros"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, macro := range macros {
		if macro.RelativePath == "autohotkey/Lightshot-keys.ahk" {
			if macro.Title != "Lightshot-keys" || len(macro.Arguments) != 0 {
				t.Fatalf("unexpected Lightshot macro: %#v", macro)
			}
			return
		}
	}
	t.Fatal("bundled Lightshot keys macro missing")
}

// TestScreenshotPathPasteRuntime exercises the bundled macro against real files
// and the Windows clipboard. Machines without AutoHotkey still load metadata.
func TestScreenshotPathPasteRuntime(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows AutoHotkey macro")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	ahk, err := findAutoHotkeyV2("windows", home)
	if err != nil {
		t.Skip("AutoHotkey v2 is not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "..", "assets", "payload", "packages", "macros", "autohotkey", "paste_screenshot_path.ahk"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, ahk, "/ErrorStdOut", script, "--self-test").CombinedOutput()
	if err != nil {
		t.Fatalf("screenshot macro self-test: %v\n%s", err, output)
	}
}

// TestScreenshotPathPasteEventLoop runs the real event loop with both possible
// orderings of screenshot file creation and clipboard image publication.
func TestScreenshotPathPasteEventLoop(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows AutoHotkey macro")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	ahk, err := findAutoHotkeyV2("windows", home)
	if err != nil {
		t.Skip("AutoHotkey v2 is not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "..", "assets", "payload", "packages", "macros", "autohotkey", "paste_screenshot_path.ahk"))
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := filepath.Abs(filepath.Join("testdata", "screenshot_event_loop.ahk"))
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range []string{"file-first", "image-first", "clipboard-locked", "startup-locked", "startup-repair"} {
		t.Run(order, func(t *testing.T) {
			directory := t.TempDir()
			wrapper := filepath.Join(directory, "event-loop.ahk")
			content := "#Include " + script + "\nSetTimer LaunchScreenshotPathPaste, 0\n#Include " + fixture + "\n"
			if err := os.WriteFile(wrapper, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			output, err := exec.CommandContext(ctx, ahk, "/ErrorStdOut", wrapper, directory, order).CombinedOutput()
			if err != nil {
				diagnostic, _ := os.ReadFile(filepath.Join(directory, "failure.txt"))
				t.Fatalf("screenshot event-loop %s: %v\n%s\n%s", order, err, output, diagnostic)
			}
		})
	}
}

func TestScreenshotPathPasteStartupLauncher(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows AutoHotkey macro")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	ahk, err := findAutoHotkeyV2("windows", home)
	if err != nil {
		t.Skip("AutoHotkey v2 is not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "..", "assets", "payload", "packages", "macros", "autohotkey", "paste_screenshot_path.ahk"))
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := filepath.Abs(filepath.Join("testdata", "screenshot_event_loop.ahk"))
	if err != nil {
		t.Fatal(err)
	}
	for _, ending := range []string{"\n", "\r\n"} {
		t.Run(strings.ReplaceAll(strings.ReplaceAll(ending, "\r", "CR"), "\n", "LF"), func(t *testing.T) {
			directory := t.TempDir()
			localData := filepath.Join(directory, "local")
			root := filepath.Join(localData, "my-toolbox")
			macroRoot := filepath.Join(root, "versions", "1.0.0", "packages", "macros", "autohotkey")
			if err := os.MkdirAll(macroRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("LOCALAPPDATA", localData)
			t.Setenv("TB_SCREENSHOT_TEST_DIRECTORY", directory)
			if err := os.WriteFile(filepath.Join(root, "current.txt"), []byte("1.0.0"+ending), 0o600); err != nil {
				t.Fatal(err)
			}
			launcher := filepath.Join(directory, "launcher.ahk")
			generator := filepath.Join(macroRoot, "generate-launcher.ahk")
			generation := "#Include " + script + "\nSetTimer LaunchScreenshotPathPaste, 0\nFileAppend ScreenshotPathPaste().BuildLauncher(), A_Args[1]\nExitApp 0\n"
			if err := os.WriteFile(generator, []byte(generation), 0o600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if output, err := exec.CommandContext(ctx, ahk, "/ErrorStdOut", generator, launcher).CombinedOutput(); err != nil {
				t.Fatalf("generate startup launcher: %v\n%s", err, output)
			}
			wrapper := "#Include " + script + "\nSetTimer LaunchScreenshotPathPaste, 0\n#Include " + fixture + "\n"
			if err := os.WriteFile(filepath.Join(macroRoot, "paste_screenshot_path.ahk"), []byte(wrapper), 0o600); err != nil {
				t.Fatal(err)
			}
			if output, err := exec.CommandContext(ctx, ahk, "/ErrorStdOut", launcher).CombinedOutput(); err != nil {
				t.Fatalf("run startup launcher: %v\n%s", err, output)
			}
			deadline := time.Now().Add(6 * time.Second)
			for time.Now().Before(deadline) {
				if _, err := os.Stat(filepath.Join(directory, "passed.txt")); err == nil {
					return
				}
				time.Sleep(25 * time.Millisecond)
			}
			diagnostic, _ := os.ReadFile(filepath.Join(directory, "failure.txt"))
			t.Fatalf("startup child did not complete screenshot checks: %s", diagnostic)
		})
	}
}
