import json
import os
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[3]
SETUP = ROOT / "src" / "tb" / "setup-agents"
MARKETPLACE = ROOT / ".claude-plugin" / "marketplace.json"
PLUGIN_MANIFEST = SETUP / ".claude-plugin" / "plugin.json"
sys.path.insert(0, str(SETUP / "claude"))
import claude_skills_plugin  # noqa: E402

ADD = ["plugin", "marketplace", "add", "MatheusFS-dev/my-toolbox"]
INSTALL = ["plugin", "install", "toolbox@my-toolbox", "--scope", "user"]
REFRESH = ["plugin", "marketplace", "update", "my-toolbox"]
UPDATE = ["plugin", "update", "toolbox@my-toolbox"]


def read_json(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


class PluginManifestTest(unittest.TestCase):
    def test_marketplace_points_at_the_setup_folder(self):
        marketplace = read_json(MARKETPLACE)
        self.assertEqual("my-toolbox", marketplace["name"])
        [entry] = marketplace["plugins"]
        self.assertEqual("toolbox", entry["name"])
        self.assertEqual("./src/tb/setup-agents", entry["source"])
        root = ROOT / entry["source"]
        self.assertTrue((root / ".claude-plugin" / "plugin.json").is_file())
        self.assertTrue((root / "skills").is_dir())

    def test_every_push_is_a_new_version(self):
        marketplace = read_json(MARKETPLACE)
        for manifest in (read_json(PLUGIN_MANIFEST), marketplace, *marketplace["plugins"]):
            self.assertNotIn("version", manifest)

    def test_plugin_reads_the_shared_skills(self):
        manifest = read_json(PLUGIN_MANIFEST)
        self.assertEqual("toolbox", manifest["name"])
        self.assertNotIn("skills", manifest)

    def test_the_hooks_come_from_the_plugin(self):
        hooks = SETUP / read_json(PLUGIN_MANIFEST)["hooks"]
        self.assertEqual({"UserPromptSubmit", "PostToolUse"}, set(read_json(hooks)["hooks"]))
        self.assertNotIn("hooks", read_json(SETUP / "claude" / "configs" / "settings.json"))


def entry(plugin: str, enabled: bool = True, scope: str = "user") -> dict:
    return {"id": plugin, "enabled": enabled, "scope": scope}


class EnsurePluginTest(unittest.TestCase):
    def ensure(self, listing, failing=None):
        """Run `ensure_plugin` on a fake CLI and return the commands after the listing."""
        commands = []
        self.output = []

        def run(arguments, **options):
            self.assertEqual("claude-path", arguments[0])
            command = arguments[1:]
            commands.append(command)
            if command == failing:
                return subprocess.CompletedProcess(arguments, 1, "", "network is down")
            text = listing if isinstance(listing, str) else json.dumps(listing)
            return subprocess.CompletedProcess(arguments, 0, text, "")

        self.hooks = claude_skills_plugin.ensure_plugin("claude-path", self.output.append, run)
        listing_command = ["plugin", "list", "--json"]
        self.assertEqual(listing_command, commands[0])
        # After a change, the list is read again to see what the copy provides.
        return [command for command in commands[1:] if command != listing_command]

    def plugin_folder(self, manifest: dict) -> str:
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        target = Path(folder.name) / ".claude-plugin"
        target.mkdir()
        (target / "plugin.json").write_text(json.dumps(manifest), encoding="utf-8")
        return folder.name

    def test_reports_whether_the_kept_copy_has_the_hooks(self):
        for manifest, expected in (({"hooks": "./hooks.json"}, True), ({}, False)):
            with self.subTest(manifest=manifest):
                copy = dict(entry("toolbox@synced"), installPath=self.plugin_folder(manifest))
                self.ensure([copy])
                self.assertIs(expected, self.hooks)
        self.ensure([entry("toolbox@synced")])
        self.assertIs(False, self.hooks)

    def test_a_failed_update_of_an_installed_copy_only_warns(self):
        for failing in (REFRESH, UPDATE):
            with self.subTest(failing=failing):
                self.ensure([entry("toolbox@my-toolbox")], failing)
                self.assertTrue(any("Could not update" in line for line in self.output), self.output)

    def test_a_timed_out_command_does_not_wait_for_its_children(self):
        child = "import subprocess, sys; subprocess.run([sys.executable, '-c', 'import time; time.sleep(30)'])"
        start = time.monotonic()
        with self.assertRaises(subprocess.TimeoutExpired):
            claude_skills_plugin.run_command([sys.executable, "-c", child], timeout=2)
        self.assertLess(time.monotonic() - start, 15)

    def test_installs_when_nothing_is_installed(self):
        self.assertEqual([ADD, REFRESH, INSTALL], self.ensure([]))
        self.assertEqual(["Adding the toolbox plugin to Claude Code..."], self.output)

    def test_updates_its_own_copy(self):
        self.assertEqual([REFRESH, UPDATE], self.ensure([entry("toolbox@my-toolbox")]))

    def test_leaves_the_synced_copy_alone(self):
        self.assertEqual([], self.ensure([entry("toolbox@my-toolbox", False), entry("toolbox@synced")]))
        self.assertEqual([], self.output)

    def test_enables_and_updates_a_disabled_copy(self):
        self.assertEqual(
            [["plugin", "enable", "toolbox@my-toolbox"], REFRESH, UPDATE],
            self.ensure([entry("toolbox@my-toolbox", False)]),
        )

    def test_enables_a_disabled_synced_copy(self):
        self.assertEqual([["plugin", "enable", "toolbox@synced"]], self.ensure([entry("toolbox@synced", False)]))

    def test_a_toolbox_from_another_source_does_not_count(self):
        self.assertEqual([ADD, REFRESH, INSTALL], self.ensure([entry("toolbox@elsewhere")]))

    def test_commands_use_the_folder_that_setup_writes(self):
        seen = []

        def run(arguments, **options):
            seen.append(options["env"].get("CLAUDE_CONFIG_DIR"))
            return subprocess.CompletedProcess(arguments, 0, json.dumps([entry("toolbox@synced")]), "")

        target = Path.home() / ".claude"
        for value in ("somewhere-else", str(target)):
            with mock.patch.dict(os.environ, {"CLAUDE_CONFIG_DIR": value}):
                claude_skills_plugin.ensure_plugin("claude-path", print, run, config_dir=target)

        self.assertEqual([None, str(target)], seen)

    def test_other_plugins_and_project_copies_do_not_count(self):
        listing = [entry("superpowers@synced"), entry("toolbox@my-toolbox", scope="project")]
        self.assertEqual([ADD, REFRESH, INSTALL], self.ensure(listing))

    def test_a_failure_names_both_add_commands(self):
        for listing, failing in (([], ADD), ([], INSTALL), ("not json", None), ({"a": 1}, None)):
            with self.subTest(listing=listing, failing=failing):
                with self.assertRaises(RuntimeError) as caught:
                    self.ensure(listing, failing)
                self.assertIn("claude plugin marketplace add MatheusFS-dev/my-toolbox", str(caught.exception))
                self.assertIn("claude plugin install toolbox@my-toolbox", str(caught.exception))

    def test_a_missing_program_is_a_runtime_error(self):
        def run(arguments, **options):
            raise OSError("not found")

        with self.assertRaisesRegex(RuntimeError, "claude plugin install toolbox@my-toolbox"):
            claude_skills_plugin.ensure_plugin("claude-path", print, run)


if __name__ == "__main__":
    unittest.main()
