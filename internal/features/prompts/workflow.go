package prompts

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/MatheusFS-dev/my-toolbox/internal/output"
	"github.com/MatheusFS-dev/my-toolbox/internal/protocol"
)

// PromptAction is what the user chose to do with a prompt.
type PromptAction string

const (
	PromptActionCopy     PromptAction = "copy"
	PromptActionDownload PromptAction = "download"
)

// PromptSelection is the prompt and action picked in the browser.
type PromptSelection struct {
	Prompt Prompt
	Action PromptAction
}

// PromptWorkflow executes a selection.
type PromptWorkflow interface{ Execute(PromptSelection) error }

// DefaultPromptWorkflow copies a prompt to the clipboard or downloads its files.
type DefaultPromptWorkflow struct {
	UI interface {
		Ask(protocol.Question) (any, error)
	}
	Output      io.Writer
	Home        string
	Environment string
	Copy        func(text string) error
	Now         func() time.Time
}

// Execute performs the selected action.
func (workflow DefaultPromptWorkflow) Execute(selection PromptSelection) error {
	destination := workflow.Output
	if destination == nil {
		destination = io.Discard
	}
	messages := output.New(destination, "prompts", workflow.Now, output.DetectColor(destination))
	if selection.Action == PromptActionDownload {
		return workflow.download(selection.Prompt, messages)
	}
	return workflow.copy(selection.Prompt, messages)
}

func (workflow DefaultPromptWorkflow) copy(prompt Prompt, messages *output.ToolOutput) error {
	copyText := workflow.Copy
	if copyText == nil {
		commands, err := ResolveClipboardCandidates(workflow.Environment, exec.LookPath, os.Getenv)
		if err != nil {
			return err
		}
		copyText = func(text string) error { return CopyWithFallback(commands, text, RunClipboardProcess) }
	}
	messages.Info(fmt.Sprintf("Copying %s to the clipboard...", prompt.Title))
	if err := copyText(prompt.Body); err != nil {
		return err
	}
	return messages.Success(fmt.Sprintf("Copied %s to the clipboard.", prompt.Title))
}

func (workflow DefaultPromptWorkflow) download(prompt Prompt, messages *output.ToolOutput) error {
	required := protocol.QuestionRequired(true)
	answer, err := workflow.UI.Ask(protocol.Question{ID: "prompt-download-directory", Type: "text", Title: "Existing directory to download into", Required: required})
	if err != nil {
		return err
	}
	directory, ok := answer.(string)
	if !ok {
		return fmt.Errorf("download directory returned an invalid answer")
	}
	directory = strings.TrimSpace(directory)
	if directory == "" {
		return fmt.Errorf("download directory is required")
	}
	home := workflow.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if directory == "~" {
		directory = home
	} else if strings.HasPrefix(directory, "~/") || strings.HasPrefix(directory, `~\`) {
		directory = filepath.Join(home, directory[2:])
	}
	if !filepath.IsAbs(directory) {
		if directory, err = filepath.Abs(directory); err != nil {
			return err
		}
	}
	if info, statErr := os.Stat(directory); statErr != nil || !info.IsDir() {
		return fmt.Errorf("download directory does not exist: %s", directory)
	}
	target := filepath.Join(directory, prompt.Name)
	existing := 0
	for _, file := range prompt.Files {
		if _, statErr := os.Lstat(filepath.Join(target, filepath.FromSlash(file))); statErr == nil {
			existing++
		}
	}
	if existing > 0 {
		answer, err := workflow.UI.Ask(protocol.Question{ID: "prompt-overwrite", Type: "confirm", Title: fmt.Sprintf("Overwrite %d existing file(s) in %s?", existing, target), Default: false, Required: protocol.QuestionRequired(false)})
		if err != nil {
			return err
		}
		if confirmed, ok := answer.(bool); !ok || !confirmed {
			return protocol.ErrCancelled
		}
	}
	messages.Info(fmt.Sprintf("Downloading %s to %s...", prompt.Title, target))
	for _, file := range prompt.Files {
		if err := copyPromptFile(filepath.Join(prompt.Directory, filepath.FromSlash(file)), filepath.Join(target, filepath.FromSlash(file))); err != nil {
			return err
		}
	}
	return messages.Success(fmt.Sprintf("Downloaded %s (%d file(s)) to %s.", prompt.Title, len(prompt.Files), target))
}

// copyPromptFile writes through a temporary file so a failure never leaves a partial prompt file.
func copyPromptFile(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	temporary, err := os.CreateTemp(filepath.Dir(destination), ".tb-prompt-*")
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			os.Remove(temporary.Name())
		}
	}()
	_, copyErr := io.Copy(temporary, input)
	closeErr := temporary.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Chmod(temporary.Name(), 0o644); err != nil {
		return err
	}
	if err := os.Rename(temporary.Name(), destination); err != nil {
		return err
	}
	complete = true
	return nil
}
