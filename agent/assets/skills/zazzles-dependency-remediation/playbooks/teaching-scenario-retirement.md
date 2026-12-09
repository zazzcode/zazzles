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
   descriptions, config comments, wrapper scripts and aggregate runners, CI, agent rule files) by
   case-insensitive search for: pinned versions, major-line forms ("v13", "13.x"), the package name
   near "pinned", "deliberately" or "must stay", advisory and scenario IDs, script names, and totals
   that will change. Record the terms. Assign every hit to exactly one item or "not a statement of
   the pin". Keep the list in an investigation report (`templates/investigation-report.md`) linked
   from the ledger row; specifications link to it.
4. Items run in sequence, so two items editing one file in order is no conflict. An item owns every
   statement of its own pin or scenario, including lines in files another item will also edit. A
   repository rule that forbids the change (such as a never-upgrade rule) is edited by the first
   item it would block. A line naming two pins is rewritten by the first item truthfully for the
   interim state and finished by the second. The held-items table says which statements remain if
   a later item is held.
5. The closing grep is a floor. Its acceptance row is "every hit the item owns in the path report
   is changed or marked verify-no-change with the reason". Record base hit counts for the item's
   real start (predicted where the start is not the base); a non-zero expected count is valid when
   a named later item owns the remainder.
6. Specify the fix and the ordinary security and behavior requirements using the plan approval test
   dispositions in `guides/gate-evidence.md` (a payload test is commented out, not deleted).
   Preserve historical IDs consumers rely on; regenerate affected snapshots from the repaired
   result. In dependency-only work leave unrelated code scenarios for a later code phase.

A planning session stops reading here; the rest is for verify and review.

## Verify and review

Compare the exact base and candidate. Record ordinary behavior and security checks, generated
fixture changes, the changed scanner expectations, and evidence of finding clearance. For
dependencies apply `playbooks/audit-evidence.md`. For code, run the configured scanner again
on the fixed revision when available and record its scope and any verification gaps. Keep zero
claims bounded to verified scopes. Put any approved preservation or blocked artifact in the
ledger and independent review with its owner and next action.
