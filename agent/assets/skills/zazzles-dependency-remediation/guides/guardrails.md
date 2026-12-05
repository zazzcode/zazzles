# Guardrails and pace

Read this before planning and again before each work item. It gathers the limits that hold in
every run, whatever the ecosystem, and says where the remediating agent is expected to use its
own judgment.

## Always

- Account for every finding and every installed copy. Nothing is dropped, and nothing is called
  fixed while an affected copy is installed.
- Capture the regression baseline before the first change and repeat it unchanged after each one.
- Preview a dependency change on a disposable copy before it touches the working tree.
- Let the package manager write the lockfile, with install scripts, registry and release-age
  settings as the project has them.
- Keep roles apart: the Lead plans and coordinates, a separate agent implements, another reviews.
- Record what you did and why whenever you depart from a written step.

## Never without the committer's own answer

- Push, open, update or merge a pull request. C5 and C6 are the committer's, per layer.
- Add an override or resolution entry, or change install-script, registry or release-age policy.
- Change, skip, loosen or delete an existing test, assertion, timeout or retry.
- Execute a major, a `0.x` minor, a runtime or service change, or an application code change when
  the objective holds breaking changes.
- Edit files a finding does not require, including documentation that describes a dependency.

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
5. **Time record.** Note the start and end time of each item in its run log, and the time spent
   in planning, baseline, each item and closeout in the closeout report.
