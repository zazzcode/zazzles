# Remediation Framework 07.8 — Validation loop

**Drafted:** 2026-12-07. **Review shape:** one draft PR stacked on
[07.7](07-consolidation.md), carrying the protocol, the results and any kept framework change.
**Audit:** cleaner with digests for the three targets; runs through the fallbacks without them.
Every model-using step needs the owner's go-ahead, which is a cost rule, not a run-time question.

## Capability

The restructured skills are measured the way the prototypes were: plans are regenerated for
three applications from the installed skills alone, fresh lower-tier readers score them, and
lower-cost agents execute them in disposable copies. Each framework change made in response is
kept or reverted by one rule, and the results are tracked. The protocol defined here is also the
one the required checkpoints M1 (after layer 2) and M2 (after layer 6) use; this phase runs the
full loop on the finished framework and adds the execution trials.

## Required reading

- [Series index](README.md): Measured evidence, Critique and open questions.
- [Plan-shape experiment learnings](../../../learnings/remediation-framework/plan-shape-experiment.md):
  the baseline scores and the method.
- [AGENTS.md](../../../../AGENTS.md), Credentials and live model calls.
- The [series README](../README.md#delivery) rules for trials and evidence.

## Audit inputs this phase assumes

A digest, detail records and the query command for each target at its pinned start commit, where
the audit provides them. Every fact A1 to A17 of
[07.6](06-fix-first-workflow.md#audit-inputs-this-phase-assumes) that is absent or partial is
filled by its bounded fallback, and the results record which. M1 runs before the workflow phase
and uses the audit output the layer-2 skills already read. One additional round in this phase
runs with usage evidence (A6) and open-copy reasons (A11) withheld, to measure the fallback path.

## Scope

### Files added

| Path | Content |
| --- | --- |
| `.zazz/evaluation/remediation-plan-validation.md` | Results, in the shape below. Tracked. Created at M1; this phase appends its rounds |
| (none in this phase) | `agent/testdata/plans/reader-prompt.md` and `TestReaderPrompt` are added by [07.1](01-plan-output-contract.md) so checkpoint M1 can use them; the results file is created at M1 |

### Files changed

| Path | Change |
| --- | --- |
| Any file under `agent/assets/skills/` | Only through a recorded keep-or-revert change |
| `.zazz/learnings/remediation-framework/plan-shape-experiment.md` | A dated section per round: what changed, kept or reverted, firmness |
| [`../README.md`](../README.md) | State of 07 |

### Files removed

None.

## Protocol

### Targets

Verification scenarios only; no framework text may name them.

| Target | Why | Start state |
| --- | --- | --- |
| vulnerable-node | Small graph, one override to retire, no development dependencies | The commit the experiment used, recorded in the learnings record |
| vuln-nextjs | Workspace, a lab with keep-as-is statements, a tooling major | As above |
| NodeGoat | Large legacy graph, unused tooling, two replacements | As above |

Each run uses a disposable copy of the target at its pinned commit with the skills installed by
`agent/install/install.sh` from the phase head. Nothing is pushed to a sample's repository.

### Round structure

| Step | Who | Output |
| --- | --- | --- |
| 1 Plan | A planning session on the most capable model, given only the installed skills and the digest. No access to earlier plans, prototypes or this series | The plan directory |
| 2 Lint and plan review | `scripts/plan-lint.sh`, then one independent plan reviewer | Lint output; review report |
| 3 Read | Two fresh readers per target per tier (two Sonnet-class, two Haiku-class), each with the reader prompt and no sight of the other's sheet. A tier's score is the mean of its two readers; both sheets are recorded | Four scoring sheets per plan |
| 4 Execute | A lower-cost implementer per item with needs spec `no`, in a disposable copy at the head produced by applying its `Requires` chain (earlier trial results, or their recorded diffs when a trial stopped correctly), or at the start commit when `Requires` is none; given its work order, the baseline and its card | Per item: completed, stopped correctly, stopped wrongly, or wrong result; questions asked |
| 5 Re-audit | Zazzles audit on each target's final head | Observed counts against the plan's predictions |

Steps 1 to 3 are the reading round. Steps 4 and 5 are the execution trial; they run only after a
reading round meets its targets.

### Reader prompt and scoring sheet

`agent/testdata/plans/reader-prompt.md` tells the reader: you have not seen the audit, the
skills or any conversation; walk each item as its implementer; check quoted file and line facts
against the checkout read-only; run nothing. The sheet:

| Field | Scale or unit |
| --- | --- |
| Per item: could implement correctly without asking questions | 1 to 5, with the main reason |
| Overall | 1 to 5 |
| Documents needed per item | Count |
| Governance share | Percent of plan lines outside `ledger.md` and `work/` that an implementer does not act on |
| Factual errors found | List with file and line |
| Commands that would fail as written | List |
| Missing for a reviewer or owner | List |

A deterministic proxy is recorded beside the reader's governance estimate: lines in every item
section except `What and why` and `PR`, plus the baseline's Conventions, Preconditions, Checks and
Audit probe, plus the Steps of `90-final-verification.md`, divided by all lines outside
`ledger.md` and `work/`. The proxy's complement is the governance share used for the target.
Mandatory work-order sections therefore count as actionable; the overview, the rationale and the
PR bookkeeping count as governance.

Reader variance: a difference between two measurements of less than 0.5 of a score point is no
change. When a tier's two readers differ by 1.5 points or more on one plan, a third reader is
added for that plan and the median is used; the PR records it.

### Targets to meet

| Measure | Target | Prototype result, for comparison |
| --- | --- | --- |
| Sonnet-class overall score, each target | At least 4 | 4, 4, about 4 |
| Haiku-class overall score, each target | At least 3.5 | 3, 3, 2.5 to 3 |
| Governance share, each target | At most 35% | about 35%, 55%, 25 to 33% |
| Documents per item | At most 2 | 1 to 2, 2 to 3, 3 |
| Lint | No `FAIL` | Not applicable |
| Commands that would fail as written, exercised plan | 0 | Several per plan |
| Execution: items with needs spec `no` completed or stopped correctly | At least 90% of items, and no wrong result | Not measured |
| Final re-audit against prediction | Every difference explained by a new advisory or a recorded residual | Not measured |
| Planner load | Within `TestPlannerLoadBudget` | About 182,000 bytes before |

### Keep or revert

1. Commit the current state as a checkpoint.
2. State the one change and the measure it is meant to move, before running anything.
3. Make the change. Run the phase check.
4. Rerun the affected step on the targets the change can affect, with fresh readers or
   implementers.
5. Keep the change when the stated measure improves by at least 0.5 of a score point, 5
   percentage points of governance share, or one item in an execution count, and no other measure
   in the table moves the wrong way by that much. A smaller difference is no change, and a change
   with no measured effect is reverted. Otherwise revert to the checkpoint.
6. Record the change, the numbers before and after, the verdict and its firmness in the results
   file and the learnings record.

A change is a general pattern: a rule that would apply to any application. A fix that only makes
one target's plan better is reverted. A stack note under `ecosystems/stacks/` is a permitted
change when a round shows a framework fact was missed; it names the framework, never a target.

At checkpoint M1 the thing kept or reverted is layer 2's routing: if the fixed tree does not
improve the smallest target's scores by at least 0.5 in either tier, layer 2 is not merged as it
stands and the series returns to the owner with the sheets. At M2 it is each of layers 3 to 6 as
a unit, judged against the reading targets.

### Cost control

Before each round, state the number of planning sessions, readers and implementers, the models,
and ask the owner. Default round: 3 planning sessions, 3 plan reviews, 12 readers (M1: 1 planning session, 4
readers). Default
execution trial: one implementer per item with needs spec `no`. At most three reading rounds and
two execution trials under this specification; more needs a new decision. No judged scan and no
automatic model fallback is used.

### Results file shape

```markdown
# Remediation plan validation

## Round <n> — <date>

| Field | Value |
| --- | --- |
| Framework commit | |
| Audit version and digest IDs | |
| Models: planner, reviewer, readers, implementers | |
| Sample pins | |

### Scores

| Target | Sonnet-class (reader 1, reader 2, mean) | Haiku-class (reader 1, reader 2, mean) | Governance share (reader / proxy) | Documents per item | Lint | Failing commands |
| --- | --- | --- | --- | --- | --- | --- |

### Execution

| Target | Items | Completed | Stopped correctly | Stopped wrongly | Wrong result | Predicted and observed counts |
| --- | --- | --- | --- | --- | --- | --- |

### Changes

| Change | Measure targeted | Before | After | Verdict | Firmness |
| --- | --- | --- | --- | --- | --- |

### Digest capabilities absent and fallbacks used
```

## Rules that move

None.

## Out of scope

- Python and Composer targets (after their ecosystem guides exist).
- Code Scan remediation.
- Changing a sample application's repository.
- Audit changes; a digest defect is reported to the audit initiative, not patched here.

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | The reader prompt from 07.1 is unchanged since M1, or the results file starts a new comparison series | `TestReaderPrompt`; `git log` of the prompt file |
| AC2 | At least one reading round is recorded for all three targets with every field of the results shape filled | Review of `.zazz/evaluation/remediation-plan-validation.md` |
| AC3 | Passes only when every target meets every reading target. Otherwise the phase ends with AC3 recorded as unmet, and the results file states which target was missed, the change tried, and why the series stops there | Same file, Scores and Changes |
| AC4 | An execution trial is recorded for each target whose reading round met its targets | Same file, Execution |
| AC5 | Every framework change in the PR has a Changes row with before and after numbers and a verdict; no kept change names a target | `git log` of the branch against the Changes table; `TestProfiles` and `TestEcosystemNeutrality` pass |
| AC6 | The fallback round is recorded | Same file, final section |
| AC7 | The learnings record states, per conclusion, whether it is now measured, and removes "not executed" from any conclusion an execution trial covered | Review of the learnings record |
| AC8 | `go test ./agent/...` passes at this layer, with layers 1 to 8 applied, and the Markdown check passes | `go test -count=1 ./agent/...` and `go run ./tools/mdlint -all agent/assets` |
| AC9 | Checkpoints M1 and M2 each have a recorded result or a recorded waiver in the results file | Review of the file's first two round sections |

## Tests that change in this phase

| Test | Change |
| --- | --- |
| `TestReaderPrompt` | Unchanged from 07.1; must pass |
| `TestStackNotes`, `TestPlannerLoadBudget` | Must pass after any kept change; a kept stack note is within its cap and the typical load stays within 157,300 bytes |
| Any other test | Only as a kept change requires, listed in its Changes row |

## Verification scenarios

- A round scores Haiku-class 3 on one target because items reference baseline checks by ID and
  the reader had to open a second document. The change tried is "work orders repeat the command
  of each baseline check they use". Documents per item falls; the size budget warning appears on
  two items; the score rises to 3.5. Kept, with the budget note recorded.
- A change improves one target's score by rewording a card for that application's build tool. It
  names no general pattern. Reverted.
- An execution trial ends with a wrong result on an in-range refresh because the refresh command
  rewrote the manifest. The fix is in the ecosystem guide's slot notes, a general pattern. Kept
  after a rerun.
- The reading round misses the governance target on the workspace target after three rounds. The
  results file says so and names the largest non-actionable sections; the series stops and the
  owner decides.

## Phase check

The Go suites and Markdown checks on the final head, plus the recorded rounds.

## Dependencies

[07.7](07-consolidation.md). Digests for the three targets when the audit initiative provides
them; the phase does not wait for them.

## Do not change

- The targets, the reader prompt or the scoring sheet between rounds of one series of
  comparisons. A change to them starts a new series, recorded as such.
- Any sample application's repository.
- Framework text without a Changes row.

## Implementation prompt

Run this specification after 07.7 and the audit initiative. Propose the first round's request
count and models in one line and wait for the owner. Record every round in the results file as
it finishes. Apply keep-or-revert strictly; when in doubt, revert and record the doubt.
