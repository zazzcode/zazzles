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

A planning run writes this under `.zazzles/runs/<run-id>/`, and nothing else:

```text
plan.md                      the top-level plan
plan/phases/<nn>-<slug>.md   one document per phase, numbered in apply order
evidence/                    what the planner keeps; dry-run output under evidence/dry-run/
context.md                   the request and each later directive
```

Phase `00` is the baseline and the last phase is the final verification. Evidence is linked, never
pasted; an executing run saves its own under `evidence/run/phase-<nn>/`, and run state and the
carry-forward list belong to an executing run (a code phase request seeds the carry-forward list at
planning).

`plan.md` has these sections, in this order, with these headings:

1. `## Summary`, whose first subsection is `### Owner or committer input needed`: a table of
   `# | Question | Options | Recommended | Blocks`, or the single line
   `None. Every decision in this plan has a recorded default.` Then `### Counts` (affected copies
   by scope and severity, cleared by this plan, left open; the unit is the audit's affected copy),
   `### Left open` (each group with copies, worst severity, reason code and route or re-check
   condition, or `Nothing is left open.`) and `### Phases` (a table
   `# | Phase | What it does | Audit rows | Clears | Open after | Depends on | Delivery`, each phase
   linked to its document, `Delivery` being `parallel`, `stacked on <nn>` or `none`) and
   `### Pull requests` (the base branch, the parallel pull requests, each stack bottom to top, the
   files parallel phases share, the recommended merge order and the branch naming rule).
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
open). `## Checkpoint` gives the tag, the pull request branch, its base and which expectations apply
(serial or the alone-run folder), and what the pull request or the saved checkpoint description
states.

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
- **Cheapest route first.** When a `major` or `replace` row has `own_copy_affected: false`, the planner
  checks whether an in-range refresh of the transitive package clears each copy before planning the
  breaking move, proves it in the dry run, and keeps the breaking move as the fallback.
- **Dry-run audit.** The audit command runs on the disposable copy after the last change phase; its
  `digest.md` is the prediction, the plan follows it where it differs from the starting digest, and the
  final verification compares against it.
- **Rows that clear nothing.** A row whose `Clears` is the number `0` because an earlier row clears
  its copies is not applied; its ledger line reads `not applied: cleared by row n`.
