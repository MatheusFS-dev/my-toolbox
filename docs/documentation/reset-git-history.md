# reset-git-history

Replaces the current branch history with one commit and force-pushes it to `origin`.

Requires: Bash; Git; grep.

## Behavior

Warns, then requires the text `RESET`. Pushes with `--force-with-lease` and expires the reflog.

## Files it changes

The current branch, `origin`, and local refs. Other local branches, tags, and reflogs are deleted.

## Source and tests

- Entry point: `assets/payload/packages/scripts/utils/reset_git_history.sh`.
- Test: `bash tooling/checks/reset-git-history_test.sh`

## Constraints

Cannot be undone without an independent backup.
