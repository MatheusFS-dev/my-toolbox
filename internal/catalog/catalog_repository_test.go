package catalog

import (
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestREADMERequirementLinesMatchResolvedRepositoryCatalog(t *testing.T) {
	catalog, err := LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(content), "\n")
	for _, command := range catalog.Commands {
		bullet := "- `" + command.Name + "`"
		lineIndex := -1
		for index, line := range lines {
			if strings.HasPrefix(line, bullet) {
				lineIndex = index
				break
			}
		}
		if lineIndex < 0 {
			t.Fatalf("README is missing catalog entry %s", command.Name)
		}
		expected, err := expectedREADMERequirementLine(command)
		if err != nil {
			t.Fatal(err)
		}
		if expected == "" {
			if lineIndex+1 < len(lines) && strings.HasPrefix(lines[lineIndex+1], "  Requires:") {
				t.Fatalf("README gives %s a requirement line, want none", command.Name)
			}
			continue
		}
		if lineIndex+1 >= len(lines) || !strings.HasPrefix(lines[lineIndex+1], "  Requires:") {
			t.Fatalf("README is missing requirement line after %s", command.Name)
		}
		documented := documentedREADMERequirement(lines[lineIndex+1])
		if documented != expected {
			t.Fatalf("README requirement for %s = %q, want %q", command.Name, documented, expected)
		}
	}
}

func documentedREADMERequirement(line string) string {
	return strings.ReplaceAll(strings.TrimSuffix(line, "\r"), "`", "")
}

func TestDocumentedREADMERequirementAcceptsWindowsLineEnding(t *testing.T) {
	got := documentedREADMERequirement("  Requires: `Bash`.\r")
	const want = "  Requires: Bash."
	if got != want {
		t.Fatalf("documentedREADMERequirement() = %q, want %q", got, want)
	}
}

func TestExpectedREADMERequirementLineKeepsLaterEnvironmentRequirements(t *testing.T) {
	command := Command{
		Name:         "windows-optional",
		Protocol:     "builtin",
		Environments: []string{"linux-native", "windows"},
		Requirements: map[string][]string{"windows": {"winget"}},
	}
	got, err := expectedREADMERequirementLine(command)
	if err != nil {
		t.Fatal(err)
	}
	const want = "  Requires: WinGet (Windows)."
	if got != want {
		t.Fatalf("expectedREADMERequirementLine() = %q, want %q", got, want)
	}
}

func expectedREADMERequirementLine(command Command) (string, error) {
	type requirementGroup struct {
		text         string
		environments []string
	}
	groups := []requirementGroup{}
	for _, environment := range command.Environments {
		capabilities, err := ResolveRequirements(command, environment)
		if err != nil {
			return "", err
		}
		labels := make([]string, len(capabilities))
		for index, capability := range capabilities {
			labels[index] = capability.Label
		}
		text := strings.Join(labels, "; ")
		if text == "" {
			continue
		}
		groupIndex := -1
		for index := range groups {
			if groups[index].text == text {
				groupIndex = index
				break
			}
		}
		if groupIndex < 0 {
			groups = append(groups, requirementGroup{text: text, environments: []string{environment}})
		} else {
			groups[groupIndex].environments = append(groups[groupIndex].environments, environment)
		}
	}
	if len(groups) == 0 {
		return "", nil
	}
	parts := make([]string, len(groups))
	for index, group := range groups {
		parts[index] = group.text
		if len(groups) > 1 || len(group.environments) != len(command.Environments) {
			parts[index] += " (" + readmeEnvironmentName(group.environments) + ")"
		}
	}
	return "  Requires: " + strings.Join(parts, "; ") + ".", nil
}

func readmeEnvironmentName(environments []string) string {
	if reflect.DeepEqual(environments, []string{"linux-native", "linux-wsl"}) {
		return "Linux/WSL"
	}
	names := make([]string, len(environments))
	for index, environment := range environments {
		names[index] = map[string]string{
			"linux-native": "Linux",
			"linux-wsl":    "WSL",
			"windows":      "Windows",
		}[environment]
	}
	return strings.Join(names, "/")
}

