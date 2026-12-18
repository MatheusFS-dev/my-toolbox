package gitsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestGraphicalSessionAvailable(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(name string) string { return values[name] }
	}
	cases := []struct {
		environment string
		values      map[string]string
		want        bool
	}{
		{"windows", nil, true},
		{"linux-wsl", nil, true},
		{"linux-native", nil, false},
		{"linux-native", map[string]string{"DISPLAY": ":0"}, true},
		{"linux-native", map[string]string{"WAYLAND_DISPLAY": "wayland-0"}, true},
		{"macos", map[string]string{"DISPLAY": ":0"}, false},
	}
	for _, test := range cases {
		if got := GraphicalSessionAvailable(test.environment, env(test.values)); got != test.want {
			t.Fatalf("%s %v = %v, want %v", test.environment, test.values, got, test.want)
		}
	}
}

func TestBrowserCommand(t *testing.T) {
	found := func(string) (string, error) { return "/usr/bin/wslview", nil }
	missing := func(string) (string, error) { return "", exec.ErrNotFound }
	address := "http://127.0.0.1:5/k/"
	cases := []struct {
		name        string
		environment string
		lookPath    func(string) (string, error)
		command     string
		arguments   []string
	}{
		{"native", "linux-native", missing, "xdg-open", []string{address}},
		{"wsl with wslview", "linux-wsl", found, "wslview", []string{address}},
		{"wsl without wslview", "linux-wsl", missing, "explorer.exe", []string{address}},
		{"windows", "windows", missing, "rundll32", []string{"url.dll,FileProtocolHandler", address}},
	}
	for _, test := range cases {
		command, arguments := BrowserCommand(test.environment, test.lookPath, address)
		if command != test.command || strings.Join(arguments, "|") != strings.Join(test.arguments, "|") {
			t.Fatalf("%s: got %s %v", test.name, command, arguments)
		}
	}
}

// browserScript returns an open function that drives the page like a browser would.
func browserScript(t *testing.T, steps func(client *scriptedBrowser)) func(string) error {
	t.Helper()
	return func(address string) error {
		parsed, err := url.Parse(address)
		if err != nil {
			return err
		}
		go steps(&scriptedBrowser{t: t, base: address, origin: "http://" + parsed.Host})
		return nil
	}
}

type scriptedBrowser struct {
	t      *testing.T
	base   string
	origin string
}

func (browser *scriptedBrowser) get(path string) []byte {
	response, err := http.Get(browser.base + path)
	if err != nil {
		browser.t.Error(err)
		return nil
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return body
}

func (browser *scriptedBrowser) post(path string, payload any) []byte {
	encoded, _ := json.Marshal(payload)
	request, _ := http.NewRequest(http.MethodPost, browser.base+path, bytes.NewReader(encoded))
	request.Header.Set("Origin", browser.origin)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		browser.t.Error(err)
		return nil
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusOK {
		browser.t.Errorf("%s = %d %s", path, response.StatusCode, body)
	}
	return body
}

func runGUIForTest(t *testing.T, work string, open func(string) error) (string, error) {
	t.Helper()
	var output bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := RunGitSyncGUI(ctx, ExecGitRunner{}, work, "linux-native", &output, open)
	return output.String(), err
}

func TestRunGitSyncGUIClosedWithoutSyncing(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	open := browserScript(t, func(browser *scriptedBrowser) {
		browser.get("")
		browser.post("api/close", map[string]string{})
	})
	output, err := runGUIForTest(t, work, open)
	if err != nil {
		t.Fatal(err)
	}
	assertGitSyncOutputContract(t, output)
	for _, want := range []string{"Checking the repository and configured remotes...", "Opening git-sync in your browser: http://127.0.0.1:", "Press Ctrl+C to stop.", "Closed without synchronizing."} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q: %s", want, output)
		}
	}
	if strings.Contains(output, " SUCCESS]") {
		t.Fatalf("unexpected SUCCESS line: %s", output)
	}
}

func TestRunGitSyncGUIWritesOneSuccessAfterSync(t *testing.T) {
	work, overleafBare, _ := newOverleafSessionRepository(t)
	pushCommitTo(t, overleafBare, "master", "a.tex", "a\n")
	open := browserScript(t, func(browser *scriptedBrowser) {
		browser.get("")
		endpoints := Endpoints{SourceRemote: "overleaf", SourceBranch: "master", DestinationRemote: "origin", DestinationBranch: "main"}
		var preview Preview
		if err := json.Unmarshal(browser.post("api/preview", endpoints), &preview); err != nil {
			browser.t.Error(err)
		}
		browser.post("api/sync", SyncRequest{Endpoints: endpoints, SourceCommit: preview.SourceCommit, DestinationCommit: preview.DestinationCommit})
		browser.post("api/close", map[string]string{})
	})
	output, err := runGUIForTest(t, work, open)
	if err != nil {
		t.Fatal(err)
	}
	assertGitSyncOutputContract(t, output)
	if strings.Count(output, " SUCCESS]") != 1 || !strings.Contains(output, "Synchronized 1 time(s); last commit ") {
		t.Fatalf("output = %s", output)
	}
}

func TestRunGitSyncGUIWarnsWhenBrowserFails(t *testing.T) {
	work := newGitSyncRepository(t)
	var output bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	err := RunGitSyncGUI(ctx, ExecGitRunner{}, work, "linux-native", &output, func(string) error { return errors.New("no browser") })
	if err != nil {
		t.Fatal(err)
	}
	assertGitSyncOutputContract(t, output.String())
	if !strings.Contains(output.String(), " WARN] Could not open a browser; open the address above by hand.") {
		t.Fatalf("output = %s", output.String())
	}
}

func TestRunGitSyncGUIFailsOutsideARepository(t *testing.T) {
	var output bytes.Buffer
	err := RunGitSyncGUI(context.Background(), ExecGitRunner{}, t.TempDir(), "linux-native", &output, func(string) error {
		t.Fatal("browser must not open without a repository")
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "no Git working tree was found") {
		t.Fatalf("err = %v", err)
	}
}
