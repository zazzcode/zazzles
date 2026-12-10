# Carry-forward

Save as `.zazzles/runs/<run-id>/carry-forward.md`. A request for a code phase has it seeded at
planning with one row per test listed in `evidence/kept-for-code-phase.md`; otherwise an executing run
writes it. Phase 2 extends it with the code-level weaknesses its routes fixed. Many exploit checks in one file may share a row that names
the file and its describe block.

| File | Check or group | Scenario | Phase that owns it |
| --- | --- | --- | --- |

## Left for the code scan

The `defer to code scan` rows of every phase, apart from the fixed weaknesses above. The code scan
confirms them; they are not findings already triaged. Write `none` when no phase has one.

| Location | Weakness | Known from | Fix size | Phase |
| --- | --- | --- | --- | --- |
