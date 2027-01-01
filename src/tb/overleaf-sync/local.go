package overleafsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrConflict reports edits to the same passage on both sides.
var ErrConflict = errors.New("both sides changed the same passage")

// ConflictError names the files that need a manual decision.
type ConflictError struct{ Files []string }

func (err *ConflictError) Error() string {
	return "Both sides changed the same passage. Nothing was sent to Overleaf. Resolve these files, then sync again: " + strings.Join(err.Files, ", ")
}

// Is matches ErrConflict.
func (err *ConflictError) Is(target error) bool { return target == ErrConflict }

// LocalDirection selects which way the local folder synchronizes.
type LocalDirection string

const (
	LocalBring LocalDirection = "bring"
	LocalSend  LocalDirection = "send"
)

// LocalView compares the checked-out folder with the Overleaf project.
type LocalView struct {
	Branch         string          `json:"branch"`
	OverleafRemote string          `json:"overleafRemote"`
	OverleafBranch string          `json:"overleafBranch"`
	OverleafCommit string          `json:"overleafCommit"`
	Outgoing       []GitFileChange `json:"outgoing"`
	Incoming       []GitFileChange `json:"incoming"`
}

// compareLocal lists what each side changed since they last matched. It reads
// the fetched Overleaf commit and the working folder, and changes nothing.
func compareLocal(ctx context.Context, runner GitRunner, root, overleafCommit string) (outgoing, incoming []GitFileChange, err error) {
	baseOutput, err := runner.Run(ctx, root, nil, "merge-base", "HEAD", overleafCommit)
	if err != nil {
		return nil, nil, fmt.Errorf("this folder shares no history with the Overleaf project; import the project into a new folder: %w", err)
	}
	base := strings.TrimSpace(baseOutput)
	tracked, err := runner.Run(ctx, root, nil, "diff", "--name-status", "-z", base)
	if err != nil {
		return nil, nil, err
	}
	outgoing = parseGitFileChanges(tracked)
	untracked, err := runner.Run(ctx, root, nil, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, nil, err
	}
	for _, path := range strings.Split(untracked, "\x00") {
		if path != "" {
			outgoing = append(outgoing, GitFileChange{Status: "A", Path: path})
		}
	}
	incoming, err = ListSnapshotChanges(ctx, runner, root, base, overleafCommit)
	return outgoing, incoming, err
}

// unresolved returns conflicted files that still need a person. A text file
// whose conflict markers were edited away counts as resolved.
func unresolved(ctx context.Context, runner GitRunner, root string) ([]string, error) {
	output, err := runner.Run(ctx, root, nil, "status", "--porcelain=v1", "-z", "--untracked-files=no")
	if err != nil {
		return nil, err
	}
	files := []string{}
	for _, entry := range strings.Split(output, "\x00") {
		if len(entry) < 4 {
			continue
		}
		code, path := entry[:2], entry[3:]
		switch code {
		case "UU", "AA":
			content, readErr := os.ReadFile(filepath.Join(root, path))
			if readErr != nil || strings.ContainsRune(string(content), 0) || strings.Contains(string(content), "<<<<<<< ") || strings.Contains(string(content), ">>>>>>> ") {
				files = append(files, path)
			}
		case "DD", "AU", "UD", "UA", "DU":
			files = append(files, path)
		}
	}
	return files, nil
}

// commitLocal commits every pending change, including a resolved merge.
func commitLocal(ctx context.Context, runner GitRunner, root, message string) error {
	files, err := unresolved(ctx, runner, root)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return &ConflictError{Files: files}
	}
	if _, err := runner.Run(ctx, root, nil, "add", "--all"); err != nil {
		return fmt.Errorf("stage local changes: %w", err)
	}
	status, err := runner.Run(ctx, root, nil, "status", "--porcelain=v1")
	if err != nil {
		return err
	}
	_, mergingErr := runner.Run(ctx, root, nil, "rev-parse", "--verify", "--quiet", "MERGE_HEAD")
	if strings.TrimSpace(status) == "" && mergingErr != nil {
		return nil
	}
	if _, err := runner.Run(ctx, root, nil, "commit", "-m", message); err != nil {
		return fmt.Errorf("commit local changes: %w", err)
	}
	return nil
}

// SyncLocal commits pending work, merges the fetched Overleaf commit, and for
// LocalSend pushes the result. It never forces a push.
//
// Args:
//   - ctx: Cancellation context.
//   - runner: Git process boundary.
//   - root: Repository root.
//   - view: Fetched comparison.
//   - direction: LocalBring or LocalSend.
//   - message: Commit message for pending changes.
//   - environment: Credential environment for the push.
//
// Returns:
//   - string: Commit the folder is at afterwards.
//   - error: *ConflictError or a Git failure.
func SyncLocal(ctx context.Context, runner GitRunner, root string, view LocalView, direction LocalDirection, message string, environment []string) (string, error) {
	if err := commitLocal(ctx, runner, root, message); err != nil {
		return "", err
	}
	if _, err := runner.Run(ctx, root, nil, "merge", "--no-edit", view.OverleafCommit); err != nil {
		files, listErr := unresolved(ctx, runner, root)
		if listErr == nil && len(files) > 0 {
			return "", &ConflictError{Files: files}
		}
		return "", fmt.Errorf("merge the Overleaf changes: %w", err)
	}
	if direction == LocalSend {
		if _, err := runner.Run(ctx, root, environment, "push", view.OverleafRemote, "HEAD:refs/heads/"+view.OverleafBranch); err != nil {
			return "", fmt.Errorf("push to Overleaf failed; no force push was attempted: %w", err)
		}
	}
	head, err := runner.Run(ctx, root, nil, "rev-parse", "HEAD")
	return strings.TrimSpace(head), err
}
