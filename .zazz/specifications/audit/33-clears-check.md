# Count a copy as cleared only when it does not come back

## Problem

A row's `clears` could include a copy that the plan installs again. Three small projects show it with npm, pnpm and Yarn
lockfiles:

- the target needs a new package that needs the old version of the target;
- one upgrade drops a package that holds the affected copy, and another upgrade takes that package;
- one upgrade drops the affected copy, and another upgrade needs a new package that needs it.

npm 12.2.0 and pnpm 12.23.0, run on these projects with a local registry, install the affected version in all three. In the
third, when the new package also admits a fixed version, it depends on the order of the two upgrades. The same holds for a
refresh that runs before the upgrade that opens its range: it does nothing, and npm and pnpm then keep the old version.

## Change

After the plan is chosen, Audit follows what each planned release installs.

- **Comes back.** When the state after every change holds an affected version, whichever release the package manager picks
  for each range, the copy moves from `covered` to `remaining` with `selected_again`. It is in no row's `clears`, and
  removing an unused dependency does not clear it while a kept upgrade selects it. Its entry names the version, which can
  be another affected version than the locked one.
- **Can stay or come back.** When today's lockfile or the order of the upgrades can keep it, or when the highest releases
  bring it back but another choice would not, the count stays. `plan.unconfirmed` names the copy with `affected_version_may_remain`.
- **Not known.** The check reads only metadata the run already read. Where that ends, the count stays and
  `plan.unconfirmed` names the release and the reason.

An unconfirmed count has a `?` in the `Clears` column of `digest.md` and `audit query`. The doubt stands on the row that
counts the copy, and that row's entry names the package and says in words
what to check. The record has `clears.unconfirmed` and the note `clears_unconfirmed`.

What a new package gets depends on the package manager: npm takes the nearest copy above it, pnpm any locked copy, Yarn a
locked copy only for a range the lockfile already has. npm and pnpm also install a missing peer, and a verified root override
replaces the range. The exact outcome of each order is not predicted: that would copy each package manager's own rules.

In a saved capture of NodeGoat this finds a real case: the upgrade of `mocha` to 4.0.0 installs `growl` 1.10.2, which
brings `semver` 5.3.0, an affected version. The plan counted `semver` as cleared.

The chosen releases and commands do not change.

The results change, so the evaluator version goes from 13 to 14.

## Not covered

- Python and PHP hold one version of each package and are not checked.
- Copies bundled in another package's archive.
- A copy that only the removal of an unused dependency clears, and that no planned upgrade clears.
- A row that is a step for a copy left open, not part of the plan.
- An in-range command, such as `npm update`, that installs a release above the planned target. This is an older difference
  between the plan and its command, and is not changed here.
- A lower release that brings the affected version while the highest that fits does not, for example when `latest` points
  to it. A doubt for each of these would mark almost every row.
- The counts in `report.html` have no mark.

## Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | The three projects, with npm, pnpm and Yarn; the near cases without a return stay cleared | `TestPlanSelectsAffectedVersionAgain`, `TestPlanSelectsAgainByPlacement` |
| 2 | A copy that can stay, and missing metadata, are named and the copy stays counted | The same tests |
| 3 | The digest marks the count and says what to check, also in a shortened entry | `TestDigestClearsUnconfirmed`, `TestDigestDoubtOnTheCountingRow`, `TestDigestShortEntryKeepsUnconfirmed` |
| 4 | The row's `clears` and `leaves`, also with a removed dependency | `TestDigestCopySelectedAgain` |
| 5 | The chosen releases do not change | The existing plan tests; six saved captures of three applications have the same actions before and after; one count differs, for the case above |
