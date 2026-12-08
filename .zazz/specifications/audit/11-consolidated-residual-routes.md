# Audit 11 — Reconcile residual routes after consolidation

**Drafted:** 2026-12-07. **State:** draft for later implementation.

## 0. Capability

Calculate `plan.remaining` and its next steps against the aggregate graph projected from the
selected actions. Each actionable residual must describe the controller, selectors and current
release at the point after those actions have been applied.

## 1. Required reading

Review [Audit 10 decisions and evaluator 5 results](10-real-target-recommendations.md#decisions),
[recommendation rules](../../../docs/audit/rules.md#how-targets-are-chosen-on-real-graphs),
[testing standards](../../standards/testing.md) and [AGENTS.md](../../../AGENTS.md).
Trace `consolidatePlan` in `audit/internal/facts/recommendation_consolidate.go`,
`useAfterGraph` in `recommendation_after.go` and `addNextSteps` in `recommendation_next_steps.go`.

**Evidence.** In the December 7 NodeGoat-fixed run at evaluator 5, the consolidated plan selected
Express 4.22.0 and express-session 1.18.2. The remaining cookie route offered Express 4.21.1
and express-session 1.18.1 as executable next steps from the old versions. The same contradiction
appeared after byte-identical raw replay. The reusable regression is a residual reached by multiple
controllers whose selected moves change the residual's base.

## 2. Invariants

- Preserve the distinction between the individual recommendation graph and the consolidated graph.
- Consolidated output uses only captured evidence and bounded, deterministic search.
- Retain every originally affected location once in the consolidated covered or remaining set.
  Coverage needs aggregate evidence of clearance or removal. Projections still need a
  package-manager preview to establish the actual lockfile result.

## 3. Scope and review shape

Proposed standalone future Audit change to `stage`, reviewed independently from the release-age
draft. In scope are the consolidated graph and residual path in `audit/internal/facts/`, evaluator
registration and replay in `audit/cli/`, affected fixtures, and the corresponding rules/schema
documentation under `docs/audit/`. Preserve ranking and action selection policy, ecosystem
adapters, individual recommendation semantics and the read-only Audit boundary. A new resolver,
global plan optimization and target application edits are outside this deliverable.

## 4. Decisions

1. Reuse the selected actions and existing graph projection. A second selection pass would expand
   the problem and obscure whether the residual regression was fixed.
2. Re-evaluate all incoming routes to a shared copy. A single improved parent cannot prove a
   co-pinned copy clear. Use the existing resolution result where it accounts for all callers.
3. Where the aggregate projection cannot bind a location, selector or current release, retain a
   reason and hold the step. This avoids turning absent graph evidence into a downgrade, a removal,
   or permission to assume the old selectors.
4. Version this evaluation change using the next evaluator available when implementation starts.

## 5. Future implementation rules

Use the assigned checkout and repository toolchain. Start with the focused failing fixture.
Keep the change within the listed boundaries and capture the change in replay output. Surface
scope or contract changes to the Deliverable Owner before expanding work.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A remaining copy behind two changed controllers uses their projected versions and selectors. A target already applied or below the projected current version never appears as a runnable upgrade. A genuine higher candidate remains eligible when evidenced. | `TestConsolidatedResidualUsesSelectedGraph` |
| AC2 | A moved or merged copy retains its effective identity and every relevant incoming route. A copy still affected through another parent remains open. A coverage claim that the aggregate graph invalidates moves to remaining with evidence. | `TestConsolidatedResidualPreservesCoverage` |
| AC3 | Ambiguous identity, incomplete projection, conflicting actions or budget exhaustion that affects a copy yields a reason and no unproved step or clearance. Unaffected locations keep evidenced routes. | `TestConsolidatedResidualPreservesCoverage` |
| AC4 | Selected action ordering and individual recommendation steps remain stable. New current-version raw ingest reproduces the companion byte for byte. A bundle with a different evaluator is handled under the existing version policy. | `TestConsolidatedResidualUsesSelectedGraph`, `TestConsolidatedResidualRawReplay` |

## 7. Test strategy

Build compact synthetic package graphs with two controllers, a shared child and a distinct unaffected
route. Cover stale steps, a valid higher step, introduced or removed selectors, uncertain relocation,
a bounded search stop and deterministic ordering. Use invented dependency names in fixtures.
Check one supported non-npm adapter with a shared controller path. Exercise live and raw-ingest
branches with captured fixture inputs and network access disabled for replay.

## 8. TDD entry point and sequence

Start with the two-controller fixture in `TestConsolidatedResidualUsesSelectedGraph`. Keep selection
and post-selection projection distinct. Reconcile the original affected locations on the projected
graph, bind residual steps there, then update the evaluator provenance and consumer field descriptions.
Run `go test -count=1 ./audit/...`, `go vet ./audit/...` and the Audit build.

## 9. Definition of done

- [ ] AC1–AC4 pass and changed replay fixtures are explained.
- [ ] Audit tests, vet, build and applicable Markdown checks pass.
- [ ] The implementation diff and review evidence match the approved scope.

## 10. Open questions

No unresolved product choice in this draft. Implementation awaits owner assignment.

## 11. Run log protocol

On implementation, append fixture failures, verification commands and replay comparisons to the
assigned Audit run log under `.zazz/ephemeral/`.

## 12. Implementation prompt

After explicit authorization, implement the post-consolidation correction from this specification.
Use the synthetic regression first. Keep planning output deterministic and use NodeGoat only as
evidence for the pattern. Report coverage differences and the replay result.

## 13. Implementation and review change log

No implementation changes recorded.
