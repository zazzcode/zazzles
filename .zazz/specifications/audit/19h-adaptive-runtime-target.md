# Audit 19H — Adaptive runtime target

Size: medium. Depends on 19A–19G. Owner decision, 2026-12-13 (owner spec Decision 2, plan
decision 23). It replaces the move-target rule "the smallest compatible forward move with at
least twelve months of remaining security support" for Node.js, Python and PHP.

## 0. Capability

- Every runtime baseline names a **target**: the newest maintained line that every locked
  package admits. A locked package's minimum (`engines.node >=26`) is met by the target, so
  `recommended_below_locked_minimum` remains only when no maintained line admits it.
- The target **steps down** only when it is blocked, and says why: an upper bound or exclusion
  removes the line (Node.js, PHP), or the Python projection on the newest line has blockers that a
  lower maintained line avoids.
- A baseline names a **fallback** when one qualifies: the smallest compatible line with at
  least twelve months of security support, with its own impact.
- Reports, `summary.md`, the digest, `audit query runtime` and the Agent's intake carry the
  target, its reason and the fallback in the same terms. The Agent goes to the target by default
  and uses the fallback only for a recorded reason.

## 1. Required reading

- Owner spec Decision 2; plan decisions 11, 20 and 21; 19A §4.1–4.4; 19D §4.3–4.4; 19E §4.3–4.4;
  19F §4; 19G §4.3 and §4.6.
- `audit/internal/freshness/runtime_schedule.go` (`Recommend`, `lineStatus`),
  `runtime_snapshot.go`, `runtime_snapshot_generate.go`; `audit/cli/recommendation_runtime.go`
  (`buildBaseline`, `nodeBaseline`, `phpBaseline`), `recommendation_runtime_evidence.go`
  (`impactLines`, `lineImpact`, `finishImpact`), `recommendation_python_projection.go`
  (`projectPython`); `audit/internal/lifecycle/derive.go` (`Suggested`).
- `agent/internal/intake/{lifecycle,recommendations}.go`; `agent/assets/remediate/references/
  {runtimes,recommendations,strategy}.md`; `docs/agent/running-a-remediation.md`.

## 2. Invariants

1. **When the evaluation moves is unchanged** (plan decision 11): a bound runtime that is
   end-of-life or ending, or an unbound one, is evaluated on the target; a supported runtime stays
   and its target is reported. Binding, `current_basis`, eligibility rules, action order and the
   19E §4.4 link rule are unchanged; links and the Python projection use the target line.
2. Never a downgrade, never a line below the current one, never a prerelease or unreleased line,
   never a Node.js Current-only line. `floor_only` behavior is unchanged.
