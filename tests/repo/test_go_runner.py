import importlib.util
import tempfile
import unittest
from pathlib import Path

RUNNER = Path(__file__).resolve().parents[1] / "go.py"
spec = importlib.util.spec_from_file_location("go_runner", RUNNER)
go_runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(go_runner)


class OverlayTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name).resolve()

    def write(self, relative: str) -> Path:
        path = self.root / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("package text\n", encoding="utf-8")
        return path

    def test_maps_a_test_beside_its_code(self):
        self.write("src/cli/text/text.go")
        test = self.write("tests/cli/text/text_test.go")
        self.assertEqual({str(self.root / "src/cli/text/text_test.go"): str(test)}, go_runner.overlay(self.root))

    def test_rejects_a_test_without_a_program_folder(self):
        self.write("src/cli/text/text.go")
        self.write("tests/cli/gone/gone_test.go")
        with self.assertRaisesRegex(ValueError, "gone_test.go"):
            go_runner.overlay(self.root)

    def test_rejects_a_test_left_in_src(self):
        self.write("src/cli/text/old_test.go")
        with self.assertRaisesRegex(ValueError, "old_test.go"):
            go_runner.overlay(self.root)


if __name__ == "__main__":
    unittest.main()
