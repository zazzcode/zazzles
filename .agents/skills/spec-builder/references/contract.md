# Contract responsibilities and evidence

## Operating model

When a specification is needed, write one self-contained specification per deliverable.
A milestone is a delivery target. The optional “milestone branch” in the portable
examples below is a separate review arrangement available only where explicitly supported.

The flexible mapping is delivery topology:

```text
a worktree / branch / PR may contain one deliverable, multiple deliverables, or a
single-lane stack of branches
```

The deliverable specification is the complete contract for its deliverable — intent, decisions, scope,
approved review shape, acceptance criteria, test strategy, execution sequence, code skeletons, halt conditions,
definition of done, and the agent-implementation prompt all live in the specification itself.
**There is no separate execution document.**

Progress tracking, OQ resolutions, deviations, QA findings, and manual evidence
locations are recorded in a run log when the effort needs one. The run log is
append-only execution history and follows the repo's declared policy: local file under
`<DOCS_ROOT>/ephemeral/`, committed file, Zazz Board note, external tracker entry, or
combination when the repo defines that explicitly. Do not invent filenames or
subdirectories under `ephemeral/`; use the repo's declared operating model. Repos that
do not use Zazz Board may rely on `<DOCS_ROOT>/ephemeral/` for execution records when
that is declared. When the Deliverable Owner uses Zazz Board, treat it
as the centralized execution-record service for run logs, handoff notes, QA findings,
and related execution information that must be shared across worktrees, agents, and sessions.

A single-deliverable branch may have a small run log. A milestone branch with
multiple deliverable specifications uses one shared run log with sections per
specification. A stacked lane uses one shared run log when lower-branch
decisions, QA findings, or deviations can affect upper branches.

This is a deliberate departure from earlier convention. The earlier convention split
specification intent from a separate execution document; experience showed that split adds
friction for walk-away execution and that the run log handles progress
tracking more cleanly. The branch or stack PR is the reviewable artifact; the deliverable
specifications are the executable contracts inside that artifact.
The current operating model is still being refined. If it surfaces problems, revise it.
Until then, this is the default.

### Roles

Use these roles consistently in every specification:

- **Project Owner** — human accountable for project direction and durable product context.
- **Deliverable Owner** — human accountable for this deliverable's intent, scope decisions, acceptance, and review or merge readiness.
- **Contributor** — human engineer contributing to the deliverable.
- **Contributor Agent** — AI agent explicitly delegated bounded implementation, testing, documentation, or investigation work.
- **Lead Agent** — designated Contributor Agent that coordinates execution, delegates work to other Contributor Agents and Verifier Agents, integrates their output, and maintains execution evidence. It does not assume Deliverable Owner authority.
- **Verifier Agent** / **QA Agent** — AI agent that independently evaluates work and does not modify implementation unless reassigned outside PR review. PR reviewers remain read-only.

### Team integration rule

This is a team repository. Contributors and Contributor Agents work on feature branches.
They may commit to their branch and push their branch when the deliverable specification says to,
but **they never merge directly to the integration branch** and specifications must not
instruct them to do so.

All integration happens through human pull-request review. Use language like
"submit a PR to `{{ integration-branch }}`", "after the PR lands", or "after the lower
PR lands" — not "merge to `{{ integration-branch }}`" as an agent action.

The integration branch name is captured during intake (see [intake](intake.md)).
It is repo-specific — common values are `dev`, `main`, `master`, `trunk`. Never assume
a value. Ask if local instructions and the assignment leave it unclear.

### Bundled methodology reference

This skill is intended to be portable. Its required methodology lives in this skill
bundle, not in a repo-local document that may be absent elsewhere.

Before changing this skill's philosophy, read
[the bundled methodology](spec-driven-development-methodology.md). If the
active repo also has local methodology docs, use them as project-specific context only;
do not make them required dependencies for this skill.

For the lifecycle after a specification is greenlit, use `spec-driven` when
available. This skill defines the specification shape and helps create or refine the
contract through greenlight; the SDD skill governs implementation loops, Deliverable Owner steering,
QA/review feedback, controlled spec updates, re-verification, PR readiness, and final
sign-off.

