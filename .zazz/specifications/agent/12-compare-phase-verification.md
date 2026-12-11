# Remediation Framework 12 — Verify phases with `audit compare`

**Drafted:** 2026-12-10, after Audit 15–17 made `audit compare` the measured way to prove a fix.
**Branch:** `agent-12-compare-verification`, on `audit-17-optional-peers`, below
`agent-11-native-candidate-planning`. **Size:** medium.

## Capability

Every executed dependency phase proves what it cleared and what it broke with `audit compare`, not
with a planner-made copy list. The phase's Verify compares the audit before the phase with the
audit after it under an objective naming the copies and advisories the phase claims, and the final
verification compares the starting audit with the result under the run's severity rule. A phase
passes only on a met objective with no regressions. Every undecided row is a hold that the phase
reports, never explains away. The dry-run copy list stays only as the reproduction check: it answers
"did execution reach the state the dry run reached?", and the comparison answers "did this state
fix what the plan says and break nothing?".

## Why

- **The current proof is a list difference.** The installed skills write `copies.txt` from
  `audit query deps` and `audit query dep`, and `compare.sh` checks set equality with the dry run.
  The phase's `rows cleared` and `copies open` claims are copied from digest differences
  ([08 I1](08-digest-first-phased-plans.md), `guides/phase-writing.md` "The audit comparison and
  what stale means", `process/03-plan.md` "Final verification phase"). Contract §8 still has the
  skill "compare advisory IDs and aliases by hand" when Audit is absent.
- **Audit 15 measured that approach.** On the paired fixtures, subtracting before and after sets
  gave 2 false clears and 1 missed clear; `audit compare` gave none. A list difference cannot see
  a fix that moved to another vulnerable copy, an advisory that vanished at an unchanged version
  (`feed_omission_same_version`), a removed copy that reappears under another parent
  (`ambiguous_replacement`), or a live-feed clear that rests on the weaker `+before_predicate`
  basis ([Audit 15](../audit/15-bundle-comparison.md), [query](../../../docs/audit/query.md#compare-two-saved-audits)).
- **Agent 11 does not cover it.** Agent 11 uses `audit compare` only inside its optional native
  candidate helper. Ordinary plans without the helper keep the list difference.
- **Member lockfiles.** Audit 16 reports a workspace member's own lockfile as an unaudited limit
  (zazz-board's `api/package-lock.json`). No installed rule turns that limit into plan work.

## Required reading

- [Series contract](contract.md) §8 and §11, [digest-first plan contract](08-digest-first-phased-plans.md#plan-output-contract),
  [plan review gate](09-plan-review-gate.md), [weaknesses in touched code](10-code-weaknesses-in-touched-code.md).
- Audit: [compare](../../../docs/audit/query.md#compare-two-saved-audits) (capture context,
  objective, output, exits), [Audit 15 public contract](../audit/15-bundle-comparison.md#public-contract),
  [Audit 16](../audit/16-member-lockfiles.md), [Audit 17](../audit/17-optional-peers.md).
- Standards: [agent skills](../../standards/agent-skills.md), [testing](../../standards/testing.md),
  [spec hygiene](../../standards/spec-hygiene.md).

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `R/` is
`agent/assets/skills/zazzles-remediation-plan-review/`.

## Rules the skills must carry

1. **Capture.** `## Run` writes one comparison-context declaration per run under
   `.zazzles/ephemeral/<run-id>/comparison-context.json`. It holds `lineage` (the run ID),
   `baseline_revision` (the starting commit), the expected project roots, the resolver and
   runtime the ecosystem guide names, and `evidence_origin` `public_registry` (or the private or
   frozen origin the run actually uses). Every audit the run takes passes
   `--comparison-context` with that file: the baseline, every dry-run audit and every executed
   phase audit. The declaration holds no secret; the skill writes no token, `.env` value or
   registry credential into it.
2. **Phase objective.** The approved plan fixes the set of target keys (dir, ecosystem, unit,
   ID and advisory) and the selected projects/members/scope. Resolve them from Audit evidence,
   retaining copy versus record precision. The serial, parallel and stacked executions each use
   the audit of their actual branch parent. Before the change, self-compare that saved parent
   to obtain its exact `before_id`; materialize the phase objective in attempt evidence from
   the reviewed objective beside the phase. Only the side ID can be rebound, after verifying
   the expected parent and target identities. Missing, ambiguous or changed keys require replan.
   Never mutate the reviewed plan or use a serial objective on a different cut without rebinding.
3. **Phase effect check.** Read the summary for the actual before/after pair with that bounded
   objective. Require a bound pair, complete deciding coverage, `met_in_compared_state`,
   zero `objective_result.regressions` and zero whole inconclusive advisory transitions.
   For a dependency change with no promised clears, state the reason, omit the objective, and
   compare descriptively: require complete status, bound evidence and zero whole new or
   inconclusive transitions. A tests-only phase promises no clear. Report whole copy and
   record counts separately from advisory transitions; a partial advisory fix may leave a
   unit affected. Cite the comparison ID and label `before_predicate_clears` as weaker.
4. **Holds.** Exit 0 means computed, not passed. Exits 2 and 3 stop on invalid request or
   evidence. An open phase objective or regression stops execution. Inconclusive verdicts,
   incomparable pairs, incomplete deciding coverage or *any* undecided row produce
   `Not verified: <reason>`. Examples include ambiguous_lineage, ambiguous_replacement,
   binding_conflict, environment_unobserved, severity_unknown, detector_version_changed,
   prerelease_successor, predicate_changed, feed_omission_same_version and binding_unbound.
   Preserve unrecognized reasons. Inspect summary first; example IDs are capped at eight.
   When necessary stream the same objective with `--format jsonl` for all affected IDs;
   use `--row` for selected detail. Quote run-level reasons when no row exists.
5. **Reproduction check.** The copy-set check against the dry run's `copies.txt` stays, under
   that name, as the stale test (b). It no longer supports any `Clears` claim.
6. **Phase claims.** `Audit result after this phase` states the comparison's cleared and
   remaining counts and its comparison ID, not digest differences. A `+before_predicate` clear is
   labelled as the weaker live-feed basis.
7. **Final verification.** The final phase runs two comparisons of the baseline audit with the
   final audit, one per nonempty objective (`audit compare` takes one): a `bounded` objective of every
   ledger line the plan says it clears, which must be met (omit it for zero targets), and a `threshold` objective with
   `severity_floor` `high`, every project and member, and scope `all`. The threshold is met unless the plan leaves a critical
   or high copy open with a named route ([severity rule](../../../agent/assets/skills/zazzles-dependency-remediation/process/03-plan.md));
   then it is `open`, and its qualifying high/critical affected units must match exactly those approved routes. Left-open
   moderate and low lines appear as remaining with their stated reason.
   The package manager's own audit remains the cross-check of a clean result.
8. **Without Audit.** Contract §8's hand comparison is replaced. Without the `audit` command a
   phase's effect is `Not verified: audit compare unavailable`, the native audit output is saved
   as evidence, and the run cannot claim a clear.
9. **Member lockfile.** When the baseline's limits name a member lockfile that is not audited,
   the plan has a ledger line for it with one disposition: a phase that removes the stale member
   lockfile (when the owner's lockfile covers the member), or `left open` with the reason. It is
   never silent.
10. **Reading cost.** The planner and executor read the summary first. On holds or approved deferrals, retrieve all deciding row IDs even when examples are truncated. The phase document quotes
    the comparison ID and row IDs, never inlined rows.

## Scope

| Files | Change |
| --- | --- |
| `L/guides/phase-writing.md` | Rules 2–6 and 10; "The audit comparison and what stale means" splits into the effect check and the reproduction check |
| `L/process/03-plan.md` | Rules 1, 7 and 9 in Run, Dry run, Final verification and the sign-off checklist |
| `L/templates/plan-phase.md`, `L/templates/plan.md` | Effect-check row, objective file, comparison-context line in `## Run` |
| Execution, verification, closeout and PR review guides/playbooks | Replace manual advisory matching and copy-set-only pass rules with the same effect check |
| `L/guides/audit-digest.md`, `L/ecosystems/{npm,pnpm,python,composer}.md` | The capture flag and resolver/runtime. Use the common guide for Python/Composer until Framework 11 adds its cards |
| `L/scripts/plan-lint.sh` | New checks `effect-check` (each change phase with ledger clears names its objective and a compare command) and `context-flag` (each capture invocation (including wrapped lines and multiple commands) passes `--comparison-context`); `copies-check` keeps its reproduction role |
| `R/SKILL.md` | The "Audit comparison" row checks effect objectives and hold handling |
| `agent/testdata/plan-example/**` | Objective files, context declaration, compare commands; harness keeps `copies.sh` and `compare.sh` as the reproduction check |
| `agent/{assets,plan_contract}_test.go` | Tests below |
| `.zazz/specifications/agent/contract.md` | §8 replaced by rules 3, 7 and 8 under the change rule |
| `docs/agent/running-a-remediation.md`, `agent/README.md`, `agent/VERSION` | The verification story and version bump |
| This spec, the series README row and change log | Contract and record |

Out of scope: Audit code (a defect found here goes to the lowest Audit branch as its own fix);
the native candidate helper (Agent 11); live application runs, delivery repositories and paid calls.

## Decisions

- **Keep the copy list for reproduction.** Set equality with the dry run is cheap and right for
  "same state"; only its use as proof of clears ends.
- **Holds, not verdict rules.** Every undecided reason Audit gives stops a claim; the skill adds
  no rule that would decide one.
- **Order below Agent 11.** Agent 11 edits the same skill files. Landing this smaller change first
  gives Agent 11 a compare-based base instead of a merge conflict.

## Acceptance criteria

1. (`TestPhaseEffectComparison`) `L/guides/phase-writing.md`, the template and the example phases
   carry the effect check with `--objective`, the met-and-zero-regressions pass rule and the
   comparison ID claim. No text derives `rows cleared` from digest differences.
2. (`TestComparisonHolds`) Every undecided reason named in rule 4 maps to `Not verified` with row
   IDs in the guide; none is listed as a clear.
3. (`TestCopySetIsTheDecidingComparison`, renamed `TestCopySetIsTheReproductionCheck`) The copy
   set is the stale test (b) only.
4. (`TestFinalVerificationComparison`, extended) The final phase compares baseline and final with
   the threshold-high and bounded objectives and cross-checks with the native audit.
5. (`TestCaptureContextEverywhere`, plan-lint `context-flag` with a mutation) Every audit command
   in the example plan passes `--comparison-context`; removing one fails lint.
6. (plan-lint `effect-check` with missing/wrong objective path mutations) A change phase with ledger clears and no objective
   fails lint; a phase that clears nothing passes with its stated reason.
7. (`TestMemberLockfileLedgerLine`) The plan process requires a ledger line for an unaudited member
   lockfile limit.
8. (`TestNoHandComparison`) Contract §8 and the installed assets contain no hand comparison of
   advisory IDs; without Audit the effect is `Not verified`.
9. (Real-CLI check, `ZAZZLES_AUDIT_BIN` set, else skip with the reason recorded) The example's
   capture declaration is accepted by an offline fixture audit, its bounded objective shape is
   accepted on the actual side and rejected on a different side, and self-compare is open with
   zero clears. Exercise a met objective with a regression and a feed-omission hold. Replay the
   saved Audit 16 zazz-board baseline/phase01 bundles (45→34) using eleven independently
   identified cleared copies; do not infer identities from subtraction. Record the precise
   missing saved inputs if the historical evidence cannot be replayed. Never synthesize an owner receipt.

## Test strategy

The resolved lockfile promotion check uses `audit compare --gate` over manifest-backed,
whole-workspace captures from the same executable and detector versions. Bind both captures to
one observed frozen feed and retain the detector receipts. Keep the approved objective separate
from the whole-workspace regression check. Exit 4 holds on missing evidence, open objectives, new
or undecided transitions, affected production reach expansion, or a changed unaudited bootstrap
lock document. Retain scope, copy and record identity on every report. Batching applies the
same gate to the whole pair and each child. New plan templates mark it as required so lint
catches a missing flag. Historical descriptive comparisons remain readable.

Record red before changing assets. Test target rebinding, hold and no-target paths, scope and
severity reconciliation, separately labelled copy/record/advisory counts, and missing/wrong
objective or capture flags through the installed plan lint. Use offline fake package managers
with the real Audit CLI. Format changed Go files only. Run vet, race tests (-count=1) and build
over ./agent/... and ./audit/..., mdlint over agent/assets and the diff from origin/stage's merge
base, plus installer and plan-lint tests. No live application run or paid call.

## Implementation prompt

```text
Implement only .zazz/specifications/agent/12-compare-phase-verification.md in the existing
remediation-agent-sca-mvp worktree, on branch agent-12-compare-verification (stacked on
audit-17-optional-peers). Load AGENTS.md, the orientation sections it routes to, spec-driven, doc-check
and the matched standards (agent skills, testing, spec hygiene). Verify path, branch, clean status and
worktree list first. Never create another checkout. Write the failing tests named in the acceptance
criteria first and record red; then edit the installed skills, the plan example, plan-lint and the
contract §8 under its change rule. Build the audit binary from this checkout for the real-CLI check
and pass it with ZAZZLES_AUDIT_BIN. Keep holds as holds: add no rule that decides an undecided row.
Run the gates in the test strategy, fill the acceptance record and change log, and keep the copy-set
reproduction check. No live registry, application run or paid call.
```

## Acceptance record

- AC1–4, 7–8: installed authoring, verification, review and closeout guidance, public contract
  and example checks exercised by the named Go tests. Five worked bounded phases and two final
  comparisons were replayed with synthetic npm states and offline detector output.
- AC5–6: the example passes plan-lint. Mutations remove or replace a capture declaration,
  introduce a second capture, remove or substitute a phase objective and remove a no-clear
  reason. Each fails with its own lint diagnostic.
- AC9: the built CLI accepts the example declaration and objective shape; self-compare stays
  open, the wrong parent exits 2, feed omission holds, and a met target with a new advisory
  has one regression. The saved zazz-board pair has 45 → 34 affected copies. An independent
  baseline-range and after-lockfile check identified eleven locations and 53 advisory targets.
  The bounded result is met with zero regressions and zero undecided transitions, on
  `before_predicate_clears`. Overall status is partial. Comparison ID:
  `x-0dd5ce5ef558adb945750b6d24362391b0b9897cb6a79ba9da8c3b1b65af5964`.

- Engineering gates passed with Go 1.27.3: changed-Go formatting, vet, build and the complete
  Agent and Audit race suite with fresh counts, both Markdown lints, installer and plan-lint
  tests. The CLI consumer tests ran with the built binary. No live application trial ran.

## Implementation and review change log

2026-12-10 — Drafted. Ordered below Agent 11 because both edit the same installed skill files.

2026-12-10 — Independent contract review resolved. Bound objectives to actual phase parents,
made global holds and threshold exceptions testable, identified the capture and replay evidence,
and extended scope to installed execution, verification and closeout instructions.

2026-12-10 — Implemented phase and final comparison evidence, updated series contract §8,
retained native and reproduction checks, and bumped the installed asset version to 0.2.0-dev.

2026-12-10 — Correctness review of PR #111 found seven gaps. The approved plan now pins
objective bytes, preconditions bind before writes, branch cuts have their own captures and
checks, and the example runs both native audit scopes. Lint checks exact phase paths and the
native-only fallback. The playbook records the concrete declaration used.

2026-12-10 — Standards review of PR #111 identified stale cut parents, retries reusing attempt
1, and braced shell substitutions bypassing capture lint. The example checks the approved cut,
allocates fresh attempts, records each successful parent and reuses its audit. Real harness
tests exercise a retry, a stale input and a met objective with a regression. Final and no-clear
phase checks now require their own comparisons.

## December 11 extension for large bounded objectives

The owner approved complete batching on the reviewed ledger for an executed phase, cut
or final comparison. Keep Audit's public limits. The installed skill provides a Python 3
standard-library verifier. The external inputs are the pinned Audit executable, the actual
saved pair, the full reviewed bounded objective and its approved SHA-256, the checked
parent side ID and a fresh evidence directory. The caller still verifies the branch parent,
preimages and identity against the approved dry run before rebinding. Rebind only the side ID.

1. Check the exact reviewed bytes, the 1 MiB input cap and unique target keys. Retain a
   descriptive self-comparison to check the parent, then a whole-pair descriptive summary.
   It must be bound with zero whole new and inconclusive transitions. Preserve partial
   scope and weaker live-feed evidence. Audit determines the deciding coverage for each
   targeted verdict. Reject incomparable or contradictory evidence.
2. Try the entire rebound objective first. Only exit 3 with the public reconciled-summary
   limit of 16,384 bytes permits splitting. Preserve the diagnostic. Bisect sorted targets
   deterministically and change only the target list. All other errors, a failing singleton
   or a non-met verdict hold the operation. Require the same sides, complete deciding
   coverage, zero regressions and every submitted key cleared with a public row ID.
3. Reconcile the exact disjoint union to the reviewed target set. Retain the original pin,
   rebound objective, whole summary, child objectives, full summaries and their digests and
   IDs. Keep whole counts once. Write the completion receipt only after all checks pass.
   Independent replay uses the reviewed inputs and the same binary in a new directory.
4. The final all-project high threshold, approved residual routes, standalone install models,
   native package manager cross-check, reproduction checks and actual branch verification
   remain mandatory under their existing rules. The helper accepts bounded objectives only.
5. Regression tests cover the recursive split, small fast path, wrong pin/parent/pair,
   missing or repeated targets, non-clear outcomes, regressions, whole new/inconclusive,
   unrelated limit failures and oversized singleton. The Board evidence includes 90, 74 and
   167 targets plus a small objective and the independent final controls.

Changes include the installed verifier, verification instructions, example invocation and
plan-lint recognition of the complete pinned bounded objective. No change to Audit.

### Batching acceptance record

The helper and plan lint both have recorded failing tests from before implementation.
The actual public CLI compared the saved Board phase objectives of 90 and 74 targets
in two parts each. The 167-target final used four parts of 41, 42, 42 and 42. Their
single whole-project summary reported 167 cleared advisory transitions, zero new and
zero inconclusive. The two-target control completed in one comparison. The first
executed serial parent and result reproduced the 90-target clear. Fresh live-feed
and discovery limitations are visible in their original summaries. These outcomes
describe the compared bundles; final application and native checks are separate.

The extension correctness review found that plan lint split quoted tool paths on
spaces. It now reads batch commands without evaluating shell input, accepts the
verified phase-00 helper variable, and preserves quoted absolute paths. Two positive
fixtures failed before the fix and each rejected a deliberate parser regression.

The standards review identified a false pass for single-quoted tool names and an optional
Python prerequisite in the Go lint tests. The linter now distinguishes expanding phase-00
variables from literal dollar-prefixed filenames. The negative cases failed before the
fix and killed both regressions independently. The compiled Go test skips the optional
batch suite when Python 3 is unavailable.
