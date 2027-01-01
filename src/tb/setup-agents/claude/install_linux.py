#!/usr/bin/env python3
"""Install Claude Code global assets on Linux from this portable template."""

import json
import os
from pathlib import Path
import shutil
import sys
from typing import Callable

sys.path.insert(0, str(Path(__file__).resolve().parent))
import claude_skills_plugin  # noqa: E402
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
    hooks_path = template_root / "configs" / "hooks.json"
    skills_root = template_root.parent / "skills"
    required_paths = (instructions_path, settings_path, statusline_path, hooks_path, skills_root)
    missing_paths = [path for path in required_paths if not path.exists()]
    if missing_paths:
        missing_text = ", ".join(str(path) for path in missing_paths)
        raise RuntimeError(f"Claude template source is missing: {missing_text}")

    for source in (settings_path, hooks_path):
        try:
            json.loads(source.read_text(encoding="utf-8"))
        except json.JSONDecodeError as error:
            raise RuntimeError(f"Invalid JSON source {source}: {error}") from error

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


def is_linked(path: Path) -> bool:
    """Return whether a folder is a link or junction to another place.

    Args:
        path: Folder to inspect.

    Returns:
        bool: True when the folder resolves somewhere else than its own name.
    """
    expected = path.parent.resolve() / path.name
    return os.path.normcase(str(path.resolve())) != os.path.normcase(str(expected))


def remove_path(path: Path) -> None:
    """Delete a file, folder, or link, and do nothing when it does not exist.

    A link or junction is removed without touching what it points at.

    Args:
        path: Filesystem path to delete.

    Raises:
        OSError: If removal fails.
    """
    if path.is_dir() and not path.is_symlink():
        if is_linked(path):  # a Windows junction
            os.rmdir(path)
        else:
            shutil.rmtree(path)
    elif path_exists(path):
        path.unlink()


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
    remove_path(destination_path)
    destination_path.parent.mkdir(parents=True, exist_ok=True)

    if source_path.is_dir():
        shutil.copytree(source_path, destination_path, symlinks=True)
    else:
        shutil.copy2(source_path, destination_path, follow_symlinks=False)


def prepare(
    template_root: Path,
    home: Path,
    output_function: OutputFunction,
    agent_path: str = "",
) -> tuple[list[Path], Callable[[], None]]:
    """Read the Claude sources and plan the installation without writing.

    Args:
        template_root: The `setup-claude` folder that holds the sources.
        home: User home directory to target.
        output_function: Reporting callable.
        agent_path: Path of `claude`, or "" when it is not installed.

    Returns:
        tuple[list[Path], Callable[[], None]]: Destinations that will be replaced,
        removed, or created, and the function that writes them.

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
    # The skills come from the plugin, so the copies of earlier setups go. Without
    # Claude Code the plugin cannot be added, and the copies stay.
    packaged = [claude_root / "skills" / package.name for package in skill_packages]
    # A linked skills folder may be another agent's skills or a source checkout.
    shared_folder = is_linked(claude_root / "skills")
    old_copies = packaged if agent_path and not shared_folder else []
    # Fail on an unreadable settings file before any agent is written.
    read_plugins(claude_root / "settings.json")

    def write() -> None:
        """Add the plugin, replace every file, and remove the old skill copies."""
        plugin_has_hooks = bool(agent_path) and claude_skills_plugin.ensure_plugin(
            agent_path, output_function, config_dir=claude_root
        )
        # Read again: the plugin commands write to settings.json.
        plugins = read_plugins(claude_root / "settings.json")
        for source_path, destination_path in items:
            replace_path(source_path, destination_path)
        restore_plugins(claude_root / "settings.json", plugins)
        if not plugin_has_hooks:
            # Without a plugin that declares them, the reminders stay in the settings.
            hooks = json.loads((template_root / "configs" / "hooks.json").read_text(encoding="utf-8"))
            restore_plugins(claude_root / "settings.json", hooks)
        for copy in old_copies:
            remove_path(copy)
        if agent_path and shared_folder and any(path_exists(copy) for copy in packaged):
            output_function(
                "{0} is a link, so the old skill copies in it were left. Remove them by hand "
                "if nothing else uses that folder.".format(claude_root / "skills")
            )
        if not agent_path:
            output_function(
                "The skills come from a plugin. After installing Claude Code, add it with "
                + claude_skills_plugin.retry_text() + "."
            )

    return [destination for _, destination in items] + old_copies, write
