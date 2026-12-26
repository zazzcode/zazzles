# Audit 37e — Reports and guides say what Audit does for Maven, and what it does not yet

[Plan](README.md) · **Branch:** `audit-37e-maven-presentation`, on `audit-37d-maven-findings`.
**Size:** about 22 counted files. **Evaluator change:** none.

## 0. Capability

A reader of `report.html`, `summary.md` or `digest.md` of a Maven project sees how the packages were found: resolved
by Audit from `pom.xml`, where a lockfile's name stands for other ecosystems. Each limit of the run is worded in the
list of what was not checked. No report gives a wrong reason for a part that Audit does not have for Maven. The
guides that explain recommendations, queries and comparison name Maven.

**Why we need this.** After 37d a Maven project is worded as a Python or PHP project without copies is today: the
digest says `copies not computed (unsupported: ecosystem)`. That is true and stays. But three things are missing or
wrong. The header has no word for a project without a lockfile. The limits of 37d are texts that the "not checked"
list does not know, so they would be dropped from it. And two places word the absence of a part with the reason of
another case, `no_repository` and "lockfile not readable".

## 1. Required reading

- [Plan](README.md) and its [rules](README.md#rules-for-the-implementing-session).
- [37d](37d-maven-findings.md), section 4: the limits and their texts. [37a](37a-ecosystem-table.md), section 3:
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
- A text for Maven names what the reader can do today. Where they can do nothing, it says that the part is not
  built yet, without a date.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| How the packages were found | `internal/digest/header.go`, `markdown.go`, the templates of `internal/report/`, the summary writer in `cli/` | For a project with an inventory: `resolved by Audit from pom.xml`, with the inventory's digest, where the lockfile and its digest stand |
| Coverage texts | `internal/model/coverage_limits.go` | `NotChecked` words each Maven limit of 37d |
| Wrong reasons | `internal/publisher/origins.go`, `fetch.go`, `cli/support.go`, `cli/freshness.go` | A project whose ecosystem lacks the part is left out before the place that words a reason, as the other unsupported ecosystems are |
| Lookups | `internal/evidence/comparison_lookup.go`, `cli/query*.go`, `cli/compare.go` | A query for copies, and a comparison, of a Maven project give an existing answer for an ecosystem without that part, and name the project correctly |
| Guides | `docs/audit/guides/recommendations.md`, `guides/maintenance.md`, `guides/ci.md`, `query.md`, `rules.md`, `findings-schema.md`, `reference/commands.md`, `reference/compare.md`, `advisory-sources.md`, `docs/README.md`, the root `README.md` | One sentence or one table row each: what holds for Maven |
| Goldens | `testdata/maven/` | Digest, summary and report of the probe run |

**Out of scope:** building any part that the texts name as missing, a new plan state, a published sample under
`docs/samples/`, mockups, and the Agent.

## 4. Decisions

- **No new state.** A Maven project without copies keeps the state and the reason that Python and PHP projects have.
  Why: a fourth value would be worded for one ecosystem, and the code that sets the plan state is not reached for a
  project without copies. The guides say what the reason means for Maven.
- **The source line is decided by the evidence, not by the ecosystem's name:** a project with an inventory gets it,
  with the level's word and the display name of the table. Why: a Gradle lockfile and a supplied inventory get the
  right line later without new code.
- **Limits are worded in `NotChecked`,** in the order of their importance for a reader: packages that can be missing
  or wrong first (`registry_declarations_not_read`, `profiles_not_active`,
  `registry_profiles_not_judged`, `java_level_unknown`, `profile_conditions_not_read`,
  `registry_not_asked_for_own_name`, `repositories_not_contacted`). `provided`, `relocated`, `java_level` and `registry_documents_not_read` are notes:
  they are shown with the limits of the project and are not listed as gaps.
- **No mockup round.** Why: no element is new; a line of text stands where another stands for a lockfile.

## 5. Acceptance criteria

1. `digest.md`, `summary.md` and `report.html` of the probe run say how the packages were found, with the same
   words, and name no lockfile. `TestMavenReportsNameTheSource` in `audit/cli`.
2. Each limit kind of 37d that is a gap has a text in `NotChecked`; each that is a note has none.
   `TestMavenLimitTexts` in `audit/internal/model`, one row for each kind.
3. No file of the probe run contains `no_repository` or "lockfile not readable" for the Maven project, and none
   names a flag as the way to get copies or a plan. `TestMavenReportsGiveNoWrongReason`.
4. `audit query` for the copies of a Maven project gives the answer that it gives for a Python project today.
   `audit compare` between two Maven runs decides nothing by a version rule: no record is reported as cleared,
   left or introduced on the ground of a version. Neither needs a new value. `TestMavenQueryAndCompareDecideNothing`.
5. A project of a made-up ecosystem that has an inventory gets the source line with its own display name.
   `TestSourceLineComesFromTheEvidence` in `audit/internal/digest`.
6. The goldens of the existing ecosystems pass without `-update`. New goldens are only under `audit/testdata/maven/`.
7. Each guide of section 3 names Maven, and the documentation tests pass.
8. The pull request shows `report.html` of the probe run, light and dark, as the review of a report change asks.

## 6. Test strategy

- The probe run of 37d is the fixture. Its three reports are new goldens.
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
- A guide would have to describe behavior that 37d did not build.

## 9. Definition of done

- [ ] Criteria 1 to 8 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

No changes recorded.
