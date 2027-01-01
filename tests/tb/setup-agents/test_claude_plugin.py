import json
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
SETUP = ROOT / "src" / "tb" / "setup-agents"
MARKETPLACE = ROOT / ".claude-plugin" / "marketplace.json"
PLUGIN_MANIFEST = SETUP / ".claude-plugin" / "plugin.json"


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


if __name__ == "__main__":
    unittest.main()
