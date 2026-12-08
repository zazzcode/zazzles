# Remediation Framework 07.2 — Plan-set cutover

**Drafted:** 2026-12-07. **Review shape:** one draft PR stacked on
[07.1](01-plan-output-contract.md).

## Capability

A planning run writes the fixed plan file tree and nothing else. Every work item has its own
document at plan approval. The three legacy plan templates and the track template are removed,
and the procedure they carried moves to the file that owns it: verification procedure to the
verify step, baseline procedure to the baseline playbook, checks on a finished plan to the
plan-review rubric, rare cases to a guide loaded on a trigger.

## Required reading

- [Series index](README.md): Fixed plan file tree, Before and after document map.
- [07.1](01-plan-output-contract.md): the skeletons, the authoring guide and the lint.
- The three legacy templates in full: `templates/plan.md`, `templates/plan-overview.md`,
  `templates/plan-phase.md` under the lead skill, and the spec-builder skill's
  `templates/track.md`.
- `agent/assets_test.go` in full.

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `S/` is `agent/assets/skills/`.

## Audit inputs this phase assumes

None. The plan documents are filled from whatever input the current intake and triage steps
already use.

## Scope

### Files added

| Path | Content |
| --- | --- |
| `S/zazzles-remediation-plan-review/rubric.md` | Checks on a finished plan, skeleton below |
| `L/guides/hard-cases.md` | Trigger-loaded rules for rare cases, skeleton below |

### Files changed

| Path | Change |
| --- | --- |
| `L/SKILL.md` | "Produce `.zazzles/runs/<run-id>/plan.md`" (line 10) becomes the plan directory. "Writing the plan set" row names `guides/plan-authoring.md`, the seven `templates/plan/` files and `scripts/plan-lint.sh`. Add a row: "A packaged image, seeded database, offline install or credentialed check appears in the baseline: `guides/hard-cases.md`". Remove the `templates/phase-timing.md` row's "wave" wording only if the file still passes `TestPhaseTimingRoutes` as edited below. Resume row reads the overview, not "the plan overview's read table". Lines 83, 89-91 and 107-108 drop track and `templates/plan.md` wording |
| `L/process/03-plan.md` | "Write the plan set" table replaced by the fixed tree with its templates. Sections "Plan test dispositions", "Plan approval checklist" and "Evidence before a gate" removed; their content is in the rubric. "Review before plan approval" keeps the freeze and the reviewer dispatch, adds "run `scripts/plan-lint.sh` first", and freezes the plan directory rather than a ledger file. "Form work items" states: one document per item under `.zazzles/runs/<run-id>/plan/items/`, IDs `W<nn>` only, written before plan approval. "Recommend an order" holds the scheduling rules moved from the overview template. Item lifecycle states are listed once here. The opening paragraph's links to the removed anchors point at the plan-review skill's `rubric.md` and the `Form work items` section |
| `L/process/04-specify.md` | References to "W00 setup and exit in `templates/plan.md`" and "the track document" replaced by `.zazzles/runs/<run-id>/plan/01-baseline.md` and the item's work order. No change to which items get a specification (phase 6) |
| `L/process/05-implement.md` | "One agent per track" becomes one agent per requirement chain in the overview's Sequence |
| `L/process/06-verify.md` | Gains two sections moved verbatim, then trimmed of template wording: `## Candidate re-audit` and `## Gate evidence identity`. States the one after-audit path |
| `L/process/09-closeout.md` | Links to the two sections in `process/06-verify.md`; reads decisions from the ledger's Decisions log |
| `L/playbooks/regression-baseline.md` | Below the stop line, gains `### W00 stages` and `### Packaging inputs and artifact identity` moved from `templates/plan.md`. The card says the baseline is written to `.zazzles/runs/<run-id>/plan/01-baseline.md` |
| `L/playbooks/audit-evidence.md`, `teaching-scenario-retirement.md`, `test-work-item.md`, `parent-upgrade.md` | Each reference to a legacy template points at the new owner |
| `L/ecosystems/npm.md`, `pnpm.md` | "Exact preview evidence in `templates/plan-phase.md`" points at `guides/plan-authoring.md`; after-audit path wording matches `process/06-verify.md` |
| `L/guides/checkpoints.md` | Decisions are recorded in the ledger's Decisions log. "The overview's track map" becomes "the overview's Work items and Sequence". The Placeholder check section is replaced by one paragraph naming `scripts/plan-lint.sh` |
| `L/guides/guardrails.md`, `usage-inventory.md`, `parallel-work.md` | Path and track wording only |
| `L/templates/handoff-prompt.md` | Implementer reads its work order and the baseline document; baseline implementer reads `plan/01-baseline.md`; "assigned phase brief" removed |
| `L/templates/run-state.md` | Gains the Agents table (role, item, model, prompt, result, state) |
| `L/templates/closeout-report.md`, `investigation-report.md` | Path wording only |
| `S/zazzles-spec-builder/SKILL.md` | "Track documents" section removed. Author mode starts from the item's document in the plan |
| `S/zazzles-spec-builder/templates/remediation-spec.md` | References to phase brief and track replaced by the item document |
| `S/zazzles-stacked-prs/SKILL.md` | The stack map's home is the overview's Sequence, not a track document |
| `S/zazzles-remediation-plan-review/SKILL.md` | "Review the plan" bullets that restate rubric checks are replaced by "apply `rubric.md`"; the role-reading bullet (lines 44 to 47) stays |
| `agent/install/SETUP.md.in` | Lines 28, 121 and 130: the plan is the directory `.zazzles/runs/<run-id>/plan/`, opened at `00-overview.md`; decisions are in `ledger.md` |
| `L/guides/plan-authoring.md` | `Which template` gains an interim legend: the twelve work types and five version distances with one-line meanings, so a planner can fill the header fields the lint enforces before the glossary exists. Phase 3 moves the legend to the glossary and leaves a link |
| `docs/agent/running-a-remediation.md` | Link targets only, at lines 138, 186, 217, 220 and 264: Candidate re-audit to `process/06-verify.md`; test disposition review to the plan-review skill's `rubric.md`; W00 setup and packaging identity to `playbooks/regression-baseline.md`; alternate sequences to `process/05-implement.md`. No prose change |
| `docs/agent/checkpoints.md`, `docs/agent/remediation-program.md` | Any link to a removed template or the track template points at its new owner. No prose change |
| `agent/assets_test.go` | Tests that change in this phase, below |

