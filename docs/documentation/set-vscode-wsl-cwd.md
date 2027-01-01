# set-vscode-wsl-cwd

Opens a chosen WSL directory in VS Code and uses it as the start directory of a managed terminal profile.

Requires: Windows PowerShell 5.1 or PowerShell 7; WSL; VS Code with WSL support.

## Behavior

- Runs on Windows. Asks for the WSL path, or takes `-WslPath`.
- Edits the managed profile `WSL (project-template)` and keeps JSONC comments.
- Backs up `settings.json` before a change. `-Undo` removes the profile.

## Files it changes

`%APPDATA%\Code\User\settings.json`

## Source and tests

- Entry point: `assets/payload/packages/scripts/terminal/windows/set_vscode_wsl_cwd.ps1`.
- Tests: run `pwsh tooling/checks/windows-prompt_test.ps1` for the output helper. The JSONC editing has no dedicated test.
