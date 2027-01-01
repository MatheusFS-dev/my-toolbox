# toggle-nopasswd-sudo

Enables or disables passwordless sudo for one Linux or WSL user.

Requires: Bash; sudo; visudo; `cat`; `chmod`; `cp`; `grep`; `id`; `install`; `mktemp`; `mv`; `rm`; `sed`.

## Behavior

- Reports the current state and offers the opposite action. Arguments: `[user]`, `-y`, `-h`.
- Validates each rule with `visudo -cf` before installing it.
- When later rules override the managed one, adds a toolbox-owned `@include` at the end of `/etc/sudoers`.

## Files it changes

`/etc/sudoers.d/zz-tb-uid-<uid>-nopasswd` and possibly `/etc/sudoers`.

## Source and tests

- Entry point: `src/tb/toggle-nopasswd-sudo/toggle_nopasswd_sudo.sh`.
- Test: `bash tests/tb/toggle-nopasswd-sudo/toggle-nopasswd-sudo_test.sh`