- **Pull request delivery (owner directive of 2026-12-09).** The planning analysis decides and documents
  which pull requests can be parallel (off the base branch) and which are stacked. `parallel` needs no
  functional prerequisite beyond the baseline and an alone dry run saved under
  `evidence/dry-run/alone-<nn>/`; `stacked on <nn>` is required by a functional dependency or an
  unproven alone-run and names the nearest phase needed. The plan says which parallel phases share files
  (a second merge regenerates by rerunning the phase's own commands) and recommends a merge order. The
  serial run branch stays the verified combined result. `process/03-plan.md` owns the rule.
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

**Built (2026-12-09, branch `remediation-plan-verification`, not committed).**

- New in the lead skill: `guides/audit-digest.md` (6,800 bytes) and its triggered
  `guides/audit-digest-detail.md` (5,510 bytes: joint moves, holds, `remaining_selectors`, vendored
  groups, projected alternatives and notes, release age, the usage `fallback`), `scripts/plan-lint.sh`
  (POSIX `sh` and `awk`, executable, ten checks), and `guides/gate-evidence.md` (see departures).
- Rewritten: `templates/plan.md` and `templates/plan-phase.md` (pure skeletons, 1,916 and 1,073
  bytes), `process/01-intake.md`, `02-triage.md`, `03-plan.md`, `04-specify.md`, `05-implement.md`,
  the planning row and routing of `SKILL.md`, and the `zazzles-remediation-plan-review` skill (lint,
  content table, verdict with findings tied to plan lines).
- Removed: `templates/plan-overview.md` and the spec-builder `templates/track.md`. Every reference to
  them, to `plan/00-overview.md`, `plan/tracks/` and `plan/integration.md` now points at the plan, the
  phase document or `process/03-plan.md` (spec-builder, stacked-prs, roles, handoff prompt,
  checkpoints, closeout, playbooks, ecosystem files, `remediation-spec.md`, `review-checklist.md`).
- `ecosystems/npm.md` and `pnpm.md` give the command for a refresh of named packages, a direct bump,
  a workspace-member bump, an override and a removal; the digest guide says to take a
  `template_unverified` command from them.
- Installer: `agent/install/install.sh` now sets the executable bit on an installed skill file whose
  asset is executable; the manifest hashes content only, so `--verify` is unchanged.
- Example plan `agent/testdata/plan-example/` (synthetic `shelf-api`, 12 affected copies, seven
  phases, one left-open line); docs: `docs/agent/` plan-set section, glossary, tracks, specs,
  checkpoints and run pages, `agent/README.md`, `agent/install/SETUP.md.in`, `contract.md` run tree.

**Acceptance.** AC1 `TestPlanOutputContract`, `TestNoRemovedTemplateReferences`, `TestSkillReferences`;
AC2 `TestPlanLint` (14 mutations over the ten checks, plus the executable bit); AC3
`TestAuditDigestGuide` (classes, `command_reason` values and notes read from the dependency record
schema); AC4 `TestPlanningSessionRoute`, `TestDecisionPolicy`; AC5 `TestPhaseExecutionContract`;
AC6 `TestPlanReviewChecks`; AC7 the agent suites, `TestInstallKeepsExecutableBit` and `mdlint` on
`agent/assets`, `docs/agent` and `.zazz/specifications/agent`: all pass.

**Budgets.** Every-session set 17,052 to 17,120 of 17,500 (cap unchanged; `SKILL.md` grew 110 bytes
for the route to the digest guide, the lint and gate evidence). Plan-row load (`TestPlanRowBudget`)
61,943 to 40,829 bytes; cap 63,000 to 42,000. Everything a planner may read (row, both skeletons, the
detail file) 119,221 (row plus the old plan, phase, overview and track templates) to 49,328 bytes.

**Tests moved or removed.** `TestTemplateSections/plan`, `TestPhasePlanContract` (headings and columns)
and `TestSerialIntegrationTemplates` pinned the ledger, overview, track and integration shape that the
contract above replaces; their rules moved to `TestPlanOutputContract` (new shape) or are gone with the
documents (`pending implementation approval`, overview and track wording, the Agents table of
`TestModelGuidance`). The planning-guide avoidance and run-state naming rules survive as
`TestPlanningFilesAvoidExecutionGuides`. The `templates/plan-phase.md` pins of
`TestFixtureProducerPlanningContract` and `TestStartingAudit` (fixture status receipt, candidate
re-audit) moved to `guides/gate-evidence.md`. `TestScopedRemediationExecutionContract` lost the
`process/03-plan.md` row ("continue other ready, authorized items"): serial phases and the stop rule
replace it. `TestPhaseTimingRoutes` no longer requires `templates/plan.md`. `TestAuditStepZero`
requires `## Record the defaults` in place of the scope-question heading and drops the scope-message
phrase. The installer's `TestAgentRules` pins "once when recording the defaults".
`TestSkillReferences` gained an allowlist of run and bundle data files (`digest.md`, `plan.md`,
`raw/run.json`) and a case that rejects `docs/audit/` paths in installed text.

**Departures.**

1. `guides/gate-evidence.md` (not in the Scope table). The old plan and phase templates held the W00
   runbook, test-disposition review, candidate re-audit, gate evidence identity and exact preview
   rules that playbooks, `06-verify.md`, `09-closeout.md` and the ecosystem files cite by section
   name. Making the templates skeletons would have deleted them, so they moved verbatim to this guide,
   which no planning session loads; the references now point at it.
2. Refactor size threshold. The specification says "small" and "large" without a bound; `03-plan.md`
   defines small as every edit written with before and after text, at most ten files, no new module,
   no public interface change and no test rewrite. This is the planner's choice; the owner may change
   the bound.
3. The ledger line's `Copies` is the row's `Clears` (0 for a row cleared by a set), so the lines sum to
   the affected total; the specification does not say how set members are counted.
4. The lint reads `Affected copies: <n>.` from `### Counts`; the plan skeleton fixes that line.
5. `TestPlanLint` and the lint treat any angle-bracket word such as `<name>` as an unfilled
   placeholder. A phase that must show markup in an edit needs another notation.
6. Phase 00 commits the plan and the framework install with `git add -f` because
   `.zazzles/runs/.gitignore` ignores the run folder; evidence and checkpoints stay unforced.

**Open points.** The pnpm `remove` command and the `pnpm update` form with several names are taken from
the pnpm documentation and the digest's note that `pnpm remove` is confirmed; they have not been run
in this session (the dry run in a real planning session proves them). The lint checks that phase `00`
exists and the last phase is the final verification (Round 1). Two real planning runs have since been
made and their findings are the Round 1 fixes below; the 07 series' rubric measurement remains open.

**Lead review, 2026-12-09.** Four additions: (1) a row with `Clears` 0 gets no phase and the ledger
disposition `not applied: cleared by row n` with 0 copies (lint accepts it; mutations in `TestPlanLint`;
`TestRowsThatClearNothing`); (2) cheapest route first for a breaking row with `own_copy_affected: false`
(`TestCheapestRouteFirst`); (3) the dry run ends with an audit on the disposable copy whose digest is the
prediction, a `Dry-run audit` row in `## Run`, a sign-off item and a plan-review check
(`TestDryRunAudit`); (4) left-open critical or high copies with route `none` go through the destination
copy, `alternatives`, an override of the copy itself and only then stay open, stated with what was tried
(`TestLeftOpenRoutesBeyondNone`). `guides/audit-digest.md` is 9,169 bytes; the plan-row budget measured
44,479 bytes and its cap is 45,500 (was 42,000).

## Round 1 fixes, 2026-12-09

From the first real planning run and an independent plan assessment. Files are under `L/` (the lead
skill) unless a path is given; tests are in `agent/plan_contract_test.go` unless named. The plan-row load
(`TestPlanRowBudget`) went from 44,479 to 48,108 bytes (cap 45,500 to 48,500; the original cap was 63,000);
the every-session set went from 17,120 to 17,070 of 17,500 (cap unchanged). The digest guide is 9,091 bytes
(cap 9,500); the new Runtime move and Predicted copy not moved rules live in `guides/audit-digest-detail.md`.

Rules the plan assessment showed missing or wrong:

- A1 Smallest runtime change: `guides/audit-digest-detail.md` Runtime move (record what each
  runtime-selecting file says; move only where a target's `runtime` is unmet or a file is end-of-life;
  lowest supported line the project's files already use; raise a stale floor only; the wider move is recorded
  as not taken; Audit gap on a `current` mismatch); the digest guide's `runtime-prerequisite` row, the intake
  Runtime default and `playbooks/runtime-upgrade.md` agree. Test `TestSmallestRuntimeMove`.
- A2 Override the project already has: one rule in `process/03-plan.md` Decision policy (planner decision,
  both resolutions dry-run, prefer inside the planned parents' ranges, redundant entry removed, kept entry says
  what it still does, route not taken listed); pointers in `guides/guardrails.md`, `guides/run-authority.md`,
  `install/SETUP.md.in` section 5, `docs/agent/checkpoints.md`, `playbooks/parent-upgrade.md` and the digest
  guide's `override` row. `guides/audit-digest-detail.md` Predicted copy not moved (child stays after a
  `parent-led` command: derived refresh step and Audit gap). Test `TestOverrideIsOnePlannerRule`.
