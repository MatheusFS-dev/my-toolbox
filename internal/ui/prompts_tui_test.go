package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func samplePrompts() []Prompt {
	return []Prompt{
		{Name: "alpha", Title: "Alpha Review", Description: "Checks grammar", Body: "needle inside body"},
		{Name: "beta", Title: "Beta Tool", Description: "Does other things", Body: "plain"},
	}
}

func pressPrompt(model promptModel, code rune) promptModel {
	updated, _ := model.Update(tea.KeyPressMsg{Code: code})
	return updated.(promptModel)
}

func TestPromptSearchMatchesTitleDescriptionAndBody(t *testing.T) {
	prompts := samplePrompts()
	for query, want := range map[string]int{"": 2, "alpha": 1, "GRAMMAR": 1, "needle": 1, "needle grammar": 1, "absent": 0, "needle plain": 0} {
		if got := searchPrompts(prompts, query); len(got) != want {
			t.Errorf("query %q: %d results, want %d", query, len(got), want)
		}
	}
}

func TestPromptModalDefaultsToCopy(t *testing.T) {
	model := newPromptModel(samplePrompts(), 72, 24)
	model = pressPrompt(model, tea.KeyEnter)
	model = pressPrompt(model, tea.KeyEnter)
	selection, err := model.result()
	if err != nil || selection.Action != PromptActionCopy || selection.Prompt.Name != "alpha" {
		t.Fatalf("selection = %#v, %v", selection, err)
	}
}

func TestPromptModalSelectsDownload(t *testing.T) {
	model := newPromptModel(samplePrompts(), 72, 24)
	model = pressPrompt(model, tea.KeyEnter)
	if view := model.View().Content; !strings.Contains(view, "Copy") || !strings.Contains(view, "Download") {
		t.Fatalf("modal view = %q", view)
	}
	model = pressPrompt(model, tea.KeyDown)
	model = pressPrompt(model, tea.KeyEnter)
	selection, err := model.result()
	if err != nil || selection.Action != PromptActionDownload {
		t.Fatalf("selection = %#v, %v", selection, err)
	}
}

func TestPromptListShowsTitleAndDescription(t *testing.T) {
	view := newPromptModel(samplePrompts(), 72, 24).View().Content
	for _, want := range []string{"Alpha Review", "Checks grammar", "Beta Tool", "Does other things"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q: %q", want, view)
		}
	}
}

func TestPromptBrowserCancel(t *testing.T) {
	model := pressPrompt(newPromptModel(samplePrompts(), 72, 24), tea.KeyEscape)
	if _, err := model.result(); err != ErrCancelled {
		t.Fatalf("err = %v", err)
	}
}

func TestPromptBrowserKeepsGapAboveControls(t *testing.T) {
	prompts := make([]Prompt, 30)
	for index := range prompts {
		prompts[index] = Prompt{Name: "name", Title: "Title", Description: "Does things", Body: "body"}
	}
	model := newPromptModel(prompts, 72, 14)
	for range prompts {
		model = pressPrompt(model, tea.KeyDown)
	}
	assertGapAboveControls(t, model.View().Content, 14)

	model = pressPrompt(model, tea.KeyEnter)
	if !model.modal {
		t.Fatal("action box did not open")
	}
	assertGapAboveControls(t, model.View().Content, 14)
}
