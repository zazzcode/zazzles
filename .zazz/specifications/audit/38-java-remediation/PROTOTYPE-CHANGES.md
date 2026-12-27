# What the prototype of the search has, and what it has not

[Plan](README.md) · [38e](38e-maven-plan.md) · [38b](38b-maven-trials.md)

A record, for the session that moves the search and for a reviewer. The prototype is the package `mavenplan`
with its command, outside the repository. Review pass 2 asked for fifteen changes; this page says for each
whether it is built and which test shows it. It then records what review pass 3 changed, and what is open.
Where this page and a page of a slice differ on where something goes, the page of the slice is right.

The measured results are in [measured plans](README.md#measured-plans), and their records in
`<container>/_test-findings/audit-38-cases/out-two-parts/`. Test names are those of the prototype. Tests of
the resolver are in its package `maven`; all others are in `mavenplan`.

## The fifteen changes of pass 2

| # | Change | State | The test that shows it |
|---:|---|---|---|
| 1 | The resolver says what was asked: `Edge.Asked` | **Built,** on the branch of the resolver. For a relocated package it is the version that the relocation names | `TestEdgesSayWhatWasAsked`, `TestEdgeAskedForRelocatedAndOverruled`; Maven's verbose trees of two samples |
| 2 | A look records its misfits: `below` with its size, `across`, `apart`; a range, `LATEST`, `RELEASE` and a text with a property are not judged | **Built** | `TestMisfitsOfALook` |
| 3 | Fit is judged last; a candidate whose look adds a misfit is refused with `does_not_fit`; the look at the whole must have the misfits of the steps | **Built** | `TestRules`: "fit, below across the line", "across", "apart", "fit is relative", "the family of the review". `TestPlanIsResolvedAsAWhole`, `TestPlanIsConfirmed` |
| 4 | A value that cannot fit is given up after two refusals in a row for the same edges | **Built, then removed** after review pass 3: one release more or less changed the plan | `TestSearchGoesOnBelowAMisfit` shows the search that replaced it |
| 5 | Companions: a lost version, a package held below, two that are apart; three rounds, eight companions | **Built;** the bound is sixteen since review pass 3. "The one that stayed behind" is the one at the lower version. A round that reads less than the look before completes nothing. No fourth kind was needed for the three samples | `TestRules`: "a companion for a package held below", "a companion that is a pin", "a companion for an apart pair", "a companion for a lost version", "companions end", "apart". `TestPlanOnMavenCases`: "inside an import only a managed version helps", against Maven's tree |
| 6 | The forced route on a left copy, `fix_does_not_fit`; `Policy.Forced` as a second part | **Built.** A forced route is named before `no_clear_release` | `TestRules`, the column for `Policy.Forced`; `TestLeftCopies` |
| 7 | The releases of every reader of a value; the lowest clear release of an own aim before the value is given up | **Built,** with `Value.Readers` of the resolver, which is still in the prototype | `TestRules`: "every reader's releases", "a value that is own for one aim and leads to another"; `TestPropertyOfTwoPackages`; the resolver's `TestReadersOfAValue` |
| 8 | New advisories on an aim that stays open are named, on the step and on the copy | **Built** | `TestNewAdvisoriesOnAnOpenAimAreNamed` |
| 9 | The best plan: fewer open aims, then fewer new advisories, then the later one; the step in which the search stopped | **Built, then removed** with the plan in two parts: inside a part every accepted step leaves fewer open aims. The step in which the search stopped stays | `TestBudget`: "trials: the best plan is kept", "fewer new advisories are better"; `TestTrialBudget`, `TestTimeBudget` |
| 10 | The aims come from outside; `sources_disagree`; harm for every copy | **Built,** as `Policy.Aims`: a list of copies, not a scope. Nil is every copy that the facts call affected | `TestAims`: "scope", "sources_disagree", "harm is judged for every copy" |
| 11 | No search for a project that was not read whole; the bound on documents; no question about a module of the project | **Built.** `Plan` returns `ErrIncomplete` before anybody is asked | `TestSearchAsksOnlyAboutPublicPackages`, `TestModulesAreNotAskedAbout`; `TestBudget`: "documents" |
| 12 | The record of a change: type and classifier, `scope` and `exclusions`, the publish time of a release that is too new; `Drops` gone | **Built.** A step is a row with its companions | `TestRowAloneRebuildsTheTrial`, `TestPinKeepsScopeAndExclusions`, `TestLeftCopies` |
| 13 | Alternatives from what was tried | **Built** | `TestAlternatives`: "within the line", "full coverage" |
| 14 | One way to ask OSV: the candidate client of 38c | **Not built.** `osvfacts` is as it was, and every measured time was taken with it. It is the work of 38c | — |
| 15 | Names: a release that may not be tried is `unusable` | **Built** | — |

## What review pass 3 changed

The search was revised after the third review of the plan and measured live on seven projects.

| Finding | What is built | The test that shows it | In the pages |
|---|---|---|---|
| 1. One plan that starts with a migration | A result holds two whole plans, `inside_line` and `across_line`, each for the project as it is. The counts by part; what the second part does with each step of the first; the step of the other part that clears a left copy; both alternatives from the other part. The order rule and its list of orders are gone | `TestTwoParts`, `TestOneValueInBothParts`, `TestAlternatives`, `TestBudget` | 38e "The two parts"; D-37 |
| 2. The target of a raise ignored the pins that were set aside | A raise across the line is tried for a value that leads to an aim that the first part left, and judged by every aim that the value leads to | `TestRaiseAcrossIsJudgedByAllItsAims` | 38e "Which releases are tried" |
| 3. Two refusals for the same edges ended the search | The rule is gone. The newest and the lowest release, halving between them, or doubling steps down; six refusals. A forced route says how far the search looked | `TestSearchGoesOnBelowAMisfit` | The same section |
| 4. The lowest release that clears | The target leaves the fewest advisories, then the fewest misfits, then it is the lowest. `Policy.Target` keeps the other rule for the decision D-13 | `TestTargetRule` | The same section; D-13 |
| 5. A step that fits can still be broken | The claim, in the record and at the head of every plan; the counts by part; the values that a step writes across a major line. No kind of misfit, no family | `TestRender` of the command | 38e "Fit"; D-31 |
| 6. A good fix that `across` refuses | The forced route names its changes, what it clears, its misfits, its look and how far the search looked | `TestTwoParts`: "the one part knows the routes across the line" | 38e "Fit", the table of limits; D-15 |
| The mark of a step that crosses a line | `crosses_major_line` names each value that the step writes to another major line, a companion included | `TestTwoParts`: "a companion that crosses a line", `TestCompanionForANewPackageCrossesNothing` | 38e, 38d |
| 7. The bound of eight companions | Sixteen, counted as the step is written. Over it: `needs_many_companions` and `fix_needs_many_companions`, with every companion | `TestCompanionBound` | 38e "What a misfit does"; D-32 |
| 8. A value of several aims; a pin that a property makes true | A value is tried at every release that clears one of its own aims. Each row of an accepted step without which the project resolves to the same is dropped | `TestValueOfSeveralAims`, `TestRowThatChangesNothingIsDropped`, and the check of every test plan | 38e |
| A misfit that a step makes larger | `apart` has the size of its distance; a larger misfit is one that the step adds. `Change.Widens` is gone | `TestStepThatWidensAMisfit` | 38e "Fit"; D-38 |
| Sand | "No longer brought in"; a plan says how many answers came from a cache, and that two runs that end by time can differ | `TestRender` | 38d, 38e |

Each rule of this round was changed once to see a test fail: 36 changes, and each fails a test.

## What stays from the build before

| Addition | The test that shows it | In the pages |
|---|---|---|
| A row names the text that stands in the file when the row is made | `TestRowNamesTheTextThatAnEarlierRowWrote` | 38d `from`; 38e "The records" |
| A look holds the values that were asked in it | `TestValuesAreThoseOfTheChangedProject`, `TestReplayOfAnIncompleteRecord` | 38e "Live and saved" |
| The counts of misfits before the plan and with each part, and the copies that are no aims | `TestRules`, `TestAims`: "scope" | 38d |
| `Graph.Unversioned` and `Apply` for a declaration without a version, in the resolver | `TestLostVersions`, `TestLostVersionOfAProfileAndTwice`, with Maven's case `lost-version` | 38b |
| The check commands `-apply`, `-part` and `-mirror` | The records of the seven projects | Not moved: tools of the check |

## What is open

| Open | What to do |
|---|---|
| One way to ask OSV (change 14) | 38c |
| The time of a search on the product | verademo took 116 s live on a busy computer and 15 s with the answers saved. Measure with the lookup of 38c before the bound is fixed |
| **The designer's recommendation: the newest patch of a line** (D-13) | Of releases that leave the same, the rule takes the lowest: verademo's parent is 2.7.17 where 2.7.18 exists. Recommended: the lowest minor line that leaves the fewest, and in it the newest patch. At most one more trial for a step. Not built; the owner decides |
| **The designer's recommendation: a misfit names the value that holds the package** (D-39) | A misfit `below` of a forced route names the package and the library. Add the value of the project that sets the package's version, where there is one: the look has it as the package's own value. It changes no plan |
| **The designer's recommendation: the companion "take back"** (D-39) | On a project that has the first part, a new search finds no migration: 0 of 20 for verademo. A companion that removes a value which the project wrote over the management of the parent or import that is being raised. It needs an edit that removes a property or a managed version, with Maven's cases. Not built; the owner decides, because it removes a line that a person wrote |
| A lost version in the hint for code changes | A companion `lost_version` in a step that crosses a major line says that the raised parent no longer manages the package. 38e asks the hint to cite it. The record has the fact; the text of the prototype does not use it |
| A test of what Maven Central is asked | The prototype tests what the advisory facts are asked. 38e criterion 11 adds the same for the paths of the registry |
| A family over several groups, and an API that moved to another name | No rule without a name of a family was found, and none with a name is wanted. The plan says that it does not see them |
| `Policy.Target` | A switch for one decision. It goes with D-13 |

## What moves where

The page of each slice is right about its scope. This is the list of what there is to take.

| Step | Slice | What moves |
|---|---|---|
| 1 | 38b | `Graph.Unversioned`, the change of `Apply`, `Value.Readers`, their three tests, the saved set `lost-version` |
| 2 | 38d | Nothing of the prototype's code. The fields of a row and of a plan in two parts are written in `audit/internal/facts`, after the search's types |
| 3 | 38e | The search with its tests, the function that makes rows in files and the one that gives the packages of a part's look, and the fixture `import-property/after-add-managed-pair`. One package, `audit/internal/mavenplan` |
| 4 | 38e | The words for the reasons and the text of a plan in two parts, as the command of the prototype prints them |
| Not moved | | The cache, `-apply` and `-mirror` of the check command; `osvfacts` |
