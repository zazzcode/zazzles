# Remediation framework learnings

What the dependency remediation planning and execution pilots taught, for a session that changes
the framework's skills, playbooks or templates. Firmness: two npm targets (`vuln-nextjs`
and `cr0hn/vulnerable-node`), planner and reviewer on `gpt-6.2-astra`, rule edits on
`gpt-6.2-sol`. Both targets were read during development.

## Verdicts

- **Accepted: one frozen audit, regenerated plans and an independent reviewer per round.**
  Freezing the starting audit made every round's plan comparable. Sixteen rounds on
  vulnerable-node moved from 2 blocking findings to `ready`, with one rule per commit.
  [03-6 acceptance](../../specifications/agent/03-6-second-target-planner.md#final-acceptance).
- **Accepted: a separate read-only plan-review skill.** `zazzles-remediation-plan-review` gave
  reviewers a stable rubric from round 9 onward, and its findings traced to owning files.
- **Accepted: run the plan to test it.** The local trial found defects that no static review
  caught: npm cache variants across npm versions, credentials in container stdout, Docker Desktop
  not publishing from internal bridges, and parser settings rejecting a promised request shape.
- **Accepted: scale per-item checks to the change.** A two-entry Tier 1 lock refresh does not need
  the full stack and every check. Use the affected ordinary checks by default, and keep the broad
  baseline and the combined gates.
- **Accepted: Dependency Audit owns release-activity and maintenance classification.** The
  planner carries Audit's evidence forward and reports missing freshness as unknown.
- **Accepted: candidate recommendations come from the starting audit.** Run it with
  `--remediation-facts` so the plan can start from Audit's controller, exact targets, selectors and
  remaining copies, and verify them in a package-manager preview.
  [Evaluator 5 planning evidence](evaluator-five-planning.md) covers combined graph, release
  policy and bundled artifact holds.
- **Not accepted: rebasing a branch that contains a reconciliation merge.** A rebase flattens the
  merge and replays every resolved conflict against the new base. Merge the integration branch
  instead, so the earlier resolution is kept.

- **Plan-shape experiment (2026-12-07):** per-item work orders against the phased plan set, scored by lower-tier readers; nothing executed. [Record](plan-shape-experiment.md).
- **End-to-end test (2026-12-10):** NodeGoat and Juice Shop partial pass, vuln-nextjs on next 16 pass; every prediction held; every lint-clean first plan drew `revise`. Owner decisions on the plan review process, the next 16 comparison, scale and gaps by cause. [Record](end-to-end-2026-12-10.md).
- **Plan review gate validation, Part A (2026-12-10):** NodeGoat and Juice Shop planned and reviewed again under the gate; both `ready` in round 3 with no material finding accepted; round 1 material counts did not fall, the three mechanical kinds did not recur. [Record](plan-review-gate-validation-2026-12-10.md).

## Rules that needed the second target

The Next.js guidance held for selective planning reads, role separation, stable input pins,
serial starts, count units, preview labeling and test classification. Vulnerable-node needed
more precise rules for rebinding a real checkout, an executable baseline setup and cleanup,
packaged inventory, resumption on an alternate base, discriminating checks for each promised
surface and proof of absence from a successful enumeration.

## Not yet measured

- An execution trial on a pnpm workspace target (the vuln-nextjs execution handoff did not run).
- Plans that start from evaluator-version-2 Audit `recommendations`.
- Python and Composer targets.
