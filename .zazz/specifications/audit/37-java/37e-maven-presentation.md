# Audit 37e — Reports and guides say what Audit does for Maven, and what it does not yet

[Plan](README.md) · **Branch:** `audit-37e-maven-presentation`, on `audit-37d-maven-findings`.
**Size:** about 28 counted files. **Evaluator change:** none.

## 0. Capability

A reader of `report.html`, `summary.md` or `digest.md` of a Maven project sees how the packages were found
(`resolved`, by Audit, from `pom.xml`), what was not read, and that upgrade recommendations and copies are not
available for Maven yet. No text tells them to pass a flag that would not help. The guides that explain
recommendations, queries and comparison name Maven with the same words.

**Why we need this.** After 37d the digest of a Maven project says `Candidates: off`, the word for a run without
`--candidates`. The closing sentence says that the report has no step-by-step plan, as if one could be had. A reader
would look for a mistake in their own command.

## 1. Required reading

- [Plan](README.md) and its [rules](README.md#rules-for-the-implementing-session).
- [37d](37d-maven-findings.md), section 4: the limits and their texts.
- [Audit HTML reports](../20-html-report/README.md) and
  [Audit reports say what is open](../26-report-open-findings.md): the wording rules that this slice keeps.
- The standards that [`index.yaml`](../../../standards/index.yaml) matches for `docs/` and for report text.
- Code to trace: where a project's plan state is decided and worded. Start at the field `Candidates` of the
  project header in `audit/internal/digest/header.go` and at `NoPlan` in `audit/internal/digest/outcome.go`, and
  follow both into `audit/internal/report/results.go`.

## 2. Invariants

- No number, status or finding changes. This slice changes words and the reasons behind them.
- The reason that a plan is missing is one value, decided once, read by the digest, the summary and the HTML report.
  No reader words it from the ecosystem's name.
- Every report of npm, pnpm, Yarn, Python and PHP keeps its bytes.
- A text for Maven names what the reader can do today. Where they can do nothing, it says that the capability is not
  built yet, without a date.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Plan state | `internal/digest/header.go`, `build.go`, `project.go`, `place.go` | A project whose ecosystem has no recommendation policy gets the state `not available`, with the reason `ecosystem`, instead of `off` |
| Closing texts | `internal/digest/outcome.go`, `internal/report/results.go` | "Upgrade recommendations are not available for Maven yet" where the plan would stand; no hint to a flag |
| Coverage texts | `internal/model/coverage_limits.go` | `NotChecked` words each Maven limit of 37d for the "not checked" list |
| How the packages were found | `internal/digest/header.go`, the templates of `internal/report/`, the summary writer in `cli/` | The line `resolved by Audit from pom.xml`, where a lockfile's name stands for other ecosystems |
| Lookups | `internal/evidence/comparison_lookup.go`, `cli/query*.go` | A query for copies or a comparison of a Maven project answers `not available for this ecosystem`, with exit code and form as for other unsupported cases |
| Guides | `docs/audit/guides/recommendations.md`, `guides/maintenance.md`, `guides/ci.md`, `query.md`, `rules.md`, `findings-schema.md`, `reference/commands.md`, `reference/compare.md`, `advisory-sources.md`, `README.md`, `docs/README.md` | One sentence or one table row each: what holds for Maven |
| Goldens | `testdata/maven/` | Digest, summary and report of the probe run |

**Out of scope:** building any of the capabilities that the texts name as missing, a published sample under
`docs/samples/`, mockups, and the Agent.

## 4. Decisions

- **One state, `not available`, beside `on`, `off` and `limited`.** Why: `off` means that the user chose it, and
  `limited` means that Audit tried. Neither is true here. The state comes from the ecosystem table: no
  recommendation policy.
- **The text names the ecosystem by the table's display name,** not by a sentence written for Maven. Why: Gradle and
  archives get the same sentence without new code.
- **Limits are worded in `NotChecked`,** in the order of their importance for a reader: packages that can be missing
  first (`profiles_not_active`, `modules_in_profiles`, `types_skipped`, `java_level_unknown`,
  `profile_conditions_not_read`, `repositories_not_contacted`), then notes (`provided`, `relocated`, `java_level`).
  The notes are not coverage gaps and are shown as notes.
- **No mockup round.** Why: no element is new; a line of text replaces another in places that exist.

## 5. Acceptance criteria

1. The digest of the probe run has the plan state `not available` with the reason `ecosystem`, and none of
   `digest.md`, `summary.md` and `report.html` contains `--candidates`. `TestMavenDigestSaysNotAvailable` in
   `audit/cli`.
2. The three files say how the packages were found, with the same words. `TestMavenReportsNameTheSource`.
3. Each Maven limit has a text in `NotChecked`, and a limit that is a note is not listed as a gap.
   `TestMavenLimitTexts` in `audit/internal/model`, one row for each kind of 37d.
4. `audit query` for the copies of a Maven project and `audit compare` between two Maven runs answer
   `not available for this ecosystem`. `TestMavenQueryAndCompareRefuse`.
5. A made-up ecosystem with a row and without a recommendation policy gets the same state and sentence, with its own
   display name. `TestPlanStateComesFromTheTable` in `audit/internal/digest`.
6. The goldens of the existing ecosystems pass without `-update`. New goldens are only under `audit/testdata/maven/`.
7. Each guide of section 3 names Maven, and the documentation tests pass.
8. The pull request shows `report.html` of the probe run, light and dark, as the review of a report change asks.

## 6. Test strategy

- The probe run of 37d is the fixture. Its three reports are new goldens.
- Criterion 5 keeps the rule general: it fails when the wording is tied to the name `maven`.
- Not tested: the guides' prose beyond the documentation tests.

## 7. Execution sequence

**First failing test:** `TestMavenDigestSaysNotAvailable`.

1. The plan state and its reason.
2. The closing texts, in the digest and then in the report.
3. The coverage texts.
4. The source line.
5. Queries and comparison.
6. The goldens, made once for `testdata/maven/` only.
7. The guides.

## 8. Halt conditions

- A report of an existing ecosystem would change.
- The plan state cannot get a fourth value without a schema version change.
- A guide would have to describe behavior that 37d did not build.

## 9. Definition of done

- [ ] Criteria 1 to 8 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

No changes recorded.
