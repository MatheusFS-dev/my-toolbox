package ssh

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type sshInterfacePicker struct {
	snapshot DirectLinkSnapshot
	cursor   int
	width    int
	height   int
	action   string
	selected string
	feedback string
}

func newSSHInterfacePicker(snapshot DirectLinkSnapshot, width, height int) sshInterfacePicker {
	cursor := 0
	for index, item := range snapshot.InterfaceDetails {
		if item.Eligible {
			cursor = index
			break
		}
	}
	return sshInterfacePicker{snapshot: snapshot, cursor: cursor, width: width, height: height}
}

func (model sshInterfacePicker) Init() tea.Cmd { return nil }

func (model sshInterfacePicker) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch event := message.(type) {
	case tea.WindowSizeMsg:
		model.width, model.height = event.Width, event.Height
	case tea.KeyPressMsg:
		if event.Code == 'c' && event.Mod.Contains(tea.ModCtrl) {
			return model, tea.Quit
		}
		switch event.Code {
		case tea.KeyEscape, 'q':
			return model, tea.Quit
		case 'r':
			model.action = "refresh"
			return model, tea.Quit
		case tea.KeyUp, 'k':
			if model.cursor > 0 {
				model.cursor--
				model.feedback = ""
			}
		case tea.KeyDown, 'j':
			if model.cursor+1 < len(model.snapshot.InterfaceDetails) {
				model.cursor++
				model.feedback = ""
			}
		case tea.KeyEnter:
			if len(model.snapshot.SetupBlockers) > 0 {
				blocker := model.snapshot.SetupBlockers[0]
				if blocker.Remediation != "" {
					model.feedback = blocker.Message + " - " + blocker.Remediation
				} else {
					model.feedback = blocker.Message
				}
				return model, nil
			}
			if len(model.snapshot.InterfaceDetails) == 0 {
				model.feedback = "No hardware Ethernet interfaces available."
				return model, nil
			}
			item := model.snapshot.InterfaceDetails[model.cursor]
			if !item.Eligible {
				if item.Remediation != "" {
					model.feedback = item.Remediation
				} else if item.Reason != "" {
					model.feedback = item.Name + " is unavailable: " + item.Reason
				} else {
					model.feedback = item.Name + " is unavailable."
				}
				return model, nil
			}
			model.selected = item.Name
			model.action = "select"
			return model, tea.Quit
		}
	}
	return model, nil
}

func formatCarrierLabel(carrier string) string {
	switch carrier {
	case "up":
		return "link up"
	case "down":
		return "no carrier"
	default:
		return "unknown"
	}
}

func (model sshInterfacePicker) View() tea.View {
	width := model.width
	if width < 24 {
		width = 24
	}
	okStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))

	lines := []string{
		sshFit("DIRECT ETHERNET SETUP - SELECT INTERFACE", width),
		strings.Repeat("─", min(width, 72)),
	}

	if len(model.snapshot.SetupBlockers) > 0 {
		lines = append(lines, errStyle.Render(sshFit("Setup blocked - resolve before continuing:", width)))
		for _, blocker := range model.snapshot.SetupBlockers {
			for idx, part := range sshWrap(blocker.Message, max(width-9, 1)) {
				prefix := "  [FAIL] "
				if idx > 0 {
					prefix = "         "
				}
				lines = append(lines, errStyle.Render(prefix+part))
			}
			if blocker.Remediation != "" {
				for idx, part := range sshWrap(blocker.Remediation, max(width-14, 1)) {
					prefix := "         Fix: "
					if idx > 0 {
						prefix = "              "
					}
					lines = append(lines, warnStyle.Render(prefix+part))
				}
			}
		}
		lines = append(lines, "")
	}

	lines = append(lines, sshFit("Choose an Ethernet interface", width))
	if len(model.snapshot.InterfaceDetails) == 0 {
		lines = append(lines, warnStyle.Render("  "+sshFit("No hardware Ethernet interfaces detected.", max(width-2, 1))))
	} else {
		for index, item := range model.snapshot.InterfaceDetails {
			marker := "  "
			if index == model.cursor {
				marker = "› "
			}
			addrText := "no IP"
			if len(item.Addresses) > 0 {
				addrText = strings.Join(item.Addresses, ", ")
			}
			statusText := "ready"
			styledStatus := okStyle.Render(statusText)
			if len(model.snapshot.SetupBlockers) > 0 {
				statusText = "blocked"
				styledStatus = errStyle.Render(statusText)
			} else if !item.Eligible {
				statusText = item.Reason
				if statusText == "" {
					statusText = "unavailable"
				}
				styledStatus = warnStyle.Render(statusText)
			}
			plainPrefix := fmt.Sprintf("%-10s %-11s %-16s ", item.Name, formatCarrierLabel(item.Carrier), addrText)
			if len(plainPrefix)+len(statusText)+2 > width {
				row := sshFit(fmt.Sprintf("%s %s %s %s", item.Name, formatCarrierLabel(item.Carrier), addrText, statusText), max(width-2, 1))
				lines = append(lines, marker+row)
			} else {
				lines = append(lines, marker+plainPrefix+styledStatus)
			}
		}
	}

	if model.feedback != "" {
		lines = append(lines, "")
		for _, part := range sshWrap(model.feedback, width) {
			lines = append(lines, warnStyle.Render(part))
		}
	}

	footer := sshFit("↑/↓ select  •  r refresh  •  enter choose  •  q cancel", width)
	if model.height > 0 && len(lines)+2 > model.height {
		limit := max(model.height-2, 0)
		if limit < len(lines) {
			lines = lines[:limit]
		}
	}
	lines = append(lines, "", footer)
	if model.height > 0 && len(lines) > model.height {
		lines = lines[:model.height]
	}

	view := tea.NewView(strings.Join(lines, "\n"))
	view.AltScreen = true
	return view
}
