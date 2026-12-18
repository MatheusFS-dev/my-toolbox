//go:build linux

package ssh

import (
	"bytes"
	"fmt"
	terminaloutput "github.com/MatheusFS-dev/my-toolbox/internal/output"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSSHProfileAliasAndConfigSafety(t *testing.T) {
	for _, alias := range []string{"", "../x", "foo bar", "-bad", "*.example", "a/b"} {
		if ValidSSHAlias(alias) {
			t.Errorf("accepted %q", alias)
		}
	}
	if !ValidSSHAlias("lab-node_1") {
		t.Fatal("rejected safe alias")
	}
	if !HasSSHHostCollision("Host lab-node_1 other\n  HostName x\n", "lab-node_1") {
		t.Fatal("missed exact host collision")
	}
	if HasSSHHostCollision("Host lab-*\n", "lab-node_1") {
		t.Fatal("wildcard is not an exact collision")
	}
}

func TestSSHPromptsUseVisibleDefaultsAndRetryRequiredInput(t *testing.T) {
	var output bytes.Buffer
	session := sshToolsSession{input: strings.NewReader("\nvalue\n\n"), messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever)}
	value, err := session.prompt("Alias", "", true)
	if err != nil || value != "value" {
		t.Fatalf("required prompt = %q, %v", value, err)
	}
	confirmed, err := session.confirm("Continue?", true)
	if err != nil || !confirmed {
		t.Fatalf("confirmation = %v, %v", confirmed, err)
	}
	for _, phrase := range []string{"(required)", "A value is required.", "[Y/n] (default: Y)"} {
		if !strings.Contains(output.String(), phrase) {
			t.Fatalf("missing %q in %q", phrase, output.String())
		}
	}
}

