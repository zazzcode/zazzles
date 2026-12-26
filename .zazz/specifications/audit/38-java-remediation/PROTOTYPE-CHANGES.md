# What the prototype of the search has, and what it has not

[Plan](README.md) · [38e](38e-maven-plan.md) · [38b](38b-maven-trials.md)

A record, for the session that moves the search and for a reviewer. The prototype is the package `mavenplan`
with its command, outside the repository. Review pass 2 asked for fifteen changes; this page says for each
whether it is built and which test shows it. It then lists what the build added, and what is open.

The measured results are in [measured plans](README.md#measured-plans), and their records in
`<container>/_test-findings/audit-38-cases/out-fit-built/`. Test names are those of the prototype. Tests of
the resolver are in its package `maven`; all others are in `mavenplan`.

## The fifteen changes of pass 2

| # | Change | State | The test that shows it |
|---:|---|---|---|
| 1 | The resolver says what was asked: `Edge.Asked` | **Built,** on the branch of the resolver. For a relocated package it is the version that the relocation names | `TestEdgesSayWhatWasAsked`, `TestEdgeAskedForRelocatedAndOverruled`; Maven's verbose trees of two samples |
| 2 | A look records its misfits: `below` with its size, `across`, `apart`; a range, `LATEST`, `RELEASE` and a text with a property are not judged | **Built** | `TestMisfitsOfALook` |
| 3 | Fit is judged last; a candidate whose look adds a misfit is refused with `does_not_fit`; the look at the whole must have the misfits of the steps | **Built** | `TestRules`: "fit, below across the line", "across", "apart", "fit is relative", "the family of the review". `TestPlanIsResolvedAsAWhole`, `TestPlanIsConfirmed` |
| 4 | A value that cannot fit is given up after two refusals in a row for the same edges | **Built** | `TestRules`: "two releases in a row" |
| 5 | Companions: a lost version, a package held below, two that are apart; three rounds, eight companions | **Built.** "The one that stayed behind" is the one at the lower version. A round that reads less than the look before completes nothing. No fourth kind was needed for the three samples | `TestRules`: "a companion for a package held below", "a companion that is a pin", "a companion for an apart pair", "a companion for a lost version", "companions end", "apart". `TestPlanOnMavenCases`: "inside an import only a managed version helps", against Maven's tree |
| 6 | The forced route on a left copy, `fix_does_not_fit`; `Policy.Forced` as a second part | **Built.** A forced route is named before `no_clear_release` | `TestRules`, the column for `Policy.Forced`; `TestLeftCopies` |
| 7 | The releases of every reader of a value; the lowest clear release of an own aim before the value is given up | **Built,** with `Value.Readers` of the resolver, which is still in the prototype | `TestRules`: "every reader's releases", "a value that is own for one aim and leads to another"; `TestPropertyOfTwoPackages`; the resolver's `TestReadersOfAValue` |
| 8 | New advisories on an aim that stays open are named, on the step and on the copy | **Built** | `TestNewAdvisoriesOnAnOpenAimAreNamed` |
| 9 | The best plan: fewer open aims, then fewer new advisories, then the later one; the step in which the search stopped | **Built** | `TestBudget`: "trials: the best plan is kept", "fewer new advisories are better"; `TestTrialBudget`, `TestTimeBudget` |
| 10 | The aims come from outside; `sources_disagree`; harm for every copy | **Built,** as `Policy.Aims`: a list of copies, not a scope. Nil is every copy that the facts call affected | `TestAims`: "scope", "sources_disagree", "harm is judged for every copy" |
| 11 | No search for a project that was not read whole; the bound on documents; no question about a module of the project | **Built.** `Plan` returns `ErrIncomplete` before anybody is asked | `TestSearchAsksOnlyAboutPublicPackages`, `TestModulesAreNotAskedAbout`; `TestBudget`: "documents" |
| 12 | The record of a change: type and classifier, `scope` and `exclusions`, the publish time of a release that is too new; `Drops` gone | **Built.** A step is a row with its companions | `TestRowAloneRebuildsTheTrial`, `TestPinKeepsScopeAndExclusions`, `TestLeftCopies` |
| 13 | Alternatives from what was tried | **Built** | `TestAlternatives`: "within the line", "full coverage" |
| 14 | One way to ask OSV: the candidate client of 38c | **Not built.** `osvfacts` is as it was, and every measured time was taken with it. It is the work of 38c | — |
| 15 | Names: a release that may not be tried is `unusable` | **Built** | — |

## What the build added

| Addition | Why | The test that shows it | In the pages |
|---|---|---|---|
| **Another order** (`order.go`): for a value that the usual order leaves as a forced route, the search also makes the plan that begins with it on the project as it is, and keeps the better one. At most three values. `Result.Lines` names the orders | The first measurement: in verademo a small step set `slf4j.version` as a companion, and the raise of the parent then did not fit. 12 cleared in the usual order, 25 with the parent first | `TestOrder`, five rows | 38e "The order of the plan"; D-37 |
| **A misfit has a size, and a step may not make one larger.** `apart` has the size of its distance, as `below` has; `across` is always the largest. A misfit of any kind that a step makes larger is one that the step adds: a companion, or a refusal. A first build only named such an edge on the row (`Change.Widens`); that is gone | The designer's recommendation. `slf4j-log4j12` 1.7.7 got `slf4j-api` 1.7.30 and would get 2.0.20 after the raise of the parent. Measured: no sample clears less; verademo has five steps for the same nine changes | `TestStepThatWidensAMisfit`: refused when nothing completes it, a companion when one does, as large as before is not larger | 38e "Fit", "What a misfit does"; D-38 |
| **A row names the text that stands in the file when the row is made** | A later row can write where an earlier row wrote: `commons-io` in verademo | `TestRowNamesTheTextThatAnEarlierRowWrote` | 38d `from`; 38e "The records" |
| **A look holds the values that were asked in it** | The record is a chain; a replay finds the values where the search asked | `TestValuesAreThoseOfTheChangedProject`, `TestReplayOfAnIncompleteRecord` | 38e "Live and saved" |
| **The counts of misfits** before the plan and after it, and the copies that are no aims | A reader sees what the plan did to the fit of the project | `TestRules`, `TestAims`: "scope" | 38d, the head of a plan |
| `Graph.Unversioned` and `Apply` for a declaration without a version, in the resolver | The companion for a lost version | `TestLostVersions`, `TestLostVersionOfAProfileAndTwice`, with Maven's case `lost-version` | 38b |
| The check commands `-apply` and `-mirror` | A plan applied from its rows alone; real Maven offline on the changed project | The records of the three samples | Not moved: tools of the check |

## What is open

| Open | What to do |
|---|---|
| A companion that crosses a major line is not marked in the text of a plan | A companion `apart` can cross a major line: `slf4j-log4j12` 1.7.7 to 2.0.20 in verademo's first step. The row prints it like any companion. 38d asks for the mark (`breaking` on the entry, "Major version" in the text) |
| One way to ask OSV (change 14) | 38c |
| The time of a search on the product | verademo took 120 s of 300 s in the last run and 150 s in the one before, both under load. Measure with the lookup of 38c, on a quiet computer, before the bound is fixed |
| The plan of the small steps, in full, beside a plan that begins across a major line | Not built, and not asked for in this lane. The record holds its looks; `Result.Lines` holds its numbers. A question for the owner (D-37) |
| A plan that needs two values before the small steps | Not found by the order rule. No sample needs it. A halt condition of 38e, not a rule to add |

## What moves where

| Step | Slice | What moves |
|---|---|---|
| 1 | 38b | `Graph.Unversioned`, the change of `Apply`, `Value.Readers`, their three tests, the saved set `lost-version` |
| 2 | 38d | The row: the change with `companion`, `scope`, `exclusions`, type and classifier; the misfit; the function that applies rows |
| 3 | 38e | The search with its tests, and the fixture `import-property/after-add-managed-pair` |
| 4 | 38e | The words for the new reasons and for companions, the forced part, new advisories, the orders, as the command of the prototype prints them |
| Not moved | | The cache, `-apply` and `-mirror` of the check command; `osvfacts` |
