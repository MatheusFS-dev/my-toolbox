# setup-agents

Sets up the global instructions, settings, and packaged skills of Claude Code, Codex, and Antigravity for the current user.

Requires: Python 3.9+.

## Behavior

- `tb` asks which agents to set up, with all three checked. Tab toggles one and Enter confirms. Only the checked agents are touched.
- A checked agent that is not on `PATH` or in its vendor install folder is offered first (default yes). A failed install stops before any file is written. Declining still writes the configuration.
- Every source, and every existing file whose content is kept (`settings.json` of Claude Code, `config.toml`, `hooks.json`), is read and checked before the first write. One invalid file stops all chosen agents and names the file to fix or delete. An empty `settings.json` is replaced.
- One warning then lists the files and folders that will be replaced or removed, grouped by agent and folder, followed by one question (default yes). Answering no changes nothing. On a clean home there is no warning and no question.
- No backups. Removes only the packaged skill copies of Claude Code, and leaves unrelated skills in place.
- Superpowers is a separate command: `install-superpowers`.
- Run directly, `python3 install_agents.py` sets up all three, or only the agents named as arguments.

## Claude Code

- Install command: `curl -fsSL https://claude.ai/install.sh | bash` on Linux, `irm https://claude.ai/install.ps1 | iex` on Windows.
- Changes `~/.claude/CLAUDE.md`, `~/.claude/settings.json`, and `~/.claude/statusline.py`.
- Skills and hooks come from the plugin `toolbox`. An enabled `toolbox@synced` from claude.ai is left alone. The `my-toolbox` copy is updated, after enabling it when it is disabled, and without a copy it is installed from GitHub. Other sources and project or local scope copies do not count.
- When the enabled copy declares no hooks, such as an older claude.ai snapshot, or without Claude Code, the hooks of `configs/hooks.json` are written into `settings.json`. A later run removes them once the plugin has them.
- After the plugin step, removes the packaged skill folders from `~/.claude/skills/`.
- A failed refresh or update only warns. A failed list, add, enable, or install leaves every Claude file unchanged, still sets up the other chosen agents, and ends with an error that has the commands to retry.
- A linked or junctioned `~/.claude/skills/` keeps its content, and a linked skill folder in it loses only the link.
- A `CLAUDE_CONFIG_DIR` that names another folder is not passed to `claude`, so the plugin lands in `~/.claude` with the other files.
- Without Claude Code, the files are written, the old skill copies stay, and the two plugin commands are printed.
- Keeps `enabledPlugins` and `extraKnownMarketplaces` from an existing `settings.json` (`claude/keep_claude_plugins.py`). Everything else in that file is replaced.

## Codex

- Install command: `curl -fsSL https://chatgpt.com/codex/install.sh | sh` on Linux, `irm https://chatgpt.com/codex/install.ps1 | iex` on Windows. It runs with `CODEX_NON_INTERACTIVE=1`, because the vendor script otherwise ends by asking to start Codex and holds the setup.
- Changes `~/.codex/config.toml` (rendered from `configs/config.toml.template` plus `instructions/global.md`) and `~/.codex/skills/<skill>/`.
- Keeps the `[plugins.*]` and `[marketplaces.*]` tables of an existing `config.toml` (`codex/keep_codex_plugins.py`). Everything else in that file is replaced.

## Antigravity

- Install command: `curl -fsSL https://antigravity.google/cli/install.sh | bash` on Linux, `irm https://antigravity.google/cli/install.ps1 | iex` on Windows.
- Changes `~/.gemini/GEMINI.md`, `settings.json`, `statusline.py`, `prompt_reminder.py`, and `skills/<skill>/` under `~/.gemini/antigravity-cli/`.
- Merges one entry into `~/.gemini/config/hooks.json` and keeps the other entries, so that file is reported by an INFO line and not listed in the warning.

On Windows `~` is `%USERPROFILE%`.

## Source and tests

Paths are relative to `src/tb/setup-agents/`.

- `install_agents.py` asks, warns, and runs the setups. `src/shared/python/installer_output.py` prints the messages.
- `<agent>/` holds `instructions/`, `configs/`, `agent_cli.py` (finds or installs the agent), and `install_linux.py` and `install_windows.py`, whose `prepare` returns the destinations and the function that writes them.
- `skills/` is shared and read from beside the setup folders.
- `claude/claude_skills_plugin.py` runs the plugin step.
- `.claude-plugin/plugin.json` makes this folder the Claude plugin `toolbox`. See [agents-web.md](agents-web.md).
- The agent picker is in `src/cli/execution/agents.go`.
- Tests: `python -m unittest discover -s tests/tb/setup-agents`

## Constraints

- The instructions, configs, and scripts of the three setups are separate copies, and no file in one may name another. Apply a shared rule change to all three. The allowed differences are listed under "Agent setups sync" in `AGENTS.md`. Skills exist once. `tests/tb/setup-agents/test_setup_isolation.py` checks both, and the two extra rules (Claude Reviewer gate, Antigravity Subagents gate).
- Subagent values: see [subagents.md](subagents.md).
