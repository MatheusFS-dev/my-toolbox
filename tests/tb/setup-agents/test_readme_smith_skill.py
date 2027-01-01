"""Contract and behavior tests for the readme-smith skill and its images."""

import contextlib
import importlib.util
import io
import json
import os
from pathlib import Path
import re
import sys
import tempfile
import unittest
import xml.etree.ElementTree as ElementTree


REPOSITORY = Path(__file__).resolve().parents[3]
ROOT = REPOSITORY / "src/tb/setup-agents"
SKILL_DIR = ROOT / "skills" / "readme-smith"
SCRIPT = SKILL_DIR / "scripts" / "build_assets.py"
TEMPLATE = SKILL_DIR / "template" / "README.md"
TEMPLATE_ASSETS = SKILL_DIR / "template" / "docs" / "assets"
SVG = "{http://www.w3.org/2000/svg}"


def load_builder():
    """Import the image builder as a module.

    Returns:
        module: Loaded `build_assets.py`.
    """
    spec = importlib.util.spec_from_file_location("readme_smith_build_assets", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


def relative_luminance(color: str) -> float:
    """Return the WCAG relative luminance of a hex color.

    Args:
        color: Color such as `#4493F8`.

    Returns:
        Luminance from 0 to 1.
    """
    channels = [int(color[i : i + 2], 16) / 255 for i in (1, 3, 5)]
    red, green, blue = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in channels]
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue


def contrast(first: str, second: str) -> float:
    """Return the WCAG contrast ratio between two hex colors.

    Args:
        first: First color.
        second: Second color.

    Returns:
        Ratio from 1 to 21.
    """
    lighter, darker = sorted((relative_luminance(first), relative_luminance(second)), reverse=True)
    return (lighter + 0.05) / (darker + 0.05)


class TemplateImageTest(unittest.TestCase):
    """Keep every shipped image safe to serve from a GitHub repository."""

    def test_images_are_transparent_static_safe_and_self_contained(self) -> None:
        """Reject backgrounds, scripts, external requests and missing motion opt-out."""
        images = sorted(TEMPLATE_ASSETS.rglob("*.svg"))
        self.assertGreater(len(images), 0)
        for image in images:
            with self.subTest(image=image.name):
                source = image.read_text(encoding="utf-8")
                root = ElementTree.fromstring(source)
                _, _, width, height = root.get("viewBox").split()
                for shape in root.iter(f"{SVG}rect"):
                    self.assertNotEqual((shape.get("width"), shape.get("height")), (width, height))
                self.assertTrue(root.get("aria-label"))
                self.assertIn("prefers-reduced-motion", source)
                self.assertNotIn("<script", source)
                self.assertNotRegex(source, r'(?:href|src)="(?!#|data:image/)')
                self.assertNotRegex(source, r"url\((?!#)|@import")

    def test_page_colors_are_readable_on_every_github_theme(self) -> None:
        """Hold the large-text minimum on dark, high contrast, dimmed and light pages."""
        builder = load_builder()
        colors = {name: value for name, value in vars(builder).items() if name.startswith("PAGE_")}
        self.assertGreater(len(colors), 0)
        for name, color in colors.items():
            for page in ("#0D1117", "#010409", "#212830", "#FFFFFF"):
                with self.subTest(color=name, page=page):
                    self.assertGreaterEqual(contrast(color, page), 3)


