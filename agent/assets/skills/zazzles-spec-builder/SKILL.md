---
name: zazzles-spec-builder
description: "Prepare a remediation specification outline from an approved Zazzles plan row. Use to map a dependency upgrade, refactor or replacement to the remediation specification template."
---

# Remediation specification outline

Use when the Lead needs the template for one approved work item. Start with its row, relevant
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
   replacement, capture alternatives, preserved behavior, and the selected design when known.
   Keep a refactor item tied to its replacement and prerequisites. A test work item has a distinct
   specification type outside this template's scope.
4. Enumerate scope, observable acceptance criteria, baseline and verification commands, evidence
   locations, and questions the committer needs to resolve. Use precise usage sites and avoid
   treating a pending checkpoint as approval. Plan and outline only at this stage.
