# Review a remediation specification

[Remediation Skills](README.md) · [Checkpoints](checkpoints.md) · [Agents and reviews](agents-and-reviews.md)

Each work item has a specification. It names the approved units, affected workspaces, advisory IDs
and aliases, versions, fix evidence, application use, allowed files, acceptance checks and halt
conditions. For a Tier 1 batch, review whether the lowest published stable target clears the
advisories and whether the build, tests and re-audit cover the relevant project. The specification
also identifies call sites the existing tests do not cover.

Each specification also names its **phase and base**, the phase document it belongs to and its
exact base, and lists **incidental security effects**: any code-level weakness the route changes,
or `none`. Those feed the run's carry-forward list for the code scan.

## Preview review sequence

Use the signed workflow for the [preview run](running-a-remediation.md#worked-preview-run).
If a trial breaks a caller, capture the failing check, affected interface and
expected behavior. Review the design and rollback. Map each caller to normal
and error cases. For gaps, approve a tests-only specification and verify that
the negative control fails before accepting the new baseline.

Review the migration specification against the chosen trial and exact base.
Check the [operator decision](checkpoints.md#preview-approval-policy) for this
digest. An approval for an earlier draft cannot authorize the revision. Require
behavior parity and verified remediation after the change. Document any intended
behavior change separately.

The phase-document and Tier 1 checklist conventions below apply to the default skills.

## Phase documents

A phase document, described in the [plan set](remediation-program.md#the-plan-set), is the work order
for a mechanical change: each phase starts from the commit the previous one made, and the document
becomes the stack map entry if you authorize a stack. A specification is written only for a refactor
you sized large. You review phase documents with the plan at Plan approval; a specification generated
from one is spot-checked, and a replacement or test change gets a full review of its specification.

## Where to find it

The Lead follows your repository's specification location and template when declared. Otherwise,
it uses `.zazzles/specs/<run-id>-<item-id>-<slug>.md`. That file is tracked and typically forms the
first commit of the item branch. The item log, review reports and raw audit stay in the ignored run
folder under `.zazzles/runs/<run-id>/items/<item-id>/`.

## Implementation approval

Check the specification, the reviewer report and the Lead's answers. Confirm that each advisory is
accounted for, the target and scope are justified and each criterion names a check with an expected
result. Check the baseline commands and what would stop work. A Tier 1 batch can use the Lead's own
checklist pass. Request a separate spec reviewer at plan approval or set `spec_review.tier1_separate` to `true`.

Answer explicitly to greenlight, request changes or defer. Each batch normally gets its own go-ahead.
Choose grouped Tier 1 specifications at plan approval to read and greenlight the displayed set together.
The implementer starts dependency work after greenlight and records its evidence in the spec.

## Review changes to the contract

At a plan change, inspect the failure, new evidence or scope question and choose how the item proceeds. When
you approve a change, the Lead updates the affected sections in place and appends a dated
change-log entry that explains why and which checks must run again. Review the current body,
including any split or moved unit, alongside the earlier decisions in the run folder.
