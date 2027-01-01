# set-default-cwd

Makes Bash and Zsh start in a chosen WSL directory when opened from home.

Requires: Bash; `awk`; `chmod`; `cmp`; `cp`; `date`; `grep`; `mktemp`; `mv`; `od`; `rm`; `tail`; `tr`.

## Behavior

- Asks for the directory.
- Writes one block between `# >>> project-template:wsl:default-cwd >>>` markers and keeps the rest of the file.
- Copies each changed file to `<file>.project-template-<timestamp>-....bak` first.

## Files it changes

`~/.bashrc` and `~/.zshrc`

## Source and tests

- Entry point: `src/tb/set-default-cwd/set_default_cwd.sh`.
- Test: `bash tests/shared/terminal-setup_test.sh`

## Constraints

WSL only.
