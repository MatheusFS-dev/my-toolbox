# Long-Running Commands Gate

Stops agents from spending model turns while a training run, benchmark, long test, or build is still running. It is made only of instructions and one Codex setting. It adds no program, service, or `tb` command.

## Why it exists

Every poll of a running job is a full model turn that resends the conversation.

| Agent | Native behavior | What this gate does |
| --- | --- | --- |
| Claude Code | Wakes the agent when a background job exits | Tells it to end the turn and wait |
| Antigravity CLI | Wakes the agent when a background job exits, in interactive sessions | Tells it to end the turn and not poll |
| Codex | Runs background jobs, but their exit does not start a turn in an idle session ([openai/codex#32188](https://github.com/openai/codex/issues/32188)) | Uses one long wait, or `codex queue` for jobs over 1 hour |
| Others | Not checked | Tells them to use one blocking call |

## Where it is implemented

Paths are relative to `assets/payload/packages/agent-workspace-template/`, except the last row. `setup-*` means all three setup folders.

| File | Exact location | Content |
| --- | --- | --- |
| `setup-*/instructions/global.md` | Section `## Long-running commands gate`, up to `## Debugging gate` | The full rule for all agents |
| `setup-codex/configs/config.toml.template` | `background_terminal_max_timeout` and the two comment lines above it, after `tool_output_token_limit` | Raises the longest single wait from 5 minutes to 1 hour |
| `setup-codex/configs/config.toml.template` | `[[hooks.UserPromptSubmit.hooks]]`, in both `command` and `command_windows` | Reminder sentence |
| `setup-claude/configs/settings.json` | `hooks.UserPromptSubmit`, in `command` | Reminder sentence |
| `setup-antigravity/configs/prompt_reminder.py` | `REMINDER` constant | Reminder sentence |
| `tests/test_routing_contracts.py` | `PROMPT_REMINDER` constant | Expected reminder sentence |
| `tests/test_long_running_commands.py` | Whole file | Contract tests of this feature |
| `docs/documentation/long-running-commands.md` | Whole file, from the repository root | This document |

The reminder sentence is the same everywhere:

```text
long jobs=no polling, follow long-running commands gate.
```

List every location from the repository root:

```bash
git grep -niE 'long-running[- ]commands|background_terminal_max_timeout'
```

## How to remove it

Remove it when Codex starts a turn by itself after a background job exits. The Claude and Antigravity bullets can stay if those agents still poll.

1. Delete the section from the three `setup-*/instructions/global.md` files.
2. Delete the setting and its two comment lines from `setup-codex/configs/config.toml.template`.
3. Delete the reminder sentence, with its trailing space, from the four reminder strings and from `PROMPT_REMINDER`. In the two Python files it is a whole line.
4. Delete `tests/test_long_running_commands.py` and this document.
5. Run the `git grep` command above. It must print nothing.
6. Run the template tests:

   ```bash
   python3 -m unittest discover -s assets/payload/packages/agent-workspace-template/tests -v
   ```

7. After the release, rerun `setup-agents` on each machine. Installed copies in the home directory do not change until then.

If nothing else touched these lines, reverting the pull request that added this document replaces steps 1 to 4.

## Verified behavior

Checked on Linux with Codex CLI 0.180.0 and a local fake model server, so these results cover the CLI and not whether a real model follows the rule.

| Check | Result |
| --- | --- |
| One empty `write_stdin` with `yield_time_ms=3600000` on a 45-second job | Returned when the job exited, with no model request in between |
| `job; codex queue ...` in an idle interactive session | Job survived the end of the turn, and the message started a new turn with the job's exit code |
| `nohup job &` | Job was killed when the launching command returned |
| `setsid nohup bash -c 'job; codex queue ...' &` | Job survived and the message started a new turn |

## Limits

- The Codex session must stay open to receive the `codex queue` message.
- A job that hangs never sends the message. There is no stall alert.
- The `codex queue` form is for Linux shells. On Windows, use the long wait.
- Codex must pass the long `yield_time_ms` itself. The setting only raises the limit.
- The wake turn still resends the conversation once.
