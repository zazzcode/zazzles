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
  in a projected tree every new package below them. When a projection finds one after the search chose the
  release, the search starts again without it, at most 8 times for one controller.
- **Not held.** A locked copy that fits is kept and has no age. npm and pnpm leave out an optional
  dependency they cannot install, so an optional one holds nothing. Yarn's behaviour was not checked. A peer is not installed by its dependent.
- **Unknown publish time.** Not treated as too young. The plan action names the package in
  `undated_dependencies`; the report, `digest.md` and the dependency record (`dependency_undated`) say it.

The evaluator version stays 14, the number of the change this one builds on. Both reach `stage` together
or in that order.

## Not covered

- Composer and Python have no minimum release age in Audit.
- A target that is neither the newest of its line nor the minimum has no projection. For it only the
  packages it names itself are checked.
- A joint set makes no lookups. A new package that no other release made the run read is not checked there.
- A next step for a copy outside the plan is held only when the search already found its release held.

## Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | Every fitting version too young, directly and below a new package; an older version fits; an older target is taken | `TestDependencyTooNew` |
| 2 | An unknown publish time holds nothing and is named | `TestDependencyTooNew`, `TestDigestUndatedDependencies` |
| 3 | An optional dependency holds nothing | `TestDependencyTooNewOptional`, `TestDependencyTooNewChild` |
| 4 | The next step is blocked and names the package and time | `TestDependencyTooNewStep`, `TestStepTextDependencyTooNew` |
| 5 | An update inside the ranges and a joint set follow the same rule | `TestDependencyTooNewChild`, `TestDependencyTooNewJoint` |
| 6 | Results without a too young or undated new package do not change | The existing tests and goldens, unchanged |
