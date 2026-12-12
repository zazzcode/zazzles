# Redesign execution handoff

Open the assigned `remediation-framework-redesign` worktree based on stage snapshot
`4863d1d3c7aa4f87507cdf45c86516147bc95c92`. Verify the path, branch, HEAD, current diff
and status. Read AGENTS.md, the [redesign index](README.md), [architecture](architecture.md),
[acceptance matrix](acceptance.md), [migration](migration.md) and the ignored local run log at
`.zazz/ephemeral/framework-redesign/run.md`. Start at the first unfinished acceptance case
whose prerequisites are available.

The Lead owns architecture, design iteration, strategy and review. The user selected
GPT-6.3 Astra Medium for Lead work. Use a less expensive appropriate model for separately
assigned implementation or test work. An independent review agent checks each draft that
is opened. Record actual model assignments when available.

Build the dependency workflow first. Keep finding workflow separate from source evidence
so a later Code Scan adapter can reuse it. Consume public outputs and leave Dependency Audit
and Code Scan untouched. The seven field deliverables described in the architecture are
private source evidence. Preserve their synthesized requirements and keep the captures local.

Test-first on synthetic fixtures. Exercise exact target clearance, refactor and behavior
prerequisites, human approval binding, review caps, recovery and independent progress.
Keep the existing installation supported through cutover and rollback checks. Stage base and
PRs #115–124 are reference points. Select proven components and use the local Git objects.
The user permits focused commits, feature-branch pushes and draft PRs when useful, with
independent review under spec-driven. Integration and closing existing PRs require an
explicit decision.

Record test commands, exact revisions, failures, corrections and outstanding proof in the
ignored timestamped log. Continue independently viable work. Report the concrete blocker if
the next required evidence or authorization cannot be obtained.
