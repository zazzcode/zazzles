# 07 · Registered functions on cards, routes and in the packet

Shared code in Code Scan results · A and B · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-middleware` to `registrations-candidates`
([06c](06c-judge-candidates.md)), human merge only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Owner decisions

The text below states each decision once, in its place. This list only says who decided and when.

- 2026-12-21 · The deterministic rules keep what the code proves; the decision model settles the
  rest ([the owner's bar](#why-we-need-this)).
- 2026-12-22 · One card per function, for middleware and for shared helpers.
- 2026-12-22 · **The whole middleware block is one card that calls out each weakness in it.** Code in a
  callback inside the block belongs to the block. The same holds for a shared helper, in JavaScript,
  TypeScript, Python and PHP. The user guides say so in the pull request that makes it work.
- 2026-12-22 · **What matters most is that the weakness inside middleware or shared code is found
  for repair. A missing route is not a failure; a wrong route is an error.**
- 2026-12-22 · **“No routes until 08.”** A card gets its entries from direct tracing only. No registration
  gives an entry to a card. Middleware whose routes tracing does not reach is shown with its weakness and
  its function, at its own entry, and its routes are “not established”.
- 2026-12-22 · Route gaps belong to [11](11-route-checks.md), not to this step.
- 2026-12-22 · One product mode: every real run uses the decision model.
- 2026-12-22 · The `runs` value `answers_unmatched_requests` joins `called_inside_handlers`.
- 2026-12-22 · Function entries are members of the entry sets, and a count names the entry kind.
- 2026-12-22 · The importer fact of 06c is shown nowhere here; 08 sends it to the model.
- 2026-12-23 · **No route finder.** “Routes: not established” stays, and no later step gives a card a route from a
  registration. This replaces “No routes until 08”. A perfect list for the function would mislead too, because its weak line
  runs for few of its requests ([how we chose](../../learnings/report-shared-code-middleware/how-we-chose.md)).

### Why we need this

[06](06-middleware.md) saves which functions the application hands to other code and which
entries share a line or an object with them. Nobody sees it yet. A person who plans repairs
needs to see two things at once: this function has a problem inside, and N recorded entries
reach it, or the scan could not establish its routes. A repair that reaches nine routes
comes before a repair in a single route. The weakness is the point: a problem inside a
registered function is shown as a problem in middleware also when no route is known behind it.

In the NestJS development application one function, `publicScope`, removes the security
headers and answers any origin with credentials. It is handed to the server object once. No
route's code calls it, so today its problems sit under one function entry and look like a local
matter. With this step that entry's record says that the function is registered, handed to
the server object, and that its routes are not established. Read by hand, it runs for every
route of the gateway. No saved line links the server object to those routes. Only
[08](08-registration-question.md) can establish them: the model picks the listed group of the
routes in the gateway's folder.

**The owner's bar (2026-12-21, binding).** “Having all routes return Review does not add
value.” The deterministic rules keep only what the code proves; the decision model settles
what the code cannot prove and filters out the noise. For this step that means:

- Beside a route stand only the rows that the code ties to it, by the route's own line or by
  the record of an existing reader (the row's `entry_ids`), and from [08](08-registration-question.md)
  on the rows that a model answer settles for it. That is a fact about a line. It gives the route
  to no card.
- A row tied only by the same object proves that the function is registered on the object,
  not that it runs for each route there: a start callback or a catch-all handler is registered
  the same way. It stands on the object's group, as a count, until an answer of 08 settles it
  ([06 section 4](06-middleware.md#4-decisions), Owner bar).
- Untied and unsettled rows are counts on their object, never lines on a route.
- No row changes a status, and no row gives a finding or a Review.

### What changes

Keep the three ownership groups of [decision 14](README.md#owner-decisions).
The [reporting walkthrough](350-repair-impact.md#middleware-filter-walkthrough) shows the four HTML
sections and the route filter. Middleware shares the code card.

```text
Application settings · Shared code and middleware · Server / API entries · Browser / client-side
```

- **A card is a code item, as a route is.** A function that two or more distinct entries reach
  has one card, never one for each dangerous line. This holds for a registered function
  and for a shared helper. The card lists these entries once. Every problem inside is
  its own item on the card, with its own status, evidence, `zazzlesProblem/v1` key and SARIF
  result, as one route can have both SQL injection and XSS.
- **Problems reached by different entries stand on the same card.** The card lists the union of
  the entries once, and each problem shows its own: “reached by 3 of the 5”.
- **With fewer than two entries that reach its function, a problem stays at its entry**, or in the
  shared code part when it has none. It is still shown as a problem in middleware: Kind
  “Registered function”, with “Routes: not established”. The missing routes are a limit of the
  scan, never a reason to hide or lower the problem.
- **One place to repair.** Whoever repairs the function sees all its weaknesses together, with the
  entries listed once. Each weakness is still tracked on its own: a repair of one does not close
  another.
- **The function is the innermost project function whose body holds the operation, where a callback
  is part of the function around it.** A method is its own function, and so is a function with a
  name of its own. A function without a name is its own function in four cases only
  ([the block of a function](#the-block-of-a-function)), such as the handler of a route. It then
  carries its line label, as its entry does: `function (no name) (server.js:12)`
  ([02](02-functions.md#4-decisions)). Any other one, such as the callback of `.then(…)`, belongs to
  the function around it.

```js
function audit(req, res, next) {                                    // one card: audit()
  if (!req.query.user) return res.status(400).end()
  db.query("SELECT … '" + req.query.user + "'").then(rows => {      // item 1: SQL injection
    exec('logger ' + req.query.user)                                // item 2: command injection
    next()
  })
}
```

- **A helper that a registered function calls is a function like any other.** It has a card when two or
  more entries reach it.
- **A registration gives an entry to no card** ([section 4](#who-gets-the-entries-of-a-registration)).
  A saved row says that a line hands a function over. It does not say which function a request then runs.
- **A registered function without a problem of its own gets no card.** Its facts stand on the
  route records of its proven entries, and as a count on its object's group otherwise.

```text
Shared code and middleware
  Registered function  requireApiToken()  middleware/auth.js:14   0 Vulnerable  0 Exposed  0 Poor practice  2 Review  0 Protected  0 Not applicable   9 routes
    SQL injection     auth.js:21   Review   reached by 9 of the 9
    Command injection auth.js:27   Review   reached by 2 of the 9
    Registered function requireApiToken(), handed to `router` at edge.ts:40. Recorded for 9 routes; whether it runs for them is not established.

Routes
  publicScope() · function entry   apps/gateway/src/edge/edge.ts:62      2 problems · Review
    Registered function publicScope(), handed to `fastify` at edge.ts:109. Routes: not established.
  GET /orders
    Recorded for this route: requireLogin (middleware/auth.js:6), at orders.js:12; whether it runs here is not established.
    Handed to `app`, the object of this route: 9 functions, whether they run here is not established   [Roster]
