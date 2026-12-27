# Standards and agent guidance

The Zazzles owner requested this documentation review on 2026-12-27. The owner directs
both deliverables. No product milestone applies.

## Scope and review

Give an agent one place to find each rule and a short route to it. Preserve requirements,
exceptions, evidence, examples and existing entry links. The assigned worktree is
`zazz-framework-improvements`. Two sibling drafts share this contract and its
[specification index](spec-index.md) entry. Either can land first. Neither changes code,
tests, installed guidance, product rules, paid permissions or the upstream framework.

| Deliverable | Branch | Base | Estimated files | Prerequisites | Boundary check |
| --- | --- | --- | ---: | --- | --- |
| Standards and discovery | zazz-standards-routing | stage | 16 | None | All existing standards discoverable, one source per rule |
| Agent workflow | zazz-agent-guidance | stage | 16 | None | Every moved guardrail reachable at the point of use |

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

### Planned files

Both branches add this contract (`.zazz/specifications/standards-and-methodology.md`)
and modify `.zazz/specifications/spec-index.md` for discovery. The remaining files are
modified in the indicated directory unless marked new.

| Branch | Directory | Files and purpose |
| --- | --- | --- |
| Both | `.zazz/standards/` | `README.md`, `index.yaml`, `contextual-split.md` for registration and routing |
| Discovery | `.zazz/standards/` | `design-principles.md` for the philosophy, `code-structure.md` for split thresholds, the former combined skill standard for local versus upstream skills, now split into [development](../standards/development-skill-authoring.md) and [Remediation](../standards/remediation-skill-authoring.md) authoring |
| Discovery | `.zazz/standards/` | `docs-hygiene.md`, `docs-hygiene-reference-structure.md`, `spec-hygiene.md` for writing, sources and contract scope |
| Discovery | `.zazz/standards/` | `testing.md` and `analyzers.md` for report compatibility, `pr-process.md` and `pr-slices.md` for scope labels and sizing |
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
- For workflow, first compare the old approval and checkout instructions with startup.
  Trace an explicit request, a resume, an issue, a paid check and a draft from startup
  through the index. Verify the same restrictions, stop conditions, records, test protections,
  reviewer independence and human decisions still apply. Check the local skill list on disk.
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

No contract changes.
