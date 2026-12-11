# Native dependency candidate evidence

Use this card when the request opts into native candidate planning. C1 records the parent revision,
bounded objective, project and member scope, permitted collateral, and fixture or live evidence
authority. The helper and request cannot widen those decisions.

## Optional helper

Use an operator-provisioned `native-candidate` and matching Audit binary at trusted absolute paths
outside the target. Verify their SHA-256 digests against the operator's pins. Set `ZAZZLES_AUDIT_BIN`
to the verified Audit path. If either tool or the requested isolation profile is unavailable,
record the reason and use the digest-first path in `guides/audit-digest.md`.

Given a strict request bound to the starting Audit bundle and objective, run the helper with
`propose --request FILE --out NEW_DIR`. Keep the result in the private run evidence directory,
outside the trial input and the baseline bundle. Use `inspect --result DIR` to verify a retained
proposal. Read the Audit comparison summary first and retrieve only deciding advisory rows by ID.

When the operator has supplied an independently pinned trial manifest, add `--trials FILE`
and set `ZAZZLES_NATIVE_TRIALS_SHA256` to the operator's digest. Use the same digest
for inspection. Choose one ID from `ranked_eligible_ids` and retrieve its exact patch
and receipt handles with `inspect --result DIR --candidate ID`. Treat alternatives as
separate patches on the same parent. If a phase changes that parent, qualify a fresh
candidate. Record the comparison ID, deciding rows, precision and residual routes in C2.

For the provisioned single-root npm fixture, the operator may pin
`ZAZZLES_NATIVE_OCI_IMAGE_ID` and use `propose --materialize-target DIR` to run the
scheduled trials and issue their evidence. Keep the target on the request's clean
Git parent. Place the result outside the target, and carry the returned trial
manifest digest into inspection. This route accepts only the frozen fixture
inputs. Record `trial_write_rejected` as a hold when an attempt changes a
protected file or writes outside its declared set.

## Verify retained alternatives

Use `solve --plan FILE --plan-sha256 SHA256 --out NEW_DIR` with the operator's
approved plan and independent hash. Each approved alternative holds its own
isolated resolution, bound Audit capture and observed deciding checks. Use a
single verified baseline and frozen feed. Put the result in private evidence,
outside the plan inputs and target.

Pin the relative `path`, file `sha256`, and `objective_id` for each approved
objective. Get each ID from the trusted Audit `compare --format summary` with
the saved baseline on both sides and that objective file. Verify the repair
and production gates against their respective pinned IDs.

Read `result.json` and cite the deciding rows for each hold. A repair gate
hold for a new advisory, expanded affected production reach or an open repair
objective can advance to another approved slot. A failed candidate behavior
check can also advance. Missing or incomparable evidence and an owner-required
slot stop the run. Route remaining findings from the gate's detailed rows.

When the repair and behavior checks pass, use the same pair for the production
threshold. Report a verified bounded repair with an open threshold as held.
A passed solve supplies evidence for ordinary independent review and exact
apply. The solve command consumes saved trials and never dispatches or applies
a recipe. Use a newly approved plan and output directory when re-pinning.

## Route holds

An empty `ranked_eligible_ids` list, `pin_unqualified`, or any held or inconclusive attempt adds
no clearance. Record the comparison ID, deciding row IDs, precision, reason and affected project
or member in the plan. Continue digest-first triage. Give each unresolved critical, high or
known-exploited finding a named phase, prerequisite or owner question. Keep remaining findings in
the closeout ledger.

- Python. Distinguish handwritten pin files from generated requirements and project locks.
  Keep generated files with their producer. Carry `environment_unobserved` forward when present.
- Composer. Preserve root constraints, the PHP and extension platform and the development
  split. Record `flex_equivalence_unknown` when resolution depends on Flex and the run lacks
  paired evidence for equivalence. Route recipes, app configuration and deprecation work
  through the normal reviewed phase.

Without a qualified trial, use the manual phase path, independent review bound to the
exact plan SHA, and Framework 12 whole-project and objective checks. Preserve every hold
and the deciding behavior checks in verification and PR evidence.

For a separately qualified exact item, verify the trusted execution receipt and the
approved item SHA supplied by the operator. Keep the candidate at its exact parent
and retain the plan, spec, scope, prerequisite order and comparison references.
Write the reviewed item at the result root so its receipts resolve against that root.
Use `apply --item FILE --target DIR` only with the pinned approval and execution digests.
Verify the resulting
bytes, run the approved behavior checks, and use the same saved pair for the
whole-project and bounded effect checks.