func TestSSHProfileRejectsReadablePrivateKey(t *testing.T) {
	home := t.TempDir()
	if err := SaveSSHProfile(home, SSHProfile{Alias: "lab", Hostname: "example.org", User: "dev", Port: 22}); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(home, ".ssh", "ssh-tools", "keys", "lab")
	if err := os.WriteFile(key, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSSHProfiles(home); err == nil || !strings.Contains(err.Error(), "private key") {
		t.Fatalf("expected insecure key error, got %v", err)
	}
}

func TestSSHProfileReportsDamagedKey(t *testing.T) {
	home := t.TempDir()
	if err := SaveSSHProfile(home, SSHProfile{Alias: "lab", Hostname: "example.org", User: "dev", Port: 22}); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(home, ".ssh", "ssh-tools", "keys", "lab")
	if err := os.WriteFile(key, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key+".pub", []byte("damaged"), 0644); err != nil {
		t.Fatal(err)
	}
	profiles, err := LoadSSHProfiles(home)
	if err != nil || len(profiles) != 1 || profiles[0].Health != "damaged key" {
		t.Fatalf("profiles = %#v, %v", profiles, err)
	}
}

func TestSSHProfileSetupCommandOrderAndOutput(t *testing.T) {
	home := t.TempDir()
	var output bytes.Buffer
	type invocation struct {
		name string
		args []string
	}
	var calls []invocation
	session := sshToolsSession{
		home: home, input: strings.NewReader("lab\n192.0.2.10\ndev\n\ny\n"),
		output: &output, messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
		execRun: func(command string, arguments ...string) error {
			calls = append(calls, invocation{command, append([]string(nil), arguments...)})
			if command == "ssh-keygen" {
				key := arguments[5]
				if err := os.WriteFile(key, []byte("private"), 0600); err != nil {
					return err
				}
				if err := os.WriteFile(key+".pub", []byte("public"), 0644); err != nil {
					return err
				}
			}
			_, err := output.Write([]byte("EXTERNAL> unchanged\n"))
			return err
		},
	}
	if err := session.configureProfile(sshDashboard{action: "add"}, nil); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(home, ".ssh", "ssh-tools", "keys", "lab")
	want := []invocation{
		{"ssh-keygen", []string{"-t", "ed25519", "-N", "", "-f", key, "-C", "ssh-tools-lab"}},
		{"ssh-copy-id", []string{"-i", key + ".pub", "-p", "22", "dev@192.0.2.10"}},
		{"ssh", []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=5", "-i", key, "-p", "22", "dev@192.0.2.10", "true"}},
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls = %#v", calls)
	}
	if strings.Count(output.String(), "EXTERNAL> unchanged\n") != 3 ||
		strings.Index(output.String(), "Generating") > strings.Index(output.String(), "EXTERNAL>") {
		t.Fatalf("progress/output = %q", output.String())
	}
}

func TestSSHDashboardNavigationAndWSL(t *testing.T) {
	profiles := []SSHProfile{{Alias: "one"}, {Alias: "two"}}
	model := newSSHDashboard(profiles, "linux-wsl", 40, 20)
	if strings.Contains(model.View().Content, "Direct Ethernet") {
		t.Fatal("WSL shows direct link")
	}
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	model = updated.(sshDashboard)
	if model.cursor != 1 {
		t.Fatalf("cursor = %d", model.cursor)
	}
	updated, _ = model.Update(tea.KeyPressMsg{Code: 't'})
	model = updated.(sshDashboard)
	if model.action != "test" || model.alias != "two" {
		t.Fatalf("action = %q alias = %q", model.action, model.alias)
	}
}

func TestSSHLauncherRendersPlatformActions(t *testing.T) {
	linux := newSSHLauncher("linux-native", "", "", 80, 24)
	if !linux.View().AltScreen {
		t.Fatal("launcher does not use the alternate screen")
	}
	for _, action := range []string{
		"Manage passwordless SSH profiles",
		"Direct Ethernet status & diagnostics",
		"Set up direct Ethernet",
		"Undo direct Ethernet setup",
		"Install desktop-login status monitor",
		"Remove desktop-login status monitor",
	} {
		if !strings.Contains(linux.View().Content, action) {
			t.Fatalf("native launcher missing %q: %q", action, linux.View().Content)
		}
	}

	wsl := newSSHLauncher("linux-wsl", "", "", 80, 24)
	if !strings.Contains(wsl.View().Content, "Manage passwordless SSH profiles") {
		t.Fatalf("WSL launcher = %q", wsl.View().Content)
	}
	for _, action := range []string{"direct Ethernet", "Direct Ethernet", "status monitor"} {
		if strings.Contains(wsl.View().Content, action) {
			t.Fatalf("WSL launcher exposes %q: %q", action, wsl.View().Content)
		}
	}
}

func TestSSHLauncherKeyboardSelectionAndQuit(t *testing.T) {
	model := newSSHLauncher("linux-native", "", "", 80, 24)
	for range 4 {
		updated, _ := model.Update(tea.KeyPressMsg{Code: 'j'})
		model = updated.(sshLauncher)
	}
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(sshLauncher)
	if model.action != "monitor-install" {
		t.Fatalf("action = %q", model.action)
	}

	for _, key := range []tea.KeyPressMsg{
		{Code: 'q'},
		{Code: tea.KeyEscape},
		{Code: 'c', Mod: tea.ModCtrl},
	} {
		model = newSSHLauncher("linux-native", "", "", 80, 24)
		updated, command := model.Update(key)
		if updated.(sshLauncher).action != "" || command == nil {
			t.Fatalf("key %#v did not quit cleanly", key)
		}
	}
}

func TestSSHLauncherDisablesUnavailableDirectActions(t *testing.T) {
	model := newSSHLauncher("linux-native", "Install Python 3 to manage direct Ethernet links.", "Install Python 3 to manage direct Ethernet links.", 80, 24)
	if !strings.Contains(model.View().Content, "Install Python 3") {
		t.Fatalf("missing remediation: %q", model.View().Content)
	}
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.(sshLauncher).Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if updated.(sshLauncher).action != "" {
		t.Fatalf("disabled action = %q", updated.(sshLauncher).action)
	}
}

func TestSSHLauncherDecouplesReadOnlyStatusFromSudo(t *testing.T) {
	model := newSSHLauncher("linux-native", "", "Install sudo to modify direct Ethernet links.", 80, 24)
	content := model.View().Content
	if !strings.Contains(content, "Install sudo to modify direct Ethernet links.") {
		t.Fatalf("missing privileged availability hint: %q", content)
	}
	if strings.Index(content, "Direct Ethernet status & diagnostics") > strings.Index(content, "Set up direct Ethernet") {
		t.Fatalf("status entry should appear before setup: %q", content)
	}
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.(sshLauncher).Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if updated.(sshLauncher).action != "direct-status" {
		t.Fatalf("expected direct-status enabled without sudo, got %q", updated.(sshLauncher).action)
	}

	model = newSSHLauncher("linux-native", "", "Install sudo to modify direct Ethernet links.", 80, 24)
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.(sshLauncher).Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.(sshLauncher).Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if updated.(sshLauncher).action != "" {
		t.Fatalf("expected direct-setup disabled without sudo, got %q", updated.(sshLauncher).action)
	}
}

func TestLoadDirectSnapshotParsesExtendedSchema(t *testing.T) {
	root := t.TempDir()
	helper := filepath.Join(root, "packages", "ssh_tools", "direct_link.py")
	var gotCmd []string
	session := sshToolsSession{
		root: root,
		execOutput: func(command string, arguments ...string) ([]byte, error) {
			gotCmd = append([]string{command}, arguments...)
			return []byte(`{
				"protocol_version": 1,
				"available": true,
				"config": {"interface": "eth0", "subnet": "172.30.77.0/24", "address": "172.30.77.1"},
				"runtime": {"active": true, "dnsmasq": true, "ssh_server": true, "firewall": "ufw"},
				"interfaces": ["eth0"],
				"interface_details": [{"name": "eth0", "carrier": "up", "operstate": "up", "addresses": ["172.30.77.1/24"], "has_gateway": false, "nm_state": "connected", "nm_connection": "ssh-tools-direct-link", "eligible": false, "reason": "already managed by ssh-tools", "remediation": "Undo first"}],
				"missing_dependencies": [],
				"status_monitor": {"installed": true},
				"distro": {"id": "armbian", "pkg_manager": "apt"},
				"dhcp_range": {"first": "172.30.77.100", "last": "172.30.77.200"},
				"leases": [{"ip": "172.30.77.142", "mac": "aa:bb:cc:dd:ee:ff", "hostname": "orangepi", "expires": 1796999999}],
				"checks": [{"id": "nm_profile", "status": "ok", "label": "NetworkManager profile loaded", "detail": "", "remediation": "", "repairable": false}],
				"issues": [],
				"setup_blockers": [{"id": "already_configured", "message": "Already configured", "remediation": "Undo first"}],
				"can_repair": false
			}`), nil
		},
	}
	snap, err := session.loadDirectSnapshot()
	if err != nil {
		t.Fatalf("loadDirectSnapshot error: %v", err)
	}
	if !reflect.DeepEqual(gotCmd, []string{"python3", helper, "snapshot"}) {
		t.Fatalf("cmd = %#v", gotCmd)
	}
	if snap.Config == nil || snap.Config.Interface != "eth0" || snap.Distro.PkgManager != "apt" ||
		snap.DHCPRange == nil || snap.DHCPRange.First != "172.30.77.100" ||
		len(snap.Leases) != 1 || snap.Leases[0].Hostname != "orangepi" ||
		len(snap.InterfaceDetails) != 1 || len(snap.Checks) != 1 || len(snap.SetupBlockers) != 1 {
		t.Fatalf("snapshot = %#v", snap)
	}
}

func TestSSHDirectHelperSkipsSudoWhenRoot(t *testing.T) {
	var output bytes.Buffer
	root := t.TempDir()
	helper := filepath.Join(root, "packages", "ssh_tools", "direct_link.py")
	if err := os.MkdirAll(filepath.Dir(helper), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, nil, 0644); err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	session := sshToolsSession{
		root: root, environment: "linux-native", input: strings.NewReader("y\n"),
		messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
		isRoot:   func() bool { return true },
		execRun: func(command string, arguments ...string) error {
			calls = append(calls, append([]string{command}, arguments...))
			return nil
		},
	}
	if err := session.directUndo(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls[0], []string{"python3", helper, "undo"}) {
		t.Fatalf("root call = %#v, want python3 without sudo", calls[0])
	}

	session.isRoot = func() bool { return false }
	session.input = strings.NewReader("y\n")
	session.reader = nil
	if err := session.directUndo(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls[1], []string{"sudo", "python3", helper, "undo"}) {
		t.Fatalf("non-root call = %#v, want sudo python3", calls[1])
	}
}

func TestSSHDashboardContainsOnlySavedProfiles(t *testing.T) {
	profiles := []SSHProfile{{Alias: "lab", User: "dev", Hostname: "192.0.2.2", Port: 22}}
	for _, environment := range []string{"linux-native", "linux-wsl"} {
		model := newSSHDashboard(profiles, environment, 100, 20)
		if !strings.Contains(model.View().Content, "Saved profiles") ||
			strings.Contains(model.View().Content, "Direct Ethernet") {
			t.Fatalf("%s dashboard = %q", environment, model.View().Content)
		}
		if !strings.Contains(model.View().Content, "q back") {
			t.Fatalf("%s dashboard help = %q", environment, model.View().Content)
		}
		if !strings.Contains(model.View().Content, "Connect from a terminal with: ssh <alias>") {
			t.Fatalf("%s dashboard is missing alias connection guidance: %q", environment, model.View().Content)
		}
		if !strings.Contains(model.View().Content, "\x1b[38;5;208mConnect from a terminal with: ssh <alias>\x1b[m") {
			t.Fatalf("%s dashboard alias guidance is not orange: %q", environment, model.View().Content)
		}
	}
}

func TestSSHToolsReturnsFromProfileDashboardToLauncher(t *testing.T) {
	var output bytes.Buffer
	var models []string
	session := sshToolsSession{
		environment: "linux-wsl", home: t.TempDir(), output: &output, errorOutput: &bytes.Buffer{},
		messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
	}
	launcherCalls := 0
	session.runProgram = func(model tea.Model) (tea.Model, error) {
		switch model.(type) {
		case sshLauncher:
			models = append(models, "launcher")
			launcherCalls++
			if launcherCalls == 1 {
				return sshLauncher{action: "profiles"}, nil
			}
			return sshLauncher{}, nil
		case sshDashboard:
			models = append(models, "dashboard")
			return sshDashboard{}, nil
		default:
			return nil, fmt.Errorf("unexpected model %T", model)
		}
	}
	if err := session.runSSHTools(); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(models, ","), "launcher,dashboard,launcher"; got != want {
		t.Fatalf("models = %q, want %q", got, want)
	}
	if !strings.Contains(output.String(), "No changes made.") || strings.Contains(output.String(), "SUCCESS") {
		t.Fatalf("output = %q", output.String())
	}
}

func TestSSHToolsCancellationReturnsToLauncherWithoutSuccess(t *testing.T) {
	var output bytes.Buffer
	root := t.TempDir()
	helper := filepath.Join(root, "packages", "ssh_tools", "direct_link.py")
	if err := os.MkdirAll(filepath.Dir(helper), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, nil, 0644); err != nil {
		t.Fatal(err)
	}
	session := sshToolsSession{
		root: root, environment: "linux-native", home: t.TempDir(), input: strings.NewReader("n\n"),
		output: &output, errorOutput: &bytes.Buffer{}, messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
	}
	launcherCalls := 0
	session.runProgram = func(model tea.Model) (tea.Model, error) {
		if _, ok := model.(sshLauncher); !ok {
			return nil, fmt.Errorf("unexpected model %T", model)
		}
		launcherCalls++
		if launcherCalls == 1 {
			return sshLauncher{action: "direct-undo"}, nil
		}
		return sshLauncher{}, nil
	}
	if err := session.runSSHTools(); err != nil {
		t.Fatal(err)
	}
	if session.successes != 0 || !strings.Contains(output.String(), "Cancelled; nothing changed.") ||
		strings.Contains(output.String(), "SUCCESS") {
		t.Fatalf("successes = %d, output = %q", session.successes, output.String())
	}
}

func TestSSHToolsSuccessfulDirectSetupReportsOneSuccess(t *testing.T) {
	var output bytes.Buffer
	root := t.TempDir()
	helper := filepath.Join(root, "packages", "ssh_tools", "direct_link.py")
	if err := os.MkdirAll(filepath.Dir(helper), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, nil, 0644); err != nil {
		t.Fatal(err)
	}
	var setupInput string
	session := sshToolsSession{
		root: root, environment: "linux-native", home: t.TempDir(), input: strings.NewReader("\n\ny\n"),
		output: &output, errorOutput: &bytes.Buffer{}, messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
		execOutput: func(command string, arguments ...string) ([]byte, error) {
			return []byte(`{"protocol_version":1,"interface_details":[{"name":"eth0","carrier":"up","eligible":true}]}`), nil
		},
		execRunInput: func(input, command string, arguments ...string) error {
			setupInput = input
			return nil
		},
	}
	launcherCalls := 0
	session.runProgram = func(model tea.Model) (tea.Model, error) {
		switch model.(type) {
		case sshLauncher:
			launcherCalls++
			if launcherCalls == 1 {
				return sshLauncher{action: "direct-setup"}, nil
			}
			return sshLauncher{}, nil
		case sshInterfacePicker:
			return sshInterfacePicker{action: "select", selected: "eth0"}, nil
		default:
			return nil, fmt.Errorf("unexpected model %T", model)
		}
	}
	if err := session.runSSHTools(); err != nil {
		t.Fatal(err)
	}
	if session.successes != 1 || !strings.Contains(setupInput, `"interface":"eth0"`) ||
		strings.Contains(output.String(), "Ethernet interface (required)") ||
		!strings.Contains(output.String(), "SUCCESS] Completed 1 SSH operation(s).") {
		t.Fatalf("successes = %d, setup input = %q, output = %q", session.successes, setupInput, output.String())
	}
}

func TestSSHDirectActionsRunMatchingHelperCommands(t *testing.T) {
	var output bytes.Buffer
	var calls [][]string
	var inputs []string
	root := t.TempDir()
	helper := filepath.Join(root, "packages", "ssh_tools", "direct_link.py")
	if err := os.MkdirAll(filepath.Dir(helper), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, nil, 0644); err != nil {
		t.Fatal(err)
	}
	session := sshToolsSession{
		root: root, environment: "linux-native",
		input:    strings.NewReader("\n\ny\n"),
		messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
		isRoot:   func() bool { return false },
		execOutput: func(command string, arguments ...string) ([]byte, error) {
			return []byte(`{"protocol_version":1,"interface_details":[{"name":"eth0","carrier":"up","eligible":true}]}`), nil
		},
		runProgram: func(model tea.Model) (tea.Model, error) {
			if _, ok := model.(sshInterfacePicker); !ok {
				return nil, fmt.Errorf("unexpected model %T", model)
			}
			return sshInterfacePicker{action: "select", selected: "eth0"}, nil
		},
		execRun: func(command string, arguments ...string) error {
			calls = append(calls, append([]string{command}, arguments...))
			return nil
		},
		execRunInput: func(input, command string, arguments ...string) error {
			inputs = append(inputs, input)
			calls = append(calls, append([]string{command}, arguments...))
			return nil
		},
	}
	if err := session.directSetup(); err != nil {
		t.Fatal(err)
	}
	if got, want := calls[0], []string{"sudo", "python3", helper, "setup"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("setup call = %#v, want %#v", got, want)
	}
	if !strings.Contains(inputs[0], `"interface":"eth0"`) {
		t.Fatalf("setup input = %q", inputs[0])
	}

	for _, test := range []struct {
		name  string
		run   func() error
		want  string
		input string
	}{
		{name: "undo", run: session.directUndo, want: "undo", input: "y\n"},
		{name: "install", run: func() error { return session.updateDirectMonitor("install-status") }, want: "install-status", input: "y\n"},
		{name: "remove", run: func() error { return session.updateDirectMonitor("uninstall-status") }, want: "uninstall-status", input: "y\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			session.input = strings.NewReader(test.input)
			session.reader = nil
			if err := test.run(); err != nil {
				t.Fatal(err)
			}
			if got := calls[len(calls)-1]; got[len(got)-1] != test.want {
				t.Fatalf("call = %#v, want helper action %q", got, test.want)
			}
		})
	}
}

func TestSSHInterfacePickerSelectsEligibleAndBlocksIneligible(t *testing.T) {
	snap := DirectLinkSnapshot{
		InterfaceDetails: []DirectInterface{
			{Name: "eth0", Carrier: "down", Eligible: true},
			{Name: "enp5s0", Carrier: "up", Addresses: []string{"192.168.1.40/24"}, HasGateway: true, Eligible: false, Reason: "has default gateway", Remediation: "Choose a spare Ethernet interface."},
		},
	}
	model := newSSHInterfacePicker(snap, 80, 24)
	view := model.View()
	if !view.AltScreen {
		t.Fatal("interface picker does not use alternate screen")
	}
	for _, want := range []string{"DIRECT ETHERNET SETUP - SELECT INTERFACE", "eth0", "no carrier", "ready", "enp5s0", "192.168.1.40/24", "has default gateway"} {
		if !strings.Contains(view.Content, want) {
			t.Fatalf("picker view missing %q:\n%s", want, view.Content)
		}
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.(sshInterfacePicker).Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	picker := updated.(sshInterfacePicker)
	if picker.action != "" || picker.selected != "" {
		t.Fatalf("ineligible interface should not be selectable: action=%q selected=%q", picker.action, picker.selected)
	}
	if !strings.Contains(picker.View().Content, "Choose a spare Ethernet interface.") {
		t.Fatalf("missing ineligible remediation feedback:\n%s", picker.View().Content)
	}

	updated, _ = picker.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	updated, cmd := updated.(sshInterfacePicker).Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	picker = updated.(sshInterfacePicker)
	if picker.action != "select" || picker.selected != "eth0" || cmd == nil {
		t.Fatalf("expected eth0 selection, got action=%q selected=%q", picker.action, picker.selected)
	}
}

func TestSSHInterfacePickerShowsGlobalSetupBlockers(t *testing.T) {
	snap := DirectLinkSnapshot{
		InterfaceDetails: []DirectInterface{{Name: "eth0", Carrier: "up", Eligible: true}},
		SetupBlockers: []DirectBlocker{
			{ID: "dnsmasq_unit", Message: "dnsmasq.service unit missing (only dnsmasq-base found)", Remediation: "sudo apt update && sudo apt install -y dnsmasq"},
		},
	}
	model := newSSHInterfacePicker(snap, 80, 24)
	content := model.View().Content
	for _, want := range []string{"dnsmasq.service unit missing", "sudo apt update && sudo apt install -y dnsmasq"} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing blocker text %q:\n%s", want, content)
		}
	}
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	picker := updated.(sshInterfacePicker)
	if picker.action != "" || picker.selected != "" {
		t.Fatalf("global blocker should prevent selecting interface: action=%q selected=%q", picker.action, picker.selected)
	}
}

