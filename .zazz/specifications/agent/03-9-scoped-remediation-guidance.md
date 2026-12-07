# Remediation Framework 03.9 — Scoped execution guidance

**Drafted:** 2026-12-07. **Review shape:** one draft stacked on [PR #83](https://github.com/zazzcode/zazzles/pull/83).

## Capability

Continue authorized dependency work when an unrelated prerequisite is blocked. Choose the PR base
from the item's tested prerequisites and preserve the exact evidence for each candidate.

## Scope

Update the installed planning, execution and review guidance under `agent/assets/skills/` and the
focused asset test. Extend [the fixture planning contract](03-8-fail-closed-fixture-planning.md)
with item-specific gates and nested executable evidence. Keep existing authorization, install
policies and required checks. Audit implementation and target application changes are outside
this layer.

## Acceptance

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A held baseline or migration check blocks the relevant dependent work. An authorized item can continue after its required checks pass on a supported start. | Asset check and blocked fixture scenario. |
| AC2 | Independent items may share a lockfile. Stack a PR when its verification needs an unmerged prerequisite. Regenerate and verify a lockfile when its base changes. | Asset check and PR topology scenarios. |
| AC3 | Record the actual candidate base, solver, effective release policy, and changed paths and consumers. Check runtime requirements across the changed closure. Preserve affected paths that move. | Asset check and review of scope, runtime and audit examples. |
| AC4 | Checks that need a nested program bind its effective executable, supported platform and result. Preserve separate evidence for a stand-in and the real fixture or service. | Asset check and wrapper scenario. |
| AC5 | Installed files, planning budgets and Markdown checks pass on the stacked head. | Agent and installer suite, asset Markdown lint and committed layer checks. |

## Verification scenarios

- A service-backed suite cannot reset its fixture. A development watcher passes start, restart
  and stop with its actual CLI and a benign child. Keep the service-backed item held and continue
  the authorized watcher item on its existing runtime.
- Two dependency refreshes share a lockfile and each passes on the integration base. Open
  independent drafts and regenerate the later lock on its new base. A change verified using an
  unmerged fixture branch uses that branch as its base.
- A parent upgrade's preview selects a child with a higher engine requirement. Hold the affected
  route if the child excludes a required runtime. If an advisory moves to a new path, keep the new
  copy open and record its owner.
- A runner invokes a nested package manager from an unexpected path. Record the resolved tool and
  runtime, and hold the check until the approved invocation can be verified. A synthetic exit test
  establishes status handling. A real reset also needs its own state evidence.

## Execution and review

Run the asset contract test on the rebased parent, then on the changed guidance. Review the workflow,
templates and playbooks together so each scope and status rule has one owner. Verify the full
Agent and installer suites and Markdown before publishing the child against the verified parent.
Recheck dependent evidence if the parent changes.
