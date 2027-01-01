# Reduction Review

> **Supporting module:** Part of the single `scribe` skill. Load it for any bounded or manuscript-scale request to reduce, shorten, compress, or optimize manuscript length, figures, or page count. Do not apply it to single-sentence or single-paragraph micro edits (use normal Rewrite instead).

## Offer-and-Confirm Gate

Stop before producing reduction recommendations or creating review files. Every time this module is triggered, briefly explain the Reduction Review feature to the user and ask them to confirm how to proceed:

- **Explain the feature:** The original `.tex` and `.pdf` stay untouched (with a `<name>_before_reduction` backup when none exists). Scribe creates a separate `<name>_review.tex` and compiles `<name>_review.pdf` showing the full manuscript with a legend on page 1 and color-coded proposals: red for removals, gray struck-through plus green for shorter replacements, red frames for removed tables or figures, and green notes for merges or moves. The user inspects the compiled PDF and accepts or rejects each mark before anything touches the original.
- **Ask the user to choose:**
  1. Run the full **Reduction Review** (generate `<name>_review.tex` and compiled `<name>_review.pdf`).
  2. Provide **chat-only recommendations** (a section-by-section reduction plan without creating marked-up files).

Wait for explicit confirmation. If the user chooses option 1, proceed with the Deliverable and Process below. If the user chooses option 2, use the priority order and content-map checks from Process steps 1 to 4 to deliver a structured chat plan without creating review files.

## Deliverable

A marked-up copy of the manuscript and its compiled PDF. The reduction is proposed, not applied. The user accepts or rejects each mark.

- Original `.tex` and `.pdf` stay unmodified. Work in a copy named `<name>_review.tex`, compiled to `<name>_review.pdf`, next to a `<name>_before_reduction` backup of the untouched source when none exists.
- The review PDF keeps the full original content visible. Removed material is shown in red or struck through, never silently deleted.
- Add `assets/reduction-review-markup.tex` (macros and legend) to the copy only. Compile and fix errors before reporting.

## Markup Contract

| Intent | Markup |
|---|---|
| Remove a span (sentence, paragraph, equation) | `\del{...}` (red text) |
| Replace a span by a shorter one | `\chg{before}{after}` (gray struck, then green) |
| Remove a table or figure | red color or `\delbox{...}` around it, plus `\delnote{REMOVE TABLE/FIGURE: where its content survives}` |
| Mark content that moved elsewhere | `\delnote{moved to ...}` after the red span |
| Merge headings, paragraphs, or subsections | `\mrg{what to delete and what to append where}` |
| Move or restructure content | `\prop{what moves and why}` |

Mark the exact span only. Never wrap a whole paragraph for a one-clause change. Legend goes on the first page.

## Process

1. Establish the target: venue page limit or requested reduction, if any. Record the baseline page count and word count.
2. Reverse outline every section and build a content map of each number, claim, and figure and where it appears.
3. Find reductions in this priority order:
   - content stated twice (abstract versus introduction, text versus table, text versus figure caption),
   - tables or figures whose full content is already given in prose, or prose that only narrates a table or figure,
   - figures that can be merged into one multi-panel figure, and subfigures that carry no distinct result,
   - subsection headings that fragment a short topic,
   - verbose phrasing, hedges, repeated caveats, and implementation detail irrelevant to the claim,
   - content better placed earlier or later so the argument is justified before use.
4. For each reduction, check the content map. Every removed number, claim, or citation must survive elsewhere or be reported to the user as an intentional loss. Never mark a result or the central contribution for removal.
5. Mark the review copy with the contract above. Update dependent text so references, labels, and numbering stay valid if every mark is accepted. Mark those dependent edits too.
6. Compile, then check the PDF visually: every mark renders, no overfull content, legend present, and the page count is reported as before versus estimated after acceptance.

## Hard Rules

- Preserve facts, numbers, units, citations, equations, labels, and terminology in all retained and replacement text. Replacements shorten wording only.
- Do not strengthen or weaken claims through a reduction.
- Do not add new experiments, figures, or content. A figure merge uses existing figure files. Produce a merged figure file only through the figure routing in `SKILL.md`, and show it with `\prop` or inline in the review copy.
- Keep semicolons and em dashes out of replacement text.
- Quality control Phase A does not apply. The review copy is a proposal. Apply Phase B preservation checks to every `\chg` pair.

## Report to the User

One short summary: page and word counts before and after acceptance, number of marks by type, and any intentional information loss. State that the original files are untouched. When the user later accepts marks, apply them to the original through the normal Rewrite operation.
