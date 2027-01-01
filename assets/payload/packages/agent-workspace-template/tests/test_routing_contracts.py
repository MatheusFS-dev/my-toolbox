"""Contract tests for routing plots and non-plot scientific figures."""

import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import unittest


ROOT = Path(__file__).resolve().parents[1]


def _load_toml_parser():
    """Return stdlib `tomllib`, or the bundled Tomli package on Python < 3.11.

    Returns:
        module: Parser module exposing `loads`.
    """
    try:
        import tomllib
    except ModuleNotFoundError:
        package_root = ROOT / "setup-codex" / "scripts" / "linux" / "python3" / "_vendor" / "tomli"
        spec = importlib.util.spec_from_file_location(
            "_routing_bundled_tomli",
            package_root / "__init__.py",
            submodule_search_locations=[str(package_root)],
        )
        tomllib = importlib.util.module_from_spec(spec)
        sys.modules[spec.name] = tomllib
        spec.loader.exec_module(tomllib)
    return tomllib


tomllib = _load_toml_parser()
PROMPT_REMINDER = (
    "Apply global gates: code/debug=Superpowers (even small edits). "
    "plot=Superpowers+plot-smith. research=no Superpowers. paper=scribe. "
    "README=readme-smith. any explanation/summary/report=debriefer, no Superpowers. "
    "spec/plan created or updated=debriefer spec-plan-review in chat. docs=docs/. "
    "test scripts=tests/agents/<area>/ unless user path. "
    "long jobs=no polling, follow long-running commands gate. "
    "advice=state the recommendation and reason, never I would. "
    "judge sources by quality, never by language. "
    "if asked: ingest=ingest-context, handoff=baton-pass."
)


def read(relative_path: str) -> str:
    """Return one repository policy file as lowercase text.

    Args:
        relative_path: Repository-relative path to the policy file.

    Returns:
        Lowercase file contents for case-insensitive contract checks.
    """
    return (ROOT / relative_path).read_text(encoding="utf-8").lower()


