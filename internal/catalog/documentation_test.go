package catalog

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

const documentationRoot = "../../docs/documentation"

func repositoryCommands(t *testing.T) []Command {
	t.Helper()
	catalog, err := LoadCatalogFile("../../assets/payload/commands.json")
	if err != nil {
		t.Fatal(err)
	}
	return catalog.Commands
}

func readDocumentation(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(documentationRoot, name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(content), "\r\n", "\n")
}

func TestEveryCommandHasDocumentation(t *testing.T) {
	for _, command := range repositoryCommands(t) {
		content := readDocumentation(t, command.Name+".md")
		if !strings.HasPrefix(content, "# "+command.Name+"\n") {
			t.Fatalf("%s.md must start with its command name", command.Name)
		}
	}
}

func TestDocumentationRequirementsMatchCatalog(t *testing.T) {
	for _, command := range repositoryCommands(t) {
		expected, err := expectedRequirementLine(command)
		if err != nil {
			t.Fatal(err)
		}
		documented := ""
		for _, line := range strings.Split(readDocumentation(t, command.Name+".md"), "\n") {
			if strings.HasPrefix(line, "Requires:") {
				documented = strings.ReplaceAll(line, "`", "")
				break
			}
		}
		if documented != expected {
			t.Fatalf("%s.md requirement = %q, want %q", command.Name, documented, expected)
		}
	}
}

func TestDocumentationCatalogListsEveryFile(t *testing.T) {
	links := map[string]int{}
	for _, match := range regexp.MustCompile(`\]\(([^)#:]+\.md)\)`).FindAllStringSubmatch(readDocumentation(t, "catalog.md"), -1) {
		links[match[1]]++
	}
	entries, err := os.ReadDir(documentationRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() == "catalog.md" {
			continue
		}
		if links[entry.Name()] != 1 {
			t.Fatalf("catalog.md links %s %d times, want once", entry.Name(), links[entry.Name()])
		}
		delete(links, entry.Name())
	}
	if len(links) != 0 {
		t.Fatalf("catalog.md has broken links: %v", links)
	}
}

func TestExpectedRequirementLineKeepsLaterEnvironmentRequirements(t *testing.T) {
	command := Command{
		Name:         "windows-optional",
		Protocol:     "builtin",
		Environments: []string{"linux-native", "windows"},
		Requirements: map[string][]string{"windows": {"winget"}},
	}
	got, err := expectedRequirementLine(command)
	if err != nil {
		t.Fatal(err)
	}
	const want = "Requires: WinGet (Windows)."
	if got != want {
		t.Fatalf("expectedRequirementLine() = %q, want %q", got, want)
	}
}

func expectedRequirementLine(command Command) (string, error) {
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
			parts[index] += " (" + documentationEnvironmentName(group.environments) + ")"
		}
	}
	return "Requires: " + strings.Join(parts, "; ") + ".", nil
}

func documentationEnvironmentName(environments []string) string {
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
