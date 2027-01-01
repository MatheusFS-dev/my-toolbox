"""Privileged direct Ethernet SSH link manager for ssh-tools."""

import ipaddress
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[2] / "shared" / "python"))
from toolbox_output import terminal_output


STATE_DIR = pathlib.Path("/var/lib/ssh-tools")
STATE_FILE = STATE_DIR / "direct-link.json"
DNSMASQ_FILE = pathlib.Path("/etc/dnsmasq.d/ssh-tools-direct-link.conf")
DNSMASQ_CONF_FILE = pathlib.Path("/etc/dnsmasq.conf")
DNSMASQ_DROPIN_DIR = pathlib.Path("/etc/systemd/system/dnsmasq.service.d")
DNSMASQ_DROPIN_FILE = DNSMASQ_DROPIN_DIR / "ssh-tools-retry.conf"
DNSMASQ_DROPIN_MARKER = "# Managed by ssh-tools"
NM_CONNECTION = "ssh-tools-direct-link"
NM_CONNECTIONS_DIR = pathlib.Path("/etc/NetworkManager/system-connections")
LEASE_FILES = (
    pathlib.Path("/var/lib/misc/dnsmasq.leases"),
    pathlib.Path("/var/lib/dnsmasq/dnsmasq.leases"),
)
EXTRA_BIN_DIRS = ("/usr/sbin", "/sbin", "/usr/bin", "/bin")
AUTOSTART_NAME = "ssh-tools-direct-link-status.desktop"
INTERFACE_PATTERN = re.compile(r"^[a-zA-Z0-9][a-zA-Z0-9_.:-]{0,31}$")
PROTOCOL_VERSION = 1


def dhcp_range(subnet, address):
    """Return DHCP bounds inside an IPv4 subnet away from the local endpoint.

    Args:
        subnet: Canonical IPv4 CIDR network.
        address: Local IPv4 address assigned to the link.

    Returns:
        tuple[str, str]: First and last DHCP addresses.

    Raises:
        ValueError: The network has too few usable addresses.
    """
    network = ipaddress.ip_network(subnet, strict=True)
    host = ipaddress.ip_address(address)
    if network.version != 4 or host not in network or host in (network.network_address, network.broadcast_address):
        raise ValueError("local address must be usable inside the IPv4 link subnet")
    usable = network.num_addresses - 2
    if usable < 3:
        raise ValueError("link subnet must have at least two DHCP addresses")
    if str(network) == "172.30.77.0/24" and str(host) == "172.30.77.1":
        return "172.30.77.100", "172.30.77.200"
    base = int(network.network_address)
    high_start = max(base + 1, int(host) + 1)
    high_end = base + usable
    low_start = base + 1
    low_end = min(base + usable, int(host) - 1)
    if high_end - high_start >= 1:
        first = high_start
        last = min(high_end, high_start + 100)
    elif low_end - low_start >= 1:
        first = low_start
        last = min(low_end, low_start + 100)
    else:
        raise ValueError("link subnet does not leave a contiguous DHCP range")
    return str(ipaddress.ip_address(first)), str(ipaddress.ip_address(last))


def validate_config(value):
    """Validate setup JSON before any system mutation.

    Args:
        value: JSON object with interface, subnet, and address strings.

    Returns:
        dict: Normalized validated configuration.

    Raises:
        ValueError: Invalid interface or network settings.
    """
    if not isinstance(value, dict) or set(value) != {"interface", "subnet", "address"}:
        raise ValueError("setup requires interface, subnet, and address")
    interface = value["interface"]
    if not isinstance(interface, str) or not INTERFACE_PATTERN.fullmatch(interface):
        raise ValueError("invalid Ethernet interface")
    network = ipaddress.ip_network(value["subnet"], strict=True)
    address = ipaddress.ip_address(value["address"])
    if network.version != 4 or address.version != 4:
        raise ValueError("direct Ethernet requires IPv4")
    dhcp_range(str(network), str(address))
    return {"interface": interface, "subnet": str(network), "address": str(address)}


def run(arguments, check=True):
    """Run a command as an argument array without a shell.

    Args:
        arguments: Executable and literal arguments.
        check: Raise when the process fails.

    Returns:
        subprocess.CompletedProcess: Captured command result.
    """
    command_name = os.path.basename(arguments[0])
    resolved = find_executable(arguments[0]) or arguments[0]
    invocation = [resolved] + list(arguments[1:])
    mutating = ((command_name == "nmcli" and len(arguments) > 2 and
                 arguments[1] == "connection" and arguments[2] in ("add", "up", "down", "delete", "reload")) or
                (command_name == "systemctl" and len(arguments) > 1 and
                 arguments[1] in ("enable", "disable", "stop", "restart", "daemon-reload")) or
                (command_name == "ufw" and len(arguments) > 1 and
                 arguments[1] in ("allow", "delete", "--force")))
    if mutating:
        return subprocess.run(invocation, check=check)
    return subprocess.run(invocation, check=check, text=True, stdout=subprocess.PIPE,
                          stderr=subprocess.PIPE)


def find_executable(name):
    """Locate an executable on PATH or standard system sbin directories.

    Args:
        name: Executable file name.

    Returns:
        str | None: Resolved executable path, or None if not found.
    """
    found = shutil.which(name)
    if found:
        return found
    for directory in EXTRA_BIN_DIRS:
        candidate = pathlib.Path(directory) / name
        try:
            if candidate.is_file() and os.access(str(candidate), os.X_OK):
                return str(candidate)
        except OSError:
            continue
    return None


def detect_distro(os_release_path=pathlib.Path("/etc/os-release")):
    """Identify the Linux distribution ID and available package manager.

    Args:
        os_release_path: Path to the os-release metadata file.

    Returns:
        dict: Keys ``id`` and ``pkg_manager``.
    """
    distro_id = "linux"
    try:
        for line in os_release_path.read_text(encoding="utf-8", errors="ignore").splitlines():
            stripped = line.strip()
            if stripped.startswith("ID="):
                distro_id = stripped.split("=", 1)[1].strip().strip('"').strip("'").lower() or "linux"
                break
    except OSError:
        pass
    pkg_manager = "unknown"
    for binary, manager in (
        ("apt-get", "apt"),
        ("dnf", "dnf"),
        ("pacman", "pacman"),
        ("zypper", "zypper"),
        ("apk", "apk"),
    ):
        if find_executable(binary):
            pkg_manager = manager
            break
    return {"id": distro_id, "pkg_manager": pkg_manager}


def install_hint(pkg_manager, package):
    """Build a distro-specific package installation instruction.

    Args:
        pkg_manager: Detected package manager name.
        package: Logical package identifier (``dnsmasq``, ``openssh``, ``networkmanager``, ``iproute2``).

    Returns:
        str: Copyable command or fallback guidance.
    """
    names = {
        "dnsmasq": {
            "apt": "dnsmasq",
            "dnf": "dnsmasq",
            "pacman": "dnsmasq",
            "zypper": "dnsmasq",
            "apk": "dnsmasq",
        },
        "openssh": {
            "apt": "openssh-server",
            "dnf": "openssh-server",
            "pacman": "openssh",
            "zypper": "openssh",
            "apk": "openssh",
        },
        "networkmanager": {
            "apt": "network-manager",
            "dnf": "NetworkManager",
            "pacman": "networkmanager",
            "zypper": "NetworkManager",
            "apk": "networkmanager",
        },
        "iproute2": {
            "apt": "iproute2",
            "dnf": "iproute",
            "pacman": "iproute2",
            "zypper": "iproute2",
            "apk": "iproute2",
        },
    }
    target = names.get(package, {}).get(pkg_manager, package)
    templates = {
        "apt": "sudo apt update && sudo apt install -y {0}",
        "dnf": "sudo dnf install -y {0}",
        "pacman": "sudo pacman -S {0}",
        "zypper": "sudo zypper install -y {0}",
        "apk": "sudo apk add {0}",
    }
    if pkg_manager in templates:
        return templates[pkg_manager].format(target)
    return "Install package {0} using your system package manager.".format(target)


