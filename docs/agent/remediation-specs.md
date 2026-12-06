# Review a remediation specification

[Remediation Skills](README.md) · [Decision points](checkpoints.md) · [Agents and reviews](agents-and-reviews.md)

Each work item has a specification. It names the approved units, affected workspaces, advisory IDs
and aliases, versions, fix evidence, application use, allowed files, acceptance checks and halt
conditions. For a Tier 1 batch, review whether the lowest published stable target clears the
advisories and whether the build, tests and re-audit cover the relevant project. The specification
also identifies call sites the existing tests do not cover.

Each specification also names its **track and layer**, the track document it belongs to and its
exact base, and lists **incidental security effects**: any code-level weakness the route changes,
or `none`. Those feed the run's carry-forward list for the code scan.

## Track documents

Items are grouped into tracks, described in the [plan set](remediation-program.md#the-plan-set). A
track is an ordered slice of the run's sequence: each item starts from the integration head after
the previous one, and the document becomes the stack map if you authorize a stack. Each track
document names its deliverable, start, lockfile rule, gates, resource
lanes and agent. You review track documents with the overview at Plan approval (C2). For in-range and
lockfile-only tracks the track document gets the deep review and its item specifications are
spot-checked. Runtime migrations, overrides, removals, replacements and test changes get a full
review of each specification.

## Where to find it

The Lead follows your repository's specification location and template when declared. Otherwise,
it uses `.zazzles/specs/<run-id>-<item-id>-<slug>.md`. That file is tracked and typically forms the
first commit of the item branch. The item log, review reports and raw audit stay in the ignored run
folder under `.zazzles/runs/<run-id>/items/<item-id>/`.

## Go-ahead per change (C3)

Check the specification, the reviewer report and the Lead's answers. Confirm that each advisory is
accounted for, the target and scope are justified and each criterion names a check with an expected
result. Check the baseline commands and what would stop work. A Tier 1 batch can use the Lead's own
checklist pass. Request a separate spec reviewer at plan approval or set `spec_review.tier1_separate` to `true`.

Answer explicitly to greenlight, request changes or defer. Each batch normally gets its own go-ahead.
Choose grouped Tier 1 specifications at plan approval to read and greenlight the displayed set together.
The implementer starts dependency work after greenlight and records its evidence in the spec.

## Review changes to the contract

At a change of course (C4), inspect the failure, new evidence or scope question and choose how the item proceeds. When
you approve a change, the Lead updates the affected sections in place and appends a dated
change-log entry that explains why and which checks must run again. Review the current body,
including any split or moved unit, alongside the earlier decisions in the run folder.
