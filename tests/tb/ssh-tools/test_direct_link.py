"""Direct Ethernet helper contract tests."""

import importlib.util
import pathlib
import unittest
from unittest import mock
import tempfile


REPOSITORY = pathlib.Path(__file__).resolve().parents[3]
SOURCE = REPOSITORY / "src/tb/ssh-tools/direct_link.py"


def load_helper():
    """Load the helper without executing its CLI."""
    specification = importlib.util.spec_from_file_location("ssh_tools_direct_link", SOURCE)
    module = importlib.util.module_from_spec(specification)
    specification.loader.exec_module(module)
    return module


class DirectLinkTests(unittest.TestCase):
    """Validate safe network inputs and machine-readable snapshots."""

    def test_default_dhcp_range(self):
        """Reserve the host address and serve a bounded DHCP range."""
        helper = load_helper()
        self.assertEqual(helper.dhcp_range("172.30.77.0/24", "172.30.77.1"),
                         ("172.30.77.100", "172.30.77.200"))

    def test_rejects_invalid_interface_and_network(self):
        """Reject command injection and host addresses outside the link."""
        helper = load_helper()
        for interface in ("", "eth0;touch /tmp/x", "../eth0"):
            with self.assertRaises(ValueError):
                helper.validate_config({"interface": interface,
                                        "subnet": "172.30.77.0/24",
                                        "address": "172.30.77.1"})
        with self.assertRaises(ValueError):
            helper.validate_config({"interface": "eth0", "subnet": "172.30.77.0/24",
                                    "address": "192.0.2.1"})

    def test_rejects_overlapping_local_network(self):
        """Do not put a direct link on a subnet already routed elsewhere."""
        helper = load_helper()
        addresses = [{"ifname": "wlan0", "addr_info": [
            {"family": "inet", "local": "172.30.77.9", "prefixlen": 24}]}]
        with mock.patch.object(helper, "run", return_value=mock.Mock(stdout=__import__("json").dumps(addresses))):
            with self.assertRaisesRegex(RuntimeError, "overlaps"):
                helper.check_network_overlap({"interface": "eth0", "subnet": "172.30.77.0/24"})

    def test_snapshot_has_protocol_and_dependencies(self):
        """Expose a protocol version and missing dependencies in JSON state."""
        helper = load_helper()
        snapshot = helper.snapshot(state_path=pathlib.Path("/nonexistent/ssh-tools-state.json"))
        self.assertEqual(snapshot["protocol_version"], 1)
        self.assertIn("missing_dependencies", snapshot)
        self.assertIn("interfaces", snapshot)
        self.assertIn("dnsmasq", snapshot["runtime"])
        self.assertIn("ssh_server", snapshot["runtime"])
        self.assertIn("firewall", snapshot["runtime"])

    def test_status_monitor_renders_service_state(self):
        """Desktop notification includes the link and critical services."""
        helper = load_helper()
        message = helper.render_status_notification({"config": {"interface": "eth0"},
            "runtime": {"active": True, "dnsmasq": True, "ssh_server": False, "firewall": "ufw"}})
        for expected in ("eth0", "active", "dnsmasq running", "SSH server stopped", "ufw"):
            self.assertIn(expected, message)

    def test_setup_saves_rollback_before_system_mutation(self):
        """Persist state before creating managed network files or running commands."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dnsmasq = root / "dnsmasq.conf"
            dropin_dir = root / "dnsmasq.service.d"
            dropin = dropin_dir / "ssh-tools-retry.conf"
            nm_dir = root / "system-connections"
            nm_dir.mkdir()
            events = []

            def command(arguments, check=True):
                events.append((list(arguments), state.exists()))
                if arguments[:3] == ["nmcli", "connection", "add"]:
                    (nm_dir / "ssh-tools-direct-link.nmconnection").write_text("[connection]\nid=ssh-tools-direct-link\n", encoding="utf-8")
                if arguments[:2] == ["nmcli", "-g"] and "connection.autoconnect" in arguments:
                    return mock.Mock(returncode=0, stdout="yes\n")
                return mock.Mock(returncode=0, stdout="")

            with mock.patch.object(helper, "DNSMASQ_FILE", dnsmasq), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper, "check_setup_preconditions"), \
                    mock.patch.object(helper, "detect_ssh_service", return_value="ssh"), \
                    mock.patch.object(helper, "interface_carrier", return_value="down"), \
                    mock.patch.object(helper, "service_state", return_value={"enabled": False, "active": True}), \
                    mock.patch.object(helper, "run", side_effect=command), \
                    mock.patch.object(helper, "find_executable", return_value=None), \
                    mock.patch.object(helper.os, "sync"):
                helper.setup({"interface": "eth0", "subnet": "172.30.77.0/24",
                              "address": "172.30.77.1"}, state)
            self.assertTrue(state.exists())
            mutations = [saved for arguments, saved in events
                         if (arguments[0] == "nmcli" and arguments[1] == "connection") or
                         (arguments[0] == "ufw" and arguments[1] == "allow") or
                         (arguments[0] == "systemctl" and arguments[1] == "enable")]
            self.assertTrue(mutations)
            self.assertTrue(all(mutations))
            self.assertIn("interface=eth0", dnsmasq.read_text(encoding="utf-8"))

    def test_undo_removes_only_managed_files(self):
        """Restore saved service state and retain unrelated files."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dnsmasq = root / "dnsmasq.conf"
            unrelated = root / "other.conf"
            dnsmasq.write_text("managed", encoding="utf-8")
            unrelated.write_text("keep", encoding="utf-8")
            state.write_text('{"protocol_version":1,"config":{"interface":"eth0"},'
                             '"ufw_rule":false,"dnsmasq":{"enabled":false,"active":false},'
                             '"ssh":{"enabled":true,"active":true},"ssh_service":"ssh"}', encoding="utf-8")
            with mock.patch.object(helper, "DNSMASQ_FILE", dnsmasq), \
                    mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "run", return_value=mock.Mock(returncode=0, stdout="")):
                helper.undo(state)
            self.assertFalse(state.exists())
            self.assertFalse(dnsmasq.exists())
            self.assertTrue(unrelated.exists())

    def test_failed_undo_keeps_rollback_state(self):
        """Keep recovery data when NetworkManager refuses to delete the link."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            state.write_text('{"protocol_version":1,"config":{"interface":"eth0"},'
                             '"ufw_rule":false,"dnsmasq":{"enabled":false,"active":false},'
                             '"ssh":{"enabled":true,"active":true},"ssh_service":"ssh"}', encoding="utf-8")

            def command(arguments, check=True):
                if arguments[:3] == ["nmcli", "connection", "delete"]:
                    return mock.Mock(returncode=1, stdout="")
                return mock.Mock(returncode=0, stdout="")

            with mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "run", side_effect=command), \
                    mock.patch.object(helper, "DNSMASQ_FILE", root / "dnsmasq.conf"):
                with self.assertRaises(RuntimeError):
                    helper.undo(state)
            self.assertTrue(state.exists())

    def test_firewall_rollback_targets_only_named_rule(self):
        """Delete a numbered ssh-tools UFW rule without touching other SSH rules."""
        helper = load_helper()
        calls = []

        def command(arguments, check=True):
            calls.append(list(arguments))
            return mock.Mock(returncode=0, stdout="[ 1] 22/tcp ALLOW IN Anywhere\n"
                             "[ 2] 22/tcp on eth0 ALLOW IN Anywhere # ssh-tools-direct-link\n")

        with mock.patch.object(helper, "run", side_effect=command):
            helper.remove_managed_firewall_rule("eth0")
        self.assertEqual(calls[-1], ["ufw", "--force", "delete", "2"])

    def test_find_executable_falls_back_to_sbin(self):
        """Find sbin tools even when omitted from a non-root PATH."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            sbin = pathlib.Path(directory) / "sbin"
            sbin.mkdir()
            binary = sbin / "sshd"
            binary.write_text("#!/bin/sh\n", encoding="utf-8")
            binary.chmod(0o755)
            with mock.patch.object(helper.shutil, "which", return_value=None), \
                    mock.patch.object(helper, "EXTRA_BIN_DIRS", (str(sbin),)):
                self.assertEqual(helper.find_executable("sshd"), str(binary))

    def test_detect_distro_and_install_hint(self):
        """Generate distro-specific install hints across Debian/Armbian, Fedora, Arch, and fallback."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            os_release = pathlib.Path(directory) / "os-release"
            os_release.write_text('ID=armbian\nID_LIKE="debian ubuntu"\n', encoding="utf-8")
            with mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/bin/apt-get" if name == "apt-get" else None):
                distro = helper.detect_distro(os_release_path=os_release)
            self.assertEqual(distro, {"id": "armbian", "pkg_manager": "apt"})
        self.assertEqual(helper.install_hint("apt", "dnsmasq"), "sudo apt update && sudo apt install -y dnsmasq")
        self.assertEqual(helper.install_hint("dnf", "dnsmasq"), "sudo dnf install -y dnsmasq")
        self.assertEqual(helper.install_hint("pacman", "dnsmasq"), "sudo pacman -S dnsmasq")
        self.assertEqual(helper.install_hint("apt", "openssh"), "sudo apt update && sudo apt install -y openssh-server")
        self.assertEqual(helper.install_hint("pacman", "openssh"), "sudo pacman -S openssh")
        self.assertIn("package manager", helper.install_hint("unknown", "dnsmasq"))

    def test_dependencies_detects_dnsmasq_base_without_unit(self):
        """Flag dnsmasq-base (binary without dnsmasq.service) in dependencies, checks, and setup_blockers."""
        helper = load_helper()

        def load_state(unit):
            if unit == "dnsmasq.service":
                return "not-found"
            if unit in ("NetworkManager.service", "ssh.service"):
                return "loaded"
            return "not-found"

        with mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/sbin/" + name), \
                mock.patch.object(helper, "unit_load_state", side_effect=load_state), \
                mock.patch.object(helper, "detect_distro", return_value={"id": "debian", "pkg_manager": "apt"}), \
                mock.patch.object(helper, "service_state", return_value={"enabled": True, "active": True}), \
                mock.patch.object(helper, "inspect_interfaces", return_value=[]), \
                mock.patch.object(helper, "dnsmasq_includes_conf_dir", return_value=True), \
                mock.patch.object(helper, "udp67_conflict", return_value=None), \
                mock.patch.object(helper, "run", return_value=mock.Mock(returncode=1, stdout="")):
            self.assertIn("dnsmasq.service", helper.dependencies())
            snap = helper.snapshot(state_path=pathlib.Path("/nonexistent/ssh-tools-state.json"))
        dnsmasq_checks = [item for item in snap["checks"] if item["id"] == "dnsmasq_unit"]
        self.assertEqual(len(dnsmasq_checks), 1)
        self.assertEqual(dnsmasq_checks[0]["status"], "fail")
        self.assertIn("dnsmasq-base", dnsmasq_checks[0]["label"])
        self.assertIn("sudo apt update && sudo apt install -y dnsmasq", dnsmasq_checks[0]["remediation"])
        self.assertTrue(any(blocker["id"] == "dnsmasq_unit" for blocker in snap["setup_blockers"]))

    def test_eligible_interfaces_filters_virtual_and_wireless(self):
        """Include only hardware Ethernet NICs with a sysfs device entry."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            net = pathlib.Path(directory)
            for name, arp_type, has_device, wireless in (
                ("lo", "772", False, False),
                ("eth0", "1", True, False),
                ("wlan0", "1", True, True),
                ("docker0", "1", False, False),
                ("veth123", "1", False, False),
            ):
                entry = net / name
                entry.mkdir()
                (entry / "type").write_text(arp_type + "\n", encoding="ascii")
                if has_device:
                    (entry / "device").mkdir()
                if wireless:
                    (entry / "wireless").mkdir()
            self.assertEqual(helper.eligible_interfaces(net_root=net), ["eth0"])

    def test_inspect_interfaces_parses_escaped_nmcli_and_eligibility(self):
        """Parse escaped colons in nmcli output and evaluate unplugged, gateway, and unmanaged NICs."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            net = pathlib.Path(directory)
            for name, carrier in (("eth0", "0"), ("enp5s0", "1"), ("usb0", "0")):
                entry = net / name
                entry.mkdir()
                (entry / "type").write_text("1\n", encoding="ascii")
                (entry / "device").mkdir()
                (entry / "carrier").write_text(carrier + "\n", encoding="ascii")
                (entry / "operstate").write_text("up\n" if carrier == "1" else "down\n", encoding="ascii")

            nm_out = "eth0:ethernet:disconnected:\nenp5s0:ethernet:connected:Wired\\: 1\nusb0:ethernet:unmanaged:--\n"
            addr_json = __import__("json").dumps([
                {"ifname": "enp5s0", "addr_info": [{"family": "inet", "local": "192.168.1.40", "prefixlen": 24}]}
            ])
            route_json = __import__("json").dumps([{"dst": "default", "dev": "enp5s0"}])

            def fake_run(arguments, check=True):
                if arguments[:4] == ["ip", "-j", "-4", "addr"]:
                    return mock.Mock(returncode=0, stdout=addr_json)
                if arguments[:4] == ["ip", "-j", "-4", "route"]:
                    return mock.Mock(returncode=0, stdout=route_json)
                if arguments[:4] == ["nmcli", "-t", "-f", "DEVICE,TYPE,STATE,CONNECTION"]:
                    return mock.Mock(returncode=0, stdout=nm_out)
                if arguments[:2] == ["nmcli", "-g"]:
                    return mock.Mock(returncode=0, stdout="192.168.1.1\n" if arguments[-1] == "enp5s0" else "\n")
                return mock.Mock(returncode=0, stdout="")

            with mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/bin/" + name), \
                    mock.patch.object(helper, "service_state", return_value={"enabled": True, "active": True}), \
                    mock.patch.object(helper, "run", side_effect=fake_run):
                details = {item["name"]: item for item in helper.inspect_interfaces(net_root=net)}

        self.assertEqual(details["eth0"]["carrier"], "down")
        self.assertTrue(details["eth0"]["eligible"])
        self.assertEqual(details["eth0"]["reason"], "")

        self.assertEqual(details["enp5s0"]["nm_connection"], "Wired: 1")
        self.assertEqual(details["enp5s0"]["addresses"], ["192.168.1.40/24"])
        self.assertTrue(details["enp5s0"]["has_gateway"])
        self.assertFalse(details["enp5s0"]["eligible"])
        self.assertEqual(details["enp5s0"]["reason"], "has default gateway")

        self.assertEqual(details["usb0"]["nm_state"], "unmanaged")
        self.assertFalse(details["usb0"]["eligible"])
        self.assertEqual(details["usb0"]["reason"], "unmanaged by NetworkManager")

    def test_snapshot_handles_permission_error_and_leases(self):
        """Degrade cleanly on EACCES and parse active DHCP leases inside the configured subnet."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state_file = root / "direct-link.json"
            state_file.write_text(__import__("json").dumps({
                "protocol_version": 1,
                "config": {"interface": "eth0", "subnet": "172.30.77.0/24", "address": "172.30.77.1"},
                "ssh_service": "ssh",
            }), encoding="utf-8")
            leases_file = root / "dnsmasq.leases"
            leases_file.write_text(
                "1796999999 aa:bb:cc:dd:ee:ff 172.30.77.142 orangepi *\n"
                "1796999999 11:22:33:44:55:66 192.168.1.99 other *\n",
                encoding="utf-8",
            )
            unreadable_nm = mock.MagicMock()
            unreadable_nm.is_dir.side_effect = PermissionError("denied")

            with mock.patch.object(helper, "NM_CONNECTIONS_DIR", unreadable_nm), \
                    mock.patch.object(helper, "LEASE_FILES", (leases_file,)), \
                    mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/sbin/" + name), \
                    mock.patch.object(helper, "unit_load_state", return_value="loaded"), \
                    mock.patch.object(helper, "service_state", return_value={"enabled": True, "active": True}), \
                    mock.patch.object(helper, "inspect_interfaces", return_value=[]), \
                    mock.patch.object(helper, "dnsmasq_includes_conf_dir", return_value=True), \
                    mock.patch.object(helper, "udp67_conflict", return_value=None), \
                    mock.patch.object(helper, "run", return_value=mock.Mock(returncode=0, stdout="yes\n")):
                snap = helper.snapshot(state_path=state_file)
            self.assertEqual(len(snap["leases"]), 1)
            self.assertEqual(snap["leases"][0]["ip"], "172.30.77.142")
            self.assertEqual(snap["leases"][0]["hostname"], "orangepi")
            self.assertEqual(snap["dhcp_range"], {"first": "172.30.77.100", "last": "172.30.77.200"})

            denied_lease = mock.MagicMock()
            denied_lease.exists.return_value = True
            denied_lease.read_text.side_effect = PermissionError("denied")
            with mock.patch.object(helper, "LEASE_FILES", (denied_lease,)):
                self.assertEqual(helper.read_dhcp_leases("172.30.77.0/24"), [])

    def test_snapshot_setup_blockers_include_existing_state_and_udp67_conflict(self):
        """Surface existing state, missing conf-dir include, and UDP 67 conflict in setup_blockers."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state_file = root / "direct-link.json"
            state_file.write_text(__import__("json").dumps({
                "protocol_version": 1,
                "config": {"interface": "eth0", "subnet": "172.30.77.0/24", "address": "172.30.77.1"},
                "ssh_service": "ssh",
            }), encoding="utf-8")

            def fake_run(arguments, check=True):
                if arguments[:2] == ["ss", "-H"]:
                    return mock.Mock(returncode=0, stdout='UNCONN 0 0 0.0.0.0:67 0.0.0.0:* users:(("kea-dhcp4",pid=99,fd=5))\n')
                return mock.Mock(returncode=1, stdout="")

            with mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/sbin/" + name), \
                    mock.patch.object(helper, "unit_load_state", return_value="loaded"), \
                    mock.patch.object(helper, "service_state", side_effect=lambda name: {"enabled": True, "active": name != "dnsmasq"}), \
                    mock.patch.object(helper, "inspect_interfaces", return_value=[]), \
                    mock.patch.object(helper, "dnsmasq_includes_conf_dir", return_value=False), \
                    mock.patch.object(helper, "run", side_effect=fake_run):
                snap = helper.snapshot(state_path=state_file)
            blocker_ids = {item["id"] for item in snap["setup_blockers"]}
            self.assertIn("already_configured", blocker_ids)
            self.assertIn("dnsmasq_conf_dir", blocker_ids)
            self.assertIn("dhcp_port", blocker_ids)

    def test_render_status_notification_appends_issue_summary(self):
        """Preserve concise status fields and append issue count when degraded."""
        helper = load_helper()
        message = helper.render_status_notification({
            "config": {"interface": "eth0"},
            "runtime": {"active": True, "dnsmasq": True, "ssh_server": False, "firewall": "ufw"},
            "issues": [{"severity": "error", "message": "SSH server stopped"}],
        })
        for expected in ("eth0", "active", "dnsmasq running", "SSH server stopped", "ufw", "1 issue(s)"):
            self.assertIn(expected, message)

    def test_setup_writes_bind_dynamic_dropin_and_syncs(self):
        """Write bind-dynamic, install retry drop-in, verify profile, and sync to disk."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dnsmasq = root / "dnsmasq.conf"
            dropin_dir = root / "dnsmasq.service.d"
            dropin = dropin_dir / "ssh-tools-retry.conf"
            nm_dir = root / "system-connections"
            nm_dir.mkdir()
            calls = []

            def command(arguments, check=True):
                calls.append(list(arguments))
                if arguments[:3] == ["nmcli", "connection", "add"]:
                    (nm_dir / "ssh-tools-direct-link.nmconnection").write_text("[connection]\nid=ssh-tools-direct-link\n", encoding="utf-8")
                if arguments[:2] == ["nmcli", "-g"] and "connection.autoconnect" in arguments:
                    return mock.Mock(returncode=0, stdout="yes\n")
                if arguments[:4] == ["ip", "-j", "-4", "addr"]:
                    return mock.Mock(returncode=0, stdout=__import__("json").dumps([
                        {"ifname": "eth0", "addr_info": [{"family": "inet", "local": "172.30.77.1", "prefixlen": 24}]}
                    ]))
                return mock.Mock(returncode=0, stdout="")

            with mock.patch.object(helper, "DNSMASQ_FILE", dnsmasq), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper, "check_setup_preconditions"), \
                    mock.patch.object(helper, "detect_ssh_service", return_value="ssh"), \
                    mock.patch.object(helper, "interface_carrier", return_value="up"), \
                    mock.patch.object(helper, "service_state", return_value={"enabled": True, "active": True}), \
                    mock.patch.object(helper, "find_executable", return_value=None), \
                    mock.patch.object(helper, "run", side_effect=command), \
                    mock.patch.object(helper.os, "sync") as mock_sync:
                helper.setup({"interface": "eth0", "subnet": "172.30.77.0/24",
                              "address": "172.30.77.1"}, state)

            self.assertIn("bind-dynamic", dnsmasq.read_text(encoding="utf-8"))
            self.assertIn(["dnsmasq", "--test"], calls)
            self.assertIn(["systemctl", "daemon-reload"], calls)
            dropin_text = dropin.read_text(encoding="utf-8")
            for expected in ("# Managed by ssh-tools", "After=NetworkManager-wait-online.service",
                             "Wants=NetworkManager-wait-online.service", "Restart=on-failure", "RestartSec=3"):
                self.assertIn(expected, dropin_text)
            saved = __import__("json").loads(state.read_text(encoding="utf-8"))
            self.assertTrue(saved.get("dnsmasq_dropin"))
            self.assertGreaterEqual(mock_sync.call_count, 1)

    def test_setup_handles_unplugged_carrier_with_warning(self):
        """Allow setup when Ethernet cable is unplugged and nmcli up fails due to no carrier."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dnsmasq = root / "dnsmasq.conf"
            dropin_dir = root / "dnsmasq.service.d"
            dropin = dropin_dir / "ssh-tools-retry.conf"
            nm_dir = root / "system-connections"
            nm_dir.mkdir()
            warnings = []

            def command(arguments, check=True):
                if arguments[:3] == ["nmcli", "connection", "add"]:
                    (nm_dir / "ssh-tools-direct-link.nmconnection").write_text("[connection]\nid=ssh-tools-direct-link\n", encoding="utf-8")
                if arguments[:3] == ["nmcli", "connection", "up"]:
                    raise helper.subprocess.CalledProcessError(4, arguments)
                if arguments[:2] == ["nmcli", "-g"] and "connection.autoconnect" in arguments:
                    return mock.Mock(returncode=0, stdout="yes\n")
                return mock.Mock(returncode=0, stdout="")

            fake_output = mock.Mock()
            fake_output.warn.side_effect = warnings.append

            with mock.patch.object(helper, "DNSMASQ_FILE", dnsmasq), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper, "check_setup_preconditions"), \
                    mock.patch.object(helper, "detect_ssh_service", return_value="ssh"), \
                    mock.patch.object(helper, "interface_carrier", return_value="down"), \
                    mock.patch.object(helper, "service_state", return_value={"enabled": True, "active": True}), \
                    mock.patch.object(helper, "find_executable", return_value=None), \
                    mock.patch.object(helper, "run", side_effect=command), \
                    mock.patch.object(helper.os, "sync"):
                helper.setup({"interface": "eth0", "subnet": "172.30.77.0/24",
                              "address": "172.30.77.1"}, state, output=fake_output)

            self.assertTrue(state.exists())
            self.assertTrue(any("carrier" in msg.lower() or "cable" in msg.lower() for msg in warnings))

    def test_setup_collects_diagnostics_before_rollback_on_failure(self):
        """Capture dnsmasq diagnostics before rolling back a failed setup."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dnsmasq = root / "dnsmasq.conf"
            dropin_dir = root / "dnsmasq.service.d"
            dropin = dropin_dir / "ssh-tools-retry.conf"
            nm_dir = root / "system-connections"
            nm_dir.mkdir()
            errors = []

            def command(arguments, check=True):
                if arguments[:3] == ["nmcli", "connection", "add"]:
                    (nm_dir / "ssh-tools-direct-link.nmconnection").write_text("ok", encoding="utf-8")
                if arguments == ["systemctl", "restart", "dnsmasq"]:
                    raise helper.subprocess.CalledProcessError(2, arguments)
                if arguments[:2] == ["journalctl", "-u"]:
                    return mock.Mock(returncode=0, stdout="dnsmasq: failed to bind interface eth0\n")
                return mock.Mock(returncode=0, stdout="")

            fake_output = mock.Mock()
            fake_output.error.side_effect = errors.append

            with mock.patch.object(helper, "DNSMASQ_FILE", dnsmasq), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper, "check_setup_preconditions"), \
                    mock.patch.object(helper, "detect_ssh_service", return_value="ssh"), \
                    mock.patch.object(helper, "interface_carrier", return_value="up"), \
                    mock.patch.object(helper, "service_state", return_value={"enabled": False, "active": False}), \
                    mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/bin/" + name if name == "journalctl" else None), \
                    mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "run", side_effect=command), \
                    mock.patch.object(helper.os, "sync"):
                with self.assertRaises(helper.subprocess.CalledProcessError):
                    helper.setup({"interface": "eth0", "subnet": "172.30.77.0/24",
                                  "address": "172.30.77.1"}, state, output=fake_output)

            self.assertFalse(state.exists())
            self.assertFalse(dnsmasq.exists())
            self.assertFalse(dropin.exists())
            self.assertTrue(any("failed to bind interface eth0" in msg for msg in errors))

    def test_undo_cleans_zero_byte_profile_and_legacy_state_dropin(self):
        """Remove 0-byte profile and managed drop-in even when legacy state omits dnsmasq_dropin."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dnsmasq = root / "dnsmasq.conf"
            dropin_dir = root / "dnsmasq.service.d"
            dropin_dir.mkdir()
            dropin = dropin_dir / "ssh-tools-retry.conf"
            dropin.write_text("# Managed by ssh-tools\n[Service]\nRestart=on-failure\n", encoding="utf-8")
            nm_dir = root / "system-connections"
            nm_dir.mkdir()
            empty_profile = nm_dir / "ssh-tools-direct-link.nmconnection"
            empty_profile.write_text("", encoding="utf-8")
            state.write_text('{"protocol_version":1,"config":{"interface":"eth0"},'
                             '"ufw_rule":false,"dnsmasq":{"enabled":false,"active":false},'
                             '"ssh":{"enabled":true,"active":true},"ssh_service":"ssh"}', encoding="utf-8")
            calls = []

            def command(arguments, check=True):
                calls.append(list(arguments))
                if arguments[:3] == ["nmcli", "connection", "show"]:
                    return mock.Mock(returncode=10, stdout="")
                return mock.Mock(returncode=0, stdout="")

            with mock.patch.object(helper, "DNSMASQ_FILE", dnsmasq), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "run", side_effect=command), \
                    mock.patch.object(helper.os, "sync") as mock_sync:
                helper.undo(state)

            self.assertFalse(empty_profile.exists())
            self.assertFalse(dropin.exists())
            self.assertFalse(dropin_dir.exists())
            self.assertFalse(state.exists())
            self.assertIn(["systemctl", "daemon-reload"], calls)
            self.assertGreaterEqual(mock_sync.call_count, 1)

    def test_undo_preserves_unmanaged_dropin(self):
        """Never remove a user-authored drop-in lacking the ssh-tools marker."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dropin_dir = root / "dnsmasq.service.d"
            dropin_dir.mkdir()
            dropin = dropin_dir / "ssh-tools-retry.conf"
            dropin.write_text("[Service]\nRestart=always\n", encoding="utf-8")
            state.write_text('{"protocol_version":1,"config":{"interface":"eth0"},'
                             '"ufw_rule":false,"dnsmasq":{"enabled":false,"active":false},'
                             '"ssh":{"enabled":true,"active":true},"ssh_service":"ssh"}', encoding="utf-8")
            with mock.patch.object(helper, "DNSMASQ_FILE", root / "dnsmasq.conf"), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", root / "nm"), \
                    mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "run", return_value=mock.Mock(returncode=0, stdout="")), \
                    mock.patch.object(helper.os, "sync"):
                helper.undo(state)
            self.assertTrue(dropin.exists())

    def test_repair_recreates_missing_nm_profile_and_dropin(self):
        """Repair removes 0-byte profile, recreates NM profile, installs drop-in, and syncs."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "state.json"
            dnsmasq = root / "dnsmasq.conf"
            dropin_dir = root / "dnsmasq.service.d"
            dropin = dropin_dir / "ssh-tools-retry.conf"
            nm_dir = root / "system-connections"
            nm_dir.mkdir()
            empty_profile = nm_dir / "ssh-tools-direct-link.nmconnection"
            empty_profile.write_text("", encoding="utf-8")
            state.write_text(__import__("json").dumps({
                "protocol_version": 1,
                "config": {"interface": "eth0", "subnet": "172.30.77.0/24", "address": "172.30.77.1"},
                "ufw_rule": False,
                "dnsmasq": {"enabled": False, "active": False},
                "ssh": {"enabled": True, "active": True},
                "ssh_service": "ssh",
            }), encoding="utf-8")
            calls = []
            created = {"done": False}

            def command(arguments, check=True):
                calls.append(list(arguments))
                if arguments[:3] == ["nmcli", "connection", "show"]:
                    return mock.Mock(returncode=0 if created["done"] else 10, stdout="")
                if arguments[:3] == ["nmcli", "connection", "add"]:
                    created["done"] = True
                    (nm_dir / "ssh-tools-direct-link.nmconnection").write_text("[connection]\nid=ssh-tools-direct-link\n", encoding="utf-8")
                if arguments[:2] == ["nmcli", "-g"] and "connection.autoconnect" in arguments:
                    return mock.Mock(returncode=0, stdout="yes\n")
                if arguments[:4] == ["ip", "-j", "-4", "addr"]:
                    return mock.Mock(returncode=0, stdout=__import__("json").dumps([
                        {"ifname": "eth0", "addr_info": [{"family": "inet", "local": "172.30.77.1", "prefixlen": 24}]}
                    ]))
                return mock.Mock(returncode=0, stdout="")

            with mock.patch.object(helper, "DNSMASQ_FILE", dnsmasq), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/sbin/" + name), \
                    mock.patch.object(helper, "unit_load_state", return_value="loaded"), \
                    mock.patch.object(helper, "detect_ssh_service", return_value="ssh"), \
                    mock.patch.object(helper, "interface_carrier", return_value="up"), \
                    mock.patch.object(helper, "service_state", return_value={"enabled": True, "active": True}), \
                    mock.patch.object(helper, "run", side_effect=command), \
                    mock.patch.object(helper.os, "sync") as mock_sync:
                helper.repair(state)

            self.assertTrue(any(c[:3] == ["nmcli", "connection", "add"] for c in calls))
            self.assertIn(["systemctl", "daemon-reload"], calls)
            self.assertIn("bind-dynamic", dnsmasq.read_text(encoding="utf-8"))
            self.assertIn("# Managed by ssh-tools", dropin.read_text(encoding="utf-8"))
            self.assertGreater((nm_dir / "ssh-tools-direct-link.nmconnection").stat().st_size, 0)
            self.assertGreaterEqual(mock_sync.call_count, 1)

    def test_repair_orphan_cleans_only_empty_profile_and_managed_dropin(self):
        """Clean stale 0-byte profile and managed drop-in when no state file exists."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            state = root / "missing.json"
            dropin_dir = root / "dnsmasq.service.d"
            dropin_dir.mkdir()
            dropin = dropin_dir / "ssh-tools-retry.conf"
            dropin.write_text("# Managed by ssh-tools\n[Service]\nRestart=on-failure\n", encoding="utf-8")
            nm_dir = root / "system-connections"
            nm_dir.mkdir()
            empty_profile = nm_dir / "ssh-tools-direct-link.nmconnection"
            empty_profile.write_text("", encoding="utf-8")

            with mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "run", return_value=mock.Mock(returncode=0, stdout="")), \
                    mock.patch.object(helper.os, "sync"):
                helper.repair(state)
            self.assertFalse(empty_profile.exists())
            self.assertFalse(dropin.exists())

            dropin_dir.mkdir(exist_ok=True)
            dropin.write_text("[Service]\nRestart=always\n", encoding="utf-8")
            with mock.patch.object(helper, "DNSMASQ_DROPIN_DIR", dropin_dir), \
                    mock.patch.object(helper, "DNSMASQ_DROPIN_FILE", dropin), \
                    mock.patch.object(helper, "NM_CONNECTIONS_DIR", nm_dir), \
                    mock.patch.object(helper.os, "geteuid", return_value=0), \
                    mock.patch.object(helper, "run", return_value=mock.Mock(returncode=0, stdout="")), \
                    mock.patch.object(helper.os, "sync"):
                with self.assertRaises(RuntimeError):
                    helper.repair(state)
            self.assertTrue(dropin.exists())

    def test_main_accepts_repair_action(self):
        """Dispatch the repair subcommand through main() with terminal_output."""
        helper = load_helper()
        with mock.patch.object(helper, "repair") as mock_repair:
            code = helper.main(["repair"])
        self.assertEqual(code, 0)
        mock_repair.assert_called_once()

    def test_run_resolves_sbin_executable_when_omitted_from_path(self):
        """Execute a tool located only in EXTRA_BIN_DIRS without FileNotFoundError."""
        helper = load_helper()
        with tempfile.TemporaryDirectory() as directory:
            sbin = pathlib.Path(directory) / "sbin"
            sbin.mkdir()
            tool = sbin / "fake-sbin-tool"
            tool.write_text("#!/bin/sh\necho sbin-ok\n", encoding="utf-8")
            tool.chmod(0o755)
            with mock.patch.dict(helper.os.environ, {"PATH": "/nonexistent-bin"}, clear=False), \
                    mock.patch.object(helper, "EXTRA_BIN_DIRS", (str(sbin),)):
                result = helper.run(["fake-sbin-tool", "status"], check=False)
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stdout.strip(), "sbin-ok")

    def test_udp67_conflict_ignores_unprivileged_virbr_and_does_not_block_unverified(self):
        """Do not falsely block setup on libvirt virbr0 or unprivileged ss lines lacking process info."""
        helper = load_helper()

        def fake_ss_virbr(arguments, check=True):
            if arguments[:2] == ["ss", "-H"]:
                return mock.Mock(returncode=0, stdout="UNCONN 0 0 0.0.0.0%virbr0:67 0.0.0.0:*\n")
            return mock.Mock(returncode=1, stdout="")

        with mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/sbin/" + name), \
                mock.patch.object(helper, "unit_load_state", return_value="loaded"), \
                mock.patch.object(helper, "service_state", side_effect=lambda name: {"enabled": True, "active": name != "dnsmasq"}), \
                mock.patch.object(helper, "inspect_interfaces", return_value=[]), \
                mock.patch.object(helper, "dnsmasq_includes_conf_dir", return_value=True), \
                mock.patch.object(helper, "run", side_effect=fake_ss_virbr):
            self.assertIsNone(helper.udp67_conflict())
            snap = helper.snapshot(state_path=pathlib.Path("/nonexistent/ssh-tools-state.json"))
        self.assertFalse(any(item["id"] == "dhcp_port" for item in snap["setup_blockers"]))

        def fake_ss_wildcard_unprivileged(arguments, check=True):
            if arguments[:2] == ["ss", "-H"]:
                return mock.Mock(returncode=0, stdout="UNCONN 0 0 0.0.0.0:67 0.0.0.0:*\n")
            return mock.Mock(returncode=1, stdout="")

        with mock.patch.object(helper, "find_executable", side_effect=lambda name: "/usr/sbin/" + name), \
                mock.patch.object(helper, "unit_load_state", return_value="loaded"), \
                mock.patch.object(helper, "service_state", side_effect=lambda name: {"enabled": True, "active": name != "dnsmasq"}), \
                mock.patch.object(helper, "inspect_interfaces", return_value=[]), \
                mock.patch.object(helper, "dnsmasq_includes_conf_dir", return_value=True), \
                mock.patch.object(helper, "run", side_effect=fake_ss_wildcard_unprivileged):
            self.assertIsNone(helper.udp67_conflict())
            snap = helper.snapshot(state_path=pathlib.Path("/nonexistent/ssh-tools-state.json"))
        self.assertFalse(any(item["id"] == "dhcp_port" for item in snap["setup_blockers"]))
        dhcp_checks = [item for item in snap["checks"] if item["id"] == "dhcp_port"]
        self.assertEqual(len(dhcp_checks), 1)
        self.assertEqual(dhcp_checks[0]["status"], "info")


if __name__ == "__main__":
    unittest.main()
