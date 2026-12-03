# Code Scan gaps surfaced by Daybreak

Daybreak surfaced two missed Code Scan patterns in Juice Shop and one opportunity to improve
outbound reporting. Implement the patterns from source evidence, with independent positive and safe
fixtures. Use Juice Shop at revision `f189f52` as a final development-sample regression.

## Specifications and launch order

| Launch | Specification | Deliverable | Dependency |
| --- | --- | --- | --- |
| 1 | [Configured secrets in logs](01-configured-secret-logging.md) | Join configuration provenance, credential use and verified log emission | Existing logging and outbound adapters |
| 2 | [Outbound destination provenance and reporting](02-outbound-destination-reporting.md) | Retain destination provenance and fold equivalent outbound observations in reports | Shares the provenance from 01. The report baseline and grouping tests can start independently |
| 3 | [Credential fields in eager-loaded response records](03-eager-loaded-response-disclosure.md) | Trace related-record fields and their projections into the HTTP response | [Storage identity](../detection-generalization/01-storage-identity.md) and the response-emission and credential-role evidence in [response disclosure](../detection-generalization/07-response-disclosure.md) |

Launch 01 first in `fix-juiceshop-gaps`. Use the existing branch for the implementation sessions
and verify each deliverable separately. 03 can proceed as soon as its prerequisites are available.
Share the model-bound credential evidence with response disclosure spec 07 and implement the
association producer once.

The three implementations were evaluated on the assigned branch. See the
[provider results and remaining gaps](../../../evaluation/fix-juiceshop-gaps-results.md).


## Remaining false-positive specifications

| Launch | Specification | Deliverable |
| --- | --- | --- |
| 4 | [NoSQL operand typing](04-nosql-operand-typing.md) | Preserve scalar behavior and separate selector, operator and update operands |
| 5 | [Path constraint propagation](05-path-constraint-propagation.md) | Preserve guard constraints through verified helper bindings and transforms |
| 6 | [Directory listing disclosure](06-directory-listing-disclosure.md) | Require content or metadata evidence of a disclosure |
| 7 | [Rendered documentation content](07-rendered-document-content.md) | Resolve the actual document and assess the content it exposes |

Specs 04 and 05 were implemented and evaluated before 06 and 07. The regular worktree and
current branch remain the review lane for draft PR #65 to `stage`. Each implementation
and its paid evaluation have separate checkpoints.
[Directory and document results](../../../evaluation/fix-juiceshop-gaps-results.md#directory-and-document-reruns)

## Offline baseline

Code Scan at `3bcae18` on Juice Shop `f189f52` produced 70 outbound observations from 42 distinct
entries at `lib/webhook.ts:18`. All 70 have an environment-origin label and an unresolved async
response gap. The report already groups them into one presented Review row. Spec 02 requires
source-backed origin evidence and checks that grouping preserves distinct claims. The baseline
had no logging candidate in `lib/webhook.ts` and only three input-validation candidates in
`routes/memory.ts`.

## Shared implementation and verification

- Start in the assigned worktree. Read [agent instructions](../../../../AGENTS.md#start-here),
  [execution discipline](../../../docs/agent-execution-discipline.md),
  [the standards index](../../../standards/index.yaml),
  [claim completeness](../../../architecture/evidence-and-claims.md#claim-specific-completeness-and-outcomes)
  and [calibration](../../../../docs/scan/analysis/calibration.md#regression-pairs).
- Derive candidates from verified bindings, operand roles and value flow. Use paired fixtures in
  multiple code shapes, with changes to names, ordering, modules and API forms as applicable.
  Keep target names, challenge labels, expected results and answer keys outside detector inputs
  and assessment evidence.
- Capture an offline baseline before coding. Run the spec's focused tests, relevant adapter and
  pipeline regressions, and the repository's [Go checks](../../../../docs/contributing.md).
  Compare candidates, blockers, assessment eligibility, and presented findings. Record record and
  entry counts separately. Inspect any changes to existing findings and effective judge requests.
- Run each eventual paid calibration only with owner authorization and the planned request preview.
  Keep offline and paid outcomes separate. Record evidence, decisions and remaining misses in
  the ignored `.zazz/ephemeral/fix-juiceshop-gaps-run-log.md`, with a section per specification.
- The Lead Agent can execute the specs directly in the assigned checkout. For 03, apply the review
  and verification requirements in the [response-disclosure series contract](../detection-generalization/contract.md#6-agent-rules-standards-and-documents).
  Review boundaries follow the three deliverables. Any PR targets `stage` and starts as a draft.

## Claim applicability follow-up

An operation is Not Applicable when source evidence rules out a prerequisite for that exact
claim. Verified stored-document operands require no model judgment. Shared participation requires
evidence of the actor, selected record, membership check and write effect. The model evaluates
the operation's policy, and uncertain coverage remains Review. Applicable claims retain their
existing guard and weakness checks.

Acceptance requires renamed positive and negative source fixtures, exact replay validation for
unaffected judgments, and distinct HTML, JSON and SARIF outcomes. The HTML defaults to hiding
Not Applicable rows with a checkbox to inspect them. Filters preserve other records and entry
coverage gaps. [Paid and offline results](../../../evaluation/fix-juiceshop-gaps-results.md#applicability-reruns)

## Scope decisions

| Proposal item | Disposition |
| --- | --- |
| D3. Lossy identity used for ownership | Keep [the known miss](../detection-generalization/README.md#3-no-specification). Existing key anchor is `routes/dataExport.ts:33`. Record `routes/orderHistory.ts:16` and `routes/chat.ts:165-169` as additional evidence when updating the comparison key. Look for other applications where a per-caller selector uses a many-to-one transformation of session identity and compare with a stable identifier before proposing detection. |
| D4. Event fields expanded into CI scripts | A separate spec depends on approval to scan CI workflow files. It would define verified workflow and script locations, trigger availability, event-field control, job privileges and environment-bound controls. |
| Resource limits and upload order | Track the two resource-limit observations as future candidates. Track authentication order and the disk size limit as evidence gaps in the existing upload family. |
| Comparison key and Daybreak reruns | Opening new comparison rows or running Daybreak again is a separate evaluation decision. Keep proposed rows distinct from the baseline and record Daybreak's challenge exclusions if its results enter the comparison. |
