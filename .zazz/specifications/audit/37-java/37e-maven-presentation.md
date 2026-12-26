# Audit 37e — Reports and guides say what Audit does for Maven, and what it does not yet

[Plan](README.md) · **Branch:** `audit-37e-maven-presentation`, on [`audit-37f-supplied-inventory`](37f-supplied-inventory.md).
**Size:** about 45 counted files. **Evaluator change:** none.

## 0. Capability

A reader of `report.html`, `summary.md` or `digest.md` of a Maven or Gradle project sees where the packages come from:
resolved by Audit from `pom.xml`, or from an inventory that the build wrote. The line stands where a lockfile's name stands
for other ecosystems. Each limit is worded, and a clean result names what was not checked. A package without a fix target has
the reason beside it. A failed project shows its whole reason. No report gives a wrong reason for a part that Audit does not
have for such a project, or names a flag that adds nothing for it. The guides name Maven and Gradle.

**Why we need this.** After 37d and 37f a report of such a project said `copies not computed (no companion)`, "Request candidate
evaluation with `--remediation-facts`", "could not be read from a lockfile" and "no installed package is proven public". None of
these is the reason. The header had no word for the source, a clean result dropped the limits, "No exact upgrade target" gave no
reason, and a long reason of a failed project was cut at 300 characters.

## 1. Required reading

