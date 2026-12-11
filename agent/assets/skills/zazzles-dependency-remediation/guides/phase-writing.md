# Write the phase documents

Load this when writing a phase document from `templates/plan-phase.md`. `process/03-plan.md` owns what
phases exist; this guide owns what each one says.

## Steps and expected results

Each step gives the working directory, the exact command or the exact edit, the expected result, and
its evidence: the digest row or record field, or the planner's own check with a link to its saved
output. A step's heading says what the step does, not why it is believed safe.

- Every command is written exactly as it is to be typed, with any environment the dry run needed. An
  audit command states that `NVD_API_KEY` is read from the environment, and each audit command in
  every phase is preceded by the check that it is set without printing it (`test -n "$NVD_API_KEY"`,
  or the operator's wrapper copied exactly; the wrapper may come from the request or from the operator's
  environment notes); an unkeyed run must be detectable: after each audit the phase checks that the
  bundle's run record shows the keyed source: `grep -c '"keyed": *true'` on its `raw/run.json` (the
  `nvd` entry of `cache.sources`), expects at least `1`, and stops otherwise. The key and the contents of
  any file holding it never appear in a plan document, evidence file or command line.
- Every expected result is text or an exit status the shown command prints, copied from the dry-run
  output, never paraphrased. A comparison ("compare with phase 00") is a command with its expected
  output. The Undo expected result is the command's output too (`git log -1 --format=%h` equal to the
  previous phase's commit recorded in the phase). A check that fails silently prints its reason, and
  the phase adds the command that shows it.
- Values that are the executor's own are not written literally: commit hashes are captured into a
  file by the step that creates them and compared from it; timing lines and absolute temp paths are
  excluded by the command that prints the expected lines (print only the deciding lines), and the
  phase names any line that is the executor's own.
- Expected output that contains a fence is fenced with four backticks or tildes. A Verify row for
  multi-line output links the saved output file and gives the deciding line.
- A change to a file has one method, the one the dry run used: a patch file under `evidence/` applied
  with `git apply`, or a script kept under `evidence/`, not a choice between a hand edit and a helper.
  Before and after text shown to a reader is copied from the file byte for byte.
- A phase edits documentation only where a statement would become false by the phase's change, and
  lists those edits.

## Code weaknesses in touched code

