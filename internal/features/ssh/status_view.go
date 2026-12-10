package ssh

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type sshStatusView struct {
	snapshot      DirectLinkSnapshot
	canRunRepair  bool
	notice        string
	noticeIsError bool
	width         int
	height        int
	scroll        int
	action        string
}

func newSSHStatusView(snapshot DirectLinkSnapshot, canRunRepair bool, notice string, noticeIsError bool, width, height int) sshStatusView {
	return sshStatusView{
		snapshot:      snapshot,
		canRunRepair:  canRunRepair,
		notice:        notice,
		noticeIsError: noticeIsError,
		width:         width,
		height:        height,
	}
}

func (model sshStatusView) Init() tea.Cmd { return nil }

func (model sshStatusView) repairEnabled() bool {
	return model.canRunRepair && model.snapshot.CanRepair
}

func (model sshStatusView) Update(message tea.Msg) (tea.Model, tea.Cmd) {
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
		case 'f':
			if model.repairEnabled() {
				model.action = "repair"
				return model, tea.Quit
			}
		case tea.KeyUp, 'k':
			if model.scroll > 0 {
				model.scroll--
			}
		case tea.KeyDown, 'j':
			maxScroll := model.maxScroll()
			if model.scroll < maxScroll {
				model.scroll++
			}
		case tea.KeyPgUp:
			step := max(model.bodyCapacity()/2, 1)
			model.scroll = max(model.scroll-step, 0)
		case tea.KeyPgDown:
			step := max(model.bodyCapacity()/2, 1)
			model.scroll = min(model.scroll+step, model.maxScroll())
		}
	}
	return model, nil
}

func (model sshStatusView) normalizedWidth() int {
	if model.width < 24 {
		return 24
	}
	return model.width
}

func (model sshStatusView) bodyCapacity() int {
	if model.height <= 0 {
		return 0
	}
	return max(model.height-4, 1)
}

func (model sshStatusView) maxScroll() int {
	capLines := model.bodyCapacity()
	if capLines <= 0 {
		return 0
	}
	body := model.renderBody(model.normalizedWidth())
	if len(body) <= capLines {
		return 0
	}
	return len(body) - capLines
}

func (model sshStatusView) renderBody(width int) []string {
	okStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	infoStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("14"))

	var body []string
	if model.notice != "" {
		style := okStyle
		if model.noticeIsError {
			style = errStyle
		}
		for _, part := range sshWrap(model.notice, width) {
			body = append(body, style.Render(part))
		}
		body = append(body, "")
	}

	if model.snapshot.Config != nil {
		prefix := "24"
		if parts := strings.Split(model.snapshot.Config.Subnet, "/"); len(parts) == 2 {
			prefix = parts[1]
		}
		linkLine := fmt.Sprintf("Link      %s  %s/%s", model.snapshot.Config.Interface, model.snapshot.Config.Address, prefix)
		if model.snapshot.DHCPRange != nil {
			linkLine += fmt.Sprintf("  (DHCP %s-%s)", model.snapshot.DHCPRange.First, model.snapshot.DHCPRange.Last)
		}
		body = append(body, sshFit(linkLine, width))

		if len(model.snapshot.Leases) == 0 {
			body = append(body, sshFit("Peer      No active DHCP leases", width))
		} else {
			for index, lease := range model.snapshot.Leases {
				label := "Peer      "
				if index > 0 {
					label = "          "
				}
				entry := fmt.Sprintf("%s (%s)", lease.IP, lease.MAC)
				if lease.Hostname != "" {
					entry += " " + lease.Hostname
				}
				body = append(body, sshFit(label+entry, width))
			}
		}
	} else {
		body = append(body, sshFit("Link      Not configured", width))
	}

	monitorText := "desktop-login notification not installed"
	if model.snapshot.StatusMonitor.Installed {
		monitorText = "desktop-login notification installed"
	}
	body = append(body, sshFit("Monitor   "+monitorText, width))

	var fixes []string
	seen := map[string]bool{}
	for _, check := range model.snapshot.Checks {
		if check.Remediation == "" || seen[check.Remediation] {
			continue
		}
		seen[check.Remediation] = true
		fixes = append(fixes, check.Remediation)
	}
	if len(fixes) > 0 {
		body = append(body, "", sshFit("Suggested fix", width))
		for _, fix := range fixes {
			for _, part := range sshWrap(fix, max(width-2, 1)) {
				body = append(body, warnStyle.Render("  "+part))
			}
		}
	}

	if len(model.snapshot.Checks) > 0 {
		body = append(body, "", sshFit("Health checks", width))
		for _, check := range model.snapshot.Checks {
			tag := "[INFO]"
			styledTag := infoStyle.Render(tag)
			switch check.Status {
			case "ok":
				tag = "[OK]  "
				styledTag = okStyle.Render(tag)
			case "warn":
				tag = "[WARN]"
				styledTag = warnStyle.Render(tag)
			case "fail":
				tag = "[FAIL]"
				styledTag = errStyle.Render(tag)
			}
			for idx, part := range sshWrap(check.Label, max(width-9, 1)) {
				if idx == 0 {
					body = append(body, "  "+styledTag+" "+part)
				} else {
					body = append(body, "         "+part)
				}
			}
			if check.Detail != "" {
				for _, part := range sshWrap(check.Detail, max(width-9, 1)) {
					body = append(body, "         "+part)
				}
			}
		}
	}

	return body
}

func (model sshStatusView) View() tea.View {
	width := model.normalizedWidth()
	header := []string{
		sshFit("DIRECT ETHERNET STATUS", width),
		strings.Repeat("─", min(width, 72)),
	}
	body := model.renderBody(width)
	scrollable := model.height > 0 && len(body) > model.bodyCapacity()
	if scrollable {
		scroll := min(model.scroll, max(len(body)-model.bodyCapacity(), 0))
		end := min(scroll+model.bodyCapacity(), len(body))
		body = body[scroll:end]
	}

	var footerParts []string
	if scrollable {
		footerParts = append(footerParts, "↑/↓ scroll")
	}
	footerParts = append(footerParts, "r refresh")
	if model.repairEnabled() {
		footerParts = append(footerParts, "f repair owned config")
	}
	footerParts = append(footerParts, "q back")
	footer := sshFit(strings.Join(footerParts, "  •  "), width)

	lines := append(header, body...)
	lines = append(lines, "", footer)
	if model.height > 0 && len(lines) > model.height {
		lines = lines[:model.height]
	}

	view := tea.NewView(strings.Join(lines, "\n"))
	view.AltScreen = true
	return view
}
