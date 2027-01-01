# install-vscode-nautilus

Adds "Open in VS Code" to the Nautilus context menu for local folders.

Requires: Bash; sudo; Debian or Ubuntu; apt-get; `cut`; `dirname`; `getent`; `id`; `install`.

## Behavior

- Requires root, Nautilus, the `code` command for the invoking user, and a running desktop session (D-Bus socket). Each missing item stops before any change.
- Installs `python3-nautilus` with apt, writes the extension, and restarts Nautilus.

## Files it changes

`~/.local/share/nautilus-python/extensions/vscode_nautilus.py` and the apt package.

## Source and tests

- Entry point: `assets/payload/packages/scripts/terminal/vscode/install_vscode_nautilus.sh`, extension `vscode_nautilus.py` beside it.
- Test: `bash tooling/checks/terminal-setup_test.sh`
