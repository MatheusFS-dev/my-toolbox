# Subagent settings

Values chosen on 2027-01-01 with the Subagents gate in `AGENTS.md`. Paths are relative to `assets/payload/packages/agent-workspace-template/`.

| Agent | File | Setting | Value |
|---|---|---|---|
| Claude Code | `setup-claude/configs/settings.json` | `env.CLAUDE_CODE_SUBAGENT_MODEL` | `sonnet` |
| Claude Code | `setup-claude/configs/settings.json` | `env.CLAUDE_CODE_SUBAGENT_EFFORT` | `medium` |
| Codex | `setup-codex/configs/config.toml.template` | `agents.default_subagent_model` | `gpt-6.2-sol` |
| Codex | `setup-codex/configs/config.toml.template` | `agents.default_subagent_reasoning_effort` | `low` |
| Antigravity | `setup-antigravity/instructions/global.md` and `configs/prompt_reminder.py` | model passed to `invoke_subagent` | search and logs: Gemini Helium (Low). Default: Gemini Helium (Medium). Multi-file edits or tests: Gemini Helium (High). Hard review: Gemini Neon (Medium) |

## Limits

- Claude Code: the built-in Explore and Plan agents ignore `CLAUDE_CODE_SUBAGENT_MODEL`. With a subscription, Explore runs on the model behind the `opus` alias. `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` would cover them, but then Claude cannot pick a stronger model for a hard review, so it is not set.
- Claude Code: a model passed in the call or set in an agent file wins over the variable.
- Codex: a model passed in the call wins over `[agents]`. The vendor pages do not settle the order between an agent file and `[agents]`.
- Antigravity: choosing a Gemini model per subagent needs CLI 1.6.2 or newer, a Gemini main model, and a personal Google account. Bug 2716, where `model` in an agent file overrides the call, had no fix in the changelog up to 1.6.7.

## Evidence

Scores from the Artificial Analysis Intelligence Index v5.1.1: Sonnet 5.6 medium 49, Haiku 5.5 medium 22, GPT-6.2 Sol low 36, GPT-6.1 Terra medium 34, GPT-6 Luna medium 16, Helium low 25, medium 40, high 50, Neon medium 51. Cost per task is published only at the highest effort, so the cost at the chosen efforts is unknown. API cost is not the same as subscription quota.

## Sources

Read on 2027-01-01. Vendor pages carry no date.

- Claude Code: <https://code.claude.com/docs/en/sub-agents>, <https://code.claude.com/docs/en/model-config>, <https://platform.claude.com/docs/en/about-claude/pricing>
- Codex: <https://learn.chatgpt.com/docs/models>, <https://learn.chatgpt.com/docs/agent-configuration/subagents>, <https://developers.openai.com/api/docs/pricing>
- Antigravity: <https://raw.githubusercontent.com/google-antigravity/antigravity-cli/main/CHANGELOG.md>, <https://github.com/google-antigravity/antigravity-cli/issues/2716>, <https://aistudio.google.com/docs/pricing>
- Scores: <https://artificialanalysis.ai/models>
