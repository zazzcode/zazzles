# Retire a teaching scenario on the remediation target

## Planning card

Use when an in-scope vulnerable pin or scenario exists for training or scanner evaluation. Apply the authority in `guides/run-authority.md` and confirm whether
dependency remediation, code remediation, or both are in scope. Planning reads the card only; verification is left for later.

1. Pin the named delivery checkout and record the reference lab and revision when known.
   Preserve the reference lab. Record explicit scenario exceptions and any genuine instruction
   conflict at intake. In the delivery fork, an inherited rule describing the reference lab's
   teaching pins does not preserve them.
2. Inventory the scenario's finding IDs, dependency paths or affected code, intended user
   behavior, catalogue entries, generated fixtures and CI expectations. One dedicated
   retirement item per scenario, or per group sharing a fix and verification.
   Generate the list of paths that state the pin or scenario (docs, served pages, package
   descriptions, config comments, wrapper scripts and aggregate runners that invoke a changed test,
   CI, agent rule files) by searching for the pinned versions, advisory or scenario IDs and script
   names, and record the search terms. Keep the list in an investigation report
   (`templates/investigation-report.md`) linked from the ledger item row; specifications link to it. Name any repository rule that would tell a future agent to
   restore the flaw and include it in the item.
3. Specify the version or defensive fix and ordinary security and behavior requirements. Use
   the C2 test dispositions in `templates/plan-phase.md` (a payload test is commented out, not
   deleted) and link the approved rows to the item acceptance criteria. Keep unrelated tests,
   scope and coverage intact.
4. In dependency-only work, leave unrelated code scenarios for a later code phase. When Code
   Scan remediation is in scope, triage deliberately vulnerable code findings as fix candidates,
   reconcile the known scenario inventory with scanner coverage and investigate supported
   findings the scanner missed. Use defensive checks of the repaired boundary, normal operations
   and static evidence. Record incidental code improvements for carry-forward.
5. Preserve historical IDs consumers rely on. Update active metadata, fixtures,
   docs and CI references on the item's search-derived path list. Regenerate affected snapshots from the
   verified repaired result. When a generator makes a new audit request, compare its output
   with the separately validated report before accepting it. Hand edits and blanket disabling defeat this evidence.

A planning session stops reading here; the rest is for verify and review.

## Verify and review

Compare the exact base and candidate. Record ordinary behavior and security checks, generated
fixture changes, the changed scanner expectations, and evidence of finding clearance. For
dependencies apply `playbooks/audit-evidence.md`. For code, run the configured scanner again
on the fixed revision when available and record its scope and any verification gaps. Keep zero
claims bounded to verified scopes. Put any approved preservation or blocked artifact in the
ledger and independent review with its owner and next action.
