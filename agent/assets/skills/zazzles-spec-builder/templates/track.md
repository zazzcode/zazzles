# `<track ID>` track

| Track | Kind | Run | Starts from | Agent | State |
| --- | --- | --- | --- | --- | --- |
| `<track ID>` | `test` or `sequence` | `.zazzles/runs/<run-id>/plan/00-overview.md` | `<link to the first item's row in the integration table>` | `<role and model>` | `planned` |

Save as `.zazzles/runs/<run-id>/plan/tracks/<track-id>.md`. A track is an ordered slice of the
run's one sequence. This document holds only what differs per track; every rule common to all
tracks (start, deliverable, lock rule, gates, entry and exit, agent, handoff prompt) lives once in
the overview's Integration section (the plan set's integration document) and is not restated here. Link the
overview, the owning phase brief and the ledger rows. Starts and apply order live only in the
integration document; the Starts from column below links to it rather than restating a start.

## Items

| Order | Item | Starts from (link to its integration table row) | Lock rule | Specification | Reason for its position | Clears on its start (link) | Branch | PR | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

Write `pending implementation approval` for a specification, branch or PR that does not exist yet.

## Exceptions to the common rules

Select `preserve` or `generate` for each item. For `preserve`, require an unchanged
lockfile from the item's start. Use `preserve` for tests-only work. For `generate`, name the
package manager and link the integration row for the actual starting revision or predecessor head that it uses to generate the lockfile.
The Lead fast-forwards the reviewed result. Never merge locks by hand.

List deviations in generated-file commands, resource lanes or layer scope checks here.

## Status

When draft publication authorizes a stack, add the run, mode and extension row and the **Layers**, **Verification
per layer** and **Changes** tables from the `zazzles-stacked-prs` skill's `templates/stack-map.md`
here.

| Item or layer | Phase | Head | PR | Open findings | Next action |
| --- | --- | --- | --- | --- | --- |

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
