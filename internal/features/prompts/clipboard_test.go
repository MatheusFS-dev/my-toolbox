package prompts

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func lookup(available ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, item := range available {
			if item == name {
				return "/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestResolveClipboardPrefersWaylandThenX11(t *testing.T) {
	wayland := map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}
	cases := []struct {
		name        string
		environment string
		tools       []string
		vars        map[string]string
		want        ClipboardCommand
	}{
		{"wayland", "linux-native", []string{"wl-copy", "xclip"}, wayland, ClipboardCommand{Path: "/bin/wl-copy"}},
		{"wayland missing tool falls back to xclip", "linux-native", []string{"xclip"}, wayland, ClipboardCommand{Path: "/bin/xclip", Args: []string{"-selection", "clipboard"}}},
		{"x11 xclip", "linux-native", []string{"xclip", "xsel"}, map[string]string{"DISPLAY": ":0"}, ClipboardCommand{Path: "/bin/xclip", Args: []string{"-selection", "clipboard"}}},
		{"x11 xsel", "linux-native", []string{"xsel"}, map[string]string{"DISPLAY": ":0"}, ClipboardCommand{Path: "/bin/xsel", Args: []string{"--clipboard", "--input"}}},
		{"wsl", "linux-wsl", []string{"clip.exe", "wl-copy"}, wayland, ClipboardCommand{Path: "/bin/clip.exe", UTF16: true}},
		{"windows", "windows", []string{"clip.exe"}, nil, ClipboardCommand{Path: "/bin/clip.exe", UTF16: true}},
	}
	for _, test := range cases {
		got, err := ResolveClipboard(test.environment, lookup(test.tools...), env(test.vars))
		if err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: got %+v, %v want %+v", test.name, got, err, test.want)
		}
	}
}

func TestResolveClipboardReportsMissingTool(t *testing.T) {
	_, err := ResolveClipboard("linux-native", lookup(), env(map[string]string{"DISPLAY": ":0"}))
	if err == nil || err.Error() != "no clipboard tool found; install wl-clipboard (Wayland) or xclip (X11)" {
		t.Fatalf("native: %v", err)
	}
	_, err = ResolveClipboard("linux-wsl", lookup(), env(nil))
	if err == nil || err.Error() != "clip.exe was not found on PATH" {
		t.Fatalf("wsl: %v", err)
	}
}

func TestCopyTextEncodesUTF16ForClipExe(t *testing.T) {
	var got []byte
	err := CopyText(ClipboardCommand{Path: "/bin/clip.exe", UTF16: true}, "a’", func(path string, args []string, stdin []byte) error {
		got = stdin
		return nil
	})
	if err != nil || !reflect.DeepEqual(got, []byte{0xFF, 0xFE, 0x61, 0x00, 0x19, 0x20}) {
		t.Fatalf("got %x, %v", got, err)
	}
}

func TestCopyTextPassesUTF8Unchanged(t *testing.T) {
	var got []byte
	err := CopyText(ClipboardCommand{Path: "/bin/wl-copy"}, "a’", func(path string, args []string, stdin []byte) error {
		got = stdin
		return nil
	})
	if err != nil || string(got) != "a’" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestCopyTextWrapsRunnerFailure(t *testing.T) {
	cause := errors.New("boom")
	err := CopyText(ClipboardCommand{Path: "/usr/bin/wl-copy"}, "x", func(string, []string, []byte) error { return cause })
	if err == nil || err.Error() != "copy to clipboard with wl-copy: boom" || !errors.Is(err, cause) {
		t.Fatalf("err = %v", err)
	}
}

func TestResolveClipboardCandidatesListsEveryUsableTool(t *testing.T) {
	got, err := ResolveClipboardCandidates("linux-native", lookup("wl-copy", "xclip", "xsel"), env(map[string]string{"WAYLAND_DISPLAY": "w", "DISPLAY": ":0"}))
	if err != nil || len(got) != 3 || got[0].Path != "/bin/wl-copy" || got[1].Path != "/bin/xclip" || got[2].Path != "/bin/xsel" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestCopyWithFallbackTriesNextToolAfterFailure(t *testing.T) {
	commands := []ClipboardCommand{{Path: "/bin/wl-copy"}, {Path: "/bin/xclip"}}
	var tried []string
	err := CopyWithFallback(commands, "x", func(path string, args []string, stdin []byte) error {
		tried = append(tried, path)
		if path == "/bin/wl-copy" {
			return errors.New("hung")
		}
		return nil
	})
	if err != nil || len(tried) != 2 {
		t.Fatalf("err = %v tried = %v", err, tried)
	}
	err = CopyWithFallback(commands, "x", func(string, []string, []byte) error { return errors.New("down") })
	if err == nil || !strings.Contains(err.Error(), "xclip") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunClipboardProcessTimesOut(t *testing.T) {
	previous := clipboardTimeout
	clipboardTimeout = 200 * time.Millisecond
	defer func() { clipboardTimeout = previous }()
	t.Setenv("TB_CLIPBOARD_SLEEP_HELPER", "1")
	err := RunClipboardProcess(os.Args[0], []string{"-test.run=TestClipboardSleepHelper"}, nil)
	if err == nil || !strings.Contains(err.Error(), "did not respond") {
		t.Fatalf("err = %v", err)
	}
}

// TestClipboardSleepHelper is a helper process that outlives the clipboard timeout.
func TestClipboardSleepHelper(t *testing.T) {
	if os.Getenv("TB_CLIPBOARD_SLEEP_HELPER") != "1" {
		t.Skip("helper process only")
	}
	time.Sleep(5 * time.Second)
}
