# Working rules for reviews, models and runs

## 1. Capability

The written rules say how the owner works since 2026-12-23. Each rule stands in one document, and the others link it.

## 2. Requirements

1. **Review passes.** At least two. The last one finds nothing that needs a change, and nothing is changed after it. At most
   four; if the fourth still finds something, the lead tells the owner what is open and proposes to split, simplify or do one
   more pass. Owner: [PR process](../../standards/pr-process.md#review-passes-run-in-series). Unchanged: sizes, passes in
   series, every finding but sand is fixed, extensions become issues, and another approach when the same problem comes back in
   another form. The earlier trial of two passes, the lead's check in place of a pass, and the fifth pass as a checkpoint are
   removed.
2. **Models.** One table for Anthropic, OpenAI and Google Gemini, with the family name and "latest available", never a version
   number. Owner: [models for each role](../../standards/project-preferences.md#models-for-each-role). It replaces "Fable
   reviews; Opus fixes". It permits no paid call.
3. **Improvement loop.** A run tests the installed remediation skill alone. The requirements 16 to 18 of its
   [contract](zazzles-improvement-loop.md#3-requirements) hold the detail.
4. **Terminal cheat sheet.** `.zazz/docs/terminal-cheat-sheet.md` replaces the Worktrunk cheat sheet. It has a section for
   each purpose, with one copy block for each command, and keeps the Worktrunk content. The command that updates the local
   `stage` stands first. Tables hold no commands to run, because GitHub gives them no copy button. An index
   links the sections, background stands in an appendix, and a note at the top says not to change the layout. New is the section on disk space. It has
   no command that deletes temporary session folders or the module cache.

## 3. Acceptance

| Check | Requirement |
|---|---|
| No live document names the trial, a lead's check in place of a pass, or a fifth-pass checkpoint | 1 |
| No live rule names a model for a role outside the table, except the application agent of the improvement loop, or a version number for an agent | 2 |
| The names and roles in the table agree with the vendors' own model pages, read on 2026-12-23 | 2 |
| The acceptance of the improvement loop's contract | 3 |
| Every command of the old sheet is in the new one. Commands that change nothing were run; the pull request names the rest | 4 |
| No live link to the old sheet; `mdlint`, `prsize`, `go test ./tools/docguard ./agent/install`, and every changed link and anchor | all |

## 4. Out of scope

Measured results, dated records and finished contracts. The installed remediation skill. The model that judges findings in
Code Scan.

## 5. Open for the owner

The owner named Neon and Hydrogen for Google Gemini. Carbon for the most difficult work is the lead's proposal.
