# Hold a release whose new dependency is too young

## Problem

Audit waits one day before it recommends a new npm, pnpm or Yarn release. It checked the target, but not
the packages the target brings in. A target that needs a new package of which every fitting version is
younger than the limit was still recommended. With the same limit, the package manager refuses that install.

## Change

- **Too young.** Such a release is treated as if it were too young itself: `ineligible`, with the reason
  `dependency_too_new`. The search takes an older release, or the next step is `upgrade-blocked` and names
  the package, the version that is old enough first and its publish time.
- **Where.** The packages the target names, those of an intermediate or child release the plan moves, and
  in a projected tree every new package below them. An affected child that the new range excludes counts as
  new. When a projection finds one after the search chose the release, the next release of that line is
  projected and the search starts again without it, in at most 8 rounds for one controller.
- **Not held.** A locked copy that fits is kept and has no age. npm and pnpm leave out an optional
  dependency they cannot install, so an optional one holds nothing. Yarn's behaviour was not checked. A
  bundled package comes with its release. A peer is not installed by its dependent.
- **Unknown publish time.** Also when the package's releases could not be read, or its range is a tag. Not treated as too young. The plan action or refresh step names the package in
  `undated_dependencies`; the report, `digest.md` and the dependency record (`dependency_undated`) say it.
- **Projects with root overrides.** The check is off when the project sets any root override (npm or pnpm
  `overrides`, Yarn `resolutions`), or when they could not be read. Such a project gets the same
  recommendations as before this change. The report, `summary.md` and `digest.md` say in one line that new
  packages were not checked, so that the agent looks up the publish times itself, as the installed
  cooldown guide says. Two attempts to follow overrides case by case each left cases in which a correct
  recommendation was lost. The exact check is [issue 620](https://github.com/zazzcode/zazzles/issues/620).

The check can read the releases of a package the run did not read before. It takes only their age from there:
advisories found that way do not enter the search, so they change no result.

The evaluator version stays 14, the number of the change this one builds on. Both reach `stage` together
or in that order.

## Not covered

- Projects with root overrides, see above. Audit does not read pnpm's `resolutions` field; it sees such an
  override only when the lockfile records it.
- Composer and Python have no minimum release age in Audit.
- A target without a projection, such as one whose trial left no question open. Only the packages it names
  itself are checked.
- A joint set makes no lookups. A new package that the run did not read before is named there, not checked.
- An update inside the ranges shows the highest release that is not held. The package manager picks for itself,
  and can stop with an error at a held one.
- npm reuses a locked copy only from where it can reach it. Audit counts any locked copy that fits.
- A next step that edits a declaration, upgrades a parent or sets an override is held only when the search
  already found its release held. A step that refreshes the lockfile is checked itself.
- The extra reads count toward the run's 2,000 lookups. A run close to that limit can reach it earlier.

## Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | Every fitting version too young, directly, below a new package and for an affected child; an older version fits; an older target is taken, also in a long line | `TestDependencyTooNew`, `TestDependencyTooNewAffectedChild`, `TestDependencyTooNewLongLine`, `TestDependencyTooNewPrerelease` |
| 2 | An unknown publish time holds nothing and is named | `TestDependencyTooNew`, `TestDependencyAgeUnread`, `TestDependencyAgeRefreshStep`, `TestDependencyAgeRefreshResolvesTo`, `TestDependencyAgeUndatedBelow`, `TestDigestUndatedDependencies`, `TestDigestUndatedRefreshStep` |
| 3 | An optional or bundled dependency holds nothing, and hides no required one; a locked copy that fits is kept, whatever the order | `TestDependencyTooNewLockedCopy`, `TestDependencyTooNewOptional`, `TestDependencyTooNewBesideOptional`, `TestDependencyTooNewBundled` |
| 4 | The next step is blocked and names the package and time | `TestDependencyTooNewStep`, `TestDependencyTooNewRefreshStep`, `TestStepTextDependencyTooNew` |
| 5 | An update inside the ranges, also the release it resolves to, and a joint set follow the same rule, also in the combined plan | `TestDependencyTooNewRetarget`, `TestDependencyTooNewChild`, `TestDependencyTooNewResolvesTo`, `TestDependencyTooNewJoint` |
| 6 | Results without a too young or undated new package do not change | `TestDependencyAgeChangesNoOtherResult`; the existing tests and goldens, unchanged |
| 7 | A project with any root override gets the recommendations it got before this change, with one line that new packages were not checked | `TestDependencyAgeOverrides`, `TestDependencyAgeOverrideForms`, `TestDependencyAgeNewUnchecked` |
