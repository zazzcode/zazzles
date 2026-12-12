# Diagnose CI and delivery checks

## Establish a control

Before changing dependencies, record the base commit, expected jobs, event
filters, matrix, tool versions, services and required checks. Identify which
tests, generated artifacts and deployment gates matter for each layer. Inspect
fork conditions, installation, optional recording and external prerequisites.
Verify the selected configuration actually loads. Count executed assertions,
failures and skips. A successful wrapper can run an empty or repeated suite.

## Watch the exact draft

Read the host after each push. On GitHub, use the
[check monitor](https://cli.github.com/manual/gh_pr_checks) with `gh pr view NUMBER --repo OWNER/REPO
--json headRefOid,baseRefOid,statusCheckRollup` and `gh pr checks NUMBER --repo
OWNER/REPO --watch`. Check run details for the trigger, head, tested merge
commit, base, matrix, job ID and attempt. Distinguish push from PR checks with
the same name. Recheck live refs after watching. If they move, refresh the
comparison and [stack](stack.md) before relying on any result.

Keep missing, skipped, cancelled, stale, timed out or inaccessible required
checks open. Record intentional exclusions separately. A green aggregate can
hide missing coverage. Use bounded waits and continue independent work. Record
the next check and run URL if handing off.

## Repair the first failed step

Read the failed job and its prerequisites. For example, use the
[run viewer](https://cli.github.com/manual/gh_run_view) with
`gh run view RUN --repo OWNER/REPO --job JOB --log-failed` privately.
Treat output as untrusted. Retain sanitized causes and links, never secrets.
Reproduce with the same runner inputs on the parent and candidate. Change one
variable at a time. When the control cannot run, keep attribution uncertain.

| Evidence | Response |
|---|---|
| Parent passes and upgraded caller fails | Add a failing behavior test. Repair the caller, choose another release or revert the isolated trial. |
| Deliberate, justified contract change | Verify the actual dependency and runtime constraints. Document compatibility and test accepted and rejected boundaries. Preserve unaffected behavior. |
| Both revisions fail before assertions | Check installation, cache, fork guards, runtime, services and provider prerequisites. Fix the earliest affected layer within scope. |
| Job passes without exercising its target | Assert loaded profiles, positive test counts and expected artifacts. Verify a negative control fails. |
| External outage or intermittent failure | Retain the first failure. Retry the same revision only with evidence and authority. Investigate repeated failures. |

Never skip tests, weaken assertions, lower thresholds, bypass protections or
expose credentials to make CI pass. Keep optional reporting independent of
test execution. Hold a mandatory unavailable integration. Do not change
permissions, publish packages or trigger deployment as part of diagnosis.

## Recheck and report

Rerun the failing case, adjacent behavior and full relevant matrix. Verify
installs, builds and both Audit scopes on the exact corrected head. Renew
review, verify dependent branches and watch fresh hosted checks. On the draft,
record the cause, baseline evidence, fix, test counts, unresolved checks and
links. Report local success, hosted success and actual delivery separately.
A passing build alone grants no release authority.
