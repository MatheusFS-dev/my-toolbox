package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

// searchPrompts keeps prompts whose title, description, name, or body contain every query token.
func searchPrompts(prompts []Prompt, query string) []Prompt {
	tokens := strings.Fields(strings.ToLower(normalizeText(query)))
	results := []Prompt{}
	for _, prompt := range prompts {
		haystack := strings.ToLower(strings.Join([]string{prompt.Title, prompt.Description, prompt.Name, prompt.Body}, " "))
		matched := true
		for _, token := range tokens {
			if !strings.Contains(haystack, token) {
				matched = false
				break
			}
		}
		if matched {
			results = append(results, prompt)
		}
	}
	return results
}

type promptModel struct {
	prompts                       []Prompt
	results                       []Prompt
	input                         textinput.Model
	viewport                      viewport.Model
	cursor, action, width, height int
	rowStarts, rowEnds            []int
	modal, completed, cancelled   bool
	selection                     PromptSelection
}

func newPromptModel(prompts []Prompt, width, height int) promptModel {
	input := textinput.New()
	input.Prompt = "› "
	input.Placeholder = "Type to search prompts"
	input.Focus()
	model := promptModel{prompts: append([]Prompt(nil), prompts...), input: input}
	model.resize(width, height)
	model.refresh()
	return model
}

func (model promptModel) Init() tea.Cmd { return model.input.Focus() }

func (model promptModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := message.(tea.WindowSizeMsg); ok {
		model.resize(size.Width, size.Height)
		model.rebuild()
		return model, nil
	}
	if key, ok := message.(tea.KeyPressMsg); ok {
		if key.Code == 'c' && key.Mod.Contains(tea.ModCtrl) {
			model.cancelled = true
			return model, tea.Quit
		}
		if model.modal {
			switch key.Code {
			case tea.KeyEscape:
				model.modal = false
				model.resize(model.width, model.height)
				model.rebuild()
			case tea.KeyUp, tea.KeyDown:
				model.action = 1 - model.action
			case tea.KeyEnter:
				action := PromptActionCopy
				if model.action == 1 {
					action = PromptActionDownload
				}
				model.selection = PromptSelection{Prompt: model.results[model.cursor], Action: action}
				model.completed = true
				return model, tea.Quit
			}
			return model, nil
		}
		switch key.Code {
		case tea.KeyEscape:
			model.cancelled = true
			return model, tea.Quit
		case tea.KeyUp:
			if model.cursor > 0 {
				model.cursor--
				model.rebuild()
			}
			return model, nil
		case tea.KeyDown:
			if model.cursor+1 < len(model.results) {
				model.cursor++
				model.rebuild()
			}
			return model, nil
		case tea.KeyEnter:
			if len(model.results) > 0 {
				model.modal = true
				model.action = 0
				model.resize(model.width, model.height)
				model.rebuild()
			}
			return model, nil
		}
	}
	previous := model.input.Value()
	input, command := model.input.Update(message)
	model.input = input
	if previous != model.input.Value() {
		model.refresh()
	}
	return model, command
}

func (model promptModel) View() tea.View {
	title := presentationStyle("PROMPTS", ansiBoldWhite, true)
	body := model.viewport.View()
	footer := presentationStyle("↑/↓ move • enter actions • esc exit", ansiGray, true)
	if model.modal {
		pointerCopy, pointerDownload := "  ", "  "
		if model.action == 0 {
			pointerCopy = "› "
		} else {
			pointerDownload = "› "
		}
		body += "\n\n" + pointerCopy + "Copy\n" + pointerDownload + "Download"
	}
	return tea.NewView(title + "\n" + model.input.View() + "\n\n" + body + "\n\n" + footer)
}

func (model *promptModel) resize(width, height int) {
	model.width = min(max(1, width), maxPresentationWidth)
	model.height = max(1, height)
	model.input.SetWidth(max(1, model.width-2))
	model.viewport.SetWidth(model.width)
	reserved := 6
	if model.modal {
		reserved = 10
	}
	model.viewport.SetHeight(max(1, model.height-reserved))
}

func (model *promptModel) refresh() {
	model.results = searchPrompts(model.prompts, model.input.Value())
	model.cursor = 0
	model.viewport.GotoTop()
	model.rebuild()
}

func (model *promptModel) rebuild() {
	if len(model.results) == 0 {
		model.rowStarts, model.rowEnds = nil, nil
		model.viewport.SetContent(presentationStyle("No matching prompts.", ansiGray, true))
		return
	}
	lines := []string{}
	model.rowStarts = make([]int, len(model.results))
	model.rowEnds = make([]int, len(model.results))
	for i, prompt := range model.results {
		if i > 0 {
			lines = append(lines, "")
		}
		model.rowStarts[i] = len(lines)
		pointer, titleColor := "    ", ansiWhite
		if i == model.cursor {
			pointer, titleColor = "  › ", ansiBlue
		}
		for lineIndex, line := range wrapText(prompt.Title, max(1, model.width-4)) {
			prefix := "    "
			if lineIndex == 0 {
				prefix = pointer
			}
			lines = append(lines, prefix+presentationStyle(line, titleColor, true))
		}
		for _, line := range wrapText(prompt.Description, max(1, model.width-6)) {
			lines = append(lines, "      "+line)
		}
		model.rowEnds[i] = len(lines) - 1
	}
	model.viewport.SetContent(strings.Join(lines, "\n"))
	model.keepResultVisible()
}

func (model *promptModel) keepResultVisible() {
	if model.cursor >= len(model.rowStarts) {
		return
	}
	top := model.viewport.YOffset()
	bottom := top + model.viewport.Height() - 1
	if model.rowStarts[model.cursor] < top {
		model.viewport.SetYOffset(model.rowStarts[model.cursor])
	} else if model.rowEnds[model.cursor] > bottom {
		model.viewport.SetYOffset(model.rowEnds[model.cursor] - model.viewport.Height() + 1)
	}
}

func (model promptModel) result() (PromptSelection, error) {
	if model.cancelled || !model.completed {
		return PromptSelection{}, ErrCancelled
	}
	return model.selection, nil
}

var _ tea.Model = promptModel{}
