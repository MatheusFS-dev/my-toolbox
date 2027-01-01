package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestMultipleQuestionShowsEveryOption(t *testing.T) {
	required := true
	question := Question{
		ID: "agents", Type: "multiple", Title: "Which agents do you want to set up?",
		Default: []any{"claude", "codex", "antigravity"}, Required: &required,
		Options: []Option{
			{Value: "claude", Label: "Claude"},
			{Value: "codex", Label: "Codex"},
			{Value: "antigravity", Label: "Antigravity"},
		},
	}
	// 30 columns wraps the title onto two lines.
	for _, width := range []int{80, 30} {
		t.Setenv("COLUMNS", "")
		form, _, err := questionFormAt(question, width)
		if err != nil {
			t.Fatal(err)
		}
		form.Init()
		form.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		view := form.View()
		for _, option := range question.Options {
			if !strings.Contains(view, option.Label) {
				t.Errorf("width %d hides %q:\n%s", width, option.Label, view)
			}
		}
	}
}
