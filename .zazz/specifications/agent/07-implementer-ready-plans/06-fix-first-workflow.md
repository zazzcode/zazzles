# Remediation Framework 07.6 — Fix-first workflow

**Drafted:** 2026-12-07. **Review shape:** one draft PR stacked on
[07.5](05-delivery-fork-and-app-profiles.md). **Audit:** faster with the digest; does not wait for it.

## Capability

Planning starts from the Dependency Audit digest and follows the same seven steps for every
application. Simple work is carried out from its work order with one review at the PR; only
work that changes application code by design gets tests first and a specification. Every
decision except the size of a refactor has a recorded default the agents act on, and no finding
is left on an open-ended hold. Commands in a plan are exercised before approval, in proportion to
their risk.

## Required reading

- [Series index](README.md): Planner input, Fix-first workflow, Proportional process, Decision
  policy, Critique and open questions.
- The audit initiative, `.zazz/specifications/audit/13-agent-ready-output/README.md` (not yet
  merged; PR to be recorded when opened): sections "Action classes", "`digest.md`",
  "`dependencies.jsonl`", "`audit query`" and "Framework consumers".
- The lead skill's `process/01-intake.md` to `process/04-specify.md`,
  `guides/run-authority.md`, `guides/guardrails.md`, `guides/audit-recommendations.md`,
  `guides/usage-inventory.md`, `guides/roles.md` as they stand after 07.5.
- `TestRunAuthorityRouting`, `TestRunAuthorityLimits`, `TestGuardrails`, `TestRoleBoundaries`,
  `TestAuditPlannerRoutes` in `agent/assets_test.go`.

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `S/` is `agent/assets/skills/`.

## Audit inputs this phase assumes

Capabilities are named, not fields. The implementer takes field names from the audit
initiative's README (action classes, digest layout, record fields, query command, framework
consumers) and writes them into `guides/audit-digest.md`. If the published schema, once merged,
contradicts those names, the guide is corrected in a follow-up PR. Nothing in this phase waits
for the audit to merge.

The planner never stops for a missing fact. For each fact: take it from the digest when present;
otherwise derive it by the bounded method in the table and mark it derived; only when the bounded
method fails does the affected dependency become a stated residual, with the reason "bounded
fallback for <fact ID> failed" and the re-check condition "when the audit supplies the fact".
Every other dependency proceeds.

| ID | Digest fact | Audit source and delivery | Plan use | Bounded fallback |
| --- | --- | --- | --- | --- |
| A1 | One row per declared direct dependency that has findings, with a stable row ID, manifest and scope | Digest action table; one record per row | Rows of the overview's Direct dependency decisions | One pass with slot `explain-copy` over the affected package names, grouping copies by the declaration that controls them |
| A2 | One action class per row from a closed list | `action.class` | Work type, through the crosswalk | Classify by rule from installed version, target and declared range; no research |
| A3 | The one target per row, and whether the declared range admits it | `action.target`, `target.in_declared_range`; a set member whose locations move to different versions has no single target and lists `package.moves` (`from`, `to`, `locations`) | Target; version distance; one step per move for such a member | One version listing per package with the guide's Inspect queries; the lowest stable release outside every advisory range |
| A4 | The package-manager command per row | `action.commands`; present only where the audit verified it. A row without one states why in `action.command_reason`: `template_unverified` (every pnpm refresh and override, and npm workspace members), `command_conflicts_earlier_row` (the command would change a copy an earlier row moves), `opaque_declaration` or `no_command_for_class`. A set record whose list was cut to fit carries `action.commands_more`; the digest's `Commands and notes` entry and the member package records hold the whole sequence | The work order's Steps; a row with a `command_reason` takes the fallback, and a `command_conflicts_earlier_row` row is planned after the row it conflicts with | The slot command from the ecosystem guide |
| A5 | Copies cleared per row in the audit's order, and what each row's subject leaves open | `clears` and `open_after`, the per-stage counts in the audit's order; `leaves`, what stays open after every row | Copies cleared and left; the Counts rows `After <item ID>` and `Expected end`, which are predictions by definition and carry no marker | The route preview's native audit after each stage |
| A6 | Usage per row: referenced by source, script, CI or configuration, or not found | `usage`: `status` (`referenced`, `not-found`, `inconclusive`, `not-assessed`), surfaces with locations, and `guards` naming why a no-match row is `inconclusive`. A `remove-unused` row carries `fallback`, the action to take if a reference is found. `not-assessed` when the scan was off or the bundle predates it | The `Used by` cell; candidates for `remove-unused`. An `inconclusive` row keeps its upgrade class and the planner settles its guards with the usage pass; a `remove-unused` row that the usage pass contradicts takes its `fallback` | The usage pass: one search per evidence class per declared dependency |
| A7 | Runtime the target needs | `target.runtime`, `target.runtime_status` | A `runtime-move` prerequisite; Requires | One metadata query per target with the guide's Compatibility signals |
| A8 | Stable IDs for rows, records and copies | Record IDs | Ledger row numbers; PR "Ledger rows and advisories" | The planner numbers ledger rows in audit order |
| A9 | Detail per record: advisory IDs, severity, scope; installed paths | `dependencies.jsonl` records; paths through `audit query`, not in the records | Ledger Records | The findings file of the earlier schema |
| A10 | A query command for one row ID or record ID | `audit query` | Reading detail only for the row in hand | A script kept under `.zazzles/runs/<run-id>/scripts/`; its output tables may go in the plan's `work/` directory |
| A11 | What stays open, by owner, with the reason and a suggested route | Digest "Left open"; residual-group records | `residual` items, or bounded research | One what-if per controlling declaration: lock-only preview of its newest release, then the native audit |
| A12 | The counting unit and the starting total | Digest verdict; `audit query summary` | Ledger Source, Count unit | The planner defines the unit and reconciles its totals to the findings file |
| A13 | Majors crossed and where to read about them | `code_change.crosses`, `code_change.pointers`; links only, no changelog content | The breaking-change map | The planner reads the linked notes for the versions crossed; with no pointer, the repository field from the guide's Inspect queries |
| A14 | A re-audit that accepts a tree carrying the plan's own overrides | Audit run on the candidate | Verify and final verification | The native audit for that item, with the limit stated in its Verify section |
| A15 | Band and known-exploited status per advisory | `audit query advisories`, fields `band` and `kev`; the record's `advisories.kev` | Ledger `Severity` and `Exploited`; the severity order | The native audit's severity; no known-exploited lookup is attempted |
| A16 | The decision set: the rows and left-open groups whose record the planner must open | The verdict's `Decision set` line; `audit query deps --decision` | Which records the planner reads | Open every record |
| A17 | Alternatives with what each leaves | `alternatives[]`, the `within-line` kind, `leaves_worst` | Spec brief Sized options and the "if declined" text | One lock-only preview of the newest in-line release, then the native audit |

