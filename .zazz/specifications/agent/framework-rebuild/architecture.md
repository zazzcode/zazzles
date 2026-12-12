# Proposed architecture and shared implementation contract

## Implemented interfaces

The [public architecture](../../../../docs/agent/how-it-works.md) and [contributor guide](../../../../docs/agent/workflow-preview.md) own the current
command sequence, relationship algorithm, evidence limits and source boundaries.
The [installed automation router](../../../../agent/assets/workflow-preview/skills/zazzles-remediation-workflow-preview/automation.md)
owns unattended routing. Keep both aligned with the [documentation gate](acceptance.md).

## Authority and execution

The user's existing coding agent is the Lead. It interprets project intent, selects
strategies, delegates under the effective rules and revisits stalled items. The Go
helper verifies evidence and orders eligible work. Its decisions apply only at
integrated dispatch points. A local CLI cannot prevent arbitrary shell activity.
No extra model, hosted service or background worker is required.

Keep the [current contract](../contract.md), installed checkpoint mode and actual
user permissions. The initial verifier runs offline in observation mode. Separate
plan review, implementation, behavior verification, PR review and publication grants.
A worker cannot author its own independent review. Bind trusted role assignments
and approvals outside worker-authored events. If identity cannot be verified, hold
only actions needing that proof. Never turn an interactive default into implicit
unattended permission.

## Data and transitions

| Object | Minimum fields and validation |
|---|---|
| Run | Schema version, random run ID, parent, source SHA and tree, project inventory, policy source and digest, framework, tool, environment and advisory pins |
| Unit | Ecosystem, project, source, canonical package, exact resolved placement, advisory and scope memberships. Keep records without a proven placement separate. |
| Work | Stable lineage, unit IDs, route, owner, dependencies, shared locks, attempts, review counters, input digest, next action and reason |
| Evidence | Kind, producer identity, inputs, content digest, length, local relative location, scope, result and completeness |
| Event | Monotonic sequence, previous digest, idempotency key, actor, time, action, subject, evidence references and outcome |
| Decision | Allow or deny, reason code, missing proof, invalidated dependents, proposed recovery, owner and state revision |

Use normalized, versioned JSON with unambiguous field ordering and SHA-256 over
specified bytes. Reject unknown mandatory versions, conflicting duplicates, unsafe
paths and missing evidence. Keep secrets out of captures. A digest identifies content,
it cannot prove reviewer identity. Persist large receipts separately and verify before use.

1. Discover the expected inventory before consuming reports. Reconcile baseline units,
   candidate survivors, additions, removals, moves and unknown matches separately.
2. Replay events and validate the dependency graph. Reject cycles and orphan tasks.
   Rank eligible work by policy urgency, prerequisites unlocked, production exposure,
   target impact, risk and stable ID. Log the reason for any allowed override.
3. The Lead chooses the route. Verify prerequisites and reserve the affected files.
   Recheck revision, permissions and digests immediately before the side effect.
   Persist intent first, then observed result. Reconcile ambiguous effects before retry.
4. A successful trial permits planning. Reviewed execution permits verification.
   Verified local remediation and hosted delivery are separate outcomes. Every
   consequential change invalidates dependent receipts transitively.
5. Recompute eligibility after each event. Stop when reconciled or no safe action
   remains. Emit a partial report listing open work, missing access, owner, evidence,
   attempted alternatives and exact resume condition. Reject repeated identical
   failed actions without new input. Never reset budgets by splitting work.

## Recovery routing

| Observation | Required next action |
|---|---|
| Missing text or malformed instructions | Repair the affected document. Preserve independent trial proof. Review changed content within the existing budget. |
| Broken verification or stale base | Repair the check or rebase in isolation and regenerate dependent evidence. |
| Failed resolution or regression | Reject that route. Try another qualified strategy on the same base. |
| Obsolete component or incompatible caller | Open design and coverage tasks exactly once. Schedule missing behavior tests. |
| Review cap reached | Stop that lineage under the current rule. Retain evidence and specify the permitted escalation. Continue independent work. |
| Missing credentials, tool or source support | Record the exact operation and minimum capability needed. Progress other scopes. |
| No viable technical route | Record reproducible negative evidence, alternatives exhausted and a concrete recovery trigger. Keep residual exposure visible. |

## Decisions before activation

