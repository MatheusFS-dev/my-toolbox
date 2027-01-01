# Installation, updates, and removal

## Installers

```sh
curl -fsSL https://matheusfs-dev.github.io/my-toolbox/install.sh | sh
```

```powershell
irm https://matheusfs-dev.github.io/my-toolbox/install.ps1 | iex
```

- Linux x64, Linux ARM64, WSL, and Windows x64. Releases are static Go binaries, so Go is not needed.
- Bash, Zsh, and PowerShell completion assets are installed. Shell profiles are edited only for shells that exist (Windows edits both PowerShell `CurrentUserAllHosts` profiles).
- On Windows the installer adds `%LOCALAPPDATA%\my-toolbox\bin` to the user `PATH` and the current session. Running it again repairs that entry.
- An installer never replaces an existing installation. The payload must contain all three setup folders.
- Code: `src/install/install.sh`, `src/install/install.ps1`. Tests: `tests/install/install_test.sh` and `tests/install/install_test.ps1`.

## Versions 2.x

3.0.0 does not install over 2.x, by installer or by `tb update`. Run `tb uninstall`, install again, then rerun the agent setups.

## Updates

- `tb update` stages the new version beside the active one, verifies the archive, then switches `current.txt`. The previous version is kept. A failure leaves the active version untouched.
- It then updates an outdated Monitor runtime and offers (default no) to rerun the remembered agent setups in catalog order. The refresh stops at the first failure and lists what did not run.
- Only successful `setup-agents` runs are remembered, under `my-toolbox/used-tools`.
- Code: `src/cli/builtins/update.go`, `src/cli/app/refresh.go`.

## Uninstall

`tb uninstall` removes the wrapper, every installed version, completion blocks, and remembered setups, plus the managed `PATH` entry on Windows. It keeps tools, plugins, agent configuration, and generated projects.

## Commands

`tb list` opens the selector (type to filter by word prefix, Tab selects, Enter reviews, confirmation defaults to yes). Below the list, the selected count says how many tools are further down, and a line says how many tools do not run on this system (hidden in terminals under 14 rows). `tb help` also lists direct-only commands. `tb <tool> [arguments...]` runs one tool. Tab completion suggests command names only.

## Portable Agent Configuration Package

Each GitHub Release includes [agent-configs-portable.zip](https://github.com/MatheusFS-dev/my-toolbox/releases/latest/download/agent-configs-portable.zip). It contains ready-to-copy `.codex`, `.claude`, and `.gemini` user-configuration folders for Codex, Claude Code, and Antigravity CLI, including their shared instructions, settings, status lines, and skills. It does not install my-toolbox or any software, and it does not require administrator permissions or `sudo` on the receiving computer. Claude Code and Antigravity CLI use the included Python status-line scripts, so Python 3 must already be available for those status lines to run. The remaining instructions, settings, and skills can still be copied without Python.

Extract the ZIP and copy the contents of its `agent-configs-portable/home/` folder into your user home directory: `%USERPROFILE%` on Windows or `$HOME` on Linux. The commands below make a timestamped backup of any existing managed agent directories before copying the replacements. Close the agents first.

> [!WARNING]
> These commands replace your existing `.codex`, `.claude`, and `.gemini` directories as complete units. They preserve a backup in your home directory, but do not merge local changes.

#### Windows PowerShell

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

#### Linux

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
