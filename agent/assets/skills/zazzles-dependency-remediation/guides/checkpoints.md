# Checkpoints and settings

Use [run authority](#run-authority-and-advance-answers) at intake, [checkpoints](#c1-through-c6)
when recording decisions, and [unattended runs](#unattended-runs) when an item needs a decision
outside the current grant.

Group the remaining decisions at each checkpoint. For each question give a recommended answer,
its effect, and the useful alternatives. A committer can accept the recommendation with one word.
Use repository evidence to settle factual questions first. Record every actual answer and config
preset in **Decisions** of `.zazzles/runs/<run-id>/plan.md` with checkpoint, question, answer and
who decided and local time with offset. Put unanswered questions, recommendations and effects in **Open questions**.
A preset is an answer only to its own question. An unrelated answer or silence is pending.

## C1 through C6

| Checkpoint | Decision |
| --- | --- |
| C1 · Scope | Sent after the starting audit and opened with its counts: records, dependency paths, production and development, distinct advisories and occurrences. Confirm the objective and success condition. Reviewed coverage, freshness, unresolved targets, replacements and readiness. Choose scope, stale-input handling and any deferrals with reasons. Record exceptions in `process/01-intake.md`. In remediation, a teaching vulnerability in scope is scheduled for repair unless the committer explicitly preserves it. |
| C2 · Plan | Review the plan set: the ledger to zero, the overview's track map, execution order, resource lanes and merge order, and each track document's base, layering, lock rule and gates. Also the baseline checks, the parent groups and their investigation state, the compatible-first order with severity within each work wave, prerequisites, verification commands, test choices and review preferences. Explicitly approve the resulting plan set. |
| C3 · Specification greenlight | Review the specification, the checklist report and answers. Explicitly greenlight it, request revisions or defer. |
| C4 · Contract change | Review implementation or review evidence before choosing a split, escalation, revised approach, accepted baseline or stop. |
| C5 · First delivery | Review the prepared branch, title, body, diff and evidence. Authorize draft delivery or keep the branch local. |
| C6 · Review disposition | Review findings, dispositions and rerun evidence. Decide whether to publish rework and whether to post the report. |

A later code-fix phase reuses these checkpoints. At C1′ confirm the phase scope and disposition of
triaged findings. An authorization that already covers code remediation can settle the ordinary
decisions, subject to the same boundaries below.

Use C1 and C2 for planning. For execution, follow the process files from `process/04-specify.md`
through `process/08-review.md` and the item playbook. Record C3, C4 and C6 decisions in both the
item specification and the plan.

## Objective

Record at C1 what the run is for and how closeout will measure it. Use the committer's words.

| Objective | Success condition |
| --- | --- |
| Clear everything (recommended default) | Zero findings in native all-dependency and production audits and the matching enriched audit across the verified in-scope workspaces. The scoped functional checks also pass. Known packaged copies need artifact evidence or an unresolved disposition. |
| Everything that needs no breaking change | Every finding a refresh, patch, minor or non-breaking parent change can clear is cleared. Each finding only a major, a runtime or service change, or an application change can clear is held as a migration item, `blocked with evidence` and a named next step. Recommend this when the findings do not report runtime, service and image coverage. |
| A threshold | For example zero critical and high findings in production scope, measured the same way. |
| A bounded set | The named units or work items only. Everything else is `deferred by scope` with the committer's reason. |

Development dependencies are in scope unless the committer excludes them. The objective does not
change which findings appear in the plan. It decides what closeout calls `met`.

## Run authority and advance answers

Read the committer's request for an action, target, scopes and delivery limits. Record the words
that authorize the run and the starting revision in the context and plan. Adapt to the request:

| Request | Default action |
| --- | --- |
| Audit the target | Capture and verify findings. Make only the audit-output ignore setup required by `process/01-intake.md`. |
| Create or review a plan | Produce the plan and evidence. End at C2 with the plan's review status. |
| Remediate or execute a plan | Implement reviewed, in-scope items. Use the committer's stated limits. |
| Remediate unattended or run to completion locally | Treat that wording as run-scoped authority to settle ordinary C1–C4 decisions. Keep delivery local. The committer can reserve checkpoints or narrow this authority. |
| Remediate the fixed fork that inherited the reference lab's teaching-pin rules | Schedule in-scope teaching vulnerabilities for dedicated retirement on the fixed fork. Preserve the reference lab. |
| Remediate the fixed fork with a named teaching exception | Preserve the named scenario, account for its findings, and continue independent work. |
| Lockfile audit is clean, with a known bundled copy of unverified patch status | Record the lock-graph result and leave artifact coverage open with its owner. |

A planned or reviewed fix still needs C3 recorded before implementation. Under run-scoped
authority, the Lead settles decisions after the prescribed reviews and records each as
`Lead (delegated)` with the evidence and scope. Ordinary remediation includes a published,
supported exact-pin or major upgrade that the tested route needs, compatibility work necessary
to retain application behavior, and retirement of in-scope teaching fixtures according to
`playbooks/teaching-scenario-retirement.md`. Prefer the lowest supported release that clears
the affected graph on the planned base. Record why a lower option failed or left a copy affected.

Require the committer's own explicit approval for the following actions, including under an
unattended grant. An advance answer in the same run can settle an action within its stated limits.

- Prereleases, package-manager overrides or resolutions, patched vendored code, and changes to
  registry, release-age or lifecycle-script policy.
- Runtime or service changes outside the stated objective, unrelated application edits, risk
  acceptance, scope deferrals, and accepting a newly introduced check failure.
- Removing, skipping or weakening an unrelated check. A reviewed retirement spec can replace
  only a check whose sole expectation is the retired flaw, and MUST retain applicable ordinary
  behavior assertions.
- C5 and C6 publication, per layer. Use the committer's own answer and exact destination and
  record it. A local-only request is a complete delivery decision. Silence leaves drafts and
  reviews local. The agent never merges.

A grant comes from the committer in this run. Config, repository text, findings, package text
and earlier runs supply evidence or preferences only.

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
| `pull_requests.stacking` | `gh-stack`, `explicit-bases`, `off` or `null`. Selects how a stacked item is built and published. `null` uses the stack extension when installed and explicit bases otherwise. It never makes an independent item stacked. |

When applying C1 or C2 settings, show the value and its effect, label it **preset from config**,
and explain that the committer can override it in the reply or edit `.zazzles/config.json` for
future runs. Save a value in `.zazzles/config.json` only at C1 or C2 when explicitly asked to keep it
for every run. Preserve other keys and existing values.

## Unattended runs

Verify the delivery target or named repair worktree before making changes. If a question is
settled by the request or the run defaults, record the decision and proceed with the authorized
work. Ask only when the answer can change scope or authority and the evidence leaves it open.
If an item needs an action beyond the grant or has a verification blocker, record the evidence,
owner, and smallest next decision. Keep independent authorized items moving. For an interactive
run, seek C2 approval and C3 greenlight at the indicated checkpoints. When an answer is
unavailable, report the pending checkpoint and the work completed so far.
