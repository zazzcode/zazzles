# Audit remediation planner 14 — Fixed releases that do not fit today

**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted and built:** 2026-12-30 (model: Claude Opus 5.6) · **State:** built, reviews 1 to 7 answered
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
Which releases count is the rule for every target: a deprecated one never does for npm, pnpm and Yarn, and Packagist's abandoned flag does not matter.

When an advisory names a fix that the saved list of releases lacks, the step names that fix with `release_not_listed:<time of the list>`. Audit
does not know the age of a release that it has not seen, or whether it was ever published. The page says to run Audit again.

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
`set_search_limit`. The search does not go back to a lower release of a package that it has placed, so it misses sets, and the copy then stays open.
How many depends on how closely the packages are linked. In 12,590 made-up projects with few links it was 3. In 7,500 projects of 3 to 5 closely
linked packages, a search of all combinations found a set for 359 of 3,905 open copies (514 of 4,090 at the second review).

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

### D-9 — One state after the last move decides

A move that is added after the plan was checked can make an earlier answer false. So nothing is carried over. Audit works out the project after
every move: which packages are still there, at which version, what of their needs and conflicts does not hold, and which ones are affected.

- A set (D-4) is taken only when that state is no worse than without it. Otherwise the copy stays open with `set_ends_worse`.
- What follows (D-8), what is fixed and what stays open are read from it after the last move. While Audit looks for a follower, no planned package moves.
- A plan that the package manager can refuse stays, with [one note](#d-12--one-note-for-a-plan-that-can-be-refused). Most of these plans were there before
  this slice, and to leave a release out is a choice between two fixes.

A set can move a package further that the plan moves already. Its action then has the new release, and the state above has the last word.
Without that, 275 fixes in the 7,500 projects would be lost.

**Why:** the second review found a follower with a release that the plan makes impossible, and a package that counted as fixed and stayed. Both
came from a move after the check.

### D-10 — A new package is never a reason against a plan

Audit does not know which release of a package that is new to the project the package manager will take. There is
[one rule for it](../../../../docs/audit/reference/rules/planning.md#the-project-after-every-move): such a package rejects no set and leaves nothing open
that the plan moves to a fixed release. A note names it only where it concerns the plan.

**Why:** the third review found three different answers to the same question. They called a good plan impossible, counted a fixed package as open,
and said nothing where a package can come back.

### D-11 — Every note reaches the page

The steps of Composer and Python projects are made from the actions of the plan. They now read `plan.unconfirmed` too, and so does the plan that is put
together for a Python project from its lockfiles. A doubt about a step without a count of its own stands beside the count of the end. A step that has its own count
says it there, as before, so the pages of npm, pnpm and Yarn projects stay as the owner approved them. Tests go from the evidence to the page.

**Why:** the notes stood in `remediation.json` only, and the page said "Fixes all 2" about two releases that Composer refuses together.

### D-12 — One note for a plan that can be refused

A plan holds when there is a project in which every claim is met: the planned releases, one release for each package that no action moves, and one for each new
package that Audit read. After the last move Audit looks for such a project (`refused.go`).

- It starts with what follows as it stands. Every pair that is not met is set aside. Then Audit takes back one after the other. It tries the releases of new
  packages first, and then also those of the packages that no action moves. A pair is solved when all claims hold but those that are still set aside. The
  releases found that way follow.
- So a pair that nothing solves does not hide a release that another package needs. The order is that of the project, and a pair of two planned releases comes
  last, because mostly nothing solves it and the search for it would take the tries of the others.
- Each pair that is left is named: "`a` 1.4.0 refuses `b` 1.4.0". It is one note, `package_manager_can_refuse`, for a planned release, for a
  package that has to follow and for a new one. When a follower or a new package has no version, it says that Audit found none to go with the plan. It says so only
  when the search for that pair ran to its end and every version was read. Otherwise it says that Audit could not check every version.
- The note stands at each step that it is about, beside the count of the end, in `remediation-plan.json` and in the report. The page then says neither "Fixes all"
  nor "Nothing that Audit found".
- The search reads what the run has and asks the registry for nothing. It stops after 2,000 tries for all pairs together. Then nothing is
  looked at any more, and the pairs that are left stand.
- A uv lockfile has no ranges. The needs of a version of today come from its release there, when the plan read it.

**Why:** the fourth review found the page saying "Fixes all" for a follower without a release that fits, a false reason for a new package, and "3 planned versions
refuse one another" where two of the three go together. The three were separate notes. Whether the plan holds is one question. The fifth review found that the search
went on after its limit, and that one pair threw away what was found for the others.

## Language-specific conditions

| Site | Difference | Why a shared fact is not enough |
|---|---|---|
| `VersionPolicy.NPM` in `together` | npm, pnpm and Yarn install several versions of one package | The rules of D-4, D-8 and D-9 judge one version of each package. With several, a version of one copy refuses nothing elsewhere, so there is no such state. The question that is left, whether an affected version comes back, needs the place of each copy, which `selectedAgain` follows. The existing flag of the policy says which kind it is |
| `VersionPolicy.NPM` in `neverTarget` | Packagist's flag covers every release of a package, npm's one release | The condition existed. It now has one place, for D-1 too |
| `VersionPolicy.NPM` in `newNeeds` | These managers can install a release whose `engines` are not met | So the lockfile does not show that the requirement is met |
| `Following` in the table of ecosystems | Only Composer has a text | The text is data. npm, pnpm and Yarn install another version beside, and pip names every pin |
| `RuntimeOfEcosystem` in `newNeeds` | The name of the runtime | Read from the existing table. The rule is the same for each |

With the same facts, Composer and Python packages get the same answer.

## The five questions

1. **Pattern.** A fix exists and does not fit the versions of today.
2. **Rule and cases.** D-1 and D-4. The cases are in `no_fix_test.go` and `together_test.go`: both ways, a third package, a lower release, and four in which the copy stays open.
   D-9 is in `end_state_test.go`, with 1,000 made-up projects whose end a count of its own checks.
3. **Every language.** `audit/internal/facts` owns the rules. Nothing new is read from a file.
4. **Simplest version.** D-1 to D-3 alone. The page is then true, and 5 of the 9 packages stay open or need work by hand.
5. **How it fails.** The copy stays open, with the package that is in the way. At 2,000 tried releases for a set the reason says that the search stopped.
   A plan that the package manager can refuse names the packages in pairs.
   `plan_doubt_test.go` follows these notes from the evidence to the page, for Composer and Python.

## Proof

Live runs with the final build, 2026-12-30:

| Sample | Fixed | What the page adds |
|---|---|---|
| vuln-symfony | 30 of 30, before the slice 21 | `masterminds/html5` 2.13.1 not decided. Six packages follow, among them `symfony/security-http` |
| vulnapp-python, `portal` | 5 of 5, before 4 | `pydantic` 2.14.2 not decided |
| capital, `frontend` | 97 of 103, as before | `axios` 1.23.0 removes all 31 advisories of today's version and has one of its own. `elliptic` 6.6.1 removes 6 of 7 |

`composer update -W --minimal-changes --dry-run`, with each package of the pull request and its version as the page tells it, is accepted on PHP 8.1.30
and 8.3.20. It moves the 31 planned packages and the 6 that follow, each to the release on the page, and no other version. Without `-W` Composer refuses.

The 7,500 projects of the second review, with its own checker, before and after D-9:

| | Before | After |
|---|---|---|
| Counted as fixed, and still there | 41 | 0 |
| A follower with a release that does not fit, or one that is missing and nothing says so | 102 | 0 |
| Fixed | 14,529 | 14,755 |

40,000 made-up projects of the third review, half of them Composer and half Python, all with packages that are new, before and after D-10:

| | Before | After |
|---|---|---|
| "Refuse each other", and it is false | 290 plans | 0 |
| Counted as fixed, still there, and no note | 3 | 0 |
| Fixed | 85,349 | 85,631 |

26 fixes are no longer in a plan. They rested on the release that Audit had guessed for a new package. In the same number of projects without new packages nothing changes.
80,000 made-up projects with a generator of the fourth review, half Composer and half Python, half with new packages, before and after D-12. A check of
its own tries every version of each package that no action moves:

| | Before | After |
|---|---|---|
| No possible project from what the run read, and no such note | 19,467 plans | 0 |
| The note, and a project is possible from what the run read | 11 | 0 |
| The note, and only an affected or a private release makes the project possible | 17 | 1,414 |
| The note, and only a release that the run did not read makes it possible | 8 | 517 |
| Fixed | 197,333 | 197,642 |

The notes of the last two rows are true: Audit found no version that it can plan, or could not read them all. Eight fixes are counted no longer. Three of them are in no possible
project with the planned releases. In the fourth plan another package is fixed instead. In three, the follower now has a release, and that one needs the affected
package. In the last, the release that would fix the package needs a new package that has no version to go with the plan.

"Audit found no version of it" was false in 1,483 of these 80,000 plans until the fifth review, because one pair that nothing solves threw the whole search away.
The same check, with the other named pairs left out, now finds none. In 20,000 Python projects without ranges in the lockfile, 209 such plans were
unsaid until the needs of today came from the releases that were read. Now none is, and one note stands because the search stopped at 2,000 tries. In the
sample runs no plan and no page changes.

A Composer dry run refuses the two releases of the first case in `plan_doubt_test.go` together, and accepts each one alone. It accepts the plan that
Audit called impossible before, with the lower release of the new package.

In the 7,500 projects, nine fixes are no longer in a plan. Seven stood in plans that Composer refuses. In the other two, the fix would bring back an affected version of another package.

In capital and vuln-nextjs, `axios` and `minimatch` no longer have the advice to replace them. Nothing else changes in their plans. The plans of vuln-yarn-berry, vuln-yarn-classic,
ThreatByte and Damn-Vulnerable-GraphQL-Application are the same. A saved run whose findings change by D-2 or D-3 cannot be replayed with
this build: vuln-symfony and vulnapp-python have to be run again.

One recorded result changes, in `audit/internal/publisher/testdata/cases.txt`: `made-up-overlap-2` names 1.5.0 as the fix of 1.0.5 instead of 2.6.0, by D-3.

## Not built

- **A release with an advisory as a target.** The page gives the facts of D-7. Whether the plan may take such a trade is a decision of the owner.
- **A search of every combination** (D-4).
- **A set for a package whose next step is a major upgrade.** Audit does not look for one, also when a release within the declared range would fit
  together with others. The package stays open, with that step.
- **A new package whose releases the run did not read can refuse the plan.** Nothing says so when no affected package is gone. To know it, Audit
  would have to read those releases, which is a new request to the registry for each one. It is the largest gap that is left: 1,139 of 40,000 made-up
  plans with new packages end in this way (1,577 before D-10).
- **What a version of today needs in a uv project**, when the plan did not read its release. It can refuse what follows, and nothing says so.
- **The set of followers with the most fixes.** Audit takes the first one that holds.
- **Why a package without an advisory moves.** The step names what it needs, and not that it only makes room.
