package prompts

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sampleFile = "---\ntitle: Review Reports\ndescription: Fix a report.\n---\nLine one\n\nLine two’"

func TestParsePromptFileReadsHeaderAndBody(t *testing.T) {
	title, description, body, err := ParsePromptFile(sampleFile)
	if err != nil {
		t.Fatal(err)
	}
	if title != "Review Reports" || description != "Fix a report." || body != "Line one\n\nLine two’" {
		t.Fatalf("got %q %q %q", title, description, body)
	}
}

func TestParsePromptFileAcceptsCRLF(t *testing.T) {
	title, description, body, err := ParsePromptFile(strings.ReplaceAll(sampleFile, "\n", "\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if title != "Review Reports" || description != "Fix a report." || body != "Line one\r\n\r\nLine two’" {
		t.Fatalf("got %q %q %q", title, description, body)
	}
}

func TestParsePromptFileStripsQuotesAndLeadingBlankLines(t *testing.T) {
	title, _, body, err := ParsePromptFile("---\ntitle: \"A: B\"\ndescription: 'd'\n---\n\n\nBody")
	if err != nil {
		t.Fatal(err)
	}
	if title != "A: B" || body != "Body" {
		t.Fatalf("got %q %q", title, body)
	}
}

func TestParsePromptFileRejectsMissingFields(t *testing.T) {
	cases := map[string]struct{ input, want string }{
		"no header":      {"Body only", "header"},
		"unclosed":       {"---\ntitle: T\ndescription: D\nBody", "closing"},
		"missing title":  {"---\ndescription: D\n---\nB", "title"},
		"missing detail": {"---\ntitle: T\n---\nB", "description"},
	}
	for name, test := range cases {
		_, _, _, err := ParsePromptFile(test.input)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: err = %v, want mention of %q", name, err, test.want)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadPromptsDiscoversFoldersAndSkipsInvalid(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "b", "PROMPT.md"), "---\ntitle: Beta\ndescription: B desc\n---\nBeta body")
	writeFile(t, filepath.Join(root, "a", "PROMPT.md"), "---\ntitle: Alpha\ndescription: A desc\n---\nAlpha body")
	writeFile(t, filepath.Join(root, "a", "refs", "notes.txt"), "notes")
	writeFile(t, filepath.Join(root, "broken", "PROMPT.md"), "no header")
	if err := os.MkdirAll(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "root.md"), "loose")
	var warnings strings.Builder
	prompts, err := LoadPrompts(root, &warnings)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 2 || prompts[0].Title != "Alpha" || prompts[1].Title != "Beta" {
		t.Fatalf("prompts = %+v", prompts)
	}
	if !reflect.DeepEqual(prompts[0].Files, []string{"PROMPT.md", "refs/notes.txt"}) {
		t.Fatalf("files = %v", prompts[0].Files)
	}
	if prompts[0].Name != "a" || prompts[0].Body != "Alpha body" || prompts[0].Directory != filepath.Join(root, "a") {
		t.Fatalf("prompt = %+v", prompts[0])
	}
	if !strings.Contains(warnings.String(), "broken") || !strings.Contains(warnings.String(), "empty") {
		t.Fatalf("warnings = %q", warnings.String())
	}
}

func TestLoadPromptsErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	if _, err := LoadPrompts(missing, io.Discard); err == nil || err.Error() != "prompt library is missing: "+missing {
		t.Fatalf("missing: %v", err)
	}
	empty := t.TempDir()
	if _, err := LoadPrompts(empty, io.Discard); err == nil || err.Error() != "prompt library contains no valid prompts: "+empty {
		t.Fatalf("empty: %v", err)
	}
}

func TestRepositoryPromptsLoad(t *testing.T) {
	prompts, err := LoadPrompts("../../../assets/payload/packages/agent-workspace-template/prompts", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("/media/matheus.f@local.inatel.br/ssd01/src/prompts/review_reports.md")
	if err != nil {
		t.Skip("source prompt not available on this machine")
	}
	for _, prompt := range prompts {
		if prompt.Name == "review-reports" {
			if prompt.Body != string(source) {
				t.Fatalf("body differs from source")
			}
			return
		}
	}
	t.Fatal("review-reports prompt not found")
}
