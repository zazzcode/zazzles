# Find initiatives and specifications by date

The owner requested a dated history and an initiative authoring skill on 2026-12-27.
One documentation and development skill PR on `zazz-specification-history` builds on
`zazz-skill-authoring` ([#806](https://github.com/zazzcode/zazzles/pull/806)).
The project owner also serves as deliverable owner. No product milestone applies.

## Outcome and scope

A reader can start at [the index](../index.md), open an initiative and find a single
specification without knowing its module, original branch or worktree. A contributor
can choose the right scope before creating files. Existing paths and the prior
delivery record stay accessible.

| Directory | Files and purpose |
| --- | --- |
| `.zazz/specifications/` | Add this contract under `standalone/` and `index.md`. Shorten `README.md` to a directory guide. Preserve `spec-index.md` as the earlier module and delivery record. |
| `.zazz/specifications/` | Add `initiatives/<slug>/index.md` for existing coordinated series, including Java and detection parity. The root index names each series. Link to prior plans in place. |
| `.zazz/standards/` | Update `README.md`, `agent-execution.md`, `implementation-planning.md`, `spec-hygiene.md`, `bug-fixes.md`, `markdown-structure.md` and `index.yaml` for layout, dates, intake, navigation and task selection. |
| `.agents/skills/` | Add `initiative-builder/SKILL.md`. Update `implementation-planner/SKILL.md` and its `references/plan-template.md`, `spec-builder/SKILL.md` with its `README.md`, `references/spec-driven-development-methodology.md` and regular and stacked specification templates, and `spec-driven/SKILL.md` for contract selection, paths and handoff. Correct the catalog pointer in `zazzles-improvement-loop/references/zazzles.md`. |
| Entry points | Update `AGENTS.md`, `.zazz/docs/zazz-methodology.md`, `.zazz/docs/human-in-loop-pr-review-strategy.md`, `.zazz/docs/zazzles-agent-orientation.md` and `.zazz/project/implementation-plan.md` for planning and history lookup. |

Estimate 46 counted files. Keep existing contract paths, historical statements,
product code, test suites, installer, target guidance and upstream framework unchanged.
No work in another checkout. No product execution or external calls are needed for the examples.

## Decisions and checks

- Keep one searchable [history](../index.md) and a short [directory guide](../README.md).
  Compare Markdown files on disk with direct links in the history. Check for missing,
  repeated and broken links, including previous anchors. Preserve the older module rows
  and point earlier readers to the current catalog.
- Use the first recorded date to order history. Compare dates with Git, including moved
  documents, and check descending order within each list. A later edit must preserve the date.
  Keep backlog items without a contract separate from authored specifications.
- Walk a bug and a small enhancement with sufficient issues, a standalone enhancement,
  a complex bug and an initiative with a single work bundle through the [planning standard](../../standards/implementation-planning.md)
  and [spec hygiene](../../standards/spec-hygiene.md). Follow an initiative to its own index,
  the plan and the specifications. Verify direct links from the root to the same contracts.
- Match the authoring skills through startup and the [standards index](../../standards/index.yaml).
  Check unrelated paths and the boundary between planning and implementation. Validate skill
  headers, the standards catalog, Markdown, relative links, diff, docguard and pinned PR size.

## Implementation and handoff

From the assigned worktree, inventory the existing catalog, trace dates, update the
owning rules and navigation, then check the routes above. Keep the local record in
`.zazz/ephemeral/specification-history-run-log.md`. Stop if a date or relationship cannot
be verified and needs an owner decision. Record a changed contract and repeat affected
checks. Use independent review before requesting human approval and merge.

## Implementation and review change log

### 2026-12-27 — Separate standalone work from initiatives

**Source.** Owner discussion of directory names, the root contents and initiative entry points.

**Changed sections.** [Scope](#outcome-and-scope) and [checks](#decisions-and-checks).

**Rationale.** Readers need both a quick overview and a direct route to nested contracts.

**Summary.** Use `standalone/` and `initiatives/` for new work. An initiative and its
work bundle share one directory. The root index also links individual contracts grouped by their parent.

**Verification impact.** Check both directory choices and compare the complete
root list against the tracked Markdown inventory.

### 2026-12-27 — Choose the implementation contract before creating documents

**Source.** Owner clarification of issue scope and the relationship between an initiative
and its work bundle.

**Changed sections.** [Scope](#outcome-and-scope) and [checks](#decisions-and-checks).

**Rationale.** A reviewer needs a clear agreement about the outcome and proof. A complete
issue can already supply it. Larger efforts need a common plan and bounded assignments.

**Summary.** Use the issue alone when sufficient, one specification for a bounded change
that needs more detail, or an initiative with a plan and specifications for coordinated work.
Introduce a methodology workflow skill to maintain the initiative map, separate from
sequencing the plan and writing individual specifications.

**Verification impact.** Check that an issue requires no placeholder file, that a change of
scope preserves the link to its origin and that creating a plan grants no authority to build.

### 2026-12-27 — Keep delivery timing independent

**Source.** Owner request to update the methodology as Zazzles refines the workflow.

**Changed sections.** [Scope](#outcome-and-scope) and [checks](#decisions-and-checks).

**Rationale.** A shared date does not determine what to build or how to review it.

**Summary.** Explain the workflow with a single example, distinguish a release window or
internal target from an initiative and align authoring, review and handoff guidance.

**Verification impact.** Trace an unscheduled contract, unrelated contracts in one milestone and
one initiative across milestones in the methodology's illustrative Gantt chart and table.
Check one target at a time per issue or specification. Confirm rescheduling preserves
scope, approval, directory and branch boundaries.
