# `remediate outcome`: explain unpaired copies

## 1. Capability

`remediate outcome` compares two Audit captures. When a package was installed several times, Audit cannot always pair the
old copies with the new ones and leaves their associations `inconclusive`. In a real run 25 of 491 associations stayed
undecided this way, and the result did not say why. `outcome` now gives the reason in words and data. The associations stay
undecided.

## 2. Decision

The first version of this change counted such an association as cleared when no copy in the changed lockfile was in the
affected range. Four review passes each found another copy that an install puts on disk and the lockfile does not show, or
shows wrongly: a folder whose package has another name, a copy bundled in another package, a copy in an archive from no
registry. Each was a false clearance. The owner dropped that approach on 2026-12-23: a lockfile alone clears no unpaired
association. A list of what is really installed is a separate change.

## 3. Rule

1. A row is explained when Audit left it inconclusive with the reason `ambiguous_lineage`, the advisory was reported before,
   copies exist on both sides, and there is more than one copy on at least one side.
2. `unpaired_copies` has one entry for each such row: row ID, project, package, advisory IDs, affected range as
   first reported, number of copies in the row before and after, versions of the package read from the changed lockfile,
   `locked_copies_affected`, and the reason as a sentence.
3. `locked_copies_affected` is `some` when the changed capture still reports the advisory for a copy of the package or a listed
   version is in the range; otherwise `unknown` when the range or a version is missing or cannot be read, a version is a
   prerelease, or Audit could not match the advisory to one advisory of the changed capture (several share its IDs, or one
   with other IDs has the same title or link); otherwise `none`. The range check is the one Audit uses for a matched copy.
4. `none` and its sentence speak of the listed versions and the listed range only. The reader leaves out some copies that a
   lockfile shows, such as an npm folder linked under another name. An advisory can have several ranges, of which Audit
   compares one, and another advisory can affect a listed version. The sentence for `some` only repeats its rule: the
   advisory may have corrected its range since the first capture, and then a listed version need not be affected.

## 4. Invariants

- `state`, `cleared`, the package rows, `comparison` and `complete` are the same as without the explanation.
- `trials`, `compare`, `verify`, `finish` and `audit compare` do not change.
- The new field is optional and absent when there is nothing to explain.

## 5. Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | Two copies before and three after, none in the range: undecided, 0 cleared, with counts, versions and the sentence | `TestOutcomeExplainsUnpairedCopies/none_in_the_range` |
| 2 | A copy in the range, reported or not: `some` | The same test, `one_still_reported` and `one_in_the_range_but_not_reported` |
| 3 | Missing or unreadable range or version, a prerelease, or an advisory without a clear match: `unknown` | The same test, `unreadable_range`, `same_title_under_another_ID` and `two_advisories_share_its_IDs`; `TestUnpairedCopies` |
| 4 | A row that is open for another reason, or with one copy on each side, is not explained this way | `TestUnpairedCopies` |
| 5 | The user guide explains the field and says that `none` is no proof | [Running a remediation](../../../docs/agent/running-a-remediation.md#report-observed-dependency-changes) |

One pull request on `stage`.

## 6. Out of scope

- The list of installed packages.
- The `remediate` skill's cards.
