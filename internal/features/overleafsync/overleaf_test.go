package overleafsync

import (
	"context"
	"strings"
	"testing"
)

func TestNormalizeOverleafLink(t *testing.T) {
	cases := []struct {
		name      string
		raw       string
		link      string
		converted bool
		err       string
	}{
		{"trims and drops slash", " https://git.overleaf.com/64f1c2a9b7e3d10012ab34cd/ ", "https://git.overleaf.com/64f1c2a9b7e3d10012ab34cd", false, ""},
		{"project page", "https://www.overleaf.com/project/64f1c2a9b7e3d10012ab34cd", "https://git.overleaf.com/64f1c2a9b7e3d10012ab34cd", true, ""},
		{"token in link", "https://git:tok@git.overleaf.com/abc", "", false, "The link must not contain a username or token."},
		{"http", "http://git.overleaf.com/abc", "", false, "Enter the Overleaf Git link, like https://git.overleaf.com/<project-id>."},
		{"other host", "https://github.com/u/r", "", false, "Enter the Overleaf Git link, like https://git.overleaf.com/<project-id>."},
		{"empty", "", "", false, "Enter the Overleaf Git link, like https://git.overleaf.com/<project-id>."},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			link, converted, err := NormalizeOverleafLink(test.raw)
			if test.err != "" {
				if err == nil || err.Error() != test.err {
					t.Fatalf("err = %v, want %q", err, test.err)
				}
				return
			}
			if err != nil || link != test.link || converted != test.converted {
				t.Fatalf("got (%q, %v, %v)", link, converted, err)
			}
		})
	}
}

func TestOverleafProjectIDAndPage(t *testing.T) {
	if id, ok := OverleafProjectID("https://git.overleaf.com/abc123"); !ok || id != "abc123" {
		t.Fatalf("id = %q, %v", id, ok)
	}
	for _, raw := range []string{"https://github.com/u/r", "https://git.overleaf.com/a/b", "https://git.overleaf.com/", "not a url"} {
		if _, ok := OverleafProjectID(raw); ok {
			t.Fatalf("%q must not be an Overleaf project", raw)
		}
	}
	if OverleafProjectPage("abc123") != "https://www.overleaf.com/project/abc123" {
		t.Fatal("unexpected project page")
	}
}

func TestValidateRemoteName(t *testing.T) {
	existing := []GitRemote{{Name: "origin"}}
	if err := ValidateRemoteName("overleaf", existing); err != nil {
		t.Fatal(err)
	}
	if err := ValidateRemoteName("origin", existing); err == nil || err.Error() != "A remote named origin already exists." {
		t.Fatalf("err = %v", err)
	}
	for _, name := range []string{"bad name", "-x", ""} {
		if err := ValidateRemoteName(name, existing); err == nil || err.Error() != "Use letters, digits, '.', '_' or '-' for the remote name." {
			t.Fatalf("%q: err = %v", name, err)
		}
	}
}

func TestPairRemotesPrefersOrigin(t *testing.T) {
	pair := PairRemotes([]GitRemote{
		{Name: "backup", ConfiguredURL: "https://github.com/u/b"},
		{Name: "origin", ConfiguredURL: "https://github.com/u/r"},
		{Name: "overleaf", ConfiguredURL: "https://git.overleaf.com/x"},
	})
	if !pair.HasRepository || pair.Repository.Name != "origin" || !pair.HasOverleaf || pair.Overleaf.Name != "overleaf" {
		t.Fatalf("pair = %#v", pair)
	}
}

func TestPairRemotesWithoutOverleaf(t *testing.T) {
	pair := PairRemotes([]GitRemote{{Name: "origin", ConfiguredURL: "https://github.com/u/r"}})
	if pair.HasOverleaf || !pair.HasRepository {
		t.Fatalf("pair = %#v", pair)
	}
}

func TestPairRemotesOverleafAsOrigin(t *testing.T) {
	pair := PairRemotes([]GitRemote{
		{Name: "backup", ConfiguredURL: "https://github.com/u/b"},
		{Name: "origin", ConfiguredURL: "https://git.overleaf.com/x"},
	})
	if pair.Overleaf.Name != "origin" || pair.Repository.Name != "backup" {
		t.Fatalf("pair = %#v", pair)
	}
}

func TestConnectRemoteAddsRemote(t *testing.T) {
	repository := newOverleafSyncRepository(t)
	link := "https://git.overleaf.com/abc123"
	if err := ConnectRemote(context.Background(), ExecGitRunner{}, repository, "overleaf", link); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(runGit(t, repository, "config", "--get", "remote.overleaf.url")); got != link {
		t.Fatalf("url = %q", got)
	}
}