func TestSSHInterfacePickerRefreshCancelEmptyAndNarrowViewport(t *testing.T) {
	empty := newSSHInterfacePicker(DirectLinkSnapshot{}, 24, 12)
	content := empty.View().Content
	if !strings.Contains(content, "No hardware Ethernet") {
		t.Fatalf("empty picker view = %q", content)
	}
	if len(strings.Split(content, "\n")) > 12 {
		t.Fatalf("narrow viewport overflowed height 12: %d lines", len(strings.Split(content, "\n")))
	}

	updated, cmd := empty.Update(tea.KeyPressMsg{Code: 'r'})
	if updated.(sshInterfacePicker).action != "refresh" || cmd == nil {
		t.Fatalf("expected refresh action, got %q", updated.(sshInterfacePicker).action)
	}

	for _, key := range []tea.KeyPressMsg{{Code: 'q'}, {Code: tea.KeyEscape}, {Code: 'c', Mod: tea.ModCtrl}} {
		updated, cmd := empty.Update(key)
		if updated.(sshInterfacePicker).action != "" || cmd == nil {
			t.Fatalf("key %#v did not cancel cleanly", key)
		}
	}
}

func TestSSHStatusViewRendersSummaryChecksLeasesFixesAndFooter(t *testing.T) {
	snap := DirectLinkSnapshot{
		Config:    &DirectConfig{Interface: "eth0", Subnet: "172.30.77.0/24", Address: "172.30.77.1"},
		DHCPRange: &DirectDHCPRange{First: "172.30.77.100", Last: "172.30.77.200"},
		Leases:    []DirectLease{{IP: "172.30.77.142", MAC: "aa:bb:cc:dd:ee:ff", Hostname: "orangepi"}},
		StatusMonitor: DirectStatusMonitor{Installed: true},
		Checks: []DirectCheck{
			{ID: "nm_profile", Status: "ok", Label: "NetworkManager profile loaded (autoconnect on)"},
			{ID: "dnsmasq_dropin", Status: "warn", Label: "dnsmasq boot-retry drop-in not installed", Remediation: "Press f to repair owned config.", Repairable: true},
			{ID: "dnsmasq_unit", Status: "fail", Label: "dnsmasq.service unit missing (only dnsmasq-base found)", Detail: "binary at /usr/sbin/dnsmasq", Remediation: "sudo apt update && sudo apt install -y dnsmasq"},
			{ID: "dnsmasq_dup", Status: "warn", Label: "duplicate fix check", Remediation: "sudo apt update && sudo apt install -y dnsmasq"},
			{ID: "firewall", Status: "info", Label: "UFW status requires sudo to inspect"},
		},
		CanRepair: true,
	}

	model := newSSHStatusView(snap, true, "Repair completed.", false, 90, 30)
	view := model.View()
	if !view.AltScreen {
		t.Fatal("status view does not use alternate screen")
	}
	content := view.Content
	for _, want := range []string{
		"DIRECT ETHERNET STATUS",
		"Repair completed.",
		"eth0",
		"172.30.77.1/24",
		"172.30.77.100-172.30.77.200",
		"172.30.77.142",
		"aa:bb:cc:dd:ee:ff",
		"orangepi",
		"installed",
		"[OK]",
		"[WARN]",
		"[FAIL]",
		"[INFO]",
		"Suggested fix",
		"sudo apt update && sudo apt install -y dnsmasq",
		"f repair owned config",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("status view missing %q:\n%s", want, content)
		}
	}
	if strings.Count(content, "sudo apt update && sudo apt install -y dnsmasq") != 1 {
		t.Fatalf("expected deduplicated remediation command:\n%s", content)
	}

	updated, cmd := model.Update(tea.KeyPressMsg{Code: 'f'})
	if updated.(sshStatusView).action != "repair" || cmd == nil {
		t.Fatalf("expected repair action on f, got %q", updated.(sshStatusView).action)
	}
	updated, cmd = model.Update(tea.KeyPressMsg{Code: 'r'})
	if updated.(sshStatusView).action != "refresh" || cmd == nil {
		t.Fatalf("expected refresh action on r, got %q", updated.(sshStatusView).action)
	}
	for _, key := range []tea.KeyPressMsg{{Code: 'q'}, {Code: tea.KeyEscape}, {Code: 'c', Mod: tea.ModCtrl}} {
		updated, cmd = model.Update(key)
		if updated.(sshStatusView).action != "" || cmd == nil {
			t.Fatalf("key %#v did not exit status view cleanly", key)
		}
	}

	noRepair := newSSHStatusView(snap, false, "", false, 90, 30)
	if strings.Contains(noRepair.View().Content, "f repair owned config") {
		t.Fatalf("repair hint should be hidden when privileged unavailable:\n%s", noRepair.View().Content)
	}
	updated, _ = noRepair.Update(tea.KeyPressMsg{Code: 'f'})
	if updated.(sshStatusView).action != "" {
		t.Fatalf("f should be ignored when repair unavailable, got %q", updated.(sshStatusView).action)
	}

	unconfigured := newSSHStatusView(DirectLinkSnapshot{}, false, "", false, 24, 12)
	narrow := unconfigured.View().Content
	if !strings.Contains(narrow, "Not configured") {
		t.Fatalf("unconfigured view = %q", narrow)
	}
	if len(strings.Split(narrow, "\n")) > 12 {
		t.Fatalf("narrow status view overflowed height 12: %d lines", len(strings.Split(narrow, "\n")))
	}
}

