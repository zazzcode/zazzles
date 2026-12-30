# Audit remediation planner 14 — Fixed releases that do not fit today

**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted and built:** 2026-12-30 (model: Claude Opus 5.6) · **State:** built, review 1 answered
**Follows:** [publisher advisories](../../audit/30-publisher-advisories.md), [03d](03d-audit-data.md)

[Decisions](#decisions) · [Language-specific conditions](#language-specific-conditions) · [The five questions](#the-five-questions) ·
[Proof](#proof) · [Not built](#not-built)

## Capability

The page of the PHP sample vuln-symfony said "The package has no release with a fix. Replace symfony/http-kernel." That was false. The fix
exists, and Composer installs it when a few other packages move too. After this slice:

1. "No release with a fix" is said only when it is true. Otherwise the plan names the release and what stands in the way.
2. Packages whose fixed releases refuse each other's versions of today move together, in one step.
3. What stays in doubt, what has to follow, and what a blocked release would change stand on the page.

## Decisions

### D-1 — What counts as "no release with a fix"

`replace` with `no_clearing_release` is said only when the copy's own advisories name every newer stable release for certain. When a release fixes the copy
and another advisory names that release, the step is `upgrade-blocked` with that release and `affected_release:<advisories>`. When an
advisory only leaves the release undecided, the reason is `advisory_range_unknown:<advisories>`. The plan still never installs a release
that an advisory names. The release is the one with the fewest advisories, those that are certain before those in doubt, and then the highest.

When an advisory names a fix that the saved list of releases lacks, the step names that fix with `release_not_listed:<time of the list>`. Audit
does not know the age of a release that it has not seen, so the page does not say how old it is.

**Why:** "replace the package" is the most expensive advice there is. It was given because of a doubt, or because of another advisory.

### D-2 — A doubt that no release ends does not hold a release

A version that a publisher's advisory leaves undecided is no target, as before. The exception: every installed copy is undecided today for that
advisory, and it leaves every newer stable release undecided or names it. Then the doubt is the same before and after, and it does not hold the release. The report still lists
the advisory as undecided, and [the page says it beside the count](#d-6--the-page-says-what-is-in-doubt).

The same holds for the fix that a finding names. An advisory of 2021 with the range "all" and the fixes 1.8.2, 1.7.4 and 1.6.2 leaves
pydantic 2.10.4 and every later version undecided. It no longer takes away 2.14.2, which the advisories of 2026 name.

### D-3 — An advisory with several names and several ranges

Which range is for which name stays open. But a version past every range, and past the fix that follows each one, is not affected whichever
range is meant. It is clear.

### D-4 — Packages that refuse each other move together

[The rule](../../../../docs/audit/reference/rules/planning.md#packages-that-refuse-each-other). It runs after the joint sets of two and three, which start
from declarations that share a copy and do not read conflicts. It reads the saved releases only, so a replay gives the same plan.

The limit of 2,000 tries counts for each set, so a group that cannot be solved takes nothing from the others. A copy whose search reaches it says
`set_search_limit`. The search does not go back to a lower release of a package that it has placed. In the review that missed 3 sets in 12,590
made-up projects, and the copy then stays open.

### D-5 — What the project meets today

A release is not held for a requirement, such as a PHP extension, that the installed release has in the same words and that the project states
no version for. The package manager refuses a lockfile whose requirements are not met. The runtime itself is left out: the plan has its own answer
for a project that does not state its version.

### D-6 — The page says what is in doubt

Every planned release that an advisory leaves undecided stands beside the counts of its end, under "Still open" and under what stays open, with the
advisory. The record has it in `beside.undecided`. With one, the page never says "Nothing that Audit found".

**Why:** D-2 is right to move the package, and the count takes it for fixed. The reader has to see on what that rests.

### D-7 — What a blocked release would change

For a package that stays open, the page says how many of its advisories the best release removes, and which ones name that release. It is one rule for each
reason, with the severity and no advice. The package still counts as open. Decided by the lead on 2026-12-30.

### D-8 — Packages that have to follow

A package that no action moves, and whose version of today does not go with a planned release, is a move of the step that needs it. Its release is
the highest one that fits, by the rule of D-4. Each member of a set names all the others.

Composer refuses a change when such a package may not move. The page says in one sentence how to let it follow. `--minimal-changes` keeps every other
package where it is. It exists since Composer 2.7.0. Plain `-W` also moves other packages to a new major version.

## Language-specific conditions

| Site | Difference | Why a shared fact is not enough |
|---|---|---|
| `VersionPolicy.NPM` in `together` | npm, pnpm and Yarn install several versions of one package | The rule judges one version of each package. The existing flag of the policy says which kind it is |
| `VersionPolicy.NPM` in `newNeeds` | These managers can install a release whose `engines` are not met | So the lockfile does not show that the requirement is met |
| `Following` in the table of ecosystems | Only Composer has a text | The text is data. npm, pnpm and Yarn install another version beside, and pip names every pin |
| `RuntimeOfEcosystem` in `newNeeds` | The name of the runtime | Read from the existing table. The rule is the same for each |

With the same facts, Composer and Python packages get the same answer.

## The five questions

1. **Pattern.** A fix exists and does not fit the versions of today.
2. **Rule and cases.** D-1 and D-4. The cases are in `no_fix_test.go`, `best_release_test.go` and `together_test.go`: both ways, a third package, a lower release, and four in which the copy stays open.
3. **Every language.** `audit/internal/facts` owns the rules. Nothing new is read from a file.
4. **Simplest version.** D-1 to D-3 alone. The page is then true, and 5 of the 9 packages stay open or need work by hand.
5. **How it fails.** The copy stays open, with the package that is in the way. At 2,000 tried releases for a set the reason says that the search stopped.

## Proof

Live runs with the final build, 2026-12-30:

| Sample | Fixed | What the page adds |
|---|---|---|
| vuln-symfony | 30 of 30, before the slice 21 | `masterminds/html5` 2.13.1 not decided. Six packages follow, among them `symfony/security-http` |
| vulnapp-python, `portal` | 5 of 5, before 4 | `pydantic` 2.14.2 not decided |
| capital, `frontend` | 97 of 103, as before | `axios` 1.23.0 removes 31 of 31 advisories, and a new one names it. `elliptic` 6.6.1 removes 6 of 7 |

`composer update -W --minimal-changes --dry-run`, with each package of the pull request and its version as the page tells it, is accepted on PHP 8.1.30
and 8.3.20. It moves the 31 planned packages and the 6 that follow, each to the release on the page, and no other version. Without `-W` Composer refuses.

In capital and vuln-nextjs, `axios` and `minimatch` no longer have the advice to replace them. Nothing else changes in their plans. The plans of vuln-yarn-berry, vuln-yarn-classic,
ThreatByte and Damn-Vulnerable-GraphQL-Application are the same. A saved run whose findings change by D-2 or D-3 cannot be replayed with
this build: vuln-symfony and vulnapp-python have to be run again.

One recorded result changes, in `audit/internal/publisher/testdata/cases.txt`: `made-up-overlap-2` names 1.5.0 as the fix of 1.0.5 instead of 2.6.0, by D-3.

## Not built

- **A release with an advisory as a target.** The page gives the facts of D-7. Whether the plan may take such a trade is a decision of the owner.
- **A search of every combination** (D-4).
- **Why a package without an advisory moves.** The step names what it needs, and not that it only makes room.
