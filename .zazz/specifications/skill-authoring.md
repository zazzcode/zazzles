# Separate Zazz framework and Remediation skill authoring

The owner requested this change on 2026-12-27. People who write skills in Zazzles need
the right guidance before editing. A target team can use Remediation without adopting
the development framework. The authoring rules live in Zazzles and can evolve independently.

## Delivery and scope

One PR on `zazz-skill-authoring` in the assigned `zazz-framework-improvements` worktree,
estimated 21 counted files including both paths of the rename. Base the draft on
`zazz-agent-guidance` after [discovery](https://github.com/zazzcode/zazzles/pull/796)
and [workflow](https://github.com/zazzcode/zazzles/pull/797). Keep the workflow's plan
terminology, worktree rules and Markdown exceptions when updating the links.
The owner reviews and merges. Keep the existing target installation, code, tests, settings,
upstream framework and other worktrees unchanged.

| Directory | Files and change |
| --- | --- |
| `.zazz/standards/` | Rename the combined standard to `zazz-framework-skill-authoring.md` for reusable Zazz skills and local extensions. Add `remediation-skill-authoring.md` for shipped skills. Modify `README.md`, `index.yaml` and `docs-hygiene-reference-structure.md` for discovery and validation. |
| `.zazz/docs/` | Modify `zazz-methodology.md` to route both kinds of authoring. |
| `.agents/skills/zazzles-improvement-loop/references/` | Modify `zazzles.md` to link Zazz framework skill validation. |
| `.zazz/specifications/` | Add this contract, register it in `spec-index.md` and update the ownership pointer in `standards-and-methodology.md`. |
| `.zazz/specifications/agent/` | Update Zazz framework references in `pr-review-fix-loop.md` and `zazzles-improvement-loop.md`. Update installed skill references in `framework-rebuild/implementation.md` and `result-outcomes/01-installed-workflow.md`. |
| `.zazz/specifications/report-shared-code-middleware/` | Update installed guidance links in `05-agent-packet.md` and `07-middleware-report.md`. |
| `.zazz/specifications/scan/` | Update installed asset links in `document-scope-1-filter-facts.md`, `remediation-evidence/01-work-item-packet.md`, `remediation-strategies/02-strategy-cards.md` and `remediation-strategies/04-attempt-limit-and-review-log.md`. |

## Decisions and required reading

Use the [Zazz framework](../standards/zazz-framework-skill-authoring.md) and
[Remediation](../standards/remediation-skill-authoring.md) standards independently.
A local extension can participate in Zazz without being published upstream. Directory
membership alone establishes neither framework ownership nor permission to publish.
Shared format rules appear in both because an upstream methodology change must never
silently change a shipped product requirement. The owner chose two independent standards
over one generic authoring guide. Follow [catalog maintenance](../standards/contextual-split.md#maintenance-rules),
[installation](../../docs/agent/installing.md#use-the-installed-tools) and the
[Remediation architecture](../architecture/remediation-skills.md).

## Acceptance and evidence

- Compare each former section against both owners. Retain portable naming, YAML, discovery,
  body and reference rules in both. Keep development admission, location and validation
  separate. Check the exact required and optional fields against both skill trees.
- Trace a reusable Zazz skill, a local extension and a standalone utility. Distinguish
  shared installed files from a skill's own companions and verify both copies. Preserve
  the exception for instructions needed on every activation.
- Compare disk, catalog and YAML. Match development, installed, mixed and unrelated paths
  and activities independently. Check every migrated link and fragment, including references
  in historical specifications. An unrelated project document with a similar name stays intact.
- Verify the independence rule against the installer and its tests. Confirm guide copies,
  tool discovery paths, project-owned standards and isolation from development skills.
  Run `go test -count=1 ./agent/install ./tools/docguard` and the checks selected for the diff.
- Check Markdown, relative links, public examples, `git diff --check` and pinned PR size.
  Record the result for each criterion and both independent review passes on the PR.

## Execution

Resume from the [standards index](../standards/index.yaml) and the local log
`.zazz/ephemeral/skill-authoring-run-log.md`. Trace consumers before moving text.
Implement both owners, update callers, then run the checks. If the split would require an
installer change, leave product behavior intact and obtain a scope decision. Resolve a missing
rule or conflicting reference against its source before publishing.

## Implementation and review change log

### 2026-12-27 17:14 UTC — Name the framework and verify installed paths

**Source.** Owner discussion of framework and local skills. Independent review of the
installed reference rules in [PR 806](https://github.com/zazzcode/zazzles/pull/806#issuecomment-8125923672).

**Changed sections.** [Scope](#delivery-and-scope), [decisions](#decisions-and-required-reading)
and [acceptance](#acceptance-and-evidence).

**Rationale.** A generic development label obscures which framework the standard serves.
Reusable skills and Zazzles extensions can coexist with local utilities. The installed
builder and the remediation entry resolve shared references from different locations.

**Summary.** Identify Zazz framework skills by purpose, explain the role of local tools
and distinguish companion paths from shared files. Retain instructions needed on every run.

**Verification impact.** Check both reference roots, all skill routes and links, rename
coverage and all previous checks. Repeat independent review of the full change.

### 2026-12-27 17:09 UTC — Review order

**Source.** The owner requested the split in a separate PR after the standards changes.

**Changed section.** [Delivery and scope](#delivery-and-scope).

**Rationale.** The changes share the methodology and catalog. Review the authoring rules
on top of the final workflow so reviewers can see exactly which skill references changed.

**Summary.** Use the workflow branch as the base. Count the paths of the rename under
the base's size rules.

**Verification impact.** Compare the old sections with the reviewed parent. Repeat
routing, references, metadata and size checks against that parent.
