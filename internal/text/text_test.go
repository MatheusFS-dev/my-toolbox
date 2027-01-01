package text

import "testing"

func TestFilenameTitleCapitalizesDashAndUnderscoreWords(t *testing.T) {
	if got := FilenameTitle("paste_screenshot-PATH"); got != "Paste Screenshot Path" {
		t.Fatalf("FilenameTitle() = %q", got)
	}
}

func TestWarningPathIsRelativeAndSlashSeparated(t *testing.T) {
	if got := WarningPath("/root", "/root/a/b.md"); got != "a/b.md" {
		t.Fatalf("WarningPath() = %q", got)
	}
}

func TestNormalizeTextCollapsesWhitespace(t *testing.T) {
	if got := NormalizeText("  a \n\t b  "); got != "a b" {
		t.Fatalf("NormalizeText() = %q", got)
	}
}
