# Remediation Framework 07.7 — Consolidation

**Drafted:** 2026-12-07. **Review shape:** one draft PR stacked on
[07.6](06-fix-first-workflow.md). If the diff passes about 1,500 changed lines, split at the
line between "Skills" and "Documents" below into two stacked PRs.

## Capability

Each rule has one owner and every other mention links to it. Contradictions between files are
resolved. Rules that accreted from single pilot findings live in the plan-review rubric or a
trigger-loaded guide, not in the planner's path. A test measures the bytes a planning run really
loads. The plan reviewer is a wired role with a prompt, a report and a round limit. Companion
skills, user documents, the design page and the series contract describe the restructured
framework.

## Required reading

- [Series index](README.md): Before and after document map, Punch-list traceability.
- [Plan-shape experiment learnings](../../../learnings/remediation-framework/plan-shape-experiment.md),
  section Framework review findings, for the duplicate clusters and contradictions.
- Every shipped skill file as it stands after 07.6.
- `docs/agent/`, `docs/dependency-remediation-flow.md`, `agent/README.md`,
  `agent/install/SETUP.md.in`, `.zazz/architecture/remediation-skills.md`,
  [the series contract](../contract.md).

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `S/` is `agent/assets/skills/`.
`D/` is `docs/agent/`.

## Audit inputs this phase assumes

