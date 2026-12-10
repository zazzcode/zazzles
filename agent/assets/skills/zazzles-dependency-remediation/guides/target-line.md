# Choose the target line when a major is crossed

Load this from the `major` row of `guides/audit-digest.md` and from the decision policy of
`process/03-plan.md` when a plan has to cross a breaking line.

## When it applies

When no major is crossed, the smallest move that clears is the route and this guide does not apply.
`Cheapest route first` is asked before any major. The rules below apply only to a breaking line the
plan still has to cross after that: a `major` row, a runtime move across a major, or a parent-led move
whose parent crosses a major.

## Posture

`.zazzles/config.json` carries `"upgrades": {"posture": "living"}`. The values are `living` and
`frozen`. An absent key means `living`. The plan's Run table states it in an `Upgrade posture` row with
its source: the config value, or `default`.

Posture `frozen`: one candidate, `smallest`. Plan the smallest move that clears and write
`Posture frozen: smallest clearing move.` in `### Target line`.

## Two candidates

Under `living` each crossing has two candidates. Packages that are released and moved together (a
framework, its lint configuration, its required peers) are one crossing.

- `smallest`: the first line that clears.
- `latest`: the newest major line that has a release which is not a prerelease, is not deprecated,
  passes the plan's release-age policy and is not the line's first release (`x.0.0`). For a runtime,
  the newest line in active long-term support.

Derive `latest` from `audit query release` and the registry and record it as `derived by planner`.
When both name the same line there is one candidate and no comparison: name it `latest`.

## Dry-run both

Dry-run each candidate in the disposable clone: preview, install, the project's checks and an audit.
Save the evidence under `evidence/target-line/<package>/<candidate>/`. Record for each the copies
cleared, the override entries left, the deprecated packages left, the refactor size by
`guides/refactor-size.md`, and the line's end-of-support date when the project publishes one
(`not published` otherwise).

## Choose

Choose `latest` when it clears at least every copy `smallest` clears, the project's checks pass and its
refactor is not sized large. Otherwise choose `smallest`. The choice is a row under
`## Decisions taken on a default`, and `### Target line` shows one row per candidate with `Chosen` set
to `yes` or `no`. With no crossing it says `No phase crosses a major.`

## Latest sized large

- A run that reviews the plan first: the owner question, with both sizes, `smallest` as the recommended
  fallback, and only the phases that depend on the answer blocked.
- A just-do-it run: nothing waits. Plan and execute `smallest` in full. Record the later line as a
  decision row that starts `Later line not taken:` with its measured size. The closeout report lists it.

The executor never carries out a refactor sized large.

## A deprecated peer target

The smallest in-range peer move still wins when no major is crossed or the posture is `frozen`
(`guides/audit-digest-detail.md`). In a crossing under `living`, the `latest` candidate takes the peer
to its supported line together with the package that admits it.
