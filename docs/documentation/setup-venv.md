# setup-venv

Adds or removes a `venv` shell command that activates the nearest `.venv`.

Requires: Bash; `awk`; `cat`; `dirname`; `grep`; `mktemp`; `rm`.

## Behavior

Detects whether the function is installed and offers the opposite action. `-y` or `--yes` skips the confirmation. Zsh is skipped when missing. No backups.

## Files it changes

A marked block in `~/.bashrc` and `~/.zshrc`.

## Source and tests

- Entry point: `assets/payload/packages/scripts/utils/setup_venv.sh`.
- Test: `bash tooling/checks/terminal-setup_test.sh`
