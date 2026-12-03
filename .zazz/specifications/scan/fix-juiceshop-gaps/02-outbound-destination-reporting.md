# Outbound destination provenance and reporting

## Capability

Record what supplies the destination operand of an outbound call and present repeated records for
the same outbound observation as one report row when their security-relevant evidence agrees.
Retain each invocation context for review and machine consumers.

## Required reading

- [Outbound observation contract](../components-03-outbound.md#2-invariants),
  [SSRF analysis](../../../../docs/scan/analysis/ssrf.md),
  [configured-secret logging](01-configured-secret-logging.md#invariants-and-decisions).
- `scan/internal/analysis/outbound.go`, `scan/internal/langjs/outbound_ssrf.go`,
  `scan/internal/report/{grouping,findings,html,sarif}.go` and
  `scan/internal/judge/outbound_components_test.go`.

## Invariants and decisions

1. **Resolve the actual operand.** Existing `OutboundFacts.DestinationOrigin` and the Node
   syntax heuristic already cover some environment reads and defaults. Reuse the origin facts from
   01 and add source-backed destination evidence for environment, configuration library and
   default-bound values. A default is an acquisition step, so record both the default binding and
   the underlying value origin. Keep literal, request-derived, stored/response-derived and
   unestablished origins distinct. For competing paths, preserve their origins and uncertainty.
   Evidence from request body, headers or a later response cannot establish destination origin.
2. **Group equivalent claims at presentation time.** Existing report grouping folds non-request
   outbound records by call site. First record the actual origin, existing group members and
   rendered rows for the baseline. Extend the existing grouping rule to keep distinct operation
   bindings, destination provenance and controls, claim statuses, or destination-affecting
   blockers visible separately. Compare source identity by a stable canonical binding where
   available. Keep the representative and member order deterministic. Ignore invocation ID itself
   and unrelated response-continuation gaps when comparing otherwise equivalent destination
   evidence. When equivalence cannot be established, keep the records distinct.
3. **Retain raw coverage and policy.** Canonical JSON preserves every use, finding status,
   provenance and original gap. Existing group metadata identifies members. In presented
   reports, count raw records and distinct entries separately and include enough source location
   detail to navigate the shared call. A gap in evaluating the HTTP response remains part of the
   raw record and cannot stand in for a destination blocker. Request-derived SSRF candidates
   keep the separate per-path judgment. Observation-only calls remain eligible as role evidence
   for a claim such as configured-secret logging. An assessment policy for operator-controlled
   outbound destinations would require its own claim and contract.

## Scope and review shape

Use Node's existing bound outbound operations and consume the provenance from 01. Change only
outbound facts, their Node producer and evidence projection, relevant reporting paths, and their
tests in `scan/internal/{analysis,analysispacks,langjs,parse,report,judge}/`. The CLI architecture
fixture baseline records the expected outbound report and SARIF changes. Update the
[outbound contract](../components-03-outbound.md), its [architecture section](../../../architecture/analysis-packs.md#boundary-and-ownership)
and the [SSRF detection-capabilities page](../../../../docs/scan/detection-capabilities/server-side-request-forgery.md)
to explain destination provenance and its difference from SSRF judgment. Document grouping and
raw context retention in [result interpretation](../../../../docs/scan/interpreting-results.md). Reporting
applies to every adapter supplying equivalent evidence. Existing language support and scope for
SSRF, browser requests, response tracking and network/deployment behavior stay governed by their
own contracts. Use the [shared review plan](README.md#shared-implementation-and-verification).

## Acceptance criteria and test strategy

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Direct reads, aliases and omitted defaults retain source-backed provenance at the destination slot. Literal overrides, request-controlled arguments, unrelated configured body data and unresolved aliases have their own origins. | `TestOutboundConfigurationOrigin` with multiple HTTP clients, sibling calls and shadowed configuration sources. Include a branch with distinct possible origins. |
| AC2 | Repeated invocations with equivalent destination evidence produce one presented row and retain every raw member. A different origin, binding, status or destination-relevant control or blocker is visible. | `TestOutboundObservationGrouping` in report tests. Check deterministic representatives, raw JSON IDs and membership, distinct entry counts and HTML/SARIF row counts. |
| AC3 | Relevant SSRF paths and assessment eligibility retain their behavior. Outbound response-flow gaps remain visible on the raw records. Equivalent observations do not require model calls. | Existing outbound component tests, SSRF policy tests and an offline baseline diff. |
| AC4 | For `lib/webhook.ts:18` at the plan's pin, default-driven contexts with equivalent destination evidence present once. If the baseline already presents one row, this case proves parity and the mixed case proves the grouping correction. | Record the raw contexts, distinct entry count, presented rows, destination origins and response-flow gaps before and after. Include at least one separate equivalent call in generic fixtures. |

## Verification evidence

The generic fixtures cover verified clients, defaults and explicit overrides, mixed origins,
unresolved alternatives, and report grouping across repeated invocations. At Juice Shop
`f189f5212`, both the spec 01 baseline and the spec 02 scan have 70 webhook observations from 42
entries and one presented Review row. The new records trace the environment read and helper
default at line 14. All 70 retain their raw response coverage and have zero destination blockers.
All 347 candidate IDs and 277 unrelated candidate records were identical across the two scans.

## Execution, done and halt conditions

Capture the baseline first. Start with the failing mixed-evidence grouping fixture in
`TestOutboundObservationGrouping`. Implement origin evidence against 01's shared fact, then
update the report equivalence rule and verify the view and raw exports. Compare unrelated report
families and the offline sample. The plan's completion record includes AC1–AC4 and any justified
changes to outbound baselines. Halt if grouping would hide a distinct path or lose a status,
source location or invocation from canonical JSON. Verification is offline.

## Implementation session prompt

Implement 02 in `fix-juiceshop-gaps` with the provenance from 01. Read this contract and the shared
plan, capture the baseline with both raw and presented counts, and start the mixed-evidence fixture.
Record the verification and sample comparison in the shared run log.

## Implementation and review change log

No implementation changes recorded.