### Files removed

| Path | Where its content went |
| --- | --- |
| `L/templates/plan.md` | See Rules that move |
| `L/templates/plan-overview.md` | See Rules that move |
| `L/templates/plan-phase.md` | See Rules that move |
| `S/zazzles-spec-builder/templates/track.md` | Item table: overview Work items. Exceptions: the item's work order. Status: run state |

## Skeletons

### `rubric.md` (plan-review skill)

A title, one sentence saying the reviewer applies every section whose trigger holds, then these
`## ` sections in order. Each check is one table row with a stable ID.

```markdown
# Plan review rubric

## Coverage and counts

| ID | Check | Material when |
| --- | --- | --- |

## Each work order, read as its implementer

## Sequence and requirements

## Tests and dispositions

## Verification and evidence

## Decisions and authority

## Hard cases
```

Every section has the same three-column table. The rubric is at most 150 rows and 25,000 bytes
from this phase on; `TestRubricStructure` asserts both. A rubric row that names a lead-skill file
uses the companion form, the `zazzles-dependency-remediation` skill's
`playbooks/regression-baseline.md`, which `TestSkillReferences` resolves against the lead skill; a
bare backticked lead path fails.

Every section has the same three-column table. `Hard cases` rows carry the trigger in the Check
cell ("When the baseline builds a packaged image: ...").

### `guides/hard-cases.md`

```markdown
# Hard cases

| Field | Value |
| --- | --- |
| Load when | <the trigger list from the router row> |

## Packaged image or build artifact

## Seeded or reset fixture

## Offline install

## Credentialed or secret-bearing check

## Server-backed or long-running check
```