class RoutingContractTest(unittest.TestCase):
    """Keep plot routing distinct from conceptual-figure routing."""

    def test_repeated_misunderstanding_gate_requests_clarification(self) -> None:
        """Stop repeated wrong-scope answers until the user's intent is clear."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn("## repeated misunderstanding gate", instructions)
        self.assertIn("after an earlier correction", instructions)
        self.assertIn("a first correction alone", instructions)
        self.assertIn("apologize directly", instructions)
        self.assertIn("reread the relevant user request, corrections, and references", instructions)
        self.assertIn("treat prior assistant interpretations as hypotheses", instructions)
        self.assertIn("simple example outputs", instructions)
        self.assertIn("resume when the answers resolve the uncertainty", instructions)
        self.assertIn("do not require an extra confirmation", instructions)

    def test_global_gate_routes_explanations_and_reports_to_debriefer(self) -> None:
        """Route chat explanations and reports to the debriefer, never papers."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn("## explanations and reports gate", instructions)
        self.assertIn("`debriefer` skill", instructions)
        self.assertIn("explanations given to the user in the chat", instructions)
        self.assertIn("never activate this gate for writing or editing papers", instructions)
        self.assertIn("explaining a paper", instructions)
        self.assertIn("`docs/reports/`", instructions)
        self.assertNotIn("explain the code step by step", instructions)

    def test_debriefer_loads_one_case_file_per_request_type(self) -> None:
        """Keep each report type in its own file so only one loads at a time."""
        skill = read("skills/debriefer/SKILL.md")
        cases = (
            "test-results",
            "analysis",
            "investigation",
            "paper-method",
            "proposal",
            "explanation",
            "general",
            "spec-plan-review",
        )

        self.assertIn("name: debriefer", skill)
        self.assertIn("read only the one case file", skill)
        for case in cases:
            path = f"references/cases/{case}.md"
            self.assertIn(path, skill)
            case_text = read(f"skills/debriefer/{path}")
            self.assertIn("open with", case_text)
            self.assertIn("saved report headings", case_text)

    def test_debriefer_teaches_in_plain_didactic_style(self) -> None:
        """Keep the plain, example-first teaching voice the user approved."""
        skill = read("skills/debriefer/SKILL.md")
        example = read("skills/debriefer/references/style-example.md")

        self.assertIn("every explanation or summary", skill)
        self.assertIn("references/style-example.md", skill)
        self.assertIn("set the scene first", skill)
        self.assertIn("show first, conclude after", skill)
        self.assertIn("ask the reader's question out loud", skill)
        self.assertIn("plain words over technical terms", skill)
        self.assertNotIn("not a beginner lesson", skill)
        self.assertIn("you can't tell", example)
        self.assertIn("every explanation or summary", read("setup-claude/instructions/global.md"))

    def test_spec_and_plan_updates_trigger_a_chat_review_summary(self) -> None:
        """Summarize every new or changed spec or plan without editing it."""
        instructions = read("setup-claude/instructions/global.md")
        skill = read("skills/debriefer/SKILL.md")
        case = read("skills/debriefer/references/cases/spec-plan-review.md")

        self.assertIn("### spec and plan review subgate", instructions)
        self.assertIn("`references/cases/spec-plan-review.md`", instructions)
        self.assertIn("before asking the user to approve", instructions)
        self.assertIn("only task checkboxes or progress marks changed", instructions)
        self.assertIn("never edit the spec or plan", instructions)
        self.assertIn("use its template instead of steps 3 to 5", skill)
        for section in (
            "in short",
            "what changed since the last version",
            "what changes for you",
            "step by step",
            "tools and files",
            "decisions to check",
            "risks and limits",
            "not included",
            "needs your answer",
        ):
            self.assertIn(f"\n{section}", case)

    def test_global_response_style_limits_bold_repetition_and_empty_remarks(self) -> None:
        """Limit bold and filler while protecting details that matter."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn("do not use bold in responses or reports unless", instructions)
        self.assertIn("inline label with a colon, not a period", instructions)
        self.assertIn("state each point once", instructions)
        self.assertIn(
            "keep every detail that affects the result, a decision, or a risk",
            instructions,
        )
        self.assertIn("when unsure whether a detail matters, keep it", instructions)
        self.assertIn("cut only empty remarks", instructions)

    def test_reports_gate_excludes_superpowers_but_keeps_specs_and_plans(self) -> None:
        """Keep Superpowers out of reports without changing specs and plans."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn(
            "do not use the superpowers plugin or its skills for explanations or "
            "reports",
            instructions,
        )
        self.assertIn("specs and plans still use superpowers", instructions)

    def test_debriefer_files_do_not_model_bold(self) -> None:
        """Keep bold out of every file the agent reads as a style model."""
        files = sorted((ROOT / "skills" / "debriefer").rglob("*.md"))

        self.assertGreater(len(files), 1)
        for path in files:
            self.assertNotIn("**", path.read_text(encoding="utf-8"), str(path))

    def test_global_instructions_and_skills_forbid_and_omit_emojis(self) -> None:
        """Keep emojis out of global instructions, debriefer, and skill markdown."""
        instructions = read("setup-claude/instructions/global.md")
        debriefer = " ".join(read("skills/debriefer/SKILL.md").split())

        self.assertIn(
            "do not use emojis in responses, reports, or skills unless the user asks",
            instructions,
        )
        self.assertIn("without bold or emojis", debriefer)
        self.assertIn("use emojis only when the user asks", debriefer)

        def find_emojis(text: str) -> list[str]:
            """Return any emoji code points present in text."""
            found = []
            for ch in text:
                cp = ord(ch)
                if (
                    0x1F300 <= cp <= 0x1FAFF
                    or 0x2600 <= cp <= 0x27BF
                    or cp in (0x2B50, 0x2B55, 0xFE0F)
                ):
                    found.append(f"{ch!r} (U+{cp:04X})")
            return found

        folders = [ROOT / "skills"] + [
            ROOT / setup / "instructions"
            for setup in ("setup-codex", "setup-claude", "setup-antigravity")
        ]
        markdown_files = sorted(
            path
            for folder in folders
            for path in folder.rglob("*.md")
            if not path.is_relative_to(ROOT / "skills" / "readme-smith" / "template")
        )
        self.assertGreater(len(markdown_files), 1)
        for path in markdown_files:
            emojis = find_emojis(path.read_text(encoding="utf-8"))
            self.assertEqual(emojis, [], f"{path} contains emojis: {emojis}")

    def test_debriefer_saved_reports_are_neutral_and_free_of_front_matter(self) -> None:
        """Keep saved reports impersonal, without filler sections or questions."""
        skill = " ".join(read("skills/debriefer/SKILL.md").split())

        self.assertIn("neutral third person", skill)
        self.assertIn("sets what gets explained, not who is addressed", skill)
        self.assertIn(
            "no audience line, status line, glossary, or separate summary section",
            skill,
        )
        self.assertIn("ask in the chat, never in the file", skill)

    def test_debriefer_keeps_specific_gaps_and_drops_generic_disclaimers(self) -> None:
        """Require each reported gap to be specific instead of removing gaps."""
        skill = " ".join(read("skills/debriefer/SKILL.md").split())

        self.assertIn("never drop a limit, failure, or assumption", skill)
        for case in ("analysis", "test-results"):
            text = " ".join(read(f"skills/debriefer/references/cases/{case}.md").split())
            self.assertIn("name each specific gap and what it could change", text)

    def test_debriefer_recommends_once_and_keeps_one_name_per_thing(self) -> None:
        """Stop the closing recommendation and shifting terms from returning."""
        skill = " ".join(read("skills/debriefer/SKILL.md").split())

        self.assertIn("recommend one option once", skill)
        self.assertIn(
            "if the opening already did, end with new information or stop", skill
        )
        self.assertNotIn("give a clear recommendation when there is a choice", skill)
        self.assertIn(
            "pick one name per thing when it first appears, and use only that "
            "name after",
            skill,
        )

    def test_ai_attribution_is_disabled(self) -> None:
        """Keep AI names out of commits and pull requests."""
        instructions = read("setup-claude/instructions/global.md")
        settings = json.loads(
            (ROOT / "setup-claude" / "configs" / "settings.json").read_text(encoding="utf-8")
        )

        self.assertIn("never add ai attribution to commits", instructions)
        self.assertIn("`co-authored-by`", instructions)
        self.assertEqual(
            settings["attribution"], {"commit": "", "pr": "", "sessionUrl": False}
        )

    def test_explainer_video_keeps_only_the_named_mp4_by_default(self) -> None:
        """Delete video sources by default and honor a request to keep them."""
        instructions = read("setup-claude/instructions/global.md")
        skill = read("skills/teach-me-im-an-idiot/SKILL.md")
        video = read("skills/teach-me-im-an-idiot/references/video.md")

        for text in (instructions, skill, video):
            self.assertIn("<topic-slug>.mp4", text)
            self.assertIn("asks to keep", text)
        self.assertIn("video-build", video)
        self.assertNotIn("deliver the whole project folder", video)

    def test_global_gate_routes_explicit_context_handoffs_to_the_skill(self) -> None:
        """Route only explicit session preservation and restoration requests."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn("## session handoff gate", instructions)
        self.assertIn("`baton-pass` skill", instructions)
        self.assertIn("handoff context", instructions)
        self.assertIn("save, checkpoint, or preserve session context", instructions)
        self.assertIn("load, resume, or restore session context", instructions)
        self.assertIn("ordinary progress updates or summaries", instructions)

    def test_global_gate_routes_only_axes_based_data_displays_to_plotting(self) -> None:
        """Route nested plots while excluding conceptual diagrams."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn(
            "`plot-smith` skill when creating, modifying, styling, or "
            "reviewing plots, graphs, charts, axes-based data displays, or results "
            "visualizations",
            instructions,
        )
        self.assertIn(
            "plotting is nested inside a coding, debugging, research, or writing task",
            instructions,
        )
        self.assertIn(
            "do not use the plotting skill for conceptual illustrations, architecture "
            "diagrams, system diagrams, or data-flow diagrams",
            instructions,
        )
        self.assertIn(
            "explicit user request for another skill or method overrides this default "
            "routing",
            instructions,
        )

    def test_plot_skill_excludes_non_plot_figures_and_preserves_override(self) -> None:
        """Prevent the plotting skill from claiming diagrams or user overrides."""
        skill = read("skills/plot-smith/SKILL.md")

        self.assertIn(
            "use this skill for axes-based data displays and results visualizations",
            skill,
        )
        self.assertIn(
            "do not use it for conceptual illustrations, architecture or system "
            "diagrams, or data-flow diagrams",
            skill,
        )
        self.assertIn(
            "explicit user request for another skill or method overrides this default "
            "routing",
            skill,
        )

    def test_scribe_routes_paper_visuals_by_visual_type(self) -> None:
        """Send manuscript charts to plotting and diagrams to figure creation."""
        skill = read("skills/scribe/SKILL.md")

        self.assertIn(
            "route plots, graphs, charts, axes-based data displays, and results "
            "visualizations to `plot-smith`",
            skill,
        )
        self.assertIn(
            "route non-plot paper visuals, including conceptual illustrations, "
            "architecture or system diagrams, and data-flow diagrams, to "
            "`paper-illustrator`",
            skill,
        )
        self.assertIn(
            "explicit user request for another skill or method overrides this default "
            "routing",
            skill,
        )

    def test_scribe_coloring_marks_only_exact_revised_spans(self) -> None:
        """Keep unchanged manuscript text outside blue revision markup."""
        skill = read("skills/scribe/SKILL.md")
        style_guide = read("skills/scribe/references/scribe-style-guide.md")
        response_workflow = read("skills/scribe/references/workflows/responding-to-reviewers.md")
        response_template = read("skills/scribe/assets/response-letter.tex")

        self.assertIn("only the exact modified or added span", skill)
        self.assertIn("never wrap an entire paragraph in blue", skill)
        self.assertIn("keep unchanged text outside blue revision markup", style_guide)
        self.assertIn("never wrap an entire paragraph in blue", style_guide)
        self.assertIn("only the exact changed or added span in blue", response_workflow)
        self.assertIn("leave retained context uncolored", response_workflow)
        self.assertNotIn(
            r"\newenvironment{revisionexcerpt}{\begingroup\color{blue}}{\endgroup}",
            response_template,
        )


