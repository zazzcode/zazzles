# `<track ID>` track

| Track | Kind | Run | Starts from | Agent | State |
| --- | --- | --- | --- | --- | --- |
| `<track ID>` | `test` or `sequence` | `.zazzles/runs/<run-id>/plan/00-overview.md` | `<starting commit, or integration head after the previous item>` | `<role and model>` | `planned` |

Save as `.zazzles/runs/<run-id>/plan/tracks/<track-id>.md`. A track is an ordered slice of the
run's one sequence on the local integration branch: `test` for the test-first slice, `sequence` for
the others. It carries work items only; baseline and investigations are gates owned by the overview
and phase brief. A one-item track is valid. Prompts are linked, never restated. Link the overview
and owning phase brief. The track owns order and starts, the phase brief owns test dispositions and
exit criteria, and the greenlit item specification owns the exact change. When C5 authorizes a
stack, add the run, mode and extension row and the **Layers**, **Verification per layer** and
**Changes** tables from the `zazzles-stacked-prs` skill's `templates/stack-map.md` under **Status**.

## Deliverable

One local branch per item, each from the integration head after the previous item. The delivery
form (a stack, or sequential PRs) is decided at C5 under the
`zazzles-dependency-remediation` skill's `guides/pr-topology.md`. Name each PR the track produces.

## Start

The integration branch named by the numbered C2 question. The first item starts at the starting
commit; each later item at the integration head after its predecessor. Write exact commits and
branch names; an unrendered placeholder or "unset" in a delivered plan fails the C2 readiness check.
Placeholders such as `{{BASE}}` belong only in PR bodies.

## Items or layers

| Order | Item | Starts from (commit or branch head) | Specification | Reason for its position | Clears on its start (link) | Branch | PR | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

Acceptance numbers are computed for each item's start from the chained preview in apply order. List
only real prerequisites in the ledger's Depends on; closeout-only gaps are not item dependencies.
A held or failed item is skipped and the plan states the expected results for the chain without it.

## Lock rule

Select `preserve` or `generate` for each item. For `preserve`, require an unchanged
lockfile from the item's start. Use `preserve` for tests-only work. For `generate`, name the
package manager and starting revision or predecessor head that it uses to generate the lockfile.
The Lead fast-forwards the reviewed result. Never merge locks by hand.

## Gates

Link the phase brief's acceptance rows for these items; list no checks here. **Stacked.** Add the
layer's scope command `git diff --name-only --no-renames <layer base>..HEAD`. Name the resource
lane each heavy check uses.

## Entry and exit

Entry: C3 greenlight and the previous item fast-forwarded. Exit: the item reviewed and the
integration head advanced to it.

## Agent

One agent owns the track end to end: implementation, body fixes and CI repair, reporting to the
Lead in about 15 lines per event. Reviews stay with separate reviewers.

## Handoff prompt

At planning write "handoff prompt: written at dispatch"; no prompt file exists before C3. At
dispatch link the prompt rendered from the `zazzles-dependency-remediation` skill's
`templates/handoff-prompt.md`.

## Status

| Item or layer | Phase | Head | PR | Open findings | Next action |
| --- | --- | --- | --- | --- | --- |

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
