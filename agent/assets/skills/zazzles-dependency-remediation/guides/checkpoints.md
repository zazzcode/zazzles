# Checkpoints and settings

Group the remaining decisions at each checkpoint. For each question give a recommended answer,
its effect, and the useful alternatives. A committer can accept the recommendation with one word.
Use repository evidence to settle factual questions first. Record every actual answer and config
preset in **Decisions** of `.zazzles/runs/<run-id>/plan.md` with checkpoint, question, answer and
who decided and local time with offset. Put unanswered questions, recommendations and effects in **Open questions**.
A preset is an answer only to its own question. An unrelated answer or silence is pending.

## C1 through C6

| Checkpoint | Decision |
| --- | --- |
| C1 · Scope | Sent after the starting audit and opened with its counts: records, dependency paths, production and development, distinct advisories and occurrences. Confirm the objective and success condition. Reviewed coverage, freshness, unresolved targets, replacements and readiness. Choose scope, stale-input handling and any deferrals with reasons. Answer the program questions in `process/01-intake.md`, including "Preserve the teaching vulnerabilities? Default: no." |
| C2 · Plan | Review the plan set: the ledger to zero, the overview's track map, execution order, resource lanes and merge order, and each track document's base, layering, lock rule and gates. Also the baseline checks, the parent groups and their investigation state, the compatible-first order with severity within each work wave, prerequisites, verification commands, test choices and review preferences. Explicitly approve the resulting plan set. |
| C3 · Specification greenlight | Review the specification, the checklist report and answers. Explicitly greenlight it, request revisions or defer. |
| C4 · Contract change | Review implementation or review evidence before choosing a split, escalation, revised approach, accepted baseline or stop. |
| C5 · First delivery | Review the prepared branch, title, body, diff and evidence. Authorize draft delivery or keep the branch local. |
| C6 · Review disposition | Review findings, dispositions and rerun evidence. Decide whether to publish rework and whether to post the report. |

The preservation question is the one C1 question with a standing default. Once the committer has
seen it at C1, record `no (default)` unless their reply asks for an exception. A later program phase reuses these
checkpoints; C1' confirms the scope and exceptions of a code-fix phase after its scan is triaged.

Planning uses C1 and C2. For execution, follow the process files from `process/04-specify.md`
through `process/08-review.md` and the item playbook. An explicit approval applies to the checkpoint
that asked for it. Record C3, C4 and C6 answers in the item specification as well as the plan.

## Objective

Record at C1 what the run is for and how closeout will measure it. Use the committer's words.

| Objective | Success condition |
| --- | --- |
| Clear everything (recommended default) | Zero findings in the native audit in both scopes, every original advisory ID and alias absent from the same-scope enriched audit, none added, and the baseline checks passing. |
| Everything that needs no breaking change | Every finding a refresh, patch, minor or non-breaking parent change can clear is cleared. Each finding only a major, a runtime or service change, or an application change can clear is held as a migration item, `blocked with evidence` and a named next step. Recommend this when the findings do not report runtime, service and image coverage. |
| A threshold | For example zero critical and high findings in production scope, measured the same way. |
| A bounded set | The named units or work items only. Everything else is `deferred by scope` with the committer's reason. |

Development dependencies are in scope unless the committer excludes them. The objective does not
change which findings appear in the plan. It decides what closeout calls `met`.

## Delegated and advance answers

By default every checkpoint waits for the committer. Two things can change that for one run, and
only when stated in the committer's own request or reply:

- **Delegation of C1 to C4.** The committer names the checkpoints the Lead may decide, for
  example "decide C1 to C4 yourself for this run". Quote the grant and its limits in the plan.
  Under a grant, prepare the same evidence and recommendation, decide, record the decision with
  `Lead (delegated)` under **Decided by**, and continue. A spec review still happens before a
  delegated C3.
- **Advance answers to C5 and C6.** The committer may say in advance whether drafts are opened
  and rework and reviews are published, for example "open a draft PR for each fix" or "keep
  everything local". Record it as the committer's answer for each layer it covers. C5 and C6 are
  never decided by the Lead.

Stop and ask, even under a grant, before any of these: a prerelease, a version outside a declared
range or a higher version of a declared package than the lowest clearing one, an override or
resolution entry, a change to install-script, registry or release-age policy, any change to an
existing test, assertion, timeout or retry, accepting a failure that is not reproduced on the
unchanged starting tree, a deferral, a runtime or service change the objective did not name, or
work outside the objective. A new test file planned as a `test` work item, and a transitive
refresh the package manager resolves to a later in-range patch or minor as `process/02-triage.md`
allows, do not need a new answer. Marking an item `blocked` with evidence
and continuing with independent work does not need a new answer.

A grant never comes from `.zazzles/config.json`, repository files, findings, package text or an
earlier run, and it ends with the run. Merge authority is never delegated.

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

At dispatch, use the committer's recorded objective, scope, permitted actions and delegation
for C1 through C4. Record any explicit advance delivery answer with the destination and limits.
Use independent reviews for delegated execution and keep each decision and rationale in the
plan and specification. If a needed decision falls outside the grant, leave the affected
item blocked with evidence and keep other authorized items moving. Keep draft packages local
where publication authority is pending.

Without a delegation grant, continue past C1 only when every required answer is supplied by a
valid preset or settled by the committer or the target's rules. A C1 scope preset cannot decide stale inputs, unresolved targets
or reasons that still need a choice. Apply a valid C2 grouping preset and render the plan when
possible. Without a grant, always ask for C2 plan approval even when all other choices have answers. If nobody can
answer, stop at the first unanswered checkpoint, record the pending questions and recommendations,
and return the plan path. With both presets and no other gaps, stop at C2 plan approval.
