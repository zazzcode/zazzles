---
name: zazzles-remediation-plan-review
description: "Independently review a written dependency remediation plan and its phase documents against the Dependency Audit bundle before plan approval. Run the structural lint, check the content rules, and give a ready or revise verdict with findings tied to plan lines."
---

# Independent review before plan approval

Review in a fresh context, separate from the planner: you wrote neither the plan nor an earlier
review of it. Review the whole plan as it stands and never read an earlier review
(`.zazzles/runs/<run-id>/plan-review-<n>.md`), whichever round this is. The Lead supplies the run directory
(`.zazzles/runs/<run-id>/` with `plan.md`, `plan/phases/` and `evidence/`), the audit bundle, the
pinned target and framework revisions and the request's authority. Keep the target, plan and bundle
read-only. Use static inspection, the retained evidence and `audit query` on the bundle; the review
does not run the application or the plan's commands.

## 1. Run the lint

Run the `zazzles-dependency-remediation` skill's `scripts/plan-lint.sh` with `sh` on the run
directory. Each failing line is a material finding that names a check ID and a file. Fix nothing yourself.

## 2. Check the content

Read the bundle first: `audit query validate --bundle <folder>`, then `digest.md` whole, and open
`dependencies.jsonl` records only for the decision set and the rows a finding needs. Confirm the
digests in the plan's `## Run` match the bundle files. Then check:

