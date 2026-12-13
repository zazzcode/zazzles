# Audit 19F — Lifecycle reporting, query and docs

Size: medium. Depends on 19A–19E. Starts after Audit 18 is complete.

## 0. Capability

The report, `audit query runtime` and `summary.md` show these facts for each affected root and
environment (`summary.md` in the short form §4 names, lead, 2026-12-13); the digest shows the
runtime baseline or lifecycle condition §4 names:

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

19A–19E; plan decisions 17, 19 and 22; [13.09](13-agent-ready-output/09-decision-first-report.md) for document order and
budget; [18A §4.8](18a-run-evidence.md); `audit/internal/report/*`;
`audit/internal/digest/header.go`; `audit/cli/query*.go`.

## 2. Invariants

1. Views do not compute. Values come from `findings.runtimes`, the companion and the manifest.
2. `evidence.json`, `comparison/v1` and `comparison-evidence/v1` add no field.
3. **Named byte changes.**
   - `report.html` and `summary.md` goldens, including `vuln-nextjs.enriched.*`.
   - The `digest.md` header condition for projects with lifecycle rows and no baseline, and the
     baseline clause for projects whose copies were not computed (lead, 2026-12-13).

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/report/{html.go,report.html,summary.go}`, new `runtimes.go` | Modified, new | `data-section="runtime"`, first-screen block, `summary.md` block, cut order |
| `audit/internal/digest/header.go` | Modified | Condition from `findings.runtimes` when there is no baseline |
| `audit/cli/{query,query_views,query_release}.go`, new `query_runtime.go` | Modified, new | `audit query runtime`, validation |
| `audit/cli/compare_test.go` | Modified | Control for a runtime-only change |
| Goldens in invariant 3 | Modified | One regeneration |
| `docs/audit/{README,query,rules,findings-schema,how-it-works}.md`, `.zazz/architecture/sca-design.md`, 13.09 change log, series index | Modified | User contract, including §4.1 |

## 4. Contract

- **Section.** Rows per project, runtime, environment and context, with the fields above.
  Declarations are collapsed per row. The 30-row rule applies.
  Saved findings must have safe display text and target-relative declaration files. Every
  declaration reference must belong to the row's project, runtime, environment and context.
- **Assessment marker.**
  - It is `replayed` when manifest `lifecycle_replayed_by` is present (naming `ingest --raw` or
    `enrich`), else `fresh`. It is never inferred from timestamps.
  - The marker remains visible when invalid digest inputs prevent regenerating the digest.
  - It is shown with `assessed_at`, the schedule identity and its age.
  - When a companion exists, its `candidate_assessed_at` and schedule are shown beside them
    (rule B1).
- **First screen.** At most 4 lines, after the run conditions and the 18A block:
  - the worst status per runtime, with counts;
  - the assessment marker;
  - availability statements: "recommendations not requested", "recommendation provider failed",
    "recommendation provider skipped" (lead, 2026-12-13), "package freshness not requested",
    "lifecycle not recorded (older bundle)".
- **`summary.md`.** The same block, then the rows needing attention (`eol`, `ending` or
  `unknown`) in summary order, at most 10: affected root, runtime, environment and context,
  status with its reasons, end dates with precision and suggested line, and (lead, 2026-12-13)
  the conflict mark, the first declaration source by location, the evaluation runtime with the
  first blocker, and the missing evidence. The rest are counted
  with a pointer to `audit query runtime`. Block and rows collapse to the block's one line, rows
  dropped, after the evidence block collapses. The report's first screen is unchanged.
- **Categories.** Separate labels for runtime maintenance, package deprecation, abandoned
  packages and advisories.
- **Query.**
  - `audit query runtime [--bundle DIR] [--project DIR] [--runtime node|python|php]
    [--environment NAME] [--declarations]` prints JSON lines in summary order.
  - An unknown project exits 2 with `unknown_project`.
  - `audit query schema runtime-evidence` prints the schema.
  - There is no `--scope`, because lifecycle does not depend on scope (19B AC 4). The bundle
    scope is printed in the header line instead.
  - Validation reports one result per file, including semantic findings and schedule checks.
    An older lifecycle
    algorithm can keep its saved derivation when its raw and findings objects agree on the
    algorithm, schedule identity and assessment instant.
- **Comparison.** A runtime-only difference yields no clear, transition or remediation status.

### 4.1 Audit documentation

`docs/audit/README.md` and `docs/audit/how-it-works.md` gain, each in the section that owns it:

- **Comparison.** `audit compare --format evidence|html`, `--parent` for the intermediate
  bundle of a chain, and `--advisory ID` or `--library NAME[@ECOSYSTEM]` for one advisory's or
  library's tracking (`audit/cli/compare.go:41-46`).
- **Runtime lifecycle.** A section on `findings.runtimes`: sources, environments, contexts,
  statuses, `current_basis`, conflicts and the availability statements; `audit query
  runtime` and its filters; schedule identity (`id` and SHA-256) and age, and the 90-day stale
  limit.
- **Saved capture.** The inline `runtime_schedules` and `runtime_lifecycle` objects in
  `raw/run.json`, and why no raw file is added (plan decisions 16 and 17).
- **Measured releases.** `--runtime-evidence FILE` for Node, Python and PHP, its record shape,
  and `--php-runtime-evidence` as an alias (19B §4.6).
- **Evaluator migration.** After an evaluator bump, a saved bundle is refused until it is
  migrated offline: `audit ingest --raw <bundle>/raw --reevaluate --out <new folder>`. The new
  folder holds the reevaluated companion; the original stays unchanged (plan decision 22).
- **What the Agent consumes.** The Agent reads `findings.runtimes`, the companion's runtime
  baseline and plan (`basis`, `prerequisite`, `observed[]`, `current_basis`), and copies only the
  bound files it recognizes. The copier rule: Audit never writes a `{path, sha256}` pair whose
  path starts with `raw/` outside bound file references. Link to
  [the Agent guide](../../../docs/agent/how-it-works.md) rather than restating Agent behavior.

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
   - `--remediation-facts --offline` (skipped provider; lead, 2026-12-13);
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
   `TestSavedRuntimeFindingsRequireSafeDisplayText` and
   `TestSavedRuntimeFindingsVerifyDeclarationOwnership` exercise regeneration from saved bundles.
6. **Query, validation, comparison (A8).**
   - Filters return the keyed rows.
   - A swapped inline `runtime_lifecycle` or `runtime_schedules` object in `raw/run.json` fails
     `audit query validate` with exit 3.
   - Two bundles of one lock with different schedules and times compare with zero clears and
     zero transitions.

   Tests: `TestQueryRuntime`, `TestCompareRuntimeOnlyChange`,
   `TestQueryValidateReadsFindingsRuntimeReferences`, `TestOlderQueryLifecycleChecksIdentity`
   and `TestReportPreservesReplayMarkerWhenScheduleFails`.
7. **Inspection.** The rendered reports for `runtime/multi`, `python-eol-plan` and
   `php-conflict` are inspected, and excerpts are logged.
8. **Documentation (§4.1).** Every item in §4.1 is present in `docs/audit` and checked at
   review. The documented migration command, run on a copy of
   `audit/testdata/recommendations/legacy10`, writes an evaluator-11 bundle into the new folder
   and leaves the source bytes unchanged. Test: `TestReevaluateMigrationIntoNewFolder`.

TDD entry: `TestReportRuntimeZeroPackages/php`.

Halt on either of these:

- a byte change in evidence or comparison outputs;
- a first screen over budget.

## Implementation prompt (shared)

```text
Implement .zazz/specifications/audit/19-runtime-lifecycle-plan.md and slices 19a to 19g in order,
on the Audit 19 branch based on stage in the checkout the lead assigns. Read
AGENTS.md, the orientation sections you need, spec-driven, the owner spec 19-runtime-lifecycle.md,
the plan and the slice in full. Verify pwd, branch, status and worktree list before editing;
verify git user zazzcode and the gh profile before committing. Record each slice's base commit in
.zazz/ephemeral/audit-19-runtime-lifecycle-run.md and compare bytes against it. Commits that
regenerate report, summary, compare or query goldens wait until Audit 18 is complete. Use only
offline fixtures, the committed pinned schedule sources, local responses and a controlled clock;
no live audit, network fetch or paid call. Land 19G part 1 with 19D. Run go test ./agent/...
-count=1 in every slice's gates. Follow each TDD sequence; log red/green checks, golden
diffs and deviations. Run spec, correctness and standards reviews one at a time with fresh
reviewers. Pass an explicit model to every subagent, begin each description with its model, and
report an agent/role/model table. Keep the PR in draft, based on stage; never
merge.
```

## Change log

- 2026-12-13. Sharded review SF-3 and SF-4. §4 checks saved report inputs for local paths
  and requires declaration ownership to match the row. Report-command tests cover both
  failures and valid inherited declarations.

- 2026-12-13. Sharded review SF-1, SF-2 and SF-5. §4 keeps semantic validation active
  for saved findings and cross-checks the identity of older lifecycle evidence. The report
  preserves its replay marker when digest regeneration fails. AC 6 covers these cases.

- 2026-12-12. Owner direction (plan decision 18): §4.1 lists the Audit documentation the slice
  adds (comparison flags, runtime lifecycle, inline capture, measured releases, evaluator
  migration, what the Agent consumes and the copier rule), with AC 8. The implementation prompt
  covers 19G and the full Agent test gate.
- 2026-12-12. Implementation (opus). Names, interpretations and files outside §3's table:
  - **Names.** The code's names are kept: `audit query schema runtime-evidence` prints
    `zazzles.audit.runtime-observation.v1.schema.json`; the assessment marker reads `fresh` or
    `replayed` by `ingest_raw` or `enrich`, the manifest values; statuses are the
    `findings.runtimes` terms `eol`, `ending`, `unknown`, `supported`. The category data
    attributes are `runtime-maintenance`, `package-deprecation`, `abandoned-package` and
    `advisory`. The first-screen block's assessment line also states the schedule's age and, past
    90 days, that it is stale.
  - **Recommendation provider failed** is stated when the companion's candidate report records
    `metadata_unavailable` as an unknown, no-candidate or project reason. **Lifecycle not
    recorded** is stated when `findings.runtimes` is absent.
  - **Digest condition.** Only a project with at least one runtime declaration and no runtime
    baseline (or a disabled-platform baseline the digest leaves out) gets the condition, worded
    `` `node` lifecycle `eol` (worst of 5 rows), suggested `24`; no runtime baseline. ``. A
    project whose rows hold no declaration (`no_declaration`) gets none, so the compare fixtures,
    which declare no runtime, keep their digest bytes and side IDs (invariant 2).
  - **Halt, digest condition for projects without copies.** A project whose copies were not
    computed (Composer, pinned Python) gets no digest condition. Giving it one moved
    `audit/testdata/compare/golden/composer-record-clear.jsonl` (`before_id`, `after_id` and
    `comparison_id` only, because the side ID hashes `run.json`, which binds `digest.md`), a
    comparison byte change §5 halts on. The report and `summary.md` state these projects' rows.
    Owner decision needed: accept the compare golden move, or keep the condition to projects
    with copies.
  - **Query.** `audit query runtime` derives the rows again from `raw/run.json` before it prints
    them, and `audit query validate` adds an `invalid` `raw/run.json` line with reason
    `runtime_lifecycle_mismatch` (exit 3) only when they do not reproduce `findings.runtimes`, so
    valid bundles' validate output is unchanged. A saved object of another lifecycle algorithm is
    not derived again, as replay requires `--reevaluate` for it.
  - **Companion view.** The in-memory `CandidateRuntimeSummary` (`json:"-"` on findings) gains
    `ScheduleSHA256`, `CurrentBasis` and `Blockers` so the section renders the evaluation runtime
    and blockers from the companion; no file gains a field.
  - **Files outside §3's table.** `audit/internal/model/{runtimes,findings,remediation}.go`
    (status rank and tallies shared with derivation, the manifest context the views read, the
    companion view fields); `audit/internal/lifecycle/derive.go` (uses the shared status rank,
    no output change); `audit/cli/{recommendation_report,report,manifest}.go` (pass the
    companion baseline and manifest context to the views); tests
    `audit/internal/report/{runtimes_test,evidence_test}.go`, `audit/cli/runtime_report_test.go`
    and `audit/cli/{enrich,image_os_acceptance,python,release_age_replay}_test.go`, whose replay
    comparisons now ignore the `replayed` marker a replay correctly shows.
  - **Golden bytes.** Named: `vuln-nextjs.report.html`, `vuln-nextjs.summary.md`,
    `monorepo.summary.md`, `vuln-nextjs.enriched.{report.html,summary.md}` and the
    `vuln-nextjs` digest condition. Consequential: `golden/vuln-nextjs.run.json` changes only in
    `digest.sha256`, because the manifest binds `digest.md`. `findings.json`, `evidence.json`,
    comparison and query goldens are unchanged.
  - **Halt, first-screen budget.** The `runtime/multi` fixture (three projects, a workspace
    member table, 15 lifecycle rows, no action row) ends Left open at 13,186 bytes against the
    fixed 11,000; at the slice base it already ended at 12,113, so the overrun predates 19F,
    which adds 1,073 bytes (the 4-line block and three digest conditions). Every other measured
    report fits: `eol-node` 10,929 of 11,000, `php-conflict` 10,112 of 11,000, the
    two-controller fixture 15,578 of 20,800 and the `vuln-nextjs` golden 16,291 of 19,400 (was
    15,577). `TestRuntimeReportDisclosureAndCaps` checks those three bundles. Owner decision
    needed: a per-project allowance in `FirstScreenFixed` or an exemption for multi-project
    zero-row reports.
- Lead, 2026-12-12. Decision on the first-screen halt (PR #148 review): a per-project
  allowance. `report.FirstScreenBudget(rows, lines, projects)` adds `FirstScreenPerProject`
  for each project beyond the first, set to the existing per-line allowance of 1,400 bytes. The
  measured cost of a further project is 1,079 bytes on `runtime/multi` (its run conditions
  entry, release age line, workspace member rows and lifecycle condition), so `runtime/multi`
  ends `Left open` at 13,086 bytes against 13,800, and every single-project budget, including
  the two-controller fixture's 20,800, is unchanged. The test helper counts projects from the
  run conditions' `Project` entries. `TestRuntimeReportDisclosureAndCaps` checks `runtime/multi`
  beside `eol-node`, `php-conflict` and the two-controller fixture (red with a zero allowance).
  Recorded in the 13.09 change log and `audit/internal/report/budget.go`.
- Lead, 2026-12-12. Decision on the halt "digest condition for projects without copies" (PR
  #148 review): the compare golden move is accepted. A project whose copies were not computed
  (Composer, pinned Python) and that has runtime declarations and no runtime baseline gets the
  digest condition after its "copies not computed" clause; a project with a baseline gets none,
  as before. `audit/testdata/compare/golden/composer-record-clear.jsonl` was regenerated: only
  `before_id`, `after_id` and `comparison_id` moved, and `TestCompareGoldensModuloSideIDs`
  passes against the pre-19 copy. `TestRuntimeLifecycleParity` now requires the condition on
  `eol-php`, `eol-python` and `multi`'s `services/api` (red before the change).
- Lead, 2026-12-12. Decisions on the 19F review (PR #148):
  - **19F-P1, older algorithm.** A saved `runtime_lifecycle` of another algorithm is excused
    from derivation in `audit query validate` and `audit query runtime` only when
    `findings.runtimes.algorithm` names the same algorithm; otherwise both exit 3, as
    `ingest --raw` refuses it. This replaces the implementation entry's "not derived again".
    `audit report` does not derive the rows, so it has no such path. Test: `TestQueryRuntime`
    "tampered object naming another algorithm" (red before the fix) and "genuine older
    algorithm".
  - **19F-P2, provider failed.** Every candidate reason a failed registry lookup records,
    `metadata_unavailable` and `metadata_timeout`, gives "recommendation provider failed".
    `metadata_limit` (the run's limits), `metadata_missing` (offline) and
    `metadata_incomplete` (an incomplete answer) do not. This replaces the implementation
    entry's `metadata_unavailable` only. Test: `TestReportRuntimeAvailability` "timed-out
    provider" (red before the fix).
  - **Open question, `summary.md` rows.** `summary.md` keeps its first-screen block and lists
    below it up to 10 rows needing attention (`eol`, `ending`, `unknown`) in summary order, with
    affected root, runtime, environment and context, status with reasons, end dates and the
    suggested line; the rest are counted with a pointer to `audit query runtime`. They collapse
    with the block. §0 and §4 are amended. Golden: `monorepo.summary.md` gains its three
    `unknown` rows; no other golden moves. Tests: `TestRuntimeLifecycleParity`
    (`checkSummaryRows`), `TestRuntimeReportDisclosureAndCaps` "summary rows needing attention"
    and `TestSummaryRuntimeAttentionRows`, each red with the list removed.
  - **19F-P7.** The `.zazz/architecture/sca-design.md` section is committed with the current
    behavior, including the digest condition for projects without copies and the summary rows.
- 2026-12-12. Review fixes (opus) for 19F-P3 to P6 and 19F-S1 to S4: the parity test also runs
  `runtime/bindings` and `runtime/python-unbound` and is split into its three checks; the
  report section and the query share `RuntimeContext.Assessment`, `Runtimes.DeclarationsByID`
  and `CandidateOverview.RuntimeBaseline`; `RuntimeStatusRank` derives from
  `RuntimeStatuses`; `docs/audit` states which commands derive the lifecycle again, every
  `current_basis` value with each runtime's binding, and the format the compare lookup flags
  need. `audit/internal/model/runtimes_test.go` is a new file outside §3's table.
- Lead, 2026-12-13. Decisions on full review 1, spec conformance (PR #148). They supersede the
  19F decisions above where they differ:
  - **FR1-P1, digest baseline for projects without copies.** Every project with a runtime
    baseline (Node, PHP, Python) gets its runtime clause in `digest.md`, in the terms of a project
    with copies: runtime, current release and status, images, and the line the targets assume.
    A Composer or pinned Python project whose copies were not computed gets it after its "copies
    not computed" clause. This supersedes "a project with a baseline gets none" in the
    decision on the halt "digest condition for projects without copies". A project without a
    baseline keeps the lifecycle condition as before. `TestRuntimeLifecycleParity` runs
    `eol-php` and `eol-python` with `--remediation-facts --offline` and requires the baseline
    wording for every project with a baseline (red before the fix on `eol-php facts`,
    `eol-python facts`, `php-conflict`, `python-eol-plan`, `python-markers` and
    `python-unbound`). Golden: `audit/testdata/agent-intake/python-eol-plan/digest.md` gains
    the clause and its `raw/run.json` the new `digest.sha256`; no compare golden moves.
  - **FR1-P2, skipped provider.** "recommendation provider skipped" is a fifth availability
    statement, distinct from "failed": a candidate assessment that records `metadata_missing`
    (an offline run, or a replay whose saved inputs hold no answer) or `metadata_limit` (a
    lookup the run's limits stopped, or a re-evaluation answered from inputs that lack the
    package). Both statements appear when both apply. `metadata_incomplete` is neither, and
    `metadata_expired` is accepted in saved inputs but no code records it. This amends 19F-P2,
    which named these reasons only as "not provider failures". Test:
    `TestReportRuntimeAvailability` "offline provider" (`node-ordering --offline`, red before
    the fix). No golden moves.
  - **FR1-P4, `summary.md` rows.** Owner Decision 4's text view is `summary.md`. Each row
    needing attention adds the conflict mark, the first declaration source by file, line and
    field (the declared text stays in the report and the query, so hostile markup never
    reaches `summary.md`), the evaluation runtime with the first blocker or "no blockers" when a
    baseline exists, else "not evaluated", and the row's limits as missing evidence. The
    10-row cap, the collapse and the first-screen budgets are unchanged. This supersedes the
    subset in the 19F-P3 open-question decision. Tests: `TestSummaryRuntimeAttentionRows`,
    `TestRuntimeLifecycleParity` (`checkSummaryRows`), both red before the fix, and
    `TestRuntimeReportDisclosureAndCaps`. Golden: `monorepo.summary.md`'s three rows gain
    "not evaluated; missing `deployment_unobserved`".
  - **Awaiting owner decision.** FR1-P3 (Python extras binding, A5) and FR1-P5 (whether
    Audit's recommended line clears locked minimums) are not implemented; the current
    fail-safe behavior is recorded in the plan change log.

### PR #148 report follow-up

- SR-3 and SF-8. Report and summary name blockers for the actual evaluated release and
  identify the line for projected Python blockers. File-only blockers use their location.
  Tests: `TestRuntimeReportExplainsEvaluatedBlockers`, `TestRuntimeReportLabelsProjectionBlockers`.
- SR-5 and SF-7. The minimum-version label applies to every runtime. The optional maintenance
  empty state links to the lifecycle evidence when the bundle records it. The pnpm HTML
  goldens gain the empty-state lifecycle link. Tests:
  `TestPythonMaintenanceMissingMinimumLabel`, `TestLifecycleOnlyMaintenanceDisclosure`.
- SF-6. Actions filters are shown when there are action rows. The empty Actions view preserves
  the first-screen runtime timestamps, schedule identity and byte budget for facts and hostile
  captures. Test: `TestRuntimeFirstScreenWithoutActionsFitsBudget`.

- SF-9. The copier documentation limits the lifecycle guarantee to inline fields and
  describes both target-relative lockfile exceptions defined in 19G §4.5.
- SF-10 and SF-11. Digest parity selects the project's directory and ecosystem and checks
  its own condition, including disabled platforms and mixed bundles. Query and migration
  controls live in `runtime_query_test.go`. Tests: `TestRuntimeLifecycleParity`,
  `TestQueryRuntime`, `TestReevaluateMigrationIntoNewFolder`.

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

A slice is done when its ACs are recorded, its golden diffs are logged, the plan's gates
(including `go test ./agent/... -count=1`) are green and the docs are updated.
