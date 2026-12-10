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
- Keep every secret out of command arguments, search patterns and file names, self-checks included. To
  check that no file holds a secret, compare hashes, or use a tool that reads the secret from the
  environment or a file descriptor.

## Never without the committer's own answer

- Push, open or update a pull request, without the start request's draft grant or the committer's
  own later answer (`guides/run-authority.md`). Never merge, mark ready, push to the integration
  or default branch, or enable auto-merge.
- Patch a vendored package, or change install-script, registry or release-age policy. An override entry follows the decision policy of `process/03-plan.md`.
- Change, skip, loosen or delete an unrelated test, assertion, timeout or retry. A reviewed
  retirement spec can replace its own insecurity-only check under `guides/run-authority.md`.
- Execute a major, a `0.x` minor, a runtime or service change, or an application code change when
  the objective holds breaking changes.
- Fix a code weakness only under a plan row `fix in this phase` the committer chose (`guides/phase-writing.md`).
- Publish a machine-local path, user name or credential-file location in a pull request body, commit
  message or committed file; assume the repository is public (`guides/phase-writing.md`).
- Edit files a finding does not require. A phase edits documentation only where a statement would become false by its change, and lists those edits. Files an approved item lists by path are in
  scope. The root `.gitignore` line for `.zazzles/ephemeral/` added at intake is the one exception.

## Use the audit's facts, spend effort on the application

Dependency Audit is deterministic, fast and free to rerun. The agent is the slowest and costliest
part of a run. Do each piece of work at the cheapest level that can do it correctly.

**Take from the audit, after verifying a sample:** what is vulnerable and how severe, every
installed copy and the package the application controls, how each copy can be cleared, the first
release that clears it, which change clears several findings, the size of each change, declared
runtime and service versions, and the command the audit ran. Say in the plan which facts came from
the audit and what you sampled.

**Research only what the audit marks unknown or does not report.** For an older report without
these facts, compute them once, keep the output with the plan and reuse it.

**Spend your own effort on what only you can do:** read the application (where each package is used,
which breaking changes touch real call sites, which tests exercise them); capture the regression
baseline and judge whether it is enough; decide grouping and order and record why; preview, apply,
verify and re-audit each change and recover when something fails; report where the audit's facts and
your observations disagree, with the evidence.

Use the verified audit and existing investigation results first. Before assigning more research,
record the decision it will inform and the missing, stale or conflicting field, and restrict lookups
to that gap. Keep required baseline, package-manager previews and before-and-after audits as separate
verification evidence. Record any evidence that changes an audit fact.

## Where judgment is expected

The process files state goals and the required evidence, not every case. Decide for yourself, and
record the decision, when:

- A step names a tool or helper that the environment lacks. Write a small read-only helper in
  your own run directory, or use another means that produces the same evidence.
- Several groups share a dependency subtree. Investigate them together.
- The package manager selects a slightly different version than the row's target. A version inside the
  reviewed ranges that clears the copy stands, with an Audit gap line.
- A written step cannot be followed as worded on this ecosystem. Meet its goal another way and
  say how.

Never use judgment to weaken a check, widen scope or skip evidence.

## Pace

Remediation produces its first reviewable fix early, then works through the harder phases.

1. **Order.** Phase `00`, then the digest's printed order, the cheapest verified route first.
2. **Proportion.** Spend investigation effort by severity and scope: production critical and high
   first. A plain range question needs a lookup. Stop examining candidates once the first clearing
   release is shown.
3. **Small phases.** Each phase is reviewable in minutes: one change set, its commands and evidence.
4. **Bounded effort.** A phase that failed twice for different reasons, or whose verification cannot
   run, is `blocked with evidence`: name the next step and move to independent phases. Return only
   when something it named has changed.
5. **Time record.** Record each phase's start, end and waits in its checkpoint file.
