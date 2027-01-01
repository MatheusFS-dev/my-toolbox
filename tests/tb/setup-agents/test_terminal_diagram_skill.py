"""Contract and behavior tests for the terminal-diagram skill."""

import importlib.util
from pathlib import Path
import subprocess
import sys
import unittest


REPOSITORY = Path(__file__).resolve().parents[3]
ROOT = REPOSITORY / "src/tb/setup-agents"
SKILL_DIR = ROOT / "skills" / "terminal-diagram"
SCRIPT = SKILL_DIR / "scripts" / "render.py"
DEBRIEFER = ROOT / "skills" / "debriefer" / "SKILL.md"

ARROW_RIGHT = "►"
ARROW_DOWN = "▼"


def load_renderer():
    """Import the renderer script as a module.

    Returns:
        module: Loaded `render.py` exposing `render` and `DiagramError`.
    """
    spec = importlib.util.spec_from_file_location("terminal_diagram_render", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


def display_width(line: str) -> int:
    """Return the terminal cell width of one output line.

    Args:
        line: Text that may contain wide East Asian characters.

    Returns:
        Number of terminal cells the line occupies.
    """
    import unicodedata

    return sum(2 if unicodedata.east_asian_width(ch) in ("W", "F") else 1 for ch in line)


class RendererBehaviorTest(unittest.TestCase):
    """Render Mermaid flowcharts into one terminal-safe box-art theme."""

    @classmethod
    def setUpClass(cls) -> None:
        """Load the renderer once for every behavior test."""
        cls.module = load_renderer()

    def render(self, source: str, width: int = 76) -> str:
        """Render one diagram through the public API.

        Args:
            source: Mermaid flowchart source.
            width: Maximum output width in terminal cells.

        Returns:
            Rendered diagram text.
        """
        return self.module.render(source, width=width)

    def assertLabelsIntact(self, output: str, labels) -> None:
        """Require every node label to survive as contiguous text.

        Args:
            output: Rendered diagram.
            labels: Node labels that must appear on one output line.
        """
        for label in labels:
            self.assertTrue(
                any(label in line for line in output.splitlines()),
                "missing label {0!r} in:\n{1}".format(label, output),
            )

    def test_short_chain_stays_horizontal_and_three_rows_tall(self) -> None:
        """Keep a chain that fits the width in one row of boxes."""
        out = self.render(
            "flowchart LR\n  A[Raw signal] --> B[Remove noise] --> C[Find peaks]"
        )

        self.assertEqual(len(out.splitlines()), 3)
        self.assertEqual(out.count(ARROW_RIGHT), 2)
        self.assertLabelsIntact(out, ["Raw signal", "Remove noise", "Find peaks"])

    def test_long_chain_turns_vertical_to_fit_the_width(self) -> None:
        """Switch to top-down when a horizontal chain would overflow."""
        labels = [
            "Capture raw signal",
            "Remove baseline noise",
            "Find the peaks",
            "Count the beats",
            "Compute heart rate",
            "Compare with limits",
            "Raise an alert",
        ]
        source = "flowchart LR\n" + " --> ".join(
            "N{0}[{1}]".format(i, name) for i, name in enumerate(labels)
        )

        out = self.render(source, width=60)

        self.assertLessEqual(max(display_width(line) for line in out.splitlines()), 60)
        self.assertEqual(out.count(ARROW_DOWN), 6)
        self.assertLabelsIntact(out, labels)

    def test_branch_with_edge_labels_keeps_decision_and_labels(self) -> None:
        """Draw a decision as a double-line box and keep both edge labels."""
        out = self.render(
            "flowchart LR\n"
            "  Q{Is it noisy?} -->|Yes| F[Filter it]\n"
            "  Q -->|No| K[Keep it]\n"
            "  F --> D[Detect peaks]\n"
            "  K --> D\n"
        )

        self.assertIn("╔", out)
        self.assertLabelsIntact(
            out, ["Is it noisy?", "Filter it", "Keep it", "Detect peaks", "Yes", "No"]
        )
        self.assertEqual(out.count(ARROW_RIGHT), 3)

    def test_top_down_branch_keeps_edge_labels(self) -> None:
        """Place labels beside the vertical lines of a top-down branch."""
        out = self.render(
            "flowchart TD\n"
            "  Q{Cache hit?} -->|Yes| A[Return value]\n"
            "  Q -->|No| B[Query database]\n",
            width=60,
        )

        self.assertLabelsIntact(out, ["Cache hit?", "Return value", "Query database", "Yes", "No"])
        self.assertEqual(out.count(ARROW_DOWN), 2)

    def test_edge_skipping_a_layer_does_not_cross_boxes(self) -> None:
        """Route a long edge around intermediate boxes."""
        out = self.render(
            "flowchart LR\n  A[Start] --> B[Middle] --> C[End]\n  A --> C\n"
        )

        self.assertLabelsIntact(out, ["Start", "Middle", "End"])
        self.assertEqual(out.count(ARROW_RIGHT), 2)

    def test_cycle_is_reported_as_a_loop_back_note(self) -> None:
        """Keep the diagram acyclic and describe the loop below it."""
        out = self.render(
            "flowchart LR\n  A[Draft] --> B[Review] --> C[Revise]\n  C -->|again| A\n"
        )

        self.assertEqual(out.count(ARROW_RIGHT), 2)
        self.assertIn("Loop back", out)
        self.assertIn("again", out)

    def test_one_line_header_with_semicolons_parses(self) -> None:
        """Accept the compact `graph LR; A-->B-->C` form."""
        out = self.render("graph LR; A-->B-->C")

        self.assertEqual(out.count(ARROW_RIGHT), 2)
        self.assertLabelsIntact(out, ["A", "B", "C"])

    def test_ampersand_groups_fan_out_and_fan_in(self) -> None:
        """Expand `A & B --> C` into one edge per pair."""
        out = self.render("flowchart LR\n  A[One] & B[Two] --> C[Three]")

        self.assertLabelsIntact(out, ["One", "Two", "Three"])
        self.assertGreaterEqual(out.count(ARROW_RIGHT), 1)

    def test_styling_subgraph_and_comment_lines_are_ignored(self) -> None:
        """Ignore lines that only affect Mermaid styling or grouping."""
        out = self.render(
            "%% a comment\n"
            "flowchart LR\n"
            "  subgraph Training\n"
            "    A[Load data] --> B[Fit model]\n"
            "  end\n"
            "  classDef hot fill:#f00\n"
            "  style A fill:#fff\n"
        )

        self.assertEqual(out.count(ARROW_RIGHT), 1)
        self.assertLabelsIntact(out, ["Load data", "Fit model"])

    def test_quoted_labels_may_hold_brackets_and_dashed_edges_render(self) -> None:
        """Keep brackets inside quoted labels and draw dashed edges."""
        out = self.render(
            'flowchart LR\n  A["clip(r, 1-e)"] -.-> B["x [B,T,V]"]'
        )

        self.assertLabelsIntact(out, ["clip(r, 1-e)", "x [B,T,V]"])
        self.assertIn("┄", out)

    def test_wide_characters_do_not_break_alignment(self) -> None:
        """Count East Asian wide characters as two cells."""
        out = self.render("flowchart LR\n  A[信号] --> B[Filter]")

        widths = {display_width(line) for line in out.splitlines()}
        self.assertEqual(len(widths), 1, out)

    def test_output_is_plain_text_without_trailing_spaces(self) -> None:
        """Emit no color codes and no trailing whitespace."""
        out = self.render("flowchart LR\n  A[One] --> B[Two]\n  A --> C[Three]")

        self.assertNotIn("\x1b", out)
        for line in out.splitlines():
            self.assertEqual(line, line.rstrip())

    def test_rendering_is_deterministic(self) -> None:
        """Return identical text for identical input."""
        source = "flowchart LR\n  A --> B\n  A --> C\n  B --> D\n  C --> D"

        self.assertEqual(self.render(source), self.render(source))

    def test_unsupported_diagram_type_raises(self) -> None:
        """Reject diagram types the renderer cannot draw."""
        with self.assertRaises(self.module.DiagramError):
            self.render("sequenceDiagram\n  A->>B: hi")

    def test_cli_exit_code_two_for_unsupported_input(self) -> None:
        """Signal unsupported input with exit code 2 and a stderr message."""
        result = subprocess.run(
            [sys.executable, "-I", str(SCRIPT)],
            input="sequenceDiagram\n  A->>B: hi\n",
            capture_output=True,
            encoding="utf-8",
        )

        self.assertEqual(result.returncode, 2)
        self.assertEqual(result.stdout, "")
        self.assertIn("flowchart", result.stderr)

    def test_cli_reads_stdin_and_honors_width(self) -> None:
        """Render stdin through the command line with a width limit."""
        result = subprocess.run(
            [sys.executable, "-I", str(SCRIPT), "--width", "40"],
            input="flowchart LR\n  A[Capture signal] --> B[Remove noise] --> C[Find peaks]\n",
            capture_output=True,
            encoding="utf-8",
        )

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertLessEqual(
            max(display_width(line) for line in result.stdout.splitlines()), 40
        )


class SkillContractTest(unittest.TestCase):
    """Keep the skill standalone and wired into the debriefer."""

    def test_skill_frontmatter_names_trigger_conditions_only(self) -> None:
        """Require a trigger-only description that mentions terminal chat."""
        text = (SKILL_DIR / "SKILL.md").read_text(encoding="utf-8")
        head, _, _ = text[4:].partition("\n---")
        fields = dict(
            line.split(": ", 1) for line in head.splitlines() if ": " in line
        )

        self.assertEqual(fields["name"], "terminal-diagram")
        self.assertTrue(fields["description"].startswith("Use when"))
        self.assertIn("terminal", fields["description"].lower())
        self.assertLessEqual(len(fields["description"]), 1024)

    def test_skill_tells_agents_to_paste_output_in_a_text_fence(self) -> None:
        """Require a verbatim text fence and the unsupported-input recovery."""
        text = " ".join(
            (SKILL_DIR / "SKILL.md").read_text(encoding="utf-8").lower().split()
        )

        self.assertIn("render.py", text)
        self.assertIn("```text", text)
        self.assertIn("exit code 2", text)
        self.assertIn("never include the mermaid source", text)

    def test_skill_example_matches_the_real_renderer_output(self) -> None:
        """Keep the documented example identical to what the script prints."""
        text = (SKILL_DIR / "SKILL.md").read_text(encoding="utf-8")
        fenced = text.split("```text\n", 1)[1].split("\n```", 1)[0]
        module = load_renderer()
        actual = module.render(
            "flowchart LR\n  A[Raw signal] --> B[Remove noise] --> C[Find peaks]"
        )

        self.assertEqual(fenced, actual)

    def test_skill_has_no_external_runtime_dependency(self) -> None:
        """Keep the renderer importable with the standard library only."""
        source = SCRIPT.read_text(encoding="utf-8")

        for banned in ("import numpy", "import requests", "subprocess", "npm "):
            self.assertNotIn(banned, source)

    def test_debriefer_routes_chat_diagrams_through_the_skill(self) -> None:
        """Send terminal chat diagrams to the skill and keep Mermaid for files."""
        text = DEBRIEFER.read_text(encoding="utf-8").lower()

        self.assertIn("terminal-diagram", text)
        self.assertIn("saved report", text)
        self.assertIn("mermaid", text)


if __name__ == "__main__":
    unittest.main()
