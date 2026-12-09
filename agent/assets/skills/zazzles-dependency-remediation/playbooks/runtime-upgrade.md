# Move to a supported runtime first

## Planning card

Applies when the digest has a `runtime-prerequisite` row: the Audit companion's `runtime` baseline has
`evaluated` different from `current` (the bound Node.js or PHP version is end-of-life, ends within a
year, or is unbound). Audit evaluated every package target on the recommended line, so a row that
needs it carries `needs:#n` and follows this phase.

- Plan one phase after `00`. Scope it by Runtime move in `guides/audit-digest-detail.md`: record what
  every file that selects the runtime says (`.nvmrc`, `.node-version`, `engines`, `volta`,
  Dockerfiles and base images, CI matrices and setup actions, `composer.json`
  `config.platform.php`, deployment settings), then change only the declarations that are wrong.
- Take its blast radius from the record's `runtime.impact` (and `runtime.impact_more`): locked packages and the project manifest whose
  declared runtime range excludes the new line. Place compatibility changes in this phase. A
  separate prerequisite may run before it on the current runtime if independently verified on
  both lines. If the companion's `runtime.impact_unavailable` is true, hold the phase until a readable lockfile or verified
  inventory supplies the missing impact. An empty available list means the assessed evidence
  contains no declared exclusions.
- Record the companion's `runtime.current_source`. Change an `ancestor-pin` or `ancestor-engines` binding at its source and
  include each project that inherits it.
- When the committer declines the move, the targets that need it do not hold: their phases are
  `blocked`, and the end-of-life status stays in the plan as an open risk.

A planning session stops reading here; the rest is for specify and implement.

## Specify and implement

- Keep work on the current runtime available through an independently supported route. Verify its
  exact candidate and applicable checks there before proceeding. Keep a target that depends on
  Audit's destination-runtime assessment behind the migration until the dependency is proved or removed.
- For example, a build plugin excludes the destination runtime. A compatible plugin release
  that passes checks on both runtimes can be a prerequisite on the current runtime. If its
  replacement needs the new runtime, verify both changes together in the migration.
- Choose the newest release of the recommended line that the impacted packages admit, and
  record it.
- Change every listed pin in one commit. Regenerate the lockfile with the new runtime active, so
  the package manager re-evaluates `engines` and platform requirements.
- Run the frozen baseline on the new runtime before work that depends on it starts. Assign
  failures caused by the runtime to this item.
- Re-audit the candidate lockfile in the same scope. Confirm the runtime baseline now reports a
  supported line with `evaluated` equal to `current`.
