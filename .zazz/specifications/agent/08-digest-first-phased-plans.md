# Remediation Framework 08 — Digest-first phased plans

**Drafted:** 2026-12-09. **Review shape:** part of the one draft pull request of the
`remediation-plan-verification` branch against `stage`.

## Capability

A planner that has only the installed skills and a Dependency Audit bundle writes one remediation
plan a lower-cost agent can execute one phase at a time without improvising. The plan opens with
what needs a person, and each phase is one self-contained document.

## Why

Found by inspection on 2026-12-09, before any trial run:

- No installed skill names `digest.md`, `dependencies.jsonl` or `audit query`. The planner is told
  to walk lockfile paths and research targets that evaluator 9 already reports per declared
  dependency, and treats the steps, holds, joint picks, vendored routes, projected alternatives
  and release-age policy the audit now emits as unknown.
- The plan set is a ledger, an overview, phase briefs made of rules about evidence, track
  documents and an integration document. No document gives an executor the commands of a change;
  those are deferred to specifications written after plan approval.
- The summary does not open with what a person must decide, and intake asks scope questions the
  owner has settled as standing defaults.

This is the same finding as the [implementer-ready plans series](07-implementer-ready-plans/README.md),
which is drafted and not implemented. This specification delivers the part of that series the
owner's instruction of 2026-12-09 needs (its phases 1, 2 and 6 in outline), in the existing file
locations, on one branch. The series' cards, ecosystem slots, profiles and consolidation stay as
drafted; its fixed file tree is superseded by the tree below and is re-based when the series
resumes.

## Scope

