# Bug evidence and separate review of test changes

The owner requested one standards and methodology change for Zazzles development. A future discussion of the framework installed in other applications belongs in a proposal only. Existing tests, fixtures, runner behavior, baselines and installed files stay unchanged.

## Acceptance

1. A reviewer can identify when a bug report is a sufficient contract and verify dated issue updates at investigation, changed approach or blocker, and before Ready. The default three implementation attempts and independent review passes are counted separately. The owner merges. Verify the link and resolution after merge.
2. For a static tracing fix, reviewers require a reproducer, a control, evidence for each applicable reader, reasons for exclusions, the shared versus language-specific design decision and a reproducible handoff for each unresolved related defect. Missing evidence blocks Ready.
3. Existing tests remain intact during a repair. An exception needs a separate draft PR with evidence and explicit owner approval before edits. The first line alerts the owner to proposed or actual test changes, and reviewers compare it to the diff.
4. A dated, indexed proposal covers target test additions and changes, intentional flaws, owner authority and unattended execution. No installed behavior or text changes.

## Scope and verification

One branch against stage. The Zazz methodology and execution guide cover responsibility. The standards, index and PR skills define and check evidence. The proposal and existing proposal index describe a separate decision. Originally estimated 14 counted files. The owner requested an independent Zazzles bug standard
so the PR guidance can be reused. Keep the reader comparison in `bug-fixes.md`. Route agents
there at intake, on resume, during investigation and review, and after merge. Register it in
the standards index, types table and context map. Revised estimate 17 counted files.

Run documentation checks, skill front matter and YAML validation, diff and size checks. Review a sample missing comparison, an unauthorized test change and a missing issue comment against the reviewer prompts. Check the proposal index and relative links. Verify the diff contains only this contract, guidance and proposal files. Independent review and CI precede Ready. The owner decides whether to merge.
