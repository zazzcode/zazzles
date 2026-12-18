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
three totals. Example · “12 routes · Confirmed 11 · Review 1”. The Review link
from `ANY /reset` lands on its proof, even when the first caller has a different status.

Each card also answers **what to repair first**. A shared function is repaired in one place
and that repair reaches every entry behind it. The card's first line gives the number of
entries and their outcomes, and the cards are ordered by it. Each caller is still checked.

### Review model

Stacked on `report-functions` (02), which holds 01: while 02 is open the pull request targets `report-functions`, it is retargeted to `stage` when 02 lands, and its parity compares with that stacked parent. Only the owner merges. It is the base of the dependent stack. Review the count and navigation changes before freezing any new wire relations.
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
`agent/internal/codescan`. Braces enumerate files. Change the listed paths, their explicitly scoped fixtures and the
unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `R/findings_test.go`, `scan/internal/judge/{sql_components,xss_component_reports}_test.go` | Reconcile affected HTML and text assertions only. Preserve raw JSON, fold, assessment and request checks. |
| M | `A/{shared_code,setting_scope}.go` | Share the operation collector and setting partition. |
| N | `A/{homes,homes_test}.go`, `R/{homes,homes_test}.go` | Typed projection, display and parity checks. |
| M | `R/{review,html,html_types,shared_code,text,findings}.go`, `R/report.html`, `R/report-sort.js` | Replace representative attachment, shared block, navigation and console counts. |
| M | `R/{settings,settings_test}.go` | Key each settings row by its setting problem, re-key `settingUnits` without the saved fold, and order the groups by `repair_rank`. |
| M | `.zazz/architecture/saved-results.md` | The HTML page, the shared code list and the one partition of `settingUnits` as this step builds them. |
| M | `scan/cli/{setting_scope_test,operation_function_test}.go` | Step 01's check of the text's first lines and of the settings markup, and step 02's parity pins: in those pins only the HTML and text digests may change; IDs, statuses, requests and the SARIF digest stay. |
| M | `R/{review,html,shared_code}_test.go`, `R/testdata/shared-code-section.html`, `scan/cli/shared_code_test.go` | Golden section, filters, text and entry paths. |
| M | `docs/scan/{README,glossary,interpreting-results,running-scans}.md` | Explain totals, direct links, filters, status and partial coverage. |

**Excluded** · No saved rule upgrade, middleware inference or change to groupSinks, judgments or evidence. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **An entry of any kind is a caller** (owner decision 12). Count distinct entry IDs and never
  ask for the kind: a route, a route known only by its form, a function entry, an event, a
  resolver. A function entry is a possible way in from outside. In a framework that no reader
  knows, a queue consumer or a resolver appears as exactly that. Leaving it out would hide
  the callers this plan most needs to show. Example · a helper reached by `GET /orders` and by
  the function entry `process` is shared by two entries. The cell “Entries behind it” says
  “2 entries · 1 route · 1 function entry”. Say “routes” only when every caller is a route.
  The cell and the caller list heading (“All 42 routes behind this place”) do not repeat
  “recorded”: the part's line “Recorded callers only: others may exist” says it once. A function
  entry that an answer closed stays on the roster as a quiet caller, like every quiet caller.
  The caller audit reports how many cards exist only because of a function entry.
