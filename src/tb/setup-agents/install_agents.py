#!/usr/bin/env python3
"""Set up the chosen agents from their own folders and the shared skills."""

import functools
import importlib.util
from pathlib import Path
import sys
from typing import Callable

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "shared" / "python"))
from installer_output import TerminalOutput, run_installer  # noqa: E402


TEMPLATE_ROOT = Path(__file__).resolve().parent
AGENTS = {"claude": "Claude", "codex": "Codex", "antigravity": "Antigravity"}
PLATFORM_SCRIPTS = {"windows": "install_windows.py", "linux": "install_linux.py"}


def load_module(name: str, path: Path):
    """Load one file of a setup folder under a unique module name.

    Args:
        name: Module name, unique for each agent.
        path: Python file to load.

    Returns:
        module: The loaded module.

    Raises:
        OSError: If the file cannot be read.
    """
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def chosen_agents(names: list[str]) -> list[str]:
    """Return the requested agents in the fixed order, or all of them.

    Args:
        names: Agent names. Empty means every agent.

    Returns:
        list[str]: Known agent names in the order Claude, Codex, Antigravity.

    Raises:
        ValueError: If a name is not a known agent.
    """
    unknown = [name for name in names if name not in AGENTS]
    if unknown:
        raise ValueError(
            f"Unknown agent: {', '.join(unknown)}. Choose from {', '.join(AGENTS)}."
        )
    return [name for name in AGENTS if not names or name in names]


def replaced_lines(home: Path, destinations: list[Path]) -> list[str]:
    """Describe the existing destinations, one line for each folder.

    Args:
        home: User home directory that contains every destination.
        destinations: Paths that a setup will write.

    Returns:
        list[str]: Lines such as `.codex/skills/: baton-pass, debriefer`, sorted.
        Destinations that do not exist yet are left out.

    Raises:
        ValueError: If a destination is outside the home directory.
    """
    folders = {}
    for path in destinations:
        if path.exists() or path.is_symlink():
            folder = path.parent.relative_to(home).as_posix() + "/"
            folders.setdefault(folder, []).append(path.name)
    return [f"{folder}: {', '.join(sorted(names))}" for folder, names in sorted(folders.items())]


def confirm(output: TerminalOutput, question: str, default: bool) -> bool:
    """Ask a yes or no question until the answer is valid.

    Args:
        output: Terminal used to ask.
        question: Question without the displayed default.
        default: Value used for an empty answer.

    Returns:
        bool: The answer.

    Raises:
        EOFError: If there is no input to read.
    """
    prompt = f"{question} [{'Y/n' if default else 'y/N'}]: "
    while True:
        response = output.input_function(prompt).strip().lower()
        if not response:
            return default
        if response in ("y", "yes"):
            return True
        if response in ("n", "no"):
            return False
        output.info(f"Enter yes, y, no, n, or press Enter for {'yes' if default else 'no'}.")


def setup_agents(
    names: list[str],
    home: Path,
    output: TerminalOutput,
    platform: str,
    agent_clis: dict,
) -> bool:
    """Set up the chosen agents after showing what will be replaced.

    Every agent is read and checked before the first file is written.

    Args:
        names: Agent names. Empty means every agent.
        home: User home directory to target.
        output: Terminal used for messages and questions.
        platform: "windows" or "linux".
        agent_clis: Agent name to its `AgentCli`, which offers to install a
            missing agent. An agent without an entry is not offered.

    Returns:
        bool: True after installation, or False when replacement is declined.

    Raises:
        RuntimeError: If an agent cannot be installed or a source or existing
            file is invalid.
        ValueError: If a name is not a known agent.
        OSError: If a file cannot be read or written.
    """
    chosen = chosen_agents(names)
    ask: Callable[[str, bool], bool] = functools.partial(confirm, output)
    agent_paths = {}
    for name in chosen:
        if name in agent_clis:
            agent_paths[name] = agent_clis[name].ensure_installed(ask, output.status)

    plans = []
    for name in chosen:
        root = TEMPLATE_ROOT / name
        script = root / PLATFORM_SCRIPTS[platform]
        installer = load_module(f"setup_{name}_installer", script)
        destinations, write = installer.prepare(root, home, output.status, agent_paths.get(name, ""))
        plans.append((AGENTS[name], destinations, write))

    listed = []
    for title, destinations, _ in plans:
        lines = replaced_lines(home, destinations)
        if lines:
            listed.append(title)
            listed.extend("\t" + line for line in lines)
    if listed:
        output.warn_list("These files and folders will be replaced or removed:", listed)
        if not confirm(output, "Continue?", True):
            output.info("Installation cancelled; no files were changed.")
            return False

    failures = []
    for title, _, write in plans:
        output.info(f"Setting up {title}...")
        try:
            write()
        except RuntimeError as error:
            # Such as the Claude plugin step. The other agents do not depend on it.
            failures.append(f"{title}: {error}")
    if failures:
        raise RuntimeError(" ".join(failures))
    titles = [title for title, _, _ in plans]
    if len(titles) > 2:
        joined = ", ".join(titles[:-1]) + ", and " + titles[-1]
    else:
        joined = " and ".join(titles)
    output.success(f"Installed {joined}.")
    return True


def main(names: list[str]) -> int:
    """Run the setup for the agents named on the command line.

    Args:
        names: Agent names that `tb` passes. Empty means every agent.

    Returns:
        int: Zero on completion or cancellation, one after an error.
    """
    platform = "windows" if sys.platform == "win32" else "linux"

    def install(output: TerminalOutput) -> None:
        """Build the agent finders and run the setup."""
        agent_clis = {}
        for name in chosen_agents(names):
            path = TEMPLATE_ROOT / name / "agent_cli.py"
            agent_cli = load_module(f"setup_{name}_agent_cli", path)
            agent_clis[name] = agent_cli.AgentCli(str(Path.home()), platform)
        setup_agents(names, Path.home(), output, platform, agent_clis)

    return run_installer("setup-agents", install)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
