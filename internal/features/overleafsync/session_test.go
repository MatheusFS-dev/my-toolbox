package overleafsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	terminaloutput "github.com/MatheusFS-dev/my-toolbox/internal/output"
)

const testOverleafURL = "https://git.overleaf.com/abc123"

// newOverleafSessionRepository returns a work repository with a normal origin
// and an Overleaf-looking remote backed by a local bare repository.
func newOverleafSessionRepository(t *testing.T) (work string, overleafBare string, originBare string) {
	t.Helper()
	work = newOverleafSyncRepository(t)
	root := filepath.Dir(work)
	originBare = filepath.Join(root, "origin.git")
	overleafBare = filepath.Join(root, "overleaf.git")
	runGit(t, root, "init", "--bare", "--initial-branch=master", overleafBare)
	runGit(t, work, "remote", "remove", "backup")
	runGit(t, work, "config", "url."+overleafBare+".insteadOf", testOverleafURL)
	runGit(t, work, "remote", "add", "overleaf", testOverleafURL)
	runGit(t, work, "push", "origin", "main")
	runGit(t, work, "push", "overleaf", "main:master")
	return work, overleafBare, originBare
}

func newTestSession(t *testing.T, work string) (*Session, *bytes.Buffer) {
	t.Helper()
	var buffer bytes.Buffer
	messages := terminaloutput.New(&buffer, "overleaf-sync", fixedOutputClock, terminaloutput.ColorModeNever)
	return NewSession(ExecGitRunner{}, work, messages), &buffer
}