def unit_load_state(unit):
    """Query the systemd LoadState for a unit file.

    Args:
        unit: Systemd unit name (e.g. ``dnsmasq.service``).

    Returns:
        str: Load state such as ``loaded``, ``masked``, ``not-found``, or ``unknown``.
    """
    if not find_executable("systemctl"):
        return "unknown"
    result = run(["systemctl", "show", "-p", "LoadState", "--value", unit], check=False)
    if result.returncode != 0:
        return "not-found"
    state = result.stdout.strip()
    return state or "not-found"


def detect_ssh_service():
    """Return the installed SSH systemd service name, if any.

    Returns:
        str | None: ``ssh``, ``sshd``, or None when neither unit is loaded.
    """
    if unit_load_state("ssh.service") == "loaded":
        return "ssh"
    if unit_load_state("sshd.service") == "loaded":
        return "sshd"
    return None


def dependencies():
    """Return missing executables and systemd units needed for direct link setup.

    Returns:
        list[str]: Missing command or systemd unit names.
    """
    missing = [name for name in ("nmcli", "dnsmasq", "systemctl", "sshd", "ip") if find_executable(name) is None]
    if "systemctl" not in missing:
        if "nmcli" not in missing and unit_load_state("NetworkManager.service") != "loaded":
            missing.append("NetworkManager.service")
        if "dnsmasq" not in missing and unit_load_state("dnsmasq.service") != "loaded":
            missing.append("dnsmasq.service")
        if "sshd" not in missing and detect_ssh_service() is None:
            missing.append("ssh.service")
    return missing


def check_network_overlap(config):
    """Reject a link subnet already present on another local interface.

    Args:
        config: Validated interface and subnet settings.

    Raises:
        RuntimeError: The requested network overlaps a local IPv4 route.
    """
    target = ipaddress.ip_network(config["subnet"])
    interfaces = json.loads(run(["ip", "-j", "-4", "addr", "show"]).stdout)
    for interface in interfaces:
        if interface.get("ifname") == config["interface"]:
            continue
        for item in interface.get("addr_info", []):
            if item.get("family") != "inet":
                continue
            existing = ipaddress.ip_network("{0}/{1}".format(
                item["local"], item["prefixlen"]), strict=False)
            if target.overlaps(existing):
                raise RuntimeError("direct-link subnet overlaps another local interface")


def eligible_interfaces(net_root=pathlib.Path("/sys/class/net")):
    """List hardware physical or USB Ethernet links that NetworkManager can address.

    Args:
        net_root: Sysfs network class directory.

    Returns:
        list[str]: Sorted hardware Ethernet interface names.
    """
    if not net_root.is_dir():
        return []
    result = []
    for path in net_root.iterdir():
        try:
            if path.name == "lo" or (path / "wireless").exists():
                continue
            if not (path / "device").exists():
                continue
            type_file = path / "type"
            if type_file.exists() and type_file.read_text(encoding="ascii").strip() == "1":
                result.append(path.name)
        except OSError:
            continue
    return sorted(result)


def _split_nmcli_terse(line):
    """Split one nmcli terse colon-delimited line honoring backslash escapes."""
    fields = []
    current = []
    escaped = False
    for char in line:
        if escaped:
            current.append(char)
            escaped = False
        elif char == "\\":
            escaped = True
        elif char == ":":
            fields.append("".join(current))
            current = []
        else:
            current.append(char)
    if escaped:
        current.append("\\")
    fields.append("".join(current))
    return fields


def _read_sysfs_text(path, default="unknown"):
    """Read a single stripped line from sysfs, returning default on error."""
    try:
        value = path.read_text(encoding="ascii", errors="ignore").strip()
        return value if value else default
    except OSError:
        return default


def interface_carrier(interface, net_root=pathlib.Path("/sys/class/net")):
    """Return physical link carrier state for an interface.

    Args:
        interface: Network interface name.
        net_root: Sysfs network class directory.

    Returns:
        str: ``up``, ``down``, or ``unknown``.
    """
    raw = _read_sysfs_text(net_root / interface / "carrier", default="")
    if raw == "1":
        return "up"
    if raw == "0":
        return "down"
    return "unknown"


def inspect_interfaces(state=None, net_root=pathlib.Path("/sys/class/net")):
    """Inspect all hardware Ethernet interfaces for picker display and diagnostics.

    Args:
        state: Optional loaded rollback state dictionary.
        net_root: Sysfs network class directory.

    Returns:
        list[dict]: Structured metadata and setup eligibility per hardware NIC.
    """
    names = eligible_interfaces(net_root=net_root)
    addresses_by_if = {}
    default_route_ifs = set()
    if find_executable("ip"):
        addr_result = run(["ip", "-j", "-4", "addr", "show"], check=False)
        if addr_result.returncode == 0 and addr_result.stdout.strip():
            try:
                for entry in json.loads(addr_result.stdout):
                    ifname = entry.get("ifname", "")
                    cidrs = [
                        "{0}/{1}".format(item["local"], item["prefixlen"])
                        for item in entry.get("addr_info", [])
                        if item.get("family") == "inet" and "local" in item and "prefixlen" in item
                    ]
                    addresses_by_if[ifname] = cidrs
            except ValueError:
                pass
        route_result = run(["ip", "-j", "-4", "route", "show", "default"], check=False)
        if route_result.returncode == 0 and route_result.stdout.strip():
            try:
                for route in json.loads(route_result.stdout):
                    if route.get("dev"):
                        default_route_ifs.add(route["dev"])
            except ValueError:
                pass

    nm_active = bool(find_executable("systemctl")) and service_state("NetworkManager")["active"]
    nm_devices = {}
    if find_executable("nmcli"):
        nm_result = run(["nmcli", "-t", "-f", "DEVICE,TYPE,STATE,CONNECTION", "device"], check=False)
        if nm_result.returncode == 0:
            for line in nm_result.stdout.splitlines():
                if not line.strip():
                    continue
                parts = _split_nmcli_terse(line)
                if len(parts) >= 4:
                    dev_name, _, dev_state, dev_conn = parts[0], parts[1], parts[2], ":".join(parts[3:])
                    if dev_conn == "--":
                        dev_conn = ""
                    nm_devices[dev_name] = {"state": dev_state, "connection": dev_conn}

    managed_iface = state.get("config", {}).get("interface") if isinstance(state, dict) and state.get("config") else ""
    details = []
    for name in names:
        carrier = interface_carrier(name, net_root=net_root)
        operstate = _read_sysfs_text(net_root / name / "operstate", default="unknown")
        nm_info = nm_devices.get(name, {})
        nm_state = nm_info.get("state", "unknown")
        nm_connection = nm_info.get("connection", "")
        has_gateway = name in default_route_ifs
        if not has_gateway and nm_active and find_executable("nmcli"):
            gw = run(["nmcli", "-g", "IP4.GATEWAY", "device", "show", name], check=False)
            if gw.returncode == 0 and gw.stdout.strip() and gw.stdout.strip() != "--":
                has_gateway = True

        eligible = True
        reason = ""
        remediation = ""
        if not nm_active:
            eligible = False
            reason = "NetworkManager inactive"
            remediation = "Start NetworkManager: sudo systemctl enable --now NetworkManager"
        elif nm_state == "unmanaged":
            eligible = False
            reason = "unmanaged by NetworkManager"
            remediation = "Allow NetworkManager to manage {0} (check /etc/netplan, systemd-networkd, or /etc/NetworkManager/NetworkManager.conf).".format(name)
        elif has_gateway:
            eligible = False
            reason = "has default gateway"
            remediation = "Choose a spare Ethernet interface without a default gateway."
        elif managed_iface and name == managed_iface:
            eligible = False
            reason = "already managed by ssh-tools"
            remediation = "Use Direct Ethernet status & diagnostics to inspect/repair, or Undo direct Ethernet setup first."

        details.append({
            "name": name,
            "carrier": carrier,
            "operstate": operstate,
            "addresses": addresses_by_if.get(name, []),
            "has_gateway": has_gateway,
            "nm_state": nm_state,
            "nm_connection": nm_connection,
            "eligible": eligible,
            "reason": reason,
            "remediation": remediation,
        })
    return details


