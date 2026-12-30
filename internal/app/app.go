package app

import (
	"fmt"
	"github.com/MatheusFS-dev/my-toolbox/internal/protocol"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// ErrCancelled identifies selection or configuration cancellation.
var ErrCancelled = protocol.ErrCancelled

// UI owns interactive selection and typed question rendering.
type UI interface {
	Select(commands []Command) ([]string, error)
	Ask(question Question) (any, error)
	Search(articles []Article) error
	BrowseMacros(macros []Macro, runEnabled bool) (MacroSelection, error)
	BrowsePrompts(prompts []Prompt) (PromptSelection, error)
}

// Executor discovers questions and runs fully configured commands.
type Executor interface {
	Preflight(command Command) error
	Questions(command Command, answers map[string]any, arguments []string) (ProtocolResponse, error)
	Run(command Command, answers map[string]any, arguments []string) error
}

type configuredCommand struct {
	command   Command
	answers   map[string]any
	arguments []string
	skipped   string
}

// App coordinates command parsing, preflight configuration, and execution.
type App struct {
	Catalog            Catalog
	Environment        string
	Platform           string
	UI                 UI
	Executor           Executor
	Output             io.Writer
	Error              io.Writer
	ArticleRoot        string
	MacroRoot          string
	MacroWorkflow      MacroWorkflow
	PromptRoot         string
	PromptWorkflow     PromptWorkflow
	Version            string
	refreshRunner      func(string) error
	componentInstalled func(string) (bool, error)
}

// Execute handles one public tb invocation.
//
// Args:
//   - arguments: Command-line arguments after the executable name. Bare input
//     is invalid; list is the only interactive multi-tool selector.
//
// Returns:
//   - error: Usage, cancellation, configuration, or execution failure.
func (app App) Execute(arguments []string) error {
	if len(arguments) == 0 {
		return fmt.Errorf("missing command; run 'tb list' to select tools or 'tb help' for usage")
	}
	output := app.Output
	if output == nil {
		output = io.Discard
	}
	switch arguments[0] {
	case "__complete":
		if len(arguments) != 1 {
			return fmt.Errorf("tb __complete does not accept arguments")
		}
		names := []string{"help", "list", "macros", "prompts", "search", "uninstall", "update", "version"}
		for _, command := range app.Catalog.Commands {
			if command.SupportsEnvironment(app.Environment) {
				names = append(names, command.Name)
			}
		}
		sort.Strings(names)
		for _, name := range names {
			if _, err := fmt.Fprintln(output, name); err != nil {
				return err
			}
		}
		return nil
	case "help":
		styled, width, err := helpTerminalProperties(output)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(output, renderHelp(filteredCommands(app.Catalog, app.Environment, true), app.Version, width, styled))
		return err
	case "version":
		_, err := fmt.Fprintln(output, app.Version)
		return err
	case "list":
		if len(arguments) != 1 {
			return fmt.Errorf("tb list does not accept arguments")
		}
		listedCommands := filteredCommands(app.Catalog, app.Environment, false)
		selected, err := app.UI.Select(listedCommands)
		if err != nil {
			return err
		}
		if len(selected) == 0 {
			_, err := fmt.Fprintln(output, "No tools selected.")
			return err
		}
		selectedSet := map[string]bool{}
		for _, name := range selected {
			command, exists := app.Catalog.Find(name)
			if !exists || command.Visibility != "list" {
				return fmt.Errorf("selector returned unknown tool %q", name)
			}
			selectedSet[name] = true
		}
		commands := make([]Command, 0, len(selectedSet))
		for _, command := range app.Catalog.Commands {
			if selectedSet[command.Name] {
				commands = append(commands, command)
			}
		}
		return app.executeBatch(commands, nil, output)
	case "search":
		if len(arguments) != 1 {
			return fmt.Errorf("tb search does not accept arguments")
		}
		warnings := app.Error
		if warnings == nil {
			warnings = output
		}
		articles, err := loadArticles(app.ArticleRoot, warnings)
		if err != nil {
			return err
		}
		return app.UI.Search(articles)
	case "macros":
		if len(arguments) != 1 {
			return fmt.Errorf("tb macros does not accept arguments")
		}
		warnings := app.Error
		if warnings == nil {
			warnings = output
		}
		macros, err := loadMacros(app.MacroRoot, warnings)
		if err != nil {
			return err
		}
		selection, err := app.UI.BrowseMacros(macros, true)
		if err != nil {
			return err
		}
		if app.MacroWorkflow == nil {
			return fmt.Errorf("macro workflow is unavailable")
		}
		return app.MacroWorkflow.Execute(selection)
	case "prompts":
		if len(arguments) != 1 {
			return fmt.Errorf("tb prompts does not accept arguments")
		}
		warnings := app.Error
		if warnings == nil {
			warnings = output
		}
		prompts, err := loadPrompts(app.PromptRoot, warnings)
		if err != nil {
			return err
		}
		selection, err := app.UI.BrowsePrompts(prompts)
		if err != nil {
			return err
		}
		if app.PromptWorkflow == nil {
			return fmt.Errorf("prompt workflow is unavailable")
		}
		return app.PromptWorkflow.Execute(selection)
	case "update":
		if len(arguments) != 1 {
			return fmt.Errorf("tb update does not accept arguments")
		}
		command := Command{Name: "update", Description: "Update toolbox", Package: "toolbox", Protocol: "builtin", Environments: []string{app.Environment}}
		if strings.HasPrefix(app.Environment, "linux-") {
			command.Requirements = map[string][]string{app.Environment: {"bash"}}
		}
		if err := app.Executor.Preflight(command); err != nil {
			return fmt.Errorf("preflight update: %w", err)
		}
		if err := app.Executor.Run(command, map[string]any{}, nil); err != nil {
			return err
		}
		return app.refreshRemembered(output)
	case "uninstall":
		if len(arguments) != 1 {
			return fmt.Errorf("tb uninstall does not accept arguments")
		}
		answer, err := app.UI.Ask(Question{
			ID:       "confirm-uninstall",
			Type:     "confirm",
			Title:    "Uninstall my-toolbox and remove all installed versions?",
			Default:  false,
			Required: questionRequired(false),
		})
		if err != nil {
			return err
		}
		confirmed, valid := answer.(bool)
		if !valid {
			return fmt.Errorf("uninstall confirmation returned an invalid answer")
		}
		if !confirmed {
			_, err := fmt.Fprintln(output, "Uninstall cancelled.")
			return err
		}
		for _, name := range []string{"uninstall-monitor", "uninstall-stress-gpu"} {
			if app.componentInstalled == nil {
				continue
			}
			installed, err := app.componentInstalled(name)
			if err != nil {
				return err
			}
			if !installed {
				continue
			}
			remove, err := app.confirmComponentUninstall(name)
			if err != nil {
				return err
			}
			if remove {
				command := Command{Name: name, Description: "Uninstall component", Package: "toolbox", Protocol: "builtin"}
				if err := app.Executor.Run(command, map[string]any{}, nil); err != nil {
					return err
				}
			}
		}
		command := Command{Name: "uninstall", Description: "Uninstall toolbox", Package: "toolbox", Protocol: "builtin"}
		return app.Executor.Run(command, map[string]any{}, nil)
	default:
		command, exists := app.Catalog.Find(arguments[0])
		if !exists {
			return fmt.Errorf("unknown command %q; run 'tb help' for usage", arguments[0])
		}
		if !command.SupportsEnvironment(app.Environment) {
			return fmt.Errorf("command %q is not supported in %s", command.Name, app.Environment)
		}
		if command.Name == "local-llm" && len(arguments) > 1 {
			subcommand := arguments[1]
			if subcommand == "maestro-mcp" || subcommand == "maestro-context" || subcommand == "maestro-guard" || subcommand == "job" {
				return app.Executor.Run(command, map[string]any{}, arguments[1:])
			}
		}
		return app.executeBatch([]Command{command}, arguments[1:], output)
	}
}

func (app App) executeBatch(commands []Command, directArguments []string, output io.Writer) error {
	// Complete every questionnaire first so cancellation cannot leave a partial
	// multi-tool batch on disk.
	configured := make([]configuredCommand, 0, len(commands))
	for _, command := range commands {
		arguments := []string(nil)
		if len(commands) == 1 {
			arguments = directArguments
		}
		if command.Name == "uninstall-monitor" || command.Name == "uninstall-stress-gpu" {
			confirmed, err := app.confirmComponentUninstall(command.Name)
			if err != nil {
				return err
			}
			if !confirmed {
				configured = append(configured, configuredCommand{command: command, skipped: "uninstall cancelled"})
				continue
			}
		}
		answers, skipped, err := app.configure(command, arguments)
		if err != nil {
			return fmt.Errorf("configure %s: %w", command.Name, err)
		}
		configured = append(configured, configuredCommand{
			command:   command,
			answers:   answers,
			arguments: arguments,
			skipped:   skipped,
		})
	}

	executed := []string{}
	skipped := []string{}
	selfReportedLifecycle := len(configured) == 1 && (configured[0].command.Name == "overleaf-sync" || configured[0].command.Name == "ssh-tools")
	for index, configuredTool := range configured {
		if configuredTool.skipped != "" {
			if err := rememberTool(app.Platform, configuredTool.command.Name); err != nil {
				return err
			}
			skipped = append(skipped, fmt.Sprintf("%s (%s)", configuredTool.command.Name, configuredTool.skipped))
			continue
		}
		if err := app.Executor.Preflight(configuredTool.command); err != nil {
			notRun := make([]string, 0, len(configured)-index-1)
			allSkipped := append([]string(nil), skipped...)
			for _, remaining := range configured[index+1:] {
				if remaining.skipped != "" {
					allSkipped = append(allSkipped, fmt.Sprintf("%s (%s)", remaining.command.Name, remaining.skipped))
				} else {
					notRun = append(notRun, remaining.command.Name)
				}
			}
			if !selfReportedLifecycle {
				printSummary(output, executed, configuredTool.command.Name, allSkipped, notRun)
			}
			return fmt.Errorf("preflight %s: %w", configuredTool.command.Name, err)
		}
		if err := app.Executor.Run(configuredTool.command, configuredTool.answers, configuredTool.arguments); err != nil {
			notRun := make([]string, 0, len(configured)-index-1)
			allSkipped := append([]string(nil), skipped...)
			for _, remaining := range configured[index+1:] {
				if remaining.skipped != "" {
					allSkipped = append(allSkipped, fmt.Sprintf("%s (%s)", remaining.command.Name, remaining.skipped))
				} else {
					notRun = append(notRun, remaining.command.Name)
				}
			}
			if !selfReportedLifecycle {
				printSummary(output, executed, configuredTool.command.Name, allSkipped, notRun)
			}
			return fmt.Errorf("execute %s: %w", configuredTool.command.Name, err)
		}
		if err := rememberTool(app.Platform, configuredTool.command.Name); err != nil {
			return err
		}
		executed = append(executed, configuredTool.command.Name)
	}
	if !selfReportedLifecycle {
		printSummary(output, executed, "", skipped, nil)
	}
	return nil
}

func (app App) confirmComponentUninstall(name string) (bool, error) {
	titles := map[string]string{
		"uninstall-monitor":    "Remove the toolbox-owned Monitor runtime and launcher? Configuration will be preserved.",
		"uninstall-stress-gpu": "Remove the toolbox-owned stress-gpu runtime and launcher?",
	}
	answer, err := app.UI.Ask(Question{ID: "confirm-" + name, Type: "confirm", Title: titles[name], Default: false, Required: questionRequired(false)})
	if err != nil {
		return false, err
	}
	confirmed, valid := answer.(bool)
	if !valid {
		return false, fmt.Errorf("%s confirmation returned an invalid answer", name)
	}
	return confirmed, nil
}

func (app App) refreshRemembered(output io.Writer) error {
	activeRoot, err := activeToolboxRoot(app.Platform)
	if err != nil {
		return err
	}
	activeCatalog, err := LoadCatalogFile(filepath.Join(activeRoot, "commands.json"))
	if err != nil {
		return fmt.Errorf("load active toolbox catalog: %w", err)
	}
	names, err := rememberedCatalogTools(app.Platform, activeCatalog, app.Environment)
	if err != nil {
		return err
	}
	runner := app.refreshRunner
	if runner == nil {
		warnings := app.Error
		if warnings == nil {
			warnings = output
		}
		runner = func(name string) error { return runActiveTool(app.Platform, name, output, warnings) }
	}
	if monitor, exists := activeCatalog.Find("install-monitor"); exists && monitor.SupportsEnvironment(app.Environment) {
		needed, err := monitorUpdateNeeded(activeRoot)
		if err != nil {
			return err
		}
		if needed {
			if _, err := fmt.Fprintln(output, "Updating installed Monitor."); err != nil {
				return err
			}
			if err := runner("install-monitor"); err != nil {
				printSummary(output, nil, "install-monitor", nil, names)
				return err
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(output, "Remembered global tools: %s\n", joinNames(names)); err != nil {
		return err
	}
	answer, err := app.UI.Ask(Question{ID: "refresh-remembered-tools", Type: "confirm", Title: "Rerun all remembered global tools?", Default: false, Required: questionRequired(false)})
	if err != nil {
		return err
	}
	confirmed, valid := answer.(bool)
	if !valid {
		return fmt.Errorf("refresh confirmation returned an invalid answer")
	}
	if !confirmed {
		return nil
	}
	for index, name := range names {
		if err := runner(name); err != nil {
			printSummary(output, names[:index], name, nil, names[index+1:])
			return err
		}
	}
	printSummary(output, names, "", nil, nil)
	return nil
}

func (app App) configure(command Command, arguments []string) (map[string]any, string, error) {
	answers := map[string]any{}
	seenQuestions := map[string]bool{}
	for {
		response, err := app.Executor.Questions(command, answers, arguments)
		if err != nil {
			return nil, "", err
		}
		switch response.Status {
		case "ready":
			return answers, "", nil
		case "skipped":
			if response.Reason == "" {
				return nil, "", fmt.Errorf("skipped response is missing a reason")
			}
			return answers, response.Reason, nil
		case "question":
			if response.Question == nil || response.Question.ID == "" {
				return nil, "", fmt.Errorf("question response is malformed")
			}
			if seenQuestions[response.Question.ID] {
				return nil, "", fmt.Errorf("repeated question ID %q", response.Question.ID)
			}
			seenQuestions[response.Question.ID] = true
			answer, err := app.UI.Ask(*response.Question)
			if err != nil {
				return nil, "", err
			}
			if answer == nil {
				return nil, "", fmt.Errorf("question %q returned no answer", response.Question.ID)
			}
			answers[response.Question.ID] = answer
		default:
			return nil, "", fmt.Errorf("unexpected adapter status %q", response.Status)
		}
	}
}

func printSummary(output io.Writer, executed []string, failed string, skipped []string, notRun []string) {
	if len(executed) > 0 {
		fmt.Fprintf(output, "executed: %s\n", joinNames(executed))
	}
	if failed != "" {
		fmt.Fprintf(output, "failed: %s\n", failed)
	}
	if len(skipped) > 0 {
		fmt.Fprintf(output, "skipped: %s\n", joinNames(skipped))
	}
	if len(notRun) > 0 {
		fmt.Fprintf(output, "not run: %s\n", joinNames(notRun))
	}
}

func joinNames(names []string) string {
	joined := ""
	for index, name := range names {
		if index > 0 {
			joined += ", "
		}
		joined += name
	}
	return joined
}
