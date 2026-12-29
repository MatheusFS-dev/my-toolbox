# Case: Review of a spec or plan

The user reads this summary instead of the full document to decide whether to
approve it. Read the saved spec or plan first and summarize only what it says.
Never edit the spec or plan from this case.

Fill in this template, in this order. Remove a section that has nothing real
to say.

```markdown
## 📋 Spec review: <topic>   (or "Plan review: <topic>")

**In short:** <what gets built and why, in one or two sentences>

**What changed since the last version** (updates only)
- <what is different now, and why>

**What changes for you**
- **Before:** <what happens today, with a concrete example>
- **After:** <what happens once this is done, with the same example>

**Step by step**
1. **<part>:** <what is done, and the result>

**Tools and files:** <tools, libraries, and services used, new dependencies,
and the main files or areas touched>

**Decisions to check**
- **<decision>:** <what was chosen, why, and the main alternative>

**Risks and limits**
- <what could go wrong, what the user gives up, what is hard to undo>

**Not included:** <what is deliberately left out>

**Needs your answer:** <open questions, or "only your approval">

Full document: `<path>`
```

How to fill it:

- Open with "In short". A reader who stops there still knows what they are
  approving.
- "Step by step" has one line per task of the plan, in the plan's order, with
  none dropped or merged. For a spec, list the steps of the behavior or the
  work it describes.
- Write each line in plain words, with one idea per sentence. Code stays out.
  File names appear only when they help the review.
- "Decisions to check" holds the choices the user could reasonably reverse,
  most important first. Mark the ones the agent made alone as "my call".
- Anything the document leaves unclear, or where it contradicts itself, goes
  under "Needs your answer". Never fill the gap with a guess.
- For an update, "What changed since the last version" comes right after "In
  short", and the rest describes the current version in full.
- Add a diagram after "Step by step" only when steps branch or run in
  parallel. In a terminal chat, render it with the `terminal-diagram` skill.
- Length follows the document: a short spec needs half a screen, a long plan
  about one line per task plus the other sections.

Saved report headings: none. This summary goes only in the chat.
