"""Focused tests for the portable agent template installer."""

import builtins
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest import mock


REPOSITORY = Path(__file__).resolve().parents[3]
REPOSITORY_ROOT = REPOSITORY / "src/tb/setup-agents"
# Exercise only the native implementation while using the opposite scripts to
# prove that platform rejection happens before any interactive or write path.
if sys.platform.startswith("linux"):
    PLATFORM_NAME = "linux"
    OTHER_PLATFORM_NAME = "windows"
    HOME_ENVIRONMENT_VARIABLE = "HOME"
    OTHER_PLATFORM_ERROR = "Windows installer requires Windows."
elif sys.platform == "win32":
    PLATFORM_NAME = "windows"
    OTHER_PLATFORM_NAME = "linux"
    HOME_ENVIRONMENT_VARIABLE = "USERPROFILE"
    OTHER_PLATFORM_ERROR = "Linux installer requires Linux."
else:
    raise RuntimeError("Installer tests require Linux or Windows.")



PROJECT_ROOT = REPOSITORY / "src/tb/copy-default-agents-files"


sys.path.insert(0, str(REPOSITORY / "src/tb/setup-agents/claude"))
import claude_skills_plugin  # noqa: E402


def installer_path(platform: str, name: str) -> Path:
    """Return one installer in its self-contained setup folder."""
    folder = PROJECT_ROOT if name == "project" else REPOSITORY_ROOT / name
    return folder / f"install_{platform}.py"


INSTALLER_PATHS = {
    name: installer_path(PLATFORM_NAME, name)
    for name in ("codex", "claude", "antigravity", "project")
}
OTHER_INSTALLER_PATHS = {
    name: installer_path(OTHER_PLATFORM_NAME, name)
    for name in ("codex", "claude", "antigravity", "project")
}