Changes are limited to `agent/` (installed skills, installer text, tests), `docs/agent/`, this
specification and the series contract's affected sections. Audit code, target applications and the
PR-builder, PR-review, spec-builder and stacked-PR skills' procedures are out of scope, apart from
link fixes for a moved or removed file.

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`.

| File | Change |
| --- | --- |
| `L/guides/audit-digest.md` | New. How to read the bundle and turn each digest row and left-open group into a phase or a left-open line |
| `L/templates/plan.md` | Replaced by the top-level plan skeleton |
| `L/templates/plan-phase.md` | Replaced by the phase document skeleton |
| `L/templates/plan-overview.md`, the `zazzles-spec-builder` skill's `templates/track.md` | Removed; the plan and the phase documents hold what a run needs from them |
| `L/scripts/plan-lint.sh` | New. Structural check of a written plan |
| `L/process/02-triage.md`, `L/process/03-plan.md` | Rewritten digest-first; `03-plan.md` owns phase formation, the decision policy, the dry run and the sign-off checklist |
| `L/process/01-intake.md` | Scope questions replaced by recorded defaults; bundle validation added |
| `L/process/05-implement.md` | Rewritten: execute one phase document, then checkpoint |
| `L/process/04-specify.md` | Narrowed to a phase whose refactor needs a specification |
| `L/SKILL.md`, `L/guides/audit-recommendations.md`, `L/guides/run-authority.md`, `L/guides/checkpoints.md`, `L/guides/guardrails.md` | Routing, decision policy and pointers aligned; the companion guide stays as the fallback when a bundle has no digest |
| `agent/assets/skills/zazzles-remediation-plan-review/SKILL.md` | Checks the plan shape and the content rules below |
| `agent/assets_test.go`, `agent/install/install_test.go`, `agent/testdata/` | Tests for the contract; tests of removed text removed or moved to the rule's new owner |
| `docs/agent/*.md`, `agent/README.md`, `agent/install/*.in` | The plan shape, file locations and links |

## Plan output contract

A planning run writes exactly this under `.zazzles/runs/<run-id>/`:

```text
plan.md                      the top-level plan
plan/phases/<nn>-<slug>.md   one document per phase, numbered in apply order
```

Phase `00` is the baseline and the last phase is the final verification. Evidence the planner
keeps (dry-run output, command results) goes under `.zazzles/runs/<run-id>/evidence/` and is
linked, never pasted.

`plan.md` has these sections, in this order, with these headings:

1. `## Summary`, whose first subsection is `### Owner or committer input needed`: a table of
   `# | Question | Options | Recommended | Blocks`, or the single line
   `None. Every decision in this plan has a recorded default.` Then `### Counts` (affected copies
   by scope and severity, cleared by this plan, left open; the unit is the audit's affected copy),
   `### Left open` (each group with copies, worst severity, reason code and route or re-check
   condition, or `Nothing is left open.`) and `### Phases` (a table
   `# | Phase | What it does | Audit rows | Clears | Open after | Depends on`, each phase linked
   to its document).
2. `## Run`: bundle path and digests, audited revision, starting commit, audit command, tool and
   runtime versions, release-age policy, installed framework revision.
3. `## Decisions taken on a default`: every choice the planner made that a person could have made
   differently, with the default and its reason.
4. `## Copy ledger`: one line per digest row, set member and left-open group, with its copies and
   its one disposition: a phase number or `left open`. The copies sum to the affected total.
5. `## Revisions`.

Each phase document has these sections, in this order: `## Goal`, `## Depends on`,
`## Audit rows and copies`, `## Steps`, `## Verify`, `## If a step fails`, `## Undo`,
`## Checkpoint`. A step gives the working directory, the exact command or the exact edit with
before and after text, the expected result and its evidence: the digest row or record field, or
the planner's own check with a link to its saved output. `## Verify` names each check by command
and expected result, including the expected audit result after the phase (rows cleared, copies
open). `## Checkpoint` gives the branch, the commit message, and what the pull request or the
saved checkpoint description states.

## Rules the skills must carry

- **Digest first.** The planner validates the bundle with `audit query validate`, reads
  `digest.md` whole, and opens a record only for the rows and groups the verdict's decision set
  names or a phase needs. It re-derives nothing the digest states. A fact the digest lacks is
  derived by the bounded method the guide names and recorded as `derived by planner`; a target
  that looks wrong is recorded as an Audit gap, not corrected silently.
- **Phase formation.** Phases follow the digest's printed order, since `Clears` and `Open` hold
  only in it: baseline; runtime prerequisite; removals; the refresh set; bumps; majors;
  parent-led and override rows; replacements; final verification. Changes verified by the same
  checks may share a phase when each can be undone alone; a row flagged `code-change` gets its own
  phase. A row with `needs:#n` depends on that row's phase. Members of a picked joint
  recommendation share one phase.
- **Every output of evaluator 9 has a use.** The guide says what the planner does with: each
  action class; `Alone`, `Clears`, `Leaves` and `Open`; the flags; `template_unverified`; a
  step-promoted action and the `owner-upgrade` and `owner-override` steps; `plan.joint`,
  `action.with` and `joint_clears`; each `hold` code; `remaining_selectors`; a vendored group and
  its route; a projected alternative; `release_age_policy` and `release_too_new`; the usage hint
  and its `fallback`; an unverified vendored owner update. Exact field names come from
  `docs/audit/findings-schema.md` and `docs/audit/rules.md`.
- **Decision policy.** The only question a plan puts to a person is the size of a refactor.
  Removal of an unreferenced dependency and a reviewed override apply without asking. Critical,
  high and known-exploited copies are cleared or have a named route. A moderate or low copy that
  only a refactor would clear may stay open with the evidence that it is not reached. When a
  `code-change` row has a small refactor (the planner enumerates every edit with before and after
  text) the phase proceeds on that default; a larger one is listed under owner input with sizes,
  the recommended answer and the phase it blocks, and the executor does not carry out a refactor
  sized large. Anything else listed under owner input is a defect the plan review reports.
- **Dry run.** Before the plan is frozen, every command of every phase is run once, in order, in
  a disposable copy outside the target, with the project's own install policy; each phase's
  `## Verify` is run there too where it needs no external service. The output is saved as
  evidence. A command that fails is fixed in the plan or its phase is marked not verified with
  the reason. Nothing is applied to the target while planning.
- **Predictions.** Each phase states the copies it clears and the copies open after it, from the
  digest and the dry run. The final verification phase runs the same audit command on the result
  and compares row by row; a difference stops the phase and is reported, never explained away.
- **Execution.** One executor applies one phase document exactly, runs its `## Verify`, commits
  and writes the checkpoint. When a step fails or the document is silent it follows
  `## If a step fails`, and otherwise stops that phase and reports. A draft pull request names the
  repository and the base explicitly and never defaults to a fork's parent.
- **Secrets.** An audit command in a plan passes the NVD key from the environment only; no plan,
  evidence file, commit or pull request holds a key or a `.env` value.

## Acceptance

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | `templates/plan.md` and `templates/plan-phase.md` carry the headings of the output contract in order, and no installed file refers to a removed template | `TestPlanOutputContract`, `TestSkillReferences` in `agent/assets_test.go` |
| AC2 | `scripts/plan-lint.sh <run directory>` exits 0 on the example plan in `agent/testdata/plan-example/` and non-zero, naming the check, on one mutation per check: summary not opening with owner input; a missing or reordered section in the plan or a phase; a phase link that does not resolve; a phase document not listed in the plan; ledger copies not summing to the affected total; a ledger line with no disposition or two; an unfilled `<...>` placeholder; a phase with no command or edit under `## Steps`; an empty `## Undo` | `TestPlanLint` (table of mutations) |
| AC3 | `guides/audit-digest.md` names every action class of `zazzles.audit.digest/v1` and every evaluator 9 output in the rule above, each with what the planner does | `TestAuditDigestGuide`, which reads the class list from the audit package or schema so a new class fails the test |
| AC4 | The planning session row in `SKILL.md` loads the digest guide and `process/03-plan.md`, and no planning-session file tells the planner to ask a scope question the decision policy settles | `TestPlanningSessionRoute`, `TestDecisionPolicy` |
| AC5 | `process/05-implement.md` tells the executor to apply one phase exactly, stop on failure, and open drafts with an explicit repository and base | `TestPhaseExecutionContract` |
| AC6 | The plan-review skill checks the shape with the lint and the content rules: one disposition per copy, critical and high cleared or routed, order, contradictions, unused removed, only refactor size asked, new audit outputs used or their absence explained | `TestPlanReviewChecks` |
| AC7 | Installer, budgets and Markdown: `go test ./agent/...` passes; the every-session budget is not raised; `mdlint` passes on `agent/assets`, `docs/agent` and `.zazz/specifications/agent` | The agent suites and the lint commands in the contributor guide |

## Decisions

1. **One branch, not the series' eight layers.** Because the owner asked for the plan shape to be
   produced in this session and the series has two owner-run measurement checkpoints that this
   session cannot run. Rejected: implementing layer 1 only, which adds templates nothing routes to.
2. **The plan keeps the name `plan.md` and phases stay under `plan/phases/`.** Because installed
   documentation and earlier runs already point there. The overview, tracks and integration
   documents go, since serial phases in one checkout need none of them.
3. **The phase document is the work order.** A separate specification is written only for a
   refactor a person sized, because a second document per mechanical change is what the series
   measured as the cost.
4. **The lint is POSIX `sh`.** Because the installed framework has no runtime of its own. It
   checks structure only; content is the plan review's job.

## Section 13 — Record

Filled as the work lands: what was built, departures, open points.