Each fact the planner fills by fallback is one row of the ledger's `Audit facts that are not
records`: Fact is the fact ID, Source is `derived by planner`, Handling is the fallback used.

## Scope

### Files added

| Path | Content |
| --- | --- |
| `L/guides/audit-digest.md` | Replaces `guides/audit-recommendations.md`; skeleton below |
| `L/guides/reachability-check.md` | The bounded check behind an `explained` residual; loaded only on its trigger; section "Reachability check" below |

### Files changed

| Path | Change |
| --- | --- |
| `L/SKILL.md` | Opening paragraph names the digest as the input and the plan directory as the output. Session row "Specify an item" becomes "Specify a needs-spec item". Boundary sentence for the Lead reworded (see Decision policy). Router row for `guides/audit-digest.md`. One "Load when" row for `guides/reachability-check.md` (section "Reachability check") |
| `L/process/01-intake.md` | Reads the digest first; records its ID, date and count units; lists facts that are absent or partial and the fallback for each. The digest-first steps go inside the existing sections, whose names and order are pinned (`TestStartingAudit`, `TestAuditStepZero`). Earlier-schema companions are a fallback path of at most ten lines. At most 9,000 bytes is the phase 7 cap; do not grow the file here |
| `L/process/02-triage.md` | Retitled "Profile and classify". Steps: match profiles; read the digest rows; run the usage pass; set work type, version distance and needs spec per row; bounded research for rows with no route. The path walk and parent-group investigation remain as the fallback for A1 and A11 |
| `L/process/03-plan.md` | "Plan to zero before forming items" and "Recommend an order" are replaced by the seven-step route below. "Form work items" follows the route |
| `L/process/04-specify.md` | Applies only to items whose needs spec is `yes`. Starts from the item's spec brief. The garbled opening (lines 3 to 9 at `262e94b4`) is rewritten. The list of items that "always get a separate spec reviewer" becomes "every specification gets a separate spec reviewer" |
| `L/process/05-implement.md` | Dispatch from a work order when needs spec is `no`. Agents continue past a blocked item |
| `L/guides/run-authority.md` | Section "When the agent stops early" replaced by the decision policy below. Phrases pinned by `TestRunAuthorityLimits` are kept verbatim |
| `L/guides/guardrails.md` | The heading "Never without the committer's own answer" becomes "Never; the finding becomes a residual". The override entry is removed (it is a default). The vendored-patch and policy entries stay under the renamed heading. "Preview a dependency change on a disposable copy" points at the dry-run rule |
| `L/guides/checkpoints.md` | "Implementation approval" applies to needs-spec items. Settings rows for `checkpoints.tier1_specs_together` and `spec_review.tier1_separate` say "retired: read, reported, ignored" |
| `L/guides/roles.md` | Investigator row: also runs route previews and dry runs in a throwaway copy. Lead boundary reworded. Implementer row: "runs each work order or specification" |
| `L/process/09-closeout.md`, `L/templates/closeout-report.md` | The closeout report gains two tables. "Awaiting a refactor sign-up": item, options with sizes, what each leaves unresolved, the "if declined" text; findings of those items are disposition `open`. "Explained residuals": finding, severity, explanation, evidence, re-check condition. Residuals are listed with reason and re-check condition; an unmet objective and a newly introduced check failure are reported here, not asked about. Existing `## ` headings of the template are unchanged |
| `L/guides/usage-inventory.md` | Adds the usage-pass evidence classes: source imports, scripts, CI, build or task configuration, deployment files, documentation commands. A dependency is unreferenced only when every class was searched and the searches are recorded |
| `L/guides/plan-authoring.md` | New section `Dry run`, placed before `Size budget`. The `Size budget` section gains: fill the ledger's Cost table |
| `L/cards/*.md` | `Process` and `Dry run` header values checked against this phase's tables; no other change |
| `L/templates/handoff-prompt.md` | Implementer prompt: "your work order is your contract" when needs spec is `no` |
| `S/zazzles-spec-builder/SKILL.md` | Author mode: input is a spec brief with a recorded refactor sign-up |
| `S/zazzles-spec-driven/SKILL.md` | Intake accepts a work order or a greenlit specification; steps and expected results come from the document, not from a card |
| `S/zazzles-pr-review/spec-axis.md`, `remediation-checks.md` | The contract reviewed against is the work order or the specification; the item's Expected diff rule and Definition of done are inputs |
| `S/zazzles-remediation-plan-review/rubric.md` | Rows for the dry-run rule, the decision policy, the re-run of `explained` residuals and the cost table (below) |
| `agent/assets/zazzles/config.json` | The two retired keys are removed from the shipped default |
| `agent/assets_test.go`, `agent/install/install_test.go` | Tests that change in this phase, below |

