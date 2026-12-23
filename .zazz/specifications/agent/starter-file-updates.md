# Starter files on an update of the installation

Three small faults from the first end-to-end run, accepted by the owner on 2026-12-23.

## 1. Starter files

The installer kept an outdated starter file without a word, so a project worked with old rules and nobody knew.

- A starter file whose text equals an earlier starter text is replaced by the current one, and the installer prints `update`
  with its path. "Earlier" is every text that the integration branch has had. `agent/install/starters.sha256` lists their
  digests, the current one included; a test fails when a starter changes and its new digest is not added.
- Every other file that differs is never overwritten. The installer prints `keep` with its path and the reason, also for a
  file that cannot be compared, such as one with a second hard link.
- A dry run prints the same and writes nothing. A file that changes between check and write stops the installation, and the
  error names the files that were already renewed.
- The project's list of sensitive fields is only kept and named: its text is generated, so earlier texts are not listed.

## 2. Container images

A Docker build that copies the project folder also copies `.zazzles/` with private run records.
[The install guide](../../../docs/agent/installing.md) gives the lines for `.dockerignore`, and a check that the image needs
nothing from these folders. The installer does not change the project's `.dockerignore`.

## 3. Full review log

The message for a log over 64 MiB told the agent to ask the owner. Most runs are unattended, so it now says what to do next and
to report it in the pull request. The limit and the behavior stay.

## 4. The folder for run records

`.zazzles/runs/` existed and was ignored by Git, but nothing in it said what it is for. The installer now writes
[`.zazzles/runs/README.md`](../../../agent/install/runs/README.md), a starter file like the others: written when missing, renewed
when nobody changed it, kept on verify, rollback and remove. Other files in the folder are not touched, and
`.zazzles/.gitignore` stays as it is.

## Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | Earlier text: updated and named. Edited text: kept and named. Current text: no message. Dry run: nothing written | `TestStarterUpdates`, `TestStarterThatCannotBeComparedIsKept`, `TestStarterChangedDuringUpdate`, `TestRenewedIndexNeedsNoReview` |
| 2 | The digest of each current starter is in the list | `TestStarterTextsAreListed` |
| 3 | The guide has the lines and the check | Read |
| 4 | The message names the next step and the pull request | `store_test.go` |
| 5 | The README is written into an old folder with records, which stay. Git ignores it. An edited one stays. Verify and remove leave it. `remediate review` works beside it | `TestRunsReadme`, `TestReviewCopies` |
