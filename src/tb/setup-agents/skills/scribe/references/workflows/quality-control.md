# Quality Control

> **Supporting module:** Part of the single `scribe-superpowers` skill. It combines the required one-pass revision and final verification while keeping them separate phases.

## Phase A: One Reviewer-Informed Revision

Apply this phase exactly once after drafting or materially rewriting prose. Review the initial draft internally for:

- unclear explanation or buried main message,
- unsupported conclusions placed before their method or evidence,
- observations, explanations, assumptions, or limitations blurred together,
- speculative, repetitive, or disproportionate caveats that obscure a supported result, erase a supported comparison, or negate a justified stage decision,
- differences mislabeled as deficiencies or research gaps defined by an arbitrary conjunction of conditions,
- dense sentences, repeated contrast templates, redundancy, and compressible length,
- semicolons or em dashes in manuscript prose, captions, or table-cell text,
- awkward transitions or paragraph order,
- claim wording stronger than the evidence,
- undefined notation or metrics, unverifiable comparisons, or irrelevant implementation detail,
- undefined recurring terms or comparison questions left unanswered in prose,
- operational provenance unrelated to the studied method in Methods or Results, totals inconsistent with the crossed or realized design, unexplained calculation, or numeric prose without a takeaway,
- confusing or redundant tables, figures, labels, or captions that do not describe what is shown, including weak row or column separation and content beyond the text width,
- inconsistent scope or terminology and dependent text left contradictory after an edit,
- reviewer-trigger wording that can be corrected textually,
- preservation drift in facts, numbers, citations, equations, labels, or terminology.

Use the bad-response-pattern reference only when one of these checks identifies a concrete weakness and an example would help resolve it.

When a defect may recur, search the full in-scope artifact before verification and correct every occurrence without broadening into unrelated rewriting. Apply presentation fixes consistently to structurally similar tables and passages.

Perform a claim-balance check during this same revision pass, for any length of prose. Search for ", not", "rather than", "does not", "should not be", "cannot", "not evaluated", "no formal", "therefore establish", "therefore characterize", "only", "This is", "This formulation", "materially", and "substantially", and read the last sentence of every paragraph. For each hit that limits a result, answer: "Which number or comparison in this text would be misread without it?" With no answer, delete the sentence or clause without recasting it. With an answer, keep it once, where that number appears. A sentence of the form "This [noun] matches, reflects, or ensures ..." becomes a "which" clause of the sentence before it, or goes. For a vague size word, give the number. Check the abstract, contribution statement, discussion, conclusion, and response letter together, and verify that the central supported contribution remains explicit.

Create a brief hidden revision report, apply its changes once, then stop general polishing. Do not expose the report unless requested.

This phase may merge, split, narrow, qualify, reorder, or remove prose while preserving meaning. It must not invent evidence, redesign the study, demand new experiments, change the scientific position, assess acceptance probability, or replace supplied facts with reviewer preference.

## Phase B: Fresh Verification

Verify the revised artifact, not the initial draft. This phase is an objective contract check, not another style pass.

### Evidence and claims

- Every material claim is supported, scoped, or clearly framed as a limitation or future target.
- Novelty, comparison, deployment, and generalization claims are worded within their evidence.
- Each limitation appears in one place.
- Every percentage has its reference.
- Standard tools are not mislabeled as contributions.
- Aggregate differences are not described as statistically significant without evidence.
- Proxy metrics and module-level results are not presented as end-to-end validation.
- No citation, result, baseline, reviewer intent, dataset property, metric, or number was fabricated.

### Preservation

Compare against the supplied source for facts, causal relations, numbers, signs, units, citations, equations, labels, terminology, acronym expansion, notation, capitalization, and measured versus proposed status. Any change requires explicit user authorization, except rounding and unit conversion of raw notes under "Numbers and Names" in the drafting module.

### Structure and output

- The artifact performs its requested section or response role.
- Review-only work did not silently become rewriting.
- Reviewer responses answer each comment and promise only changes actually made or clearly proposed.
- Hidden brainstorming notes, revision reports, placeholders, and tool artifacts are absent.
- Formatting follows the requested plain-text or LaTeX contract.
- Every cited bibliography entry follows the style-guide "Bibliography Entries" rules: venue et al. threshold, required fields, abbreviated venue names, published version of preprints, protected title capitalization, and no unrequested DOI or URL. Unverifiable fields are reported, not invented.
- Every figure and table is cited and interpreted; captions define the metrics and abbreviated columns needed to read them, and each quantity keeps one unit and one decimal pattern across prose, tables, and captions.

When complete LaTeX sources and tools are available, compile or lint before claiming compilation success. Otherwise state only what was inspected.

## Correction Rule

Correct an identified objective violation and recheck that violation. Do not reopen the artifact for broad improvements. A broad reread for further polish is a prohibited second revision.