None beyond [07.6](06-fix-first-workflow.md#audit-inputs-this-phase-assumes). User documents
describe the digest as the planner's input and link the audit's own user guide for its format.

## Scope

### Skills

#### One owner per rule

Keep the statement in the owner; replace every other statement with a link or delete it.

| Rule | Owner | Other places to reduce |
| --- | --- | --- |
| Decisions, defaults and the one owner question | `L/guides/run-authority.md` | `L/guides/guardrails.md`, `agent/install/SETUP.md.in`, `D/checkpoints.md` |
| Never merge, mark ready, push to integration, enable auto-merge | `L/guides/run-authority.md` | `L/SKILL.md`, `L/guides/guardrails.md`, `L/process/07-pull-request.md`, `S/zazzles-stacked-prs/SKILL.md`, `S/zazzles-pr-builder/SKILL.md`. The companion skills keep the one-line boundary `TestRoleBoundaries` pins |
| Lowest stable clearing target | `L/guides/run-authority.md` Decisions row | `L/process/02-triage.md`, `L/cards/refresh-in-range.md`, `S/zazzles-spec-builder/templates/remediation-spec.md`, `S/zazzles-spec-builder/review-checklist.md` |
| Disposable copy outside the target | `L/guides/guardrails.md` | Cards, `L/process/04-specify.md`, ecosystem guides, `L/guides/audit-evidence.md`, `S/zazzles-spec-driven/SKILL.md`, `L/templates/handoff-prompt.md` |
| The package manager writes the lockfile | `L/guides/guardrails.md` | `S/zazzles-stacked-prs/SKILL.md`, `L/guides/pr-topology.md`, `L/cards/refresh-in-range.md` |
| Native audit scopes | Ecosystem guide, `Re-audit` | `L/process/06-verify.md`, `L/process/09-closeout.md`, cards, `S/zazzles-spec-builder/templates/remediation-spec.md` |
| Fixed only when no installed path remains | `L/process/06-verify.md` | `L/cards/parent-led.md`, `L/process/09-closeout.md`, `L/guides/guardrails.md`, `S/zazzles-pr-review/remediation-checks.md`, `S/zazzles-pr-review/closeout-review.md`, `S/zazzles-pr-builder/templates/pr-body.md` |
| Closeout disposition vocabulary | `L/templates/closeout-report.md` | `L/process/09-closeout.md`, `S/zazzles-pr-review/closeout-review.md`, its report template, `D/running-a-remediation.md`. `TestCloseoutVocabulary` keeps the terms present in all four skill files as a term list, not a definition |
| Thin Lead, short reports, hand-off point | `L/process/05-implement.md` | `L/guides/roles.md`, `L/templates/handoff-prompt.md`, `L/SKILL.md` |
| Model tier per role | `L/guides/roles.md` | `L/SKILL.md`, `D/agents-and-reviews.md` |
| PR body standard and body lint | `S/zazzles-pr-builder/templates/pr-body.md` and `S/zazzles-pr-builder/SKILL.md` | `L/process/07-pull-request.md` lines 8 to 48 at `262e94b4` (PR body standard, body lint and the hosted-body rule, moved out); the base check from line 50 stays, `D/remediation-program.md` |
| Classification and terms | `L/guides/glossary.md` | `agent/install/SETUP.md.in`, `D/README.md`, `D/remediation-tiers.md`, the design page |
| Sequence and order | `L/process/03-plan.md` Route | `L/guides/checkpoints.md`, `L/guides/guardrails.md` Pace, `D/README.md` |
| Checks on a finished plan | `S/zazzles-remediation-plan-review/rubric.md` | `L/process/03-plan.md`, cards |
| Test disposition rules | Rubric `Tests and dispositions`; `L/cards/teaching-scenario-retirement.md` for retirement | `L/process/03-plan.md`, `L/guides/run-authority.md`, `L/guides/guardrails.md` |

#### Contradictions to resolve

| # | Contradiction | Resolution | Files |
| ---: | --- | --- | --- |
| 1 | A test edit in an upgrade item is always blocking, yet a retirement edits a test in the item that clears the flaw | An edit listed in the item's `Tests` table with a disposition is allowed; any other is blocking | `S/zazzles-pr-review/remediation-checks.md`, `L/cards/refresh-in-range.md` |
| 2 | Test items: "outside this template's scope" versus "use the remediation spec template" | A `test-first` item is a work order; the sentence in each file is replaced | `S/zazzles-spec-builder/SKILL.md`, `L/cards/test-first.md` |
| 3 | Three lists of who gets a separate spec reviewer | One sentence in `L/process/04-specify.md` (from 07.6); the others link | `S/zazzles-spec-builder/SKILL.md`, `D/agents-and-reviews.md` |
| 4 | Planning-only "makes no change" versus the ignore-file commit at intake | Planning-only makes one change: the ignore line for audit output, stated in `L/guides/run-authority.md`, consistent with the Lead boundary's named exceptions from 07.6 | `L/guides/run-authority.md`, `L/SKILL.md` |
| 5 | "Use only for a named unmerged prerequisite" versus "stack the ordered sequence" and "as a stack by default" | The first wins everywhere | `S/zazzles-stacked-prs/SKILL.md`, `agent/README.md`, `agent/install/SETUP.md.in` |
| 6 | Stack map in `stack.md` versus the track document | The overview's Sequence, with `templates/stack-map.md` only when a stack is published | `S/zazzles-stacked-prs/SKILL.md`, `D/running-a-remediation.md` |
| 7 | "Explicit greenlight from the committer", "ask the committer after two rounds" in companions | "The decision owner under the run authority"; round limits end in a recorded default, not a question | `S/zazzles-spec-builder/SKILL.md`, `S/zazzles-spec-builder/templates/remediation-spec.md`, `S/zazzles-spec-driven/SKILL.md`, `L/process/04-specify.md`, `L/process/08-review.md` |
| 8 | Plan-review front matter covers Code Scan and phased plans the lead skill does not produce | Front matter and body scoped to dependency plans; the Code Scan paragraph is removed | `S/zazzles-remediation-plan-review/SKILL.md` |

#### Pilot rules to the rubric or the hard-cases guide

Each paragraph is either a check on a plan (rubric row), a rare-case procedure
(`guides/hard-cases.md` section), or sample-specific (deleted).

| Source | Content | Destination |
| --- | --- | --- |
| `L/cards/baseline.md`, `L/guides/baseline-procedure.md` | Fail-closed fixture rule stated three times across the framework | One procedure in `guides/baseline-procedure.md`; one rubric row; the plan-review `SKILL.md` copy removed |
| `L/guides/baseline-procedure.md` | "A watcher can use a benign child to prove startup" | `guides/hard-cases.md`, Server-backed or long-running check, reworded as a general pattern |
| `L/guides/pr-topology.md:19-32` | "Independent delivery from a different framework setup" | Deleted from the guide; one rubric row under `Sequence and requirements` |
| `L/guides/run-authority.md:35-37` | Three single-scenario request rows | Folded into two general rows: "Remediate a fork that inherited keep-as-is statements" and "Remediate with a named preservation exception". `TestRunAuthorityRouting` rows updated to match |
| Rubric rows that close a single reviewer finding ("passes with new diagnostics or rules", "no interim mismatch") | - | Merged into the general row they refine |
| `L/templates/closeout-report.md:70-81` | Run-to-run time comparison | Deleted |
| `L/templates/phase-timing.md` | Whole file | Deleted; the ledger's Cost table remains |
| `D/running-a-remediation.md:322-337` | Framework-development guidance | Moved to `.zazz/learnings/remediation-framework/README.md` as a short section |

Rubric size and retiring rule, stated at the top of `rubric.md` and asserted by
`TestRubricStructure`: at most 150 rows and 25,000 bytes. A row is deleted when the lint enforces
the same thing. A row that names one tool or one failure is merged into the general row it
refines. At the cap, a PR that adds a row removes or merges one. The cap is not raised without
the owner.

#### Plan reviewer wiring

| File | Change |
| --- | --- |
| `L/guides/roles.md` | Row: Plan reviewer. Scope: applies the `zazzles-remediation-plan-review` skill to the frozen plan directory. Boundary: edits only its report. Model tier: most capable available, different from the planner where possible |
| `L/templates/handoff-prompt.md` | New `## Plan reviewer` section in the existing four-part shape: Role and boundary, Read (the plan directory, its freeze manifest, the audit digest), Return (`.zazzles/runs/<run-id>/reviews/plan-review-<n>.md`), Stop |
| `L/SKILL.md` | Router row: "Independent plan review: the `zazzles-remediation-plan-review` skill" |
| `S/zazzles-remediation-plan-review/templates/plan-review-report.md` | Verdict hint gains `ready with residuals` |
| `S/zazzles-remediation-plan-review/SKILL.md` | Round limit: three. After round three, items with unresolved material findings become residuals and the verdict is `ready with residuals`. Says the rubric is authoritative over any planner checklist |
| `agent/README.md` | Skill table lists seven skills |

#### Companion skills

| File | Change |
| --- | --- |
| `S/zazzles-spec-builder/templates/remediation-spec.md` | Remove inline variants for work that no longer gets a specification (in-range and parent-led wording); keep `major-with-code-change`, `replace`, `runtime-move` and retirement variants, each under a labelled subsection rather than bold inline sentences. Heading list unchanged, so `TestTemplateSections` passes |
| `S/zazzles-pr-builder/SKILL.md` | Commit-order table has one row per work type. Gains the body lint from `L/process/07-pull-request.md` |
| `S/zazzles-pr-review/spec-axis.md` | The baseline check IDs and the item's Definition of done are inputs |
| Five `SKILL.md` files with an "Adapted from ... at commit ..." line | Line removed; provenance recorded in `agent/PROVENANCE.md` (new, not shipped) |

#### Planner-load budget

Replace `TestPlanRowBudget` with `TestPlannerLoadBudget`. The planner load is everything a
planning run reads. The test measures two sets and prints both totals with per-file bytes.

Common to both sets, with the per-file caps the test also asserts:

| Files | Cap, bytes |
| --- | ---: |
| Every-session set (`SKILL.md`, `guides/guardrails.md`, `guides/untrusted-input.md`) | 17,500 |
| `process/01-intake.md` | 9,000 |
| `process/02-triage.md` | 9,000 |
| `process/03-plan.md` | 12,000 |
| `guides/plan-authoring.md` | 9,500 |
| `guides/glossary.md` | 7,000 |
| `guides/audit-digest.md` | 9,500 |
| `guides/usage-inventory.md` | 3,000 |
| `guides/run-authority.md` | 8,500 |
| `guides/checkpoints.md` | 8,500 |
| Seven `templates/plan/` files | 13,300 |
| `ecosystems/README.md` | 5,000 |
| The largest manager guide | 11,000 |
| Common total at the caps | 122,800 |

| Set | Adds | At the caps | Limit |
| --- | --- | ---: | --- |
| Typical | `cards/baseline.md`, `cards/remove-unused.md`, `cards/refresh-in-range.md`, `cards/direct-bump.md`, `cards/major-no-code-change.md` (5 x 3,500); the largest profile (2,200); one stack note (2,500, counted at its cap even when no note exists) | 145,000 | Hard cap 159,500 (the caps plus 10%) |
| Worst case | All fourteen cards (49,000); all three profiles (6,600); one stack note (2,500) | 180,900 | Reported in the test log; not capped |

For comparison, the load before this series is about 182,000 bytes, and the three process files
measure 44,891 bytes at `262e94b4` against a combined cap of 30,000 here. The planner's load
falls by about a fifth at the caps; the larger gain is the implementer's path.

Rules:

- Before measuring, bring each file under its cap by cutting text or moving it to its owner.
- If the typical set exceeds 159,500, or a file exceeds its cap, cut text. A cap is never raised
  without the owner; when no cut is possible without losing a rule, stop and report the per-file
  bytes.
- `TestEverySessionBudget` stays at 17,500. Each card, profile and stack note keeps its own cap
  from 07.3, 07.5 and 07.4.
- Router bytes in this phase: the plan-review row is paid for by replacing the opening
  paragraph's sentences on unattended running and delegation with a one-line link to
  `guides/run-authority.md`.

### Documents

| File | Change |
| --- | --- |
| `agent/README.md` | Seven skills; "How a run goes" follows the seven-step route; classification by work type |
| `agent/install/SETUP.md.in` | Checkpoint names match `L/guides/checkpoints.md`; plan directory; one owner question; stacking wording per contradiction 5; tier wording replaced |
| `D/README.md` | Glossary aligned with `L/guides/glossary.md` (the user glossary may be shorter; no term may differ in meaning) |
| `D/remediation-tiers.md` | Rewritten as the work-type page; file renamed `D/work-types.md` with links updated |
| `D/remediation-program.md` | Plan-set table is the fixed tree |
| `D/running-a-remediation.md` | Follows the route; `stack.md` reference fixed; development guidance removed |
| `D/remediation-specs.md` | When a specification is written; the spec brief |
| `D/checkpoints.md`, `D/agents-and-reviews.md` | Decision policy; plan reviewer; one sentence on spec review |
| `D/installing.md` | "in the execution increment" removed; rules precedence sentence explained |
| `D/dependency-replacement.md` | Removal of an unused dependency as its own, lighter path |
| `docs/dependency-remediation-flow.md` | Mapping table matches the crosswalk in `L/guides/audit-digest.md`; the worked example plans overrides as routine |
| `.zazz/architecture/remediation-skills.md` | Rewritten to the target architecture: seven skills, router, cards, profiles, ecosystem contract, fixed tree, rubric, lint. No "C1 to C6", no "optional sixth skill" |
| [`contract.md`](../contract.md) | Amended under its section 11 change rule: section 3 (tiers become the three classification fields, with the crosswalk), 7.1 to 7.3 (lifecycle and reviews per the proportional process), 9 (decision policy), 10.1 and 10.3 (file lists and run layout). Each amended section gets a dated change note |
| [`../README.md`](../README.md) | State column for 07; the tier table gains a pointer to the crosswalk |
| `.zazz/learnings/remediation-framework/README.md` | Short section received from the user guide |

## Rules that move

Covered by the tables above. The PR description carries one move table for Skills and one for
Documents, each row naming source, destination and "kept", "linked" or "deleted".

## Out of scope

- New behaviour of any kind. A change that alters what an agent does, beyond resolving a listed
  contradiction, belongs in an earlier phase or a new specification.
- `ecosystems/python.md`, `ecosystems/composer.md` and the installed copy of user documents
  (draft 06).
- Audit documents.

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | The typical planning set is at most 159,500 bytes; every file in the common table is within its cap; the test log prints the typical and worst-case totals | `go test -count=1 -v -run TestPlannerLoadBudget ./agent/` |
| AC2 | Each owned rule's key phrase appears in its owner and in no other shipped skill file. Phrases: "never merges", "lowest stable release that clears" (present from 07.6), "outside the audited target", "write the lockfile", "no installed path remains". Where the owner's sentence lacks the phrase it is reworded to contain it | `go test -count=1 -run TestSingleOwner ./agent/`; the companion one-line boundaries pinned by `TestRoleBoundaries` are allowlisted |
| AC3 | The plan reviewer has a roles row, a handoff prompt section, a router row and a stated round limit | `go test -count=1 -run TestPlanReviewerWiring ./agent/`; `TestTemplateSections` handoff subtest lists seven roles |
| AC4 | No shipped skill file contains "Adapted from"; `agent/PROVENANCE.md` names each of the five adapted skills with a full commit ID | `TestCompanionPortable` as edited |
| AC5 | `templates/phase-timing.md` does not exist and nothing names it | `TestSkillStructure`, `TestSkillReferences` |
| AC6 | The rubric still has the seven sections, unique IDs and the fixture-producer terms, states the retiring rule, and is at most 150 rows and 25,000 bytes | `TestRubricStructure`, `TestFixtureProducerPlanningContract` |
| AC7 | The eight contradictions are resolved as stated | Reviewer walkthrough against the table, with file and line in the PR description; `TestSingleOwner` covers 3 and 5 by phrase |
| AC8 | `agent/README.md` lists every skill folder under `agent/assets/skills/` | `go test -count=1 -run TestReadmeListsSkills ./agent/` |
| AC9 | User documents and the design page contain no "Tier 1", "Tier 2", "Tier 3", "C1" to "C6" or `plan.md` as the plan's name, outside a dated history or crosswalk section | `grep -nE 'Tier [123]\|\bC[1-6]\b' docs/agent docs/dependency-remediation-flow.md .zazz/architecture/remediation-skills.md` reviewed line by line in the PR |
| AC10 | `go test ./agent/...` passes at this layer, with layers 1 to 7 applied, and the Markdown checks pass | `go test -count=1 ./agent/...`, `go run ./tools/mdlint -all agent/assets`, and the changed-lines Markdown check from the [lint guide](../../../../docs/markdown-linting.md) |

## Tests that change in this phase

| Test | Change |
| --- | --- |
| `TestPlanRowBudget` | Replaced by `TestPlannerLoadBudget`; constant `planUnconditionalBudget` removed |
| `TestSingleOwner`, `TestPlanReviewerWiring`, `TestReadmeListsSkills` | New |
| `TestTemplateSections` | Handoff roles list gains "Plan reviewer" with input `plan directory>` and result `reviews/plan-review-<n>.md` |
| `TestSkillStructure` | Lead list drops `templates/phase-timing.md`; adds a constant for the plan-review skill name |
| `TestPhaseTimingRoutes` | Delete with the file |
| `TestCompanionPortable` | Provenance read from `agent/PROVENANCE.md`; the in-skill assertion inverted; the stacked-prs skill is added to the provenance check |
| `TestPlanReviewStructure` | The report template's Verdict hint reads `<ready, ready with residuals after round three, or revise>` |
| `TestGlossary` | Retired-terms allowlist reduced to the two settings rows |
| `TestRubricStructure` | Asserts the retiring rule's presence and the two size limits |
| `TestGuardrails`, `TestRoleBoundaries` | Unchanged from 07.6; must pass after the single-owner edits |
| `TestRunAuthorityRouting` | Rows updated to the two general fork rows; outcomes unchanged in meaning |
| `TestFixtureProducerPlanningContract`, `TestScopedRemediationExecutionContract` | Kept. Each entry may be retargeted to the rule's single owner; a term is removed only when its rule moved to a rubric row that `TestRubricStructure` checks by ID, and the PR lists each such term |
| `TestCloseoutVocabulary` | Unchanged |
| `agent/install/install_test.go` `TestSetupGuide` | Expected strings updated for checkpoint names and the plan directory |

## Verification scenarios

- A maintainer changes the rule about disposable copies. One file changes; `TestSingleOwner`
  fails if a second statement appears.
- A new pilot finds a plan-quality defect. The fix is one rubric row; the planner's load does not
  grow and `TestPlannerLoadBudget` is unaffected.
- A Lead dispatches a plan reviewer from the handoff template and receives a report at the stated
  path; a third `revise` ends with residuals, not a fourth round.
- A user reads `docs/agent/` end to end and meets one vocabulary: work type, version distance,
  needs spec.
- A retirement PR comments out a payload test listed in its `Tests` table. PR review does not
  flag it; an unlisted test edit in the same PR is blocking.

## Phase check

Go suites, both Markdown checks, lint on the example fixture. No model call. This layer merges
only after checkpoint M2 has a result or a recorded waiver
([index](README.md#validation-at-each-phase)).

## Dependencies

[07.6](06-fix-first-workflow.md).

## Do not change

- What any rule means, except the eight resolutions.
- Caps of cards, profiles, stack notes, templates, the rubric and the every-session set.
- The lint's checks.
- Draft specifications 04 to 06, beyond the README state row.

## Implementation prompt

Implement this specification stacked on 07.6. Write `TestSingleOwner` and
`TestPlannerLoadBudget` first; their failures are the work queue for Skills. Resolve
contradictions one commit each. Do Documents last, from the finished skills, and amend the
contract with dated notes. Split into two PRs at the Skills and Documents line if the diff is
too large to review.
