# Audit 19G — Agent integration

Size: large. Part 1 (§4.2) ships with 19D. Part 2 depends on 19B–19F.

## 0. Capability

The remediation Agent consumes Audit 19 evidence for planning. Audit 19 exists to cut
remediation planning time: earlier runs spent 69–79% of their clock time on planning and review,
much of it deciding by hand which runtime move is required and which package fixes depend on it.
With this slice the Agent's own intake and coverage read that decision from Audit:

- the lifecycle rows of `findings.runtimes` on every bundle, with or without a companion;
- the runtime action first, actions linked to it by `prerequisite` as `dependent`, and every
  other action as `independent`, so only dependent PRs stack on the runtime layer;
- a runtime layer state that uses `current_basis` and measured releases to decide whether the
  layer is a runtime upgrade, a floor edit, or needs a measurement first (handoff D9);
- offline recovery of a bundle from an older evaluator.

The skill references and `docs/agent` teach the same procedure. The Agent changes only how it
consumes Audit output (plan decision 18).

## 1. Required reading

- Plan decisions 16–22; owner spec "Starting points and boundaries" and A11.
- 19B §4.3, §4.6 and §4.7; 19D §4.1, §4.4 and §4.5; 19E §4.1–§4.3; 19F §4.1.
- `agent/internal/intake/{recommendations,capture,associations,binding,intake,source_diagnostic}.go`
  and `recommendations_test.go` (bundle and `fixtureRequest` patterns).
- `agent/internal/comparison/snapshot_manifest.go` (allowlist copier; no change expected).
- `agent/assets/remediate/references/{runtimes,recommendations,dependencies}.md`;
  `agent/install/{runtime_guidance_test,recommendation_guidance_test}.go`.
- [Agent 03 audit intake](../agent/framework-rebuild/03-audit-intake.md);
  `docs/agent/{README,how-it-works,running-a-remediation}.md`.
- `audit/cli/ingest.go:83-125` and `490-510` (raw replay and the evaluator gate);
  `audit/cli/compare.go:36-50` (`--parent`, `--format`, `--advisory`, `--library`).

## 2. Invariants

1. Intake issues no registry or network request, runs no target code and never modifies a
   capture. A reevaluated replay is written only to intake's private temporary folder, used
   only to verify detector evidence, and discarded.
2. Lifecycle rows, layers and the runtime layer state never change qualification, coverage,
   associations, the signed objective or the comparison receipt. They are planning evidence.
3. Fail closed. An unknown `basis`, a `prerequisite` that names no action in the same plan, or a
   `basis: projected` action without a `prerequisite` gives reason `plan_prerequisite_invalid`,
   status `partial`, and every non-runtime action of that plan `dependent`.
4. `recommendations_available` keeps its meaning. A `dependent` action is a planning hold on
   that action, not a recommendation gap.
5. **Named output changes.** `inspect.coverage[].recommendation_evidence` and
   `coverage.projects[].recommendation_evidence` gain `lifecycle`, `runtime_layer`, and inside
   `recommendations[]` `eligibility` and `runtime_option`, and inside `plan` `conflicts`,
   `excluded` and per-action `basis`, `prerequisite` and `layer`. Reasons gain
   `candidate_evaluator_outdated:<version>`, `candidate_evaluator_newer:<version>`,
   `plan_prerequisite_invalid` and
   `lifecycle_replay_mismatch`; recovery gains `reevaluate_copy`. A baseline limit
   `recommended_below_locked_minimum` is copied into `reasons`, so the row reads `partial` with
   `review_gaps`; it is a planning decision, so on its own it keeps `recommendations_available`
   true and `--require-recommendations` exits 0. Nothing else in Agent output moves.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `agent/internal/intake/recommendations.go` | Modified | Kept fields, layers, runtime layer state, reasons, recovery (§4.2–§4.4) |
