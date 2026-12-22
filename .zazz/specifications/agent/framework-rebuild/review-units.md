# Plan target-app refactors as review units

Source: [Feature #157](https://github.com/zazzcode/zazzles/issues/157). The shared 70/100 pilot
thresholds come from [Feature #150](https://github.com/zazzcode/zazzles/issues/150).

## Scope

Teach the installed remediation guidance to plan substantive target-application changes as small,
installable, tested draft PRs that follow real prerequisites, before any code is written, so a large
PR is never produced in the first place. Extend the existing
[stack check](../../../../agent/assets/remediate/references/stack.md#check-the-layers-against-the-plan) with an
advisory size and depth summary per layer. The target repository's own size, atomicity,
workflow and owner rules take precedence over these defaults.

Owner decisions (2026-12-13):

- The purpose is prevention: the remediation framework must not generate huge drafts that
  overload the independent review agent across review areas. Each unit is sized for one review
  agent in one pass, with one review area where the prerequisites allow.
- The agent plans review units and branch topology before
  implementing. Slicing a finished branch is a last resort, kept as a recovery tool for when
  refactor planning went wrong, and the planning miss is recorded.
- Planning belongs in the refactor planning guidance (migration card and the target-owned
  specification template). Before independent review, a draft with 100 or more counted files
  makes the agent reflect on whether it can be sliced.
- Zazzles' own `AGENTS.md` is unchanged. Development and agent-behavior rules for this repository
  live in `.zazz/standards/`.
- When small layers and the three-layer depth conflict, chain small layers and record a `depth`
  exception. Never fold caller groups into one layer. No `estimate` field in the plan file.
- At 70 counted files the agent starts considering a split into siblings or a stack. Staying
  under 100 files is desired, but not at the expense of overcomplicating the implementation.
  A split that adds adapters, throwaway intermediate states or fragile ordering only to meet the
  number is worse than one larger, coherent draft with a recorded reason.
- Size and depth signals are advisory. Nothing is held and the stack check still succeeds.
  The agent records the reason for each signal in the plan and the draft PR body.
- Exceptions are an optional structured `exception` field on a plan layer, repeated in the PR body.
- Lockfiles are detected by name, limited to the stacks the [project README](../../../../README.md)
  lists as supported: npm, pnpm, Python lockfiles and Composer. Other locks count as ordinary
  files. Generated output is declared per layer with its regeneration command and parity check.
  Anything undeclared stays in the main count.
- The summary is not rename-aware. A rename counts as a deletion and an addition. A rename-aware
  report waits for the pilot evaluation.

Added after the end-to-end dependency run of December 22, 2026, where independent review found
each of these gaps in the drafts:

- The target's checks run on the unchanged base before planning. A committed snapshot that is
  already stale is refreshed in its own prerequisite unit. A test or behavior snapshot that fails
  there is reported and never re-recorded.
- A unit accounts for target rules, probes and expected findings tied to the version it moves.
  An expectation changes only for stale published data, for a check of the vulnerability itself,
  or for a shown library change that weakens no control. Nothing is added to a list of accepted
  advisories, lint errors or type errors.
- Text naming the old version changes with the version. A companion package left behind is named.
- "Independent" siblings are shown by a trial merge of each pair.
- An override's evidence shows the moved copy being loaded, not only a passing suite.
- Severity is stated per advisory.

## Acceptance

1. A plan layer may declare `generated` entries (`path`, `command`, `check`) and one `exception`
   (`class` of `atomic`, `mechanical`, `generated` or `depth`, plus `reason` and `verification`).
   Reject a generated path outside the layer's diff, a duplicate or lockfile path, an empty
   command or check, an unknown class and an empty reason or verification. Plans without these
   fields keep their current result. Readback still compares only the four edge fields.
2. For each layer report `counted` (changed paths, including deletions and lockfiles, minus
   declared generated paths), `lockfiles` and `generated` lists, `depth` (1 for a layer on the
   plan base, parent depth plus one otherwise) and a `signal`: `small` (0–30), `normal` (31–69),
   `warn` (70–99) or `exceeds` (100 or more).
3. Report `advisories` in plan order: `size_warn`, `size_exceeds` and `depth_exceeds` (depth over
   three). An advisory is `excepted` only when the layer's exception class matches (`depth` for
   depth, any other class for size). An exception never changes `state`, readback or other checks.
4. The installed guidance makes planning come first:
   - The skill entry, dependency loop, `stack` and `migration` cards and `.zazzles/SETUP.md` require
     a unit table (branch, parent, prerequisites, review areas, estimated counted files,
     checks, planned exception) before implementation. A refactor keeps it in its target
     specification, which the design review checks. Routine work keeps it in the work record,
     which the `stack` card defines as the lead's plan for the run. Each draft PR body
     repeats its row with the planned estimate and the actual count.
   - A green checkpoint is a commit where the clean install and focused tests pass. When a unit
     passes its estimate or nears 70 counted files, the agent re-plans the remaining work. The
     70 signal starts consideration and is not a hard rule.
   - The stack plan file is built from the unit table as layers get commits.
   - Before a draft is opened, and again before independent review when its head changed, a
     head with 100 or more counted files triggers a slicing reflection. Slicing an oversized
     layer is a last-resort section of the `stack` card, linked from the recovery table. It
     applies at 100 or more counted files, never at the 70 signal. It records the planning
     miss, rebuilds slices on new branches, leaves the original branch untouched, requires
     that the top slice's tree matches and marks an already published original as superseded
     without closing it. A coherent larger layer whose split would only overcomplicate the
     change records an `atomic` exception.
   - The refactor sequence and worked example keep caller groups in their own layers unless
     the groups and the adapter together fit one review pass.
   - The target specification template and index ask for and pin the review-unit plan.
5. User documentation: a `docs/agent` page explains planning, checkpoints, advisory limits,
   counting, exceptions, the pre-review reflection, last-resort slicing and a worked example. The
   remediation guide index and the draft-PR steps link it. Installed copies match.

## Verification

Start red with a fixture plan whose `generated` entry the current checker rejects as an unknown
field. Offline Go fixtures cover 69/70 and 99/100 counted files, a declared generated file that
moves a layer below 70, a lockfile that stays counted, a four-layer plan, a sibling at depth one,
a matching and a mismatched exception, and each rejected declaration. An installed-guidance test
checks the plan-first, checkpoint, pre-review and last-resort phrases in the skill, cards,
`.zazzles/SETUP.md` and the specification template, that the linked `stack` headings exist
and that none of these files states a hard 70-file rule. Run `gofmt`, `go vet` and `go test -race` for `./agent/...`, Markdown lint
on the changed files and `go run ./tools/mdlint -all agent/assets`.

Leave Audit, Code Scan and CI configuration unchanged.
