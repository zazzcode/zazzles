# Checkpoints and settings

Use [checkpoints](#run-decisions) when recording decisions, the [objective](#objective) when setting scope and
[settings](#settings) when reading `.zazzles/config.json`. Who may settle a checkpoint for the run
(the two ways to run, the exceptions that stop a run, the draft grant) is in `guides/run-authority.md`.

By default the Lead settles each checkpoint itself and records the decision, its evidence and the
decider (`Lead (delegated)`) in the plan's decisions; the committer reads them in the plan and at pull
request review. The checkpoints stay as the run's internal structure. They stop for the committer
only when the request retains them or an exception in `guides/run-authority.md` applies. At a
retained checkpoint group the remaining decisions. For each question give a recommended answer,
its effect, and the useful alternatives. A committer can accept the recommendation with one word.
Use repository evidence to settle factual questions first. Record every actual answer and config
preset under `## Decisions taken on a default` of `.zazzles/runs/<run-id>/plan.md` with the
decision, the answer taken and its reason; the line above the table says who decided and when (the
Lead on a date, unless a row names the committer). Put an unanswered question,
its recommendation and effect in `### Owner or committer input needed`.
A preset is an answer only to its own question. An unrelated answer or silence is pending.

## Run decisions

| Checkpoint | Decision |
| --- | --- |
| Scope | Recorded after the starting audit from the defaults in `process/01-intake.md`, opened with the audit's counts. No scope question is sent; the committer changes a default by saying so. Confirm the objective and success condition, and record freshness, coverage limits and any deferral with its reason. In remediation, a teaching vulnerability in scope is scheduled for repair unless the committer explicitly preserves it. |
| Plan approval | Review the plan and its phase documents: owner input (only refactor sizes and code weakness options), the copy ledger to zero, phase order, each phase's commands, predictions and undo, the baseline phase and the left-open lines. Approve only when the latest plan review is `ready` and names the SHA-256 of the `plan.md` being approved (Plan review rounds below); after the round cap, stop and give the committer the open findings. |
| Implementation approval | Review the specification, the checklist report and answers. Explicitly greenlight it, request revisions or defer. |
| Plan change | Review implementation or review evidence before choosing a split, escalation, revised approach, accepted baseline or stop. |
| Draft publication | Review the prepared branch, title, body, diff and evidence. Authorize draft delivery or keep the branch local. With the start grant to open drafts, the Lead records the decision after the item's independent review passes. |
| Review follow-up | Review findings, dispositions and rerun evidence. Decide whether to publish rework and whether to post the report. Under the grant the Lead records it. |

## Plan review rounds

The plan review is a condition of plan approval, for the Lead and for an operator alike. A plan is
never approved with a material finding accepted by the Lead.

1. After the planner's self-check and the lint, the Lead starts a reviewer with a clean context that
   wrote neither the plan nor an earlier review of it. It loads the `zazzles-remediation-plan-review`
   skill, reviews the whole plan and never reads an earlier review. The Lead saves its report
   unchanged as `.zazzles/runs/<run-id>/plan-review-<n>.md`, numbered from 1.
2. On `ready`, the plan documents are frozen. The Lead records plan approval in `context.md` with the
   date, the decider, the review file and the SHA-256 that file names, after checking it equals
   `sha256sum plan.md`. Nothing is written to `plan.md` after the review that approves it.
3. On `revise`, the planner that wrote the plan revises it: one `## Revisions` row that names the
   round and says, per finding, what changed or why it was declined; one `Review status` line for the
   round with its verdict, counts and the SHA-256 the review named; then the lint again. A fresh reviewer reviews the revised plan (step 1).
4. At most three rounds. After round 1 any finding may be fixed. After round 2 a second revision is
   allowed only when the reviewer classed every material finding `text`. When round 2 has a
   `dry-run` finding, or round 3 returns `revise`, the Lead stops and gives the committer the open
   findings with the planner's and the reviewer's positions.

A later code-fix phase reuses these checkpoints. When setting code scope, confirm the phase scope and disposition of
triaged findings. An authorization that already covers code remediation can settle the ordinary
decisions, subject to the same boundaries below.

Use scope and plan approval for planning. For execution, follow the process files from `process/04-specify.md`
through `process/08-review.md` and the item playbook. Record implementation approval, plan change and review follow-up decisions in both the
item specification and the plan.

## Objective

When setting scope, record the objective and how closeout will measure it. Use the committer's words.

| Objective | Success condition |
| --- | --- |
| Clear everything (recommended default) | Zero findings in native all-dependency and production audits and the matching enriched audit across the verified in-scope workspaces. The scoped functional checks also pass. A known packaged copy (named with a version by the audit or an investigation, including a
versioned copy found in the target release's published artifact) needs artifact
evidence or an unresolved disposition. Bundled copies with no version metadata are unverifiable
bundled coverage: recorded apart from lockfile totals with count, parent package and version and
how they were found. They are not findings and do not block `met`, but closeout lists them as a
residual coverage statement for the committer to acknowledge. |
| Everything that needs no breaking change | Every finding a refresh, patch, minor or non-breaking parent change can clear is cleared. Each finding only a major, a runtime or service change, or an application change can clear is held as a migration item, `blocked with evidence` and a named next step. Recommend this when the findings do not report runtime, service and image coverage. |
| A threshold | For example zero critical and high findings in production scope, measured the same way. |
| A bounded set | The named units or work items only. Everything else is `deferred by scope` with the committer's reason. |

Development dependencies are in scope unless the committer excludes them. The objective does not
change which findings appear in the plan. It decides what closeout calls `met`.

## Settings

Read `.zazzles/config.json` at intake. `null` means to ask when the repository supplies no answer.

| Key | Values and effect |
| --- | --- |
| `run.mode` | `just-do-it` (default) or `review-plan-first`. Defaults the way a remediation request runs; the request for this run overrides it. A setting can make a run more cautious but never grants publication. |
| `commands.build`, `commands.test` | Command strings or `null`. Override command discovery. Show the selected commands and sources at plan approval. |
| `checkpoints.scope` | `all`, `production`, `critical`, `high`, `moderate` or `null`. Sets only scope. A severity value is the minimum effective severity. |
| `checkpoints.plan_grouping` | `batch`, `per-library`, `per-severity` or `null`. Sets only grouping subject to tier constraints. |
| `checkpoints.tier1_specs_together` | Boolean. Records whether the committer wants Tier 1 batch specifications shown together for a later explicit greenlight. |
| `tests.max_per_unit` | Number, default `5`. Records the per-unit test bound for planned test items. |
| `spec_review.tier1_separate` | Boolean. Records the Tier 1 spec review preference. |
| `pull_requests.stacking` | `gh-stack`, `explicit-bases`, `off` or `null`. Selects how a stacked item is built and published. `null` uses the stack extension when installed and explicit bases otherwise. It never makes an independent item stacked. |

On an existing installation, read `checkpoints.c1_scope` as an alias for `checkpoints.scope`
and `checkpoints.c2_grouping` as an alias for `checkpoints.plan_grouping`. Use the new key
whenever present, including an explicit `null`. Leave existing settings unchanged.

A key absent from a kept `.zazzles/config.json` (for example `run.mode` in a file from an earlier
revision) means its default; the installer lists such keys and never edits the file.

When applying scope or plan approval settings, show the value and its effect, label it **preset from config**,
and explain that the committer can override it in the reply or edit `.zazzles/config.json` for
future runs. Save a value in `.zazzles/config.json` only when the committer explicitly asks to keep it
for every run. Preserve other keys and existing values.