func TestSSHDirectStatusReadOnlyRefreshAndNoSuccessIncrement(t *testing.T) {
	var output bytes.Buffer
	root := t.TempDir()
	helper := filepath.Join(root, "packages", "ssh_tools", "direct_link.py")
	if err := os.MkdirAll(filepath.Dir(helper), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, nil, 0644); err != nil {
		t.Fatal(err)
	}
	snapshotCalls := 0
	statusCalls := 0
	launcherCalls := 0
	session := sshToolsSession{
		root: root, environment: "linux-native", home: t.TempDir(),
		output: &output, errorOutput: &bytes.Buffer{},
		messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
		execOutput: func(command string, arguments ...string) ([]byte, error) {
			snapshotCalls++
			return []byte(`{"protocol_version":1,"can_repair":false}`), nil
		},
		runProgram: func(model tea.Model) (tea.Model, error) {
			switch model.(type) {
			case sshLauncher:
				launcherCalls++
				if launcherCalls == 1 {
					return sshLauncher{action: "direct-status"}, nil
				}
				return sshLauncher{}, nil
			case sshStatusView:
				statusCalls++
				if statusCalls == 1 {
					return sshStatusView{action: "refresh"}, nil
				}
				return sshStatusView{}, nil
			default:
				return nil, fmt.Errorf("unexpected model %T", model)
			}
		},
	}
	if err := session.runSSHTools(); err != nil {
		t.Fatal(err)
	}
	if snapshotCalls != 2 || session.successes != 0 ||
		!strings.Contains(output.String(), "No changes made.") || strings.Contains(output.String(), "SUCCESS") {
		t.Fatalf("snapshotCalls=%d successes=%d output=%q", snapshotCalls, session.successes, output.String())
	}
}

