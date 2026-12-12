# Code Scan automation pass

Use the operator's configured Code Scan workflow and existing findings. The preview
journal currently accepts only the dependency profile. Keep the following record
in the calling job's private code ledger. It is a handoff format, never input to
`workflow init`, `audit-intake`, `audit-compare` or `native-apply`.

## Intake and selection

Record the repository, exact revision, saved report digest, scanner version,
configuration, included and excluded surfaces and any failed checks. For each
finding preserve its source ID, rule, location, relevant behavior, owner, prior
decision and evidence reference. Reconcile the carry-forward list from dependency
work. Keep known issues missing from a later report open for independent review.

Group by shared implementation or contract only when the same change addresses
the affected paths. Keep each original ID. For example, two callers that share a
validation function may share a design. A third caller with different boundary
requirements needs separate verification. Compare a local correction, shared
refactor and component replacement against the required behavior and rollback cost.

## Execute within the job's authorization

1. Freeze ordinary success and error behavior for each affected interface. Add
   defensive regression assertions for the expected protection. Use
   `native-candidate workflow behavior-plan --input PLAN.json` and
   `native-candidate workflow behavior-check --input OBSERVATIONS.json` for
   compatible parity tests. These validate observations supplied by the harness.
   Record intentionally changed behavior separately from parity.
2. For a refactor, write the design, caller inventory, migration order, API tests
   and rollback. Get independent review and any required exact-spec human approval.
   A refactor request keeps every associated finding open.
3. Use the authorized source-editing workflow on an isolated candidate. If no
   writer is authorized, retain the reviewed plan and request that capability.
   Continue unrelated items. After interrupted work, inspect the actual diff and
   rerun checks before continuing.
4. Rerun the approved Code Scan checks on the combined revision with comparable
   coverage. Reconcile every original ID against its original behavior and current
   location. Check for regressions, renamed files, suppressed checks and lost
   coverage. Require independent review of the change and protective assertions.
   Requalify dependency evidence on the combined revision for mixed runs.

## Handoff example

| Field | Example |
|---|---|
| Source and finding | Code Scan, F17 |
| Candidate and proof | Exact commit, original report digest, test and rescan references |
| Decision | Held because one caller was excluded from the candidate check |
| Owner and recovery | Application maintainer restores that caller to scope and reruns the approved check |
| Retry trigger | Comparable report for this candidate with the caller covered |

Keep verified repairs, pending approvals, disputed findings, exceptions and
technical blockers separate. A clean total, moved location or exception alone
cannot verify a repair. Return the ledger and remaining actions to the
[automation router](automation.md). No dependency receipt closes this lane.