The proposed default requests human approval of consequential refactor specifications
before application writes, including authentication, persistence, public API or trust
boundary changes. Design and tests can be prepared within existing permissions.
The owner must settle that default, trusted approval transport, helper distribution
and any changed review limits under [the change rule](../contract.md#11-change-rule).
Until then preserve existing gates. Exercise both policies offline.

## Common definition of done

Every unit includes tests, failure paths, explicit compatibility evidence and an
independent review against the exact diff under applicable rules. Run focused tests
first, then affected Go suites and repository Markdown checks. Record skipped checks
as unverified. Do not treat documentation acceptance as execution evidence.

## Run log protocol

Append UTC entries under the ignored `.zazz/ephemeral/<run-id>/` after verifying
ignore status. Record unit, base, actual model and role when available, inputs, command,
result, receipt digest, mistake, correction, open issue and resume action. Retain
predecessors unchanged. Commit only sanitized synthetic fixtures and durable decisions.
Each unit's change log records revisions and review outcomes separately.

## Candidate v1 implementation boundary

The additive `native-candidate workflow` command reads an operator-pinned genesis,
never learns trust from an event, and keeps private keys outside run storage. Use
Ed25519 over compact canonical Go JSON with fixed field order, a domain string,
the genesis pin, exact predecessor, sequence, event ID, actor, UTC time, action and
typed data. The event's own content hash identifies it in the chain. Re-encoding
validates wire semantics. New input semantics require a version change. The local
operator provisions keys for actual roles. A local process with the same file access
as a key holder can act as that holder, so runtime isolation remains an operator concern.

The first runnable surface is an offline enforcement candidate. It handles verified
attestations issued by separately configured roles, and records execution intent and
outcome at the control boundary. The candidate command can dispatch an exact approved item through native-candidate's
qualified dependency-only writer. It first checks the scope and records an exclusive claim.
Other application effects and live host actions hold until their adapters are qualified.
Callers retain observed results for reconciliation. Receipt adapters apply
the corresponding verifier for source bytes, behavior, Audit and delivery. Unqualified
inputs cannot be elevated solely by possessing a digest.

A finding has a stable intake ID and one work lineage. Dependencies and relative resource
paths are pinned at intake. A refactor diagnosis derives design, coverage and migration
tasks and derives a tests item only when coverage has gaps. Every application writer
requires an independently reviewed exact specification. A human grant is required when
the pinned policy chooses all refactors, or consequential refactors and the recorded
change triggers that policy. Opt-in policy is explicit in genesis. Existing installs
continue under their existing rules pending cutover proof.

Only exact, qualified verification can clear a finding. Combined final proof must cover
the entire objective and all expected scopes on one resulting tree. Technical blockers
stay open with exhausted route evidence and an exact resume trigger. Closed review
lineages retain the cap. The Lead chooses among Go-filtered eligible actions and can
continue unrelated work while a dependency or human approval is held.


## Finding sources and future Code Scan support

The run controller owns finding IDs, work lineage, dependencies, allowed paths, signed
decisions, staged review and approval, write intent, recovery and final reconciliation.
It does not choose an upgrade or interpret a finding's scanner-specific identity.

The dependency evidence profile establishes targets from package, advisory and resolved
placement or record. It qualifies native resolver trials, verifies inventory and the
required Audit scope pairs, and validates exact comparison targets. Audit stays read-only
to the workflow and publishes the inputs the adapter consumes.

A future Code Scan profile can carry the original finding fingerprint, rule or pack
identity, affected source location, and detection coverage required to rerun the check.
Its adapter will verify exact finding resolution and new findings on the same repository
lineage. Use the shared design, baselines, tests, independent verification and human
review for source changes. Missing analyzers, omitted paths or changed coverage remain
visible. The extension can add a profile and evidence types without changing the review
cap, approval binding, event persistence or recovery semantics. Code Scan implementation
is outside this dependency milestone.

## Field evidence incorporated

The consolidated five-application report, Astra 6.3 review, reporting backlog, strategy
patterns, tooling recommendations, issue log and prototype were read from the source
worktree's private review folder. The durable acceptance matrix carries their failure
cases without copying application-specific captures. The highest priority is to prevent
an independently reviewed draft from bypassing a rejected plan. Next are scope receipt
identity, exact target credit, behavior assertions, isolated writes and resumable effects.
The prototype demonstrates safe file reads and digest checks. Its output alone supplies
neither intended scope, validated producer semantics nor clearance.

## Strategy inputs

The Lead starts with a dependency-only clearing release, then considers a bounded
caller migration, then replacement or removal when a maintained clearing release is
unavailable. Audit findings supply candidate versions and source evidence. Audit
maintenance records supply publisher abandonment, version deprecation and the last
observed publication. Use 365 days without a known publication to consider replacement.
A stale installed version alone has a different meaning. Keep missing metadata unknown.
The operator and Lead still assess behavior and select the route.
