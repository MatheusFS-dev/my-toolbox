"""The subagent settings each setup installs."""

import json
from pathlib import Path
import unittest

from test_routing_contracts import tomllib


REPOSITORY = Path(__file__).resolve().parents[3]
ROOT = REPOSITORY / "src/tb/setup-agents"
GEMINI_MODELS = (
    "Gemini Helium (Low)",
    "Gemini Helium (Medium)",
    "Gemini Helium (High)",
    "Gemini Neon (Medium)",
)


def read(relative):
    return (ROOT / relative).read_text(encoding="utf-8")


class SubagentSettingsTest(unittest.TestCase):
    def test_claude_sets_the_default_subagent_model_and_effort(self):
        env = json.loads(read("claude/configs/settings.json"))["env"]
        self.assertEqual(env["CLAUDE_CODE_SUBAGENT_MODEL"], "sonnet")
        self.assertEqual(env["CLAUDE_CODE_SUBAGENT_EFFORT"], "medium")
        # Forcing the model would stop Claude from picking Opus for a hard review.
        self.assertNotIn("CLAUDE_CODE_SUBAGENT_MODEL_FORCE", env)

    def test_codex_sets_the_default_subagent_model_and_effort(self):
        agents = tomllib.loads(read("codex/configs/config.toml.template"))["agents"]
        self.assertEqual(agents["default_subagent_model"], "gpt-6.2-sol")
        self.assertEqual(agents["default_subagent_reasoning_effort"], "low")

    def test_antigravity_rule_is_the_same_in_global_and_reminder(self):
        rule = read("antigravity/instructions/global.md").split("## Subagents gate", 1)[1]
        reminder = read("antigravity/configs/prompt_reminder.py")
        for name in GEMINI_MODELS:
            self.assertIn(name, rule)
            self.assertIn(name, reminder)
        for text in (rule, reminder):
            self.assertIn("invoke_subagent", text)
            self.assertIn("inherit", text)
            self.assertIn("agent files", text)

    def test_gemini_model_names_stay_in_the_antigravity_setup(self):
        for setup in ("claude", "codex"):
            for path in (ROOT / setup).rglob("*"):
                if path.is_file() and "__pycache__" not in path.parts:
                    content = path.read_bytes()
                    for name in (b"Gemini Helium", b"Gemini Neon"):
                        self.assertNotIn(name, content, str(path))


if __name__ == "__main__":
    unittest.main()
