# set-terminal-hotkey

Makes Ctrl+Alt+T open the Windows default terminal application for the current user.

Requires: Windows PowerShell 5.1 or PowerShell 7.

## Behavior

- Creates a Start Menu shortcut with that hotkey, so it persists across sign-ins.
- `-Undo` removes it. A shortcut with the same path that the toolbox did not create is left unchanged and reported.

## Files it changes

`%APPDATA%\Microsoft\Windows\Start Menu\Programs\My Toolbox\Open Default Terminal.lnk`

## Source and tests

- Entry point: `src/tb/set-terminal-hotkey/set_terminal_hotkey.ps1`.
- Test: `pwsh tests/tb/set-terminal-hotkey/terminal-hotkey_test.ps1`