| Check | What to verify |
| --- | --- |
| One disposition | Every digest row, set member and left-open group has one ledger line and one disposition, a phase or `left open`. Copies sum to the affected total, and each phase's `## Audit rows and copies` agrees with the ledger |
| Critical and high | Every critical and high copy, and every known-exploited copy, is cleared by a phase or left open with a route that a phase applies. A moderate or low copy left open states why it is not reached, from the record's `usage` |
| Order | Phases follow the digest's printed order; a `needs:#n` row follows that row's phase; joint members share one phase; each phase's predicted copies cleared and open equal the digest's `Clears` and `Open` in that order |
| Contradictions | There is no contradiction: no two steps move a package to different targets; no step undoes another; `## Undo` reverses exactly the steps; a later phase does not invalidate an earlier `## Verify`; Summary, Counts, ledger and phase tables agree |
| Unused removed | Every `remove-unused` row has a removal step backed by the planner's own search, and nothing is removed that the usage evidence does not support |
| Depends and Blocks | `## Depends on` lists only real prerequisites (`needs:#n`, a parent that moves first, shared state, a joint member), never the printed order alone. A phase waiting for a person blocks only phases that list it; the Blocks cell lists exactly those, the Summary shows the held end state, and the dry-run audit is of the real execution order |
| Owner input | Only a refactor size is asked, apart from the code weakness options (Code weaknesses below). Each refactor entry has sizes, a recommended answer and the phase it blocks; a code weakness option blocks no phase (`Blocks` is `none`). Any other owner input is a material defect. A refactor sized large is not scheduled for execution; a small one lists every edit with before and after text |
| New audit outputs | Each output present in the bundle is used as the `zazzles-dependency-remediation` skill's `guides/audit-digest.md` says, or its absence is explained: `Alone`, `Clears`, `Leaves`, `Open`; the flags; `template_unverified` replaced by an ecosystem-file command; `step`, `owner-upgrade` and `owner-override`; `joint_clears` and `action.with`; each hold code; `remaining_selectors`; a vendored group and its route; a projected alternative; `release_age_policy` and `release_too_new`; the usage `fallback`. A plan that re-walks paths or re-researches targets the digest states is a defect |
| Delivery | Every change phase has a Delivery value with its reason. Every `parallel` phase has alone-run evidence (`evidence/dry-run/alone-<nn>/`) and no functional prerequisite beyond the baseline; every stack follows `## Depends on` and is as short as the dependencies make it; `### Pull requests` states shared files and merge order; nothing is called `parallel` without the alone-run |
| Audit comparison | Check that no phase's deciding comparison includes forward recommendations (verify actual-parent effect objectives, met verdict, zero regressions and holds; `copies.txt` checks reproduction); each resolving command has the early hash line; drift is written by a command to the notes file and never stops a phase |
| Target line | Each phase that crosses a major has its candidates in `### Target line`, the `evidence/target-line/<package>/<candidate>/` folders exist, and the choice follows the target-line rule (the `zazzles-dependency-remediation` skill's `guides/target-line.md`); the Run table has the `Upgrade posture` row |
| Pull-request sequence | For the pull-request sequence: phase 00 checks that the run's local and remote branch and tag names are free and stops otherwise; every phase's `## If a step fails` covers cut, apply, verify, return, push and create; cleanup returns to the serial run branch at its tagged commit, deletes only a branch that is the phase's own (name and recorded start commit), and never deletes a pushed branch or closes a pull request; a failed pull-request branch leaves the serial commit and is reported "serial verified, pull request not opened"; later preconditions use phase 00's tool-acceptance rule, not stricter literal versions; a phase that starts a service checks ports and leftovers first and tears down before Undo; Undo covers "no tag to remove" |
| Phase safety | Step 1 of every phase is a precondition step that changes nothing, and a precondition mismatch means stop and report, never `## Undo`; `## If a step fails` says per step whether the checkout has changed; `## Undo` checks the tree before a destructive command; each audit command in every phase is preceded by the key check and followed by the keyed-run check on the bundle's run record, after every audit command in every phase, including the baseline and the final verification; no pending step outside the plan (a read, a decision or a review that someone must still do is under `## Depends on` and in the decisions) |
| Commands | Each phase has dry-run evidence that matches its command text, or says `Not verified` with a reason. Every step has a working directory, an exact command or edit, an expected result and evidence |
| Baseline and final | Phase `00` records the install policy and build and test results, finds checks in the manifest, CI files and README, and provides each external service or marks the check `not run` with the reason. The last phase runs the same audit command and compares the copy set and the package manager's own audit |
| Dry-run audit | The saved dry-run digest exists, the `Dry-run audit` row of `## Run` names it, and it matches Counts and each phase's open after; any difference from the starting digest is under decisions with an Audit gap line. Or the row says why the audit could not run |
| Audit gaps | Collect every decisions row whose Decision starts with `Audit gap:` into the report as a list for the audit's maintainers |
| Deciding line | The first step of every phase after `00` has its `Deciding line:` sentence, and the line it quotes is one the step's commands print for every tool version phase 00 accepts, never one that holds only for the planner's own tool release |
| Push gate | Every push is the tail of a gate that fails closed (a failed scrub cannot be followed by the push), and the gate covers the pull request body, the commit messages and the added lines of the diff |
| Retirement search | A phase that retires a teaching scenario has its `Retirement search` table, the hits are the search's own (rerun the terms on the pinned target), and a retired scenario's own test is a hit with a disposition, not left active |
| Size | When reviewing, report phase document sizes; flag a phase above 12,000 bytes whose bulk is a sequence repeated in other phases (a run-local script under `evidence/harness/` with its SHA-256 checked in phase 00 keeps the executor's path short). This is a note, not a lint failure |
| Code weaknesses | Every phase that edits application source has rows or a `none` you can stand behind (read its edits); no step fixes a code weakness without a `fix in this phase` row and the committer's choice; every row is under the plan's input-needed heading, with `Blocks` `none`. A weakness you see in a rewritten statement with no row is a material finding, fix class `text` |
| Secrets | No key, `.env` value or raw audit cache appears in the plan or its evidence; the NVD key is read from the environment |

Read each phase as a lower-cost executor would: any analysis, version choice or interpretation left to
the executor is material. For a seed or reset check, trace the effective hook to the actual producer
and require fresh expected state and a control that propagates real producer failure; masked
producer failure on a runnable path is a material defect. For a test change, check that the checks
reach the behavior and fail on a plausible fallback. If code remediation is in scope, also verify the
Code Scan report, its pinned revision and the carry-forward list.

## 3. Give the verdict

Return `ready` only when the lint passes, every check above has evidence and no material defect
remains. Return `revise` otherwise; each finding names a plan line: the file, the heading and the
line, quoted, with what is wrong, the evidence (a digest row, a record field or an evidence file) and
the correction or decision needed. Mark a finding material when it can change scope, safety, order
or a gate result, and minor when it leaves those intact. Name the verified plan digest, the checks
legitimately left to the dry run or to execution, and any limit of the review.

Name the SHA-256 of the `plan.md` you reviewed and the round number the Lead gave you. Give each
material finding a `fix` class: `text` when it is corrected by editing plan or phase text or one
harness script, with no change to any lockfile hash, tree, copy count, phase order or delivery;
`dry-run` for anything else. The class decides whether a second revision is allowed: there are at
most three rounds, and after round 2 the planner revises again only when every material finding is
`text`. When the `## Revisions` table shows a revision that followed `text` findings, check that no
prediction changed with it (hashes, copy counts, phase order, delivery); a prediction changed after
`text` findings is a material finding.
