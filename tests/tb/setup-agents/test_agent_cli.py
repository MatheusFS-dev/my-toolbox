"""Each setup can find or install its agent."""

import builtins
import importlib.util
import io
import json
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock


REPOSITORY = Path(__file__).resolve().parents[3]
ROOT = REPOSITORY / "src/tb/setup-agents"
HOST = "windows" if sys.platform == "win32" else "linux"
AGENTS = {
    "claude": ("claude", "https://claude.ai/install", "| bash", ".claude/settings.json"),
    "codex": ("codex", "https://chatgpt.com/codex/install", "| CODEX_NON_INTERACTIVE=1 sh", ".codex/config.toml"),
    "antigravity": (
        "agy", "https://antigravity.google/cli/install", "| bash",
        ".gemini/antigravity-cli/settings.json",
    ),
}
sys.path.insert(0, str(ROOT / "claude"))
import claude_skills_plugin  # noqa: E402


def load(agent, name):
    """Load one module from a setup folder by path."""
    file_name = name if name == "agent_cli" else "install_" + HOST
    path = ROOT / agent / (file_name + ".py")
    spec = importlib.util.spec_from_file_location("{}_{}".format(agent, name), path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def load_shared():
    """Load the shared setup script by path."""
    spec = importlib.util.spec_from_file_location("agent_cli_shared", ROOT / "install_agents.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


SHARED = load_shared()


def quiet_output():
    """Return a terminal output that writes to memory."""
    return SHARED.TerminalOutput("setup-agents", io.StringIO(), color=False)


class FakeRun:
    """Record commands and play the vendor installer."""

    def __init__(self, install_code=0):
        self.calls = []
        self.install_code = install_code
        self.binary = None

    def __call__(self, arguments):
        self.calls.append(list(arguments))
        if not self.install_code:
            self.binary.parent.mkdir(parents=True, exist_ok=True)
            self.binary.write_text("fake", encoding="utf-8")
            self.binary.chmod(0o755)
        return self.install_code


class AgentCliTest(unittest.TestCase):
    """Drive the three agent_cli modules with a fake command runner."""

    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.output = []

    def build(self, agent, run, home=None):
        home = home or self.root / agent
        home.mkdir(exist_ok=True)
        environ = {"PATH": "", "LOCALAPPDATA": str(home / "local"), "USERPROFILE": str(home)}
        cli = load(agent, "agent_cli").AgentCli(str(home), HOST, environ=environ, run=run)
        executable = AGENTS[agent][0] + (".exe" if HOST == "windows" else "")
        if HOST == "linux" or agent == "claude":
            run.binary = home / ".local" / "bin" / executable
        elif agent == "codex":
            run.binary = home / "local" / "Programs" / "OpenAI" / "Codex" / "bin" / executable
        else:
            run.binary = home / "local" / "agy" / "bin" / executable
        return cli, home

    def test_missing_agent_runs_official_command_after_yes(self):
        for agent, (_, url, shell, _) in AGENTS.items():
            with self.subTest(agent=agent):
                run = FakeRun()
                cli, _ = self.build(agent, run)
                path = cli.ensure_installed(lambda question, default: default, self.output.append)
                self.assertEqual(Path(path), run.binary)
                command = " ".join(run.calls[0])
                self.assertIn(url, command)
                if HOST == "linux":
                    self.assertEqual(run.calls[0][:4], ["bash", "-o", "pipefail", "-c"])
                    self.assertTrue(run.calls[0][4].endswith(shell), command)
                else:
                    self.assertIn("| iex", command)

    def test_find_uses_install_folder_when_path_lacks_agent(self):
        for agent in AGENTS:
            with self.subTest(agent=agent):
                run = FakeRun()
                cli, _ = self.build(agent, run)
                self.assertEqual(cli.find(), "")
                run(["installer"])
                self.assertEqual(Path(cli.find()), run.binary)

    def test_windows_finds_an_npm_shim_on_path(self):
        for agent, values in AGENTS.items():
            with self.subTest(agent=agent):
                folder = self.root / ("npm-" + agent)
                folder.mkdir()
                shim = folder / (values[0] + ".cmd")
                shim.write_text("fake", encoding="utf-8")
                cli = load(agent, "agent_cli").AgentCli(
                    str(self.root), "windows", environ={"PATH": str(folder)}, run=FakeRun()
                )
                self.assertEqual(Path(cli.find()), shim)

    def replace_existing(self, agent, relative, existing):
        home = self.root / agent
        (home / relative).parent.mkdir(parents=True)
        (home / relative).write_text(existing, encoding="utf-8")
        installer = load(agent, "install_" + agent)
        _, write = installer.prepare(ROOT / agent, home, self.output.append)
        write()
        return (home / relative).read_text(encoding="utf-8")

    def test_claude_rerun_keeps_plugins_enabled(self):
        existing = {"enabledPlugins": {"superpowers@claude-plugins-official": True},
                    "extraKnownMarketplaces": {"mine": {"source": "x"}}, "model": "old"}
        written = json.loads(self.replace_existing("claude", ".claude/settings.json", json.dumps(existing)))
        self.assertEqual(written["enabledPlugins"], existing["enabledPlugins"])
        self.assertEqual(written["extraKnownMarketplaces"], existing["extraKnownMarketplaces"])
        self.assertNotEqual(written.get("model"), "old")

    def test_codex_rerun_keeps_plugin_tables(self):
        added = '[plugins."superpowers@openai-curated-remote"]'
        template = '[plugins."superpowers@openai-curated"]'
        existing = ('model = "old"\n\n' + added + "\nenabled = true\n\n" + template
                    + "\nenabled = false\n\n[marketplaces.mine]\nsource = \"x\"\n\n[tui]\nold = 1\n")
        written = self.replace_existing("codex", ".codex/config.toml", existing)
        for header in (added, template, "[marketplaces.mine]"):
            self.assertEqual(written.count(header), 1, header)
        self.assertNotIn("old = 1", written)
        self.assertNotIn('model = "old"', written)

    def test_codex_install_never_waits_for_an_answer(self):
        # Its installer ends with "Start Codex now?" on the terminal.
        run = FakeRun()
        cli, _ = self.build("codex", run)
        cli.ensure_installed(lambda question, default: True, self.output.append)
        command = " ".join(run.calls[0])
        self.assertIn("CODEX_NON_INTERACTIVE", command)
        self.assertNotIn("CODEX_NON_INTERACTIVE", cli.install_command())

    def install(self, agent, run, answers=""):
        cli, home = self.build(agent, run)
        replies = iter(answers)
        with mock.patch.object(builtins, "input", lambda prompt="": next(replies, "")):
            result = SHARED.setup_agents(
                [agent], home, quiet_output(), HOST, {agent: cli}
            )
        return result, home

    def test_declined_agent_install_still_writes_configuration(self):
        for agent, values in AGENTS.items():
            with self.subTest(agent=agent):
                run = FakeRun()
                installed, home = self.install(agent, run, answers="n")
                self.assertTrue(installed)
                self.assertTrue((home / values[3]).is_file())
                self.assertEqual(run.calls, [])

    def test_failed_agent_install_raises_before_any_write(self):
        for agent, values in AGENTS.items():
            with self.subTest(agent=agent):
                with self.assertRaisesRegex(RuntimeError, "install"):
                    self.install(agent, FakeRun(install_code=22))
                self.assertFalse((self.root / agent / values[3]).exists())

    def test_installed_agent_runs_no_command_and_asks_nothing(self):
        for agent in AGENTS:
            with self.subTest(agent=agent):
                del self.output[:]
                run = FakeRun()
                cli, home = self.build(agent, run)
                run(["installer"])
                del run.calls[:]
                questions = []
                # The fake `claude` is not a program, so the plugin step is faked too.
                with mock.patch.object(builtins, "input", lambda prompt="": questions.append(prompt) or ""), \
                        mock.patch.object(claude_skills_plugin, "ensure_plugin", lambda *arguments, **options: None):
                    SHARED.setup_agents([agent], home, quiet_output(), HOST, {agent: cli})
                # Superpowers has its own toolbox command.
                self.assertEqual((run.calls, questions), ([], []))


if __name__ == "__main__":
    unittest.main()