| `agent/internal/intake/capture.go` | Modified | Decode and replay-check `findings.runtimes`; evaluator fallback replay; `gatherRefs` skips target-relative locks (§4.1, §4.4, §4.5) |
| `agent/internal/intake/lifecycle.go`, `lifecycle_test.go` | New | Lifecycle rows per project, runtime layer state, integration tests |
| `agent/internal/intake/capture_test.go` | New | Copier tests |
| `audit/cli/agent_intake_bundles_test.go`, `audit/testdata/agent-intake/{python-eol-plan,node-ordering,node-floor,node-floor-observed}/**` | New | Bundles produced by Audit 19 code, kept current (§6) |
| `agent/assets/remediate/references/{runtimes,recommendations,dependencies}.md` | Modified | Procedure (§4.6) |
| `agent/install/{runtime_guidance_test,recommendation_guidance_test}.go` | Modified | Guidance assertions |
| `docs/agent/{README,how-it-works,running-a-remediation}.md` | Modified | User contract |
| `.zazz/specifications/agent/framework-rebuild/03-audit-intake.md` | Modified | Change-log entry |

Out of scope: the controller, signed journey, comparison, CI, publication and outcome code;
`agent/internal/comparison` (inline lifecycle objects travel inside `raw/run.json`, which it
already copies); Scan; host workflows; target files; access grants; any Audit evaluator change.

## 4. Contract

### 4.1 Lifecycle rows on every bundle

- The intake `findings` type decodes `runtimes`. The offline replay check compares the saved
  and replayed `runtimes` (compact JSON) as it compares `projects`; a difference fails intake
  with `lifecycle_replay_mismatch`.
- `recommendation_evidence.lifecycle` holds the `findings.runtimes.summary` rows whose
  `project` and `ecosystem` match the project, in summary order, whatever the project's
  recommendation evidence status, including `missing` and `unsupported`. The rows keep 19B's
  closed row statuses (`supported`, `ending`, `eol`, `unknown`). A pre-19 bundle has none.
- `runtime_evidence_missing` is added only when both the companion's `runtime` and the
  project's lifecycle rows are absent.

### 4.2 Plan fields and layers (part 1; ships with 19D)

The moved-evaluation rule lands in part 2 with AC 4, because its fixture comes from 19E: when
`evaluated` differs from `current`, layers still follow Audit's `prerequisite` links only (plan
decision 21). An action Audit admits on the current line stays `independent` even though its
baseline was evaluated on the moved runtime.


- Kept from the companion, never recomputed: plan action `basis` and `prerequisite`;
  recommendation `eligibility` and `runtime_option`; plan `conflicts` and `excluded`.
- Each plan action gets `layer`:
  - `runtime` for the `runtime-upgrade` action;
  - `dependent` for an action with a `prerequisite` (Python projections from 19D; Node and
    Composer actions from 19E §4.4; plan decision 21);
  - `independent` otherwise.
- A `dependent` action is conditional on the runtime layer and never eligible now. It stays a
  planning hold until the runtime layer is verified (§4.3). An `independent` action is planned
  on the base revision and is never stacked on the runtime layer.

### 4.3 Runtime layer state (part 2; handoff D9)

`recommendation_evidence.runtime_layer` is `{state, basis, observed}`, where `basis` and
`observed` copy the baseline's `current_basis` and `observed[]`. An absent `current_basis` (an
older companion) counts as `unbound`.

| `state` | When | Planning meaning |
| --- | --- | --- |
| `required` | A runtime move exists and `current_basis` is `exact` or `line`, or an `observed[]` release is `eol` or `ending`. Without a companion baseline: a lifecycle row governed by an exact or line declaration, or an `observed:*` row, is `eol` or `ending`. In every case: a lifecycle row of any environment governed by an exact or line declaration is `eol`. | Upgrade the runtime to the maintained line first; dependent PRs stack on it. |
| `floor_only` | A runtime move exists, `current_basis` is `floor`, and `observed[]` is not empty with every release `supported`. | The runtime layer edits the stale floor only; the measured release verifies it. |
| `unverified` | A runtime move exists and `current_basis` is `floor` or `unbound` with no `observed[]`. Without a companion baseline: only floor-governed or `unknown` lifecycle rows are `eol`, `ending` or `unknown`. | Measure the release before choosing between upgrade and floor edit; dependent actions stay held. |
| `none` | Otherwise. | Audit planned no runtime move and no exact or line pin is `eol`. The Agent still acts on any `eol` or `ending` row of another environment. |