- A3 Commands runnable as written: `process/03-plan.md` Baseline phase (first step checks the tools and
  records the `PATH` line) and Write the phase documents (as typed; `NVD_API_KEY` from the environment, checked
  with `test -n`); `playbooks/audit-evidence.md` and `ecosystems/*.md` Re-audit; `guides/guardrails.md` Always
  (no secret in an argument, pattern or file name; compare hashes). Test `TestCommandsRunnableAsWritten`.
- A4 Undo and retry: `process/03-plan.md` Write the phase documents and Dry run (Undo restores everything a
  retry needs, uses the previous commit, one Undo then a second apply per plan). Test
  `TestUndoReturnsToBeforeThePhase`.
- A5 Expected results are what commands print; one edit method; byte-for-byte before and after text; step
  headings say what the step does: `process/03-plan.md` Write the phase documents. Test
  `TestExpectedResultsAreWhatCommandsPrint`.
- A6 Final verification comparison: `process/03-plan.md` Final verification phase (compare Verdict, action
  and left-open tables with a command that drops the run-specific lines; zero-copy digests compare counts).
  Test `TestFinalVerificationComparison`.

Contradictions and leftovers:

- B1 What a planning run writes: `process/03-plan.md` opening, `guides/gate-evidence.md`,
  `templates/carry-forward.md`, `SKILL.md` Load when; this specification's output contract. Test
  `TestPlanningRunWrites`.
- B2 Test dispositions in the phase model: the baseline Verify table lists checks, an expected failure or
  not-run says so, `evidence/kept-for-code-phase.md` lists kept exploit tests (`process/03-plan.md`,
  `guides/gate-evidence.md`, `playbooks/regression-baseline.md`; lint and skeleton need no change). Test
  `TestTestDispositionsHavePlaceInPhases`.
- B3 `guides/guardrails.md` no longer points at removed triage text; it states the installed-version rule.
  Test `TestLegacyPointersAreGone`.
- B4 `playbooks/compatible-major-upgrade.md` Planning card aligned with the decision policy; a zero-edit major
  needs the saved breaking-change map and the dry run's checks. Test `TestPlanningCardsUsePhaseVocabulary`.
- B5 Planning cards of all playbooks rewritten in phase vocabulary; none points below its stop line (the
  fixture-status controls are stated in the baseline card). Test `TestPlanningCardsUsePhaseVocabulary`.
- B6 One evidence location: `evidence/`, `evidence/dry-run/`, `evidence/run/phase-<nn>/` (`process/03-plan.md`,
  `playbooks/regression-baseline.md`, `guides/gate-evidence.md`, `templates/handoff-prompt.md`,
  `install/SETUP.md.in`, `docs/agent/running-a-remediation.md`). Test `TestPlanningRunWrites`.
- B7, B8 covered by A2 (`TestOverrideIsOnePlannerRule`).
- B9 Release-age mechanism: `guides/audit-digest-detail.md` Release age and the Release age paragraph of
  `ecosystems/npm.md` and `ecosystems/pnpm.md` (settings read from the files a clone carries; no flag; a
  publish-time check when the audit applied its floor). Test `TestReleaseAgeMechanism`.
- B10 Command precedence and forms: `ecosystems/npm.md` and `ecosystems/pnpm.md` Change tables use the digest's
  forms and say what each does to the manifest range. Test `TestEcosystemCommandPrecedence`.
- B11 to B13 Dry-run scope and the baseline reconciliation: `process/03-plan.md` Dry run,
  `playbooks/regression-baseline.md` Planning card. Tests `TestDryRunScope`, `TestPlanningCardsUsePhaseVocabulary`.
- B14 covered by A6.
- B15 The older placeholder check removed from `guides/checkpoints.md`; `scripts/plan-lint.sh` is the one check.
  Test `TestPlanLintIgnoresToolBraces` (and `TestLegacyPointersAreGone`).
- B16, B17 `templates/plan.md` `Request mode and publication` row and the decided-by line above the three-column
  decisions table; `guides/checkpoints.md` and `guides/run-authority.md` agree. Test
  `TestPlanSkeletonDecisionsAndMode`.
- B18 Documentation edits only where a statement would become false: `process/03-plan.md`,
  `guides/guardrails.md`. Test `TestRuntimeProseAndSmallRules`.
- B19 `playbooks/teaching-scenario-retirement.md` Planning card says what to record when the search finds
  nothing. Test `TestRuntimeProseAndSmallRules`.
- B20 `process/01-intake.md` describes an unaudited project as the digest prints it (no actions table, or a
  `copies not computed (<reason>)` or `Copies: partial` run condition). Test `TestRuntimeProseAndSmallRules`.
- B21 `guides/guardrails.md` Pace rewritten in phases and no longer names the timing template;
  `templates/phase-timing.md` rows are phases and `SKILL.md` routes it to the closeout only. Test
  `TestLegacyPointersAreGone`.
- B22 `SKILL.md` Boundaries: a planning session may run the dry run itself or give it to one investigator;
  execution uses one executor per phase and separate reviewers. Test `TestRuntimeProseAndSmallRules`.

