<p align="center">
  <img src="assets/readme/hero.svg" alt="my-toolbox: portable terminal tools for Linux and Windows" width="100%">
</p>

<p align="center">
  <a href="https://github.com/MatheusFS-dev/my-toolbox/blob/main/LICENSE"><img src="https://img.shields.io/github/license/MatheusFS-dev/my-toolbox?style=flat-square" alt="License" /></a>
  <a href="https://github.com/MatheusFS-dev/my-toolbox/stargazers"><img src="https://img.shields.io/github/stars/MatheusFS-dev/my-toolbox?style=flat-square" alt="Stars" /></a>
  <a href="https://github.com/MatheusFS-dev/my-toolbox/network/members"><img src="https://img.shields.io/github/forks/MatheusFS-dev/my-toolbox?style=flat-square" alt="Forks" /></a>
  <a href="https://visitor-badge.laobi.icu/badge?page_id=MatheusFS-dev.my-toolbox"><img src="https://visitor-badge.laobi.icu/badge?page_id=MatheusFS-dev.my-toolbox" alt="Visitors" /></a>
</p>

`tb` is a portable terminal toolbox for Linux x64, Linux ARM64, and Windows x64. It brings supported command-line agents, base tools, Superpowers plugins, terminal utilities, and reusable agent workspace templates into one platform-aware catalog. Installing the toolbox itself does not require `sudo`.

## Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Portable Agent Configuration Package](#portable-agent-configuration-package)
- [Usage](#usage)
- [Macros](#macros)
- [Tool Catalog](#tool-catalog)
- [Monitor](#monitor)
- [Uninstallation](#uninstallation)
- [Development](#development)
- [Contributing](#contributing)
- [License](#license)
- [Collaborators](#collaborators)
- [References](#references)

## Overview

<p align="center">
  <img src="assets/readme/flow.svg" alt="How a run works: choose tools in one catalog, configure the execution, then the tools run in catalog order and stop at a failure" width="100%">
</p>

| Capability | Details |
| --- | --- |
| Supported systems | Linux x64, Linux ARM64, and Windows x64 |
| Interactive workflow | Categorized, multi-select terminal interface through `tb list` |
| Guide library | Searchable bundled Markdown articles through `tb search` |
| Macro library | Searchable AutoHotkey (Windows), ydotool (Linux), and daily Codex cronjob (native systemd Linux) macros through `tb macros` |
| Platform awareness | Native Linux, WSL, and Windows filtering before commands are shown or run |
| Catalog source | Tool names, categories, descriptions, and platform rules in `assets/payload/commands.json` |
| Maintenance | Built-in macro browser, search, update, version, help, and uninstall commands |

The toolbox gathers all required answers before it runs selected tools, executes them in catalog order, and stops at the first failure. Unsupported tools return an explicit platform error, while direct-only commands remain available through `tb help`.

## Installation

### Linux

<p align="center">
  <img src="assets/readme/install.svg" alt="Install the toolbox, check the version, open the catalog" width="100%">
</p>

```sh
curl -fsSL https://matheusfs-dev.github.io/my-toolbox/install.sh | sh
```

or, via cutt.ly:

```sh
curl -fsSL https://cutt.ly/tblinux | sh
```

Then check the version and open the catalog:

```sh
tb version
tb list
```

Bash, Zsh, and Python are not universal installation requirements. Bash and Zsh are independent, optional completion integrations: completion assets are always installed, while profile changes are made only for detected shell executables. Released `tb` binaries are statically compiled, so Go is not required to install, run, or update my-toolbox.

### Windows PowerShell

```powershell
irm https://matheusfs-dev.github.io/my-toolbox/install.ps1 | iex
```

or , via cutt.ly:

```powershell
irm https://cutt.ly/tbwin | iex
```

On Windows, the installer adds `%LOCALAPPDATA%\my-toolbox\bin` to the user `PATH` and activates it in the current PowerShell session, making `tb` available immediately. Running the installer again repairs the managed `PATH` entry without duplicating equivalent entries.

The installers publish top-level `tb` completion assets for Bash, Zsh, Windows PowerShell 5.1, and PowerShell 7. On Linux, marked source blocks are added only for detected Bash or Zsh executables; a missing shell is left untouched. On Windows, both PowerShell `CurrentUserAllHosts` profiles are updated. Open a new shell session after installation to activate completion.

Every release includes `tb-markdown-reader` for its platform. Rust and a separate upstream reader installation are not required to install, run, or update the toolbox. Both installers validate the bundled reader with its self-check before activating the release.

Bootstrap installation does not replace an existing toolbox. When a newer release is available, `tb update` stages it alongside the active version, verifies the archive and bundled reader, then switches `current.txt` to activate it. The previous version is retained. If staging, validation, or activation fails, the active version, wrapper, and current-version pointer are preserved.

After a successful update, including when the toolbox is already current, `tb update` checks an installed Monitor runtime and updates it automatically when its package version is older than the version bundled with the active toolbox. It then lists previously used global agent setups and asks once whether to rerun all of them. The default answer is No. If confirmed, the active toolbox version reruns them in catalog order with each setup's own prompts and requirement checks. Refresh stops at the first failure and reports commands not run; a successful toolbox upgrade remains installed.

Toolbox remembers successful runs of the global `setup-agents-codex`, `setup-agents-claude`, `setup-agents-antigravity`, and `setup-agents-opencode` commands. Earlier runs are not detected retroactively. Markers live in the stable `my-toolbox/used-tools` data directory and are removed by `tb uninstall`. Software installers, plugins, project setup, and terminal commands are excluded.

## Portable Agent Configuration Package

Each GitHub Release includes [agent-configs-portable.zip](https://github.com/MatheusFS-dev/my-toolbox/releases/latest/download/agent-configs-portable.zip). It contains ready-to-copy `.codex`, `.claude`, `.gemini`, and `.config/opencode` user-configuration folders for Codex, Claude Code, Antigravity CLI, and OpenCode, including their shared instructions, settings, status lines, and skills. It does not install my-toolbox or any software, and it does not require administrator permissions or `sudo` on the receiving computer. Claude Code and Antigravity CLI use the included Python status-line scripts, so Python 3 must already be available for those status lines to run. The remaining instructions, settings, and skills can still be copied without Python.

Extract the ZIP and copy the contents of its `agent-configs-portable/home/` folder into your user home directory: `%USERPROFILE%` on Windows or `$HOME` on Linux. The commands below make a timestamped backup of any existing managed agent directories before copying the replacements. Close the agents first.

> [!WARNING]
> These commands replace your existing `.codex`, `.claude`, and `.gemini` directories as complete units. They preserve a backup in your home directory, but do not merge local changes.

### Windows PowerShell

```powershell
$ErrorActionPreference = 'Stop'
$assetUrl = 'https://github.com/MatheusFS-dev/my-toolbox/releases/latest/download/agent-configs-portable.zip'
$workDir = Join-Path $env:TEMP "agent-configs-portable-$([guid]::NewGuid())"
$archive = Join-Path $workDir 'agent-configs-portable.zip'
New-Item -ItemType Directory -Path $workDir | Out-Null
Invoke-WebRequest -Uri $assetUrl -OutFile $archive
Expand-Archive -LiteralPath $archive -DestinationPath $workDir
$packageHome = Join-Path $workDir 'agent-configs-portable\home'
$missingFolders = @('.codex', '.claude', '.gemini') | Where-Object {
    -not (Test-Path -LiteralPath (Join-Path $packageHome $_) -PathType Container)
}
if ($missingFolders.Count -gt 0) {
    throw "The downloaded package is missing: $($missingFolders -join ', ')"
}
$backupDir = Join-Path $env:USERPROFILE "agent-config-backup-$([guid]::NewGuid())"
New-Item -ItemType Directory -Path $backupDir | Out-Null
'.codex', '.claude', '.gemini' | ForEach-Object {
    $destination = Join-Path $env:USERPROFILE $_
    if (Test-Path -LiteralPath $destination) {
        Move-Item -LiteralPath $destination -Destination $backupDir
    }
}
Copy-Item -Path (Join-Path $packageHome '*') -Destination $env:USERPROFILE -Recurse -Force
```

### Linux

```sh
set -eu
asset_url='https://github.com/MatheusFS-dev/my-toolbox/releases/latest/download/agent-configs-portable.zip'
work_dir=$(mktemp -d)
trap 'rm -rf "$work_dir"' EXIT
curl -fL "$asset_url" -o "$work_dir/agent-configs-portable.zip"
unzip -q "$work_dir/agent-configs-portable.zip" -d "$work_dir"
package_home="$work_dir/agent-configs-portable/home"
for name in .codex .claude .gemini; do
    [ -d "$package_home/$name" ] || {
        printf 'Downloaded package is missing %s\n' "$name" >&2
        exit 1
    }
done
backup_dir=$(mktemp -d "$HOME/agent-config-backup.XXXXXX")
for name in .codex .claude .gemini; do
    if [ -e "$HOME/$name" ] || [ -L "$HOME/$name" ]; then
        mv "$HOME/$name" "$backup_dir/$name"
    fi
done
cp -a "$package_home/." "$HOME/"
```

The portable ZIP is assembled from the same bundled agent-workspace template as the installers, so each release updates both together.

## Usage

<p align="center">
  <img src="assets/readme/usage.svg" alt="Choose and run tools, browse the macros, search the guides, update the toolbox" width="100%">
</p>

```text
tb list
tb macros
tb search
tb <tool> [arguments...]
tb update
tb uninstall
tb version
tb help
```

Run `tb list` to open the categorized selector. Type to filter command names and descriptions with case-insensitive word-prefix matching. Spaces, hyphens, and underscores separate query words, and every query word must match. Use Up and Down to move through visible tools, Tab to toggle the focused tool, then Enter to review the selected tools in a confirmation dialog. Space is part of the filter query. Escape clears a query and otherwise does nothing. Ctrl+C cancels.

```text
SELECT TOOLS

› Type to filter tools

  Agents Install Tools
› ◯ install-codex
    Install Codex for the current user on Linux or Windows. Skips
    installation when `codex` is already available.
    Requires: Bash
  ◉ install-claude
    Install Claude Code for the current user on Linux or Windows. Skips
    installation when `claude` is already available.

↑/↓ move • tab toggle • enter run • esc clear • ctrl+c cancel
1 tool selected
```

The example is shortened to show the row layout. The live selector wraps to the current terminal width, capped at 72 columns. Its title, filter, and controls remain visible while tool rows scroll. Selected markers and names are green, while descriptions remain gray. The run confirmation defaults to No and shows the selected count and tool names before starting anything.

Run `tb search` to browse the bundled Markdown guides. Type to filter by title, headings, or body text; use Up and Down to choose a result and Enter to open it. Search pauses while the bundled reader occupies the terminal. Escape or `q` closes the reader, including any open reader panel, and resumes the same query, selection, and results position.

The reader renders headings, emphasis, lists, task lists, tables, links, and YAML/TOML frontmatter in GitHub Dark colors. Code cards use syntax highlighting and wrap long lines to the terminal width. Mermaid diagrams render as terminal text, math uses Unicode approximations, and ordinary Markdown images display their alternative text.

| Reader control | Action |
| --- | --- |
| Mouse wheel, Up/Down, or `k`/`j` | Navigate through the document |
| Page Up/Page Down | Move one document page |
| `u`/`d` | Move half a document page |
| `gg`/`G` | Jump to the document beginning/end |
| Home/End | Move to the current line's beginning/end |
| `f` / `o` | Open or dismiss the internal-link picker / heading outline |
| Enter | Open or close the selected table or Mermaid panel; follow a picker selection |
| Click `[ Copy ]` / press `c` | Copy that code card / the first code card intersecting the viewport |
| Escape or `q` | Return to search |

Copying includes the whole code block, preserving its whitespace and trailing newline when present, without Markdown fences, color escapes, or display wrapping. The reader tries the native clipboard first, then emits OSC 52 for terminals that support clipboard writes. Mermaid diagrams and frontmatter are not code-copy cards.

If the bundled reader cannot be located, prepared, or started, or exits with an error, `tb search` closes its interface, writes a warning to stderr, and prints the selected article's raw Markdown to stdout. It appends a newline only when the source lacks one and exits successfully if both outputs can be written.

`tb list` excludes direct-only commands, while `tb help` includes them. Running `tb` without arguments is invalid and directs you to `tb list`. Help output uses ANSI styling only when standard output is a terminal; redirected output remains plain text with the same hierarchy.

Tab completion suggests environment-supported built-in, listed, and direct-only command names for the first argument after `tb`. The toolbox does not add flag, path, or later-argument suggestions for commands delegated to selected tools.

## Macros

Run `tb macros` to browse the bundled macro library. Type to search each macro's title, description, relative path, and script content; use Up and Down to move, Enter to open the action menu, and Escape or Ctrl+C to cancel. Supported OSs appear in red below each description. All subpackages remain visible, but **Run** is disabled on unsupported OSs; **Download** stays available.

The autohotkey and ydotool subpackages include **Press key after X ms**, with defaults of `Enter` and `12000000` milliseconds. **Run** asks for the values and schedules the macro in the background, prints its PID, and returns immediately.

- **autohotkey — Windows only:** requires AutoHotkey v2. If no working runtime is found, the toolbox offers the official Windows installer and validates the result. Run `tb macros` again after installation.
- **ydotool — Linux:** uses Linux input events for Wayland or X11. If ydotool is missing or incompatible, the toolbox offers to build checksum-verified v1.0.4 into `~/.local/bin`, using CMake, Make, and a C compiler, then continues running the selected macro. This also supports Linux ARM64. Older 0.1.x packages are rejected.

**Paste Screenshot Path** is an AutoHotkey Windows macro with no arguments. Run it from `tb macros`. First launch asks for your screenshot folder, defaulting to `%USERPROFILE%\Pictures\Screenshots`, and saves that choice. The macro copies the newest image's full path to the clipboard at startup and whenever a new screenshot is saved. Paste it normally with Ctrl+V. Windows directory notifications trigger updates with no polling interval or intentional delay. Unrelated file changes preserve the clipboard. The tray menu lets you change the folder, view status, enable diagnostics or sign-in startup, exit, and uninstall. Sign-in startup is opt-in.

`tb macros` automatically reuses a working `ydotoold` or starts it in the background. When `/dev/uinput` requires elevated access, `sudo` may ask for your password. The toolbox creates a socket owned by your user with mode `0600`, waits for startup, and passes the socket configuration to the macro automatically. An existing `YDOTOOL_SOCKET` setting is respected; otherwise the toolbox uses `~/.ydotool_socket` when starting its daemon. Later runs reuse the daemon, and it starts again on demand after a reboot.

The toolbox validates macro arguments before daemon startup and prints log paths for daemon startup and background macro errors. If authorization or startup fails, the macro is not scheduled.

The ydotool timer accepts `Enter`, `Space`, `Tab`, `Escape`, arrow/navigation keys, or a numeric Linux keycode (1–767). Numeric codes refer to physical keys, not layout-independent characters. A downloaded timer can be run as `sh press_key_after_x_ms.sh Enter 1000` with ydotool on `PATH` and the daemon configured.

**Download** copies only the selected `.ahk` or `.sh` file into an existing directory, accepts absolute paths, paths relative to the current directory, and `~` paths, and asks before overwriting. The downloaded script retains its direct-execution defaults.

The **cronjob — native systemd Linux** subpackage includes **Schedule Codex Hi**, **Schedule Claude Hi**, and **Schedule Antigravity Hi**. Select **Run** for the client you want and enter a daily local time in `HH:MM` format, or accept the `07:00` default. Each installer runs in the foreground, enables and starts an existing `cron.service` or `crond.service` using `sudo` when needed, and installs one user crontab entry for every day of the week. The three installers, schedules, configuration directories, status commands, and cron blocks are independent: installing, reconfiguring, or removing one does not change the others. Setup requires the matching CLI to be installed and logged in, `crontab`, systemd, `flock`, and standard GNU/Linux utilities; it does not install OS packages, invoke the client, or open the status viewer. These jobs require native systemd Linux; WSL is unsupported.

The scheduled requests are fixed by client: Codex runs `codex exec --ephemeral --skip-git-repo-check --sandbox read-only --color never Hi`, Claude runs `claude --print --no-session-persistence --permission-mode plan Hi`, and Antigravity runs `agy --print --mode plan Hi`. The machine must be awake with cron running at the scheduled local time; normal cron timezone and daylight-saving behavior applies. Runs are not retried, and overlapping runs for the same client are skipped. A zero client exit status is recorded as success; non-zero exits are recorded as errors, with client output written to that client's latest-run log.

Run `codex-hi`, `claude-hi`, or `agy-hi` to view that client's schedule, recent timestamped events, and continuous status updates until Ctrl+C. The viewer reports schedule and scheduler health, including whether the cron service is active/enabled and whether its cron entry is present; it checks scheduler health every 30 seconds. Run events include submission, client output, success or failure, and waiting for the next run. Each command is installed at `~/.local/bin/<client>-hi`; add `~/.local/bin` to `PATH` if needed. Runtime files are stored under `${XDG_DATA_HOME:-$HOME/.local/share}/<client>-hi`, and event/latest-run logs under `${XDG_STATE_HOME:-$HOME/.local/state}/my-toolbox/<client>-hi`.

Re-running an installer changes only that client's daily schedule and preserves its history. `tb uninstall` leaves these jobs installed. To remove one job, run its command with `--uninstall` (for example, `claude-hi --uninstall`); this removes only that client's schedule, wrapper, configuration, and logs, while leaving the shared cron service, unrelated crontab entries, and the other two jobs intact. A downloaded installer can be run as `sh codex_hi.sh 07:00`, `sh claude_hi.sh 07:00`, or `sh agy_hi.sh 07:00`; omit the time to be prompted.

Macro packages live below `assets/payload/packages/macros`. The `autohotkey` driver discovers regular `.ahk` files recursively; `ydotool` and `cronjob` discover `.sh` files. Both shell drivers require `--check` followed by the macro arguments, validating without side effects. Cronjob installers run in the foreground. A script can have an optional same-basename `.json` sidecar containing its title, description, and ordered argument definitions; scripts without sidecars derive their title from the filename and receive no toolbox-supplied arguments. Argument types are `text`, `non_negative_integer`, and `time_24h`. Adding a script to a registered subpackage is automatic; another subpackage requires a driver implementation.

## Tool Catalog

The command catalog is defined in `assets/payload/commands.json`. The descriptions below summarize each tool and its relevant safeguards.

### Agents Install Tools

- `install-opencode` (Linux or WSL): Install OpenCode for the current Linux or WSL user. Skips installation when `opencode` is already available.
  Requires: Bash.
- `install-codex`: Install Codex for the current user on Linux or Windows. Skips installation when `codex` is already available.
  Requires: Bash (Linux/WSL); Windows PowerShell 5.1 or PowerShell 7 (Windows).
- `install-claude`: Install Claude Code for the current user on Linux or Windows. Skips installation when `claude` is already available.
  Requires: Bash (Linux/WSL); Windows PowerShell 5.1 or PowerShell 7 (Windows).
- `install-antigravity`: Install Antigravity for the current user on Linux or Windows. Skips installation when `agy` is already available.
  Requires: Bash (Linux/WSL); Windows PowerShell 5.1 or PowerShell 7 (Windows).

- `install-superpowers-codex`: Add the Superpowers plugin to Codex. Requires Codex plugin management, skips an existing installation, and leaves other plugins unchanged.
  Requires: Codex with plugin management.
- `install-superpowers-claude`: Add the Superpowers plugin to Claude Code for the current user. Requires plugin management, skips an existing installation, and leaves other plugins unchanged.
  Requires: Claude Code with plugin management.
- `install-superpowers-antigravity`: Add the Superpowers plugin to Antigravity from its GitHub repository. Requires plugin management, skips an existing installation, and leaves other plugins unchanged.
  Requires: Antigravity with plugin management.
- `install-superpowers-opencode`: Add the Superpowers plugin to OpenCode configuration for the current user. OpenCode must be installed when running this tool. Skips an existing installation and preserves other plugins.
  Requires: OpenCode.

### Agents Workspace Setup

- `setup-agents-codex`: Set up global Codex instructions, configuration, optional profiles, and packaged skills. Shows every conflict before asking whether to replace or back it up.
  Requires: Python 3.9+, or Python 2.7 with `toml==0.10.2` (Linux/WSL); Python 3.9+ (Windows).
- `setup-agents-claude`: Set up global Claude Code instructions, settings, and packaged skills. Shows every conflict before asking whether to replace or back it up.
  Requires: Python 3.9+, or Python 2.7 with `toml==0.10.2` (Linux/WSL); Python 3.9+ (Windows).
- `setup-agents-antigravity`: Set up global Antigravity instructions, settings, and packaged skills. Shows every conflict before asking whether to replace or back it up.
  Requires: Python 3.9+, or Python 2.7 with `toml==0.10.2` (Linux/WSL); Python 3.9+ (Windows).
- `setup-agents-opencode`: Set up global OpenCode instructions, permissions, and packaged skills. Shows every conflict before asking whether to replace or back it up.
  Requires: Python 3.9+, or Python 2.7 with `toml==0.10.2` (Linux/WSL); Python 3.9+ (Windows).
- `setup-agents-project`: Add instruction files for selected agents to an existing project. Can update `.gitignore` and back up conflicting managed instruction files.
  Requires: Python 3.9+, or Python 2.7 with `toml==0.10.2` (Linux/WSL); Python 3.9+ (Windows).

### Agents Local Setup

- `local-llm` (Linux or WSL): Open the local Ollama and OpenCode dashboard, or run its Maestro worker interface.
  Requires: OpenCode.

### Base Tools

- `install-uv`: Install uv for the current user on Linux or Windows without changing shell `PATH` configuration. Skips installation when `uv` is already available.
  Requires: Bash (Linux/WSL); Windows PowerShell 5.1 or PowerShell 7 (Windows).
- `install-gh`: Download, verify, and install the latest GitHub CLI for the current user. Shows `PATH` guidance when needed.

### Terminal

- `setup-alacritty` (native Linux): Build an Alacritty-based terminal setup on Debian or Ubuntu. Choose shell tools, fonts, desktop integrations, and default-terminal options; the existing Alacritty configuration is replaced without a backup.
  Requires: Bash; sudo; Debian or Ubuntu; apt-get; `chown`; `cut`; `dirname`; `getent`.
- `setup-kitty` (native Linux): Build a Kitty-based terminal setup on Debian or Ubuntu. Choose shell tools, fonts, desktop integrations, and default-terminal options; the existing Kitty configuration is backed up before replacement.
  Requires: Bash; sudo; Debian or Ubuntu; apt-get; `chown`; `cut`; `dirname`; `getent`; `install`.
- `install-vscode-nautilus` (native Linux): Add an Open in VS Code action to the Nautilus context menu for local folders. Requires VS Code's `code` command, installs the required Nautilus extension, and restarts Nautilus.
  Requires: Bash; sudo; Debian or Ubuntu; apt-get; `cut`; `dirname`; `getent`; `id`; `install`.
- `setup-windows` (Windows): Set up Windows Terminal, PowerShell 7, selected fonts, and terminal tools with WinGet. Backs up managed configuration when possible and reports each result.
  Requires: Windows PowerShell 5.1 or PowerShell 7; Windows 10 build 17763+ or Windows 11; WinGet.
- `set-terminal-hotkey` (Windows): Make `Ctrl+Alt+T` open the Windows default terminal application for the current user. The Start Menu shortcut persists across sign-ins and reboots; run with `-Undo` to remove it.
  Requires: Windows PowerShell 5.1 or PowerShell 7.
- `setup-wsl` (WSL): Set up selected shell and terminal tools on Ubuntu 22.04 or 24.04 under WSL. It can also configure Shift+Enter to insert line breaks in Windows Terminal and VS Code terminals. Uses `sudo` for system dependencies, backs up managed configuration when possible, and continues past optional feature failures.
  Requires: Bash; sudo; WSL Ubuntu 22.04 or 24.04; apt-get; `cut`; `dirname`; `env`; `getent`; `grep`; `sort`.
- `set-vscode-wsl-cwd` (Windows): Open a chosen WSL directory in VS Code and use it as the working directory of a managed terminal profile. Preserves JSONC comments, backs up changed settings, and supports `-Undo`.
  Requires: Windows PowerShell 5.1 or PowerShell 7; WSL; VS Code with WSL support.
- `set-default-cwd` (WSL): Make Bash and Zsh start in a chosen WSL directory when opened from home. Preserves unrelated shell configuration and backs up changed files.
  Requires: Bash; `awk`; `chmod`; `cmp`; `cp`; `date`; `grep`; `mktemp`; `mv`; `od`; `rm`; `tail`; `tr`.

### System Utilities

- `install-monitor` (Linux or WSL): Install or repair Monitor for the current Linux or WSL user with an isolated supervisor runtime.
  Requires: Python 3.9+.

  Run `monitor <script.py> [more.py ...]` after installation. Monitor keeps private state in `~/.monitor`, executes targets with the selected Python 3 interpreter, and writes run artifacts below each script's `runs/monitor_logs/` directory. Use `monitor config`, `monitor --help`, `monitor --version`, and `monitor --uninstall` for configuration and command details.

- `install-stress-gpu` (Linux, WSL, or Windows): Install or repair the standalone NVIDIA GPU stress application in its own virtual environment.
  Requires: Python 3.10-3.14.

  Run `stress-gpu` after installation. Select one or several visible NVIDIA GPUs, choose relative compute and available VRAM usage from 1% to 100% (default 100%), then enter a duration in seconds or `loop` to run until Ctrl+C. Selected boards run concurrently, and the timer starts after all workers have initialized.

  Installation uses pinned CUDA-enabled PyTorch 2.10.0 from the official CUDA 12.8 wheel index and NVIDIA telemetry bindings. Compatible NVIDIA drivers, hardware, and platform wheels are required. It supports Linux x64, compatible Linux ARM64 installations, WSL, and Windows x64. It does not install drivers or a system CUDA toolkit. The CUDA wheels are large and require network access and sufficient disk space. A CPU-only PyTorch installation is rejected.

  The terminal dashboard refreshes in place with utilization, VRAM, temperature, power, clocks, and available throttling indicators for each board. Unsupported metrics show N/A. Relative load sets a synchronized compute duty cycle and a fraction of initially free VRAM. Full load runs continuously and fills available VRAM with minimal runtime/workspace headroom, with allocation backoff when necessary. The achieved utilization and allocation are reported separately because exact 100% usage cannot be guaranteed. Measurements are board-wide, including other GPU processes. Visibility restrictions are respected and telemetry uses UUID identity.

  The final report includes averages, peaks, temperature trend, thermal observations, allocated memory, stop reason, and errors. It is an observation report, not a hardware-health certification. After the report, choose whether to save `report.txt` and `samples.jsonl`, then supply a directory. Existing output replacement requires confirmation. Raw samples are temporarily spooled to disk so continuous runs do not grow process RAM indefinitely.

  The private runtime lives in `~/.stress-gpu`, with a launcher at `~/.local/bin/stress-gpu` on Linux/WSL or `%LOCALAPPDATA%\my-toolbox\bin\stress-gpu.cmd` on Windows. Add that launcher directory to PATH if necessary. Rerun `tb install-stress-gpu` to update or repair the application. Failed installations retain the active generation. Previous generations remain available under the runtime directory. Run `stress-gpu --uninstall` to remove it.

- `isolate-gpu` (native Ubuntu 24.04 or 26.04): Reserve non-desktop NVIDIA GPUs from GDM and Xorg by anchoring the desktop to the NVIDIA GPU currently used by Xorg. Supports status, dry-run, apply, and checksum-verified undo.
  Requires: Bash; sudo; Ubuntu 24.04 or 26.04; nvidia-smi; awk; cat; chmod; grep; install; mkdir; mktemp; pgrep; rm; sha256sum; systemctl; tr.

  This tool requires GDM, an active Xorg session, and at least two NVIDIA GPUs. It writes only `/etc/X11/xorg.conf.d/90-tb-isolate-gpu.conf` and its checksum state under `/var/lib/my-toolbox/`. Run `tb isolate-gpu` and choose status, preview, apply, or undo. Apply and undo ask for confirmation. After applying or undoing, restart GDM or reboot. Undo removes an unchanged managed configuration. Wayland and non-Ubuntu systems are intentionally unsupported.

- `change-grub-order` (native Linux): Choose the default GRUB boot entry from an interactive list. Backs up the current GRUB settings before applying the change.
  Requires: Bash; sudo; Python 3; GRUB configuration files; GRUB utilities; `awk`; `cat`; `cp`; `date`; `grep`.
- `setup-venv` (Linux or WSL): Add or remove a `venv` shell command that activates the nearest `.venv`. Keeps unrelated Bash and Zsh configuration but does not create backups.
  Requires: Bash; `awk`; `cat`; `dirname`; `grep`; `mktemp`; `rm`.
- `set-english-us-locale` (native Ubuntu): Inspect persistent system and user locale, English language packs, generated `en_US.UTF-8`, and GNOME region. Confirm setup or reinstall; conflicting user overrides are backed up. Log out and back in afterward.
  Requires: Bash; sudo; Ubuntu; apt-get; cp; dpkg-query; grep; locale; mkdir; sed.
- `toggle-polkit-prompts` (native Linux): Inspect and toggle the managed Polkit bypass for the active local user with confirmation. This covers Polkit-mediated settings and package actions, but not sudo, login or lock-screen prompts, app-specific passwords, other users, or remote or inactive sessions. Unexpected rules are left untouched.
  Requires: Bash; sudo; cat; chmod; id; mktemp; mv; rm; sh; tee.
- `mount-drive` (native Linux): Inspect physical disks, then choose a non-system ext4 or FAT32 filesystem to label and mount. Optionally save a UUID-based `/etc/fstab` entry or recursively grant all users access. Review the planned changes before confirming. Use `tb mount-drive --list` to inspect without changing anything.
  Requires: Python 3.9+; sudo.
- `ssh-tools` (Linux or WSL): Open a full-screen task menu for dedicated passwordless SSH profiles. Native Linux also offers direct Ethernet setup, rollback, and desktop-login status-monitor management. Updating or removing a local profile does not revoke keys copied to remote hosts.
  Requires: OpenSSH client; ssh-keygen; ssh-copy-id.
- `toggle-nopasswd-sudo` (Linux or WSL): Enable or disable passwordless `sudo` for one Linux or WSL user. Validates changes and manages a toolbox sudoers rule and, when needed, its final include in `/etc/sudoers`.
  Requires: Bash; sudo; visudo; `cat`; `chmod`; `cp`; `grep`; `id`; `install`; `mktemp`; `mv`; `rm`; `sed`.

### Project Utilities

- `reset-git-history` (Linux or WSL): Replace the current branch history with one commit and force-push it to origin after explicit confirmation. Deletes other local refs and reflogs.
  Requires: Bash; Git; grep.

- `git-sync`: Open a local browser page to sync a repository with Overleaf or between any two remote branches. Preserves destination history and never force-pushes.
  Requires: Git.

  Run `tb git-sync` from a Git repository or any subdirectory. The tool opens a dark-mode page in your default browser, served only on `127.0.0.1` behind a random address key, and reads the repository and its remotes as soon as the page loads. The page shows the repository remote beside the Overleaf remote, counts the files that differ, and suggests the direction that brings the older side up to date. Choose **Send to Overleaf** or **Bring from Overleaf**, review the changed files, and click **Sync**. Click **Done** or press Ctrl+C to stop the server.

  If the repository has no Overleaf remote, the page shows how to find the link: open the project on Overleaf, open **Menu** (top left), choose **Git**, and copy the `https://git.overleaf.com/<project-id>` link. Paste it into the page and click **Connect**. A project page address (`https://www.overleaf.com/project/<id>`) is converted to the Git link. Overleaf asks for a Git authentication token, which you create under **Account Settings**. The page offers three ways to keep it: the secure Git credential manager, Git's unencrypted `store` helper after an explicit choice, or this session only. Git access to Overleaf may require a paid Overleaf plan.

  The sync creates a normal commit on top of the fetched destination branch and pushes it as a fast-forward update. It requires a clean working tree, refuses to push if either branch changed after the preview, and never rewrites destination history, stashes local work, or uses `--force` or `--force-with-lease`. Tokens are passed to Git through the process environment. They are never shown, logged, stored in the browser, or placed in command arguments. The **Advanced** section accepts any source and destination remote and branch.

  When no graphical session exists, such as native Linux without `DISPLAY` or `WAYLAND_DISPLAY`, `tb git-sync` runs the previous terminal workflow instead.

- `create-env-alias` (Linux or WSL): Create a Bash or Zsh alias that activates a chosen `.venv`. Previews changes, confirms replacements separately, and can back up conflicts.
  Requires: Python 3.9+.
- `add-alias` (Linux or WSL): Create a Bash and/or Zsh alias in a managed `TB ALIASES` section.
  Requires: Python 3.9+.
- `bootstrap-python-from-venv` (Linux or WSL): Generate requirements, `pyproject.toml`, and `.python-version` from imports found in Python files and optional notebooks. Preserves unrelated TOML, stops on ambiguous input, and can run `uv lock`.
  Requires: Python 3.9+.
- `create-project-template`: Merge the packaged project template into an existing directory without deleting destination-only files. Checks every conflict before asking to overwrite and does not create backups.
  Requires: Python 3.9+.

On Python 3.9 and 3.10, project TOML parsing uses bundled Tomli 2.2.1 and requires no package installation.

### Uninstall

- `uninstall-monitor` (Linux or WSL): Remove the toolbox-owned Monitor runtime and launcher while preserving configuration.

- `uninstall-stress-gpu` (Linux, WSL, or Windows): Remove the toolbox-owned stress-gpu runtime and launcher.

Copied Bash and PowerShell tools receive direct arguments unchanged. Project Utilities are interactive and reject command-line arguments. Vendored Alacritty, Kitty, and WSL setup scripts target their documented Debian or Ubuntu environments. Alacritty and Kitty setup skip their optional file-manager integration when Nautilus is unavailable, and optional-step failures do not stop the remaining setup.

## Monitor

<p align="center">
  <img src="assets/readme/monitor.svg" alt="Install Monitor, set up email and defaults, supervise your scripts" width="100%">
</p>

Install Monitor from `tb list` or directly:

```sh
tb install-monitor
```

Monitor supervises one or more non-interactive Python scripts on Linux or WSL. It validates the targets, lets you review the queue and Python 3 interpreter, assigns a shared or per-script run title, and then executes the scripts sequentially:

```sh
monitor script.py
monitor first.py second.py
```

When a script takes arguments, quote its path and arguments together as one command group:

```sh
monitor "first.py --firstarg 10 --otherarg 2" "second.py"
monitor "'my script.py' --name 'first run'" "second.py"
```

Inner quotes keep paths or argument values containing spaces together. Monitor parses these groups without running a shell. Ungrouped script arguments stop the launch and display the correct syntax.

During a run, the terminal dashboard shows queue progress, elapsed time, recent output, resource usage, restart activity, and email-delivery results. Monitor samples CPU and process-tree memory, detects NVIDIA GPU usage when available, writes logs and optional charts below each script's `runs/monitor_logs/` directory, and stops the active target and remaining queue when you press Ctrl+C.

Press Tab or Shift+Tab to select the dashboard, Monitor Log, or Latest Output. Arrow keys, Page Up/Down, and Home/End scroll the selected area. In a log or output panel, `+` and `-` change its height, and End resumes following new entries. Each panel retains the latest 1,000 lines for scrolling. Full target output remains in the run's log files.

Runtime safeguards include configurable crash retries with backoff, rapid-crash detection for possible code errors, memory-leak detection, and either memory-aware or time-scheduled restarts. Email notifications can report heartbeats, recovery, scheduled restarts, final failures, completion, possible leaks, and possible code errors. SMTP credentials and defaults are configured interactively and stored with current-user-only permissions under `~/.monitor`:

```sh
monitor config
```

Before launch, choose **Edit this run** to override the interpreter, sampling, restart, notification, report, and viewer settings without changing the saved defaults. Run `monitor --help` for the command summary and `monitor --version` for the installed version.

## Uninstallation

Run `tb uninstall` and confirm removal. The command removes the toolbox wrapper and all installed toolbox versions. On Windows, it also removes each exact managed wrapper-directory entry from the user `PATH` while preserving unrelated entries.

Uninstallation does not remove tools, plugins, agent configurations, or generated workspaces.

## Development

Development and release builds require Go 1.25.8, as declared in `go.mod`, and Python 3.9 or newer. Building or testing the bundled reader also requires Rust and Cargo; its build workflow uses the stable Rust toolchain. These build dependencies are not required for bootstrap installation. Run the core test suites and installer tests with:

```sh
go test ./...
cargo test --locked --manifest-path assets/reader/fork-markdown-reader/Cargo.toml
python3 -m pip install -r assets/payload/packages/monitor_runtime/requirements.txt
PYTHONPATH=assets/payload/packages/monitor_runtime python3 -m unittest discover -s assets/payload/packages/monitor_runtime/tests -v
python3 -m unittest discover -s assets/payload/packages/agent-workspace-template/tests -v
PYTHONPATH=assets/payload python3 -m unittest discover -s assets/payload/packages/others/tests -v
PYTHONPATH=assets/payload/packages/stress_gpu_runtime python3 -m unittest discover -s assets/payload/packages/stress_gpu_runtime/tests -v
sh tooling/local-install/install_test.sh
bash tooling/local-install/install_local_test.sh
sh tooling/release/build-release_test.sh
sh tooling/release/release_test.sh
sh tooling/reader/build-markdown-reader_test.sh
bash tooling/checks/terminal-setup_test.sh
bash tooling/checks/gpu-isolation_test.sh
```

### Install this checkout locally

From the repository root, build and activate the current source with the platform-specific local installer:

```sh
./install-local.sh
```

On native Windows x64, run in PowerShell:

```powershell
./install-local.ps1
```

The shell script supports Linux x64, Linux ARM64, and WSL. Both scripts require Go 1.25.8. They reuse the active installation's bundled Markdown reader when available. On a fresh installation, they build it from this checkout using the repository's reader build script, which requires Rust and the platform's native build and inspection tools. `TOOLBOX_READER` can select an existing reader for either script. The scripts stage a new timestamped local version, check the reader and `tb`, then activate it through the normal `tb` wrapper. Previous versions remain available. The published-release `install.sh` and `install.ps1` continue to install published releases.

CI additionally validates release/version scripts, shell completion, PowerShell 5.1 and 7 installers and reader-build checks, the Windows terminal hotkey, WSL Shift+Enter bindings, shell syntax, ShellCheck, race detection, and cross-platform builds. The [reader build workflow](.github/workflows/markdown-reader.yml) builds and self-checks each reader on its native platform: Linux MUSL binaries must have no ELF interpreter or dynamic dependencies, and Windows MSVC binaries must have no dynamic VC/UCRT imports.

Create release archives by passing a canonical three-part version, an output directory, and a directory containing all three verified native readers:

```sh
tooling/release/build-release.sh 0.1.123 dist readers
```

The reader directory must contain these files, with executable permissions on Linux readers:

```text
readers/
  linux-amd64/libexec/tb-markdown-reader
  linux-arm64/libexec/tb-markdown-reader
  windows-amd64/libexec/tb-markdown-reader.exe
```

The release workflow assembles that directory from the native build artifacts. For local native builds, use [build-markdown-reader.sh](tooling/reader/build-markdown-reader.sh) with the matching MUSL target and an output directory, or [build-markdown-reader.ps1](tooling/reader/build-markdown-reader.ps1) with an output directory on Windows x64; the workflow records the required compiler and binary-inspection setup.

To commit prepared tracked changes and wait for the CI-gated automatic release, run:

```sh
tooling/release/release.sh --message 'chore: describe the release'
```

The controller requires authenticated GitHub CLI access, local `main` exactly matching `origin/main`, and explicit staging for any new files because it runs `git add -u`. Use `--watch <sha>` to observe a parent update made by automation without committing, and `--json` when a caller needs a final machine-readable report.

The build produces Linux x64, Linux ARM64, and Windows x64 archives, corresponding SHA-256 files, and `version.txt`. Each archive includes its compiled reader under `libexec`; the reader's Rust sources and Cargo build artifacts are excluded. Release and Pages automation is defined under `.github/workflows`; repository secrets and settings are configured separately.

## Contributing

<p align="center">
  <img src="assets/readme/contributing.svg" alt="Fork, branch, commit, push, open a pull request, merged" width="100%">
</p>

> [!IMPORTANT]
> Read and follow the [Code of Conduct](CODE_OF_CONDUCT.md), then run the development checks relevant to your platform before opening a pull request. CI validates Go tests and builds, Python tests and syntax, installer behavior, shell syntax, and ShellCheck where applicable.

Contributions are welcome:

1. Fork the repository.
2. Create a focused branch from `main`.
3. Commit a scoped change that preserves the existing architecture and naming.
4. Push the branch to your fork.
5. Open a pull request describing the change and its verification.

## License

<p align="center">
  <img src="assets/readme/license.svg" alt="Apache License 2.0: use, modify, distribute, and patent use. Keep the copyright notice and state your changes." width="100%">
</p>

This project is licensed under the [Apache License 2.0](LICENSE).

## Collaborators

Thanks to the people who have contributed to my-toolbox:

<p align="center">
  <a href="https://github.com/MatheusFS-dev" title="Matheus Ferreira Silva"><img src="assets/readme/people/MatheusFS-dev.svg" alt="Matheus Ferreira Silva on GitHub" width="32%"></a>
</p>

## References

- NVIDIA stress runtime installation follows [official PyTorch CUDA wheel instructions](https://pytorch.org/get-started/previous-versions/).
- NVIDIA stress telemetry uses the [NVIDIA Management Library](https://docs.nvidia.com/deploy/nvml-api/latest/).

- The bundled reader is derived from [leboiko/markdown-reader](https://github.com/leboiko/markdown-reader) 1.35.1 at [commit `186698c`](https://github.com/leboiko/markdown-reader/tree/186698caba1f6c4f9932296da03c5599b35408d0). Credit goes to its original author and contributors. The local fork remains available under its [MIT License](assets/reader/fork-markdown-reader/LICENSE).
