# Remediation Framework 07.3 — Pattern cards and router

**Drafted:** 2026-12-07. **Review shape:** one draft PR stacked on
[07.2](02-plan-set-cutover.md).

## Capability

Each kind of remediation work has one small card with a fixed shape. The router maps a work type
to its card. One glossary defines every term and holds the only crosswalk between the old
vocabularies and the three classification fields. A planner loads the cards for the work types in
its plan; an implementer loads the one card its work order names.

## Required reading

- [Series index](README.md): Classification, Proportional process, Supersession of drafts.
- Every file under the lead skill's `playbooks/`, in full.
- The lead skill's `process/02-triage.md` lines 26 to 65 and 121 to 160 (mechanisms, routes,
  tiers) and `templates/plan.md` history for the kind legend (removed in 07.2; see its PR).
- Drafts [04](../04-tier-2-major-bumps.md) D-4, D-5, D-8 and
  [05](../05-tier-3-and-replacement.md) D-3, D-4, D-5, which this phase carries into cards.

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `S/` is `agent/assets/skills/`.

## Audit inputs this phase assumes

None to implement. Each card's `Recognise` section is written in plan terms (declared
dependency, installed and target version, who controls a copy). Phase 6 adds the digest action
type that selects each card to the glossary crosswalk.

## Scope

### Files added

| Path | Source |
| --- | --- |
| `L/cards/baseline.md` | `playbooks/regression-baseline.md` |
| `L/cards/test-first.md` | `playbooks/test-work-item.md`; drafts 04 D-4, D-5, D-8 |
| `L/cards/runtime-move.md` | `playbooks/runtime-upgrade.md` |
| `L/cards/remove-unused.md` | New; one row of `playbooks/no-upgrade-replacement.md:53` |
| `L/cards/refresh-in-range.md` | `playbooks/tier-1-minor-bump.md`, in-range part |
| `L/cards/direct-bump.md` | `playbooks/tier-1-minor-bump.md`, manifest-changing patch and minor part |
| `L/cards/major-no-code-change.md` | `playbooks/compatible-major-upgrade.md` |
| `L/cards/major-with-code-change.md` | New; draft 05 D-3, D-4, D-5 |
| `L/cards/parent-led.md` | `playbooks/parent-upgrade.md` |
| `L/cards/override.md` | New; rules from `playbooks/parent-upgrade.md:10-12,110-112`, `process/03-plan.md` co-pin review |
| `L/cards/replace.md` | `playbooks/no-upgrade-replacement.md` |
| `L/cards/teaching-scenario-retirement.md` | Playbook of the same name |
| `L/cards/residual.md` | New |
| `L/guides/glossary.md` | New, skeleton below |
| `L/guides/audit-evidence.md` | `playbooks/audit-evidence.md`, moved; references fixed |
| `L/guides/baseline-procedure.md` | `playbooks/regression-baseline.md` below its stop line, including the W00 stages and packaging identity that 07.2 moved there. Loaded by the baseline implementer only |

`cards/prepare-fork.md` is added by [07.5](05-delivery-fork-and-app-profiles.md).

### Files changed

| Path | Change |
| --- | --- |
| `L/SKILL.md` | The playbook rows of "Load when" are replaced by the work-type table below. The Planning-card rule ("the playbook's Planning card only") is removed: cards are loaded whole |
| `L/process/02-triage.md` | Mechanism, Route and Evidence enumerations and tier definitions are replaced by a link to `guides/glossary.md` and the instruction to set work type, version distance and needs spec per item |
| `L/process/03-plan.md` | "Form work items" selects a card per item from the router table; the Planning-card reading rule is removed; the tier-keyed bullets are rewritten per work type, keeping batch limits and grouping rules |
| `L/process/01-intake.md`, `04-specify.md`, `05-implement.md`, `06-verify.md` | Playbook paths become card or guide paths; "wave" wording in `05-implement.md` becomes the overview's Sequence |
| `L/guides/plan-authoring.md` | The interim legend added in 07.2 under `Which template` moves to the glossary; one link remains |
| `S/zazzles-remediation-plan-review/rubric.md` | Companion-form references to a playbook become the card or guide path |
| `docs/agent/remediation-tiers.md` (lines 18, 35, 47, 49), `docs/agent/dependency-replacement.md` (line 39), `docs/agent/running-a-remediation.md`, `agent/README.md` (lines 53 to 61) | Link targets only: each playbook link points at its card or guide. No prose change |
| `L/guides/guardrails.md`, `run-authority.md`, `checkpoints.md`, `audit-recommendations.md`, `roles.md` | Playbook paths become card paths; tier words replaced by work types where they select behaviour |
| `L/templates/handoff-prompt.md` | "playbook, ecosystem and guides" becomes "card, ecosystem and guides" |
| `L/scripts/plan-lint.sh` | No behaviour change. The enumerations must equal the glossary's |
| `S/zazzles-spec-builder/SKILL.md`, `S/zazzles-spec-driven/SKILL.md`, `S/zazzles-pr-builder/SKILL.md`, `S/zazzles-pr-review/remediation-checks.md`, `S/zazzles-remediation-plan-review/SKILL.md` | Playbook and tier references become card and work-type references. `zazzles-spec-driven` no longer assumes a "TDD entry point" heading; it reads the work order's `Tests` and `Steps` |
| `agent/assets_test.go` | Tests that change in this phase, below |

