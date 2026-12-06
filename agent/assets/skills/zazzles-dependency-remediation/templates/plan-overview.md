# `<run-id>` plan overview

| Run | Phase | Ledger | Version | State |
| --- | --- | --- | --- | --- |
| `<run-id>` | `<program phase>` | `.zazzles/runs/<run-id>/plan.md` | `<n>` | `draft`, `in review` or `approved at C2` |

Save as `.zazzles/runs/<run-id>/plan/00-overview.md`. This is the one plan document the Lead keeps
in context, with the context file and `.zazzles/runs/<run-id>/run-state.md`. Link to detail
rather than copying it.

## 1 Summary

State the phase goal, the counts with their units, and the expected number of tracks and pull
requests.

## 2 Authority and directives

Quote the request and objective, delivery target and revision, the source and bounds of
authority, and any C5 or C6 answers. Record the reference lab and explicit scenario exceptions
when applicable, and link the context file's
**Committer directives**.

## 3 Ledger to zero

| Record or path group | Controller | Route | Clears on its base | Track | Item |
| --- | --- | --- | --- | --- | --- |

Every original record or path has a route and a track. No row is unowned. Cite the chained
lockfile-only preview that reaches zero.

## 4 Track map

| Track | Kind | Base | Depends on | Risk class | Items or layers | Deliverable | Document |
| --- | --- | --- | --- | --- | --- | --- | --- |

Kind is `test`, `parallel` or `stacked`. Add a short diagram of bases and stacks when it helps.

## 5 Execution order

List the tracks that run together, the resource lanes (one browser or integration suite at a
time, a cap on concurrent installs) and the wave boundaries. Each wave boundary is also a session
handoff point.

## 6 Merge order

Supersets first, then each stack bottom up. List held and combined-candidate-only items
separately, with the prerequisites each waits for, and superseded items with what supersedes them.

## 7 Integration gate

Link `.zazzles/runs/<run-id>/plan/integration.md`: apply order, chained lock regeneration, the
final enriched and native audits in every scope, the full gates and the independent review of the
combined candidate.

## 8 Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