def dnsmasq_includes_conf_dir():
    """Check whether dnsmasq loads configuration snippets from /etc/dnsmasq.d.

    Returns:
        bool: True when /etc/dnsmasq.conf or the dnsmasq service loads /etc/dnsmasq.d.
    """
    try:
        if DNSMASQ_CONF_FILE.exists():
            for line in DNSMASQ_CONF_FILE.read_text(encoding="utf-8", errors="ignore").splitlines():
                stripped = line.strip()
                if stripped.startswith("#") or not stripped:
                    continue
                if re.match(r"^conf-dir\s*=\s*/etc/dnsmasq\.d\b", stripped):
                    return True
    except OSError:
        pass
    if find_executable("systemctl"):
        unit_cat = run(["systemctl", "cat", "dnsmasq.service"], check=False)
        if unit_cat.returncode == 0 and ("/etc/dnsmasq.d" in unit_cat.stdout or "conf-dir" in unit_cat.stdout):
            return True
    init_script = pathlib.Path("/etc/init.d/dnsmasq")
    try:
        if init_script.exists() and "/etc/dnsmasq.d" in init_script.read_text(encoding="utf-8", errors="ignore"):
            return True
    except OSError:
        pass
    return False


def _inspect_udp67_listeners(target_interface=None):
    """Inspect UDP port 67 listeners via ss, separating confirmed vs unverified binds."""
    if not find_executable("ss"):
        return None, False
    result = run(["ss", "-H", "-ulnp"], check=False)
    if result.returncode != 0 or not isinstance(result.stdout, str):
        return None, False
    unverified_wildcard = False
    for line in result.stdout.splitlines():
        parts = line.split()
        if len(parts) < 4:
            continue
        local_addr = parts[3]
        if not (local_addr.endswith(":67") or local_addr.endswith(":bootps")):
            continue
        addr_part = local_addr.rsplit(":", 1)[0]
        if "%" in addr_part:
            bound_iface = addr_part.split("%", 1)[1]
            if not target_interface or bound_iface != target_interface:
                continue
        if "users:(" in line:
            if "dnsmasq" in line:
                continue
            match = re.search(r'"([^"]+)"', line)
            return (match.group(1) if match else local_addr), False
        if addr_part in ("0.0.0.0", "*", "[::]", "::"):
            unverified_wildcard = True
    return None, unverified_wildcard


def udp67_conflict(target_interface=None):
    """Detect a confirmed non-dnsmasq process currently bound to UDP port 67.

    Args:
        target_interface: Optional Ethernet interface being configured.

    Returns:
        str | None: Conflicting process name, or None when no conflict is confirmed.
    """
    holder, _ = _inspect_udp67_listeners(target_interface=target_interface)
    return holder


def read_dhcp_leases(subnet=None):
    """Read active dnsmasq DHCP leases from standard lease locations.

    Args:
        subnet: Optional IPv4 CIDR string to filter leases.

    Returns:
        list[dict]: Lease records with ``ip``, ``mac``, ``hostname``, and ``expires``.
    """
    network = None
    if subnet:
        try:
            network = ipaddress.ip_network(subnet, strict=False)
        except ValueError:
            network = None
    leases = []
    seen = set()
    for path in LEASE_FILES:
        try:
            if not path.exists():
                continue
            text = path.read_text(encoding="utf-8", errors="ignore")
        except OSError:
            continue
        for line in text.splitlines():
            parts = line.split()
            if len(parts) < 4:
                continue
            try:
                expires = int(parts[0])
                ip_obj = ipaddress.ip_address(parts[2])
            except ValueError:
                continue
            if network is not None and ip_obj not in network:
                continue
            mac = parts[1]
            hostname = "" if parts[3] == "*" else parts[3]
            key = (str(ip_obj), mac)
            if key in seen:
                continue
            seen.add(key)
            leases.append({"ip": str(ip_obj), "mac": mac, "hostname": hostname, "expires": expires})
    return leases


def _inspect_nm_profile_files(connections_dir=NM_CONNECTIONS_DIR):
    """Safely inspect ssh-tools NetworkManager profile files without requiring root."""
    info = {"accessible": True, "files": [], "empty_files": []}
    try:
        if not connections_dir.is_dir():
            return info
        for name in (NM_CONNECTION + ".nmconnection", NM_CONNECTION):
            candidate = connections_dir / name
            if candidate.is_symlink() or not candidate.exists():
                continue
            size = candidate.stat().st_size
            info["files"].append({"path": str(candidate), "size": size})
            if size == 0:
                info["empty_files"].append(str(candidate))
    except OSError:
        info["accessible"] = False
    return info


def service_state(name):
    """Read systemd enablement and activity for one service.

    Args:
        name: Systemd service name.

    Returns:
        dict: Boolean enabled and active flags.
    """
    return {"enabled": run(["systemctl", "is-enabled", name], check=False).returncode == 0,
            "active": run(["systemctl", "is-active", name], check=False).returncode == 0}