func TestSSHDirectStatusRepairSuccessFailureAndCancel(t *testing.T) {
	makeSession := func(input string, repairErr error) (*sshToolsSession, *bytes.Buffer, *[]string, *int) {
		var output bytes.Buffer
		root := t.TempDir()
		helper := filepath.Join(root, "packages", "ssh_tools", "direct_link.py")
		if err := os.MkdirAll(filepath.Dir(helper), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(helper, nil, 0644); err != nil {
			t.Fatal(err)
		}
		var notices []string
		repairRuns := 0
		statusCalls := 0
		session := &sshToolsSession{
			root: root, environment: "linux-native", input: strings.NewReader(input),
			output: &output, errorOutput: &bytes.Buffer{},
			messages: terminaloutput.New(&output, "ssh-tools", nil, terminaloutput.ColorModeNever),
			isRoot:   func() bool { return false },
			execOutput: func(command string, arguments ...string) ([]byte, error) {
				return []byte(`{"protocol_version":1,"can_repair":true}`), nil
			},
			execRun: func(command string, arguments ...string) error {
				repairRuns++
				return repairErr
			},
			runProgram: func(model tea.Model) (tea.Model, error) {
				view, ok := model.(sshStatusView)
				if !ok {
					return nil, fmt.Errorf("unexpected model %T", model)
				}
				notices = append(notices, view.notice)
				statusCalls++
				if statusCalls == 1 {
					return sshStatusView{action: "repair"}, nil
				}
				return sshStatusView{}, nil
			},
		}
		return session, &output, &notices, &repairRuns
	}

	t.Run("success", func(t *testing.T) {
		session, _, notices, repairRuns := makeSession("y\n", nil)
		if err := session.directStatus(); err != nil {
			t.Fatal(err)
		}
		if *repairRuns != 1 || session.successes != 1 || len(*notices) != 2 || !strings.Contains((*notices)[1], "Repair completed") {
			t.Fatalf("repairRuns=%d successes=%d notices=%#v", *repairRuns, session.successes, *notices)
		}
	})

	t.Run("failure", func(t *testing.T) {
		session, output, _, repairRuns := makeSession("y\nn\n", fmt.Errorf("dnsmasq failed"))
		if err := session.directStatus(); err != nil {
			t.Fatal(err)
		}
		if *repairRuns != 1 || session.successes != 0 ||
			!strings.Contains(output.String(), "ERROR]") ||
			!strings.Contains(output.String(), "Return to status screen? [Y/n] (default: Y)") {
			t.Fatalf("repairRuns=%d successes=%d output=%q", *repairRuns, session.successes, output.String())
		}
	})

	t.Run("cancel", func(t *testing.T) {
		session, _, notices, repairRuns := makeSession("n\n", nil)
		if err := session.directStatus(); err != nil {
			t.Fatal(err)
		}
		if *repairRuns != 0 || session.successes != 0 || len(*notices) != 2 || (*notices)[1] != "Repair cancelled." {
			t.Fatalf("repairRuns=%d successes=%d notices=%#v", *repairRuns, session.successes, *notices)
		}
	})
}

var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(text string) string {
	return ansiEscapePattern.ReplaceAllString(text, "")
}

func TestSSHStatusViewWrapsLongRemediationAndScrollsAt80x24(t *testing.T) {
	longCmd := "sudo systemctl unmask NetworkManager && sudo systemctl enable --now NetworkManager"
	var checks []DirectCheck
	for i := 1; i <= 14; i++ {
		checks = append(checks, DirectCheck{
			ID:     fmt.Sprintf("check_%02d", i),
			Status: "ok",
			Label:  fmt.Sprintf("Health check number %02d passed", i),
		})
	}
	checks[0] = DirectCheck{
		ID:          "networkmanager",
		Status:      "fail",
		Label:       "NetworkManager.service is masked",
		Remediation: longCmd,
	}
	snap := DirectLinkSnapshot{
		Config:        &DirectConfig{Interface: "eth0", Subnet: "172.30.77.0/24", Address: "172.30.77.1"},
		DHCPRange:     &DirectDHCPRange{First: "172.30.77.100", Last: "172.30.77.200"},
		StatusMonitor: DirectStatusMonitor{Installed: true},
		Checks:        checks,
		CanRepair:     true,
	}

	model := newSSHStatusView(snap, true, "Repair notice", false, 80, 24)
	content := model.View().Content
	if len(strings.Split(content, "\n")) > 24 {
		t.Fatalf("80x24 view overflowed 24 lines: %d", len(strings.Split(content, "\n")))
	}
	if !strings.Contains(content, "Suggested fix") {
		t.Fatalf("80x24 status view clipped Suggested fix:\n%s", content)
	}
	if strings.Contains(content, "…") {
		t.Fatalf("long remediation command was truncated with ellipsis instead of wrapped:\n%s", content)
	}
	normalized := strings.Join(strings.Fields(stripANSI(content)), " ")
	if !strings.Contains(normalized, longCmd) {
		t.Fatalf("wrapped status view did not preserve full command %q:\n%s", longCmd, content)
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: 'j'})
	for range 12 {
		updated, _ = updated.(sshStatusView).Update(tea.KeyPressMsg{Code: 'j'})
	}
	scrolled := updated.(sshStatusView).View().Content
	if !strings.Contains(scrolled, "Health check number 14 passed") {
		t.Fatalf("scrolling down did not reveal bottom health check:\n%s", scrolled)
	}
}

