# mount-drive

Labels and mounts a non-system ext4 or FAT32 filesystem interactively.

Requires: Python 3.9+; sudo.

## Behavior

Lists disks without the OS disk, validates the label (FAT32 takes ASCII letters, digits, spaces, `_`, `-`), unmounts only when needed, and can save a UUID entry in `/etc/fstab` after checking for conflicts. Changing permissions is a separate confirmation.

## Files it changes

The filesystem label, the mount point, and optionally `/etc/fstab`.

## Source and tests

- Entry point: `assets/payload/packages/scripts/utils/mount_drive.py`.
- Test: `python3 tooling/checks/mount_drive_test.py`