```

Its problems have their home on that card. They leave the entry row, which shows them
under “Shared findings” for repairs and separate links for other outcomes. The total of the page is unchanged; the split between the shared
code part and the entries part follows the homes. The repair packet carries the same facts in the
fields that [05](05-agent-packet.md#4-decisions) reserved and the keys that this step adds.

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. People
and the Agent get the same wording in one change.

**Before 08** (owner, 2026-12-22). [06c](06c-judge-candidates.md), 07 and
[08](08-registration-question.md) are one lane of stacked pull requests: `registrations-candidates`,
then `report-middleware` on it, then `report-registration-question` on that. This step owns the
cards by tracing, the closed values of a saved `placement` in rule 5 and the words of a registration.
08 asks the model, writes a placement and builds the path from it to a card. The owner merges them in
that order. 07 may land before the paid check of 08; the refresh of the published samples
([352 PR 3](352-current-reports-only.md#pr-3--listed-specified-later)) waits for both.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane.
Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy) and
[saved results](../../architecture/saved-results.md#the-two-readers).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract), as built
(its section 4, the Owner bar and the change log), and [05-agent-packet](05-agent-packet.md#4-decisions).
Read [registered functions](design.md#24-registered-functions), [impact](design.md#impact-what-to-repair-first),
[page requirements](design.md#4-the-report-for-people), [packet](design.md#agent-packet)
and [Remediation guidance structure](../../standards/remediation-skill-authoring.md#progressive-disclosure).

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
**This step writes `shared_code` rule 5.** Rule 5 is rule 4 with one card in
`shared_code.cards` for every eligible function, by the one definition of
[design 2.5](design.md#25-identity-validation-and-compatibility): two or more distinct entries
reach the function, the union over its operations, without the function entries of its own
[block](#the-block-of-a-function). The card holds every
operation of the function's block, also one that a single entry reaches. An operation that no function of
the saved table holds counts for itself, as before. The cards of shared helpers that rule 4
wrote for each operation take the same shape. Rule 5 also adds the `runs` values
`called_inside_handlers` and `answers_unmatched_requests` (a fallback, which answers only requests
that no recorded entry handles) to the closed list of a `placement`
([design 2.4](design.md#24-registered-functions)): both readers and the schema accept them from
the source `model` only, and only [08](08-registration-question.md) writes them.

**Problem keys and finding IDs do not change.** The key of a problem whose operation one entry
reaches keeps that entry as its target, on a card as at the entry; the key of a problem that
several entries reach has no entry in it, as before. A card's ID follows its function definition.

**Included pages.** A function that exactly the two entries of an included page reach (the page
that includes the file and the entry that opens it) is on no card: an operation that both reach
belongs to the page, and one that a single entry reaches stays at that entry. A third entry that
reaches the function puts all of its operations on the card.

**One operation that two or more entries reach has a card in any case**, also when they are the
function entries of one block, as a function and the lambda in it that both reach the line of the
lambda. Its one problem has no entry in its key and so no entry to stay at; without the card it
would split into two problems with new keys.

**A card has the entries that tracing finds, and no others** (owner, 2026-12-22: “No routes until 08”).
They are the entries of its places. No registration row gives one: not a tie by its own line, not a
tie by its object, and no saved placement, of the source `reader` or `model`. So a helper that only a
registered function calls has none of that function's routes either. The function's problems stay at
its own entry when fewer than two entries reach it. None leaves the report.

Every card has the shape of 04 with its `places` rows: `id`, `function_id` and `place_ids`. It saves no
source of its count, since the entries of its places are the only source. `A/homes.go` builds the
cards on the scanner side. Both readers validate them by that definition; the Agent then follows the
saved index. The page, the text, the packet and SARIF all read the same saved cards, so the SARIF
result follows the saved card. The message, key, level and
location of a SARIF result do not change. What changes is `scan.home` and `scan.cardId`, which follow
the card, and the related locations: each operation on a card is one, also when a single entry reaches
it, and says “reached by 1 of the 2 entries that reach its function” where the two counts differ. Moving
a problem to a card leaves the unique total unchanged. A report of
rule 4 has the homes of rule 3, and a build of this step asks for a rescan of it
([design 2.5](design.md#25-identity-validation-and-compatibility)). The v1 packet keeps its closed
shape. A registration gives no status and is never an owner. A tie is never shown as a call. An entry
is never called protected because a function is registered.

**The entries of a registered definition are facts, kept apart.** One view of each definition counts them
for the route records and the packet: the entries of its rows' `entry_ids`, and the further ones on its
objects that the rows' `object_tie` names. Function entries are in neither, since no handler is known for
them, and entries with one name and line count once, as on the page. A count names the kind of its entries:
routes, resolvers, methods, message handlers.

Both readers read the compact saved form of rule 4 as 06 built it: each location is one string,
a `definition` in the site's file leaves out its file, a row saves no ID and each reader derives
`reg:v1:` from it, and the digest of a file comes from `files` or `shared_code.file_digests`
([design 2.4](design.md#24-registered-functions)). This step changes none of that.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change the listed paths, their explicitly scoped fixtures and the
unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `internal/reportversion/{reportversion,reportversion_test}.go` | Raise `SharedCodeRule` to 5, update its pinned message and preserve the scanner alias. |
| N | `A/{registration_view,registration_view_test}.go` | Group rows by definition, join problems by span, count the entries of each fact (section 2) and the outcomes. No presentation text. |
| N | `C/{registration_context,registration_context_test}.go` | The Agent's own grouping, join by span and counts from the saved rule. It cannot import the scanner. |
| M | `C/{card_index,card_index_test,packet_homes,packet_homes_test}.go`, `agent/cli/{packet_report_test,registrations_parity_test}.go` | The Agent's rule of one card per function, and the key of a card problem that one entry reaches. The built report and the pins of the Agent's tests follow the rule. |
| M | `A/{registrations,registrations_test}.go`, `C/{wire_registrations,wire_registrations_test}.go` | Files of 06: the `runs` values `called_inside_handlers` and `answers_unmatched_requests` join the closed list under rule 5 in both validators, from the source `model` only. |
| N | `R/{registrations,registrations_test}.go`, `R/testdata/registrations-cards.html` | Cards of registered functions, the lines on route records and rosters. |
| M | `R/{review,homes,html,html_types,text}.go`, `R/report.html`, `R/report-sort.js` | Cards in the shared code part, route lines, the repair list, links, filters and the text output. |
| M | `A/registration_view.go`, `R/{shared_code,shared_code_test,homes_test,labels_test}.go`, `R/testdata/shared-code-section.html` | Unlisted, for the page: the view gives the rows that it read, so the page reads no second copy; the terminal line counts registered functions instead of “middleware not listed”; the tests of texts that this step replaces; print opens the rosters of the part that the reader opened. |
| M | `docs/agent/code-scan-evidence.md` | Unlisted, for the page: one sentence that the packet does not carry the registered functions, and the table row that said they are not recorded. The packet itself follows. |
| M | `docs/scan/{detection-capabilities,findings-schema}.md`, `docs/scan/how-it-works/{introduction,middleware-and-shared-code}.md`, `scan/cli/registrations_parity_test.go` | Unlisted, for the page: 07.U names the table; the other pages said that no page shows a registration, or promised routes from a later step. The parity test says what its page and text digests now stand for. |
| N | `C/packet_registrations.go`, `agent/cli/scan_packet_v2_registrations_test.go` | The rows, objects, context rows and notes of the packet, and their tests. |
| M | `C/{packet_v2,packet_context,packet_impact,packet_shared,packet_tables,card_index}.go`, `agent/cli/{packet_v2_check,scan_packet_v2}_test.go` | Fill the reserved fields within the limits of 05. `C/packet_saved.go` does not change: it reads the items only. |
| M | `C/{packet_v2,packet_v2_test,packet_context,packet_impact,packet_protections,packet_registrations}.go`, `agent/cli/{packet_v2_check,scan_packet_v2}_test.go`, `agent/cli/scan_packet_v2_selectors_test.go` (N) | The selectors `registration_ids` and `protection_ids` (07.9), in a pull request of their own. |
| M | `A/{registration_view,registration_view_test}.go`, `C/{registration_context,registration_context_test}.go`, `scan/cli/registration_view_test.go`, `scan/cli/testdata/registrations/view.json`, `R/registrations_test.go` | Both views count what the page says, and the page is held to the same corpus. |
| M | `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json` | One more fixed sentence of `shared_code_notes`: several entries reach the function, not each operation in it. The shape stays. |
| M | `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json` | The inner shape of the four reserved fields, and the optional keys and values that 05 names for this step: `registered_in` and the `place_kind` `registered`. `registrations_omitted` is new. |
| M | `A/{homes,homes_test}.go`, `A/{saved,saved_wire,shared_code_check,saved_schema_test}.go`, `C/{shared_code,wire_shape_test}.go`, `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `.zazz/architecture/saved-results.md`, `R/{sarif,sarif_test}.go` | Rule 5: a saved card for every eligible function, and the two `runs` values; both readers validate them; the architecture page lists rule 5 and both readers; SARIF follows the saved cards (section 2). |
| M | `scan/internal/parse/{operation_function,operation_function_test,registrations}.go`, `A/{functions,functions_test,function_entries}.go`, `scan/internal/{langjs,langpy,langphp}/{operation_function,operation_function_test}.go`, `scan/cli/operation_function_test.go`, `C/wire_functions.go`, `docs/scan/php-support.md` | Files of 02 and 06: a function without a name gets its row in `functions`, since one card per function is not true for `app.use((req, res, next) => { … })` without it ([02](02-functions.md#4-decisions)). A row says which function is directly around a callback, and which one returns a function (`parent_id`, `returned`), from which both readers read the block (section 4). The name of a registered inline function stays null. |
| M | `C/{functions_readers_test,wire_native,packet_context,packet_v2_test,card_index}.go`, `A/functions_readers_test.go`, `scan/cli/testdata/operation-function/` | The two members in both readers and in the corpus that both read; the packet row of a callback names the card of its block. |
| M | `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/{shared-code,sources}.md`, `agent/install/shared_code_guide_test.go` | What a registration means for a repair and its order. |
| M | `docs/scan/{README,glossary,interpreting-results,running-scans,nextjs-support}.md` | Registered functions on cards and routes, their words and their limits. The rule of the card (one for each function, each weakness its own item, 07.16) goes into the glossary and “Where each problem is shown” with the pull request that builds it; the rest follows with the page. |
| M | `scan/cli/{shared_code_test,registrations_test,registrations_capture_test}.go`, `scan/cli/registration_view_test.go` (N), `scan/cli/testdata/registrations/` | End-to-end journeys on the fixtures of 06, the fixtures `readers/functions`, `readers/inline`, `readers/blocks` and `readers/handed` of one card per function, with and without a name, with callbacks and for functions that only a registration connects to routes, and the corpora that both readers read. |
| M | The pinned captures, page, text, SARIF and packet pins under `scan/cli/testdata`, `R/testdata` and `agent/cli/testdata` | Regenerated with their owning command where a card moves; the run log explains each group. |

**Excluded** · No adapter edit, no change to the collection or the rows of 06, none to that of 02 beyond the row of a function without a name and the function around it, no saved field
beyond rule 5 and these two members, no model request, no SARIF result
for a registration, no status, no route gap and no comparison of routes that gives one
([11](11-route-checks.md) owns it), no new styling: the cards and route lines use the look that
[03](03-shared-cards.md#4-decisions) gives the page. No unrelated cleanup or refresh of published samples.
The asking and writing of a model `placement`, and any path from a registration to a card, is
[08](08-registration-question.md); this step accepts every placement that rule 5 admits, tested on
reports written by hand.

## 4. Decisions

- **Three homes across four sections.** Settings, shared code and entries own results.
  Separate Server / API and browser sections display the entry home. Keep middleware under shared code
  ([decisions 14 and 21](README.md#owner-decisions)). The saved rule, the packet keys, the counts and
  `repair_order` do not depend on the page layout. Only this page layout follows from the
  decision.
- **Where a protection goes.** Every problem keeps one home.
  - A flaw inside a middleware or protection, such as a check that can be bypassed, is a
    problem inside a registered function. It stands on the card of the function when two or more
    entries reach it, else at its entry: repair it once, then check each route.
  - A function that runs for a route is a fact on the route's record: “Recorded for this
    route”, “not established” or “inside a branch or loop”. It never makes a result Protected by itself.
    The model judges, for the operation, whether the code it reads covers the claim.
  - No comparison of routes stands here: which routes lack a function that others have is the
    question of [11](11-route-checks.md). No rule names a framework.
  The packet carries the same facts in `registrations` and `objects`. No new field is needed.
- **What a route record lists** (the owner's bar, decision D-B of the 06 revision). A route
  record names a registered function only by these rows:
  - **Its proven rows.** Each row whose `entry_ids` hold the route: “Recorded for this route:
    `requireLogin`”, with the run state of the placement table below. The row does not tell a call
    from a mark or a base class, so the words do not either.
  - **Its settled rows, from 08 on.** Each row whose model answer settles the route, with the words
    of the answer and “(model answer)”.
  - **One count line for each object of the route.** The rows tied to the route only by the
    same object, without a settling answer, are counted, not listed: “Handed to `app`, the
    object of this route: 9 functions, whether they run here is not established”, with a link
    to the object's roster, which lists each such row once.
  - **Nothing else.** A function without a recorded route is never on a route record: it stands
    on the folded list when it has a problem inside, and in one count when it has none. The
    scan-wide counts `untied_left_out` and `untied_without_object` stand once in that part, as one sum.
  - **Nothing on a function entry.** The scan knows no handler for it, so no function can be said to
    run before it.

  The run state of a proven row is never left out. When the row's `runs` for the route is
  `not_established`, for example a row with the limit `conditional` and no placement, or a
  reader's placement with `runs` `cannot_tell` (`if (flag) { app.use(requireLogin) }`, which
  the existing reader records for the routes after it), the route says “whether it runs here is not
  established”, followed by “The line is inside a branch or loop” when the row has that limit.
- **One view for each registered definition.** Group the saved rows by definition. An inline
  function is its own definition. The view holds its lines, the counts of its entries as facts and
  the problems inside.
- **Find the problems inside by position.** A use belongs to a registered definition when
  its sink lies inside the definition's span in the same file and digest. This covers a
  function, a class with all its methods and an inline function with one rule. It needs no
  name. It says where a problem is, for `registered_in` and the Kind “Registered function”; it does
  not say that an entry reaches that code (section 2). The span of a definition comes from the saved location string; a definition in the site's
  file takes the site's file and digest.
- **One card per function, by the one rule of section 2.** Two or more distinct entries that reach the
  function put every problem inside it on its card; the status of a problem plays no part. The row
  is the card of the function (`card:v1:`), with Kind “Registered function” when the card has
  `registered_in`. Its count is the union of the entries that reach the function.
  - **Each problem is an item of the card**, with its status, evidence, key and SARIF result, and
    the entries that reach it when they are not all of them: “reached by 3 of the 5”.
  - **The list of entries** is headed “All N entries that reach this function”. It holds each entry
    once with its outcomes, and no entry of a registration.
- <a id="the-block-of-a-function"></a>**The block of a function.** A block is a function with the
  callbacks written in it. A function with a name is its own block, a method too. A function without a
  name is its own block when one of these holds, and otherwise part of the function directly around
  it, step by step outward:

  | Its own block when | Example |
  | --- | --- |
  | (a) it is the callable of a recorded entry that is no function entry | The handler of `app.get("/me", (req, res) => { … })` |
  | (b) it is the definition of a row that ties it to entries: `entry_ids` is not empty, `object_tie` is not `none`, or a model placement says before or after the handler | Each of two functions in `app.use((req, res, next) => { … })`, also inside one `setup()` |
  | (c) a function returns it | The middleware that `limiter("search")` gives |
  | (d) no function is around it | A `process.on("message", …)` callback of the file |

  Neither a function entry of its own nor a row without a tie makes a callback a block: a scan
  gives both to the callback that a driver takes. The function entries of a block, those of its
  callbacks included, are no callers of it and never count toward “two or more”. A row decides here only
  which code is one function. It gives the function no entry.
  - **Both readers decide it from saved facts.** A row of `functions` keeps the callback, and a use
    names it, so `function_id` stays the innermost callable. `parent_id` names the function directly
    around a callback, or the one that returns a function, and `returned` says the second
    ([02](02-functions.md#4-decisions)). The rest are the entries, dispatch bindings and rows of the
    report. Both readers refuse a card of another block, a `parent_id` that names no row, itself, a
    row beside it or one that does not hold it, one that skips a smaller row, one of a function with a
    name that is not returned, and a row that nothing names.
  - **LIMIT: a callback handed to an object without a recorded route**, such as a queue
    (`bus.subscribe("paid", (m) => { … })`) inside a setup function, belongs to the setup function.
    The line proves no entry, and the counting rule makes no card from it alone.
  - **NO, LIMIT: a callback handed to an object with recorded routes.** In
    `bus.after_response(lambda res: …)` inside a middleware `audit`, the object ties the callback by rule
    (b), so it has a card of its own beside the card of `audit`. The same rule keeps two `app.use(…)`
    functions of one `setup()` apart, and no list of method names tells the two forms apart. Each problem
    is shown once, and none is lost.
- <a id="who-gets-the-entries-of-a-registration"></a>**Who gets the entries of a registration.** No card, in
  both readers: not that of the function handed over, of a function that a call or a mark returns, of a helper
  or of a method. A saved row does not say which function a request runs. The fixture `readers/handed` has a
  place for each form.
- **Fewer than two entries that reach the function: a problem in middleware all the same.** The
  problem stays with the record of the entry that reaches it, or in the shared code part when it
  has none, and its item is the entry's `route` item. It says Kind “Registered function”, its
  status as any other problem, and what is known: “Registered function `publicScope()`, handed to
  `fastify`. Routes: not established.” With a tie by the same object alone: “Registered function
  `serveClient()`, handed to `app`, which holds 154 recorded routes; whether it runs for them is not
  established.” Unknown reach is a limit, not zero, and never lowers the problem. A route that is
  named and is wrong is an error; a route that is missing is not.
- **No card for a registered function without a problem inside.** Its facts stand on the
  route records, as listed above: a proven or settled row by name, the rest as the count line
  of its object, with a link to the roster. Never copy the whole list of an object under each entry.
- **Say honestly what is known of a registration.** Use these words and no others. None of them is a count
  of a card. The rows of a model answer come with 08.

  | What is known | Wording |
  | --- | --- |
  | Once above the list, for all of it | “These are facts about lines. Whether a function runs for a route is not established, unless its line says so, and no line says that a function protects something. The scan can miss lines, functions and routes. Where no problem is named, none is recorded inside.” |
  | Tie by own lines or by a reader's record (`entry_ids`), at the function | “Recorded for N routes; whether it runs for them is not established” |
  | Tie by the same object, no settling answer | “handed to `bus` at file:line” (below its object only “at file:line”). “N routes are recorded on `bus`; whether it runs for them is not established” |
  | No tie | “Routes: not established” at its problem; on the list “Without a recorded route, with a problem inside · N functions”, or, without a problem, only in the count “Further functions without a recorded route and without a recorded problem, only counted: N” |
  | A route that a row's `entry_ids` hold | “Recorded for this route: `x` (file:line), at file:line; whether it runs here is not established” |
  | The same from a reader, with `reach` `these_entries` | “Recorded for this route: `x` (file:line), at file:line. Runs before the handler (read by the scan)”. With another `reach` the line above: a line can have a handler on each side of the function. At the function only when its object ties no other route and the row names every entry of its routes: in `app.route('/z').get(load).get(check, show)` it names one of two |
  | The count line of a route's object | “Handed to `app`, the object of this route: N functions, whether they run here is not established” |
  | `untied_without_object` and `untied_left_out`, one sum | “Further lines that hand over a function, without a recorded route, counted and not saved: N” |
  | Entries left out by selection | “Only selected entries were scanned. Entries outside the selection: N” |
  | `runs` `before_the_handler` or `after_the_handler` from the model | “Runs before the handler (model answer)”; “after the handler” for the other value. Which entries: with 08 |
  | `runs` `called_inside_handlers` from the model | “Called inside the handlers (model answer): it runs as the handlers' own code, not around them” |
  | `runs` `answers_unmatched_requests` from the model | “Answers only requests that no recorded entry handles (model answer)” |
  | `runs` `is_the_handler` from the model | “The handler of its own entry (model answer)” |
  | `runs` `not_for_requests` from the model | “Not run for requests (model answer)” |
  | `runs` `cannot_tell` from the model | “The model could not tell” |
  | `unresolved_values` on an object | “Values handed to it that could not be followed to a function: N” |
  | A line that calls the function | “the result of `limiter()`”, “its result handed to `bus`”: the called function does not run for the route |
  | The limit `files_unread` | Once for the scan: “A file of tests was not read: lines in it can be missing” |
  | A record's check answer (packet). Never beside a registration line: there it would read as a statement that the line protects | “this record's check answer for SQL injection: ” and the words of `scanmeaning.AnswerWords` ([05](05-agent-packet.md#4-decisions)), “protects”, “does not protect” or “not judged”, followed by “; the record's status is ”, the outcome words of `OutcomeOf` and the record's reason or limit wherever that function says the status is printed with them |
  | Limit `conditional` | At the function: “A line that names it is inside a branch or loop”; at the route whose row has it: “The line is inside a branch or loop” |
  | Limit `object_unresolved` | “Its object can have other names, whose entries are not counted” |
  | Limit `lines_left_out` | “N more lines that name it were not saved” |
  | Limit `entries_left_out` | “Entries that were not saved: N” |

  Never write “protected” without the claim, and never “this line protects”. A registered
  function that runs for a route is a fact about running, not a protection: the answer for
  each record comes only from that record's saved judgment. Which line protects a record is
  not saved today ([issue 340](https://github.com/zazzcode/zazzles/issues/340)).

  A limit stands at the function that has it, never at the count line of an object: there it would
  read as a limit of every function. Each caveat of the whole list stands once above it. Two objects
  with one name get their file and line. A definition that lines only name, without an object, is not
  called “registered”: it can be a base class. Counts name the kind of the entries, “9 routes” or
  “12 entries (9 routes, 3 resolvers)”, and entries with one method, path and line count once.
- **The packet.** Fill `registrations` and `objects` once for each response with the rows and
  objects of the requested entries and of the selected items' enclosing definitions, in the
  [shape below](#the-packet-shape), at most 1,024 rows, with the number left out. The Agent builds its grouping, join by span and counts
  itself in `C/registration_context.go`, because it cannot import the scanner. It must give
  the page's numbers on the same input (07.5). The schema of v2 gets the inner shape and the
  optional keys that [05](05-agent-packet.md#4-decisions) names for this step, in this
  change. The v2 schema check validates them; `ReadSavedPacket` reads the items only and takes no
  fact from these tables.
  The v2 notes for a rule 5 report with registrations stand once for each packet, in
  `registrationRowNotes` and `registrationNoneNote` of `C/packet_registrations.go`. With a row they
  say that rows are facts about lines and that routes are not established, but for one case, as on the page: a
  placement holds for exactly the entries of its line when its source is `reader`, its `reach` is `these_entries`,
  its `runs` is not `cannot_tell`, and the line's `limits` do not hold `object_unresolved`. They say how to test
  a repair, and what one test does not prove. The test needs a request that runs the weak line, not only the
  function: in the four middleware weaknesses of the measured applications the function runs for
  nearly every request and the line only behind a condition on path, method or header. The item's
  `evidence` names conditions that the scan recorded, and the note says that one can be missing: in
  PHP an early return before the line is not in it. Without a row the note says that this proves
  nothing about an entry.
  For that report omit the old v1 middleware notice and add no new v1 notice. With no registrations keep the original notices.
- **Repair order.** Follow [350 impact ordering](350-repair-impact.md#sequence-repairs-by-impact).
  Every repair stays on the list. Use `impact_entries` for sequencing and the deduplicated roster
  for the verification scope. The entries of a registration are in neither count;
  the guide tells the Agent to read the rows and the object's roster when it plans the checks.
  Show “Repair once, check every entry” with separate affected and verification counts.
- **The list of what to fix, for the Agent.** `repair_order` keeps the three kinds of
  [05](05-agent-packet.md#4-decisions), `setting`, `card` and `route`. Order them
  by impact. Each work ID stays in exactly one item.
  - **Records inside a registered definition follow their home.** A registered definition
    is never an item. A record whose function two or more entries reach is in the
    `card` item of its function, with `place_kind` `registered` when a row of a definition that holds
    one of the card's problems has an object, stands in a text or is a reader's, as the page decides it: any other can
    be a base class and keeps `shared_function`. The card's function itself can stand in no definition, when it is the
    function around a registered one. `count_sources` stays `["roster"]`. Otherwise it is in its entry's `route`
    item: `publicScope`, which only its own function entry reaches, is a `route` item. A registered
    class with two methods that two or more entries reach each gives one card for each, with
    `registered_in` the class.

  A registration row without a flaw is a fact, not an item. Entries on its object stay in the
  object's roster and are not entries of the row.
- **Left out of the packet** (2026-12-23, measured on the ten captures of
  `scan/cli/testdata/registrations/capture`):

  | Part | Why |
  | --- | --- |
  | Protection lines with the source `registration`, and their placement table for `runs` | Only a reader's placement could give `runs_here`: 25 pairs of row and entry, of which 24 already have an `access` line for the entry. The `prot:v1:` ID hashes the line only, and 9 lines hold more than one row, so two functions would share an ID. Beside a function the answer reads as a statement that it protects |
  | The index kinds `registration` and `protection` | The index lists what to repair, and a row is no item. A flawed function has its `card` or `route` line already. The selectors do not need them: each ID that selects a record stands in the packet of any of its entries or records (07.10) |
  | `entries_handed_on` | No view says it. `handed_to` of the object leads to the next object and its entries |
  | `package_values_total` | The page dropped the number in review pass 3: a reader can do nothing with it |
  | `placements` and `limits` of a context row | Copies. Each row in `registrations` has its own, unchanged |

- **Select by a line** (owner decision 17). A v2 request may carry one of two further selectors, with
  1 to 256 sorted distinct IDs, in pages of 256 with the cursor of `card_ids`.
  - `registration_ids` selects every record inside the functions that these saved lines name, the
    `work_ids` of their context rows without the limit of 256. The response always holds the requested lines,
    with every line of their functions, the objects and the context rows. A function without a record selects nothing.
  - `protection_ids` selects every record of the entries for which one of these access lines is recorded,
    so that somebody who changes a login check can check again what is behind it. Entries
    behind a line without a record stand in `entries_without_items`, on the first page and at most 256. The cut
    keeps one entry of each requested line that has any, so each requested line has a row on at least one page.
    `entries_without_items_omitted` counts on every page those that no page names, and then `context_complete` is false.
    A requested line also has `entries_total`, `entries_omitted` (which leaves `context_complete` as it is, like every
    entry list of a line) and `entries_not_established`. The last counts the entries with an access source without a
    usable range and without this line: whether the line runs for them is not established, and they are not selected. No other
    response has these four keys. One note says that the scan can miss an entry and that a line does not say that it
    protects something.
  - The refusals keep the order of [05](05-agent-packet.md#4-decisions). Step 4 says `registration_ids: this report records
    no registered functions` or `unknown registration at index N`, and `protection_ids: this report records no access
    lines` or `unknown access line at index N`. The two texts that list selectors name the new ones.
- **Nothing is removed or narrowed** ([rule 8](README.md#rules-for-every-implementation),
  [issue 338](https://github.com/zazzcode/zazzles/issues/338)). Registrations
  are added. Every function listed in [05 section 2](05-agent-packet.md#2-invariants-and-cross-branch-contract)
  keeps working on the reports this build reads. Planning by registration is an addition to
  item-by-item planning, not a replacement.
- **Reports of another version.** A build of this step reads rule 5 only. A report of rule 1,
  2, 3 or 4, or of a newer rule, gets the one message of
  [design 2.5](design.md#25-identity-validation-and-compatibility), which names the rule and
  asks for a rescan; no view, notice or packet is derived from it (owner, 2026-12-18). In a
  rule 5 report a scan without registrations says once “Registered functions were not recorded
  by this scan” and the packet keeps `null`.

### The packet shape

The four reserved registration keys below are required in a v2 response. For an accepted rule 5 report with no registrations,
`registrations`, `objects`, `registration_context` and entry `registration_ids` remain `null` as in
the reserved response of step 05, and so does `registrations_omitted`. When registrations exist, a selection with no matching rows gives
empty arrays. Omit `registered_in` on selected items and cards when the report has no registrations.
Otherwise include it, with null outside any registered definition and the definition ID inside one. The
packet keeps its conventions: paths relative to the scan root, lines from one, IDs sorted.

| Key | Type | Meaning |
| --- | --- | --- |
| `registrations` | array or null | Each saved row of [design 2.4](design.md#24-registered-functions) that the response refers to, its keys unchanged (`object_tie` and `lines_left_out` included), with one change: `definition` always names its file, so that a row reads alone. Plus `id`, the `reg:v1:` ID that the reader derives from the saved row, and `definition_id`: the `fn:v1:` ID of the definition span ([design 2.5](design.md#25-identity-validation-and-compatibility)). Every row has a definition. `entry_ids` is the second change: the selected entries and up to 128 others, without function entries, with `entries_total` and `entries_omitted`. This cut, here and at an object, leaves `context_complete` as it is: the entries of a line are no callers. |
| `registrations_omitted` | integer or null | The rows left out past 1,024. `context_complete` is then false. |
| `objects` | array or null | One row for each referenced object: `id`, `label`, `path`, `start_line`, `entry_ids` (the selected entries and up to 128 others), `entries_total` (the whole saved roster), `entries_omitted`, `entries_left_out` (cut by the scanner's budget), `entries_outside_selection` (removed by a selection at scan time), `handed_to` (`object_id` and `line`), `functions_total` (the functions on it as the page counts them) and `unresolved_values`. Function entries are left out. `entries_total` counts IDs; the page counts entries with one name and line once. |
| `registration_context` | array or null | One row for each registered definition, below. |
| `registration_ids`, on an entry | array or null | The rows whose `entry_ids` hold the entry. Null for an entry that is only context. Empty when no row names the entry, for a function entry, and when its rows were cut past 1,024: only `registrations_omitted` tells. A row tied to the entry only by the same object is not listed here; the entry's object in `objects` leads to it. |
| `registered_in`, on a selected item or card | optional string or null | The ID of the smallest registered definition whose span holds the sink. For a card, the first by file and line of those of its problems, and the packet lists every one of them. |

| Key of a context row | Type | Meaning |
| --- | --- | --- |
| `id` | string | The `fn:v1:` ID of the definition span, also for an inline function |
| `name` | string or null | The display label |
| `path`, `start_line`, `end_line` | string, integer, integer | The span |
| `registration_ids`, `registrations_total` | array of strings, integer | Its rows in the response, and all its rows |
| `entries_own_lines` | integer | Distinct entries of its rows' `entry_ids`: own lines and a reader's records |
| `entries_on_object` | integer | Distinct entries on its objects that the rows' `object_tie` names, not already counted. A fact |
| `work_ids`, `records_total`, `records_omitted` | array of strings, integers | The records inside, at most 256, as the selector `work_ids` takes them. Context, not selected work |
| `outcomes` | object | The uses inside by the six outcome keys of [350](350-result-columns.md#what-the-six-columns-mean), counted once per use. Label these as uses. Card `outcomes` instead counts distinct roster entries. Never sum these tables. |
| `kinds` | object or null | The entries of `entries_own_lines` by kind, also when all are of one kind. Null when there are none |

The worked example is the row “Handed to `bus`. 2 recorded entries are registered on `bus`;
whether it runs for them is not established” of the wording table, for the code of
[06 section 0](06-middleware.md#0-capability).

```json
{
  "registrations":[{"id":"reg:v1:17…","site_kind":"value","site":"app.py:2-2@18-41","name":"check_token",
    "result_handed":false,"definition":"auth.py:4-9@80-225","definition_id":"fn:v1:5c…",
    "object_id":"obj:v1:9a…","object_tie":"all_entries","entry_ids":[],"entries_total":0,
    "entries_omitted":0,"placement":null,"limits":[],"lines_left_out":0}],
  "registrations_omitted":0,
  "objects":[{"id":"obj:v1:9a…","label":"bus","path":"app.py","start_line":1,
    "entry_ids":["e1","e2"],"entries_total":2,"entries_omitted":0,"entries_left_out":0,
    "entries_outside_selection":0,"handed_to":[],"functions_total":1,"unresolved_values":0}],
  "registration_context":[{"id":"fn:v1:5c…","name":"check_token","path":"auth.py",
    "start_line":4,"end_line":9,"registration_ids":["reg:v1:17…"],"registrations_total":1,
    "entries_own_lines":0,"entries_on_object":2,"outcomes":{},"kinds":null,
    "work_ids":[],"records_total":0,"records_omitted":0}]
}
```

The context row of `publicScope` has both counts at zero and `outcomes` `{"review":2}`: its routes
are not established. The context row keeps its `fn:v1:` key. Its two records are in the `route` item of the
function entry.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Installed guide and public guides after the wording table is final. Return paths, results and risks before integration. |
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
| 07.1 | HTML and text preserve three ownership groups. HTML has separate server and browser sections. Middleware remains under shared code. The page total of 03 is unchanged on the same input; the problems inside a function that two or more entries reach count in the shared code part, on its one card, each as its own item. A function with fewer keeps its problems at its entry, where a registered one says Kind “Registered function” and “Routes: not established”. A registered function without a problem inside has no card. | `TestReportPartOrder`, existing `TestHomesOutputs` |
| 07.2 | Each state of the wording table renders with exactly its words: own lines, same object, both, without an object, no tie, the count line of a route's object, the scan-wide counts, entries outside a selection, placement from a reader, each model answer of the table (on reports written by hand), `unresolved_values` and each of the five limits. Each count names the kind of its entries, of one kind and mixed. A function entry names no function, a definition without an object is not called registered, and objects with one name show their place. No view says that a function ran or protects. On a card the list “All N entries that reach this function” holds each entry once, and no entry of a registration. The rows of a model answer come with 08, a protection line with 07.8. | `TestHTMLRegistrations`, `TestRegistrationsText`, `TestRegistrationPlacementWords`, `TestRegistrationSaysNoMore` |
| 07.3 | A problem inside a function, a method of a registered class and an inline function is linked from its card or route line and links back. Its status is the same as without rule 4; its home is the card of its function when two or more entries reach the function. A problem in one method of a marked controller class keeps its one entry, gets no registered card and enters the repair list only as that entry's problem. | `TestRegistrationProblems` |
| 07.4 | Moved to [11](11-route-checks.md) on 2026-12-23. “Similar routes without it” compared the lines of routes, and a line does not show every way to name a function: a default parameter, an alias or an inline function that calls it. It listed routes that have the function. Step 11 reads what covers a route before it compares. | none here |
| 07.5 | A selected item and an entry without work carry their rows, objects and context in v2, valid under the extended schema and the shape of section 4, with totals and omissions at each limit, the limits of each row and the count of entries outside a selection. On shuffled input the Agent's `entries_own_lines`, `entries_on_object`, `functions_total`, outcomes and `repair_order` equal the page's numbers and order, without function entries, also for two untied function entries on one object, which are two items in both. A definition with one own-line row for 3 routes and one same-object row on an object of 20 entries that holds those 3 has `entries_own_lines` 3 and `entries_on_object` 17. An entry's `registration_ids` hold its proven rows only. In the packet a `definition` always names its file. `entry_sources` is `{}`: every entry of a card is in its roster. A current report without registrations gives the four reserved nulls and omits `registered_in`. Test its explicit null and ID cases with registrations. Earlier rules fail before projection. Preserve v1 content per 07.11. | `TestPacketV2Registrations`, `TestPacketV2RegistrationsOfCaptures`, `TestPacketV2RegistrationRowKept`, `TestPacketV2RegistrationObjects`, `TestPacketV2RegistrationLimits`, `TestRegistrationContextCorpus`, `TestRegistrationNumbersOfPage` |
| 07.6 | Run [350.26](350-result-columns.md#6-acceptance-criteria) with actual registration fixtures. A card with ten evidenced routes outranks two local problems on one route. A function that one entry reaches, on the line of ten routes, is the `route` item of that entry with reach 1: the ten routes are in no count, and its record says “Recorded for 10 routes” and that whether it runs is not established. A function tied to ten routes only by the same object adds none of them either. Moving the home removes the local count, retains a link and emits no extra SARIF result. A problem whose function fewer than two entries reach is a `route` item. Two function entries on one object, each reached only by itself, are two `route` items. | `TestRepairOrder` |
| 07.7 | Repeat the [middleware filter walkthrough](350-repair-impact.md#middleware-filter-walkthrough) on the ten-route fixture. Links work with keyboard, script off, print and filters. A roster of 2,000 entries opens within the page budget of 00. Hostile names render literally. | Navigation audit and `TestHTMLRegistrations` |
| 07.8 | `repair_order` has only the kinds `setting`, `card` and `route`, ordered by [350 impact](350-repair-impact.md#sequence-repairs-by-impact), and every referenced work ID is in exactly one item. Each record's item is its home (05 section 0). A registered function with a flaw that three routes reach and that the same three name gives one `card` item with the same ID as without rule 4, `registered_in` set and the count 3 from `["roster"]`. `publicScope` is the `route` item of its function entry, also with a saved model placement. So is a flawed function that only its own entry reaches and that 10 routes name or share an object with. A registered class with two methods that two routes reach each and one more flawed method gives two `card` items, each with `registered_in` the class, and one `route` item. A registered function with no tie that two routes reach by trace is a card by its roster, the saved card of 04, with `registered_in`. A function in the registration of one route and reached only from that route stays a `route` item. No item has an `fn:v1:` ID. Known reach requires numeric active and total counts. Both are null for a setting of unknown reach. Impact is null for unknown reach and all nonrepair items. Every `card` item is selectable by `card_ids` and has a `cards` row. A registration whose function holds no flaw is no item. Protection lines with the source `registration` are not built (section 4, “Left out of the packet”). A function entry handed to `bus`, saved `completed`, `sufficient`, `needs_evidence` with its blocking limit, has `protects` with `answer_with_status` true and reads, on the page and in the packet's words, “this record's check answer for SQL injection: protects; the record's status is Review:” and its limit, never “protects” alone; the page and the packet take both from `scanmeaning.AnswerWords`, and neither states the condition. | `TestPacketV2RegistrationItems`, `TestPacketV2RegistrationsOfCaptures`, `TestPacketV2ProtectionPerClaim`, `TestHTMLRegistrations` |
| 07.9 | On every capture, each line in `registration_ids` selects the records inside its function and no other, with every line of that function and its object; a function without a record gives its context only. Such a line stands in the packet also when its record's entry is on more than 1,024 lines. An access line in `protection_ids` selects every record of the entries for which it is recorded and of no other entry, each with its own saved answer: a record with `protects` and one with `does_not_protect` at one place. An entry with an access source without a usable range is counted in `entries_not_established`, not selected; an entry without a record stands in `entries_without_items`. A line whose entries without a record stand behind its cut keeps its row, also among 256 requested lines, and the cut has its number and makes `context_complete` false. Lines of 600 records come in pages of 256, 256 and 88, and a cursor of the other selector is refused. Each selector fails each validation step with its own text, in the order of 05. Accepted requests with the other selectors keep their responses. | `TestPacketV2SelectRegistrations`, `TestPacketV2RequestedLineKept`, `TestPacketV2SelectProtections`, `TestPacketV2SelectLineKept`, `TestPacketV2SelectLinePages`, `TestPacketPage`, `TestPacketNoLoss` |
| 07.10 | **Not built** (section 4, “Left out of the packet”). On every capture, each access line, and each line whose function holds a record, stands in a packet that an entry ID or a work ID brings. | `TestPacketV2RegistrationIDsFound` |
| 07.11 | The existing Agent tests pass unchanged, on captures that this step regenerates with rule 5 where it changes them. On a scan without registrations, each v1 or v2 request without new selectors preserves response content after validating digest-bound work IDs, pins and cursors per [350 section 7](350-result-columns.md#comparison-with-the-parent). One thing differs in every packet of a report with shared code, v1 and v2: the first sentence of `shared_code_notes`, which says that several entries reach a place or the function that holds it. The v1 schema of the parent is a closed list of sentences and refuses the new packet; the new schema accepts both. Require byte parity only on identical accepted inputs. Assert absent `registered_in` when no registrations exist. On a scan with registrations v1 drops only the old middleware notice, beside that sentence, apart from verified bindings. For v2 verify the new notice, reserved fields, `registered_in` and the documented rule 5 changes to homes, reach and ranks. A report of rule 4 gets the rescan message of design 2.5. Intake, lookup, binding, comparison, rescan verification and history checkpoints are unchanged. | Existing `agent/...` suites, `TestPacketNoLoss`, `TestRegistrationsOutputsUnchanged` and `TestPacketV2RegistrationNotices` |
| 07.12 | Rule 5 saves a card for every eligible function of design 2.5 and no other. Each card has the same home, `card:v1:` ID and `zazzlesProblem/v1` key in HTML, text, the packet's `problems` row and SARIF, and both readers accept it. `requireRole()`, whose line 10 two entries reach and line 20 one: both lines stand on its card, and its registration for 9 routes changes neither its ID, its places nor its entries. Both readers reject a missing or forged place and a card for a function that is not eligible, among them a card for a function that only the own lines of two routes, an object or a model placement connects to them, and for its helper. The message of a SARIF result does not change; the related location of an operation gives its own count and that of its function. Every `zazzlesProblem/v1` key and finding ID is that of the same input under rule 4. Check rule 4 homes on the 06 build only. The 07 build refuses that report before rendering. | `TestRule5Cards` (`A/homes_test.go`), `TestRule5Corpus` (`C/wire_shape_test.go`), `TestSharedCodeRegistrations` in both readers, `TestSARIFRule5Cards` (`R/sarif_test.go`) |
| 07.13 | **The owner's bar on the route lists.** On one fixture with a route's own line, a reader's records, a same-object row of a start callback and one of a catch-all handler, an untied row and a function entry's row: each route record names exactly the rows whose `entry_ids` hold it, and the two same-object rows only in the count line of its object and on the object's roster; the untied row is on no route record. A reader's row under `if (flag) { … }` with `runs` `cannot_tell` and the limit `conditional` shows its routes with “whether it runs here is not established” and the limit's words, on the route. No status, finding or request differs from the build of 06 on the same input. | `TestRouteListsProvenOnly` |
| 07.14 | **Every placement that rule 5 admits is accepted, and none gives an entry to a card.** On reports written by hand, both readers accept a model placement with each `runs` value, `called_inside_handlers` and `answers_unmatched_requests` included, and each `reach`; both refuse these two from the source `reader`, and the build of 06 refuses them from any. The places and cards are those of the same report without the placement. | `TestRule5Cards` (`A/homes_test.go`), `TestRule5Corpus`, `TestSharedCodeRegistrations` in both readers |
| 07.15 | **One card per function, with the entries that tracing finds**, the same in both readers. Two problems of one function reached by different entries: one card, the union once, each problem with its own entries and its own key. A function without a name, written in the call that registers it, that two routes reach: one card with all its operations. **No registration gives an entry to a card**: a function on the own lines of two routes, the function that a call or a mark returns, the code of a called one, a helper of any of these, a method of a class that is handed over and a function given to one that drops it have no card when fewer than two entries reach them. Each of their problems is shown at the entry that reaches it, with the same finding ID, status and key. A function that one entry reaches, however many problems it holds: no card. An operation that no function of the saved table holds: a card for itself when two entries reach it. A function of an included page: section 2. Both readers refuse a place left off the card of its function, a place of a function on a card of its own, a missing card, a place that one entry reaches on no card, and a card with the entries of a registration. | `TestRule5OneCardPerFunction` and `TestRule5FunctionBlock` (`A/homes_test.go`), `TestRule5HandedOver` on `readers/handed`, `TestRule5FunctionCards`, `TestRule5InlineFunctionCards` and `TestRule5BlockCards` (`scan/cli/registrations_capture_test.go`), the corpus of `TestSharedCodeRegistrations` in both readers |
| 07.16 | **A callback is part of its block** ([section 4](#the-block-of-a-function)). The `audit` example of section 0, registered on two routes: one card `audit()`, the two routes once, and two items, each with its own line, status, evidence, `zazzlesProblem/v1` key and SARIF result. When one item is repaired, the other stays open with the same key. The same in TypeScript, Python and PHP, each with a form that the language has. Also one card with its callbacks: a shared helper that several routes call and a method. A returned middleware is one function with its callbacks. Two middleware functions without a name in one setup function are two functions, and none of their work is on a card of the setup function; a callback at file level stays its own. A callback inside a callback joins the same block; a named function inside the block does not. A function that only its own callbacks and itself reach has no card, but for the operation that two of them reach (section 2). Both readers read the block from saved facts and refuse a report that differs. Requests, finding IDs, statuses and problem keys do not change. | `TestRule5FunctionBlock` (`A/homes_test.go`), `TestRule5BlockCards` and `TestRule5BlockRepair` (`scan/cli/registrations_capture_test.go`) on `readers/blocks`, `TestOperationFunctionParents` in each language, `TestFunctionReaders` and `TestSharedCodeRegistrations` in both readers, `TestPacketBlockFunctions` (`C/packet_v2_test.go`) |
| 07.D | A reader can tell a registration from a problem, explain the entry count of one function, say why a function registered on the route's object is not listed by name, and say what is not established. | [User guide walkthrough](README.md#user-guide-walkthrough) 07 |
| 07.U | Once 07.16 passes, the results guide and the glossary say, with the `audit` example as the report shows it: the block is one place to repair and its entries are listed once; each weakness has its own status, line and evidence, and a repair of one does not close another; it works the same for shared helpers and in JavaScript, TypeScript, Python and PHP. No guide says it before it works. The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table and the language pages state what this step supports: how a reader sees a problem inside middleware and the routes it reaches. Each changed cell says supported, partial with its reason, or not covered. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| 07.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 07.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 07.** From the scan index follow the shared code part to the card
of one registered function with a problem inside, to its entries and back. In
“Where each problem is shown” in the [results guide](../../../docs/scan/interpreting-results.md)
check that a registration is a fact, never an owner, with an example, and that a problem in
middleware without known routes is explained. Then start at
a route and reach the same function. Replace the sentence
that says middleware is not listed, and the CLI sample. Check the glossary, the Next.js
page and the Agent guide against the wording table.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Use the blind fixtures and the capture of 06. Build the remaining states with neutral
records. Compare expanded member sets and exact sentences, never a screenshot alone. In
`TestRegistrationProblems` put two problems in a function reached by two entries (one card) and
one in a function reached by one entry (local), both registered. Expect two links
and homes by the rule of [05 section 0](05-agent-packet.md#0-capability). In `TestPacketV2Registrations` use 129 entries on one object and a selected entry
past the cutoff. Validate every reference and both omitted counts.

**Sample audit, precision first.** On the pinned applications of the [06 inventory](06-middleware.md#7-test-strategy)
read each card and route line against the source and record wrong, missing and unclear ones.
**Pass rule, written before the audit:** no route record names a function that does not run
for that route, by the hand inventory; a missed name costs less, as it stays a count, and is
reported, not failed. Report for each application the rows named on route records, the
same-object rows kept as counts on their objects and the untied rows kept as counts. Check by
name, in a row of their own, the rows that 06 measured as tied in letter but not for requests:
a start callback on the server object, a catch-all handler registered on it and the tool
fields of code-fix data files. None of them may be named on a route record. For the
NestJS development application check that the record of `publicScope` names the server object,
says Kind “Registered function” and that its routes are not established, and names no entry it cannot show. Sample
names stay in the audit.

**Use and cost** · Build the view once from the saved rule. One roster for each object.
Count rows, links and bytes added to the page and the packet. Measure the page with the
largest roster. Run [00](00-performance.md#7-test-strategy) before and after. Use
`go test ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli ./agent/install -count=1`
for the focused run. Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Build the view in `A` and the Agent's own in `C`: group, join by span, count the entries of each
   fact of section 2. Compare both on shuffled input.
2. Rule 5 in the writer, both validators, the schema and the field guide, with the eligible
   function of design 2.5 in each reader and the `runs` values `called_inside_handlers` and
   `answers_unmatched_requests`. Replay the mutation corpus; a rule 4 report gets the rescan
   message. Regenerate every capture and pin that a moved card changes, so that the repository is
   green here.
3. Fill the packet fields and extend the v2 schema. Replay v1 and v2 packets on rule 5 captures.
4. Fail one card and one route line of the wording table on the capture of 06. Render HTML and
   text together: one card per function with its problems, “Registered function” at an entry,
   route lines, rosters and the repair list.
5. Update the guides and the installed guidance. Run both audits,
   parity and performance.

The lane continues with [08 section 8](08-registration-question.md#8-tdd-entry-point-and-prescriptive-execution-sequence)
on `report-registration-question`, stacked on this branch. Its first commit needs every step
above. It builds the path from a placement to a card itself.

**Starting shapes** · `registration_view.go` returns definitions with their rows, problem
references and counts, for the report. The Agent builds the same result independently in
`C/registration_context.go` from the saved rule, as for every saved field. 07.5 compares the
two on shuffled input. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 07.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

Decisions 14 and 21 specify three homes across four sections. The view card in the sums is
closed by decision 19 (owner, 2026-12-17, by the membership recommendation): a problem in a
function that two or more entries reach has its home on the card, and no view card exists.
Report any contradiction with an owner decision before proceeding.

**The routes of middleware** are the open part, and they belong to [08](08-registration-question.md) (owner,
2026-12-22: “No routes until 08”). Two points for that step:

- **Function entries in a folder group.** A reader proves a hand-over only from the saved rows and
  objects, so a function entry whose lines were counted and not saved is missing from such a
  group. The count can be too low, never wrong. [08](08-registration-question.md) may save the fact.
- **One kind for a group.** A saved group names one kind of entry. A function that runs for routes
  and resolvers needs two answers or a group of several kinds: for the rework of 08.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 07 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 07 in the assigned sibling checkout at its root on report-middleware.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/07-middleware-report.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Serialize overlaps, integrate their evidence and record each phase.
Run 00 before and after. Start with section 8's failing case. Verify every criterion on
the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Look for a sentence that says a registered function ran or protects an entry, and for a
function tied only by the same object that is named on a route record, and for a card with an entry
that no trace gives.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-17 · Owner direction on general detection and repair order · New step. It takes the
page and packet half of the former step 06 and replaces the three adapters of the former
step 07, which are withdrawn.

2026-12-17 · Review pass 1 · Counts hold only the entries of the two ties. An untied row
says “Entries behind it: not established” and stands after known counts, and the NestJS
example says what 06 and 07 really give. The packet shape is given in full, with three
counts kept apart, and the Agent computes it independently. Every limit has its words. The
sort key of a registered function is stated, and the part's layout is marked as pending
owner decision 14.

2026-12-17 · Owner decision 14 and review pass 2 · Three parts, as on the owner's mock-ups:
a registered function with a problem inside and known entries is a card with “Also used by”
and “Similar routes without it”, and the others stand on route records and cards. One repair
list, each function its own item. Words for a count less its own entries, for entries
outside a selection and for `is_the_handler`. The packet's added keys are named in 05. The
view and the packet come first in section 8.

2026-12-17 · Owner direction on the repair list and protections · `repair_order` gains the
items `registered` and `route_gap`. Registrations without a flaw are protection facts with
an effect per record read from its saved judgment. Words for a protection per claim and
“not judged”. 07.8 tests both. 08 may count an untied row on `every_entry`.

2026-12-17 · Owner correction and requirement · The query interface stays and grows:
`registration_ids`, `protection_ids` and index lines for registrations and protections
(07.9, 07.10). Nothing the Agent does today is removed or narrowed (07.11, issue 338).

2026-12-17 · Review pass 3 · `repair_order` keeps the three kinds of 05: a registered function
with a flaw is a `card` with `place_kind` `registered`, card before route, one item for a
saved card. A route gap is a problem at the route with status Review, “found by comparison,
not judged by the model” (decision 14), with a `gap:v1:` ID, keys, a place after its route's
item, the selector `gap_ids` and index lines; it exists only under the conditions of “Similar
routes without it” and for a function in the registration of most routes on the object. A
protection line gives `runs` by a placement table, and each record its own saved answer;
which line protects is issue 340. The wording table is whole again. A group chosen in 08
replaces the application count.

2026-12-17 · Layout recommendation · A registered function with a flaw is a row of Kind
`Registered function` on the grid of 03. A view card shows its counts “counted at its
entry” and outside the part's sum; moving that home is an open item in section 10. The rows
follow `repair_order`, with no separate list of ten.

2026-12-17 · Lead decisions on the open calls · `repair_order` has four kinds, with `setting`
first. The route gap bound is the lead's first-version bound, with its reason and its cost
in recall; 06 measures how many gaps it drops.

2026-12-17 · Review pass 4 · The item of every record follows the one rule of 05 section 0;
a saved card inside a registered definition keeps its roster counts and shows the ties
beside them. The rows follow the card order of `repair_rank`. 07.4 fits the bound, and a
route below it shows the fact with no status. A gap without a route item stands after the
last card.

2026-12-17 · Membership decision (decision 19, Fable, owner-delegated) · A registered
function's problems have their home on the card of their function when two or more entries
stand behind them: the union of roster and ties. A registration is never an owner. The view
card and “counted at its entry” are gone and section 10's open point is closed. No `fn:v1:`
items, no null counts; the untied `publicScope` stays a `route` item until 08 counts it.

2026-12-17 · Review pass 5 · This step saves the cards that exist only by ties, as rule 4
with `count_sources` and `entries_by_source`, built in `A/homes.go` and validated by both
readers, so that SARIF, the key, the page and the packet follow one saved card (07.12). The
card condition is “two or more entries behind the operation” everywhere. The caller list
marks tied entries by source. The 141 of `publicScope` counts its own function entry once.

2026-12-17 · Review pass 6 · Rule 4 is defined once, by operation, in design 2.5: a
card for every eligible operation, counted from roster, ties and a chosen group, from the
full set with cut rows bounded. SARIF counts the union and keeps the earlier key in
`scan.previousProblemKeys`; `R/sarif.go` and the architecture page are listed. A rule 3
report has the homes of rule 2. Each entry stands once on a card. Section 8 has a rule 4
step. 07.6 names the known tie. 07.12 has the three cases.

2026-12-17 · Review pass 7 · 07.8 holds the place of a route gap in `repair_order`, moved
from 05.12. Section 3 admits unlisted files by the file-list rule of the implementation
gates.

2026-12-17 · Step 05 design check · 07.10 holds the null rank of a line that is no item,
moved from 05.14. Examples name an access line, not a control line; index lines carry
`types`; `outcomes` use the five outcome words of 03.

2026-12-18 · Review pass 8 · The `worst` of a `route_gap` item is `review`, one of the five
outcome words. The words of a protection line print the check answer of 05: protects, does
not protect or not judged.

2026-12-18 · Review pass 9 · The word table has one row for a record's check answer, whose
words come from `scanmeaning.AnswerWords` with the status where it says so; 07.8 adds a
function entry handed to `bus`, saved `sufficient` with `needs_evidence`, which never reads
“protects” alone. Owner, 2026-12-18: older reports are not read (design 2.5); a build of this
step asks for a rescan of a rule 3 report (section 4, 07.11).

2026-12-19 · [Issue 350](350-result-columns.md#4-decisions) reserves rule 3 for six outcomes.
Registration checks use rule 4 and cards based on ties use rule 5. Historical review notes retain their original numbering.

2026-12-19 · Review pass 1 · Sections 3 and 6 pin the version owner and distinguish stable records from digest-bound Agent responses.

2026-12-19 · Review pass 2 and owner direction · Sections 2, 4 and 6 pin notice and field presence, distinguish reach from affected entries, and sequence all repairs by impact.

2026-12-20 · [Issue 350](350-result-columns.md#what-the-six-columns-mean) guides · Section 4 names the six outcome keys,
`exposed` included. The notes of 2026-12-17 and 2026-12-18 above that say five outcome words describe the plan before
issue 350. A route gap is never counted as Confirmed vulnerability or Confirmed data exposure.

2026-12-21 · Owner direction · Section 4 says that an application with all routes on one object and checks by path has no gap
under the bound, and names [11](11-route-checks.md) as the comparison by path.

2026-12-22 · Spec refresh against the built 06 (owner decisions of 2026-12-21, decision D-B of the 06 revision,
review pass 3 of 06) · Section 0 states the owner's bar and that 07 and 08 are built together in one lane: 07 reads
every placement that rule 5 admits, 08 only asks and writes. Section 2: entries stand behind a registered
definition by two sources, `ties` (the row's `entry_ids`) and `model` (a saved model answer before or after the
handler, with `these_entries` or a group); a tie by the same object alone is a fact, a count on its object, and
counts for no home; rule 5 adds the `runs` value `called_inside_handlers`; both readers read the compact saved form
of 06. Section 3 lists the two validator files of 06. Section 4: what a route record lists (proven and settled rows
by name, one count line for each object, no untied row); a tied entry always shows its run state, so a row with
`conditional` or a reader's `cannot_tell` reads “not established”; the wording table gains the object's count line,
the scan-wide `untied_without_object`, each model answer, `package_values` and `unresolved_values`; the placement
table reads `called_inside_handlers` and `is_the_handler` as `not_established`; a route gap ignores rows with
`conditional` or `object_unresolved`, and the measured counts with and without the bound are recorded; the packet
row carries `object_tie` and a `definition` with its file, objects carry `unresolved_values`, context counts are
facts apart from `entries_total`, and `placements` carry the group. The `publicScope` example no longer claims 140
gateway routes. Acceptance: 07.2, 07.4, 07.5, 07.6, 07.8 and 07.12 follow; 07.13 (route lists) and 07.14
(placements) are new. Section 7 has a precision-first sample audit. Section 10 records the route gap for the
owner to confirm.

2026-12-22 · Owner amendments (session 15), written in place · One card per function, for middleware
and shared helpers, each problem its own item, with rule 5 counted for the function (sections 0, 2
and 4, 07.12, 07.15). A problem in middleware is shown as one also without known routes. Route gaps,
their Review, item, ID, selector and index lines are out: [11](11-route-checks.md) owns the
comparison, and the neighbors stay a fact on the card. Wording that existed only for a scan without
the model is gone. `answers_unmatched_requests` is read (07.14). Function entries are members of the
entry sets and counts name the kind. Problem keys do not change, so `scan.previousProblemKeys` is not
needed and is withdrawn. Readers require exact counts over the saved rows. The base is
`registrations-candidates`. The notes above keep the words of their date.

2026-12-22 · A function without a name has one card too · Section 6 (07.15) and section 3: contract
[02](02-functions.md#4-decisions) gives it a row, because `app.use((req, res, next) => { … })` is the most common form of
middleware and each of its operations was a card for itself. Section 10: the open point is closed.

2026-12-22 · Owner: the middleware block is one card · Sections 0, 3 and 6 (07.16, 07.U). On the build of
6b9e215c a `.then(…)` callback inside a middleware is a card of its own, because the innermost callable is
the unit. A function without a name is now a unit only when it is handed to the server. The guides
follow in the same pull request.

2026-12-22 · Review pass 1 of the pull request, decisions of the lead · (1) Sections 0, 2, 4 and 6 (07.15): the
entries of a registration count for the function that it names, its callbacks and a function that it
returns, and for no other function inside the span. Before, a handed-over class and a base class gave
their routes to every method, which was a wrong route. A base clause, a mark and a handed-over class
need no telling apart by this rule, so no saved fact is added for that. (2) Sections 0, 2, 4 and 6
(07.16): the block has four cases in place of “handed to the server”, since a driver's callback has a
row and a function entry of its own too. `functions` rows carry `parent_id` and `returned`. (3) The
function entries of a block do not count toward “two or more”, with one exception that the build
needed: an operation that two or more entries reach keeps its card, whichever they are. Taken
literally, the rule would split its one problem into two with new keys, which section 2 forbids.

2026-12-22 · Review pass 2 of the pull request, decisions of the lead · (1) Sections 0, 2 and 4: with
`result_handed` true the entries of a row count behind the function that the called one returns, and
not behind the called one's own code or a helper that only this code calls. Before, `limiter("orders")` gave its
routes to the setup code of `limiter`. The saved row already has the fact. (2) [02](02-functions.md#4-decisions):
a function with a name counts as returned by one strict rule, not by a list of the forms that bind a name
again. (3) Section 4: one table of who gets the entries of a registration, each row with its place in the
fixture `readers/handed`, and the callback that is handed to an object with routes as a limit. The
exception for an operation that several entries of its own block reach stays.

2026-12-22 · Review pass 2, second fixer (Fable, asked for by the owner) · The rule was judged before the
code. (1) Section 4, the table: a function that the handed-over one returns has the entries only as a
stated limit, in both directions, because a saved row does not say whether its line is a mark. The rows of
a mark were “Yes” before, which hid that a middleware that returns a function of its own gets the same
treatment. Section 10 holds the open question of a saved fact. (2) [02](02-functions.md#4-decisions): the
statement of a binding is read from a table of the grammar. The draft took any statement that begins or
ends with the binding, which let a label and the branch of an `if` through. (3) The JSON reference said
that a row with `result_handed` names the returned function as its definition. It names the called one, in
every capture and in the code, and the rule above relies on that. No reader and no saved field changed.

2026-12-22 · Lead decision on that limit · A limit that knowingly names a wrong route is not allowed, so
the entries go to neither: when the function that is handed over returns one of its own, both have routes
not established, one step and, for `result_handed`, the step further in. Sections 2 and 4 say so, and both
readers drop the walk through further returned functions. Lost against the day's earlier state, in the
fixture `readers/handed` only: the cards of the wrapper and the setup code of `@guarded` and of the function
inside `@limited`. No problem leaves the report, and no finding ID, status or key moves. Section 10 names
the one wrong route that still needs the saved fact.

2026-12-22 · Owner, after review pass 3 of the pull request: “No routes until 08” · A card gets its entries from
direct tracing only. Pass 3 found two more programs in which a saved row gave a card a wrong route: a function that
is handed over and returns one beside it, and a function given to one that drops it. Each earlier pass had closed
such a case with one more condition. The path from a registration to a card is gone from both readers instead: the
sources `ties` and `model`, the function that a called one returns, the helpers of a registered function, the saved
members `count_sources` and `entries_by_source` of a card, and the table of who gets the entries. Sections 0, 2, 4, 6
(07.2 to 07.6, 07.8, 07.12 to 07.16), 8 and 10 follow. The rows, objects and placements of 06, the block of a
function, `parent_id` and `returned` stay. Middleware that loses its card by this is shown with its weakness at its own
entry, with the same finding ID, status and key. [08](08-registration-question.md) builds its own path.

2026-12-23 · Leftovers of review pass 4 of the pull request · (1) Rule 5 lists an operation that one entry reaches
when it stands on the card of its function, but the terminal line, the related location in SARIF and the note of the
packet called every listed place shared. They now say it of the function, and an operation keeps its own count. Packet
v1 keeps its shape; its schema lists the new sentence beside the earlier one. (2) Four rules get the tests they
lacked: the cases of a place that one entry reaches without a card, of a place on the card of another function and
of an included page whose function its own function entry reaches (fixture `readers/pages`) are in the shared corpus. An
operation read in two file versions is tested in each package, since both readers refuse a report with two
digests of one file. (3) Section 2 says what changes in SARIF: not the message of a result.

2026-12-23 · The page and the text output (07.1 to 07.4, 07.6 for the page, 07.7, 07.13, 07.D, 07.U) · The build
settles these details. (1) The words of a model answer stand with the function and on the roster of its object,
never on a route: a reader of a route would take them as settled. (2) “Similar routes without it” lists entries of
the kinds that the function's own lines have, and stands only when every row of the function is tied by its own line, has no
limit and its object's roster is whole. (3) The count line of a route leaves out the rows with the answers
`not_for_requests`, `answers_unmatched_requests` and `is_the_handler`. (4) A reader's record of the order on an
object that the scan could not follow does not say on a route that the function runs. (5) The rosters stand in one folded
part below the cards, “Registered functions and the objects they are handed to”. (6) The cards say “that reach this
function”; “behind this place” stays for a code line without a function. The list of rows without an object names
each function. The answers of a protection line with the source `registration` come with the packet (07.8): beside a
registered function on the page they would read as a statement that it protects. Section 3 names the unlisted files.

2026-12-23 · Review pass 1 of the page and a reading of 19 applications · The page says less, and each sentence is
what a saved row holds. (1) “Similar routes without it” (07.4) moves to [11](11-route-checks.md): it listed
routes whose lines do name the function in another way. (2) A row without an object can be a call, a mark or a base
class, and no saved field tells them apart: “Named for this route” takes the place of “Registered for this route …
handed over”. (3) Functions without a recorded route stand behind one count; caveats of the whole scan stand
once. (4) “holds N recorded routes”, “No recorded entry shares its line or object” and “What it checks is not
established” are gone: the row does not hold them, or they say nothing. (5) No line on function entries, no limit at the
count line of an object, file and line for objects with one name. The points (2) and (5) of the entry above no longer
hold.

2026-12-23 · Review pass 2 of the page · (1) A reader's “Runs before the handler” stands only with `reach`
`these_entries`: on a line with two handlers it was said of both, also of the one before the check. (2) “Recorded
for” is the one word for a row that holds an entry, on the route and at the function; “Named for” is gone. (3) Of the
functions without a recorded route only those with a problem inside are listed. A function that one line ties to a
route is not among them. (4) A line can also remove a function from a route, such as `withoutMiddleware`; the saved
row does not say so. The guide names it, and telling them apart is work for the scanner.

2026-12-23 · Review pass 3 of the page · Words: the terminal line says “other functions or classes recorded as
facts: N”, since a base class is not registered, and a reader's order is “(read by the scan)”, true for a matcher too.
The page no longer counts the values from packages: a reader can do nothing with the number.

2026-12-23 · The packet (07.5, 07.8, 07.11, the packet part of 07.6) · The packet says what the page says, with the
page's numbers: function entries are in no count, and one corpus holds the page and both views. Not built, with the
numbers in section 4: protection lines with the source `registration`, the selectors and index kinds of 07.9 and 07.10,
and three parts of the packet shape. `registrations_omitted` is new: a reader must see when rows are missing. An entry
that is only context has null `registration_ids`, not an empty list. The notes ask for a request that runs the weak
line, since a middleware often runs for every request and its weak line for few. A packet for an entry without items
wrote `locations` as null against its schema; it is an empty list now.

2026-12-23 · Review pass 1 of the packet · (1) The packet said that a `placement` settles for which routes a function
runs. It does for the entries of a line only with the `reach` `these_entries`, as on the page. (2) The Agent took
entries as one by the packet's descriptor, which leaves out a path with `?`: two routes with an optional part on one
line counted once. Each module has one owner of the rule now, by kind, saved name and line, and the corpus has the form.
(3) The cut entries of a line or an object no longer make `context_complete` false: one object with more than 129
entries made every packet of its entries incomplete. (4) A card is registered by the definitions of its problems, as on
the page. (5) An empty `registration_ids` can also mean that its rows were cut; the text said that it never does.

2026-12-23 · Review pass 2 of the packet · (1) The page took a function's own routes out of its object's by their IDs, so
the second entry of a route on one line was counted as a further route. It takes them out by the line now, as both views
do. (2) The settled case of a placement also needs a `runs` that is not `cannot_tell`: note, guide and schema say so.
(3) The corpus has a line that names one of a route's two entries, and one route on the same line number of two files.

2026-12-23 · Review pass 3 of the packet · The page said “Runs before the handler” at a function when its row names one of the
two entries of a route. A reader sees one route there, and the function can run after its other handler. The order of the
IDs had decided it. Now such a row settles nothing at the function; the record of the entry that it names keeps the words.

2026-12-23 · The selectors (07.9, 07.10) · The owner asked for both selectors of decision 17, so they leave the list “Left
out of the packet”. `protection_ids` takes access lines only, since no other protection line is built. Those are always
`runs_here`, so “not established” counts what a saved access source without a range leaves open. The index kinds stay out:
a test shows that a packet of an entry or a record brings every ID that selects something.

2026-12-23 · Review pass 1 of the selectors · A requested access line was missing from every page when all its entries had
no record and stood behind the cut of 256, and nothing said so. The cut keeps one entry of each requested line now. It
has its own number, `entries_without_items_omitted`, and makes `context_complete` false: this list is not the
entries of one line.
