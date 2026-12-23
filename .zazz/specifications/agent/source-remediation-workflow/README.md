# Source remediation workflow and automation

Series index. It specifies the documentation and the small installer change that give owners and agents one
repeatable loop for Code Scan findings, and a guide to running Audit, Scan and Remediation in CI or on a schedule.

## Owner direction, 2026-12-15

- The remediation workflow is an iterative loop. It starts with a full scan to find all entry points and code paths.
  External scans are out of scope for 1.0.0. Then, route by route (or GraphQL resolver), a sub-agent repairs, an
  independent review follows, then fixes, with lead agent oversight.
- Shared functions, middleware and code reached by many routes need high-level visibility and their own strategies. The
  deterministic scanner determines and flags them ([06 Shared code](../../scan/remediation-strategies/06-shared-code.md)):
  operations, functions the input passes through and wrappers in 06a, which is in `stage` (zazzcode/zazzles#225);
  middleware in 06c, after the analyzers save its definition. Until 06c the report, packet and guide say that middleware is not listed and
  that its absence proves nothing.
- After all drafts are merged, a full rescan. A schedule, perhaps weekly, is the team's choice.
- The workflow is documented in Zazzles and stays flexible for a team to adjust in its own repository.
- Only entry kinds the scanner supports.
- Strategies are language neutral; teams record preferences; at most three failed attempts per item, then a log for the
  owner; confidence informs and never decides; draft pull requests, the owner merges.

## Recommended places

| Topic | Place | Kind | Owner |
| --- | --- | --- | --- |
| The loop, the rules nobody can switch off, and the owner's part: install, decide, weekly routine, questions, cost, what goes wrong | `docs/source-remediation-flow.md` | New user page, beside `docs/dependency-remediation-flow.md` | Zazzles |
| Audit, Scan and Remediation in CI and on a schedule | `docs/automation.md` | New user page; tool pages keep flags and exit codes | Zazzles |
| The loop for the lead agent | `agent/assets/remediate/references/workflow.md` | New installed guide, both copies | Zazzles |
| Shared code rules for engineers and leads | `agent/assets/remediate/references/shared-code.md` | New installed guide ([06](../../scan/remediation-strategies/06-shared-code.md)) | Zazzles |
| How this team runs the loop: runs, drafts, people, where the log lives, which CI or cron file holds the schedules | `.zazzles/standards/remediation-workflow.md` | Seeded once, never overwritten once the team edited it, routed in `index.yaml` | The application team |
| How this team writes code: record access, data layer, dependencies and approval, validation, tests, style, compatibility | `.zazzles/standards/project-preferences.md` | Seeded starter of the planned target-preferences slice | The application team |

Nothing else restates the loop. Reasons, and the rejected `.zazzles/workflow/` directory, are in
[01](01-inventory-and-placement.md#2-placement).

## The loop in brief

For status selection, proof and owner reports after issue 350, use the
[result outcomes contract](../result-outcomes/01-installed-workflow.md#4-decisions).

1. Prepare: install or refresh, read the team settings, restore the review log from its named place.
2. Full judged scan in a self-contained full clone at the exact commit; with Audit evidence, the dependency loop first.
3. Map: work list, triage, strategies, shared places from the report; the lead writes the run plan.
4. Shared places first: one engineer per place, its own draft, a check for every caller; reviewed and fixed on its final
   head.
5. Rescan the entries of the shared places on that head.
6. Entry by entry: an engineer repairs one batch, an independent reviewer reviews, the engineer fixes, the lead oversees.
7. A small rescan of the draft's entries; independent verification of every item.
8. The lead writes `REPORT.md` and saves the log and plan to their named place; the owner answers and merges branch by
   branch.
9. Full rescan after the merges, then on the team's schedule.

Details in [02](02-the-loop.md).

## Specifications

| File | Settles |
| --- | --- |
| [01 Inventory and placement](01-inventory-and-placement.md) | What each document says today, gaps, duplicates, contradictions; one home per topic |
| [02 The loop](02-the-loop.md) | Roles, steps, clones and binding, state, stacking, stopping, resuming, supported entry kinds |
| [03 Team settings](03-team-settings.md) | The two team files, each setting, default, allowed values, what it cannot switch off |
| [04 Flow page](04-flow-page.md) | Content of `docs/source-remediation-flow.md`, including the owner's part |
| [05 Automation and comparison](05-automation.md) | Content of `docs/automation.md`, verified flags and exit codes, privacy, what cannot run unattended, comparing scans over time |

## Changes to the lead's proposal

| Proposal | Change | Why |
| --- | --- | --- |
| One user page | Two: the flow page with the owner's part, and the automation page | The owner asked for automation guidance for all three tools; it changes at another rate than the loop |
| 3 "repair shared code first … merge" | The shared draft is reviewed and fixed on its final head; then the rescan runs on that head and caller drafts stack on it. The owner merges branch by branch | An unattended night cannot wait for a merge; stacking on an unreviewed head failed in this repository's own work |
| 2 "map shared code" by the lead | The scanner states shared places ([06](../../scan/remediation-strategies/06-shared-code.md)); the lead decides with the guide | Owner direction after the proposal |
| 6 "small rescan for each draft" | Judged, limited to the draft's entries, with no request limit; evidence, never the judge | Spec 04 D-4 |
| Not adjustable: review, tests, attempt limit, no closing to finish | Adds independent verification and the reach question. The attempt limit is three and no team setting; only the owner's answer adds attempts | Review checks the diff, verification checks behavior; the owner set the limit |
| One team file | Runs and people in `remediation-workflow.md`; how code is written in `project-preferences.md`; schedules in the CI or cron file | Each file has one reader and one kind of content |
| Loop starts with a full scan | With Audit evidence, the dependency loop first | The installed `SKILL.md` already requires it |

## Slices

| Order | Slice | Delivers | Size | Depends on | Tests |
| --- | --- | --- | --- | --- | --- |
| 1 | `docs-automation-guide` | `docs/automation.md` sections 1 to 10 and 13 of [05](05-automation.md); README and `docs/README.md` maintenance sections shortened to a link; `docs/scan/ci.md` and the Audit CI section link it; the documentation-only CI lane runs the guide's tests | 5 pages, three test files, `tools/testselect` and CI | None. **May come before the design test.** It stands alone: no link to unbuilt pages, no review log, its own cost figures | `tools/mdlint`; `TestAutomationGuide*` in `tools/docguard`, `scan/cli` and `audit/cli`; `TestAutomationCoverageCheck` (`scan/cli`); `TestDocLaneTestsMatchTheirFiles`, `TestRunDocumentationLaneRunsToolTests` (`tools/testselect`) |
| 2 | 06a, 06b, 06c | Shared code; 06c adds Express and Next.js middleware | See [06](../../scan/remediation-strategies/06-shared-code.md) | 01, 02 | See 06 |
| 3 | `remediate-workflow-guide` | `references/workflow.md`; `SKILL.md` row; seeded `remediation-workflow.md` and its route; `project-settings.md`; `installing.md` starter list | 8 to 10 files | Design test passed; 04 with the additions below; 06b; target-preferences slice | `TestInstallWorkflowGuidance` (02 §8 rules in both copies; removing one fails); `TestWorkflowStarterLifecycle` (fresh install in empty JavaScript, Python and PHP applications, refresh, verify, rollback, remove; an edited file byte-identical after each; an older index kept and the route asked for) |
| 4 | `docs-source-remediation-flow` | `docs/source-remediation-flow.md`; the remediation section of `docs/automation.md` (05 §11); links in `docs/README.md`, `docs/agent/README.md`, `dependency-remediation-flow.md`, the iterative guide | 6 files, docs only | Slice 3 merged | `tools/mdlint`; link check; `TestDocsWorkflowCommands` (every `remediate` subcommand named is in `remediate --help`); one reviewer follows the owner's part on a fresh synthetic application |

**State on 2026-12-16.** In `stage` (`632dd960`): slice 1 ([PR #232](https://github.com/zazzcode/zazzles/pull/232)), the target-preferences slice ([PR #233](https://github.com/zazzcode/zazzles/pull/233)),
00, 01, 02, 04, 05, 06a and 06b of the [strategy series](../../scan/remediation-strategies/README.md#where-things-stand), and the
removal of the judge limit ([no hard caps](../../scan/no-judge-cap.md)). Not in `stage`: 06c, and slices 3 and 4.

## What spec 04 must add

From the review of this series. 04 is merged without points 1, 3 and 4. Instead of 1, its log has an ID
and records its directory. Before slice 3 starts, decide on these three and check 2 and 5.

1. **Repository identity (B4).** `review init` records the repository identity in the log, and every command refuses a
   log of another repository.
2. **Moving the log (B4).** No new command. The installed guide says: one run per application at a time; before copying
   the log back to its place, compare the stored `head` with the one restored at the start and stop when they differ.
3. **Parent changes (B5).** No new event. One guide sentence: "Merging a parent or resolving a conflict by taking both
   sides unchanged is not an attempt. Any other edit of an item's code needs `start`."
4. **Shared attempts (B6).** `start` and `finish` carry an optional `shared_place` ID. A failed shared attempt counts for
   every item it names. Deciding again after a failure and asking the owner after the third are the lead's work in the
   guide; Go writes no question.
5. **Report (B6).** `REPORT.md` lists shared attempts once, with the items they named.

## Separate product work found here

Listed in [05 §12](05-automation.md#12-missing-abilities-separate-work). None blocks slices 1 to 4. The JavaScript
comparison identity blocks only a promise of a reliable "new since last scan" list
([05 §13](05-automation.md#13-comparing-scans-over-time)).

## Open questions

1. One entry per draft, at most ten items? Default: yes. Writer default.
2. Should a scheduled run open an issue with the review log totals? Default: the docs show it as an optional step the
   team writes, only for private repositories; Zazzles ships no issue writer (issue #152 is the redacted-report work).

## Change log

- 2026-12-15 · Drafted at the owner's request from the lead's proposal. Shared code moved into
  [06](../../scan/remediation-strategies/06-shared-code.md) of the strategy series, built before the design test.
- 2026-12-15 · Updated after the independent review of 06: middleware moved to 06c, guard and output roles dropped.
- 2026-12-15 · Independent review of this series, nine blocking findings. Public-repository privacy; binding needs a full
  clone and a job record; comparison conditions; one durable place for the log; review before stacking and changed
  parents; shared attempts; the attempt limit is no setting; the team files split by reader; Dependabot and concurrency
  per ref. At the lead's decision: two user pages, the owner's part inside the flow page; never force-push a pushed
  branch. The list of additions for 04 is new.
- 2026-12-15 · Second review pass of 06: the role for the function holding an operation removed; this index follows.
- 2026-12-15 · Second review of this series, six small findings: rejected and squash-merged parents, no force-push
  exception, the pull-request example in full, the list for 04 cut to what Go must do, the comparison sentence.
- 2026-12-15 · Owner direction: no hard limits on paid scans, above all in the workflow that remediation teams use. Removed the
  example's limit, the request limits from the team settings and the limit on small rescans. A small rescan is small
  because it covers only the draft's entries.
- 2026-12-15 · Slice 1 implemented on `docs-automation-guide`, based on `stage` (`6b8e4726`). The series moved into the
  repository and this index, 01 and 05 now say what `stage` already holds: 06a merged, no request limit in the scan
  pages, and `--judge-limit` a hidden test parameter. The page's tests are `TestAutomationGuide*` in `tools/docguard`
  (links, workflow shape, shell syntax, secrets), `TestAutomationGuideScanFlags` and `TestAutomationCoverageCheck` in
  `scan/cli` (flags, environment variables, jq paths, the check step on real manifests), and
  `TestAutomationGuideAuditCommands` in `audit/cli` (flags and the status-line filter). The page's `remediate` section
  waits for slice 4, so the tests reject a `remediate` command in its examples until then.
- 2026-12-15 · Review of slice 1. The coverage check fails a scan that judged nothing (no judge, every request over the
  token window, every assessment failed) and treats an unknown skip reason as incomplete. A documentation-only change to
  a page the guide's tests read runs those tests in CI. Comparing two CI runs is limited to totals and reading.
