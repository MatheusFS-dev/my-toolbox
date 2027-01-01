# install-superpowers

Adds the Superpowers plugin to Claude Code, Codex, or Antigravity for the current user.

## Behavior

- `tb` asks which agents should get it, with all three checked. Tab toggles one and Enter confirms.
- For each checked agent, in the order Claude, Codex, Antigravity: finds the agent on `PATH`, then in the vendor install folder, so it works right after `tb setup-agents` installed it.
- A checked agent that is not installed is skipped with a warning. The command fails only when none of the checked agents is installed. This tool never installs an agent.
- Does nothing for an agent whose `plugin list` already shows an active Superpowers copy.
- A failed plugin command does not stop the other agents. The command then ends with an error that names each failed agent and the command to retry.

| Agent | Command it runs |
|---|---|
| Claude Code | `claude plugin install superpowers@claude-plugins-official --scope user`, then `claude plugin enable` when the copy is still disabled |
| Codex | `codex plugin add` with the `superpowers@...` name that `codex plugin list` shows, or `superpowers@openai-curated` |
| Antigravity | `agy plugin install https://github.com/obra/superpowers` |

## Files it changes

Only what each agent's own plugin command writes.

## Source and tests

- Agent picker: `src/cli/execution/agents.go`.
- Entry point: builtin `install-superpowers` in `src/cli/builtins/installers.go`.
- Logic: `Install`, `addSuperpowers`, `findAgent`, `superpowersActive` in `src/tb/install-superpowers/superpowers.go`.
- Test: `python tests/go.py test ./src/tb/install-superpowers`