func TestSSHInterfacePickerWrapsLongBlockerRemediationAt80x24(t *testing.T) {
	longFix := "sudo systemctl unmask NetworkManager && sudo systemctl enable --now NetworkManager"
	snap := DirectLinkSnapshot{
		InterfaceDetails: []DirectInterface{{Name: "eth0", Carrier: "up", Eligible: true}},
		SetupBlockers: []DirectBlocker{
			{ID: "networkmanager", Message: "NetworkManager.service is masked", Remediation: longFix},
		},
	}
	model := newSSHInterfacePicker(snap, 80, 24)
	content := model.View().Content
	if strings.Contains(content, "…") {
		t.Fatalf("picker truncated remediation command instead of wrapping:\n%s", content)
	}
	normalized := strings.Join(strings.Fields(stripANSI(content)), " ")
	if !strings.Contains(normalized, longFix) {
		t.Fatalf("picker did not preserve full remediation command %q:\n%s", longFix, content)
	}
}

func TestSSHProfileWriteAndRemoval(t *testing.T) {
	home := t.TempDir()
	profile := SSHProfile{Alias: "lab", Hostname: "192.0.2.1", User: "dev", Port: 2222}
	if err := SaveSSHProfile(home, profile); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(home, ".ssh", "config"))
	if err != nil || !strings.HasPrefix(string(data), SSHIncludeBlock) {
		t.Fatalf("include = %q, %v", data, err)
	}
	profiles, err := LoadSSHProfiles(home)
	if err != nil || len(profiles) != 1 || profiles[0].Alias != "lab" {
		t.Fatalf("profiles = %#v, %v", profiles, err)
	}
	if err := RemoveSSHProfile(home, "lab"); err != nil {
		t.Fatal(err)
	}
	profiles, err = LoadSSHProfiles(home)
	if err != nil || len(profiles) != 0 {
		t.Fatalf("profiles after remove = %#v, %v", profiles, err)
	}
}

