# Remediation Framework 09 — Plan review gate

**Drafted:** 2026-12-10. The owner asked for implementation the same day; see Record.
**Review shape:** one feature branch and one draft pull request against `stage`,
opened once the implementation is pushed.

## Capability

A remediation plan reaches plan approval only after a reviewer that did not write it returns
`ready` on the plan as it stands. The planner pre-checks its own plan, the lint catches the
mechanical defects reviews have found, and a revised plan is always reviewed again by a fresh
reviewer.

## Why

Measured in the [end-to-end test of 2026-12-10](../../learnings/remediation-framework/end-to-end-2026-12-10.md)
(NodeGoat, Juice Shop, vuln-nextjs; one run each):

- All three first plans passed `scripts/plan-lint.sh` and all three drew `revise` from the
  independent review, each for a rule the installed guides already state.
- After the one revision the run allowed, two of three plans were still `revise` with one
  material finding each. The lead signed them off with the finding "accepted", because no rule
  said what else to do.
- In one run the second reviewer found a material defect the first had not reported.
- A review cost 6 to 10 minutes against 82 to 146 minutes of planning.
- Three of the material findings were mechanical: a literal tool version as a deciding line of
  expected output, a scrub that did not gate the push, and a retired scenario's test left active.
  Two planners independently wrote the same publish gate script to fix the second.

Today `process/03-plan.md` asks only that the review "is dispatched", `SKILL.md` says a planner
"may" read the review's check list, and no installed file says what happens after `revise`.

## Scope

Changes are limited to `agent/` (installed skills, tests, test data), `docs/agent/`, this
specification and the series README. Out of scope: Audit code; the execution harness (a shipped
publish gate script, check timeouts, hang routing); pull request delivery at scale; the
target-line rule. Each of those is a separate item in the learnings record's "What to fix first".

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `R/` is
`agent/assets/skills/zazzles-remediation-plan-review/`.

| File | Change |
| --- | --- |
| `L/process/03-plan.md` | Modified. Sign-off checklist: the self-check step, and `ready` from the latest review in place of "is dispatched"; the review loop and its cap |
| `L/guides/checkpoints.md` | Modified. Plan approval requires a `ready` review of the plan digest being approved |
| `L/SKILL.md` | Modified. The planner's pre-check changes from "may" to a required step, loaded at its point of use |
| `L/templates/plan.md` | Modified. `Review status` records the self-check and one line per review round |
| `L/guides/phase-writing.md` | Modified. The deciding-line rule for precondition output; the push rule |
| `L/playbooks/teaching-scenario-retirement.md` | Modified. The search hits become a table with one disposition per hit |
| `L/scripts/plan-lint.sh` | Modified. Three checks: `deciding-line`, `push-gate`, `retirement-hits` |
| `L/process/09-closeout.md` | Modified. Each material review finding of the run is classed mechanical or judgment and listed for the framework's maintainers |
| `L/guides/roles.md` | Modified. One sentence on agent memory (see Rules, 7) |
| `R/SKILL.md` | Modified. Round rules, the finding's `fix` class, and the three checks' content counterparts |
| `agent/plan_contract_test.go`, `agent/testdata/plan-example/` | Modified. Tests and mutations for every acceptance criterion |
| `docs/agent/*.md` | Modified where the plan approval step is described |
| `.zazz/specifications/agent/README.md` | Modified. One row for this specification |

## Rules the skills must carry

1. **Self-check.** Before the lint, the planner MUST walk the review skill's check table against
   its own plan and correct what it finds. It records `Self-check: <date>, <n> corrected` in
   `Review status`. The check table is loaded at this step only; it does not join the files every
   planning session loads.
2. **Required review.** Plan approval MUST NOT be requested or recorded unless the latest review
   file returns `ready` and names the SHA-256 of the `plan.md` being approved. When the request
   reserves the review for an operator, the planner stops after the lint as today, and the same
   condition holds for whoever signs off. The plan documents do not change after the review that
   approves them, so the digest still holds at execution: approval is recorded in `context.md`,
   and `Review status` in `plan.md` carries only the self-check and the rounds finished before the
   current revision.