For stacked branch workflow details, prefer the separate `gh-stack` skill when available.
If installed, follow its entry point when drafting a stack. If it is not installed, use the [stack workflow](../stacked-branch-workflow.md) and tell the Deliverable Owner that command-level stack guidance should be reviewed.

### What the deliverable specification must contain

Every deliverable specification produced by this skill carries these sections (numbering matches the
template):

1. **Capability** — one-paragraph statement of what the deliverable does.
2. **Required reading** — section-pinned references to relevant project or initiative decisions, architecture
   docs, prior deliverable specifications in the same delivery effort, applicable standards, existing-code
   patterns to mirror, and orientation sections. Cited by section number; never
   restated verbatim.
3. **Invariants** — load-bearing constraints stated verbatim, restated in PR bodies.
4. **Scope and review shape** — file list (path + new/modified + reason), strict scope
   constraint naming the allowed directory, explicit out-of-scope list, and the
   human-approved decomposition/review shape: one PR, one milestone PR, sibling PRs,
   stacked PRs, or a large exception. A specification that plans more than one pull
   request carries the slice table the repository's `pr-slices.md` standard defines,
   when the standards index lists one.
5. **Decisions** — each with "why this over the alternative" rationale. 3-8 typical.
6. **Agent implementation rules** — shared behavior for implementation: branch/PR
   integration rule, commit/push guidance, scope verification topology, autonomy
   boundaries, command working-directory convention, run-log requirements, halt
   conditions.
7. **Acceptance criteria** — numbered, testable, each citing the verifying test or
   command.
8. **Test Strategy** — concrete, high-signal test names, what each asserts, reference data
   sources named (existing fixtures, locked baselines, etc.). The test strategy implements
   the ACs with the smallest meaningful set of tests; it must be defined before the
   execution sequence.
9. **TDD entry point + Prescriptive Execution Sequence** — a first failing test, then
   phase-by-phase implementation order with code skeletons for non-test files. The
   sequence is derived from the ACs and test strategy.
10. **Definition of Done** — binary checklist; unchecked boxes go to the user, not
    self-marked by the agent.
11. **Open Questions** — must be resolved by the user before code is written; logged
    as resolutions in the run log.
12. **Run Log Protocol** — pointer to the run log when used,
    including storage policy, append rules, sections, and session-start protocol.
13. **Agent Implementation Prompt** — paste-ready bootstrap for the Contributor Agent
    session, including the Lead Agent / Contributor Agent coordination model and execution-tracking
    system instructions.
14. **Implementation And Review Change Log** — the final section. Initial specs may say
    "No changes recorded." After greenlight, accepted steering, QA/UAT, PR review, or
    implementation-discovered bug feedback updates affected spec sections in place and
    records the audit entry here.

The numbering is not load-bearing; the *presence* of each section is. If a section is
genuinely N/A for a deliverable (rare), state so explicitly rather than omitting.

### What the run log contains

One run log per delivery effort when the effort needs an append-only execution record
that grows during implementation. A single-specification branch may have one section. A
milestone branch may contain multiple deliverables and specifications and uses sections
per specification. A stacked lane uses sections per branch/specification when needed.

- **Standards verification** — agent confirms the specification's standards prescription matches
  a fresh `<DOCS_ROOT>/standards/index.yaml` lookup.
- **OQ Resolutions** — verbatim user answers, timestamped.
- **Phase Completions** — commit SHAs, verifying-command outcomes.
- **QA Findings & Rework** — QA pass/fail summaries, weak-test findings, specification-gap
  findings, rework task references, and re-verification outcomes.
- **Deviations** — every departure from the specification body, with reason and user-confirmation
  status.
- **Manual Evidence Locations** — paths to baselines, smoke outputs, screenshots, query
  outputs.
- **Issues & Recoveries** — load-bearing failed attempts only (not every red test).
- **Verifier / QA Agent report** — pasted PASS/FAIL summary from final or phase-level
  verification.

The run log is the recovery surface for walk-away execution. A fresh agent
loaded with specification + run log + `git log` can pick up cleanly from any
phase.
