# setup-windows

Sets up Windows Terminal, PowerShell 7, fonts, and terminal tools with WinGet.

Requires: Windows PowerShell 5.1 or PowerShell 7; Windows 10 build 17763+ or Windows 11; WinGet.

## Behavior

- Installs `Microsoft.WindowsTerminal` and `Microsoft.PowerShell`, and optionally Starship, Zellij, FiraCode Nerd Font, and PSFzf.
- Backs up the managed settings when possible and reports the backup path.
- Reports each package result. Earlier changes remain when a later step fails.

## Files it changes

Windows Terminal `settings.json`, the PowerShell profile, Starship and VS Code settings when selected.

## Source and tests

- Entry point: `src/tb/setup-windows/setup_windows.ps1`, main function `Invoke-WindowsTerminalSetup` in `src/tb/setup-windows/modules/installer.ps1`.
- Tests: `tests/tb/set-vscode-wsl-cwd/windows-prompt_test.ps1` covers the output helper.
