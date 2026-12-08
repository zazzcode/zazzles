# Remediation Framework 07 — Implementer-ready plans

**Drafted:** 2026-12-07. **Review shape:** eight stacked draft PRs, one per phase specification.
**Purpose of this draft:** make the design durable so it can be analysed and critiqued before any
phase is implemented. Nothing here is implemented yet.

## Purpose

A strong model writes the dependency remediation plan from the Dependency Audit's digest plus a
short code analysis. A lower-cost agent then implements each item from one self-contained work
order. After the audit the agent team resolves everything; the only default question for the
owner is how large a refactor to sign up for.

Today the framework cannot do that. Its plan templates are rule lists about evidence, receipts
and gates; no document tells an implementer what to change; and item instructions are deferred to
specifications written after plan approval. This initiative restructures the installed skills
under `agent/assets/skills/` into a router, small pattern cards, ecosystem guides, app profiles,
pure skeleton templates and a plan-review rubric, and fixes the plan a run produces to one file
tree with one work order per item.

Line references in this series point at commit `262e94b4`. When a line has moved, match by the
quoted heading or phrase.

## Required reading

- [AGENTS.md](../../../../AGENTS.md) and the [series contract](../contract.md).
- [Plan-shape experiment learnings](../../../learnings/remediation-framework/plan-shape-experiment.md):
  the durable record of the evidence summarised below.
- [Agent skill standard](../../../standards/agent-skills.md) and
  [spec hygiene](../../../standards/spec-hygiene.md).
- The audit initiative at `.zazz/specifications/audit/13-agent-ready-output/README.md` (not yet
  merged; PR to be recorded when opened; written in a separate session). This series names the audit capabilities it relies on
  and links that directory, never a single audit specification.

The experiment's working files are under the ignored `.zazz/ephemeral/plan-shape-experiment/`
and exist only in the checkout that ran it. Every fact a phase needs is restated in this series
or in the learnings record.

## Measured evidence

Fresh lower-tier readers scored existing plans and hand-built prototype plans on "could implement
correctly without asking questions" (1 to 5).

| Target | Existing plan, Sonnet-class / Haiku-class | Prototype, Sonnet-class / Haiku-class | Governance share, existing to prototype | Documents per item, existing to prototype |
| --- | --- | --- | --- | --- |
| vulnerable-node | 2 / not scored | 4 / 3 | about 85% to about 35% | 6 to 1-2 |
| vuln-nextjs | 3.5 / 2 | 4 / 3 | about 80% to about 55% | 4-5 to 2-3 |
| NodeGoat | 1.5 / not scored | about 4 / 2.5-3 | about 70-75% to about 25-33% | 6-8 to 3 |

- NodeGoat's existing plan routed 41 of 189 installed copies and left 148 as holds. The prototype
  planned zero residual, 118 of 189 cleared by removing unused direct dependencies, 10 mechanical
  items and 2 refactor briefs. That is a prediction: nothing was executed.
- Readers found broken prototype commands (a `jq` expression, a `grep` expectation, a readiness
  race, an update that rewrites the manifest). This is the case for the dry-run rule.
- The existing vuln-nextjs plan's strength was pre-run command blocks. The design keeps that.
- The planner load for one planning run is about 182,000 bytes; the budget test counts 62,000.
- About 4% of the 819 plan-template lines ask for content an implementer acts on.

## Target architecture

### Skill layout

Lead skill `agent/assets/skills/zazzles-dependency-remediation/` after phase 7:

```text
SKILL.md                       router: session modes, work-type table, load triggers, boundaries
process/01-intake.md ... 09-closeout.md
cards/                         one pattern card per work type (replaces playbooks/)
guides/                        guardrails, untrusted-input, run-authority, checkpoints, roles,
                               pr-topology, parallel-work, usage-inventory, audit-digest,
                               audit-evidence, baseline-procedure, plan-authoring, glossary,
                               hard-cases
profiles/                      legacy-app.md, vulnerable-lab.md, workspace.md
ecosystems/                    README.md (slot contract), npm.md, pnpm.md
ecosystems/stacks/             optional framework notes, loaded when the framework is declared
templates/plan/                00-overview.md, 01-baseline.md, work-order.md, spec-brief.md,
                               residual.md, 90-final-verification.md, ledger.md
templates/                     handoff-prompt.md, investigation-report.md, closeout-report.md,
                               run-state.md, carry-forward.md, run-log.md
scripts/plan-lint.sh           structural lint for a generated plan
```

| Part | Holds | Does not hold |
| --- | --- | --- |
| Router (`SKILL.md`) | Session modes, the work-type table, load triggers | Procedure |
| Pattern card | How to recognise, plan, carry out and verify one work type | Package-manager commands, review checks |
| Ecosystem guide | Named command and rule slots for one package manager | Process |
| Stack note | What moves together when one framework is upgraded (Next.js, Express, Django, Flask, Symfony) | Rules for one named application |
| App profile | Short adjustments loaded when a signal matches | Rules for one named application |
| Skeleton template | Headings, tables, one-line cell hints | Authoring rules |
| Authoring guide | How to fill the templates, the dry-run rule, the size budget | Checks on a finished plan |
| Plan-review rubric | Every check on a finished plan | Instructions for writing one |

### Planner input

The Dependency Audit digest is the planner's primary input: a compact Markdown table keyed by
declared direct dependency (action type, target version, exact package-manager command, copies
cleared and left, usage evidence, runtime requirement, stable IDs), with JSON Lines detail
records, a published schema and a small query command. The planner reads the digest first and
queries detail records only for the row it is working on. Each phase lists the digest facts it
assumes. The framework never waits on the audit: when a fact is absent or the audit marks it
partial, the planner derives it by the named bounded method and records one row in the ledger's
`Audit facts that are not records` with source `derived by planner`. Only when the bounded method
fails does that dependency become a stated residual.

### Fixed plan file tree

Every run writes exactly this under `.zazzles/runs/<run-id>/plan/`:

