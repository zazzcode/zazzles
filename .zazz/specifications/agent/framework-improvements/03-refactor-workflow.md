# When a dependency fix requires application changes

**The Lead owns the next step.** As soon as a candidate requires application changes,
the Lead MUST create linked work for the affected finding. It can schedule read-only
investigation and design while implementation awaits approval. The original exposure
remains in the ledger until verification proves its disposition.

## When to start

| Evidence | Lead response |
|---|---|
| A dependency-only update works with current behavior | Use the existing phase work order and checks. Avoid an unnecessary refactor spec. |
| A clearing release changes a used API, runtime, service or configuration | Identify callers and migration prerequisites. Size the edits and record behavior at risk. |
| A supported parent prevents the desired child resolution | Preview a parent-led upgrade and check every installed path. If source or behavior must change, start migration work. |
| No suitable maintained release exists | Compare removal, existing platform functionality, maintained replacements and bounded local adaptation. Create a replacement design. |
| The impact cannot yet be determined | Assign a usage investigation with a concrete question, artifact to produce and recheck condition. Keep the route open. |

Apply the [existing sizing rules](../../../../agent/assets/skills/zazzles-dependency-remediation/guides/refactor-size.md).
A small, fully enumerated change may use the phase document where allowed. Record the
reason and exact edits. The [general specification rule](../../../../agent/assets/skills/zazzles-dependency-remediation/process/04-specify.md)
permits that shortcut for ordinary phases. The proposed precedence is that the more
specific [replacement playbook](../../../../agent/assets/skills/zazzles-dependency-remediation/playbooks/no-upgrade-replacement.md#design-prove-refactor)
governs a replacement. Require its design and refactor reviews even if the diff is small.
Make this precedence explicit in the installed rules before automating it.

## Work the Lead must create

| Stage | Assigned work and durable output | Condition to advance |
|---|---|---|
| 1. Diagnose | Investigator records old and new graph, controlling constraints, affected callers, compatibility and smallest failed trial. | The reason for a code change is evidenced. |
| 2. Design | Lead writes the replacement or migration design, alternatives, compatibility contract, allowed files, rollout and rollback. A separate reviewer tests the assumptions. | Required design approval matches this scope and digest. |
| 3. Prove behavior | Map each behavior to a real passing baseline assertion. Open a separate tests-only item and spec for each uncovered group. | Independent review and any required test approval precede test changes. New checks pass on the original and detect a representative wrong result. |
| 4. Specify the change | Lead writes the refactor spec with exact APIs, data formats, defaults, errors, versions, target paths, expected graph, migration order and proof. | Independent review passes. Required implementation approval and any configured human decision are recorded. |
| 5. Implement | Separate implementer applies only the approved change on an isolated parent. Use the native resolver and preserve project policy. | Actual diff fits the approved scope. Unexpected behavior or dependency changes return to the Lead. |
| 6. Verify and deliver | Compare the same assertions, both audit scopes, targeted paths, new findings, artifacts and rollback. Independently review the exact candidate and draft. | Record the specific verified result. Publication and promotion each require their own authority and evidence. |

Each item carries its parent finding IDs, stage, owner, prerequisites, scope, approved
inputs, output location, decision and next action. A repeated diagnosis MUST reuse
existing work for that same scope. A change in target or contract invalidates dependent
approvals and checks. Keep prior results available for comparison.

Use the [remediation spec template](../../../../agent/assets/skills/zazzles-spec-builder/templates/remediation-spec.md)
and [test work item rules](../../../../agent/assets/skills/zazzles-dependency-remediation/playbooks/test-work-item.md#specification).
A design records why a route is suitable. A test spec defines the missing proof. A
refactor spec defines what may change. Do not treat a single generic plan review as
approval of all three.

## API and integration coverage

For every changed behavior, record the boundary, existing test ID or gap, normal and error
inputs, expected observable output and side effects, fixture reset, and teardown. Choose the
narrowest real boundary. Use a unit test for pure transformations, HTTP or API checks for
request handling, sessions and persistence, and browser tests only for browser-specific behavior.

If existing tests or a frozen harness already prove the contract, cite the assertions and
retain their results. If HTTP coverage is missing, the installed default is a versioned
Postman Collection v2.1 and pinned Newman. Specify the disposable data, base URL, assertions,
runner version, expected case count and nonzero failure behavior. Keep credentials out of
exports. Observe producer status and verify the seeded state independently.

An empty suite, a masked fixture failure or an excluded scenario provides no proof.
Verify each new assertion with a safe negative control, such as an intentionally wrong
expected status in a disposable test copy. Repeat the identical approved checks on the
candidate. An intentional behavior change requires an explicit contract revision.

## Worked example replacing a template engine

This is proposed work for a NodeGoat-like dependency graph. It was not performed in the run.

1. A deprecated template engine has no suitable clearing release. The Lead opens a design
   linked to its affected copies and owned descendants. Inventory layouts, includes,
   filters, routing, memo rendering and error behavior. Compare a maintained adapter
   with a template migration and document compatibility and rollback.
2. Existing smoke checks prove that a page renders. They do not by themselves establish
   layout inheritance, filter output or error handling. The Lead records which assertions
   actually exist and creates a tests-only work item for the gaps.
3. The test spec includes a seeded authenticated page, an ordinary saved memo, expected
   text and navigation, an absent record and a harmless missing-template fixture. Verify
   the actual status, response contract and data state. Use an explicit wrong expected
   value to prove that a failed assertion reaches the runner.
4. After baseline proof, the refactor spec names the adapter, views and configuration
   allowed to change, migration order, removed packages and graph expectations.
   If human review applies, the Lead queues that review and advances other eligible work.
5. The implementer changes the approved files. Verify rendering and error parity, inspect
   each original dependency path and check the complete installation. A retained affected
   child reopens its controller. A passing page alone cannot close the finding.

The same pattern covers MongoDB driver migration with disposable persistence checks,
Markdown API changes with ordinary render parity, and token library changes with identity,
signature and lifetime assertions. A proof for one boundary cannot stand in for another.

## Human review option

**Recommendation for decision before rollout.** Let the project choose automatic
independent review, human review for high-impact refactor specs, or human review for
every refactor spec. Preserve current policy when no new mode has been approved.
Explicit user constraints always apply.

For high-impact review, proposed triggers include persisted data conversion, changes to
authentication or authorization semantics, externally visible API contracts, removal of
supported features, changed runtime support and irreversible migration steps. Base the
decision on behavior and reversibility. File count alone misses small but consequential edits.

The Lead should present one packet with the selected design, rejected alternatives,
affected callers, baseline coverage and gaps, rollback, exact diff boundary, unresolved
risk and spec digest. Record approve, request changes or decline with identity and time.
Bind approval to that revision. Silence or elapsed time grants nothing.

Only dependent implementation waits. Continue independent work, keep the review resumable
and report `awaiting review` if no eligible actions remain. A decline reopens alternatives.
A human spec approval cannot waive failed checks, approve unrelated files or authorize a push.
