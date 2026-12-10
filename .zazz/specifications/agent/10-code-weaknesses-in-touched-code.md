# Remediation Framework 10 — Code weaknesses in touched code

**Drafted:** 2026-12-10. The owner asked for implementation the same day; see Record.
**Review shape:** the branch `plan-review-gate-validation` and its draft pull request against
`stage`, shared with the records of the plan review gate validation run.

## Capability

A dependency remediation plan names every known code-level weakness in the application code its
phases rewrite, and says for each whether it is left for the code scan or fixed in the phase. The
default is to leave it. The pull request and the run's closeout carry the rows that were left, so
a code-scanning alert on changed lines is explained and the code scan starts from them.

## Why

Read from the [end-to-end test of 2026-12-10](../../learnings/remediation-framework/end-to-end-2026-12-10.md#code-vulnerabilities-in-code-a-dependency-phase-touches-owner-decision-2026-12-10):

- Juice Shop phase 12 retired a teaching scenario and deleted the scenario branch of a route. The
  statement it kept (request body spread into the render options) is a code weakness and is the
  same at the base.
- The plan did not name it. Neither plan review raised it. The pull request shows a red
  code-scanning check on the changed lines with no explanation.
- No installed rule asks for any of this. The carry-forward list holds only the weaknesses a
  route already fixed (`Incidental security effects`), not the ones left in code it rewrote.

The remediation program already puts code weaknesses in the code scan and code-fix phases
([program phases](../../../docs/agent/remediation-program.md)). What is missing is the hand-off
for code a dependency phase happens to rewrite.

## Scope

Changes are limited to `agent/` (installed skills, tests, test data), `docs/agent/`, this
specification, the series README and the contract's plan format rules. Out of scope: Audit code;
Code Scan; running any scanner during dependency planning; the code-fix phase's own process;
existing pull requests on any delivery repository.

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `R/` is
`agent/assets/skills/zazzles-remediation-plan-review/`. `B/` is
`agent/assets/skills/zazzles-pr-builder/`.

## Rules the skills must carry

1. **Default.** A dependency phase changes application code only as far as its dependency change
   requires. It does not fix a code-level weakness unless the plan row for that weakness says
   `fix in this phase` and the committer's own answer or the start request chose it. The Lead
   does not choose it on a default.
2. **The section.** Every phase document after `00` has the heading
   `## Code weaknesses in touched code`. Under it is either the single word `none`, or a table
   with the columns `Location`, `Weakness`, `Known from`, `Fix size` and `Disposition`.
   - A row is owed for each known code-level weakness in a statement the phase rewrites, or in
     the statements left behind where the phase deletes code around them (a branch collapsed to
     one arm, a wrapper removed).
   - `Location` is a file and the statement, quoted. `Known from` is one of `alert` (a
     code-scanning alert open at the base commit, with its rule name), `target` (the target's own
     documentation or scenario metadata) or `reading` (the planner's own reading of the
     statement). `Fix size` is the changed lines and files the fix would need.
   - `Disposition` is exactly `defer to code scan` or `fix in this phase`.
   - `none` means the phase edits no application source, or the planner looked and found no
     known weakness in what it rewrites.
3. **How "known" is established.** The planner reads the open code-scanning alerts of the base
   commit when the repository has code scanning and the planner's tools can read it, and records
   in the plan's run evidence that it did or why it could not. It adds what it sees itself in
   the statements it rewrites. It runs no scanner and does not search the rest of the
   application.
4. **Offer, not decision.** `plan.md` lists every row under
   `### Owner or committer input needed` as an option, with its fix size. An unanswered option
   stays `defer to code scan` and blocks no phase: its `Blocks` cell is `none`. A row marked `fix in this phase` has its edit as steps of the
   phase, with a check that fails before the edit and passes after it, and appears under
   `Incidental security effects` once fixed.
5. **Pull request.** The body's `Incidental security effects` section lists, apart from the
   effects of the change, each row left as `defer to code scan` for the phases in that pull
   request, under the words `Left for the code scan`.
6. **Closeout.** `carry-forward.md` holds the deferred rows of every phase in their own table,
   apart from the weaknesses already fixed, and the closeout report's carry-forward section
   names them. The code scan treats them as known starting points to confirm, not as findings
   already triaged.
7. **Review.** The plan review checks that every phase that edits application source has rows
   or a `none` it can stand behind (the reviewer reads the phase's edits), that no step fixes a
   code weakness without a `fix in this phase` row and the committer's choice, and that every
   row appears under the plan's input-needed heading. A missing row for a weakness the reviewer
   can see in a rewritten statement is a material finding with fix class `text`.

### Lint

`L/scripts/plan-lint.sh` gains one check, `touched-code`: every phase document after `00` has
the heading of rule 2, followed by `none` or by a table with the five columns whose every
`Disposition` cell is one of the two values. The lint does not judge whether `none` is true; the
review does.

## Where each rule goes

| Rule | File |
| --- | --- |
| 1 | `L/guides/guardrails.md` (one line beside the existing application-code line) |
| 2, 3, 4 | `L/templates/plan-phase.md` (the section), `L/templates/plan.md` (the input-needed line), and the planning file that already tells the planner how to write a phase's edits; a pointer from `L/process/03-plan.md` only if the budget allows |
| 5 | `L/process/07-pull-request.md`, `B/templates/pr-body.md` |
| 6 | `L/process/09-closeout.md`, `L/templates/carry-forward.md`, `L/templates/closeout-report.md` |
| 7 | `R/SKILL.md` (one row in the check table) |
| Lint | `L/scripts/plan-lint.sh`, its tests and test data |
| User guide | `docs/agent/remediation-program.md` (carry-forward list), `docs/agent/running-a-remediation.md` (plan and closeout), `docs/agent/checkpoints.md` (plan approval: the options) |
| Contract | `contract.md`, plan format rules: one sentence naming the section and its default |

The context budgets in `agent/assets_test.go` hold. When a budget trips, the text moves to the
file loaded at its point of use, as the test's comment says; a budget is not raised.

## Acceptance

1. `sh L/scripts/plan-lint.sh` on a plan set whose phase `01` lacks the heading exits non-zero
   and prints a line containing `touched-code` and the phase file's name.
2. The same on a plan set whose phase has the heading and `none` exits zero for this check; so
   does one with a table whose dispositions are the two allowed values.
3. A table with any other `Disposition` value, or with a column missing, fails with
   `touched-code`.
4. Every plan fixture under `agent/testdata` that the existing tests expect to pass the lint
   still passes it.
5. `go test ./agent/...` passes, including the context budget tests, with no budget constant
   changed.
6. `sh agent/install/install.sh --target <a scratch directory> --detected --yes` followed by
   `--verify` reports the installed set complete.
7. Each file in "Where each rule goes" contains its rule; `R/SKILL.md` has the review row.
8. The repository's documentation check passes on the changed documents.

## Decisions

1. **No fix by default, and the committer chooses.** Owner decision, 2026-12-10: code is not
   changed outside a dependency refactor, and when a phase does refactor code the fix is called
   out as an option. Code weaknesses are otherwise the work of the code scan and code-fix
   phases.
2. **No scan during dependency planning.** Owner decision, 2026-12-10. Because a judged scan is
   paid and belongs to the next program phase. Rejected: a Code Scan of the touched files at
   planning time, which is more thorough.
3. **A required section with `none`, checked by the lint.** Because the end-to-end test showed
   planners miss rules the guides state when nothing structural asks for them
   ([Framework 09, Why](09-plan-review-gate.md#why)). A section that must be present makes the
   planner look and gives the reviewer a line to check.
4. **Deferred rows travel with the carry-forward list.** Because that list is already what the
   code scan reads first; a second hand-off file would be one more thing to load.

## Record

Specified 2026-12-10 on branch `plan-review-gate-validation`, at the owner's request, while the
plan review gate validation run's planning was in progress. That run's applications use skills
installed before this change, so its planning and review results do not exercise these rules.

Implemented 2026-12-10 on the same branch.

Refinements made while implementing:

- Rules 2 to 4 are in `L/guides/phase-writing.md`, in a new section placed before the preconditions
  section. `L/process/03-plan.md` has no pointer; its only change is an exception to the line that
  calls other owner input a defect, so the weakness options are not reported as defects. The rule 1
  line in `L/guides/guardrails.md` points to the guide.
- The every-session set has 3 bytes left under its budget, and the plan row has 34, so the guardrails
  line is short and a few words of the surrounding text were trimmed. The `plan.md` skeleton is held
  under its own 3,900 byte limit by widening the existing input-needed row (`<refactor size or code
  weakness?>`) rather than adding a row.
- The lint's `phase-sections` check now expects the new heading after `## Audit rows and copies` in
  every phase after `00`, and the old list in phase `00`. `touched-code` then checks the section's
  content. A table needs the five columns by name, any order, with or without trailing pipes;
  backticks around a column name or a disposition are accepted, as are backticks around `none`, and a table with a header and no rows fails ("write none instead").
- The closeout's second table is a `## Left for the code scan` section of `carry-forward.md`, with the
  columns `Location`, `Weakness`, `Known from`, `Fix size` and `Phase`.
- The review row is named `Code weaknesses` in `R/SKILL.md`.
- `--detected` finds no harness in a scratch directory, so the install check used
  `--skills-dir <scratch>/skills --pointer-dir none` and then `--verify`.
- After review: the rules that limited owner input to a refactor size (the review's `Owner input` row,
  the decision policy and sign-off checklist of `L/process/03-plan.md`, `L/process/01-intake.md` and
  `L/guides/checkpoints.md`, and the plan-set page of `docs/agent/remediation-program.md`) now name
  the code weakness options, and the guide and the review row say an option's `Blocks` is `none`.
  The plan row stayed under its budget, with 4 bytes left.
