# 03 · Shared cards, route links and totals

Shared code in Code Scan results · B · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-cards` to `stage`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

When eleven callers share one outcome and a twelfth needs review, showing the group
under the first route hides the exception. The reader needs one place to see the whole
problem and a direct path from each route to its own evidence.

### What changes

From one saved report a person can find the worst active problem, follow a route to its
own outcome and return, or inspect all the callers of a function. HTML and text agree on the
three totals. Example · “12 recorded routes · Confirmed 11 · Review 1”. The Review link
from `ANY /reset` lands on its proof, even when the first caller has a different status.

Each card also answers **what to repair first**. A shared function is repaired in one place
and that repair reaches every entry behind it. The card's first line gives the number of
entries and their outcomes, and the cards are ordered by it. Each caller is still checked.

### Review model

Base of the dependent stack after 01 and 02 have landed. Review the count and navigation changes before freezing any new wire relations.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane. Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#1-where-does-each-fact-go).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [01-app-wide-settings](01-app-wide-settings.md#2-invariants-and-cross-branch-contract) and [02-functions](02-functions.md#2-invariants-and-cross-branch-contract)

Read [card JSON](design.md#23-cards-and-included-pages), [homes and counting](design.md#3-assigning-homes-and-counting-problems),
[page requirements](design.md#4-the-report-for-people) and [text](design.md#text).
Use the current [shared places](../scan/remediation-strategies/06-shared-code.md) for existing role semantics.
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
03 owns the pure projection for 04. Read `applications`, `setting_scope`, `functions`,
`function_id`, dispatch, use, finding and invocation records. Keep rule 1, saved JSON, SARIF,
schema, Agent and manifest shape unchanged. Do not persist cards yet.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `R/findings_test.go`, `scan/internal/judge/{sql_components,xss_component_reports}_test.go` | Reconcile affected HTML and text assertions only. Preserve raw JSON, fold, assessment and request checks. |
| M | `A/{shared_code,setting_scope}.go` | Share the operation collector and setting partition. |
| N | `A/{homes,homes_test}.go`, `R/{homes,homes_test}.go` | Typed projection, display and parity checks. |
| M | `R/{review,html,html_types,shared_code,text,findings}.go`, `R/report.html`, `R/report-sort.js` | Replace representative attachment, shared block, navigation and console counts. |
| M | `R/{review,html,shared_code}_test.go`, `R/testdata/shared-code-section.html`, `scan/cli/shared_code_test.go` | Golden section, filters, text and entry paths. |
| M | `docs/scan/{README,glossary,interpreting-results,running-scans}.md` | Explain totals, direct links, filters, status and partial coverage. |

**Excluded** · No saved rule upgrade, middleware inference or change to groupSinks, judgments or evidence. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **An entry of any kind is a caller** (owner decision 12). Count distinct entry IDs and never
  ask for the kind: a route, a route known only by its form, a function entry, an event, a
  resolver. A function entry is a possible way in from outside. In a framework that no reader
  knows, a queue consumer or a resolver appears as exactly that. Leaving it out would hide
  the callers this plan most needs to show. Example · a helper reached by `GET /orders` and by
  the function entry `process` is shared by two entries. The card says “2 recorded entries ·
  1 route · 1 function entry”. Say “routes” only when every caller is a route. A function
  entry that an answer closed stays on the roster as a quiet caller, like every quiet caller.
  The caller audit reports how many cards exist only because of a function entry.
- **Show the impact first** ([design](design.md#impact-what-to-repair-first)). The summary of
  a card starts with distinct entries, their kinds when mixed, and distinct entries for each
  outcome, each entry counted once by its worst outcome on this card. Order cards by worst
  active outcome, then by entries with an active outcome, then by all entries. Head the part
  with “Repair once, check each caller” and the first ten cards in that order, each with a
  link. The count orders work. It never says that one repair is enough.
- **The page takes the mock-up's look** ([design](design.md#first-screen-and-order)). This
  step brings the cards, the routes and the rest of the page to it: the three parts with a
  heading and muted line, cards as white panels with a three-column summary, status chips as
  tinted pills, green monospace route links and a rounded “Show more”. Use the report's base
  variables. Each new color becomes a variable in `:root`. There is one palette. Settings
  already have the look from 01.
- Give every finding occurrence exactly one home before using `grouped_into`. Use the design's
  ordered partition and problem key. Count active problems once across outcomes. Show distinct
  entries per outcome and let overlaps be visible. Keep primary type separate from extra labels.
- Index exact spans by file, digest and byte interval. Count distinct entry IDs, even when a
  single operation has several values. Use the quiet-inclusive collector in memory. Retain
  the old output predicate for rule 1. Resolve the two-page exception before function grouping.
  Only a direct file mapping plus a unique second page permits the exception.
- Reuse `BuildReview`'s occurrence queues, `reviewAnchor` and `reviewClaimLinks`. Preserve each
  proof and incoming place target. Remove `buildSharedCodeView` and the old template section.
  Keep shared transfers as notes and wrappers as folded registration facts. Remove the old
  all-wrapper scan in `sharedOtherWrapperEntries`. Index folders and wrapper citations
  once, keeping one addressable roster per folder with each entry's wrappers. Show totals
  and a link for large comparison sets. Test sparse wrappers in `TestHomesOutputs`.
  Remove the first-route placement even if its group spans homes. Render aggregate prose only from
  current members. Label a saved representative summary as original detail. In `TestHomePartition`
  split an old fold across homes and reject stale counts or origins in HTML and text.
- Follow design section 4 for sort keys, quiet groups, coverage, language and navigation.
  One shared roster per identical ordered set within a card. Use a labelled CSS checkbox
  after ten links. Keep distinct line and outcome targets inside the deduplicated roster. Keep membership targets in document flow outside closed disclosures.
  Use native disclosure for evidence. Ensure each target exposes its problem, caller-specific
  outcome and return link. Keep the first ten usable without any initialization.
- Keep one escaped offline document. Preserve the script hash and content policy. Adapt sorting
  and filtering to the new sections. Use one delegated navigation path. Coalesce a click
  and its hash change. Resolve visible links by target and ancestors without running a
  global filter pass. Reapply filters once only when their state changes. Preserve native history, hash on initial load, focus,
  keyboard access and print. Render all memberships in text, with stable local cross-references.
  Keep the bundle notice on stderr and raw JSON clean.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Report interaction tests and golden only after projection names settle. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
Adapt helper names and test mechanics within scope. Stop for an unresolved decision, missing
reference input, unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, lost or duplicate home or
contract drift. Record the issue. Obtain owner direction and update the affected section and
change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 03.1 | Multiset of home finding IDs equals input, including quiet, mixed, repeated historical IDs, entries without work, missed coordinates and one-entry repetitions. Folds do not transfer outcomes. | `TestHomePartition` |
| 03.2 | Example 1 · one `UserPref::getFromCookie()` card at line 36, eleven Confirmed, one Review with its own `needs_evidence`. Two statuses still count as one problem. | `TestHomeMixedStatuses` and Caller audit |
| 03.3 | Example 2 · `notify()` has 70 outbound and 42 logging records, two lines (18 and 40), one list of 42 entries. Separate ranges on one line and different functions in one file stay distinct. | `TestHomeFunctionRoster` and Caller audit |
| 03.4 | Example 3 · `dvwaHtmlEcho` line 388 retains 83 records on 25 routes. 67 reflected and 4 stored Confirmed records overlap across 24 routes. Keep nine Poor practice, two Review and one exposure record distinct. | `TestHomeOrigins` and Caller audit |
| 03.5 | One including page owns both sets of records with direct access linked. Two including pages, ambiguous or missing dispatch keep a shared card. | `TestHomeDirectPage` |
| 03.6 | Example 6 · 64 `asyncHandler` entries never move their 118 handler rows by wrapper alone. A transfer gives a note. A real shared operation in a wrapper qualifies independently. | `TestHomeRegistrationOnly` and Caller audit |
| 03.7 | Worst link and all totals reconcile with text. Entry and family filters show limits. Zero, old, ambiguous and selected-only cases retain all records with the correct notices. | `TestHomesOutputs`, existing `TestScanConsoleSharedCode` |
| 03.8 | All internal fragments are unique and resolve, including quiet callers, claims, transfers and an eleventh route. Hostile labels render literally. No remote resource or second shared section. | `TestHomeFragments`, existing `TestSharedCodeHostileText` and `TestHTMLSharedCodeGolden` |
| 03.9 | Tasks work with keyboard and screen reader, narrow viewport, script off, print and filters. | Navigation audit |
| 03.10 | Native saved export, bundle and text agree on membership. Rule 1, old groups and SARIF bytes stay stable for the same input. | `TestHomeOutputParity` and existing `TestSharedCodeExportPaths` |
| 03.11 | Two operations in different methods of one service have 20 and 10 distinct callers. Two aliases of one definition share a card. A single-caller line remains local. Unrelated same-named methods remain distinct. | `TestHomeServiceMethods` |
| 03.12 | Distinct caller sets inside one function survive grouping. Disjoint one-entry lines stay local. Duplicate uses from one entry never establish sharing. Identical text at another location stays separate. | `TestHomeFunctionRoster` and Caller audit |
| 03.13 | One route and one function entry at the same operation give a card with “2 recorded entries · 1 route · 1 function entry”. Two routes say “2 recorded routes”. A closed function entry stays on the roster as quiet. No rule reads the entry kind to decide the home. | `TestHomeEntryKinds` and Caller audit |
| 03.14 | Each card states distinct entries and distinct entries for each outcome, each entry once by its worst outcome. Cards and the list of ten follow the stated order on shuffled input. HTML and text agree. No sentence says that one repair is enough. | `TestHomeImpact` |
| 03.15 | The page matches the look of the owner's mock-up, kept in the lead's record: a page regenerated for the application of that mock-up, viewed next to it, has the same three parts, card layout, status chips and tints, and every new color is a variable in `:root`. Screenshots go in the local record, not in the pull request. | Side-by-side view and `report.html` review |
| 03.D | From the scan index a reader can explain one shared problem, find the exceptional caller and return without losing its outcome. | [User guide walkthrough](README.md#user-guide-walkthrough) 03 |
| 03.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 03.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 03.** Update the results guide's Shared code, HTML and counts
sections together. From the scan index, use 03.2 to explain why 12 callers share one problem
and why the Review caller still needs separate attention. Reverse the journey from the route.
Reconcile the glossary and CLI example with actual output. Explain transfer and wrapper notes,
local lines and the limits of a one-route selection. Keep the older SARIF behavior explicit
until 04.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Separate `TestSinkGroups` and `assertComponentReportParity` renderer expectations from
the unchanged JSON fold count. Compare represented member IDs, individual statuses and
evidence per home across changed views. Keep controls on missing digests.

Use `scanSharedCodeFixture`, the small-file driver and synthetic same-span records. Compare
expanded membership sets, never a screenshot alone. Retain the original `TestSharedCodeChangesNothingElse`
checks for unaffected sections. Adjust intentional layout assertions in `TestHTMLSharedCode`,
`TestGroupedCallerNavigation` and `TestReviewSampleCounts` with an explicit reconciliation.
Test mixed statuses, multiple origins, secondary types, anonymous and named sites, local
work in a shared function, two applications and equivalent labels on distinct entries.

In `TestHomeServiceMethods` start from the [service example](design.md#shared-code-across-languages).
Use equivalent recorded relations from the four current language forms. Change the display
names and separators while keeping IDs fixed. Assert identical home assignments, caller sets
and totals across those label changes. Test an unknown holder at two different operations
in the same file. No language-specific case belongs in the home projection.

**Caller audit.** Report for each audited application how many cards exist only because one
caller is a function entry, and how many of those function entries an answer has closed.
The number is information for the owner. It changes no rule. Start with the [02 inventory](02-functions.md#7-test-strategy). Check
the exact recorded entries per operation against each card and the links from routes.
In `TestHomeFunctionRoster` one operation has two uses from A and one from B. Another
in the same function has B and C. Expect one roster of three, two callers per
operation and only B on both. Repeat with A alone on the first operation and C alone
on the second. Expect two local homes, no shared card. Copy the text to a different
file and check that the membership of the original remains identical.

Replay matching reviewed captures where available. Otherwise build the stated
distributions with neutral fixtures and a local stub. Label reconstructed evidence. For the
example page reconcile 2 settings, 6 shared problems at 3 sites, 82 local problems and 174
entries against the exact input, listing any difference in historical counting. Never infer
a judged split from an offline open scan or make product logic depend on these numbers.

**Navigation audit.** Start from the file with no previous state. Find the worst problem and
its first line, then `/about.php`, every local and linked effect, and all routes of a function. In the example `/about.php`
has no local work, a Confirmed reflected output at line 388 and a link to two settings.
Never treat the two session-cookie records on that carrier as evidence of its reach.
Verify the total of 90 on the example, unknown setting reach despite two carrier records
and exact partial counts. Check all 25 distinct callers across overlapping groups, including
quiet outcomes. Test a card with 120 different origin groups for a compact initial view.
Visit caller 11 at both lines of a shared roster and return directly from each status.
Reload both deep links. Repeat with quiet filters, keyboard
alone and a screen reader. Record announced names, focus, Back, task outcomes and browser.
Repeat at 320 CSS pixels and 200% zoom and without script. Inspect print preview for missing
or clipped memberships. Record filter traversals on ten visible jumps (zero full passes),
a hidden jump (at most one) and one filter change (one). Repeat on the large closed page. Check code-only horizontal scrolling and no network requests.

**Use and cost** · Time construction, encoding, open, expansion and return. Count edges,
DOM nodes and roster copies. Avoid full-set comparisons per link and extra source reads. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/analysis ./scan/internal/report ./scan/cli -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Fail the partition and two-page tests on the current representative layout.
2. Extend the 01 partition. Index memberships and compare deterministic output on shuffled input.
3. Switch HTML and text together. Retire the superseded view. Preserve all external targets.
4. Exercise long lists, filters, print and coverage. Record the two audits and lower-layer parity.

**Starting shapes** · `BuildHomes` takes final records and returns typed homes, member indexes,
entry links and counts. A report adapter binds those indexes to evidence and safe fragment IDs. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 03.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 03 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 03 in the assigned sibling checkout at its root on report-cards.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/03-shared-cards.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Serialize overlaps, integrate their evidence and record each phase.
Run 00 before and after. Start with section 8's failing case. Verify every criterion on
the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-16 · Owner guidance · Require a public guide walkthrough in 03.D.

2026-12-16 · Owner guidance · Check overlapping and disjoint callers separately from
definition identity in 03.12.

2026-12-16 · Independent design review · Sections 3, 4 and 7 separate saved fold prose from current totals and require a unique caller roster with distinct return targets.

2026-12-17 · Owner goals of 2026-12-17 · Sections 0, 4, 6 and 7 count an entry of any kind as a
caller and show the impact of each card first, for the order of repair.

2026-12-17 · Owner direction on the look of the page · Section 4 and 03.15: the page takes
the mock-up's look with one palette in `:root`.

2026-12-17 · Review pass 3 · 03.15 names its reference: the owner's mock-up, kept in the
lead's record.
