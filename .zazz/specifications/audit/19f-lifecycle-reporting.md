# Audit 19F — Lifecycle reporting, query and docs

Size: medium. Depends on 19A–19E. Starts after Audit 18 is complete.

## 0. Capability

The report, `summary.md`, the digest condition and `audit query runtime` show these facts for
each affected root and environment:

- declaration source;
- current status;
- end date with precision;
- suggested line;
- evaluation runtime;
- blockers and missing evidence.

They use the terms of `findings.runtimes` and the companion. Zero-package projects show EOL or
unknown runtimes. Runtime maintenance, package deprecation, abandoned packages and advisories
stay distinct.

## 1. Required reading

19A–19E; [13.09](13-agent-ready-output/09-decision-first-report.md) for document order and
budget; [18A §4.8](18a-run-evidence.md); `audit/internal/report/*`;
`audit/internal/digest/header.go`; `audit/cli/query*.go`.

## 2. Invariants

1. Views do not compute. Values come from `findings.runtimes`, the companion and the manifest.
2. `evidence.json`, `comparison/v1` and `comparison-evidence/v1` add no field.
3. **Named byte changes.**
   - `report.html` and `summary.md` goldens, including `vuln-nextjs.enriched.*`.
   - The `digest.md` header condition for projects with lifecycle rows and no baseline.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/report/{html.go,report.html,summary.go}`, new `runtimes.go` | Modified, new | `data-section="runtime"`, first-screen block, `summary.md` block, cut order |
| `audit/internal/digest/header.go` | Modified | Condition from `findings.runtimes` when there is no baseline |
| `audit/cli/{query,query_views,query_release}.go`, new `query_runtime.go` | Modified, new | `audit query runtime`, validation |
| `audit/cli/compare_test.go` | Modified | Control for a runtime-only change |
| Goldens in invariant 3 | Modified | One regeneration |
| `docs/audit/{README,query,rules,findings-schema,how-it-works}.md`, `.zazz/architecture/sca-design.md`, 13.09 change log, series index | Modified | User contract |

## 4. Contract

- **Section.** Rows per project, runtime, environment and context, with the fields above.
  Declarations are collapsed per row. The 30-row rule applies.
- **Assessment marker.**
  - It is `replayed` when manifest `lifecycle_replayed_by` is present (naming `ingest --raw` or
    `enrich`), else `fresh`. It is never inferred from timestamps.
  - It is shown with `assessed_at`, the schedule identity and its age.
  - When a companion exists, its `candidate_assessed_at` and schedule are shown beside them
    (rule B1).
- **First screen.** At most 4 lines, after the run conditions and the 18A block:
  - the worst status per runtime, with counts;
  - the assessment marker;
  - availability statements: "recommendations not requested", "recommendation provider failed",
    "package freshness not requested", "lifecycle not recorded (older bundle)".
- **`summary.md`.** The same block, collapsed to one line after the evidence block collapses.
- **Categories.** Separate labels for runtime maintenance, package deprecation, abandoned
  packages and advisories.
- **Query.**
  - `audit query runtime [--bundle DIR] [--project DIR] [--runtime node|python|php]
    [--environment NAME] [--declarations]` prints JSON lines in summary order.
  - An unknown project exits 2 with `unknown_project`.
  - `audit query schema runtime-evidence` prints the schema.
  - There is no `--scope`, because lifecycle does not depend on scope (19B AC 4). The bundle
    scope is printed in the header line instead.
- **Comparison.** A runtime-only difference yields no clear, transition or remediation status.

## 5. Acceptance criteria

1. **Parity.** Values agree across `findings.runtimes`, the section, the block, `summary.md`,
   the digest condition and the query, on every 19B–19E fixture. Test:
   `TestRuntimeLifecycleParity`.
2. **Zero packages (A1).** The three EOL fixtures render EOL rows with source and end and no
   package rows. Test: `TestReportRuntimeZeroPackages`.
3. **Distinct categories.** An EOL runtime, a deprecated package, an abandoned Composer package
   and an advisory show four labels. Test: `TestReportMaintenanceCategoriesDistinct`.
4. **Availability (A9).** Each case shows its statement and limits:
   - no flags;
   - `--remediation-facts` with a failing stub;
   - no `--package-freshness`;
   - `--scope prod`;
   - a pre-19 bundle;
   - an enriched raw bundle (both times shown, `replayed` by `enrich`).

   Test: `TestReportRuntimeAvailability`.
5. **Disclosure and caps (A10).**
   - Hostile text is escaped and the path sentinel redacted in every view.
   - 31 rows obey the 30-row rule.
   - The first screen fits the 13.09 budget.

   Test: `TestRuntimeReportDisclosureAndCaps`.
6. **Query, validation, comparison (A8).**
   - Filters return the keyed rows.
   - A swapped inline `runtime_lifecycle` or `runtime_schedules` object in `raw/run.json` fails
     `audit query validate` with exit 3.
   - Two bundles of one lock with different schedules and times compare with zero clears and
     zero transitions.

   Tests: `TestQueryRuntime`, `TestCompareRuntimeOnlyChange`.
7. **Inspection.** The rendered reports for `runtime/multi`, `python-eol-plan` and
   `php-conflict` are inspected, and excerpts are logged.

TDD entry: `TestReportRuntimeZeroPackages/php`.

Halt on either of these:

- a byte change in evidence or comparison outputs;
- a first screen over budget.

## Implementation prompt (shared)

```text
Implement .zazz/specifications/audit/19-runtime-lifecycle-plan.md and slices 19a to 19f in order,
on the Audit 19 branch stacked on audit-improvements-again in the checkout the lead assigns. Read
AGENTS.md, the orientation sections you need, spec-driven, the owner spec 19-runtime-lifecycle.md,
the plan and the slice in full. Verify pwd, branch, status and worktree list before editing;
verify git user zazzcode and the gh profile before committing. Record each slice's base commit in
.zazz/ephemeral/audit-19-runtime-lifecycle-run.md and compare bytes against it. Commits that
regenerate report, summary, compare or query goldens wait until Audit 18 is complete. Use only
offline fixtures, the committed pinned schedule sources, local responses and a controlled clock;
no live audit, network fetch or paid call. Follow each TDD sequence; log red/green checks, golden
diffs and deviations. Run spec, correctness and standards reviews one at a time with fresh
reviewers. Pass an explicit model to every subagent, begin each description with its model, and
report an agent/role/model table. Keep the PR in draft, based on audit-improvements-again; never
merge.
```

## Shared agent rules

Shared agent rules for every slice:

- Work on the assigned stacked branch and commit at green checkpoints.
- Keep `git diff <slice base> --stat` inside the slice's scope.
- Pass an explicit model to every subagent and begin its description with that model.
- Halt on any of these:
  - three consecutive failures of one test;
  - a file outside the scope;
  - an unprescribed standard;
  - a byte change the slice does not name.

A slice is done when its ACs are recorded, its golden diffs are logged, the gates are green and
the docs are updated.