```text
00-overview.md             goal, counts, direct-dependency decisions, work items, sequence,
                           owner decisions, capability loss, end state
01-baseline.md             W00: conventions, checks with IDs, audit probe, known failures
items/W<nn>-<slug>.md      one self-contained work order, spec brief or residual per item
90-final-verification.md   combined checks and re-audit on the final head
ledger.md                  every audit record to its item or residual; decisions; revisions
work/                      optional machine-generated tables; never instructions
```

The legacy `plan.md` ledger, `phases/`, `tracks/` and `integration.md` fold into these files.
[Phase 1](01-plan-output-contract.md) writes out every skeleton.

### Classification

Three independent fields replace tiers, kinds, mechanisms and routes:

| Field | Values |
| --- | --- |
| Work type | `prepare-fork`, `prerequisite`, `remove-unused`, `refresh-in-range`, `direct-bump`, `major-no-code-change`, `major-with-code-change`, `parent-led`, `override`, `replace`, `teaching-scenario-retirement`, `residual` |
| Version distance | `none`, `in-range`, `patch`, `minor`, `major` |
| Needs spec | `yes`, `no` |

"Refactor" has one meaning: a hand-written change to application, test or configuration code
that a dependency change requires.

### Fix-first workflow

The same seven steps for every application:

1. Prepare the delivery fork.
2. Profile the application and read the audit digest.
3. Usage pass: remove what nothing references.
4. Fix and refresh inside declared ranges.
5. Bump direct dependencies, majors included, one per item.
6. Apply pattern cards to what remains (parent-led, override, replace, retirement, residual).
7. Final verification with a Zazzles re-audit.

The agent never passes a force flag unattended and always re-audits with the Zazzles audit.

### Proportional process

| Work type | Specification | Review |
| --- | --- | --- |
| `prepare-fork`, `remove-unused`, `refresh-in-range`, `direct-bump`, `major-no-code-change`, `parent-led`, `override`, `prerequisite` (test-first), `residual` | The work order is the specification | Plan review, then one review at the PR |
| `major-with-code-change` (unless every edit is enumerated with before and after text; then a work order, confirmed by plan review), `replace`, `prerequisite` (runtime move), `teaching-scenario-retirement` | Spec brief in the plan, tests first, then a specification | Plan review, spec review, PR review |

### Decision policy

