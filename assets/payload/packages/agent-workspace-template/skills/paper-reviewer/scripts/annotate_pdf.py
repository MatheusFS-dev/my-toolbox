"""Annotate a manuscript PDF with one highlight and short note per review comment.

Requires PyMuPDF. The script reads an anchors JSON written after the review
comments are final, highlights each quoted passage, attaches the note as the
highlight's comment, and saves a separate annotated copy. The source PDF is
never modified.

Anchors file format: a JSON list of objects with ``number`` (int), ``page``
(1-based int), ``quote`` (verbatim manuscript text) and ``note`` (no leading
comment number, at most ``MAX_NOTE_WORDS`` whitespace-separated words).
"""

import json
import re
import sys
from datetime import datetime
from pathlib import Path

try:
    import pymupdf
except ImportError:
    try:
        import fitz as pymupdf
    except ImportError:
        pymupdf = None

MAX_NOTE_WORDS = 36
TOOL = "annotate-pdf"
LIGATURES = {
    "ﬀ": "ff",
    "ﬁ": "fi",
    "ﬂ": "fl",
    "ﬃ": "ffi",
    "ﬄ": "ffl",
}
REQUIRED_KEYS = ("number", "page", "quote", "note")


class AnchorError(ValueError):
    """Raised when the anchors file is malformed or breaks a note rule."""


