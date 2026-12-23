# Audit 13 — Agent-ready audit output

**Drafted:** 2026-12-07; revised 2026-12-08 after independent review, a second review of that day's additions, a third review with bundle sampling, and a fourth review of Audit 11, Audit 12 and specifications 06 to 09 against 01 to 05 as built.
**Integration branch:** `stage`. **Review shape:** stacked lanes: 01 to 05 are merged; the second lane is one specification pull request at the bottom, then six implementation pull requests (Audit 11, 06, 07, 08, Audit 12, 09).

This directory is the plan and the contract for making Dependency Audit output cheap for an agent
to plan from and decision-first for a person. The nine numbered specifications beside this file
each deliver one pull request. This file owns everything they share: the file list, the digest
layout, the detail record, the action classes, the counting unit and the query commands. When a
numbered specification and this file disagree on a shared shape, this file wins and the
specification is corrected.

## Contents

1. [Problem and measured evidence](#1-problem-and-measured-evidence)
2. [Course of action and sequence](#2-course-of-action-and-sequence)
3. [Output contract: files per run](#3-output-contract-files-per-run)
4. [The counting unit](#4-the-counting-unit)
5. [Action classes](#5-action-classes)
6. [`digest.md`](#6-digestmd)
7. [`dependencies.jsonl`](#7-dependenciesjsonl)
8. [`audit query`](#8-audit-query)
9. [Removed, merged or made opt-in](#9-removed-merged-or-made-opt-in)
10. [Relationship to Audit 08 to 12](#10-relationship-to-audit-08-to-12)
11. [Framework consumers](#11-framework-consumers)
12. [Portability to Python and Composer](#12-portability-to-python-and-composer)
13. [Risks](#13-risks)
14. [Critique and open questions](#14-critique-and-open-questions)
15. [Decisions made while drafting](#15-decisions-made-while-drafting)
16. [Review record](#16-review-record)

## 1. Problem and measured evidence

A remediation planner needs a short, ordered list of actions per declared dependency, each with
what it clears and what it leaves. Audit holds the facts for that list but does not emit it. The
numbers below were measured on two saved start bundles: NodeGoat (npm, evaluator 5, 189 affected
copies) and vuln-nextjs (pnpm, evaluator 4, 11 affected copies). The measurement method is in the
two review notes kept in the lead's working folder (`audit-inventory.md` and
`audit-sufficiency.md`); every figure here is copied from them or recomputed from the same bundles.

| Finding | NodeGoat | vuln-nextjs |
| --- | --- | --- |
| Bundle size | 70.4 MB, 651 files | 161.5 MB, 205 files |
| Byte-identical second copies under `raw/` | 29.7 MB (42%) | 78.3 MB (48%) |
| `remediation.json` | 16.13 MB on disk, 6.61 MB compact | 1.41 MB |
| Share of compact `remediation.json` taken by the candidate ledger | 75% (25,208 rows, 99.4% `rejected`) | not measured |
| Readers of the ledger in the skills or the report | none | none |
| `summary.md` | 347 KB, 3,048 lines, 26% numeric HTML entities | 27 KB |
| `report.html`; where the plan starts | 3.15 MB; at byte 2.72 MB | 0.62 MB |
| Wall time; share spent on NVD | 237 s; 68% | 450 s; 80% |
| Cache reuse on a fresh output directory | none | none |
| Affected copies in the plan / left | 41 / 148 | 7 / 4 |
| Plan actions | 41 (33 are per-location refreshes) | 6 |
| Controller releases evaluated as `unknown` | 269 of 707; 246 held `changed_dependency_route` | not measured |
| Left copies bundled inside another package, with no next step | 66 | 0 |
| Counting units in use | 5 (158, 138, 189, 233 or 221, 365) | 3 |

Consequences seen in three planning trials:

- The NodeGoat planner wrote its own 57 KB copy ledger from `remediation.json` with scripts.
- Seven declared dependencies own 114 of the 148 left copies. None has a controller-level route.
- Removing declared dependencies that nothing references clears 118 of 189 copies in the
  prototype plan. Audit has no usage signal and no remove route.
- On vuln-nextjs, moving two declared dependencies together removes three copies from the graph
  with no override. Audit evaluated each controller alone.
- Planners could not tell which of five counts a plan is meant to drive to zero.

## 2. Course of action and sequence

Fix the output first, then the evaluator. The output specifications (01 to 05) do not change what
the evaluator decides, so they can be measured by replaying the saved bundles offline. The
evaluator specifications (06 to 08) then improve the numbers inside a contract that already
reports them in one unit. The report specification (09) comes last because it renders data the
earlier ones produce and because Audit 12 owns part of its first screen.

| # | Specification | Delivers | Depends on | Evaluator change | Size |
| ---: | --- | --- | --- | --- | --- |
| 01 | [Shared cache, one registry client, timings](01-shared-cache-and-timings.md) | Cache outside the bundle; one packument client; NVD pacing notice; `timings` and `cache` in `run.json` | none | no | Medium |
| 02 | [Bundle slimming, stable IDs and schemas](02-bundle-slimming-and-schemas.md) | Single copy of each artifact; compact JSON; ledger behind `--evaluation-trace`; version-free copy IDs; embedded JSON Schemas with a legacy mode; `ingest --raw --reevaluate` | 01 | no | Large |
| 03 | [Per-dependency digest and detail records](03-per-dependency-digest.md) | `digest.md`, `dependencies.jsonl`, the counting unit, action classes, the canonical order, commands, merged refreshes, the contradiction guard, a configuration gate that accepts the plan's own overrides | 02 | no | Large |
| 04 | [Usage evidence and the remove class](04-usage-evidence-and-remove.md) | Usage scan per declared dependency at three levels; `remove-unused` at `not-found` only | 03 | no | Medium |
| 05 | [`audit query`](05-audit-query.md) | Read-only subcommands over a saved bundle | 02, 03 | no | Medium |
| 06 | [Changed dependency tree projection](06-changed-tree-projection.md) | Controller releases whose dependency set changed are resolved, not `unknown` | 02, 03, Audit 11 | yes | Large |
| 07 | [Combined controller evaluation](07-combined-controllers.md) | Joint trials of two or three controllers | 06, Audit 11 | yes | Medium |
| 08 | [Vendored copy routes](08-vendored-copy-routes.md) | Controller-level routes for bundled copies, grouped by owner | 03, 04, 06, 07 | yes | Medium |
| 09 | [Decision-first report and summary](09-decision-first-report.md) | First screen of `report.html`; reduced `summary.md` | 03, 05, 08, Audit 12 | no | Medium |

```mermaid
graph TD
  S01[01 cache and timings] --> S02[02 slimming and schemas]
  S02 --> S03[03 digest and records]
  S03 --> S04[04 usage and remove]
  S03 --> S05[05 audit query]
  S03 --> S06[06 changed tree projection]
  A11[Audit 11] --> S06
  S06 --> S07[07 combined controllers]
  A11 --> S07
  S03 --> S08[08 vendored routes]
  S04 --> S08
  S06 --> S08
  S07 --> S08
  S03 --> S09[09 report and summary]
  S05 --> S09
  S08 --> S09
  A12[Audit 12] --> S09
```

**Stacked order.** One lane, branches `audit-13-00-specs`, `audit-13-01-cache`,
`audit-13-02-slim`, `audit-13-03-digest`, `audit-13-04-usage`, `audit-13-05-query`,
`audit-13-06-projection`, `audit-13-07-joint`, `audit-13-08-vendored`, `audit-13-09-report`, in
numeric order. `audit-13-00-specs` holds these documents only; it is the bottom of the stack and
its pull request targets `stage`. `audit-13-01-cache` targets `audit-13-00-specs`, and each later
branch targets the branch below it until that branch merges. Each specification's header names
the branch its pull request targets. 05 needs only 02 and 03 and may be reviewed in
parallel with 04, but keeps its place in the stack. 01 to 05 are merged to `stage`.

**Second lane (2026-12-08).** Audit 11, Audit 12 and 06 to 09 are one stack in one worktree, in
implementation order: `audit-11-13-specs` (the revised documents only; targets `stage`),
`audit-11-residual-routes`, `audit-13-06-projection`, `audit-13-07-joint`,
`audit-13-08-vendored`, `audit-12-release-age`, `audit-13-09-report`. Each branch is cut from
the one before it and its pull request targets that branch until it has merged; a pull request
merges only after the one below it and only once its base reads `stage`. Audit 12 sits after 08
because it changes no evaluator output and 09 is its only dependant.

**Earliest planner benefit.** After 03 a planner has the ordered table with classes, targets,
commands where confirmed, and counts. After 04 it also has the largest single lever measured:
removal of unreferenced dependencies, which cleared 118 of 189 copies in the prototype plan. That
is why usage evidence sits directly after the digest and ahead of `audit query`. 01 can start
before any open question on the contract is settled.

**Why this order and not evaluator first.** The evaluator gaps clear the most copies, but their
acceptance criteria are stated as digest counts (`clears`, `leaves`, residual lines). Without 03
those criteria would be written against per-location plan actions that 03 then replaces. 01 and
02 also remove the two costs that slow every evaluator iteration: a cold 4 to 7 minute run and a
16 MB companion.

**Evaluator numbering.** `recommendationEvaluator` in `audit/cli/recommendation_inputs.go` is 5
today. Audit 11 and specifications 06, 07 and 08 each take the next free integer when their
implementation starts: in the second lane's order, 6, 7, 8 and 9. Specifications 01 to 05,
Audit 12 and 09 MUST NOT change it: Audit 12's policy record is an additive field outside
`candidates[]` and changes no selection. Every evaluator change makes a saved bundle of the
previous number readable only with `ingest --raw --reevaluate`, so each of those four
specifications also moves the saved-bundle tests' NodeGoat and vuln-nextjs cases to
re-evaluation and records the changed figures.

## 3. Output contract: files per run

After all nine specifications, `audit run --remediation-facts --package-freshness` writes:

| File | Purpose | Audience | Format | Schema | Size target (NodeGoat-size graph) |
| --- | --- | --- | --- | --- | --- |
| `digest.md` | The ordered action list and what stays open | Agent first, readable by a person | Markdown | `zazzles.audit.digest/v1` (layout in section 6) | Target 20 KB; hard cap 32 KB |
| `dependencies.jsonl` | One self-contained record per digest row, per set member package and per residual group | Agent, tools | JSON Lines, UTF-8, one object per line | `zazzles.audit.dependency/v1` | Dependency records 1 to 3 KB, package records about 1 KB, cap 4,096 bytes for every record; file 150 KB or less |
| `findings.json` | Full findings and advisory evidence | Tools, `audit query` | Compact JSON | `zazzles.audit/v1` | 2.0 MB or less |
| `remediation.json` | Full copy graph, recommendations and plan | Tools, `audit query` | Compact JSON | `zazzles.audit.remediation/v1` | 2.0 MB or less |
| `report.html` | Decision-first report | Person | Single HTML file | none | 1.2 MB or less (estimate, 09); first screen inside the first 60 KB |
| `summary.md` | CI job summary and pull-request comment | Person, CI | Markdown | none | 60,000 bytes or less |
| `raw/run.json` | Run manifest, digests, timings | `ingest --raw`, tools | Indented JSON | `zazzles.audit.run/v1` | 8 KB or less |
| `raw/remediation-inputs.json.gz` | Captured release metadata for replay | `ingest --raw`, `audit query release` | gzip of compact JSON | `zazzles.audit.candidate-inputs/v1` | 1.5 MB or less |
| `raw/projects/<n>/usage.json` | Usage scan result | `ingest --raw`, digest builder | Compact JSON | `zazzles.audit.usage/v1` | 20 KB or less |
| `raw/platform.json`, other `raw/projects/<n>/*` | Tool outputs, lockfile copy, declarations | `ingest --raw` | as captured | none | unchanged (1.1 MB) |
| `raw/evaluation-trace.jsonl.gz` | The candidate ledger, one row per release, action and reason | Debugging only | gzip of JSON Lines | none | written only with `--evaluation-trace` |

Not written any more: `raw/enrichment.json`, `raw/remediation.json`, top-level
`candidate-metadata.json`, top-level `package-metadata.json` and `advisories/`. Section 9 gives
the evidence for each. Because the single copies of `findings.json` and `remediation.json` live
at the top level of the bundle, a bundle is replayed offline from its own bundle directory:
`ingest --raw` accepts the bundle directory or its `raw/` child ([02](02-bundle-slimming-and-schemas.md)).
A `raw/` folder kept alone replays tool evidence only.

`digest.md` and `dependencies.jsonl` are built by every `run`, `ingest` and `enrich`. `report`
re-renders `digest.md` from the stored `dependencies.jsonl`; for a bundle without that file it
builds the records from the companion and `raw/` first ([03](03-per-dependency-digest.md)).

**Three companion states.** What the builder can write depends on what the remediation companion
holds:

| State | When | Digest |
| --- | --- | --- |
| 1. Candidates present | Copies computed and `candidates[]` present | The full rules of sections 4 to 7 |
| 2. Copies computed, no candidates | A run without `--remediation-facts`, or `candidate_companion_limit` | One `none` row per declared dependency that reaches an affected copy, `basis: "step"`, no target and no command, `leaves` equal to its reachable affected copies; run condition `Candidate evaluation: off` (or `Candidate evaluation: limited: candidate_companion_limit`) |
| 3. No copies | No companion, `companion_limit`, an unsupported ecosystem, no lockfile, or a graph failure | No action table; the verdict and run conditions state `copies not computed (<reason>)` |

Classes other than `none` require state 1. Composer and Python projects are in state 3 today
(`copies not computed (unsupported: ecosystem)`), because the companion computes `copies[]` only
for npm and pnpm (section 12).

**Size cap justification.** A counts-only prototype of 29 dependency rows measured 14 KB as JSON.
An independent estimate from the saved NodeGoat bundle puts the Markdown layout at 19 to 21 KB:
about 375 bytes for a row with its note line (31 rows, about 11.6 KB), 1.6 KB of header and run
conditions, 1.7 KB for a refresh set of 33 lines, and 5 to 6 KB of residual lines. 20 KB is
therefore a target that is recorded, not an acceptance bound; 32 KB, roughly 8,000 tokens, is
the bound. When a digest would exceed the cap, the builder applies the overflow rules in
section 6 and never drops a production row or a row with a command.

**Measured by model.** The third review's bundle sampling rendered both files from the saved
NodeGoat bundle with a model of the 03 builder and every section 7 field: `digest.md` 17 KB;
`dependencies.jsonl` 103 records, 123 KB with typical content and 150 KB in the worst case (six
usage surfaces and three alternatives on every decision-set row). By kind at typical content: 29
dependency records 54.9 KB, 64 package records 56.1 KB (median 842 bytes), 2 set records, 7
residual groups and 1 runtime record. Before the list caps of section 7 one worst-case record
reached 4,156 bytes; with them it is 3,898. 03's size test records the values the implementation
produces.

## 4. The counting unit

**Affected copy.** One installed instance of one package version in one project's resolved
dependency set that at least one advisory in the audited scope affects. In the companion it is a
`copies[]` entry with `status: "affected"`.

- Copies with `status: "unknown"` are not counted. Their number is the run condition
  `Copies of unknown status: n`, written when n is not 0, and makes `audit query summary` report
  `complete: false`.
- It is the only unit in `digest.md`, `dependencies.jsonl`, the first screen of `report.html`,
  `summary.md` and `audit query summary`.
- A copy has an ID that does not depend on its version (section 7) and an opaque `locator`. For
  npm and pnpm the locator is the install location or snapshot key. For ecosystems that install
  one version of a package per project, there is one copy per package and the locator is the
  package name (section 12).
- A copy's **band** is the highest ordering band (`ordering.band`, else the tool severity) among
  its advisories. Bands, worst first: `critical`, `high`, `moderate`, `low`, `unknown`. The
  `ordering.band` value `medium` is written and counted as `moderate`; `info` and `none` count as
  `low`. Band `unknown` is counted like the others: it is the fifth figure of the digest's
  `Affected C/H/M/L/U` column and the verdict table's `Unknown` column.
- A copy's **scope** is `prod`, `dev` or `unknown`, taken from `copies[].scope`. An
  `unknown`-scope copy is counted in every total and in a third verdict-table row `unknown`, which
  is shown only when it is not 0.
- A project whose copies are `partial` (reasons `route_limit`, `audit_incomplete`) still has an
  action table, with the run condition `Copies: partial (<reasons>)`. A copy whose `paths[]` were
  cut by `route_limit` is counted under the declarations of the paths that were recorded; it is
  never `unattributed` and never cleared by a removal.
- NodeGoat has 189 affected copies: 52 production (14 critical, 27 high, 9 moderate, 2 low) and
  137 development (37, 61, 34, 5).

Every affected copy has exactly one **disposition** in a digest: `cleared` by exactly one row, or
`left` in exactly one residual line. Four numbers follow from that and appear on each row:

| Number | Depends on row order | Definition |
| --- | --- | --- |
| `standalone_clears` | no | Affected copies the row's own action would clear if it were the only action applied to the audited tree. Overlaps between rows are expected; the values do not add up. |
| `clears` | yes | Affected copies newly cleared by this row's own commands, given every row above it in the canonical order has been applied. The sum over all rows equals the planned total. |
| `leaves` | no | Affected copies reachable from this row's subject that no row of the digest clears: the copies that stay open after every row and appear in `## Left open`. `leaves.by_band` and `leaves.by_reason` each sum to `leaves.copies`. |
| `open_after` | yes | Affected copies still affected in the project after this row and every row above it. The last row's value equals the left total. |

`clears` and `open_after` are the only numbers that depend on the order; they hold only in the
canonical order of section 6, which the digest states in its header. `leaves` is final: it is what stays open after the whole plan, whatever
order the rows are applied in, and it is the number the framework's severity rule reads. A
planner that applies rows in another order MUST use `standalone_clears` and a re-audit, not
`clears` or `open_after`.

A copy is **reachable from** a declared dependency when one of the copy's `paths[]` starts at that
declaration. A copy reachable from several dependencies is cleared by the first row in order
whose action clears it.

A copy with no recorded path from any declaration is **unattributed**. It is left in one
`residual-group` per project with `by: "unattributed"` and ID `res:<project dir>:unattributed`,
and counted in `open_after`. When a project's copies are not computed (companion state 3 of
section 3), the project gets no action table; the verdict and run conditions state
`copies not computed (<reason>)`. Its affected count is the sum of `libraries[].affected_copies`
when present, else `unknown`; it is never `totals.copies`, which counts the whole repository. The
verdict then reads "n affected copies in computed projects; `<dir>` not computed (<reason>)".

The other units stay available, labelled, in one line of the digest's run conditions and in
`audit query summary --units`. They are never used for `clears` or `leaves`:

| Unit | Definition | NodeGoat |
| --- | --- | ---: |
| Affected package versions | `totals.records`: distinct package name and version with an advisory | 138 |
| Advisories | Distinct primary advisory IDs (02's advisory `id`) in the audited scope | 221 |
| Advisory ID sets | `totals.advisories` summed over bands: distinct sets of IDs as the tool reports them. Can exceed the previous line | 233 |
| Occurrences | `totals.occurrences`: advisory and package-version pairs | 365 |
| Native tool count | What the package manager's own audit prints | 158 |

## 5. Action classes

One closed list. Each digest row and each record carries exactly one. The class is the audit's
recommended starting route, stated with its evidence level (`basis`: `plan`, `step` or `usage`).
It is not a final work type: the planner confirms it against the code base and may reclassify,
for example after its own usage pass.

| Class | Subject | Meaning | Target | Manifest edit |
| --- | --- | --- | --- | --- |
| `runtime-prerequisite` | runtime | The project's language runtime moves to a supported line before the rows that need it | The recommended line | Runtime files, not the dependency manifest |
| `remove-unused` | dependency | No reference to the declared dependency was found in any scanned category; remove the declaration | none | yes |
| `refresh-in-range` | dependency, set, package | A lockfile refresh inside the ranges already declared clears the copies | The version the refresh is predicted to install | no |
| `bump` | dependency | The declared dependency's own installed copy is affected and moves to another release without crossing a breaking boundary | One release | yes (the command rewrites the declared range) |
| `major` | dependency | The declared dependency moves across a breaking boundary, whether or not its own copy is affected | One release | yes |
| `parent-led` | dependency, set, package | A package whose own copy is not affected moves, without crossing a breaking boundary, only to change what it installs beneath it | One release | yes for a declared dependency (the command rewrites the declared range); no for an intermediate package refreshed in range |
| `override` | dependency, set, package | A transitive package is forced to a version its dependents' ranges exclude, where the package manager supports it | One release of the forced package | yes |
| `replace` | dependency | No installable release of the dependency clears any affected copy it reaches; it must be replaced or dropped by a design decision | none | n/a |
| `none` | dependency | Affected copies are reachable from the dependency and no evidenced route exists yet; they are listed as residual | none | n/a |

The table is in the **canonical order** used for digest rows (section 6).

**Breaking boundary.** The ecosystem's own rule, already computed as `change_size: major`
(a major version, or a minor in a `0.x` line for semver ecosystems) and `refactor_required`.

**Choosing the class for a declared dependency**, first match wins:

1. `remove-unused` when usage status is `not-found`
   ([04](04-usage-evidence-and-remove.md)). `inconclusive` never selects this class.
2. `replace`, in companion terms, when either holds: the dependency's recommendation has status
   `none-available` and every trial in its `evaluated[]` is `none-available` or `ineligible`; or
   every left copy it solely controls has a `replace` step for the dependency's own package; or
   ([08](08-vendored-copy-routes.md)) every left copy it solely controls is in a vendored group
   whose outcome is `no_later_release` or `owner_kept`. Its
   usage is not `not-found` (rule 1 comes first). A recommendation of status `unknown` gives
   `none`, not `replace`, with the hold reason in `leaves.by_reason`. Either form needs at
   least one left copy reachable from the dependency. When a release clears some
   copies, the release's class (rules 3 to 5) applies and the uncleared copies go to `residual[]`
   with route `replace` and note code `partial_replace`. The same holds when set rows clear some
   of its copies: rules 6 and 7 give the class, the uncleared copies or their vendored group keep
   their route, and the record carries `partial_replace`.
3. `major` when the selected route moves the dependency itself across a breaking boundary.
4. `bump` when the selected route moves the dependency itself and its own copy is affected.
5. `parent-led` when the selected route moves the dependency itself and its own copy is clear.
6. `override` when the dependency has no action of its own and at least one copy reachable from
   it is cleared by an override package row.
7. `refresh-in-range` when the dependency has no action of its own and every cleared copy
   reachable from it is cleared by the refresh set or the parent set.
8. `none` otherwise.

**Choosing a route for a left copy that offers several next steps**, first available wins:
refresh, a parent move without a breaking boundary, an override without a breaking boundary, a
parent move across a breaking boundary that the evaluator found, an override across a breaking
boundary, replace. An override is never written into a vendored copy.

**One target.** `action.target` is the only version a planner acts on. Within-line, minimum and
full-coverage versions appear under `alternatives` in the record and never in the digest.

**No escalation flag.** The audit does not decide what needs an owner decision. It reports
`code_change.hint` (`likely`, `unlikely`, `unknown`) with the evidence for it (section 7).
Sizing a refactor, and deciding whether to ask the owner, belongs to the remediation framework.

## 6. `digest.md`

### Layout

The file has these sections in this order. Headings and column names are fixed text.

1. Title line `# Dependency audit digest`.
2. Identity line: format ID, generation time, audit version and revision, evaluator version.
3. Unit line: the unit definition in one sentence, and where detail and evidence are.
4. Order line: the canonical order by name, then the fixed text "`Clears` and `Open` hold only in
   this order; `Alone` holds in any order; `Leaves` is what stays open after every row."
5. `## Verdict`: one sentence with the affected-copy total and scope split; one sentence with
   planned, left and the number of rows whose code-change hint is `likely`; one line naming the
   rows and left-open groups of the decision set (below); one table of copies by scope and band.
   The table's `unknown` scope row and `Unknown` band column are shown only when not 0.
   Without affected copies the count sentences and the table are left out. Paragraphs say what
   [26](../26-report-open-findings.md) defines: advisories without a plan, what was not audited,
   or that nothing was found.
6. `## Run conditions`: a bullet per condition. Scope, tool and version, target revision, lockfile
   path and digest, advisory sources and their fetch status, candidate evaluation (`on`, `off` or
   `limited: <reason>`), copies (`partial (<reasons>)` or `not computed (<reason>)` when not
   complete), copies of unknown status when not 0, release-age policy (declared and effective),
   runtime baseline, usage scan status, vendored inspection status, dropped contradicting steps,
   limits, and the other units.
7. `## Actions in order` followed by the project label, once per audited project: the action
   table, then `### Commands and notes` with one numbered entry per row that has a command, a
   usage location, a code-change pointer or a note.
8. `## Refresh set`, `## Parent set` and `## Override set`: one line per package, only when the
   set is not empty.
9. `## Left open`: the paragraphs of [26](../26-report-open-findings.md), then one table with one line per residual group and one line per dependency
   `residual[]` entry (ID `<dependency ID>#<reason>`), ordered by scope, worst band, copies
   descending, then ID. Every left copy is counted in exactly one line. The `Route` column prints
   the route object of section 7 as `<class> <package>`.
10. `## Not shown`: counts of rows and lines collapsed by the overflow rules, with the query that
    lists them.

Action table columns:

| Column | Content |
| --- | --- |
| `#` | Order, starting at 1 for each project |
| `ID` | The record ID in `dependencies.jsonl` |
| `Subject` | Dependency name, runtime name, `refresh set`, `parent set` or `override set` |
| `Declared` | Declared range as written; `-` when opaque or not applicable |
| `Installed` | Installed version of the subject; `-` when not applicable |
| `Scope` | `prod`, `dev` or `unknown` |
| `Used` | `code`, `script`, `ci`, `config`, `markup`, `other` (first that applies, in that order), `no` for `not-found`, `?` for `inconclusive`, `n/a` when not assessed |
| `Affected C/H/M/L/U` | Affected copies reachable from the subject, by band: critical, high, moderate, low, unknown. Overlaps between rows are expected. |
| `Action` | One class from section 5 |
| `Target` | The one target, or `-` |
| `Alone` | `standalone_clears` |
| `Clears` | Section 4; `in #n` when the row's copies are cleared by set row `n` |
| `Leaves` | Section 4 |
| `Open` | `open_after` |
| `Runtime` | The target's declared runtime requirement, as `name range`; `-` when none |
| `Flags` | Space-separated, from the closed list below |

Flags: `code-change` (set exactly when `code_change.hint` is `likely`), `deprecated-target`,
`deprecated-installed` (from the record's `installed_deprecated`), `step` (the row's own action
rests on an unverified next step or an incompletely evidenced projection, `basis: step`; set for
the row's own action only and never inherited from a set row that clears its copies),
`joint:#n` (moves together with row `n`; the rows keep their canonical positions), `needs:#n` (row
`n` must be applied first), `peers` (the target leaves an unmet compatibility constraint),
`opaque` (git, URL or path declaration), `usage?` (usage is `inconclusive`; the record names the
guards), `exploited` (an advisory affecting a copy reachable from the subject is in the
known-exploited catalogue).

### Decision set

The digest is the whole of what a planner needs for most rows. The **decision set** is the
records where it is not. A row is in it when any of these holds:

- its class is `major`, `replace`, `none` or `override` (a dependency row of class `override` is
  one whose copies are cleared only by forced versions);
- its class is `runtime-prerequisite` and the runtime record's `impact` is not empty;
- its flags include `code-change`, `step`, `peers`, `opaque` or `usage?`;
- it is the dependency named by a `higher_step_available` step, so it carries that rule's
  `full-coverage` alternative ([03](03-per-dependency-digest.md));
- its `residual[]` has an entry whose `route.class` is `replace` or `none`, or whose worst band
  is `critical` or `high`; the dependency's own record is then in the set.

A `residual-group` record is in the set when its `route.class` is `replace` or `none`, or its
worst band is `critical` or `high`. Every residual line whose worst band is `critical` or `high`
is therefore in the set, whatever its route.

The verdict line is `Decision set: rows <numbers>; left-open groups <IDs>.`, followed by
`Open their records; every other row is complete here.` The groups clause is omitted when no
group is in the set, the rows clause when no row is, and the line is `Decision set: none.` when
the set is empty.

- A row outside the decision set is complete in the digest: class, target, command, counts and
  runtime. A planner writes its work item from the row and its `Commands and notes` entry and
  does not open the record. A set row prints its whole command in `### Commands and notes`, never
  "and n more", so a set row outside the decision set is complete too.
- A row inside it needs its record, which carries what a route or refactor decision rests on:
  where the dependency is used, what the move crosses, where the release notes are, what the
  target requires, the alternatives with what each clears and leaves, and what stays open.
- The verdict names the rows and groups, and `audit query deps --decision` returns exactly their
  records, computed from record fields.

Reading cost measured by model on NodeGoat (third review, bundle sampling): the set holds 26 of
32 rows and 7 of 7 residual groups, 33 of 103 records, about 61 KB of the 123 KB detail file,
read with the 17 KB digest. The saving is the 64 package records that are never opened, not the
dependency rows. Without the `override` clause the set would miss 10 NodeGoat rows and 1
vuln-nextjs row whose prototype work order needed the record. The alternative, dropping the
subset and reading all 29 dependency records (55 KB) while skipping package records, is left to
the owner (decision 34). 03's size test records the implemented values.

### Canonical order

There is one order. Rows of a project are sorted by:

1. Class, in this sequence: `runtime-prerequisite`, `remove-unused`, `refresh-in-range`, `bump`,
   `major`, `parent-led`, `override`, `replace`, `none`. A set row sorts with its class, so the
   refresh set is among the `refresh-in-range` rows, the parent set among `parent-led` and the
   override set among `override`.
2. `standalone_clears`, descending. It is computed for every row before any sorting, so the key
   does not depend on the order it produces.
3. Worst band among the affected copies reachable from the subject, in the band order of
   section 4.
4. Production before development.
5. Name, then ID, in byte order.

`clears` and `open_after` are computed in one pass after the order is fixed; `leaves` is computed
once every row's action is known and does not depend on the order. A set row
always precedes the dependency rows of its class that have no command of their own, because
their `standalone_clears` is 0.

This is the remediation framework's fix-first route; the framework initiative cites this section
for it. A change to the order is a change to both documents and needs owner sign-off.

Names, versions, ranges, paths and commands are written in code spans. Text taken from package
metadata is never written outside a code span, and a backtick inside such text is replaced with
`'`. No HTML entities are produced.

### Overflow rules

Applied in this order until the file is at or under 32 KB; each application is recorded under
`## Not shown`.

1. Development rows with class `none` collapse to one count.
2. Development rows with class `refresh-in-range` or `override` and no command collapse to one count.
3. Refresh-set, parent-set and override-set lines beyond the first 20 of each collapse to a count.
4. Development lines of `## Left open` beyond the first 20 collapse to a count.
5. Notes beyond the command line are dropped from development rows.

Production rows, rows with a command and production residual lines are never collapsed. Rule 3
collapses set lines only; the set row's command in `### Commands and notes` stays whole. If the
file still exceeds the cap, it is written whole and `run.json` records `digest.over_cap: true`.

### Filled example

The rows use real names, versions, ranges, bands and affected counts from the saved NodeGoat
bundle. Everything else is illustrative and is not a replayed result: the `Used` values and the
`remove-unused` and `replace` classes show the state after specifications 04 and 08; the `Alone`,
`Clears`, `Leaves` and `Open` values show the arithmetic; 23 dependency rows (29 in all, 6
shown), 30 refresh-set lines and most residual lines are left out, which is why the shown rows
do not add up to the verdict. Row 3's command is abridged here to three of its 33 names, marked
`…`; the real entry prints the whole command. The omissions are editorial; the overflow rules
were not applied. No copy has band or scope `unknown`, so the verdict table has no `Unknown`
column and no `unknown` row. The `Decision set` line applies the rule above to the shown rows and
`Left open` lines only.

````markdown
# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-07T19:54:26Z` · audit `dev` (`c7f63d0`) · evaluator `5`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

189 affected copies in 1 project: 52 production, 137 development.
Planned: 80 cleared by 9 rows. Left: 109 in 31 lines. Code change likely: 4 rows.
Decision set: rows 3, 4, 5, 6, 7, 8; left-open groups `res:.:shared:qs`, `res:.:vendored:npm`. Open their records; every other row is complete here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 14 | 27 | 9 | 2 | 52 |
| dev | 37 | 61 | 34 | 5 | 137 |

## Run conditions

- Scope `all`. Tool `npm 12.2.0`. Target revision `28ae922b`. Lockfile `package-lock.json` `sha256:b9ed4989`.
- Advisory sources: `osv` fetched, `nvd` fetched, `kev` fetched, `epss` fetched.
- Candidate evaluation: on.
- Release age: declared none; effective 1440 minutes (`zazzles-floor`).
- Runtime: `node` not bound by the project; targets assume `24.x`.
- Usage scan: complete, 212 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: repository discovery skipped 3 build, cache, metadata or output directories.
- Other units, not used below: 138 affected package versions; 221 advisories; `npm audit` reports 158 packages.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `rt:.:node` | `node` | `-` | `-` | prod | n/a | 0/0/0/0/0 | runtime-prerequisite | `24.x` | 0 | 0 | 0 | 189 | `-` | |
| 2 | `dep:package.json:helmet` | `helmet` | `^2.0.0` | `2.3.0` | prod | no | 0/1/2/0/0 | remove-unused | `-` | 3 | 3 | 0 | 186 | `-` | |
| 3 | `set:.:refresh` | refresh set | `-` | `-` | prod | n/a | 9/20/13/2/0 | refresh-in-range | `-` | 44 | 42 | 0 | 144 | `-` | `step` |
| 4 | `dep:package.json:express` | `express` | `^4.13.4` | `4.16.4` | prod | code | 1/3/4/0/0 | bump | `4.22.0` | 1 | 1 | 3 | 143 | `node >= 0.10.0` | |
| 5 | `dep:package.json:mongodb` | `mongodb` | `^2.1.18` | `2.2.36` | prod | code | 1/2/0/0/0 | major | `3.7.4` | 2 | 2 | 0 | 141 | `node >= 4` | `code-change` `step` |
| 6 | `dep:package.json:marked` | `marked` | `0.3.5` | `0.3.5` | prod | code | 0/1/0/0/0 | major | `4.3.0` | 1 | 1 | 0 | 140 | `node >= 12` | `code-change` `needs:#1` |
| 7 | `dep:package.json:swig` | `swig` | `^1.4.2` | `1.4.2` | prod | code | 1/2/0/0/0 | replace | `-` | 0 | 0 | 3 | 140 | `-` | `deprecated-installed` |
| 8 | `dep:package.json:grunt-npm-install` | `grunt-npm-install` | `^0.3.0` | `0.3.1` | dev | config | 10/26/16/1/0 | replace | `-` | 0 | 0 | 39 | 140 | `-` | |

### Commands and notes

1. `rt:.:node`: no package-manager command. Bind the runtime to `24.x` (supported until `2028-04-30`). No installed package's declared runtime range excludes `24.x`.
2. `dep:package.json:helmet`: `npm uninstall helmet`. No reference found in any of 7 categories.
3. `set:.:refresh`: `npm update ansi-regex kind-of minimist …`. Alone it clears 44; 2 of those are removed by row 2. 9 copies rest on an unverified step.
4. `dep:package.json:express`: `npm install express@4.22.0`. Used at `server.js:3` and 4 more. Code change unlikely: within the 4.x line. Leaves `send@0.16.2` and shares `cookie@0.3.1`, `qs@6.5.2`.
5. `dep:package.json:mongodb`: `npm install mongodb@3.7.4`. Used at `app/data/user-dao.js:1` and 5 more. Code change likely: crosses major 3 and is referenced. Releases: `https://github.com/mongodb/node-mongodb-native/releases`.
6. `dep:package.json:marked`: `npm install --save-exact marked@4.3.0`. Used at `server.js:13`. Code change likely: crosses majors 1, 2, 3, 4 and is referenced. Releases: `https://github.com/markedjs/marked/releases`.
7. `dep:package.json:swig`: no release clears it; the package is deprecated. Used at `server.js:9`.
8. `dep:package.json:grunt-npm-install`: no later release. 38 of its 39 left copies are vendored in `npm` `3.10.10`. Used at `Gruntfile.js:111`.

## Refresh set

- `ansi-regex` `3.0.0` to `3.0.1`, 3 locations
- `kind-of` `6.0.2` to `6.0.3`, 8 locations
- `minimist` `1.2.0`, `1.2.5` to `1.2.6`, 3 locations

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:package.json:swig#no_clearing_release_deprecated` | `swig` `1.4.2`, `uglify-js` `2.4.24` | `swig` | 2 | critical | prod | replace `swig` |
| `res:.:shared:qs` | `qs` `6.5.2` | `body-parser`, `cypress`, `express`, `grunt-contrib-watch` | 1 | high | prod | override `qs` |
| `res:.:shared:cookie` | `cookie` `0.3.1` | `csurf`, `express`, `express-session` | 1 | moderate | prod | override `cookie` |
| `dep:package.json:express#range_excludes` | `send` `0.16.2` | `express` | 1 | moderate | prod | none `send` |
| `res:.:vendored:npm` | 38 copies vendored in `npm` `3.10.10` | `grunt-npm-install` | 38 | critical | dev | replace `grunt-npm-install` |

## Not shown

- Nothing collapsed by the overflow rules.
````

## 7. `dependencies.jsonl`

One JSON object per line, compact. **File order:** projects in byte order of their directory;
within a project, the action-table rows (`dependency`, `runtime` and `set` records) by `order`,
then `package` records by ID, then `residual-group` records by ID. Every object validates against
`zazzles.audit.dependency/v1`, whose top level is a `oneOf` on `kind`, and is readable without any
other line. Optional fields are omitted when empty; `null` is never written. Every record is at
most 4,096 bytes, which the list caps below guarantee.

### Record kinds and IDs

| `kind` | One record per | ID form | Example |
| --- | --- | --- | --- |
| `dependency` | Declared direct dependency that reaches at least one affected copy | `dep:<manifest path>:<normalized name>` | `dep:package.json:mongodb`, `dep:targets/react2shell/package.json:next`, `dep:requirements-dev.txt:pytest` |
| `runtime` | Runtime that must move | `rt:<project dir>:<runtime>` | `rt:.:node` |
| `set` | Refresh set, parent set or override set of a project | `set:<project dir>:refresh`, `set:<project dir>:parent`, `set:<project dir>:override` | `set:.:refresh` |
| `package` | Transitive package acted on project-wide, as a member of a set | `pkg:<project dir>:<set name>:<normalized name>` | `pkg:.:refresh:kind-of` |
| `residual-group` | Left copies that no single dependency record owns | `res:<project dir>:shared:<package name>`, `res:<project dir>:vendored:<owner name>`, `res:<project dir>:unattributed` | `res:.:shared:qs` |

**Determinism.** Every ID is a function of content only: no counter, clock or map order.

**Persistence across re-audits and across a fix.** The framework carries IDs in ledgers and pull
requests from the start audit to gate audits, so IDs must survive the changes a fix makes.

- No ID contains an installed version, a target version or a hash of a controller set.
- A `dep`, `rt` or `set` ID persists while the declaration, runtime or set exists.
- A `pkg` ID persists while the package is a member of that set; a package installed at several
  versions is one record with `from` listing them.
- A `res:...:shared:<package>` ID persists while left copies of that package are reached by more
  than one declared dependency, whichever dependencies those are. A `res:...:vendored:<owner>` ID
  persists while that owner holds left copies, whatever the owner's version.
- A dependency `residual[]` line is `<dependency ID>#<reason>` and persists while that dependency
  alone reaches left copies with that reason.
- A copy ID is `c-` plus the first 10 hex digits of the SHA-256 of project directory, ecosystem
  and the copy's **anchor** ([02](02-bundle-slimming-and-schemas.md)). The anchor is a string
  stored beside the ID in each `copies[]` entry: the repository-relative manifest path (the
  project directory joined with the route's manifest), then the edge names along the copy's
  shortest path from a declaration, without versions. An edge name is the name the parent uses,
  so an alias is distinct from the package it installs. When two copies of a project still share
  an anchor, each appends `#` and its locator and carries `anchor_fallback: true`. The ID
  persists across an upgrade of the copy or of anything above it. **Limit:** it changes when the
  path it was anchored on disappears, or when a shorter or byte-earlier path to the copy appears
  and becomes the anchor. The copy then appears as one removed and one new; counts are
  unaffected.

**Name normalization.** npm and pnpm: the name as written, including scope. Python: PEP 503
(lower case, runs of `-`, `_` and `.` become one `-`). Composer: lower case `vendor/name`. The
manifest path is relative to the repository root with `/` separators, so two requirement files
in one directory that declare the same name give two distinct IDs. Composer and Python projects
get no records today (section 3, state 3); the PEP 503 and Composer normalization stays in the ID
function and is unit-tested so that later rows for those ecosystems get stable IDs.

Advisory IDs are the advisory's primary ID.

### Fields common to the record kinds

| Field | Type | Description |
| --- | --- | --- |
| `schema` | string | `zazzles.audit.dependency/v1` |
| `kind` | string | One of the five kinds |
| `id` | string | Persistent ID |
| `order` | integer | Position in the project's action table |
| `project` | object | `dir`, `ecosystem`, `tool`, `manifest` (path of the manifest that declares the subject, when one does) |
| `scope` | string | `prod`, `dev` or `unknown`; a subject in both `prod` and `dev` is `prod` |
| `affected` | object | `copies` (integer), `by_band` (object of integers, keys from the five bands), `prod`, `dev`, `unknown` (omitted when 0), `shared` (copies also reachable from another declared dependency) |
| `advisories` | object | `ids` (primary advisory IDs affecting copies reachable from the subject, worst band first, at most 20), `more` (count beyond `ids`), `kev` (count of those advisories in the known-exploited catalogue; omitted when 0 or when the catalogue was not fetched, so a missing `kev` is read together with the `kev` fetch status in the run conditions), `epss_max` (highest EPSS probability among them, to three significant digits; omitted when no score was fetched) |
| `action` | object | See below |
| `standalone_clears` | integer | Section 4; order-independent |
| `clears` | object | `copies`, `by_band`, `via` (ID of the set row when cleared there), `refs` (copy IDs, at most 20), `more` (count beyond `refs`) |
| `leaves` | object | Final, order-independent (section 4): `copies`, `by_band` (object of integers; sums to `copies`), `by_reason` (object of integers keyed by reason code; sums to `copies`), `groups` (residual-group IDs, at most 20), `groups_more`, `refs`, `more` |
| `open_after` | integer | Section 4 |
| `basis` | string | `plan` when every cleared copy comes from an evaluated plan action; `step` when any comes from an unverified next step, an incompletely evidenced projection, or no companion candidates exist; `usage` for `remove-unused` |
| `notes` | array of string | Codes from the closed list below; never free text from package metadata |

Which kinds carry which common fields (`schema`, `kind` and `id` are on every record):

| Kind | Common fields carried | Not carried |
| --- | --- | --- |
| `dependency`, `runtime`, `set` | All: `order`, `project`, `scope`, `affected`, `advisories`, `action`, `standalone_clears`, `clears`, `leaves`, `open_after`, `basis`, `notes` | none |
| `package` | `project`, `scope`, `affected`, `advisories`, `action`, `clears`, `basis`, `notes` | `order`, `standalone_clears`, `leaves`, `open_after` |
| `residual-group` | `project`, `scope`, `affected`, `advisories`, `notes`, and the `group` object | `order`, `action`, `clears`, `leaves`, `standalone_clears`, `open_after`, `basis` |

`clears` and `open_after` are valid only in the canonical order; `leaves` is valid in any order.

### Closed lists

| List | Values |
| --- | --- |
| `notes`, after 01 to 05 | `partial_replace`, `usage_inconclusive`, `referenced_by_tooling_only`, `no_within_line_candidate`, `no_within_line_evaluated`, `alternative_leaves_unknown`, `residual_steps_dropped`. A later specification that adds a code extends the schema enum in the same pull request: 06 adds `projected_tree` and `introduces_affected`; 07 adds `joint_clears_counted_here` and `joint_clears_counted_at_last`; 08 adds `vendored_owner_no_later_release` and `vendored_owner_kept`. `composer_root_require` belongs to the portability design of section 12 and is not delivered |
| `alternatives[].status` | The code's `coverage` of that release: `complete`, `partial`, `unknown` |
| `alternatives[].reason` | The recommendation alternative's `reason`, cut at the first `:`; schema pattern `^[a-z0-9_]+$`. 06 adds `introduces_affected` and `advisory_scope_partial` |
| Reason codes: `leaves.by_reason` keys, `residual[].reason`, `group.by_reason` keys, the `<reason>` of `<dependency ID>#<reason>` | The copy's `reason` from `plan.remaining[]`, except when the chosen route is `replace` or `upgrade-blocked`, when it is the step's `reason` cut at the first `:`; a step reason starting `admits_` becomes `admits_lower_release`. Builder codes: `higher_step_available`, `route_contradicts_plan`, `unattributed`, `not_evaluated`, `own_action_removed`, `other`. Audit 11 adds the hold codes `consolidated_graph_unknown`, `consolidated_conflict`, `consolidated_limit` and `consolidated_identity_ambiguous`, used as the reason of a held copy. Schema: pattern `^[a-z0-9_]+$`, not an enum, because the evaluator owns its codes. Codes seen in the saved bundles today: `range_excludes`, `bundle_unverified`, `no_clearing_release`, `no_clearing_release_deprecated`, `override_unverified`, `child_routes_unverified`, `recommendation_limit`, `route_limit`, `release_limit`, `runtime_unbound`, `parent_selector_excludes`, `separate_controller`, `intermediate_route_missing`, `minimum_unknown` |
| `action.command_reason` | `no_command_for_class`, `template_not_implemented`, `template_unverified`, `opaque_declaration` (a row whose declaration is opaque has no command) |
| `runtime.current_status` | The runtime baseline's `current_status` in the code: `supported`, `ending` (support ends within a year), `eol`, `unknown` (also when the runtime is unbound) |

No reason code and no ID ever holds a version or text taken from a package.

### List caps

Every list in a record is capped and carries a sibling count of the entries beyond the cap:

| List | Cap | Beyond the cap |
| --- | --- | --- |
| `refs` (in `clears`, `leaves`, `residual[]` entries and `group`) | 20 | `more` |
| `advisories.ids` | 20, worst band first | `more` |
| `packages` (`residual[]` entries and `group.packages`) | 20, worst band first, then name | `packages_more` |
| `controllers` (`package.controllers`, `group.controllers`) | 20 | `controllers_more` |
| `set.members` | 50 | `members_more` |
| `leaves.groups` | 20 | `groups_more` |
| `runtime.impact` | 20 | `impact_more` |
| `residual[]` | 8 entries | The rest summed into one entry of reason `other` |
| `usage.surfaces[*].where` | 3 for the first surface in the `Used` order, 1 for each further surface | The surface's `count` and `files` |
| `alternatives` | 3 | none |
| `ecosystem_detail` lists | 20 each | none |

### `action`

| Field | Type | Description |
| --- | --- | --- |
| `class` | string | Section 5 |
| `target` | string | The one target version or runtime line; absent when the class has none |
| `change` | string | `patch`, `minor`, `major`, `none` or `unknown` |
| `manifest_edit` | boolean | True whenever the emitted command, or the class when there is no command, writes a manifest |
| `commands` | array of string | Exact commands, in order, run from `cwd`. Empty when no confirmed template applies |
| `command_reason` | string | Present when `commands` is empty: `no_command_for_class`, `template_not_implemented`, `template_unverified`, `opaque_declaration` |
| `cwd` | string | Directory relative to the repository root |
| `requires` | array of string | IDs of rows that must be applied first |
| `with` | array of string | IDs of rows that move in the same step ([07](07-combined-controllers.md)) |
| `recommendation` | string | ID of the recommendation in `remediation.json` the action came from |

**Route object.** A residual route (`residual[].route`, `group.route`) is an object with `class`
(section 5), `package` (the package the route acts on), `target` (present when the step names
one) and `change`. `## Left open` prints it as `<class> <package>`.

**Unconfirmed templates.** A command is emitted only from a template that the hand-run
integration check of [03](03-per-dependency-digest.md) has confirmed for the tool's major
version. Until a confirmation is recorded, every row that would use the template has empty
`commands` and `command_reason: "template_unverified"`. The planner then takes the command from
its own ecosystem guide for the row's class, target and `declared_in`, and its dry run is the
check. 03's pull request states which templates were confirmed.

### Fields of a `dependency` record

| Field | Type | Description |
| --- | --- | --- |
| `name` | string | Package name as written |
| `declared` | string | Range as written; absent for an opaque declaration |
| `declared_in` | string | The manifest's own section or group name, for example `devDependencies`, `require-dev`, `dev` |
| `installed` | string | Installed version of the dependency's own copy |
| `installed_deprecated` | boolean | Whether the installed release is deprecated, from `recommendations[].installed_deprecated`; absent when unknown. Source of the flag `deprecated-installed` |
| `own_copy_affected` | boolean | Whether that copy is affected |
| `opaque` | object | `source` (`git`, `url`, `path`), `resolved`, `integrity`; only for opaque declarations |
| `usage` | object | `status` (`referenced`, `not-found`, `inconclusive`, `not-assessed`), `confidence` (`hint`), `surfaces` (object keyed by `code`, `scripts`, `ci`, `config`, `markup`, `other`; each has `count`, `files` (distinct files matched), `where` with at most 3 `path:line` strings, and `categories`), `guards` (codes that made it inconclusive) |
| `target` | object | `version`, `in_declared_range` (boolean: the declared range already admits the target), `published`, `deprecated` (boolean, absent when unknown), `runtime` (object keyed by runtime name), `runtime_status` (`met_by_current`, `needs_recommended`, `exceeds_recommended`, `unknown`), `compatibility` (strings naming unmet constraints) |
| `code_change` | object | `hint` (`likely`, `unlikely`, `unknown`), `reasons` (the evidence codes below), `crosses` (version lines crossed), `pointers` (objects with `kind` of `repository` or `releases`, and `url`) |
| `alternatives` | array of object | At most 3, only on rows of the decision set: `kind` (`within-line`, `minimum`, `full-coverage`), `target`, `change`, `clears` and `leaves` (affected copies, as if applied alone), `leaves_worst` (worst band among the copies it leaves; omitted when it leaves none), `status`, `reason`. `within-line` is the best release that crosses no breaking boundary and is the option a planner offers when a refactor is declined. `leaves` and `leaves_worst` come from re-running the evaluator's coordinated trial for that controller and target over the saved candidate inputs (`ExplainControllerTrial`, [03](03-per-dependency-digest.md)); without candidate inputs both are omitted and the record carries the note `alternative_leaves_unknown`. `clears` is the trial's `covered` count and needs no replay; `leaves` is the affected copies reachable from the dependency by `paths[]` minus the trial's covered copies, never taken from `recommendations[].remaining[]`, so `clears + leaves = affected.copies`. `status` and `reason` take the closed lists above |
| `residual` | array of object | Left copies only this dependency reaches, grouped by reason: `id` (`<dependency ID>#<reason>`), `reason`, `copies`, `worst_band`, `packages` (name, version, copies), `packages_more`, `route` (a route object), `refs`, `more` |
| `joint_clears` | object | Only on the member of a picked joint recommendation that comes last in canonical order ([07](07-combined-controllers.md)): `copies`, `by_band`, `refs` (copy IDs, at most 20), `more`. The copies only the combination clears; they are part of that row's `clears` |
| `fallback` | object | Only on a `remove-unused` record: the `action` object (`class`, `target`, `change`, `commands`, `command_reason`) the ladder of section 5 gives without rule 1, so a planner whose own usage pass finds a reference has the route |
| `ecosystem_detail` | object | Free-form per ecosystem; never required by a consumer. npm and pnpm: `locations`, `peers`, `vendored_owners`, `workspace`, `resolved_afresh` |

`code_change.hint`, a closed set with one rule each:

| Hint | Rule | `reasons` it cites |
| --- | --- | --- |
| `likely` | The action crosses a breaking boundary and usage is `referenced`, `inconclusive` or `not-assessed` | `crosses_breaking_boundary`, and one of `referenced` (with the surfaces in `usage`), `usage_inconclusive`, `usage_not_assessed` |
| `unlikely` | Any other action with a known change size: a removal, a refresh, a move inside the breaking line, or a breaking move of a dependency whose usage is `not-found` | `removal`, `refresh`, `within_line`, or `crosses_breaking_boundary` with `not_referenced` |
| `unknown` | The change size is `unknown`, or the ecosystem's version numbers do not signal breaking changes | `change_size_unknown`, `versioning_not_semantic` |

It is a hint about where to look, not a size estimate.

### Fields of the other kinds

The fields of a `dependency` record sit at the top level of the record. Every other kind keeps
its own fields in one nested object named after the kind, as 03's Go struct has them:

| Kind | Nested object and its fields |
| --- | --- |
| `runtime` | `runtime`: `name`, `current`, `current_status` (closed list above), `recommended`, `recommended_eol`, `impact` (packages whose declared runtime range excludes the recommended line), `impact_more` |
| `set` | `set`: `members` (package record IDs), `members_more`, `packages` (count), `locations` (count) |
| `package` | `package`: `name`, `from` (array of versions), `to`, `locations` (count), `predicted_status` (`clears`, `affected`, `unknown`), `controllers` (dependency IDs that reach it), `controllers_more`, `set_id` (ID of its set) |
| `residual-group` | `group`: `by` (`shared-package`, `vendored-owner`, `unattributed`), `controllers` (dependency IDs), `controllers_more`, `owner` (name and version, for vendored groups), `packages` (name, version, copies), `packages_more`, `by_reason`, `worst_band`, `route` (a route object), `refs`, `more` |

One short line per kind, from the filled example's subjects. Only `kind`, `id` and the
kind-specific fields are shown; the common fields of the table above are left out here, and so
are values the saved bundle does not give (the set's `locations`), and the package record's
controllers and the set's member list are abridged.

```json
{"kind":"dependency","id":"dep:package.json:helmet","order":2,"name":"helmet","declared":"^2.0.0","declared_in":"dependencies","installed":"2.3.0","usage":{"status":"not-found","confidence":"hint"}}
{"kind":"runtime","id":"rt:.:node","order":1,"runtime":{"name":"node","current_status":"unknown","recommended":"24.x","recommended_eol":"2028-04-30"}}
{"kind":"set","id":"set:.:refresh","order":3,"set":{"members":["pkg:.:refresh:ansi-regex","pkg:.:refresh:kind-of","pkg:.:refresh:minimist"],"packages":33}}
{"kind":"package","id":"pkg:.:refresh:kind-of","package":{"name":"kind-of","from":["6.0.2"],"to":"6.0.3","locations":8,"predicted_status":"clears","controllers":["dep:package.json:express"],"set_id":"set:.:refresh"}}
{"kind":"residual-group","id":"res:.:shared:qs","group":{"by":"shared-package","controllers":["dep:package.json:body-parser","dep:package.json:cypress","dep:package.json:express","dep:package.json:grunt-contrib-watch"],"packages":[{"name":"qs","version":"6.5.2","copies":1}],"by_reason":{"range_excludes":1},"worst_band":"high","route":{"class":"override","package":"qs","change":"unknown"}}}
```

### Example record

One line in the file; wrapped here for reading. Row 4 of the filled example: it is in the
decision set because its `residual[]` entry has route `none`, so it carries `alternatives`.

```json
{"schema":"zazzles.audit.dependency/v1","kind":"dependency","id":"dep:package.json:express","order":4,
 "project":{"dir":".","ecosystem":"npm","tool":"npm 12.2.0","manifest":"package.json"},
 "name":"express","declared":"^4.13.4","declared_in":"dependencies","installed":"4.16.4",
 "installed_deprecated":false,"own_copy_affected":true,"scope":"prod",
 "usage":{"status":"referenced","confidence":"hint",
  "surfaces":{"code":{"count":5,"files":4,"where":["server.js:3"],"categories":["import"]}}},
 "affected":{"copies":8,"by_band":{"critical":1,"high":3,"moderate":4},"prod":8,"dev":0,"shared":3},
 "advisories":{"ids":["GHSA-jqcg-44mw-7w3h","GHSA-rhx6-c78j-4q9w","GHSA-37ch-88jc-xwx2"],"more":10,
  "epss_max":0.0421},
 "action":{"class":"bump","target":"4.22.0","change":"minor","manifest_edit":true,
  "commands":["npm install express@4.22.0"],"cwd":".","recommendation":"5e1815c42817"},
 "target":{"version":"4.22.0","in_declared_range":true,"deprecated":false,"runtime":{"node":">= 0.10.0"},
  "runtime_status":"met_by_current"},
 "code_change":{"hint":"unlikely","reasons":["within_line"],
  "pointers":[{"kind":"releases","url":"https://github.com/expressjs/express/releases"}]},
 "standalone_clears":1,
 "clears":{"copies":1,"by_band":{"moderate":1},"refs":["c-41b0c2d9aa"]},
 "leaves":{"copies":3,"by_band":{"high":1,"moderate":2},"by_reason":{"range_excludes":3},
  "groups":["res:.:shared:cookie","res:.:shared:qs"]},
 "open_after":143,"basis":"plan",
 "residual":[{"id":"dep:package.json:express#range_excludes","reason":"range_excludes","copies":1,
  "worst_band":"moderate","packages":[{"name":"send","version":"0.16.2","copies":1}],
  "route":{"class":"none","package":"send","change":"none"}}],
 "alternatives":[{"kind":"minimum","target":"4.20.0","change":"minor","clears":1,"leaves":7,
  "leaves_worst":"critical","status":"partial"}]}
```

## 8. `audit query`

Read-only, offline, over one bundle directory. Output is JSON Lines by default and a plain table
with `--format table`. Exit 0 on success, 2 on a usage error or an unknown ID, 3 on an unreadable
or invalid bundle. [Specification 05](05-audit-query.md) owns the flags.

| Subcommand | Example | Output, abridged |
| --- | --- | --- |
| `summary` | `audit query summary --bundle $A` | `{"unit":"affected_copies","total":189,"prod":52,"dev":137,"planned":80,"left":109,"rows":{"dependency":29,"runtime":1,"set":1,"package":33},"order":"canonical","complete":true}`; `complete` is `false` when copies of unknown status exist |
| `deps` | `audit query deps --bundle $A --scope prod --class major,replace`; `audit query deps --bundle $A --decision` | One record line per match, the same bytes as in `dependencies.jsonl`; `--decision` selects the decision set of section 6; `--band` filters on the worst band of `affected.by_band` |
| `dep` | `audit query dep dep:package.json:mongodb --bundle $A` | The record, then one line per copy it reaches: `{"copy":"c-9d02a1b4c7","name":"bson","version":"1.0.9","band":"critical","disposition":"cleared","by":"dep:package.json:mongodb"}` |
| `copy` | `audit query copy c-9d02a1b4c7 --bundle $A` | Name, version, scope, locator, advisories with band, dependents and ranges, paths, disposition, next steps |
| `why` | `audit query why request@2.88.0 --bundle $A` | Shortest path from each declared root and `roots` (the count of declarations that reach the copy); the vendoring owner when vendored |
| `residual` | `audit query residual --bundle $A --by controller` | `{"controller":"dep:package.json:grunt-npm-install","copies":39,"shared":10,"by_reason":{"bundle_unverified":38,"range_excludes":1}}` per controller; `copies` are left copies only this controller reaches |
| `advisories` | `audit query advisories --bundle $A --band critical --scope prod`; `audit query advisories --bundle $A --id GHSA-jqcg-44mw-7w3h` | ID, package, affected range, fixed versions, band and its source, EPSS, KEV, `symbols` (named affected functions, usually empty for npm), copy IDs; `--id` selects one advisory |
| `release` | `audit query release cypress 16.5.0 --bundle $A` | One line per (affected copy, action) for every affected copy whose candidate actions include the named package: `copy`, `package` (the copy's own), `action`, `result`, `reason`, `blocking`; computed from saved inputs |
| `schema` | `audit query schema dependency` | The embedded JSON Schema; accepts every schema kind, including `usage` |
| `validate` | `audit query validate --bundle $A` | One line per file, including `usage.json` and every line of `dependencies.jsonl`: name, schema, mode, and `valid`, `valid-legacy` or the first error |

`--format table` example for `deps`:

```text
#  ID                        ACTION  TARGET  ALONE  CLEARS  LEAVES  OPEN  FLAGS
4  dep:package.json:express  bump    4.22.0  1      1       3       143
5  dep:package.json:mongodb  major   3.7.4   2      2       0       141   code-change step
```

## 9. Removed, merged or made opt-in

| Item | Evidence | Disposition | Specification |
| --- | --- | --- | --- |
| `raw/remediation.json`, `raw/enrichment.json` | Byte-identical to `remediation.json` and `findings.json` (SHA-256 equal); 19.8 MB on NodeGoat | Removed; `run.json` points at the top-level file. `ingest --raw` accepts the bundle directory or its `raw/` child and resolves `findings.json` and `remediation.json` in the bundle directory; a `raw/` folder kept alone replays tool evidence only, and ingest fails naming the missing file when `run.json` names a top-level file that is absent | 02 |
| Top-level `candidate-metadata.json` | Byte-identical to `raw/remediation-inputs.json`; 9.87 MB and 76.0 MB | Removed; the replay copy is kept, gzip-compressed | 01, 02 |
| `package-metadata.json`, `advisories/` | Cache only; read only when the same `--out` is reused, which the framework never does | Moved to the shared cache | 01 |
| EPSS cache, one file per CVE holding the whole batch response | 207 files hold 3 distinct responses; 2.22 MB for 207 numbers | One small entry per CVE in the shared cache, holding only that CVE's values | 01 |
| KEV catalogue per bundle | 1.53 MB; 0 entries matched on NodeGoat | Shared cache only | 01 |
| Two registry clients | 28 of 35 freshness packages are also in the candidate set | One client, one packument cache | 01 |
| `assessments[].results[].ledger` | 4.95 MB compact, 75% of the companion; no reader in skills, report or summary | Opt-in with `--evaluation-trace`; `audit query release` answers the question on demand | 02, 05 |
| Indented JSON for `findings.json`, `remediation.json` | 59% of `remediation.json` on disk is whitespace | Compact by default; `--pretty` restores indentation | 02 |
| Null padding and `omitted_fields` in candidate inputs | 29% of the file on NodeGoat, 24.3 MB on vuln-nextjs | Only `null` and absent (unknown) values are omitted. A known-empty map or list is kept as `{}` or `[]` and decoded as known-empty, so `omitted_fields` is no longer written; the decoder still honours it in old files. `integrity` and `tarball` are always kept. The replay file is gzip-compressed | 02 |
| `summary.md` advisory list, EPSS list, per-controller blocks | 297 KB of 347 KB is per-controller detail; the EPSS list is 415 lines of bare CVE IDs | Removed from the summary; the facts stay in JSON and HTML | 09 |
| Entity escaping in `summary.md` | 90.7 KB, 17,468 entities; paths cannot be searched or pasted | Replaced by code spans | 09 |
| Consolidated-plan section of `report.html` | 401 KB; each controller block repeats the residual list | Replaced by the action table and residual groups | 09 |
| `--inspect-artifacts` | In no user document and no skill; 66 copies stay `bundle_unverified` without it | Kept opt-in, documented, and used by vendored routes | 08 |
| `candidates[].groups` | 27 KB; superseded by `plan`; one skill reference (`process/02-triage.md`); targets differ from the plan | Kept in `zazzles.audit.remediation/v1`. Removal waits for the framework restructure. Decision owner: project owner. Default: keep | none |
| `release_evidence[].support` | `unknown` on 76 of 76 and 7 of 7 entries | Kept in v1, marked deprecated in the schema. Decision owner: project owner. Default: keep | 02 (schema note only) |
| Advisory references and prose stored per occurrence in `findings.json` | 1.65 times repetition; references are 33% of the file | Kept in v1; a top-level advisory table is a v2 change. Decision owner: project owner. Default: keep | none |
| Evaluator 3 and 4 guidance in the skills, `legacy08` fixtures | Kept alive by saved bundles older than evaluator 5 | Framework-side clean-up after the restructure | none |

Projected NodeGoat bundle after 01 and 02: about 9 MB, from 70.4 MB (computed: `findings.json`
1.8 MB, `remediation.json` 1.7 MB, `report.html` 3.15 MB, `summary.md` 0.35 MB, `raw/` tool
inputs 1.1 MB, compressed inputs about 0.9 MB). After 09: about 6 MB.

## 10. Relationship to Audit 08 to 12

| Specification | Relationship |
| --- | --- |
| [08A run record and totals](../08a-run-record-and-totals.md) | **Amended** by 01 (adds `timings`, `cache`) and 02 (`advisory_evidence.path` becomes `findings.json`; `candidate_inputs.path` becomes the `.gz` file; `ingest --raw` takes the bundle directory or its `raw/` child, and a `raw/` folder alone replays tool evidence only). `totals` keeps every existing field; 03 adds no field to it. |
| [08B installed copies](../08b-installed-copies.md) | **Amended** by 02: each copy gains `id`. Field meanings are unchanged. |
| [08C candidate evidence](../08c-candidate-evidence.md) | **Amended** by 02: `ledger` is no longer written by default; `groups` is unchanged; `plan.covered` keeps its type and gains the sibling `plan.covered_copies`. The `raw/` layout it introduced loses the two duplicate files. |
| [09 candidate recommendations](../09-candidate-recommendations.md) | **Depended on.** Recommendations, edge gaps and selectors are read as they are. 06 changes when a trial is `unknown`. |
| [10 real-target recommendations](../10-real-target-recommendations.md) | **Amended.** Its decision "Steps per recommendation" is superseded by Audit 11 for the plan and by the guard in 03 for the digest. Its decision "One plan per project" is extended by 07 (joint picks). Its decision "Search insurance" is extended by 06 (the newest release of each line is projected, not only reached). Bounds are unchanged unless 06 states a new one. |
| [11 consolidated residual routes](../11-consolidated-residual-routes.md) | **Depended on, not absorbed.** 11 owns reconciling `plan.covered`, `plan.remaining` and its next steps on the one graph the selected actions produce together. 03 built a guard at the digest boundary with two halves. Step against plan: a step at or below the selected target of the same package and location makes the copy join that action's row and count as cleared, and a step whose `current` differs from what the plan leaves is dropped and counted. Step against step: a step at or below a route the digest already chose joins it. The first half guessed what 11 now computes, and on NodeGoat it counted two copies as cleared that another selector keeps. From Audit 11 on, the first half is a check that must neither drop nor join on that evaluator's output (11's digest test asserts it on 11's own fixtures and the saved bundles; 03's earlier assertion read a companion written before 11); it stays in the code for stored companions of earlier evaluators that `report` reads. The second half stays the digest's own rule. A parent step that replaces only some of a copy's selectors (`remaining_selectors`) is never a clearing route (decision 43). 06 and 07 require 11: 06 extends its consolidated graph to a selected projection's tree, and 07 runs its reconciliation again after joint picks. |
| [12 npm release-age settings](../12-npm-release-age-settings.md) | **Depended on.** 12 owns reading and normalizing the policy for npm and pnpm, its record `projects[].release_age_policy` in `findings.json` (declared, floor, effective; present with and without the companion), the digest's release-age run condition, and its acceptance criterion for report placement, which is asserted by a run-conditions section marker. It changes no evaluator output. A bundle without captured policy prints `not captured`. 09 keeps 12's block and places it inside the run-conditions section of the first screen. |

## 11. Framework consumers

After the restructure, the remediation planner reads `digest.md` first, one record per work item,
and uses `audit query` for anything else. The framework initiative is drafted at
`.zazz/specifications/agent/07-implementer-ready-plans/` (not yet merged); its
`06-fix-first-workflow.md` lists the audit capabilities it assumes as A1 to A17 and owns the
crosswalk from action class to work type.

**The class is a starting route, not a verdict.** The planner treats `action.class` as the
audit's recommendation with the evidence level in `basis`. It runs its own usage pass, confirms
`remove-unused` before acting, and splits `major` into a change with or without code edits. The
audit therefore promises the class, its evidence and the facts behind it, and does not promise
that the class survives the planner's checks. The audit sets no flag that escalates to the
owner; `code_change.hint` is evidence for the framework's own sizing.

**One order, cited by both initiatives.** The canonical order of
[section 6](#canonical-order) is the framework's fix-first route: runtime-prerequisite,
remove-unused, refresh-in-range, bump, major, parent-led, override, replace, then none. The
framework initiative cites that section for the order. `clears` and `open_after` are the
predicted counts per stage in that order; a planner that reorders rows uses `standalone_clears`
and a re-audit instead. `leaves` is not a per-stage count: it is what stays open after the whole
plan, in any order.

| Capability the framework assumes | Delivered by | Where |
| --- | --- | --- |
| A1 One row per declared direct dependency with findings, with a stable row ID, manifest and scope | 03 | Digest action table; `id`, `project.manifest`, `scope`. IDs persist across re-audits and across a fix |
| A2 An action type per row from a published vocabulary | 03 | `action.class`, section 5; evidence level in `basis` |
| A3 Target version per row, and whether it is inside the declared range | 03 | `action.target`, `target.in_declared_range`, `action.change` |
| A4 The exact package-manager command per row | 03, npm and pnpm only, confirmed templates only | `action.commands`. Until a template's integration check is recorded, its rows carry `command_reason: "template_unverified"` and the framework's slot command applies. The first release of 03 may therefore emit no command for some classes, or none at all: A4 may ship empty. Its pull request lists which templates were confirmed |
| A5 Copies cleared and left per row, in recommended order | 03 | `standalone_clears` and `leaves` (any order; `leaves` is what stays open after every row); `clears`, `open_after`, `order` (canonical order only) |
| A6 Usage evidence per row | 04 | `usage`, at three levels. `not-assessed` between 03 and 04 |
| A7 Runtime requirement of each target | 03 | `target.runtime`, `target.runtime_status`, `action.requires` |
| A8 Stable IDs for records and installed copies | 02 (copies, advisories), 03 (records) | `id`; copy IDs in `refs`. Persistence rules in section 7; one stated limit for copies whose anchoring path disappears |
| A9 Detail records in JSON Lines with a published schema: advisory IDs, severity, scope and paths | 03, in part | `advisories.ids`, `affected.by_band`, `scope`, `clears.refs`, `leaves.refs`. **Paths and per-advisory severity are not in the record**: a record is capped at 4 KB and one dependency can reach dozens of copies. They come from `audit query dep <id>`, `why` and `advisories` (05) |
| A10 A query command that returns the detail for one row ID or record ID | 05 | `audit query dep`, `copy`, `why` |
| A11 Copies with no route, each with the reason | 03; improved by 06 and 08 | `residual[]`, `residual-group` records including `unattributed`, `leaves.by_reason`; every left copy is one line of `## Left open` |
| A12 Defined count units for records, copies and advisories | 03 | Section 4 defines the one unit used for counts and each of the other four with its source field |
| A13 Majors crossed and release-notes pointers for each major row | 03 | `code_change.crosses`, `code_change.pointers`. Pointers are a repository URL and, for two hosts, a releases URL; no changelog is fetched or parsed |
| A14 A re-audit that accepts a tree carrying the plan's own overrides | 03 | The read-only configuration gate accepts pnpm `overrides` and `minimumReleaseAgeExclude`; npm `overrides` are already accepted |
| A15 Band and known-exploited status per advisory | 03, 05 | `audit query advisories` fields `band` and `kev`; the record's `advisories.kev`. Framework fallback: the native audit's severity, with no known-exploited lookup attempted |
| A16 The decision set | 03, 05 | The verdict's `Decision set` line; `audit query deps --decision`. Framework fallback: open every record |
| A17 Alternatives with what each leaves | 03 | `alternatives[]`, the `within-line` kind, `leaves_worst`. An alternative's `leaves` comes from the coordinated trial for that controller and target (`ExplainControllerTrial`), against copies reachable by `paths[]`. A `within-line` alternative is usually absent (5 of 6 selected breaking routes in the sampled bundles); notes `no_within_line_candidate` and `no_within_line_evaluated` say why. Framework fallback: one lock-only preview of the newest in-line release |

Not delivered, with the reason: paths and per-advisory severity inside records (A9, size cap;
served by 05); rows and commands for Composer and Python projects, whose copies the companion
does not compute (A1 to A4; section 14 "Deferred"); commands for any npm or pnpm template whose
check is not yet recorded (A4); changelog content (A13, planner work). Until 04 merges, A6 is
absent and the framework's own usage pass is the only source. The framework has a fallback for
each of these.

Other facts the planner can take without recomputing: prerequisites and joint moves
(`action.requires`, `action.with`), target deprecation (`target.deprecated`), the code-change
hint and its reasons, and run conditions (digest; `raw/run.json`).

The installed skills keep working during the sequence: `findings.json` and `remediation.json`
keep their schema identifiers, every field keeps its name and type, and new information is added
only as sibling fields. Each numbered specification lists the skill lines its change touches.

## 12. Portability to Python and Composer

This section is a portability design; this initiative does not deliver it. The companion
computes `copies[]` only for npm and pnpm, and specifications 01 to 05 do not change that, so
Composer and Python projects get no action table (section 3, state 3). Rows for them need copy
assessment for those ecosystems, which is later evaluator work (section 14 "Deferred"). The
design below states what those rows would look like so that the contract does not have to change
when they arrive.

Identity and required fields are ecosystem-neutral. npm concepts appear only under
`ecosystem_detail`, in `notes` codes, or as the value of a neutral field.

| Contract concept | npm, pnpm | Python (pip, Poetry, uv) | Composer |
| --- | --- | --- | --- |
| Declared dependency | `package.json` section entry | `pyproject.toml` dependency or group entry; a requirements file line | `composer.json` `require`, `require-dev` |
| `declared_in` | `dependencies`, `devDependencies`, `optionalDependencies` | group or extra name, or the requirements file name | `require`, `require-dev` |
| Copy and `locator` | Install location or pnpm snapshot key | Package name per environment or marker set; usually one copy | Package name; always one copy |
| Copy ID anchor | Manifest path and the chain of package names to the copy | The same rule; usually manifest path and one or two names. Requirements files without a graph give unattributed copies | The same rule |
| Dependency ID name | As written | PEP 503 normalized; the manifest path separates several requirement files | Lower case `vendor/name` |
| `scope` | From the manifest section | From the group or file role; `prod` with a stated limit when the lockfile cannot say | From `require` or `require-dev` |
| `refresh-in-range` command | `npm update <names>`; `pnpm update <names>` | `uv lock --upgrade-package <name>`; `poetry update <name>`; none for pinned requirements files | `composer update <name> --with-dependencies` |
| `bump`, `major`, `parent-led` command (all rewrite the declared range) | `npm install <name>@<target>`; `pnpm add <name>@<target>` | `uv add '<name>>=<target>'`; `poetry add <name>@^<target>`; edit the pinned line | `composer require <name>:^<target> --update-with-dependencies` |
| `remove-unused` command | `npm uninstall <name>`; `pnpm remove <name>` | `uv remove <name>`; `poetry remove <name>` | `composer remove <name>` |
| `override` | `overrides`; `pnpm.overrides` | uv `override-dependencies` or `constraint-dependencies`; a pip constraints file, which can only narrow; not available in Poetry | No override mechanism. The row keeps class `override` with `command_reason: "template_not_implemented"` and note code `composer_root_require`: the planner adds a root `require` of the transitive package |
| Vendored copies | Bundled dependencies and their owner | Code vendored inside a wheel; not visible in a lockfile, so no rows | Not applicable |
| `target.runtime` | `engines` | `requires-python` | `php` and `ext-*` platform requirements |
| `target.compatibility` | Unmet peers | Resolver conflicts | `conflict`, `provide` |
| `target.deprecated` | Registry deprecation flag | Yanked release | `abandoned`, with its suggested replacement as a `replace` note |
| Breaking boundary | Semver major, or minor in `0.x` | PEP 440 release segment; weaker signal, so `code_change.hint` is `unknown` unless the project follows semver | Semver major |
| Usage surfaces | `require`, `import`; `package.json` scripts; tool configuration | `import`, `from`; entry points; `tox`, `nox`, `pre-commit` configuration | `use` statements and autoload; `scripts`; bundle and plugin registration |
| Release-age policy | `min-release-age`; pnpm `minimumReleaseAge` | uv `exclude-newer`, a date | none |

Specification 03 implements commands for npm and pnpm only. When copy assessment for Composer
and Python exists, their rows would carry every neutral field and
`command_reason: "template_not_implemented"`; until then they have no rows.

## 13. Risks

| Risk | Effect | Mitigation |
| --- | --- | --- |
| A wrong `not-found` usage result removes a dependency that is loaded in a form the scan does not recognise | A broken build after an automatic removal | Three levels; seven reference categories including a catch-all `mention`; guards make doubt `inconclusive`; `remove-unused` only at `not-found`; the framework's own usage pass and the removal item's build and tests still run; an owner-run removal experiment on the trial applications must show zero breakages (04). The scan considers every regular file outside the directories the discovery walk skips, tracked or not, so extra files only err toward `referenced` (decision 33). A `remove-unused` record carries `fallback`, the route without removal (decision 41) |
| Usage guards are so conservative that few dependencies reach `not-found` | The largest measured lever (removal) shrinks, and a removal experiment with nothing to remove proves nothing | Guards stay conservative; their yield is measured: 04's lead-run check and the owner-run experiment record `not-found` rows and each `inconclusive` row with its guards per trial application, and a pass with zero `not-found` rows is reported as "no evidence". Narrowing a guard is an owner decision made from that table (decision 38) |
| A projected dependency tree differs from what the package manager installs | `clears` overstated | `basis` is `plan` only when every changed dependency was reused or resolved from complete metadata, no peer is unmet and advisory scope is complete; otherwise `step`. A partial advisory scope never clears. A package-manager preview remains the proof (06) |
| A command template is wrong for a tool version | A failed or damaging command in an unattended run | Templates are confirmed by an opt-in integration check, isolated from the user's configuration and credentials, against a local registry stub; unconfirmed templates are not emitted (03) |
| A planner reorders rows and trusts cumulative counts | Wrong predicted counts per stage | The digest header states the order; `standalone_clears` is order-independent; the framework cites the same order (03) |
| The digest grows past the cap on monorepos | Planner context cost | Overflow rules; one action table per project; `## Not shown` with the query (03) |
| A shared cache serves stale or cross-registry data | Wrong advisory or release facts | Per-source time limits recorded per run; cache key includes the registry origin; responses from authenticated registries are never cached. `--offline` makes no request but reads the shared cache under the same age limits, and advisories the cache does not cover are marked `skipped`; `--offline --no-cache` is the hermetic form and equals the earlier offline output (01, decision 37) |
| Evaluator bumps make saved bundles unreadable | Lost regression inputs | `ingest --raw --reevaluate` re-runs the current evaluator on saved inputs offline; schemas have a legacy mode (02) |
| Removing `raw/` duplicates breaks a tool that reads them | Replay or external tooling fails | Old-layout bundles are still read; the new layout is recorded in `run.json`; `ingest --raw` accepts the bundle directory or its `raw/` child and names a missing top-level file; migration notes in 02 |
| Projection adds minutes of registry requests | Slower audits | Lookup, concurrency and wall-time bounds with recorded stop reasons; memoized per run (06) |

## 14. Critique and open questions

**The three strongest objections from the independent review, and what would settle each.**

1. **The audit is taking over planning order.** Cumulative `clears` in a fixed class order
   duplicate the framework's route, and a planner that reorders gets misleading numbers.
   *Response in this revision:* one canonical order shared with the framework, stated in the
   digest header, with order-independent `standalone_clears` on every row.
   *Evidence that would settle it:* replay both saved bundles after 03, compute per-row `clears`
   under the canonical order and under any order a real plan used; if more than two rows differ,
   make `Alone` the primary column and move the cumulative columns to the JSON only.
   *Who runs it:* the implementer of 03, offline, with the saved bundles.
2. **Lexical usage scanning plus automatic removal can break builds.** The framework runs its own
   usage pass anyway.
   *Response:* three levels, wider categories and guards, removal only at `not-found`, and two
   checks outside the audit.
   *Evidence:* run 04's scanner on the three trial applications (and, if any breakage appears,
   ten public repositories), remove every `not-found` dependency in a disposable copy, build and
   run tests. Any failure means the class stays advisory and the framework must not apply it
   without its own confirmation, until the missed form is covered and the experiment passes.
   *Who runs it:* **owner-run** (04 AC12); it installs from a registry. A fixture version of the
   experiment runs offline in CI (04 AC11).
3. **Three evaluator bumps (06 to 08) for gains that cannot be measured offline.** One lock-only
   preview per controller answers the same question with the real package manager.
   *Response:* none in the design; the objection stands until measured.
   *Evidence:* a start audit of NodeGoat with 06 against planner previews of the same
   controllers' newest releases; compare predicted and actual left copies and wall time. If the
   projection error exceeds about 10% of copies, or projection adds more than a minute, replace
   06 to 08 with a read-only `audit preview` that runs a lockfile-only install in a temporary
   copy.
   *Who runs it:* live, after 06 and before 07 starts; 07 and 08 are not dispatched until it has
   been run. In the second lane the lead runs it as the first act of 07 (owner's handoff of
   2026-12-08): a fresh keyed NodeGoat audit with 06, and lock-only previews of the same
   controllers' newest releases in a disposable copy. The result is recorded in 07's section 13.
   If either threshold is exceeded, implementation stops there and the owner decides.
   In digest terms the stake is smaller than first written: the ten controllers whose newest
   release is `unknown` reach 16 of NodeGoat's 74 left copies (78 of 148 in the companion's
   plan terms).

**Other objections.**

4. *Usage scanning moves Audit toward reachability, which its rules say it does not assess.* The
   signal is a labelled hint about declarations, not about vulnerable code paths.
5. *Clears and leaves for unverified steps look more certain than they are.* They are flagged
   `step`, and the verdict's planned count is split in `audit query summary`
   (`planned_on_steps`). Evidence that would change the design: gate re-audits that miss the
   predicted `open_after` on more than a few rows.
6. *A Markdown digest has no schema.* It is a rendering of `dependencies.jsonl`, which has one,
   and a golden test fixes the layout. If agents prove to parse the table wrongly, the fallback
   is to make the planner read the JSON Lines and keep the Markdown for people.
7. *Nine pull requests is a long stack.* 05 and 09 are separable. The stack is ordered so that
   stopping after 04 already gives the planner its input and its largest lever.

**Unmeasured.**

- *Now measured by model* (third review, bundle sampling): the size of `digest.md` and
  `dependencies.jsonl` on NodeGoat. The digest is 17.1 KB (vuln-nextjs 4.9 KB, vulnerable-node
  3.2 KB); the detail file is 103 records, 123 KB typical and 150 KB worst case; the decision set
  is 33 records, about 61 KB. 03's size test still records the implemented values.
- How many of the 246 `changed_dependency_route` holds a projection resolves, and how many more
  packuments it must fetch. The saved inputs hold only the 259 packages already captured.
- Whether each command template behaves as written on npm 12 and pnpm 11, including the bracket
  form of `pkg set` and whether pnpm passes `pkg` through. The prototype review observed a plain
  `npm update <name>` rewriting a manifest range.
- The false `not-found` rate of the usage scan on real applications (objection 2), and the yield
  of its guards: how many rows reach `not-found` at all (04 AC12, AC13; decision 38).
- Wall time of the split inside the 57 s tail of the NodeGoat run; `timings` (01) will show it.
- Report size after 09; 1.2 MB is an estimate from the advisory repetition factor and the
  reduced advisory block, to be confirmed by 09's size test.
- The warm-cache run time; the acceptance check counts requests, not seconds.
- The vuln-nextjs bundle size after 02; its inputs alone compress to about 10 MB.

**Deferred, from the planner-side sufficiency review.** Not delivered and not planned in this
initiative:

| Gap | Why deferred |
| --- | --- |
| Dist-tags and whether a release line is still maintained (its gap 11) | Needs a per-line publish-date rule the owner has not set; `release_evidence[].support` stays `unknown` |
| Service compatibility bound to the recommended driver release, not only current and latest (gap 18) | Belongs to the platform specifications (Audit 07A, 05 services); needs the target from this digest as its input |
| Naming, per recommendation, which search limit stopped it and what trial would continue (gap 20) | Partly covered by 06's stop reasons; the rest needs evaluator work outside this sequence |
| A notion of an intentional fixture, and detecting project checks that consume audit output | Application context; framework profiles own it |
| A copy-paste re-audit command with the executable path | The framework records the executable; `run.json` keeps `args` |
| Composer and Python rows | The companion computes `copies[]` only for npm and pnpm, and 01 to 05 do not change it; rows need copy assessment for those ecosystems, which is evaluator work for a later specification (decision 30). Until then those projects are state 3 of section 3 |

**Open questions with defaults.**

| Question | Decision owner | Default used |
| --- | --- | --- |
| May a trimmed NodeGoat lockfile and tool output be committed as test data? | Project owner | No. Tests use synthetic graphs; real bundles are read from a directory named by an environment variable and those tests are skipped by default |
| Should an override across a breaking boundary rank below a parent move across one? | Project owner | Yes, when the evaluator found the parent move; otherwise the override |
| Should `groups`, `support` and per-occurrence advisory detail be removed in a v2 schema? | Project owner | Not in this initiative |
| Default time limit for cached NVD records | Project owner | 7 days |
| May the framework auto-apply `remove-unused` before the removal experiment has passed? | Project owner | No. Decided by the owner on 2026-12-08: the gate stays |
| Dispatch 07 and 08 before objection 3 has been measured? | Project owner | No. The lead measures it before 07 starts (objection 3) |
| Read `min-release-age` from user-level or above-repository configuration, instead of failing with `release_age_scope_unsupported`? | Project owner | No; fail with the specific reason (Audit 12, decision 45) |
| Keep the decision set, or drop it and have planners read all 29 dependency records (55 KB on NodeGoat) and skip package records? | Project owner | Keep it, with the `override` clause (decision 34) |
| Fix the `[local path]` scrub marks in stored advisory text, found in 50 of 283 texts, which cut sentences in the report's description? | Project owner | Open item upstream of this initiative; 09 renders the stored text and cannot repair it |

## 15. Decisions made while drafting

1. **Markdown digest plus JSON Lines detail** replaces the inventory's `digest.json`. Its field
   ideas are kept in the record; `refs` point at copy IDs.
2. **The unit is the affected copy.** It is what the plan's covered and remaining sets already
   count, it degrades to one per package in single-version ecosystems, and a copy has an opaque
   locator so the install location is detail, not identity.
3. **Refreshes, intermediate parent moves and overrides are project-wide sets** with one row and
   one command each, because one transitive package is reached from many declared dependencies.
   Dependency rows cite the set that clears their copies.
4. **Next steps become rows with `basis: step`.** Verified in-range refreshes that the evaluator
   left out of the plan join the refresh set. This puts them in the plan without an evaluator
   change and keeps the difference visible.
5. **The contradiction guard lives in the digest builder**; Audit 11 stays the owner of the fix.
6. **Schema identifiers do not change, and no field changes type.** Every change to
   `zazzles.audit/v1` and `zazzles.audit.remediation/v1` is an added sibling field or a field
   that is no longer written and has no reader. Schemas validate old bundles in a legacy mode.
7. **Candidate inputs are gzip-compressed** instead of trimmed further; the standard library
   reads and writes it and replay stays exact.
8. **`ingest --raw --reevaluate`** is added so saved bundles from older evaluators stay usable
   as offline inputs for the evaluator specifications.
9. **No `--advisories-from` flag.** A shared cache gives a gate re-audit the same saving with no
   new input contract.
10. **`summary.md` is reduced, not removed.** CI guides and the run folder list name the file; it
    becomes the digest's verdict, run conditions, action table and residual table.
11. **The report stays a server-rendered template.** Embedding the data as JSON and rendering
    with script was rejected because the first screen must work with scripts off and golden
    tests compare HTML.
12. **A small JSON Schema validator is written in the repository**, limited to the keywords the
    schemas use, because `audit/` allows only the standard library.
13. **`audit query` takes `--bundle`**, not `--out`, because it never writes.
14. **Output specifications come before evaluator specifications** (section 2).

Added on 2026-12-08, after the independent review and the lead's decisions on it:

15. **One canonical order, shared with the framework**: runtime-prerequisite, remove-unused,
    refresh-in-range, bump, major, parent-led, override, replace, none; inside a class by
    `standalone_clears`, band, scope, name. The earlier draft put parent-led and the override
    set before major and sorted by a count that depended on the order.
16. **Every row carries both an order-independent count and cumulative counts**, and the digest
    header names the order the cumulative counts assume.
17. **Usage has three levels and removal needs the strictest.** The scan gained argument, path,
    markup and catch-all categories and more guards; an owner-run removal experiment is an
    acceptance criterion.
18. **No `decision` flag.** The audit reports a three-valued code-change hint with its evidence;
    escalation and refactor sizing belong to the framework.
19. **IDs persist across a fix.** Dependency IDs use the manifest path and a normalized name;
    copy IDs use a version-free anchor of package names; residual groups are named by package or
    owner instead of a hash of the controller set.
20. **Usage evidence moved ahead of `audit query`** in the sequence, because it is the largest
    measured lever; the vendored specification now lists its dependency on the joint one.
21. **`bump` and `parent-led` on a declared dependency are manifest edits**, because the install
    command rewrites the declared range; override commands use the bracket path form.
22. **`plan.covered` keeps its type**; copy IDs for it are a new sibling `plan.covered_copies`.
23. **EPSS is cached per CVE**, so a changed lockfile requests only new CVEs.
24. **No test asserts wall time.** Budgets are operation counts or injected-clock bounds;
    measured times are recorded in pull requests. Tests that need the saved bundles or installed
    package managers are the only ones skipped by default, and each specification says so.
25. **The report's advisory section is reduced** (owner, 2026-12-08) to background on the
    vulnerability and confirmation of the version to patch: a capped description, the fixed
    version per source with a check against the recommended target, and at most five links.
    Full detail stays in `findings.json`. Specification 09 owns the rule.
26. **Networked runs in this initiative use an NVD API key** (owner, 2026-12-08), passed through
    the environment only and confirmed from `run.json`.
27. **A decision set keeps the agent's reading proportional** (owner, 2026-12-08: agent data is
    a token-efficient subset that still carries what a route or refactor decision needs). The
    digest is complete for simple rows; only decision-set rows need their record. Records gain
    the known-exploited count, the highest EPSS value, a file count per usage surface and a
    `within-line` alternative with what it leaves. Usage locations stay capped at three: the
    planner has the checkout and its own search is exact and cheaper than a longer list.
28. **The report's advisory description is the advisory title plus leading sentences**, cut at a
    sentence boundary, not at a character count. No model call is used to summarise.
29. **Severity of what stays open is on every record** (owner, 2026-12-08). The framework clears
    every critical or high finding and may close a moderate or low one with an explanation when
    the vulnerable code is not reachable. The audit therefore reports `leaves.by_band` and each
    alternative's `leaves_worst`, the known-exploited count, and the advisory's named functions
    through `audit query advisories`. It does not judge reachability; the planner does, and the
    framework's decision policy owns the rule. In the three saved audits no advisory carries a
    named affected function, so `symbols` will usually be empty for npm and the planner works
    from the advisory text. The known-exploited marker raises a finding to
    the high rule; it is not what decides whether a refactor is worth doing.

Added on 2026-12-08, after the third review and bundle sampling:

30. **Composer and Python projects get no rows in this initiative.** The companion has no copies
    for them, and adding copy assessment for those ecosystems is evaluator work outside 01 to 05.
    They are reported as `copies not computed (unsupported: ecosystem)`.
31. **`leaves` is final and order-independent.** `leaves.by_reason` and `leaves.by_band` must sum
    to `leaves.copies`, which only a final count allows, and it is the number the framework's
    severity rule reads.
32. **`ingest --raw` takes the bundle directory or its `raw/` child**, because after slimming the
    single copies of `findings.json` and `remediation.json` live at the top level.
33. **The usage scan walks the tree with the discovery skip list; there is no Git index reader.**
    None exists in the repository, and scanning more files only errs toward `referenced`, which is
    the safe direction.
34. **The decision set gains class `override`.** Correctness comes before the saving: without it
    the set missed 10 NodeGoat rows and 1 vuln-nextjs row whose work order needed the record. The
    alternative, dropping the subset and reading all 29 dependency records (55 KB), is left to the
    owner.
35. **The report's description bound is 400 characters with the revised preparation**, because
    the sampled hard defects fell from 34 to 8 of 286 advisories.
36. **Report links are chosen by URL shape before reference type.** The stored references carry
    no fix type, and under the type-first rule 134 of 286 advisories lost every fix link.
37. **`--offline` reads the shared cache; `--offline --no-cache` is the hermetic form.** A gate
    re-audit offline keeps the cache saving, and the old offline behaviour stays one flag away.
38. **Usage guards stay conservative and their yield is measured.** 04's AC13 records the
    `not-found` counts and the guards per trial application; narrowing a guard is an owner
    decision made from that table.
39. **A parent move that its dependents' ranges exclude becomes an override-set member with
    `basis: step`**, so the forced version is visible as an override and its evidence level as a
    step.
40. **The specification branch is the bottom of the stack.** `audit-13-00-specs` carries these
    documents only and targets `stage`; `audit-13-01-cache` targets it, so the documents are
    reviewed once and every implementation branch builds on them.
41. **`remove-unused` records carry `fallback`**, the route the ladder gives without rule 1, so a
    planner whose own usage pass finds a reference does not need a second audit to get a route.
42. **`report` renders from stored records; `run`, `ingest` and `enrich` build them**, so the
    digest a person reads is the one the planner read, and a report run does not re-derive it.

Added on 2026-12-08, after the fourth review (Audit 11, Audit 12 and 06 to 09 against 01 to 05 as
built):

43. **The digest guard stays, and its first half becomes a check.** Audit 11 reconciles the plan
    on one consolidated graph, so a step that contradicts a selected action is no longer
    written, and the digest must neither drop one nor let a copy join a plan action through one.
    The half that compares a step with a route the digest chose for another copy stays, because
    the digest, not the evaluator, promotes steps to rows. A parent step that replaces only some
    of a copy's incoming selectors carries `remaining_selectors` and is never counted as
    clearing: on NodeGoat the old rule cleared `cookie` 0.3.1 although `csurf` pins it, and
    `fsevents` 1.2.9 although `forever` keeps it. Cleared counts fall where such copies were
    counted; each is listed in Audit 11's pull request.
44. **Joint members keep their canonical rows.** 07's first draft made member rows adjacent,
    which changes the canonical order and needs owner sign-off (section 6). Members now keep
    their positions and carry `action.with` and `joint:#n`; the copies only the combination
    clears are counted on the member last in canonical order (`joint_clears`).
45. **Audit 12 takes no evaluator number and fails closed outside the repository.** Its policy
    record is `projects[].release_age_policy` in `findings.json`, so it exists without the
    companion. A release-age key in user-level or above-repository configuration fails the gate
    with `release_age_scope_unsupported`: accepting it without reading it could recommend a
    release the package manager refuses, and reading it would take evidence from outside the
    audited tree. A malformed value fails the gate; nothing falls back silently to the floor.
46. **A vendored group's route follows the route preference order.** An override-set member that
    moves a vendoring owner (NodeGoat: `npm` 3.10.10) is a route for the group, unverified until
    the archive is inspected, and outranks `replace`. Ladder rule 2 gains the vendored form, and
    a dependency whose other copies the sets clear keeps the set's class with `partial_replace`.
47. **The report's per-copy lines come from the in-memory placement**, as `audit query` computes
    copy dispositions, because records cap their copy lists at 20 and a package record with
    several moves has no single target. The first screen still renders the stored records.
48. **Projection has its own lookup allowance and a deterministic work order.** Raising the
    run-wide limit would change non-projected capture; concurrent fetching only warms the cache,
    and every projection stop is saved with the candidate inputs so replay is byte-exact.
49. **The second lane is one stack in implementation order**, Audit 12 after 08 (section 2).

## 16. Review record

Independent clean-context review, 2026-12-08: 4 blocking, 13 major, 20 minor findings. All were
applied; none was declined. "Applied with change" means the lead's decision or this revision
went further than, or differently from, the reviewer's proposed text.

| Finding | Subject | Disposition | Where |
| --- | --- | --- | --- |
| F1 | `plan.covered` is a list of strings | Applied | 02 Stable IDs, AC6; 03 source table |
| F2 | Row order depended on `clears` | Applied with change: `standalone_clears` is defined against the audited tree alone, and is the second sort key after class, per the lead | Sections 4, 6; 03 Order, AC17 |
| F3 | Copies with no controller; digest without a companion | Applied | Sections 3, 4; 03 builder rules, AC16 |
| F4 | Usage guards allowed false `remove-unused` | Applied with change: all listed guards, plus argument, path, markup and catch-all categories, three levels, parser changes, and two removal experiments | 04 throughout |
| F5 | Digest order contradicted the framework route | Applied with change: the lead's canonical order (major before parent-led and override) | Sections 5, 6, 11 |
| F6 | `manifest_edit` wrong for npm install; dotted names in `pkg set` | Applied | Section 5 table; 03 templates, AC10 |
| F7 | `basis` of projected recommendations stated two ways | Applied, with the unmet-peer condition added | 06 Digest effects, AC11; section 13 |
| F8 | Partial advisory scope in selection; no time or concurrency bound | Applied | 06 Selection, Bounds, AC5, AC10; 01 phase list |
| F9 | Ladder rule 2 hid a clearing bump; "referenced" wording | Applied | Section 5 rule 2; 03 Class, AC5; 08 Digest effects, AC6 |
| F10 | `decision` and `code-change` flags had no rule | Applied with change: `decision` is removed, not ruled, per the lead; `code_change.hint` has three values with a rule and evidence each | Sections 5, 6, 7; 03 hint table, AC19; 09 |
| F11 | IDs deterministic but not persistent; Python collisions | Applied with change: manifest path always; version-free copy anchor for every ecosystem; residual groups named by package or owner; before-and-after acceptance tests | Section 7; 02 Stable IDs, AC12; 03 AC18 |
| F12 | Plan actions and steps with no builder rule | Applied | 03 source table (parent set, `higher_step_available`), AC4, AC6; section 7 kinds |
| F13 | Schemas rejected bundles the specs promise to read | Applied | 02 Schemas (legacy mode), AC7; 05 invariants, `validate`, AC6 |
| F14 | Trace could not reproduce the ledger | Applied | 02 Evaluation trace, AC5 |
| F15 | Integration check not isolated from user configuration | Applied | 03 section 7 |
| F16 | A4 weaker than stated | Applied | Section 7 "Unconfirmed templates"; section 11 A4 row |
| F17 | Sole-controller residuals missing from `## Left open` | Applied with change: group identity also changed (F11), so the example table was rebuilt | Section 6 layout item 9 and example; 09 item 5 |
| F18 | `medium` and `moderate` | Applied | Section 4; 03 AC17 |
| F19 | "Advisories" unit ambiguous; `rows` undefined | Applied | Section 4 unit table; 05 `summary` |
| F20 | Copy advisory IDs are native tool IDs | Applied | 03 builder rules |
| F21 | Release-age line after Audit 12 unowned | Applied | 09 scope |
| F22 | 08 depends on 07 | Applied | Section 2 table and graph; 08 header and reading list |
| F23 | Eight code-accuracy mismatches | Applied, all eight | 01 scope, reading list, section 9; 02 reading list, re-evaluation; 07 reading list, evidence; 08 AC8, decision 3 |
| F24 | Example inconsistencies | Applied: the example's lead paragraph states what is illustrative and what was omitted; set and verdict figures corrected | Section 6 example |
| F25 | `Used` column vocabulary | Applied, with `markup` added | Section 6 columns; 04 digest changes |
| F26 | 20 KB target at risk | Applied: 20 KB is a recorded target, 32 KB the bound | Section 3; 03 AC12, AC13 |
| F27 | Lockfile missing from 03 inputs | Applied | 03 invariants |
| F28 | EPSS cache key defeated gate reuse | Applied: one entry per CVE | 01 cache layout, AC6 |
| F29 | `--offline` and the shared cache | Applied: offline may read it under the age limits | 01 invariants, AC12 |
| F30 | Per-source age limits not recorded | Applied | 01 `cache.sources[].limit_s`, AC7 |
| F31 | Testing standard: timing assertions, default skips, `-race` | Applied | 01 AC11 and section 10; 04 AC9; 05 AC8; 06 AC10; 07 AC10; skip statements in 02, 03, 04, 05, 06, 07, 08, 09 |
| F32 | Composer override mapped to `bump` | Applied | Section 12 |
| F33 | `residual --by controller` count semantics | Applied | Section 8; 05 `residual`, AC9 |
| F34 | Joint trials without memoization | Applied | 06 Bounds; 07 joint trial, AC5 |
| F35 | `--pretty` on `report` | Applied | 02 flags |
| F36 | 03 acceptance-criteria numbering | Applied | 03 AC table |
| F37 | Sufficiency gaps 11, 18, 20 not carried | Applied: listed as deferred with reasons | Section 14 |

The review's sequencing note (usage ahead of query) was applied by renumbering 04 and 05. Its
suggestion to split 02 so that IDs and schemas land before slimming was not taken: 03 needs copy
IDs and the schema validator together, and one pull request keeps the golden regeneration in one
place. Decision owner: project owner; default: keep 02 whole.

### Second review, 2026-12-08: the owner-directed additions

A second independent review covered only the additions of 2026-12-08 in this set and the
framework set (decision set, exploit markers, alternatives, advisory content, the NVD key). Its
findings are numbered R1 to R25; the rows below are those that touch this set. All were applied.
"Applied with change" marks where the lead's decision or the files' own wording went further
than, or differently from, the proposed text.

| Finding | Subject | Disposition | Where |
| --- | --- | --- | --- |
| R1 | Alternative `leaves` cannot be computed from `covered` counts | Applied: the builder re-runs the per-release check through `audit/internal/facts/explain.go`, now in 03's scope and reused by 05; note `alternative_leaves_unknown` | Section 7 `alternatives`, `notes`; 03 Scope, Alternatives, AC22; 05 Scope, `release` |
| R2 | Alternative kinds did not match the code; no `newest` kind | Applied | Section 5 "One target"; section 7 `alternatives`; 03 Alternatives, AC22; 06 Scope, Digest effects |
| R4 | Residual lines in the decision set; verdict format; `--decision` and residual groups | Applied with change: `worst_band` added to `residual[]` entries and residual groups so membership is computable from records | Section 6 Decision set, example verdict; section 7 fields; 03 Decision set, Residual lists, AC20; 05 flags, AC10 |
| R5 | Rows carrying the `higher_step_available` alternative | Applied with change: under the full rule the example's `express` row is in the set (its residual route is `none`), so its `alternatives` member was kept, with `leaves` and `leaves_worst` added | Section 6 Decision set; section 7 example record; 03 Decision set |
| R6 | Example record fields | Applied | Section 7 example record |
| R7 | Definition-of-done checklists omitted the new criteria | Applied | 03, 05 and 09 section 10 |
| R8 | Confirmation line used the declared dependency's target | Applied | 09 advisory content item 4, AC13 |
| R9 | `audit query advisories` had no per-ID filter | Applied (option 1): `--id` added | 05 flags, AC10; 09 advisory content |
| R10 | CWE names do not exist in the data | Applied | 09 advisory content item 3, AC13 |
| R11 | Framework capabilities A15 to A17 missing from the consumers table | Applied | Section 11 |
| R18 | Runtime rows with `impact`; critical and high residual lines | Applied; the example's verdict line recomputed from its own rows and `Left open` lines | Section 6 Decision set and example; 03 Decision set, AC20 |
| R20 | `within-line` trial filter and installed version | Applied with the code's literal `candidate-found` (hyphen), not `candidate_found` | 03 Alternatives, AC22 |
| R21 | `symbols` source and `--decision` membership | Applied; field and function names checked in `audit/internal/model/enrichment.go` and `audit/internal/report/advisories.go` | 05 subcommands, AC10 |
| R22 | `epss_max` precision; missing `kev` | Applied | Section 7 `advisories`; 03 Exploit markers, AC21 |
| R23 | NVD key check before and after a run | Applied | 01 section 7 |
| R24 | AC19 wording clashed with the verdict's "Decision set" text | Applied | 03 AC19 |
| R25 | Sentence end, NVD text source, untested fallback | Applied | 09 advisory content, AC13 |

R3, R12 to R17 and R19 touch only the framework set and are recorded in its review record.

### Third review, 2026-12-08: the parts not re-read, and bundle sampling

A third independent clean-context review read the parts of this set that the first two reviews
had not re-read; its findings are numbered S1 to S45. In parallel, the lead sampled the rules
against the three saved start audits (NodeGoat, vuln-nextjs, vulnerable-node) with a model of
the builder and the report rules; those findings are numbered Q1 to Q6. L1 is the lead's own
read. Every finding was applied; none was declined. "Applied with change" marks where the lead's
decision went further than, or differently from, the proposed text. The two items the second
review left open are closed: alternative `status` values are the code's `coverage` literals
(`complete`, `partial`, `unknown`; section 7 closed lists), and section 8's `advisories` example
shows `--id`. The framework's `guides/audit-digest.md` cap is noted for the framework set and is
not changed here.

| Finding | Subject | Disposition | Where |
| --- | --- | --- | --- |
| S1 | Composer and Python projects have no copies, so no rows can be built for them | Applied with change: they are companion state 3; rows deferred to a later specification; section 12 kept as a design not delivered (decision 30) | Sections 3, 7, 11, 12, 14, 15; 03 AC14 |
| S2 | What the digest writes when the companion lacks candidates or copies | Applied: three companion states | Section 3; 03 "Without a companion" |
| S3 | Copies of unknown status and scope `unknown` | Applied: not counted, run-condition line, `complete: false`; `unknown` scope row | Sections 4, 6, 7, 8; 03; 05 `summary` |
| S4 | Band `unknown`; partial copies and `route_limit` paths | Applied: fifth figure `Affected C/H/M/L/U`, `Unknown` column, `Copies: partial (<reasons>)` | Sections 4, 6; 03 |
| S5 | `leaves` depended on the order and could not sum by band and reason | Applied: `leaves` is final and order-independent (decision 31); example values re-checked | Sections 4, 6, 7, 11; 03; 06; framework A5 |
| S6 | Record nesting, common fields per kind and file order unstated | Applied: nested objects per kind, `set_id`, a kind table, `oneOf` on `kind`, file order | Section 7; 03 Go struct |
| S7 | Uncapped lists can break the 4 KB record cap | Applied with change: every list capped with a sibling count, combined with Q4 | Sections 3, 7; 03 |
| S8 | Open vocabularies for notes, alternative fields, reason codes and runtime status | Applied: closed lists; later specifications extend the notes enum in the same pull request | Section 7; 03; 06, 07, 08 |
| S9 | `deprecated-installed` had no source; residual route was an `action` object | Applied: `installed_deprecated`; route object with `package` | Sections 6, 7; 03 |
| S10 | Decision-set clauses ambiguous (`step` inheritance, `higher_step_available` reach) | Applied with change: combined with Q2, adds class `override` (decision 34) | Section 6; 03 Decision set, AC20; 05 `--decision` |
| S11 | `Used` order lacked `other`; per-project count when copies are not computed | Applied: `other` last; count from `libraries[].affected_copies`, never `totals.copies` | Sections 4, 6; 03; 04 |
| S12 | Copy ID persistence limit understated | Applied: the ID also changes when a shorter or byte-earlier path appears | Section 7 |
| S13 | Index consistency: dependency graph, section 8 example, example counts, `ecosystem_detail`, `digest.over_cap` | Applied | Sections 2, 6, 7, 8 |
| S14 | Prefetch could change the evaluator's inputs and limits | Applied: prefetch only warms the cache; inputs identical with and without it | 01 AC13 |
| S15 | `--offline` and the shared cache | Applied: offline reads the cache, `--offline --no-cache` is hermetic (decision 37) | 01 invariants, AC12; section 13 |
| S16 | EPSS scope, `limit_s` on every source, source names | Applied | 01 scope, example, closed source list |
| S17 | Cache disabled reasons, concurrency, phase names | Applied | 01 scenario 4, AC8, AC11, AC14 |
| S18 | Compressed inputs lost the difference between known-empty and unknown | Applied: known-empty kept as `{}` or `[]` | 02 AC13; section 9 |
| S19 | Replay from `raw/` alone was impossible after slimming | Applied: `ingest --raw` takes the bundle directory or its `raw/` child (decision 32) | 02, AC3, AC11; 01 invariant 1; sections 3, 9, 10 |
| S20 | Old-layout bundles cannot reproduce saved companion bytes | Applied: compared as decoded values after removing fields the old build did not write | 02 AC4 |
| S21 | Legacy fixtures and legacy-mode schema rules | Applied | 02 AC4, AC7, AC9 |
| S22 | Copy anchor not stored; aliases and shared anchors | Applied: `anchor` beside `id`, edge names, `anchor_fallback` | 02 Stable IDs, AC6; section 7 |
| S23 | Missing 02 criteria: primary advisory ID, re-evaluation of a missing package, `--pretty`, test graph, saved-bundle tests | Applied | 02 AC2, AC14, AC15, scope |
| S24 | Alternatives needed a coordinated-trial entry point; `leaves` read from `remaining[]` | Applied: `ExplainControllerTrial` and `ExplainRelease`; `clears + leaves = affected.copies` | 03 Alternatives, AC22; sections 7, 11 |
| S25 | Which commands build and which render the records | Applied: `run`, `ingest`, `enrich` build; `report` renders (decision 42) | Section 3; 03, AC24 |
| S26 | Class rule 2 not stated in companion terms | Applied | Section 5; 03 Class |
| S27 | Reason-code rule | Applied | Section 7; 03 |
| S28 | A parent move its dependents' ranges exclude had no row | Applied: override-set member with `basis: step` (decision 39) | 03 |
| S29 | 03 acceptance criteria missing for target facts, pointers, advisory refs, steps, overflow, build failure, verdict | Applied | 03 AC9, AC20, AC23, AC25 to AC30 |
| S30 | Schema files changed by each specification not listed | Applied | 02 Schemas; 03 scope |
| S31 | Contradiction guard iteration, declared-dependency test, template check | Applied | 03 |
| S32 | Usage guards may leave almost nothing at `not-found` | Applied with change: guards stay; yield measured per application, narrowing is an owner decision (decision 38) | 04 AC12, AC13; sections 13, 14 |
| S33 | A planner that rejects `remove-unused` has no route | Applied: `fallback` (decision 41) | Section 7; 04 AC6 |
| S34 | `package.json` surfaces, dependency sections, mentions, configuration keys | Applied | 04 |
| S35 | "Git tracks" assumed a Git index reader that does not exist | Applied with change: every regular file outside the skipped directories (decision 33) | 04, decision 6; section 13 |
| S36 | Usage scan root in workspaces and root CI files | Applied | 04 AC4 |
| S37 | `mention` in string literals; `convention_loaded` rows | Applied | 04 AC4 |
| S38 | `release` output per copy was ambiguous | Applied: one line per (copy, action) | 05 AC5; section 8 |
| S39 | Which subcommands decode `findings.json` | Applied | 05 AC8 |
| S40 | `release` on an evaluator mismatch; legacy bundles; error output | Applied | 05 invariants, AC3 |
| S41 | `schema usage`, `validate` coverage, `--band`, `why` field name | Applied: `paths` renamed `roots` | 05 AC1; section 8 |
| S42 | 06 `becomes` and `advisory_scope` values | Applied | 06 |
| S43 | 07 `paired` wording | Applied | 07 |
| S44 | 09 "passes with its assertions unchanged" | Applied | 09 |
| S45 | 09 uses `audit query` but did not depend on 05 | Applied | Section 2 table and graph; 09 header |
| Q1 | Report description rule: defects in 34 of 286 sampled advisories | Applied: revised preparation and a 400-character bound (decision 35) | 09 advisory content, AC13; section 14 |
| Q2 | Decision set missed rows whose work order needed the record; reading cost low | Applied: class `override` clause, measured cost (decision 34) | Section 6; 03 AC20; 05 |
| Q3 | `within-line` alternative rarely exists and duplicated `minimum` | Applied: skip duplicates; notes `no_within_line_evaluated` and `no_within_line_candidate` | 03 Alternatives, AC22; section 11 A17 |
| Q4 | Record and digest size; uncapped lists | Applied with change: caps on every list, combined with S7; measured sizes | Sections 3, 7, 14; 03 AC9 |
| Q5 | Report links dropped fix commits in 134 of 286 advisories | Applied: URL shape before reference type (decision 36) | 09 item 6, AC13 |
| Q6 | Named affected functions and the section 4 band figures | Applied: no advisory carries a named function; NodeGoat figures confirmed exactly; 09 evidence counts 283, 260 and 3 | 09 evidence table; section 4 unchanged |
| L1 | The specification branch was not part of the stack | Applied: `audit-13-00-specs` is the bottom (decision 40) | Header; section 2; every specification header |

### Fourth review, 2026-12-08: Audit 11, Audit 12 and 06 to 09 against the code as built

Before implementation of the second lane, the lead read the six specifications against
`stage` with 01 to 05 merged, replayed the saved start audits and ran fresh keyed audits of the
three trial applications. An independent clean-context reviewer was given the specifications,
the code and the bundles, not the lead's conclusions; its findings are numbered V1 to V77
(8 blocking, 48 major, 21 minor). All were applied; none was declined. "Applied with change"
marks where the lead's decision went further than, or differently from, the proposed text. Each
specification's section 13 lists its findings.

| Finding | Subject | Disposition | Where |
| --- | --- | --- | --- |
| V1, V4, V6, V7, V9, V11, V12 | Audit 11: no entry point, hold reasons, bounds, criteria, header, evidence | Applied by the lead's rewrite before the review returned | Audit 11 sections 1 to 6 |
| V2, V71 | The digest guard joins as well as drops; it cleared `cookie` 0.3.1 falsely | Applied with change: the first half must neither drop nor join (decision 43) | Audit 11 section 3.5, AC7; section 10 |
| V3, V74 | A parent step that replaces one of two selectors was counted as clearing (`fsevents` 1.2.9) | Applied: `remaining_selectors`; never a clearing route | Audit 11 section 3.3, 3.5, AC1, AC7 |
| V5, V10 | Identity of a moved copy; two meanings of "projection" | Applied | Audit 11 section 3.2 |
| V8, V76 | Saved-bundle tests break at the first evaluator change | Applied to Audit 11, 06, 07 and 08 | Section 2; each scope table |
| V73 | Audit 11 AC9 forbade the correct result | Applied | Audit 11 AC9 |
| V75 | Retarget rule against Audit 10's highest compatible target | Applied | Audit 11 section 3.2 |
| V77 | Decision 43 cited before it existed | Applied | Section 15 |
| V13 | 06 forbade the change the consolidated graph needs | Applied: the graph takes a selected projection's package set | 06 sections 3, 9, AC13 |
| V14 | Vendored copies read as removed by a projection | Applied: today's bundled rule keeps precedence until 08 | 06 outcome table |
| V15, V22 | Projection triggers and the line projected | Applied | 06 "What is projected" |
| V16, V17 | Evidence figures; AC12 could pass on renamed holds | Applied: 78 of 148, 16 of 74 in digest terms; baseline is the Audit 11 evaluator | 06 sections 1, 6; section 14 |
| V18, V19 | Concurrency, saved stops, run-wide lookup limit | Applied (decision 48) | 06 Bounds, AC10 |
| V20 | `basis` rule clause that cannot occur | Applied with change: clause deleted | 06 Digest effects, AC11 |
| V21, V23, V24, V26, V27, V28 | Alternatives through `explain.go`; file names; fields; provenance; wording; per-kind enums | Applied | 06 |
| V25, V39, V72 | Header bases; the objection 3 gate | Applied with change: the lead measures it before 07 | 06, 07 headers; section 14 |
| V29 | `planFor` cannot evaluate two declared controllers | Applied with change: a joint trial is Audit 11's consolidated evaluation of a hypothetical selection | 07 "A joint trial" |
| V30, V31, V34 | Invariant against selection; reconciliation after picks; replace against conflict | Applied | 07 sections 2, 3 |
| V32 | Adjacent rows change the canonical order | Applied: positions kept (decision 44) | 07 Digest effects, AC8; section 6 flags |
| V33 | `joint_clears` not in the contract | Applied | Section 7; 07 |
| V35, V36, V37, V38 | Usage classes, figures, vendored members, Composer scope | Applied | 07 |
| V40 | An override already moves a vendoring owner | Applied (decision 46) | 08 outcomes, decision 1 |
| V41 | Class rule was not ladder rule 2 | Applied (decision 46) | Section 5; 08 |
| V42 | Groups with several controllers; false `fsevents` evidence | Applied | 08 sections 1, 3 |
| V43 to V50 | Byte fit, reason codes, `basis`, names, flag location, wording | Applied | 08 |
| V51 to V56 | Audit 12: pnpm, scopes, capture without the companion, record, grammar, old bundles | Applied with change: the record is in `findings.json` (decision 45) | Audit 12 |
| V57 | Audit 12 evaluator number | Applied: none | Section 2; Audit 12 |
| V58, V64 | Placement contract with 09; owner of the digest line | Applied with change: one vocabulary, the source codes as written | Audit 12; 09; section 6 example |
| V59, V60 | Audit 12 criteria and evidence | Applied | Audit 12 |
| V61 | Records cannot give per-copy lines | Applied (decision 47) | 09 |
| V62 to V70 | Summary cap against byte equality, test graph shape, digest scope, `Left open` order, verdict line, threshold count, budgets, wording | Applied | 09 |
