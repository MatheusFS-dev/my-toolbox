# Scribe Style Guide

This file preserves detailed operational guidance for academic writing. Load it only when examples or detailed format behavior are needed. Use `writing-guide-pages-27-52.md` when paper-structure guidance is relevant.

### Allowed Output Formats

For manuscript LaTeX prose, return the main `.tex` content, `.bib` entries actually used, and acronym definitions using `\DeclareAcronym` when relevant. For a cover or response letter, return one complete `.tex` file based on the corresponding Scribe asset. Do not repeat manuscript citations or its bibliography in a response letter. Add bibliography material only when the letter cites a source for an explanation made solely in that letter.

Plain text format returns only the final text without LaTeX commands or separate files.

### Citations

Use indirect citations by default. State the supported point, then cite its source. Use direct attribution when the author's identity matters to the argument or the user or venue requests it.

Direct citations attribute a statement explicitly to the cited work. Indirect citations place the citation at the end of the supported sentence.

LaTeX spacing rule: always use a non-breaking space before attached citations and cross-references: `word~\cite{Key}`, `Fig.~\ref{fig:name}`, `Table~\ref{tab:name}`, `Section~\ref{sec:name}`, and `Eq.~\eqref{eq:name}`.

### Bibliography Entries

Check every cited `.bib` entry against the venue's reference rules and the publisher's record before treating the bibliography as finished. For IEEE venues, journals and letters alike, follow the IEEE Reference Guide. Never fill a missing field with a plausible value. Report each field that cannot be verified to the user.

**Author lists.** Give the full author list in the `.bib` entry and let the bibliography style decide where et al. starts. Do not truncate author fields with `and others` when the full list is available, because this produces mixed lists. IEEE lists every author up to six and renders seven or more as the first author followed by et al. For IEEEtran, put this control entry in the `.bib` file and call `\bstctlcite{IEEEexample:BSTcontrol}` right after `\begin{document}`:

```bibtex
@IEEEtranBSTCTL{IEEEexample:BSTcontrol,
  CTLuse_forced_etal = "yes",
  CTLmax_names_forced_etal = "6",
  CTLnames_show_etal = "1"
}
```

For biblatex, set `maxbibnames=6` and `minbibnames=1`. When prose names the authors of a work with three or more authors, write the first author followed by et al., for example `Chai et al.~\cite{Chai22}`. Write names as `Last, Given` with initials followed by periods, and keep multi-part surnames such as `de Souza` or `dos Reis` in the surname so initials render correctly.

**Required fields.** A journal entry needs authors, title, abbreviated journal name, volume, issue number when the journal uses issues, pages or article number, and year. A conference entry needs authors, title, `Proc.` followed by the abbreviated conference name with its acronym, city and country when known, year, and pages. Use the IEEE abbreviations consistently, for example `IEEE Trans. Wireless Commun.`, `IEEE Commun. Lett.`, and `Proc. IEEE/CVF Conf. Comput. Vis. Pattern Recognit. (CVPR)`, not a mix of full and abbreviated names.

**Status.** Before citing a preprint, check whether it has been published, and cite the published version when it exists. Cite an accepted but unpublished work with `note={to be published}`. Do not cite a preprint server as a journal when a journal version exists.

**Title capitalization.** IEEEtran and many other styles convert titles to sentence case. Protect proper nouns, acronyms, and model or tool names with braces, for example `{MobileNetV3}`, `{MnasNet}`, `{Optuna}`, `{Rician}`, and `{6G}`.

**DOI and URL.** Omit `doi` and `url` fields unless the user or venue requires them. Keep a URL only for a source with no other locator, such as software or a web page.

After compiling, inspect the `.bbl` file or the PDF reference list and confirm that every entry follows these rules.

### Acronyms

Every acronym appearing in LaTeX manuscript text must be defined in the acronym file using `\DeclareAcronym{...}` and referenced in the text using `\ac{...}`. In standalone letters, spell out unfamiliar terms on first use and do not require an external acronym file.

### Writing Style

Prefer third person unless the user or venue requires otherwise. Sentences should be concise and logically connected. In double-column layout, split long explanations across shorter sentences. Do not use semicolons or em dashes in manuscript prose, captions, or table-cell text. Use full stops, commas, or conjunctions instead.

