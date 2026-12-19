# 350 P · Count shared problems once and sequence all repairs

Part of [issue 350](350-result-columns.md#pr-p--show-the-order-of-repair). The shared contract owns
the files, order of work, comparison rules and [350.26–30](350-result-columns.md#6-acceptance-criteria).
Use this chapter with the [installed workflow](../agent/result-outcomes/01-installed-workflow.md).

## One problem has one home

Count a distinct operation and primary finding type within its assigned home once, using the existing
[problem identity](design.md#3-assigning-homes-and-counting-problems). Keep the existing safe treatment
of records without reliable locations. Never merge by line number, function name, route label or status.

- Count a shared problem **only on its card**. An ingress row lists the linked problem once under
  “Shown elsewhere” with that entry’s own evidence. It contributes zero to the entry’s local outcome
  columns. Keep independent local work on that row. The same principle applies to settings and included
  pages. One card may contain several distinct problems.
- Eligibility is per operation. A lone operation stays local even if another operation in its function
  qualifies for a card. When a later registration moves a problem to a card, remove its former local
  count. Keep the earlier fingerprint as an alias where 07 requires it. Never emit a second SARIF result.
- A registration, a route reached twice and a second selector add no problem. Count the union of entry
  IDs once. A registration-only entry has context and a verification obligation, without its own verdict
  or work ID for the problem. A separate route gap adds one local Review only, without a saved finding.
- Lead with the distinct problem totals across settings, shared code and local entries. Keep the
  [section 0 finding summary](350-result-columns.md#0-capability) under a separate **Evidence records** heading. Never add it to problems.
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
   and impact on the appropriate rows and in text. Keep the three sections and independent user sorting.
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
routes are connected by registration alone, show **1 affected entry · 10 additional routes to verify**.
There are eleven distinct entries behind the card if none overlap. Registration alone cannot supply ten
confirmed exposures or break an impact tie. No arithmetic sum of card reach is a global route count.

## HTML navigation for a shared fix

The layout and labels in this example are proposed for owner review. Keep three parts in the existing standalone HTML. Give settings their own part. Show **Shared code
and middleware** next, then **Routes and other entry points**. Keep the existing **Server / API entries**
and **Browser / client-side** tables in that last part. A server route appears once with its recorded
method, path and source kind. Use an API label only when known. Preserve distinct entries that happen
to have the same path. Show a function, event or page by its recorded identity when there is no route.

Use the [six-column grid](350-result-columns.md#html-layout-and-interaction). Put rank and impact
under the identity in text. Here is the condensed reading order for the ten-route case.

| Link or row | Problems counted here | What the reader can open |
| --- | --- | --- |
| Start here · Repair 1 · `requestLog` · 10 affected routes | Summary link only | First shared problem and the reason it comes first |
| Shared code and middleware · `requestLog` · Repair 1 | 1 Exposed | One problem, source location, evidence by caller and all 10 affected routes |
| Server / API · `GET /orders` · Repair 2 | 2 Vulnerable | Two local problems and **Shown elsewhere · 1 shared problem** |
| Server / API · `GET /invoices` | 0 local problems | **Shown elsewhere · 1 shared problem** |
| Eight other server routes, each on its own row | 0 local problems each | The same link on each row |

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