Lint (`scripts/plan-lint.sh`, 13 checks): `phase-order` (phase `00` exists and the highest-numbered phase is the
final verification by title or slug), `verify-dry-run` (every `## Verify` has a `Dry run:` line) and
`run-dry-run-audit` (the `Dry-run audit` row), each with a mutation in `TestPlanLint`. The example plan
`agent/testdata/plan-example/` was updated: tool check step in phase `00`, keyed audit form, Undo by the
previous commit, Request mode row, evidence under `evidence/dry-run/`.

## Round 1 fixes, batch 2

From a second planning run (a pnpm workspace with a teaching fixture). Each test was written first and
seen to fail. The plan-row load went from 48,108 to 50,648 bytes (cap 48,500 to 51,000; the original cap
was 63,000); the every-session set is 17,154 of 17,500 (cap unchanged). The digest guide is 9,464 bytes
(cap 9,500); new rules for set members, override children, deprecated peers and identity-changing copies
live in `guides/audit-digest-detail.md`, and the size rule moved to a new `guides/refactor-size.md`
(loaded on a `code-change` row, not counted in the plan row).

- C1 Owner input blocks only dependents: `process/03-plan.md` Form phases, Decision policy and Dry run
  (real prerequisites only, both end states, dry run in the real execution order, Blocks cell); the
  plan-review skill's Depends and Blocks check; lint check `blocks-depends`. Tests
  `TestOwnerInputBlocksOnlyDependents`, `TestPlanLintBlocksCell`.
- C2 What counts toward refactor size: `guides/refactor-size.md`, pointed to from the decision policy.
  Test `TestRefactorSizeCounts`.
- C3 A `Clears` 0 row, the dry run decides: `guides/audit-digest.md` Count and order and the refresh row,
  `guides/audit-digest-detail.md` Set members that do not move, `process/03-plan.md` ledger rule. Test
  `TestZeroClearsDryRunDecides`.
- C4 Identity-changing left-open group: detail file. Test `TestIdentityChangingLeftOpen`.
- C5 Per-phase audits: `process/03-plan.md` Dry run. Test `TestPerPhaseAudits`.
- C6 Regenerated artefact exception: `process/03-plan.md` Baseline phase, tier-1 card. Test
  `TestRegeneratedArtefactException`.
- C7 One phase or two: `process/03-plan.md` Form phases and the teaching card. Test
  `TestMoveAndForcedEditsShareAPhase` (and `TestFixtureProducerPlanningContract` pins updated).
- C8 Override members cheapest route: detail file Override members, pointer in Cheapest route first. Test
  `TestOverrideMembersCheapestRoute`.
- C9 Deprecated peer target: detail file, `peers` flag row. Test `TestDeprecatedPeerTarget`.
- C10 Small facts (a to f): intake `command.txt`, `audit query dep` output shape, pnpm override and flag
  probe wording, baseline card tool check, final verification partial-copies cross-check, plan skeleton rows
  `Audit binary` and `Coverage and run conditions`, ledger Kind cell link. Test `TestSmallFactsBatch2`.
- C11 Lint robustness: the placeholder check skips fenced blocks and inline code spans, and the ledger
  splits on unescaped pipes only. Test `TestPlanLintMarkupAndPipes`. The earlier placeholder mutation now
  uses prose rather than a code span.

## Round 2 fixes

From the round 2 plan of the npm project and its independent assessment (one material finding). Each test
was written first and seen to fail. The plan-row load went from 50,648 to 50,526 bytes (cap 51,000
unchanged; the original cap was 63,000), because the phase-writing rules moved out of `process/03-plan.md`
into the new `guides/phase-writing.md` (named from `process/03-plan.md` and `SKILL.md`, not in the plan
row); the every-session set is 17,289 of 17,500 (cap unchanged). The baseline card cap is 3,100 bytes and
the plan skeleton cap 2,700.

- D1 Undo is never the answer to a failed precondition: `guides/phase-writing.md` (precondition step first,
  per-step "has the checkout changed", Undo checks the tree first), `templates/plan-phase.md`,
  `process/05-implement.md`, the plan-review Phase safety check, and lint check `precondition-step`. Test
  `TestUndoIsNeverTheAnswerToAFailedPrecondition`.
- D2 Commit, Verify and Checkpoint order: the last step commits, Verify runs on that commit and ends with the
  audit of it, Checkpoint is the tag, description and push; Undo returns to the previous commit. Same files
  plus `process/03-plan.md` Dry run, the example plan and the skeleton. Test `TestCommitVerifyCheckpointOrder`.
- D3 Tool and image identity: `process/03-plan.md` Baseline phase and `playbooks/regression-baseline.md`
  (testable acceptance rule, floating-tag pattern, audit SHA-256 plus digest-header build). Test
  `TestToolAndImageIdentity`.
- D4 A plan goes stale: `process/03-plan.md` Write the phase documents (plan time, the dry run's results,
  stop and re-run) and `process/05-implement.md`; `## Run` Plan time row. Test `TestPlanGoesStale`.
- D5 No hidden to-dos: `guides/phase-writing.md` Nothing is left to someone, plan-review check. Test
  `TestNoHiddenToDos`.
- D6 Key check before every audit command: `guides/phase-writing.md`, plan-review, example phases. Test
  `TestEveryAuditChecksTheKey`.
- D7 Literal Undo results and silent failures print their reason: `guides/phase-writing.md`. Test
  `TestUndoAndFailurePathsAreLiteral`.