### Files removed

`L/guides/audit-recommendations.md` (renamed and rewritten).

## Skeletons

### `guides/audit-digest.md`

At most 150 lines and 9,500 bytes. The owner raised the cap from 120 lines and 7,500 bytes on
2026-12-08: the two seventeen-row tables, the crosswalk and the rules fill the old cap before
the notes on A3, A4 and A6 that the audit as built requires. The guide loads only in planning
sessions and is not part of the every-session set.

```markdown
# Plan from the audit digest

## What the digest gives

| Capability | Field or section | Used for |
| --- | --- | --- |

## Read order

1. <step>

## Action type to work type

| Digest action type | Condition | Work type | Card |
| --- | --- | --- | --- |

## When a fact is absent

| Capability | Planner derives it by |
| --- | --- |

## When the digest and an observation disagree

## Earlier audit output
```

The first table has one row per capability A1 to A17. The crosswalk is the only place a digest
action type is mapped to a work type; `guides/glossary.md` links to it. An action type the
table does not list is classified by the fallback for A2 and reported in the plan review inputs.
Expected crosswalk, from the action classes the audit initiative drafts (section "Action
classes" of its README), to be confirmed against the published vocabulary:

| Digest action class | Condition | Work type |
| --- | --- | --- |
| `runtime-prerequisite` | - | `prerequisite` (`cards/runtime-move.md`) |
| `remove-unused` | The usage pass confirms no reference | `remove-unused` |
| `remove-unused` | The usage pass finds a reference the audit missed | Reclassify by the fallback for A2; record the disagreement |
| `refresh-in-range` | - | `refresh-in-range` |
| `bump` | The declared range already admits the target (`target.in_declared_range` is true) | `refresh-in-range` |
| `bump` | The range excludes the target | `direct-bump` |
| `parent-led` | - | `parent-led` |
| `major` | The usage pass finds no touched call site, configuration or test | `major-no-code-change` |
| `major` | Something is touched | `major-with-code-change` |
| `override` | - | `override`; the major rules apply when the forced version crosses a breaking boundary |
| `replace` | - | `replace` |
| `none` | After bounded research finds no route | `residual` |
| Any class | The usage pass finds no reference to the declared dependency | `remove-unused` takes precedence |

`prepare-fork`, `prerequisite` (test-first) and `teaching-scenario-retirement` have no digest
class; the route assigns them.

`When the digest and an observation disagree` states: the planner's observation wins and the
disagreement is a row in the ledger's `Audit facts that are not records`. A digest command that
differs from the slot command is used only when the route preview shows it gives the predicted
lockfile; otherwise the slot command is used and the difference is recorded. A digest
`remove-unused` with a found reference, or a digest target the preview does not install, follows
the same rule.

## The seven-step route

`L/process/03-plan.md` section `## Route`, as a numbered list with exactly these steps. Each
step names its input, its output in the plan, and its cards.

| Step | Input | Output | Cards |
| ---: | --- | --- | --- |
| 1 Prepare the delivery fork | Repository rule and policy files | A `prepare-fork` item, or none | `cards/prepare-fork.md` |
| 2 Profile and read the digest | Digest; intake signals | Profiles matched; direct-dependency rows drafted; baseline planned | `cards/baseline.md`, profiles |
| 3 Usage pass | Every direct-dependency row | `Used by` evidence; `remove-unused` items; capability-loss rows | `cards/remove-unused.md` |
| 4 Fix and refresh in range | Rows whose target is inside declared ranges | One or more `refresh-in-range` batches | `cards/refresh-in-range.md` |
| 5 Bump direct dependencies | Rows whose target needs a manifest edit | `direct-bump` batches; one item per major; `prerequisite` items where a runtime or test gap blocks a bump | `cards/direct-bump.md`, the two major cards, `cards/test-first.md`, `cards/runtime-move.md` |
| 6 Apply cards to the rest | Copies still left after the route preview | `parent-led`, `override`, `replace`, `teaching-scenario-retirement` and `residual` items | Their cards |
| 7 Final verification | The whole route | `90-final-verification.md`; a closing in-range sweep item when the preview shows stale locked versions | - |

Rules stated with the route:

- Decide removal before upgrade, so nothing is upgraded and then removed.
- The route preview (below) runs after step 6 and before the plan is frozen; what it leaves
  decides the residual items.
- Never pass a force flag unattended. Always re-audit with the Zazzles audit; a native audit
  alone never closes an item.
- Bounded research: for a row with no route, one what-if per controlling declaration. More than
  that needs the item to be a `residual` with a re-check condition.

## Proportional process

| Needs spec | Documents | Reviews | Implementer starts when |
| --- | --- | --- | --- |
| `no` | The work order | Plan review; PR review | Plan approved; Requires satisfied |
| `yes` | Spec brief, then a specification written from it | Plan review; spec review; PR review | Refactor sign-up recorded where required; tests-first item verified; specification greenlit |

`Needs spec` defaults per work type are in the [index](README.md#proportional-process). A
`major-with-code-change` item whose every edit is enumerated with before and after text may be
`no`; the plan reviewer confirms the enumeration is complete.

## Decision policy

`L/guides/run-authority.md`, section `## Decisions`, replaces "When the agent stops early".

| Decision | Default the agents act on |
| --- | --- |
| A transitive copy clears only with a forced version | Apply it (`override`), narrowest selector, removal condition recorded |
| A forced version or parent change crosses a major | Treat as a major: runs without asking unless it needs a refactor |
| Nothing in source, scripts, CI or configuration references a declared dependency | Remove it |
| Which target | The digest's target; otherwise the lowest stable release that clears on the planned base |
| Development-scope findings | In scope |
| Teaching vulnerabilities on the delivery target | Repair |
| Batch or split | Batch in-range work up to 10 units that share a verify path; one item per major |
| The only clearing release is a prerelease | Do not take it; `residual` |
| Clearing needs a change to registry, install-script or release-age policy, or a patched vendored copy | Do not make it; `residual` |
| A check would deliver an attack payload to a shared, remote or long-lived target | Do not run it; record the gap |
| An existing unrelated test would need weakening | Do not; the item is `blocked`, then `residual` if no other route |
| Plan review still has material findings after three rounds | Affected items become `residual`; the rest proceeds |
| A runtime or service change outside the stated objective | Do not make it; `residual`, unless a `runtime-move` prerequisite in the plan requires it |
| An application edit no item requires | Do not make it |
| A finding rated critical or high, or listed as known-exploited, that only a refactor, a replacement or a "do not" row would clear | Never closed by an explanation, because a security audit still flags it. The refactor sign-up below applies. With no route at all it is a `residual` with disposition `open`, and closeout reports the objective as not met |
| A finding rated moderate or low that only a refactor, a replacement or a "do not" row would clear, with recorded evidence that the vulnerable code is not reachable | Do not escalate and send no sign-up. `residual` with disposition `explained`: the explanation, its evidence and a re-check condition |
| A finding rated moderate or low under the same condition, where the vulnerable code is reachable or reachability cannot be established | Treated as high: the refactor sign-up applies |
| Any other risk acceptance or scope deferral | Never asked and never taken. The finding is a `residual` with disposition `open`, its reason and re-check condition, listed at closeout |
| A change introduces a new check failure | Revert the change; the item is `blocked` and the run continues on independent items; the finding is a `residual` reported at closeout if no other route clears it |
| The evidence shows the objective cannot be met | Finish every independent item; closeout reports the gap as residuals; no stop |
| A change the plan cannot route without one of the "do not" rows | `residual` naming the row it needs |
| Size of a refactor | **The one question for the owner** |

Severity and reachability, applied in this order to each finding (owner, 2026-12-08):

1. **Unused, any severity:** remove the dependency.
2. **A route that needs no refactor, any severity:** apply it (refresh, bump, major without code
   change, parent-led, override). An explanation never replaces an available fix.
3. **Only a refactor, a replacement or a "do not" row is left, critical or high, or
   known-exploited:** it must be cleared. The refactor sign-up applies.
4. **Only a refactor, a replacement or a "do not" row is left, moderate or low:** the planner
   assesses whether the vulnerable code is reachable. Not reachable: `residual` with disposition
   `explained`. Reachable or not established: step 3.

Severity is the advisory's band from `audit query advisories`, field `band`, with `medium`
counted as `moderate`, as recorded in the ledger's `Severity` column; a finding is
known-exploited when that advisory's `kev` is true. "Not reachable" is the planner's judgement and
holds only with all of this recorded in the residual item's `Exposure evidence`: the vulnerable
function, module or configuration the advisory names (`audit query advisories`, field `symbols`,
or the advisory text); the search commands run over source, scripts, CI and configuration, with
their output in the item's evidence file; how the package comes to be installed; and one
paragraph of reasoning. When the
advisory names no function and its text identifies no precondition, reachability is not
established. The plan reviewer checks every `explained` residual; one that fails goes to step 3.
The audit supplies the band, the known-exploited marker and the named functions; it does not
judge reachability.

**How often reachability can be established.** Seldom, and the rule is written for that. In the
saved start audits of the three trial applications (286 distinct advisories, sampled
2026-12-08), none carries a named affected function in the audit data, 100 are moderate or low,
66 of those name an identifier in their title or text, and 218 of the 286 sit on a transitive
package. So the audit data alone never settles it, and the planner can settle it only in two
cases:

- **Direct dependency, named entry point.** The advisory text names a function, option or
  feature of a declared dependency, and a search of the code base shows it is not called or
  enabled.
- **Transitive package, entry point not exposed.** The advisory names a function of a transitive
  package, and the planner shows from the installed source of the one package that depends on
  it, quoting file and line, that this function is not called. More than one dependent, or a
  dependent that passes application input through, is not established.

Everything else is not established and goes to step 3. The procedure, its budget and the record
it leaves are in "Reachability check" below; the planner spends on it only at step 4. The expected result is that most
moderate and low findings needing a refactor still reach a sign-up, and `explained` is the
exception. The first validation run records how many findings took each path. A code-level
reachability fact from the Zazzles code scan would widen this; it is outside this series.

Closeout lists `explained` residuals in one table for a security auditor: finding, severity,
explanation, evidence and re-check condition. They do not fail the objective; `open` residuals
do.

Refactor sign-up:

- Sizes: `S` at most 5 files touched and 5 tests added; `M` at most 20 files; `L` more.
- When the spec brief has an `S` option, the default is the smallest option that clears the
  findings. It is recorded in the Owner decisions table with kind `default`, no sign-up is sent,
  and the run proceeds.
- A sign-up is required only when the brief has no `S` option. All sign-ups are sent once, after
  plan review, as one table: item, options with sizes, what each leaves unresolved, the
  "if declined" residual text.
- The "if declined" option is the record's `within-line` alternative when one exists (A17). Its
  `leaves_worst` decides whether declining leaves a critical or high finding open; when it does,
  the "if declined" text says so.
- The run does not wait. Items awaiting an answer are `blocked` with end state
  `awaiting-sized-refactor-sign-up`; every other item proceeds.
- An answer is recorded in the ledger's Decisions log with the owner's words.
- Closeout lists the awaiting items in one table with the sign-up options attached; their
  findings are `open`.
- An answer that arrives after closeout starts a follow-up run from run state, with a plan
  revision that adds the chosen option's follow-on items.

Every finding ends as `cleared-by-item`, `awaiting-sized-refactor-sign-up` or `residual`. An item awaiting a
sign-up is not a residual. There is no other hold and no other question. Publication rules are unchanged: drafts need the start request's grant, and
the agent never merges, marks ready, pushes to the integration branch or enables auto-merge.

Lead boundary, replacing "Never implement a specification or run its dependency commands as the
Lead": "Never implement a work order or specification, or change the target's tracked files other
than the audit-output ignore line and a planned prepare-fork item's edits, as the Lead. Previews
and dry runs happen in a throwaway copy outside the target."

## Reachability check

`L/guides/reachability-check.md`, at most 70 lines and 4,500 bytes. `L/SKILL.md` gains one row
under "Load when": trigger "A moderate or low finding is left with only a refactor, a replacement
or a 'do not' row", load `guides/reachability-check.md`. The guide itself is loaded by no session
otherwise and adds nothing to the plan-row budget. The row adds about 150 bytes to `SKILL.md`,
which is in the every-session set (`TestEverySessionBudget`, 17,052 of 17,500 bytes at
`262e94b4`). This phase pays for it by moving text out of `SKILL.md`, as the series index's
[budget rules](README.md#budgets-at-each-phase) require, and the PR records the every-session
bytes before and after.

The planner can establish reachability in the target repository, within limits: it has the
source, the installed packages and the audit's paths. It cannot run a whole-program analysis, so
the check has two outcomes only, `confirmed-not-reachable` and `not-established`, and it never
reports a finding as proven reachable. The guide has these sections, in this order.

**When to run.** Only at step 4 of the severity order, in route step 6, after the route preview
shows what is left. Not for a critical, high or known-exploited finding; not for a finding that a
refresh, bump, parent move or override clears; not for an unused dependency. Not when the spec
brief has an `S` refactor option: that refactor already proceeds by default without a question,
so the planner refactors and spends nothing on the check. One check per package and entry point
covers every advisory that shares them.

The check is a quick look, not an investigation. Its only purpose is to avoid a refactor of size
`M` or `L` when the answer is plain. As soon as confirming would need more than the procedure
below (tracing through several packages, running the application, reading bundled source), the
planner stops, records `not-established` and takes the refactor route.

**Procedure.**

1. Name the vulnerable entry point: the function, option, feature or input condition. Take it
   from `audit query advisories`, field `symbols`; otherwise from the advisory title and text;
   otherwise from the fix reference, read as evidence under `guides/untrusted-input.md`. If none
   can be named, the result is `not-established`.
2. Get the paths with `audit query why <package>@<version>`: the declared dependencies that
   reach the package and the shortest chain.
3. Direct dependency: search source, scripts, CI and configuration for the import and for the
   entry point. No call and no enabling configuration confirms it. A computed property, a
   re-export passed on, or a dynamic load is `not-established`.
4. Transitive package: read the installed source of the package that depends on it. Confirmed
   when there is exactly one such dependent and its source, quoted by file and line, does not
   call the entry point or calls it only with a constant that application input cannot reach.
   More than one dependent, bundled or minified source, or a dynamic call is `not-established`.
5. Condition-type advisory (an option, a platform, a kind of input): confirmed when configuration
   or code, quoted by file and line, shows the condition is absent.

**Budget.** At most 15 commands and 15 files read per package and entry point. When the budget
ends without confirmation the result is `not-established`. The plan ledger's Cost table records
the checks run, the commands and files spent on them, and how many findings took each outcome
(rows `Reachability checks`, `Reachability commands and files`, `Confirmed not reachable` and
`Not established`, [phase 1](01-plan-output-contract.md)).

**Record.** The commands with their output and the file excerpts go to
`.zazzles/runs/<run-id>/evidence/<item-id>/reachability.md`. The residual item's
`Exposure evidence` holds the entry point and where that claim comes from, the list of commands
run, the `file:line` references read, one paragraph of reasoning, the re-check condition (any
change to the version of the package or its dependent, or new code that imports the package) and
the path of the evidence file.

**Outcome.** `confirmed-not-reachable`: `residual` with disposition `explained`.
`not-established`: the finding is upgraded, removed, replaced or refactored, and the refactor
sign-up applies. The plan reviewer re-runs the recorded commands for every `explained` residual.

## Dry-run rule

`L/guides/plan-authoring.md`, section `## Dry run`.

| Level | Applies to | What runs | Recorded as |
| --- | --- | --- | --- |
| Route preview | Every plan | In one throwaway copy outside the target: each item's dependency commands in sequence with slot `lock-only-preview` semantics, the native audit after each stage, then the final state | Counts table; `Dry run: route-preview` on items with no further level |
| Command pass | Every plan | Each read-only inspection command in any Steps or Verify section (text filters, version listings, searches) runs once against the copy at the stage it belongs to | Its `Expect:` line is the observed output |
| Item execution | An item with a hand-written edit, with more than one state-changing command whose order matters, or with a Verify check that starts and stops its own process | Steps and the Verify checks that need no service the baseline has not already started, once, in the throwaway copy | `Dry run: executed <date>`; `UNVERIFIED` markers replaced by observations |
| None | Planning that may not execute anything | Nothing | Overview `Plan status: unexercised`; every item `Dry run: unexercised`. An implementing run performs the levels above before its first item |

Scope limits: one copy per plan, reused; no test suite is run for an item that has no
hand-written edit; the agent that runs it returns at most 15 lines plus evidence files under
`.zazzles/runs/<run-id>/evidence/dry-run/`. A mismatch changes the plan, never the expectation
alone.

Rubric rows added under `Verification and evidence`: the Counts table matches the route preview
evidence; every item that meets the item-execution condition says `executed`, or the plan says
`unexercised`; no `Expect:` on an inspection command is marked `UNVERIFIED` in an exercised plan.
Under `Decisions and authority`: every Owner decisions row of kind `default` matches the policy
table or states why it differs; every ledger row has one of the three end states; every
`explained` residual's recorded commands were re-run and reproduce, and one that does not
becomes `open` and goes to step 3 of the severity order. Under
`Coverage and counts`: the Cost table is filled and an over-budget plan states why.

## Rules that move

| From | Content | To |
| --- | --- | --- |
| `L/guides/run-authority.md:54-64` | Stop-early exceptions | Decision policy table: each line of the old list maps to a named row (override; prerelease; vendored patch and policy; runtime or service change; unrelated edit; risk acceptance and deferral; new check failure; weakened check; unroutable change; unmet objective; payload check). None stops the run |
| `L/guides/guardrails.md:25` | Override needs the committer's answer | Removed; `cards/override.md` and the policy table |
| `L/process/03-plan.md:33-55` | Plan to zero: reachability, route per controller, chained preview, cumulative previews, gates, several prerequisites | The route (steps 3 to 6) and the dry-run rule's route preview |
| `L/process/04-specify.md:22-26` | The Lead runs the exact sequence once on a disposable copy | Dry-run rule, item execution, run by the investigator role |
| `L/process/04-specify.md:37-41` | Which items get a separate spec reviewer; spot-checked specifications for in-range items | Proportional process table |
| `L/guides/audit-recommendations.md` | Companion field routing | `guides/audit-digest.md`, "Earlier audit output" (short) and the crosswalk |
| `docs/dependency-remediation-flow.md:46-57` | The audit-output to planned-item mapping | Copied in substance into the crosswalk; the user page is updated in 07.7 |

## Out of scope

- Audit changes of any kind.
- User documents, the design page and the contract (07.7).
- Removing duplicated statements of the policy in other files (07.7).
- Measuring the workflow (07.8).

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | `guides/audit-digest.md` has the six sections, a row for each of A1 to A17 in the first table and in the fallback table, the disagreement section's three rules, and is at most 150 lines and 9,500 bytes | `go test -count=1 -run TestAuditDigestGuide ./agent/` |
| AC2 | Every work type in the glossary appears in the crosswalk's Work type column, except `prepare-fork` and `teaching-scenario-retirement`, which the route assigns | Same test, crosswalk subtest |
| AC3 | `process/03-plan.md` has a `Route` section whose numbered steps are the seven above, in order | `go test -count=1 -run TestWorkflowOrder ./agent/` |
| AC4 | `process/04-specify.md` states it applies only when needs spec is `yes`; each card's `Process` value agrees with the proportional-process map for its work type. The test holds the work-type to Process map itself, copied from the index; the index is not read at test time | `go test -count=1 -run TestProportionalProcess ./agent/` |
| AC5 | `guides/run-authority.md` has a `Decisions` section with the twenty-two rows, including the three severity rows, and the four-step severity order; exactly one row is marked as the owner's question; the three end states appear in `guides/run-authority.md`, `guides/glossary.md` and the lint, identically | `go test -count=1 -run TestDecisionPolicy ./agent/` |
| AC6 | No shipped file says an override needs the committer's answer | Same test: the phrases "Add an override" under the Never heading and "obtain committer approval" are absent |
| AC7 | `guides/plan-authoring.md` has the `Dry run` section with the four levels; the lint accepts exactly `route-preview`, `executed <date>` and `unexercised` | `go test -count=1 -run 'TestPlanAuthoringGuide\|TestPlanLint' ./agent/` |
| AC8 | The example fixture, which uses invented packages and cannot be run, is marked `unexercised` on the overview and every item, and lints clean; a copy with `Plan status: exercised` and one item `unexercised` fails L17 | `TestPlanLint` |
| AC9 | Publication and role limits are unchanged in meaning | `TestRunAuthorityLimits` passes unedited; `TestRoleBoundaries` passes with the one Lead string changed |
| AC10 | `go test ./agent/...` passes at this layer, with layers 1 to 6 applied, and the Markdown check passes | `go test -count=1 ./agent/...` and `go run ./tools/mdlint -all agent/assets` |
| AC11 | No shipped skill file tells an agent to ask the committer or owner about anything but refactor size and publication. Phrases absent: "committer's own answer" outside the publication rule, "ask the committer", "stops for the committer" | `TestDecisionPolicy`, questions subtest; the publication sentences pinned by `TestRunAuthorityLimits` and `TestRoleBoundaries` are allowlisted |
| AC12 | The closeout template has the "Awaiting a refactor sign-up" and "Explained residuals" tables, each with the columns stated in Files changed, and its existing headings | `TestCloseoutVocabulary` unedited; `TestDecisionPolicy`, closeout subtest |
| AC13 | The every-session set stays within 17,500 bytes and the router under 150 lines; `guides/run-authority.md` is at most 8,500 bytes and `guides/usage-inventory.md` at most 3,000 | `TestEverySessionBudget`, `TestSkillStructure`, `TestDecisionPolicy` size subtest; before and after figures in the PR |
| AC14 | `guides/reachability-check.md` has the sections When to run, Procedure, Budget, Record and Outcome in that order, the five procedure steps, the rule that an `S` refactor option skips the check, the two outcome names and no third, and is at most 70 lines and 4,500 bytes; `SKILL.md` has exactly one row that loads it, with the stated trigger; no process file, card or other every-session guide names it | `go test -count=1 -run 'TestReachabilityGuide' ./agent/...` |

## Tests that change in this phase

| Test | Change |
| --- | --- |
| `TestSkillStructure` | Lead list: `guides/audit-digest.md` replaces any `audit-recommendations` entry |
| `TestAuditPlannerRoutes` | The `guides/audit-recommendations.md` entry is removed; its terms that describe earlier companions are asserted on the "Earlier audit output" section only if the sentences survive, otherwise dropped and listed in the PR. Replaced by `TestAuditDigestGuide`. The `process/02-triage.md` terms ("Keep Audit targets for covered paths", "Research versions only for unresolved paths") stay |
| `TestAuditDigestGuide`, `TestWorkflowOrder`, `TestProportionalProcess`, `TestDecisionPolicy` | New, as AC1 to AC6 |
| `TestReachabilityGuide` | New, as AC14 |
| `TestPlanAuthoringGuide` | Heading list gains `Dry run` |
| `TestPlanLint` | L17 extended: an exercised plan with an unexercised item fails |
| `TestRoleBoundaries` | Lead string becomes "never implement a work order or specification, or change the target's tracked files other than the audit-output ignore line and a planned prepare-fork item's edits, as the lead" |
| `TestStartingAudit`, `TestAuditStepZero`, `TestPilotEvidenceRoutes` | Unchanged; must pass. The digest-first steps go inside the existing intake sections |
| `TestCloseoutVocabulary` | Unchanged; must pass |
| `TestGuardrails` | Second heading becomes `Never; the finding becomes a residual`; the other four stay |
| `TestRunAuthorityRouting`, `TestRunAuthorityLimits` | Unchanged; must pass |
| `TestEverySessionBudget` | Unchanged; must pass with the new `SKILL.md` rows. The PR states the every-session bytes before and after |
| `TestPlanRowBudget` | Constant lowered to the measured value rounded up to the next 1,000 |
| `agent/install/install_test.go` `TestKeptConfigNote` | Confirm the note about keys absent from a kept config still passes with two fewer default keys; adjust the expected list if it names them |

## Verification scenarios

- The digest lists twelve declared dependencies. The usage pass finds four that nothing
  references. The plan removes those four first; no upgrade is written for them.
- A transitive copy clears only with a forced version. The plan has an `override` item that runs
  without a question. Its removal condition is a ledger residual re-check.
- A forced version crosses a major and the usage pass finds two touched call sites. The item is
  a spec brief with sized options; the smallest is `M`; it appears in the one sign-up table; the
  rest of the run proceeds.
- A dependency has no fixed release and the owner has not answered. The finding's end state is
  `awaiting-sized-refactor-sign-up`; closeout lists it; nothing is "held pending".
- The digest has no usage evidence (A6 absent). The planner runs the usage pass, fills `Used by`
  and marks the rows `derived by planner`.
- A work order filters JSON with a one-line expression. The command pass runs it and the
  recorded `Expect:` is the real output.
- A planning-only session cannot execute. The overview says `unexercised` and the reviewer
  records that as a limit, not a defect.
- An in-range refresh has one package-manager command. It gets the route preview and no item
  execution.

## Phase check

Go suites, whole-tree Markdown lint, lint on the example fixture.

Router bytes: the digest row replaces the audit-recommendations wording and the opening paragraph
is rewritten at the same length or shorter. The "Load when" row for
`guides/reachability-check.md` adds about 150 bytes; it is paid for in the same PR by moving text
out of `SKILL.md` under the index's budget rules. If the set grows, shorten the opening paragraph;
the program table stays.

Required measurement checkpoint M2, on the owner's go-ahead: regenerate the plans for all three
targets with the installed skills of this layer (from digests where the audit provides them,
otherwise through the fallbacks, recorded per fact), run the lint and one plan review each, and
score with two readers per tier under the [phase 8 protocol](08-validation-loop.md#protocol).
Apply [keep or revert](08-validation-loop.md#keep-or-revert). State the request count before
asking: 3 planning sessions, 3 plan reviews, 12 readers. If the owner defers M2, layer 7 is
drafted and reviewed but not merged until M2 has a result or a recorded waiver.

## Dependencies

[07.5](05-delivery-fork-and-app-profiles.md). The audit initiative at
`.zazz/specifications/audit/13-agent-ready-output/README.md` (not yet merged; PR to be recorded
when opened) supplies the digest contract this phase is written against; the phase does not wait
for it to merge.

## Do not change

- Publication rules and the phrases `TestRunAuthorityLimits` pins.
- The independence of plan review, spec review, PR review and closeout review.
- Card shapes, the plan templates, the ecosystem contract.
- Anything under `audit/` or `.zazz/specifications/audit/`.

## Implementation prompt

Implement this specification stacked on 07.5. Write `guides/audit-digest.md` from the audit
README's contract, with the fallback for every fact; do not wait for the audit to merge and do
not stop when a fact is partial. Then the route, the proportional process, the decision policy
and the dry-run rule, each with its test first. Propose checkpoint M2's request count in one line
when the layer is green.
