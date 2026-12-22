# Target directory layout and Git visibility

Exercise a real install in an empty Git repository. Verify target-owned
specifications can be reviewed and temporary work stays private. Preserve
existing target files on refresh, rollback and removal.

## Acceptance

1. Start with failing controls for absent directories and a visible scratch
   file. Exercise `.zazzles/` with `bin/`, `docs/remediation/`, `install-state/`,
   `specs/`, `runs/` and `ephemeral/`. Install prepares both private work areas.
   Dry run leaves the target unchanged. Reject file and symlink collisions.
2. Verify visibility with Git. Ignore generated binaries, private installer
   state, runs and scratch work. Leave reviewed documents and the ignore rules
   visible. Preserve unrelated target rules and refuse unsafe collisions.
   Support refresh of the exact previous ignore layout. Preserve caller data.
3. Cover repeat install, dry-run, verification, upgrade, rollback and removal
   in Go tests and an actual installation. Document which files are shareable
   and where to keep private material. Keep the feature independent of scanner
   internals. Require Agent race tests, vet, Markdown, review and readback.

## Private test environments

Reproduce the ignore-file race and interrupted publication tests under both
`umask 077` and `umask 022`. The fixtures must supply the exact intended
file mode so each test reaches the operation it claims to exercise. Keep
the restrictive mask in place. Preserve refusal of a real legacy file with
an unexpected mode. Limit this stacked correction to test setup and this
contract. Apply the same verification and review gates as above.

## Diagnose an ignore file mode conflict

Keep the refusal when the managed ignore file has an unexpected mode.
For install and rollback planning, report the observed and expected
permissions when the bytes match the current or previous rules exactly.
Mode `0664` counts as `0644`, as [modes](09-installer.md#install-from-a-clone) explains.
Keep the content conflict for changed rules. Never print the file or
change its permissions. A restrictive checkout mask can produce identical
Git content with different permissions.

In one installer layer, start with failing tests for both known layouts
at mode `0600`. Check that preview and application refuse without edits,
unknown bytes stay protected and an independent correct checkout succeeds.
Repeat under both masks, verify rollback and replay a real installation.
Run the Agent gates and independent reviews on the final revision.

## Implementation and review change log

- December 12, 2026. A private test run masked fixture permissions before
  collision and recovery checks. Make these controls independent of the
  caller's mask without changing installer behavior.
- December 12, 2026. Two private checkouts reported a content conflict
  for unchanged rules. Distinguish mode mismatches without relaxing the
  exact layout check.

## Project privacy policy

Install missing regular starter files for settings, field names, the standards
index and a logging standard. Preserve target ownership and Git visibility.
Refuse incompatible paths before writes. Preview, install, reinstall, verify,
rollback and removal must preserve customization. Reuse the specs seed logic.
Verify both copies of the skill route through the same project index.
