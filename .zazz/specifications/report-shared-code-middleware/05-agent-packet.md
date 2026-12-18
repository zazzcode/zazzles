# 05 · A compact repair packet with recorded context

Shared code in Code Scan results · A · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-packet` to `report-card-index`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

The report can show two related lines while the repair Agent sees a single task with
pages of repeated peer information. It needs the other callers and their outcomes to
plan the work, while keeping verification separate for each item.

### What changes

A repair session selecting one item sees its own evidence and can locate its function, other
problems, callers, setting scope and recorded access observations. It knows what was omitted
and which work it selected. Two lines can point to the same 42-entry roster. Each caller
still needs its own check. The response is available by explicit v2 request only.

The packet also tells the repair Agent **what to repair first**. Each card, application and
setting group carries the number of entries behind it and their outcomes over the whole
recorded roster, also when the packet lists only some of them.

**A list of what to fix, and a query interface kept and expanded** (owner, 2026-12-17:
“the current remediation framework provides a query interface we want to keep and expand
this”). `repair_order` is the list of what to fix. Each item groups its records by work ID
and is one of three kinds in this step: `setting`, one setting group, ranked first because
one change covers the whole application or group, `card`, a shared place (one repair, then a
check of each caller), or `route`, a route's own problems. [07](07-middleware-report.md#4-decisions)
adds a fourth, `route_gap`, a route that lacks a function its similar routes have.

**The item of a record is its home** (decision 19), here and in
[03](03-shared-cards.md#4-decisions) and [07](07-middleware-report.md#4-decisions):

1. `repair_order`, the page rows, `scan-index`, the packet's `home` and the totals all read
   one function, `home(record)`, of [design section 3](design.md#3-assigning-homes-and-counting-problems).
   No second rule exists beside it.
2. The home is decided by the record's own operation, in this order. A setting record: its
   setting group, or the entry of its single mount, never a card. Every other record: the
   page that owns its included file; else the card of its place, when two or more entries
   stand behind the operation; else its own entry.
3. A registration is a fact about entries, never an owner. The entries behind an operation
   are the distinct entries that reached it (the roster), together with the entries that
   [07](07-middleware-report.md#4-decisions) counts behind the innermost registered
   definition that holds it (ties, and a group chosen by the model after 08). Ties and a
   model group count for the home from rule 4 on; a report with rule 3 has the homes of
   rule 2 and shows its tie counts as facts on the record. Which operations are eligible is
   one definition, in [design 2.5](design.md#25-identity-validation-and-compatibility).
4. A card is always a place: the operation's own function (`card:v1:` of its `function_id`),
   or the one operation when no function is saved. No item is keyed by a registered
   definition, and no card item has unknown counts.
5. Selectors and index lines are queries. They may overlap each other and the items, and
   they never define an item. A `route_gap` holds no work ID and stands outside the partition.

A record has one use, so one operation, one entry, at most one function and at most one
setting scope, and every step reads only these: no work ID can be in two items. A further
case is answered by this rule, never by a new case. Today's query interface stays:
the private `scan-inspect` intake, lookup by Finding ID, Use ID and entry
([navigate and query privately](../../../docs/agent/code-scan-evidence.md#navigate-and-query-privately)),
and packets by `work_ids` or `entry_ids`. This step adds the selector `card_ids` and the
`scan-index` command, which lists cards. [07](07-middleware-report.md#4-decisions) adds
`registration_ids`, `protection_ids`, `gap_ids` and their index lines.

**A protection is never a blanket.** It holds for some attacks and not others. Each record
shows its own saved protection answer for its own claim, and a record has one primary type, so the
answer is per attack. The packet shows each protection line once with the entries it runs
for, and never as the cause. Example · at `orders.js:12` the SQL injection record says “runs
here; this record's judgment for SQL injection: protected”, and the reflected output record
at the same line says “this record's judgment for reflected output: not protected”. Which
line protects a record is not saved today; that is [issue 340](https://github.com/zazzcode/zazzles/issues/340).

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. The installed guidance, selection protocol and response shape must work together.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane. Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#1-where-does-each-fact-go).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [04-saved-cards-and-sarif](04-saved-cards-and-sarif.md#2-invariants-and-cross-branch-contract)
 Read [guidance structure](../../standards/agent-skills.md#progressive-disclosure).
Read [packet example and budgets](design.md#agent-packet), [saved contract](design.md#2-data-contract),
[packet measurements](research-scan-data.md#5-what-does-it-cost), [v1 schema](../../../docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json)
and [selection guide](../../../docs/agent/code-scan-evidence.md#hand-one-item-to-an-implementer).
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
Only the packet protocol and its guidance change. No new saved fields.
**Nothing the Agent does today is removed or narrowed** ([rule 8](README.md#rules-for-every-implementation),
[issue 338](https://github.com/zazzcode/zazzles/issues/338)). On old and new reports these keep
working: the `scan-inspect` intake; lookup by Finding ID, Use ID and entry; packets selected
by `work_ids` or `entry_ids`; packet v1 and its `capture`, nested without `carry_forward` (a packet request with
`carry_forward`, even an empty one, is refused today, in v1 and in v2); `scan-inspect` with `carry_forward`; “Hand one item to an
implementer” and “Keep every affected caller in scope”; planning item by item, by work ID;
binding, comparing, rescan verification and history checkpoints. Planning by card is an
addition to item-by-item planning, not a replacement. Preserve v1 requests,
response, limits and error behavior. Rule 2 supplies cards and included pages. 07 fills the v2
registration fields, null until then. No change to inspection, work selection, comparison,
relocation, verification, capture binding or judgment authority.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change the listed paths, their explicitly scoped fixtures and the
unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `C/{packet,packet_saved,packet_prose}.go` | Dispatch only in `packet.go`; the saved packet reader; in `packet_prose.go` one more member of the second decode, which reads the entry's access (`roles`, `gaps`, `rejects_all`) apart from the intake wire types. `C/wire_*.go`, `C/packet_shared.go` and `C/packet_locations.go` stay byte-equal, so the intake reader accepts exactly what it accepts today. |
| N | `C/{packet_homes,packet_homes_test}.go` | The mirror of 03's home rule over saved relations, the problem key and the order. |
| N | `C/{packet_v2,packet_context,packet_v2_test}.go` | Compact response types, selection and limits. |
| N | `C/{packet_protections,packet_protections_test}.go` | Protection lines once, with their coordinates and `runs`, and each record's own protection answer. |
| N | `C/{packet_index,packet_index_test}.go`, `docs/agent/schema/zazzles.agent.scan-index.v1.schema.json`, `agent/cli/scan_index_test.go` | The `scan-index` command, its pages and cursor, the paging of a large selection, and its closed schema. |
| M | `agent/cli/cli.go` | Dispatch `scan-index` beside `scan-packet`. |
| M | `agent/cli/scan_packet_test.go` | One line: the refused future version `/v2` becomes `/v99`. It is the only edit to an existing Agent test. |
| N | `agent/cli/{scan_packet_v2,review_packet_versions}_test.go`, `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json` | Paired request and response tests and closed schema. |
| M | `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/{SKILL.md,references/shared-code.md,references/sources.md,references/review-log.md}` | Select by version and explain evidence and omissions. |
| N | `agent/install/packet_versions_test.go` | Routing to v2, installed bytes and file-list coverage. |

New assertions go into new test files. No existing test file changes except the one line of
`agent/cli/scan_packet_test.go` ([rule 8](README.md#rules-for-every-implementation)), and the
installed guides keep every sentence that the existing install tests pin.

**Excluded** · No scanner edits, automatic retry with another version, group closure or schema relaxation for v1. No selector beyond `card_ids` in this step. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- `RunPacket` and `readPacketRequest` dispatch on the exact `schema` string. Keep `capture`
  and the existing exclusive sorted distinct `work_ids` or `entry_ids` selector. v2 adds
  `card_ids` as a third exclusive selector (below). Example
  fragment · `{"schema":"zazzles.agent.scan-packet/v2","entry_ids":["e1"]}` plus the same
  complete capture object as v1. Preserve validation order, one to 256 selector IDs and at most 256 selected items, empty work
  cases, holds, safe errors and exit codes. Reject unknown request keys and versions.
- Inherit v1 response and item fields except for the relations below. Keep binding, pins,
  path base, holds, ledgers, unassessed counts, entries without items and answer meanings.
  Use the design fragment as the minimum semantic example. Define closed nested objects.
  Keep evidence and caller details on selected items. Use `entry_id` in place of embedded
  entry and retain its descriptor and registration in the entry table. Project recorded access
  there, including roles, gaps, source labels and `rejects_all`: `rejects_all` is `true` or
  `null`, since the writer omits a false value, and `roles` and `gaps` are arrays or `null`
  when not saved. Decode access apart from the intake wire types (section 3).
  Do not feed these additions into comparison descriptors. A label is data, never instructions.
- Add `home` to each packet. Resolve known settings before membership, then page, card or
  route. `repair_order` groups by this `home` and by nothing else. A record with the home
  kind `unknown` is in the `route` item of its own entry. Include `setting_scope` for settings only. Keep the original carrier, qualifier,
  exact targets and application reference when known. Unknown scope stays explicit.
  Put referenced `applications` and `setting_groups` in response directories once, per
  the design's roster example. Use the saved application ID or a response-local group
  index for distinct effective targets. Include explicit total, omitted and retained
  IDs under the same per-roster and global entry caps. A missing exact group roster
  stays unknown. No reference may point to an omitted entry.
  Without supported membership return the available place facts, null unavailable tables
  and a reason for unknown homes. Never parse a title to infer a function or a chain.
- Replace `shared_places` with the response `places` directory and item `place_ids`. Each
  place keeps role, location and available v1 role details. `members` indexes resolve into
  the unique work-ID ordered response table. Preserve group roles, proof differences, link
  direction and type. Replace embedded `group` and `same_operation` peers with nullable
  roster indexes into `groups` and `sites`, each holding member indexes once. Exclude self
  when reading peers. `linked` contains typed member indexes. Include nullable `function_id` on each selected item and
  card. Supply `functions` once per response. Its rows hold name, location, nullable
  `card_id` and bounded `other_members` indexes with totals and omissions per design.
  Selecting a local line includes its definition even without a card. With a card, include
  the linked card without moving the local line. Keep null distinct from an empty table. Use the same deduplicated origins table for member evidence
  references. Sort directories by ID and lists of indexes ascending.
- **Reserve the registration fields. Do not fix their inner shape here.** The v2 schema has
  three nullable response keys, `registrations`, `objects` and `registration_context`, and a
  nullable `registration_ids` on each entry. In this step the schema allows only `null` for
  them and the writer emits `null`. [07](07-middleware-report.md#4-decisions) defines the
  inner shape from [design 2.4](design.md#24-registered-functions) in the same change as the
  first writer. Reason · the shape is neutral and has no list of framework phases. Its details
  follow the free measurement of 06. A shape fixed now would be fixed before it is measured.
  The installed guide and the binary ship together, so a client of this step never meets a
  value that is not null. Admit the rule 3 notice of [07](07-middleware-report.md#4-decisions)
  from the outset, alongside legacy and future notices. Use the same term for unrecorded facts throughout.
- **Optional keys and values that 07 adds.** The four reserved fields stay as they are. Step
  07 also adds, in the change that first writes them, keys and values that this step does
  not emit: a nullable `registered_in` on a selected item and a card, the `place_kind`
  `registered` on a `card` item that has `registered_in`, the values `ties` and `model` in
  `count_sources` and `entries_by_source`, the item kind `route_gap`, the selector `gap_ids` and protection lines with the source
  `registration`. Both packet readers, the v2 schema check and `ReadSavedPacket`, validate
  them in 07. This step's schema does not carry them and its writer never emits them. The
  installed guide and the binary ship together, so a client of this step never meets them.
- **Carry the impact** ([design](design.md#impact-what-to-repair-first)). Each `cards`,
  `applications` and `setting_groups` row has `entries_total` and an `outcomes` object with
  distinct entries for each outcome over the full recorded roster, keyed by the five outcome
  words of [03](03-shared-cards.md#4-decisions): `confirmed`, `poor_practice`, `review`,
  `protected` and `not_applicable`; raw statuses stay on packets and member rows, each entry counted once by
  its worst outcome there. **One meaning per key:** `entries_total` of a `cards` row is the
  same union as on its `repair_order` item; the roster and tie counts live only in
  `entries_by_source`. The card's `entry_ids` list every entry behind it, and
  `entry_sources` is an object from entry ID to a sorted list of `model`, `roster` and
  `ties`, holding only the entries that are not roster-only, for example
  `{"e7":["ties"],"e9":["roster","ties"]}`; it is `{}` in this step and on any report
  without rule 4; `outcomes` cover the roster
  entries only, because a tied entry has no result of its own, so their sum can be below
  `entries_total`. A mixed roster adds `kinds` with distinct entries for each entry
  kind. Each `cards` row also has `problems` ([design](design.md#agent-packet)): one row for
  each problem, keyed by `zazzlesProblem/v1`, with its counts and work IDs. The counts come
  from the saved report and do not shrink when context is omitted.
  The guide says that the order helps to plan and that every selected item is still
  verified alone.
- **The list of what to fix.** The response has `repair_order`: the referenced items in the
  order of `repair_rank` below. Each row
  has `kind`, `id`, `repair_rank`, `place_kind`, `worst`, `entries_active`, `entries_total`,
  `count_sources`, `entries_by_source`, `entry_id`, `function_id` and `work_ids`, the
  referenced records it groups. `worst` is one of the five outcome words. `repair_rank` is
  the row's place, from 1, in the `repair_order` of the whole report, the same number as on
  its index line: a packet lists only the referenced items, so their place in the whole list
  is not otherwise visible. Routes rank after every card, so a card's rank is the number of
  setting groups plus its row on the page (05.16). There are three
  kinds in this step, and four from 07, which adds `route_gap`:

  | Kind | What it is | `id` | Keys that are null |
  | --- | --- | --- | --- |
  | `setting` | One setting group: the records whose home is settings and that share one effective target, an application or a group of entries. A setting record without a recorded scope is its own item, labelled “scope not recorded”. A single mount stays local, so its record is a route's record | `setting:v1:` and the hash of the group key ([design 2.5](design.md#25-identity-validation-and-compatibility)) | `place_kind`, `entry_id`, `function_id`. Both counts when reach is not recorded |
  | `card` | A shared place. `place_kind` is `shared_function` (a shared function, or the shared operation when no function is recorded), and from 07 `registered` for a card that has `registered_in` | The `card:v1:` ID | `entry_id`. `function_id` when no function is recorded |
  | `route` | The home's owner entry, of any kind, with 1 entry. It also holds the records of an included file that this page owns and records with an unknown home | The entry ID | `place_kind`, `function_id` |
  | `route_gap` | From 07: a route that lacks a function its similar routes have | The `gap:v1:` ID | `place_kind`. `work_ids` is empty |

  `count_sources` is the sorted list of what contributed to the count, a subset of
  `roster`, `ties` and `model`, and `entries_by_source` gives the number from each. For a
  card, `entries_total` is the number of distinct entries in the roster of its operations,
  joined as a set with the entries behind the innermost registered definition of each
  operation from 07. `entries_active` is the distinct roster entries with an active outcome,
  joined with all of those tied entries when the problem they stand behind is active. With
  no registration it is today's roster count. A route and a route gap have `["roster"]`. A
  setting has `["members"]`, the members of its application or group; its `entries_active`
  is all of them when the group has an active problem, else 0, as 03 defines it. Only a
  setting whose reach is not recorded has null counts and an empty list.
  **Each referenced work ID is in exactly one item, by the rule of [section 0](#0-capability).**
  A `route` item with no record left is not written. A registration without a flaw is a
  fact, not an item.

  **`repair_rank`** orders the whole list: by kind (`setting`, `card`, `route`), then by
  entries behind it with an active outcome, descending, then by all entries behind it,
  descending, with null counts (a setting whose reach is not recorded) after known ones,
  then by worst outcome, then by ID. From
  07, a `route_gap` stands right after its route's own item, or after the last card when the
  route has none. The rows of the settings part and of the shared code part follow this
  order by default, as [03](03-shared-cards.md#4-decisions) builds them. The entry tables of the page keep their own default sort, so route
  items follow this key and not the page.
  Example ·
  `{"kind":"card","id":"c1","repair_rank":3,"place_kind":"shared_function","worst":"review","entries_active":42,"entries_total":44,"count_sources":["roster"],"entries_by_source":{"roster":44},"entry_id":null,"function_id":"fn1","work_ids":["w1","w3"]}`.
  The Agent finds what to fix in this list, or through the index below, and selects with
  any selector.
- **Select by card.** A v2 request may carry `card_ids` instead of `work_ids` or
  `entry_ids`, with 1 to 256 sorted distinct IDs. It selects every item of each card and
  returns them with their callers. Validation stops at the first failure and runs in this
  order: steps 1 to 3 on the selector's form, then the capture's own errors as today, then
  steps 4 and 5. Each v2 text keeps its class prefix, as every Agent error does, and names a
  position, never a value from the request:
  1. one selector key only: `invalid_schema: select with exactly one of work_ids, entry_ids or card_ids`;
  2. 1 to 256 IDs: `size_limit: card_ids: give 1 to 256 IDs`;
  3. sorted and distinct: `invalid_schema: card_ids: IDs must be sorted and distinct`;
  4. a report that records no cards for this build (rule 1, no `shared_code`, or a newer
     rule): `invalid_schema: card_ids: this report records no cards for this build`; else
     each ID a saved card of the report: `invalid_schema: card_ids: unknown card at index 3`;
  5. a `cursor`, when present, from this report and this selection:
     `invalid_schema: cursor belongs to another report or selection`.

  The same order and texts, with their own key, hold for the selectors of 07. For
  `work_ids` and `entry_ids` in v2, steps 1 to 4 hold with their own key, then the limit:
  `size_limit: work_ids: the selection holds N items; at most 256 can be selected` (and the
  same for `entry_ids`), today's limit and meaning. A `cursor` with them is rejected:
  `invalid_schema: cursor: only card_ids, registration_ids, protection_ids and gap_ids are
  paged`. v1 keeps its own texts byte for byte. **A selection of more than 256
  items comes in pages**, as the index does: the response holds the first 256 selected items
  in work-ID order and `next_cursor`, and the next request repeats the selector with
  `cursor`. Each page is a complete response with its own context and limits. The cursor is
  bound to the report digest, the selector and the last work ID, and is null on the last
  page.
- **The `scan-index` command.** `scan-index` takes
  `{"schema":"zazzles.agent.scan-index/v1","capture":{…},"kinds":["setting","card"],"cursor":null}` and
  lists cards without item bodies. The kind `setting` lists setting groups the same way. Each line has `id`, `kind`, `path`, `start_line`, `worst`,
  `entries_active` and `entries_total` (null only for a setting whose reach is not
  recorded), `repair_rank`,
  `types`, the sorted distinct primary type IDs of its records (`type_ids[0]`, else the use
  kind: the type of `zazzlesProblem/v1`), `findings`, `review`, `protected` and
  `not_applicable`, its problems by worst outcome as on the page, and `kinds` when the
  callers are mixed. Words such as “judgment for SQL injection” take the saved label of the
  type (`finding_types[].label`); no record saves a family, and the Agent holds no table of
  families. `repair_rank` is the line's place, from 1, in the
  `repair_order` of the whole report, as if every item were selected. In this step every
  index line is an item and has a rank. A page holds at most 256 lines: ranked lines by
  `repair_rank`, then lines without a rank by ID, an order that serves the kinds of 07.
  A `card` line also lists its `problems`:
  `{"key","type","start_line","worst","entries","records","work_id"}`, `work_id` being the
  problem's lowest work ID. Selecting that one work ID returns the card, its problems, its
  callers and their statuses as context, with one item body, so the Agent need not load the
  whole card. On a report that records no cards for this build, `scan-index` answers with
  `cards_recorded: false` and no card line, with the exit of a packet. The index has no
  `route` lines in this step: routes are in the intake by entry and in every packet's
  `repair_order`. `next_cursor` is an opaque token bound to the report digest and the
  last line, or null on the last page. A cursor from another report is rejected: “cursor
  belongs to another report or selection”, with its class prefix. A `setting` line also lists the item's
  `work_ids`; there is no setting selector, and the Agent selects a setting group by those
  work IDs. 07 adds the kinds `registration`, `protection` and `gap`. The index is a query: it selects nothing and holds no work.
- **Protections per claim, never a blanket.** A saved assessment holds one `protection`
  answer for its record and a reason. The saved `protection` is an open string in the
  findings schema. Today the judges write `sufficient`, `insufficient`, `uncertain` and
  `not_applicable`, and on a configuration record `protected` and `vulnerable`
  (`scan/internal/judge/configuration.go`). The assessment names
  no protecting line. So the packet keeps two facts apart, both read from saved fields and
  never computed in Go:
  - **The record's own answer.** Each selected item and each member row has
    `protection_answer`, `answer_source` and `saved_protection`, the saved string verbatim
    or null when none is saved. **The packet never rejects a record for this saved string.**
    One rule maps it: read the assessment status first, then the rows below in order, and
    the first that matches gives the answer.

    | Order | Saved | `protection_answer` | `answer_source` | Words |
    | --- | --- | --- | --- | --- |
    | 1 | Request not run, and status Protected settled by the scanner without a model request | `protects` | `without_model_request` | “… protected, established without a model request” |
    | 2 | Request not run, whatever `protection` it carries (`uncertain`, `not_applicable` or none) | `not_judged` | null | “… not judged” |
    | 3 | Request completed with `sufficient` or `protected` | `protects` | `model` | “this record's judgment for SQL injection: protected” |
    | 4 | Request completed with `insufficient` or `vulnerable` | `does_not_protect` | `model` | “… not protected” |
    | 5 | Request completed with `not_applicable` | `not_applicable` | `model` | “… not applicable” |
    | 6 | Request completed with `uncertain`, with any other string or with none | `not_judged` | `model` | “… not judged” |
    | 7 | Any other assessment status, such as `failed` | `not_judged` | null | “… not judged” |

    A string that a judge adds later reads `not_judged` until this table names it, and
    `saved_protection` carries it. Both packet readers, the v2 schema check and
    `ReadSavedPacket`, accept any string there; they check only that `protection_answer`
    and `answer_source` hold the values of this table. The answer holds for the record's
    own claim. A record has one primary type, so the answer is per attack.

    **Answer and status apart.** Every item and member row also carries today's
    `status_from_assessment`: true when the assessment's `finding_status` equals the
    record's status. When it is false the words say so, for example “the model answered
    protected for this claim; the record's status is Poor practice, set by a scanner rule”.
    Such records exist in the published judged samples (`completed`, `sufficient`, final
    status `poor_practice`). The answer never changes the status, the action or the item's
    place in `repair_order`.
  - **The protection line.** The response has `protections`: each line once,
    `{"id","source","kind","path","sha256","start_byte","end_byte","start_line","label","entries","work_ids"}`.
    `entries` holds `{"entry_id","runs"}` for each referenced entry it concerns, and
    `work_ids` the referenced records of the entries it runs for. A line never claims to be
    the cause.

  | `source` | Saved fact | Span hashed | `runs` for an entry |
  | --- | --- | --- | --- |
  | `access` | A source of the entry's recorded access | The source's saved span and digest | `runs_here` |
  | `registration`, from 07 | A rule 3 row tied to the entry | The row's site span and digest | By the placement table of [07](07-middleware-report.md#4-decisions) |

  In this step the lines are the entry's recorded access sources only; 07 adds the source
  `registration`. The controls recorded on an invocation (`invoked_callable`,
  `branch_precondition` and the like) are control-flow facts, not protections, and the
  packet does not carry them as lines: choosing some control kinds as protections would be a
  list in Go of what protects. A line keeps the saved `kind` verbatim (`access_middleware`,
  `access_rule`, …), and the Agent holds no list of kinds. `runs_here` for an access source
  means “recorded for this entry”, with the entry's `authentication` and `gaps` beside it;
  the Agent never downgrades it from `authentication: unresolved`, which would be a
  judgment in Go.

  `runs` is `runs_here`, `conditional` or `not_established`. It is its own vocabulary and
  does not reuse the values of a placement. The page and the guide say “runs here; this
  record's judgment for SQL injection: protected”, never “this line protects”. Which line
  protects a record, per attack, is deferred to
  [issue 340](https://github.com/zazzcode/zazzles/issues/340). A protection line ID is
  `prot:v1:` and the hash of `["protection",path,sha256,start_byte,end_byte]` from the row
  ([design 2.5](design.md#25-identity-validation-and-compatibility)), so it is stable on
  identical report bytes. Both packet readers, the v2 schema check and `ReadSavedPacket`,
  recompute it from the row and reject a mismatch.
- For `same_operation` cache the first 65 in work-ID order plus selected items. Filter self
  before taking the first 64 for each item, as `packetIndex.sameOperation` does. Keep per-item
  `same_operation_omitted` from the full distinct peer count less the emitted peer count.
  Preserve peer-specific group and link flags by relation. Test the first and last items of
  one 70-member site in the same selection in `TestPacketV2Expand`.
- Plan context before materializing evidence. Selected rows and direct facts have priority.
  Traverse cards then places then other relations in stable ID order. Reuse selected or
  already emitted rows. Apply design caps (128 extra entries and 512 extra memberships
  per function, card or place, 4,096 extra relations and 1,024 extra entries globally). Keep v1's
  evidence and same-operation limits for additional context. Charge a relation only once
  within its roster. Never charge a second time for another reference to that roster.
  Report full distinct totals and omitted counts for each limited list including group
  and link context. Include operation summaries. Set `context_complete` false on any
  omission. Fail atomically on mandatory overflow of the existing reference or byte budget.
- Update `ReadSavedPacket` and `savedItem` for both versions. A v2 item resolves its entry
  from the unique response directory before copying the unchanged review fields. Reject
  missing, conflicting or duplicate references and unknown schema tags. Preserve the order
  requested. Only `packets` supplies reviewable work, even if context includes a work ID.
  Check the [review workflow](../../../agent/assets/remediate/references/review-log.md#requests).
- Route the installed guide to v2 by default for the matching binary. Its v1 sections stay. Document deliberate v1 selection
  for old binaries, partial and unrecorded data, narrower requests and individual verification.
  Access sources describe observations. They cannot establish what a named function does.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Installed guide and installation checks using fixed v2 examples. Return paths, results and risks before integration. |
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
| 05.1 | On a synthetic fixture of the `notify` shape, a selected item shows one named card, lines 18 and 40, each entry once, every membership with its status and only requested work selected. The figures of the judged capture of 2026-12-15 (42 entries, 112 memberships) and of a fresh scan (44 entries, 116 records, 3 problems) belong to the acceptance measurement, not to the test. | `TestPacketV2Function` |
| 05.2 | `allow_url_include=on` is application-wide with qualifier preserved. Two conditional cookies retain distinct effective qualifiers. Single mounts, groups, unknown scope, multiple applications and included pages retain their proper owners. No setting item is fabricated for a filtered-out carrier. | `TestPacketV2Scope` |
| 05.3 | `GET /orders` includes recorded `requireLogin` access source when present. No inferred definition, order or verdict. No-item entries and unavailable access remain distinguishable. | `TestPacketV2Access` |
| 05.4 | Both versions handle legacy, rule 1, rule 2, future and absent data correctly. v1 output and inspection stay byte-stable on pinned input. Each schema rejects the other's envelope and stray keys. | `TestPacketVersions`, existing `TestScanPacketSchema` and `TestScanPacketSharedPlaces` |
| 05.5 | Exact-limit and one-over selection, context and hard resource cases give deterministic valid indexes, totals and notices or one bounded error with no partial response. Codes 0, 2 and 1 retain success, held and error meaning. | `TestPacketV2Limits` |
| 05.6 | Expanded peers, links, caller locations, claims, status, remedies and holds correspond to v1 evidence. Selecting a card member never closes a peer. | `TestPacketV2Expand` |
| 05.7 | Installed guide uses v2 by default for the matching binary and teaches version choice, limits and individual checks; its v1 sections and every pinned sentence stay. | Existing `TestInstallSharedCodeGuidance` and `TestInstallFileList` plus `TestInstalledPacketVersions` |
| 05.8 | Save each packet version. Review check, record and report preserve selected items and entry fields. Reject dangling entries, duplicates and context-only selection. | `TestReviewPacketVersions` and installed review-log journey |
| 05.9 | A selected local line returns its enclosing function and bounded other work with and without a shared card. Caller and home stay unchanged. Legacy, unknown and truncated cases are distinct. | `TestPacketV2LocalFunction` |
| 05.10 | A card with 44 entries, 129 unselected members and a selected member past the cutoff reports `entries_total` 44 and the same outcome counts as the report. `repair_order` follows `repair_rank` on shuffled input, each row carries its `repair_rank` and `worst` is one of the five outcome words, and its setting items equal the order of the setting groups in the settings part, and its card items the order of the rows in the shared code part, as 03 built them (03.14). `entry_sources` is `{}` on every card. The registration keys are `null` and the schema rejects any other value for them. | `TestPacketV2Impact` |
| 05.11 | Two records at one line, SQL injection judged `sufficient` and reflected output judged `insufficient`, have `protection_answer` `protects` and `does_not_protect`; a record judged `uncertain` and one whose request was not run have `not_judged`; a `not_applicable` record has `not_applicable`; a configuration record saved as `protected` has `protects`; a confirmed setting saved as `vulnerable` has `does_not_protect`; an output record that the scanner settled as Protected without a request has `protects` with `answer_source` `without_model_request`; a record whose request was not run and that is saved as `not_applicable` has `not_judged` with a null source; a record whose request failed has `not_judged` with a null source. A record saved with an unknown string, for example `partly`, has `not_judged`, carries `partly` in `saved_protection`, and both readers accept it; on every row `saved_protection` equals the saved string or is null. An access source of their entry is one `protections` row with `runs_here`, its saved `kind`, both work IDs and no answer of its own; no invocation control is a `protections` row. A record judged `sufficient` whose final status is Poor practice, set by a scanner rule, has `protects` with `status_from_assessment` false and the words of that case, and stays in its `repair_order` item. Its `prot:v1:` ID is recomputed from the row by both readers, and a changed byte offset is rejected. No text calls a line the protection or a route protected without the claim. | `TestPacketV2ProtectionPerClaim` |
| 05.12 | `repair_order` has the three kinds of this step, `setting`, `card` and `route`, and their keys with their nulls; the schema of this step rejects `route_gap`. Each referenced work ID is in exactly one item by the rule of section 0: a setting record in its `setting` item, one item per setting group with a `setting:v1:` ID that is equal on identical report bytes, a setting record without a recorded scope in its own item “scope not recorded”, a single-mount setting in the item of its mount's entry and never on a card, also on a place that two entries reach, a record on a card in the card item, an included file's records in the `route` item of its owning page, a record with an unknown home in its own entry's item, and none of them in another item; no item has the place kind `included_file`, an `fn:v1:` ID or null counts except a setting with unrecorded reach; a route left without records has no item. Items follow `repair_rank`: settings, cards, routes, each by active entries, all entries, worst and ID, null counts after known ones. | `TestPacketV2RepairList` |
| 05.13 | `card_ids` selects every item of two cards with their callers. Each validation step fails with its own text, class prefix and position in the stated order: two selectors, 0 and 257 IDs, unsorted, duplicate, then a broken capture with today's error, then a report without cards, an unknown card, a cursor of another report. No text repeats a value of the request. A card of 600 items comes in pages of 256, 256 and 88 items that together select each item once. `work_ids` and `entry_ids` keep their results; an `entry_ids` selection of 257 items fails with its limit text after steps 1 to 4, and a `cursor` with either fails with its text. | `TestPacketV2SelectCards` |
| 05.14 | `scan-index` on 600 cards gives three pages of 256, 256 and 88 lines by `repair_rank` over the whole report, with no item bodies. The sort puts a constructed line without a rank after the ranked lines, by ID. Lines carry `types` and the problem counts by worst outcome. A card line lists its problems, each with one work ID, and selecting that work ID returns one item body with the card as context. A report without cards answers `cards_recorded: false` with no card line. There are no `route` lines. A `setting` line comes before every card line and lists its `work_ids`, and selecting those work IDs returns the group's records. The cursor resumes exactly and is rejected for another report. A setting line whose reach is not recorded shows null counts; no card line has them. | `TestScanIndexPages` |
| 05.15 | The existing Agent tests pass unchanged, except one line of `agent/cli/scan_packet_test.go`, where the refused future version `/v2` becomes `/v99`. Every v1 request gives a byte-identical response before and after on the saved reports used for parity, and intake, lookup, binding, comparison, rescan verification and history checkpoints are unchanged. | Existing `agent/...` suites and `TestPacketNoLoss` |
| 05.16 | On the capture of 04, for each card the `scan-index` line gives the same problem counts, entry counts and rank as the page's row that 04 pinned beside the capture in `page-pin.json` ([04.7](04-saved-cards-and-sarif.md#6-acceptance-criteria)), and each `cards` row lists its `problems` by `zazzlesProblem/v1` key, equal to the SARIF keys pinned there. The pin lists the setting groups in page order too, so a card's rank is the number of setting groups plus its row. The Agent reads only the pin and imports nothing from the scanner. | `TestScanIndexMatchesPage` in `agent/cli/scan_index_test.go` |
| 05.D | A reader can separate packet context from assigned work and find omitted callers in the full result. | [User guide walkthrough](README.md#user-guide-walkthrough) 05 |
| 05.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 05.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 05.** Follow the public Agent guide from a single selected item to a
second caller and back. Compare both packet versions, an omission notice and the per-item
verification instructions. Link back to the scan guide's Shared code section. Check the
Agent guide's paragraph: each work ID is in exactly one repair item, its home, and selectors
and index lines are queries that may overlap. Keep the
installed guidance consistent.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Use the small-application and local-stub pattern from `scan/cli/shared_code_test.go` for
three neutral cases. Produce a paired capture, inspect, select one item then the full entry
set via `sharedPacket`'s pattern. Verify directory conservation after expansion, including
repeated links, a selected member past each cutoff, duplicate labels, an empty selection
result and a held capture. In `TestPacketV2Scope` include two applications, 129 additional
members, one selected member beyond the cutoff and two settings reusing one group.
Expand references and verify reach totals, omitted counts and unchanged selection.
In `TestPacketV2Scope` replay [01's carrier selection](01-app-wide-settings.md#7-test-strategy)
with unrelated work retained on B. Distinguish a scan restricted to B from a full scan
with only B's work requested. Preserve capture scope and item selection. No inferred
setting, new work item or claim about unobserved settings is permitted.
In `TestPacketV2LocalFunction` use the [two-method service](design.md#shared-code-across-languages).
A single-item selection includes same-definition context. Merely sharing the service
never adds the second method's callers. Keep any independently recorded links intact. Repeat with pinned old inputs and compare v1 via `checkSharedResponse`.
Run a separate sample audit on matching evidence for 05.1–05.3 or identify reconstructed
counts. Check hostile and oversized labels, invalid selector ordering, malformed known
indexes, mismatched pins and no stdout leakage. Exercise fresh installed guidance.

**Use and cost** · Compare one and 42 callers, one and 256 selections and a large peer set.
Measure pre-encoding peak memory too. Avoid constructing the v1 peer graph before v2.
Reuse one index over the immutable capture. Record actual bytes saved and residual repetition. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./agent/internal/codescan ./agent/cli ./agent/install -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Pin old responses and fail a v2 selection against the unchanged parser.
2. Decode access for v2 apart from the intake wire types, in the second decode of `packet_prose.go`. Compare descriptor and inspection outputs on identical bytes.
3. Split selection from projection. Build bounded membership indexes before allocating rows.
4. Validate request and response schemas, expansion, cap edges, omissions and hard errors.
5. Update and install the guide. Run the three end-to-end cases and both version lanes.

**Starting shapes** · Reuse `loadCaptureForPacket` and `selectPacketItems`. Branch before
`packetIndex.packet` and `addSharedPlaces` expand peers. Share direct evidence helpers and
the bounded encoding policy in `encodePacket`. Keep the v1 codec isolated. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 05.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 05 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 05 in the assigned sibling checkout at its root on report-packet.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/05-agent-packet.md,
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

2026-12-16 · Owner guidance · Require a public guide walkthrough in 05.D.

2026-12-16 · Correctness recheck · Cover selection at scan time and packet time.

2026-12-16 · Independent design review · Sections 3–7 now cover the saved review reader, bounded setting targets, peer cutoffs and a v2 schema that can accept 06.

2026-12-17 · Owner direction on general detection and repair order · Section 4 reserves the
registration fields as null and no longer fixes a list of framework phases. Sections 0, 4 and 6
carry the impact counts and the repair order.

2026-12-17 · Review pass 2 of the revision · Section 4 names the optional keys that 07 adds
to v2 and says that both packet readers validate them there.

2026-12-17 · Owner direction on the repair list and on protections · Sections 0, 3, 4 and 6:
`repair_order` is the list of what to fix, each item grouping its work IDs, with no new
selector. Protection lines appear once, each with an effect per record read from its saved
judgment. 05.11 and 05.12 test both.

2026-12-17 · Owner correction · The query interface stays and grows: `card_ids` and an index
request of cards, beside the list of what to fix (05.13, 05.14). The earlier sentence “no
query interface” was a misreading and is withdrawn.

2026-12-17 · Review pass 3 · `repair_order` has three kinds, `card` with a `place_kind`,
`route` and `route_gap`, with every key and its nulls; each record is in exactly one item,
card before route. Protections keep two facts apart: each record's own saved protection
answer, and a protection line's `runs` (`runs_here`, `conditional`, `not_established`),
never the line as the cause. Which line protects is deferred to issue 340. The protection
row carries the coordinates of its `prot:v1:` ID. A selection of more than 256 items comes
in pages. The index has its command `scan-index`, a rank over the whole report and an order
for lines without a rank.

2026-12-17 · Layout recommendation · Each `cards` row has `problems` by the
`zazzlesProblem/v1` key, and index lines carry the row's problem counts and kinds. 05.16
checks that the index and the page agree.

2026-12-17 · Lead decision on settings · `repair_order` gains a fourth kind, `setting`, one
item per setting group, ranked first because one change covers the whole application or
group. Each work ID is in exactly one item. The index lists `setting` lines. 05.12 tests it.

2026-12-17 · Review pass 4 · One rule decides the item of every record (section 0): its
setting group, else its saved card, else the innermost registered definition, else its
route. A saved card inside a registered definition keeps its roster counts with the place
kind `registered`. `repair_rank` orders by kind, then active entries, all entries, worst and
ID. A setting item has a `setting:v1:` ID, its index line lists its work IDs, and a setting
without a recorded scope is its own item. The protection answer covers every saved value.
`work_ids` and `entry_ids` keep their limit with a named text and reject a cursor.

2026-12-17 · Membership decision (decision 19, Fable, owner-delegated) · The item of a record
is its home, and nothing else groups work. A registration is a fact about the entries behind
a place, never an owner: the innermost registered definition is no longer a step of the
rule, and no item has an `fn:v1:` ID, null counts or the place kind `included_file`. A card
counts the union of its roster and its ties, with `count_sources` and `entries_by_source`.

2026-12-17 · Review pass 5 · The rule names the single-mount setting: its mount's entry,
never a card. A `cards` row carries the same union in `entries_total` as its item; roster
and tie counts are in `entries_by_source`, and tied entries are in `entry_ids`, marked in
`entry_sources`. A setting counts `["members"]`. Only a setting with unrecorded reach has
null counts, also in the index.

2026-12-17 · Review pass 6 · Ties and a model group count for the home from rule 4 on,
by the one definition of an eligible operation in design 2.5. `entry_sources` has a shape:
`{}` in this step (05.10).

2026-12-17 · Review pass 7 · The packet never rejects a record for its saved protection
string: one rule reads the assessment status first, maps the known values (`vulnerable` is
`does_not_protect`), carries every string in `saved_protection` and reads an unknown one as
`not_judged` (05.11). This step has three kinds; `route_gap` and its place come with 07
(05.12, 07.8). `card_ids` accepts a saved card. 05.16 compares with the page pin of 04.7.
05.10 asserts the order that 03 built. Section 3 admits unlisted files by the file-list rule.

2026-12-17 · Step 03 design check · The active entries of a setting item follow 03's
definition; 05.10 compares with the order of the setting groups.

2026-12-17 · Step 04 design check · 05.16 takes a card's rank from the page pin as the
number of setting groups plus its row.

2026-12-17 · Step 05 design check against steps 01 to 04 · Protection lines are the
entry's access sources only, with `registration` from 07: invocation controls are control
flow, not protections, and a chosen subset of control kinds would be a list in Go. Index
lines carry `types`, not families, and a card line lists its problems with one work ID each.
`worst` and `outcomes` use the five outcome words of 03; each `repair_order` row has its
`repair_rank`. Items and member rows carry `status_from_assessment`, with words for a Poor
practice record that the model answered protected (05.11). Errors keep their class prefix
and name a position; capture errors come between steps 3 and 4; a report without cards has
its own text and `cards_recorded: false`. Access is decoded apart from the intake wire
types, which stay byte-equal; `C/packet_homes.go` is listed; new assertions go into new test
files, and the one changed existing line is `/v2` to `/v99` (05.15). `rejects_all` is true or
null. `carry_forward` belongs to `scan-inspect`, not to a packet request. The unranked line
moves to 07.10. 05.1 uses a synthetic fixture. The installed guide uses v2 by default. The
index has no `route` lines.
