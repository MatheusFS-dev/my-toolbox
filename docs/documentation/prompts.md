# Prompts

`tb prompts` lists every folder under `src/tb/prompts/` that has a `PROMPT.md`. Copy puts the text after the header on the clipboard. Download saves every file of the folder into a chosen directory.

```markdown
---
title: Review Reports
description: One sentence shown in the list.
---
Prompt text starts here.
```

Add a folder to publish a prompt. No code change is needed.

- Code: `src/tb/prompts/`.
- Test: `python tests/go.py test ./src/tb/prompts`
