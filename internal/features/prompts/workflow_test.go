package prompts

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MatheusFS-dev/my-toolbox/internal/protocol"
)

type fakeUI struct {
	answers []any
	asked   []protocol.Question
}

func (ui *fakeUI) Ask(question protocol.Question) (any, error) {
	ui.asked = append(ui.asked, question)
	if len(ui.answers) == 0 {
		return nil, errors.New("unexpected question " + question.ID)
	}
	answer := ui.answers[0]
	ui.answers = ui.answers[1:]
	return answer, nil
}

func fixedNow() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }

func samplePrompt(t *testing.T) Prompt {
	t.Helper()
	directory := filepath.Join(t.TempDir(), "review-reports")
	writeFile(t, filepath.Join(directory, "PROMPT.md"), sampleFile)
	writeFile(t, filepath.Join(directory, "refs", "notes.txt"), "notes")
	return Prompt{Name: "review-reports", Title: "Review Reports", Description: "d", Body: "Line one", Directory: directory, Files: []string{"PROMPT.md", "refs/notes.txt"}}
}

func TestCopyWritesBodyAndOneSuccess(t *testing.T) {
	var copied string
	var output bytes.Buffer
	workflow := DefaultPromptWorkflow{Output: &output, Now: fixedNow, Copy: func(text string) error { copied = text; return nil }}
	prompt := samplePrompt(t)
	if err := workflow.Execute(PromptSelection{Prompt: prompt, Action: PromptActionCopy}); err != nil {
		t.Fatal(err)
	}
	if copied != prompt.Body {
		t.Fatalf("copied %q", copied)
	}
	text := output.String()
	if strings.Count(text, "SUCCESS") != 1 || strings.Index(text, "INFO") > strings.Index(text, "SUCCESS") || !strings.Contains(text, "Copied Review Reports") {
		t.Fatalf("output = %q", text)
	}
}

func TestCopyFailureEmitsNoSuccess(t *testing.T) {
	var output bytes.Buffer
	cause := errors.New("no clipboard")
	workflow := DefaultPromptWorkflow{Output: &output, Now: fixedNow, Copy: func(string) error { return cause }}
	err := workflow.Execute(PromptSelection{Prompt: samplePrompt(t), Action: PromptActionCopy})
	if !errors.Is(err, cause) || strings.Contains(output.String(), "SUCCESS") {
		t.Fatalf("err = %v output = %q", err, output.String())
	}
}

func TestDownloadCopiesAllFilesPreservingLayout(t *testing.T) {
	prompt := samplePrompt(t)
	destination := t.TempDir()
	ui := &fakeUI{answers: []any{destination}}
	var output bytes.Buffer
	workflow := DefaultPromptWorkflow{UI: ui, Output: &output, Now: fixedNow}
	if err := workflow.Execute(PromptSelection{Prompt: prompt, Action: PromptActionDownload}); err != nil {
		t.Fatal(err)
	}
	if len(ui.asked) != 1 || ui.asked[0].ID != "prompt-download-directory" {
		t.Fatalf("asked = %+v", ui.asked)
	}
	for file, want := range map[string]string{"PROMPT.md": sampleFile, "refs/notes.txt": "notes"} {
		got, err := os.ReadFile(filepath.Join(destination, "review-reports", filepath.FromSlash(file)))
		if err != nil || string(got) != want {
			t.Fatalf("%s: %q %v", file, got, err)
		}
	}
	if strings.Count(output.String(), "SUCCESS") != 1 || !strings.Contains(output.String(), "2 file(s)") {
		t.Fatalf("output = %q", output.String())
	}
}

func TestDownloadAsksOnceBeforeOverwrite(t *testing.T) {
	prompt := samplePrompt(t)
	destination := t.TempDir()
	target := filepath.Join(destination, "review-reports")
	writeFile(t, filepath.Join(target, "PROMPT.md"), "old")
	writeFile(t, filepath.Join(target, "refs", "notes.txt"), "old")

	declined := &fakeUI{answers: []any{destination, false}}
	err := DefaultPromptWorkflow{UI: declined, Now: fixedNow}.Execute(PromptSelection{Prompt: prompt, Action: PromptActionDownload})
	if !errors.Is(err, protocol.ErrCancelled) {
		t.Fatalf("err = %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(target, "PROMPT.md")); string(got) != "old" {
		t.Fatalf("file changed after refusal: %q", got)
	}
	overwrites := 0
	for _, question := range declined.asked {
		if question.ID == "prompt-overwrite" {
			overwrites++
		}
	}
	if overwrites != 1 {
		t.Fatalf("overwrite questions = %d", overwrites)
	}

	accepted := &fakeUI{answers: []any{destination, true}}
	if err := (DefaultPromptWorkflow{UI: accepted, Now: fixedNow}).Execute(PromptSelection{Prompt: prompt, Action: PromptActionDownload}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(target, "refs", "notes.txt")); string(got) != "notes" {
		t.Fatalf("not replaced: %q", got)
	}
}

func TestDownloadRejectsMissingDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	ui := &fakeUI{answers: []any{missing}}
	err := DefaultPromptWorkflow{UI: ui, Now: fixedNow}.Execute(PromptSelection{Prompt: samplePrompt(t), Action: PromptActionDownload})
	if err == nil || err.Error() != "download directory does not exist: "+missing {
		t.Fatalf("err = %v", err)
	}
}
