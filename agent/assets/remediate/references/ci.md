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

## Reconcile saved job evidence

Run `./.zazzles/bin/remediate ci PLAN.json OBSERVED.json`. Prepare the plan
from repository policy and workflow definitions. Pin the current run and
attempt from the event history. Record observations separately from the
provider's job steps, checkout logs and test summaries. Keep raw logs and
credentials out of both files. See the [input example](#input-example).

- Inspect the event history as well as the PR checks. A workflow that failed
  to start can have no check row. Keep unsupported events, artifact checks,
  skip reasons and external integrations on a separate checklist.
- Expand each expected job name with its matrix values. If names collide in
  one workflow and event, resolve the ambiguity before using the command.
  Compare fork and upstream selections for each trigger. A matrix that starts
  jobs but skips all their steps wastes capacity and can hide missing tests.
  Check protections before changing names. Keep every executing platform.
- Pin a push to its head. For a PR, verify the current base, head and tested
  checkout independently. Read the actual checkout commit from each job.
  A merge ref can change while the candidate stays fixed.
- Require installation and the actual test step where applicable. Count
  passing and failing tests at one level, excluding suite containers.
  Record each loaded profile separately. Never substitute an intended profile
  name for proof of loading. Keep skips, retries and rejected results visible.
- For test jobs, set an optional positive `min_passed` and nonnegative
  `max_skipped` independently. Choose job limits from reviewed baseline
  evidence before evaluating the candidate. Investigate differences across
  events. Never lower the floor to accommodate a failing run.
  A skip ceiling requires an observed `tests.skipped` count. If any profile
  reports skips, supply every profile count and the matching job total.
  Check individual test identities and skip reasons separately.
- Treat a nonzero exit as an input or execution error. Check JSON
  `status` even on exit zero. Resolve every `hold` issue and recheck both
  inputs. A `match` covers only the supplied jobs and claims.

### Read a hold

For `step_not_successful`, `detail` names the selected step. Check its
`conclusion` to distinguish a skip, cancellation or failure. An omitted
conclusion means the result is unknown. Inspect the event history for a
missing job and the checkout log for a stale run.

A positive failed count adds `tests_failed` for the job or `profile_failed`
for the named profile. The broader `tests_not_passing` and
`profile_not_passing` issues also cover incomplete counts. A failed step
alone cannot establish that any assertion ran.

### Input example

For one PR job, the plan is a JSON object like this one. Replace all example
pins with observations. For a push, omit `base` and `pull_request`, use
`event` of `push` and set `tested` to `head`.

```json
{
  "repository": "owner/app",
  "head": "1111111111111111111111111111111111111111",
  "jobs": [{
    "workflow": ".github/workflows/ci.yml",
    "event": "pull_request",
    "name": "server (ubuntu-latest, 24)",
    "run_id": 120, "attempt": 2, "pull_request": 17,
    "base": "2222222222222222222222222222222222222222",
    "tested": "3333333333333333333333333333333333333333",
    "kind": "test", "steps": ["Install", "Test"],
    "min_passed": 9, "max_skipped": 1, "profiles": ["default", "custom"]
  }]
}
```

Use the same structure for the observation with independently read identity
fields. Replace the last two job lines starting at `kind` with these fields.

```json
{
  "conclusion": "success",
  "steps": [
    {"name": "Install", "conclusion": "success"},
    {"name": "Test", "conclusion": "success"}
  ],
  "tests": {"passed": 9, "failed": 0, "skipped": 1},
  "profiles": [
    {"configuration": "default", "passed": 4, "failed": 0, "skipped": 0},
    {"configuration": "custom", "passed": 5, "failed": 0, "skipped": 1}
  ]
}
```

Omit both `profiles` fields for unprofiled jobs. For a build or lint job,
use `kind` of `non_test`, select meaningful steps and omit counts and profiles.
