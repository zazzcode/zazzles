# Execute a phase

One executor applies one phase document exactly, then writes the checkpoint. The phase document is
the work order: the executor needs it, `plan.md` for the run facts and the files the steps name. A
lower-cost model is enough (`guides/roles.md`; start it with `templates/handoff-prompt.md`). Each
phase has its own executor, one writer per checkout, and a separate reviewer for the draft pull
request.

## Before the first step

Check the working directory, the branch named in `## Checkpoint`, a clean tree and that every phase
under `## Depends on` is committed on the branch. Phase `00` creates the branch from the starting
commit; the plan documents, evidence and checkpoint descriptions stay under the ignored
`.zazzles/runs/<run-id>/` and are not committed by default, so phase `00` changes no tracked file (when
the request asks for the plan documents to be committed, phase `00` commits them, scrubbed, and
the plan says so). No secret, `.env` file or raw audit cache is committed. The executor does not
carry out a refactor sized large; it stops that phase until the person's answer and a greenlit
specification exist (`process/04-specify.md`).

## Apply the steps

Run the steps in order, each in its working directory, with the exact command or edit. Step 1
checks the preconditions and changes nothing. A precondition mismatch means stop and report, never
`## Undo`. After each step compare the result with its expected result. When a step fails, or its
result differs, follow `## If a step fails`. When that section is silent, the executor stops that
phase and reports the step, the command, the output and the expected result. It never improvises
another command, a different version or a skipped check, and it never edits the phase document to
fit what happened. Seeing a different resolution or a different audit count than the phase states is
such a difference: the executor stops and reports it (never "close enough"), and the Lead re-runs the
dry run and revises the plan. A recommendation drift (the audit's proposals for rows the phase has not applied) never stops a phase and is copied to the notes file as the phase says; a lockfile, reproduction or project check mismatch stops it. Run the separate effect check in `guides/phase-writing.md` before checkpointing. The last step of the phase commits its files. `## Verify` runs on that
commit: every check must give its expected result, including the audit of the commit. When Verify
fails, run `## Undo`, then stop and report both numbers.

## Commit and checkpoint

A commit message and a pull request body leave the places the phase defines for the executing
session's attribution (a commit trailer, a closing line) when the executing session's instructions
require it; expected results never depend on them, and the scrub check runs after they are added.

Stage only the files the steps changed. After a passing Verify, tag the commit and save the checkpoint description beside the plan as
`.zazzles/runs/<run-id>/checkpoints/<nn>-<slug>.md`: what the phase did, each Verify result against
its expectation, the audit result after the phase and any report. When publishing is granted
(`guides/run-authority.md`), render the description for publication as
`.zazzles/runs/<run-id>/checkpoints/<nn>-<slug>.pr.md` (`guides/phase-writing.md`), run the phase's
scrub check on it, expecting no match, and only then push the phase's pull request branch and open the
draft with the `.pr.md` file as its body, before `gh pr create --body-file` is run. Verify each pull request branch with the expectations that match how it was
cut (the alone-run folder or the serial run), as its `## Checkpoint` says:

```text
gh pr create --draft --repo <owner>/<repository> --base <base-branch> --head <branch> --body-file <checkpoint file>
```

The command has `--repo`, `--base` and `--head` written out from the phase's `## Checkpoint`: the
repository the request names, the base the phase names (the run's base branch, or for a stacked phase
the branch of the phase it stacks on), and never defaults to a fork's parent; the base of a stacked
draft is its predecessor's branch while that is unmerged. The executor never retargets. Pull requests from earlier
runs are left untouched, and a new run uses new branch names. The executor never
merges, marks a pull request ready or pushes to the integration or default branch. When there is no
hosted repository or no grant, the checkpoint is a local commit and tag
(`zazzles/<run-id>/<nn>`) plus the saved description.

## Keep the Lead thin and resumable

After each phase the Lead rewrites `.zazzles/runs/<run-id>/run-state.md` in full (`templates/run-state.md`):
each phase's state, branch, head commit, pull request, open report and next action, and every running
agent. Agent reports are capped at about 15 lines: verdict, commit, deltas and blockers; detail goes
to the checkpoint file. Hand off at about 60% of the context budget or about 15 agent reports, and
write `.zazzles/runs/<run-id>/handoff-<n>.md` from the run state. Record each committer directive in
`.zazzles/runs/<run-id>/context.md` when it arrives.
