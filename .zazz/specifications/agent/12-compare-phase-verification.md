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
2. **Phase objective.** Each change phase carries a `bounded` objective file beside its document
   (`plan/phases/<nn>-objective.json`). Its targets are the copies and advisories the phase's
   ledger lines say it clears, as baseline copy or record IDs with advisory keys, read from the
   baseline audit with `audit query`. A phase that clears nothing (removal of an unused package
   with no advisories, a test phase) has no objective and says so.
3. **Phase effect check.** `## Verify` runs `audit compare --before <previous audit> --after
   <this phase's audit> --objective <phase objective> --format summary`. The previous audit is
   the executed audit of the phase before, or the baseline for the first change phase. The
   phase passes the check when `objective_result.result` is `met_in_compared_state` and
   `regressions` is 0. It quotes `status`, the objective result, the cleared, remaining and new
   counts, and each `before_predicate_clears` reason. Rows are fetched with `--row ID` only to
   explain a failure.
4. **Holds.** `open` stops the phase like a stale result (a), (b) or (c). `inconclusive`, or a
   met result whose summary carries an undecided row (`ambiguous_lineage`,
   `ambiguous_replacement`, `binding_conflict`, `environment_unobserved`, `severity_unknown`,
   `detector_version_changed`, `prerelease_successor`, `predicate_changed`,
   `feed_omission_same_version`, `binding_unbound`), marks the phase `Not verified: <reason>`
   and is reported to the Lead with the row IDs. Neither is ever counted as cleared.
5. **Reproduction check.** The copy-set check against the dry run's `copies.txt` stays, under
   that name, as the stale test (b). It no longer supports any `Clears` claim.
6. **Phase claims.** `Audit result after this phase` states the comparison's cleared and
   remaining counts and its comparison ID, not digest differences. A `+before_predicate` clear is
   labelled as the weaker live-feed basis.
7. **Final verification.** The final phase runs two comparisons of the baseline audit with the
   final audit, one per objective (`audit compare` takes one): a `bounded` objective of every
   ledger line the plan says it clears, which must be met, and a `threshold` objective with
   `severity_floor` `high` and scope `all`. The threshold is met unless the plan leaves a critical
   or high copy open with a named route ([severity rule](../../../agent/assets/skills/zazzles-dependency-remediation/process/03-plan.md));
   then it is `open`, and its remaining rows must be exactly those left-open lines. Left-open
   moderate and low lines appear as remaining with their stated reason.
   The package manager's own audit remains the cross-check of a clean result.
8. **Without Audit.** Contract §8's hand comparison is replaced. Without the `audit` command a
   phase's effect is `Not verified: audit compare unavailable`, the native audit output is saved
   as evidence, and the run cannot claim a clear.
9. **Member lockfile.** When the baseline's limits name a member lockfile that is not audited,
   the plan has a ledger line for it with one disposition: a phase that removes the stale member
   lockfile (when the owner's lockfile covers the member), or `left open` with the reason. It is
   never silent.
10. **Reading cost.** The planner and executor read the summary first. The phase document quotes
    the comparison ID and row IDs, never inlined rows.

## Scope

| Files | Change |
| --- | --- |
| `L/guides/phase-writing.md` | Rules 2–6 and 10; "The audit comparison and what stale means" splits into the effect check and the reproduction check |
| `L/process/03-plan.md` | Rules 1, 7 and 9 in Run, Dry run, Final verification and the sign-off checklist |
| `L/templates/plan-phase.md`, `L/templates/plan.md` | Effect-check row, objective file, comparison-context line in `## Run` |
| `L/guides/audit-digest.md`, `L/ecosystems/{npm,pnpm,python,composer}.md` | The capture flag and the resolver and runtime each declaration names |
| `L/scripts/plan-lint.sh` | New checks `effect-check` (each change phase with ledger clears names its objective and a compare command) and `context-flag` (every audit command in the plan passes `--comparison-context`); `copies-check` keeps its reproduction role |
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
6. (plan-lint `effect-check` with a mutation) A change phase with ledger clears and no objective
   fails lint; a phase that clears nothing passes with its stated reason.
7. (`TestMemberLockfileLedgerLine`) The plan process requires a ledger line for an unaudited member
   lockfile limit.
8. (`TestNoHandComparison`) Contract §8 and the installed assets contain no hand comparison of
   advisory IDs; without Audit the effect is `Not verified`.
9. (Real-CLI check, `ZAZZLES_AUDIT_BIN` set, else skip with the reason recorded) The example's
   objective and context files are accepted by the built `audit` binary: a self-compare of a
   saved Audit fixture bundle under the example's objective shape exits 0 and is not met, and
   the zazz-board baseline-to-phase01 bundles from the Audit 15 validation give
   `met_in_compared_state` for a bounded objective naming eleven of the copies phase01 cleared.

## Test strategy

Offline Go tests over the installed assets and the plan example, plan-lint mutations, and a
real-CLI check against saved bundles. Gates: changed-Go formatting, `go vet ./agent/...`,
`go test -race ./agent/... -count=1`, `go run ./tools/mdlint -all agent/assets`, diff Markdown lint,
installer tests. No live registry, no application run, no paid call.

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

## Implementation and review change log

2026-12-10 — Drafted. Ordered below Agent 11 because both edit the same installed skill files.