func TestSSHProfileRefusesUnmanagedHostAndSymlinkedConfig(t *testing.T) {
	home := t.TempDir()
	ssh := filepath.Join(home, ".ssh")
	if err := os.Mkdir(ssh, 0700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(ssh, "config")
	if err := os.WriteFile(config, []byte("Host lab\n  HostName example.org\n"), 0600); err != nil {
		t.Fatal(err)
	}
	profile := SSHProfile{Alias: "lab", Hostname: "192.0.2.1", User: "dev", Port: 22}
	if err := CheckSSHProfileDestination(home, profile); err == nil || !strings.Contains(err.Error(), "unmanaged") {
		t.Fatalf("collision error = %v", err)
	}
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "elsewhere"), config); err != nil {
		t.Fatal(err)
	}
	if err := CheckSSHProfileDestination(home, profile); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("symlink error = %v", err)
	}
}

func TestSSHProfileSupportsHomePathWithSpaces(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home with spaces")
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	profile := SSHProfile{Alias: "lab", Hostname: "example.org", User: "dev", Port: 22}
	if err := SaveSSHProfile(home, profile); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(home, ".ssh", "ssh-tools", "config.d", "lab.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "IdentityFile \"") {
		t.Fatalf("identity is not quoted: %q", data)
	}
	profiles, err := LoadSSHProfiles(home)
	if err != nil || len(profiles) != 1 {
		t.Fatalf("profiles = %#v, %v", profiles, err)
	}
}

