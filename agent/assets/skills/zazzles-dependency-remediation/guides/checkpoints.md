# Checkpoints and settings

Group the remaining decisions at each checkpoint. For each question give a recommended answer,
its effect, and the useful alternatives. A committer can accept the recommendation with one word.
Use repository evidence to settle factual questions first. Record every actual answer and config
preset in **Decisions** of `.zazzles/runs/<run-id>/plan.md` with checkpoint, question, answer and
local time with offset. Put unanswered questions, recommendations and effects in **Open questions**.
A preset is an answer only to its own question. An unrelated answer or silence is pending.

## C1 through C6

| Checkpoint | Decision |
| --- | --- |
| C1 · Scope | Reviewed coverage, freshness, unresolved targets, replacements and readiness. Choose scope, stale-input handling and any deferrals with reasons. |
| C2 · Plan | Review the severity-first order, planned PR boundaries, grouping and order alternatives, prerequisites, verification commands, test choices and review preferences. Explicitly approve the resulting plan. |
| C3 · Specification greenlight | Review the specification, the checklist report and answers. Explicitly greenlight it, request revisions or defer. |
| C4 · Contract change | Review implementation or review evidence before choosing a split, escalation, revised approach, accepted baseline or stop. |
| C5 · First delivery | Review the prepared branch, title, body, diff and evidence. Authorize draft delivery or keep the branch local. |
| C6 · Review disposition | Review findings, dispositions and rerun evidence. Decide whether to publish rework and whether to post the report. |

Planning uses C1 and C2. For execution, follow the process files from `process/04-specify.md`
through `process/08-review.md` and the item playbook. An explicit approval applies to the checkpoint
that asked for it. Record C3, C4 and C6 answers in the item specification as well as the plan.

## Settings

Read `.zazzles/config.json` at intake. `null` means to ask when the repository supplies no answer.

| Key | Values and effect |
| --- | --- |
| `commands.build`, `commands.test` | Command strings or `null`. Override command discovery. Show the selected commands and sources at C2. |
| `checkpoints.c1_scope` | `all`, `production`, `critical`, `high`, `moderate` or `null`. Sets only scope. A severity value is the minimum effective severity. |
| `checkpoints.c2_grouping` | `batch`, `per-library`, `per-severity` or `null`. Sets only grouping subject to tier constraints. |
| `checkpoints.tier1_specs_together` | Boolean. Records whether the committer wants Tier 1 batch specifications shown together for a later explicit greenlight. |
| `tests.max_per_unit` | Number, default `5`. Records the per-unit test bound for planned test items. |
| `spec_review.tier1_separate` | Boolean. Records the Tier 1 spec review preference. |

When applying C1 or C2 settings, show the value and its effect, label it **preset from config**,
and explain that the committer can override it in the reply or edit `.zazzles/config.json` for
future runs. Save a value in `.zazzles/config.json` only at C1 or C2 when explicitly asked to keep it
for every run. Preserve other keys and existing values.

## Unattended runs

Continue past C1 only when every required answer is supplied by a valid preset or settled by the
committer or the target's rules. A C1 scope preset cannot decide stale inputs, unresolved targets
or reasons that still need a choice. Apply a valid C2 grouping preset and render the plan when
possible. Always ask for C2 plan approval even when all other choices have answers. If nobody can
answer, stop at the first unanswered checkpoint, record the pending questions and recommendations,
and return the plan path. With both presets and no other gaps, stop at C2 plan approval.