def load_installer(name: str):
    """Load one workflow installer module directly from its script path.

    Args:
        name: Workflow name from `INSTALLER_PATHS` whose module should load.

    Returns:
        module: Imported installer module used by the focused tests.

    Raises:
        KeyError: If `name` does not identify a configured workflow.
        ImportError: If the installer cannot be loaded from its expected path.
    """
    installer_path = INSTALLER_PATHS[name]
    spec = importlib.util.spec_from_file_location(
        f"template_installer_{name}",
        installer_path,
    )
    if spec is None or spec.loader is None:
        raise ImportError(f"Could not load installer: {installer_path}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def load_codex_without_tomllib():
    """Load the native Codex installer while hiding the stdlib TOML parser.

    Args:
        None.

    Returns:
        module: Codex installer loaded through its bundled TOML fallback path.

    Raises:
        AssertionError: If the installer cannot load without stdlib `tomllib`.
        ImportError: If another installer dependency cannot be imported.
    """
    original_import = builtins.__import__

    def import_without_tomllib(name, globals=None, locals=None, fromlist=(), level=0):
        """Reject only the stdlib TOML parser import during module loading."""
        if name == "tomllib":
            raise ModuleNotFoundError("No module named 'tomllib'", name="tomllib")
        return original_import(name, globals, locals, fromlist, level)

    try:
        with mock.patch.object(builtins, "__import__", side_effect=import_without_tomllib):
            return load_installer("codex")
    except ModuleNotFoundError as error:
        raise AssertionError(
            "Codex installer did not load its bundled TOML parser fallback"
        ) from error


CODEX_INSTALLER = load_installer("codex")
CLAUDE_INSTALLER = load_installer("claude")
ANTIGRAVITY_INSTALLER = load_installer("antigravity")
PROJECT_INSTALLER = load_installer("project")


def install(module, template_root: Path, home: Path, output_function) -> None:
    """Write one agent setup the way the shared script does after confirmation."""
    _, write = module.prepare(template_root, home, output_function)
    write()


def prompt_answers(*answers: str):
    """Build a deterministic prompt callable for one installer interaction.

    Args:
        *answers: Responses returned in prompt order. Every response is used
            exactly once by the caller that consumes the resulting callable.

    Returns:
        Callable[[str], str]: Prompt callable that yields the supplied answers.

    Raises:
        StopIteration: If the installer asks for more responses than provided.
    """
    answer_iterator = iter(answers)

    def respond(prompt: str) -> str:
        """Return the next planned answer regardless of prompt wording.

        Args:
            prompt: Prompt text passed by the installer; it is unused because
                test responses are ordered deterministically.

        Returns:
            str: Next configured response.

        Raises:
            StopIteration: If no configured response remains.
        """
        del prompt
        return next(answer_iterator)

    return respond


def create_template(template_root: Path) -> None:
    """Create a minimal valid installer template inside a temporary directory.

    Args:
        template_root: Empty directory that receives the fixture source tree.

    Returns:
        None: The fixture directory is populated with valid required sources.

    Raises:
        OSError: If a fixture source cannot be created or written.
    """
    (template_root / "instructions").mkdir()
    (template_root / "configs").mkdir()
    (template_root / "project").mkdir()
    # Skills are shared: they sit beside the setup folder, not inside it.
    skills_root = template_root.parent / "skills"
    (skills_root / "first-skill").mkdir(parents=True, exist_ok=True)
    (skills_root / "second-skill").mkdir(parents=True, exist_ok=True)
    (template_root / "instructions" / "global.md").write_text(
        "# Canonical instructions\n\nUse evidence.\n",
        encoding="utf-8",
    )
    (template_root / "configs" / "config.toml.template").write_text(
        "developer_instructions = '''{{GLOBAL_INSTRUCTIONS}}'''\nmodel = 'test'\n",
        encoding="utf-8",
    )
    (template_root / "configs" / "settings.json").write_text(
        "{\"model\": \"test\"}\n",
        encoding="utf-8",
    )
    (template_root / "configs" / "settings.json").write_text(
        "{\"verbosity\": \"low\"}\n",
        encoding="utf-8",
    )
    (template_root / "configs" / "hooks.json").write_text(
        json.dumps(
            {
                "global-instructions-reminder": {
                    "PreInvocation": [
                        {"type": "command", "command": "managed-reminder", "timeout": 5}
                    ]
                }
            }
        ),
        encoding="utf-8",
    )
    (template_root / "configs" / "prompt_reminder.py").write_text(
        "#!/usr/bin/env python3\n",
        encoding="utf-8",
    )
    (template_root / "configs" / "statusline.py").write_text(
        "#!/usr/bin/env python3\n",
        encoding="utf-8",
    )
    (template_root / "project" / "AGENTS.md").write_text("Project rules\n", encoding="utf-8")
    (template_root / "project" / "CLAUDE.md").write_text("@AGENTS.md\n", encoding="utf-8")
    for name in ("first-skill", "second-skill"):
        (skills_root / name / "SKILL.md").write_text(
            f"# {name}\n",
            encoding="utf-8",
        )


class InstallTemplateTest(unittest.TestCase):
    """Verify source validation, mappings, confirmations, and project scope."""

    def setUp(self) -> None:
        """Create isolated template, home, and project roots for each test.

        Args:
            None.

        Returns:
            None: Test attributes point to populated temporary directories.

        Raises:
            OSError: If temporary fixture sources cannot be created.
        """
        self.temporary_directory = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary_directory.name)
        self.template_root = self.root / "template"
        self.template_root.mkdir()
        create_template(self.template_root)
        self.home_root = self.root / "home"
        self.home_root.mkdir()
        self.output = []

    def tearDown(self) -> None:
        """Remove the temporary fixture tree after each focused test.

        Args:
            None.

        Returns:
            None: All temporary test files are removed.

        Raises:
            None.
        """
        self.temporary_directory.cleanup()

    def test_validation_rejects_missing_or_duplicate_placeholder(self) -> None:
        """Reject Codex templates that do not expose exactly one marker.

        Args:
            None.

        Returns:
            None: Assertions verify explicit template validation failures.

        Raises:
            None.
        """
        config_path = self.template_root / "configs" / "config.toml.template"
        config_path.write_text("model = 'test'\n", encoding="utf-8")
        with self.assertRaisesRegex(RuntimeError, "exactly one"):
            CODEX_INSTALLER.validate_sources(self.template_root)

        config_path.write_text(
            "a = '''{{GLOBAL_INSTRUCTIONS}}'''\nb = '''{{GLOBAL_INSTRUCTIONS}}'''\n",
            encoding="utf-8",
        )
        with self.assertRaisesRegex(RuntimeError, "exactly one"):
            CODEX_INSTALLER.validate_sources(self.template_root)

    def test_codex_fallback_loads_bundled_tomli_2_2_1(self) -> None:
        """Load the native bundled Tomli package when `tomllib` is absent.

        Args:
            None.

        Returns:
            None: Assertions verify the fallback version and file location.

        Raises:
            None.
        """
        fallback_installer = load_codex_without_tomllib()

        self.assertEqual(fallback_installer.tomllib.__version__, "2.2.1")
        self.assertEqual(
            Path(fallback_installer.tomllib.__file__).resolve(),
            (REPOSITORY / "src/shared/python/tomli/__init__.py").resolve(),
        )

    def test_codex_fallback_parses_valid_rendered_config(self) -> None:
        """Parse a rendered Codex configuration through bundled Tomli.

        Args:
            None.

        Returns:
            None: Assertions verify real fallback parsing of rendered content.

        Raises:
            None.
        """
        fallback_installer = load_codex_without_tomllib()

        rendered = fallback_installer.render_codex_config(self.template_root)

        self.assertEqual(
            fallback_installer.tomllib.loads(rendered)["developer_instructions"],
            "# Canonical instructions\n\nUse evidence.\n",
        )

    def test_codex_fallback_rejects_malformed_toml_before_writes(self) -> None:
        """Reject malformed fallback-parsed TOML before creating destinations.

        Args:
            None.

        Returns:
            None: Assertions verify validation failure and an untouched home.

        Raises:
            None.
        """
        fallback_installer = load_codex_without_tomllib()
        config_path = self.template_root / "configs" / "config.toml.template"
        config_path.write_text(
            "developer_instructions = '''{{GLOBAL_INSTRUCTIONS}}'''\nbroken = [\n",
            encoding="utf-8",
        )

        with self.assertRaisesRegex(RuntimeError, "invalid TOML"):
            fallback_installer.prepare(
                self.template_root, self.home_root, self.output.append
            )

        self.assertEqual(list(self.home_root.iterdir()), [])

    def test_codex_renders_single_source_and_copies_skills(self) -> None:
        """Render global instructions once into Codex and copy all skills.

        Args:
            None.

        Returns:
            None: Assertions verify TOML rendering, destination mapping,
            and complete source-skill installation.

        Raises:
            None.
        """
        install(CODEX_INSTALLER, self.template_root, self.home_root, self.output.append)

        config_path = self.home_root / ".codex" / "config.toml"
        config_text = config_path.read_text(encoding="utf-8")
        self.assertIn("# Canonical instructions", config_text)
        self.assertNotIn("{{GLOBAL_INSTRUCTIONS}}", config_text)
        self.assertEqual(
            CODEX_INSTALLER.tomllib.loads(config_text)["developer_instructions"],
            "# Canonical instructions\n\nUse evidence.\n",
        )
        self.assertEqual(
            sorted(path.name for path in (self.home_root / ".codex" / "skills").iterdir()),
            ["first-skill", "second-skill"],
        )

    def test_setups_install_no_maestro_files(self) -> None:
        """Keep Maestro out of every shipped agent setup."""
        for setup, installer in (
            ("codex", CODEX_INSTALLER),
            ("claude", CLAUDE_INSTALLER),
            ("antigravity", ANTIGRAVITY_INSTALLER),
        ):
            install(installer, REPOSITORY_ROOT / setup, self.home_root, self.output.append)

        installed = [path.relative_to(self.home_root).as_posix() for path in self.home_root.rglob("*")]
        self.assertEqual([path for path in installed if "maestro" in path.lower()], [])
        self.assertNotIn("maestro", "\n".join(self.output).lower())

    def test_project_setup_rejects_opencode(self) -> None:
        """Reject the removed OpenCode project format and ask again."""
        answers = iter(("opencode", "codex"))

        selected = PROJECT_INSTALLER.prompt_project_tools(
            lambda _: next(answers), self.output.append
        )

        self.assertEqual(selected, {"codex"})
        self.assertIn("Unknown project tool", self.output[0])

    def test_project_path_and_tool_selection_retry_invalid_input(self) -> None:
        """Warn and repeat project path and format prompts before continuing."""
        path_prompts = []
        path_answers = iter((str(self.root / "missing"), str(self.home_root)))

        def path_answer(prompt: str) -> str:
            path_prompts.append(prompt)
            return next(path_answers)

        selected_root = PROJECT_INSTALLER.prompt_target_root(
            path_answer, self.output.append
        )
        self.assertEqual(selected_root, self.home_root.resolve())
        self.assertEqual(len(path_prompts), 2)
        self.assertIn("does not exist", self.output[0])

        self.output.clear()
        tool_prompts = []
        tool_answers = iter(("codex,invalid", "codex,claude"))

        def tool_answer(prompt: str) -> str:
            tool_prompts.append(prompt)
            return next(tool_answers)

        selected_tools = PROJECT_INSTALLER.prompt_project_tools(
            tool_answer, self.output.append
        )
        self.assertEqual(selected_tools, {"codex", "claude"})
        self.assertEqual(len(tool_prompts), 2)
        self.assertIn("Unknown project tool", self.output[0])

    def test_claude_and_antigravity_destination_mappings(self) -> None:
        """Install global files into the documented Claude and Antigravity paths.

        Args:
            None.

        Returns:
            None: Assertions verify global-rule, setting, and skill locations.

        Raises:
            None.
        """
        install(CLAUDE_INSTALLER, self.template_root, self.home_root, self.output.append)
        install(ANTIGRAVITY_INSTALLER, self.template_root, self.home_root, self.output.append)
        self.assertEqual(
            (self.home_root / ".claude" / "CLAUDE.md").read_text(encoding="utf-8"),
            (self.template_root / "instructions" / "global.md").read_text(encoding="utf-8"),
        )
        self.assertTrue((self.home_root / ".claude" / "settings.json").is_file())
        self.assertTrue((self.home_root / ".claude" / "statusline.py").is_file())
        self.assertFalse((self.home_root / ".claude" / "skills").exists())
        self.assertTrue((self.home_root / ".gemini" / "GEMINI.md").is_file())
        self.assertTrue(
            (self.home_root / ".gemini" / "antigravity-cli" / "settings.json").is_file()
        )
        self.assertTrue(
            (self.home_root / ".gemini" / "antigravity-cli" / "statusline.py").is_file()
        )
        if PLATFORM_NAME == "windows":
            antigravity_settings = json.loads(
                (self.home_root / ".gemini" / "antigravity-cli" / "settings.json").read_text(
                    encoding="utf-8"
                )
            )
            self.assertEqual(
                antigravity_settings["statusLine"]["command"],
                f"python {self.home_root / '.gemini' / 'antigravity-cli' / 'statusline.py'}",
            )
        self.assertTrue(
            (self.home_root / ".gemini" / "antigravity-cli" / "skills" / "second-skill").is_dir()
        )

    def install_antigravity(self) -> None:
        """Write the Antigravity setup from the fixture template."""
        install(ANTIGRAVITY_INSTALLER, self.template_root, self.home_root, self.output.append)

    def test_antigravity_merges_reminder_hook_and_keeps_other_hooks(self) -> None:
        """Add only the managed hook key to the shared global hooks file."""
        hooks_path = self.home_root / ".gemini" / "config" / "hooks.json"
        hooks_path.parent.mkdir(parents=True)
        other_hooks = {"other-tool": {"Stop": [{"type": "command", "command": "keep"}]}}
        hooks_path.write_text(json.dumps(other_hooks), encoding="utf-8")

        self.install_antigravity()
        # The second run replaces the managed files.
        self.install_antigravity()

        merged = json.loads(hooks_path.read_text(encoding="utf-8"))
        self.assertEqual(merged["other-tool"], other_hooks["other-tool"])
        handlers = merged["global-instructions-reminder"]["PreInvocation"]
        self.assertEqual(len(handlers), 1)
        self.assertEqual(handlers[0]["type"], "command")
        self.assertTrue(
            (self.home_root / ".gemini" / "antigravity-cli" / "prompt_reminder.py").is_file()
        )
        if PLATFORM_NAME == "windows":
            self.assertIn("prompt_reminder.py", handlers[0]["command"])
            self.assertTrue(handlers[0]["command"].startswith("python "))
        else:
            self.assertEqual(handlers[0]["command"], "managed-reminder")

    def test_antigravity_creates_hooks_file_when_missing(self) -> None:
        """Create the global hooks file when no other tool has created it."""
        self.install_antigravity()

        hooks_path = self.home_root / ".gemini" / "config" / "hooks.json"
        merged = json.loads(hooks_path.read_text(encoding="utf-8"))
        self.assertEqual(list(merged), ["global-instructions-reminder"])

    def test_antigravity_rejects_invalid_hooks_file_before_writing(self) -> None:
        """Leave every destination untouched when the shared hooks file is invalid."""
        hooks_path = self.home_root / ".gemini" / "config" / "hooks.json"
        hooks_path.parent.mkdir(parents=True)
        hooks_path.write_text("{not json", encoding="utf-8")

        with self.assertRaises(RuntimeError):
            self.install_antigravity()

        self.assertEqual(hooks_path.read_text(encoding="utf-8"), "{not json")
        self.assertFalse((self.home_root / ".gemini" / "GEMINI.md").exists())

    def run_project(self, *answers: str):
        """Run the project installer with terminal output and return it and the output."""
        stream = io.StringIO()
        spec = importlib.util.spec_from_file_location(
            "project_output", REPOSITORY / "src/shared/python/installer_output.py"
        )
        helper = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(helper)
        output = helper.TerminalOutput(
            "copy-default-agents-files", stream, lambda: "15:29:49", False
        )
        replies = iter(answers)
        with mock.patch.object(builtins, "input", lambda prompt="": next(replies, "")):
            installed = PROJECT_INSTALLER.install_project(
                self.template_root,
                input_function=output.input_function,
                output_function=output.status,
                warn_function=output.warn_list,
            )
        return installed, stream.getvalue()

    def test_project_lists_replaced_files(self) -> None:
        """Name the existing files in one warning before the question."""
        target_root = self.root / "existing-project"
        target_root.mkdir()
        (target_root / "AGENTS.md").write_text("mine\n", encoding="utf-8")
        (target_root / "CLAUDE.md").write_text("mine\n", encoding="utf-8")

        installed, output = self.run_project(str(target_root), "", "", "", "n")

        self.assertFalse(installed)
        self.assertIn(
            "[15:29:49 copy-default-agents-files WARN] These files will be replaced:\n"
            "\tAGENTS.md, CLAUDE.md\n"
            "[15:29:49 copy-default-agents-files PROMPT] Replace them? [Y/n] (default: Y):\n",
            output,
        )
        self.assertIn("no files were changed", output)
        self.assertEqual((target_root / "AGENTS.md").read_text(encoding="utf-8"), "mine\n")

    def test_project_creates_no_backup(self) -> None:
        """Replace on Enter without a backup copy."""
        target_root = self.root / "replaced-project"
        target_root.mkdir()
        (target_root / "AGENTS.md").write_text("mine\n", encoding="utf-8")

        installed, output = self.run_project(str(target_root), "codex", "", "", "")

        self.assertTrue(installed)
        self.assertEqual(
            (target_root / "AGENTS.md").read_text(encoding="utf-8"), "Project rules\n"
        )
        self.assertEqual([path.name for path in target_root.iterdir() if ".backup-" in path.name], [])

    def test_project_selection_matrix_and_gitignore_idempotence(self) -> None:
        """Install only the selected project files and avoid ignore duplicates.

        Args:
            None.

        Returns:
            None: Assertions cover Codex, Antigravity, Claude, and mixed
            selection behavior plus repeatable `.gitignore` updates.

        Raises:
            None.
        """
        cases = {
            "codex": (True, False),
            "antigravity": (True, False),
            "claude": (False, True),
            "codex,antigravity,claude": (True, True),
        }
        for index, (selection, expected_files) in enumerate(cases.items()):
            target_root = self.root / f"project-{index}"
            target_root.mkdir()
            installed = PROJECT_INSTALLER.install_project(
                self.template_root,
                input_function=prompt_answers(str(target_root), selection, "yes", "yes"),
                output_function=self.output.append,
            )
            self.assertTrue(installed)
            self.assertEqual((target_root / "AGENTS.md").exists(), expected_files[0])
            self.assertEqual((target_root / "CLAUDE.md").exists(), expected_files[1])
            self.assertFalse((target_root / "skills").exists())

            instruction_names = ["AGENTS.md"] if expected_files[0] else []
            if expected_files[1]:
                instruction_names.append("CLAUDE.md")
            PROJECT_INSTALLER.update_gitignore(
                target_root,
                [*instruction_names, *PROJECT_INSTALLER.SUPERPOWERS_GITIGNORE_LINES],
            )
            gitignore_text = (target_root / ".gitignore").read_text(encoding="utf-8")
            for name in instruction_names:
                self.assertEqual(gitignore_text.splitlines().count(name), 1)
            for path in ("docs/superpowers/specs/", "docs/superpowers/plans/"):
                self.assertEqual(gitignore_text.splitlines().count(path), 1)

    def test_project_gitignore_choices_are_independent(self) -> None:
        """Apply instruction and Superpowers ignore choices independently.

        Args:
            None.

        Returns:
            None: Assertions verify every combination of the two decisions.

        Raises:
            None.
        """
        cases = {
            ("yes", "no"): {"# Agent workspace template", "AGENTS.md", "CLAUDE.md"},
            ("no", "yes"): {
                "# Agent workspace template",
                "docs/superpowers/specs/",
                "docs/superpowers/plans/",
            },
            ("yes", "yes"): {
                "# Agent workspace template",
                "AGENTS.md",
                "CLAUDE.md",
                "docs/superpowers/specs/",
                "docs/superpowers/plans/",
            },
            ("no", "no"): set(),
        }
        for index, ((instruction_answer, superpowers_answer), expected_lines) in enumerate(
            cases.items()
        ):
            with self.subTest(
                instructions=instruction_answer,
                superpowers=superpowers_answer,
            ):
                target_root = self.root / f"project-ignore-{index}"
                target_root.mkdir()

                installed = PROJECT_INSTALLER.install_project(
                    self.template_root,
                    input_function=prompt_answers(
                        str(target_root),
                        "codex,claude",
                        instruction_answer,
                        superpowers_answer,
                    ),
                    output_function=self.output.append,
                )

                self.assertTrue(installed)
                gitignore_path = target_root / ".gitignore"
                actual_lines = (
                    set(gitignore_path.read_text(encoding="utf-8").splitlines())
                    if gitignore_path.exists()
                    else set()
                )
                self.assertEqual(actual_lines, expected_lines)

    def test_project_blank_answers_use_documented_defaults(self) -> None:
        """Use current directory, all agents, and documented ignore defaults."""
        target_root = self.root / "default-project"
        target_root.mkdir()
        prompts = []

        def answer(prompt: str) -> str:
            prompts.append(prompt)
            return ""

        with mock.patch.object(PROJECT_INSTALLER.Path, "cwd", return_value=target_root):
            installed = PROJECT_INSTALLER.install_project(
                self.template_root,
                input_function=answer,
                output_function=self.output.append,
            )

        self.assertTrue(installed)
        self.assertTrue((target_root / "AGENTS.md").is_file())
        self.assertTrue((target_root / "CLAUDE.md").is_file())
        gitignore_lines = (target_root / ".gitignore").read_text(
            encoding="utf-8"
        ).splitlines()
        self.assertNotIn("AGENTS.md", gitignore_lines)
        self.assertNotIn("CLAUDE.md", gitignore_lines)
        self.assertIn("docs/superpowers/specs/", gitignore_lines)
        self.assertIn("docs/superpowers/plans/", gitignore_lines)
        self.assertIn(f"default: {target_root}", prompts[0])
        self.assertIn("default: codex, antigravity, claude", prompts[1])
        self.assertIn("[y/N]", prompts[2])
        self.assertIn("[Y/n]", prompts[3])

    def test_each_workflow_ignores_unrelated_template_sources(self) -> None:
        """Install each workflow without source assets owned by other workflows.

        Args:
            None.

        Returns:
            None: Assertions verify that every installer has a narrow source
            validation boundary and still creates its expected destination.

        Raises:
            OSError: If a temporary fixture cannot be created or removed.
        """
        cases = (
            (
                CODEX_INSTALLER,
                ("configs/settings.json", "configs/statusline.py", "project"),
                ".codex/config.toml",
            ),
            (
                CLAUDE_INSTALLER,
                ("configs/config.toml.template", "project"),
                ".claude/CLAUDE.md",
            ),
            (
                ANTIGRAVITY_INSTALLER,
                ("configs/config.toml.template", "project"),
                ".gemini/GEMINI.md",
            ),
        )
        for index, (installer, removed_paths, destination) in enumerate(cases):
            with self.subTest(destination=destination):
                template_root = self.root / f"isolated-template-{index}"
                template_root.mkdir()
                create_template(template_root)
                for relative_path in removed_paths:
                    removed = template_root / relative_path
                    if removed.is_dir():
                        shutil.rmtree(removed)
                    else:
                        removed.unlink()
                home_root = self.root / f"isolated-home-{index}"
                home_root.mkdir()

                install(installer, template_root, home_root, self.output.append)

                self.assertTrue((home_root / destination).exists())

        project_template_root = self.root / "isolated-template-project"
        project_template_root.mkdir()
        create_template(project_template_root)
        shutil.rmtree(project_template_root / "instructions")
        shutil.rmtree(project_template_root / "configs")
        shutil.rmtree(project_template_root.parent / "skills")
        target_root = self.root / "isolated-project"
        target_root.mkdir()

        installed = PROJECT_INSTALLER.install_project(
            project_template_root,
            input_function=prompt_answers(str(target_root), "codex", "no", "no"),
            output_function=self.output.append,
        )

        self.assertTrue(installed)
        self.assertTrue((target_root / "AGENTS.md").is_file())

    def test_workflows_reject_invalid_required_sources(self) -> None:
        """Reject malformed or missing sources owned by each workflow.

        Args:
            None.

        Returns:
            None: Assertions verify explicit validation errors for Claude,
            Antigravity, and project-owned inputs. Codex rendering validation is
            covered separately by the placeholder test.

        Raises:
            OSError: If a temporary fixture cannot be created or changed.
        """
        invalid_json_cases = (
            (CLAUDE_INSTALLER, "claude"),
            (ANTIGRAVITY_INSTALLER, "antigravity"),
        )
        for index, (installer, config_name) in enumerate(invalid_json_cases):
            with self.subTest(config_name=config_name):
                template_root = self.root / f"invalid-template-{index}"
                template_root.mkdir()
                create_template(template_root)
                settings_path = template_root / "configs" / "settings.json"
                settings_path.write_text("not json\n", encoding="utf-8")

                with self.assertRaisesRegex(RuntimeError, "Invalid JSON source"):
                    installer.validate_sources(template_root)

        project_template_root = self.root / "invalid-template-project"
        project_template_root.mkdir()
        create_template(project_template_root)
        (project_template_root / "project" / "CLAUDE.md").unlink()

        with self.assertRaisesRegex(RuntimeError, "Project template source is missing"):
            PROJECT_INSTALLER.validate_sources(project_template_root)

    def test_scripts_run_directly_without_a_workflow_menu(self) -> None:
        """Run each script as its documented workflow entry point.

        Args:
            None.

        Returns:
            None: Assertions verify zero exit codes and installed output files
            under isolated home and project directories.

        Raises:
            OSError: If a subprocess cannot start or a temporary path fails.
            subprocess.TimeoutExpired: If an installer does not complete within
                the ten-second smoke-test limit.
        """
        smoke_home = self.root / "smoke-home"
        smoke_home.mkdir()
        environment = os.environ.copy()
        environment[HOME_ENVIRONMENT_VARIABLE] = str(smoke_home)
        # Hide any real agent, so the smoke run never installs or changes one.
        environment.update(PATH="", LOCALAPPDATA=str(smoke_home))
        result = subprocess.run(
            [sys.executable, str(REPOSITORY_ROOT / "install_agents.py")],
            input="n\nn\nn\n",
            text=True,
            capture_output=True,
            env=environment,
            cwd=REPOSITORY_ROOT,
            timeout=30,
            check=False,
        )
        self.assertEqual(result.returncode, 0, result.stderr)

        target_root = self.root / "smoke-project"
        target_root.mkdir()
        project_result = subprocess.run(
            [sys.executable, str(INSTALLER_PATHS["project"])],
            input=f"{target_root}\ncodex\nno\nno\n",
            text=True,
            capture_output=True,
            env=environment,
            cwd=REPOSITORY_ROOT,
            timeout=10,
            check=False,
        )
        self.assertEqual(project_result.returncode, 0, project_result.stderr)
        self.assertTrue((smoke_home / ".codex" / "config.toml").is_file())
        self.assertTrue((smoke_home / ".claude" / "CLAUDE.md").is_file())
        self.assertTrue((smoke_home / ".gemini" / "GEMINI.md").is_file())
        self.assertTrue((target_root / "AGENTS.md").is_file())

    def test_other_platform_scripts_fail_before_writing(self) -> None:
        """Reject every opposite-platform entry point before filesystem writes.

        Args:
            None.

        Returns:
            None: Assertions verify nonzero exits, explicit platform errors,
            and an untouched temporary home directory.

        Raises:
            OSError: If a subprocess cannot start or a temporary path fails.
            subprocess.TimeoutExpired: If an installer does not complete within
                the ten-second smoke-test limit.
        """
        wrong_home = self.root / "wrong-platform-home"
        wrong_home.mkdir()
        environment = os.environ.copy()
        environment[HOME_ENVIRONMENT_VARIABLE] = str(wrong_home)

        for name in ("codex", "claude", "antigravity"):
            with self.subTest(name=name):
                path = OTHER_INSTALLER_PATHS[name]
                spec = importlib.util.spec_from_file_location(f"other_installer_{name}", path)
                module = importlib.util.module_from_spec(spec)
                spec.loader.exec_module(module)
                with self.assertRaisesRegex(RuntimeError, OTHER_PLATFORM_ERROR):
                    module.prepare(REPOSITORY_ROOT / name, wrong_home, self.output.append)

        result = subprocess.run(
            [sys.executable, str(OTHER_INSTALLER_PATHS["project"])],
            text=True,
            capture_output=True,
            env=environment,
            cwd=REPOSITORY_ROOT,
            timeout=10,
            check=False,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(OTHER_PLATFORM_ERROR, result.stderr)

        self.assertEqual(list(wrong_home.iterdir()), [])


class FakeClaudeCli:
    """Stand for an installed Claude Code, so no test runs the real one."""

    def ensure_installed(self, confirm, output_function) -> str:
        return "claude-path"


class SharedSetupTest(unittest.TestCase):
    """Drive `install_agents.py` on a copy of the setups with two skills."""

    def setUp(self) -> None:
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.template = self.root / "tb" / "setup-agents"
        shutil.copytree(REPOSITORY / "src/shared/python", self.root / "shared" / "python")
        for folder in ("codex", "claude", "antigravity"):
            shutil.copytree(REPOSITORY_ROOT / folder, self.template / folder)
        shutil.copy(REPOSITORY_ROOT / "install_agents.py", self.template)
        for name in ("first-skill", "second-skill"):
            skill = self.template / "skills" / name
            skill.mkdir(parents=True)
            (skill / "SKILL.md").write_text(name, encoding="utf-8")
        self.home = self.root / "home"
        self.home.mkdir()
        spec = importlib.util.spec_from_file_location(
            "shared_install_agents", self.template / "install_agents.py"
        )
        self.shared = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.shared)

    def run_setup(self, names, answers=(), agent_clis=None):
        """Run the shared setup and return its result, output, and questions asked."""
        stream = io.StringIO()
        output = self.shared.TerminalOutput("setup-agents", stream, lambda: "15:29:49", False)
        replies = iter(answers)
        asked = []

        def answer(prompt=""):
            asked.append(prompt)
            return next(replies, "")

        with mock.patch.object(builtins, "input", answer):
            result = self.shared.setup_agents(
                list(names), self.home, output, PLATFORM_NAME, agent_clis or {}
            )
        return result, stream.getvalue(), asked

    def run_with_claude(self, names, answers=(), plugin=None):
        """Run the setup with a found Claude Code and a fake plugin step."""
        with mock.patch.object(claude_skills_plugin, "ensure_plugin", plugin or (lambda *arguments, **options: True)):
            return self.run_setup(names, answers, {"claude": FakeClaudeCli()})

    def test_the_plugin_replaces_the_packaged_skill_copies(self) -> None:
        self.write_home(".claude/skills/first-skill/SKILL.md", "old")
        self.write_home(".claude/skills/my-own/SKILL.md", "mine")

        installed, output, asked = self.run_with_claude(["claude"])

        self.assertTrue(installed)
        self.assertEqual(len(asked), 1)
        self.assertIn(".claude/skills/: first-skill\n", output)
        self.assertEqual(
            sorted(path.name for path in (self.home / ".claude" / "skills").iterdir()), ["my-own"]
        )

    def test_the_plugin_entry_survives_the_new_settings(self) -> None:
        def plugin(agent_path, output_function, **options) -> None:
            self.assertEqual(agent_path, "claude-path")
            self.write_home(".claude/settings.json", '{"enabledPlugins": {"toolbox@my-toolbox": true}}')
            return True

        self.run_with_claude(["claude"], plugin=plugin)

        settings = json.loads((self.home / ".claude" / "settings.json").read_text(encoding="utf-8"))
        self.assertEqual(settings["enabledPlugins"], {"toolbox@my-toolbox": True})

    def test_a_failed_plugin_step_changes_no_claude_file(self) -> None:
        for relative in (".claude/CLAUDE.md", ".claude/skills/first-skill/SKILL.md", ".codex/config.toml"):
            self.write_home(relative, "# mine\n")
        before = self.snapshot()

        def plugin(agent_path, output_function, **options) -> None:
            raise RuntimeError("no network")

        with self.assertRaisesRegex(RuntimeError, "no network"):
            self.run_with_claude(["claude", "codex"], plugin=plugin)

        after = self.snapshot()
        for relative in (".claude/CLAUDE.md", ".claude/skills/first-skill/SKILL.md"):
            self.assertEqual(after.pop(relative), before[relative])
        self.assertEqual([name for name in after if name.startswith(".claude/")], [])
        # The other agents do not depend on the plugin, so they are still set up.
        self.assertNotEqual(after[".codex/config.toml"], before[".codex/config.toml"])

    def link_folder(self, link: Path, target: Path) -> None:
        """Make `link` point at `target`: a junction on Windows, else a symlink."""
        link.parent.mkdir(parents=True, exist_ok=True)
        if sys.platform == "win32":
            import _winapi

            _winapi.CreateJunction(str(target), str(link))
        else:
            os.symlink(target, link, target_is_directory=True)

    def test_a_linked_skills_folder_keeps_its_content(self) -> None:
        self.write_home("elsewhere/first-skill/SKILL.md", "source")
        self.link_folder(self.home / ".claude" / "skills", self.home / "elsewhere")

        installed, output, _ = self.run_with_claude(["claude"])

        self.assertTrue(installed)
        self.assertEqual((self.home / "elsewhere/first-skill/SKILL.md").read_text(encoding="utf-8"), "source")
        self.assertIn("is a link", output)

    def test_a_linked_skill_copy_loses_only_the_link(self) -> None:
        self.write_home("elsewhere/SKILL.md", "source")
        self.link_folder(self.home / ".claude" / "skills" / "first-skill", self.home / "elsewhere")

        self.run_with_claude(["claude"])

        self.assertFalse((self.home / ".claude" / "skills" / "first-skill").exists())
        self.assertEqual((self.home / "elsewhere/SKILL.md").read_text(encoding="utf-8"), "source")

    def installed_settings(self) -> dict:
        return json.loads((self.home / ".claude" / "settings.json").read_text(encoding="utf-8"))

    def test_the_hooks_stay_in_the_settings_until_the_plugin_has_them(self) -> None:
        for provided, expected in ((True, False), (False, True)):
            with self.subTest(provided=provided):
                self.run_with_claude(["claude"], answers=("y",), plugin=lambda *a, **k: provided)

                self.assertEqual("hooks" in self.installed_settings(), expected)

    def test_without_claude_the_old_skills_stay(self) -> None:
        self.write_home(".claude/skills/first-skill/SKILL.md", "old")

        installed, output, asked = self.run_setup(["claude"])

        self.assertTrue(installed)
        self.assertEqual(asked, [])
        self.assertTrue((self.home / ".claude" / "CLAUDE.md").is_file())
        self.assertEqual(
            sorted(path.name for path in (self.home / ".claude" / "skills").iterdir()), ["first-skill"]
        )
        self.assertIn("claude plugin marketplace add MatheusFS-dev/my-toolbox", output)
        self.assertIn("claude plugin install toolbox@my-toolbox --scope user", output)
        self.assertEqual({"UserPromptSubmit", "PostToolUse"}, set(self.installed_settings()["hooks"]))

    def snapshot(self):
        """Return every file under the home directory with its bytes."""
        return {
            path.relative_to(self.home).as_posix(): path.read_bytes()
            for path in self.home.rglob("*")
            if path.is_file()
        }

    def run_script(self, arguments, input_text):
        """Run the entry script with an empty PATH and a temporary home."""
        environment = dict(os.environ, HOME=str(self.home), USERPROFILE=str(self.home),
                           LOCALAPPDATA=str(self.home), PATH="")
        return subprocess.run(
            [sys.executable, str(self.template / "install_agents.py"), *arguments],
            input=input_text, text=True, capture_output=True, env=environment,
            cwd=self.root, timeout=30, check=False,
        )

    def test_setup_lists_replaced_paths_by_agent(self) -> None:
        self.run_setup([])
        for name in ("first-skill", "second-skill"):
            self.write_home(f".claude/skills/{name}/SKILL.md", name)

        installed, output, asked = self.run_with_claude([])

        self.assertTrue(installed)
        self.assertEqual(len(asked), 1)
        prefix = "[15:29:49 setup-agents "
        self.assertEqual(output, "\n".join((
            "",
            prefix + "WARN] These files and folders will be replaced or removed:",
            "\tClaude",
            "\t\t.claude/: CLAUDE.md, settings.json, statusline.py",
            "\t\t.claude/skills/: first-skill, second-skill",
            "\tCodex",
            "\t\t.codex/: config.toml",
            "\t\t.codex/skills/: first-skill, second-skill",
            "\tAntigravity",
            "\t\t.gemini/: GEMINI.md",
            "\t\t.gemini/antigravity-cli/: prompt_reminder.py, settings.json, statusline.py",
            "\t\t.gemini/antigravity-cli/skills/: first-skill, second-skill",
            prefix + "PROMPT] Continue? [Y/n] (default: Y):",
            prefix + "INFO] Setting up Claude...",
            prefix + "INFO] Setting up Codex...",
            prefix + "INFO] Setting up Antigravity...",
            prefix + "INFO] Merged the reminder hook into .gemini/config/hooks.json.",
            prefix + "SUCCESS] Installed Claude, Codex, and Antigravity.",
            "",
        )))

    def test_setup_on_a_clean_home_asks_nothing(self) -> None:
        installed, output, asked = self.run_setup([])

        self.assertTrue(installed)
        self.assertEqual(asked, [])
        self.assertNotIn("WARN", output)

    def test_declining_changes_no_agent(self) -> None:
        self.assertEqual(self.run_script([], "n\nn\nn\n").returncode, 0)
        for relative in (".claude/CLAUDE.md", ".codex/config.toml", ".gemini/GEMINI.md"):
            (self.home / relative).write_text("# mine\n", encoding="utf-8")
        before = self.snapshot()

        result = self.run_script([], "n\nn\nn\nn\n")

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("no files were changed", result.stdout)
        self.assertEqual(self.snapshot(), before)

    def test_invalid_answer_is_asked_again(self) -> None:
        self.run_setup([])

        installed, output, asked = self.run_setup([], answers=("maybe", "n"))

        self.assertFalse(installed)
        self.assertEqual(len(asked), 2)
        self.assertIn("Enter yes, y, no, n, or press Enter for yes.", output)

    def test_only_the_chosen_agents_are_touched(self) -> None:
        installed, output, _ = self.run_setup(["codex"])

        self.assertTrue(installed)
        self.assertEqual(sorted(path.name for path in self.home.iterdir()), [".codex"])
        self.assertNotIn("Claude", output)
        self.assertIn("Installed Codex.", output)

    def test_invalid_hooks_file_stops_every_agent_before_writing(self) -> None:
        hooks_path = self.home / ".gemini" / "config" / "hooks.json"
        hooks_path.parent.mkdir(parents=True)
        hooks_path.write_text("{not json", encoding="utf-8")

        with self.assertRaisesRegex(RuntimeError, "Invalid JSON hooks file"):
            self.run_setup([])

        self.assertEqual(self.snapshot(), {".gemini/config/hooks.json": b"{not json"})

    def write_home(self, relative: str, content: str) -> None:
        """Create one existing file in the home directory."""
        path = self.home / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")

    def test_invalid_codex_config_stops_every_agent_before_writing(self) -> None:
        cases = (
            '[plugins."a@b"]\nenabled = tru\n',
            '[plugins."a@b"]\n\n[plugins."a@b"]\n',
        )
        for content in cases:
            with self.subTest(content=content):
                self.write_home(".codex/config.toml", content)

                with self.assertRaisesRegex(RuntimeError, "Invalid TOML in existing file"):
                    self.run_setup([])

                self.assertEqual(list(self.snapshot()), [".codex/config.toml"])

    def test_codex_plugin_headers_written_another_way_are_kept_once(self) -> None:
        name = "superpowers@openai-curated"
        headers = (
            f'[plugins."{name}"] # mine',
            f"[plugins.'{name}']",
            f'  [ plugins."{name}" ]',
        )
        for header in headers:
            with self.subTest(header=header):
                self.write_home(".codex/config.toml", header + "\nenabled = false\n")

                installed, _, _ = self.run_setup(["codex"])

                self.assertTrue(installed)
                written = (self.home / ".codex" / "config.toml").read_text(encoding="utf-8")
                parsed = CODEX_INSTALLER.tomllib.loads(written)
                self.assertFalse(parsed["plugins"][name]["enabled"])

    def test_invalid_claude_settings_stops_every_agent_before_writing(self) -> None:
        for content in ('{"enabledPlugins": {"a": true},}', '["not an object"]'):
            with self.subTest(content=content):
                self.write_home(".claude/settings.json", content)

                with self.assertRaisesRegex(RuntimeError, "Invalid JSON settings file"):
                    self.run_setup([])

                self.assertEqual(
                    self.snapshot(), {".claude/settings.json": content.encode("utf-8")}
                )

    def test_empty_claude_settings_is_replaced(self) -> None:
        self.write_home(".claude/settings.json", "\n")

        installed, _, _ = self.run_setup(["claude"])

        self.assertTrue(installed)

    def test_enter_replaces_and_creates_no_backup(self) -> None:
        self.run_setup([])
        instructions = self.home / ".claude" / "CLAUDE.md"
        instructions.write_text("mine\n", encoding="utf-8")

        installed, _, _ = self.run_setup([], answers=("",))

        self.assertTrue(installed)
        self.assertNotEqual(instructions.read_text(encoding="utf-8"), "mine\n")
        self.assertEqual([path for path in self.home.rglob("*") if ".backup-" in path.name], [])

    def test_failed_agent_install_stops_before_writing(self) -> None:
        class FailingCli:
            def ensure_installed(self, confirm, output_function):
                raise RuntimeError("Could not install Codex")

        with self.assertRaisesRegex(RuntimeError, "Could not install"):
            self.run_setup([], agent_clis={"codex": FailingCli()})

        self.assertEqual(self.snapshot(), {})

    def test_no_arguments_sets_up_all_agents(self) -> None:
        result = self.run_script([], "n\nn\nn\n")

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Checking installer inputs and destinations...", result.stdout)
        self.assertIn("Installed Claude, Codex, and Antigravity.", result.stdout)

    def test_unknown_agent_name_fails(self) -> None:
        result = self.run_script(["cursor"], "")

        self.assertEqual(result.returncode, 1)
        self.assertIn("Unknown agent: cursor", result.stderr)
        self.assertEqual(list(self.home.iterdir()), [])


if __name__ == "__main__":
    unittest.main()
