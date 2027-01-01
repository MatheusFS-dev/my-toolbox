#!/usr/bin/env python3
"""Install Claude Code global assets on Linux from this portable template."""

import json
from pathlib import Path
import shutil
import sys
from typing import Callable

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from keep_claude_plugins import read_plugins, restore_plugins  # noqa: E402


OutputFunction = Callable[[str], None]


def validate_platform() -> None:
    """Require Linux before the installer can prompt or write files.

    Args:
        None.

    Returns:
        None: The current interpreter is running on Linux.

    Raises:
        RuntimeError: If the current interpreter is not running on Linux.
    """
    if not sys.platform.startswith("linux"):
        raise RuntimeError("Linux installer requires Linux.")


def validate_sources(template_root: Path) -> list[Path]:
    """Validate the sources required by the Claude workflow.

    Args:
        template_root: Absolute template repository root to validate.

    Returns:
        list[Path]: Sorted direct skill package directories containing
        `SKILL.md` files.

    Raises:
        RuntimeError: If a required Claude source is missing, settings JSON is
            invalid, or a direct skill package lacks `SKILL.md`.
        OSError: If a source cannot be read or enumerated.
    """
    instructions_path = template_root / "instructions" / "global.md"
    settings_path = template_root / "configs" / "settings.json"
    statusline_path = template_root / "configs" / "statusline.py"
    skills_root = template_root.parent / "skills"
    required_paths = (instructions_path, settings_path, statusline_path, skills_root)
    missing_paths = [path for path in required_paths if not path.exists()]
    if missing_paths:
        missing_text = ", ".join(str(path) for path in missing_paths)
        raise RuntimeError(f"Claude template source is missing: {missing_text}")

    try:
        json.loads(settings_path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        raise RuntimeError(f"Invalid JSON source {settings_path}: {error}") from error

    skill_packages = sorted(path for path in skills_root.iterdir() if path.is_dir())
    invalid_packages = [
        package for package in skill_packages if not (package / "SKILL.md").is_file()
    ]
    if invalid_packages:
        invalid_text = ", ".join(str(path) for path in invalid_packages)
        raise RuntimeError(
            "Every source skill must be a direct skills/<name>/SKILL.md package: "
            f"{invalid_text}"
        )
    return skill_packages


def path_exists(path: Path) -> bool:
    """Return whether a path exists, including a dangling symbolic link.

    Args:
        path: Filesystem path to inspect.

    Returns:
        bool: True when the path exists or is a symbolic link.

    Raises:
        None.
    """
    return path.exists() or path.is_symlink()


def replace_path(source_path: Path, destination_path: Path) -> None:
    """Replace a destination with a complete source file or directory copy.

    Args:
        source_path: Existing source file or directory to copy.
        destination_path: Target file or directory to replace completely.

    Returns:
        None: The destination is replaced in place.

    Raises:
        FileNotFoundError: If the requested copy source does not exist.
        OSError: If removal or copying fails.
    """
    if not path_exists(source_path):
        raise FileNotFoundError(f"Installation source does not exist: {source_path}")
    if destination_path.is_dir() and not destination_path.is_symlink():
        shutil.rmtree(destination_path)
    elif path_exists(destination_path):
        destination_path.unlink()
    destination_path.parent.mkdir(parents=True, exist_ok=True)

    if source_path.is_dir():
        shutil.copytree(source_path, destination_path, symlinks=True)
    else:
        shutil.copy2(source_path, destination_path, follow_symlinks=False)


def prepare(
    template_root: Path,
    home: Path,
    output_function: OutputFunction,
) -> tuple[list[Path], Callable[[], None]]:
    """Read the Claude sources and plan the installation without writing.

    Args:
        template_root: The `setup-claude` folder that holds the sources.
        home: User home directory to target.
        output_function: Reporting callable.

    Returns:
        tuple[list[Path], Callable[[], None]]: Destinations that will be replaced
        or created, and the function that writes them.

    Raises:
        RuntimeError: If the platform is wrong or a source is missing or invalid.
        OSError: If a source or an existing file cannot be read.
    """
    validate_platform()
    skill_packages = validate_sources(template_root)
    claude_root = home / ".claude"
    items = [
        (template_root / "instructions" / "global.md", claude_root / "CLAUDE.md"),
        (template_root / "configs" / "settings.json", claude_root / "settings.json"),
        (template_root / "configs" / "statusline.py", claude_root / "statusline.py"),
    ]
    items.extend(
        (package, claude_root / "skills" / package.name) for package in skill_packages
    )
    plugins = read_plugins(claude_root / "settings.json")

    def write() -> None:
        """Replace every destination and keep the plugin choices."""
        for source_path, destination_path in items:
            replace_path(source_path, destination_path)
        restore_plugins(claude_root / "settings.json", plugins)

    return [destination for _, destination in items], write
