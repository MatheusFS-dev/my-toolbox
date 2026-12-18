package gitsync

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
	for _, route := range []string{"api/connect", "api/signin", "api/preview", "api/sync", "api/heartbeat", "api/alive", "api/close"} {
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

func TestGUIPageNeverSendsTheTokenAnywhereButSignIn(t *testing.T) {
	page := string(guiPage)
	if strings.Count(page, "token:") != 1 {
		t.Fatalf("token must be read in exactly one request body, found %d", strings.Count(page, "token:"))
	}
	if !strings.Contains(page, `tokenInput.value = ""`) {
		t.Fatal("the token field must be cleared after each sign-in attempt")
	}
}