func TestLoadCatalogRejectsInvalidCommands(t *testing.T) {
	// A broken validator could expose reserved names or platform-incomplete
	// tools that cannot execute from one of the published archives.
	tests := []struct {
		name string
		json string
		want string
	}{
		{"duplicate", `{"commands":[{"name":"a","category":"Test","description":"A","package":"p","visibility":"list","protocol":"builtin","environments":["linux-native","linux-wsl","windows"],"entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}},{"name":"a","category":"Test","description":"B","package":"p","visibility":"list","protocol":"builtin","environments":["linux-native","linux-wsl","windows"],"entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`, "duplicate"},
		{"reserved", `{"commands":[{"name":"list","description":"A","package":"p","visibility":"list","protocol":"builtin","entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`, "reserved"},
		{"search reserved", `{"commands":[{"name":"search","description":"A","package":"p","visibility":"list","protocol":"builtin","entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`, "reserved"},
		{"description", `{"commands":[{"name":"a","description":"","package":"p","visibility":"list","protocol":"builtin","entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`, "description"},
		{"missing visibility", `{"commands":[{"name":"a","description":"A","package":"p","protocol":"builtin","entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`, "visibility"},
		{"invalid visibility", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"hidden","protocol":"builtin","entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`, "visibility"},
		{"protocol", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"list","protocol":"shell","entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`, "protocol"},
		{"platform", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"list","protocol":"builtin","environments":["linux-native","linux-wsl","windows"],"entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"]}}]}`, "windows-amd64"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := LoadCatalog(strings.NewReader(test.json))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("LoadCatalog() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestRepositoryCatalogPreservesExecutionMetadata(t *testing.T) {
	catalog, err := LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	signatures := []string{}
	for _, command := range catalog.Commands {
		entrypoints := []string{}
		requirements := []string{}
		for _, environment := range []string{"linux-native", "linux-wsl", "windows"} {
			if ids, exists := command.Requirements[environment]; exists {
				requirements = append(requirements, environment+"="+strings.Join(ids, ","))
			}
		}
		for _, platform := range SupportedPlatforms {
			if entrypoint, exists := command.Entrypoints[platform]; exists {
				entrypoints = append(entrypoints, platform+"="+strings.Join(entrypoint, ","))
			}
		}
		signatures = append(signatures, strings.Join([]string{
			command.Name,
			command.Package,
			command.Visibility,
			command.Protocol,
			strings.Join(command.Environments, ","),
			command.Elevation,
			strings.Join(command.DefaultArguments, ","),
			strings.Join(requirements, ";"),
			strings.Join(entrypoints, ";"),
		}, "|"))
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(signatures, "\n"))))
	const want = "c9250ad7b7beb7d8c358d6a651e906ffaeec168825b41c8ef5bd679922b944c8"
	if digest != want {
		t.Fatalf("execution metadata digest = %s, want %s", digest, want)
	}
}

func TestRepositoryCatalogDeclaresOpenCodePluginRequirement(t *testing.T) {
	catalog, err := LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	command, exists := catalog.Find("install-superpowers-opencode")
	if !exists {
		t.Fatal("OpenCode installer is missing")
	}
	for _, environment := range []string{"linux-native", "linux-wsl", "windows"} {
		capabilities := command.Requirements[environment]
		if len(capabilities) != 1 || capabilities[0] != "opencode" {
			t.Fatalf("%s requirements = %v, want [opencode]", environment, capabilities)
		}
	}
}

func TestLoadCatalogRejectsEmptyCategory(t *testing.T) {
	// A missing category would leave the presentation layer unable to place a
	// valid command without inventing a fallback group.
	json := `{"commands":[{"name":"a","category":"","description":"A","package":"p","visibility":"list","protocol":"builtin","environments":["linux-native","linux-wsl","windows"],"entrypoints":{"linux-amd64":["builtin","a"],"linux-arm64":["builtin","a"],"windows-amd64":["builtin","a"]}}]}`
	_, err := LoadCatalog(strings.NewReader(json))
	if err == nil || !strings.Contains(err.Error(), "category") {
		t.Fatalf("LoadCatalog() error = %v, want category failure", err)
	}
}

func TestLoadCatalogAcceptsInteractivePythonMetadata(t *testing.T) {
	json := `{"commands":[{"name":"setup","category":"Test","description":"Setup","package":"p","visibility":"direct","protocol":"interactive-python","environments":["linux-native","linux-wsl","windows"],"default_arguments":["--defaults"],"entrypoints":{"linux-amd64":["python-script","python3.py","python2.py"],"linux-arm64":["python-script","python3.py","python2.py"],"windows-amd64":["python-script","windows.py"]}}]}`
	catalog, err := LoadCatalog(strings.NewReader(json))
	if err != nil {
		t.Fatal(err)
	}
	command := catalog.Commands[0]
	if command.Visibility != "direct" || len(command.DefaultArguments) != 1 || command.DefaultArguments[0] != "--defaults" {
		t.Fatalf("command metadata = %#v", command)
	}
}

func TestLoadCatalogAcceptsSparseInteractiveScriptEntrypoints(t *testing.T) {
	json := `{"commands":[{"name":"linux-setup","category":"Test","description":"Linux setup","package":"scripts","visibility":"list","protocol":"interactive-script","environments":["linux-native"],"elevation":"sudo","entrypoints":{"linux-amd64":["bash-script","packages/scripts/setup.sh"],"linux-arm64":["bash-script","packages/scripts/setup.sh"]}},{"name":"windows-setup","category":"Test","description":"Windows setup","package":"scripts","visibility":"list","protocol":"interactive-script","environments":["windows"],"entrypoints":{"windows-amd64":["powershell-script","packages/scripts/setup.ps1"]}}]}`
	catalog, err := LoadCatalog(strings.NewReader(json))
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Commands[0].Elevation != "sudo" || len(catalog.Commands[0].Environments) != 1 {
		t.Fatalf("Linux command metadata = %#v", catalog.Commands[0])
	}
}

func TestRepositoryCatalogUsesApprovedCategoriesAndDescriptions(t *testing.T) {
	catalog, err := LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	wantCategories := []string{
		"Agents Install Tools", "Agents Workspace Setup", "Agents Local Setup", "Base Tools", "Terminal",
		"System Utilities", "Project Utilities", "Uninstall",
	}
	wantDescriptions := map[string]string{
		"install-codex":                   "Install Codex for the current user on Linux or Windows. Skips installation when `codex` is already available.",
		"install-claude":                  "Install Claude Code for the current user on Linux or Windows. Skips installation when `claude` is already available.",
		"install-antigravity":             "Install Antigravity for the current user on Linux or Windows. Skips installation when `agy` is already available.",
		"install-uv":                      "Install uv for the current user on Linux or Windows without changing shell PATH configuration. Skips installation when `uv` is already available.",
		"install-gh":                      "Download, verify, and install the latest GitHub CLI for the current user. Shows PATH guidance when needed.",
		"install-stress-gpu":              "Install or repair the NVIDIA stress-gpu application with an isolated virtual environment.",
		"install-monitor":                 "Install or repair Monitor for the current Linux or WSL user with an isolated supervisor runtime.",
		"isolate-gpu":                     "Reserve non-desktop NVIDIA GPUs from GDM and Xorg by anchoring the desktop to its active GPU. Supports status, dry-run, apply, and checksum-verified undo.",
		"uninstall-monitor":               "Remove the toolbox-owned Monitor runtime and launcher while preserving configuration.",
		"uninstall-stress-gpu":            "Remove the toolbox-owned stress-gpu runtime and launcher.",
		"install-superpowers-codex":       "Add the Superpowers plugin to Codex. Requires Codex plugin management, skips an existing installation, and leaves other plugins unchanged.",
		"install-superpowers-claude":      "Add the Superpowers plugin to Claude Code for the current user. Requires plugin management, skips an existing installation, and leaves other plugins unchanged.",
		"install-superpowers-antigravity": "Add the Superpowers plugin to Antigravity from its GitHub repository. Requires plugin management, skips an existing installation, and leaves other plugins unchanged.",
		"install-superpowers-opencode":    "Add the Superpowers plugin to OpenCode configuration for the current user. Skips an existing installation and preserves other plugins.",
		"setup-agents-codex":              "Set up global Codex instructions, configuration, optional profiles, and packaged skills. Shows every conflict before asking whether to replace or back it up.",
		"setup-agents-claude":             "Set up global Claude Code instructions, settings, and packaged skills. Shows every conflict before asking whether to replace or back it up.",
		"setup-agents-antigravity":        "Set up global Antigravity instructions, settings, and packaged skills. Shows every conflict before asking whether to replace or back it up.",
		"setup-agents-opencode":           "Set up global OpenCode instructions, permissions, and packaged skills. Shows every conflict before asking whether to replace or back it up.",
		"setup-agents-project":            "Add instruction files for selected agents to an existing project. Can update `.gitignore` and back up conflicting managed instruction files.",
		"setup-alacritty":                 "Build an Alacritty-based terminal setup on Debian or Ubuntu. Choose shell tools, fonts, desktop integrations, and default-terminal options; the existing Alacritty configuration is replaced without a backup.",
		"setup-kitty":                     "Build a Kitty-based terminal setup on Debian or Ubuntu. Choose shell tools, fonts, desktop integrations, and default-terminal options; the existing Kitty configuration is backed up before replacement.",
		"install-vscode-nautilus":         "Add an Open in VS Code action to the Nautilus context menu for local folders. Requires VS Code's `code` command, installs the required Nautilus extension, and restarts Nautilus.",
		"setup-windows":                   "Set up Windows Terminal, PowerShell 7, selected fonts, and terminal tools with WinGet. Backs up managed configuration when possible and reports each result.",
		"set-terminal-hotkey":             "Make Ctrl+Alt+T open the Windows default terminal application for the current user. Persists across sign-ins and supports `-Undo`.",
		"setup-wsl":                       "Set up selected shell and terminal tools on Ubuntu 22.04 or 24.04 under WSL. Uses sudo for system dependencies, backs up managed configuration when possible, and continues past optional feature failures.",
		"set-vscode-wsl-cwd":              "Open a chosen WSL directory in VS Code and use it as the working directory of a managed terminal profile. Preserves JSONC comments, backs up changed settings, and supports `-Undo`.",
		"set-default-cwd":                 "Make Bash and Zsh start in a chosen WSL directory when opened from home. Preserves unrelated shell configuration and backs up changed files.",
		"change-grub-order":               "Choose the default GRUB boot entry from an interactive list. Backs up the current GRUB settings before applying the change.",
		"setup-venv":                      "Add or remove a `venv` shell command that activates the nearest `.venv`. Keeps unrelated Bash and Zsh configuration but does not create backups.",
		"set-english-us-locale":           "Set persistent Ubuntu system and user locale to en_US.UTF-8, install English packs, and set GNOME region after showing differences and confirming. Backs up conflicting user overrides.",
		"toggle-polkit-prompts":           "Toggle the managed Polkit authorization bypass for the active local user after showing status and confirming. Refuses unexpected rules.",
		"install-opencode":                "Install OpenCode for the current Linux or WSL user. Skips installation when `opencode` is already available.",
		"local-llm":                       "Open the local Ollama and OpenCode dashboard, or run its Maestro worker interface.",
		"mount-drive":                     "Interactively label and mount a non-system ext4 or FAT32 filesystem. Can save its UUID mount in fstab and optionally change permissions after confirmation.",
		"ssh-tools":                       "Open a task menu for passwordless SSH profiles and direct Ethernet setup, rollback, and status-monitor management.",
		"toggle-nopasswd-sudo":            "Enable or disable passwordless sudo for one Linux or WSL user. Validates changes and manages a toolbox sudoers rule and, when needed, its final include in /etc/sudoers.",
		"create-env-alias":                "Create a Bash or Zsh alias that activates a chosen `.venv`. Previews changes, confirms replacements separately, and can back up conflicts.",
		"add-alias":                       "Create a Bash and/or Zsh alias in a managed TB ALIASES section.",
		"bootstrap-python-from-venv":      "Generate requirements, `pyproject.toml`, and `.python-version` from imports found in Python files and optional notebooks. Preserves unrelated TOML, stops on ambiguous input, and can run `uv lock`.",
		"create-project-template":         "Merge the packaged project template into an existing directory without deleting destination-only files. Checks every conflict before asking to overwrite and does not create backups.",
		"reset-git-history":               "Replace the current branch history with one commit and force-push it to origin after explicit confirmation. Deletes other local refs and reflogs.",
		"git-sync":                        "Open a local browser page to sync a repository with Overleaf or between any two remote branches. Preserves destination history and never force-pushes.",
	}
	if len(catalog.Commands) != len(wantDescriptions) {
		t.Fatalf("catalog command count = %d, want %d", len(catalog.Commands), len(wantDescriptions))
	}
	gotCategories := []string{}
	seenCategories := map[string]bool{}
	for _, command := range catalog.Commands {
		if !seenCategories[command.Category] {
			gotCategories = append(gotCategories, command.Category)
			seenCategories[command.Category] = true
		}
		if command.Description != wantDescriptions[command.Name] {
			t.Fatalf("command %q description = %q, want %q", command.Name, command.Description, wantDescriptions[command.Name])
		}
	}
	if !reflect.DeepEqual(gotCategories, wantCategories) {
		t.Fatalf("category order = %v, want %v", gotCategories, wantCategories)
	}
}

func TestLoadCatalogRejectsInvalidEnvironmentMetadata(t *testing.T) {
	tests := []struct {
		name string
		json string
		want string
	}{
		{"missing environments", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"list","protocol":"interactive-script","entrypoints":{"linux-amd64":["bash-script","a.sh"],"linux-arm64":["bash-script","a.sh"]}}]}`, "environment"},
		{"unknown environment", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"list","protocol":"interactive-script","environments":["macos"],"entrypoints":{"linux-amd64":["bash-script","a.sh"],"linux-arm64":["bash-script","a.sh"]}}]}`, "macos"},
		{"unsupported elevation", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"list","protocol":"interactive-script","environments":["linux-native"],"elevation":"root","entrypoints":{"linux-amd64":["bash-script","a.sh"],"linux-arm64":["bash-script","a.sh"]}}]}`, "elevation"},
		{"missing Linux entrypoint", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"list","protocol":"interactive-script","environments":["linux-native"],"entrypoints":{"linux-amd64":["bash-script","a.sh"]}}]}`, "linux-arm64"},
		{"unexpected Windows entrypoint", `{"commands":[{"name":"a","description":"A","package":"p","visibility":"list","protocol":"interactive-script","environments":["linux-native"],"entrypoints":{"linux-amd64":["bash-script","a.sh"],"linux-arm64":["bash-script","a.sh"],"windows-amd64":["powershell-script","a.ps1"]}}]}`, "windows-amd64"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := LoadCatalog(strings.NewReader(test.json))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("LoadCatalog() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestRepositoryCatalogContainsExpectedToolsInOrder(t *testing.T) {
	catalog, err := LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"install-opencode", "install-codex", "install-claude", "install-antigravity",
		"install-superpowers-codex", "install-superpowers-claude", "install-superpowers-antigravity", "install-superpowers-opencode",
		"setup-agents-codex", "setup-agents-claude", "setup-agents-antigravity", "setup-agents-opencode", "setup-agents-project", "local-llm", "install-uv", "install-gh",
		"setup-alacritty", "setup-kitty", "install-vscode-nautilus", "setup-windows", "set-terminal-hotkey", "setup-wsl", "set-vscode-wsl-cwd",
		"set-default-cwd", "install-monitor", "install-stress-gpu", "isolate-gpu", "change-grub-order", "setup-venv", "toggle-nopasswd-sudo", "set-english-us-locale", "toggle-polkit-prompts", "mount-drive", "ssh-tools",
		"create-env-alias", "add-alias", "bootstrap-python-from-venv", "reset-git-history", "git-sync", "create-project-template", "uninstall-monitor", "uninstall-stress-gpu",
	}
	if len(catalog.Commands) != len(want) {
		t.Fatalf("got %d commands, want %d", len(catalog.Commands), len(want))
	}
	for index, name := range want {
		if catalog.Commands[index].Name != name {
			t.Fatalf("command %d = %q, want %q", index, catalog.Commands[index].Name, name)
		}
	}
	for _, command := range catalog.Commands {
		wantVisibility := "list"
		if command.Visibility != wantVisibility {
			t.Fatalf("command %q visibility = %q, want %q", command.Name, command.Visibility, wantVisibility)
		}
	}
	installerNames := []string{"install_codex.py", "install_claude.py", "install_antigravity.py", "install_opencode.py", "install_project.py"}
	for index, installerName := range installerNames {
		command := catalog.Commands[index+8]
		if command.Protocol != "interactive-python" {
			t.Fatalf("command %q protocol = %q", command.Name, command.Protocol)
		}
		if len(command.DefaultArguments) != 0 {
			t.Fatalf("command %q default arguments = %v, want none", command.Name, command.DefaultArguments)
		}
		linuxEntrypoint := command.Entrypoints["linux-amd64"]
		windowsEntrypoint := command.Entrypoints["windows-amd64"]
		if linuxEntrypoint[0] != "python-script" || !strings.HasSuffix(linuxEntrypoint[1], "/python3/"+installerName) || !strings.HasSuffix(linuxEntrypoint[2], "/python2/"+installerName) {
			t.Fatalf("command %q Linux entrypoint = %v", command.Name, linuxEntrypoint)
		}
		if windowsEntrypoint[0] != "python-script" || !strings.HasSuffix(windowsEntrypoint[1], "/windows/"+installerName) {
			t.Fatalf("command %q Windows entrypoint = %v", command.Name, windowsEntrypoint)
		}
	}
}

func TestRepositoryListInteractiveCommandsHavePromptAuditCoverage(t *testing.T) {
	catalog, err := LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	coverage := map[string]string{
		"setup-agents-codex":         "installer Python retry tests",
		"setup-agents-claude":        "verified existing retry prompts",
		"setup-agents-antigravity":   "verified existing retry prompts",
		"setup-agents-opencode":      "installer Python retry tests",
		"setup-agents-project":       "installer Python retry tests",
		"setup-alacritty":            "terminal Bash prompt tests",
		"setup-kitty":                "terminal Bash prompt tests",
		"install-vscode-nautilus":    "Nautilus extension behavior and Bash syntax tests",
		"setup-windows":              "Windows PowerShell prompt tests",
		"set-terminal-hotkey":        "typed command arguments; no interactive input",
		"setup-wsl":                  "terminal Bash prompt tests",
		"set-vscode-wsl-cwd":         "Windows PowerShell path prompt tests",
		"set-default-cwd":            "terminal Bash path prompt tests",
		"change-grub-order":          "verified existing retry prompts",
		"setup-venv":                 "terminal Bash prompt tests",
		"toggle-nopasswd-sudo":       "terminal Bash user and prompt tests",
		"set-english-us-locale":      "isolated locale state and prompt tests",
		"toggle-polkit-prompts":      "isolated Polkit rule and prompt tests",
		"mount-drive":                "isolated disk protection and fstab tests",
		"isolate-gpu":                "mocked GDM, Xorg, NVIDIA inventory, dry-run, and managed checksum tests",
		"create-env-alias":           "utility Python retry tests",
		"add-alias":                  "utility Python managed-block tests",
		"bootstrap-python-from-venv": "utility Python retry tests",
		"create-project-template":    "utility Python retry tests",
		"reset-git-history":          "isolated Git rewrite and cancellation tests",
	}
	for _, command := range catalog.Commands {
		if command.Visibility != "list" || command.Protocol == "builtin" {
			continue
		}
		if coverage[command.Name] == "" {
			t.Errorf("list-visible interactive command %q has no prompt audit entry", command.Name)
		}
	}
}
