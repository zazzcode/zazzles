# Remediation Framework 07.1 — Plan output contract

**Drafted:** 2026-12-07. **Review shape:** one draft PR to `stage`, bottom of the
[07 stack](README.md#stacked-pr-order).

## Capability

The skill set ships the fixed plan file tree as pure skeleton templates, one authoring guide, a
structural lint that validates a generated plan, one filled example plan that a Go test lints,
and a structure section and report template for plan review. This phase is additive: no process
file routes to the new files until [phase 2](02-plan-set-cutover.md).

## Required reading

- [Series index](README.md), sections Target architecture and Decisions made while drafting.
- `agent/assets_test.go`: `TestSkillReferences`, `checkHeadings`, `checkColumns`.
- `agent/assets/skills/zazzles-dependency-remediation/guides/checkpoints.md`, Placeholder check.
- `agent/assets/skills/zazzles-remediation-plan-review/SKILL.md`.
- [Markdown lint guide](../../../../docs/markdown-linting.md).

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`. `S/` is `agent/assets/skills/`.

## Audit inputs this phase assumes

None to implement. The skeletons name columns the digest fills in phase 6: per declared
dependency, the action type, target version, copies cleared and left, usage evidence, and the
stable ID of each dependency row and record. A planner without a digest fills the same columns by
derivation.

## Scope

### Files added

| Path | Content |
| --- | --- |
| `L/templates/plan/00-overview.md` | Skeleton below |
| `L/templates/plan/01-baseline.md` | Skeleton below |
| `L/templates/plan/work-order.md` | Skeleton below |
| `L/templates/plan/spec-brief.md` | Skeleton below |
| `L/templates/plan/residual.md` | Skeleton below |
| `L/templates/plan/90-final-verification.md` | Skeleton below |
| `L/templates/plan/ledger.md` | Skeleton below |
| `L/guides/plan-authoring.md` | Authoring rules below |
| `L/scripts/plan-lint.sh` | Structural lint below |
| `S/zazzles-remediation-plan-review/templates/plan-review-report.md` | Skeleton below |
| `agent/testdata/plans/example/` | One filled plan set: `00-overview.md`, `01-baseline.md`, `items/W01-refresh-in-range.md`, `items/W02-bump-web-framework.md`, `items/W03-replace-template-engine.md` (spec brief), `items/W04-unfixed-parser.md` (residual), `90-final-verification.md`, `ledger.md` |
| `agent/testdata/plans/README.md` | What the fixture is for and how the lint test mutates it |
| `agent/testdata/plans/reader-prompt.md` | The fixed reader prompt and scoring sheet defined in [07.8](08-validation-loop.md#reader-prompt-and-scoring-sheet), added here so checkpoint M1 after layer 2 can use it. It names no target |

The example uses invented package names with the `fx-` prefix, as
`agent/testdata/fixtures/npm-parent-chains/` does. It is not a copy of any sample application.

### Files changed

| Path | Change |
| --- | --- |
| `S/zazzles-remediation-plan-review/SKILL.md` | New section `## Check the structure first`, placed before `## Review the plan`: when the reviewed bundle has `plan/items/`, run the `zazzles-dependency-remediation` skill's `scripts/plan-lint.sh` on the plan directory (written in that companion form, see Tests that change in this phase); any `FAIL` line is a material finding and the verdict is `revise` without further review. Name the report template and the report path `.zazzles/runs/<run-id>/reviews/plan-review-<n>.md` |
| `agent/assets_test.go` | Tests listed under Tests that change in this phase |
| `agent/README.md` | One sentence: plans follow a fixed file tree from the next release |

### Files removed

None.

## Skeletons

Every template is a skeleton: a title, a header table where shown, `## ` headings in the fixed
order, table header rows, and one-line hints in angle brackets. Templates contain no rules.
Heading text and table columns below are exact and are pinned by tests.

### `templates/plan/00-overview.md`

```markdown
# Remediation plan: <target name>

## Goal and start state

| Field | Value |
| --- | --- |
| Objective | <objective and how closeout measures it> |
| Target and branch | <repository, delivery branch, and "local only" when the remote is the origin lab> |
| Start commit | <full commit ID> |
| Manifests and lockfiles | <paths in scope> |
| Package manager | <name and exact version> |
| Runtime | <host, CI and image versions> |
| Audit input | <digest path, audit date, digest ID> |
| Plan status | <exercised or unexercised> |

## Counts

| Stage | Records | Installed copies | Advisories | Critical | High | Moderate | Low |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Before | | | | | | | |
| After <item ID> | | | | | | | |
| Expected end | | | | | | | |

## Direct dependency decisions

| Dependency | Manifest and scope | Installed | Used by | Action | Target | Copies cleared | Copies left | Item |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

## Work items

| Order | Item | Work type | Version distance | Needs spec | Requires | Clears | Doc |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Sequence

1. <what runs, what it waits for, which items share a file and so apply serially>

## Owner decisions

| ID | Kind | Decision | Default | Who answers | Proceed on default | Affects | Answer |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Capability loss

| Capability | Removed or changed by | Evidence it is unused or replaced | Decision |
| --- | --- | --- | --- |

## Expected end state

<counts left and why, files that differ from the start commit>

## Not in scope

- <observation outside this plan, with the reason>
```

Column notes for the authoring guide: `Action` is the item's work type, or `keep` or `none` for
a dependency with no item. Decision IDs are `D<n>`; baseline check IDs are `C<nn>`; probe IDs are
`P<nn>`. `Clears` is "records / copies, worst severity". `Kind` is `default` or
`refactor-size`. `Proceed on default` is `yes` or `no`.

### `templates/plan/01-baseline.md`

```markdown
# W00 Baseline

## Conventions

| Name | Value |
| --- | --- |
| Tools | <exact versions and how to get them> |
| Evidence directory | <.zazzles/runs/<run-id>/evidence/W00/> |
| Named commands | <short name = full command, one per row> |

## Preconditions

1. <command> Expect: <result>

## Checks

| ID | Command | Needs | Proves | Expect | Known failure |
| --- | --- | --- | --- | --- | --- |

## Audit probe

<the one audit listing command every count in this plan uses, its count unit, its baseline output>

## Characterisation probes

| ID | Command | Expect before the change | Used by |
| --- | --- | --- | --- |

## Coverage map

| Package or surface | Checks that exercise it |
| --- | --- |

## Stop and escalate

- <observable condition>: <what to report>
```

### `templates/plan/work-order.md`

```markdown
# <item ID> <title>

| Field | Value |
| --- | --- |
| Work type | <work type> |
| Version distance | <version distance> |
| Needs spec | no |
| Ecosystem | <package manager> |
| Risk | <low, medium or high: can the checks see a regression> |
| Requires | <item IDs, or none> |
| Owner decisions | <decision IDs and the default assumed, or none> |
| Dry run | <route-preview, executed with date, or unexercised> |

## What and why

<packages, installed to target, advisories cleared, why this target, direct or transitive>

## Read first

<"self-contained", or the baseline check IDs this item uses>

## Preconditions

- Start from: <branch and commit, or the item this follows>
- Applicability: <command that shows the package is still installed at the stated version>

## Steps

1. <one action: exact command, or exact edit anchored by the quoted current text>
   Expect: <observable result>

## What this code base uses

| File:line | API or behaviour used | Affected by | Required edit |
| --- | --- | --- | --- |

## Tests

| Check | Exists or add first | Proves | Expect before | Expect after |
| --- | --- | --- | --- | --- |

## Verify

1. <command> Expect: <result>

## Generated files and docs that move

| File | Regenerating command or exact edit |
| --- | --- |

## Side effects on other records

| Record | Effect |
| --- | --- |

## Expected diff

<mechanical rule: files allowed to change, package-key set, named versions; anything else stops>

## Fallbacks

| Likely failure | Prepared alternative |
| --- | --- |

## Stop and escalate

- <observable condition>: <what to report>

## Rollback

<exact commands before commit and after commit>

## PR

| Field | Value |
| --- | --- |
| Branch | <name> |
| Base | <branch> |
| Title | <title> |
| Commit message | <message> |
| Evidence to attach | <files under the evidence directory> |
| Ledger rows and advisories | <row numbers and advisory IDs> |

## Definition of done

- [ ] <binary check>
```

### `templates/plan/spec-brief.md`

```markdown
# <item ID> <title>

| Field | Value |
| --- | --- |
| Work type | <work type> |
| Version distance | <version distance> |
| Needs spec | yes |
| Ecosystem | <package manager> |
| Risk | <low, medium or high> |
| Requires | <item IDs, or none> |
| Owner decisions | <decision IDs, including the refactor-size sign-up> |
| Dry run | <route-preview or unexercised> |

## What and why

## Preconditions

## Why this needs a spec

## Investigation so far

| File:line | Finding |
| --- | --- |

## Sized options

| Option | Files touched | Tests to add | Rough size | Leaves unresolved | If declined |
| --- | --- | --- | --- | --- | --- |

## Open design questions

| # | Question | Options | Default |
| --- | --- | --- | --- |

## Tests to write first

| Case | File | Expect on the current version | Expect after |
| --- | --- | --- | --- |

## Acceptance

- <observable outcome and the command that shows it>

## Split into follow-on items

| Proposed item | Work type | Size | Depends on |
| --- | --- | --- | --- |

## Spec location and approval

| Field | Value |
| --- | --- |
| Specification path | <path> |
| Template | <template> |
| Approval record | <ledger Decisions log row> |
```

### `templates/plan/residual.md`

```markdown
# <item ID> <title>

| Field | Value |
| --- | --- |
| Work type | residual |
| Version distance | none |
| Needs spec | no |
| Disposition | <explained or open> |
| Records | <ledger row numbers> |

## What stays

## Why not actionable now

## Exposure evidence

## Owner

## Re-check condition

## Expected audit lines while it stands
```

### `templates/plan/90-final-verification.md`

```markdown
# Final verification

## Preconditions

## Steps

1. <command> Expect: <result>

## Predicted and observed

| Measure | Predicted | Observed | Source |
| --- | --- | --- | --- |

## Evidence to attach

| File | Produced by step |
| --- | --- |

## New advisories since the audit

<what to report; new work, not a failure of an item>

## Stop and escalate

- <observable condition>: <what to report>
```

### `templates/plan/ledger.md`

```markdown
# Ledger

## Source

| Field | Value |
| --- | --- |
| Audit | <date, command, digest ID> |
| Start commit | <full commit ID> |
| Count unit | <record, copy and advisory definitions used> |

## Records

| # | Record | Declared dependency | Scope | Advisory | Severity | Exploited | Target | How cleared | Item | End state |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

## Totals

| Item | Records | Copies | Advisories | Worst severity |
| --- | --- | --- | --- | --- |

## Audit facts that are not records

| Fact | Source | Handling |
| --- | --- | --- |

## Decisions log

| Time | Decision or checkpoint | Answer | Decided by | Evidence |
| --- | --- | --- | --- | --- |

## Reviews and revisions

| Round | Report | Verdict | Change |
| --- | --- | --- | --- |

## Cost

| Measure | Value |
| --- | --- |
| Work items | |
| Plan lines outside the ledger | |
| Findings planned as cleared | |
| Lines per cleared finding | |
| Reachability checks | |
| Reachability commands and files | |
| Confirmed not reachable | |
| Not established | |
```

`End state` is `cleared-by-item`, `awaiting-sized-refactor-sign-up` or `residual`. `Exploited` is
`yes` or `no`.

### `templates/plan-review-report.md` (plan-review skill)

```markdown
# Plan review <round>

## Inputs

| Field | Value |
| --- | --- |
| Plan directory and digest | |
| Lint result | |
| Audit input | |

## Structure

| Check | Result | Detail |
| --- | --- | --- |

## Findings

| # | Material or minor | Item or file | Criterion | Evidence | Required correction |
| --- | --- | --- | --- | --- | --- |

## Verdict

<ready or revise, with the limits of the review>
```

## Authoring guide

`L/guides/plan-authoring.md` has these `## ` sections in this order. Target size: at most 150
lines.

| Section | Rules it states |
| --- | --- |
| `The file tree` | The six paths of the fixed tree with their templates. No other file under `plan/` except in `work/`. `work/` holds machine-generated tables only. Item file name `W<nn>-<slug>.md`, two digits, lower-case slug. W00 is the baseline and has no file under `items/` |
| `Which template` | Needs spec `no`: `work-order.md`. Needs spec `yes`: `spec-brief.md`. Work type `residual`: `residual.md` |
| `Filling a work order` | One action per step. Each command runs from the repository root unless a directory change is shown. Each edit quotes the current text as its anchor; line numbers refer to the start commit. Every version is exact. Every code reference is path and line. A step never says "as appropriate", "if needed" or "per card". Items list critical advisory IDs and point to ledger rows; the ledger lists every ID. A section with nothing to say holds the single word `None` and a reason. In the overview's Work items table `Item` holds the ID (`W01`) and `Doc` holds the path relative to the plan directory (`items/W01-<slug>.md`); W00 has no Work items row |
| `Markers` | `UNVERIFIED:` and `PREDICTED:` each take the form "record X, proceed if Y, else stop". Counts table rows are predictions and carry no marker |
| `Expected diff` | A mechanical rule: the files allowed to change, the set of package keys added or removed, the named versions. Never field by field |
| `Counts` | One count unit per plan, defined in the ledger Source table. Column sums equal audit totals. A copy cleared by several items counts for the last one |
| `Owner decisions` | One table. Each row has a default. Items name the decision IDs they assume |
| `Capability loss` | One row per capability an item removes or changes, with the evidence |
| `Evidence` | Under `.zazzles/runs/<run-id>/evidence/<item-id>/`. Never a temporary directory |
| `Size budget` | The line budget below |
| `Before review` | Run `scripts/plan-lint.sh` on the plan directory; fix every `FAIL` |

Size budget, in lines, excluding `ledger.md` and `work/`:

| Document | Budget |
| --- | --- |
| `00-overview.md` | 100 plus 3 per item |
| `01-baseline.md` | 150 |
| Work order | 160 |
| Spec brief | 220 |
| Residual | 50 |
| `90-final-verification.md` | 80 |
| Whole plan | 400 plus 150 per item |

The three prototype plans fit the whole-plan budget (465, 1,165 and 1,661 lines for 2, 6 and 13
items); four prototype documents exceed their per-document budget and would print L18 warnings.

## Structural lint

`sh scripts/plan-lint.sh <plan-directory>`, POSIX `sh` with `awk`, `grep`, `sed` and `find`
only. It prints one line per finding, `FAIL <check> <file>: <detail>` or
`WARN <check> <file>: <detail>`, and exits 1 when any `FAIL` was printed, otherwise 0. It reads
only the plan directory and changes nothing. Text inside fenced code blocks is skipped unless a
check says otherwise.

| Check | Fails when |
| --- | --- |
| L01 | `00-overview.md`, `01-baseline.md`, `90-final-verification.md`, `ledger.md` or the `items/` directory is missing |
| L02 | `plan/` holds any other file, or any directory other than `items/` and `work/` |
| L03 | A file in `items/` does not match `W[0-9][0-9]-[a-z0-9]+(-[a-z0-9]+)*.md`, two files share a number, or `W00` appears |
| L04 | The `## ` headings of `00-overview.md`, `01-baseline.md`, `90-final-verification.md` or `ledger.md` differ from the template's list or order |
| L05 | An item's header table lacks `Work type`, `Version distance` or `Needs spec`, or a value is outside the enumeration |
| L06 | An item's `## ` headings differ from its template: residual list for work type `residual`, spec-brief list for needs spec `yes`, work-order list otherwise |
| L07 | A Work items row names no existing item file, an item file has no row or two rows, or the row's work type, version distance or needs spec differs from the item header |
| L08 | A `Requires` value names an item that does not exist, or the requirements form a cycle |
| L09 | A work order's `Steps` or `Verify` section has no numbered step, or a numbered step has no `Expect:` on its own line or on a following line before the next step |
| L10 | A `Steps` section contains "as appropriate", "if needed", "per playbook", "per card" or "TBD", in any case |
| L11 | A line containing `UNVERIFIED:` or `PREDICTED:` lacks "record", "proceed if" or "else stop" within the same paragraph |
| L12 | A ledger Records row has an `End state` outside the enumeration, an `Item` that does not exist, `cleared-by-item` with no item, or `residual` whose item is not work type `residual` |
| L13 | An Owner decisions row has an empty `Default`, a `Proceed on default` other than `yes` or `no`, or a `Kind` other than `default` or `refactor-size`; or an item names a decision ID that has no row |
| L14 | A template token remains outside fenced code and inline code spans: a hint matching `<[a-z][a-z ,.'-]*>` that is not an HTML element name, a doubled opening brace, or an empty `Value` cell in a `Field \| Value` table |
| L15 | A command line, inside or outside a fence, contains `--force` |
| L16 | A work order's PR table has an empty `Branch`, `Base` or `Title`, or its `Definition of done` has no checkbox |
| L17 | `Plan status` is neither `exercised` nor `unexercised`, or an item's `Dry run` value is outside its enumeration |
| L18 (warning) | A document or the whole plan exceeds its size budget |
| L19 | A work order's `Read first` or `Tests` section names a check ID (`C<nn>` or `P<nn>`) that has no row in `01-baseline.md` Checks or Characterisation probes |
| L20 | A residual item's `Disposition` is neither `explained` nor `open`; or it is `explained` while a ledger row it names has `Severity` `critical` or `high` or `Exploited` `yes`, or while its `Exposure evidence` section is empty or starts with `None` |

The enumerations in L05 are the values in the series index under
[Classification](README.md#classification). The script keeps each enumeration in one variable at
its top so [phase 3](03-pattern-cards-and-router.md) can test it against the glossary.

## Rules that move

None. This phase adds files and leaves every existing rule where it is.

## Out of scope

- Routing any process file to the new templates, and deleting any legacy template (phase 2).
- Pattern cards and the glossary (phase 3). The enumerations are stated here and owned by the
  glossary from phase 3.
- The dry-run rule's procedure (phase 6). The `Dry run` field exists from this phase.

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Each of the seven plan templates has exactly the `## ` headings and table header rows written above, in order | `go test -count=1 -run TestPlanTemplateSkeletons ./agent/` |
| AC2 | No plan template contains the words "must", "never" or "always" in any case, and each stays within its byte budget: overview 2,600, baseline 1,800, work order 2,400, spec brief 2,200, residual 900, final verification 1,200, ledger 2,200 | Same test, purity subtest |
| AC3 | `plan-authoring.md` has the eleven sections above in order and is at most 150 lines | `go test -count=1 -run TestPlanAuthoringGuide ./agent/` |
| AC4 | The lint exits 0 with no `FAIL` line on `agent/testdata/plans/example` | `go test -count=1 -run TestPlanLint ./agent/` |
| AC5 | For each check L01 to L17 and L19 the test applies one mutation to a temporary copy of the example, and for L20 one mutation per branch (a `Disposition` outside the enumeration; `explained` with a named ledger row of `Severity` `critical` or `high`; `explained` with a named ledger row of `Exploited` `yes`; `explained` with an empty `Exposure evidence`; `explained` with an `Exposure evidence` that starts with `None`); each time the lint exits 1 with a `FAIL` line naming that check | Same test, one subtest per check, and one per L20 branch |
| AC6 | The example exceeds no budget; a copy with one work order padded past 160 lines prints `WARN L18` and exits 0 | Same test |
| AC7 | The plan-review skill names the lint, the report template and the report path, and the report template has the four sections above | `go test -count=1 -run TestPlanReviewStructure ./agent/` |
| AC8 | `go test ./agent/...` passes at this layer, with only this layer applied to `stage`, and the Markdown check passes | `go test -count=1 ./agent/...` and `go run ./tools/mdlint -all agent/assets` |
| AC9 | No existing asset file other than the plan-review `SKILL.md` changed | `git diff --stat` against the base lists only the files in Scope |
| AC10 | The reader prompt exists, has the seven sheet fields and names no target | `go test -count=1 -run TestReaderPrompt ./agent/` |

## Tests that change in this phase

All in `agent/assets_test.go`. No test is removed or weakened in this phase.

| Test | Change |
| --- | --- |
| `TestPlanTemplateSkeletons` | New. `checkHeadings` per template with the lists above; `checkColumns` for every table whose header is written above; purity and byte-budget subtests |
| `TestPlanAuthoringGuide` | New. Heading list and line count |
| `TestPlanLint` | New. Runs `sh` on the script with the example, then one mutation per failing check (L01 to L17, L19) and one per L20 branch (five) on a `t.TempDir()` copy. Skips with a message when `sh` is unavailable, as the installer tests do |
| `TestPlanReviewStructure` | New. Section heading, the three names, report template headings |
| `TestReaderPrompt` | New. Reads `testdata/plans/reader-prompt.md`: its headings and the seven sheet fields; no sample application name |
| `TestSkillStructure`, `TestSkillReferences` | No edit. Confirm they pass: new backticked paths inside skill files resolve against the file's own skill root, so target paths are written with the full `.zazzles/runs/<run-id>/` prefix. A file of the plan-review skill names a lead-skill file only in the companion form, the `zazzles-dependency-remediation` skill's `scripts/plan-lint.sh`, which the test resolves against the lead skill. A bare backticked lead path fails |
| `agent/install/install_test.go` | No edit. `TestAssetPaths` and `TestManifest` cover the new files, including the `.sh` file; confirm the installer copies a non-Markdown file under a skill folder and record the result in the PR |

## Verification scenarios

- A planner fills the templates for the example and leaves the `Fallbacks` section out of one
  work order: L06 fails and names the file.
- A work order says "update the package as appropriate": L10 fails.
- An item is added under `items/` without an overview row: L07 fails.
- A plan includes `plan/notes.md`: L02 fails; moved to `plan/work/notes.md` it passes.
- A value is marked `UNVERIFIED: the exit status` with no rule: L11 fails.

## Phase check

Run the Go suites, the whole-tree Markdown lint and the lint on the example. No model call.
Router bytes: none; `SKILL.md` of the lead skill is not edited. Record the every-session bytes in
the PR to show they did not move.

## Dependencies

None. Base is `stage`.

## Do not change

- Any file under `L/process/`, `L/playbooks/`, `L/guides/` other than adding
  `plan-authoring.md`, or the three legacy plan templates.
- `L/SKILL.md`. Nothing routes here until phase 2.
- `agent/install/install.sh`, unless it cannot copy the script file; then stop and report.
- Anything under `audit/`, `scan/`, `docs/` or `.zazz/specifications/audit/`.

## Implementation prompt

Implement this specification in the assigned checkout. Start with `TestPlanTemplateSkeletons`
and `TestPlanLint` failing, then add the templates, the example and the script. Write the
example by filling the templates, and run the lint on it before writing the mutation subtests.
Open one draft PR to `stage` with the test output and the lint output on the example.
