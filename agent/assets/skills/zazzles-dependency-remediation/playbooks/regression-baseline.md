# Regression baseline

## Planning card

An audit reads resolved packages; only a functional check shows the application still works.
Plan how it is tested, capture the baseline once on the original lockfile before any change and
freeze how each check is run. The plan defines which checks repeat per batch and when broader
suites run.

Every run that will change a dependency has one baseline item, `W00`, kind `baseline`, ahead of
every other work item. Planning fills in what it will run:

- Read the package scripts, CI workflow, container and deployment files together. Record the
  install command and policy, build and test commands with their working directories, runtime and
  package-manager versions, and each service the tests need with its declared version in every
  environment. Note where CI and deployment differ.
- Pick ordinary operations that reach the dependencies being changed: sign in with a seeded
  account, save a record and read it back in a fresh session, or run a build tool's real command
  on a small fixture. Map each planned unit or parent group to the operation that exercises it,
  or record that none does.
- Record which checks reach a real service and which use test doubles. Prefer a fast check
  at the dependency's ordinary application boundary, such as a direct HTTP request, command
  invocation or persisted read-back. Reuse existing checks that reach the relevant behavior.
  Plan an early tests-only item for behavior gaps that block later items or for a faster check
  of the same named boundary, run on the original dependency tree. Record what it reaches, its
  observed time and any behavior still needing broader coverage. Stack only items that require the
  unmerged test changes.

The baseline never runs a check that delivers an attack payload to a running target or exists only
to prove exploitation, unless the committer approves it for an isolated environment. Otherwise
classify it from its source, record "not run, classified by reading" and plan its retirement or
defensive replacement. An ordinary suite that also holds such assertions is run only on the
committer's C2 answer to a numbered question stating your recommended default and the evidence
(what they do, in-process or network, isolation). Never silently run or skip it.

Apply the phase brief's [test disposition review](../templates/plan-phase.md#test-disposition-review-at-c2)
to baseline entry points. Show baseline commands and the verification schedule at C2. Map checks to item classes or
batches and name the broader suite triggers, such as a runtime or rendering change or a wave
integration gate. Preserve all repository-required checks. Run focused checks first. If the
plan gives no narrower schedule, repeat the approved baseline in full after each work item.
Record any later change to an approved check or schedule at C4.

### W00 setup and exit

The C2-approved Baseline section is the W00 execution contract. Give the W00 owner an ordered
runbook on the pinned starting checkout and unchanged lockfile. For each step, name the exact
command, working directory and variable bindings, expected result, and concrete evidence path
under `.zazzles/runs/<run-id>/baseline/`. Use a disposable runtime and fixture data when needed.
Assign a resource lane with isolation, time and applicable CPU, memory, disk and concurrency
limits under `guides/parallel-work.md`. Keep existing resource ceilings. Mark an inapplicable
step with its reason.

1. **Install.** Bind the approved locked install, runtime and package-manager versions, execution
   environment, and install policy. Record the actual tool versions, input digests and exit result.
2. **Provision.** Bind the config, service versions or images, disposable state, scoped environment
   and endpoints. Record the resources the commands actually create.
3. **Confirm readiness, fixtures and identity.** Name the checks for readiness and actual running
   service identity. Bind fixture initialization and a positive seed assertion. Require their
   expected results before dependent checks start.
4. **Verify.** List the allowed build, ordinary behavior and defensive checks. Give each suite
   a minimum nonzero assertion or case count and each direct check an observable result.
5. **Capture.** Before teardown, retain command and test logs, readiness, seed and identity
   evidence, named case results and counts, exits and harness checksums. Pin the files that
   contain each result, including output from failed or skipped steps. Capture partial evidence
   before cleaning up a failed setup.
6. **Tear down.** Bind teardown commands and expected resource removal after evidence capture,
   including on failure. Record their results separately from the checks.

If an input, binding or command is unsafe or unavailable, name the missing prerequisite, its
pre-gate owner, evidence and due point before W00 runs the affected step. The Lead resolves it
before dependent C3 greenlights. The Lead records the authorized safe substitute with a testable
acceptance criterion, or an explicit blocker with the checks and work it leaves pending.
Use the run's C4 authority for any narrower baseline or pre-existing failure decision before
greenlighting affected work. Record the W00 exit with evidence for each completed step and the
disposition of each unmet check. Work with satisfied prerequisites may continue after the Lead
records that exit.

A planning session stops reading here. Continue below when specifying or implementing.

## Specification

The baseline changes no tracked file, so it needs no work-item specification. Its contract is the
**Baseline** section of the plan approved at C2, filled in from the planning card above. Adding or improving tracked tests is a separate `test` work item with its own specification and PR.

## TDD entry point

After C2, start a fresh implementer for `W00` with `templates/handoff-prompt.md`. On a clean
checkout of the starting revision it installs from the unchanged lockfile with the project's own
locked install command and policies, starts required services with disposable data, and confirms
the seed worked through a known fixture before running any suite.

## Change

The implementer follows the approved [W00 setup and exit](#w00-setup-and-exit) runbook and
writes retained evidence only under `.zazzles/runs/<run-id>/baseline/`. It saves:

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

## Verification

For an authorized teaching-scenario retirement, apply the specific check transition from
`playbooks/teaching-scenario-retirement.md` and retain ordinary behavior and unrelated
assertions. Record both baseline and candidate results so the review shows the reason for
every intentionally changed check.

The baseline is usable when each planned unit maps to at least one check that ran, reached the
dependency and has a recorded result. Check that:

- No suite counted as coverage found zero tests or continued past a failed seed. Such a command
  is recorded as a gap and another check is chosen.
- A repeat run uses the recorded inputs and gives the same results. Confirm versions and
  platforms using actual runtime evidence before claiming equivalence. A shared image name,
  requested platform or host metadata alone leaves actual service parity unverified. Run resource-heavy suites one at a
  time. A timeout under parallel load is a harness finding to retry serially with the original
  limits.
- When the application ships as an image, its normal build context excludes local dependency
  folders and run evidence, and the image's installed package inventory matches the lockfile.

The Lead reads the baseline record, marks each unit's readiness from what actually ran, and
shows any gap before the first specification is greenlit. A narrower baseline approved at C4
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
  production-only install, may verify items in that scope. Mark a unit with omitted checks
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
  offline step. Confirm the working directory holds the installed tool before judging a tool
  failure.
- **Failing or empty baseline.** Return a C4 question with the individual failures. A failure is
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
