package app

import (
	"io"

	"github.com/MatheusFS-dev/my-toolbox/internal/features/prompts"
)

type Prompt = prompts.Prompt
type PromptAction = prompts.PromptAction
type PromptSelection = prompts.PromptSelection
type PromptWorkflow = prompts.PromptWorkflow
type DefaultPromptWorkflow = prompts.DefaultPromptWorkflow

const (
	PromptActionCopy     = prompts.PromptActionCopy
	PromptActionDownload = prompts.PromptActionDownload
)

func loadPrompts(root string, warnings io.Writer) ([]Prompt, error) {
	return prompts.LoadPrompts(root, warnings)
}
