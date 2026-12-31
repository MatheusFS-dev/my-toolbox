package overleafsync

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestListFolders(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"b", "a", ".hidden"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, root, "file.txt", "x")
	for _, typed := range []string{"", root} {
		listing, err := ListFolders(root, typed)
		if err != nil {
			t.Fatal(err)
		}
		if listing.Path != root || listing.Parent != filepath.Dir(root) || !reflect.DeepEqual(listing.Folders, []string{"a", "b"}) {
			t.Fatalf("listing = %#v", listing)
		}
	}
}

func TestListFoldersAtRootHasNoParent(t *testing.T) {
	root := filepath.VolumeName(t.TempDir()) + string(filepath.Separator)
	listing, err := ListFolders("", root)
	if err != nil {
		t.Fatal(err)
	}
	if listing.Parent != "" || !slices.Contains(listing.Roots, root) {
		t.Fatalf("listing = %#v", listing)
	}
}

func TestListFoldersReportsMissingFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	var input *InputError
	if _, err := ListFolders("", missing); !errors.As(err, &input) || !strings.Contains(err.Error(), missing) {
		t.Fatalf("err = %v", err)
	}
}

func TestResolveImportPathJoinsDriveRoot(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows drives")
	}
	path, err := ResolveImportPath("", `C:\/tb-unused-overleaf-folder`)
	if err != nil || path != `C:\tb-unused-overleaf-folder` {
		t.Fatalf("got %q, %v", path, err)
	}
}

func TestGUIServerListsFolders(t *testing.T) {
	root := t.TempDir()
	handler, _ := newTestHandler(t, root)
	if recorder := postJSON(handler, "api/folders", `{"path":""}`); recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"folders":[]`) {
		t.Fatalf("listing = %d %s", recorder.Code, recorder.Body.String())
	}
	if recorder := postJSON(handler, "api/folders", `{"path":"missing"}`); recorder.Code != http.StatusBadRequest {
		t.Fatalf("missing = %d", recorder.Code)
	}
	headers := map[string]string{"Origin": "http://" + testHost, "Content-Type": "application/json"}
	if recorder := doRequest(handler, http.MethodPost, "/wrong/api/folders", testHost, headers, `{"path":""}`); recorder.Code != http.StatusNotFound {
		t.Fatalf("wrong key = %d", recorder.Code)
	}
}

func TestSessionStateSuggestsImportLocation(t *testing.T) {
	outside := t.TempDir()
	session, _ := newTestSession(t, outside)
	state, err := session.State(context.Background())
	if err != nil || state.ImportLocation != outside {
		t.Fatalf("outside = %q, %v", state.ImportLocation, err)
	}
	session, _ = newTestSession(t, newOverleafSyncRepository(t))
	state, err = session.State(context.Background())
	if err != nil || state.ImportLocation != filepath.Dir(state.Root) {
		t.Fatalf("inside = %q, %v", state.ImportLocation, err)
	}
}
