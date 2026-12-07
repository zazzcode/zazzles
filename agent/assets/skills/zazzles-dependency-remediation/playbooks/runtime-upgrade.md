# Move to a supported runtime first

## Planning card

Applies when the Audit companion's `runtime` baseline has `evaluated` different from `current`.
That happens when the bound Node.js or PHP version is end-of-life, ends within a year, or is
unbound. Audit recommends the oldest line with at least a year of support left, written as a
line such as `24.x`, and evaluated every package recommendation on that line's newest release.
Those targets assume the move, so it comes before them.

- Plan one standalone `runtime` item, `W01`, after `W00` and ahead of every package item. Every
  item whose recommendation was evaluated on the new line depends on it. Give it its own
  pull request.
- Take its blast radius from `runtime.impact`: locked packages and the project manifest whose
  declared runtime range excludes the new line. Each impacted package needs its own upgrade
  ahead of or inside the runtime item; record which. An empty list means no locked package
  declares an exclusion. It does not prove the application runs on the new line.
- List every place the runtime is pinned: `.nvmrc`, `.node-version`, `engines`, `volta`,
  Dockerfiles and base images, CI matrices and setup actions, `composer.json`
  `config.platform.php`, and deployment settings. The item changes all of them together.
- Record `current_source`. An `ancestor-pin` or `ancestor-engines` source means a parent
  directory supplies the binding, so the change belongs there and covers every nested project
  that inherits it.
- When the committer declines the move, the package targets no longer hold. Mark the affected
  items `blocked`, ask whether to re-audit on the declared runtime, and keep the end-of-life
  status as an open risk in the plan.

A planning session stops reading here; the rest is for specify and implement.

## Specify and implement

- Choose the newest release of the recommended line that the impacted packages admit, and
  record it.
- Change every listed pin in one commit. Regenerate the lockfile with the new runtime active, so
  the package manager re-evaluates `engines` and platform requirements.
- Run the frozen baseline on the new runtime before any package item starts. A failure that
  traces to the runtime belongs to this item, not to a later package item.
- Re-audit the candidate lockfile in the same scope. Confirm the runtime baseline now reports a
  supported line with `evaluated` equal to `current`.
