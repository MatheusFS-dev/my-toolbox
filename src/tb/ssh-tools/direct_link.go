package ssh

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

type DirectConfig struct {
	Interface string `json:"interface"`
	Subnet    string `json:"subnet"`
	Address   string `json:"address"`
}

type DirectRuntime struct {
	Active    bool   `json:"active"`
	Dnsmasq   bool   `json:"dnsmasq"`
	SSHServer bool   `json:"ssh_server"`
	Firewall  string `json:"firewall"`
}

type DirectStatusMonitor struct {
	Installed bool `json:"installed"`
}

type DirectDistro struct {
	ID         string `json:"id"`
	PkgManager string `json:"pkg_manager"`
}

type DirectDHCPRange struct {
	First string `json:"first"`
	Last  string `json:"last"`
}

type DirectInterface struct {
	Name         string   `json:"name"`
	Carrier      string   `json:"carrier"`
	Operstate    string   `json:"operstate"`
	Addresses    []string `json:"addresses"`
	HasGateway   bool     `json:"has_gateway"`
	NMState      string   `json:"nm_state"`
	NMConnection string   `json:"nm_connection"`
	Eligible     bool     `json:"eligible"`
	Reason       string   `json:"reason"`
	Remediation  string   `json:"remediation"`
}

type DirectLease struct {
	IP       string `json:"ip"`
	MAC      string `json:"mac"`
	Hostname string `json:"hostname"`
	Expires  int64  `json:"expires"`
}

type DirectCheck struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Label       string `json:"label"`
	Detail      string `json:"detail"`
	Remediation string `json:"remediation"`
	Repairable  bool   `json:"repairable"`
}

type DirectIssue struct {
	Severity    string `json:"severity"`
	Message     string `json:"message"`
	Remediation string `json:"remediation"`
	Repairable  bool   `json:"repairable"`
}

type DirectBlocker struct {
	ID          string `json:"id"`
	Message     string `json:"message"`
	Remediation string `json:"remediation"`
}

type DirectLinkSnapshot struct {
	ProtocolVersion     int                 `json:"protocol_version"`
	Available           bool                `json:"available"`
	Config              *DirectConfig       `json:"config"`
	Runtime             DirectRuntime       `json:"runtime"`
	Interfaces          []string            `json:"interfaces"`
	InterfaceDetails    []DirectInterface   `json:"interface_details"`
	MissingDependencies []string            `json:"missing_dependencies"`
	StatusMonitor       DirectStatusMonitor `json:"status_monitor"`
	Distro              DirectDistro        `json:"distro"`
	DHCPRange           *DirectDHCPRange    `json:"dhcp_range"`
	Leases              []DirectLease       `json:"leases"`
	Checks              []DirectCheck       `json:"checks"`
	Issues              []DirectIssue       `json:"issues"`
	SetupBlockers       []DirectBlocker     `json:"setup_blockers"`
	CanRepair           bool                `json:"can_repair"`
}

func (session *sshToolsSession) loadDirectSnapshot() (DirectLinkSnapshot, error) {
	var data []byte
	var err error
	if session.execOutput != nil {
		data, err = session.execOutput("python3", session.helperPath(), "snapshot")
	} else {
		data, err = exec.Command("python3", session.helperPath(), "snapshot").Output()
	}
	if err != nil {
		return DirectLinkSnapshot{}, fmt.Errorf("failed to inspect direct Ethernet state: %w", err)
	}
	var snapshot DirectLinkSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return DirectLinkSnapshot{}, fmt.Errorf("invalid direct Ethernet snapshot: %w", err)
	}
	return snapshot, nil
}