3. **Fresh reviewer every round.** Each review is done by an agent with a clean context that
   wrote neither the plan nor an earlier review of it. It reviews the whole plan and MUST NOT
   read an earlier review. The Lead dispatches it and saves its report as
   `.zazzles/runs/<run-id>/plan-review-<n>.md`.
4. **Revision.** On `revise`, the planner that wrote the plan revises it, adds a `## Revisions`
   row naming the review round, reruns the lint and hands back. It records, per finding, what
   changed or why it was declined.
5. **Rounds.** At most three review rounds (two revisions). After round 1 any finding may be
   fixed. After round 2 a second revision is allowed only when every material finding is classed
   `text` by the reviewer (see 6). If round 2 has a `dry-run` finding, or round 3 returns
   `revise`, the Lead stops and gives the committer the open findings with both positions. A plan
   is never approved with a material finding accepted by the Lead.
6. **Finding class.** The reviewer marks each material finding `text` (corrected by editing plan
   or phase text or one harness script, with no change to any lockfile hash, tree, copy count,
   phase order or delivery) or `dry-run` (anything else). The class is the reviewer's to give
   and the next reviewer's to check: a revision that changed a prediction after `text` findings
   is itself a material finding.
7. **Memory.** An agent's own memory system (any harness) MAY hold a person's preferences and
   pointers to files. It MUST NOT be the place a framework rule or a run decision is recorded;
   those live in the installed skills, the plan and the run directory.

### Mechanical defects move to the lint

The lint reads only `plan.md` and the phase documents, so each check is a structural form of a
rule the guides state.

| Check | Rule (owner) | The lint fails when |
| --- | --- | --- |
| `deciding-line` | The first step of every phase after `00` names its deciding line in a sentence starting `Deciding line:` (`guides/phase-writing.md`, beside the tool-acceptance rule) | The sentence is missing, or the line it quotes contains a version number |
| `push-gate` | A push is never a bare command: it is the last command of a gate (`<scrub gate> && git push …`) or inside a script the phase runs (`guides/phase-writing.md`) | A command fence in a phase document has a line that starts with `git push` |
| `retirement-hits` | A phase that retires a teaching scenario lists every hit of the retirement search in a `Retirement search` table with a `Disposition` column (`playbooks/teaching-scenario-retirement.md`, steps that today say "assign every hit") | A row of that table has an empty disposition, or one that is not a phase number, `this phase` or `not a statement:` with a reason |

The review skill keeps the content side: that the deciding line is one the precondition command
prints for every accepted tool version; that the gate covers the body, the commit messages and
the added lines of the diff; that a retiring phase has the table and that the hits are the
search's own.

### Closeout feedback

`process/09-closeout.md` lists every material finding of the run's plan reviews with its class,
`mechanical` or `judgment`, under a `Framework feedback` heading of the final report. A mechanical
finding is one a structural check of the plan documents could have caught. The list is for the
framework's maintainers; the run changes no installed file.

## Acceptance

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | `process/03-plan.md`'s sign-off checklist has the self-check item before the lint item, and its last item requires the latest `plan-review-<n>.md` to be `ready` and to name the plan's SHA-256; the words "is dispatched" no longer close the checklist | `TestPlanReviewGate` in `agent/plan_contract_test.go` |
| AC2 | `SKILL.md` states the self-check as a required step at plan sign-off; the files every planning session loads are unchanged and the every-session budget is not raised | `TestPlanReviewGate`, `TestEverySessionBudget` |
| AC3 | `R/SKILL.md` states: fresh context each round; never read an earlier review; at most three rounds; the `text` and `dry-run` classes with the definition above; a prediction changed after `text` findings is material | `TestPlanReviewRounds` |
| AC4 | `guides/checkpoints.md`'s plan approval row requires a `ready` review of the digest being approved and names the stop to the committer after the cap | `TestPlanReviewGate` |
| AC5 | `scripts/plan-lint.sh` exits 0 on `agent/testdata/plan-example/` and exits 1 naming the check on one mutation each: the `Deciding line:` sentence removed; a deciding line quoting `node v24.21.0`; a fence line `git push -u origin x`; a `Retirement search` row with an empty disposition. A fence line `sh gate.sh && git push -u origin x` passes | `TestPlanLint` (table-driven; four new rows and one passing control) |
| AC6 | `templates/plan.md`'s `Review status` carries the self-check line and one line per round (`round`, `verdict`, `material`, `minor`, plan SHA-256) | `TestPlanOutputContract` |
| AC7 | `process/09-closeout.md` has the `Framework feedback` list with the two classes | `TestCloseoutVocabulary` |
| AC8 | `guides/roles.md` carries the memory sentence, and no installed file tells an agent to save a rule or run decision to memory | `TestRoleBoundaries` |
| AC9 | `go test ./agent/...` passes and `mdlint` passes on `agent/assets`, `docs/agent` and `.zazz/specifications/agent` | The commands in the contributor guide |

