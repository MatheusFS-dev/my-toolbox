package overleafsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const overleafRemoteName = "overleaf"

// latexBuildFiles are compiler outputs that must not be published to Overleaf.
var latexBuildFiles = []string{"*.aux", "*.log", "*.out", "*.toc", "*.lof", "*.lot", "*.fls", "*.fdb_latexmk", "*.synctex.gz", "*.bbl", "*.blg"}

// expandFolder turns a typed folder into an absolute path. A leading ~ means
// the home directory and relative paths start from base.
func expandFolder(base, typed string) (string, error) {
	path := strings.Trim(strings.TrimSpace(typed), `"'`)
	if path == "" {
		return "", &InputError{Message: "Enter the folder for the project."}
	}
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", &InputError{Message: "The home directory is unknown; enter a full path."}
		}
		path = filepath.Join(home, path[1:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	return filepath.Clean(path), nil
}

// ResolveImportPath turns the typed folder into an absolute path that is free to use.
//
// Args:
//   - base: Directory relative paths start from.
//   - typed: Path typed by the user. A leading ~ means the home directory.
//
// Returns:
//   - string: Absolute path that does not exist or is an empty directory.
//   - error: *InputError with a message for the user.
func ResolveImportPath(base, typed string) (string, error) {
	path, err := expandFolder(base, typed)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return "", &InputError{Message: path + " cannot be used as a folder."}
	case len(entries) > 0:
		return "", &InputError{Message: path + " is not empty. Choose a new or empty folder."}
	}
	return path, nil
}

// ImportOverleaf clones an Overleaf project into a folder.
//
// Args:
//   - ctx: Cancellation context.
//   - runner: Git process boundary.
//   - link: Normalized Overleaf Git link.
//   - path: Folder returned by ResolveImportPath.
//   - environment: Credential environment for the clone.
//
// Returns:
//   - error: Git failure. A folder created by this call is removed again.
func ImportOverleaf(ctx context.Context, runner GitRunner, link, path string, environment []string) error {
	_, statErr := os.Stat(path)
	existed := statErr == nil
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", parent, err)
	}
	// autocrlf=false keeps every file byte for byte as Overleaf has it.
	if _, err := runner.Run(ctx, parent, environment, "clone", "--origin", overleafRemoteName, "-c", "core.autocrlf=false", "--", link, path); err != nil {
		if !existed {
			_ = os.RemoveAll(path)
		}
		return fmt.Errorf("import the Overleaf project: %w", err)
	}
	exclude := filepath.Join(path, ".git", "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(exclude, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("exclude LaTeX build files: %w", err)
	}
	_, writeErr := file.WriteString("\n" + strings.Join(latexBuildFiles, "\n") + "\n")
	return errors.Join(writeErr, file.Close())
}
