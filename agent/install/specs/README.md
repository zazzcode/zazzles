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
3. When authorized, submit the specification and index entry in a separate
   draft PR. Ask the owner to accept the exact revision before implementation.
   Record the review link and accepted revision in the follow-up PR. Reopen
   review if the design changes materially.
4. Link implementation PRs, verification and remaining gaps from the index.
   Keep unresolved findings open until their own checks pass. Acceptance
   authorizes only the agreed design within the granted scope.

Commit reviewed specifications and the index with this repository. Keep raw
reports, private logs, credentials and generated run state out of these files.
