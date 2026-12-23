# 350 P · Count shared problems once and sequence all repairs

Part of [issue 350](350-result-columns.md#pr-p--show-the-order-of-repair). The shared contract owns
the files, order of work, comparison rules and [350.26–30](350-result-columns.md#6-acceptance-criteria).
Use this chapter with the [installed workflow](../agent/result-outcomes/01-installed-workflow.md).

## One problem has one home

Count a distinct operation and primary finding type within its assigned home once, using the existing
[problem identity](design.md#3-assigning-homes-and-counting-problems). Keep the existing safe treatment
of records without reliable locations. Never merge by line number, function name, route label or status.

- Count a shared problem **only on its card**. An entry links to each shared finding once under
  **Shared findings** with its own evidence. Only **Entry-specific findings** count in its repair
  columns. Preserve shared Review and other nonrepair links with their own outcome labels outside the finding count. The same principle applies to settings and included
  pages. One card may contain several distinct problems.
- Eligibility is per operation. A lone operation stays local even if another operation in its function
  qualifies for a card. When a later registration moves a problem to a card, remove its former local
  count. Keep the earlier fingerprint as an alias where 07 requires it. Never emit a second SARIF result.
- A registration, a route reached twice and a second selector add no problem. Count the union of entry
  IDs once. A registration-only entry has context and a verification obligation, without its own verdict
  or work ID for the problem. A separate route gap adds one local Review only, without a saved finding.
- Lead with the distinct problem totals across settings, shared code and local entries. Keep the
  [section 0 record summary](350-result-columns.md#0-capability) under a separate **Evidence records** heading. Never add it to problems.
  In a mixed problem show a text indicator for the other top outcome with no additional numeric count.
  A filter for exposure must still find the mixed problem by its members. Show member results on expansion.

## Sequence repairs by impact

**Every repair stays in scope.** P replaces step 05's kind-first order across the report and Agent.
The unit of scheduling is the existing home item, not each record, route link or individual weakness.
Complete every distinct repair within an item and verify every caller. One item may require multiple edits.

1. Assign the highest priority represented in the item. Vulnerable and Exposed tie, followed by Poor
   practice. Review-only items are investigation work. Protected and Not applicable remain context.
2. For each repair item compute `impact_entries` as the distinct union of evidenced entry IDs at the
   item's highest repair priority. Count an entry only once across problems, paths and both top outcomes.
   Count proven setting members for an applicable broad setting, or the owner entry for a local repair.
   For cards use the recorded callers with that priority. Never multiply by the number of findings.
   Exclude lower-priority siblings, registration-only and model-group-only entries, and unrelated callers.
   Count within the recorded scan scope. Keep incomplete coverage visible. Use null for unknown impact
   or items without repair work. Never read null as zero.
3. Sort repairs by priority, then known impact before unknown, then descending `impact_entries`.
   Break remaining ties by setting, card, route, then stable ID. Follow with investigation and context
   by outcome priority, kind and ID. From 07 place route gaps in the investigation tier by entry and
   function ID after ordinary Review items. Links to their routes remain visible. No row is dropped for low rank or unknown reach.
4. Compute one 1-based `repair_rank` over the full report before paging, selection or display filtering.
   The Agent's v2 `repair_order` and ranked `scan-index` lines carry that same rank, `worst` and the
   required nullable integer `impact_entries`. Unranked index lines carry null for both rank and impact.
   Bind it to the full item, independently of how many records a packet shows. Validate type, bounds
   and consistency against the full source when available. Do not add a separate scoring formula to the
   skill. Preserve `entries_active`, `entries_total`, `count_sources`, `entries_by_source` and per-entry
   sources for verification. These can include ties, Review or overlap and cannot substitute for impact.
5. “Start here” links to the first repair and explains the priority, distinct impact and verification
   scope. With no repair, lead with investigation if present. With neither, omit the link. Display rank
   and impact on the appropriate rows and in text. Keep the four sections and independent user sorting.
   State “routes” only when the counted entries are known to be routes. Otherwise say “entries”.
   The installed workflow follows the global rank among selected repairs, keeps other items pending,
   and reports skipped ranks outside the selection without inferring completion.

**Acceptance example.** In a report with only these two repair items, one shared middleware operation
has Exposed evidence on ten distinct routes. One of those routes has two separate local vulnerabilities.
The header reads **3 repair problems · 2 Vulnerable · 1 Exposed**. The card shows **Repair 1 · 1 Exposed ·
10 affected routes**. The local item shows **Repair 2 · 2 Vulnerable · 1 affected route** and separately
links to the shared problem. The simplified record summary has 12 records if each claim has one record
per route. SARIF contains three errors. All twelve work IDs are accounted for exactly once across the
two items of a full selection. Here is the rank projection, omitting unrelated packet fields.

```json
[
  {"kind":"card","repair_rank":1,"worst":"exposed","impact_entries":10,"entries_total":10},
  {"kind":"route","repair_rank":2,"worst":"vulnerable","impact_entries":1,"entries_total":1}
]
```

Repeat with the two top outcomes interchanged. If only one function entry has exposure evidence and ten
routes are connected by registration alone, show **1 affected entry** at that entry: the routes are not
established and in no count ([07](07-middleware-report.md#2-invariants-and-cross-branch-contract)). Registration alone cannot supply ten
confirmed exposures or break an impact tie. No arithmetic sum of card reach is a global route count.

## HTML navigation for a shared fix

Open the [interactive Juice Shop report](mockups/juice-shop-report.html) from the checkout in a browser.
Review it alongside the [published sample](../../../docs/samples/juice-shop/findings.html).
Label the preview **Mockup** once at the top. Keep the sticky white navigation bar, green brand,
project heading, report date, **Previous report** link, five summary tiles, labeled outcome chips
and the **Start here** panel. Navigation counts are section items, independent of the finding totals.
Keep all four sections in one report with no separate examples mode.
Use the header’s white Z on a rounded green square as the browser tab icon. Embed the same SVG
in the standalone HTML as a data URL. Verify the favicon offline with no external requests in 350.24.

Follow the [shared disclosure standard](../../standards/html-reports.md#coverage-and-run-settings).
Place [Coverage & limitations](mockups/juice-shop-report.html#coverage) between the outcome breakdown
and **Start here**. Show the entry scope, static analysis boundary and resolution gaps. Keep
per-entry gaps with their operations. Add **Evidence** to the header and put
[Run settings](mockups/juice-shop-report.html#run-settings) beneath that heading near the footer.
Include recorded project and scanner revisions, analysis scope, decision provider and model,
and fresh or replayed assessment scope. The [sample metadata](../../../docs/samples/juice-shop/metadata.json)
describes the saved run. Keep illustrative records separate from its provenance. **Application
settings** remains a findings section. Evidence adds no findings or entry points.
For 350.24 verify both disclosures in the complete report, including direct links, keyboard
activation, absent settings and preserved filter state. Leave the historical report unchanged.

The mockup counts **43 findings · 40 Vulnerable · 1 Exposed · 2 Poor practice**. The 41 entry-specific
findings include the two vulnerabilities shown in the repair sequence. Add one setting and one shared
exposure. Ten caller links never increase the finding count. The breakdown includes 159 Review,
5 Protected and 5 Not applicable for 212 grouped results. Its 358 evidence records include 347 from
the published sample, one for the setting and ten for the shared exposure. The added data and links
are illustrative. Keep the published sample, production logic and refreshed data independent of them.

Use the [six-column grid](350-result-columns.md#html-layout-and-interaction) in four navigable sections
in this order. **Application settings** and **Shared code and middleware** own their respective
findings. **Server / API entries** and **Browser / client-side** are two views of the entry home.
Keep the three ownership totals. Label an HTTP row with method and path, a browser row with its
component, event or source, and other entries by their recorded identity. Keep distinct IDs separate.

**Findings** covers Vulnerable, Exposed and Poor practice. Review stays separate. On the example
card, **Exposed** is the outcome, **Sensitive Data Exposure** the category and **Sensitive Data
Logging** the finding type. Show the data class, destination, reason, scope and repair guidance.
Never render a secret value. One shared exposure counts once even when ten callers link to it.

### Compare all four sections

Use the [four-section comparison](mockups/section-layouts.html) with the
[HTML report standard](../../standards/html-reports.md). Open it locally with scripts enabled.
It starts on Shared code and middleware in Report cards. Choose a layout and move between sections.
Repeat for all three layouts. In production use the [shared selector](../report-detail-views.md#switching-views)
across the four sections. Only the fixture navigation is specific to the comparison pages.

| Section | Reference | What stays visible or accessible across layouts |
| --- | --- | --- |
| Application settings | `sessionPolicy` | One application-wide Poor practice result with scope and repair. Split view gives this single result the full width. |
| Shared code and middleware | `requestLog` | One Exposed finding, one Review and one Protected result. **View 10 routes** opens the full report filtered to those callers. Only the exposure adds a repair. |
| Server / API | `POST /rest/products/reviews` | Six grouped results, eight evidence records and three gaps. Compare the declaration with the operation location and toggle saved context. |
| Browser / client-side | `AdministrationComponent` | Three results. Preserve the component identity and wrap the long source path without clipping the line number. |

The setting and middleware excerpts and their locations are illustrative. The two additional
middleware outcomes exercise selection. They do not alter the full mockup's 43 findings, 212 groups
or 358 evidence records. The two entry examples reuse the published sample. **Open full mockup**
returns to the corresponding item in the sibling report, which uses rows. Keep all four HTML
files together. Runtime support, including Node.js end of life, stays in
[Dependency Audit](../../../docs/audit/how-it-works.md#runtime-lifecycle).

### Expand individual results

Use the [six-result route](mockups/juice-shop-report.html#entry:v1:ce04ea4e0cfcd65e3dd9e60ded31499c454ea604ea58de0044c3dc924db08074)
as the rows reference for 350.24 and 350.29. Test the same interaction on a browser entry.
[Compare rows, cards and split view](mockups/route-layouts.html) for this route. The
[shared project setting](../report-detail-views.md) sets the opening layout. Readers can switch views offline.
**Report cards** is the default when the target file or key is missing. The following disclosure
behavior describes **Expandable rows**. Apply the same evidence and location rules to all views.

- Keep the entry declaration separate from the observed operation. Every grouped result has its
  own disclosure arrow, status, title and right-aligned repository-relative file and line or line
  range. Wrap the path below the title on narrow screens. Leave all result summaries visible.
- Clicking anywhere in a result summary or pressing Enter or Space toggles only that result.
  Preserve the parent entry, other open rows, filters, order, counts and keyboard focus.
- Show **Observed operation** with the saved excerpt and its numbered lines. Use the recorded
  operation span, including the end line for multiline excerpts. Wrap long code on its own line
  without inventing line numbers. Escape source text, redact sensitive values and label missing
  source or location explicitly. Never borrow a route declaration or a different caller's line.
- In the comparison and the full mockup, four of the six results have **Show surrounding code**.
  On the first result verify line 25 expands to lines 22–28 with 25 highlighted. Toggle back with
  **Show operation only**. Check an entire multiline span and two results without matching context.
- Follow the excerpt with the assessment, input validation and protection at this use. Preserve
  access to the complete evidence. Repeated titles or shared source lines do not merge claims.
- Verify the reference route retains six independent rows, eight evidence records and three gaps.
  Check a multiline span, two simultaneous disclosures, keyboard toggling, narrow width and print.

### Previous report

**Previous report** opens the immediately preceding completed Code Scan report for this same
project and repository. Keep the current report open. In the mockup, **Open original entry** links to the published
sample for comparison. Generated reports show the evidence inline. A new run must never change a historical report’s
predecessor. Use the project history’s run order and recorded predecessor ID. Dates alone can tie.

- **Local** · Keep immutable HTML files with unique names in the same directory for each project
  and repository. Resolve the predecessor once at publication. Use a relative sibling link that
  survives moving the directory. A standalone export without history must omit the link.
- **Enterprise** · Keep the same relationship in project history when reports live in S3. Link to
  the application's project-scoped report route by stable run ID. Resolve access when the user
  opens it. Keep object addresses, credentials and expiring download links out of the saved HTML.
- **Unavailable history** · Omit the link on a first run or when no predecessor is known. If a
  previous run has subsequently expired or is unavailable, explain that on access. Never substitute
  the current run, another repository or an arbitrary older run.
- **Mockup** · The [previous report](mockups/juice-shop-20261203-9d49263ca79a.html) is the unmodified HTML
  from `bec66600`. The published sample’s `metadata.json` identifies that capture as `previous`.
  Both reports are dated December 3. The filename includes a prefix of the previous published JSON
  digest to distinguish these fixtures. Production identity comes from the run history.
- **350.29** · Run `TestPreviousReportLink` and `TestReportWithoutHistory`. With A, B and C in one project, B always opens A, C opens B and A has no link.
  Repeat with two runs on the same day, an interleaved second project, a moved local folder and
  an unavailable predecessor. Exercise enterprise resolution separately when that store is available.
  In P render a link only for a trusted predecessor provided by the publisher. Test with a supplied
  local history fixture and without history. Storage, discovery and history services are outside P.

### Middleware filter walkthrough

For 350.29 use the mockup to check the interaction, then repeat against generated fixtures. P uses
a shared function. Step 07 repeats this with registered middleware.

1. Open `requestLog`. **View 10 routes** takes the reader to the existing Server / API table.
   Use the stable shared problem and entry IDs. The link on a whole card uses the distinct union
   of its affected entries. Exclude entries connected only by registration or model placement.
2. Highlight the filter above the table. Keep the middleware name, finding type, outcome and
   **10 of 179 routes** visible when scrolling. Use a text label and announce changes. Search and
   outcome filters narrow the linked set. Sorting and paging preserve it. Keep the browser table,
   full-report totals, individual findings, ranks and Agent selection unchanged.
3. Each affected entry links back to its shared finding. The entry with two vulnerabilities keeps
   both in its own row. **Start here** links repair 2 directly to `POST /api/Feedbacks` by stable entry ID.
   It wins the global tie among equal-priority local items by ID. Repeat with a different table
   sort, then disable scripts and follow the ten-route roster and both start links by fragment.
   The shared exposure adds no entry-specific count. **Return to middleware**
   opens and focuses the originating card while retaining the route filter. **Clear filter** restores
   the full route inventory. Test no matches, repeat visits, keyboard navigation and narrow screens.
4. For browser callers use the corresponding browser table and count its entries separately.
   Keep evidence links available with scripting disabled. Include the filter context in printed
   selections. The mockup demonstrates the server case. Verify other cases in implementation tests.

- Link each row to the exact problem and that entry’s evidence. Provide a return link from caller to
  entry. Open the target and its enclosing details, reveal filtered targets, move focus on keyboard
  navigation and preserve the return path. Use stable anchors and retain readable labels offline.
- A row with only shared work remains discoverable. Avoid a clean verdict. In a mixed problem show
  that caller’s own status on the link. A registration without evidence uses a separate **To verify**
  list with source and uncertainty. It contributes no linked problem by itself.
- Distinguish **Affected** from **Additional entries to verify**. Deduplicate both lists and remove
  affected entries from the additional list. Preserve every source label and caller’s actual status.
  Lower-priority issues remain visible and actionable when their caller is outside the leading tier.
- In 350.29 test card to route to problem and back with filters, keyboard, no script and print. Show
  enough identity in print to match links by eye. Verify no extra section, repeated owner or added count.

## Discover every repair from the package

P extends `scan-index/v1` with the opt-in kind `route`. The old two-kind request still returns just
cards and settings. Preserve its filters and the existing capture checks. Extend the request enum
and maximum distinct kinds to three. Add the response variant and update the CLI rejection fixture
to use a genuinely unknown kind. In 07 add `gap`, `registration` and `protection` and raise that maximum
to six. Only gaps add ranked work, as investigations.

1. Start from the bound intake with no preselected IDs. Query `kinds: ["card","route","setting"]`,
   including `"gap"` in sorted position from 07. Read all pages of at most 256 lines until `next_cursor`
   is null. Preserve the same binding, pins and selection. Check `lines_total` and unique contiguous
   ranks across the full inventory. A narrower query may legitimately skip ranks. Even with
   `cards_recorded: false`, discover every local item. Never infer the end from the last selected rank.
2. Emit one `route` line per nonempty local item of any entry kind. Use the existing entry ID and
   first local operation location, null `name`, `function_id` and `problems`, and all owned `work_ids`
   in stable record order as for a setting. Give the six local problem counts, record count, types,
   entry kind counts, rank, worst and impact. Total reach is one, active reach follows the local
   outcome. Exclude every record owned by a card, setting or other entry. Omit link-only entries
   from this index kind. They remain in the report and caller roster.
3. For each card exhaust paged `card_ids` packets. A card index sample ID cannot stand for all work.
   For route and setting lines request sorted distinct `work_ids` in batches of at most 256. Use
   one selector per v2 request. Read only the planning fields from locally saved responses. Defer
   loading detailed evidence into the agent context until work on that item. In 07 use `gap_ids`
   for gaps with no work IDs. Honor existing size limits and hold conditions.
4. Merge packet rows by binding, home kind and ID. Union IDs from repeated partial views. Check rank,
   worst and impact against the full index. Reconcile owned work IDs with intake exactly once, including
   nonrepair records. Never promote a context link to an assignment. A duplicate owner, mismatched
   count, unfinished page or missing intake ID leaves the inventory incomplete. Report the gap and
   resume discovery before claiming a complete sequence. A limited capture covers only its declared scope.
5. Keep a private plan with the binding, home, rank, impact, pending work IDs, verification scope and
   reason for any hold. Show the owner the next eligible fix and what remains. Selection controls what
   may be edited. An item-level hold leaves that item pending while unrelated authorized work proceeds.
   Respect capture-wide holds. Resume against the same binding or rediscover on a changed capture.
   Mark completion only after the installed workflow verifies each record and affected caller.

## Validation boundary

- At generation, both writers derive their projections from the full inventory. Check that each
  repair item of known reach has an integer impact from 1 through `entries_active`, bounded by
  `entries_total`. Unknown reach and items without repair use explicit null. Recompute exact counts,
  membership, order and ranks from bound data in parity tests, including plausible but wrong values.
- For saved v2 responses, extend `readSavedPacketV2` to distinguish absent from null. Check the
  present `repair_order` rows for required fields, valid nulls and bounds, ordered unique positive
  ranks and consistent local ownership. Accept legitimate rank gaps in partial packets. Validate index
  lines against their schema and the same bounds in projection tests. A standalone response cannot
  prove omitted memberships or exact whole-report rank. Require a matching bound source for that check.
- Require fresh responses for planning. If an older v2 response lacks the required field, request a
  new projection from its bound capture. Preserve earlier review history and packet v1 behavior.
  Never assign a guessed rank to an old packet or silently treat missing impact as zero.

## Installed acceptance for 350.30

Start with only the installed workflow and a bound package. Run a local-only case, the ten-route
example and a mixed report with 257 ranked homes. Include a high-priority local item before a
lower-priority shared item, another local repair on the final page and one home with over 256 records.
Hold the first item, plan the next eligible repair, interrupt and resume. Show that an unrelated
trailing item stays pending even when a filtered packet omits it. Verify each work ID once, stable
rank across pages and rejection of a stale cursor. Remove one page and require an incomplete inventory.
Repeat on both installed copies and after refresh.

### What P1 tests where

P1 adds no planner command, so its tests follow the installed steps with the installed command line.

| Part | Test |
| --- | --- |
| The installed steps on a bound capture: every index page, the packets of each line, each work ID in one row, a lost response leaves the inventory incomplete, the same binding read again completes it, hold and resume | `TestInstalledRepairInventory` and `TestInstalledImpactOrder` in `agent/install`, on the judged exposure capture (six homes, one index page) |
| Both installed copies say the steps, after the install and after a refresh | The same two tests |
| 258 ranked homes in two pages, a Vulnerable route before a Poor practice card, a repair on the last page, a route of 301 records, the route kind alone with the ranks of the whole report, a second page alone that shows the missing first one, a stale cursor | `TestIndexRouteHomes` in `agent/cli`, the command line that the steps call |
| The ten-route example and a filtered packet that keeps rank 2 | `TestPacketImpactOrder`, `TestImpactPageAndIndex` in `agent/cli` |
| A saved response: partial, older, out of order, with impossible counts or a row below its records | `TestSavedImpactBounds`, `TestSavedRepairRows` in `agent/internal/codescan` |

The installed test with more than one index page waits for the planner command of the later workflow, which reads the pages
itself.
