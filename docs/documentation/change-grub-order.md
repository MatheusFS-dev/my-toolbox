# change-grub-order

Chooses the default GRUB boot entry from an interactive list.

Requires: Bash; sudo; Python 3; GRUB configuration files; GRUB utilities; `awk`; `cat`; `cp`; `date`; `grep`.

## Behavior

Reads the entries from `/boot/grub/grub.cfg`, backs up `/etc/default/grub` to `grub.backup_<timestamp>`, writes `GRUB_DEFAULT`, and runs `update-grub`.

## Files it changes

`/etc/default/grub` and what `update-grub` regenerates.

## Source and tests

- Entry point: `assets/payload/packages/scripts/utils/change_grub_order.sh`.
- No dedicated test. Check with `bash -n`.
