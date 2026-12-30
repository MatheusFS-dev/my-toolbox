package overleafsync

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newImportedProject imports a local stand-in for an Overleaf project.
func newImportedProject(t *testing.T) (session *Session, folder, bare string) {
	t.Helper()
	root := t.TempDir()
	bare = filepath.Join(root, "ol.git")
	runGit(t, root, "init", "--bare", "--initial-branch=main", bare)
	seed := filepath.Join(root, "seed")
	runGit(t, root, "init", "--initial-branch=main", seed)
	writeFile(t, seed, "main.tex", "intro\nmiddle\nend\n")
	runGit(t, seed, "add", ".")
	runGit(t, seed, "commit", "-m", "start")
	runGit(t, seed, "push", bare, "main")
	runGit(t, root, "config", "--global", "url."+bare+".insteadOf", testOverleafURL)
	t.Cleanup(func() { runGit(t, root, "config", "--global", "--unset", "url."+bare+".insteadOf") })
	session, _ = newTestSession(t, root)
	folder = filepath.Join(root, "report")
	state, err := session.Import(context.Background(), testOverleafURL, "report", SessionCredential{})
	if err != nil {
		t.Fatal(err)
	}
	if state.Local == nil || state.NoRepository || state.Local.OverleafBranch != "main" {
		t.Fatalf("state = %#v", state)
	}
	return session, folder, bare
}

func writeFile(t *testing.T, directory, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func syncFolder(t *testing.T, session *Session, direction LocalDirection) error {
	t.Helper()
	state, err := session.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = session.SyncFolder(context.Background(), LocalRequest{Direction: direction, OverleafRemote: state.Local.OverleafRemote, OverleafBranch: state.Local.OverleafBranch, OverleafCommit: state.Local.OverleafCommit})
	return err
}

func TestSendKeepsBothSidesAndSkipsBuildFiles(t *testing.T) {
	session, folder, bare := newImportedProject(t)
	pushCommitTo(t, bare, "main", "coauthor.tex", "theirs\n")
	writeFile(t, folder, "main.tex", "intro\nmiddle\nmy end\n")
	writeFile(t, folder, "main.aux", "build\n")
	if err := syncFolder(t, session, LocalSend); err != nil {
		t.Fatal(err)
	}
	files := runGit(t, folder, "--git-dir="+bare, "ls-tree", "--name-only", "main")
	if files != "coauthor.tex\nmain.tex\n" {
		t.Fatalf("files = %q", files)
	}
}

func TestConflictStopsSendThenResolvedFileGoesThrough(t *testing.T) {
	session, folder, bare := newImportedProject(t)
	theirs := pushCommitTo(t, bare, "main", "main.tex", "theirs\n")
	writeFile(t, folder, "main.tex", "mine\n")
	for range 2 {
		if err := syncFolder(t, session, LocalSend); !errors.Is(err, ErrConflict) {
			t.Fatalf("err = %v", err)
		}
	}
	if tip := strings.TrimSpace(runGit(t, folder, "--git-dir="+bare, "rev-parse", "main")); tip != theirs {
		t.Fatalf("Overleaf moved to %s", tip)
	}
	writeFile(t, folder, "main.tex", "both\n")
	if err := syncFolder(t, session, LocalSend); err != nil {
		t.Fatal(err)
	}
	if content := runGit(t, folder, "--git-dir="+bare, "show", "main:main.tex"); content != "both\n" {
		t.Fatalf("content = %q", content)
	}
}

func TestBringUpdatesFolderWithoutPushing(t *testing.T) {
	session, folder, bare := newImportedProject(t)
	theirs := pushCommitTo(t, bare, "main", "new.tex", "new\n")
	if err := syncFolder(t, session, LocalBring); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(folder, "new.tex")); err != nil {
		t.Fatal(err)
	}
	if tip := strings.TrimSpace(runGit(t, folder, "--git-dir="+bare, "rev-parse", "main")); tip != theirs {
		t.Fatal("bring must not push")
	}
}

func TestImportRefusesNonEmptyFolderAndCleansUpFailures(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "keep.txt", "x")
	var input *InputError
	if _, err := ResolveImportPath(root, root); !errors.As(err, &input) {
		t.Fatalf("err = %v", err)
	}
	if _, err := ResolveImportPath(root, "  "); !errors.As(err, &input) {
		t.Fatalf("err = %v", err)
	}
	target := filepath.Join(root, "new")
	if err := ImportOverleaf(context.Background(), ExecGitRunner{}, filepath.Join(root, "missing.git"), target, nil); err == nil {
		t.Fatal("want failure")
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("folder left behind: %v", err)
	}
}

func TestTerminalImportAndForget(t *testing.T) {
	_, folder, _ := newImportedProject(t)
	root := filepath.Dir(folder)
	output := &bytes.Buffer{}
	input := strings.NewReader("2\n" + testOverleafURL + "\n\nterminal-copy\n")
	if err := RunOverleafSync(context.Background(), ExecGitRunner{}, root, "linux-native", input, output, output); err != nil {
		t.Fatal(err)
	}
	assertOverleafSyncOutputContract(t, output.String())
	if _, err := os.Stat(filepath.Join(root, "terminal-copy", "main.tex")); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := RunOverleafSync(context.Background(), ExecGitRunner{}, root, "linux-native", strings.NewReader("3\n"), output, output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "No token is saved.") {
		t.Fatalf("output = %q", output.String())
	}
}

func TestStateOpensWhenFolderSharesNoHistoryWithOverleaf(t *testing.T) {
	work, overleafBare, _ := newOverleafSessionRepository(t)
	runGit(t, work, "remote", "remove", "origin")
	unrelated := filepath.Join(t.TempDir(), "unrelated")
	runGit(t, filepath.Dir(unrelated), "init", "--initial-branch=master", unrelated)
	writeFile(t, unrelated, "other.tex", "x\n")
	runGit(t, unrelated, "add", ".")
	runGit(t, unrelated, "commit", "-m", "other")
	runGit(t, unrelated, "push", "--force", overleafBare, "master")
	session, _ := newTestSession(t, work)
	state, err := session.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if state.Local != nil || !strings.Contains(state.Notice, "shares no history") {
		t.Fatalf("state = %#v", state)
	}
}
