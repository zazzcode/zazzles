# Guard expected CI test counts

## Scope

Extend the [saved CI comparison](ci-evidence.md) in a stacked draft.
Repeated runs on the same application can have different test totals even
when each job succeeds. A reviewed minimum protects known coverage without
assuming that every event or configuration has the same count.

## Acceptance

1. Allow a test job in the plan to specify `min_passed` (positive integer)
   and `max_skipped` (nonnegative integer) independently. Without those
   fields keep the existing positive pass and zero failure checks. Reject
   either constraint on a non-test job. Preserve existing input compatibility.
2. Accept a nonnegative `skipped` count in observed test totals. Hold if a
   skip limit is selected and the count is missing. A missing count is
   unknown. Hold negative observations and any limit violation. Apply
   thresholds to the entire job, keeping the individual profile gates.
   When a job reports profile skip counts, require a complete set with the
   exact aggregate. Guard all sums against overflow.
3. Keep existing deterministic issue order, role boundaries, read-only
   behavior and counts for other jobs. A comparison cannot select policy,
   authorize a weaker test or advance a signed workflow.
4. Start red with an existing green wrapper reporting one pass where the
   plan requires two. Test both bounds, missing and negative counts, invalid
   plans, large numbers, profile mismatch and unchanged old inputs. Run
   Agent race tests, vet and Markdown checks. Verify the installed command
   with real saved runs and a failing count control. Require independent
   recheck against the exact parent before draft publication.

The contributor owns Go tests and implementation. The lead owns the operator
guides, field checks, evidence log and release review. Leave other modules
and CI configuration unchanged.
