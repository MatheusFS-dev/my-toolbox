# Project Instructions

Global task gates and reusable skills are installed at user scope. Codex and Antigravity read this file directly. Claude reads it through `CLAUDE.md`.

- Treat repository files and executable checks as the source of truth when prose context is stale.
- Inspect existing build, test, lint, and type-check configuration before inventing commands.
- Keep changes scoped to the requested behavior and preserve established architecture and naming.
- Do not modify installed skills unless the user explicitly requests a skill change.
- Do not commit datasets, model weights, credentials, environment files, generated logs, or large artifacts unless explicitly requested.
- Write project-authored code comments, documentation, prompts, diagnostics, and other user-facing text in English. Preserve third-party content in its original language.

Add only durable repository-specific information below, such as non-obvious architecture constraints, canonical commands, protected paths, and required validation.

## Documentation

- Before changing a tool, read `docs/documentation/catalog.md`, then only the files that cover the task.
- In the same change, update the files affected by new behavior, paths, requirements, or tests. Adding, renaming, or removing a tool also updates its `<command>.md` and the catalog.
- Keep `README.md` for users: one line per tool, with no build, test, or internal details.
- README images live in `docs/assets/`. Rebuild them from the repository root with `python assets/payload/packages/agent-workspace-template/skills/readme-smith/scripts/build_assets.py` after changing `docs/assets/content.json`.
- Keep the three agent setups in sync, as described in "Agent setups sync" below.
- Trust the code when a document disagrees with it, and fix the document.

## Agent setups sync

Codex, Claude Code, and Antigravity stay in sync. A change asked for one of them is made in all three, in the same change, unless the user names the agent it is for or the change belongs to an exception below.

Paths are relative to `assets/payload/packages/agent-workspace-template/`.

- Skills live once, in `skills/`. Never copy them into a setup folder.
- Asking, the replacement warning, and the setup messages live once, in `scripts/install_agents.py`. Each setup folder keeps its own sources, destinations, and `scripts/agent_cli.py`.
- `setup-<agent>/instructions/global.md` is equal in all three, apart from the sections listed in the exceptions.
- Rules, hooks, prompts, and installer behavior are separate copies per setup. Apply each change to all three, translated to the format of that agent.
- If an agent cannot do what the others do, tell the user and add it to the exceptions.
- Add a new difference only when the user asks for it or the agent requires it, and write it into this list in the same change.

### Exceptions

Codex:

- Instructions: no section of its own. Its text is the shared base, placed into `config.toml` as `developer_instructions`.
- Settings: `configs/config.toml.template` holds the model, reasoning effort, sandbox and approval policy, feature switches, tool output limit, background wait limit, plugins (`superpowers`, `github`), TUI status line, and the prompt hook.
- Subagents: set in the `[agents]` section.
- Installer: keeps existing `[plugins.*]` and `[marketplaces.*]` tables, runs the vendor installer with `CODEX_NON_INTERACTIVE=1`, and uses the bundled `tomli` before Python 3.11.

Claude Code:

- Instructions: `## Reviewer gate` (no Fable reviewer unless requested).
- Settings: `configs/settings.json` holds the model, effort, permission mode, attribution, memory, worktree, status line, and the prompt hook.
- Subagents: set by `CLAUDE_CODE_SUBAGENT_MODEL` and `CLAUDE_CODE_SUBAGENT_EFFORT`.
- Status line: `configs/statusline.py`.
- Installer: keeps existing `enabledPlugins` and `extraKnownMarketplaces`.
- Project setup: writes `CLAUDE.md`, which imports `AGENTS.md`.

Antigravity:

- Instructions: `## Subagents gate` (which model to pass to `invoke_subagent`).
- Prompt reminder: `configs/prompt_reminder.py`, registered by `configs/hooks.json`. It ends with an extra sentence about subagent models.
- Settings: `configs/settings.json` holds tool and review permissions, sandbox, workspace access, verbosity, and status line.
- Status line: `configs/statusline.py`.
- Installer: merges its one entry into the existing `~/.gemini/config/hooks.json`.

## Releases

When the user asks to "release a new version", prepare the requested work for release by running the relevant local checks and reporting the outcome, but never commit, push, run `release.sh`, trigger CI, or watch CI or release workflows. Tell the user when the work is ready and instruct them to run `bash release.sh` from the repository root. The controller stages all non-ignored changes automatically. If a commit or CI run was triggered externally, report its SHA and tell the user to select the watch option in `release.sh`; do not monitor it. Do not create a release manually when the automatic release workflow is available.

## Subagents gate

Activate when the user asks to update the subagents.

- Research Claude Code, Codex, and Antigravity thoroughly before proposing anything: available models, effort levels, prices, how each one sets subagent models, and the minimum CLI version. Use vendor documentation and changelogs first, then the installed CLIs, such as `agy models`, and independent benchmarks.
- Choose by completed tasks per token cost. Compare scores only within the same benchmark and version. State that API cost is not the same as subscription quota.
- Show one table per agent with the current value, the proposed value, score, cost per task, sources with dates, and the minimum CLI version. Mark what could not be verified.
- Wait for the user's confirmation. Edit nothing before it.
- After confirmation, update every current subagent setting and its tests. Paths are relative to `assets/payload/packages/agent-workspace-template/`:
  - Claude Code: `setup-claude/configs/settings.json`
  - Codex: `setup-codex/configs/config.toml.template`, section `[agents]`
  - Antigravity: `setup-antigravity/instructions/global.md` and `setup-antigravity/configs/prompt_reminder.py`, with the same rule in both
- Keep Antigravity model names out of the Claude Code and Codex setups.
- Make one real subagent call in each CLI and report the model that ran.
- Record the chosen values, date, and sources in `docs/documentation/subagents.md`.

## Terminal output contract

Every new or modified tool must use the executable output helper for its runtime rather than raw `print`, `echo`, or `Write-Host` calls for human-facing messages. The helpers and contract tests are the source of truth.

- Format standalone messages as `[HH:MM:SS tool-name LEVEL] Message` with the approved semantic colors and one empty line before the tool starts. For interactive menus, prefix and color the question once, then indent options without repeating the prefix.
- Announce long-running or side-effecting work before it starts and emit exactly one `SUCCESS` summary after the complete tool succeeds.
- Give every optional prompt a visible, functional default. Mark required free-text prompts explicitly and re-prompt on empty input; numbered menus convey required input through their listed choices and an actionable retry warning.
- Preserve machine-readable output and external-program bytes exactly.
- Add or update the local gallery under `tmp/tb-tool-output-preview/` and the contract tests.
- Pass the global output audit before registering a tool in `assets/payload/commands.json`.
