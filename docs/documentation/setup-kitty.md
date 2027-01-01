# setup-kitty

Builds a Kitty terminal setup on Debian or Ubuntu.

Requires: Bash; sudo; Debian or Ubuntu; apt-get; `chown`; `cut`; `dirname`; `getent`; `install`.

## Behavior

- Runs as root through `sudo` and works on the invoking user's home.
- Asks which steps to run: shell (Zsh, Oh My Zsh), prompt, plugins, Zellij, fonts, aliases, desktop integration, default terminal.
- A failed optional step does not stop the rest. The Nautilus integration is skipped when Nautilus is missing.

## Files it changes

An existing `kitty.conf` is copied to `kitty.conf.backup.<timestamp>` before it is replaced. Kitty itself goes to `~/.local/kitty.app`. Also `~/.bashrc`, `~/.zshrc`, tools under `~/.cargo` and `~/.local`, and the system default terminal when chosen.

## Source and tests

- Entry point: `src/tb/setup-kitty/setup_kitty.sh`.
- Each step lives in one file under `src/tb/setup-kitty/modules/`, or under `src/shared/shell/terminal/` when Kitty and Alacritty run the same step.
- Test: `bash tests/shared/terminal-setup_test.sh` covers the shared prompts; `bash -n` the changed module.
