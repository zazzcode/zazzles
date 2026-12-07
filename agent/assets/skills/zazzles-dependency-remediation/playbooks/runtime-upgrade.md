# Move to a supported runtime first

## Planning card

Applies when the Audit companion's `runtime` baseline has `evaluated` different from `current`.
That happens when the bound Node.js or PHP version is end-of-life, ends within a year, or is
unbound. Audit recommends the oldest line with at least a year of support left, written as a
line such as `24.x`, and evaluated every package recommendation on that line's newest release.
Those targets assume the move, so it comes before them.

- Plan a standalone item of kind `migration` after `W00` for each runtime binding and target.
  Use `W01` for the first move. Give each migration its own PR and sequence work that relies on
  the destination runtime after it.
- Take its blast radius from `runtime.impact`: locked packages and the project manifest whose
  declared runtime range excludes the new line. Place compatibility changes in their migration.
  A separate prerequisite may run before it on the current runtime if independently verified on
  both lines. Record it in that migration's Requires. If `impact_unavailable` is true, hold migration
  readiness until a readable lockfile or verified inventory supplies the missing impact. An empty
  available list means the assessed evidence contains no declared exclusions.
- List every place the runtime is pinned: `.nvmrc`, `.node-version`, `engines`, `volta`,
  Dockerfiles and base images, CI matrices and setup actions, `composer.json`
  `config.platform.php`, and deployment settings. The item changes all of them together.
- Record `current_source`. Change an `ancestor-pin` or `ancestor-engines` binding at its source
  and include each project that inherits it.
- When the committer declines the move, the package targets no longer hold. Mark the affected
  items `blocked`, ask whether to re-audit on the declared runtime, and keep the end-of-life
  status as an open risk in the plan.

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