Every decision except refactor size has a recorded default the agents act on, and the run never
stops for any other reason. Refactor sign-ups are batched once, up front, with sizes; when a spec
brief has a size-`S` option that option is the default and no sign-up is sent. Every finding ends
in one of three states: `cleared-by-item`, `awaiting-sized-refactor-sign-up`, or `residual` with a
reason and a re-check condition. An item awaiting a sign-up is not a residual. No risk is accepted
and no scope is deferred by the agent: such a finding is a residual the closeout lists. Critical,
high and known-exploited findings are always cleared; a moderate or low finding that only a
refactor would clear may close as an `explained` residual when the reachability check confirms
it is not reachable ([phase 6](06-fix-first-workflow.md#reachability-check)). Agents
continue past a blocked item. Overrides and removals of unreferenced dependencies apply without
asking.

## Before and after document map

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `S/` is `agent/assets/skills/`.

| Existing file | Disposition | Destination or change | Phase |
| --- | --- | --- | --- |
| `L/SKILL.md` | Keep, rewrite | Router with work-type table; ecosystem line derived from `ecosystems/` | 2, 3, 4, 5, 6, 7 |
| `L/process/01-intake.md` | Keep, slim | Digest-first intake; training-app signals move to `profiles/vulnerable-lab.md` | 3, 4, 5, 6 |
| `L/process/02-triage.md` | Keep, rewrite | "Profile and classify"; vocabularies to `guides/glossary.md`; manager rules to `ecosystems/` | 3, 4, 6 |
| `L/process/03-plan.md` | Keep, rewrite | Fixed tree file map, fix-first route; approval checklist replaced by lint and rubric | 2, 3, 4, 6 |
| `L/process/04-specify.md` | Keep, narrow | Only needs-spec items | 2, 3, 4, 6 |
| `L/process/05-implement.md` | Keep | Dispatch from a work order; track wording removed | 2, 3, 6, 7 |
| `L/process/06-verify.md` | Keep, extend | Becomes owner of candidate re-audit and gate evidence identity | 2, 3, 4 |
| `L/process/07-pull-request.md` | Keep, slim | Body standard and body lint move to `S/zazzles-pr-builder/` | 7 |
| `L/process/08-review.md` | Keep | Delegation wording aligned | 7 |
| `L/process/09-closeout.md` | Keep, slim | Disposition table owned by `templates/closeout-report.md` | 2, 4, 6, 7 |
| `L/playbooks/regression-baseline.md` | Convert to card and guide | `L/cards/baseline.md` and `L/guides/baseline-procedure.md`; receives W00 stages from `templates/plan.md` first | 2, 3 |
| `L/playbooks/tier-1-minor-bump.md` | Convert to two cards | `L/cards/refresh-in-range.md`, `L/cards/direct-bump.md` | 3 |
| `L/playbooks/compatible-major-upgrade.md` | Convert to card | `L/cards/major-no-code-change.md` | 3 |
| `L/playbooks/parent-upgrade.md` | Convert to card | `L/cards/parent-led.md`; override rules to `L/cards/override.md` | 3 |
| `L/playbooks/no-upgrade-replacement.md` | Convert to two cards | `L/cards/replace.md`, `L/cards/remove-unused.md` | 3 |
| `L/playbooks/runtime-upgrade.md` | Convert to card | `L/cards/runtime-move.md` | 3 |
| `L/playbooks/test-work-item.md` | Convert to card | `L/cards/test-first.md` | 3 |
| `L/playbooks/teaching-scenario-retirement.md` | Convert to card | `L/cards/teaching-scenario-retirement.md` | 3 |
| `L/playbooks/audit-evidence.md` | Move, fix references | `L/guides/audit-evidence.md` | 3 |
| (none) | Add cards | `L/cards/major-with-code-change.md`, `override.md`, `remove-unused.md`, `residual.md` | 3 |
| (none) | Add card | `L/cards/prepare-fork.md` | 5 |
| `L/guides/guardrails.md` | Keep, slim | "Never" list follows the decision policy; duplicates linked to owners | 2, 3, 4, 6, 7 |
| `L/guides/untrusted-input.md` | Keep | No change | - |
| `L/guides/checkpoints.md` | Keep, slim | Placeholder check replaced by `scripts/plan-lint.sh`; decision location is the ledger | 2, 3, 6 |
| `L/guides/run-authority.md` | Keep, rewrite | Owner of the decision policy; pilot request rows removed | 3, 5, 6, 7 |
| `L/guides/audit-recommendations.md` | Rename, rewrite | `L/guides/audit-digest.md`: digest first, companion fallback | 3, 4, 6 |
| `L/guides/roles.md` | Keep, extend | Plan reviewer row; who runs dry runs | 3, 6, 7 |
| `L/guides/pr-topology.md` | Keep, slim | Pilot-only section removed | 7 |
| `L/guides/parallel-work.md` | Keep | Track wording removed | 2 |
| `L/guides/usage-inventory.md` | Keep, extend | Evidence classes for the usage pass | 2, 6 |
| `L/ecosystems/npm.md`, `pnpm.md` | Restructure | Slot contract; receive manager rules from neutral files | 4 |
| (none) | Add | `L/ecosystems/README.md` slot contract | 4 |
| `L/templates/plan.md` | Delete | Tables to `templates/plan/00-overview.md` and `ledger.md`; W00 procedure to the baseline card; packaging identity to `process/06-verify.md` | 2 |
| `L/templates/plan-overview.md` | Delete | Skeleton to `templates/plan/00-overview.md`; scheduling to `process/03-plan.md` | 2 |
| `L/templates/plan-phase.md` | Delete | Verification procedure to `process/06-verify.md`; plan checks to the rubric; hard cases to `guides/hard-cases.md` | 2 |
| `L/templates/handoff-prompt.md` | Keep, retarget | Inputs are the work order and baseline; plan reviewer prompt added | 2, 3, 4, 5, 6, 7 |
| `L/templates/investigation-report.md` | Keep | Disposable-copy location corrected | 2, 4 |
| `L/templates/closeout-report.md` | Keep, slim | Framework-evaluation timing removed | 2, 4, 6, 7 |
| `L/templates/phase-timing.md` | Delete | Cost rows in `templates/plan/ledger.md` | 7 |
| `L/templates/run-state.md`, `carry-forward.md`, `run-log.md` | Keep | Agents table moves to run state | 2 |
| (none) | Add | `L/templates/plan/*.md`, `L/guides/plan-authoring.md`, `L/scripts/plan-lint.sh` | 1 |
| (none) | Add | `L/guides/glossary.md` | 3 |
| (none) | Add | `L/guides/hard-cases.md` | 2 |
| (none) | Add | `L/profiles/legacy-app.md`, `vulnerable-lab.md`, `workspace.md` | 5 |
| `S/zazzles-spec-builder/SKILL.md` | Keep, narrow | Author mode starts from a spec brief; track section removed | 2, 3, 6, 7 |
| `S/zazzles-spec-builder/review-checklist.md` | Keep | Reviewer lists aligned to one owner | 7 |
| `S/zazzles-spec-builder/templates/remediation-spec.md` | Keep, trim | Variants for work types that no longer get a specification removed | 2, 7 |
| `S/zazzles-spec-builder/templates/track.md` | Delete | Folded into work orders and the overview's Sequence | 2 |
| `S/zazzles-spec-builder/templates/spec-review-report.md` | Keep | No change | - |
| `S/zazzles-spec-driven/SKILL.md` | Keep, extend | Implements a work order or a specification | 3, 6, 7 |
| `S/zazzles-pr-builder/SKILL.md`, `templates/pr-body.md` | Keep, extend | Commit order per work type; owns body standard and body lint | 3, 7 |
| `S/zazzles-pr-review/*` | Keep | Test-edit rule fixed; work order accepted as the contract | 3, 6, 7 |
| `S/zazzles-remediation-plan-review/SKILL.md` | Keep, restructure | Structure section, rubric file, report template, round limit | 1, 2, 3, 7 |
| (none) | Add | `S/zazzles-remediation-plan-review/rubric.md`, `templates/plan-review-report.md` | 1, 2 |
| `S/zazzles-stacked-prs/SKILL.md`, `templates/stack-map.md` | Keep | Stacking wording aligned with `guides/pr-topology.md` | 2, 7 |
| `agent/install/rules-section.md.in` | Keep, extend | Rules precedence sentence | 5 |
| `agent/assets/zazzles/config.json` | Keep | Two retired keys removed from the shipped default | 6 |
| `agent/install/install_test.go` | Keep | Expected strings follow the templates | 2, 5, 6, 7 |
| `docs/agent/*`, `agent/README.md` links to deleted files | Fix links only | Each link to a deleted template or playbook points at the new owner in the phase that deletes the file | 2, 3 |
| (none) | Add | `L/ecosystems/stacks/` contract and skeleton; notes are written only when a measured round shows the need | 4, 8 |
| `agent/install/SETUP.md.in`, `agent/README.md`, `docs/agent/*`, `docs/dependency-remediation-flow.md`, `.zazz/architecture/remediation-skills.md` | Keep, update | New vocabulary, tree and workflow (`SETUP.md.in` also in 2 and 5) | 2, 5, 7 |

## Phases

| Phase | Specification | Delivers | Depends on | Audit capability needed |
| ---: | --- | --- | --- | --- |
| 1 | [Plan output contract](01-plan-output-contract.md) | Skeleton templates, authoring guide, structural lint, example plan fixture, plan-review structure section and report template. Additive: nothing routes to it yet | `stage` | None |
| 2 | [Plan-set cutover](02-plan-set-cutover.md) | The planner writes the fixed tree; legacy plan templates and the track template are removed; process text leaves templates for its owners | 1 | None |
| 3 | [Pattern cards and router](03-pattern-cards-and-router.md) | Playbooks become cards, missing cards added, classification axes, glossary, work-type router table | 2 | None |
| 4 | [Ecosystem slot contract](04-ecosystem-slot-contract.md) | Slot contract, npm and pnpm restructured, manager rules leave neutral files, neutrality test | 3 | None |
| 5 | [Delivery fork and app profiles](05-delivery-fork-and-app-profiles.md) | `prepare-fork` card, three profiles, installer rules precedence | 4 | None |
| 6 | [Fix-first workflow](06-fix-first-workflow.md) | Digest-first intake, the seven-step route, proportional process, decision policy, dry-run rule, size budget | 5 | Digest contract (audit README); a bounded fallback for every fact when absent |
| 7 | [Consolidation](07-consolidation.md) | Contradictions, duplicate clusters, pilot rules to the rubric, measured planner-load budget, reviewer wiring, companion skills, user documents, design page, contract amendment | 6 | None beyond 6 |
| 8 | [Validation loop](08-validation-loop.md) | The measurement protocol used by the checkpoints after phases 2 and 6, the full reading rounds, execution trials, keep-or-revert record | 7 (its protocol section is used from phase 2) | Digests when available; fallbacks recorded |

The suggested order put the workflow third. It moves to sixth because the workflow consumes
cards, ecosystem slots and profiles, and because it is the only construction phase that needs
the audit digest. Phases 1 to 5 can then land before the audit work finishes. The suggested first
phase is split in two so the additive templates and lint can be reviewed apart from the cutover
that deletes 819 template lines and rewires eleven tests.

Every phase carries the acceptance row "`go test ./agent/...` passes at this layer" and a list
"Tests that change in this phase". A layer is green with only itself and its parents applied.

### Stacked PR order

One branch per phase, one draft PR each. The bottom PR targets `stage`; each higher PR targets
its parent's branch while the parent is open.

| Layer | Branch | Base |
| ---: | --- | --- |
| 1 | `agent-07-1-plan-output-contract` | `stage` |
| 2 | `agent-07-2-plan-set-cutover` | layer 1 |
| 3 | `agent-07-3-pattern-cards` | layer 2 |
| 4 | `agent-07-4-ecosystem-slots` | layer 3 |
| 5 | `agent-07-5-fork-and-profiles` | layer 4 |
| 6 | `agent-07-6-fix-first-workflow` | layer 5 |
| 7 | `agent-07-7-consolidation` | layer 6 |
| 8 | `agent-07-8-validation` | layer 7 |

Layers 2 to 7 change the installed behaviour together. `stage` is not promoted to `main` between
the merge of layer 2 and the merge of layer 7; if a promotion cannot wait, layers 2 to 7 merge as
one unit. Layer 2 puts the twelve work types, the five version distances and their one-line
meanings in `guides/plan-authoring.md` under `Which template`; layer 3 moves them to the glossary
and leaves a link. Links from `docs/agent/` and `agent/README.md` to a deleted template or
playbook are fixed in the layer that deletes it.

### Validation at each phase

Each phase ends with a phase check that needs no model: the Go suites, whole-tree Markdown lint
and the structural lint on the example fixture.

Two measurement checkpoints are required, not optional. Each uses the protocol in
[phase 8](08-validation-loop.md#protocol) and its [keep or revert](08-validation-loop.md#keep-or-revert)
rule, and each runs on the owner's go-ahead because it uses paid model time.

| Checkpoint | After | Runs | Decides |
| --- | --- | --- | --- |
| M1 | Layer 2 | Regenerate one plan (vulnerable-node) from the layer-2 skills; lint; two readers per tier | Whether the fixed tree alone moves the scores; keep or revert layer 2's routing |
| M2 | Layer 6 | Regenerate all three plans from the layer-6 skills; lint; plan review; two readers per tier | Whether cards, slots, profiles and the workflow reach the reading targets before consolidation |

If the owner defers a checkpoint, later layers are still implemented and reviewed as drafts. The
layer after the checkpoint (layer 3 for M1, layer 7 for M2) is not merged until the checkpoint
has a recorded result or the owner records a waiver in
`.zazz/evaluation/remediation-plan-validation.md`.

### Budgets at each phase

Each phase PR records the `TestEverySessionBudget` bytes and the router line count before and
after (17,052 of 17,500 bytes and 113 of 150 lines at `262e94b4`). The every-session budget is
not raised. Router growth is paid for in the same PR by moving text out of `SKILL.md` to its
owner: the session paragraph's mode details to `guides/run-authority.md`, and the Boundaries
bullets on publication and the thin Lead to `guides/run-authority.md` and
`process/05-implement.md`, with a one-line link each. The program table stays
(`TestAuditStepZero` pins it). Each phase that grows the router says which of these it uses.

The planner load is everything a planning run reads: the every-session set, the plan-row process
files, the authoring guide, the glossary, the digest guide, the plan templates, the ecosystem
contract and one manager guide, the cards for the work types present in the plan, and matched
profiles and stack notes. [Phase 7](07-consolidation.md#planner-load-budget) measures two sets:

| Set | Cards and notes counted | At the per-file caps | Limit |
| --- | --- | --- | --- |
| Typical | Baseline, `remove-unused`, `refresh-in-range`, `direct-bump`, `major-no-code-change`; one profile; one stack note | 145,000 bytes | Hard cap 159,500 bytes (caps plus 10%) |
| Worst case | All fourteen cards; all three profiles; one stack note | 180,900 bytes | Reported in the test log, not capped |

The load before this series is about 182,000 bytes. Files rarely sit at their caps, so the
measured typical value is expected to be lower; the test also prints it. When a measured value is
over a cap, text is cut. A cap is never raised without the owner.

## Recommended course of action

1. Review and critique this series and the audit initiative together. Check each phase's "Audit
   inputs this phase assumes" against the audit initiative's "Framework consumers" section.
2. Implement the audit initiative first (separate specifications, separate session).
3. Implement framework phases 1 to 8 in stack order, with checkpoints M1 and M2.

| Framework phase | Needs the audit work | Why |
| ---: | --- | --- |
| 1, 2 | No | Templates, lint and relocation of existing text. Column names for digest facts are fixed here and filled later |
| 3, 4, 5 | No | Cards, ecosystem slots and profiles describe work, not audit output |
| 6 | No, but faster with it | Intake reads the digest; every fact has a bounded fallback, so the phase is written against the audit README's contract and does not wait for a merge |
| 7 | No | It follows 6 only to avoid editing the same files twice |
| 8 | No, but the comparison is cleaner with it | Rounds record which facts came from the digest and which from fallbacks |

No phase waits on the audit. Phases 1 to 5 do not read audit output at all. The default order is
still audit first, because the planner is fastest when the digest supplies the facts.

## Supersession of drafts 04, 05 and 06

| Draft | Superseded or absorbed here | Stays with the draft |
| --- | --- | --- |
| [04](../04-tier-2-major-bumps.md) | `playbooks/tier-2-major-bump.md` (becomes `cards/major-no-code-change.md`); the `playbooks/test-work-item.md` shape and `guides/safety-tests.md` (become `cards/test-first.md`); `templates/test-spec.md` (not adopted: a test-first item is a work order); override commands (ecosystem slot `force-version`); D-1 fix mechanism order (replaced by the fix-first workflow); D-6 grouping (majors are one per item) | D-4 what a safety test asserts, D-5 the can-fail check and D-8 test PR review, which phase 3 carries into `cards/test-first.md` unchanged; the `npm-major` fixture; its trial criteria; `docs/agent/safety-tests.md` |
| [05](../05-tier-3-and-replacement.md) | `playbooks/tier-3-major-refactor.md` (becomes `cards/major-with-code-change.md`); the replacement playbook shape (`cards/replace.md`); D-1 approach options and D-2 size guard (replaced by the spec brief's sized options); the `Tier 3` and `Replacement` template variants (trimmed in phase 7) | D-3 peers move together, D-4 deprecations visible and D-5 changed calls listed, carried into the card; the `npm-refactor` and `npm-no-fix` fixtures; its trial criteria |
| [06](../06-python-composer-closure.md) | "all contract §10.1 sections" for `ecosystems/python.md` and `ecosystems/composer.md`: they fill the slot contract of phase 4 instead; D-1 and D-2 commands become slot values | Answer keys, installed user documents, closure of the series. Django and Flask stack notes are written with the Python guide and the Symfony stack note (Flex recipes, bundle registration) with the Composer guide, each in the `ecosystems/stacks/` shape from phase 4 |

Phase 7 amends [contract](../contract.md) sections 3, 7.1 to 7.3, 9, 10.1 and 10.3 under its
change rule. Until then the contract's tier text describes the shipped behaviour.

## Punch-list traceability

Items are from the framework consistency review recorded in the
[learnings record](../../../learnings/remediation-framework/plan-shape-experiment.md#framework-review-findings).

| Item | Problem | Phase |
| --- | --- | --- |
| P0-1 | No per-item runbook | 1 (template), 2 (required per item) |
| P0-2 | Plan output structure not deterministic | 1 (tree, skeletons, lint), 2 (cutover) |
| P0-3 | No workflow view separating simple bumps from majors | 1 (overview Work items table), 3 (work-type table), 6 (route) |
| P0-4 | Majors under-specified; "refactor" ambiguous | 3 (two major cards, glossary) |
| P0-5 | Simple bumps pay for a second document | 6 (proportional process) |
| P1-1 | Preview location contradiction | 4 |
| P1-2 | Test-edit rule blocks sanctioned retirement edits | 7 |
| P1-3 | Process lives in templates | 2 |
| P1-4 | Accreted pilot rules inflate planner load | 2 (template-hosted rules), 7 (the rest, test conversion) |
| P1-5 | Budget test hides two thirds of the load | 7 |
| P1-6 | Eight classification axes, four meanings of "state" | 3 |
| P1-7 | Plan reviewer not wired in | 1 (report template, path), 7 (role, prompt, round limit, router) |
| P1-8 | Override, removal, runtime, replacement lack card shape | 3 (cards), 4 (remove and force-version slots) |
| P1-9 | Ecosystem specifics in neutral files | 4 |
| P1-10 | Planner told to preview without the commands | 4 (slot `lock-only-preview`), 6 (who runs it) |
| P2-1 | Stale stacking wording | 7 |
| P2-2 | Stale checkpoint names and design page | 7 |
| P2-3 | Tier 1 described as "inside the range" | 3 (glossary crosswalk), 7 (user documents) |
| P2-4 | Broken references and leftovers | 2 (`checkpoints.md`, spec-builder track map), 3 (`audit-evidence`, tier-1 leftover), 6 (`04-specify.md`) |
| P2-5 | Duplicate rule statements | 7 |
| P2-6 | Delegation residue in companion skills | 7 |
| P2-7 | Spec template variants; test-spec contradiction | 7 |
| P2-8 | After-audit path and separate-review lists disagree | 2 (after-audit path, with gate evidence identity), 7 (review lists) |
| P2-9 | Framework-evaluation material in customer artefacts | 2 (plan fields), 7 (`phase-timing.md`, closeout, user guide) |
| P2-10 | "Adapted from" provenance lines in shipped skills | 7 |
| Review 3.3 items 1 to 9 | Fixed tree, pure templates, per-item document, workflow page, legends, `W<nn>` IDs, integration skeleton, review report, lint | 1 |
| Review 3.3 item 10 | One filled example plan used by a test | 1 |
| Contradiction 7 | Lead never runs dependency commands, yet previews | 6 |
| Contradiction 9 | Planning-only "makes no change" versus the ignore-file commit | 7 |

Top improvements from the six lower-tier reader reports:

| Improvement | Phase |
| --- | --- |
| One self-contained work order per item with commands, expected results, stop rule | 1 |
| Class of change on every item; terms defined once | 1 (header table), 3 (glossary) |
| Governance out of the implementer path | 1 (ledger holds it), 2 |
| Concrete values instead of free shell variables; one Conventions block | 1 (baseline Conventions) |
| One default order and one fallback, in one place | 1 (overview Sequence) |
| Readiness in one table: item, can start when, answered by | 1 (overview Owner decisions; item Requires) |
| Decision tree for likely failures instead of "stop and report" | 1 (Fallbacks section) |
| Branch, base, title, commit message and evidence to attach per item | 1 (PR section) |
| Definition of done tied to ledger rows and advisory IDs | 1 |
| "Record X, proceed if Y, else stop" for every unverified value | 1 (lint check L11) |
| Baseline checks referenced by an ID that exists | 1 (lint check L19) |
| Expected diff as a mechanical rule, not field by field | 1 (authoring guide) |
| Read-first line; baseline checks by ID | 1 |
| Owner decisions in one table with "proceed on default" | 1 |
| Capability-loss table in the overview | 1 |
| Run every command once before hand-off | 6 (dry-run rule) |
| Evidence kept with the PR, not in a temporary directory | 1 (PR section), 6 |
| Roll residuals up to controller-level decisions | 6 (direct-dependency table from the digest) |
| Applicability check when the start state has moved | 1 (Preconditions) |
| Self-contained spec brief: sized options, approval record, split | 1 |
| Real audit probe instead of a pseudo-command | 1 (baseline Audit probe) |
| Mechanical changelog check or reviewer-only marking | 3 (major cards) |
| Hash walls out of plan prose | 2 (identity moves to `process/06-verify.md` and evidence files) |
| Per-direct-dependency action table, changed-tree resolution, usage signal, digest size | Audit initiative, out of scope here |
| Prepared alternative when a step depends on unconfirmed package-manager behaviour | 1 (Fallbacks), 6 (dry run) |
| Post-merge rollback | Declined: the agent never merges; the committer owns merged state |
| Timing and network cost summary per check | Declined as a required field; the baseline Checks table has a Needs column |

No punch-list item is unplaced.

## Risks

| Risk | Mitigation |
| --- | --- |
| The restructured skill does not reproduce the prototype scores, which came from hand-guided planners | Checkpoint M1 measures after layer 2, M2 after layer 6, each with keep-or-revert; phase 8 runs the full loop |
| Protections learned in sixteen pilot rounds are lost when rules move to the rubric | Phases 2 and 7 move text to a named destination and keep one test per moved rule until its structural replacement passes |
| Self-contained work orders drift from the baseline they reference | Items reference baseline checks by ID; lint check L19 rejects an ID with no baseline row |
| A wrong "unused" finding removes a dependency loaded dynamically | `cards/remove-unused.md` requires every evidence class searched, which is deliberately broader than the directive's four so that fewer dependencies qualify, and a boot check; the item is one revert |
| The shell lint is brittle on Markdown tables | The lint checks headings, fixed table headers and enumerations only; a Go test runs it on a good fixture and on one mutation per check |
| The digest contract changes after phase 6 | The crosswalk is one table in `guides/audit-digest.md`; an unknown action class falls back to planner classification; a follow-up PR corrects field names |
| The slot contract is wrong for single-version ecosystems | Phase 4 states each slot's Python and Composer reading and the four additions the review found; the first non-Node guide may amend the contract in its own PR |
| The planner load is cut by about a fifth, not by half | Stated honestly: typical set at most 159,500 bytes against about 182,000. The gain this series claims is in the implementer's path (one work order, one card, the baseline), not in the planner's |
| The rubric becomes the new place rules accrete | Capped at 150 rows and 25,000 bytes with a retiring rule (phase 7) |
| The installed skills are a hybrid between layers 2 and 7 | `stage` is not promoted to `main` in that window; interim legend in the authoring guide |
| A deferred checkpoint lets unmeasured layers pile up | The layer after a checkpoint does not merge without a result or a recorded waiver |
| Eight stacked PRs are slow to land | No phase waits on the audit; phases 1 to 5 do not read audit output |

## Critique and open questions

Strongest objections:

- **The evidence is thin.** One reader per tier per target, subjective scores, three Node
  applications, and prototypes written by a strong model with a shape document and human steer.
  M1 and M2 now measure the installed skills early, with two readers per tier, but that is still
  a small sample.
- **Nothing was executed.** Prototype scores measure readability. The prototypes contained
  commands that fail. Execution is first measured in phase 8.
- **The planner's load barely shrinks.** At the per-file caps the typical planning load is
  145,000 bytes. The design moves governance out of the implementer's path; it does not make
  planning cheap. A reader who expected "less is more" for the planner will not find it here.
- **Sixteen mandatory work-order sections** are filled with "None and a reason" for a one-command
  refresh. The governance proxy now counts them as actionable, which makes the 35% target
  reachable but also easier to meet without the plan being leaner.
- **One review instead of two for most items.** Dropping the separate specification moves all
  risk to plan review. A plan-review miss now reaches an implementer directly.
- **Automatic overrides and removals reduce owner control.** An override is debt, and "nothing
  references it" can be wrong for plugins, dynamic loading and deployment files outside the
  repository.
- **No question but refactor size.** Risk acceptance, scope deferral, an unmet objective and a new
  check failure all become residuals reported at closeout. An owner who wanted to be asked about
  any of them learns at the end.
- **Zero findings by deletion.** A capability-loss table records a loss; it does not prove the
  owner wanted it.
- **The dry-run rule may cost what the lean plan saves.** Its cost per plan is unmeasured.
- **A fixed tree may not scale** to a workspace with many manifests or a plan with fifty items.
- **The ecosystem contract and stack notes are designed from Node alone.**
- **The rubric is still a sink.** A cap and a retiring rule bound it; they do not show which rows
  earn their place.

Evidence that would change the design:

- M1 showing no score change from the fixed tree alone on the smallest target.
- Execution trials where work orders fail more often than specifications did on the same items.
- Plan review missing defects that the old specification review caught, on replayed pilot plans.
- Dry-run cost above the planner tokens saved.
- A Python or Composer guide that cannot fill the slots without changing neutral files.
- The measured typical load sitting at its cap after phase 7.

Still unmeasured:

- Any execution of a fixed-tree plan by a lower-cost implementer.
- Planner tokens and wall time for the new shape against the old.
- Reader variance beyond two readers per tier.
- Workspaces, non-Node ecosystems, and applications with more than about fifteen items.
- Whether plan review catches broken commands without the dry run.
- Whether the usage pass's "unreferenced" survives a boot-and-test check after removal.

Open design questions for the owner, each with the default this draft assumes. These are
questions about the design, not questions a run asks.

| Question | Default |
| --- | --- |
| Is a prerelease target ever acceptable? | No; the finding becomes a residual |
| Does `teaching-scenario-retirement` need a specification? | Yes |
| Plan-review round limit | Three; unresolved items become residuals and the rest proceeds |
| Typical planner-load cap after phase 7 | 159,500 bytes, from the per-file caps plus 10% |
| Do retired tier settings in `.zazzles/config.json` still act? | No; they are read, reported as retired and ignored |
| Readers per tier per plan | Two; a difference under 0.5 is no change |

## Decisions made while drafting

1. **Eight phases, reordered.** The output contract is split into an additive phase and a
   cutover, and the workflow moves after cards, slots and profiles. Reasons are under
   [Phases](#phases).
2. **No root `plan.md`.** The entry document is `plan/00-overview.md`. Checkpoint decisions,
   input pins and revisions live in `plan/ledger.md`; the agents table moves to run state.
3. **`W<nn>` is the only item ID.** Residuals and prerequisites are numbered work items; the
   work type is a column. Decision IDs are `D<n>`, baseline checks `C<nn>`, probes `P<nn>`.
4. **Three item templates.** Work order, spec brief and residual.
5. **Version distance has five values.** A step the ecosystem's breaking-step rule treats as
   breaking is recorded as `major`.
6. **Fourteen card files for twelve work types.** `prerequisite` has two cards, and the baseline
   has a card although W00 is not a work type.
7. **`cards/` replaces `playbooks/`.** Cards are loaded whole.
8. **The lint is POSIX `sh` with `awk` and `grep`,** nineteen failing checks and one warning.
9. **The size budget warns; it does not fail the lint.**
10. **Template rules go straight to their final owner in phase 2.** Nothing is parked.
11. **One run-time question.** Every former stop-early exception is a default, a "do not" that
    ends in a residual, or a closeout report line. The guardrails heading that told agents to
    seek the committer's answer is renamed.
12. **Dry runs are run by an investigator-role agent** in a throwaway copy outside the target.
    The Lead changes no tracked file except the audit-output ignore line and a planned
    prepare-fork item's edits.
13. **Tiers are retired from skill text.** The glossary keeps a crosswalk.
14. **Rubric in its own file,** capped at 150 rows and 25,000 bytes, with a retiring rule.
15. **Plan-review reports** go to `.zazzles/runs/<run-id>/reviews/plan-review-<n>.md`.
16. **Evidence stays in the run directory.**
17. **Post-merge rollback and per-check timing fields are declined.**
18. **The framework never waits on the audit.** Each digest fact has a bounded fallback; a
    dependency becomes a residual only when the fallback fails.
19. **Honest load figures.** The 90,000-byte target is withdrawn. The typical planner load is
    capped at 159,500 bytes and the worst case is reported.
20. **Two required measurement checkpoints,** M1 after layer 2 and M2 after layer 6, on the
    owner's go-ahead; a deferred checkpoint blocks the merge of the next layer, not its drafting.
21. **Two readers per tier per plan;** the score is their mean; a difference under 0.5 is no
    change.
22. **The origin lab is never pushed to.** When the checkout's remote is the origin lab the run
    is not held: prepare-fork edits land on the local run branch and the overview records that
    nothing is published to that remote.
23. **A size-`S` option is the default** when a spec brief has one; an owner answer that arrives
    after closeout starts a follow-up run.
24. **Stack notes live under `ecosystems/stacks/`.** Phase 4 ships the contract and skeleton and
    no note. The reviewer proposed `profiles/symfony.md`; a framework is not an application kind,
    so it is a stack note.
25. **The planner load counts more than the lead's list** (router, authoring guide, one
    ecosystem guide, cards present, matched profiles): the plan-row process files, glossary,
    digest guide and templates are also read on every planning run, so they are counted.
26. **Severity decides what may close with an explanation** (owner, 2026-12-08). A critical or
    high finding is always cleared, because a security audit still flags it. A moderate or low
    finding that only a refactor, a replacement or a "do not" row would clear, with recorded evidence that the vulnerable code is
    not reachable, closes as an `explained` residual instead of a refactor sign-up. Unused
    dependencies are removed at any severity. When "not reachable" cannot be
    confirmed, the finding is upgraded, removed, replaced or refactored (owner, same day).
    Treating a known-exploited finding as high is the lead's addition. Reachability can
    seldom be established: no advisory in the three saved audits names an affected function in
    the audit data, so `explained` is expected to be the exception (phase 6 has the figures).
27. **Reachability is checked by the planner in the target repository, and only at the last
    step** (owner, 2026-12-08): a triggered guide, `guides/reachability-check.md`, loaded when a
    moderate or low finding is left with only a refactor, a replacement or a "do not" row. It is
    bounded to 15 commands and 15 files per package and entry point and has two outcomes,
    `confirmed-not-reachable` and `not-established`. Phase 6 owns it.
28. **A small refactor is cheaper than the check** (owner, 2026-12-08: if determining
    reachability needs more analysis, refactor instead). When the spec brief has an `S` refactor
    option, the reachability check is skipped and the refactor proceeds by default. The check
    stops, with `not-established`, as soon as confirming would need more than its procedure.

## Review record

An independent clean-context review on 2026-12-07 returned "not ready" with 43 findings. Its
file is in the ignored experiment directory. Dispositions:

| Finding | Subject | Disposition |
| --- | --- | --- |
| F1 | `prepare-fork` in the enumeration before its card exists | Applied (03, 05) |
| F2 | Cross-skill paths fail the reference test | Applied (01, 02, 03) |
| F3 | Pinned plan-review terms move to the rubric | Applied (02) |
| F4 | Handoff "playbook, ecosystem and guides" retarget | Applied (03) |
| F5 | Retired-terms allowlist and `05-implement.md` | Applied (03, 07) |
| F6 | Router growth against the every-session budget | Applied (index, and a "Router bytes" line in 02 to 07) |
| F7 | 90,000-byte budget unreachable | Applied with change: two measured sets, typical cap 157,300 from per-file caps plus 10%, worst case reported; per-file caps added The cap became 159,500 on 2026-12-08, when the owner raised the `guides/audit-digest.md` cap to 9,500 bytes. |
| F8 | Phase 6 stop rule makes the audit a hard dependency | Applied with change: never stop; bounded fallback per fact, then a residual for that dependency |
| F9 | Residual reasons and the awaiting end state | Applied with change: reasons reconciled with every route in 05 and 06 |
| F10 | Stop-early items with no default | Applied with change: six rows, worded so none asks the owner; nineteen rows |
| F11 | Guardrails heading asks for the committer's answer | Applied |
| F12 | Lead boundary against the intake commit | Applied with change: the prepare-fork edits are a second named exception |
| F13 | Standalone `refactor` rule and "kind `migration`" survive | Applied (03) |
| F14 | Item states and end-state to disposition mapping | Applied (03) |
| F15 | Lint L07, L09, L13, L14 | Applied (01) |
| F16 | `PREDICTED` in the Counts table against L11 | Applied (01, 06) |
| F17 | No lint check for baseline check IDs | Applied: L19 added |
| F18 | Hybrid installed set mid-stack | Applied; documentation link fixes moved to the deleting phase |
| F19 | Remote heuristic became a hold | Applied with change: no hold and no downgrade; local-branch edits, nothing pushed to the origin lab |
| F20 | `bump` inside the declared range; empty disagreement section | Applied (06) |
| F21 | Sign-up defaults, late answers, closeout | Applied with change: a late answer starts a follow-up run; one closeout table |
| F22 | Proportional-process table disagreement | Applied (index, 06) |
| F23 | Governance proxy and reader variance | Applied with change: two readers per tier, mean, under 0.5 is no change |
| F24 | Start state for execution trials | Applied (08) |
| F25 | Phase column of the document map | Applied |
| F26 | Prototype line counts | Applied (01) |
| F27 | Five adapted skills | Applied (07) |
| F28 | Neutrality allowlist and tokens | Applied (04) |
| F29 | Four slot-contract additions | Applied (04) |
| F30 | PR body line range | Applied (07) |
| F31 | Single-owner phrases | Applied (07) |
| F32 | Query script location | Applied (06) |
| F33 | Where "derived by planner" is recorded | Applied (index, 06) |
| F34 | `ready with residuals` verdict | Applied (07) |
| F35 | Unlisted router and plan-file lines | Applied (02) |
| F36 | `Action` column values | Applied (01) |
| F37 | Intake tests pinned through phase 6 | Applied (06) |
| F38 | Baseline terms may move to the procedure guide | Applied (03) |
| F39 | Legacy profile target default | Applied (05) |
| F40 | Unmerged reference annotation | Applied (index, 06) |
| F41 | Unbounded rubric | Applied with change: 150 rows and 25,000 bytes, with a retiring rule |
| F42 | HTTP runner in neutral content | Applied (03) |
| F43 | Symfony guidance unplaced | Applied with change: a stack note under `ecosystems/stacks/`, not a profile |

Also applied from the review's tables: the evidence-class intent for removals (directive 4), a
Verify check that starts its own process counts for item execution (directive 8), 08 AC3 passes
only when every target meets every reading target, and pnpm rows in the 04 phase check are
marked not verified. No finding was declined.

### Second review, 2026-12-08: the severity and reachability additions

A second independent review covered only the additions of 2026-12-08 in this series and the
audit initiative. Its findings are numbered R1 to R25; the rows below are those that touch this
series. The audit initiative's review record lists the rest. All were applied.

| Finding | Subject | Disposition |
| --- | --- | --- |
| R3 | The reachability row spends every-session bytes | Applied: the row's cost is stated and paid for under the budget rules; AC14 wording; phase check (06) |
| R11 | Audit capabilities for band and known-exploited status, the decision set and alternatives | Applied: A15 to A17 with fallbacks; every full-list "A1 to A14" now "A1 to A17"; the "if declined" option reads the `within-line` alternative (06, 08) |
| R12 | Where severity comes from | Applied: the advisory's `band` and `kev` from `audit query advisories`, recorded in the ledger (06) |
| R13 | Known-exploited status not in the ledger; L20 branches untested | Applied: Records column `Exploited`; L20 covers it and an `Exposure evidence` that starts with `None`; one mutation per L20 branch (01) |
| R14 | Command output inside the residual item | Applied: output and excerpts go to an evidence file; `Exposure evidence` lists and links them (06) |
| R15 | Cost rows for reachability checks | Applied: four rows; the ledger template is about 1,100 bytes against its 2,200-byte budget, which is not raised (01) |
| R16 | Explained residuals at closeout and in the rubric | Applied: closeout table, AC12, rubric row under `Decisions and authority` (06) |
| R17 | Tests for the reachability guide and the every-session budget | Applied (06) |
| R19 | "Only a refactor" worded three ways | Applied: "a refactor, a replacement or a 'do not' row" in severity steps 3 and 4, the critical-or-high decision row and decision 27 (06, index) |
| R24 | Decision policy summary omitted the severity rule | Applied (index) |

## Change log

### 2026-12-07 — Drafted

Drafted from the plan-shape experiment and the owner's directives of the same day. The audit
work is sequenced first; the digest is the planner's primary input; the series lives in its own
directory.

### 2026-12-08 — Severity and reachability rule

Added after the review, on the owner's direction: the four-step severity order and three
decision rows in phase 6 (the decision table now has twenty-two rows; the review record's count
of nineteen is historical), a `Disposition` field on the residual skeleton and lint check L20 in
phase 1; and the triggered reachability guide with AC14 in phase 6. These additions were then
independently reviewed the same day (findings R1 to R25, shared with the audit initiative); the
R-findings that touch this series were applied, as the review record lists: R3, R11, R12, R14,
R16, R17 and R19 in phase 6, R13 and R15 in phase 1, R11 in phase 8, and R19, R24 and decision 28 in this
index. The phase specifications have no change log of their own, so this entry records them.

### 2026-12-08 — Independent review applied

Applied findings F1 to F43 and the lead's decisions on them: every layer green at its own
position, honest load figures, no dependency on the audit merging, one run-time question, two
required measurement checkpoints, stack notes in the ecosystem contract.
