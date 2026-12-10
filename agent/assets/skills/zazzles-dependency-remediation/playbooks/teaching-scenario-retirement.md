# Retire a teaching scenario on the remediation target

## Planning card

Use when an in-scope vulnerable pin or scenario exists for training or scanner evaluation. Apply
`guides/run-authority.md` and confirm whether dependency remediation, code remediation or both are
in scope.

1. Pin the delivery checkout; record the reference lab and revision when known. Preserve the lab. Record scenario exceptions and instruction conflicts at intake; in the delivery fork an
   inherited rule describing the lab's teaching pins does not preserve them.
2. Inventory finding IDs, dependency paths or affected code, intended behavior, catalogue entries,
   generated fixtures and CI expectations. One retirement phase per scenario, or per group sharing a
   fix and verification; it shares a phase with the dependency move when either order would leave a
   failing check or a false statement. When the search finds no dependency-level teaching scenario, save one
   evidence file with the search terms and its result and add one decisions row saying so.
3. Generate the list of paths that state the pin or scenario (docs, served pages, package
   descriptions, comments, wrapper scripts, CI, agent rule files) by
   case-insensitive search for: pinned versions, major-line forms ("v13", "13.x"), the package name
   near "pinned", "deliberately" or "must stay", advisory and scenario IDs, script names, and totals
   that will change. Give every hit one disposition (a phase, or `not a statement:` and why)
   in the retiring phase's `Retirement search` table (`guides/phase-writing.md`), with the terms.
4. Phases run in sequence, so two editing one file is no conflict. A phase owns every
   statement of its own pin or scenario, including lines in files another phase will also edit. A
   repository rule that forbids the change (such as a never-upgrade rule) is edited by the first
   phase it would block. A line naming two pins is rewritten by the first phase truthfully for the
   interim state and finished by the second.
5. A pin that exists only as statements (no catalog entry, no test) is retired in the phase that
   moves the dependency, by editing the statements. A statement about an expected failing check ("the
   audit exits non-zero by design") is edited in the phase that removes the last intentional pin, with
   wording true before and after. A retired scenario's own exploit check is listed as retired in that
   phase, not under kept-for-code-phase.
6. The closing grep is a floor. Its expected result is "every hit the phase owns in the path list is
   changed or marked verify-no-change with the reason". Record base hit counts at the phase's start; a non-zero expected count is valid when a named later phase owns the remainder.
7. Write the fix and the ordinary security and behavior checks (a payload test is commented out, not
   deleted), listed in phase `00`'s Verify table and `evidence/kept-for-code-phase.md`. Preserve historical IDs;
   regenerate affected snapshots from the repaired result. In dependency-only work leave unrelated code scenarios for a later phase.

A planning session stops reading here; the rest is for verify and review.

## Verify and review

Compare the exact base and candidate. Record ordinary behavior and security checks, generated
fixture changes, the changed scanner expectations, and evidence of finding clearance. For
dependencies apply `playbooks/audit-evidence.md`. For code, run the configured scanner again
on the fixed revision when available and record its scope and any verification gaps. Keep zero
claims bounded to verified scopes. Put any approved preservation or blocked artifact in the
ledger and independent review with its owner and next action.
