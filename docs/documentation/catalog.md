# Documentation catalog

Read this file first, then only the files the task needs.

## Agents

- [setup-agents](setup-agents.md): Set up global instructions, settings, and packaged skills for Claude, Codex, and Antigravity.
- [copy-default-agents-files](copy-default-agents-files.md): Copy the default AGENTS.md and CLAUDE.md into an existing project.
- [install-superpowers](install-superpowers.md): Add the Superpowers plugin to Claude, Codex, or Antigravity.

## Terminal

- [setup-alacritty](setup-alacritty.md): Build an Alacritty-based terminal setup on Debian or Ubuntu.
- [setup-kitty](setup-kitty.md): Build a Kitty-based terminal setup on Debian or Ubuntu.
- [install-vscode-nautilus](install-vscode-nautilus.md): Add an Open in VS Code action to the Nautilus context menu for local folders.
- [setup-windows](setup-windows.md): Set up Windows Terminal, PowerShell 7, selected fonts, and terminal tools with WinGet.
- [set-terminal-hotkey](set-terminal-hotkey.md): Make Ctrl+Alt+T open the Windows default terminal application for the current user.
- [setup-wsl](setup-wsl.md): Set up selected shell and terminal tools on Ubuntu 22.04 or 24.04 under WSL.
- [set-vscode-wsl-cwd](set-vscode-wsl-cwd.md): Open a chosen WSL directory in VS Code and use it as the working directory of a managed terminal profile.
- [set-default-cwd](set-default-cwd.md): Make Bash and Zsh start in a chosen WSL directory when opened from home.

## Utils

- [install-monitor](install-monitor.md): Install or repair Monitor for the current Linux or WSL user with an isolated supervisor runtime.
- [install-stress-gpu](install-stress-gpu.md): Install or repair the NVIDIA stress-gpu application with an isolated virtual environment.
- [isolate-gpu](isolate-gpu.md): Reserve non-desktop NVIDIA GPUs from GDM and Xorg by anchoring the desktop to its active GPU.
- [change-grub-order](change-grub-order.md): Choose the default GRUB boot entry from an interactive list.
- [setup-venv](setup-venv.md): Add or remove a `venv` shell command that activates the nearest `.venv`.
- [toggle-nopasswd-sudo](toggle-nopasswd-sudo.md): Enable or disable passwordless sudo for one Linux or WSL user.
- [set-english-us-locale](set-english-us-locale.md): Set persistent Ubuntu system and user locale to en_US.UTF-8, install English packs, and set GNOME region after showing differences and confirming.
- [toggle-polkit-prompts](toggle-polkit-prompts.md): Toggle the managed Polkit authorization bypass for the active local user after showing status and confirming.
- [mount-drive](mount-drive.md): Interactively label and mount a non-system ext4 or FAT32 filesystem.
- [ssh-tools](ssh-tools.md): Open a task menu for passwordless SSH profiles and direct Ethernet setup, rollback, and status-monitor management.
- [create-env-alias](create-env-alias.md): Create a Bash or Zsh alias that activates a chosen `.venv`.
- [add-alias](add-alias.md): Create a Bash and/or Zsh alias in a managed TB ALIASES section.
- [bootstrap-python-from-venv](bootstrap-python-from-venv.md): Generate requirements, `pyproject.toml`, and `.python-version` from imports found in Python files and optional notebooks.
- [reset-git-history](reset-git-history.md): Replace the current branch history with one commit and force-push it to origin after explicit confirmation.
- [overleaf-sync](overleaf-sync.md): Import an Overleaf project into a local folder and sync it, or sync any two remote branches, from a local browser page.
- [create-project-template](create-project-template.md): Merge the packaged project template into an existing directory without deleting destination-only files.

## Uninstall

- [uninstall-monitor](uninstall-monitor.md): Remove the toolbox-owned Monitor runtime and launcher while preserving configuration.
- [uninstall-stress-gpu](uninstall-stress-gpu.md): Remove the toolbox-owned stress-gpu runtime and launcher.

## Shared

- [installation.md](installation.md): installers, updates, uninstall, the 2.x break, and the portable ZIP.
- [build.md](build.md): local builds, release archives, and the release flow.
- [testing.md](testing.md): every test command and the known failures.
- [macros.md](macros.md): the macro browser, drivers, and Terminal Beside.
- [prompts.md](prompts.md): the `tb prompts` library and how to add one.
- [long-running-commands.md](long-running-commands.md): the long-running commands gate and how to remove it.
- [subagents.md](subagents.md): the subagent models each setup installs, with sources.
- [agents-web.md](agents-web.md): the web instructions and the Claude plugin.
