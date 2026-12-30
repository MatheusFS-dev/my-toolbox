# Drafting Academic Prose

> **Supporting module:** Part of the single `scribe-superpowers` skill. Load it only through the root routing table.

## Purpose

Produce concise, formal, readable academic prose while preserving supplied scientific content and limiting every claim to available evidence.

## Internal Preparation

For substantial prose, determine internally:

1. task, audience, section role, and output format,
2. central claim the text is allowed to make,
3. evidence supporting that claim and claims the evidence cannot support,
4. likely reviewer misunderstanding,
5. narrative spine: problem, gap, challenge, insight, contribution, evidence, limitation.

Do not expose these notes unless the user requested an outline or plan.

## Writing Contract

- Prefer direct, formal, readable prose and third person unless the user or venue requires otherwise.
- Preserve facts, causal relationships, numbers, signs, units, ordering, citations, citation keys, equations, labels, terminology, acronym meanings, and distinctions among measured, simulated, inferred, proposed, and future work.
- Keep novelty, causality, superiority, deployment, robustness, interpretability, significance, and generalization claims conservative and explicitly scoped.
- Do not present standard models, optimizers, compression methods, tools, or ordinary combinations as novelty unless the supplied work establishes that contribution.
- Do not infer statistical significance from small aggregate differences, end-to-end performance from a module metric, or broad deployment readiness from one device or timing result.
- Avoid unnecessary bullets in manuscript prose. Do not use semicolons or em dashes in manuscript prose, captions, or table-cell text. Replace them with full stops, commas, or conjunctions. Vary repeated contrast templates such as `rather than` while preserving the logical relationship. Split dense sentences for double-column readability.
- Replace stacked abstract labels with a concrete subject, action, and implication. Explain arithmetic or statistical shorthand that a reader could easily misinterpret.

## Claim Construction

For each important claim, identify:

- the precise assertion,
- supporting experiment, analysis, citation, figure, or table,
- metric and protocol,
- baseline set or operating condition,
- scope words inside the claim, not a separate sentence.

When support is incomplete, narrow the sentence. Do not compensate with persuasive language such as `best`, `state of the art`, `superior`, `robust`, `generalizable`, `real-time`, or `deployment-ready`.

## Claim and Limitation Balance

Put the scope inside the claim (setting, metric, data, device) and stop there. Delete every sentence or clause that only says what a result is not, does not cover, or should not be read as. The usual forms are "X, not Y", "X rather than Y", "does not establish", "should not be interpreted as", "therefore characterizes X only", "these findings apply to the cases tested", and "better configurations may exist". A supplied note that something was not measured, optimized, synchronized, or calibrated informs the claim wording. It does not need its own sentence. Say where a value or choice came from, never where it did not come from.

Keep a boundary when you can name the number or comparison in the text that a reader would misread without it. State the fact and its consequence for that number: "The reported times exclude data loading, which takes longer for method A, so its total speedup is smaller." Different test data, a cost that differs between compared methods, and a margin measured with one seed meet this test, including when the author asks for a more positive tone. Do not turn an untested method, setting, or population into a tested one.

In a limitations section, state what was fixed or left out, once. Add a consequence only when it says more than the omission itself. "Humidity was not controlled, so the results do not account for humidity" says it twice. Do not close by restating what the results therefore represent.

## Numbers and Names

- Before writing numbers, fix one unit and one decimal pattern per quantity. Round raw logged values to the precision the comparison needs (0.7342 for 0.7341986), write values below 0.001 in scientific notation (2.1 × 10⁻⁴), and convert to the unit used nearby (7.8 KiB for 8,000 bytes beside values in KiB). When rewriting supplied prose, keep its numbers and report the mismatch.
- Give every percentage its reference, and give the number in place of "materially", "substantially", or a non-statistical "significantly".
- Name a standard technique by its usual name, and define a symbol by its formula when it has one.

## Paragraph Construction

A paragraph should have one main message, the mechanism or evidence needed to support it, a scoped interpretation, and a transition that advances the section argument. Separate method, result, and interpretation when combining them obscures the logic. Remove repeated motivation and repeated contribution wording. Attach a one-remark comment to the clause it comments on: write "The model ranks items by relevance, which is also what the metric scores", in one sentence, and never as a separate closing "This choice also matches the metric."

End the paragraph at its last new fact. A closing sentence that renames or repeats what the paragraph already said ("The resulting value is therefore an average", "The ranking thus depends on the method") is deleted.

## Code-to-Prose Translation

Write from the paper reader's perspective. State completed methods and findings directly. Explain inputs, mechanisms, outputs, parameter roles, and scientifically relevant processing order. Do not transfer every supplied note into the paper. When storage or indexing is under study, explain its relevant methods and results. Otherwise, put operational provenance such as ledgers, logs, archive sizes, index record counts, and job accounting in availability material only when readers need it to access or audit the work.

Define study-specific terms at first use, including what they refer to and how they differ from similar terms. Describe a nontrivial procedure through its input, action, and output before implementation detail. Introduce a measurement by the question it answers. Remove sentences about the manuscript's writing choices when they do not explain the research.

## Formatting Route

Use plain text unless LaTeX is requested. For LaTeX, citations, acronyms, equations, units, BibTeX, or cross-references, load `references/scribe-style-guide.md`. Never invent missing citation metadata.

After the initial draft or material rewrite, load `quality-control.md` exactly once.
