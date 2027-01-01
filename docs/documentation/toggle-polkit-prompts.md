# toggle-polkit-prompts

Toggles a managed Polkit authorization bypass for the active local user.

Requires: Bash; sudo; cat; chmod; id; mktemp; mv; rm; sh; tee.

## Behavior

Shows the state, asks for confirmation, and refuses to touch a rule it does not recognize (exit code 3).

## Files it changes

`/etc/polkit-1/rules.d/00-current-user-no-auth.rules`

## Source and tests

- Entry point: `assets/payload/packages/scripts/utils/toggle_polkit_prompts.sh`.
- Test: `bash tooling/checks/desktop-utils_test.sh`

## Constraints

Removes authorization prompts for that user, which lowers the security of the machine while enabled.
