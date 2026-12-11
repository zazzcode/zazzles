# Remediation improvements

The December 11 regression round supplied the priorities and evidence for this series. The
round was interim when these contracts were written. Two lanes had completed independent
verification. Reconcile any additional observations against the relevant contract when the
other lanes finish. Keep the private handoff, raw evidence, and application candidates local.
Use synthetic cases to reproduce general behavior in the repository.

## Review order

All layers use the existing `remediation-agent-sca-mvp` worktree. The parent for each layer is the
head branch in the preceding row. Verify each differential against its immediate parent.
Implementation and its specification share one branch and one draft PR. The lead serializes
checkouts in the shared worktree and records an independent verification and review for each
implemented head. If a lower head changes, rebase and recheck the affected upper branches.
Name the model explicitly when starting every agent and record it beside the role and results.
Use the owner-approved model list. Fable is excluded for this series.

| Layer | Spec and acceptance focus | Head branch | Draft base |
| --- | --- | --- | --- |
| Gate | [Resolved lockfile gate](https://github.com/zazzcode/zazzles/pull/115) | `fix-vcx-remediation-gaps` | `stage` |
| 01 | [Resolved candidate retry](../13-resolved-candidate-retry.md). Keep approval, evidence and production thresholds distinct. | `agent-13-candidate-retry` | `fix-vcx-remediation-gaps` |
| 01a | [Frozen Audit loop profile](01a-audit-loop-profile.md) | `remediation-01a-audit-loop-profile` | `agent-13-candidate-retry` |
| 01b | [Measured solve loop](01b-solve-loop.md) | `remediation-01b-solve-loop` | `remediation-01a-audit-loop-profile` |
| 02 | [Audit evidence and Composer predicates](02-audit-evidence.md) | `remediation-02-audit-evidence` | `remediation-01b-solve-loop` |
| 03 | [Native request construction and qualification](03-frozen-candidate-inputs.md) | `remediation-03-frozen-candidate-inputs` | `remediation-02-audit-evidence` |
| 04 | [Composer and runtime verification guides](04-composer-ecosystem.md) | `remediation-04-composer-ecosystem` | `remediation-03-frozen-candidate-inputs` |
| 05 | [Phase verification, review and delivery](05-phase-delivery.md) | `remediation-05-phase-delivery` | `remediation-04-composer-ecosystem` |
| 06 | [Run recovery and deciding-check evidence](06-run-recovery.md) | `remediation-06-run-recovery` | `remediation-05-phase-delivery` |
| 07 | [CI outcomes and unattended install](07-ci-and-install.md) | `remediation-07-ci-and-install` | `remediation-06-run-recovery` |

## Coverage and ownership

| Interim gap group | Delivery |
| --- | --- |
| Composer counts, constraint expressions, override safety, abandoned packages, comparison limits, Audit PATH and provenance | 02 |
| Start Audit snapshot, local lock matching and same-source comparison receipts (A8) | 01a |
| Batch and bisect, tiered checks, measured review, residue and tactic ledger. Require failure propagation, deterministic replay and teardown (F1, F3, F5, E4) | 01b |
| Request creation, isolated trial evidence, runtime naming and Flex qualification | 03 |
| Composer recipes, npm manifest bytes and cross-architecture checks | 04 |
| Residual phase rehearsal, measured head review ordering, combined branch, plan grammar and publishing authority | 05 |
| Re-pin and resume, attribution, child cleanup, fixture failure propagation, empty checks and reproducible baselines | 06 |
| CI availability and trigger outcomes, feed drift, hosted/local equivalence and no-marker installation | 07 |

## Experiment evidence

Run vulnerable-node-fixed, then vuln-nextjs-fixed, then the paused NodeGoat-fixed main benchmark using its saved start Audit and baseline. Pair each against the December 11 evidence. Record elapsed time, clearance, deciding checks, false clears and stack depth. Repeat the main benchmark with the first ledger. Acceptance thresholds and handling of a paused baseline belong to [the loop contract](01b-solve-loop.md).

PR #113 supplies native planning. PR #115 supplies the whole-workspace promotion gate.
Explicit model visibility already shipped through PR #114. The series builds on those rules
and keeps application-specific details in evidence. This index records the review order.
Each specification defines the behavior, fixtures and gates for its own review unit.
