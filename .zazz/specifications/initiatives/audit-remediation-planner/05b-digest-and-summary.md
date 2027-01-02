# Audit remediation planner 05b — One plan in the folder of a run

**Feature:** [Audit remediation planner](index.md), slice 05b · **Branch of the build:** `planner-05b-digest-summary` · **Integration branch:** `stage`, merged by a person
**Drafted:** 2027-01-01 (model: Claude Opus 5.6) · **State:** built, not merged. D-1 to D-5, the [tests that change](#existing-tests-and-saved-outputs) and [one sentence of a card](#the-one-sentence-for-the-agent) were decided by the lead on 2027-01-01, not yet seen by the owner. [Row 13](#acceptance) was done on 2027-01-01. Review pass 1 added [the warnings of a row](#d-6--the-two-warnings-of-a-row-stay) on 2027-01-02
**Follows:** [05, two documents](05-two-documents.md), [15, the report with findings only](15-report-with-findings-only.md), [04, the Agent works from the plan](04-agent-reads-the-record.md)

[Capability](#capability) · [The rule](#the-rule) · [What leaves and stays](#what-leaves-and-what-stays) · [Where each fact is](#where-each-fact-is-afterwards) ·
[What the Agent reads](#what-the-agent-reads) · [Command and guides](#what-the-command-prints-and-what-the-guides-say) · [Format and saved runs](#format-and-saved-runs) ·
[Decisions](#decisions) · [Five questions](#the-five-questions) · [Acceptance](#acceptance) · [Tests](#existing-tests-and-saved-outputs) · [Files](#files) · [Open](#open)

## Capability

A run writes one plan: `remediation-plan.json`, with its page. `digest.md` and `summary.md` say what was found, under which conditions, and what stays open.
For what to do, they name the page and the command that prints the plan.

Today the two files have a plan of their own for npm, pnpm and Yarn, with sets that cross several planned pull requests. For PHP and for Python with a Poetry or `uv` lockfile they say
the opposite of the plan. On vuln-symfony a fresh Agent read "This report has no step-by-step plan for PHP." while `audit query plan` gave it 31 ordered steps. It called that the most
misleading sentence of the run.

Not in this slice: the record of the plan, its page, `report.html`, `dependencies.jsonl`, and the published samples (05c). Their bytes stay.

## The rule

**A project whose steps stand on the page beside the two files has no second plan in them, and they never say that it has none. Every other project keeps what it has today.**

The record decides, for each project: it has steps when `no_plan` is missing. The code for it exists since 05a. `planPageBeside` in `audit/cli/plan_page.go` gives a `PlanPageView`, and `Has` answers
for a project. It gives nothing when the page was not drawn, or is not known to be of these findings. No code asks for a language, a package manager or an option.

*Why the others keep their table:* since [15](15-report-with-findings-only.md) `report.html` has no advice for any project. For a run without `--remediation-facts`, or a project whose steps could
not be placed, `digest.md` is the only text with an order and commands.

| Case | `digest.md` and `summary.md` |
|---|---|
| The project has steps on the page | No plan. One sentence names the page and the command |
| npm, pnpm or Yarn without steps there: no `--remediation-facts`, not placed, nothing found to do | As today, with the table |
| Composer, Python, Maven or Gradle without steps there | As today: "This report has no step-by-step plan for …", which is then true |
| No page: it could not be drawn, or is not known to be of these findings | As today, for every project |
| The digest did not add up, or `enrich` on a folder without `raw/` | As today: there is no digest |

## What leaves and what stays

For a project with steps on the page:

| File | Leaves | Stays |
|---|---|---|
| `digest.md` | "Actions in order", "Commands and notes", "Refresh set", "Parent set", "Override set"; its rows in "Decision set"; "This report has no step-by-step plan for …"; "Audit's recommendations are in `remediation.json`" | "Verdict" with the counts, the line "Planned: …" and the table by severity; "Run conditions"; workspace members; "Selected copies of …"; "Support ends within twelve months or is unknown"; "Python pins that have to move with a recommended release"; "Left open"; publisher advisories; "Not shown". New beside the page: "Check before you follow the page" ([D-6](#d-6--the-two-warnings-of-a-row-stay)) |
| `summary.md` | "Actions in order", its rows in "Decision set", and the same two sentences | All of the above that it has today; "Failure threshold", "Coverage", "Run evidence", "Support dates", "Runtime lifecycle"; and "Check before you follow the page", as in `digest.md` |

The line "Order: canonical …" explains the columns of the table. It leaves when a project has steps on the page and no other one has a table. The closing line of `summary.md` then says "`digest.md`" without "(commands and notes)".

**The sentence.** It stands once, in "Verdict", after the counts. Its words are those of the report ([15, D-2](15-report-with-findings-only.md#d-2--the-sentence-at-the-top)):

| When | Text |
|---|---|
| Steps for every project | "What to do, and in which order: `remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`." |
| Steps for some | "What to do for `a` (npm) and `c` (php), and in which order: `remediation-plan.html`. …" The others keep their own text |
| With `--member` | "What to do, and in which order, for the whole project and not only for the selected copies: `remediation-plan.html`. …" When the plan needs a package outside the selection, Audit places no step, as before this slice. The project then keeps its table |
| Steps for none, or no page | No sentence, as today |

**Projects without counted copies** have a paragraph in "Verdict" and "Left open". With steps on the page it reads: "127 advisories found in 29 package versions: … All 127 are still open.
`remediation-plan.html` says what the plan leaves open. The advisories are in `findings.json`." When two projects of one language differ, the sentence about the missing plan names the project and not the language,
and the one about the page says for which project it has the plan.

## Where each fact is afterwards

`dependencies.jsonl` keeps every row and every byte. `audit query dep <ID or name>` prints one row, and `audit query deps --decision` those that need a look.

| Fact of the tables | Place afterwards |
|---|---|
| Order, target, commands, "Also edit", what a set has in it | The plan: `steps[]` and `units[]`, and the page. The row keeps its own in `order`, `action` and `set` |
| The status of the search ("no", "?", "not assessed"), and its guards and mentions | `usage.status`, `usage.guards`, `usage.mentions` of the row. The places where the code uses it also stand in `report.html`, "Saved dependency records" |
| The class of the change, and why | `action.class`; `code_change.hint`, `reasons` and `crosses` |
| Other releases that were tried | `alternatives` of the row. The digest never listed them. It said "Open their records" |
| `Alone`, `Clears`, `Leaves`, `Open` and their `?` | `standalone_clears`, `clears`, `leaves`, `open_after` of the row. The plan has `clears`, and its `open` says what is not confirmed |
| "Not known: whether the package has an install script", and what to do when a use is found | "Check before you follow the page" has the first ([D-6](#d-6--the-two-warnings-of-a-row-stay)). The note `install_script_unknown` and `fallback` of the row have both. The [card](../../../../agent/assets/remediate/references/dependencies.md) reads them. [The page does not have them](#open) |
| "Also installs … with an unknown publish time" | "Check before you follow the page", and the note `dependency_undated` and `ecosystem_detail` of the row. [The same](#open) |
| Packages whose range excludes the new runtime | `runtime.impact` of the row |

## What the Agent reads

| Card | What it reads in `digest.md` | After 05b |
|---|---|---|
| `dependencies.md` | "the verdict and what is left open" | Stays |
| `cooldown.md` | The release-age limit, and "Fixes too new to install" | Stays, in "Run conditions" |
| `runtimes.md` | "Python wheels", "Python floor", "Node floor" | Stays, in "Run conditions" |
| `strategy.md` | "Support ends within twelve months or is unknown" | Stays |
| `ecosystems/python.md` | "Python pins that have to move with a recommended release" | Stays ([D-3](#d-3--the-list-of-python-pins-stays)) |
| `ecosystems/yarn.md`, step 1 | The sentence `Commands: Yarn <n>` | Stays, in "Run conditions" |
| `ecosystems/yarn.md`, a held project | "Audit's prose next steps" | **Leaves.** They were the entries of "Commands and notes" |

### The one sentence for the Agent

A Yarn project without a known version has steps in the plan, without commands (tried with a lockfile of metadata 6: two steps, no command). So the next steps of a held project are in the plan, and the card's sentence becomes false.

| | `agent/assets/remediate/references/ecosystems/yarn.md` |
|---|---|
| Old | "Record it as a capability hold, plan the other projects and follow Audit's prose next steps in `digest.md`." |
| New | "Record it as a capability hold, plan the other projects and follow the `edits` of its steps in `audit query plan`, without their `commands`." |

`docs/agent/running-a-remediation.md` has the same words and changes in the same way. The text was decided by the lead on 2027-01-01, not yet seen by the owner. The slice also holds without it: an Agent that opens `digest.md` finds the
sentence in "Verdict", which names the same command. **No other text for the Agent changes.**

## What the command prints, and what the guides say

The command prints what it prints today: the path of `report.html`, then "3 affected copies (3 prod): 3 planned in 2 rows, 0 left. … See <folder>/digest.md" ([D-4](#d-4--the-console-line-stays)).

The guides say which file answers which question: `report.html` what is wrong, `remediation-plan.html` what to do, `digest.md` the same facts in short and the conditions of the run. "Read the digest" in
`guides/results.md` explains the table as something that only a project without steps on the page has. Three guides send a reader to `digest.md` for something that leaves, and name the new place: the full commands of a cut set
(`docs/audit/agents/README.md`: each `package` record has its own), the column **Used** (`guides/recommendations.md`) and the omitted rows of a job summary (`guides/ci.md`).

## Format and saved runs

- **`zazzles.audit.digest/v1` stays.** No section changes its form. One comes, for [the warnings of a row](#d-6--the-two-warnings-of-a-row-stay), and only in a folder that has such a row. A digest without a table is old: every run with only PHP or Python had one. Nothing in Zazzles reads the name.
  `audit query summary` reads the totals from "Verdict" and "Run conditions", and neither line that it reads changes.
- **`raw/run.json`** names `digest.md` with its hash. The digest is now written after the page, and the manifest gets its hash then. The manifest is already written last, so no order of files changes. One sentence of its schema, which calls the
  digest "the ordered action table", is corrected. No field changes.
- **`ingest --raw`** makes the same plan, so the same page and the same digest. Two replays are equal byte for byte, as today.
- **A folder of an earlier build** stays valid: its digest still has the hash that its manifest names. `audit report` writes both again, as it does today, and the tables then leave.
- **`audit report` on a folder whose page was lost or is of other findings** gives the tables back. So the folder always has one plan, and never none.
- A digest whose page is deleted later names a file that is not there. `audit report` repairs it. The report has the same limit since 05a.

## Decisions

The lead accepted D-1 to D-5 on 2027-01-01. The owner has not seen them yet.

### D-1 — The table leaves for each project, and not for all

**Why:** see [the rule](#the-rule). *Rejected:* delete the tables for every project. It is less code, because the table, the entries, the sets and four of the seven overflow rules could go. But a run without
`--remediation-facts` would lose the only text that says what to change, and every saved digest and most tests of `audit/internal/digest` would change. Once each such project has steps on the page, or the owner
decides that one sentence is enough, the old code can be deleted.

### D-2 — The digest is written after the page

**Why:** only then is it known whether the page stands. *Rejected:* let the digest work out from its rows whether there will be steps. It is wrong when a step has no place or the page cannot be drawn, and it is the
second source that 05a removed. Today one such guess exists, for Python with a set of versions (`planned` in `outcome.go`). It is deleted: the page answers for every project.
*Rejected:* a setting or an option. Both plans would live on.

### D-3 — The list of Python pins stays

It stays for every project, in both files. **Why:** it says what PyPI states about a release, and a card reads it before a pin changes. It gives no order. This differs from the [table of the plan](implementation-plan.md#which-sections-leave-in-05),
which lets it leave. *Rejected:* let it leave where the steps move the pins. The card would then say of an empty list that it "was not collected", so its text would have to change too.
**The price:** with a set of versions, the list can name a release that the set does not have. In a run with the pins of ThreatByte and Python 3.9 it names `requests` 2.33.0, and the plan says that this release does not fit. The list says of itself
that it is information.

### D-4 — The console line stays

**Why:** its counts are those of the plan and stay true, and scripts read the line. [03](03-page-stage-1.md) decided that the console says nothing of the plan, and three tests hold the streams byte for byte.
*Rejected for now:* end the line with the path of the page. It would be the shorter way for a reader, and it is an [open question](#open).

### D-5 — "Planned: …" and "Left open" stay

**Why:** what stays open is also what is wrong. The counts come from the same rows as the plan's steps. Row 6 holds it for six runs with counted copies. In one of them, two npm packages have no release that clears them, and both documents leave the same two copies open. *Rejected:* read both from the record. The result is the same, and the digest would need a second way for projects without a record.

### D-6 — The two warnings of a row stay

The page does not say that a package to remove can have an install script, or that a step installs a package of unknown age. Without the entries of the rows, no file for a person said it. So `digest.md` and
`summary.md` have a section **Check before you follow the page**, after the verdict: one line for each such row of a project on the page, with the package, for a set each of its packages that has the warning, the project when there are several, and the sentence of the
entry. It names five rows and counts the rest (`audit query deps --kind dependency,package,runtime,set --bundle <this folder>`). Without such a row there is no section. A project with a table has them in its entries, not here. *Rejected for this slice:*
bring them to the page. It changes the record and its `algorithm`. Found by review pass 1, decided by the lead on 2027-01-02, not yet seen by the owner.

The sentence on unknown age was also lost by `audit report` before this slice: a record read from the file has other types than a built one. `undatedText` now reads both.

## The five questions

1. **Pattern:** one fact, what to do, is told by two documents that different code makes.
2. **Rule and cases:** the document that owns the fact has it, and the others name it. npm with counted copies, Composer with a saved plan, Python with a set of versions; beside them a repository in which one project has no steps.
3. **Every language:** yes. `audit/internal/digest` gets the same list of projects as the report. No conditional on a language is added, and one on a saved Python set is removed.
4. **Simplest version:** [delete for all](#d-1--the-table-leaves-for-each-project-and-not-for-all). Lost would be the only advice of projects without steps.
5. **Failure:** towards showing more. Without a page that is known to be of these findings, the tables stay. The command already says on standard error that the plan or the page was not written.

## Acceptance

New tests stand in `audit/cli/digest_one_plan_test.go`, and in `audit/internal/digest/page_test.go` for rows 5 and 9. All pass. The tests of rows 1 to 5, 9 and 10 failed on the code of before the slice. The tests of rows 14 and 15 came with review pass 1. Those of rows 6, 7 and 8 passed there too:
they hold what must not change.
Row 13 is a check by hand, and it was done: see below the table.

| # | Criterion | Test |
|---:|---|---|
| 1 | npm, pnpm and Yarn with steps on the page: neither file has a part of the left column above, and each has the sentence once. The page that it names is there | `TestDigestHoldsNoPlan` |
| 2 | **Composer, Python with a set of versions, and npm, one case each:** neither file says that there is no step-by-step plan, and neither sends the reader to `remediation.json` for recommendations. Each names `remediation-plan.html` and `audit query plan`, and that command prints steps for the project | `TestNoFileDeniesThePlan` |
| 3 | No `--remediation-facts`; steps that could not be placed, also by a selection of members; a page that could not be drawn; a record that could not be made; a page that was lost; a page of another run: the tables, the commands and the old sentences stand as before | `TestDigestKeepsItsPlanWithoutThePage` |
| 4 | Of several projects exactly those without steps keep their table, their sets and their rows in "Decision set", and the sentence names the others | `TestOnlyProjectsWithoutStepsKeepTheirTable` |
| 5 | Two PHP projects, one with steps: the file says of the other one by its folder that it has no plan | `TestMissingPlanNamesTheProject` |
| 6 | For each saved case with counted copies, "Planned" and "Left" are the totals of the record, and "Left open" has the packages of its `stays_open`, equally often | `TestDigestAndPlanLeaveTheSameOpen` |
| 7 | `dependencies.jsonl` keeps its bytes, and its row has each fact of [the table above](#where-each-fact-is-afterwards) | The saved bundles; `TestRowsKeepWhatTheTablesHad` |
| 8 | Each part that [the Agent reads](#what-the-agent-reads) stands in the digest of a run with steps on the page | `TestDigestHasWhatTheCardsRead` |
| 9 | A file that is cut to fit counts under "Not shown" and "Omitted" only rows that it would have had | `TestCutsCountOnlyShownRows` |
| 10 | The hash in `raw/run.json` is that of the written digest after `run`, `ingest --raw`, `enrich` and `report`. `validate` passes, two replays are equal, and a folder with the tables loses them with `report` | `TestDigestHashIsOfTheWrittenFile` |
| 11 | `report.html`, the record, the page and both output streams keep their bytes | The saved reports; `TestCommandsWriteThePlanPage`, `TestFinishPrintsVerdict`, unchanged |
| 12 | The card and the guide send nobody to `digest.md` for the steps of a held Yarn project | `TestInstallPlanIsTheSource`, `TestGuidesNameOnePlan` |
| 13 | A person or an agent that did not write the guide follows `guides/results.md` on a fresh run of one npm, one PHP and one Python project, and finds no difference | By hand, before the pull request is ready |
| 14 | A package to remove whose install script is not known, and a new package of unknown age: `digest.md` and `summary.md` of a run with steps on the page say each under "Check before you follow the page", after `audit run` and after `audit report`. No section without such a row. A project with a table is not in it. Five lines, then the count | `TestDigestKeepsTheWarningsOfRows`, `TestWarningsOfRowsOnThePage` |
| 15 | 60 PHP projects and steps for one: the sentence about the missing plan names five and counts the rest | `TestMissingPlanNamesFewProjects` |

**Row 13, on 2027-01-01.** A fresh agent (Claude Sonnet 5.6) read the whole guide against three folders that this build made from saved runs: juice-shop (npm), vuln-symfony (PHP) and
capital (Python and Yarn). It found no contradiction between the files of a folder, and five sentences of the guide that were not exact. All five are older than this slice, and the
guide now has them right: the Yarn commands were missing in the table of the confirmed ones, the opening totals have no package count for npm, only npm, pnpm and Yarn have "Dependency paths", the report adds
that no installed copies were counted, and `audit query why` does not know a Python or PHP package.

**Mutation check**, each fault put into the finished code and taken out again:

| Fault | Tests that fail |
|---|---|
| The digest does not learn of the page | Rows 1, 2, 3, 4 and 10 |
| The table leaves for every project | Rows 3, 4, 7, 9 and 10, and 25 older tests of `audit/internal/digest` |
| The manifest keeps the hash of the first digest | Row 10, `TestPageNotWrittenIsSaid` and `TestPlanNotWrittenIsSaid` |

## Existing tests and saved outputs

> **Test changes decided by the lead on 2027-01-01, not yet seen by the owner**

Found with a trial: the smallest change that removes the tables, before any test was edited. All 712 tests of `audit/cli` ran, and these eleven failed. All tests of `audit/internal/digest`, `audit/internal/report` and `audit/internal/plansteps` passed unchanged.

| Test in `audit/cli` | Held before | Holds now |
|---|---|---|
| `TestVerifiedInRangeRefreshIsSavedAndReplays` | The digest has "refresh set" and no row "major" | The same from `action.class` in `dependencies.jsonl` |
| `TestUsageEvidenceReplay` | The digest has a row "remove-unused" | The same from the row in `dependencies.jsonl`. So does its case with an incomplete scan, which has no such row |
| `TestUsageScanOff` | The digest has "n/a" under **Used** | `usage.status` is `not-assessed`, which the test checks already. The condition "Usage scan: not assessed" stays |
| `TestYarnRemovalNamesInstallScript` | The digest has the sentence on install scripts | The same sentence, in the digest of the same folder without its page. The note in the record is checked already |
| `TestYarnRecommendations` | `digest.md` and `summary.md` name the release 1.2.6 | `remediation-plan.json` names it. The two files name the page |
| `TestSummaryContentAndSharedSections` | `summary.md` has the order line and the table between the threshold and "Left open" | The same for a folder without its page |
| `TestSummaryCap` | A summary under 60,000 bytes has all production rows, for two large graphs | The same for a folder without its page |
| `TestPlanNotWrittenIsSaid`, `TestPageNotWrittenIsSaid` | Without the plan or the page only `report.html` differs | `digest.md`, `summary.md` and `raw/run.json` differ too, and in `raw/run.json` nothing but the hash of the digest. All other files and both streams are equal. For `enrich` without recommendations still only `report.html` differs |
| `TestAgentIntakeBundlesCurrent`, `TestRecommendationFixtureBundle` | The saved bundles are what the code writes | No change in the test. Its files are made again |
| `agent/install`: `TestInstallPlanIsTheSource`, `TestGuidesNameOnePlan` | The old sentence on a held Yarn project | The new one. Their list of allowed mentions in `plan_guidance_test.go` lost the old sentence |

"A folder without its page" is made with the command: take the page away, leave a file of the work that cannot be read, and run `audit report`. The plan then stays as it is, and the digest has its tables. A test of 05a makes its folder in this way. `withoutItsPage` does it for the tests of this slice.

**Saved files: ten, made by the two tests with `-update`.** `digest.md` and `raw/run.json` of `audit/testdata/agent-intake/` (`node-floor`, `node-floor-observed`, `node-ordering`, `python-eol-plan`) and of `audit/testdata/recommendations/bundle/`.

**Not changed, other than the [plan](implementation-plan.md#which-existing-tests-and-saved-outputs-change) expected:** the seven folders of `audit/testdata/digest/` and the saved files in `golden/`, `enrich/` and `maven/golden/`. They are drawn without a page or have no steps. `runtime/pre-target/`, `recommendations/legacy10/` and
`remediation-plan/` are inputs of older builds and stay.

## Files

43 counted files, and ten saved ones. That is under the warning at 50, so it is **one slice**. Splitting by reader would leave one of the two files with the second plan, and both are drawn by the same functions.

| Files | Number | Why |
|---|---:|---|
| `audit/internal/digest/`: `header.go`, `markdown.go`, `markdown_sections.go`, `sections.go`, `outcome.go`, `types.go`, `markdown_usage.go`, `undated.go` | 8 | The header knows the page; the parts that leave; the sentence; `planned` is deleted; the warnings of a row |
| `audit/cli/`: `evidence_output.go`, `digest_output.go`, `manifest.go`, `report.go`, `enrich.go`; `audit/internal/report/summary.go` | 6 | The digest is written after the page; the closing line |
| The seven changed test files of `audit/cli`, and two new test files | 9 | Above |
| `agent/assets/remediate/references/ecosystems/yarn.md`, `agent/install/plan_guidance_test.go` | 2 | The one sentence |
| `audit/schema/zazzles.audit.run.v1.schema.json` | 1 | One description. Its copy in `docs/` is a mirror |
| `docs/audit/`: `how-it-works.md`, `query.md`, `agents/README.md`, `guides/results.md`, `ci.md`, `recommendations.md`, `sbom.md`, `reference/records.md`, `reference/rules/planning.md`, `candidates.md`, `ecosystems.md`; `docs/agent/running-a-remediation.md` | 12 | They say that the digest has the plan, or that it has none for PHP |
| This page, [05](05-two-documents.md), the [plan](implementation-plan.md) and the two indexes | 5 | State |

**Stop and ask** when a test outside the list fails, when a byte of the record, the page, `report.html` or `dependencies.jsonl` changes, or when the counted files come to 50.

## Open

| # | What | Proposal |
|---:|---|---|
| 1 | The sentence for the Agent, the tests and files above, and D-1 to D-6 | The owner looks at them. They were decided by the lead on 2027-01-01 and 2027-01-02, not yet seen by the owner |
| 2 | Should the console name the page in place of `digest.md`? | Yes, in a change of its own. Three more tests change |
| 3 | The page itself does not show the two warnings of a row. `digest.md` and `summary.md` have them ([D-6](#d-6--the-two-warnings-of-a-row-stay)) | Add them to the record and the page later. It raises `algorithm`. The Agent reads the first today, and no card names the second |
| 4 | The list of Python pins can name another release than the set ([D-3](#d-3--the-list-of-python-pins-stays)) | Leave it out beside a set, together with a new text of the card |

**Not verified:** no real repository was audited with this build, only the fixtures. Tests that read saved bundles of real repositories from a folder named in the environment were skipped.
Row 7 compares every value of the tables that stands in a code span; that the record has the other releases that were tried is read in the code. For row 8 no run with steps on the page has "Fixes too new to install": that line is
written with the run conditions, which do not depend on the page.
