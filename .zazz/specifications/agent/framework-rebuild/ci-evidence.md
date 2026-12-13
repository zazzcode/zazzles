# Reconcile CI execution on a dependency draft

## Capability and boundary

Extend [application verification](application-verification.md) with a read-only
`remediate ci PLAN.json OBSERVED.json` command. A host can report success when
every test step was skipped. A repeated job name can refer to a different
workflow, matrix row or event. Keep policy in the reviewed plan and compare
saved observations locally. No workflow evaluation, network access, secrets,
publication, signing or changes to Audit or Code Scan.

## Acceptance

1. Bind both inputs to the same repository and full candidate commit. A plan
   lists the required jobs for a reviewed selection of workflows. Identify each
   by workflow path, event (push or pull_request) and exact expanded job name.
   Require current positive run ID and attempt, and the tested commit. For a
   push the tested commit equals the head. For a PR require its number, exact
   base commit and independently observed tested commit. Reject incomplete or
   malformed expectations. A matching label cannot substitute for a missing job.
2. Match observations one to one. Hold missing, unexpected, duplicate,
   non-successful, stale or unexecuted work. Require every selected step to
   have succeeded. Test jobs must demonstrate positive passes and zero failures.
   For selected profiles require separate counts from each loaded configuration.
   Repeated default runs cannot cover custom profiles. Keep setup and other
   non-test jobs distinct. No optional exclusions inferred from missing input.
3. Emit deterministic sorted issues and an explicit match status. A match
   describes supplied evidence only. It cannot prove host authenticity,
   policy completeness, dependency clearance or release readiness.
4. Start with a failing CLI test. Exercise both events, same display names
   across workflows, matrix rows, stale base or attempt, empty successful
   wrappers, duplicate and missing observations, profile substitution,
   malformed inputs, permutations and absence of writes. Use offline fixtures.
   Verify with `go test -race ./agent/...`, `go vet ./agent/...`, scoped
   Markdown lint and a fresh installation with a saved application run.

## Delivery

A contributor owns Agent Go implementation and tests. The lead owns the
contract, guidance, field rehearsal, final checks and delivery. Obtain
independent review against the exact parent before publishing a stacked
draft above ecosystem qualification. Record red and green runs and held
observations in the private execution log.

## Diagnose held runs

Keep the [count limits](ci-counts.md) and all existing acceptance decisions.
For a unique selected step with a non-success result, retain the step name
in `step_not_successful.detail` and include the supplied `conclusion` when
nonempty. Missing or duplicate steps cannot supply a unique result. A missing
job cannot establish whether an event fired.

Keep `tests_not_passing` and `profile_not_passing` for incomplete or failing
counts. Add `tests_failed` for a positive job failure count and `profile_failed`
for a positive count on a uniquely identified required profile. Report the
profile name in `detail`. Missing, zero or negative counts cannot establish
a failure. Apply these diagnostics only to uniquely matched test jobs.

Start with a CLI control varying only the selected step conclusion. Check
skips, cancellations, failures, unknown results, missing and duplicate rows,
explicit and absent counts, deterministic sorting and a passing control.
Replay a saved job and altered controls through a fresh installation. Use
the same review and verification gates as the original comparison.

## Implementation and review change log

- December 12, 2026. Field verification required distinguishing cancelled
  or skipped work from failed assertions. Extend the held report in a
  separate draft without changing the input or relaxing any gate.