def snapshot(state_path=STATE_FILE):
    """Build the versioned machine-readable direct-link snapshot and diagnostics.

    Args:
        state_path: Path to the saved rollback state.

    Returns:
        dict: Configuration, runtime, dependencies, interface metadata, leases, and diagnostic checks.
    """
    state = None
    if state_path.is_symlink():
        raise RuntimeError("refusing symlinked ssh-tools rollback state")
    if state_path.exists():
        state = json.loads(state_path.read_text(encoding="utf-8"))

    distro = detect_distro()
    pkg = distro["pkg_manager"]
    missing = dependencies()
    interface_details = inspect_interfaces(state=state)
    interfaces = [item["name"] for item in interface_details]
    config = state.get("config") if state else None
    dhcp_bounds = None
    if config:
        try:
            first, last = dhcp_range(config["subnet"], config["address"])
            dhcp_bounds = {"first": first, "last": last}
        except ValueError:
            dhcp_bounds = None

    checks = []
    blockers = []

    def add_check(check_id, status, label, detail="", remediation="", repairable=False, blocks_setup=False):
        checks.append({
            "id": check_id,
            "status": status,
            "label": label,
            "detail": detail,
            "remediation": remediation,
            "repairable": repairable,
        })
        if blocks_setup:
            blockers.append({"id": check_id, "message": label, "remediation": remediation})

    has_systemctl = find_executable("systemctl") is not None
    nm_unit_state = unit_load_state("NetworkManager.service") if has_systemctl else "unknown"
    nm_active = has_systemctl and service_state("NetworkManager")["active"]
    if not find_executable("nmcli") or nm_unit_state == "not-found":
        add_check("networkmanager", "fail", "NetworkManager is not installed",
                  remediation=install_hint(pkg, "networkmanager"), blocks_setup=True)
    elif nm_unit_state == "masked":
        add_check("networkmanager", "fail", "NetworkManager.service is masked",
                  remediation="sudo systemctl unmask NetworkManager && sudo systemctl enable --now NetworkManager",
                  blocks_setup=True)
    elif not nm_active:
        add_check("networkmanager", "fail", "NetworkManager.service is not active",
                  remediation="sudo systemctl enable --now NetworkManager", blocks_setup=True)
    else:
        add_check("networkmanager", "ok", "NetworkManager.service active")

    dnsmasq_bin = find_executable("dnsmasq")
    dnsmasq_unit = unit_load_state("dnsmasq.service") if has_systemctl else "unknown"
    if dnsmasq_bin and dnsmasq_unit == "not-found":
        add_check("dnsmasq_unit", "fail", "dnsmasq.service unit missing (only dnsmasq-base found)",
                  remediation=install_hint(pkg, "dnsmasq"), blocks_setup=True)
    elif not dnsmasq_bin:
        add_check("dnsmasq_unit", "fail", "dnsmasq is not installed",
                  remediation=install_hint(pkg, "dnsmasq"), blocks_setup=True)
    elif dnsmasq_unit == "masked":
        add_check("dnsmasq_unit", "fail", "dnsmasq.service is masked",
                  remediation="sudo systemctl unmask dnsmasq", blocks_setup=True)
    else:
        add_check("dnsmasq_unit", "ok", "dnsmasq.service unit available")

    if dnsmasq_bin and dnsmasq_unit == "loaded":
        if dnsmasq_includes_conf_dir():
            add_check("dnsmasq_conf_dir", "ok", "dnsmasq loads /etc/dnsmasq.d")
        else:
            add_check("dnsmasq_conf_dir", "fail", "/etc/dnsmasq.conf does not load /etc/dnsmasq.d",
                      remediation="Uncomment or add 'conf-dir=/etc/dnsmasq.d' in /etc/dnsmasq.conf",
                      blocks_setup=True)

    ssh_bin = find_executable("sshd")
    detected_ssh = detect_ssh_service() if has_systemctl else None
    if not ssh_bin or detected_ssh is None:
        masked_ssh = has_systemctl and (unit_load_state("ssh.service") == "masked" or unit_load_state("sshd.service") == "masked")
        if masked_ssh:
            add_check("ssh_unit", "fail", "SSH server systemd unit is masked",
                      remediation="sudo systemctl unmask ssh || sudo systemctl unmask sshd", blocks_setup=True)
        else:
            add_check("ssh_unit", "fail", "OpenSSH server (sshd) is not installed",
                      remediation=install_hint(pkg, "openssh"), blocks_setup=True)
    else:
        add_check("ssh_unit", "ok", "{0}.service unit available".format(detected_ssh))

    dnsmasq_active = bool(has_systemctl and service_state("dnsmasq")["active"])
    target_iface = config["interface"] if config else None
    port67_holder, port67_unverified = (None, False) if dnsmasq_active else _inspect_udp67_listeners(target_interface=target_iface)
    if port67_holder:
        add_check("dhcp_port", "fail", "UDP port 67 already in use by {0}".format(port67_holder),
                  remediation="Stop or disable {0} so dnsmasq can serve DHCP on the direct link.".format(port67_holder),
                  blocks_setup=True)
    elif port67_unverified:
        add_check("dhcp_port", "info", "UDP port 67 listener detected (sudo required to verify owner)")

    profile_files = _inspect_nm_profile_files()
    active = False
    server_active = False

    if config:
        blockers.append({
            "id": "already_configured",
            "message": "Direct Ethernet is already configured on {0}.".format(config["interface"]),
            "remediation": "Open Direct Ethernet status & diagnostics to repair, or run Undo direct Ethernet setup first.",
        })
        iface_name = config["interface"]
        if find_executable("nmcli"):
            dev_state = run(["nmcli", "-g", "GENERAL.STATE", "device", "show", iface_name], check=False)
            active = dev_state.returncode == 0 and dev_state.stdout.strip().startswith("100")
            autoconnect = run(["nmcli", "-g", "connection.autoconnect", "connection", "show", NM_CONNECTION], check=False)
            nm_loaded = autoconnect.returncode == 0
            autoconnect_yes = nm_loaded and autoconnect.stdout.strip().lower() == "yes"
        else:
            nm_loaded = False
            autoconnect_yes = False

        if profile_files["empty_files"]:
            add_check("nm_profile", "fail", "NetworkManager profile file is 0 bytes (corrupted or unsynced)",
                      detail=", ".join(profile_files["empty_files"]),
                      remediation="Press f to repair owned config (removes empty profile and recreates it).",
                      repairable=True)
        elif not nm_loaded:
            add_check("nm_profile", "fail", "NetworkManager profile '{0}' is missing".format(NM_CONNECTION),
                      remediation="Press f to repair owned config and recreate the NetworkManager profile.",
                      repairable=True)
        elif not autoconnect_yes:
            add_check("nm_profile", "warn", "NetworkManager profile autoconnect is disabled",
                      remediation="Press f to repair owned config and enable autoconnect.",
                      repairable=True)
        else:
            add_check("nm_profile", "ok", "NetworkManager profile loaded (autoconnect on)")

        iface_meta = next((item for item in interface_details if item["name"] == iface_name), None)
        expected_cidr = "{0}/{1}".format(config["address"], config["subnet"].split("/")[1])
        if iface_meta is None:
            add_check("interface_ip", "fail", "Configured interface {0} is not present".format(iface_name),
                      remediation="Reconnect the Ethernet adapter or run Undo direct Ethernet setup.")
        elif expected_cidr in iface_meta["addresses"]:
            add_check("interface_ip", "ok", "Interface {0} holds {1}".format(iface_name, expected_cidr))
        elif iface_meta["carrier"] == "down":
            add_check("interface_ip", "warn", "Interface {0} has no Ethernet carrier (cable unplugged)".format(iface_name),
                      detail="Link will activate automatically with {0} once connected.".format(expected_cidr))
        else:
            add_check("interface_ip", "fail", "Interface {0} does not hold {1}".format(iface_name, expected_cidr),
                      remediation="Press f to repair owned config and bring up {0}.".format(NM_CONNECTION),
                      repairable=True)

        if DNSMASQ_FILE.exists() and not DNSMASQ_FILE.is_symlink():
            try:
                content = DNSMASQ_FILE.read_text(encoding="utf-8", errors="ignore")
                if "interface=" + iface_name in content:
                    add_check("dnsmasq_config", "ok", "dnsmasq direct-link config present")
                else:
                    add_check("dnsmasq_config", "warn", "dnsmasq direct-link config drifted",
                              remediation="Press f to repair owned config.", repairable=True)
            except OSError:
                add_check("dnsmasq_config", "info", "dnsmasq config requires sudo to inspect")
        else:
            add_check("dnsmasq_config", "fail", "dnsmasq direct-link config is missing",
                      remediation="Press f to repair owned config.", repairable=True)

        if DNSMASQ_DROPIN_FILE.exists() and not DNSMASQ_DROPIN_FILE.is_symlink():
            add_check("dnsmasq_dropin", "ok", "dnsmasq boot-retry drop-in installed")
        else:
            add_check("dnsmasq_dropin", "warn", "dnsmasq boot-retry drop-in not installed",
                      remediation="Press f to repair owned config and install the boot-retry drop-in.",
                      repairable=True)

        if dnsmasq_unit == "loaded":
            if dnsmasq_active:
                add_check("dnsmasq_service", "ok", "dnsmasq.service active")
            else:
                add_check("dnsmasq_service", "fail", "dnsmasq.service is stopped",
                          detail="UDP 67 held by {0}".format(port67_holder) if port67_holder else "",
                          remediation="Press f to repair owned config and restart dnsmasq.",
                          repairable=not bool(port67_holder))

        ssh_name = state.get("ssh_service") or detected_ssh or "ssh"
        server_active = bool(has_systemctl and service_state(ssh_name)["active"])
        if detected_ssh:
            if server_active:
                add_check("ssh_service", "ok", "{0}.service active".format(ssh_name))
            else:
                add_check("ssh_service", "fail", "{0}.service is stopped".format(ssh_name),
                          remediation="Press f to repair owned config and start {0}.".format(ssh_name),
                          repairable=True)
    else:
        if profile_files["empty_files"]:
            add_check("stale_nm_profile", "warn", "Stale 0-byte NetworkManager profile found",
                      detail=", ".join(profile_files["empty_files"]),
                      remediation="Press f to clean stale ssh-tools files.",
                      repairable=True)
        if DNSMASQ_DROPIN_FILE.exists() and not DNSMASQ_DROPIN_FILE.is_symlink():
            try:
                if DNSMASQ_DROPIN_MARKER in DNSMASQ_DROPIN_FILE.read_text(encoding="utf-8", errors="ignore"):
                    add_check("stale_dropin", "warn", "Orphan ssh-tools dnsmasq boot-retry drop-in found",
                              remediation="Press f to clean stale ssh-tools files.",
                              repairable=True)
            except OSError:
                pass
        if DNSMASQ_FILE.exists() or DNSMASQ_FILE.is_symlink():
            add_check("orphan_dnsmasq", "fail", "Unmanaged {0} exists without rollback state".format(DNSMASQ_FILE),
                      remediation="Inspect or remove {0} before running setup.".format(DNSMASQ_FILE),
                      blocks_setup=True)
        if find_executable("nmcli") and run(["nmcli", "-g", "NAME", "connection", "show", NM_CONNECTION], check=False).returncode == 0:
            add_check("orphan_nm", "fail", "NetworkManager connection '{0}' exists without rollback state".format(NM_CONNECTION),
                      remediation="Remove it with: sudo nmcli connection delete {0}".format(NM_CONNECTION),
                      blocks_setup=True)

    firewall = "inactive"
    if find_executable("ufw"):
        result = run(["ufw", "status"], check=False)
        if result.returncode != 0:
            firewall = "unknown"
            add_check("firewall", "info", "UFW status requires sudo to inspect")
        elif "Status: active" in result.stdout:
            firewall = "ufw"
            add_check("firewall", "ok", "UFW firewall active")
        else:
            add_check("firewall", "info", "UFW firewall inactive")
    else:
        add_check("firewall", "info", "UFW not installed")

    user = os.environ.get("SUDO_USER") or os.environ.get("USER") or ""
    try:
        import pwd
        home = pathlib.Path(pwd.getpwnam(user).pw_dir)
    except (ImportError, KeyError):
        home = pathlib.Path.home()
    monitor = home / ".config" / "autostart" / AUTOSTART_NAME
    leases = read_dhcp_leases(config["subnet"]) if config else []
    issues = [
        {
            "severity": "error" if item["status"] == "fail" else "warn",
            "message": item["label"],
            "remediation": item["remediation"],
            "repairable": item["repairable"],
        }
        for item in checks
        if item["status"] in ("warn", "fail")
    ]
    can_repair = any(item["repairable"] for item in checks)
    return {
        "protocol_version": PROTOCOL_VERSION,
        "available": not missing,
        "config": config,
        "runtime": {
            "active": active,
            "dnsmasq": dnsmasq_active,
            "ssh_server": server_active,
            "firewall": firewall,
        },
        "interfaces": interfaces,
        "interface_details": interface_details,
        "missing_dependencies": missing,
        "status_monitor": {"installed": monitor.exists()},
        "distro": distro,
        "dhcp_range": dhcp_bounds,
        "leases": leases,
        "checks": checks,
        "issues": issues,
        "setup_blockers": blockers,
        "can_repair": can_repair,
    }