- D8 Writes outside the checkout: `## Run` row in the skeleton and example, rule in `process/03-plan.md`
  Dry run. Test `TestWritesOutsideTheRepository`.
- D9 Run-specific lines named from `audit/internal/digest/markdown.go`: the header line with `generated`, the
  `Scope` condition (target revision) and the `Limits` condition (skipped-directory count); the `Usage scan`
  condition is no longer dropped. Test `TestFinalVerificationComparison`.
- D10 Override discovery and candidates: `process/02-triage.md` reads the override declarations;
  `process/03-plan.md` previews and audits each candidate (keep; remove; remove with the parent refreshed)
  and may add an in-range parent refresh as `derived by planner`. Tests `TestOverrideDiscovery`,
  `TestOverrideIsOnePlannerRule`.
- D11 Depends on versus byte-exact expectations: `guides/phase-writing.md`. Test `TestDependsOnVersusByteExact`.
- D12 Lint fences: `scripts/plan-lint.sh` tracks fence character and length (backticks or tildes), accepts
  `<br>` in cells; `guides/phase-writing.md` and the skeleton say how multi-line output is written. Test
  `TestLintFenceLength`.
- D13 Small corrections: (a) runtime field names (`playbooks/runtime-upgrade.md` separates record and
  companion fields), `TestRuntimeFieldNames`; (b) intermittent check, (c) loopback script, (d) reserved plan
  review, (e) no gate-evidence pointer on the planning path (`process/03-plan.md`, teaching card, `SKILL.md`),
  (f) `ecosystems/npm.md` partial-copy audit note, (g) the Planning card reading instruction in `SKILL.md`:
  `TestSmallRulesBatch3`.

## Owner directive: pull request topology

"The planning analysis should determine and document what PRs can be parallel (off main) versus
sequential stacked." Each test was written first and seen to fail. The plan-row load went from 50,526 to
52,916 bytes (cap 51,000 to 53,500; the original cap was 63,000); the every-session set is 17,272 of
17,500 (cap unchanged); `guides/pr-topology.md` was rewritten from 3,741 to 2,543 bytes (cap 3,600); the
plan skeleton cap is 3,200 bytes.

- Rule: `process/03-plan.md` Pull request delivery (per-phase `parallel`, `stacked on <nn>` or `none`, the
  alone-run evidence, shared files, merge order, the serial run branch as combined result, the
  not-proven-alone default). Test `TestPullRequestTopologyRule`.
- Branch cutting, verification and publication: `guides/pr-topology.md` (shortened); the executor in
  `process/05-implement.md` (explicit `--repo`, `--base`, `--head` from the Checkpoint, never retargets,
  earlier runs untouched, new branch names); `process/07-pull-request.md`, `zazzles-stacked-prs`
  `SKILL.md`, `SKILL.md`, `docs/agent/running-a-remediation.md` and `agent/install/SETUP.md.in` point to
  the one rule. Test `TestPullRequestTopologyRule`.
- Where it is written: `templates/plan.md` (`Delivery` column, `### Pull requests`) and
  `templates/plan-phase.md` (`## Checkpoint` names the branch, base and expectations). Tests
  `TestPlanOutputContract`, `TestPlanTopologySkeleton`.
- Plan review: the Delivery check of the `zazzles-remediation-plan-review` skill. Test
  `TestPullRequestTopologyRule`.
- Lint (`scripts/plan-lint.sh`, 17 checks): `plan-sections` (the `Pull requests` subsection),
  `delivery-column`, `delivery-value` (a valid value; a stack names an existing earlier phase) and
  `alone-evidence` (a `parallel` phase after `00` has `evidence/dry-run/alone-<nn>/`). Test
  `TestPlanLintTopology` (six mutations).
- Example fixture: phases 00, 01, 02, 04 and 05 parallel with alone-run folders, phase 03 stacked on 02,
  phase 06 `none`, and a `### Pull requests` section. Test `TestExampleTopology`.

## Round 3 fixes

From the first real use of the pull request delivery rule (an npm project with no hosted repository) and a
second planner's report (a pnpm workspace). Each test was written first and seen to fail. The plan-row
load went from 52,916 to 54,842 bytes (cap 53,500 to 55,000; the original cap was 63,000); the
every-session set is 17,450 of 17,500 (cap unchanged); the plan skeleton cap is 3,500 bytes and the
teaching card cap 3,200 bytes.

- E1 Every pull-request branch is verified with expectations from a dry run of exactly how it is cut:
  `guides/pr-topology.md` and `process/03-plan.md` (`evidence/dry-run/stacked-<nn>-on-<mm>/`, or a stated
  serial chain); lint check `stacked-evidence`. Test `TestEveryBranchHasExpectationsFromItsOwnCut`.
- E2 (revised by the owner decision of 2026-12-09 about a public delivery repository) A phase with no
  tracked change is `Delivery: none` and opens no pull request: the final verification and the baseline
  (the framework install is committed before planning). Plan documents, evidence and checkpoint
  descriptions stay under the ignored `.zazzles/runs/<run-id>/` and are not committed by default; a request
  may ask for them to be committed, and then phase 00 commits them scrubbed and is the first pull request.
  The `git add -f` of plan documents is gone from `process/05-implement.md`; `process/03-plan.md`,
  `guides/pr-topology.md`, the example and the lint (phase 00 may be `none` or `parallel`) agree. Test
  `TestPhaseWithNoTrackedChangeOpensNoPullRequest`.
