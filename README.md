<p align="center">
  <img src="docs/assets/hero.svg" alt="my-toolbox: portable terminal tools for Linux and Windows" width="100%">
</p>

<p align="center">
  <a href="https://github.com/MatheusFS-dev/my-toolbox/blob/main/LICENSE"><img src="https://img.shields.io/github/license/MatheusFS-dev/my-toolbox?style=flat-square" alt="License" /></a>
  <a href="https://github.com/MatheusFS-dev/my-toolbox/stargazers"><img src="https://img.shields.io/github/stars/MatheusFS-dev/my-toolbox?style=flat-square" alt="Stars" /></a>
  <a href="https://github.com/MatheusFS-dev/my-toolbox/network/members"><img src="https://img.shields.io/github/forks/MatheusFS-dev/my-toolbox?style=flat-square" alt="Forks" /></a>
  <a href="https://visitor-badge.laobi.icu/badge?page_id=MatheusFS-dev.my-toolbox"><img src="https://visitor-badge.laobi.icu/badge?page_id=MatheusFS-dev.my-toolbox" alt="Visitors" /></a>
</p>

`tb` is a terminal toolbox for Linux x64, Linux ARM64, and Windows x64 that sets up coding agents, terminals, and everyday system tasks from one catalog. Installing it does not require `sudo`.

## Table of Contents

- [Installation](#installation)
- [Usage](#usage)
- [Tools](#tools)
- [Macros and Prompts](#macros-and-prompts)
- [Update and Uninstall](#update-and-uninstall)
- [Contributing](#contributing)
- [License](#license)
- [Collaborators](#collaborators)

## Installation

<p align="center">
  <img src="docs/assets/install.svg" alt="Install the toolbox, check the version, open the catalog" width="100%">
</p>

Linux and WSL:

```sh
curl -fsSL https://matheusfs-dev.github.io/my-toolbox/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://matheusfs-dev.github.io/my-toolbox/install.ps1 | iex
```

Open a new shell to get Tab completion, then check the version and open the catalog:

```sh
tb version
tb list
```

Each release also ships [agent-configs-portable.zip](https://github.com/MatheusFS-dev/my-toolbox/releases/latest/download/agent-configs-portable.zip), ready-made Codex, Claude Code, and Antigravity folders to copy by hand without installing `tb`. Copying replaces your existing ones, so back them up first.

## Usage

<p align="center">
  <img src="docs/assets/flow.svg" alt="How a run works: choose tools in one catalog, configure the execution, then the tools run in catalog order and stop at a failure" width="100%">
</p>

<p align="center">
  <img src="docs/assets/usage.svg" alt="Choose and run tools, browse the macros, copy a prompt, update the toolbox" width="100%">
</p>

```sh
tb list       # choose and run tools
tb <tool>     # run one tool
tb macros     # browse the macros
tb prompts    # copy or download a prompt
tb update     # update the toolbox
tb uninstall  # remove the toolbox
tb help       # every command
tb version
```

In `tb list`, type to filter, press Tab to select, and Enter to review before anything runs.

## Tools

Only tools that work on your system are shown. Details for each one are in the [documentation catalog](docs/documentation/catalog.md).

### Agents

- `setup-agents`: Set up Claude Code, Codex, and Antigravity, and install the missing ones.
- `copy-default-agents-files`: Copy the default `AGENTS.md` and `CLAUDE.md` into a project.
- `install-superpowers`: Add the Superpowers plugin to Claude Code, Codex, or Antigravity.

### Terminal

- `setup-alacritty` (Linux): Alacritty terminal setup, Debian or Ubuntu.
- `setup-kitty` (Linux): Kitty terminal setup, Debian or Ubuntu.
- `install-vscode-nautilus` (Linux): Add "Open in VS Code" to Nautilus.
- `setup-windows` (Windows): Windows Terminal, PowerShell 7, fonts, and terminal tools.
- `set-terminal-hotkey` (Windows): Make Ctrl+Alt+T open the terminal on Windows.
- `setup-wsl` (WSL): Shell and terminal tools for Ubuntu under WSL.
- `set-vscode-wsl-cwd` (Windows): Open a WSL folder in VS Code from Windows.
- `set-default-cwd` (WSL): Choose the folder WSL shells start in.

### Utils

- `install-monitor` (Linux, WSL): Supervise Python scripts with a dashboard, restarts, and email alerts.
- `install-stress-gpu`: Stress-test NVIDIA GPUs.
- `isolate-gpu` (Linux): Keep NVIDIA GPUs free of the desktop session.
- `change-grub-order` (Linux): Choose the default boot entry.
- `setup-venv` (Linux, WSL): Add a `venv` command that activates the nearest `.venv`.
- `toggle-nopasswd-sudo` (Linux, WSL): Turn passwordless sudo on or off.
- `set-english-us-locale` (Linux): Switch Ubuntu to the English (US) locale.
- `toggle-polkit-prompts` (Linux): Turn desktop authorization prompts on or off.
- `mount-drive` (Linux): Label and mount a data drive.
- `ssh-tools` (Linux, WSL): Passwordless SSH profiles and direct Ethernet links.
- `create-env-alias` (Linux, WSL): Create an alias that activates a `.venv`.
- `add-alias` (Linux, WSL): Create a shell alias.
- `bootstrap-python-from-venv` (Linux, WSL): Generate Python project files from your imports.
- `reset-git-history` (Linux, WSL): Replace a branch history with one commit. This cannot be undone.
- `overleaf-sync`: Import and sync Overleaf projects.
- `create-project-template`: Copy the project template into a folder.

### Uninstall

- `uninstall-monitor` (Linux, WSL): Remove Monitor and keep its configuration.
- `uninstall-stress-gpu`: Remove `stress-gpu`.

## Macros and Prompts

`tb macros` runs or downloads scripts such as Paste Screenshot Path (Windows, AutoHotkey) and a VS Code split terminal shortcut.

`tb prompts` copies a ready-made agent prompt to the clipboard or downloads its files.

## Update and Uninstall

```sh
tb update
tb uninstall
```

`tb update` keeps your current version if anything fails. Moving from 2.x to 3.0.0 needs `tb uninstall`, a fresh install, and a new run of your agent setups. Uninstalling keeps the tools, plugins, and agent configuration you installed.

## Contributing

<p align="center">
  <img src="docs/assets/contributing.svg" alt="Fork, branch, commit, push, open a pull request, merged" width="100%">
</p>

> [!IMPORTANT]
> Read and follow the [Code of Conduct](.github/CODE_OF_CONDUCT.md), and run the checks in [testing](docs/documentation/testing.md) before opening a pull request. Build steps are in [building](docs/documentation/build.md).

Contributions are welcome:

1. Fork the repository.
2. Create a focused branch from `main`.
3. Commit a scoped change that preserves the existing architecture and naming.
4. Push the branch to your fork.
5. Open a pull request describing the change and its verification.

## License

<p align="center">
  <img src="docs/assets/license.svg" alt="Apache License 2.0: use, modify, distribute, and patent use. Keep the copyright notice and state your changes." width="100%">
</p>

This project is licensed under the [Apache License 2.0](LICENSE).

## Collaborators

Thanks to the people who have contributed to my-toolbox:

<p align="center">
  <a href="https://github.com/MatheusFS-dev" title="Matheus Ferreira Silva"><img src="docs/assets/people/MatheusFS-dev.svg" alt="Matheus Ferreira Silva on GitHub" width="32%"></a>
</p>
