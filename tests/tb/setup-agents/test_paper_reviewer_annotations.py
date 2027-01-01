"""Tests for the paper-reviewer annotated manuscript PDF feature."""

import contextlib
import importlib.util
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest import mock

try:
    import pymupdf
except ImportError:
    pymupdf = None

REPOSITORY = Path(__file__).resolve().parents[3]
ROOT = REPOSITORY / "src/tb/setup-agents"
REVIEWER = ROOT / "skills" / "paper-reviewer"
SCRIPT = REVIEWER / "scripts" / "annotate_pdf.py"


def _load_script():
    spec = importlib.util.spec_from_file_location("annotate_pdf", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def _make_pdf(path, pages):
    """Write a PDF where each item of ``pages`` is the text of one page."""
    doc = pymupdf.open()
    for text in pages:
        page = doc.new_page()
        page.insert_textbox(
            pymupdf.Rect(72, 72, 300, 400),
            text,
            fontsize=11,
            fontname="dejavu",
            fontfile=str(FONT),
        )
    doc.save(path)
    doc.close()


def _anchor(number, quote, note=None, page=1):
    return {
        "number": number,
        "page": page,
        "quote": quote,
        "note": note or "How was this chosen?",
    }


FONT = Path("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")


@unittest.skipUnless(pymupdf is not None, "PyMuPDF is not installed")
@unittest.skipUnless(FONT.is_file(), "DejaVu Sans font is not installed")
class AnnotateCoreTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.dir = Path(self.tmp.name)
        self.mod = _load_script()

    def tearDown(self):
        self.tmp.cleanup()

    def _run(self, pages, anchors):
        src = self.dir / "paper.pdf"
        out = self.dir / "out.pdf"
        _make_pdf(src, pages)
        report = self.mod.annotate(src, anchors, out)
        return src, out, report

    def _annots(self, out):
        doc = pymupdf.open(out)
        try:
            return [
                (a.type[1], a.info["content"], page.number)
                for page in doc
                for a in page.annots()
            ]
        finally:
            doc.close()

    def test_places_highlight_with_note(self):
        note = "How was the held-out subset chosen?"
        _, out, report = self._run(
            ["The held-out subset was chosen at random from all windows."],
            [_anchor(1, "held-out subset", note)],
        )
        self.assertEqual(self._annots(out), [("Highlight", note, 0)])
        self.assertEqual(report["placed"], [1])

    def test_missing_quote_is_reported_not_placed(self):
        _, out, report = self._run(["Some text."], [_anchor(1, "not in the paper")])
        self.assertEqual(report["missing"], [1])
        self.assertEqual(report["placed"], [])
        self.assertEqual(self._annots(out), [])

    def test_wrong_page_falls_back_and_reports_move(self):
        _, out, report = self._run(
            ["First page.", "The calibration step is unclear."],
            [_anchor(1, "calibration step", page=1)],
        )
        self.assertEqual(report["placed"], [1])
        self.assertEqual(report["moved"], {1: 2})
        self.assertEqual(self._annots(out)[0][2], 1)

    def test_quote_across_line_break(self):
        text = "aaa bbb ccc ddd eee fff ggg hhh iii jjj kkk lll mmm nnn ooo ppp qqq rrr sss ttt uuu vvv www"
        quote = "ppp qqq rrr sss"
        _, _, report = self._run([text], [_anchor(1, quote)])
        self.assertEqual(report["placed"], [1])

    def test_quote_with_ligature_and_hyphenation(self):
        _, _, report = self._run(
            ["The ﬁnal evalua-\ntion was run once."],
            [_anchor(1, "final evaluation")],
        )
        self.assertEqual(report["placed"], [1])

    def test_repeated_quote_highlights_first_and_reports_count(self):
        _, out, report = self._run(
            ["The metric is used. The metric is reported."],
            [_anchor(1, "The metric")],
        )
        self.assertEqual(report["repeated"], {1: 2})
        self.assertEqual(len(self._annots(out)), 1)

    def test_no_text_layer_reports_all_missing(self):
        src = self.dir / "scan.pdf"
        out = self.dir / "out.pdf"
        doc = pymupdf.open()
        page = doc.new_page()
        page.draw_rect(pymupdf.Rect(72, 72, 200, 200))
        doc.save(src)
        doc.close()
        report = self.mod.annotate(src, [_anchor(1, "anything"), _anchor(2, "else")], out)
        self.assertEqual(report["missing"], [1, 2])
        self.assertEqual(report["placed"], [])

    def test_source_pdf_unchanged(self):
        pages = ["Alpha beta gamma.", "Delta epsilon."]
        src = self.dir / "paper.pdf"
        out = self.dir / "out.pdf"
        _make_pdf(src, pages)
        before = src.read_bytes()
        self.mod.annotate(src, [_anchor(1, "beta gamma")], out)
        self.assertEqual(src.read_bytes(), before)
        a, b = pymupdf.open(src), pymupdf.open(out)
        try:
            self.assertEqual([p.get_text() for p in a], [p.get_text() for p in b])
        finally:
            a.close()
            b.close()

    def test_load_anchors_rejects_long_note(self):
        long_note = " ".join(["w"] * 36)
        too_long = " ".join(["w"] * 37)
        path = self.dir / "a.json"
        path.write_text(json.dumps([_anchor(1, "q", long_note)]))
        self.assertEqual(len(self.mod.load_anchors(path)), 1)
        path.write_text(json.dumps([_anchor(1, "q", too_long)]))
        with self.assertRaises(self.mod.AnchorError):
            self.mod.load_anchors(path)

    def test_load_anchors_rejects_numbered_note_and_duplicates(self):
        path = self.dir / "a.json"
        path.write_text(json.dumps([_anchor(1, "q", "1. Numbered note")]))
        with self.assertRaises(self.mod.AnchorError):
            self.mod.load_anchors(path)
        path.write_text(json.dumps([_anchor(1, "q"), _anchor(1, "r")]))
        with self.assertRaises(self.mod.AnchorError):
            self.mod.load_anchors(path)

    def _main(self, answers):
        out = io.StringIO()
        with mock.patch("builtins.input", side_effect=answers), contextlib.redirect_stdout(out):
            code = self.mod.main()
        return code, out.getvalue()

    def test_main_returns_one_when_missing(self):
        src = self.dir / "paper.pdf"
        _make_pdf(src, ["The calibration step is unclear."])
        anchors = self.dir / "paper-review-1-anchors.json"
        anchors.write_text(json.dumps([_anchor(1, "calibration step"), _anchor(2, "absent text")]))
        code, text = self._main([str(src), str(anchors), ""])
        self.assertEqual(code, 1)
        self.assertIn("Locating quotes", text)
        self.assertIn("2", text)
        self.assertTrue((self.dir / "paper-review-1-annotated.pdf").exists())

    def test_main_returns_zero_when_all_placed(self):
        src = self.dir / "paper.pdf"
        _make_pdf(src, ["The calibration step is unclear."])
        anchors = self.dir / "paper-review-1-anchors.json"
        anchors.write_text(json.dumps([_anchor(1, "calibration step")]))
        code, _ = self._main([str(src), str(anchors), ""])
        self.assertEqual(code, 0)


class SkillContractTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.skill = (REVIEWER / "SKILL.md").read_text(encoding="utf-8")
        cls.gate = cls.skill.split("## Annotated manuscript gate", 1)[-1].split("\n## ", 1)[0]

    def test_skill_requires_annotated_pdf_for_every_review_kind(self):
        self.assertIn("## Annotated manuscript gate", self.skill)
        self.assertIn("review-<N>-annotated.pdf", self.skill)
        self.assertIn("scripts/annotate_pdf.py", self.gate)
        self.assertIn("second-round", self.gate)
        self.assertIn("edit", self.gate.lower())

    def test_skill_pins_note_rules(self):
        self.assertIn("36 words", self.gate)
        self.assertIn("without the comment number", self.gate)
        self.assertIn("Highlight", self.gate)
        self.assertIn("never highlight a guess", self.gate.lower())

    def test_skill_keeps_editor_note_out(self):
        self.assertRegex(self.gate.lower(), r"never[^.]*editor note|editor note[^.]*never")

    def test_skill_reports_limitations(self):
        self.assertIn("PyMuPDF", self.gate)
        self.assertIn("not a PDF", self.gate)
        self.assertIn("other four", self.gate)

    def test_skill_delivers_five_files(self):
        self.assertNotIn("all four user-facing files", self.skill)
        self.assertIn("all five user-facing files", self.skill)


if __name__ == "__main__":
    unittest.main()