### LaTeX Conventions

Ensure LaTeX code is syntactically correct and that special characters are properly escaped. Use standard notation for equations, variables, operators, and units.
Write decimals below one with a leading zero unless the venue requires another style.

### Visible Manuscript Revisions

When editing an existing LaTeX manuscript, mark only the exact changed or added content in blue until the user asks to remove the coloring. Keep unchanged text outside blue revision markup. Never wrap an entire paragraph in blue, even when multiple phrases within it changed. Reuse an existing suitable revision command when the document defines one. Otherwise load `xcolor` once and define `\newcommand{\changed}[1]{{\color{blue}#1}}`, then wrap only the changed span, for example `\changed{revised text}`. If `The method uses three sensors` becomes `The method uses four sensors`, write `The method uses \changed{four} sensors`, not `\changed{The method uses four sensors}`. Preserve citations, equations, labels, and other LaTeX syntax. For a deletion, color any replacement; do not reinsert deleted prose merely to mark it. For a changed figure, color only its caption blue, not the artwork. Do not add LaTeX color codes to plain-text drafts.

When asked to remove revision coloring, keep the revised content and remove the revision markup from the `.tex` source. Unwrap `\changed{...}` or the document's equivalent carefully, preserving nested commands and braces. Remove the command definition and `xcolor` import only if nothing else needs them. Compile and inspect the affected content after either operation when the complete manuscript and tools are available.

### Tables and Page Layout

Use a horizontal divider between body rows when the user requests per-row separation, the document has established that convention, or dense rows are otherwise difficult to track. Apply the choice consistently to comparable tables. Keep adjacent headers and data columns visually distinct by adjusting column widths, alignment, `\tabcolsep`, or explicit padding as the table environment permits. Do not reduce type to an unreadable size to force a fit.

Keep prose, mathematics, and tables within the text block. Break long setup sentences, move long parameter sets or equations to display math, and use wrapping columns where appropriate. Compile after layout edits, inspect the affected pages and structurally similar tables, and resolve overfull boxes, crowded headers, and collisions in the source.

### Paragraphs After Displayed Equations

A source-code line break after `equation`, `align`, or `\[...\]` does not begin a new LaTeX paragraph. First determine whether prose following the display is semantically a new paragraph. If it is, explicitly end the preceding paragraph and begin the new one with an indent:

```latex
\begin{equation}
E = mc^2.
\end{equation}
\par\indent In Equation~\ref{eq:example}, ...
```

Do not add `\par\indent` when the prose continues the same sentence or paragraph that introduced the equation; `\indent` alone is insufficient while LaTeX still considers the text part of that paragraph. After editing, compile the document and visually inspect the affected pages to confirm the intended indentation rendered correctly.

### First Paragraph After a Heading

Standard LaTeX classes (`article`, `report`, `book`) do not indent the first paragraph after `\section`, `\subsection`, `\section*`, and similar headings. Documents written or edited with this skill must indent every body paragraph, including the first one after a heading, unless the user or the target template (for example a journal class) sets a different convention.

- When writing a new document or editing the preamble of an existing one, load `\usepackage{indentfirst}` after the language package (for example after `babel`) and do not override it with `\noindent` on body paragraphs.
- When editing a document whose class or template deliberately suppresses first-paragraph indentation, or when the preamble cannot be changed, begin each such paragraph with `\indent`.
- Use `\noindent` only for deliberate exceptions such as letter headers, salutations, or text that continues a displayed equation within the same sentence.
- Before finishing, search the source for headings followed by unindented prose, compile, and visually inspect the first paragraph of every section, including starred sections, to confirm the indent rendered.

### Focusing Citations on Relevant Aspects

When summarizing references, emphasize the aspects that align with the user’s research focus. The same reference may be described differently depending on whether the user is focusing on methodology, modeling, implementation, evaluation, or limitations.

### Revisions after response

Always remove artifacts such as `:contentReference[oaicite:0]{index=0}`. Use only `\cite`. Do not overuse citations. Each reference should normally be cited once per local discussion unless a later section is sufficiently far away to require repetition.
