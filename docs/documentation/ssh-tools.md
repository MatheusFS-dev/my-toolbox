# ssh-tools

Opens a task menu for passwordless SSH profiles and direct Ethernet setup.

Requires: OpenSSH client; ssh-keygen; ssh-copy-id.

## Behavior

Manages SSH profiles and keys, and can set up, roll back, and monitor a direct Ethernet link (NetworkManager and dnsmasq).

## Files it changes

`~/.ssh/ssh-tools/` (`config.d/`, `keys/`), a marked `Include` block in `~/.ssh/config`, and for the direct link `/etc/dnsmasq.d/ssh-tools-direct-link.conf`, a dnsmasq systemd drop-in, and a NetworkManager profile.

## Source and tests

- `src/tb/ssh-tools/` (`RunSSHTools`) and `src/tb/ssh-tools/direct_link.py` (root operations).
- Tests: `python tests/go.py test ./src/tb/ssh-tools`, and with `PYTHONPATH=src/shared/python`, `python3 -m unittest discover -s tests/tb/ssh-tools`

## Constraints

Native Linux and WSL. The direct link needs sudo.
