#!/usr/bin/env python3
"""Install the Codex global assets on Linux from this portable template."""

import importlib.util
from pathlib import Path
import shutil
import sys
from typing import Callable, Optional

sys.path.insert(0, str(Path(__file__).resolve().parent))
from keep_codex_plugins import keep_plugin_tables  # noqa: E402


GLOBAL_INSTRUCTIONS_PLACEHOLDER = "{{GLOBAL_INSTRUCTIONS}}"
OutputFunction = Callable[[str], None]
InstallItem = tuple[Optional[Path], Path, Optional[str]]


def _load_bundled_tomli():
    """Load the vendored Tomli package directly from this script family.

    Args:
        None.

    Returns:
        module: Bundled Tomli parser module.

    Raises:
        ImportError: If the bundled package cannot be loaded from disk.
    """
    package_root = Path(__file__).resolve().parents[3] / "shared" / "python" / "tomli"
    package_path = package_root / "__init__.py"
    spec = importlib.util.spec_from_file_location(
        "_agent_workspace_bundled_tomli",
        package_path,
        submodule_search_locations=[str(package_root)],
    )
    if spec is None or spec.loader is None:
        raise ImportError(f"Could not load bundled TOML parser: {package_path}")
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    try:
        spec.loader.exec_module(module)
    except Exception:
        sys.modules.pop(spec.name, None)
        raise
    return module


try:
    import tomllib
except ModuleNotFoundError:
    tomllib = _load_bundled_tomli()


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


def render_codex_config(template_root: Path) -> str:
    """Render Codex configuration from the global instructions source.

    Args:
        template_root: Absolute template repository root containing the Codex
            configuration template and global instructions file.

    Returns:
        str: Valid TOML configuration with global instructions embedded.

    Raises:
        RuntimeError: If the placeholder count is not one, the instructions
            cannot fit a TOML multiline literal, or the result is invalid TOML.
        OSError: If either source file cannot be read.

    Examples:
        Render a repository's Codex configuration before writing it:

        >>> render_codex_config(Path("/path/to/template"))  # doctest: +SKIP
    """
    config_path = template_root / "configs" / "config.toml.template"
    instructions_path = template_root / "instructions" / "global.md"
    config_text = config_path.read_text(encoding="utf-8")
    instructions_text = instructions_path.read_text(encoding="utf-8")

    placeholder_count = config_text.count(GLOBAL_INSTRUCTIONS_PLACEHOLDER)
    if placeholder_count != 1:
        raise RuntimeError(
            "Codex configuration template must contain exactly one "
            f"{GLOBAL_INSTRUCTIONS_PLACEHOLDER!r} placeholder; found "
            f"{placeholder_count}."
        )
    if "'''" in instructions_text:
        raise RuntimeError(
            "Global instructions cannot contain three consecutive single quotes "
            "because they are rendered into a TOML multiline literal."
        )

    # Render from the single canonical instructions source and reject any
    # marker introduced by that source instead of shipping unresolved config.
    rendered = config_text.replace(GLOBAL_INSTRUCTIONS_PLACEHOLDER, instructions_text)
    if GLOBAL_INSTRUCTIONS_PLACEHOLDER in rendered:
        raise RuntimeError("Rendered Codex configuration still contains a placeholder.")
    try:
        tomllib.loads(rendered)
    except tomllib.TOMLDecodeError as error:
        raise RuntimeError(f"Rendered Codex configuration is invalid TOML: {error}") from error
    return rendered


def validate_sources(template_root: Path) -> list[Path]:
    """Validate the sources required by the Codex workflow.

    Args:
        template_root: Absolute template repository root to validate.

    Returns:
        list[Path]: Sorted direct skill package directories containing
        `SKILL.md` files.

    Raises:
        RuntimeError: If a required Codex source is missing, rendered TOML is
            invalid, or a direct skill package lacks `SKILL.md`.
        OSError: If a source cannot be read or enumerated.
    """
    required_paths = (
        template_root / "instructions" / "global.md",
        template_root / "configs" / "config.toml.template",
        template_root.parent / "skills",
    )
    missing_paths = [path for path in required_paths if not path.exists()]
    if missing_paths:
        missing_text = ", ".join(str(path) for path in missing_paths)
        raise RuntimeError(f"Codex template source is missing: {missing_text}")

    render_codex_config(template_root)
    skills_root = template_root.parent / "skills"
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


def replace_path(
    source_path: Optional[Path],
    destination_path: Path,
    content: Optional[str],
) -> None:
    """Replace a destination with either a source copy or rendered text.

    Args:
        source_path: Source file or directory when `content` is None.
        destination_path: Target path to replace completely.
        content: Rendered UTF-8 text when not None; this mode requires
            `source_path` to be None.

    Returns:
        None: The destination is replaced in place.

    Raises:
        RuntimeError: If neither or both source forms are supplied.
        FileNotFoundError: If a requested copy source does not exist.
        OSError: If removal, copying, or writing fails.
    """
    if (source_path is None) == (content is None):
        raise RuntimeError("Installation item must provide exactly one source form.")
    if source_path is not None and not path_exists(source_path):
        raise FileNotFoundError(f"Installation source does not exist: {source_path}")

    if destination_path.is_dir() and not destination_path.is_symlink():
        shutil.rmtree(destination_path)
    elif path_exists(destination_path):
        destination_path.unlink()
    destination_path.parent.mkdir(parents=True, exist_ok=True)

    if content is not None:
        destination_path.write_text(content, encoding="utf-8")
    elif source_path is not None and source_path.is_dir():
        shutil.copytree(source_path, destination_path, symlinks=True)
    elif source_path is not None:
        shutil.copy2(source_path, destination_path, follow_symlinks=False)


def prepare(
    template_root: Path,
    home: Path,
    output_function: OutputFunction,
    agent_path: str = "",
) -> tuple[list[Path], Callable[[], None]]:
    """Read the Codex sources and plan the installation without writing.

    Args:
        template_root: The `setup-codex` folder that holds the sources.
        home: User home directory to target.
        output_function: Reporting callable.
        agent_path: Path of the agent program, not used here.

    Returns:
        tuple[list[Path], Callable[[], None]]: Destinations that will be replaced
        or created, and the function that writes them.

    Raises:
        RuntimeError: If the platform is wrong or a source is missing or invalid.
        OSError: If a source or an existing file cannot be read.
    """
    validate_platform()
    skill_packages = validate_sources(template_root)
    codex_root = home / ".codex"
    config_path = codex_root / "config.toml"
    rendered = keep_plugin_tables(
        config_path, render_codex_config(template_root), tomllib.loads
    )
    items = [(None, config_path, rendered)]
    items.extend(
        (package, codex_root / "skills" / package.name, None)
        for package in skill_packages
    )

    def write() -> None:
        """Replace every destination."""
        for source_path, destination_path, content in items:
            replace_path(source_path, destination_path, content)

    return [destination for _, destination, _ in items], write
