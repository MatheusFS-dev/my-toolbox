"""Run go on the program with the tests of tests/ placed beside their code.

Usage: python tests/go.py [go arguments], for example
`python tests/go.py test ./src/tb/macros`. The default is `test ./...`.
"""

import json
import subprocess
import sys
import tempfile
from pathlib import Path


def overlay(root: Path) -> dict[str, str]:
    """Map each Go test of tests/ to the place in src/ where go compiles it.

    Args:
        root: Repository root.

    Returns:
        The absolute path in src/ of each test, mapped to its path in tests/.

    Raises:
        ValueError: A test has no program folder, or a test is still in src/.
    """
    left = sorted((root / "src").rglob("*_test.go"))
    if left:
        raise ValueError(f"Move this test to tests/: {left[0].relative_to(root).as_posix()}")
    replace = {}
    for test in sorted((root / "tests").rglob("*_test.go")):
        target = root / "src" / test.relative_to(root / "tests")
        if not target.parent.is_dir():
            raise ValueError(f"No program folder in src/ for {test.relative_to(root).as_posix()}")
        replace[str(target)] = str(test)
    return replace


def main() -> int:
    """Run go with the overlay and return its exit code."""
    root = Path(__file__).resolve().parents[1]
    arguments = sys.argv[1:] or ["test", "./..."]
    try:
        replace = overlay(root)
    except ValueError as error:
        print(error, file=sys.stderr)
        return 1
    with tempfile.TemporaryDirectory() as folder:
        file = Path(folder) / "overlay.json"
        file.write_text(json.dumps({"Replace": replace}), encoding="utf-8")
        command = ["go", arguments[0], f"-overlay={file}", *arguments[1:]]
        print(f"Running go {' '.join(arguments)} with {len(replace)} test files from tests/", file=sys.stderr, flush=True)
        return subprocess.run(command, cwd=root).returncode


if __name__ == "__main__":
    sys.exit(main())
