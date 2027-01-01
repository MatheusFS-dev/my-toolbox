#!/usr/bin/env python3
"""Install Antigravity CLI global assets on Windows from this portable template."""

import json
from pathlib import Path
import shutil
import sys
from typing import Callable, Optional


OutputFunction = Callable[[str], None]


def validate_platform() -> None:
    """Require Windows before the installer can prompt or write files.

    Args:
        None.

    Returns:
        None: The current interpreter is running on Windows.

    Raises:
        RuntimeError: If the current interpreter is not running on Windows.
    """
    if sys.platform != "win32":
        raise RuntimeError("Windows installer requires Windows.")


def validate_sources(template_root: Path) -> list[Path]:
    """Validate the sources required by the Antigravity workflow.

    Args:
        template_root: Absolute template repository root to validate.

    Returns:
        list[Path]: Sorted direct skill package directories containing
        `SKILL.md` files.

    Raises:
        RuntimeError: If an Antigravity source is missing, settings JSON is
            invalid, or a direct skill package lacks `SKILL.md`.
        OSError: If a source cannot be read or enumerated.
    """
    instructions_path = template_root / "instructions" / "global.md"
    settings_path = template_root / "configs" / "settings.json"
    statusline_path = template_root / "configs" / "statusline.py"
    skills_root = template_root.parent / "skills"
    hooks_path = template_root / "configs" / "hooks.json"
    reminder_path = template_root / "configs" / "prompt_reminder.py"
    required_paths = (
        instructions_path,
        settings_path,
        hooks_path,
        reminder_path,
        statusline_path,
        skills_root,
    )
    missing_paths = [path for path in required_paths if not path.exists()]
    if missing_paths:
        missing_text = ", ".join(str(path) for path in missing_paths)
        raise RuntimeError(f"Antigravity template source is missing: {missing_text}")

    for json_path in (settings_path, hooks_path):
        try:
            json.loads(json_path.read_text(encoding="utf-8"))
        except json.JSONDecodeError as error:
            raise RuntimeError(f"Invalid JSON source {json_path}: {error}") from error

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


def render_hooks(
    template_root: Path,
    destination_path: Path,
    reminder_command: Optional[str] = None,
) -> str:
    """Merge the managed hook entries into the shared global hooks file.

    The global hooks file is shared with other tools, so only the template's
    top-level hook names are added or replaced and every other entry is kept.

    Args:
        template_root: Absolute template repository root.
        destination_path: Global Antigravity hooks file, which may already hold
            entries from other tools.
        reminder_command: Replacement command for the reminder hook, or None to
            keep the template command.

    Returns:
        str: Complete hooks JSON text with other tools' entries unchanged.

    Raises:
        RuntimeError: If the existing hooks file is not a JSON object.
        OSError: If a source or the existing hooks file cannot be read.
    """
    managed_path = template_root / "configs" / "hooks.json"
    managed = json.loads(managed_path.read_text(encoding="utf-8"))
    if reminder_command is not None:
        for handler in managed["global-instructions-reminder"]["PreInvocation"]:
            handler["command"] = reminder_command
    merged = {}
    if path_exists(destination_path):
        try:
            merged = json.loads(destination_path.read_text(encoding="utf-8"))
        except json.JSONDecodeError as error:
            raise RuntimeError(
                f"Invalid JSON hooks file {destination_path}: {error}"
            ) from error
        if not isinstance(merged, dict):
            raise RuntimeError(f"Hooks file must contain a JSON object: {destination_path}")
    merged.update(managed)
    return json.dumps(merged, indent=2) + "\n"


def write_hooks(destination_path: Path, hooks_text: str) -> None:
    """Replace the global hooks file atomically and keep its permissions.

    Args:
        destination_path: Global Antigravity hooks file to write.
        hooks_text: Complete JSON text produced by `render_hooks`.

    Returns:
        None: The destination now holds `hooks_text`.

    Raises:
        OSError: If the file cannot be written or replaced.
    """
    destination_path.parent.mkdir(parents=True, exist_ok=True)
    temporary_path = destination_path.with_name(destination_path.name + ".tmp")
    temporary_path.write_text(hooks_text, encoding="utf-8")
    if destination_path.exists():
        shutil.copymode(destination_path, temporary_path)
    temporary_path.replace(destination_path)


def prepare(
    template_root: Path,
    home: Path,
    output_function: OutputFunction,
    agent_path: str = "",
) -> tuple[list[Path], Callable[[], None]]:
    """Read the Antigravity sources and plan the installation without writing.

    Args:
        template_root: The `setup-antigravity` folder that holds the sources.
        home: User home directory to target.
        output_function: Reporting callable.
        agent_path: Path of the agent program, not used here.

    Returns:
        tuple[list[Path], Callable[[], None]]: Destinations that will be replaced
        or created, and the function that writes them.

    Raises:
        RuntimeError: If the platform is wrong, or a source or the existing hooks
            file is missing or invalid.
        OSError: If a source or an existing file cannot be read.
    """
    validate_platform()
    skill_packages = validate_sources(template_root)
    gemini_root = home / ".gemini"
    antigravity_root = gemini_root / "antigravity-cli"
    items = [
        (template_root / "instructions" / "global.md", gemini_root / "GEMINI.md"),
        (template_root / "configs" / "settings.json", antigravity_root / "settings.json"),
        (template_root / "configs" / "statusline.py", antigravity_root / "statusline.py"),
    ]
    reminder_script = antigravity_root / "prompt_reminder.py"
    items.append((template_root / "configs" / "prompt_reminder.py", reminder_script))
    hooks_path = gemini_root / "config" / "hooks.json"
    # Render before any write so an invalid shared hooks file aborts cleanly.
    hooks_text = render_hooks(template_root, hooks_path, f'python "{reminder_script}"')
    items.extend(
        (package, antigravity_root / "skills" / package.name)
        for package in skill_packages
    )

    def write() -> None:
        """Replace every destination and merge the reminder hook."""
        for source_path, destination_path in items:
            replace_path(source_path, destination_path)
        settings_path = antigravity_root / "settings.json"
        settings = json.loads(settings_path.read_text(encoding="utf-8"))
        settings.setdefault("statusLine", {})["command"] = (
            f"python {antigravity_root / 'statusline.py'}"
        )
        settings_path.write_text(json.dumps(settings, indent=2) + "\n", encoding="utf-8")
        write_hooks(hooks_path, hooks_text)
        output_function(
            f"Merged the reminder hook into {hooks_path.relative_to(home).as_posix()}."
        )

    return [destination for _, destination in items], write
