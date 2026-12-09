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

## Preconditions, commit and checkpoint

- Every phase starts with a precondition step that changes nothing: the branch, a clean tree, the
  previous phase's commit and the tools. It also states "expected results assume phases <list>
  applied", since hashes, diff lines and per-phase digests hold only after them. A precondition
  mismatch means stop and report, never `## Undo`.
- `## Depends on` lists functional prerequisites (what the phase needs to work), not the printed
  order; when an earlier independent phase is held, the Lead re-runs the dry run for the held order
  (`process/03-plan.md`).
- The last step of a change phase commits the phase's files. `## Verify` runs on that commit and its
  last row is the audit of that commit compared with the saved per-phase dry-run digest, then ends
  with the audit result after the phase (rows cleared, copies open). `## Checkpoint` is the tag, the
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
key wrapper, the disposable-copy root) are recorded once in `context.md` and in `## Run`, and phase
commands refer to them through variables phase 00's tool check exports and verifies (`ZAZZLES_AUDIT`
for the audit binary, and a wrapper script path); each phase's precondition step repeats the
assignment lines, so a phase read on another machine needs only phase 00's values changed.

## Nothing is left to someone

Anything someone must still do before a phase is in that phase's `## Depends on` as a named pending
step with its owner and the evidence it produces, and in the plan's decisions; evidence files hold
evidence only. For a breaking move the breaking-change map cites what was read (release notes,
upgrade guide, type declarations) and what was not. When the publisher's notes could not be read (no
network), the phase says so under `## Depends on` as a pending read, and "proceed on the dry-run
evidence" is recorded under decisions as the default.
