# Refactor specifications

This directory belongs to the target repository. Keep the proposed design,
review decision and implementation links for each refactor here. Start with
the [specification index](specs-index.md). The installer creates missing
starter documents and preserves existing documents and local edits.

## When to write a specification

Write one when a repair changes callers, runtime behavior, data ownership,
trust boundaries or a public contract. A routine compatible dependency update
or CI repair that preserves those contracts can use its plan and PR description.
The repository's own review and authorization rules still apply.

## How to propose a refactor

1. Choose a stable ID and a descriptive filename such as
   `RF-001-storage-adapter.md`. Add an entry to the index with status
   **Proposed**. Link related findings by ID and identify the source of each.
2. Explain the problem, affected callers, current behavior, proposed change,
   alternatives, risks and explicit exclusions. State what must stay the same.
   Include acceptance tests for normal and error cases, a failing control,
   rollout and rollback. Identify decisions that require an owner.
3. Obtain independent review of the design and pin the reviewed revision.
   For an end-of-life runtime, plan the upgrade before package changes.
   The draft PR is the owner review gate. Implement and test authorized
   proposals without prior owner approval unless explicit target rules
   require it. Preserve required human reviews and signed decision gates.
   Reopen review and pin the new revision if the design changes materially.
4. Open drafts only with publication authority. Keep each PR in draft through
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