Test strategy: every criterion is a text or lint contract, so the existing asset-test pattern
covers it. No live planner run is part of acceptance; whether first-round findings fall is
measured by the next end-to-end run and recorded in the learnings page, not gated here.

## Decisions

1. **The review gates approval; it is not advisory.** Because three of three lint-clean plans had
   a material defect and the review costs about a tenth of planning. Rejected: keeping "is
   dispatched" and trusting the Lead, which is how two plans were approved with a finding open.
2. **A fresh reviewer each round.** Owner decision, 2026-12-10 ("second set of eyes"). Because
   the one case measured found a defect the first reviewer missed. Rejected: resuming the first
   reviewer, which is cheaper and checks the fixes directly but is anchored on what it accepted.
3. **Mechanical findings become lint checks as structural forms.** Because the lint has no access
   to the repository and must stay POSIX `sh` (Framework 08, decision 4). Each check therefore
   requires the plan to state something checkable; the review keeps the judgment.
4. **No new workflow document.** Because agents load only the files a step names; the changes go
   where the step already is. Owner agreed 2026-12-10.
5. **Rules are not kept in agent memory.** Owner decision, 2026-12-10: the framework is shared
   across developers and agents, and memory is per person, per machine and unreviewed. The
   harness's tracked instruction file and the installed skills are the shared equivalent.
6. **No double review of an unrevised plan.** Because one case does not show a second
   independent first review finds more than a lint check would. Listed as not measured in the
   learnings record.
7. **A second revision is bounded by rounds and by class.** Owner decision, 2026-12-10: at most
   three review rounds, and the second revision only when the reviewer classes every material
   finding `text`; otherwise the run stops to the committer. Rejected: two rounds only, as in the
   test, which is simplest but left two of three runs blocked; and a count of material findings
   in place of the class, which is easy to check but lets a finding that changes predictions
   through without a dry run.

## Record

Implemented 2026-12-10 on branch `remediation-plan-review-gate`, at the owner's request.

Refinements made while implementing, each within the rules above:

- **The approved digest stays valid.** A review names the SHA-256 of the plan it read, so writing
  the `ready` round or the approval into `plan.md` would change the digest it names. Approval is
  recorded in `context.md`; `plan.md` is not written after the approving review (Rules, 2).
- **Where the review loop is written.** `process/03-plan.md` carries only the three checklist items
  and a pointer; the loop is in `guides/checkpoints.md` under `Plan review rounds`, which loads at
  the checkpoint. The plan row's context budget had 585 bytes to spare and the every-session set 50.
- **Two templates outside the file table.** `templates/plan-phase.md` gained the `Deciding line:`
  line of step 1, and `templates/closeout-report.md` the `Framework feedback` section.
- **`retirement-hits` details.** The table follows a line starting `Retirement search:` under
  `## Audit rows and copies`. The lint also fails when that line has no table, the table has no
  `Disposition` column or no rows, or a disposition names a phase with no document.
- **`deciding-line` details.** The sentence must quote at least one line in backticks; a version
  number is a digit, a dot and a digit inside a quoted line.
- **Example plan.** The six phases after `00` of `agent/testdata/plan-example/` gained the
  sentence, and its `Review status` the self-check form.

Not done here: no live planner run. Whether first-round findings fall is for the next end-to-end
run to measure.
