# Audit remediation planner 03b — The page in the owner's form

**Worktree / branch:** `audit-remediation-planner` · `planner-page-form` · **Base:** `planner-03-page`
([#928](https://github.com/zazzcode/zazzles/pull/928))
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** being built
**Run log:** `.zazz/ephemeral/audit-remediation-planner-run-log.md`

## Capability

`remediation-plan.html` opens with what the owner decides: one plan in at most two phases, or two options; what each fixes and
costs; and a path with one box for each planned pull request. The owner approved the form from drafts of all samples on
2026-12-29 ("I approve the mockup", "build this form into the real Go page").

The [standard of the page](../../../standards/remediation-plan-page.md) is the binding form. This contract says how the page
follows from the record, and which parts of [contract 03](03-page-stage-1.md) end.

## Scope

| In | Not in |
|---|---|
| `internal/planpage`: the view, the template, the styles, its tests | The record, its schema and the number of its rules |
| The [user guide](../../../../docs/audit/guides/remediation-plan.md), which quotes the page, and a section in [how Audit works](../../../../docs/audit/how-it-works.md#the-dependency-remediation-plan) | Real pull requests in the boxes ([slice 09](implementation-plan.md#the-specifications)) |
| This contract, the indexes, the notes in contract 03 | A role such as "backend": the record knows only directories |
| | Which library asks for the old version: the record has no field for it. The box leaves the line out |

**Size:** about 44 counted files. No test outside `internal/planpage` changes.

## What ends of contract 03

| Part of 03 | Now |
|---|---|
| D-3, sections 1 and 2, the box "Stage 1", "Needs your word", the letters for two places to stop | The opening below |
| D-3, section 3 | A folded part, one row for each planned pull request and not one for a group of forced versions |
| D-3, sections 4, 6 and 7 | Folded, same content. Their references to sections name the new parts |
| D-3, the sentence of the Agent beside each mark | Gone. The one sentence at the top that took its place is gone too (owner, 2026-12-30): it read like hedging. The user guide says it |
| D-6, the words of the recommendation | New words. The rule in `Recommend` does not change |
| D-7, the tree and the bars by severity | The path. Severities stand in words |

All else of 03 holds: its [invariants](03-page-stage-1.md#2-invariants), [what an open value prints](03-page-stage-1.md#d-4--what-an-open-value-prints),
[references](03-page-stage-1.md#d-9--references), and that a page that cannot be drawn costs only the page.

## Decisions

### D-1 — Phases and options

- A `fork` has Option A and Option B. Every other plan is one plan.
- One plan has two phases when an ordinary step stands in `option_b` and another step, forced or not, stands in `common` or
  `option_a`. Phase 1 is `common` and `option_a`. Phase 2 is `option_b`. Else the plan has no phases.
- A planned pull request of `option_a` in Phase 1 belongs there only when the owner stops there. Its box says so.
- One function names every place, so a fold, a warning and a card cannot name one place in two ways.

### D-2 — Counts

| Count | Where it comes from | How it reads |
|---|---|---|
| The end of a plan or of an option | `ends` | "51 of 58" |
| Phase 1, when it has an end of its own | The end at `option_a` | "9 of 20 fixed" |
| Phase 1, without that end | The credits of `common`, when all credits of the plan add up to its end | "36 of the plan's 51 fixes" |
| Phase 2 | The end less Phase 1 | "15 more" |
| A step of the path, but not of a pull request that only a stop needs | The credits of its steps, under the same condition | "4 of the plan's 51 fixes" |
| A step of a fork | The same, when the credits of the common steps and of each option add up to the end of that option | "3 of Option A's 9 fixes", "5 fixes in both options" |

**No "about" and no "at least".** Audit counts a step's fixes with the whole plan in place (`judged_with_whole_plan`), so the share is
exact and no minimum: `express-jwt` in juice-shop is even marked `clears_unconfirmed`.

A count that does not come out says "not worked out". Nothing that is larger than the count of today is set against it.

### The words

Every statement that depends on the plan stands in one catalog, `internal/planpage/words.go`, by the
[rule of the standard](../../../standards/remediation-plan-page.md#the-words-of-the-page).

### D-3 — The path

- The steps are the groups of the record's units. Forced versions that stand on the same pull request are one step, right after
  it. A change of the runtime on which nothing stands is last in its phase, marked "Optional", without a number.
- A fork has a bar for each option, or none when one end is not known. Its options stand side by side below the common steps.
- The kind of a step, "major upgrade" or "update", depends only on whether its steps leave their line, and never on the place.
- Each unit has one box. The boxes are numbered in the order of the page. The table of details uses the same names.
- A step that does not stand on the step above it says on which one it stands. So does a forced version that needs another one.
- "Decision required" stands at each step of forced versions and at each change of a runtime.

### D-4 — What the page may not say

The rules came from review pass 1 (2026-12-29). They hold for every record.

| Subject | Rule |
|---|---|
| A runtime that nothing is known to need | "No step is known to need it." is the only sentence for it. "No other step needs it" would say more than the record |
| A step for which nobody knows whether today's runtime is enough | The card counts it: "For 5 of 21 steps it is not known whether today's runtime is enough." Then "No change needed." becomes "No change is planned." |
| Rework, not known | A step counts as unknown when its own line, or the line of a package that it moves, is not stated. A step that leaves its own line is a major upgrade and does not count here |
| Rework, none expected | "Every package stays within its current major version." needs that no package crosses a line. Else the text says how many packages do |
| Rework and a raise of the runtime | Unless rework is "Likely", the text names the raise, an optional one as "The optional change to Node 26.x can need code changes." The trade then does not say that no code change is expected |
| A forced version on which another pull request stands | The page does not say "take or leave". It says which step needs it, or, with several forced versions, which pull request needs which. "Close without merging" names each pull request to close with it, in whatever step, and then gives no sum for all of them |
| What a forced version fixes | "Merge: fixed" and "it stays open" need that the record credits each forced version of the step with a fix and that the credit is confirmed. Else the text says that a new audit shows it |
| A share | It adds only the steps that count at the end against which it is set. A share of 0 is not printed: "Audit credits it with no fix." |
| The recommendation for two phases | None is given when the credits and the two ends disagree on whether Phase 2 fixes anything, and the credits do not add up to the ends |
| An exploited package whose only fix is a step that is left out when the plan goes on | "The plan fixes it.", without a phase |
| Two parts in one directory | The notes on counting name the ecosystem too |
| "A forced version is installed although ..." | It needs a forced version of which that is known |
| A sentence that counts packages | It counts different names, and lists each name once. A sentence that counts steps counts steps |

- "It also makes future upgrades and maintenance easier" needs a change of the runtime that a step of that phase or option waits for,
  from a line that is `eol` or `ending` to the suggested line, and that line is `supported`. In a fork, at most one option can have it: a runtime that both need is a common change.
- "Another library asks for the old version" needs a forced version of which that is known.
- "The fix is in Phase 1" for an exploited package needs that the end says "cleared", that only one step moves that version, and that the
  plan keeps this step when it goes on.

### Language-specific conditionals

One: the display name of a runtime. The record has `node`, `python` and `php`. The page writes a capital first letter, and "PHP" from
a table of one entry, because that is how the product is spelled. The name decides no text, order or count.

## The five questions

1. **Pattern:** a stack of changes in which each change can be merged or closed by itself.
2. **Rule and cases:** D-1 to D-3. A plan in two phases (`juice-shop`), one without (`vuln-symfony`), a fork (`F1`), 400 steps, and
   plans made at random.
3. **Every language:** yes. No rule reads the ecosystem; `TestLabelDecidesNothing` changes it and compares the pages.
4. **Simplest version:** the opening alone. Lost would be the commands, the warnings and the sources.
5. **Failure:** a word of the record without a sentence is an error: no page is written, and the command says so.

## Acceptance

| # | Criterion | Evidence |
|---|---|---|
| 1 | The page of every record is told a second time from the record alone, and the two are equal | `TestWholePageIsRetold`, with records made at random |
| 2 | As many boxes as planned pull requests, each with a name of its own that the details use too | `TestEveryPullRequestHasABox` |
| 3 | Each "Decision required" leads to its trade, with "Merge" and "Close without merging" | `TestDecisionRequiredStandsWhereATradeIs`, `TestADecisionSaysWhatFollows`, `TestACardLeadsToItsDecision` |
| 4 | Phases are never called options, and options never phases | `TestPhasesAreNotOptions` |
| 5 | The page loads nothing and has no script; its colors are readable | `TestPageLoadsNothing`, `TestPageColorsAreReadable` |
| 6 | The [guide](../../../../docs/audit/guides/remediation-plan.md) and [how Audit works](../../../../docs/audit/how-it-works.md#the-dependency-remediation-plan) describe the page | Read against drawn pages by the reviewer |
| 7 | No Go file but the catalog has words of the page. The template glues no sentence, and the catalog has no function and no statement that nothing uses | `TestWordsStandInTheCatalog`, `TestTheTemplateGluesNoSentence`, `TestTheCatalogHasOnlyStatements` |
| 8 | The samples show the numbers of the approved drafts | Compared by the lead, in the run log |
| 9 | No sentence says more than the record holds ([D-4](#d-4--what-the-page-may-not-say)) | `TestAPageSaysNoMoreThanTheRecord`, `TestExploitedNamesThePhaseOfItsFix`, `TestNoOptionClaimsWhatBothHave` |
| 10 | No file of the record, the report or the console changes | The tests of `audit` pass unchanged |

## Review

At most [four passes](../../../standards/pr-process.md#review-passes-run-in-series), each by a fresh Opus reviewer.