def _fsync_path(path):
    """Fsync a regular file or directory best-effort on filesystems that support it."""
    try:
        descriptor = os.open(str(path), os.O_RDONLY)
    except OSError:
        return
    try:
        os.fsync(descriptor)
    except OSError:
        pass
    finally:
        os.close(descriptor)


def atomic_write(path, content, mode=0o600):
    """Replace a file atomically with restrictive permissions and directory fsync.

    Args:
        path: Destination path.
        content: UTF-8 text.
        mode: Final POSIX permission bits.
    """
    path.parent.mkdir(parents=True, exist_ok=True)
    descriptor, temporary = tempfile.mkstemp(prefix=".ssh-tools-", dir=str(path.parent))
    try:
        with os.fdopen(descriptor, "w", encoding="utf-8") as stream:
            stream.write(content)
            stream.flush()
            os.fsync(stream.fileno())
        os.chmod(temporary, mode)
        os.replace(temporary, path)
        _fsync_path(path.parent)
    finally:
        if os.path.exists(temporary):
            os.unlink(temporary)


def render_dnsmasq_config(config):
    """Render the managed dnsmasq snippet using Linux netlink bind-dynamic.

    Args:
        config: Validated setup configuration.

    Returns:
        str: dnsmasq configuration file content.
    """
    first, last = dhcp_range(config["subnet"], config["address"])
    return "port=0\ninterface={0}\nbind-dynamic\ndhcp-range={1},{2},12h\n".format(
        config["interface"], first, last)


def render_dnsmasq_dropin():
    """Render the managed systemd drop-in mitigating dnsmasq boot races.

    Returns:
        str: Systemd drop-in INI content.
    """
    return (
        "{0}\n"
        "[Unit]\n"
        "After=NetworkManager-wait-online.service\n"
        "Wants=NetworkManager-wait-online.service\n\n"
        "[Service]\n"
        "Restart=on-failure\n"
        "RestartSec=3\n"
    ).format(DNSMASQ_DROPIN_MARKER)


def find_nm_profile_files(connections_dir=None):
    """Return existing regular NetworkManager profile files for NM_CONNECTION.

    Args:
        connections_dir: Optional override for NetworkManager system-connections dir.

    Returns:
        list[pathlib.Path]: Matching regular file paths.
    """
    base = NM_CONNECTIONS_DIR if connections_dir is None else connections_dir
    if not base.is_dir():
        return []
    found = []
    for name in (NM_CONNECTION + ".nmconnection", NM_CONNECTION):
        candidate = base / name
        if not candidate.is_symlink() and candidate.is_file():
            found.append(candidate)
    return found


def cleanup_empty_nm_profiles(connections_dir=None):
    """Remove 0-byte corrupted NetworkManager profile files for NM_CONNECTION.

    Args:
        connections_dir: Optional override for NetworkManager system-connections dir.

    Returns:
        bool: True if any 0-byte profile file was removed.
    """
    base = NM_CONNECTIONS_DIR if connections_dir is None else connections_dir
    removed = False
    for candidate in find_nm_profile_files(base):
        try:
            if candidate.stat().st_size == 0:
                candidate.unlink()
                removed = True
        except OSError:
            continue
    if removed:
        _fsync_path(base)
        run(["nmcli", "connection", "reload"], check=False)
    return removed