// pushCommitTo clones the bare repository, adds one file on the branch, and pushes it.
func pushCommitTo(t *testing.T, bare, branch, file, content string) string {
	t.Helper()
	clone := filepath.Join(t.TempDir(), "clone")
	runGit(t, filepath.Dir(clone), "clone", "--branch", branch, bare, clone)
	runGit(t, clone, "config", "user.name", "Other Author")
	runGit(t, clone, "config", "user.email", "other@example.invalid")
	if err := os.WriteFile(filepath.Join(clone, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, clone, "add", file)
	t.Setenv("GIT_COMMITTER_DATE", time.Now().Add(time.Hour).Format(time.RFC3339))
	runGit(t, clone, "commit", "-m", "edit "+file)
	if err := os.Unsetenv("GIT_COMMITTER_DATE"); err != nil {
		t.Fatal(err)
	}
	runGit(t, clone, "push", "origin", "HEAD:"+branch)
	return strings.TrimSpace(runGit(t, clone, "rev-parse", "HEAD"))
}

func TestSessionStateDetectsOverleafAndSuggestsNewerSide(t *testing.T) {
	work, overleafBare, _ := newOverleafSessionRepository(t)
	pushCommitTo(t, overleafBare, "master", "chapter.tex", "from overleaf\n")
	session, _ := newTestSession(t, work)
	state, err := session.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if state.Setup || state.Pair == nil {
		t.Fatalf("state = %#v", state)
	}
	pair := state.Pair
	if pair.OverleafRemote != "overleaf" || pair.OverleafBranch != "master" || pair.RepositoryRemote != "origin" || pair.RepositoryBranch != "main" {
		t.Fatalf("pair = %#v", pair)
	}
	if pair.Suggested != "from-overleaf" || pair.FromOverleaf != 1 || pair.ToOverleaf != 1 {
		t.Fatalf("pair = %#v", pair)
	}
	var overleaf *RemoteView
	for index := range state.Remotes {
		if state.Remotes[index].Name == "overleaf" {
			overleaf = &state.Remotes[index]
		}
	}
	if overleaf == nil || overleaf.Kind != "overleaf" || overleaf.ProjectPage != "https://www.overleaf.com/project/abc123" || len(overleaf.Branches) != 1 || overleaf.Branches[0].Author != "Other Author" {
		t.Fatalf("overleaf = %#v", overleaf)
	}
}

func TestSessionStateReportsInSync(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	session, _ := newTestSession(t, work)
	state, err := session.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if state.Pair == nil || state.Pair.Suggested != "in-sync" || state.Pair.ToOverleaf != 0 || state.Pair.FromOverleaf != 0 {
		t.Fatalf("pair = %#v", state.Pair)
	}
}

func TestSessionStateShowsSetupWithoutOverleaf(t *testing.T) {
	work := newOverleafSyncRepository(t)
	session, _ := newTestSession(t, work)
	state, err := session.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !state.Setup || state.Pair != nil {
		t.Fatalf("state = %#v", state)
	}
}

func TestSessionStateReportsMissingRepositoryRemote(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	runGit(t, work, "remote", "remove", "origin")
	session, _ := newTestSession(t, work)
	state, err := session.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !state.RepositoryMissing || state.Setup || state.Pair != nil {
		t.Fatalf("state = %#v", state)
	}
}

func TestSessionConnectAddsRemoteAndConvertsProjectPage(t *testing.T) {
	work := newOverleafSyncRepository(t)
	root := filepath.Dir(work)
	bare := filepath.Join(root, "ol.git")
	runGit(t, root, "init", "--bare", "--initial-branch=master", bare)
	runGit(t, work, "config", "url."+bare+".insteadOf", "https://git.overleaf.com/zzz999")
	runGit(t, work, "push", bare, "main:master")
	session, _ := newTestSession(t, work)
	state, err := session.Connect(context.Background(), "overleaf", "https://www.overleaf.com/project/zzz999")
	if err != nil {
		t.Fatal(err)
	}
	if state.Setup || state.Notice == "" {
		t.Fatalf("state = %#v", state)
	}
	if got := strings.TrimSpace(runGit(t, work, "config", "--get", "remote.overleaf.url")); got != "https://git.overleaf.com/zzz999" {
		t.Fatalf("url = %q", got)
	}
	var input *InputError
	if _, err := session.Connect(context.Background(), "overleaf", "https://git.overleaf.com/qqq"); !errors.As(err, &input) {
		t.Fatalf("duplicate name err = %v", err)
	}
}

func syncRequestFrom(preview Preview, message string) SyncRequest {
	return SyncRequest{Endpoints: preview.Endpoints, SourceCommit: preview.SourceCommit, DestinationCommit: preview.DestinationCommit, Message: message}
}

func TestSessionSyncRefusesStalePreview(t *testing.T) {
	work, overleafBare, _ := newOverleafSessionRepository(t)
	pushCommitTo(t, overleafBare, "master", "a.tex", "a\n")
	session, _ := newTestSession(t, work)
	endpoints := Endpoints{SourceRemote: "overleaf", SourceBranch: "master", DestinationRemote: "origin", DestinationBranch: "main"}
	preview, err := session.Preview(context.Background(), endpoints)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Total != 1 || preview.DefaultMessage != "Sync overleaf/master to origin/main" {
		t.Fatalf("preview = %#v", preview)
	}
	tipBefore := pushCommitTo(t, filepath.Join(filepath.Dir(work), "origin.git"), "main", "b.tex", "b\n")
	_, err = session.Sync(context.Background(), syncRequestFrom(preview, ""))
	if !errors.Is(err, ErrStalePreview) {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(err.Error(), "origin/main changed since the preview. Refresh to see the new state.") {
		t.Fatalf("message = %q", err)
	}
	tipAfter := strings.TrimSpace(runGit(t, work, "--git-dir="+filepath.Join(filepath.Dir(work), "origin.git"), "rev-parse", "main"))
	if tipAfter != tipBefore {
		t.Fatalf("destination moved: %s -> %s", tipBefore, tipAfter)
	}
}

func TestSessionSyncPreservesDestinationHistory(t *testing.T) {
	work, overleafBare, originBare := newOverleafSessionRepository(t)
	pushCommitTo(t, overleafBare, "master", "a.tex", "a\n")
	oldTip := strings.TrimSpace(runGit(t, work, "--git-dir="+originBare, "rev-parse", "main"))
	session, buffer := newTestSession(t, work)
	endpoints := Endpoints{SourceRemote: "overleaf", SourceBranch: "master", DestinationRemote: "origin", DestinationBranch: "main"}
	preview, err := session.Preview(context.Background(), endpoints)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := session.Sync(context.Background(), syncRequestFrom(preview, ""))
	if err != nil {
		t.Fatal(err)
	}
	newTip := strings.TrimSpace(runGit(t, work, "--git-dir="+originBare, "rev-parse", "main"))
	if outcome.Commit != newTip || strings.TrimSpace(runGit(t, work, "--git-dir="+originBare, "rev-parse", "main^")) != oldTip {
		t.Fatalf("outcome = %#v, tip = %s", outcome, newTip)
	}
	if runGit(t, work, "--git-dir="+originBare, "show", "main:a.tex") != "a\n" {
		t.Fatal("source file missing in destination")
	}
	if syncs, last := session.Summary(); syncs != 1 || last != newTip {
		t.Fatalf("summary = %d, %s", syncs, last)
	}
	if !strings.Contains(buffer.String(), "Synchronizing overleaf/master to origin/main...") {
		t.Fatalf("output = %q", buffer.String())
	}
}

func TestSessionSyncReportsNoChanges(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	session, _ := newTestSession(t, work)
	endpoints := Endpoints{SourceRemote: "overleaf", SourceBranch: "master", DestinationRemote: "origin", DestinationBranch: "main"}
	preview, err := session.Preview(context.Background(), endpoints)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := session.Sync(context.Background(), syncRequestFrom(preview, ""))
	if err != nil || !outcome.NoChanges {
		t.Fatalf("outcome = %#v, err = %v", outcome, err)
	}
	if syncs, _ := session.Summary(); syncs != 0 {
		t.Fatalf("syncs = %d", syncs)
	}
}

func TestSessionSyncRefusesDirtyTree(t *testing.T) {
	work, overleafBare, originBare := newOverleafSessionRepository(t)
	pushCommitTo(t, overleafBare, "master", "a.tex", "a\n")
	session, _ := newTestSession(t, work)
	endpoints := Endpoints{SourceRemote: "overleaf", SourceBranch: "master", DestinationRemote: "origin", DestinationBranch: "main"}
	preview, err := session.Preview(context.Background(), endpoints)
	if err != nil {
		t.Fatal(err)
	}
	tip := strings.TrimSpace(runGit(t, work, "--git-dir="+originBare, "rev-parse", "main"))
	if err := os.WriteFile(filepath.Join(work, "scratch.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := session.Sync(context.Background(), syncRequestFrom(preview, "")); !errors.Is(err, ErrDirtyTree) {
		t.Fatalf("err = %v", err)
	}
	if strings.TrimSpace(runGit(t, work, "--git-dir="+originBare, "rev-parse", "main")) != tip {
		t.Fatal("destination moved")
	}
}

func TestSessionPreviewCapsFilesAt200(t *testing.T) {
	work, overleafBare, _ := newOverleafSessionRepository(t)
	clone := filepath.Join(t.TempDir(), "clone")
	runGit(t, filepath.Dir(clone), "clone", "--branch", "master", overleafBare, clone)
	runGit(t, clone, "config", "user.name", "Other")
	runGit(t, clone, "config", "user.email", "o@example.invalid")
	for index := 0; index < 205; index++ {
		if err := os.WriteFile(filepath.Join(clone, fmt.Sprintf("f%03d.txt", index)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, clone, "add", ".")
	runGit(t, clone, "commit", "-m", "many")
	runGit(t, clone, "push", "origin", "HEAD:master")
	session, _ := newTestSession(t, work)
	preview, err := session.Preview(context.Background(), Endpoints{SourceRemote: "overleaf", SourceBranch: "master", DestinationRemote: "origin", DestinationBranch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Files) != 200 || preview.Total != 205 {
		t.Fatalf("files = %d, total = %d", len(preview.Files), preview.Total)
	}
}

func TestSessionPreviewRejectsUnknownEndpoints(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	session, _ := newTestSession(t, work)
	var input *InputError
	for _, endpoints := range []Endpoints{
		{SourceRemote: "nope", SourceBranch: "master", DestinationRemote: "origin", DestinationBranch: "main"},
		{SourceRemote: "overleaf", SourceBranch: "missing", DestinationRemote: "origin", DestinationBranch: "main"},
		{SourceRemote: "origin", SourceBranch: "main", DestinationRemote: "origin", DestinationBranch: "main"},
	} {
		if _, err := session.Preview(context.Background(), endpoints); !errors.As(err, &input) {
			t.Fatalf("%v: err = %v", endpoints, err)
		}
	}
}

func TestSessionSignInRejectsEmptyToken(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	session, _ := newTestSession(t, work)
	var input *InputError
	if _, err := session.SignIn(context.Background(), "overleaf", SessionCredential{}); !errors.As(err, &input) {
		t.Fatalf("err = %v", err)
	}
}
