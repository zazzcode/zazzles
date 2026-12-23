# Count a copy as cleared only when it does not come back

## Problem

A row's `clears` could include a copy that the plan installs again. Three small projects show it with npm, pnpm and Yarn
lockfiles:

- the target needs a new package that needs the old version of the target;
- one upgrade drops a package that holds the affected copy, and another upgrade takes that package;
- one upgrade drops the affected copy, and another upgrade needs a new package that needs it.

npm 12.2.0 and pnpm 12.23.0, run on these projects with a local registry, install the affected version in all three. In the
third, when the new package also admits a fixed version, it depends on the order of the two upgrades.

## Change

After the plan is chosen, Audit follows what each planned release installs. A copy that comes back moves from `covered` to
`remaining` with `selected_again`, even if only one order of the changes brings it back. It is in no row's `clears`, and
removing an unused dependency does not clear it while a kept upgrade selects it.

What a new package gets depends on the package manager: npm takes the nearest copy above it, pnpm any locked copy,
Yarn a locked copy only for a range the lockfile already has, npm and pnpm also install a missing peer, and a verified root override replaces the range. Audit
settles each dependency twice, against the lockfile of today and against the planned state, because either upgrade can
come first, and follows both answers. Only the copy that comes back stays open. Its entry names the version, which can be another affected version than the locked one.

In a saved capture of NodeGoat this finds a real case: the upgrade of `mocha` to 4.0.0 installs `growl` 1.10.2, which
brings `semver` 5.3.0, an affected version. The plan counted `semver` as cleared.

The check reads only metadata the run already read. Where that ends, the plan says so in `unconfirmed` and the row has the
note `clears_unconfirmed`. The chosen releases and commands do not change.

The results change, so the evaluator version goes from 13 to 14.

## Not covered

- Python and PHP hold one version of each package and are not checked.
- Copies bundled in another package's archive.
- A copy that only the removal of an unused dependency clears, and that no planned upgrade clears.

## Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | The three projects, with npm, pnpm and Yarn; the near cases without a return stay cleared | `TestPlanSelectsAffectedVersionAgain`, `TestPlanSelectsAgainByPlacement` |
| 2 | Missing metadata is named and the copy stays counted | The same test, `TestDigestClearsUnconfirmed` |
| 3 | The row's `clears` and `leaves`, also with a removed dependency | `TestDigestCopySelectedAgain` |
| 4 | The chosen releases do not change | The existing plan tests; six saved captures of three applications have the same actions before and after; `clears` differs only for the case above |
