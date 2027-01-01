"""Give Claude Code the toolbox skills as a plugin. Python 3.9+."""

import json
import os
from pathlib import Path
import signal
import subprocess
import sys

PLUGIN = "toolbox@my-toolbox"
MARKETPLACE = "my-toolbox"
# The copies that hold these skills: this marketplace, and the claude.ai sync.
SOURCES = (PLUGIN, "toolbox@synced")
# Neither `marketplace add` nor `install` refreshes an already added marketplace.
REFRESH = ["plugin", "marketplace", "update", MARKETPLACE]
UPDATE = ["plugin", "update", PLUGIN]
ADD_COMMANDS = (
    ["plugin", "marketplace", "add", "MatheusFS-dev/my-toolbox"],
    ["plugin", "install", PLUGIN, "--scope", "user"],
)


def retry_text() -> str:
    """Return the two commands that add the plugin by hand."""
    return " and ".join("`claude {0}`".format(" ".join(command)) for command in ADD_COMMANDS)


def kill_tree(process) -> None:
    """Stop a program together with the programs it started."""
    if sys.platform == "win32":
        subprocess.run(["taskkill", "/T", "/F", "/PID", str(process.pid)], capture_output=True)
        return
    try:
        os.killpg(process.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass


def run_command(arguments, timeout=None, capture_output=True, **options):
    """Run one command and capture its output, like `subprocess.run`.

    On a timeout or an interrupt the whole process tree is stopped. The npm
    `claude.cmd` shim starts `node`, which would otherwise keep the pipes open
    and make the timeout wait forever.

    Args:
        arguments: Program and its arguments.
        timeout: Seconds to wait.
        capture_output: Accepted for `subprocess.run` compatibility.
        options: Passed to `subprocess.Popen`.

    Returns:
        subprocess.CompletedProcess: Exit code and output.

    Raises:
        OSError: The program cannot be started.
        subprocess.TimeoutExpired: The program ran longer than `timeout`.
    """
    process = subprocess.Popen(
        arguments,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        start_new_session=sys.platform != "win32",
        **options,
    )
    try:
        stdout, stderr = process.communicate(timeout=timeout)
    except BaseException:
        kill_tree(process)
        try:
            process.communicate(timeout=10)
        except subprocess.TimeoutExpired:
            pass
        raise
    return subprocess.CompletedProcess(arguments, process.returncode, stdout, stderr)


def provides_hooks(item: dict) -> bool:
    """Return whether an installed copy declares hooks in its manifest."""
    folder = item.get("installPath")
    if not folder:
        return False
    try:
        manifest = (Path(folder) / ".claude-plugin" / "plugin.json").read_text(encoding="utf-8")
        return "hooks" in json.loads(manifest)
    except (OSError, ValueError, TypeError):
        return False


def ensure_plugin(agent_path: str, output_function, run=run_command, config_dir=None) -> bool:
    """Leave one enabled `toolbox` plugin in Claude Code.

    An enabled copy from another source, such as the one synced from claude.ai,
    is left alone. The copy of this marketplace is updated, a disabled copy is
    enabled and then updated, and without a copy the plugin is installed from
    GitHub. A `toolbox` plugin from any other source does not count. A failed
    refresh or update only warns, because the installed copy still works.

    Args:
        agent_path: Path of the `claude` program.
        output_function: Reporting callable.
        run: Replacement for `run_command`.
        config_dir: Claude folder that the setup writes. A `CLAUDE_CONFIG_DIR`
            that names another folder is not passed to `claude`.

    Returns:
        bool: True when the enabled copy declares hooks. An older copy, such as
        a claude.ai snapshot, does not, and the caller keeps them in the settings.

    Raises:
        RuntimeError: The list, the add, the enable, or the install failed.
    """

    def failure(command: list, reason: object) -> RuntimeError:
        return RuntimeError(
            "`claude {0}` failed: {1}. The setup wrote no Claude files. Retry it, "
            "after `claude update` if Claude Code does not know the command, or add "
            "the plugin with {2}.".format(" ".join(command), reason, retry_text())
        )

    environment = dict(os.environ)
    configured = environment.get("CLAUDE_CONFIG_DIR")
    if config_dir is not None and configured and Path(configured).resolve() != Path(config_dir).resolve():
        del environment["CLAUDE_CONFIG_DIR"]

    def claude(command: list) -> str:
        try:
            result = run(
                [agent_path, *command],
                stdin=subprocess.DEVNULL,
                env=environment,
                capture_output=True,
                encoding="utf-8",
                errors="replace",
                timeout=300,
            )
        except (OSError, subprocess.TimeoutExpired) as error:
            raise failure(command, error)
        if result.returncode != 0:
            reason = (result.stderr or result.stdout).strip() or "exit code {0}".format(result.returncode)
            raise failure(command, reason)
        return result.stdout

    listing = ["plugin", "list", "--json"]

    def installed() -> dict:
        text = claude(listing)
        try:
            # A copy installed for one project only does not serve the other folders.
            return {
                item["id"]: item
                for item in json.loads(text)
                if item["id"] in SOURCES
                and item.get("scope") not in ("project", "local")
                and "enabled" in item
            }
        except (ValueError, KeyError, TypeError, AttributeError) as error:
            raise failure(listing, "unreadable list ({0})".format(error))

    def hooks_of(found: dict) -> bool:
        return any(item["enabled"] and provides_hooks(item) for item in found.values())

    found = installed()
    enabled = [name for name, item in found.items() if item["enabled"]]
    if any(name != PLUGIN for name in enabled):
        return hooks_of(found)
    if enabled:
        commands = (REFRESH, UPDATE)
    elif PLUGIN in found:
        commands = (["plugin", "enable", PLUGIN], REFRESH, UPDATE)
    elif found:
        commands = (["plugin", "enable", sorted(found)[0]],)
    else:
        commands = (ADD_COMMANDS[0], REFRESH, ADD_COMMANDS[1])
    output_function("Adding the toolbox plugin to Claude Code...")
    for command in commands:
        try:
            claude(command)
        except RuntimeError as error:
            if command not in (REFRESH, UPDATE):
                raise
            reason = str(error).partition(". The setup wrote")[0]
            output_function("Could not update the toolbox plugin: {0}.".format(reason))
    return hooks_of(installed())
