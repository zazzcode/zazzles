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