- E9 Nothing machine-local is published: the pull request body is the checkpoint description rendered for
  publication, written to `.zazzles/runs/<run-id>/checkpoints/<nn>-<slug>.pr.md`, self-contained, with no
  absolute path, user or host name, temp directory, tool location, wrapper text or credential-file
  reference, and checked by a phase-given grep before `gh pr create --body-file`; commit messages follow
  the same rule; operator paths are recorded once in `context.md` and `## Run` and reached through
  variables (`ZAZZLES_AUDIT`, a wrapper path) that phase 00 exports and verifies and each precondition step
  repeats; `guides/guardrails.md` forbids publishing them and assumes a public repository. Rule owner
  `guides/phase-writing.md`; executor `process/05-implement.md`; lint check `pr-body-check` (a phase with a
  pull request names a `.pr.md` body and the grep check in its Checkpoint, with a mutation). Test
  `TestNothingMachineLocalIsPublished`.
- E3 Counts per branch: the `### Pull requests` table (skeleton and example) and lint check `pr-table`.
  Test `TestPullRequestsTable`.
- E4, E5 Merge order for an enabling phase; replay of the recommended order under
  `evidence/dry-run/merge-order/`: `process/03-plan.md`. Test `TestMergeOrderRules`.
- E6 The cut-and-return sequence and the removal of pull-request branches in Undo:
  `guides/phase-writing.md`, `templates/plan-phase.md`, the example Checkpoints. Test `TestCutAndReturnSequence`.
- E7 `docs/agent/installing.md` Update. Test `TestInstallingNotesNewerLint`.
- E8 (a) server teardown and the host-wide lock: `guides/parallel-work.md`, the baseline card; (b) a tool that
  changes during planning: `process/03-plan.md`; (c) `Audit gap:` decisions rows: the plan skeleton and the
  plan-review skill; (d) investigation reports under `evidence/investigations/`; (e) statement-only pins:
  the teaching card; (f) the deprecated peer rule and the parent-upgrade card; (g) one rule for alternatives:
  `guides/run-authority.md` and the detail guide; (h) every Undo run once, one followed by a second apply:
  `process/03-plan.md`; (i) dry-run audit location: `process/03-plan.md`; (j) phases with no commit: the
  phase skeleton and the example; (k) the keyed-run check against `raw/run.json` (`cache.sources[]` `keyed`):
  `guides/phase-writing.md`; (l) executor-specific values: `guides/phase-writing.md`; (m) N is 10: the baseline
  card; (n) the Review status line: the plan skeleton; (o) override removal and final newline:
  `ecosystems/npm.md`; (p) the planner may read the plan-review check list: `SKILL.md`. Test
  `TestRound3SmallRules`.
- Lint (`scripts/plan-lint.sh`, 20 checks): `stacked-evidence`, `pr-table` and `pr-body-check`, each with a mutation.
- Example fixture: stacked-03-on-02 and merge-order evidence, the Pull requests table, the cut-and-return
  Checkpoints, the keyed-audit rows, a no-commit baseline (`none`) and final verification, `ZAZZLES_AUDIT`
  in every audit command, and the `.pr.md` scrub check in each change phase.

## Round 3 fixes, batch 2

