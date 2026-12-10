# Regression baseline

## Planning card

Phase `00` is the baseline, and `process/03-plan.md` owns its steps. It changes no tracked file. The
planner proves its commands in the dry run on a disposable copy; the run on the target is execution.

- Read the package scripts, CI workflow, container and deployment files together. Record the
  install command and policy, build and test commands with working directories, runtime and
  package-manager versions, and each service the tests need with its declared version per
  environment, noting where CI and deployment differ. List any download a check needs (such as a
  browser binary).
- Find checks that compare a committed generated file (snapshot, expectation, hash manifest)
  with current state, and record what each compares (full content including metadata, or a subset).
- Pick ordinary operations that reach the dependencies being changed (sign in with a seeded
  account, save and read back, run a build tool on a small fixture). Map each phase to its
  operation, or record that none does. Prefer fast checks at the ordinary application boundary,
  reuse existing checks, record real service versus test double, and plan an early tests-only
  phase for a gap that blocks later phases.
- Pre-check the audit tool with phase `00`'s tool check: the audit binary's SHA-256 equals the one recorded in `## Run`, and the audit build in the digest header equals the build recorded there.
- For a seed or reset, trace the effective test hook through wrappers to the actual producer. Give
  it two controls through that hook: a successful producer yields the exact fresh fixture state
  the tests need, and a forced failure of the real producer makes the runner fail before dependent
  checks run (an outer-wrapper failure alone does not test a swallowed inner failure). Hold
  affected checks until the runner exposes producer failure. Route a required tracked target
  change to a `refactor` phase.

Run an intermittent check on the unchanged tree N times in the dry run, record the failure envelope, and
choose a deterministic form of the same checks (same files and assertions, no changed timeout or retry)
as the deciding check, recorded as a default. N is 10, and more when the first ten are mixed. A check that starts a server stops the whole process tree it started and verifies the port is free afterwards (`guides/parallel-work.md`). Run ordinary repository checks against disposable services. Classify exploit-positive assertions by
reading and plan a benign ordinary or defensive check for the affected behavior; list the exploit
tests kept for a code phase in `evidence/kept-for-code-phase.md`. Record a predicted failure in phase
`00`'s Verify table and say which later phase is expected to fix it. Without a narrower schedule,
each phase's Verify repeats the baseline checks that reach its change.

A planning session stops reading here. Continue below when specifying or implementing.

## Specification

The baseline changes no tracked file, so it needs no work-item specification. Its contract is the
**Baseline** section of the approved plan. Adding missing ordinary proof on the original dependency
can be a separate `test` item. A tracked compatibility change belongs in its own refactor contract.

## TDD entry point

After plan approval, start a fresh implementer for `W00` with `templates/handoff-prompt.md`. On a clean
checkout of the starting revision it installs from the unchanged lockfile with the project's own
locked install command and policies, starts required services with disposable data, and confirms
the seed worked through a known fixture before running any suite.

## Change

The implementer follows the approved W00 setup and exit runbook in `guides/gate-evidence.md` and
writes retained evidence only under `.zazzles/runs/<run-id>/evidence/run/phase-00/`. It saves:

- Target revision, manifest and lockfile SHA-256, runtime and package-manager versions.
- Each command with its working directory, and the install policy in effect.
- Service images with their digests, the fixture directory, the seed command and a seed assertion
  such as a known record count. When platform or toolchain parity matters, capture the requested
  platform separately from the running process's version and architecture. For a container,
  record the selected image ID and a version or build report from the actual service instance.
  If image metadata and running process evidence disagree, keep both and explain the discrepancy.
- Test names and counts for each suite, and the observable result of each ordinary operation.
- For each command, the exit result of the test process itself and of any wrapper around it.
  A wrapper that fails during cleanup after the tests passed is recorded as both facts.
- For each named check or case, record suite, case or hook, outcome, failure text and the
  evidence location. Distinguish an assertion failure, setup failure, skip, empty suite and
  unavailable runner. Keep overall totals beside the case ledger.
- The native audit output in both scopes, all dependencies and production only, for the starting
  lockfile.

Helper scripts, fixtures and assertions live in one harness directory with a checksum list. That
exact snapshot is used for every later before and after run. A harness change is its own recorded
step, followed by a new baseline run before any comparison.

### Fixture status

Bind the initial seed and each in-scope reset to the effective hook, actual producer command,
fixture identity and isolated service. Trace wrappers that catch errors, ignore nonzero status or
substitute an exit result. Capture the actual producer exit before any wrapper can mask it.
Verify that the runner uses the checked handler, including any replacement of a stock hook.
Use the same checked producer for initial setup and subsequent resets.

