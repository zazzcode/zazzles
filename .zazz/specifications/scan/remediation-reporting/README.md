# Code Scan reporting for remediation

[Overnight implementation prompt](overnight-prompt.md) · [Stack order](#branches-and-review-order) · [Audit review](audit-review.md)

## Implementation plan

A remediation agent needs to answer three questions for each original finding.
Which caller and operation produced it? Did the next scan cover that same behavior?
What evidence still stands between a changed report and a verified repair?

Consider two callers of a shared helper. After an edit the first caller has a supported
control and the second falls outside the scan. The original report had one visible row.
The next report has zero visible actionable findings. The Agent must retain both original records,
send the first for behavior verification and request another scan for the second.
The last layer tests this example from saved bytes to the Agent's work list.

[Feature #151](https://github.com/zazzcode/zazzles/issues/151) proposes the evidence boundary.
This plan specifies a delivery sequence for review. The [measured baseline](audit-review.md)
distinguishes current behavior from the proposed commands. Product work requires
a separate owner launch.

## Typical lifecycle

First audit dependencies and remediate the full dependency objective. Re-audit
the integrated revision and retain the result, including any unresolved targets.
Take the first authoritative Code Scan baseline on that integrated revision.
A pre-migration scan is useful history. Carry its open issues forward and reconcile
each against this baseline. Work through the entire source backlog, rescan each
batch and verify the combined tree. [08](08-rescan-verification.md) defines the
loop, including a source-only start and how to restart after another upgrade.

After cleanup, [fresh periodic Audit](../../../../docs/README.md#recurring-security-maintenance)
looks for newly affected packages even without a code change. Code Scan on each
proposed change checks for new problems and lost protections. The goal is zero
outstanding actionable findings and no regressions under equivalent coverage.
Neither cadence requires a scheduler change in this stack.

## Branches and review order

Use the existing `code-scan-updates-for-remediation` worktree throughout. Keep this plan
and its contracts on the bottom branch. Each numbered document defines one implementation
branch and one draft PR. Read down the table for build and review order.

| Layer and contract | Branch | PR base | What reviewers should be able to prove |
| --- | --- | --- | --- |
| 00 Specifications | `code-scan-updates-for-remediation` | `stage` | Only this plan, contracts, launch guidance, evidence notes and the spec index link |
| [01 Saved reports](01-saved-reports.md) | `scan-saved-reports` | `code-scan-updates-for-remediation` | v3 exports work and an offline reader recovers each contextual record exactly once |
| [02 Run manifest](02-run-manifest.md) | `scan-run-manifest` | `scan-saved-reports` | An opt-in bundle binds the actual report bytes and declares unknown facts |
| [03 Inputs and scope](03-inputs-and-scope.md) | `scan-input-scope` | `scan-run-manifest` | Observed inputs, selectors and repository state can be checked against an independent pin |
| [04 Coverage and claims](04-coverage-and-claims.md) | `scan-claim-coverage` | `scan-input-scope` | Readers can separate a measured zero, a missing check, a reused judgment and a blocked claim |
| [05 Reviewer view](05-reviewer-view.md) | `scan-review-evidence` | `scan-claim-coverage` | A reviewer can expand grouped callers and reconcile both units against a portable bundle |
| [06 Agent intake](06-agent-intake.md) | `agent-scan-intake` | `scan-review-evidence` | A read-only adapter imports the same bundle, validates pins and preserves the full baseline |
| [07 Revision comparison](07-revision-comparison.md) | `agent-scan-comparison` | `agent-scan-intake` | The Agent accounts for each original, regressions, new claims and outstanding evidence |
| [08 Rescan verification](08-rescan-verification.md) | `agent-scan-verification` | `agent-scan-comparison` | Each repair receives a fresh comparison and the full baseline survives to final review |

Keep eight implementation reviews. Layer 01 isolates saved-file compatibility,
including v3 export, from qualification. Both export and strict intake need the
same raw input classification before decoding. A separate hotfix would ship
earlier but duplicate that boundary review. Revisit only for an independent release. Layer 02 adds provenance. Through 04 the producer
can supply evidence for comparison. Layer 05 freezes a small interoperability fixture
for both humans and the independent Agent reader. Layers 06–08 are separate
Agent changes. They consume the public fixture without changing signed workflows.
Separating each contract lets reviewers check the producer before trusting a consumer.

## Ownership and data flow

```mermaid
sequenceDiagram
    participant S as Scan
    participant B as Private bundle
    participant H as Reviewer
    participant A as Agent adapter
    participant C as Shared remediation controller
    S->>B: Write findings.json and rendered views
    S->>B: Publish scan-run.json last
    B->>H: Show run conditions and every caller in each group
    C->>A: Supply independently retained baseline and candidate pins
    A->>B: Read both immutable pairs and verify their joins
    A->>A: Compare each original against the candidate and check new observations
    A-->>C: Return evidence, holds and required checks
    Note over C: Review, grants and independent behavior proof stay here
```

```mermaid
flowchart LR
    A[01 Reader] --> B[02 Manifest]
    B --> C[03 Inputs]
    C --> D[04 Coverage]
    D --> E[05 HTML and fixture]
    E --> F[06 Agent intake]
    F --> G[07 Comparison]
    G --> R[08 Rescan verification]
    R -. future signed integration .-> H[Existing controller]
```

## Cross-branch contract

- `findings.json` remains the evidence authority. Preserve current evidence v4,
  presentation v7, request wire version and existing snapshot IDs.
  [01](01-saved-reports.md#decisions-and-invariants) defines the typed joins.
  Show **Finding ID**. Address evidence by report digest and Use ID, and work
  by original report digest and original Finding ID within one pinned baseline.
  [06](06-agent-intake.md#intake-contract) scopes references to a retained run.
  [07](07-revision-comparison.md#matching-and-outcome-rules) derives candidates.
  [08](08-rescan-verification.md#evidence-references) keeps the original ticket
  linked to later observations even after it leaves the queue.
- [02](02-run-manifest.md#public-contract) owns `zazzles.scan.run/v1`, encoding, validation,
  limits and publication. [03](03-inputs-and-scope.md#observations) owns the target and
  applied scope. [04](04-coverage-and-claims.md#evidence-contract) owns claim descriptors,
  coverage and judgment accounting. All layers preserve earlier valid v1 bundles.
  Unknown evidence supports investigation only. A missing field never proves a zero.
- Read claims from persisted IDs and typed fields. The HTML group, SARIF result,
  advisory text, model completion, category and proposed fix cannot establish identity
  or resolution. Keep a deterministic practice finding separate from a model answer.
- The public boundary is saved files. Neither module imports the other's internal Go
  packages. [06](06-agent-intake.md#intake-contract) owns import and eligibility.
  [07](07-revision-comparison.md#comparison-contract) owns relationships across revisions.
  Agent work IDs persist with the baseline. New candidate IDs never replace them.
- Use one remediation controller with distinct Audit and Scan evidence adapters.
  The stack ends at a read-only comparison and verification handoff. No automatic
  closure, edits to a target, permission grants, new decision model, paid evaluation,
  scanner detection changes, replacement graph or Audit changes are in scope.
  Connecting source plans and proofs to signed controller transitions needs a separate
  Agent contract. [The current boundary](audit-review.md#agent-boundary) explains why.

## Required reading

Read the layer being built and its immediate parent contract, then the applicable sections of
[agent instructions](../../../../AGENTS.md#authorization-and-delivery),
[product boundaries](../../../project/implementation-plan.md#product-goals-and-capability-boundaries),
[execution discipline](../../../docs/agent-execution-discipline.md#verification-discipline),
[stack operations](../../../docs/using-gh-stack.md#sync-versus-rebase) and
[contributor checks](../../../../docs/contributing.md#verification).
Verify [standards applicability](../../../standards/index.yaml) against the actual file list.
Apply [package ownership and determinism](../../../standards/code-structure.md#1-package-layout),
[offline tests and evidence](../../../standards/testing.md#7-semantic-adapter-stubbing),
[documentation links](../../../standards/docs-hygiene.md#cross-document-linking),
[spec boundaries](../../../standards/spec-hygiene.md#scope-and-exclusions-are-explicit)
and [PR process](../../../standards/pr-process.md) at delivery.

## Agent implementation rules

The lead owns integration and evidence and assigns one checkout writer at a time. For the
[overnight run](overnight-prompt.md), use independent read-only Spec and Standards
reviewers per layer and an end-to-end verifier at 05 and 08. Freeze the checkout
while they review the same parent and head. Record findings, corrections and
fresh review results against the final SHA. Work serially from the
worktree root. Use `spec-driven`, `gh-stack` and `doc-check`. The Project Owner
sets direction and the human Deliverable Owner decides scope, readiness and merges.
Use the single [execution record](../../../docs/agent-execution-discipline.md#execution-records)
at `.zazz/ephemeral/code-scan-updates-for-remediation-run-log.md`. Read it on resume.
Append the parent and tip SHAs, decisions, first failing test, commands and results,
fixture digests, deviations, manual evidence paths and review findings per phase and layer.
Keep it local. Neither target code nor raw traces belong in this log.

1. Verify the reviewed specification tip or its merged successor using the
   [launch preflight](overnight-prompt.md). Start 01 on its own branch. The
   branch owner alone changes refs. Use one writer, with parallel work confined to
   disjoint patches or checks on copies of the pinned archive. Inspect installed
   stack help and existing metadata before adopting any branch.
2. Start with each specified failing test. Each layer owns its listed paths. Allow necessary same-package helper splits,
   read-observation plumbing and associated tests in the named packages when required
   by the rebased code or size guidance. Record path adjustments before editing.
   This latitude excludes new product behavior, ownership or contract changes. Signatures are starting points except for published formats, flags and
   stated invariants. Record justified internal adaptations. Keep one green feature
   commit per layer where practical. Check identity before committing or pushing.
3. Review `git diff --stat origin/stage...HEAD` cumulatively and the immediate parent diff per
   layer, including shared file hunks. Check untracked files and the staged diff too.
   Fix a lower contract on its owning branch, run `gh stack rebase --upstack` and
   repeat affected tests. After a human merge, rebase the newly exposed bottom on
   `origin/stage`, propagate upward and repeat the scope checks. Inspect sync before
   use because it can push. Verify actual refs and PR bases after any synchronization.
4. Publish only authorized feature heads as drafts with explicit bases. Check
   the actual remote SHA and CI runs. A child without CI needs local gates and
   fresh CI on retarget. Never merge, approve or push to integration.

### Halt conditions and open questions

Record accepted decisions at owner launch. No further
decision is needed for 01 under this plan. Before 02 confirm the opt-in CLI and
profile limits. Before 06 confirm the trusted job-record source and private
retention responsibility for 06–08. A launch explicitly adopting these defaults
suffices. Tracker writes, scheduling, persistent matching IDs and signed integration
require separate scope. Resolve changes with the owner.
Halt the affected layer for missing reference data, scope or standard mismatch, a
required topology or public contract change, three consecutive failures of the same
test or two unsuccessful format corrections. Record the evidence and impact.
Update the owning contract in place for accepted changes and append date, source,
sections, reason and retest scope to its change log. Preserve unrelated edits.

## Cross-branch acceptance

- Run the named tests per layer with `-count=1`. Use offline fixtures, local provider
  stubs and disposable test repositories. Format only changed Go files. Run the
  [repository gates](../../../../docs/contributing.md#verification), including vet,
  build, race tests and the non-race exceptions at 05 and 08. Run focused
  tests, relevant race checks and documentation checks on each layer. Run `go run ./tools/mdlint -all .zazz/specifications`
  and lint each committed layer against its parent with the
  [diff checker](../../../../docs/markdown-linting.md). Record differences in artifact
  size and rendering time on the same nine reports, with the environment and command.
- Each layer's no-drift test requires a clean diff outside its allowlist and inspection
  of any shared file. For each layer’s protected-path command, substitute `origin/stage`
  for the parent once that parent lands. Resolve and record both SHAs first.
  Require the base to equal the merge base. Inspect renames, deletions and new files. A passing path check alone is insufficient.
- At the top rerun the 05 fixture through 06–08 without a provider, source checkout
  for offline rendering, or network. Independent repository binding uses the fixture
  Git repository. Verify no mutation of bundle bytes, application files or controller
  state. Run the two-caller example, scope loss, ambiguous match, unchanged zero,
  new regression and mismatched final-tree cases. Record every hold with its recovery.
- Roll out in table order. Old exports and ordinary three-file runs remain usable.
  Disable manifest generation to restore ordinary output. Preserve old evidence on
  rollback. A consumer missing a required version must request compatible evidence.
  Never regenerate historical provenance from today's checkout.

## Delivery and rollback

Estimated hand-written paths for 01–08 are 9, 10, 37, 19, 12, 12, 9 and 10.
Count the 05 fixture tree separately. Recount each actual parent diff and list fixture and generated paths separately.
Review 03 by read sites and recorder, then verify the seam together.
[Internal sizing](https://github.com/zazzcode/zazzles/issues/150) is a proposal.
[Target refactors](https://github.com/zazzcode/zazzles/issues/157) have separate rules.
Check the depth and scope at 04 before adding the view and consumer.
Preserve each earlier profile and CLI as a usable stopping point. Withdraw
consumers before producers, retain bundles and pins, and disable opt-in generation
if necessary. Recheck ordinary output and the last supported profile after rollback.

## Definition of done

- [ ] All eight parent diffs and contracts agree, with standards and questions resolved.
- [ ] Named tests, fixtures, manual checks, package gates and cross-branch cases pass.
- [ ] The log and per-PR evidence identify the exact producer, inputs and reviewed changes.
- [ ] Independent review findings have dispositions. Human review remains with the owner.

## Agent implementation prompt

For unattended execution use the [complete overnight prompt](overnight-prompt.md).
The short prompt below starts an individually assigned layer.

```text
In code-scan-updates-for-remediation read AGENTS.md and
.zazz/specifications/scan/remediation-reporting/README.md.
Act as sole Lead Agent. Read the assigned numbered spec, its parent and the local
.zazz/ephemeral/code-scan-updates-for-remediation-run-log.md. Use spec-driven,
gh-stack and doc-check. Follow the branch table, standards, scope and halt rules.
Start with the named failing test. Record each phase and prepare the scoped draft
PR evidence. Keep all work in this checkout and leave publication to authorization.
Independent review prompt for each completed layer
Read its contract, parent diff, fixtures and recorded outcomes without editing.
Check the numbered criteria, failure behavior, compatibility and ownership.
Return PASS or FAIL per item with evidence, any missing checks and fixes needed.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#branches-and-review-order). Separate 00 from 01 to protect current guides. Recheck all parent diffs and the two-caller journey.
