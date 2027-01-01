"""Find or install Codex. Python 3.9+."""

import os
import subprocess


TITLE = "Codex"
EXECUTABLE = "codex"
INSTALL_URL = "https://chatgpt.com/codex/install"
LINUX_SHELL = "sh"


def run_command(arguments):
    """Run one command in this terminal and return its exit code."""
    try:
        return subprocess.call(arguments)
    except OSError:
        return 127


class AgentCli(object):
    """Locate and install Codex for one user."""

    def __init__(self, home, platform, environ=None, run=None):
        """Store the target user.

        Args:
            home (str): User home directory.
            platform (str): "windows" or "linux".
            environ (dict): Environment used to search for the agent.
            run (callable): Takes an argument list, returns the exit code.
        """
        self.home = home
        self.platform = platform
        self.environ = os.environ if environ is None else environ
        self.run = run or run_command

    def install_folder(self):
        """Return the folder the vendor installer writes to."""
        if self.platform == "windows":
            local = self.environ.get("LOCALAPPDATA") or os.path.join(self.home, "AppData", "Local")
            return os.path.join(local, "Programs", "OpenAI", "Codex", "bin")
        return os.path.join(self.home, ".local", "bin")

    def install_command(self):
        """Return the vendor install command as shown to the user."""
        if self.platform == "windows":
            return "irm {0}.ps1 | iex".format(INSTALL_URL)
        return "curl -fsSL {0}.sh | {1}".format(INSTALL_URL, LINUX_SHELL)

    def find(self):
        """Return the agent path from PATH or its install folder, or ""."""
        # npm installs agents on Windows as .cmd shims.
        extensions = (".exe", ".cmd", ".bat") if self.platform == "windows" else ("",)
        folders = [item for item in self.environ.get("PATH", "").split(os.pathsep) if item]
        folders.append(self.install_folder())
        for folder in folders:
            for extension in extensions:
                candidate = os.path.join(folder, EXECUTABLE + extension)
                if os.path.isfile(candidate) and (self.platform == "windows" or os.access(candidate, os.X_OK)):
                    return candidate
        return ""

    def ensure_installed(self, confirm, output_function):
        """Return the agent path, offering the vendor installer when missing.

        Args:
            confirm (callable): Takes a question and a default, returns bool.
            output_function (callable): Reporting callable.

        Returns:
            str: Agent path, or "" when the user declines.

        Raises:
            RuntimeError: The installer failed or left no agent behind.
        """
        path = self.find()
        if path:
            return path
        command = self.install_command()
        question = "{0} is not installed. Install it now with `{1}`?".format(TITLE, command)
        if not confirm(question, True):
            output_function("Skipping the {0} installation. Later, run: {1}".format(TITLE, command))
            return ""
        if self.platform == "windows":
            arguments = [
                "powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command",
                "$ErrorActionPreference = 'Stop'; $env:CODEX_NON_INTERACTIVE = '1'; " + command,
            ]
        else:
            # pipefail keeps a failed download from being reported as success.
            arguments = ["bash", "-o", "pipefail", "-c", command.replace("| sh", "| CODEX_NON_INTERACTIVE=1 sh")]
        code = self.run(arguments)
        path = self.find()
        if code != 0 or not path:
            raise RuntimeError(
                "Could not install {0} (exit code {1}). No files were written. "
                "Run this yourself, then retry: {2}".format(TITLE, code, command)
            )
        return path

