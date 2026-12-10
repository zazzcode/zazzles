# Close out the run

Run closeout when the committer asks for it, when no ready work item remains, or when the run
stops for any reason after a change was made. A run that changed a dependency never ends without a
closeout report. Write `.zazzles/runs/<run-id>/closeout.md` from `templates/closeout-report.md`.

## Capture the final evidence

Verify the integration branch head, the combined candidate described by the last
phase document under `.zazzles/runs/<run-id>/plan/phases/`, and complete the full gates, including the
browser or integration suite. Ask a fresh implementer to produce evidence on the final head
and lockfile. For native audit and functional checks, the last item's verified evidence may
serve when it is for the same head and meets the applicable gates. Collect:

- The native audit in both scopes, all dependencies and production only, with raw output saved.
- The enriched audit with the starting audit's scope, project selection and options. Apply
  Candidate re-audit in `guides/gate-evidence.md` if the plan allows exact-match reuse.
- The functional checks from `playbooks/regression-baseline.md` on the frozen harness.

Use Gate evidence identity in `guides/gate-evidence.md` for final receipts. Record tool
versions, commands, exit results and the lockfile SHA-256 for the starting and final
trees. A native audit that exits non-zero with a valid report is a report with findings. A failed
or partial audit leaves the run not verified.

## Reconcile every record

Start from the first input, not from the work items. Every original record and workspace member
of an audited npm or pnpm project, in production and development scope, gets exactly one final
disposition. So does every finding present now and absent at the start. List projects of other
ecosystems as outside the planner's scope, as the plan records them.

| Disposition | Use when |
| --- | --- |
| `fixed` | No installed path of that package and version remains affected in the audited scope. |
| `partially fixed` | At least one path cleared and at least one remains. List each remaining path and its controlling parent. |
| `blocked with evidence` | An investigation or attempt exists and shows why it could not proceed. Cite it and name the next action. |
| `open` | No completed investigation or attempt. Say what has not been examined. |
| `deferred by scope` | The committer excluded it, with the recorded reason. |
| `newly introduced` | Present after and absent before. Name the change that introduced it. |

Normalize identifiers before comparing. Treat a missing or null alias list as empty, compare an
advisory by any shared ID or alias, and keep a record with no fix target in the ledger. Report
each count with its unit: package and version records, installed paths, distinct advisories,
advisory occurrences, or the native tool's vulnerable package entries. Never place numbers with
different units in one comparison. Confirm the number of dispositions equals the number of
original records plus new ones.

For each advisory family with a residual, record the versions still installed, their paths and
the controlling parent of each.

## Report held items and carry-forward

Held items are their own category in the report, with their prerequisites. Superseded items name
what superseded them. Write `.zazzles/runs/<run-id>/carry-forward.md` from
the items' **Incidental security effects** and the code-level exploit-positive tests left as
`keep (code phase)` (file and scenario), so the code-scan phase verifies and skips what the
dependency routes already fixed. Add the `defer to code scan` rows of every phase, as their own table apart from the fixed weaknesses; the code scan confirms them as known starting points, not as findings already triaged. List every container, network and volume the run created and
confirm each was removed.

Every decision row that starts `Later line not taken:` is listed in the report with its measured size, so
the person can ask for that line in a later run.

## Framework feedback

Under a `Framework feedback` heading the report lists every material finding of the run's plan
reviews (`.zazzles/runs/<run-id>/plan-review-<n>.md`): the round, the finding in one line and its class. `mechanical` is a
finding a structural check of the plan documents could have caught; `judgment` is any other. Say
`No material plan review finding.` when there is none. The list is for the framework's maintainers.
The run changes no installed file.

## Give three separate results

Put these on the first page of the report, in this order, and never merge them:

1. **Objective.** Compare the final evidence with the objective and success condition recorded at
   scope. The verdict is `met`, `partial` or `unmet`. Any in-scope finding the objective required to
   clear and that remains makes it `unmet` or `partial`, however many approved items passed.
   If the objective includes draft PRs, reconcile each planned PR item with its approved draft,
   local package or pending decision. A local package counts as delivery only when the committer
   approved local delivery for that item.
2. **Inventory coverage.** Whether every original record has a disposition, and how many are
   `open`.
3. **Verified items.** Which work items met their own acceptance criteria.

List unverifiable bundled coverage as a residual coverage statement the committer acknowledges.
Report application dependencies, runtime lifecycle, service lifecycle and image or operating
system findings as separate lines. A surface the audit did not cover is `coverage unknown`, with
what would be needed to cover it. It is never reported as clean.

## Assign every residual

For each residual at or above the objective's severity, name the owning work item or
specification and the acceptance check that would close it. When that cannot be written yet, name
the exact evidence or committer decision that is missing and the smallest next step. Move
`open` groups to an investigator before calling the run complete when the objective requires them.

## Independent closeout review

Start a fresh closeout reviewer with `guides/roles.md` and `templates/handoff-prompt.md`. It must
not be the Lead or any implementer of the run. Give it the first input, the first saved plan, the
current plan, the closeout report, the final audit evidence and the objective. It loads the
`zazzles-pr-review` skill's `closeout-review.md` and writes
`.zazzles/runs/<run-id>/closeout-review-<n>.md`.

Correct the report for each finding and record the disposition. A disagreement about the verdict
goes to the committer with both positions. Show the committer the final report and review. The
run is complete when the committer has seen them. Publication of any remaining branch still
follows draft publication and review follow-up.
