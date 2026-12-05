# Review a remediation specification

[Remediation Skills](README.md) · [Checkpoints](checkpoints.md) · [Agents and reviews](agents-and-reviews.md)

Each work item has a specification. It names the approved units, affected workspaces, advisory IDs
and aliases, versions, fix evidence, application use, allowed files, acceptance checks and halt
conditions. For a Tier 1 batch, review whether the lowest published stable target clears the
advisories and whether the build, tests and re-audit cover the relevant project. The specification
also identifies call sites the existing tests do not cover.

## Where to find it

The Lead follows your repository's specification location and template when declared. Otherwise,
it uses `.zazzles/specs/<run-id>-<item-id>-<slug>.md`. That file is tracked and typically forms the
first commit of the item branch. The item log, review reports and raw audit stay in the ignored run
folder under `.zazzles/runs/<run-id>/items/<item-id>/`.

## Review at C3

Check the specification, the reviewer report and the Lead's answers. Confirm that each advisory is
accounted for, the target and scope are justified and each criterion names a check with an expected
result. Check the baseline commands and what would stop work. A Tier 1 batch can use the Lead's own
checklist pass. Request a separate spec reviewer at C2 or set `spec_review.tier1_separate` to `true`.

Answer explicitly to greenlight, request changes or defer. Each batch normally gets its own C3.
Choose grouped Tier 1 specifications at C2 to read and greenlight the displayed set together.
The implementer starts dependency work after greenlight and records its evidence in the spec.

## Review changes to the contract

At C4, inspect the failure, new evidence or scope question and choose how the item proceeds. When
you approve a change, the Lead updates the affected sections in place and appends a dated
change-log entry that explains why and which checks must run again. Review the current body,
including any split or moved unit, alongside the earlier decisions in the run folder.