From the independent assessment of the plan that first used the cut-and-return sequence. Each test was
written first and seen to fail. The rules are in `guides/phase-writing.md` (new "Failure routing of the
pull-request sequence" section) and the plan-review skill, so the every-session set is unchanged; the
plan-row load is unchanged at 54,842 bytes.

- F1 (material) Failure routing of the pull-request sequence: phase 00 checks that the run's branch and tag
  names are free (`git branch --list`, `git tag --list`, `git ls-remote --heads`); `## If a step fails`
  covers cut, apply, verify, return, push and create; cleanup returns to the serial run branch at its
  tagged commit, deletes only a branch that is the phase's own (name and the start commit the cut step
  recorded), never deletes a pushed branch or closes a pull request, and leaves the serial commit
  ("serial verified, pull request not opened"; phases that do not stack on it continue). Plan-review
  "Pull-request sequence" row; lint check `branch-check` (phase 00's first step) with a mutation. Test
  `TestPullRequestSequenceFailureRouting`.
- F2 Later preconditions apply phase 00's tool-acceptance rule, never stricter literals. Test
  `TestLaterPreconditionsUsePhase00Rule`.
- F3, F4 Services check ports and leftovers first and tear down before Undo; Undo covers "no tag to
  remove". Test `TestServicesAndUndoVariants`.
- F5 The keyed-run check follows every audit command in every phase (plan review) and is on the bundle's
  run record, not on the environment. Test `TestServicesAndUndoVariants`.
- F6 `## Run` row `Expected results hold for` (skeleton and example). Test `TestExpectedResultsHoldForPlanTime`.
- Lint (`scripts/plan-lint.sh`, 21 checks): `branch-check`.

## Execution round 1

Measured evidence from the first complete execution of a plan: six phases and four draft pull requests,
executed as written by a lower-cost executor with one executor per phase, in about two minutes a phase.
Every step matched its expected result, and the rerun audit matched the prediction: predicted and actual
copies open were equal at every phase on the serial branch and on each pull-request branch. A second
planner applied the delivery rules to a pnpm workspace. Each test below was written first and seen to
fail. The plan-row load went from 54,842 to 55,246 bytes (cap 55,000 to 56,500; the original cap was
63,000); the every-session set is unchanged at 17,450 of 17,500; the plan skeleton cap is 3,900 bytes and
the `guides/pr-topology.md` cap 4,300. The rules live in the triggered guides (`guides/phase-writing.md`,
`guides/pr-topology.md`) so no every-session file grew.

- G1 Attribution places in the commit text and the body template: `guides/phase-writing.md`,
  `process/05-implement.md`, the phase skeleton and example. Test `TestAttributionPlaces`.
- G2, G3 Timing commands (`start.txt`, `end.txt`) and an end-state line in each Checkpoint: skeleton,
  guide, example. Test `TestTimingAndEndState`.
- G4, G5 Verify rows always have a command; displayed versus evidence output; exit-status lines for output
  that varies by host. Test `TestVerifyRowsAndLooseOutput`.
- G6 The final verification lists the run's pull requests and checks the default branch:
  `guides/pr-topology.md`, example phase 06. Test `TestFinalVerificationListsPullRequests`.
- G7 Branches whose stack parent chain equals the serial order are created at the serial commit:
  `guides/pr-topology.md`, `guides/phase-writing.md`. Test `TestSerialCommitBranches`.
- G8 Merge order across stacks: `process/03-plan.md`. Test `TestMergeOrderAcrossStacks`.
- G9 Pull request bodies at plan time (template plus renderer, or a pre-written body only where Verify has
  compared the results): `guides/phase-writing.md`. Test `TestPullRequestBodiesAtPlanTime`.
- G10, G11, G12 Operator variables repeated per command block, what a wrapper is, the service leftover
  check by kind, and Undo after a push: `guides/phase-writing.md`. Test `TestOperatorVariablesAndServices`.
- G13 Publication rehearsed against a local bare repository: `guides/pr-topology.md`. Test
  `TestPublicationRehearsal`.
- G14 Rule source stability: `docs/agent/installing.md` and the plan skeleton. Test `TestRuleSourceStability`.
- G15 Run-local harness scripts and a single failure-routing file keep phases short; the plan-review skill
  reports phase sizes and flags a phase above 12,000 bytes whose bulk is a repeated sequence (not a lint
  failure). Test `TestRunLocalHarness`.

## Execution round 2

Measured event from the second executed plan: an executor applied a phase correctly (lockfile hash, check
matrix and count of affected copies all as predicted), then stopped and ran Undo because the phase's Verify
compared the whole audit digest with the dry-run digest and one line differed: the audit's proposed target
for a set member that a later phase applies had moved to a release that passed the release-age floor after
the dry run. The executor behaved as instructed; the rule was too wide. Each test below was written first
and seen to fail. The plan-row load went from 55,246 to 55,444 bytes (cap 56,500; the original cap was 63,000); the every-session set is unchanged at 17,450 of 17,500. The new rules
live in `guides/phase-writing.md`.

- I1 The deciding comparison is the set of affected copies (package, version, scope, worst severity)
  against `copies.txt` beside the saved digest, produced by a harness script from `audit query deps` and
  `audit query dep <ID>` (read from `docs/audit/query.md`; `advisories` caps its copies). Forward
  recommendations are a `recommendation drift` block written to a notes file by a command, and never stop a
  phase or trigger Undo; a drift on a target the plan pins is reported to the Lead and the pin stands. The
  final verification compares the copy set and the package manager's own audit. The Verdict-and-action-table
  comparison is gone from `process/03-plan.md`, the plan-review skill and the example. Test
  `TestCopySetIsTheDecidingComparison` (and `TestFinalVerificationComparison`).
- I2, I3 The early lockfile hash line after each resolving command; stale means (a) lockfile, (b) copy set or
  (c) a project check, never drift; the Lead has the planner re-run the dry run from the failing phase on and
  executed phases stand: `guides/phase-writing.md`, `process/05-implement.md`, the skeleton, the example. Test
  `TestEarlyResolutionAndStaleMeaning`.
- I4, I5 Self-contained command blocks, completion markers for long checks, and advisory-count drift:
  `guides/phase-writing.md`. Test `TestSelfContainedBlocksAndAdvisories`.
- I6 Plan-review "Audit comparison" row.
- Lint (`scripts/plan-lint.sh`, 22 checks): `copies-check` (each change phase's `## Verify` names a
  `copies.txt` expectation), with a mutation.
- Example fixture: `copies-<nn>.txt` beside each saved digest, the harness scripts `copies.sh` and
  `compare.sh` (their SHA-256 checked in phase 00), the compare command with its three expected lines, and the
  early hash line in each resolving step.

## Owner directive: target line when a major is crossed

Decided by the owner on 2026-12-09, after the second executed plan stopped a framework at the first
major that cleared (two majors below the current line), which left two overrides and a deprecated linter
in place. A maintained application is better served by the later line: fixes are backported only to
supported lines, the cost of crossing a major is paid either way, and overrides and deprecated packages
are work deferred. The planner decides and shows both routes; it does not ask. Only a refactor sized
large reaches a person, as before.

Rules the skills must carry. They live in a new triggered guide, `guides/target-line.md` (cap 4,500
bytes), loaded from the `major` row of `guides/audit-digest.md` and from the decision policy of
`process/03-plan.md` by a pointer; no every-session file grows.

- T1 Posture. `.zazzles/config.json` carries `"upgrades": {"posture": "living"}`. Values: `living` and
  `frozen`. An absent key means `living`. The plan's Run table states it in an `Upgrade posture` row
  with its source (config value, or `default`).
- T2 No major crossed: unchanged. The smallest move that clears is the route, and `Cheapest route first`
  is asked before any major. The rules below apply only to a breaking line the plan still has to cross
  after that: a `major` row, a runtime move across a major, or a parent-led move whose parent crosses
  a major.
- T3 Two candidates per crossing when the posture is `living`. `latest`: the newest major line that has
  a release which is not a prerelease, is not deprecated, passes the plan's release-age policy and is
  not the line's first release (`x.0.0`); for a runtime, the newest line in active long-term support.
  `smallest`: the first line that clears. Packages that are released and moved together (a framework,
  its lint configuration, its required peers) are one crossing. When both name the same line there is
  one candidate and no comparison.
- T4 Both candidates are dry-run in the disposable clone: preview, install, the project's checks and an
  audit, with evidence under `evidence/target-line/<package>/<candidate>/`. Each records the copies
  cleared, the override entries left, the deprecated packages left, the refactor size by
  `guides/refactor-size.md`, and the line's end-of-support date when the project publishes one
  (`not published` otherwise).
- T5 Choice. `latest` is chosen when it clears at least every copy `smallest` clears, the project's
  checks pass and its refactor is not sized large. Otherwise `smallest` is chosen. The choice is a row
  under `## Decisions taken on a default`.
- T6 `latest` sized large. In a run that reviews the plan first, it is the owner question, with both
  sizes, `smallest` as the recommended fallback, and only the phases that depend on the answer blocked.
  In a just-do-it run nothing waits: `smallest` is planned and executed in full, and the later line is
  recorded as a decision row that starts `Later line not taken:` with its measured size, and is listed
  in the closeout report. The executor never carries out a refactor sized large.
- T7 Posture `frozen`: one candidate, `smallest`, as before this directive.
- T8 A deprecated peer target. The smallest in-range peer move still wins when no major is crossed or
  the posture is `frozen`. In a crossing under `living`, the `latest` candidate takes the peer to its
  supported line together with the package that admits it.
- T9 Plan summary. A `### Target line` section follows `### Left open`: one row per candidate with
  package, candidate, target, copies cleared, overrides left, deprecated packages left, refactor size,
  support end and `Chosen` (`yes` or `no`). With no crossing it says `No phase crosses a major.`; under
  `frozen` it says `Posture frozen: smallest clearing move.`
- T10 Lint (`scripts/plan-lint.sh`, check `target-line`): the section exists; it is one of the two
  sentences or a table in which every package has exactly one row with `Chosen` `yes` and, when it has
  two rows, both `latest` and `smallest`. With a mutation.
- T11 Plan review (`zazzles-remediation-plan-review`): a `Target line` row. Each phase that crosses a
  major has its candidates in the section, the evidence folders exist, and the choice follows T5.
- T12 The installed `config.json` asset gains the key; an existing configuration without it is read as
  `living` and is not rewritten. `docs/agent` documents the posture, the rule and the section.
- T13 The example fixture carries the section and its evidence, and passes the lint.

Acceptance: each rule has a test in `agent/plan_contract_test.go` written first and seen to fail; the
lint check has a passing and a mutated fixture; all gates pass; the byte figures of the plan-row load,
the every-session set, the skeleton and the new guide are recorded here with any cap that moved.

Not in scope: the audit's own recommendation (it still prints the first clearing line; the planner
derives `latest` from `audit query release` and the registry, and records it as `derived by planner`),
and executing a later line on any application.