def sync_and_verify_nm_profile(connections_dir=None):
    """Flush NetworkManager profile files to disk and verify autoconnect.

    Args:
        connections_dir: Optional override for NetworkManager system-connections dir.

    Raises:
        RuntimeError: Profile file is missing/empty or NetworkManager does not report autoconnect=yes.
    """
    base = NM_CONNECTIONS_DIR if connections_dir is None else connections_dir
    if base.is_dir():
        profiles = find_nm_profile_files(base)
        if not profiles:
            raise RuntimeError("NetworkManager profile file for {0} was not written to disk".format(NM_CONNECTION))
        for profile in profiles:
            if profile.stat().st_size <= 0:
                raise RuntimeError("NetworkManager profile file {0} is 0 bytes".format(profile))
            _fsync_path(profile)
        _fsync_path(base)
    os.sync()
    check = run(["nmcli", "-g", "connection.autoconnect", "connection", "show", NM_CONNECTION], check=False)
    if check.returncode != 0 or check.stdout.strip().lower() != "yes":
        raise RuntimeError("NetworkManager did not verify autoconnect=yes for {0}".format(NM_CONNECTION))


def interface_has_ipv4(interface, address):
    """Check whether a network interface currently holds an IPv4 address.

    Args:
        interface: Network interface name.
        address: IPv4 address without prefix length.

    Returns:
        bool: True when the IPv4 address is present on the interface.
    """
    result = run(["ip", "-j", "-4", "addr", "show", "dev", interface], check=False)
    if result.returncode != 0 or not result.stdout.strip():
        return False
    try:
        entries = json.loads(result.stdout)
    except ValueError:
        return False
    for entry in entries:
        for item in entry.get("addr_info", []):
            if item.get("family") == "inet" and item.get("local") == address:
                return True
    return False


def _remove_managed_dropin():
    """Remove DNSMASQ_DROPIN_FILE only when it carries DNSMASQ_DROPIN_MARKER."""
    if not DNSMASQ_DROPIN_FILE.exists() or DNSMASQ_DROPIN_FILE.is_symlink():
        return False
    try:
        content = DNSMASQ_DROPIN_FILE.read_text(encoding="utf-8", errors="ignore")
    except OSError:
        return False
    if DNSMASQ_DROPIN_MARKER not in content:
        return False
    DNSMASQ_DROPIN_FILE.unlink()
    try:
        if DNSMASQ_DROPIN_DIR.is_dir() and not any(DNSMASQ_DROPIN_DIR.iterdir()):
            DNSMASQ_DROPIN_DIR.rmdir()
    except OSError:
        pass
    run(["systemctl", "daemon-reload"], check=False)
    return True


def collect_failure_diagnostics(failed_dnsmasq=False):
    """Collect actionable diagnostic lines before rolling back a failed setup.

    Args:
        failed_dnsmasq: Whether dnsmasq validation or service startup failed.

    Returns:
        list[str]: Concise diagnostic lines.
    """
    lines = []
    if failed_dnsmasq:
        test_res = run(["dnsmasq", "--test"], check=False)
        for text in (test_res.stderr, test_res.stdout):
            if isinstance(text, str) and text.strip():
                for item in text.strip().splitlines()[-5:]:
                    lines.append("dnsmasq --test: " + item.strip())
        if find_executable("journalctl"):
            journal = run(["journalctl", "-u", "dnsmasq", "-n", "10", "--no-pager"], check=False)
            if journal.returncode == 0 and isinstance(journal.stdout, str) and journal.stdout.strip():
                for item in journal.stdout.strip().splitlines()[-5:]:
                    lines.append("journalctl(dnsmasq): " + item.strip())
    return lines


def _validate_dnsmasq_config():
    """Run dnsmasq --test and raise a descriptive RuntimeError on syntax error."""
    result = run(["dnsmasq", "--test"], check=False)
    if result.returncode != 0:
        detail = (result.stderr or result.stdout or "").strip()
        raise RuntimeError("dnsmasq configuration test failed: {0}".format(detail or "exit " + str(result.returncode)))


def check_setup_preconditions(config, state_path=STATE_FILE):
    """Reject unsafe setup conditions before writing rollback state.

    Args:
        config: Validated link settings.
        state_path: Rollback state location.

    Raises:
        RuntimeError: A dependency, interface, or managed path is unavailable.
    """
    if os.geteuid() != 0:
        raise RuntimeError("run setup through sudo")
    if state_path.is_symlink() or state_path.parent.is_symlink():
        raise RuntimeError("refusing symlinked rollback path")
    if state_path.exists():
        profile_info = _inspect_nm_profile_files()
        nm_known = find_executable("nmcli") and run(["nmcli", "-g", "NAME", "connection", "show", NM_CONNECTION], check=False).returncode == 0
        if profile_info["empty_files"] or not nm_known:
            raise RuntimeError(
                "direct Ethernet rollback state exists but the NetworkManager profile is missing or empty; "
                "open Direct Ethernet status & diagnostics to repair it, or run Undo direct Ethernet setup first"
            )
        raise RuntimeError("direct Ethernet is already managed; undo it first")
    if DNSMASQ_FILE.exists() or DNSMASQ_FILE.is_symlink():
        raise RuntimeError("ssh-tools dnsmasq configuration already exists without rollback state")
    distro = detect_distro()
    pkg = distro["pkg_manager"]
    missing = dependencies()
    if missing:
        if "dnsmasq.service" in missing and find_executable("dnsmasq"):
            raise RuntimeError("dnsmasq.service unit missing (only dnsmasq-base found); run: " + install_hint(pkg, "dnsmasq"))
        if "dnsmasq" in missing:
            raise RuntimeError("dnsmasq is not installed; run: " + install_hint(pkg, "dnsmasq"))
        if "NetworkManager.service" in missing or "nmcli" in missing:
            raise RuntimeError("NetworkManager is not installed; run: " + install_hint(pkg, "networkmanager"))
        if "ssh.service" in missing or "sshd" in missing:
            raise RuntimeError("OpenSSH server is not installed; run: " + install_hint(pkg, "openssh"))
        raise RuntimeError("install missing dependencies: " + ", ".join(missing))
    if not service_state("NetworkManager")["active"]:
        raise RuntimeError("NetworkManager.service is not active; run: sudo systemctl enable --now NetworkManager")
    if not dnsmasq_includes_conf_dir():
        raise RuntimeError("/etc/dnsmasq.conf does not load /etc/dnsmasq.d; uncomment 'conf-dir=/etc/dnsmasq.d'")
    if not service_state("dnsmasq")["active"]:
        conflict = udp67_conflict(target_interface=config["interface"])
        if conflict:
            raise RuntimeError("UDP port 67 is already in use by {0}".format(conflict))
    if config["interface"] not in eligible_interfaces():
        raise RuntimeError("select an existing hardware Ethernet interface")
    iface_meta = next((item for item in inspect_interfaces() if item["name"] == config["interface"]), None)
    if iface_meta and iface_meta["nm_state"] == "unmanaged":
        raise RuntimeError("interface {0} is unmanaged by NetworkManager".format(config["interface"]))
    check_network_overlap(config)
    gateway = run(["nmcli", "-g", "IP4.GATEWAY", "device", "show", config["interface"]], check=False)
    if (gateway.returncode == 0 and gateway.stdout.strip() and gateway.stdout.strip() != "--") or (iface_meta and iface_meta["has_gateway"]):
        raise RuntimeError("selected interface has a gateway; choose a spare Ethernet interface")
    if run(["nmcli", "-g", "NAME", "connection", "show", NM_CONNECTION], check=False).returncode == 0:
        raise RuntimeError("NetworkManager connection already exists without rollback state")
    cleanup_empty_nm_profiles()
    if find_executable("ufw"):
        rules = run(["ufw", "status", "numbered"], check=False)
        if rules.returncode != 0:
            raise RuntimeError("cannot inspect UFW status before direct-link setup")
        if "ssh-tools-direct-link" in rules.stdout:
            raise RuntimeError("ssh-tools firewall rule already exists without rollback state")