### Files removed

All nine files under `L/playbooks/`.

## Skeletons

### Pattern card

Every card has this shape. Budget: at most 3,500 bytes and 70 lines.

```markdown
# <Card name>

| Field | Value |
| --- | --- |
| Work type | <one enumeration value> |
| Use when | <one line> |
| Needs spec | <no, yes, or the condition that makes it yes> |
| Process | <"work order is the specification" or "tests first, then a specification"> |
| Dry run | <"route preview" or "execute once in a throwaway copy"> |
| Ecosystem slots | <slot names from the ecosystem contract> |

## Recognise

<conditions that select this card, and the nearest card it is often confused with>

## Plan

<what the planner establishes, and the work-order section each fact goes in>

## Steps pattern

1. <generic step naming an ecosystem slot, not a command>

## Verify pattern

1. <generic check>

## Failures and fallbacks

| Likely failure | Fallback |
| --- | --- |

## Stop conditions

- <observable condition>
```

`cards/baseline.md` uses the same headings; its `Work type` value is `baseline` and the lint
never sees it because W00 is not an item file.

### Card content

| Card | Work type | Needs spec | Must state |
| --- | --- | --- | --- |
| `baseline.md` | `baseline` | no | What W00 captures; checks with IDs; one audit probe; known failures; the fixture producer rule; stricter host tool rule; a pointer to `guides/baseline-procedure.md` for the implementer |
| `test-first.md` | `prerequisite` | no | Characterisation at the application boundary; passes on the current version; the can-fail check per test; HTTP regression default (a versioned collection run outside the application, with its runtime prerequisite stated; where the project has no Node runtime, the same collection is run by a runner the project already has, stated in the work order); own PR ahead of the change; edits to existing assertions need a listed disposition |
| `runtime-move.md` | `prerequisite` | yes | First item after W00 when the audit's runtime baseline moves; checks run on both lines; pins and CI updated together; what happens to dependents when it is held |
| `remove-unused.md` | `remove-unused` | no | Evidence of non-use by class: source imports, scripts, CI, build or task configuration, deployment files, documentation commands (broader than "code, scripts, CI or config" on purpose, so fewer dependencies qualify for automatic removal); removal command slot; boot or build check; capability-loss row; never edit commented code that mentions the package |
| `refresh-in-range.md` | `refresh-in-range` | no | Manifest unchanged; batch of up to 10 that share a verify path; each unit isolable; expected package-key set from the preview |
| `direct-bump.md` | `direct-bump` | no | One declared dependency moves by patch or minor with a manifest edit; dependency class kept; batch rule as above |
| `major-no-code-change.md` | `major-no-code-change` | no | One item per dependency; breaking-change map (each crossed change to "touches file:line" or "does not touch"); a mechanical check for each "does not touch"; a test-first item ahead when coverage is partial or none; move to `major-with-code-change` when an edit is found |
| `major-with-code-change.md` | `major-with-code-change` | yes, unless every edit is enumerated with before and after text | The chain: optional test-first item, spec brief with sized options, specification, then the upgrade item that carries the code change; peers move together; deprecations visible after the change; every changed call listed with old API, new API and source |
| `parent-led.md` | `parent-led` | no | Path table to the controlling declared dependency; candidate ledger; first parent release that clears; changed dependency closure and its runtime requirements; a copy that moves stays open on its new path |
| `override.md` | `override` | no; follows the major rule when the forced version crosses a major | (The source's "obtain committer approval" sentence is carried unchanged in this phase and removed by 07.6.) Why no parent route clears; every parent of the forced copy; narrowest selector; re-check at each later item and the final head; removal condition recorded as a residual re-check |
| `replace.md` | `replace` | yes | Confirm no fixed version; inventory of use; options (platform built-in, own code for a small surface, maintained alternative); at least two options sized; behaviour to preserve becomes the tests-first set |
| `teaching-scenario-retirement.md` | `teaching-scenario-retirement` | yes | Only on a delivery target; ordinary behaviour assertions kept; a check whose sole expectation is the retired flaw is replaced, not deleted |
| `residual.md` | `residual` | no | The permitted reasons, each with its re-check condition: no fixed release and replacement declined; a reason `guides/run-authority.md` lists as one the agent does not act on (07.6 names its Decisions section); a bounded fallback for an audit fact that failed (07.6); the checkout is not the delivery target (07.5); evidence the audit cannot give, such as an uninspected packaged copy. An item awaiting a refactor answer is never a residual: its findings carry `awaiting-sized-refactor-sign-up`. Exposure evidence; owner; re-check condition; expected audit lines |

When a playbook's content does not fit its card, sort each paragraph: a check on a finished plan
goes to the plan-review skill's `rubric.md`; a fact the planner must establish becomes one line
in the card's `Plan` section naming the work-order section that carries it; procedure only the
baseline implementer follows goes to `guides/baseline-procedure.md`. Nothing else overflows. The
PR's move table shows where every paragraph went.

Cards carry no package-manager command. Where a playbook has one, the card names the slot and
the command stays where it is until [07.4](04-ecosystem-slot-contract.md) moves it.

### `guides/glossary.md`

```markdown
# Glossary

## Units

| Term | Meaning |
| --- | --- |

## Classification

| Field | Values | Set by |
| --- | --- | --- |

## Work types

| Work type | Card | One-line meaning |
| --- | --- | --- |

## End states

| End state | Meaning |
| --- | --- |

## Item states

| State | Meaning |
| --- | --- |

## Crosswalk from earlier terms

| Earlier term | Now |
| --- | --- |
```

Required rows:

- **Units:** record, installed copy, advisory, declared dependency, controller, work item,
  refactor (the single meaning in the [index](README.md#classification)), residual.
- **Classification:** the three fields and their values, exactly as the index lists them.
- **Work types:** twelve rows; `prerequisite` names both `cards/test-first.md` and
  `cards/runtime-move.md`. The `prepare-fork` row's Card cell reads "added in a later release"
  without backticks until 07.5.
- **End states:** `cleared-by-item`, `awaiting-sized-refactor-sign-up`, `residual`.
- **Item states:** `planned`, `blocked`, `specifying`, `spec-review`, `greenlit` (needs-spec
  items only), `implementing`, `verified`, `pr-open`, `in-review`, `review-closed`, `residual`.
  "held" and "deferred" are not states: a held item is `blocked` with its reason.
- **Crosswalk:** Tier 1 (refresh-in-range or direct-bump); Tier 2 (major-no-code-change);
  Tier 3 (major-with-code-change); kinds `baseline`, `test`, `upgrade`, `refactor`, `migration`,
  `replacement`; mechanisms `range-refresh`, `intermediate-refresh`, `parent-bump`,
  `bundled-parent`, `parent-major`, `none-available`; "wave" and "track" (retired: use the
  overview's Sequence); "phase" (program phase only); "integration document" (the overview's
  Sequence). End state to closeout disposition: `cleared-by-item` is `fixed` or `partially fixed`
  as the re-audit shows; `awaiting-sized-refactor-sign-up` is `open`; `residual` is
  `blocked with evidence` or `deferred by scope`.

Budget: at most 110 lines and 7,000 bytes.

## Router table

`L/SKILL.md` gains this table under "Load when". The card column is exact.

| Work type | Card | Load also |
| --- | --- | --- |
| Before the first change | `cards/baseline.md` | `guides/hard-cases.md` on its triggers |
| `prerequisite`, tests | `cards/test-first.md` | - |
| `prerequisite`, runtime | `cards/runtime-move.md` | the ecosystem guide |
| `remove-unused` | `cards/remove-unused.md` | `guides/usage-inventory.md` |
| `refresh-in-range` | `cards/refresh-in-range.md` | the ecosystem guide |
| `direct-bump` | `cards/direct-bump.md` | the ecosystem guide |
| `major-no-code-change` | `cards/major-no-code-change.md` | `guides/usage-inventory.md` |
| `major-with-code-change` | `cards/major-with-code-change.md` | `guides/usage-inventory.md`, the `zazzles-spec-builder` skill |
| `parent-led` | `cards/parent-led.md` | `templates/investigation-report.md` |
| `override` | `cards/override.md` | the ecosystem guide |
| `replace` | `cards/replace.md` | the `zazzles-spec-builder` skill |
| `teaching-scenario-retirement` | `cards/teaching-scenario-retirement.md` | - |
| `residual` | `cards/residual.md` | - |

Other router rows that change: the audit row names `guides/audit-evidence.md`; a new row
"Any term whose meaning is unclear: `guides/glossary.md`".

## Rules that move

| From | Content | To |
| --- | --- | --- |
| `L/process/02-triage.md:36-41,61-65` | Mechanism, Route and Evidence enumerations | `guides/glossary.md` crosswalk; the path walk procedure stays |
| `L/process/02-triage.md:136-148` | Tier definitions | `guides/glossary.md` crosswalk |
| `L/process/03-plan.md:141-144` | Item lifecycle states | `guides/glossary.md` Item states |
| `L/playbooks/compatible-major-upgrade.md:14-16` | "Every major gets a `refactor` specification item" | Replaced by the breaking-change map in `cards/major-no-code-change.md`; no separate item |
| `L/playbooks/tier-1-minor-bump.md:109-121` | User-facing walkthrough inside the PR section | Dropped; `docs/agent/running-a-remediation.md` already covers it |
| `L/playbooks/audit-evidence.md:36,39-40,53` | Self-reference and a dangling anchor | Fixed in `guides/audit-evidence.md`: the anchor points at `process/01-intake.md` |
| `L/process/03-plan.md:41-43` | "re-baseline the manifest" and "reachability-justified exception" in the route preference | Deleted: neither is defined anywhere. A justified exception is a `residual` |
| `L/process/03-plan.md:122-123` | Tracked target change as a standalone `refactor` item | Rewritten: "A tracked target change required to enable or verify a dependency change is a `prerequisite` or `major-with-code-change` item, even for a patch or minor; its test dispositions are rows of that item's `Tests` table" |
| `L/playbooks/runtime-upgrade.md` | "kind `migration`" | "work type `prerequisite`" in `cards/runtime-move.md` |
| Each playbook's Specification, TDD entry point, Change, Verification, Escalation, PR sections | Procedure | The card's Plan, Steps pattern, Verify pattern, Failures and fallbacks, Stop conditions. PR content that repeats `S/zazzles-pr-builder/` is dropped |

## Out of scope

- Package-manager commands and manager-specific rules inside cards (07.4).
- Which work types get a specification in process text (07.6). Cards state `Needs spec`; process
  files follow in 07.6.
- New rules for any work type beyond those in "Must state".

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | `cards/` holds the thirteen cards; `playbooks/` does not exist; no shipped file names a playbook path | `go test -count=1 -run 'TestSkillStructure\|TestSkillReferences' ./agent/`; `grep -r 'playbooks/' agent/assets agent/install` prints nothing |
| AC2 | Every card has the six header rows, the six `## ` headings in order, and is within budget | `go test -count=1 -run TestPatternCards ./agent/` |
| AC3 | The set of `Work type` values across cards (excluding `baseline`), together with `prepare-fork` until [07.5](05-delivery-fork-and-app-profiles.md) adds its card, equals the glossary's Work types rows and the lint's enumeration | Same test, enumeration subtest. The subtest holds `prepare-fork` in a named exception that 07.5 deletes |
| AC4 | The router has one row per card and each row's card exists | Same test, router subtest |
| AC5 | The glossary has the six sections, the required rows, and is at most 110 lines | `go test -count=1 -run TestGlossary ./agent/` |
| AC6 | Outside the glossary no shipped skill file contains "Tier 1", "Tier 2", "Tier 3", "wave" or the retired mechanism names | Same test, retired-terms subtest; allowlist: `guides/checkpoints.md` settings rows for the two retired keys; `templates/phase-timing.md`, `templates/closeout-report.md` and the `zazzles-spec-builder` skill's `templates/remediation-spec.md` until [07.7](07-consolidation.md) removes the entry |
| AC7 | Rules pinned by existing tests survive in their new file | The retargeted tests below pass with their terms unchanged |
| AC8 | `go test ./agent/...` passes at this layer, with layers 1 to 3 applied, and the Markdown checks pass | `go test -count=1 ./agent/...`, `go run ./tools/mdlint -all agent/assets`, and the changed-lines Markdown check for the link edits |
| AC9 | No link in `docs/agent/` or `agent/README.md` points at a playbook | `grep -rn 'playbooks/' docs/agent agent/README.md` prints nothing |
| AC10 | The every-session set stays within 17,500 bytes and the router under 150 lines | `TestEverySessionBudget`, `TestSkillStructure`; before and after figures in the PR |

## Tests that change in this phase

| Test | Change |
| --- | --- |
| `TestSkillStructure` | Lead list: playbook paths replaced by the thirteen card paths, `guides/glossary.md`, `guides/audit-evidence.md`, `guides/baseline-procedure.md` |
| `TestPlaybookSections`, `TestPlaybookPlanningCards` | Delete with the constants `planningCardBudget` and `planningCardBudgetOverride`. Replaced by `TestPatternCards` |
| `TestPatternCards` | New. Reads every file in `cards/`: header rows, headings, budget, enumeration equality, router rows |
| `TestGlossary` | New, as AC5 and AC6 |
| `TestAuditPlannerRoutes` | `playbooks/runtime-upgrade.md` becomes `cards/runtime-move.md`; `playbooks/tier-1-minor-bump.md` becomes `cards/refresh-in-range.md`; `playbooks/parent-upgrade.md` becomes `cards/parent-led.md`. On `cards/runtime-move.md` the term "kind `migration`" becomes "work type `prerequisite`". Other terms unchanged |
| `TestTemplateSections` | Handoff subtest: the part `playbook, ecosystem and guides` becomes `card, ecosystem and guides`. Roles, inputs and results unchanged |
| `TestFixtureProducerPlanningContract` | `playbooks/regression-baseline.md` becomes `cards/baseline.md` (a term may instead be asserted on `guides/baseline-procedure.md` when its sentence moved there; say which in the PR); `playbooks/test-work-item.md` becomes `cards/test-first.md`; the rubric's companion-form reference becomes the lead skill's `cards/baseline.md`. The `process/03-plan.md` terms become "tracked target change", "`major-with-code-change` item", "`Tests` table". Other terms unchanged |
| `TestScopedRemediationExecutionContract` | Three playbook paths become card paths. Terms unchanged. A term may be asserted on `guides/baseline-procedure.md` when its sentence moved there; say which in the PR |
| `TestGuardrails` | Stricter-host string read from `cards/baseline.md`; the six mechanism names read from `guides/glossary.md` |
| `TestRunAuthorityRouting` | Teaching path becomes `cards/teaching-scenario-retirement.md` |
| `TestStartingAudit`, `TestAuditStepZero`, `TestPilotEvidenceRoutes` | `playbooks/audit-evidence.md` becomes `guides/audit-evidence.md` |
| `TestPlanRowBudget` | Unchanged; must pass |
| `agent/install/install_test.go` | No edit expected |

## Verification scenarios

- A plan has an in-range refresh, a major with no touched call site and a dependency with no
  fixed release. The planner loads three cards and the glossary, about 11,000 bytes, instead of
  nine Planning cards plus three whole playbooks.
- A lower-cost implementer receives a `remove-unused` work order. The handoff names one card. It
  does not need the replacement design procedure.
- A reader meets "Tier 2" in an older plan. The glossary crosswalk gives the work type.
- A major is planned with no touched call site. No "refactor specification item" is created; the
  work order carries the breaking-change map.

## Phase check

Go suites, both Markdown checks, lint on the example fixture. No model call. This layer merges
only after checkpoint M1 has a result or a recorded waiver
([index](README.md#validation-at-each-phase)).

Router bytes: the work-type table replaces the eight playbook rows and adds a glossary row. It
is paid for by moving the mode details of the session paragraph (lines 38 to 43 at `262e94b4`)
to `guides/run-authority.md` with a one-line link.

## Dependencies

[07.2](02-plan-set-cutover.md).

## Do not change

- The meaning of any rule carried from a playbook, beyond the three replacements listed in
  Rules that move.
- Ecosystem files.
- Run authority and which decisions stop a run (07.6).
- The plan templates and the lint's behaviour.

## Implementation prompt

Implement this specification stacked on 07.2. Convert one playbook at a time: write the card
from the skeleton, move each surviving rule, retarget the tests that pin its terms, delete the
playbook. Then write the four new cards and the glossary, then the router table. Keep a move
table in the PR description listing every playbook section and where its content went.