class BuilderTest(unittest.TestCase):
    """Build project images from one content file."""

    @classmethod
    def setUpClass(cls) -> None:
        """Load the builder and the template content once."""
        cls.builder = load_builder()
        cls.content = json.loads((TEMPLATE_ASSETS / "content.json").read_text(encoding="utf-8"))

    def build(self, content: dict) -> dict:
        """Build one content dictionary in a temporary folder.

        Args:
            content: Content file as a dictionary.

        Returns:
            Written images, keyed by relative path.
        """
        with tempfile.TemporaryDirectory() as folder:
            with contextlib.redirect_stdout(io.StringIO()):
                self.builder.build(content, Path(folder))
            return {
                path.relative_to(folder).as_posix(): path.read_text(encoding="utf-8")
                for path in Path(folder).rglob("*.svg")
            }

    def test_template_images_match_their_content_file(self) -> None:
        """Keep the shipped images in step with the builder, without the network."""
        offline = {key: value for key, value in self.content.items() if key != "people"}
        for name, source in self.build(offline).items():
            with self.subTest(image=name):
                self.assertEqual(source, (TEMPLATE_ASSETS / name).read_text(encoding="utf-8"))

    def test_builds_only_the_requested_sections(self) -> None:
        """Leave out every image that the content file does not ask for."""
        self.assertEqual(set(self.build({"hero": self.content["hero"]})), {"hero.svg"})

    def test_person_without_avatar_gets_escaped_initials(self) -> None:
        """Draw initials and escape names that contain markup characters."""
        images = self.build({"people": [{"login": "octo-cat", "name": "Ada <Byron>"}]})
        self.assertIn("Ada &lt;Byron&gt;", images["people/octo-cat.svg"])

    def test_every_title_line_is_centered(self) -> None:
        """Center the solid letters, whatever blank space the glyphs carry."""
        for title in (["MY TOOLBOX"], ["PROJECT TITLE"], ["J"], ["JIT", "A LONGER ONE"]):
            hero = {"title": title, "welcome": "Hi", "tagline": "Hi"}
            source = self.build({"hero": hero})["hero.svg"]
            rows = {}
            for x, y, width in re.findall(r'class="c d\d+" d="M([\d.]+) ([\d.]+)h([\d.]+)', source):
                rows.setdefault(float(y), []).append((float(x), float(x) + float(width)))
            tops = sorted(rows)
            size = len(tops) // len(title)
            for number, line in enumerate(title):
                cells = [cell for top in tops[number * size : (number + 1) * size] for cell in rows[top]]
                middle = (min(start for start, _ in cells) + max(end for _, end in cells)) / 2
                with self.subTest(line=line):
                    self.assertAlmostEqual(middle, 600, delta=0.5)

    def test_missing_content_names_the_new_folder(self) -> None:
        """Point a project that still uses the old folder to the new one."""
        with tempfile.TemporaryDirectory() as folder:
            old = Path(folder) / "assets" / "readme" / "content.json"
            old.parent.mkdir(parents=True)
            old.write_text("{}", encoding="utf-8")
            previous = os.getcwd()
            os.chdir(folder)
            try:
                with self.assertRaises(SystemExit) as raised:
                    self.builder.main()
            finally:
                os.chdir(previous)
            self.assertIn("docs/assets/content.json not found", str(raised.exception))
            self.assertEqual(old.read_text(encoding="utf-8"), "{}")

    def test_rejects_content_that_cannot_be_drawn(self) -> None:
        """Explain unsupported content instead of drawing a broken image."""
        step = {"verb": "Run", "rest": "it", "command": "x" * 200}
        cases = {
            "unknown section": {"references": []},
            "unsupported character": {"hero": {"title": ["AÇÃO"], "welcome": "Hi", "tagline": "Hi"}},
            "unknown icon": {"flow": [{"icon": "nope", "title": "A", "lines": ["b", "c"]}]},
            "long command": {"steps": {"run": [step]}},
            "unsafe image name": {"steps": {"../run": [step]}},
            "foreign avatar": {"people": [{"login": "a", "name": "A", "avatar": "https://example.com/a.png"}]},
            "missing field": {"hero": {"title": ["OK"]}},
        }
        for name, content in cases.items():
            with self.subTest(case=name), self.assertRaises(self.builder.ContentError):
                self.build(content)


class TemplateReadmeTest(unittest.TestCase):
    """Keep the template README aligned with the rules of the skill."""

    @classmethod
    def setUpClass(cls) -> None:
        """Read the template and the skill once."""
        cls.template = TEMPLATE.read_text(encoding="utf-8")
        cls.skill = (SKILL_DIR / "SKILL.md").read_text(encoding="utf-8")

    def test_every_local_image_exists(self) -> None:
        """Resolve each image path from the template folder."""
        images = re.findall(r'src="(docs/assets/[^"]+)"', self.template)
        self.assertGreater(len(images), 0)
        for image in images:
            self.assertTrue((TEMPLATE.parent / image).is_file(), image)

    def test_no_banner_service_or_references_section_remains(self) -> None:
        """Drop the external banner sites and the optional References section."""
        for text in (self.template, self.skill):
            for service in ("capsule-render", "readme-typing-svg", "patorjk"):
                self.assertNotIn(service, text)
        self.assertNotIn("References", self.template)

    def test_badges_depend_on_repository_visibility(self) -> None:
        """Leave the badge row out of private repositories by default."""
        rule = " ".join(self.skill.split())
        self.assertIn("gh repo view --json visibility", rule)
        self.assertIn("When it is private or internal, leave the badge row out unless the user asks for it", rule)

    def test_animated_commands_are_also_written_in_markdown(self) -> None:
        """Keep every command that an image types available as copyable text."""
        content = json.loads((TEMPLATE_ASSETS / "content.json").read_text(encoding="utf-8"))
        for command in (step["command"] for step in content["steps"]["run"]):
            self.assertIn(command, self.template)


if __name__ == "__main__":
    unittest.main()
