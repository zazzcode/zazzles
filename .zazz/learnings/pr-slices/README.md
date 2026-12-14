# PR slices and file counts

What counting merged history showed when the [PR size limits](../../specifications/pr-size-limits.md)
were set. The numbers are in the [results](../../evaluation/pr-size-results.md). They come from one
run of the counter over 40 merged pull requests on 2026-12-13, with no declarations, and from a
partition of one merged diff by path. No slice was rebuilt and no review time was measured.

## Verdicts

- **A warning at 50 and a cap at 75 rarely fire.** 34 of the last 40 merged pull requests are
  under 50 counted files. Three fall in the warning band and three reach the cap.
- **The lower limits catch what 70 and 100 let through.** A pull request with 99 counted files
  and 196 fixtures only warned under 70 and 100. Under 50 and 75 it is over the cap.
- **Audit 19 fits five slices under the warning.** Whole, it has 176 counted files and 250
  fixtures. Split along the review concerns its own specifications name, the largest slice has
  42 counted files and the largest fixture set has 107.
- **Fixtures need their own count.** They were 250 of Audit 19's 435 files. Counting them in the
  main number would flag slices whose hand-written change is small.
- **The counter matches the host.** Its classes add up to GitHub's changed-file count, apart
  from a renamed and edited file, which it counts twice on purpose.

## Not measured

- Whether five smaller reviews of Audit 19 would have found its later cases sooner.
- How much larger each slice becomes once shared files are edited in more than one slice. The
  42-file slice could cross the 50-file warning.
- How often a generated declaration or an exception is used. None of the 40 had a body to read.
- Stack depth. The counter measures one pull request against one base.
