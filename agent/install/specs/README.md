# Refactor specifications

This directory belongs to the target repository. Keep the proposed design,
review decision and implementation links for each refactor here. Start with
the [specification index](specs-index.md). The installer creates missing
starter documents and preserves documents with local edits.

## When to write a specification

For a Code Scan remediation plan (`.zazzles/plans/scan/`), every planned item gets one
flat specification file in `.zazzles/specs/` (no subfolder) and waits for the owner's
explicit yes before any fix code is written. See
`.zazzles/docs/remediation/references/scan-plan.md`.

Outside a Code Scan remediation plan, use `zazzles-spec-builder` for a new framework
or dependency, shared behavior changes, caller migrations, runtime changes, data
ownership, trust boundaries or a changed public contract. For a local fix that restores
agreed behavior using an existing pattern, explain the rationale and tests in the PR
body.
A routine compatible update or CI repair that preserves those contracts can use
the agent's work record, its plan for the run, and the PR body.
Link any spec at the independently reviewed revision in each implementation PR.
A design kept in a private place is not linked: state its decision, reasons and
checks in the PR.
The repository's own review and authorization rules still apply.

## How to propose a refactor

1. Choose a stable ID and a descriptive filename such as
   `RF-001-storage-adapter.md`. Add an entry to the index with status
   **Proposed**. Link related findings by ID and identify the source of each.
2. Explain the problem, affected callers, current behavior, proposed change,
   alternatives, risks and explicit exclusions. State what must stay the same.
   Include acceptance tests for normal and error cases, a failing control,
   rollout and rollback. Identify decisions that require an owner.
   Plan the implementation as review units before writing code. List each
   draft's branch, parent, prerequisites, review areas, estimated counted
   files, checks and any planned exception. Keep each draft reviewable by one independent review agent in
   one pass, with one review area where the prerequisites allow.
   Estimate from the caller inventory. Aim for under 50 counted files per
   draft where the prerequisites allow, without splits that overcomplicate
   the implementation. Record planned size or depth exceptions with reasons.
3. Obtain independent review of the design and its review-unit plan and pin
   the reviewed revision.
   For an end-of-life runtime, plan the upgrade before package changes.
   For a Code Scan remediation plan item, wait for the owner's explicit yes on the
   specification pull request before writing any fix code. Outside a Code Scan
   remediation plan, the draft PR is the owner review gate and agents implement and
   test authorized proposals without prior owner approval unless explicit target rules
   require it. Preserve required human reviews and signed decision gates.
   Reopen review and pin the new revision if the design changes materially.
4. Implement one planned unit per branch. When a unit outgrows its estimate,
   re-plan the remaining work and update the specification. Open drafts only
   with publication authority. Keep each PR in draft through
   independent agent review, fixes and re-review until the final head passes
   review. Only the owner, once satisfied, can mark the PR ready. A draft
   remains a proposal until approved and merged. Record owner approval
   separately from merge and from any signed decisions. Leave signing and
   merging to authorized humans.
5. Use sibling drafts from the same parent for mutually exclusive alternatives.
   Give each draft its own verification evidence and describe its pros and cons.
   Link the drafts, results and gaps from the index. Keep unresolved findings
   open until their own checks pass.

Commit reviewed specifications and the index with this repository. Keep raw
reports, private logs, credentials and generated run state out of these files.
