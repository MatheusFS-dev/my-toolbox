# Macros

`tb macros` opens the macro browser. Type to search titles, descriptions, paths, and script content. Enter opens Run or Download, Escape cancels. Run is disabled on unsupported systems. Download stays available and copies the script into an existing folder, asking before it overwrites.

## Macros shipped

- Paste Screenshot Path (AutoHotkey v2, Windows): copies the newest screenshot's path to the clipboard at start and on every new screenshot. The first run asks for the screenshot folder. The tray menu changes the folder, shows status, toggles diagnostics and sign-in startup (off by default), and uninstalls.
- VS Code split terminal: see below.

## Drivers and sidecar format

Packages live in `assets/payload/packages/macros/<driver>/`. The `autohotkey` driver finds `.ahk` files recursively, and `vscode` ships one script per operating system. A script may have a same-name `.json` sidecar with `title`, `description`, and ordered `arguments` (types `text` and `non_negative_integer`). Without a sidecar the title comes from the file name. A new script in a registered driver appears automatically. A new driver needs code in `internal/features/macros/`.

A missing AutoHotkey v2 runtime is offered from the official Windows installer.

Tests: `go test ./internal/features/macros`

## Terminal Beside

On Linux X11 or GNOME Wayland (Windows is covered in its own section below), run `tb macros`, select **VS Code split terminal**, then **Run**.
The foreground installer creates and installs `MatheusFS-dev.terminal-beside` using
`code --install-extension`. Reload existing VS Code windows after installation.
Running the installer again updates the same extension. **Download** saves a
self-contained shell installer that can be run with `sh split_terminal.sh` from
any directory, without the toolbox source tree.

Install VS Code, a default terminal registered as `x-terminal-emulator`, Node.js,
`zip`, `xdotool`, `wmctrl`, `xrandr`, `xprop`, and `gdbus` first. On Debian/Ubuntu, the helper
packages can be installed with:

```sh
sudo apt install nodejs zip xdotool wmctrl x11-xserver-utils x11-utils libglib2.0-bin
```

On a GNOME Wayland session, the installer needs only VS Code, `x-terminal-emulator`,
Node.js, `zip`, `gdbus`, and `gnome-extensions`, because the GNOME Shell extension
finds and places both windows. Wayland sessions outside GNOME are rejected.

With VS Code focused in a local workspace, press **Ctrl+Alt+S**, or run
**Terminal Beside: Open Terminal** from the Command Palette. Choose **Left** or **Right**
in the VS Code prompt. A fresh default terminal opens at the workspace root with
the project folder name as its title. It occupies the selected third of the usable
monitor, while VS Code occupies the other two-thirds. The terminal gets keyboard
focus. Dismissing the prompt opens nothing and leaves both windows in place.
Set `terminalBeside.terminalWidthPercent` in VS Code Settings to choose
the terminal width as a percentage of the monitor work area (1–99). The default
is one third. For example, set it to `40` for a 40% terminal and 60% VS Code.
Smart pairing is controlled by `terminalBeside.smart` (default on). It links the
terminal and VS Code so focusing either raises both, minimizing or restoring either
does the same to the other, and resizing one resizes the other.
The installer installs the `terminal-beside@matheusfs-dev` GNOME Shell extension (GNOME 46,
X11 and Wayland) to `~/.local/share/gnome-shell/extensions/` and enables it. After the first install
or an update, restart the shell (on X11: Alt+F2, `r`, Enter; on Wayland: log out and back in). The installer registers
the extension, so no `gnome-extensions enable` is needed. Without the extension, Ctrl+Alt+S shows an error and moves nothing.
Set `terminalBeside.smart` to `false` to place the windows once, as before. On Wayland the
extension is always required: X11 tools cannot see Wayland windows, so the VS Code extension
asks it over D-Bus for the focused window (`FocusedWindow`) and then polls `PairLaunched`, which
matches the new terminal by process id or title, places it, and links the pair only when smart
pairing is on.
The GNOME extension declares the `unlock-dialog` session mode, so pairs survive a screen lock.
Restarting the shell or disabling the extension ends every pair, so press Ctrl+Alt+S again afterwards.
The workspace folder determines the directory, regardless of the active file or
integrated terminal directory. Multiple-folder workspaces always show a picker.
Canceling the picker does nothing. Repeated completed invocations create fresh
terminals. Overlapping invocations are ignored while a terminal is opening.

The extension supports local workspaces on Linux X11 and GNOME Wayland. Empty, remote, and
virtual workspaces and non-GNOME Wayland sessions show an explanatory notification. The default
terminal must accept `-T TITLE` and create a fresh window, as Kitty does. Startup
and window-identification failures leave VS Code's layout unchanged and produce
an error notification. The startup detection window is five seconds, with bounded
individual X11 command timeouts.

Existing terminal settings and user keybindings are preserved. The installer
warns if a default or named VS Code profile has a conflicting Ctrl+Alt+S user
binding, or if those bindings cannot be parsed. User bindings take precedence.
Use **Preferences: Open Keyboard Shortcuts** to assign another shortcut to
**Terminal Beside: Open Terminal** if needed. Other extensions can also contribute
this shortcut. The installer checks user bindings, not every extension binding.