def remove_managed_firewall_rule(interface):
    """Remove only the numbered UFW rule carrying the ssh-tools identifier.

    Args:
        interface: Managed direct-link interface.

    Returns:
        bool: Whether a managed rule was removed.

    Raises:
        RuntimeError: Duplicate matching rules require manual inspection.
    """
    listing = run(["ufw", "status", "numbered"], check=False)
    if listing.returncode != 0:
        raise RuntimeError("could not inspect UFW rules; rollback state retained")
    matches = []
    for line in listing.stdout.splitlines():
        if "ssh-tools-direct-link" not in line or "on " + interface + " " not in line:
            continue
        match = re.match(r"^\[\s*(\d+)\]", line.strip())
        if match:
            matches.append(match.group(1))
    if len(matches) > 1:
        raise RuntimeError("multiple ssh-tools firewall rules found; inspect UFW before undo")
    if not matches:
        return False
    run(["ufw", "--force", "delete", matches[0]])
    return True


def _activate_nm_connection(interface, output=None):
    """Bring up NM_CONNECTION, warning instead of failing when cable is unplugged."""
    carrier = interface_carrier(interface)
    try:
        run(["nmcli", "connection", "up", NM_CONNECTION])
        return True
    except subprocess.CalledProcessError:
        if carrier == "down" or interface_carrier(interface) == "down":
            if output is not None:
                output.warn(
                    "No Ethernet cable detected on {0}; profile saved and will activate automatically when connected.".format(
                        interface
                    )
                )
            return False
        raise


def setup(config, state_path=STATE_FILE, output=None):
    """Save rollback state, then configure NetworkManager, DHCP, SSH, and firewall.

    Args:
        config: Validated setup configuration.
        state_path: Rollback state location.
        output: Optional TerminalOutput instance for warnings and diagnostics.
    """
    config = validate_config(config)
    check_setup_preconditions(config, state_path)
    server = detect_ssh_service() or "sshd"
    ufw_active = find_executable("ufw") is not None and "Status: active" in run(["ufw", "status"], check=False).stdout
    previous_connection = run(["nmcli", "-g", "GENERAL.CONNECTION", "device", "show",
                               config["interface"]], check=False).stdout.strip()
    prior = {
        "config": config,
        "dnsmasq": service_state("dnsmasq"),
        "ssh": service_state(server),
        "ssh_service": server,
        "previous_connection": previous_connection,
        "ufw_rule": ufw_active,
        "dnsmasq_dropin": True,
        "protocol_version": PROTOCOL_VERSION,
    }
    atomic_write(state_path, json.dumps(prior, indent=2) + "\n", 0o644)
    in_dnsmasq_step = False
    try:
        atomic_write(DNSMASQ_FILE, render_dnsmasq_config(config), 0o644)
        in_dnsmasq_step = True
        _validate_dnsmasq_config()
        atomic_write(DNSMASQ_DROPIN_FILE, render_dnsmasq_dropin(), 0o644)
        run(["systemctl", "daemon-reload"])
        in_dnsmasq_step = False
        run(["nmcli", "connection", "add", "type", "ethernet", "ifname", config["interface"],
             "con-name", NM_CONNECTION, "ipv4.method", "manual", "ipv4.addresses",
             config["address"] + "/" + config["subnet"].split("/")[1],
             "ipv6.method", "disabled", "connection.autoconnect", "yes"])
        activated = _activate_nm_connection(config["interface"], output=output)
        in_dnsmasq_step = True
        run(["systemctl", "enable", "--now", "dnsmasq"])
        run(["systemctl", "restart", "dnsmasq"])
        in_dnsmasq_step = False
        run(["systemctl", "enable", "--now", server])
        if ufw_active:
            run(["ufw", "allow", "in", "on", config["interface"], "to", "any", "port", "22",
                 "proto", "tcp", "comment", "ssh-tools-direct-link"])
        sync_and_verify_nm_profile()
        if not service_state("dnsmasq")["active"]:
            in_dnsmasq_step = True
            raise RuntimeError("dnsmasq.service is not active after setup")
        if not service_state(server)["active"]:
            raise RuntimeError("{0}.service is not active after setup".format(server))
        if activated and interface_carrier(config["interface"]) == "up":
            if not interface_has_ipv4(config["interface"], config["address"]):
                raise RuntimeError("interface {0} did not hold {1} after activation".format(
                    config["interface"], config["address"]))
        os.sync()
        if output is not None:
            output.info("Configuration synced to disk. Safe to reboot.")
    except Exception:
        if output is not None:
            for line in collect_failure_diagnostics(failed_dnsmasq=in_dnsmasq_step):
                output.error(line)
        undo(state_path)
        raise


def restore_service(name, previous):
    """Restore service activity and enablement recorded before setup.

    Args:
        name: Systemd service.
        previous: Saved enabled and active flags.
    """
    if not previous["active"]:
        run(["systemctl", "stop", name], check=False)
    if not previous["enabled"]:
        run(["systemctl", "disable", name], check=False)


def undo(state_path=STATE_FILE):
    """Remove only ssh-tools changes and restore prior service states.

    Args:
        state_path: Saved rollback state.

    Raises:
        RuntimeError: No rollback state exists.
    """
    if os.geteuid() != 0:
        raise RuntimeError("run undo through sudo")
    if state_path.is_symlink():
        raise RuntimeError("refusing symlinked rollback state")
    if not state_path.exists():
        raise RuntimeError("no ssh-tools rollback state exists")
    state = json.loads(state_path.read_text(encoding="utf-8"))
    if state.get("protocol_version") != PROTOCOL_VERSION:
        raise RuntimeError("unsupported rollback protocol version")
    if find_executable("ufw"):
        remove_managed_firewall_rule(state["config"]["interface"])
    connection = run(["nmcli", "connection", "show", NM_CONNECTION], check=False)
    if connection.returncode == 0:
        run(["nmcli", "connection", "down", NM_CONNECTION], check=False)
        deleted = run(["nmcli", "connection", "delete", NM_CONNECTION], check=False)
        if deleted.returncode != 0:
            raise RuntimeError("NetworkManager did not delete the ssh-tools connection; rollback state retained")
    cleanup_empty_nm_profiles()
    previous = state.get("previous_connection")
    if previous and previous != "--":
        run(["nmcli", "connection", "up", previous], check=False)
    DNSMASQ_FILE.unlink(missing_ok=True)
    _remove_managed_dropin()
    if state["dnsmasq"]["active"]:
        run(["systemctl", "restart", "dnsmasq"], check=False)
    restore_service("dnsmasq", state["dnsmasq"])
    restore_service(state["ssh_service"], state["ssh"])
    state_path.unlink()
    os.sync()


