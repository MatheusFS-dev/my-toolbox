"""Regression tests for the shared Claude and AGY statusline formatter."""

import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest


REPOSITORY = Path(__file__).resolve().parents[3]
REPOSITORY_ROOT = REPOSITORY / "src/tb/setup-agents"
FORMATTER_PATH = REPOSITORY_ROOT / "claude" / "configs" / "statusline.py"

AGY_QUOTA = {
    "3p-5h": {"remaining_fraction": 1, "reset_in_seconds": 0},
    "3p-weekly": {"remaining_fraction": 1, "reset_in_seconds": 0},
    "gemini-5h": {"remaining_fraction": 0.9172247, "reset_in_seconds": 17344},
    "gemini-weekly": {"remaining_fraction": 0.9718062, "reset_in_seconds": 604144},
}


def render_statusline(payload, color=False, cache_file=None):
    """Render one statusline payload with the configured formatter when present.

    Args:
        payload: JSON-serializable statusline data supplied by an agent CLI.
        color: Keep ANSI colors in the output when True, otherwise disable
            them with ``NO_COLOR``.
        cache_file: Rate-limit cache path. A throwaway path is used when None
            so tests never write into the repository.

    Returns:
        str: Formatter output without a trailing newline, or an empty string
        while the formatter is not yet implemented.

    Raises:
        subprocess.CalledProcessError: If an existing formatter exits with an
            error.
    """
    if not FORMATTER_PATH.is_file():
        return ""
    env = dict(os.environ)
    env.pop("NO_COLOR", None)
    if cache_file is None:
        cache_file = os.path.join(tempfile.mkdtemp(), "cache.json")
    env["STATUSLINE_CACHE_FILE"] = str(cache_file)
    if not color:
        env["NO_COLOR"] = "1"
    result = subprocess.run(
        [sys.executable, str(FORMATTER_PATH)],
        input=json.dumps(payload),
        text=True,
        capture_output=True,
        check=True,
        env=env,
    )
    return result.stdout.strip()


class StatuslineFormatterTest(unittest.TestCase):
    """Verify the Codex-style line shared by Claude Code and Antigravity CLI."""

    def test_formats_claude_model_context_and_rate_limits(self):
        """Render Claude's model, effort, context, and remaining rate windows."""
        output = render_statusline(
            {
                "model": {"display_name": "Sonnet"},
                "effort": {"level": "high"},
                "context_window": {"used_percentage": 23.5},
                "rate_limits": {
                    "five_hour": {"used_percentage": 17.3},
                    "seven_day": {"used_percentage": 42.4},
                },
            }
        )

        self.assertEqual(
            output,
            "Sonnet high · Context 24% used · 5h 83% left · weekly 58% left",
        )

    def test_shows_zero_context_before_first_claude_message(self):
        """Show 0% context and skip rate windows Claude has not reported yet."""
        output = render_statusline(
            {
                "model": {"display_name": "Sonnet"},
                "effort": {"level": "low"},
                "context_window": {"used_percentage": None},
            }
        )

        self.assertEqual(output, "Sonnet low · Context 0% used")

    def test_formats_agy_gemini_with_gemini_buckets(self):
        """Use the gemini-* buckets for a Gemini model, not the unused 3p ones."""
        output = render_statusline(
            {
                "model": {
                    "display_name": "Gemini 4 Neon (Medium)",
                    "effort": "medium",
                },
                "context_window": {"used_percentage": 14.24},
                "quota": AGY_QUOTA,
            }
        )

        self.assertEqual(
            output,
            "Gemini 4 Neon medium · Context 14% used · 5h 92% left · weekly 97% left",
        )

    def test_formats_agy_third_party_model_with_3p_buckets(self):
        """Use the 3p-* buckets for a non-Gemini model and keep its suffix."""
        quota = dict(AGY_QUOTA)
        quota["3p-5h"] = {"remaining_fraction": 0.4, "reset_in_seconds": 9000}
        quota["3p-weekly"] = {"remaining_fraction": 0.6, "reset_in_seconds": 500000}
        output = render_statusline(
            {
                "model": {"display_name": "Claude Opus 4.6 (Thinking)"},
                "context_window": {"used_percentage": 0},
                "quota": quota,
            }
        )

        self.assertEqual(
            output,
            "Claude Opus 4.6 (Thinking) · Context 0% used · 5h 40% left · weekly 60% left",
        )

    def test_reuses_cached_claude_rate_limits_before_first_message(self):
        """Show the last known windows until Claude reports fresh ones."""
        with tempfile.TemporaryDirectory() as directory:
            cache_file = Path(directory) / "cache.json"
            future = int(time.time()) + 3600
            render_statusline(
                {
                    "model": {"display_name": "Sonnet"},
                    "rate_limits": {
                        "five_hour": {"used_percentage": 10, "resets_at": future},
                        "seven_day": {"used_percentage": 20, "resets_at": future},
                    },
                },
                cache_file=cache_file,
            )
            output = render_statusline(
                {
                    "model": {"display_name": "Sonnet"},
                    "context_window": {"used_percentage": None},
                },
                cache_file=cache_file,
            )

        self.assertEqual(
            output,
            "Sonnet · Context 0% used · 5h 90% left · weekly 80% left",
        )

    def test_drops_cached_window_after_its_reset_time(self):
        """Ignore cached windows that have already reset."""
        with tempfile.TemporaryDirectory() as directory:
            cache_file = Path(directory) / "cache.json"
            past = int(time.time()) - 60
            cache_file.write_text(
                json.dumps(
                    {
                        "five_hour": {"used_percentage": 10, "resets_at": past},
                        "seven_day": {
                            "used_percentage": 20,
                            "resets_at": int(time.time()) + 3600,
                        },
                    }
                )
            )
            output = render_statusline(
                {"model": {"display_name": "Sonnet"}}, cache_file=cache_file
            )

        self.assertEqual(output, "Sonnet · weekly 80% left")

    def test_applies_codex_palette_when_color_enabled(self):
        """Color the model, context, and limit segments like Codex."""
        output = render_statusline(
            {
                "model": {"display_name": "Sonnet"},
                "effort": {"level": "high"},
                "context_window": {"used_percentage": 10},
                "rate_limits": {
                    "five_hour": {"used_percentage": 20},
                    "seven_day": {"used_percentage": 30},
                },
            },
            color=True,
        )

        self.assertIn("\x1b[", output)
        self.assertIn("Sonnet high", output)
        self.assertIn("Context 10% used", output)
        self.assertIn("5h 80% left", output)
        self.assertIn("weekly 70% left", output)
        self.assertTrue(output.endswith("\x1b[0m"))


if __name__ == "__main__":
    unittest.main()
