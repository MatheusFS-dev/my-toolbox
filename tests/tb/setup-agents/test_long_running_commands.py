"""Contract tests for the long-running commands gate.

The feature and its removal steps are documented in
`docs/documentation/long-running-commands.md`. Delete this file when removing it.
"""

from pathlib import Path
import re
import unittest


REPOSITORY = Path(__file__).resolve().parents[3]
ROOT = REPOSITORY / "src/tb/setup-agents"
HEADING = "## Long-running commands gate"
REMINDER = "long jobs=no polling, follow long-running commands gate."


def read(relative_path: str) -> str:
    """Return one packaged template file as text.

    Args:
        relative_path: Path relative to the template package root.

    Returns:
        str: File contents.
    """
    return (ROOT / relative_path).read_text(encoding="utf-8")


class LongRunningCommandsTest(unittest.TestCase):
    """Keep agents from spending model turns on polling running jobs."""

    def gate(self) -> str:
        """Return only the gate section of the global instructions.

        Returns:
            str: Text between the gate heading and the next section.
        """
        instructions = read("claude/instructions/global.md")
        self.assertEqual(instructions.count(HEADING), 1)
        return instructions.split(HEADING, 1)[1].split("\n## ", 1)[0]

    def test_codex_wait_matches_the_configured_limit(self) -> None:
        """Codex clamps longer waits, so the rule and the limit must agree."""
        limits = re.findall(
            r"^background_terminal_max_timeout = (\d+)$",
            read("codex/configs/config.toml.template"),
            re.MULTILINE,
        )

        self.assertEqual(len(limits), 1)
        self.assertIn(f"`yield_time_ms={limits[0]}`", self.gate())

    def test_codex_wake_command_is_not_detached_with_nohup(self) -> None:
        """Codex kills plain `nohup ... &` children, so the job would be lost."""
        command = re.search(r"```bash\n(.*?)```", self.gate(), re.DOTALL).group(1)

        self.assertIn('codex queue --thread "$CODEX_THREAD_ID"', command)
        self.assertIn("exit $?", command)
        self.assertNotIn("nohup", command)
        self.assertNotRegex(command, r"&\s*$")

    def test_gate_requires_estimated_duration_and_finish_time(self) -> None:
        """Long runs and background tasks must report duration and finish ETA without blocking."""
        gate = self.gate()

        self.assertIn("each background task", gate)
        self.assertIn("estimated duration", gate)
        self.assertIn("estimated local finish time", gate)
        self.assertIn("without blocking execution or asking for confirmation", gate)
        self.assertIn(
            "{task description} should take around 2 hours and finish by 13:38 today.",
            gate,
        )

    def test_every_prompt_reminder_mentions_the_gate(self) -> None:
        """Repeat the rule in each agent hook that reminds per prompt."""
        for path, count in (
            ("claude/configs/settings.json", 1),
            ("codex/configs/config.toml.template", 2),
            ("antigravity/configs/prompt_reminder.py", 1),
        ):
            self.assertEqual(read(path).count(REMINDER), count, path)


if __name__ == "__main__":
    unittest.main()
