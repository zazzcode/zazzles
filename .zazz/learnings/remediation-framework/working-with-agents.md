# Working with agents

**Finding.** Independent review of real code paths found defects that tests and implementers missed in almost every slice.
The review also has to be bounded, and it has to happen before the next branch is stacked.

## Reviews

- **Review one draft and fix it before stacking the next.** Owner rule, 2026-12-15. The stack had grown to about twenty
  drafts. Seven had no review, and one conflict with `stage` sat under every later branch.
- **Check three things before calling a pull request ready to merge:** it has a posted review, its checks or local gates
  passed, and it has no conflict. A clean merge state alone is not enough.
- **A stacked pull request compares with its parent.** GitHub can show it as clean while it conflicts with `stage`.
- **Accept known safe forms instead of listing dangerous ones, from the start.** Slices that listed dangerous shapes failed
  review each time on one more shape. Changing two of them to allow-lists in the last round did not save them. The slice that
  named one known safe form per row passed.
- **Three rounds is a useful limit.** It stopped four slices, each with one or two open findings in a code shape not yet
  listed. The owner then chose a model question over more syntax rules.
- **Ask the reviewer to follow the advice literally** and write the code it leads to. That found advice that replaced one
  injection with another.
- **Give reviewers a real server or runtime** when the text makes claims about one. A local MongoDB disproved a sentence
  in the repair advice.

## Isolation

- Put the brief inside the workspace and tell the engineer to read nothing outside it. Check the transcript for paths
  outside the workspace before accepting the work.
- The evaluator and the verifiers may read the answer key. The engineers never do. Fresh scanner evidence may go back to
  them, key-derived findings may not.
- Several agents in one checkout work only when they write to different directories, or read from Git objects.

## Unattended runs

- An agent that treats the scanner as the judge keeps changing correct code. The
  [attempt limit and review log](../../specifications/scan/remediation-strategies/04-attempt-limit-and-review-log.md)
  specify the stop rule.
- Questions that exist only in a chat report get lost. They belong in the log and on the branch.
- Finding IDs change with every edit of the file, and work IDs change with every scanner build. Neither can identify an
  item across attempts.

## Mistakes made, so they are not repeated

- A helper script named like a Python standard module broke another script in the same directory.
- In zsh, `$name:refs` applies a modifier to the variable. Write `${name}:refs`.
- A command that hides its error output can report a push that never happened. Read the remote branch after pushing.
- A merge conflict resolved by keeping one side whole dropped a term the other side had introduced. A test caught it.
- A pull request was called safe to merge because it had no conflicts. It had no review.