class PromptReminderContractTest(unittest.TestCase):
    """Keep the per-prompt reminder aligned with the global gates."""

    def test_coding_gate_covers_small_edits(self) -> None:
        """Require Superpowers for small coding edits as well."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn(
            "use the superpowers plugin and its applicable skills for coding tasks, "
            "including small edits, unless the user explicitly requests otherwise.",
            instructions,
        )

    def test_claude_settings_install_the_prompt_reminder_hook(self) -> None:
        """Install the reminder as a Claude UserPromptSubmit command hook."""
        settings = json.loads(
            (ROOT / "setup-claude" / "configs" / "settings.json").read_text(encoding="utf-8")
        )

        entries = settings["hooks"]["UserPromptSubmit"]
        commands = [
            handler["command"] for entry in entries for handler in entry["hooks"]
        ]
        self.assertEqual(len(commands), 1)
        self.assertIn(PROMPT_REMINDER, commands[0])

    def run_spec_plan_hook(self, file_path: str, content: str = "") -> str:
        """Run the Claude spec and plan hook for one edited file.

        Args:
            file_path: Path reported by the Write or Edit tool.
            content: File content reported by the tool.

        Returns:
            str: Text the hook printed on standard output.
        """
        settings = json.loads(
            (ROOT / "setup-claude" / "configs" / "settings.json").read_text(encoding="utf-8")
        )
        (entry,) = settings["hooks"]["PostToolUse"]
        self.assertEqual(entry["matcher"], "Write|Edit")
        (handler,) = entry["hooks"]
        payload = {"tool_input": {"file_path": file_path, "content": content}}
        result = subprocess.run(
            ["sh", "-c", handler["command"]],
            input=json.dumps(payload, separators=(",", ":")),
            capture_output=True,
            text=True,
            timeout=10,
            check=False,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        return result.stdout

    @unittest.skipIf(sys.platform == "win32", "requires a POSIX shell")
    def test_claude_hook_requests_a_review_for_specs_and_plans(self) -> None:
        """Add context when a Superpowers spec or plan is written."""
        for path in (
            "/repo/docs/superpowers/specs/2026-01-01-login-design.md",
            "docs/superpowers/plans/2026-01-01-login.md",
            "C:\\repo\\docs\\superpowers\\plans\\2026-01-01-login.md",
        ):
            output = json.loads(self.run_spec_plan_hook(path))["hookSpecificOutput"]

            self.assertEqual(output["hookEventName"], "PostToolUse", path)
            self.assertIn("spec-plan-review", output["additionalContext"], path)

    @unittest.skipIf(sys.platform == "win32", "requires a POSIX shell")
    def test_claude_hook_ignores_other_files(self) -> None:
        """Stay silent for other files, even when they mention a plan path."""
        mention = '"file_path":"docs/superpowers/plans/a.md"'

        self.assertEqual(self.run_spec_plan_hook("/repo/src/app.py", mention), "")
        self.assertEqual(self.run_spec_plan_hook("/repo/docs/plans.md"), "")

    def test_claude_settings_disable_background_worktree_isolation(self) -> None:
        """Let background sessions edit the main checkout in every repository."""
        settings = json.loads(
            (ROOT / "setup-claude" / "configs" / "settings.json").read_text(encoding="utf-8")
        )

        self.assertEqual(settings["worktree"], {"bgIsolation": "none"})

    def test_codex_template_installs_the_prompt_reminder_hook(self) -> None:
        """Install the same reminder as a Codex UserPromptSubmit command hook."""
        template = (ROOT / "setup-codex" / "configs" / "config.toml.template").read_text(
            encoding="utf-8"
        )

        config = tomllib.loads(template)

        handlers = [
            handler
            for entry in config["hooks"]["UserPromptSubmit"]
            for handler in entry["hooks"]
        ]
        self.assertEqual(len(handlers), 1)
        self.assertEqual(handlers[0]["type"], "command")
        self.assertIn(PROMPT_REMINDER, handlers[0]["command"])
        self.assertIn(PROMPT_REMINDER, handlers[0]["command_windows"])

    def test_global_rules_accept_sources_in_any_language(self) -> None:
        """Never let the language of a source count against it."""
        instructions = read("setup-claude/instructions/global.md")

        self.assertIn("never a problem, whatever that language is", instructions)
        self.assertIn("judge it only by quality and relevance", instructions)
        self.assertNotIn("english material", instructions)
        self.assertIn("only when the user asked for a specific one", instructions)

    def test_global_rules_reject_hypothetical_personal_advice(self) -> None:
        """State advice with its reason and keep the first person for facts."""
        instructions = read("setup-claude/instructions/global.md")

        for phrase in ("i would", "i'd go with", "eu deixaria", "eu escolheria", "prefiro"):
            self.assertIn(phrase, instructions)
        self.assertIn("keep the first person for actions taken", instructions)

    def test_antigravity_hook_template_runs_the_reminder_script(self) -> None:
        """Register the reminder script on the PreInvocation event."""
        hooks = json.loads(
            (ROOT / "setup-antigravity" / "configs" / "hooks.json").read_text(encoding="utf-8")
        )

        self.assertEqual(list(hooks), ["global-instructions-reminder"])
        handlers = hooks["global-instructions-reminder"]["PreInvocation"]
        self.assertEqual(len(handlers), 1)
        self.assertEqual(handlers[0]["type"], "command")
        self.assertIn("prompt_reminder.py", handlers[0]["command"])

    def run_reminder_script(self, stdin_text: str) -> subprocess.CompletedProcess:
        """Run the Antigravity reminder script with one stdin payload.

        Args:
            stdin_text: Raw text sent to the hook on standard input.

        Returns:
            subprocess.CompletedProcess: Captured exit code and output.
        """
        return subprocess.run(
            [sys.executable, "-I", str(ROOT / "setup-antigravity" / "configs" / "prompt_reminder.py")],
            input=stdin_text,
            capture_output=True,
            text=True,
            timeout=10,
            check=False,
        )

    def test_antigravity_script_injects_once_per_user_prompt(self) -> None:
        """Inject on the first model call of a prompt and stay silent afterwards."""
        first = self.run_reminder_script(json.dumps({"invocationNum": 0}))
        later = self.run_reminder_script(json.dumps({"invocationNum": 1}))

        self.assertEqual(first.returncode, 0)
        self.assertEqual(
            json.loads(first.stdout),
            # Antigravity appends its subagent rule to the shared reminder.
            {"injectSteps": [{"ephemeralMessage": PROMPT_REMINDER + (
                " subagents: pass invoke_subagent a model by name, search and logs=Gemini Helium (Low), "
                "default=Gemini Helium (Medium), multi-file edits or tests=Gemini Helium (High), "
                "hard review=Gemini Neon (Medium), if unavailable=inherit, never set model in agent files."
            )}]},
        )
        self.assertEqual(later.returncode, 0)
        self.assertEqual(later.stdout, "")

    def test_antigravity_script_ignores_unreadable_input(self) -> None:
        """Never break an Antigravity turn because of malformed hook input."""
        for stdin_text in ("", "{not json", "[]", json.dumps({"other": 1})):
            result = self.run_reminder_script(stdin_text)

            self.assertEqual(result.returncode, 0, stdin_text)
            self.assertEqual(result.stdout, "", stdin_text)

    def test_reminder_is_agent_neutral(self) -> None:
        """Avoid naming a specific agent or instruction file in the reminder."""
        reminder = PROMPT_REMINDER.lower()

        for name in ("claude", "codex", "gemini", "antigravity", "opencode", ".md"):
            self.assertNotIn(name, reminder)


if __name__ == "__main__":
    unittest.main()
