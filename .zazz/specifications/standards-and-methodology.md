# Standards and agent guidance

The Zazzles owner requested this documentation review on 2026-12-27. The owner directs
both deliverables. No product milestone applies.

## Scope and review

Give an agent one place to find each rule and a short route to it. Preserve requirements,
exceptions, evidence, examples and existing entry links. The assigned worktree is
`zazz-framework-improvements`. Two drafts share this contract and its
[specification index](spec-index.md) entry. Review discovery first and workflow second. Neither changes code,
tests, installed guidance, product rules, paid permissions or the upstream framework.

| Deliverable | Branch | Base | Estimated files | Prerequisites | Boundary check |
| --- | --- | --- | ---: | --- | --- |
| Standards and discovery | zazz-standards-routing | stage | 16 | None | All existing standards discoverable, one source per rule |
| Agent workflow | zazz-agent-guidance | zazz-standards-routing | 28 | Standards and discovery | Every moved guardrail reachable at the point of use |

Read [startup](../../AGENTS.md#start-here), the [document map](../docs/zazzles-agent-orientation.md#documentation-map),
the [index](../standards/index.yaml), [maintenance rules](../standards/contextual-split.md#maintenance-rules)
and [review requirements](../standards/pr-process.md#review-passes-run-in-series).
The first branch reviews every file in `.zazz/standards/`. Edit the catalog, routes,
authoring rules and affected topic standards there. Put the owner's Bitter Lesson statement
in the always-read design principles so the principle reaches every design review.

The second branch updates `AGENTS.md`, adds an indexed execution standard, and adjusts
the standards that own project preferences, artifacts, bugs and reviews. Edit the guide
index, methodology, orientation, execution, worktree, tool and review guides in `.zazz/docs/`
where they duplicate or contradict policy. Keep the practical instructions and stable
destinations for links from older contracts. A guide explains how to apply a rule.
The workflow layer clarifies how agents organize long proposals, specifications and plans.
It defines the shared vocabulary for initiatives, work bundles and slices. It connects
the planning, specification and implementation skills to the assignment and review rules.

### Planned files

The discovery branch adds this contract (`.zazz/specifications/standards-and-methodology.md`)
and modifies `.zazz/specifications/spec-index.md` for discovery. The remaining files are
modified in the indicated directory unless marked new.

| Branch | Directory | Files and purpose |
| --- | --- | --- |
| Both | `.zazz/standards/` | `README.md`, `index.yaml`, `contextual-split.md` for registration and routing |
| Discovery | `.zazz/standards/` | `design-principles.md` for the philosophy, `code-structure.md` for imports, Go size guidance and the route to Markdown rules, the former combined skill standard for local versus upstream skills, now split into [Zazz framework](../standards/zazz-framework-skill-authoring.md) and [Remediation](../standards/remediation-skill-authoring.md) authoring |
| Discovery | `.zazz/standards/` | `docs-hygiene.md`, `docs-hygiene-reference-structure.md`, `spec-hygiene.md` for writing, sources and contract scope. Add `markdown-structure.md` for topic boundaries, length and approvals. |
| Discovery | `.zazz/standards/` | `testing.md` and `analyzers.md` for report compatibility, `pr-process.md` and `pr-slices.md` for scope labels and sizing |
| Workflow | `.zazz/specifications/` | Update this contract for the owner's document review decisions. |
| Workflow | `.zazz/standards/` | Update `markdown-structure.md` for metadata, grouping and exemptions. Align `code-structure.md`, `docs-hygiene.md`, `docs-hygiene-reference-structure.md` and `spec-hygiene.md` with that rule. |
| Workflow | `.zazz/standards/` | Add `implementation-planning.md` for multi-deliverable plans and work bundles. |
| Workflow | `.agents/skills/` | Modify `implementation-planner/SKILL.md` and `implementation-planner/references/plan-template.md` for the shared plan, `spec-builder/SKILL.md` for each slice and `spec-driven/SKILL.md` for execution. |
| Workflow | Root | `AGENTS.md` for startup and task routes |
| Workflow | `.zazz/standards/` | New `agent-execution.md` for cross-task guardrails, `project-preferences.md`, `run-artifacts.md`, `bug-fixes.md` and `pr-process.md` for topic ownership |
| Workflow | `.zazz/docs/` | `README.md`, `zazz-methodology.md`, `zazzles-agent-orientation.md`, `agent-execution-discipline.md` for navigation and procedures |
| Workflow | `.zazz/docs/` | `worktree-setup.md`, `agent-tool-integrations.md`, `terminal-cheat-sheet.md` and `human-in-loop-pr-review-strategy.md` for checkout and review instructions |

## Acceptance and evidence

- For discovery, first compare the files with the YAML and human catalog. At the base
  PR slicing is missing from the human map. Check exact membership, unique entries,
  existing paths and activity-only routes. Walk a documentation change, a bug, a PR
  and a saved report change. Check the supplied wording and its relationship to correctness,
  measurement and authorization. Compare rule changes and source references to the base.
  Verify an ordinary wording fix avoids unrelated structural guidance and each standard has a distinct topic.
  Check the [Markdown length rule](../standards/markdown-structure.md#document-length) at 600 and
  601 lines, including guides that grow, shrink or stay the same length.
  Verify the approval fields, renewal conditions and reviewer route. Check that the Go file
  review range follows architectural boundaries and that function and skill guidance stays intact.
  Check ordinary imports, justified conditional loading and the existing rule on cycles.
- For workflow, first compare the old approval and checkout instructions with startup.
  Trace an explicit request, a resume, an issue, a paid check and a draft from startup
  through the index. Verify the same restrictions, stop conditions, records, test protections,
  reviewer independence and human decisions still apply. Check the local skill list on disk.
  Trace a standalone specification, a work bundle and an initiative spanning two bundles.
  Check discovery before a file exists, plan ownership, one or several assigned worktrees,
  parent order, shared changes, verification and handoff. Compare the methodology and
  all three skills to the planning standard. Validate development skill front matter.
  Trace an HTML mockup and illustrative sample data to the decision or check they support.
  Distinguish these materials from test fixtures, raw runs and private evidence.
  Check proposals, specifications and both project and work bundle plans can grow without
  front matter or length approval. Verify navigation, guide exceptions and review instructions.
- For each draft check relative links and anchors, inspect `git diff --check`, run
  `go run ./tools/mdlint` and `go run ./tools/prsize` against the pinned base, and run
  `go test -count=1 ./tools/docguard`. Check the two drafts together for conflicts.

## Execution and completion

Work from the assigned root. The lead implements one branch at a time and appends
checks, outcomes and any handoff to the ignored `.zazz/ephemeral/standards-and-methodology-run-log.md`.
No open question blocks editing. Stop the affected work for a policy choice that existing
authority cannot resolve, a scope change, missing source evidence or repeated check failures
without a safe fix. Commit and push only the named branches. Each draft needs its own
evidence and independent review before human approval and merge.

**Implementation prompt.** Resume the named deliverable from this contract and the local log.
Verify the branch and matched standards, reproduce the gap, update owners before pointers,
run the acceptance checks and open the draft. Give each fresh reviewer the pinned diff and
ask them to trace the old requirements to the new owners and report any loss or ambiguity.

## Implementation and review change log

### 2026-12-27 17:01 UTC — Work bundle terminology

**Source.** The owner requested the same terms in the standards, skills and methodology.

**Changed sections.** [Scope](#scope-and-review), [planned files](#planned-files)
and [acceptance](#acceptance-and-evidence).

**Rationale.** The existing planner distinguishes an optional initiative from a work bundle,
but an agent starting from the index could miss both the planner and its template.

**Summary.** Give the terminology one owner. Connect the three development skills, record
how independent work and stacks differ, and preserve existing plan filenames. Include supporting materials such as mockups and
sample data in the plan and template, following the owner’s clarification.

**Verification impact.** Check the template, skill metadata and paths, sample plans, task
selection and the full workflow comparison. The change stays local to Zazzles.

### 2026-12-27 16:59 UTC — Metadata and grouped specifications

**Source.** Owner guidance on length exemptions, front matter and implementation plans.

**Changed sections.** [Scope](#scope-and-review), [planned files](#planned-files)
and [acceptance](#acceptance-and-evidence).

**Rationale.** A work bundle can keep several contracts together. Readers need a way to
navigate long documents without requiring an individual approval for every plan.

**Summary.** Apply the exception by type in the workflow layer. Explain the purpose of
front matter, correct the directory wording and link the existing planning workflow.

**Verification impact.** Check the different document types and worktree assignments,
repeat catalog and link checks and review the updated stack against its parent.

### 2026-12-27 16:48 UTC — Separate document and Go file review

**Source.** Owner direction during the review of document size thresholds.

**Changed sections.** [Planned files](#planned-files) and [acceptance](#acceptance-and-evidence).

**Rationale.** The quality of a reference page depends on how readers find a rule. Code
structure depends on cohesion and package responsibilities.

**Summary.** Separate Markdown structure, thresholds and the human approval record from Go and writing rules.
Require an exception for new or growing documents above the limit. Preserve the ability
to correct long pages without growth. Treat 600–750 lines of Go as an architectural review range.

**Verification impact.** Test the boundary cases, inspect the YAML example and compare
document lengths on both branches. Repeat catalog, link, lint and PR checks.

### 2026-12-27 16:48 UTC — Review order

**Source.** The owner requested an ordered review and a separate follow-up for skill authoring.

**Changed sections.** [Scope and review](#scope-and-review) and [planned files](#planned-files).

**Rationale.** Both branches change the catalog and use this contract. The follow-up also
changes the same links in the methodology. A single stack lets reviewers see each edit once.

**Summary.** Place the workflow draft above discovery. Count only the workflow changes
against that parent.

**Verification impact.** Recheck each base and head, changed lines, links, file count and CI.

### 2026-12-27 16:49 UTC — Import placement

**Source.** Owner direction during the code structure review.

**Changed sections.** [Planned files](#planned-files) and [acceptance](#acceptance-and-evidence).

**Rationale.** Dependency direction alone does not tell contributors where to declare imports.

**Summary.** Define portable import rules and justified exceptions. Keep Go syntax and examples separate.

**Verification impact.** Check the task route and compare the examples with authored Go files.