To remove the extension:

```sh
code --uninstall-extension MatheusFS-dev.terminal-beside
```

Reload existing VS Code windows after removal. Already opened terminals remain
ordinary terminal windows and can be closed normally.

For a desktop smoke check, open a local project in VS Code, press Ctrl+Alt+S,
choose each side in turn, run `pwd` in the new terminal, and check the root
directory, one-third terminal width, panel clearance, and keyboard focus. Repeat
on another monitor, then cancel the side prompt and check that no window moves.
Try a multiple-folder workspace and cancel its folder picker.

Automated checks:

```sh
go test ./internal/features/macros ./internal/ui
node --test tooling/checks/vscode_split_terminal_test.cjs
sh -n assets/payload/packages/macros/vscode/split_terminal.sh
shellcheck assets/payload/packages/macros/vscode/split_terminal.sh
sh tooling/checks/output_contract_test.sh
python3 tooling/checks/output_contract_audit.py
```

### Windows

On Windows, run `tb macros`, select **VS Code split terminal**. The entry first asks whether you want the Linux
or the Windows version. For the system you are on, choose **Run** or **Download**.
For the other system only **Download** is offered, which saves that system's
installer (`split_terminal.sh` or `split_terminal.ps1`). The PowerShell installer runs with
`powershell -ExecutionPolicy Bypass -File split_terminal.ps1` from any directory.
It installs the same `MatheusFS-dev.terminal-beside` extension id with
`code --install-extension`, so reload existing VS Code windows afterwards.

Install VS Code with its `code` command on PATH and Windows Terminal (`wt`)
first. Windows PowerShell 5.1 ships with Windows and is the only other requirement.
Node.js is not needed.

With VS Code focused in a local workspace, press **Ctrl+Alt+S**, or run
**Terminal Beside: Open Terminal** from the Command Palette. Choose **Left** or
**Right** in the VS Code prompt. A fresh Windows Terminal window opens at the
workspace root and takes the selected third of the work area of the monitor that
holds VS Code. VS Code takes the other two thirds, and the terminal gets keyboard
focus. Dismissing the prompt opens nothing and leaves both windows in place.
The `terminalBeside.terminalWidthPercent` setting also applies on
Windows. It accepts 1–99 and defaults to one third.
Windows hides the taskbar area from the
work area, and invisible window borders are compensated so both windows sit flush.
The terminal window title is the project folder name.

Workspace selection, single-flight behavior, and the remote, virtual, and empty
workspace messages match Linux. The extension runs a small PowerShell helper
(`split.ps1` inside the extension) to identify the focused VS Code window and to
move windows. If Windows Terminal does not show a titled window within eight
seconds, VS Code is left in place and an error notification appears. The
helper uses per-monitor DPI awareness and re-applies the placement until
Windows accepts it, so monitors with different scaling or resolution tile correctly.

Smart pairing is controlled by `terminalBeside.smart` (default on) and behaves as
on Linux. After the windows are placed, the extension starts a second helper
(`pair.ps1` inside the extension) in the background. Focusing or Alt-Tabbing to
either window raises both, and resizing one window moves the shared edge so the
other follows. The link ends when either window closes, is maximized, covers the
whole monitor, is dragged away from the other (gap above 2 px), or would leave
the other narrower than 100 px. A minimized window is ignored until it is
restored, and pairing the same VS Code window again stops the older helper. The
helper subscribes to Windows events, so it uses no CPU while nothing changes, and
it exits on its own when the link ends. No extra install step is needed, only a
reload of VS Code. If the helper does not report ready within ten seconds, the
extension shows an error and the windows stay placed. Set `terminalBeside.smart`
to `false` to place the windows once.

**Shift+Alt+S** runs the same command. On layouts such as US-International,
Ctrl+Alt+S is AltGr+S and types `ß`, so VS Code never receives it as a shortcut.
When the installer finds such a layout, it also installs an AutoHotkey v2 script to
`%APPDATA%\my-toolbox` and starts it at sign-in. While VS Code is focused, the script
turns Ctrl + left Alt + S into Shift+Alt+S. The right AltGr key still types `ß`.
Without AutoHotkey v2 the installer prints a warning, and Shift+Alt+S still works.
To remove the script, right-click its tray icon and choose **Uninstall this shortcut**.

Windows 11 draws translucent borders and rounded corners, which let the background
show between two windows that touch. The helper overlaps the frames by the border
width and squares the corners. They become round again when the smart pairing ends.
With `terminalBeside.smart` off, they stay square until the window closes.

The bindings are limited to Windows with `"when": "isWindows"`. The installer warns
about conflicting Ctrl+Alt+S or Shift+Alt+S user bindings in the default and named profiles
under `%APPDATA%\Code\User` and never edits them.

To remove the extension:

```powershell
code --uninstall-extension MatheusFS-dev.terminal-beside
```

Windows checks:

```powershell
go test ./internal/features/macros
node --test tooling/checks/vscode_split_terminal_windows_test.cjs
python tooling/checks/output_contract_audit.py
```