def load_anchors(path):
    """Load and validate the anchors JSON.

    Args:
        path: Path to the anchors JSON file.

    Returns:
        A list of dicts with keys ``number``, ``page``, ``quote`` and ``note``.

    Raises:
        AnchorError: If the file is not a list, a key is missing, numbers repeat,
            a note exceeds ``MAX_NOTE_WORDS`` words, or a note starts with
            its comment number.
    """
    try:
        data = json.loads(Path(path).read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        raise AnchorError(f"Anchors file is not valid JSON: {error}") from error
    if not isinstance(data, list):
        raise AnchorError("Anchors file must contain a JSON list")
    seen = set()
    for item in data:
        if not isinstance(item, dict):
            raise AnchorError("Every anchor must be a JSON object")
        for key in REQUIRED_KEYS:
            if key not in item:
                raise AnchorError(f"Anchor is missing key '{key}': {item}")
        number = item["number"]
        if number in seen:
            raise AnchorError(f"Duplicate comment number {number}")
        seen.add(number)
        note = item["note"]
        if re.match(r"\s*\d+[.)]\s", note):
            raise AnchorError(f"Note {number} must not start with a comment number")
        words = len(note.split())
        if words > MAX_NOTE_WORDS:
            raise AnchorError(
                f"Note {number} has {words} words, the limit is {MAX_NOTE_WORDS}"
            )
    return data


def _variants(quote):
    """Return distinct search spellings of a quote, most literal first."""
    spaced = " ".join(quote.split())
    expanded = spaced
    for ligature, plain in LIGATURES.items():
        expanded = expanded.replace(ligature, plain)
    seen = []
    for text in (quote, spaced, expanded):
        if text and text not in seen:
            seen.append(text)
    return seen


def _search(page, quote):
    """Return the quads of every match of ``quote`` on ``page``."""
    flags = pymupdf.TEXT_DEHYPHENATE | pymupdf.TEXT_PRESERVE_WHITESPACE
    for variant in _variants(quote):
        quads = page.search_for(variant, quads=True, flags=flags)
        if quads:
            return quads
        quads = page.search_for(variant, quads=True)
        if quads:
            return quads
    return []


def _normalize(text):
    """Lowercase, expand ligatures and drop hyphens so line-end splits match."""
    for ligature, plain in LIGATURES.items():
        text = text.replace(ligature, plain)
    return text.replace("\u00ad", "").replace("-", "").lower()


def _search_words(page, quote):
    """Match the quote word by word, joining words hyphenated at a line end.

    Returns:
        A list with one quad list per match, or an empty list.
    """
    target = [_normalize(word) for word in quote.split()]
    if not target:
        return []
    tokens = []
    words = page.get_text("words")
    index = 0
    while index < len(words):
        word = words[index]
        rects = [pymupdf.Rect(word[:4])]
        text = word[4]
        if text.endswith("-") and index + 1 < len(words):
            nxt = words[index + 1]
            rects.append(pymupdf.Rect(nxt[:4]))
            tokens.append((_normalize(text + nxt[4]), rects))
            index += 2
            continue
        tokens.append((_normalize(text), rects))
        index += 1
    matches = []
    for start in range(len(tokens)):
        if tokens[start][0] != target[0]:
            continue
        chosen, cursor, ok = [], start, True
        for goal in target:
            if cursor >= len(tokens) or tokens[cursor][0] != goal:
                ok = False
                break
            chosen.extend(tokens[cursor][1])
            cursor += 1
        if ok:
            matches.append([rect.quad for rect in chosen])
    return matches


def _locate(doc, page_number, quote):
    """Find a quote on the given page, then on every other page.

    Returns:
        ``(page_index, quads)`` or ``(None, [])`` when nothing matches.
    """
    order = []
    if 1 <= page_number <= doc.page_count:
        order.append(page_number - 1)
    order.extend(index for index in range(doc.page_count) if index not in order)
    for index in order:
        page = doc[index]
        quads = _search(page, quote) or _search_words(page, quote)
        if quads:
            return index, quads
    return None, []


def annotate(pdf_path, anchors, output_path):
    """Add a highlight with a note for each anchor and save a new PDF.

    Args:
        pdf_path: Source manuscript PDF. It is opened read-only.
        anchors: List of anchor dicts as returned by ``load_anchors``.
        output_path: Destination of the annotated copy.

    Returns:
        A dict with ``placed`` (comment numbers highlighted), ``missing``
        (numbers whose quote was not found), ``moved`` (number to the 1-based
        page where the quote was found when it was not on the given page) and
        ``repeated`` (number to match count when the chosen page had several
        matches, where only the first is highlighted).

    Raises:
        ImportError: If PyMuPDF is not installed.
    """
    if pymupdf is None:
        raise ImportError("PyMuPDF is required: install it in your Python environment")
    report = {"placed": [], "missing": [], "moved": {}, "repeated": {}}
    doc = pymupdf.open(pdf_path)
    try:
        for anchor in anchors:
            number = anchor["number"]
            index, quads = _locate(doc, anchor["page"], anchor["quote"])
            if index is None:
                report["missing"].append(number)
                continue
            page = doc[index]
            annot = page.add_highlight_annot(quads=quads[0])
            annot.set_info(content=anchor["note"], title="Reviewer")
            annot.update()
            report["placed"].append(number)
            if index + 1 != anchor["page"]:
                report["moved"][number] = index + 1
            if len(quads) > 1:
                report["repeated"][number] = len(quads)
        Path(output_path).parent.mkdir(parents=True, exist_ok=True)
        doc.save(output_path, garbage=3, deflate=True)
    finally:
        doc.close()
    return report


def _log(level, message):
    stamp = datetime.now().strftime("%H:%M:%S")
    print(f"[{stamp} {TOOL} {level}] {message}")


def _ask(question, default=None, must_exist=False):
    """Prompt until a usable answer is given, showing the default if any."""
    suffix = f" [default: {default}]" if default else " [required]"
    while True:
        answer = input(f"{question}{suffix}: ").strip() or (str(default) if default else "")
        if not answer:
            _log("WARNING", "An answer is required")
            continue
        if must_exist and not Path(answer).expanduser().is_file():
            _log("WARNING", f"File not found: {answer}")
            continue
        return answer


def _default_output(anchors_path):
    name = anchors_path.name
    if name.endswith("-anchors.json"):
        return anchors_path.with_name(name[: -len("-anchors.json")] + "-annotated.pdf")
    return anchors_path.with_suffix(".annotated.pdf")


def main():
    """Prompt for the three paths, annotate, and print a one-line summary.

    Returns:
        0 when every comment was highlighted, 1 when any quote is missing or
        the anchors file is invalid.
    """
    print()
    if pymupdf is None:
        _log("ERROR", "PyMuPDF is required: install it in your Python environment")
        return 1
    pdf_path = Path(_ask("Manuscript PDF path", must_exist=True)).expanduser()
    anchors_path = Path(_ask("Anchors JSON path", must_exist=True)).expanduser()
    output_path = Path(
        _ask("Annotated PDF output path", default=_default_output(anchors_path))
    ).expanduser()
    _log("INFO", "Loading anchors")
    try:
        anchors = load_anchors(anchors_path)
    except AnchorError as error:
        _log("ERROR", str(error))
        return 1
    _log("INFO", "Locating quotes")
    report = annotate(pdf_path, anchors, output_path)
    _log("INFO", "Writing annotated PDF")
    parts = [f"placed {report['placed']}"]
    if report["missing"]:
        hint = "quote not found, or the PDF has no text layer"
        parts.append(f"missing {report['missing']} ({hint})")
    if report["moved"]:
        parts.append(f"moved to other pages {report['moved']}")
    if report["repeated"]:
        parts.append(f"repeated quotes, first match used {report['repeated']}")
    if report["missing"]:
        _log("WARNING", "; ".join(parts) + f". Saved {output_path}")
        return 1
    _log("SUCCESS", "; ".join(parts) + f". Saved {output_path}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
