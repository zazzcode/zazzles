# Parent-led upgrades

Use this playbook when the vulnerable package is not one the application declares, or when a
refresh inside the existing ranges cannot clear every installed copy. The work is to find the
package the application controls, prove which release of it removes the vulnerable copy, and turn
that into a versioned work item with a test at the parent's boundary.

## Entry criteria

Use for a parent group from the plan's **Parent groups** table when any of these holds:

- An exact pin or excluding range in a parent keeps the vulnerable child.
- The vulnerable copy ships inside a parent's bundle.
- A fixed copy exists at one path while a vulnerable copy of the same package remains at another.
- One change to a shared parent would clear several findings rows.
- A plain refresh was tried and kept a vulnerable version, overshot the approved target or moved
  unrelated packages.

The group needs a completed investigation report from `templates/investigation-report.md` before
its specification is written. Packages nobody has investigated stay `open` in the plan. The size
of the change to the application-controlled package decides how the group proceeds:

| Change to the controlling package | Route |
| --- | --- |
| Refresh inside its declared range, or a patch or minor with no touched breaking change | An `upgrade` item run with this playbook. It may share a Tier 1 batch only when its preview shows no lockfile change beyond its own paths. |
| Major or `0.x` minor that preserves used behavior and declared runtime, peers and services | Use `playbooks/compatible-major-upgrade.md` with this parent ledger and preview. |
| Needed runtime, service or application change | A standalone migration item with the compatibility matrix below. Name its prerequisites and obtain C3 before implementation. |
| No suitable maintained parent release clears the copy | Follow `playbooks/no-upgrade-replacement.md` for the controlling package and carry over the candidate evidence. |

## Specification

Use the `zazzles-spec-builder` skill's `templates/remediation-spec.md`. Beyond the Tier 1 content,
the specification names:

- Every installed path of each vulnerable package, with its version, scope, bundle owner and the
  state the item must leave it in. Paths the item will not clear are listed as residual with the
  group that owns them.
- The controlling package, its declaring manifest range, the installed and target versions, and
  the candidate ledger from the investigation: versions tried, versions rejected with the reason,
  and versions not examined. A label such as latest or the package manager's suggested fix is a
  lead to check. It never stands in for the ledger.
- The exact command, the lockfile changes permitted, the collateral changes the preview showed,
  the baseline lockfile SHA-256 and the rollback criteria.
- The parent-level test: an ordinary operation that reaches the parent in the running
  application or tool, with the same assertions before and after.
- For a migration item, a matrix of current, intermediate and proposed runtime, package and
  service versions. Each row names the evidence that the combination is supported and the check
  that proves it on disposable data. A direct jump that skips an unsupported combination is
  rejected. Keep vendor support status and wire compatibility as separate columns.

A parent-led item always gets a separate spec reviewer. The Lead's own checklist pass is for plain
Tier 1 batches only.

## TDD entry point

Follow `playbooks/regression-baseline.md`. On the unchanged lockfile, run the parent-level operation
and the recorded suite, and save the results with the lockfile digest. Capture both native audit
scopes and the enriched audit for the starting tree when the run has not already saved them for
this exact lockfile. Return a C4 question when the parent-level operation cannot run. A group
whose consumer cannot be exercised is not verified by a passing audit alone.

## Change

1. **Preview on a disposable copy.** Copy the current manifest and lockfile outside the audited
   target, then run the approved command there with install scripts disabled and lockfile-only
   resolution. Save the command and diff in the item run directory, with any full copy archived.
2. **Inspect the preview.** Compare every path of the targeted packages, every added, removed or
   re-versioned entry, and both lockfile representations when the format keeps two. Save the diff.
   Compare the predicted advisory change with the specification.
   Entries removed because the package manager merged duplicates are acceptable collateral only
   when a consumer check shows that every package that used a removed copy now resolves to the
   same version as before, or to one that satisfies its declared range and is not affected.
   Save that check with the preview and list the removals in the specification.
3. **Stop on a mismatch.** A vulnerable copy that stays, a version above the approved target,
   removed or moved packages the specification did not predict, or a changed integrity value on
   an untouched version returns a C4 question with the saved diff. For a metadata-only change on
   an untouched version, verify the same artifact against both digests before proposing to accept.
4. **Apply.** When the preview matches, run the same command in the target on the item branch and
   confirm the resulting lockfile equals the preview. Then install with the repository's locked
   install command and existing policies.

For a bundled copy, change the package that ships the bundle. Confirm the fixed child from the
published artifact's contents or a verifiable manifest of them. Changed dependency metadata in the
parent is not evidence that the bundle changed.

## Verification

Follow `process/06-verify.md`. In addition:

- Record a path table for every targeted package: path, version before, version after, state.
  A finding is `fixed` only when no installed path remains affected in the audited scope.
  Otherwise it is `partially fixed` and each remaining path names its controlling parent.
- Repeat the parent-level operation and the frozen suite. For a reviewed teaching retirement,
  apply the check transition in `playbooks/teaching-scenario-retirement.md`.
- Run the native audit in both scopes and the same-scope enriched audit. Compare against the
  starting tree by advisory ID and alias, per installed path.
- When the application is shipped as an image, build its normal context and compare the installed
  package inventory on that platform with the lockfile.

## Escalation

Restore the item's manifest and lockfile from the recorded baseline, keep the failed diff and
output, and record the attempt in the candidate ledger. Then try the next narrower strategy in a
fresh preview, one at a time: a package-scoped update, a different install layout, or an exact
version selected by a per-command publication cutoff. Accept such a strategy only for the reviewed
command and its reviewed diff. It is never saved as project configuration.

An override or resolution entry is a contract change. Offer it at C4 only with separate
compatibility evidence for the forced pair, an expiry condition, and proof that it reaches the
installed path. When no compatible parent release is demonstrated, return a C4 question that
proposes a bounded migration, replacement or removal item with its named next action, and list the
candidates examined apart from those still uninvestigated. Never mark such a group fixed, and
never leave it without a next action.

## PR

Follow `guides/pr-topology.md` for the base. Commit the greenlit specification, then the
dependency change, then the evidence. The body shows the path table, the fixed copy beside any
still-affected copy, the candidate ledger summary, collateral lockfile changes and the residual
paths with their owners. Follow `process/07-pull-request.md` and `process/08-review.md`.
