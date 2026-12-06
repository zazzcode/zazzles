# Retire a teaching scenario on the remediation target

## Planning card

Use when an in-scope vulnerable pin or scenario exists for training or scanner evaluation. Apply
`guides/run-authority.md` and confirm whether dependency remediation, code remediation or both are
in scope. Planning reads the card only.

1. Pin the named delivery checkout; record the reference lab and revision when known. Preserve the
   lab. Record scenario exceptions and instruction conflicts at intake. In the delivery fork an
   inherited rule describing the lab's teaching pins does not preserve them.
2. Inventory finding IDs, dependency paths or affected code, intended behavior, catalogue entries,
   generated fixtures and CI expectations. One retirement item per scenario, or per group sharing a
   fix and verification.
3. Generate the list of paths that state the pin or scenario (docs, served pages, package
   descriptions, config comments, wrapper scripts and aggregate runners invoking a changed test, CI,
   agent rule files) by case-insensitive search for: exact pinned versions, major-line forms ("v13",
   "13.x"), the package name near "pinned", "deliberately" or "must stay", advisory and scenario IDs,
   script names, and totals that will change (a documented advisory count). Record the terms. Assign
   every hit to exactly one item or "not a statement of the pin"; no open-ended entries. Keep the
   list in an investigation report (`templates/investigation-report.md`) linked from the ledger item
   row; specifications link to it. Name any repository rule that would tell a future agent to restore
   the flaw and include it in the item.
4. Each item gets a closing grep acceptance row: run its pattern on the base and record the hit
   count (so it cannot pass vacuously); the item may edit any path the grep finds.
5. Specify the fix and the ordinary security and behavior requirements, using the C2 test
   dispositions in `templates/plan-phase.md` (a payload test is commented out, not deleted). Keep
   unrelated tests, scope and coverage intact.
6. In dependency-only work leave unrelated code scenarios for a later code phase. With Code Scan
   remediation in scope, triage deliberately vulnerable code findings as fix candidates, reconcile
   the scenario inventory with scanner coverage. Record incidental code improvements for
   carry-forward.
7. Preserve historical IDs consumers rely on. Update metadata, fixtures, docs and CI references on
   the item's path list. Regenerate affected snapshots from the verified repaired result, comparing
   a generator's new audit output with the validated report. Hand edits and blanket
   disabling defeat this evidence.

A planning session stops reading here; the rest is for verify and review.

## Verify and review

Compare the exact base and candidate. Record ordinary behavior and security checks, generated
fixture changes, the changed scanner expectations, and evidence of finding clearance. For
dependencies apply `playbooks/audit-evidence.md`. For code, run the configured scanner again
on the fixed revision when available and record its scope and any verification gaps. Keep zero
claims bounded to verified scopes. Put any approved preservation or blocked artifact in the
ledger and independent review with its owner and next action.
