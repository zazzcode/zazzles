# Retire a teaching scenario on the remediation target

## Planning card

Use when an in-scope vulnerable dependency pin or application scenario exists for training or
scanner evaluation. Apply the authority in `guides/run-authority.md` and confirm whether
dependency remediation, code remediation, or both are in scope. Planning reads this whole card,
which is the plan-and-specify procedure; only verification is left for later.

1. Pin the named delivery checkout and record the reference lab and revision when known.
   Preserve the reference lab. Record explicit scenario exceptions and any genuine instruction
   conflict at intake. When the committer requests remediation in the delivery fork, an
   inherited rule describing the reference lab's teaching pins does not preserve those pins there.
2. Inventory the scenario's finding IDs, dependency paths or affected code, intended user
   behavior, catalogue entries, generated fixtures and CI expectations. Make one dedicated
   retirement item for the affected scenario or a group that shares a fix and verification.
3. Specify the version or defensive fix and ordinary security and behavior requirements. Use
   the C2 test disposition table in `templates/plan-phase.md` for decisions to keep, revise,
   replace, retire or add. Link the approved rows to the item acceptance criteria. A retired assertion that only required insecurity can be
   replaced with focused defensive checks of the intended protection and ordinary workflow.
   Keep unrelated tests, scope, and coverage intact.
4. In dependency-only work, leave unrelated code scenarios for a later code phase. When Code
   Scan remediation is in scope, triage deliberately vulnerable code findings as fix candidates
   on the delivery target. Reconcile the known in-scope scenario inventory with scanner
   coverage and investigate independently supported findings the scanner missed. Use defensive
   checks of the repaired security boundary, normal operations, and static evidence. Record
   incidental code improvements for carry-forward.
5. Preserve historical IDs where consumers rely on them. Update active metadata, fixtures,
   docs and CI references that state the retired pin or scenario. The plan item enumerates those paths. Regenerate affected snapshots from the
   verified repaired result. When a generator makes a new audit request, compare its output
   with the separately validated report before accepting it. Hand edits and blanket disabling
   of checks defeat this evidence.

A planning session stops reading here; the rest is for verify and review.

## Verify and review

Compare the exact base and candidate. Record ordinary behavior and security checks, generated
fixture changes, the changed scanner expectations, and evidence of finding clearance. For
dependencies apply `playbooks/audit-evidence.md`. For code, run the configured scanner again
on the fixed revision when available and record its scope and any verification gaps. Keep zero
claims bounded to verified scopes. Put any approved preservation or blocked artifact in the
ledger and independent review with its owner and next action.
