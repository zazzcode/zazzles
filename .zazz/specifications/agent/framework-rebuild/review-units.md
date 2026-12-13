# Split target-app refactors into review units

Source: [Feature #157](https://github.com/zazzcode/zazzles/issues/157). The shared 70/100 pilot
thresholds come from [Feature #150](https://github.com/zazzcode/zazzles/issues/150).

## Scope

Teach the installed remediation guidance to split substantive target-application changes into
installable, tested draft PRs that follow real prerequisites. Extend the existing
[stack check](../../../../agent/assets/remediate/references/stack.md#verify-the-plan) with an
advisory size and depth summary per layer. The target repository's own size, atomicity,
workflow and owner rules take precedence over these defaults.

Owner decisions (2026-12-13):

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
4. The `stack` and `migration` cards describe review units, counting, sibling and stacked
   choices, the four-step refactor sequence, per-head evidence, cross-area review and the
   worked example. Installed copies match.

## Verification

Start red with a fixture plan whose `generated` entry the current checker rejects as an unknown
field. Offline Go fixtures cover 69/70 and 99/100 counted files, a declared generated file that
moves a layer below 70, a lockfile that stays counted, a four-layer plan, a sibling at depth one,
a matching and a mismatched exception, and each rejected declaration. An installed-guidance test
checks the card phrases. Run `gofmt`, `go vet` and `go test -race` for `./agent/...`, Markdown lint
on the changed files and `go run ./tools/mdlint -all agent/assets`.

Leave Audit, Code Scan and CI configuration unchanged.