3. **Bounded.** Node.js and PHP admission is a local lock read on each maintained line (at most
   the snapshot's maintained lines, four or fewer today). Python evaluates at most three projected
   lines per project, within the existing candidate lookup budget.
4. **Replay.** A bundle replays on its own saved snapshot. A snapshot without Node.js LTS
   starts (the legacy snapshot and any snapshot saved before 19H) cannot name an LTS line; its
   newly evaluated Node.js target is the fallback with reason `stepped_down:lts_unrecorded`.
   Plain replay verifies older rows and companions against their historical derivation on
   their own snapshot. Explicit reevaluation and enrichment verify the saved lifecycle before
   publishing adaptive rows and targets. Enrichment uses the original lifecycle assessment
   time and snapshot for the rows and its own new assessment time for the companion. A
   subsequent plain ingest reproduces those rows even when there is no `advisory_evidence`.
   Saved snapshots and the legacy snapshot keep their bytes, because
   `lts_start` is omitted when absent. Pre-19
   bundles are unchanged. The evaluator stays 11 and the lifecycle algorithm `audit-lifecycle-1`,
   both unreleased.
5. **Named byte changes.**
   - `runtime-schedules.json`: Node.js lines gain `lts_start`; its SHA-256 and every bundle that
     saves it change. The snapshot `id` and `retrieved` stay: the pinned sources are the same.
   - Companion baseline: `recommended` is the target; new `recommended_reason` and `fallback`;
     impact rows on the target line whenever it is set, on each line the target stepped over, and
     the fallback's own rows in `fallback.impact`; new limits (§4.4).
   - `findings.runtimes` rows: `suggested` is the row's target; new `suggested_reason`, `fallback`
     and `fallback_end`.
   - Digest `runtime` record and clauses, report section, `summary.md` rows and `audit query
     runtime` add the reason and the fallback. Runtime query, HTML and summary views also show
     when a recorded Python fallback projection has blockers or uncertainty.
   - Goldens and bundles whose recommended line, plan, digest or ordering base follow from the
     new target are regenerated once.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/freshness/{runtime_schedule,runtime_snapshot,runtime_snapshot_generate}.go`, `runtime-schedules.json`, `testdata/schedule-sources/{node-schedule-facts,sources}.json` | Modified | `lts_start`; the target and fallback policy (`Choose`) |
| `audit/testdata/runtime/schedules/{harness,replacement}.json` | Modified | `lts_start` copied (contributing step 5) |
| `audit/cli/recommendation_runtime.go`, `recommendation_runtime_evidence.go`, `recommendation_python_projection.go` | Modified | Target, step-down, fallback, bounded projections |
| `audit/cli/enrich.go` | Modified | Consistent adaptive derivation on enrichment |
| `audit/internal/lifecycle/derive.go` | Modified | Row target and fallback |
| `audit/internal/facts/candidate_types.go`, `audit/internal/model/{runtimes,remediation}.go` | Modified | Fields |
| `audit/internal/digest/*`, `audit/internal/report/runtimes.go`, `audit/cli/{query_runtime,recommendation_report}.go` | Modified | Views |
| `audit/schema/*.json` and `docs/audit/schema/*` | Modified | Fields and descriptions |
| `agent/internal/intake/{lifecycle,recommendations}.go` and tests | Modified | Comments and tests; the runtime baseline is already kept as saved |
| `agent/assets/remediate/SKILL.md`, `references/{runtimes,recommendations,strategy,stack,dependencies}.md`, `agent/install/runtime_guidance_test.go` | Modified | The adaptive rule; the old text rejected |
| `docs/audit/{rules,README,how-it-works,findings-schema,query}.md`, `docs/agent/{how-it-works,running-a-remediation}.md`, `docs/contributing.md`, `README.md` | Modified | User contract |
| Owner spec, plan, and 19G runtime layer contract | Modified | Adaptive target and fallback decision |
| Runtime acceptance tests, hostile saved findings checks and historical replay controls | Modified | Verify target selection, fallback and replay |
| Goldens of invariant 5 | Modified | One regeneration |

## 4. Contract

### 4.1 Node.js LTS starts in the snapshot

`node-schedule-facts.json` transcribes `lts` from the pinned `schedule.json` for every line that
has one (4, 6, 8, …, 26 and the scheduled 27). The generator maps it to `lts_start`, a day, on
Node.js lines only. Validation: `lts_start` is a day on a Node.js line, not before `release` and
before `security_end` (`schedule_malformed_date`, `schedule_date_order`; `schedule_malformed` on
Python or PHP). It is omitted when absent, so the legacy snapshot and snapshots saved before 19H
keep their canonical bytes. The upstream comparison test also compares `lts`.

### 4.2 Maintained lines

A line is **maintained** at instant `at` when it is released (`release <= at`, so never a
prerelease or scheduled line) and not `eol` by the 19A status rule. For Node.js it must also be
LTS at `at` (`lts_start <= at`), so a Current-only line, odd or even, is never a target. Only
lines at or above the current line are considered.

### 4.3 Target, step-down and fallback

`Snapshot.Choose(runtime, current, at, admit)` returns the target, its reason, the lines it
stepped over, the fallback and limits. `admit(line)` reports, for the project's locked packages
only, whether an upper bound or exclusion removes the line (`excludes_line`) and whether a
minimum needs a newer line (`requires_newer`). The project's own range and its PHP platform pin
are what the move edits; they are listed as impact but never block the target.
For npm, editable ranges belong to the project root and its discovered workspace members.
A locked local dependency outside those members participates in admission. The saved root
`engines.node` declaration supplies npm and pnpm impact and replaces the npm root lock mirror
when both are available. The mirror is available as evidence when the declaration was unavailable.

- **Target.** The newest maintained line admitting every known locked requirement.
  `recommended_reason` is `newest_maintained` when this is the newest maintained line and
  `stepped_down:excludes_line` when newer lines are excluded. `impact[]` records why the
  newer lines were skipped. If every line has an exclusion, the newest is a diagnostic target
  with `every_maintained_line_excluded`. If a mixture of exclusions and minima leaves no
  compatible line and the newest is excluded, `no_compatible_maintained_line` explains why
  Audit kept the newest. A minimum above the target has its own limit below. When there is no
  maintained line at or above the current one, the target is absent with `no_maintained_line`.
  Node.js and PHP use the same prospective release representation as eligibility. The
  evaluation's blockers use the actual bound release when the project stays on it. Admission
  and the impact views reuse the same prospective rows for each line in one baseline.
- **Python step-down.** The 19D projection runs on the target. When it has blockers, Audit
  projects the next lower maintained line and the fallback, at most three distinct lines.
  The newest tried line without blockers becomes the target (`stepped_down:projection_blockers`).
  Each newer projected blocker adds `projection_blocked:<line>`. If every tried line is
  blocked, the newest stays the target with its blockers and the other tried lines retain
  their blocked limits. Maintained lines skipped between the second line and the fallback add
  `projection_lines_bounded`. Only the target's projection is in `projections[]`. A forward
  target or an unbound scenario can add a runtime action and projected plan actions. If the
  target is the same line as the bound runtime, Audit keeps the projection as evidence,
  records `no_forward_runtime_target` and keeps the current plan actions. Each assessment
  starts from the cached schedule choice. The result owns the projections and their limits.
- **Fallback.** The smallest compatible maintained line with at least twelve months of
  security support. Its earliest unsupported instant is at or after `at` plus one year.
  Node.js and PHP check exclusions and minima. `fallback: {line, end, end_precision,
  impact[]}` includes its own impact. A Python fallback projected within the bound carries its
  `projection` even when it is also the target. A blocked fallback remains diagnostic evidence.
  The runtime query gives a recorded fallback projection's status, blocker count and any limits
  under `baseline.fallback.projection`. The report and summary show a separate warning when
  that projection has blockers or uncertain evidence.
  An absent fallback adds `no_line_with_twelve_months` when the support horizon cannot be met
  or `no_compatible_fallback` when locked requirements rule it out and the target's
  `recommended_below_locked_minimum` does not already explain the absence.
- **No LTS recorded.** On a snapshot without any Node.js `lts_start`, maintained lines are the
  released, non-eol lines. An adaptive Node.js evaluation uses the fallback as the target and
  records `stepped_down:lts_unrecorded`.
- `recommended_below_locked_minimum` comes from a locked `requires_newer` row on the target.
  The project-owned range or pin appears in impact where applicable and never sets this limit.
- `disabled` PHP stays unbound with no move. Its target and fallback are reported with impact.

### 4.4 Fields

Companion `runtime` (evaluator 11): `recommended` (target line, `24.x` form),
`recommended_eol`, `recommended_end_precision`, `recommended_reason`, `fallback` (above), and
limits `every_maintained_line_excluded`, `no_compatible_maintained_line`,
`no_maintained_line`, `no_forward_runtime_target`, `projection_blocked:<line>`, `projection_lines_bounded`,
`no_line_with_twelve_months`, `no_compatible_fallback` and `recommended_below_locked_minimum`.
The project manifest and PHP platform pin are shown in target and fallback impact where
applicable. Saved findings validation checks new display fields for unsafe paths and controls.
`findings.runtimes` rows: `suggested`, `suggested_end`, `suggested_reason`, `fallback`,
`fallback_end` from `Choose` without lock admission, on the row's governing line. The digest
`runtime` record gains `recommended_reason`, `fallback` and `fallback_eol`.

### 4.5 Agent

Intake keeps the companion runtime baseline as saved, so `recommended_reason` and `fallback`
reach the runtime layer's planner unchanged. The skill guides state one rule for all three
runtimes: go to the target by default and use a viable fallback only for a recorded reason
(the framework's supported runtime range, unrelated platform changes, a deployment constraint).
Hold dependent work on blocked lines and record why when selecting a line Audit did not name. The text "choose the smallest maintained line
that meets the minimum" is removed, and "latest Node.js LTS" reads as the Audit target.

## 5. Acceptance criteria

1. **Node.js LTS facts.** The snapshot lists `lts_start` for every Node.js LTS line and none
   elsewhere; validation rejects each malformed case; the legacy snapshot's bytes are unchanged.
   Test: `TestRuntimeScheduleNodeLTS` (and `TestRuntimeScheduleUpstreamSources` with
   `AUDIT_SCHEDULE_SOURCES`).
2. **Policy table.** `Choose` at fixed instants: Node.js 2026-12-12 → 26 (`newest_maintained`),
   fallback 24; 2026-10-27 → 24; 2025-11-01 (25 Current) → 24; 2027-05-01 (27 Current) → 26;
   2027-10-20 → 27; Python 2026-12-12 → 3.15, fallback 3.12; 2026-10-08 → 3.14; PHP 2026-12-12 →
   8.6, fallback 8.3; never below current; an excluded newest steps down; every line excluded;
   a minimum above every line; no maintained line; a legacy snapshot. Tests:
   `TestRuntimeTargetPolicy`, `TestRuntimeTargetNeverPrereleaseOrCurrent`.
3. **Node.js target and fallback.** `runtime/node-ordering` at 2026-12-12: `recommended` `26.x`,
   `newest_maintained`, evaluated `26.x`, fallback `24.x` until 2028-04-30; the plan starts with
   `runtime-upgrade` to `26.x`. Test: `TestRuntimeTargetNode`.
4. **Locked minimum.** A clone of `runtime/node-floor` lets `zz-legacy` admit Node.js 26 while
   still excluding 24. The locked `zz-modern` needs `>=26`. The target and fallback are `26.x`
   without `recommended_below_locked_minimum`. The untouched fixture excludes every maintained
   line and has no fallback. The clone with `zz-modern` needing `>=27` keeps the minimum limit,
   the `requires_newer` row on 26 and no fallback. Test:
   `TestRuntimeTargetMeetsLockedMinimum`.
5. **Upper bound.** `node-ordering` with a locked package `>=18 <26`: target `24.x`,
   `stepped_down:excludes_line`, its row on line 26, fallback `24.x`. A linked local
   dependency produces the same result, while a declared workspace member with that
   range is impact only. Tests: `TestRuntimeTargetStepsDown`, `TestRuntimeTargetLinkedNodeDependency`.
6. **Python.** `runtime/python-eol-plan`: target `3.15.x`, projection on 3.15, fallback `3.12.x`
   with its projection; a locked release capped `<3.15` gives `3.14.x`,
   `stepped_down:projection_blockers` and `projection_blocked:3.15`; capped `<3.12`, three lines
   are projected and the target stays `3.15.x` with its blockers. With a bound 3.16 near
   its end of support and no newer maintained line, the projection remains, the baseline
   explains the missing forward target and only current actions remain. Tests:
   `TestRuntimeTargetPythonStepDown`, `TestRuntimeTargetPythonSameLine`.
7. **PHP.** `runtime/php-conflict`: target `8.6.x`, fallback `8.3.x`; a locked package capped
   `<8.6` gives `8.5.x` and `stepped_down:excludes_line`. Test: `TestRuntimeTargetPHP`.
8. **Views.** On `node-ordering`, the report section, `summary.md`, the digest, `audit query
   runtime` and `findings.runtimes` show `26.x`, its reason and fallback `24.x`. Python
   fallback blocker and uncertainty evidence is visible separately in the query, report and
   summary. An unprojected fallback has no projection summary. Tests: `TestRuntimeTargetViews`,
   `TestRuntimeTargetFallbackProjectionViews`.
9. **Replay.** Frozen Node.js and Python bundles from before adaptive targeting replay with
   their saved companion and lifecycle rows. A newer capture on a snapshot without `lts_start`
   replays with its adaptive values. Reevaluation of a frozen Node.js bundle on its saved
   snapshot, or of an older bundle on the legacy snapshot, names
   `stepped_down:lts_unrecorded`. Frozen expired captures with an empty old target keep their
   saved values on plain replay. Reevaluation records `no_maintained_line`. An empty modern
   Node.js target during the last year of the final no-LTS line remains readable, while older
   PHP and Python short-horizon baselines keep their historical empty target. Rehashed altered
   companion evidence still fails. Tests: `TestRuntimeTargetReplay`,
   `TestRuntimeTargetReplayWithoutDestination` and `TestRuntimeTargetEmptyShape`.
   Offline enrichment of the frozen Node.js bundle publishes adaptive rows whose original
   schedule and lifecycle time are preserved. Plain ingest of that raw bundle reproduces
   the enriched rows even without advisory evidence. Test: `TestRuntimeTargetHistoricalEnrichReplay`.
10. **Agent.** Intake keeps `recommended_reason` and `fallback` on the regenerated bundles, and
    the install guidance tests require the new rule and reject the old text. Tests:
    `TestIntakeRuntimeTargetAndFallback`, `TestInstallRuntimeTargetGuidance`.
11. **Editable ranges.** The npm manifest supplies target and fallback impact with missing,
    matching or stale lock mirrors, and pnpm uses its captured manifest. The manifest's range
    supplies neither a locked minimum nor a step-down. Plain replay reproduces the impact
    rows. Test: `TestRuntimeTargetNodeManifestImpact`.
12. **Shared prospective impact.** The admission, target, step-down and fallback paths match
    each prospective release once. A bound release on the same line gets its own result.
    Test: `TestRuntimeTargetComputesImpactOnce`.

## 6. Test strategy and TDD entry

Each AC's named test is written first and fails before the code (red recorded in the run log;
a test that passes first is shown red by mutation). Variants edit a cloned fixture or serve an
edited registry response, as 19E does. Golden diffs are regenerated once with `-update`, and each
diff is described as the target, the fallback, or what follows from them (the evaluated line,
plan targets, eligibility on the new line, digests and side IDs). TDD entry:
`TestRuntimeTargetPolicy`.

## 7. Halt conditions

A genuine contradiction with the owner decision; a byte change §2 does not name; a change to
eligibility rules, Scan or the controller.

## 8. Change log

- 2026-12-13. Created from the owner's decision of 2026-12-13 (owner spec Decision 2, plan
  decision 23), which supersedes plan decision 20's line choice and the 19G decision that the
  Agent chooses the smallest maintained line meeting the locked minimum.
- 2026-12-13. Lead interpretation in §4.3 and AC 4. Node.js and PHP fallback selection
  checks exclusions as well as minima. The original fixture verifies the incompatible case,
  and its cloned variant isolates a satisfiable minimum. Python records blockers on a
  projected fallback. Only the target can add actions.
- 2026-12-13. Frozen bundle checks found that a canonical older snapshot alone could not retain
  its original rows and companion. Plain replay checks the complete historical derivation when
  no LTS dates and the older shape qualify. Reevaluation derives current results from saved inputs.
- 2026-12-13. [PR #159 runtime target review](https://github.com/zazzcode/zazzles/pull/159#issuecomment-7672977555)
  refined §2.4, §2.5 and §4.3–4.4. Local locked dependencies participate in admission, recorded
  project engines supply impact, and a same-line Python projection retains the current plan.
  Enrichment publishes replayable adaptive rows. Runtime views expose fallback projection
  blockers and uncertainty. ACs 5, 6, 8, 9, 11 and 12 verify these cases and shared per-line impact.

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
