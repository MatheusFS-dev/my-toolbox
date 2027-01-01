import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
WEB = ROOT / "src" / "agents-web"
SKILLS = ROOT / "src" / "tb" / "setup-agents" / "skills"
SHARED = ("FACTS AND SOURCES", "QUESTIONS AND CORRECTIONS", "FORMAT")


def sections(name: str) -> dict:
    """Map each all-capitals section title of a web file to its body, in order."""
    text = (WEB / name).read_text(encoding="utf-8")
    parts = re.split(r"^([A-Z][A-Z ]+)\n", text, flags=re.MULTILINE)
    return {title: body.strip() for title, body in zip(parts[1::2], parts[2::2])}


class AgentsWebTest(unittest.TestCase):
    def test_chatgpt_fits_its_limit(self):
        self.assertLessEqual(len((WEB / "chatgpt.md").read_text(encoding="utf-8")), 5000)

    def test_gemini_has_the_chatgpt_text(self):
        self.assertEqual((WEB / "chatgpt.md").read_bytes(), (WEB / "gemini.md").read_bytes())

    def test_shared_sections_are_equal(self):
        claude = sections("claude.md")
        chatgpt = sections("chatgpt.md")
        for title in SHARED:
            with self.subTest(section=title):
                self.assertEqual(chatgpt[title], claude[title])

    def test_sections_of_each_file(self):
        self.assertEqual(["ANSWER", "EXPLAIN", *SHARED], list(sections("chatgpt.md")))
        self.assertEqual(["SKILLS", *SHARED], list(sections("claude.md")))

    def test_claude_names_only_real_skills(self):
        named = set(re.findall(r"`([^`]+)`", sections("claude.md")["SKILLS"]))
        folders = {path.name for path in SKILLS.iterdir() if path.is_dir()}
        self.assertEqual(set(), named - folders)
        self.assertEqual({"terminal-diagram"}, folders - named)

    def test_agents_md_says_when_to_update(self):
        text = (ROOT / "AGENTS.md").read_text(encoding="utf-8")
        section = text.partition("## Agents web\n")[2].partition("\n## ")[0]
        for name in ("src/agents-web/", "claude.md", "chatgpt.md", "gemini.md", "global.md", "debriefer", "5,000"):
            with self.subTest(name=name):
                self.assertIn(name, section)


if __name__ == "__main__":
    unittest.main()
