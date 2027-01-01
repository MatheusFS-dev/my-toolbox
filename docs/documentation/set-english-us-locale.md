# set-english-us-locale

Sets the Ubuntu system and user locale to `en_US.UTF-8`.

Requires: Bash; sudo; Ubuntu; apt-get; cp; dpkg-query; grep; locale; mkdir; sed.

## Behavior

Shows the differences and asks first. Installs the English packs, runs `update-locale`, and sets the GNOME region when GNOME is present. Conflicting user files are copied to `<file>.locale-backup`.

## Files it changes

`/etc/default/locale`, `~/.config/environment.d/90-locale.conf`, and the GNOME region setting.

## Source and tests

- Entry point: `assets/payload/packages/scripts/utils/set_english_us_locale.sh`.
- Test: `bash tooling/checks/desktop-utils_test.sh`
