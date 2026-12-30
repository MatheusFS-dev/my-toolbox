package overleafsync

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestMain keeps every test away from the real user configuration.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "tb-overleaf-sync-home-*")
	if err != nil {
		panic(err)
	}
	for key, value := range map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"), "AppData": filepath.Join(home, "AppData"),
		"GIT_CONFIG_GLOBAL": filepath.Join(home, ".gitconfig"), "GIT_CONFIG_NOSYSTEM": "1",
	} {
		if err := os.Setenv(key, value); err != nil {
			panic(err)
		}
	}
	identity := "[user]\n\tname = Test\n\temail = test@example.invalid\n"
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(identity), 0o600); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(home)
	os.Exit(code)
}

func newTestStore(t *testing.T) *TokenStore {
	return &TokenStore{runner: ExecGitRunner{}, path: filepath.Join(t.TempDir(), "tokens.json")}
}

func TestTokenStoreFallsBackToPrivateFileAndReplaces(t *testing.T) {
	store, ctx := newTestStore(t), context.Background()
	for _, token := range []string{"first", "second"} {
		if err := store.Save(ctx, t.TempDir(), testOverleafURL, SessionCredential{Token: token}); err != nil {
			t.Fatal(err)
		}
	}
	credential, found := store.Lookup("https://git.overleaf.com/other-project")
	if !found || credential.Token != "second" || credential.Username != "git" {
		t.Fatalf("credential = %#v, %v", credential, found)
	}
	info, err := os.Stat(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", info.Mode())
	}
	if list := store.List(ctx, t.TempDir()); len(list) != 1 || list[0] != (SavedToken{Host: "git.overleaf.com", Storage: storageFile}) {
		t.Fatalf("list = %#v", list)
	}
	if err := store.Delete(ctx, t.TempDir(), "git.overleaf.com"); err != nil {
		t.Fatal(err)
	}
	if _, found := store.Lookup(testOverleafURL); found || len(store.List(ctx, t.TempDir())) != 0 {
		t.Fatal("token was not removed")
	}
}

func TestTokenStoreUsesSecureManagerWithoutWritingToken(t *testing.T) {
	store := newTestStore(t)
	runner := &recordingInputRunner{helper: "manager", fill: "password=s3cret\n"}
	store.runner = runner
	if err := store.Save(context.Background(), "/repo", testOverleafURL, SessionCredential{Token: "s3cret"}); err != nil {
		t.Fatal(err)
	}
	if _, found := store.Lookup(testOverleafURL); found {
		t.Fatal("the token must stay in the credential manager")
	}
	if list := store.List(context.Background(), "/repo"); len(list) != 1 || list[0].Storage != storageKeyring {
		t.Fatalf("list = %#v", list)
	}
}

func TestTokenStoreIgnoresRemotesWithoutWebAddress(t *testing.T) {
	store := newTestStore(t)
	if err := store.Save(context.Background(), "/repo", "git@github.com:a/b.git", SessionCredential{Token: "t"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(store.path); err == nil {
		t.Fatal("nothing should be written")
	}
}