func TestSSHProfileSupportsCustomDirectivesCommentsAndExtraHostBlocks(t *testing.T) {
	home := t.TempDir()
	profile := SSHProfile{Alias: "rasp", Hostname: "fe80::1%%enp5s0", User: "raspberry", Port: 22}
	if err := SaveSSHProfile(home, profile); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(home, ".ssh", "ssh-tools", "keys", "rasp")
	custom := fmt.Sprintf(`# Custom direct link profile
Host rasp
    HostName fe80::1%%%%enp5s0
    AddressFamily inet6
    HostKeyAlias 192.168.77.2
    ServerAliveInterval=30
    ProxyCommand ssh -W %%h:%%p bastion
    User raspberry
    Port 22
    IdentityFile %q
    IdentitiesOnly yes

Host rasp-usb
    HostName 192.168.77.2
    User raspberry
    Port 2222
    IdentityFile %q
    IdentitiesOnly yes
`, key, key)
	path := filepath.Join(home, ".ssh", "ssh-tools", "config.d", "rasp.conf")
	if err := os.WriteFile(path, []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	profiles, err := LoadSSHProfiles(home)
	if err != nil {
		t.Fatalf("LoadSSHProfiles returned error: %v", err)
	}
	if len(profiles) != 1 {
		t.Fatalf("len(profiles) = %d, want 1", len(profiles))
	}
	got := profiles[0]
	if got.Alias != "rasp" || got.Hostname != "fe80::1%%enp5s0" || got.User != "raspberry" || got.Port != 22 || got.IdentityPath != key {
		t.Fatalf("profile = %#v", got)
	}
}

func TestSSHProfileSavePreservesCustomDirectivesAndExtraBlocks(t *testing.T) {
	home := t.TempDir()
	initial := SSHProfile{Alias: "orangealvo", Hostname: "172.30.77.1", User: "orangepi", Port: 22}
	if err := SaveSSHProfile(home, initial); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(home, ".ssh", "ssh-tools", "keys", "orangealvo")
	custom := fmt.Sprintf(`# Managed with extra options
Host orangealvo
    HostName 172.30.77.1
    HostKeyAlias orangealvo
    AddressFamily inet
    User orangepi
    Port 22
    IdentityFile %q
    IdentitiesOnly yes

Host orangealvo-alt
    HostName 172.30.77.2
    User orangepi
`, key)
	path := filepath.Join(home, ".ssh", "ssh-tools", "config.d", "orangealvo.conf")
	if err := os.WriteFile(path, []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}

	updated := SSHProfile{Alias: "orangealvo", Hostname: "172.30.77.9", User: "admin", Port: 2222}
	if err := SaveSSHProfile(home, updated); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"# Managed with extra options",
		"HostName 172.30.77.9",
		"HostKeyAlias orangealvo",
		"AddressFamily inet",
		"User admin",
		"Port 2222",
		"Host orangealvo-alt",
		"HostName 172.30.77.2",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("saved config missing %q:\n%s", want, text)
		}
	}
	profiles, err := LoadSSHProfiles(home)
	if err != nil || len(profiles) != 1 || profiles[0].Hostname != "172.30.77.9" || profiles[0].User != "admin" || profiles[0].Port != 2222 {
		t.Fatalf("reloaded profiles = %#v, %v", profiles, err)
	}
}

func TestSSHProfileRejectsDamagedManagedProfile(t *testing.T) {
	home := t.TempDir()
	profile := SSHProfile{Alias: "lab", Hostname: "example.org", User: "dev", Port: 22}
	if err := SaveSSHProfile(home, profile); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".ssh", "ssh-tools", "config.d", "lab.conf")
	if err := os.WriteFile(path, []byte("Host wrong\n    HostName example.org\n    User dev\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSSHProfiles(home); err == nil || !strings.Contains(err.Error(), "missing host") {
		t.Fatalf("expected missing host error, got %v", err)
	}
}

func TestSSHProfileLoadSkipsProfilesWithExternalKeyPath(t *testing.T) {
	home := t.TempDir()
	if err := SaveSSHProfile(home, SSHProfile{Alias: "lab", Hostname: "example.org", User: "dev", Port: 22}); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(home, ".ssh", "external_key")
	config := "Host external\n    HostName example.net\n    User dev\n    Port 22\n    IdentityFile \"" + external + "\"\n"
	path := filepath.Join(home, ".ssh", "ssh-tools", "config.d", "external.conf")
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	profiles, err := LoadSSHProfiles(home)
	if err != nil || len(profiles) != 1 || profiles[0].Alias != "lab" {
		t.Fatalf("profiles = %#v, %v", profiles, err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != config {
		t.Fatalf("external profile was modified: %q, %v", after, err)
	}
	if _, err := os.Stat(external); !os.IsNotExist(err) {
		t.Fatalf("external key must not be touched, stat err = %v", err)
	}
}
