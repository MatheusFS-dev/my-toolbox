# Writing rules

Apply this house style to human-readable prose. Follow the user's requested style, format, and scope.
Use **80% STE** for explanations and replies. Use **strict STE** for procedures and UI text.
These names are inspired by ASD-STE100. They do not certify compliance with the official standard or its dictionary.

## Preserve meaning before shortening

- Preserve facts, conditions, capability, uncertainty, and actual timing.
- "Can check" describes capability. "Checks" asserts behavior. Do not substitute one for the other.
- Keep a plan as a plan, a possibility as a possibility, and completed results in the past.
- Preserve code, identifiers, commands, exact quotations, and legal text unless the user requests changes.
- Do not invent relationships, guarantees, or additional facts to make an explanation sound complete.

## Choose the mode

Use **80% STE** for normal replies, explanations, messages, teaching, and commit or PR text.
Use **strict STE** for procedures, runbooks, safety text, UI copy, and error messages.
A mixed document can use strict steps and relaxed explanatory paragraphs.
An explicit user choice takes precedence.

Both modes use the sentence limits below. In 80% mode, allow a common word when its replacement makes the sentence less clear.
A useful connective, such as "however," can remain. Keep the meaning, uncertainty, and technical detail intact.
Strict mode applies every house rule and checks all word choices against `references/words.md`.

80% mode relaxes only these:
- Normal technical and academic vocabulary is fine. Define a term once on first use.
- -ing forms are fine ("clipping the ratio").
- Passive is fine when the actor is unknown or irrelevant ("the gradient is set to zero").
- Descriptive sentences may reach about 30 words when an inline formula is part of the sentence.

"80%" does not measure compliance. "Strict" does not certify compliance with the official standard.
For a formal compliance request, consult the official writing rules and dictionary, including approved meanings and parts of speech.
If these are unavailable, state that the dictionary check is incomplete. Continue useful writing work without claiming full compliance.

## Ten rules

1. **One topic per sentence.** Use no more than 20 words in a procedure sentence or 25 words in a description.
2. **One instruction per step.** Start each step with a command. Write "Remove the file," not "The file should be removed."
3. **Active voice.** Name the actor when it matters. A description can use passive voice when the actor is unknown or irrelevant. Procedures cannot.
4. **Accurate tense.** Use present tense for descriptions and past tense for completed facts. Prefer present tense for predictable system behavior. Preserve real timing and uncertainty. Never describe planned work as complete.
5. **One term, one meaning.** Use the word guide. Pick a name for a thing and never swap synonyms ("policy" stays "policy", not "actor" two lines later). Formal STE also requires checking approved meanings and parts of speech.
6. **Keep articles and demonstratives.** Write "Set the value" and "Check this file." Avoid compressed notes that force the reader to guess.
7. **Short noun groups.** Use no more than three consecutive nouns. Expand longer groups with "of," "for," or another clear relationship. Keep exact technical names unchanged.
8. **Direct verbs.** Write "check" instead of "perform a check." Write "select" instead of "make a selection."
9. **Warnings before actions.** Put a needed warning in a separate sentence before the affected step. State the consequence. Do not invent warnings for harmless actions.
10. **Short paragraphs.** Give each paragraph one topic and no more than six sentences. Start with the topic. Say the conclusion before the reason. Number steps; use bullets for three or more parallel items.

Formulas, code, and variable lists are not sentences: they do not count toward the length limits. Put them on their own line, then explain them in short sentences.

These examples show how to apply the rules:

| Before | After |
| --- | --- |
| The configuration should be modified by the operator. | Change the configuration. |
| Perform a verification of the output. | Check the output. |
| Database connection pool timeout setting | The timeout setting for the database connection pool |
| The deployment was successful. | The deployment passed its checks. |

Use the last example only when the checks actually passed. Simpler language must not invent evidence.

A longer example (80%):

Before: "PPO, which was introduced as a simpler alternative to TRPO, essentially works by constraining how much the policy can change, and it does this through a clipping mechanism that is applied to the probability ratio."

After:
PPO limits how much the policy changes in one update. It computes the ratio r = π_new(a|s) / π_old(a|s). It then clips r to the range [1−ε, 1+ε]. The objective uses the smaller of the clipped and unclipped terms. This removes the incentive to move the policy far from the old one.

## Protected text

Do not rewrite code, identifiers, commands, paths, exact error strings, quotations, legal text, or user-authored text unless asked.
Apply the rules to your own explanation around those items.
Technical names are permitted as nouns. Keep their spelling and capitalization.
Do not replace a technical verb merely because it is absent from the house word guide.
For formal STE, check the standard's rules for technical nouns and verbs.

## Review before delivery

1. Draft the answer in the user's requested voice.
2. Separate protected text from the prose you can edit.
3. Check each editable sentence against the ten rules.
4. Replace words from the avoid column of `references/words.md` when the replacement preserves their meaning.
5. Count the words in each sentence. Split sentences that exceed the limit.
6. Check that each procedure step contains one command.
7. Check that each needed warning comes before its step.
8. Check that the edit preserves facts, uncertainty, conditions, and technical names.

For a consistent count, count whitespace-separated words after removing Markdown markers. Count a technical name as it appears.
Apply these limits to editable sentences, not code blocks or protected quotations.
`python3 ${CLAUDE_SKILL_DIR}/scripts/explainer.py lint answer.md` lists sentences over 25 words (`--max 20` for procedures; `--strict` exits non-zero). Abbreviations such as "e.g." and "Fig." do not end a sentence. Split what it flags.
A script can help flag issues. It cannot establish meaning, safety, or full STE compliance.

In strict mode, finish with no avoid-list terms in editable prose, no sentences above the limit, and no passive procedure steps.
In 80% mode, review each avoid-list term and keep it only when it gives the reader a clearer meaning.
Do not change a quotation to make a check pass. Report that exemption when the user requests an audit.
Keep this check internal unless the user asks for an audit. Return the requested content without routine writing-review notes.

## Keep the requested scope

Choose the simplest useful format unless the user specifies one.
A request to write a reply, explanation, or runbook does not by itself request a saved file.
Create files when the user requests an artifact or the established workflow requires them.

## Sources and limits

The official standard contains writing rules and a controlled dictionary. It also permits specified technical nouns and verbs.
See [ASD's overview](https://www.asd-ste100.org/about_STE.html) and [official downloads](https://asd-ste100.org/STE_downloads.html).
These house rules are original project guidance. They are not an official copy, endorsement, or certification of ASD-STE100.
