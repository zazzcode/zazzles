# Guardrails and pace

Read this before planning and again before each work item. It gathers the limits that hold in
every run, whatever the ecosystem, and says where the remediating agent is expected to use its
own judgment.

## Always

- Account for every finding and every installed copy. Nothing is dropped, and nothing is called
  fixed while an affected copy is installed.
- Capture the regression baseline before the first change and repeat applicable checks after
  each one. For a teaching scenario retirement, use the tracked exception and ordinary behavior
  checks in `playbooks/teaching-scenario-retirement.md`.
- Preview a dependency change on a disposable copy before it touches the working tree.
- Let the package manager write the lockfile, with install scripts, registry and release-age
  settings as the project has them.
- Keep roles apart: the Lead plans and coordinates, a separate agent implements, another reviews.
- Record what you did and why whenever you depart from a written step.

## Never without the committer's own answer

- Push, open or update a pull request. C5 and C6 are the committer's, per layer. Never merge.
- Add an override or resolution entry, patch a vendored package, or change install-script, registry or release-age policy.
- Change, skip, loosen or delete an unrelated test, assertion, timeout or retry. A reviewed
  retirement spec can replace its own insecurity-only check under `guides/run-authority.md`.
- Execute a major, a `0.x` minor, a runtime or service change, or an application code change when
  the objective holds breaking changes.
- Edit files a finding does not require, including documentation that describes a dependency. Files an approved item lists by path are in
  scope; approving the item at C2 and C3 is the committer's answer. The root `.gitignore` line for `.zazzles/ephemeral/` added at intake is the one exception.

## Use the audit's facts, spend effort on the application

Dependency Audit is deterministic, fast and costs nothing to rerun. The remediating agent is the
slowest and most expensive part of a run. Do each piece of work at the cheapest level that can do
it correctly.

**Take from the audit, after verifying a sample:** what is vulnerable and how severe, every
installed copy and the package the application controls, how each copy can be cleared, the first
release that clears it, which change clears several findings, the size of each change, declared
runtime and service versions, and the command the audit ran. Say in the plan which facts came from
the audit and what you sampled.

**Research only what the audit marks unknown or does not report.** For an older report without
these facts, compute them once, keep the output with the plan and reuse it.

**Spend your own effort on what only you can do:**

- Read the application: where each package is used, which breaking changes touch real call
  sites, which tests exercise them.
- Understand and capture the regression baseline, and judge whether it is enough.
- Decide grouping, order and pull request boundaries with the committer.
- Preview, apply, verify and re-audit each change, and recover when something fails.
- Report where the audit's facts and your observations disagree, with the evidence.

Use the verified audit and existing investigation results first. Reuse sufficient facts after
the intake cross-check. Before assigning more research, record the decision it will inform and the
missing, stale or conflicting field. Restrict lookups to that gap. Keep required baseline,
package-manager previews and before-and-after audits as separate verification evidence. Record any
evidence that changes an audit fact.

## Where judgment is expected

The process files state goals and the evidence required. They do not script every case. Decide
for yourself, and record the decision, when:

- A step names a tool or helper that the environment lacks. Write a small read-only helper in
  your own run directory, or use another means that produces the same evidence.
- Several groups share a dependency subtree. Investigate them together.
- The package manager selects a slightly different version than planned inside the reviewed
  ranges. Follow `process/02-triage.md` on acceptable targets.
- A written step cannot be followed as worded on this ecosystem. Meet its goal another way and
  say how.

Never use judgment to weaken a check, widen scope or skip evidence.

## Pace

Remediation should produce its first reviewable fix early, then work through harder groups.

1. **Two speeds.** As soon as intake and the path walk are done, plan the items that need no
   investigation: refreshes inside declared ranges and plain patch or minor batches. Start the
   baseline item and those items while investigators work on pinned, bundled and breaking groups.
   Add the investigated groups to the plan as a recorded revision when their reports arrive.
2. **Proportion.** Spend investigation effort by severity and scope: production critical and
   high first. A plain range question needs a lookup, not an investigator. Stop examining
   candidates once the first clearing release is shown.
3. **Small items.** Prefer several small, independent pull requests to one large one. Each should
   be reviewable in minutes: one batch or one parent change, its path table and its evidence.
4. **Bounded effort.** When an item has failed twice for different reasons, or its verification
   cannot run, mark it `blocked with evidence`, name the next step and move on. Return to blocked
   items only when something they named has changed.
5. **Time record.** Record the active and waiting intervals using `templates/phase-timing.md`.
   Compare candidate resolution, install, focused checks and broader suite time to find
   duplication or the next constraint. Reuse eligible evidence and keep the approved required
   checks in the verification contract.