- [Plan](README.md) and its [rules](README.md#rules-for-the-implementing-session).
- [37d](37d-maven-findings.md) and [37f](37f-supplied-inventory.md), section 4: the limits and their texts. [37a](37a-ecosystem-table.md), section 3:
  the places that say nothing.
- [Audit HTML reports](../20-html-report/README.md) and
  [Audit reports say what is open](../26-report-open-findings.md): the wording rules that this slice keeps.
- The standards that [`index.yaml`](../../../standards/index.yaml) matches for `docs/` and for report text.
- Code to trace: the header line of a project in `audit/internal/digest/markdown.go`, where `lockfile` and its
  digest are printed; `NotChecked` in `audit/internal/model/coverage_limits.go`; and `projectState` in
  `audit/internal/digest/build.go`, which gives a project without copies its state and reason.

## 2. Invariants

- No number, status or finding changes. This slice changes words.
- Every report of npm, pnpm, Yarn, Python and PHP keeps its bytes.
- No new value enters a closed list of reasons or states.
- The saved data stays: a reason or state in `findings.json` keeps its value, and only its words in a report differ.
- A text for Maven names what the reader can do today. Where they can do nothing, it says that the part is not
  built yet, without a date.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Where the packages come from | `internal/digest/source.go`, `header.go`, `input.go`, `markdown.go`, `cli/digest_output.go`, `internal/report/report.html`, `decisions.go` | The source line in the run conditions of all three files and in the project's block of the page |
| Limits | `internal/model/inventory_limits.go`, `coverage_limits.go` | One table of the kinds, with the words of the limit and the words of the gap. `NotChecked` reads it |
| Wrong reasons | `internal/model/support_text.go`, `internal/digest/support.go`, `publisher.go`, `outcome.go`, `cli/publisher_advisories.go`, `internal/report/results.html`, `not_built.go` | The texts for support dates, publishers, copies and recommendations say "not yet" for these ecosystems |
| Fix reasons and failures | `internal/report/html.go`, `advisories.go`, `summary.go`, `internal/digest/outcome.go` | Why a package has no fix target; the whole reason of a failed project |
| Queries | `internal/digest/copystate.go` | `audit query summary` names the projects that its totals leave out |
| Guides | `docs/audit/guides/recommendations.md`, `maintenance.md`, `ci.md`, `results.md`, `query.md`, `findings-schema.md`, `advisory-sources.md`, `reference/commands.md`, `compare.md`, `records.md`, `reference/rules/ecosystems.md`, `evidence.md`, `docs/README.md`, the root `README.md` | What holds for Maven and Gradle, what each limit means and what the reader can do |
| Goldens | `testdata/maven/golden/` | Digest, summary and report of the probe run and of a run with a supplied inventory |

**Out of scope:** building any part that the texts name as missing, a new plan state, a published sample under
`docs/samples/`, mockups, and the Agent.

## 4. Decisions

- **No new state.** Such a project keeps the state and the reason that it has in the data. The reports word it as "not built yet
  for Maven". Why: `no companion` speaks of a file that such a project never gets, and a new state would change saved data.
- **The table decides who gets these words:** a row with an inventory in the
  [ecosystem table](37a-ecosystem-table.md). No text asks for the name `maven`.
- **The source line is decided by the evidence, not by the ecosystem's name:** the saved inventory and its level.
  `resolved` names the first module's file and counts the other modules; an inventory with a supplied file names that file and
  its digest; another level is named by its word. Without `raw/`, the line has the digest of the inventory only.
- **One table of limit kinds.** Its order is the order of importance: `packages_without_version`,
  `registry_declarations_not_read`, `profiles_not_active`, `registry_profiles_not_judged`, `java_level_unknown`,
  `profile_conditions_not_read`, `modules_not_read`, `files_not_read`, `registry_not_asked_for_own_name`, `repositories_not_contacted`,
  `components_not_maven`, `supplied`. A row has the words of its gap, or says why it is none: `registry_documents_not_read`,
  `relocated`, `provided`, `paths_unknown`, `fixes_not_provided`, `fixes_not_named`, `targets_not_audited`, `java_level`,
  `scope_from_mark`. `scope_not_split` is a gap of a development audit only, and `declarations_not_read` fails the project.
- **A whole reason.** The bound for these projects is 2,000 characters and not 300. Why: the reason names up to five packages, and the
  reader needs each name to supply what is missing.
- **No mockup round.** Why: no element is new; a line of text stands where another stands for a lockfile.

## 5. Acceptance criteria

1. The three files of the probe run and of a run with a supplied inventory say where the packages come from, with the same
   words. `TestMavenReportsNameTheSource` in `audit/cli`.
2. Each kind of limit that the code writes has words, and is a gap or says why it is none. A new kind without a row fails.
   `TestMavenLimitTexts` and `TestInventoryLimitKindsAreWorded` in `audit/internal/model`; `TestCleanMavenReportsNameTheGaps`.
3. No file gives a wrong reason or names a flag as the way to copies or a plan, also when every such flag is set.
   `TestMavenReportsGiveNoWrongReason`; `TestRecommendationAdvice` in `audit/internal/report`; `TestPublishersOfInventoryNotAsked`
   and `TestInventoryProjectBesideOthers` in `audit/internal/digest`.
4. `audit query copy` gives the answer that it gives for a Python project, and `audit query summary` names the project that its totals
   leave out. `audit compare` of two runs in which a package has another version, once higher and once lower, calls no record cleared, left
   or new. `TestMavenQueryAndCompareDecideNothing`.
5. A project of a made-up ecosystem that has an inventory gets the source line with its own name.
   `TestSourceLineComesFromTheEvidence` in `audit/internal/digest`.
6. The goldens of the existing ecosystems pass without `-update`. New goldens are only under `audit/testdata/maven/`.
   `TestMavenReportsGolden`.
7. Each guide of section 3 names Maven and Gradle, and the documentation tests pass.
8. The pull request shows `report.html` of the probe run, light and dark, as the review of a report change asks.
9. A package without a fix target has the reason in the table and in the list. `TestMavenReportsSayWhyThereIsNoFix`.
10. The reason of a failed project is whole in the three files: a `pom.xml` that is no XML, packages that Maven Central does not hold,
    and no version in a range. `TestMavenReportsShowTheWholeReason`.

## 6. Test strategy

- The probe run of 37d and the Gradle inventory of 37f are the fixtures. Their reports are new goldens.
- Criterion 5 keeps the rule general: it fails when the line is tied to the name `maven`.
- Not tested: the guides' prose beyond the documentation tests.

## 7. Execution sequence

**First failing test:** `TestMavenReportsNameTheSource`.

1. The source line, in the digest, then the summary, then the report.
2. The coverage texts.
3. The wrong reasons.
4. Queries and comparison.
5. The goldens, made once for `testdata/maven/` only.
6. The guides.

## 8. Halt conditions

- A report of an existing ecosystem would change.
- A wrong reason can only be avoided with a new value in a closed list.
- A guide would have to describe behavior that 37d and 37f did not build.

## 9. Definition of done

- [ ] Criteria 1 to 10 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

- **2026-12-26, with the build.** The code had moved on since this page was written, so the page follows it. The base is 37f, so Gradle
  and the level `built` are covered. The kinds of limits are those of today; `modules_not_read` and the kinds of 37f are new in the list.
  The reason `no companion` replaced `unsupported: ecosystem` in 37d, and no reader understands it, so it is worded; the saved
  value stays. Wrong reasons are corrected where a report words them and not by leaving the project out, because that would
  change `findings.json`. Criteria 9 and 10 are new: fix reasons and whole failure reasons, from the reviews and from reading the
  reports of four samples. `rules.md` already named Maven and did not change.
- **2026-12-26, merge of 37f.** The table has the kind `files_not_read`: a parent or a module that is a link.
