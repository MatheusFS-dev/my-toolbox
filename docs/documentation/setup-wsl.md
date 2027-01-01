# setup-wsl

Sets up selected shell and terminal tools on Ubuntu 22.04 or 24.04 under WSL.

Requires: Bash; sudo; WSL Ubuntu 22.04 or 24.04; apt-get; `cut`; `dirname`; `env`; `getent`; `grep`; `sort`.

## Behavior

- Runs with `sudo` for apt, then configures the invoking user.
- Installs all selected apt packages in one pass, backs up managed configuration when possible, and continues past optional failures.

## Files it changes

`~/.bashrc`, `~/.zshrc`, installed tools, and the Windows Terminal Shift+Enter binding when selected.

## Source and tests

- Entry point: `assets/payload/packages/scripts/terminal/wsl/setup_wsl.sh`, steps in `modules/`.
- Tests: `bash tooling/checks/terminal-setup_test.sh`, `pwsh tooling/checks/wsl-shift-enter_test.ps1`

## Constraints

WSL only.