- **Show the impact first** ([design](design.md#impact-what-to-repair-first)). **One row is
  one place**: a function, or one code line when no function is saved, never a whole file.
  The row of a place counts its problems in Findings, Review and Protected, each problem once
  by its worst outcome among its callers. A problem is one `zazzlesProblem/v1` key: one
  operation (file, start and end byte) and one primary type, with the setting target or the
  owner entry appended as [design 5](design.md#sarif-210) says. The key does not exist in code
  today: this step defines it once, as `analysis.ProblemKey`, and uses it for counting and
  for each problem's `data-problem` attribute. SARIF keeps `zazzlesSinkGroup/v1` and
  `zazzlesOutboundGroup/v1` until 04 writes the new key (03.10). Findings are Confirmed or Poor
  practice, Review the Review family, Protected a problem quiet for every caller. The row then
  shows “Entries behind it”: distinct entries, their kinds when mixed, and “N with an open
  result” when that is fewer. Distinct entries for each outcome stand on each problem line.
  Records are never a column; the top of the page says once how many records the problems
  stand for. Order rows by the card order of `repair_rank` ([05](05-agent-packet.md#4-decisions)):
  entries with an active outcome, then all entries, then worst outcome, then ID. The rows
  start in that order; the part's sort button also offers worst outcome first. The part's
  muted line says “Repair once, check each caller”. There is no separate list. The count
  orders work. It never says that one repair is enough.
- **The settings part in the same order.** It lists its setting groups, one application, one
  scope or one setting problem whose scope is not recorded, in the setting order of `repair_rank`.
  This is the one definition of a setting group, `analysis.SettingGroupKey`
  ([design 2.5](design.md#25-identity-validation-and-compatibility)), which the pin of 04 and the packet of 05 read. Rows
  inside a group follow worst outcome, then file, then byte offset. The three sub-headings of
  01 (App-wide, For this scope, Scope not recorded) become one summary line with the three
  counts; the Reach column names the kind of each row. For a setting group, the entries
  with an active outcome are all its members when the group has an active problem, else 0;
  a group whose reach is not recorded has null counts and stands after the known counts.
  This step builds the order in `R/settings.go`, and 05.10 asserts it.
- **A settings row is a setting problem**: one key of place, primary type and setting
  target. A row that holds several checks at one site names each check as its own detail
  and counts once, by its worst outcome; the status chips keep counting records. Today a row
  is keyed by place, check and reach and joins records only through the saved fold
  (`settingUnits`, `settingKeyOf`), so two cookie checks at one call with different statuses
  would be two rows of one key. This step re-keys `settingUnits` by the problem key and no
  longer reads the fold for it.
- **Kind** is `Function` for a card with a function reference and `Code line` for a card
  without one. No other value in this step. An included file is no kind: it stays with its
  page. [07](07-middleware-report.md#4-decisions) adds `Registered function`, for a card
  with `registered_in`. Which row and item hold a problem follows the one rule of
  [05 section 0](05-agent-packet.md#0-capability). A report written before 02, without
  `functions`, shows one `Code line` row for each shared operation, so `notify()` is two rows,
  and the part says once that functions were not recorded. There is no second way to find a
  function.
- **An entry row counts only the problems whose home it is.** The column “Shown
  elsewhere”, the seventh of the eight in place of “Entries behind it”, counts the distinct problems it reaches whose home is
  elsewhere, each once by its `zazzlesProblem/v1` key: on a card, at an including page or
  in a setting group of the settings part whose members include the entry. Example · an
  entry of an application with four application settings counts those 4. Its body lists
  “Shown elsewhere, reached by this entry”: one line for each place or setting group, such
  as “`notify()` → Outbound Request Safety: Review here · Sensitive Data Logging: Review
  here”, linked to this entry's line in the place's list of callers, which links back, or to
  the setting's row. It counts every outcome, a problem that is Protected for this entry
  included, and each body line gives this entry's own result. Entry rows keep today's order,
  then “Shown elsewhere”. Entries without work are not folded behind a count in this step:
  they stay listed last, and today's two filters keep their defaults. Browser entries follow
  the same rules in their own table and count as callers on cards. A card with mixed callers
  says “5 entries · 3 routes · 2 browser”, and each line of its caller list names the kind.
  When labels repeat, the caller list adds the declaration line.
- **The page takes the look of the owner's mock-up, kept in the lead's record**
  ([design](design.md#first-screen-and-order)). This step brings the cards, the routes and
  the rest of the page to it. The three parts use the header pattern of the entries part:
  heading with count, muted line, sort status line, `grid-head`, and rows as `details.entry`
  on one grid of eight columns. The shared code part's columns are Kind, Place, Location,
  Findings, Review, Protected, Entries behind it, Categories. The settings part keeps the
  columns that [01.7](01-app-wide-settings.md#6-acceptance-criteria) built: Reach, Setting,
  Where, Findings, Review, Protected, Entries behind it, Status. In both entry tables the seventh column is “Shown elsewhere” in
  place of “Entries behind it”, and the first three keep today's names: Source type, Entry,
  Declaration location, and Source type, Component / source, Source location. Heading:
  “Shared code and middleware”. The order is settings, shared code and middleware, then the
  entries part with its two tables, “Server / API entries” and “Browser / client-side”.
  Status chips are tinted pills, route links green monospace, and “Show more” a rounded button. Use the report's base
  variables. Each new color becomes a variable in `:root`. There is one palette. Settings
  already have the look from 01.
- Give every finding occurrence exactly one home before using `grouped_into`. The same home
  is the item of `repair_order`. Use the design's ordered partition and problem key. Count active problems once across outcomes. Show distinct
  entries per outcome and let overlaps be visible. Keep primary type separate from extra labels.
- Index exact spans by file, digest and byte interval. Count distinct entry IDs, even when a
  single operation has several values. Use the quiet-inclusive collector in memory. Retain
  the old output predicate for rule 1. Resolve the two-page exception before function grouping.
  Only a direct file mapping plus a unique second page permits the exception.
- Reuse `BuildReview`'s occurrence queues, `reviewAnchor` and `reviewClaimLinks`. Preserve each
  proof and incoming place target. Remove `buildSharedCodeView` and the old template section.
  The SARIF helpers of `R/shared_code.go` (`sharedPlacesByUse`, `sharedPlaceMessage`,
  `sharedCodeRunProperty`, `sharedCodeSARIFLimit`) stay untouched (03.10).
  Keep shared transfers as notes and wrappers as folded registration facts. Remove the old
  all-wrapper scan in `sharedOtherWrapperEntries`. Index folders and wrapper citations
  once, keeping one addressable roster per folder with each entry's wrappers. Show totals
  and a link for large comparison sets. Test sparse wrappers in `TestHomesOutputs`.
  Remove the first-route placement even if its group spans homes. Render aggregate prose only from
  current members. Label a saved representative summary as original detail. In `TestHomePartition`
  split an old fold across homes and reject stale counts or origins in HTML and text.
- **Each record shows its own; print once, link the rest**, as [design 3](design.md#3-assigning-homes-and-counting-problems)
  asks ("never transfer a representative's explanation to other members"). Within a problem,
  each distinct reason and repair text is printed once and every record links to the reason
  built from its own fields. Origin groups (raw status, check and recorded origin) are lines.
  A line prints once the list items that every record on it has; each record prints its own
  other items. A one-value block of a later record is replaced by "same as the first record
  of its group" only when it is equal. Each excerpt is printed once per card; later uses are
  linked places. The text output compares nothing: every record writes its own values. Two
  tests rebuild every record from the page alone and from the text alone and compare it with
  the saved record. Measured on the free scans: vulnpy +15.7%, dvwa +33.8% (each caller's own
  input facts, which the earlier page folded away), juice-shop +10.2% (03.20).
- Follow design section 4 for sort keys, quiet groups, coverage, language and navigation.
  One list of callers for each card: each entry once, with its outcome for each problem of
  the card it reaches. Use a labelled CSS checkbox after ten links. One target for each card
  and entry; its line names each problem with that entry's outcome and links back. On a
  problem line, name the entries of an outcome group of three or fewer; give larger groups
  as a count. The caller list is a sibling of the row's `details`, not inside it: CSS shows it
  when the row is open or when the list holds the target (`:has(:target)`), so a link to a
  caller lands on a visible line without script.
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
| 03.2 | Example 1, on the judged capture of 2026-12-15 · one `UserPref::getFromCookie()` card at line 36, eleven Confirmed, one Review with its own `needs_evidence`. Two statuses still count as one problem. | `TestHomeMixedStatuses` and Caller audit |
| 03.3 | Example 2, on the judged capture of 2026-12-15 · `notify()` has 70 outbound and 42 logging records, two lines (18 and 40), one list of 42 entries. The free scan of `8be1fb68` gives 44 entries (43 routes, 1 function entry) and 3 problems; the test fixes its own figures. Separate ranges on one line and different functions in one file stay distinct. | `TestHomeFunctionRoster` and Caller audit |
| 03.4 | Example 3, on the judged capture of 2026-12-15 · `dvwaHtmlEcho` line 388 retains 83 records on 25 routes. 67 reflected and 4 stored Confirmed records overlap across 24 routes. Keep nine Poor practice, two Review and one exposure record distinct. Reflected and stored are two problems, two blocks under one line. | `TestHomeOrigins` and Caller audit |
| 03.5 | One including page owns both sets of records with direct access linked. Two including pages, ambiguous or missing dispatch keep a shared card. | `TestHomeDirectPage` |
| 03.6 | Example 6 · 64 `asyncHandler` entries never move their 118 handler rows by wrapper alone. A transfer gives a note. A real shared operation in a wrapper qualifies independently. | `TestHomeRegistrationOnly` and Caller audit |
| 03.7 | Worst link and all totals reconcile with text. Entry and family filters show limits. Zero, old, ambiguous and selected-only cases retain all records with the correct notices. | `TestHomesOutputs`, existing `TestScanConsoleSharedCode` |
| 03.8 | All internal fragments are unique and resolve, including quiet callers, claims, transfers and an eleventh route. Hostile labels render literally. No remote resource or second shared section. | `TestHomeFragments`, existing `TestSharedCodeHostileText` and `TestHTMLSharedCodeGolden` |
| 03.9 | Tasks work with keyboard and screen reader, narrow viewport, script off, print and filters. | Navigation audit |
| 03.10 | Native saved export, bundle and text agree on membership. Rule 1, old groups and SARIF bytes stay stable for the same input. | `TestHomeOutputParity` and existing `TestSharedCodeExportPaths` |
| 03.11 | Two operations in different methods of one service have 20 and 10 distinct callers. Two aliases of one definition share a card. A single-caller line remains local. Unrelated same-named methods remain distinct. | `TestHomeServiceMethods` |
| 03.12 | Distinct caller sets inside one function survive grouping. Disjoint one-entry lines stay local. Duplicate uses from one entry never establish sharing. Identical text at another location stays separate. | `TestHomeFunctionRoster` and Caller audit |
| 03.13 | One route and one function entry at the same operation give a card with “2 entries · 1 route · 1 function entry”. Two routes say “2 routes”. A closed function entry stays on the roster as quiet. No rule reads the entry kind to decide the home. | `TestHomeEntryKinds` and Caller audit |
| 03.14 | Each row states its problem counts by worst outcome and its distinct entries; each problem line states distinct entries for each outcome. Rows follow the stated order on shuffled input, in the shared code part and in the settings part, whose groups follow the setting order of `repair_rank` and whose rows inside a group follow worst outcome, file and offset. The settings part has one summary line in place of 01's three sub-headings. A settings row with two checks of different statuses at one site is one row with two details, counted once by its worst. HTML and text agree. No sentence says that one repair is enough. | `TestHomeImpact` |
| 03.15 | The page matches the look of the owner's mock-up, kept in the lead's record: a page regenerated for the application of that mock-up, viewed next to it, has the same three parts, column header and row layout, status chips and tints, and every new color is a variable in `:root`. Screenshots go in the local record, not in the pull request. | Side-by-side view and `report.html` review |
| 03.16 | In each part the Findings and Review columns sum to the part's figure at the top, and the three figures sum to the total. An entry row counts only its own problems, and “Shown elsewhere” counts each problem whose home is elsewhere once by its `zazzlesProblem/v1` key: on a card, at an including page or in a setting group whose members include the entry; an entry of an application with four application settings shows 4 for them. The settings part, the shared code part and both entry tables have eight columns each, the settings part with the names of 01.7, the seventh “Entries behind it” in the first two and “Shown elsewhere” in the two entry tables. | `TestHomeTotalsAddUp` |
| 03.17 | Fixture with mixed callers: a card with one route and one browser entry says “2 entries · 1 route · 1 browser”, and a card with two browser entries says “2 browser entries”. Each browser row links to its line on the card and back. Two browser entries with the same label are told apart by their declaration line. | `TestHomeEntryKinds` |
| 03.18 | Fixture with a Protected caller on a shared place: one problem with one Confirmed and one Protected caller counts once in Findings and not in Protected, and its problem line shows “Confirmed · 1 route” and “Protected · 1 route”. The caller list gives each caller its own result. A place whose every caller is Protected counts in Protected only and is hidden by “Hide protected”. | `TestHomeProtectedCaller` |
| 03.19 | A problem on a card can have one caller. At `notify()` line 18, Server-Side Request Forgery reached by one function entry stands beside Outbound Request Safety of 43 routes; both problems are on the card, because the home follows the operation, with 44 entries behind it, and not the problem. | `TestHomeFunctionRoster` |
| 03.20 | The pages of the audited applications are measured before and after and recorded, with no cap on rows. Growth over 5% is explained by its cause: origin groups, caller lines, “Shown elsewhere” lines. | Size check, [00 P2](00-performance.md#6-acceptance-criteria) |
| 03.D | From the scan index a reader can explain one shared problem, find the exceptional caller and return without losing its outcome. | [User guide walkthrough](README.md#user-guide-walkthrough) 03 |
| 03.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 03.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 03.** Update the results guide's Shared code, HTML and counts
sections together. Replace “Where each problem is shown” with the one-home rule as 03 builds it and the
`notify()` example: a setting of one mount stays at that route. Check it against 03.2. From the scan index, use 03.2 to explain why 12 callers share one problem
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
example page, on the judged capture of 2026-12-15, reconcile 2 settings, 6 shared problems at
3 sites, 82 local problems and 174 entries against the exact input (the free scan of
`8be1fb68` gives 3 settings, 8 shared problems at 5 places, 122 local problems and 179
entries, 133 in all), listing any difference in historical counting. Never infer
a judged split from an offline open scan or make product logic depend on these numbers.

**Navigation audit.** Serve the private report folder from a local static server on
`localhost`, outside the checkout, since the browser tool does not open a local file outside
the project; the side-by-side view of 03.15 is served the same way. Start from the page with
no previous state. Find the worst problem and
its first line, then `/about.php`, every local and linked effect, and all routes of a function. In the example `/about.php`
has no local work, a Confirmed reflected output at line 388 and a link to two settings.
Never treat the two session-cookie records on that carrier as evidence of its reach.
Verify the total of 90 on the judged example, unknown setting reach despite two carrier records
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

2026-12-17 · Layout recommendation, accepted by the owner for the first implementation · One
row is one place and counts its problems once each by the `zazzlesProblem/v1` key. All three
parts use the eight-column grid of the entries part, with “Entries behind it” and, on entry
rows, “Shown elsewhere”. No separate list of ten. Kinds `Function` and `Code line`. 03.16 to
03.18 test the sums, mixed server and browser callers and a Protected caller.

2026-12-17 · Review pass 4 · Rows follow the card order of `repair_rank`, and the item of a
problem follows the one rule of 05. “Shown elsewhere” is the seventh column of the entry
tables, not a ninth. The cell and the caller list say “2 entries · 1 route · 1 function
entry” without “recorded”, which the part's line says once.

2026-12-17 · Membership decision (decision 19) · The home of a record is its item in
`repair_order`. Kind “Registered function” is for a card with `registered_in`.

2026-12-17 · Review pass 5 and owner request · 03 replaces “Where each problem is shown” with the full rule.

2026-12-17 · Review pass 6 · The guide's rule names a setting of one mount at its route.

2026-12-17 · Review pass 7 · Section 0: 03 is stacked on 02 and retargeted to `stage`
when 02 lands. Section 4: this step orders the settings part by `repair_rank`
(`R/settings.go` is listed, 03.14), the settings part keeps the columns of 01.7, and “Shown
elsewhere” counts setting groups too, each problem once by its key (03.16).

2026-12-17 · Step 03 design check against step 01 and the design of 02 · Section 3 lists
the architecture page, step 01's setting test and step 02's parity pins (only their HTML and
text digests may change). Section 4: this step defines `zazzlesProblem/v1` as
`analysis.ProblemKey`, SARIF keeps its two old keys until 04; a settings row is a setting
problem and `settingUnits` is re-keyed; the settings part lists its groups by `repair_rank`
with rows by worst, file and offset under one summary line, and the active entries of a
setting group are defined; the SARIF helpers of `R/shared_code.go` stay; the caller list is a
sibling of the row's `details`; one reason and repair for each origin group, with sizes
recorded (03.20); today's filters, no fold of empty entries; “Shown elsewhere” counts every
outcome; a report without `functions` shows code-line rows with one notice; the sort button
offers worst first. Decision 12 stands, and the caller audit reports cards that exist only
because of a function entry. 03.19: a problem on a card can have one caller. Example figures
are labelled as from the judged capture of 2026-12-15. The navigation audit serves the
report folder on `localhost`.

2026-12-18 · After four review passes of the 03 build · A record never shows another
record's explanation or evidence (third-pass change of approach): reasons from the record's
own fields, a line's common items printed once, each record its own other items, equality
only for one-value blocks, no comparison in text, and two rebuild tests. Measured sizes
replace the estimate in section 4.

2026-12-18 · Review pass 8 · Section 4 names the setting group as built, one application,
one scope or one setting problem whose scope is not recorded, and points to its one
definition in design 2.5.