Each section is at most 25 lines: what to plan, what to record, when to stop.

## Rules that move

Line numbers are at commit `262e94b4`.

| From | Content | To |
| --- | --- | --- |
| `L/templates/plan.md:11-37` | Summary and assignment tables | Dropped: replaced by overview Work items and Direct dependency decisions |
| `L/templates/plan.md:38-63` | Run table, input pins | `templates/plan/ledger.md` Source (skeleton only; already there) |
| `L/templates/plan.md:59,298-303` | Run-to-run comparison and timing fields | Dropped ([P2-9](README.md#punch-list-traceability)) |
| `L/templates/plan.md:72-89` | Coverage | Ledger "Audit facts that are not records"; the rule to report unsupported ecosystems stays in `process/01-intake.md` |
| `L/templates/plan.md:102-173` | W00 setup and exit, eight stages | `L/playbooks/regression-baseline.md`, `### W00 stages` |
| `L/templates/plan.md:125-128,135-139,160-164` | Enumeration proves absence; internal probes; credential-safe capture | `guides/hard-cases.md` (server-backed, credentialed) and rubric `Hard cases` |
| `L/templates/plan.md:175-212` | Packaging inputs and artifact identity | `L/playbooks/regression-baseline.md`, `### Packaging inputs and artifact identity`; the pre-authorization staging rule (185-189) to `guides/hard-cases.md` |
| `L/templates/plan.md:214-231` | Decisions, Open questions | Ledger Decisions log; overview Owner decisions |
| `L/templates/plan.md:232-303` | Units, Parent groups, Replacement items, Deferred, Work items and their legends | Ledger Records; overview Work items; legends dropped until the glossary in phase 3 |
| `L/templates/plan.md:305-312` | Agents | `templates/run-state.md` |
| `L/templates/plan-overview.md:58-76` | Scheduling rules | `L/process/03-plan.md`, "Recommend an order" |
| `L/templates/plan-overview.md:95-121` | Alternate sequences | `L/process/05-implement.md`, new section `## Alternate starts`, at most 15 lines |
| `L/templates/plan-overview.md:123-139` | Rules common to every track (lock rule, entry and exit, thin Lead) | Lock rule: `L/guides/guardrails.md` already states it; delete the copy. Thin Lead: `L/process/05-implement.md` already states it; delete the copy |
| `L/templates/plan-phase.md:27-88` | Evidence steps, checkpoints and authority, required future evidence | Rubric `Verification and evidence` and `Decisions and authority` |
| `L/templates/plan-phase.md:77-83` | Offline install in the pinned resolver context | `guides/hard-cases.md`, Offline install |
| `L/templates/plan-phase.md:89-176` | Test dispositions table and review | Work order `Tests` table (skeleton); the review rules to rubric `Tests and dispositions` |
| `L/templates/plan-phase.md:124-127` | The App Router fixture and its named test command | Dropped: sample-specific |
| `L/templates/plan-phase.md:138-142,153-169` | Fail-closed fixtures, discriminating checks, parsing-path fixtures | Rubric `Tests and dispositions`; fixture producer procedure stays in the baseline playbook |
| `L/templates/plan-phase.md:178-260` | Command-block, per-item check set, generated-file, server-check and derived-scope rules | Authoring rules that are already in `guides/plan-authoring.md` are dropped; the rest become rubric rows under `Each work order, read as its implementer` |
| `L/templates/plan-phase.md:262-290` | Exact preview evidence; structural and advisory expectations by gate | Rubric `Verification and evidence`; release-age wording waits for phase 4 |
| `L/templates/plan-phase.md:292-322` | Candidate re-audit | `L/process/06-verify.md`, `## Candidate re-audit` |
| `L/templates/plan-phase.md:324-340` | Gate evidence identity | `L/process/06-verify.md`, `## Gate evidence identity` |
| `L/process/03-plan.md:165-189` | Plan approval checklist | Structural items are lint checks; the rest are rubric rows |
| `L/process/03-plan.md:219-230` | Evidence before a gate | Rubric `Verification and evidence` |
| `L/guides/checkpoints.md:83-92` | Placeholder check | Lint check L14 |
| `S/zazzles-remediation-plan-review/SKILL.md:17-58` | Review bullets | `rubric.md` rows, one per sentence that states a check |

One after-audit path, stated in `process/06-verify.md` and nowhere else:
`.zazzles/ephemeral/<run-id>/<gate-id>/<candidate-sha>/<attempt>/audit-after/`, where the gate
ID of an item's own check is its item ID. The ecosystem files refer to it.

Every moved rule keeps its meaning. Where two sources say the same thing the destination states
it once.

## Out of scope

- Renaming playbooks or changing what a playbook says about a work type (phase 3).
- Which items get a separate specification (phase 6).
- Rules in non-template files that phase 7 moves to the rubric.
- Prose in user documents under `docs/agent/` (phase 7). This phase fixes link targets only.

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | The four removed files do not exist and no shipped file names them | `go test -count=1 -run 'TestSkillStructure\|TestSkillReferences' ./agent/` and `grep -rE 'templates/plan(-overview\|-phase)?\.md\|templates/track\.md' agent/assets agent/install` prints nothing |
| AC2 | `process/03-plan.md` names the six tree paths and the seven templates, and requires one item document per work item before plan approval | `go test -count=1 -run TestPlanSetRouting ./agent/` |
| AC3 | `process/06-verify.md` owns the candidate re-audit and gate evidence identity; four consumers link to it | `go test -count=1 -run TestStartingAudit ./agent/` as edited |
| AC4 | `rubric.md` has the seven sections in order, every row has an ID unique in the file, it is at most 150 rows and 25,000 bytes, and the fixture-producer terms are present | `go test -count=1 -run 'TestRubricStructure\|TestFixtureProducerPlanningContract' ./agent/` |
| AC5 | `guides/hard-cases.md` has the five sections, each at most 25 lines, and the router names it with its trigger | `go test -count=1 -run TestHardCases ./agent/` |
| AC6 | The planner's unconditional load does not grow | `TestPlanRowBudget` passes with `planUnconditionalBudget` lowered to the measured value rounded up to the next 1,000 |
| AC7 | Every row of Rules that move is accounted for in the PR description: destination file and heading, or "dropped" with the reason from this table | Reviewer reads the PR's move table against this one |
| AC8 | `go test ./agent/...` passes at this layer, with layers 1 and 2 applied, and the Markdown checks pass | `go test -count=1 ./agent/...`, `go run ./tools/mdlint -all agent/assets`, and the changed-lines Markdown check for the `docs/agent/` link edits |
| AC9 | No link in `docs/agent/` or `agent/README.md` points at a removed file | `grep -rnE 'templates/plan(-overview\|-phase)?\.md\|templates/track\.md' docs/agent agent/README.md` prints nothing |
| AC10 | The every-session set stays within 17,500 bytes and the router under 150 lines | `TestEverySessionBudget`, `TestSkillStructure`; before and after figures in the PR |

## Tests that change in this phase

In `agent/assets_test.go` unless stated. A removed assertion has a named replacement.

| Test | Change |
| --- | --- |
| `TestSkillStructure` | Lead list: remove `templates/plan.md`, `templates/plan-overview.md`; add the seven `templates/plan/` files, `guides/plan-authoring.md`, `guides/hard-cases.md`, `scripts/plan-lint.sh`. Builder list: remove `templates/track.md`. Plan-review list: add `rubric.md`, `templates/plan-review-report.md` |
| `TestTemplateSections` | Remove the `plan` subtest (replaced by `TestPlanTemplateSkeletons` from 07.1). Handoff prompt inputs: `plan Baseline section>` becomes `baseline document>`; the Implementer input becomes `work order or specification>` |
| `TestPhasePlanContract` | Delete. Replaced by `TestPlanSetRouting` |
| `TestPlanSetRouting` | New. `process/03-plan.md` contains each tree path with the `.zazzles/runs/<run-id>/plan/` prefix and each template path; contains "one document per work item"; the plan-review dispatch sentence remains |
| `TestFixtureProducerPlanningContract` | The `templates/plan-phase.md` entry becomes the plan-review skill's `rubric.md` with the terms `fixture status receipt`, `inner producer` and the companion-form reference to the lead skill's `playbooks/regression-baseline.md` (phase 3 changes the last to `cards/baseline.md`). The plan-review `SKILL.md` entry moves to `rubric.md` with the same three terms (`masked producer failure`, `effective hook`, `material defect`), because the bullet that carries them moves there. The `process/03-plan.md` entry is unchanged |
| `TestStartingAudit` | "Candidate re-audit in `templates/plan-phase.md`" becomes "Candidate re-audit in `process/06-verify.md`"; the six candidate re-audit terms are asserted on `process/06-verify.md`. The moved text must not contain the literal command shape the test forbids in that file |
| `TestSerialIntegrationTemplates` | Rename `TestPlanningFilesSelfContained`. Keep: no "as unset" tokens in `process/03-plan.md` and `guides/plan-authoring.md`; planning files do not name `guides/roles.md` or `guides/pr-topology.md` (file list: the three process files and `guides/plan-authoring.md`); `SKILL.md` names `templates/run-state.md` and `templates/carry-forward.md`. Drop the track, overview and phase assertions and the "pending implementation approval" assertion |
| `TestPhaseTimingRoutes` | File list becomes `templates/closeout-report.md` only |
| `TestModelGuidance` | The Agents column check reads `templates/run-state.md` |
| `TestRubricStructure`, `TestHardCases` | New, as AC4 and AC5 |
| `TestPlanRowBudget` | Constant lowered per AC6 |
| `agent/install/install_test.go` `TestSetupGuide` | Update any expected string that names `plan.md`; the fixture path `.zazzles/runs/plan.md` in `TestUninstall` is a test file name and stays |

## Verification scenarios

- A planning session follows `process/03-plan.md` for a project with one in-range refresh and
  one major. It writes six paths, two of them under `items/`, and `scripts/plan-lint.sh` passes.
  No `plan.md`, `phases/`, `tracks/` or `integration.md` exists.
- An implementer verifying an item opens `process/06-verify.md` and finds how to name its
  evidence directory without opening a template.
- A reviewer meets a baseline with a seeded database. The rubric's `Hard cases` row and
  `guides/hard-cases.md` together state the fail-closed producer check that the phase template
  used to carry.
- A run resumed from run state finds the Agents table there.

## Phase check

Go suites, both Markdown checks, lint on the example fixture.

Router bytes: this phase adds the hard-cases row and the template paths to `SKILL.md`. It pays
for them by moving the Boundaries bullet on the thin Lead and one agent per track (lines 107 to
111 at `262e94b4`) to `process/05-implement.md` with a one-line link.

Required measurement checkpoint M1, on the owner's go-ahead: regenerate the plan for the smallest
target (vulnerable-node) from its frozen audit with the installed skills of this layer, run the
lint, and score with two readers per tier under the
[phase 8 protocol](08-validation-loop.md#protocol). Apply
[keep or revert](08-validation-loop.md#keep-or-revert) to this layer's routing. State the request
count before asking: 1 planning session and 4 readers. If the owner defers M1, layer 3 is drafted
and reviewed but not merged until M1 has a result or a recorded waiver.

## Dependencies

[07.1](01-plan-output-contract.md) merged or as the stack parent.

## Do not change

- The meaning of any moved rule, or any rule in a file not listed in Scope.
- Playbook names and their Planning card structure; `TestPlaybookSections` and
  `TestPlaybookPlanningCards` pass unedited.
- Run authority, checkpoints' meaning, publication rules.
- `agent/install/install.sh`.

## Implementation prompt

Implement this specification on a branch stacked on 07.1. Work one legacy template at a time:
write its rows of the move table into the PR description, move the text, delete the template,
then fix the tests that named it. Do not reword a moved rule beyond removing template wording.
Finish with the grep in AC1 and the full suites.
