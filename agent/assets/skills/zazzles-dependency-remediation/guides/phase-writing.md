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
  or the operator's wrapper copied exactly when the request supplied one). The key and the contents of
  any file holding it never appear in a plan document, evidence file or command line.
- Every expected result is text or an exit status the shown command prints, copied from the dry-run
  output, never paraphrased. A comparison ("compare with phase 00") is a command with its expected
  output. The Undo expected result is the command's output too (`git log -1 --format=%h` equal to the
  previous phase's commit recorded in the phase). A check that fails silently prints its reason, and
  the phase adds the command that shows it.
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

## Nothing is left to someone

Anything someone must still do before a phase is in that phase's `## Depends on` as a named pending
step with its owner and the evidence it produces, and in the plan's decisions; evidence files hold
evidence only. For a breaking move the breaking-change map cites what was read (release notes,
upgrade guide, type declarations) and what was not. When the publisher's notes could not be read (no
network), the phase says so under `## Depends on` as a pending read, and "proceed on the dry-run
evidence" is recorded under decisions as the default.