### Implementation record

Each test below was written first and seen to fail. The plan-row load went from 55,444 to 55,915 bytes
(cap 56,500, unchanged; no cap moved); the every-session set is unchanged at 17,450 of 17,500; the plan
skeleton went from 3,519 to 3,870 bytes (cap 3,900); the digest guide from 9,464 to 9,486 bytes (cap
9,500); the new `guides/target-line.md` is 3,187 bytes (cap 4,500). The rule text lives in the triggered
guide; `process/03-plan.md` carries only pointers.

- T1, T2, T3, T4, T5, T6, T7, T8 The guide and its 4,500-byte cap: test `TestTargetLineGuide`.
- T2, T6, T8 pointers from `guides/audit-digest.md` (`major` row), `process/03-plan.md` (decision policy),
  `guides/audit-digest-detail.md` (deprecated peer target) and `guides/refactor-size.md`: test
  `TestTargetLinePointers`.
- T9 The `### Target line` section and `Upgrade posture` Run row in `templates/plan.md`, the Summary
  description in `process/03-plan.md` and its checklist item, and the example: test
  `TestTargetLineSummarySection` (and `TestPlanOutputContract` for the subsection order).
- T10 Lint check `target-line` (the script now names 23 checks in its header; the "22" above was the count
  before this round), with a passing fixture (two sentences, a two-candidate table) and mutations (section
  missing, two `yes`, no `yes`, one row `no`, two rows not `latest` and `smallest`, a loose sentence): test
  `TestTargetLineLint`.
- T11 Plan-review `Target line` row, and T6 the `Later line not taken:` listing in
  `templates/closeout-report.md` and `process/09-closeout.md`: test `TestTargetLineReviewAndCloseout`.
- T12 `"upgrades": {"posture": "living"}` in the installed `config.json`, a row in `install/SETUP.md.in`
  (`TestSetupGuide`), the installer's note for a kept config without the key (`TestKeptConfigNote`
  now expects `upgrades.posture`; the file is not rewritten), and `docs/agent/running-a-remediation.md`:
  test `TestUpgradePostureConfig`.
- T13 The example fixture: posture `living` from `default`, one `marked` row, candidate `latest`, `yes`:
  the fixture's digest names a single clearing line (14.1.0) and holds no other, so `smallest` and `latest`
  are the same line; one row, no comparison and no `evidence/target-line/` folder. Passes the lint
  (`TestPlanLint`, `TestTargetLineSummarySection`).
