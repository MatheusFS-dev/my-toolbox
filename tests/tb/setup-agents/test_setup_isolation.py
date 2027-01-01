"""Each agent setup works from its own folder plus the shared skills folder."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


REPOSITORY = Path(__file__).resolve().parents[3]
ROOT = REPOSITORY / "src/tb/setup-agents"
SETUPS = ("codex", "claude", "antigravity")
INSTALLED = {
    "codex": (".codex/config.toml", ".codex/skills"),
    "claude": (".claude/CLAUDE.md", ".claude/settings.json"),
    "antigravity": (
        ".gemini/GEMINI.md",
        ".gemini/antigravity-cli/settings.json",
        ".gemini/antigravity-cli/skills",
    ),
}


class SetupIsolationTest(unittest.TestCase):
    """Copy one setup folder and the shared skills elsewhere and use nothing else."""

    def test_each_setup_installs_with_only_the_shared_skills(self) -> None:
        skills = sorted(path.name for path in (ROOT / "skills").iterdir())
        self.assertEqual(len(skills), 10)
        for setup in SETUPS:
            with self.subTest(setup=setup), tempfile.TemporaryDirectory() as temporary:
                template = Path(temporary) / "tb" / "setup-agents"
                shutil.copytree(ROOT / setup, template / setup)
                shutil.copytree(ROOT / "skills", template / "skills")
                shutil.copy(ROOT / "install_agents.py", template)
                shutil.copytree(REPOSITORY / "src/shared/python", Path(temporary) / "shared" / "python")
                home = Path(temporary) / "home"
                home.mkdir()
                # No PATH and an empty profile: the agent cannot be found, so the
                # installer offers it and the "n" answer declines the download.
                environment = dict(os.environ, HOME=str(home), USERPROFILE=str(home),
                                   LOCALAPPDATA=str(home), PATH="")
                script = template / "install_agents.py"
                result = subprocess.run(
                    [sys.executable, str(script), setup], input="n\n", text=True,
                    capture_output=True, env=environment, cwd=temporary, timeout=30,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                for relative in INSTALLED[setup]:
                    self.assertTrue((home / relative).exists(), relative)
                if setup == "claude":  # its skills come from the plugin
                    self.assertFalse((home / ".claude/skills").exists())
                    continue
                installed = home / INSTALLED[setup][-1]
                self.assertEqual(sorted(path.name for path in installed.iterdir()), skills)

    def test_no_python2_files_remain(self) -> None:
        self.assertEqual(sorted(str(path) for path in ROOT.rglob("python2")), [])
        self.assertEqual(sorted(str(path) for path in ROOT.rglob("requirements.txt")), [])
        for path in ROOT.rglob("*.py"):
            if "_vendor" not in path.parts and "skills" not in path.parts:
                self.assertNotRegex(path.read_text(encoding="utf-8"), r"Python 2|raw_input", str(path))

    def test_skills_are_stored_once(self) -> None:
        self.assertTrue((ROOT / "skills").is_dir())
        for setup in SETUPS:
            self.assertFalse((ROOT / setup / "skills").exists(), setup)

    def test_the_setups_share_their_instructions(self) -> None:
        # Codex holds the shared text. Each of these adds one rule of its own after it.
        own_rules = {"claude": b"## Reviewer gate", "antigravity": b"## Subagents gate"}
        shared = (ROOT / "codex/instructions/global.md").read_bytes().rstrip()
        for setup in SETUPS:
            own = (ROOT / setup / "instructions/global.md").read_bytes()
            self.assertTrue(own.startswith(shared), setup)
            if setup in own_rules:
                self.assertTrue(own[len(shared):].lstrip().startswith(own_rules[setup]), setup)
            else:
                self.assertEqual(own.rstrip(), shared, setup)

    def test_only_claude_restricts_fable_as_a_reviewer(self) -> None:
        rule = "Never use Fable as a reviewer unless the user explicitly requests it."
        for setup in SETUPS:
            text = (ROOT / setup / "instructions/global.md").read_text(encoding="utf-8")
            self.assertEqual(text.count(rule), 1 if setup == "claude" else 0, setup)

    def test_agents_md_lists_every_agent_only_rule(self) -> None:
        agents_md = (REPOSITORY / "AGENTS.md").read_text(encoding="utf-8")
        section = agents_md.split("## Agent setups sync", 1)[1].split("\n## ", 1)[0]
        shared = (ROOT / "codex/instructions/global.md").read_text(encoding="utf-8")
        for setup in SETUPS:
            own = (ROOT / setup / "instructions/global.md").read_text(encoding="utf-8")
            for line in own[len(shared.rstrip()):].splitlines():
                if line.startswith("## "):
                    self.assertIn("`{}`".format(line), section, setup)

    def test_setup_sources_do_not_name_sibling_folders(self) -> None:
        for setup in SETUPS:
            siblings = [name for name in SETUPS if name != setup]
            files = [
                path for path in (ROOT / setup).rglob("*")
                if path.is_file() and path.suffix in (".py", ".json", ".toml", ".template", ".txt")
            ]
            self.assertTrue(files, setup)
            for path in files:
                text = path.read_text(encoding="utf-8")
                for sibling in siblings:
                    for reference in ("setup-" + sibling, "setup-agents/" + sibling, "../" + sibling):
                        self.assertNotIn(reference, text, str(path))


if __name__ == "__main__":
    unittest.main()
