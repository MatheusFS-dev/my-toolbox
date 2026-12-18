// Package prompts discovers packaged agent prompts and runs the copy and
// download actions offered by `tb prompts`.
package prompts

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PromptFileName is the file that marks a folder as a prompt.
const PromptFileName = "PROMPT.md"

// Prompt is one prompt folder in the agent workspace template.
type Prompt struct {
	Name        string
	Title       string
	Description string
	Body        string
	Directory   string
	Files       []string
}

// ParsePromptFile splits a PROMPT.md file into its header fields and body.
func ParsePromptFile(content string) (title, description, body string, err error) {
	content = strings.TrimPrefix(content, "\ufeff")
	lines := strings.SplitAfter(content, "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r\n") != "---" {
		return "", "", "", fmt.Errorf("missing --- header with title and description")
	}
	offset := len(lines[0])
	closed := false
	for _, line := range lines[1:] {
		offset += len(line)
		text := strings.TrimRight(line, "\r\n")
		if text == "---" {
			closed = true
			break
		}
		key, value, found := strings.Cut(text, ":")
		if !found {
			continue
		}
		value = unquote(strings.TrimSpace(value))
		switch strings.TrimSpace(key) {
		case "title":
			title = value
		case "description":
			description = value
		}
	}
	if !closed {
		return "", "", "", fmt.Errorf("header has no closing ---")
	}
	if title == "" {
		return "", "", "", fmt.Errorf("header is missing title")
	}
	if description == "" {
		return "", "", "", fmt.Errorf("header is missing description")
	}
	body = content[offset:]
	for {
		next := strings.IndexByte(body, '\n')
		if next < 0 || strings.TrimSpace(body[:next]) != "" {
			break
		}
		body = body[next+1:]
	}
	return title, description, body, nil
}

func unquote(value string) string {
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		return value[1 : len(value)-1]
	}
	return value
}

// LoadPrompts loads every valid prompts/<name>/PROMPT.md folder under root.
func LoadPrompts(root string, warnings io.Writer) ([]Prompt, error) {
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("prompt library is missing: %s", root)
		}
		return nil, fmt.Errorf("inspect prompt library %s: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("prompt library is not a directory: %s", root)
	}
	if warnings == nil {
		warnings = io.Discard
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read prompt library %s: %w", root, err)
	}
	loaded := []Prompt{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		directory := filepath.Join(root, entry.Name())
		raw, err := os.ReadFile(filepath.Join(directory, PromptFileName))
		if err != nil {
			fmt.Fprintf(warnings, "warning: skip prompt %s: no %s\n", entry.Name(), PromptFileName)
			continue
		}
		title, description, body, err := ParsePromptFile(string(raw))
		if err != nil {
			fmt.Fprintf(warnings, "warning: skip prompt %s: %v\n", entry.Name(), err)
			continue
		}
		files, err := promptFiles(directory)
		if err != nil {
			fmt.Fprintf(warnings, "warning: skip prompt %s: %v\n", entry.Name(), err)
			continue
		}
		loaded = append(loaded, Prompt{Name: entry.Name(), Title: title, Description: description, Body: body, Directory: directory, Files: files})
	}
	if len(loaded) == 0 {
		return nil, fmt.Errorf("prompt library contains no valid prompts: %s", root)
	}
	sort.SliceStable(loaded, func(i, j int) bool {
		a, b := strings.ToLower(loaded[i].Title), strings.ToLower(loaded[j].Title)
		if a != b {
			return a < b
		}
		return loaded[i].Name < loaded[j].Name
	})
	return loaded, nil
}

func promptFiles(directory string) ([]string, error) {
	files := []string{}
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type().IsRegular() {
			relative, err := filepath.Rel(directory, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(relative))
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}
