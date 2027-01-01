---
name: terminal-diagram
description: Use when a diagram has to appear in a terminal chat reply (Claude Code, Codex, Antigravity CLI, OpenCode), such as the Mermaid flowchart the debriefer adds to an explanation, because terminals print Mermaid as raw source. Not for saved Markdown files or pages that render Mermaid.
---

# Terminal diagram

A terminal prints characters, not drawings, so a fenced Mermaid block shows up
as source code. This skill turns the flowchart into plain box art with one
fixed theme: rounded boxes, double-line boxes for decisions, no colors. It
needs only Python 3.9 or newer.

## When to use it

- The diagram goes into a chat reply in a terminal agent: use this skill and
  put only the rendered art in the reply.
- The diagram goes into a saved file, such as a report under `docs/reports/`
  or a README: keep the Mermaid fence, because GitHub and editors render it.
- The user says their chat renders Mermaid: keep the Mermaid fence.

## Steps

1. Write the flowchart with the rules your caller gives (the debriefer says
   seven nodes at most, labels of two to four words, one reading direction).
2. Render it. The width defaults to 76 cells, so pass `--width N` only when you
   know the chat pane is narrower.

```bash
python3 "${CLAUDE_SKILL_DIR}/scripts/render.py" <<'EOF'
flowchart LR
  A[Raw signal] --> B[Remove noise] --> C[Find peaks]
EOF
```

3. Paste the output unchanged inside a text fence, in the place of the
   diagram. The fence keeps the spacing, which the box edges depend on. Never
   include the Mermaid source in the reply.

````
```text
╭────────────╮    ╭──────────────╮    ╭────────────╮
│ Raw signal │───►│ Remove noise │───►│ Find peaks │
╰────────────╯    ╰──────────────╯    ╰────────────╯
```
````

4. Exit code 2 means the input is not a flowchart the script can draw, and
   stderr says why. Fix the source and run it again. If it still fails,
   describe the steps as a short numbered list instead.

## Syntax it draws

| Part | Form |
|---|---|
| Header | `flowchart LR` or `graph TD`. The direction is a preference. |
| Nodes | `A[text]` or `A(text)` as a rounded box, `A{question}` as a double-line box |
| Labels with brackets or `;` | Quote them: `A["x [B,T,V]"]` |
| Edges | `-->` arrow, `---` plain line, `-.->` dashed, `==>` arrow |
| Edge labels | `-->\|text\|` or `-- text -->` |
| Chains and groups | `A --> B --> C` and `A & B --> C` |
| Ignored | `subgraph`, `end`, `classDef`, `style`, comments |

Other diagram types (sequence, state, class) are not drawn. Rewrite them as a
flowchart.

## What the renderer decides

- When the drawing is wider than the width, it switches direction, then wraps
  labels at 24, 18, 14, and 10 cells until it fits.
- An edge that closes a cycle is left out of the drawing and listed under it as
  a "Loop back" line.
- An edge label that finds no free spot is listed as a "Label" line.

## Check before sending

- Every node name used in the explanation appears in the art with the same
  spelling.
- The art is pasted unchanged, inside the fence, with nothing else in it.
