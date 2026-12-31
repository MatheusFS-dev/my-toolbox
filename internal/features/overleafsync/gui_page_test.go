package overleafsync

import (
	"strings"
	"testing"
)

func TestGUIPageIsSelfContained(t *testing.T) {
	page := string(guiPage)
	for _, forbidden := range []string{`src="http`, `href="http`, "@import", "localStorage", "sessionStorage", "innerHTML", "eval("} {
		if strings.Contains(page, forbidden) {
			t.Fatalf("page contains %q", forbidden)
		}
	}
}

func TestGUIPageUsesRelativeAPIPaths(t *testing.T) {
	page := string(guiPage)
	if !strings.Contains(page, `fetch("api/state"`) {
		t.Fatal(`page must call fetch("api/state"`)
	}
	if strings.Contains(page, "/api/") {
		t.Fatal("page must not use absolute /api/ paths")
	}
	for _, route := range []string{"api/connect", "api/signin", "api/preview", "api/sync", "api/heartbeat", "api/alive", "api/close", "api/import", "api/folders", "api/local", "api/forget"} {
		if !strings.Contains(page, `"`+route+`"`) {
			t.Fatalf("page does not call %s", route)
		}
	}
}

func TestGUIPageIsDarkOnly(t *testing.T) {
	page := string(guiPage)
	for _, required := range []string{"color-scheme: dark", "--bg: #0e1311", "--accent: #34b874"} {
		if !strings.Contains(page, required) {
			t.Fatalf("page is missing %q", required)
		}
	}
	if strings.Contains(page, "prefers-color-scheme: light") || strings.Contains(page, "color-scheme: light") {
		t.Fatal("page must not have a light variant")
	}
}

func TestGUIPageSendsTheTokenOnlyOnSignInAndImport(t *testing.T) {
	page := string(guiPage)
	if strings.Count(page, "token: token") != 2 {
		t.Fatalf("token must be sent by sign-in and import only, found %d", strings.Count(page, "token: token"))
	}
	// A token stays in page memory after a failure and is dropped after a success.
	for _, required := range []string{"delete app.forms.tokens[remote];", "app.forms.import = emptyImport();"} {
		if !strings.Contains(page, required) {
			t.Fatalf("page is missing %q", required)
		}
	}
}

func TestGUIPageOffersImportWithoutOpeningIt(t *testing.T) {
	page := string(guiPage)
	for _, required := range []string{`"Import from Overleaf"`, `"Browse…"`, `view: "main"`, "noRepositoryView()"} {
		if !strings.Contains(page, required) {
			t.Fatalf("page is missing %q", required)
		}
	}
}
