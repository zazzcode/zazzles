# Regression cases and delivery order

These are proposed implementation slices and fixture requirements. Only the
[offline Lead verifier](02-lead-orchestration.md) has a first implementation contract.
Scope and approve subsequent changes separately. A passing offline library does not
establish enforcement in the running framework.

## Delivery order

| Order | Deliverable | Release condition |
|---|---|---|
| 1 | Lead state, queue, recovery and decision verifier | Replay synthetic runs. Deny unauthorized transitions, retain unresolved items and continue independent work. |
| 2 | Integrate the Lead with the installed skill, review roles and work-item records | Every action consumes a current decision. A mandatory migration creates design and test prerequisites. Crash recovery cannot lose those assignments. |
| 3 | Shared evidence, preflight, trial and behavior adapters | Validate actual native responses and tool identity. Compare exact locks and behavior, including negative controls, without relying on generated shell predicates. |
| 4 | Draft packaging, publication and restart | Prove create-only and idempotent operation against a fake host. Only then exercise explicitly authorized draft delivery. |
| 5 | Audit output, reporting and evidence coverage | Ship lossless summaries and coverage-first reporting separately from new ecosystem replay support. Preserve every independent hold. |

Audit improvements can proceed in parallel once the evidence interface is agreed. Both
the reporting and execution paths must consume the same verified identities and outcomes.

## Portable test cases

Use synthetic manifests, local fixtures, stub resolvers and fake host responses.
No credentials, production services or exploit-positive examples are needed. Each test
checks the decision and the action trace, including actions that must never occur.

| Case | Input or fault | Expected observation |
|---|---|---|
| Required refactor | Deprecated engine has no maintained upgrade. Caller evidence shows a rendering change. | Finding stays open. Lead creates linked design and coverage assessment. Missing assertions create a tests-only phase before implementation. |
| Existing proof | Frozen checks already exercise both normal and error contracts. | Reuse verified checks by ID. No duplicate test work. |
| Empty green suite | Test runner returns success with zero cases or setup masks a failed producer. | Withhold behavior proof. Create a targeted test or fixture repair. |
| Semantic mismatch | Token issuance succeeds but expiry units change. | Reject on lifetime parity. Require a corrected adapter and the same assertions. |
| Human decision | High-impact policy requires an approved refactor digest. | Permit design and independent work. Block its implementation until approval. Reject stale approval and replay an unchanged approval once. |
| Review repair | Text mismatch, failed guard and failed resolver are issued separately. | Correct the narrative, rerun the affected guard, or replan the route respectively. Do not discard unrelated evidence. |
| Review stop | Round two has a material dry-run issue, or round three still says revise. | No additional round, branch cut or draft from that rejected plan. A new name inherits the hold. Independently approved unrelated work remains eligible. |
| Wrong target | An update removes three unrelated development copies but leaves the selected parser. | Zero target credit. Schedule parent investigation. |
| Watcher choice | The candidate with a larger aggregate reduction brings an affected descendant through another owner. | Reject or qualify by the exact predicate. Verify the alternate with a real benign restart. |
| Scope drift | An affected production copy moves to development unchanged. | Record the scope transition and preserve its open status in the all-scope ledger. |
| Incomplete scope | A valid production report follows a missing all-scope total, or two duplicate receipts omit a required project. | Never infer both scopes passed. Preserve the usable production result. |
| Partial enrichment | One source returned mixed failure and success while another succeeded. | Attribute the failure to its source and apply the declared evidence policy. |
| Unsupported origin | Git requirement first moves, then pins. The installed projection is clean but direct detection fails. | Keep direct and projected results separate. Require immutable provenance and label absent indexing. |
| Artifact identity | A clean lock has unversioned compiled content and no inspected archive. | Report an unknown artifact state and denominators. No blanket clearance. |
| Size limit | A compact comparison overflows only because target results are inline. | Preserve the whole decision and every target in validated detail. Corruption fails closed. |
| Packaging drift | Setup-only files differ from the hosted tree, the base moved or the reviewed body changed. | Require explicit equivalence and exact packed verification. Refuse a stale approval or changed host state. |
| Interrupted publication | Fail or lose the response after packaging, branch creation, draft creation and readback. | Resume only an exact match. At most one branch and one draft. No overwrite or duplicate. |
| Concurrent work | Two workers share a lockfile or one mutates a checkout during capture. | Serialize application, reject mixed receipts, rebase and requalify dependent work. |
| Stalled run | Every remaining action lacks access, approval or an eligible technical route. | Finish partial with a complete disposition ledger. Resume only the affected actions when the specified condition changes. |

## Evaluation

Track original targets, current affected copies or records, verified target clears,
collateral movement, inconclusive outcomes and residuals by cause. Report the following
separately for each ecosystem, run policy and review mode.

- **Safety.** Zero false clearances, unauthorized writes, bypassed approvals, duplicate
  drafts or missed seeded regressions across the regression suite.
- **Orchestration.** Every required migration has a linked design or active investigation,
  every identified coverage gap has an owner, and every stopped item has a retry condition.
  No eligible independent item is stranded by another item's hold.
- **Effectiveness.** Measure time to a verified fix, repeated attempts on unchanged inputs,
  review corrections, tool calls, generated helper scripts and waiting time by cause.
  A policy hold is distinct from a technical failure.
- **Generalization.** Replay the known cases, then evaluate unseen applications without
  disclosing previous candidates or review conclusions to the planning agent. Use
  comparable inputs and behavior checks. Report unsuccessful and partial runs too.

A change is ready for broader use only when the safety and orchestration expectations
hold and its measured benefit survives outside the original examples. The five field
runs are a starting point for evaluation, not a claim of general reliability.