A dependency phase changes application code only as far as its dependency change requires. It fixes no
code weakness unless its row says `fix in this phase` and the committer's answer or the start request
chose it; the Lead never chooses it on a default. Every phase after `00` has
`## Code weaknesses in touched code` after `## Audit rows and copies`, holding `none` or a table with
the columns `Location`, `Weakness`, `Known from`, `Fix size` and `Disposition` (the lint's `touched-code`).

- A row is owed for each known code-level weakness in a statement the phase rewrites, and in the
  statements left behind where it deletes code around them (a branch collapsed to one arm, a wrapper
  removed). `none` means the phase edits no application source, or the planner looked and found none.
- `Location` is the file and the statement, quoted. `Known from` is `alert` (a code-scanning alert open at
  the base commit, with its rule name), `target` (the target's own documentation or scenario metadata) or
  `reading` (the planner's own reading). `Fix size` is the lines and files the fix would need.
- `Disposition` is exactly `defer to code scan` or `fix in this phase`.
- Known is established so: read the open code-scanning alerts of the base commit when the repository has
  code scanning and the planner's tools can read it, and record in the plan's run evidence that it did or
  why it could not; add what the planner sees in the statements it rewrites. Run no scanner and search
  nowhere else.
- Each row is an option under `### Owner or committer input needed` with its fix size and `Blocks` `none`.
  An unanswered option stays `defer to code scan` and holds no phase. A row marked `fix in this phase` has its edit as steps, with a check that
  fails before the edit and passes after it, and appears under `Incidental security effects` once fixed.

## Preconditions, commit and checkpoint

- Every phase starts with a precondition step that changes nothing: the branch, a clean tree, the
  previous phase's commit and the tools. It also states "expected results assume phases <list>
  applied", since hashes, diff lines and per-phase digests hold only after them. A precondition
  mismatch means stop and report, never `## Undo`.
- `## Depends on` lists functional prerequisites (what the phase needs to work), not the printed
  order; when an earlier independent phase is held, the Lead re-runs the dry run for the held order
  (`process/03-plan.md`).
- The last step of a change phase commits the phase's files. `## Verify` runs on that commit and records its comparison ID after the effect and reproduction checks. `## Checkpoint` is the tag, the
  saved description and, when granted, the push and draft pull request. `## Undo` returns the branch to
  the previous commit of the branch and removes the tag if made.
- `## If a step fails` names, for each step, whether the checkout has been changed by then.
  `## Undo` applies only from the first changing step on. When Verify fails after the commit: run
  `## Undo`, then stop and report.
- `## Undo` returns everything a retry needs to its state before the phase: the checkout, the tag if
  made and any output folder a verify command requires to be fresh (move it aside, or give each
  attempt its own folder name). It names only commits and tags that exist whether or not optional
  earlier phases ran: the branch's previous commit, never a tag of a phase that may have been
  skipped. `## Undo` first checks that the tree's changes are the phase's own (only the files the
  phase names differ) before any destructive command, and otherwise stops.

## Pull-request branches and phases with no commit

After the serial commit, Verify and tag, cut the pull request branch (parallel from the base, stacked
from its parent's branch), apply the phase's own steps there, verify with that branch's expectations,
then return to the serial run branch and restore the installed dependencies to the serial lockfile (the
ecosystem's frozen install) before the next phase. Type each command out with its dry-run output. A
pull-request branch gets no tag, which would change the serial steps' expected tag listing; the branch
itself marks it locally. `## Undo` removes the phase's pull-request branch as well, children first. A
phase that changes no tracked file says "No commit: this phase changes no tracked file" in place of
the commit step, and its tag still marks the checkpoint.

## The audit comparison and what stale means

### Effect check

Pin each objective SHA-256 in an `Objective <filename>` row in the approved Run table, including both final objectives. Check those exact bytes before binding each serial, parallel or stacked attempt. Use a fresh attempt directory on every retry. Review the intended targets beside the phase in plan/phases/<nn>-objective.json. Use a bounded
objective for every promised clear. Each target fixes the project directory, ecosystem, unit
(copy or record), baseline ID and advisory key. Obtain these from the parent audit's query and
descriptive self-comparison. Verify the actual parent revision, lockfiles, capture lineage,
scope and the full target identities against the approved branch-specific dry run before changing
anything. On serial, parallel, stacked or retried execution, self-compare the actual parent bundle
and set only `before_id` in an attempt-local copy of the reviewed objective. If a key disappeared,
changed identity or resolves ambiguously, stop and replan. Preserve the reviewed plan bytes.

Run `audit compare --before BEFORE --after AFTER --objective OBJECTIVE --format summary`.
Use the executed audit of the actual parent for BEFORE and this commit's audit for AFTER.
Exit 2 means a bad request, exit 3 invalid evidence. Both stop the phase. Exit 0 only produces
the answer. Read status, binding and deciding coverage before counts. Require bound evidence,
complete deciding coverage, `objective_result.result` equal to `met_in_compared_state`, zero
`objective_result.regressions` and zero `counts.advisory_transitions.whole.inconclusive`.
An open objective or new advisory stops execution. A no-clear dependency change states why it
has no objective and runs a descriptive comparison with complete status, bound evidence and
zero whole new and inconclusive transitions. A test-only phase names its deciding tests. Begin the explanation with `No objective:`. For native-only runs use the literal Comparison context value `Not verified: audit compare unavailable`, report this disposition in each phase and claim no clears.

An inconclusive verdict, incomparable sides, incomplete deciding coverage or any undecided row
holds the phase. Report `Not verified` with Audit's reason and row IDs to the Lead. This includes
ambiguous_lineage, ambiguous_replacement, binding_conflict, environment_unobserved, severity_unknown,
detector_version_changed, prerelease_successor, predicate_changed, feed_omission_same_version
and binding_unbound. Preserve all other reasons. The summary samples at most eight IDs per category.
Use the same arguments with `--row ID` in place of the format for one detail, or `--format jsonl`
to collect every deciding ID when the sample is insufficient. Report a run-level reason directly
if it has no row. Save evidence separately; quote IDs in the phase.

Record `comparison_id`, status, objective result, regressions and whole cleared, remaining and new
counts by unit (copy and record separately). Report advisory transitions separately: a unit may
remain affected after one of its advisories clears. Label `before_predicate_clears` as the weaker
live-feed `+before_predicate` basis. Without Audit, retain native output and record
`Not verified: audit compare unavailable`.

### Large bounded objectives

When a phase promises many clears, put the complete reviewed objective in the plan and pin its
SHA-256 in the Run table. Use the installed `scripts/compare-batches.py` with Python 3.
In this template, replace the installed skill variable with the actual absolute directory
when rendering the Verify command on one line.

```sh
python3 "$INSTALLED_SKILL/scripts/compare-batches.py" --audit "$ZAZZLES_AUDIT" --before "$BEFORE" --after "$AFTER" --objective .zazzles/runs/2026-12-09-1/plan/phases/06-objective.json --objective-sha256 d076ce30d9bda365d3a73d09a2195946d1b51e679a28d574d3a67dfd46cd23ea --before-id "$BEFORE_ID" --out "$NEW_DIR"
```

Render the actual installed helper path, operator-pinned Audit executable, reviewed run-relative
objective path and literal approved digest. Verify the Git parent, preimages and target identities
against the approved dry run. Supply the resulting saved Audit parent side ID and the exact
executed before/after bundle paths. Allocate a fresh private output directory for each run.

The verifier tries the full bounded objective first. Only Audit's exit 3 for the reconciled
summary exceeding 16 KiB permits splitting. Every child must resolve on the same pair, projects
and scope, with complete deciding coverage, a met verdict and zero regressions. Every approved
target must appear once with its cleared row ID. Take whole-project counts once from the
descriptive comparison. A new or inconclusive advisory anywhere stops verification. Preserve
scope limits and weaker live-feed reasons, even when all promised targets cleared. A failing
singleton or other error holds the phase.

Cite the completed receipt and its Audit comparison IDs. For independent verification rerun the
command on the same inputs and pinned executable into a new directory. Compare the objective
hash, pair IDs, partition, child identities and summary digests to the first receipt. A partial
directory or a collection of individually successful comparisons cannot establish the union.

### Final objectives

The last phase runs the recorded capture command into a fresh folder. Compare the starting audit
with this final audit under separate `bounded` and `threshold` objectives. The bounded objective
contains every promised ledger target mapped to the original baseline and must be met. Omit it
when the plan promises no clears. The threshold objective lists every audited project and member,
with scope `all` and a `severity_floor` of `high`. Run the final threshold directly even when the bounded check uses batches. Verify each independent
install model and the package manager cross-check, reproduction and branch checks as planned.
Apply the phase's binding, coverage, regression
and undecided-row checks to both. Require the threshold to be met unless every qualifying
high/critical affected unit exactly matches a named, approved left-open route. For an open
threshold, inspect the complete advisory detail stream, after-side band and affected units;
a new advisory, missing route, unknown severity or unmatched unit stops verification. Reconcile
moderate/low residuals separately with their reasons. Check the reproduction list and cross-check
a clean result with the package manager's own audit, including any `Copies: partial (<reason>)`
condition.

### Reproduction check

Compare the executed copy set with the saved dry-run list: the planner writes the list from the
bundle with `audit query deps` and `audit query dep <ID>` (the copy lines carry `name`, `version`,
`scope` and `band`; `audit query advisories` caps its copies and is not used), through a small
run-local script kept in the harness (`evidence/harness/`), one sorted line per distinct copy; the same
script produces the executor's list, and a second script prints three lines: the copy count, whether
the copy set matches, and `recommendation drift: none` or the block below.

The audit's proposals for rows the phase has not applied (targets, set-member versions, commands,
alternatives, joint picks) are forward recommendations. They move with the registry and advisory data,
so they are printed as a `recommendation drift` block when they differ from the dry run's digest, copied
to the phase's notes file by a command the phase gives (not by hand), and never stop a phase or trigger
Undo. A drift that touches a target the plan itself pins for a later phase is reported to the Lead in
the final report; the plan's pin stands, because it is what the dry run proved. An example of drift: the proposed version of a set member that a later phase applies moves to a release that passed the release-age floor after the dry run. A new advisory on an
already-affected copy does not change the copy set unless it raises the worst severity; the package
manager's own audit totals (where the project snapshots them) are a project check under (c), and a new advisory stops the effect check even when the copy set matches.

Early check: immediately after each command that resolves dependencies (refresh, add, install with an
edited manifest or override), the phase prints the lockfile hash and compares it with the dry run's, so a
different resolution stops the phase before the long checks. Stale means precisely this: a phase stops when (a) the lockfile after
a resolving command differs from the dry run's, (b) the set of affected copies differs, or (c) a
project check's result differs; it does not stop for recommendation drift. When (a) happens the Lead
has the planner re-run the dry run from that phase on and revise the expected values; phases already
executed and verified stand.

Command blocks are self-contained: each block that needs the operator variables begins with the
assignment lines; a long-running check is started as the document writes it and waited for; the
document gives the completion marker to wait on (a file or a final line), since some executors cannot
block for many minutes.

## Failure routing of the pull-request sequence

- Before anything is created, phase 00's precondition step checks that no local or remote branch and
  no tag matching the run's names already exists (`git branch --list`, `git tag --list` and
  `git ls-remote --heads` when a remote is used, each with the run pattern), expecting nothing, and
  stops otherwise. The plan creates only names it has checked are free.
- `## If a step fails` has an entry for each block of the pull-request sequence (cut, apply, verify,
  return, push, create). A failure in cut, apply or verify ends with the checkout back on the serial
  run branch at its tagged commit with the serial lockfile installed, by commands the phase gives,
  limited to the phase's own files and its own branch. The cut step records the start commit in a
  file; before deleting a branch the phase checks it is the phase's own (its name and the start commit
  the cut step recorded).
- After the push, once a branch is pushed or a draft is open, the executor never deletes the remote branch or closes
  the pull request: it stops and reports the branch and pull request.
- By default a failed pull-request branch does not undo the serial commit when the serial Verify
  passed: the phase is reported "serial verified, pull request not opened", and the run may continue with phases that do
  not stack on it.
- Precondition steps of later phases apply phase 00's tool-acceptance rule (the same command and rule),
  never literal version strings stricter than it. The first step of every phase after `00` names what
  decides it in a sentence starting `Deciding line:` that quotes, in backticks, a line the step's
  commands print for every tool version phase 00 accepts. The quoted line holds no version number;
  a version the output shows is described as the executor's own (the lint's `deciding-line`).
- A push is never a command on its own line. It is the last command of the scrub gate
  (`<gate> && git push ...`, so a failed scrub cannot be followed by the push) or inside a run-local
  script the phase runs; the gate covers the pull request body, the commit messages and the added
  lines of the diff (the lint's `push-gate`).
- A phase that retires a teaching scenario lists every hit of its retirement search under
  `## Audit rows and copies`: a line starting `Retirement search:` that gives the terms, then a
  table with the columns `Hit` and `Disposition`. A disposition is a phase number, `this phase`, or
  `not a statement:` with the reason (the lint's `retirement-hits`).
- Every phase that starts a service checks first that its ports are free and no resource of the run's
  project name is left over (containers: project label; processes: listeners on the run's ports and
  processes whose working directory is the checkout), and tears the services down on a Verify failure before `## Undo`.
- Undo expected results cover the variants the executor can see (for example "no tag to remove" when
  Undo runs before the tag exists).
- Undo after a push keeps the local branch once its remote exists, so a retry does not meet a taken
  remote name with no local counterpart; the phase reports and stops. A retry uses a new suffix decided
  by the Lead.
- A pull-request branch whose stack parent chain equals the serial apply order may be created at the
  serial commit (same tree, no re-apply) instead of re-applying the phase; the pull request then shows
  the serial commit. Other branches are cut and re-applied.
- Compare statuses, not prose: a command whose output varies by host or service (a push prints remote
  hints) prints an exit status line (`...; echo "push exit $?"`) and the phase compares that.
- Timing is evidence: the first step writes the time with `date -u +%Y-%m-%dT%H:%M:%SZ` to
  `evidence/run/phase-<nn>/start.txt` and the last step to `end.txt`.
- The Checkpoint's last line states the end state: the branch the checkout must be on and a clean tree,
  with the command and expected output, so the next phase's precondition is met by construction.
- A Verify row that repeats an earlier step's check names that step or repeats the command; no row is
  left without a command; where a step's output is only displayed, the step says so; where it is
  evidence, the command writes it to a file under `evidence/run/phase-<nn>/`.
- A phase may refer to one run-local script per repeated sequence, kept under `evidence/harness/` with
  its SHA-256 checked in phase 00, taking the phase number and branch names as arguments, with its
  expected output in the phase; the failure routing table is stated once in a run-local file under
  `evidence/harness/` that the phase links, and each phase lists only its own values and deviations.
- The keyed-audit check is the one above; the check is on the bundle's run record, not on the environment.

## Nothing machine-local is published

The pull request body is the checkpoint description rendered for publication: the phase's goal, the
audit rows and copies cleared (package, versions, advisory IDs, severity), the commands run, each
Verify result against its expectation, the audit result after the phase, default decisions taken,
what it leaves open, and the delivery (base, stack parent, files shared with parallel pull requests,
merge-order note). It contains no absolute local path, user or host name, temp directory, tool binary
location, wrapper text, or reference to a credential file; relative repository paths only. The
executor writes it to `.zazzles/runs/<run-id>/checkpoints/<nn>-<slug>.pr.md` and checks it with a
command the phase gives (`grep -n -E` for the home directory prefix, the temp directory prefix and the
operator paths recorded in `context.md`, expecting no match). Since plan documents are not in the
branch, the body does not link to the plan documents. Commit messages follow the same rule.

Plan documents use repository-relative paths; operator-specific absolute paths (the audit binary, the
key wrapper, the disposable-copy root) are reached through variables phase 00's tool check exports and
verifies (`ZAZZLES_AUDIT` for the audit binary, and a wrapper script path). The values are recorded
once in `context.md` and in `## Run`; each phase's precondition step and each later command block that
needs them begins with the same assignment lines, copied, so each step group works in a fresh shell and
a phase read on another machine needs only phase 00's values changed. A wrapper is the operator's
keyed-audit form copied exactly, with the key file reached through a variable.

The commit command gives the phase's message text followed by "plus the executing session's commit
trailer, if its instructions require one, as a final paragraph"; the pull request body template ends
with the line "attribution line of the executing session, if required"; expected results never depend
on them (no body line counts or commit hashes compared), and the scrub check runs after they are added.

In a plan, the planner supplies the body as a template under `evidence/pr-bodies/` and a small renderer or
explicit fill-in lines that take the values the run produced (changed files, moved lockfile entries,
check and audit results); a body pre-written with results is allowed only where the executor's Verify
has already compared those results and stops on any difference.

## Nothing is left to someone

Anything someone must still do before a phase is in that phase's `## Depends on` as a named pending
step with its owner and the evidence it produces, and in the plan's decisions; evidence files hold
evidence only. For a breaking move the breaking-change map cites what was read (release notes,
upgrade guide, type declarations) and what was not. When the publisher's notes could not be read (no
network), the phase says so under `## Depends on` as a pending read, and "proceed on the dry-run
evidence" is recorded under decisions as the default.
