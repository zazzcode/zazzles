# `remediate outcome`: several copies, none affected

## 1. Capability

`remediate outcome` compares two Audit captures. When a package was installed several times, Audit cannot always pair the
old copies with the new ones and leaves their associations `inconclusive`. In a real run the last capture had no affected
copy, yet 25 of 491 associations stayed undecided. `outcome` now counts such an association as cleared when no installed
copy of the package is in the advisory's affected range any more, and gives the reason.

The owner accepted this on 2026-12-23 with two conditions: only for `remediate outcome`, and only when the changed capture
is complete and every range can be read. In every other case the association stays undecided.

## 2. Required reading

- [Audit comparison](../../../docs/audit/reference/compare.md): outcomes, reasons and how a clear is decided.
- [Running a remediation](../../../docs/agent/running-a-remediation.md#report-observed-dependency-changes): the user's view of `outcome`.
- [Testing](../../standards/testing.md) and [PR process](../../standards/pr-process.md).

## 3. Rule

An inconclusive row is settled only when all of these hold:

1. Audit left it open only because the copies could not be paired: `ambiguous_lineage`, with or without
   `ambiguous_replacement`, and more than one copy on at least one side.
2. The changed capture is complete for the project: both detector passes succeeded, the dependency graph has no gap, project
   discovery is complete, and detection is comparable between the captures. The two captures are bound to one baseline.
3. The changed capture does not report the advisory for the package, and the advisory's identity is not in doubt.
4. Every version of the package in the changed lock lies outside every range the baseline saved for the advisory, by the
   matcher Audit uses for a single matched copy. An advisory without a range leaves the row open, also when it lists fix
   versions; so do a range or version that cannot be read and a prerelease.
5. The changed lock shows the release of every copy. These leave the row open: a directory of the project whose package has
   that name, under whatever name it is linked, workspace members included; a local directory of a Yarn project whose
   manifest is not in the commit or cannot be read, because `yarn.lock` does not name its package; a copy from a Git, file or
   URL source that is no registry tarball; and a copy that pnpm says is bundled in another package.

An association is cleared when every row that names it is settled. A missing advisory alone never clears one.

## 4. Invariants

- `audit compare` output does not change.
- `comparison` inside the `outcome` result does not change: Audit's outcomes, its holds and the receipt stay as they were.
  `verify`, `finish`, `compare` and replay read only that, so no signed step becomes weaker.
- `trials` does not use the rule.
- The result gains one optional field, `several_copies_cleared`. `cleared`, the package rows and `state` include its entries.
- `complete` stays `false`: `outcome` is a description, and only the signed `finish` completes a run.

## 5. Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | Two copies before and three after, none affected: both associations cleared with the reason, state `observed_zero` | `TestOutcomeClearsSeveralCopiesWhenNoneIsAffected/none_affected` |
| 2 | One of the three is still affected, reported or not: not cleared | The same test, `one_still_reported` and `one_in_the_range_but_not_reported` |
| 3 | Unreadable or missing range, unreadable version, a prerelease, a copy without a proven release: undecided | The same test, `TestSeveralCopiesStayUndecided`, `TestLockVersionsNameUnreadEntries`, `TestLockVersionsUnnamedBundledPackages` and `TestLocalPackagesComeFromTheirManifests` |
| 4 | Incomplete capture or a missing scope: undecided, or the command refuses the capture | Both tests |
| 5 | The comparison and its receipt do not change | `TestOutcomeClearsSeveralCopiesWhenNoneIsAffected`, `TestSeveralCopiesStayOutOfTheReceipt` |
| 6 | The user guide says when the rule applies and what it leaves open | [Running a remediation](../../../docs/agent/running-a-remediation.md#report-observed-dependency-changes) |

One pull request, about 17 counted files, on `stage`.

## 6. Out of scope

- The `remediate` skill's cards.
- One removed copy and one new copy under another parent: Audit cannot tell whether the copy moved, and it is not a case of
  several copies.
- Python and PHP projects, which `outcome` does not take.
- A copy bundled inside another package that the lockfile does not mention. `yarn.lock` never does, and pnpm names only the
  packages a dependency declares as bundled. Audit does not see such a copy either, before or after.
