---
name: zazzles-spec-builder
description: "Write or review a work-item specification from an approved remediation plan row. Use to draft acceptance checks, review the contract before greenlight, or revise the specification after an approved change."
---

# Write or review a work-item specification

Adapted from `spec-builder` at commit `e527fe0e9d1ed383187df72de001f2e3b99b5306`.

## Author mode for the Lead

Use for one approved work item. Start with its row, relevant
units and recorded decisions in `.zazzles/runs/<run-id>/plan.md`, and the supporting records in
`.zazzles/runs/<run-id>/findings.json`. Read `templates/remediation-spec.md` for the output shape.

1. Map the work item ID, tier, members, advisory IDs and fix evidence into the header and unit
   table. Include prerequisite items, usage sites, the readiness grade and unresolved decisions.
2. Read applicable `AGENTS.md`, `CLAUDE.md` and `CONTRIBUTING.md` for the repository's specification
   conventions. A declared repository process owns the future specification path and template. The
   fallback path is `.zazzles/specs/<run-id>-<item-id>-<slug>.md`. Avoid creating a new specification
   directory outside `.zazzles/`.
3. Choose the applicable sections. Keep Tier 1 batches short. Fill Tier 2+ sections with relevant
   safety-test evidence and prerequisites. Use Tier 3 sections when call sites change. For a
   replacement design or refactor, use the `zazzles-dependency-remediation` skill's
   `playbooks/no-upgrade-replacement.md`. Keep a refactor item tied to the greenlit design and
   its prerequisite behavior proof. A test work item has a distinct
   specification type outside this template's scope.
4. For a parent-led or migration item, start from the group's investigation report and the
   `zazzles-dependency-remediation` skill's `playbooks/parent-upgrade.md`. List every installed
   path with the state the item must leave it in, the candidate ledger, the exact command, the
   permitted and expected collateral lockfile changes, residual paths with their owners, the
   baseline lockfile digest and the rollback criteria. A migration item also carries the
   compatibility matrix and names each test, runtime or service prerequisite.
5. Enumerate scope, observable acceptance criteria, baseline and verification commands, evidence
   locations, and questions the committer needs to resolve. Use precise usage sites and avoid
   treating a pending checkpoint as approval. Write the current contract and its implementer prompt. List halt conditions, the first check,
   expected deliverables and the permitted files. Keep accepted contract changes in the body and
   record their dates, sources and verification impact in the change log. Never implement a
   specification as the Lead.

## Track documents

When the plan set needs a track document, write it from `templates/track.md` using the parallel or
stacked variant of each section. Fill it from the overview's track map, the ledger rows of its
items and their per-base previews. Track documents are reviewed and approved at C2 with the plan
overview. For in-range and lockfile-only tracks the track document gets the deep review, and its
item specifications, generated from its table and the previews, are spot-checked.

## Review mode

Use the specification, plan rows, findings records and named skill files in the Lead's handoff.
A parent-led, migration, replacement design or replacement refactor specification always has
a separate reviewer. Read
`review-checklist.md` and report against `templates/spec-review-report.md`. Verify assertions
against the supplied evidence and cite each gap. Never edit the specification. Write only the
assigned `.zazzles/runs/<run-id>/items/<item-id>/spec-review-<n>.md` report. The Lead can also use
the checklist for the review mode allowed by the item's playbook.

The Lead fixes or answers every finding and requests a second round if a blocking finding remains
from round one. After two rounds, return any unresolved blockers to the committer for a decision.
Show the report and the Lead's answers at C3. Require an explicit greenlight before implementation.
