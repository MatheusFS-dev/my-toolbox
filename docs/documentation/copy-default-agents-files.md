# copy-default-agents-files

Copies the default `AGENTS.md` and `CLAUDE.md` into an existing project.

Requires: Python 3.9+.

## Behavior

- Asks for an existing project folder and at least one of `codex`, `claude`, `antigravity`.
- Codex and Antigravity get `AGENTS.md`. Claude gets `CLAUDE.md`, which imports `AGENTS.md`.
- Offers to add the installed file names and `docs/superpowers/specs/` and `docs/superpowers/plans/` to `.gitignore`, in two questions (instruction files default no, Superpowers folders default yes).
- After those questions, when a chosen file already exists, one warning names it and one question follows (default yes). Answering no changes nothing, `.gitignore` included. No backups.

## Files it changes

The chosen instruction files and optionally `.gitignore` in the project. Never skills or user settings.

## Source and tests

- Entry points: `assets/payload/packages/agent-workspace-template/scripts/{windows,linux/python3}/install_project.py`.
- Templates: `assets/payload/packages/agent-workspace-template/project/`.
- Tests: `python -m unittest discover -s assets/payload/packages/agent-workspace-template/tests`
