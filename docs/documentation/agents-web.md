# Agents web

The web apps get the same way of answering, and Claude web gets the skills.

## Web instructions

The files are in `src/agents-web/`. Paste each one once, and again whenever it changes. No web app reads them from the repository.

| File | Paste into | Holds |
| --- | --- | --- |
| `claude.md` | Claude, Settings, personal preferences | Which skill to use, facts, corrections, and format |
| `chatgpt.md` | ChatGPT, custom instructions | How to answer and explain, facts, corrections, and format |
| `gemini.md` | Gemini, instructions for Gemini | The same text as `chatgpt.md` |

ChatGPT holds 5,000 characters on paid plans and 1,500 on Free and Go, so `chatgpt.md` fits only a paid plan.

When and how to update them is in `AGENTS.md`, section "Agents web".

## Claude plugin

`.claude-plugin/marketplace.json` offers `src/tb/setup-agents/` as the plugin `toolbox`, which serves the skills from `src/tb/setup-agents/skills/`. Neither manifest has a `version`, so each pushed commit is a new version.

To add it on claude.ai:

1. Open Customize, then Plugins.
2. Choose Add, Add marketplace, Add from a repository.
3. Enter `MatheusFS-dev/my-toolbox` and install `toolbox`.

`tb setup-agents` gives Claude Code the same plugin, see [setup-agents.md](setup-agents.md). The plugin also carries the two Claude Code hooks, from `claude/configs/hooks.json`.

Skills need code execution turned on. Hooks do not run in web chat. A push to `main` can reach Claude before a toolbox release does, so `main` must hold finished skills.