Record two controls through the same effective hook. A successful producer must yield the exact
fresh fixture state the tests require. Force the real producer to fail in the isolated harness
with otherwise valid fixture state and require the runner to fail before dependent checks run.
An outer-wrapper failure alone does not exercise a swallowed inner failure. Retain sanitized
producer and runner results, fixture assertions and the control receipt. Filter output before
the wrapper or runner can persist it. If the binding, failure path or capture cannot be proven,
hold the affected checks and their dependent work.

## Verification

For an authorized teaching-scenario retirement, apply the specific check transition from
`playbooks/teaching-scenario-retirement.md` and retain ordinary behavior and unrelated
assertions. Record both baseline and candidate results so the review shows the reason for
every intentionally changed check.

An item's baseline is usable when its required checks ran, reached the affected behavior and
produced recorded results. Record blocked checks with their dependent items. A watcher can use
a benign child to prove startup, restart and shutdown while a blocked database holds session
checks. Preserve each item's required behavior and any repository-required checks. Check that:

- No suite counted as coverage found zero tests or continued past a failed seed. Such a command
  is recorded as a gap and another check is chosen.
- A repeat run uses the recorded inputs and gives the same results. Confirm versions and
  platforms using actual runtime evidence before claiming equivalence. For a nested hook, record
  the resolved executable path and version inside the runner, whether the platform is native or emulated,
  and the actual subprocess result. A wrapper can select a different executable through `PATH`.
  A subprocess stand-in proves the observed invocation or status handling. Live fixture or browser
  behavior needs its own evidence when the item depends on it. A shared image name,
  requested platform or host metadata alone leaves actual service parity unverified. Run resource-heavy suites one at a
  time. A timeout under parallel load is a harness finding to retry serially with the original
  limits.
- Follow Packaging inputs and artifact identity in the W00 runbook in `guides/gate-evidence.md`.
  When the application ships as an image, confirm its installed package inventory matches the lockfile.

The Lead reads the baseline record, marks each unit's readiness from what actually ran, and
shows any gap before the first specification is greenlit. A narrower baseline approved at plan change
names item-specific required checks and comparison-only checks. A full suite can stay in the
comparison even when a reproduced fixture failure prevents a full pass. Preserve the original
tests and timeouts. Match named outcomes and failure text, carry gaps forward, and record
recoveries to pass.

If the project's contribution check runs a formatter or generator, run it in a disposable
export of the exact reviewed revision. Record changed paths and exit results there. Keep those
incidental changes out of the work-item diff and archive or remove the disposable export after
retaining the evidence.

## Escalation

- **Host tool stricter than the project.** When the package manager or runtime available to the
  run refuses the project's normal install because of a default the project never set, for
  example a newer major that blocks remote sources or install scripts, do not add flags to get
  past it. Prefer running the install and checks in the runtime the project declares in its CI or
  container files, in a disposable container, with the project's own defaults. When only part of
  the dependency set is blocked, a narrower install the project already uses, such as a
  production-only install, may verify items whose behavior is available in that install. Mark a unit with omitted checks
  `partial` if other checks prove some of its required behavior, or `none` if none ran. Keep
  items blocked when their required checks are unavailable. Any change of install policy, even for
  one command, needs the committer's own answer.
  State in the specification and pull request which tool wrote the lockfile and which tool
  installed and tested it when they differ.
- **Normal install blocked.** Record the exact failure and keep the project's install
  protections. A filtered or offline materialization may stand in only when every installed
  package is checked against the lockfile by path, version, source URL and integrity, and the
  record states how many lockfile entries were matched and which were left out. Fetch a missing
  cached artifact as the exact locked artifact, verify its integrity value and repeat the
  offline step. Apply Required future evidence in `guides/gate-evidence.md` for offline cache
  compatibility and replay. Confirm the working directory holds the installed tool before
  judging a tool failure.
- **Failing or empty baseline.** Return a question about changing the plan with the individual failures. A failure is
  accepted as pre-existing only when reproduced on the unchanged starting tree, and each accepted
  failure is listed by name.
- **Missing service, binary, fixture or permission.** Record the behavior left unverified and
  the smallest step that would restore the check. Recheck every blocked check when the
  environment changes, for example when a container runtime becomes available, and return the
  affected items to verification.
- **Runtime or service change needed.** It is its own work item. Run the unchanged dependency
  tree on the new runtime or service first and record a separate baseline there before upgrading
  packages.

Never change a timeout, a retry or an assertion to make a later run pass.

## PR

The baseline opens no PR. Its record stays in the run directory, and each work item's
specification and PR body cite the baseline revision, lockfile digest, harness checksum and the
checks they repeated.