def repair(state_path=STATE_FILE, output=None):
    """Repair only ssh-tools-owned configuration and services safely.

    Args:
        state_path: Saved rollback state location.
        output: Optional TerminalOutput instance for warnings and diagnostics.

    Raises:
        RuntimeError: Privileges or required OS services are missing, or nothing is repairable.
    """
    if os.geteuid() != 0:
        raise RuntimeError("run repair through sudo")
    if state_path.is_symlink():
        raise RuntimeError("refusing symlinked rollback state")
    if not state_path.exists():
        removed_empty = cleanup_empty_nm_profiles()
        removed_dropin = _remove_managed_dropin()
        if not removed_empty and not removed_dropin:
            raise RuntimeError("no repairable ssh-tools state or stale files found")
        os.sync()
        if output is not None:
            output.info("Stale ssh-tools files cleaned and synced to disk.")
        return

    state = json.loads(state_path.read_text(encoding="utf-8"))
    if state.get("protocol_version") != PROTOCOL_VERSION:
        raise RuntimeError("unsupported rollback protocol version")
    config = validate_config(state["config"])
    distro = detect_distro()
    pkg = distro["pkg_manager"]
    if unit_load_state("NetworkManager.service") != "loaded":
        raise RuntimeError("NetworkManager.service is missing; run: " + install_hint(pkg, "networkmanager"))
    if unit_load_state("dnsmasq.service") != "loaded":
        raise RuntimeError("dnsmasq.service unit is missing; run: " + install_hint(pkg, "dnsmasq"))
    ssh_service = state.get("ssh_service") or detect_ssh_service()
    if not ssh_service or unit_load_state(ssh_service + ".service") != "loaded":
        raise RuntimeError("OpenSSH server unit is missing; run: " + install_hint(pkg, "openssh"))

    cleanup_empty_nm_profiles()
    if run(["nmcli", "connection", "show", NM_CONNECTION], check=False).returncode != 0:
        run(["nmcli", "connection", "add", "type", "ethernet", "ifname", config["interface"],
             "con-name", NM_CONNECTION, "ipv4.method", "manual", "ipv4.addresses",
             config["address"] + "/" + config["subnet"].split("/")[1],
             "ipv6.method", "disabled", "connection.autoconnect", "yes"])
    else:
        run(["nmcli", "connection", "modify", NM_CONNECTION, "connection.autoconnect", "yes"], check=False)
    activated = _activate_nm_connection(config["interface"], output=output)

    atomic_write(DNSMASQ_FILE, render_dnsmasq_config(config), 0o644)
    _validate_dnsmasq_config()
    atomic_write(DNSMASQ_DROPIN_FILE, render_dnsmasq_dropin(), 0o644)
    run(["systemctl", "daemon-reload"])
    run(["systemctl", "enable", "--now", "dnsmasq"])
    run(["systemctl", "restart", "dnsmasq"])
    run(["systemctl", "enable", "--now", ssh_service])
    if state.get("ufw_rule") and find_executable("ufw"):
        status_res = run(["ufw", "status", "numbered"], check=False)
        if status_res.returncode == 0 and "Status: active" in status_res.stdout and "ssh-tools-direct-link" not in status_res.stdout:
            run(["ufw", "allow", "in", "on", config["interface"], "to", "any", "port", "22",
                 "proto", "tcp", "comment", "ssh-tools-direct-link"])
    sync_and_verify_nm_profile()
    if not service_state("dnsmasq")["active"]:
        raise RuntimeError("dnsmasq.service is still stopped after repair")
    if not service_state(ssh_service)["active"]:
        raise RuntimeError("{0}.service is still stopped after repair".format(ssh_service))
    if activated and interface_carrier(config["interface"]) == "up":
        if not interface_has_ipv4(config["interface"], config["address"]):
            raise RuntimeError("interface {0} still does not hold {1}".format(
                config["interface"], config["address"]))
    os.sync()
    if output is not None:
        output.info("Configuration repaired and synced to disk. Safe to reboot.")


def monitor_path():
    """Resolve the invoking desktop user's autostart file.

    Returns:
        tuple[pathlib.Path, int, int]: Path and ownership IDs.
    """
    import pwd
    user = os.environ.get("SUDO_USER")
    if not user:
        raise RuntimeError("run monitor installation through sudo from a desktop user")
    record = pwd.getpwnam(user)
    return pathlib.Path(record.pw_dir) / ".config" / "autostart" / AUTOSTART_NAME, record.pw_uid, record.pw_gid


def install_status():
    """Install a desktop-login notification owned by the invoking user."""
    if os.geteuid() != 0:
        raise RuntimeError("run install-status through sudo")
    path, uid, gid = monitor_path()
    if path.exists() or path.is_symlink():
        raise RuntimeError("status monitor file already exists; refusing overwrite")
    for directory in (path.parent.parent, path.parent):
        if directory.is_symlink():
            raise RuntimeError("refusing symlinked desktop configuration directory")
        if not directory.exists():
            directory.mkdir(mode=0o700)
            os.chown(directory, uid, gid)
    if shutil.which("notify-send") is None:
        raise RuntimeError("install notify-send to use the desktop status monitor")
    wrapper = path.parent.parent.parent / ".local" / "bin" / "tb"
    if not wrapper.is_file() or not os.access(wrapper, os.X_OK):
        raise RuntimeError("install the stable tb launcher before enabling the status monitor")
    escaped = str(wrapper).replace('"', '\\"')
    content = "[Desktop Entry]\nType=Application\nName=ssh-tools direct-link status\nExec=\"{0}\" __ssh-tools-status\nX-GNOME-Autostart-enabled=true\n".format(escaped)
    atomic_write(path, content, 0o644)
    os.chown(path, uid, gid)


def uninstall_status():
    """Remove only the exact ssh-tools desktop-login monitor."""
    if os.geteuid() != 0:
        raise RuntimeError("run uninstall-status through sudo")
    path, _, _ = monitor_path()
    if path.parent.is_symlink() or path.parent.parent.is_symlink():
        raise RuntimeError("refusing symlinked desktop configuration directory")
    if not path.exists():
        return
    if path.is_symlink() or "Name=ssh-tools direct-link status" not in path.read_text(encoding="utf-8"):
        raise RuntimeError("status monitor file is not managed by ssh-tools")
    path.unlink()


def render_status_notification(state):
    """Render the desktop-login status message from a snapshot.

    Args:
        state: Protocol-versioned snapshot data.

    Returns:
        str: Concise link, service, and firewall status.
    """
    config = state.get("config")
    if not config:
        return "No direct Ethernet link configured."
    runtime = state["runtime"]
    summary = "{0}: {1}; dnsmasq {2}; SSH server {3}; firewall {4}".format(
        config["interface"], "active" if runtime["active"] else "inactive",
        "running" if runtime["dnsmasq"] else "stopped",
        "running" if runtime["ssh_server"] else "stopped", runtime["firewall"])
    issues = state.get("issues") or []
    if issues:
        summary += " ({0} issue(s) - run tb ssh-tools)".format(len(issues))
    return summary


def main(arguments=None):
    """Execute one internal helper action.

    Args:
        arguments: Optional action argument array.

    Returns:
        int: Zero on success, one on failure.
    """
    args = sys.argv[1:] if arguments is None else arguments
    if len(args) != 1 or args[0] not in ("snapshot", "setup", "undo", "repair", "install-status",
                                          "uninstall-status", "status-display"):
        terminal_output("ssh-tools", sys.stderr).error("select one internal helper action")
        return 1
    action = args[0]
    if action == "snapshot":
        json.dump(snapshot(), sys.stdout, sort_keys=True)
        sys.stdout.write("\n")
        return 0
    output = terminal_output("ssh-tools")
    try:
        if action == "status-display":
            state = snapshot()
            run(["notify-send", "ssh-tools direct Ethernet", render_status_notification(state)])
            return 0
        output.info("Applying {0}...".format(action))
        if action == "setup":
            setup(json.load(sys.stdin), output=output)
        elif action == "undo":
            undo()
        elif action == "repair":
            repair(output=output)
        elif action == "install-status":
            install_status()
        else:
            uninstall_status()
    except (ValueError, RuntimeError, OSError, subprocess.CalledProcessError, json.JSONDecodeError) as error:
        output.error("{0}. Review direct-link state before retrying.".format(error))
        return 1
    output.info("{0} completed.".format(action))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
