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

| Order | Item | Starts from (link to its integration table row) | Specification | Reason for its position | Clears on its start (link) | Branch | PR | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

Write `not yet (C3)` for a specification, branch or PR that does not exist yet.

## Exceptions to the common rules

List only deviations: a lock or generated file that needs the repository's own regenerate command
on an item's start, a gate that needs a different resource lane, a layer scope command for a
stack. Write "none" when there are none.

## Status

When C5 authorizes a stack, add the run, mode and extension row and the **Layers**, **Verification
per layer** and **Changes** tables from the `zazzles-stacked-prs` skill's `templates/stack-map.md`
here.

| Item or layer | Phase | Head | PR | Open findings | Next action |
| --- | --- | --- | --- | --- | --- |

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