A runtime move exists when the companion plan holds a `runtime-upgrade` action or the baseline's
`evaluated` is set and differs from `current`, as Audit's own move rule reads it. Zero findings
give Audit no plan, so the baseline alone carries the move. The rows-only `required` rule keeps
`ending` because it reads rows without Audit's move. With a baseline, an `ending` pin of another
environment does not raise the state on its own; the `none` guidance covers it.

For `required`, use Audit's target by default and use a viable fallback only for a recorded
reason. The companion baseline carries the target reason and the fallback's own impact.
`floor_only` still edits the stale floor. A `recommended_below_locked_minimum` limit in
`reasons` says a locked package needs a newer line than the maintained target. Resolve the
constraint and record the verified route. It makes the row `partial` with `review_gaps`
but never, on its own, a planning hold (§2 item 5).
[Adaptive runtime target contract](19h-adaptive-runtime-target.md#45-agent)

### 4.4 Older evaluator recovery (part 2; plan decision 22)

- Today an evaluator-11 build refuses `ingest --raw` of an evaluator-10 bundle
  (`audit/cli/ingest.go:500-509`), so intake fails before reporting recommendation evidence.
- When the plain replay fails and the saved manifest has `candidate_evaluation_version`,
  intake replays once more with `--reevaluate` into its private folder. If that succeeds and the
  replayed manifest's `reevaluated_from.candidate_evaluation_version` equals the saved version,
  detector evidence is verified from that replay as usual; otherwise the original error stands.
- Every project with a companion assessment then reports status `missing`, reason
  `candidate_evaluator_outdated:<saved version>` and recovery `reevaluate_copy`. The reevaluated
  companion is never read as recommendation evidence.
- A bundle from a newer evaluator than this build's is verified the same way, but its projects
  report status `missing`, reason `candidate_evaluator_newer:<saved version>` and recovery
  `recapture` with a matching Audit build. Reevaluating would downgrade its evaluation, so
  `reevaluate_copy` never applies to it. A replay that names the saved evaluator as its own
  verifies nothing: the original error stands.
- Both fallback paths verify the replayed companion's detector projects against the saved
  projects, including installed copies, records and member attribution. Missing or differing
  detector projects hold the capture. Until intake can reproduce the candidate evaluator,
  `inspect.strategy` omits candidate assessments and keeps the verified detector evidence.
- `reevaluate_copy` means: copy the bundle privately, run
  `audit ingest --raw <copy>/raw --reevaluate --out <new private folder>`, re-pin the new
  manifest and findings, and rerun `inspect` or `coverage` on the new folder. It needs no network
  or registry access. `enrich_copy` stays for `recommendations_not_collected` only.

### 4.5 Copier fix (part 2; plan decision 17)

`gatherRefs` skips the `lockfile` member of each project record and every entry of the
top-level `excluded_locks`. Both carry a target-relative `{path, sha256}`
(`zazzles.audit.run/v1` describes them as target-relative), so a target with a top-level `raw/`
directory made the copier look for a target file inside the bundle. Every other `{path, sha256}`
pair is still copied and pinned. This Agent-side fix is chosen over renaming the Audit key
because it is a few lines, covers saved bundles, and leaves `zazzles.audit.run/v1` and side IDs
unchanged.

### 4.6 Skill references and docs (part 2)

- `runtimes.md`: start the runtime check from `audit query runtime --bundle DIR` and
  `recommendation_evidence.lifecycle` and `runtime_layer`. Reread the live upstream sources only
  when the schedule is stale (limit `schedule_stale:<runtime>` or age over 90 days), a row is
  `unknown`, or a newer line exists than the schedule lists. Record a measured release as a
  `--runtime-evidence` record for the next authorized capture. Apply the §4.3 states.
- `dependencies.md`: put the `runtime` layer first; stack only `dependent` actions on it and
  hold them until it is verified; plan `independent` actions on the base. Reconcile a stacked
  layer with `audit compare --parent PARENT --format evidence` and one original advisory with
  `--advisory ID`.
- `recommendations.md`: read `basis`, `prerequisite`, `layer`, `eligibility`, `runtime_option`,
  plan `conflicts` and `excluded`, `current_basis`, `observed[]` and
  `recommended_below_locked_minimum`. Replace the `audit enrich` advice for an older evaluator
  with `reevaluate_copy`.
- `docs/agent`: the README links the runtime check; `how-it-works.md` "Check recommendation
  evidence" and "Compare and reconcile" describe lifecycle rows, layers, the runtime layer state,
  evaluator recovery and the compare flags; `running-a-remediation.md` "Check runtime support
  before selecting packages" maps the §4.3 states to next steps and "Require Audit
  recommendations" names `reevaluate_copy`.

## 5. Acceptance criteria

Every test runs the Agent's own intake (`Inspect`) or source coverage on a bundle produced by
Audit 19 code, offline, with refusing transports.

1. **Golden recommendations bundle (A11).** `audit/testdata/recommendations/bundle`, as
   regenerated by 19A–19E: coverage keeps `eligibility`, `runtime_option`, plan `conflicts` and
   `excluded` byte-equal (compact) to the companion; `lifecycle` rows are present; the
   `runtime-upgrade` action, when present, has `layer: runtime` and comes first. Test:
   `TestIntakeAudit19RecommendationsBundle`.
2. **Zero findings with an EOL runtime (A1, A11).** A bundle captured by `audit.Run` from
   `audit/testdata/runtime/eol-node` with the `fixtureRequest` harness, without
   `--remediation-facts`: `Inspect` qualifies as at the slice base; recommendation evidence is
   `missing` (`recommendations_not_collected`, `enrich_copy`) with `lifecycle` rows `eol`,
   `runtime_layer.state: required` (the `.nvmrc` exact row) and no `runtime_evidence_missing`.
   A pre-19 bundle in the same test has no `lifecycle` and keeps `runtime_evidence_missing`
   where the companion runtime is absent. Test: `TestIntakeZeroFindingsEOLRuntime`.
3. **Python projection (A4, A11; part 1).** `audit/testdata/agent-intake/python-eol-plan`: the
   plan starts with `runtime-upgrade` (`layer: runtime`); `zz-web` 2.0.0 has `basis: projected`,
   `prerequisite: runtime-upgrade` and `layer: dependent`; current actions are `independent`;
   `zz-tool` stays out of `plan.actions`. A copy with an unknown `basis` gives
   `plan_prerequisite_invalid` and every non-runtime action `dependent`. Test:
   `TestIntakePythonProjectionLayers`.
4. **Moved evaluation (part 2).** `audit/testdata/agent-intake/node-ordering` (`evaluated` set
   and different from `current`): every non-runtime action is `dependent`. A companion copy of
   the same plan without `evaluated` and without the `runtime-upgrade` action has every action
   `independent`. Test:
   `TestIntakeMovedEvaluationLayers`.
5. **Runtime layer state (D9).** One table:

   | Bundle | `state` |
   | --- | --- |
   | `node-floor` (engines floor, no record) | `unverified` |
   | `node-floor-observed` (`--runtime-evidence` 24.x `supported`) | `floor_only` |
   | `node-floor-observed` with a record 18.x `eol` | `required` |
   | `node-ordering` (`.nvmrc` 18.19.0) | `required` |
   | `python-eol-plan` (`.python-version` 3.9.18) | `required` |
   | A project on a supported line with no move | `none` |
   | `eol-node` captured with `--remediation-facts` (zero findings, no plan) | `required` |
   | The same without lifecycle rows (the baseline's move alone) | `required` |
   | `node-floor` without its `runtime-upgrade` action (the evaluated line moved) | `unverified` |
   | The supported line plus an exact `eol` row in another environment | `required` |
   | The supported line plus a floor `eol` or an exact `ending` row in another environment | `none` |

   `node-floor` keeps its runtime layer, records `every_maintained_line_excluded` in
   `reasons` and keeps `no_compatible_fallback` in the baseline. A locked minimum above every
   maintained line on its own remains a
   planning decision. Tests: `TestRuntimeLayerBasis`, `TestLockedMinimumIsAPlanningDecision`.
6. **Evaluator-10 recovery (A8, A11).** On a private copy of
   `audit/testdata/recommendations/legacy10`: intake succeeds with coverage as at the slice
   base; recommendation evidence is `missing` with `candidate_evaluator_outdated:10` and
   `reevaluate_copy`. After the test runs the documented `ingest --raw --reevaluate` into a new
   folder and re-pins it, intake reports `candidate_evaluation_version` 11 and status
   `available` or `partial`; the source copy's bytes are unchanged; no transport sees a request.
   The original legacy capture keeps its exact association keys and separate all-scope copy
   holds before and after migration. A fully bound capture keeps its keys and qualifies under
   either evaluator direction, with candidate details withheld from both Inspect outputs.
   Missing copy evidence fails the fallback replay check. Tests: `TestIntakeEvaluatorRecovery`,
   `TestInspectEvaluatorFallbackEvidence`, `TestInspectEvaluatorFallbackIncompleteDetectorEvidence`.
7. **Evidence rules.** A table over companion runtime present or absent and lifecycle rows
   present or absent: `runtime_evidence_missing` only when both are absent. A findings file whose
   `runtimes` differ from the replay, re-pinned, fails intake with `lifecycle_replay_mismatch`.
   Test: `TestRuntimeEvidenceMissingNeedsBothAbsent`.
8. **Copier (plan decision 17).** A bundle from a target whose npm project lives under a
   top-level `raw/` directory (`project.lockfile` `raw/package-lock.json`), with a workspace
   member lock excluded under `raw/`: intake succeeds and copies only bundle files; a missing
   bound `raw/` reference elsewhere still fails. A 19B bundle's inline `runtime_lifecycle` and
   `runtime_schedules` add no copied file. Test: `TestCopierIgnoresTargetRelativeLocks`.
9. **Guidance.** The installed references contain `audit query runtime`, the four layer states,
   `reevaluate_copy` with `ingest --raw --reevaluate`, `audit compare --parent` with
   `--format evidence`, and `--advisory`; no reference advises `audit enrich` for an older
   evaluator. Tests: `TestInstallRuntimeLifecycleGuidance`,
   `TestInstallRecommendationEvidenceGuidance`. A scope guard rejects advice to run
   independent strategies on the moved runtime. Test: `TestMovedRuntimeSelectionScope`.

## 6. Test strategy and TDD entry

- Bundles that need fake detectors or local registry responses (`python-eol-plan`,
  `node-ordering`, `node-floor`, `node-floor-observed`) are written by the Audit harness into
  `audit/testdata/agent-intake/` with `-update`; `TestAgentIntakeBundlesCurrent` in `audit/cli`
  regenerates them and asserts byte equality, so Agent tests always read current Audit output.
  `eol-node` is captured in the Agent test itself, as `recommendations_test.go` does today.
- AC 5 and AC 7 are tables. Fail-closed cases are cases inside AC 3 rather than separate tests.
- Agent fixture captures use a fixed UTC assessment time. Test: `TestAuditCaptureUsesFixedClock`.
- First failing test: `TestIntakePythonProjectionLayers` (part 1), then
  `TestIntakeZeroFindingsEOLRuntime` (part 2).

Sequence:

1. Part 1 with 19D: kept fields, `layer`, fail-closed rule; AC 3.
2. Lifecycle rows, the replay check and the moved-evaluation rule; AC 1, 2, 4, 7.
3. Runtime layer state; AC 5.
4. Evaluator fallback; AC 6.
5. Copier; AC 8.
6. References, install tests and docs; AC 9; Agent 03 change log.

Gates: the plan's gates, plus `go test -race ./agent/internal/intake/... -count=1` and
`go vet ./agent/...`.

## 7. Halt conditions

Qualification, coverage, associations or a signed journey test changes; a needed change falls
in the controller, comparison, Scan or an Audit evaluator; intake would need network access or
would read a reevaluated companion as recommendation evidence; 19D's projected actions would be
pushed before part 1 is green.

## 8. Change log

- 2026-12-13. Sharded review SA-4 and SA-5. The fixture clock is fixed in §6 and the
  installed guidance check in AC 9 treats `dependent` as a whole word.

- 2026-12-13. Sharded review SA-1–SA-3 and SA-6. §4.4 checks saved and replayed detector
  projects, and withholds candidate payloads in both Inspect views for a different evaluator.
  AC 6 checks keys and both scope outcomes for qualified and incomplete captures; evaluator
  recovery tests live in `evaluator_fallback_test.go`.

- 2026-12-12. Created on the owner's direction to integrate Audit 19 into the `agent` module in
  this worktree (plan decision 18), with the lead's decisions 17 and 19–22 and the D9
  floor-versus-pin resolution.
- 2026-12-12. 19B review question 1: §4.1's "every status, including `missing` and
  `unsupported`" means every `recommendation_evidence.status` (`agent/internal/intake/recommendations.go`
  sets `missing` and `unsupported` there), not a lifecycle row status. Lifecycle rows keep 19B's
  closed statuses; the wording now says so. Recorded in 19B §8.
- 2026-12-12. Part 1 landed with 19D. Intake also keeps a plan action's
  `prerequisite_reason`, which 19E writes beside `prerequisite`; §2 item 5 did not list it.
  `TestIntakePythonProjectionLayers` is in `lifecycle_test.go`, and the fail-closed cases (unknown
  `basis`, a `prerequisite` naming no action, a projected action without one) are its subtests.
- Lead, 2026-12-12. 19D and 19G part 1 review (PR #148), decision 4 (19D-P5): the
  `python-eol-plan` bundle now holds a current Python action (`zz-easy` 1.0.1, a fix whose
  release declares no `Requires-Python`) between `runtime-upgrade` and the projected `zz-web`.
  `TestIntakePythonProjectionLayers` asserts that order and that the current action is
  `independent` with no `basis` or `prerequisite`; the former loop over `actions[1:]` saw only
  the projected action. Mutation check: classing an action without a prerequisite `dependent`
  fails the test.
- 2026-12-13. Part 2 implementation (opus). Halt and deviations, with evidence:
  - **Halt, moved-evaluation rule.** §4.2 announces a moved-evaluation rule for AC 4 but states
    none, and a rule that makes every action `dependent` when `evaluated` differs from `current`
    contradicts 19E §4.4 and plan decision 21: on `node-floor` the evaluation moves to `24.x`,
    yet `zz-easy` is admitted on the current floor and has no `prerequisite`. No such rule is
    implemented; layers follow Audit's `prerequisite` only. `TestIntakeMovedEvaluationLayers`
    checks `node-ordering` (its one action links, so it is `dependent`), the copy without
    `evaluated` and the runtime action, whose links are removed too because a `prerequisite`
    naming no action fails closed (§2 item 3), and `node-floor` (`zz-easy` `independent`,
    `zz-hard` `dependent`). Lead, 2026-12-13: no blanket rule; §4.2 now states that layers follow `prerequisite` only.
  - Runtime layer cases the §4.3 table leaves to "otherwise" while a `runtime-upgrade` action
    exists (a floor whose measured releases include `unknown`; `unbound` with only supported
    measurements) are `unverified`, not `none`, because the plan still holds a runtime move.
  - "Without a companion plan" means no companion assessment was read (recommendations not
    collected, unsupported, or an outdated evaluator) or the assessment has no runtime baseline.
    A baseline without a move gives `none`. Rows of the `audit_tool` environment (the detector's
    interpreter) are never read for the state.
  - The baseline limit `recommended_below_locked_minimum` is copied from `runtime.limits` into
    `reasons`, so such a project reads `partial` with `review_gaps`.
  - AC 7 replay check. Since 19F, `audit query validate` derives the rows again and refuses a
    changed `findings.runtimes` first (`runtime_lifecycle_mismatch`, exit 3); intake names that
    refusal `lifecycle_replay_mismatch`. The comparison after `ingest --raw` stays as a second
    check; no test reaches it past validation.
  - AC 6 trigger. The evaluator refusal exits 3 and writes no findings, so the fallback runs when
    the plain replay exits outside 0, 1 and 3 or writes no `findings.json`. It is accepted only
    when `reevaluated_from.candidate_evaluation_version` equals the saved version and the
    replay's own evaluator differs.
  - AC 5. "`node-floor-observed` with a record 18.x `eol`" edits the loaded companion's
    `observed[]` in memory rather than adding a fourth bundle. "A project on a supported line
    with no move" is captured in the test with the Agent harness: `eol-node` with `.nvmrc`
    24.11.1 and `--remediation-facts --offline`.
  - AC 2 pre-19 case. No saved pre-19 bundle with a current-evaluator companion exists. The test
    removes `runtime_lifecycle`, `runtime_schedules` and `findings.runtimes` from the captured
    bundle and re-pins it: Audit replays it with no rows and intake reports none and state
    `none`. `runtime_evidence_missing` belongs to collected assessments, so its
    companion-runtime-absent case is in AC 7's table.
  - AC 8. The target's excluded member lock leaves project coverage incomplete, so the capture
    exits 3; intake still loads it.
  - Files outside §3's table: `agent/internal/intake/intake_test.go` (the fake npm and capture
    helpers move out of `fixtureRequest` for reuse), `agent/assets/remediate/SKILL.md` and
    `references/{stack,strategy}.md` (the runtime layer and compare flags where the skill orders
    work).
- Lead, 2026-12-13. 19G review (PR #148), 19G-P1 and 19G-P5: the runtime layer state is
  `required` whenever the plan holds a `runtime-upgrade` action, the baseline's `evaluated`
  differs from `current`, or a lifecycle row of any environment bound by an exact or line
  declaration is `eol`, whether or not Audit wrote a plan. This replaces the part 2 reading that
  a baseline without a `runtime-upgrade` action gives `none`: zero findings give Audit no plan,
  so the collected `eol-node` capture read `none` beside its exact `eol` rows. An `ending` pin
  raises the state only on the rows-only path, which §4.3 already names; with a baseline the
  `none` guidance tells the Agent to act on it. The guides' and `docs/agent` `none` rows now
  say so. `TestRuntimeLayerBasis` gains the five AC 5 rows above; mutations that drop the
  evaluated-line move or the pinned-`eol` rule each fail it.
- Lead, 2026-12-13. 19G review, 19G-P2: `recommended_below_locked_minimum` stays visible as
  `partial` with `review_gaps`, but it is a planning decision, not missing evidence. A row whose
  only reason is that limit on a computed assessment keeps `recommendations_available` true, so
  `--require-recommendations` does not exit 2 on it alone; §2 item 5 names the change. The guides
  tell the Agent to choose the smallest maintained line that meets the locked minimum with at
  least 12 months of support, test it and record the choice, with no recapture.
  `TestLockedMinimumIsAPlanningDecision` (intake) and `TestStrictCheckPassesLockedMinimum`
  (`inspect --require-recommendations` exit code) capture `eol-node` with a locked package that
  needs Node 26; both failed before the change (exit 2). The exit-code test runs the command
  from the external test package `strict_check_test.go`, through `export_test.go`.
- Lead, 2026-12-13. 19G review, 19G-P3: a bundle from a newer candidate evaluator than the
  Agent's Audit build reports `candidate_evaluator_newer:<version>` with recovery `recapture`
  (with a matching Audit build), never `candidate_evaluator_outdated` and `reevaluate_copy`,
  which would downgrade the evaluation. §2 item 5 and §4.4 name it. `TestIntakeNewerEvaluator`
  re-pins `node-floor` as evaluator 12; it read `candidate_evaluator_outdated:12` with
  `reevaluate_copy` before the change. Its second case changes the companion under the same
  evaluator and requires intake to fail; it kills the mutant that drops the same-evaluator
  guard, which survived before.
- Lead, 2026-12-13. 19G review, 19G-P4 and 19G-P6: package selection on the new runtime applies
  to `dependent` actions only; `independent` actions are selected on the base (plan decision 21).
  `dependencies.md` step 2, `runtimes.md` "Verify and report", `recommendations.md` "Capture and
  bind" and "Check the evaluated runtime", and `strategy.md` ("both trials of dependent
  strategies") say so. `TestInstallRuntimeLifecycleGuidance` now fails on any installed sentence
  that selects or trials packages on the new, upgraded or verified runtime or a new base
  without naming dependent actions; it flags all four references at the previous text.
- 2026-12-13. 19G review, 19G-S1: AC 6's "no transport sees a request" check replaced
  `http.DefaultTransport` with a non-`*http.Transport`, so Audit's registry client, which clones
  the default transport, would panic and its advisory client never used it; the counter could
  not fail. `TestIntakeEvaluatorRecovery` now clones the default transport with a dialer that
  refuses and counts every connection. A mutation that fetches through a clone of the default
  transport during the reevaluated replay fails it with "1 network requests". Audit's advisory
  client builds its own transport and stays outside this check; `--reevaluate` runs no advisory
  lookup.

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
