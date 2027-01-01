# overleaf-sync

Imports an Overleaf project into a local folder and syncs it, or syncs two remote branches, from a local browser page.

Requires: Git.

## Behavior

- Serves the page on `127.0.0.1` on a free port.
- Import clones the project and excludes LaTeX build files through `.git/info/exclude`.
- Never force-pushes. Edits to the same passage on both sides stop the sync and list the files.
- Tokens are kept by a working Git credential manager, otherwise in a current-user-only file.

## Files it changes

The chosen project folder and `my-toolbox/overleaf-sync-tokens.json` in the user configuration directory.

## Source and tests

- `internal/features/overleafsync/`.
- Test: `go test ./internal/features/overleafsync`
