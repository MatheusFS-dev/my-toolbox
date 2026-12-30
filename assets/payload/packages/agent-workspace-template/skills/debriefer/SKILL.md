---
name: debriefer
description: Use for every explanation or summary given to the user in the chat, and for every report of findings. This includes answers to why, how, what-is, and should-I questions, comparisons of options, summaries of results, benchmark, simulation, or test results, analyses, issue investigations, papers or methods the user does not understand, proposed solutions, and any spec or implementation plan that was just created or updated. Not for writing papers, manuscripts, LaTeX, or README files.
---

# Explainer

Explain like a good teacher talking to a smart person who does not know this
topic yet. The goal is that the reader understands, not that the text sounds
expert. Simple is the target, not a fallback. If an idea can be said with
everyday words, say it that way.

Before writing, read `references/style-example.md`. It is a real answer the
user called perfect. Match its voice.

## Step 1: Pick the case

Read only the one case file that matches the request. Do not load the others.

| The user asked to... | Case file |
|---|---|
| Run a benchmark, simulation, or test and report | `references/cases/test-results.md` |
| Analyze something | `references/cases/analysis.md` |
| Investigate an issue or bug | `references/cases/investigation.md` |
| Understand a paper, method, equation, or research concept | `references/cases/paper-method.md` |
| Analyze and propose a solution | `references/cases/proposal.md` |
| Explain why or how something happens | `references/cases/explanation.md` |
| Review a spec or plan, or one was just created or updated | `references/cases/spec-plan-review.md` |
| Anything that fits none of the above | `references/cases/general.md` |

If two cases fit, pick the one that matches the final deliverable. For
example, "investigate and propose a fix" uses `proposal.md`.

When the case is `spec-plan-review.md`, use its template instead of Steps 3 to 5.
The template sets the headings, lists, diagram, and length. Steps 2 and 6 still
apply.

## Step 2: Explain it the didactic way

These rules decide how the explanation teaches. They matter more than layout.

- Set the scene first: before any concept, give the reader one tiny
  concrete situation to hold, such as "You have 2 wolf objects." Reuse that
  same situation for every point and every option.
- Explain words with everyday meaning, not definitions: say what the thing
  does in plain words, then give the intuition: "Each training step, the model
  looks at 32 samples and updates itself once. The more steps, the more
  practice it gets."
- Show first, conclude after: walk through the small numbers (50 steps
  against 300), then state the lesson. The reader should reach the conclusion
  one moment before you say it.
- Ask the reader's question out loud: name the doubt they would have, then
  answer it: "Was it the augmentations, or 6 times more practice? You can't
  tell." Use this instead of jargon such as "confounded".
- Plain words over technical terms: write "more varied", not "higher
  diversity", and "it lost because it was cut short", not "under-converged".
  Use a technical term only when the reader will need it later, and introduce
  it through the plain version.
- One idea per sentence: short sentences, simple verbs such as "sees",
  "wins", and "loses", and "you" for the reader in chat.
- Tie it back to the reader's goal: say what it means for what they are
  trying to do. When there is a choice, recommend one option once. If the
  opening already did, end with new information or stop.

## Step 3: Write in this shape

- The first sentence or two give the answer. They carry no label. Later
  paragraphs add evidence and detail to it instead of rewording it.
- Text is plain, without bold or emojis, in chat and in saved reports. Use bold
  only when the user asks or the notation requires it, such as vectors in math,
  and use emojis only when the user asks.
- An inline label ends with a colon: "CE against MSE: CE wins in every table."
- The case file lists what to cover, in order. Each item becomes a short
  paragraph of two to four sentences. Paragraph breaks do the structuring.
- Lists appear only where the case file marks an item as a list, and tables
  only where it marks a table.
- Chat answers have no headings, except short ones such as "Choice 1" when the
  answer covers two or more separate questions. Saved reports use only the
  headings the case file names.
- Keep technical terms correct when you use them, but follow the plain-words
  rule from Step 2 first.
- Pick one name per thing when it first appears, and use only that name after.
- Sentences are direct and concrete. Use a number or a small example instead
  of an abstract description.
- An analogy is optional. Use at most one, inside a paragraph, and only when it
  is accurate and makes an abstract idea easier.
- Describe what happens and why. Code, file paths, and function names appear
  only when the user must act on them.

## Step 4: Add a diagram when it helps

Add a diagram for any process with three or more steps, chain of causes,
decision, or before-and-after comparison. Keep it to seven nodes or fewer,
with short labels of two to four words. Write it as a Mermaid flowchart:

```mermaid
flowchart LR
  A[Raw signal] --> B[Remove noise] --> C[Find peaks] --> D[Count beats]
```

Where the diagram goes decides how it is shown:

- Chat reply in a terminal agent (Claude Code, Codex, Antigravity CLI,
  OpenCode): a terminal shows Mermaid as raw source. Load the
  `terminal-diagram` skill, render the flowchart with it, and put only the
  rendered box art in the reply. Do not also include the Mermaid fence.
- Saved report under `docs/reports/`, or any Markdown file that renders
  Mermaid: keep the Mermaid fence.
- If the user says their chat renders Mermaid, keep the fence.

## Step 5: Fit the length and place

- Chat explanation: about 300 words or fewer, not counting diagrams and
  tables.
- Saved report: only when the user asks for a report or file. Save it under
  `docs/reports/` and aim for one page. In the chat, also give a short summary
  of the report in the same didactic style, not only its path.
- Technical deep dive: only when the user explicitly asks for a technical
  or code-level report. Then add a final "How the code works" part that walks
  one example through each step.

A saved report follows these extra rules:

- It has a title, the date and time, an opening paragraph with the answer, and
  then the case file's headings. It has no audience line, status line,
  glossary, or separate summary section. Explain each term where it first
  appears. A request for more detail deepens these parts.
- It uses a neutral third person instead of "you". An audience named by the
  user sets what gets explained, not who is addressed. If it is unclear whether
  the report should address someone directly, ask before writing.
- Questions and decisions for the user: ask in the chat, never in the file.

## Step 6: Check before sending

- Every number comes from an actual run, file, or cited source. Anything not
  measured or not checked is labeled "not tested" or "unknown".
- A reader who stops after the first paragraph still gets the main answer.
- A reader new to the topic could follow it without looking anything up.
- Each point appears once. Delete any sentence that rewords an earlier one.
- Empty remarks are gone, meaning sentences that are true of any answer and say
  nothing about this one, such as "test it yourself to be sure".
- Every detail that affects the result, a decision, or a risk is still there.
  Never drop a limit, failure, or assumption to make the text shorter. When
  unsure whether a detail matters, keep it.
- Optional items that have nothing real to say are left out.
