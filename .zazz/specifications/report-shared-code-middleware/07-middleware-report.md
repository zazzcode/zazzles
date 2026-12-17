# 07 · The middleware part of the report and the packet

Shared code in Code Scan results · A and B · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-middleware` to `report-registrations`,
human merge only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

[06](06-middleware.md) saves which functions the application hands to other code and which
entries share a line or an object with them. Nobody sees it yet. A person who plans repairs
needs to see two things at once: this function has a problem inside, and N recorded entries
stand behind it, or the scan could not establish how many. A repair that reaches nine routes
comes before a repair in a single route.

In the NestJS gateway sample one function, `publicScope`, removes the security headers and
answers any origin with credentials. It is handed to the server object once. No route calls
it, so today its problems sit under one function entry and look like a local matter. With
this step its row says that it is registered, that two problems are inside, and that the
entries behind it are not established: no route's own line names the server object, so the
two ties of 06 tie none. Read by hand, it runs for all 140 recorded routes of the gateway.
Only the optional [08](08-registration-question.md) can say so, as a model answer.

### What changes

The report gets a fourth part, between shared code and routes. Whether it stays a part of
its own is pending [owner decision 14](README.md#owner-decisions) (section 10).

```text
Settings · Shared code · Middleware and registered functions · Routes
```

```text
Middleware and registered functions      7 recorded · 2 with problems inside

publicScope()   apps/gateway/src/edge/edge.ts:62
  Handed to `fastify` at edge.ts:109        No recorded entry shares its line or object
  2 problems inside · Review                [Go to the problems]
  Entries behind it: not established. Whether and when it runs is not established.

requireLogin()   middleware/auth.js:6
  In the registration of 9 recorded routes  [All 9]
  Not in the registration of 3 other routes on `router`   [Show]
  No problem recorded inside. What it checks is not established.
```

A problem keeps its home. The part is a view: it links to problems wherever they live and
adds the entries behind each function. A route shows the registered functions of its own
lines and of its object. The repair packet carries the same facts in the fields that
[05](05-agent-packet.md#4-decisions) reserved.

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. People
and the Agent get the same wording in one change.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane.
Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy) and
[saved results](../../architecture/saved-results.md#the-two-readers).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract)
and [05-agent-packet](05-agent-packet.md#4-decisions).
Read [registered functions](design.md#24-registered-functions), [impact](design.md#impact-what-to-repair-first),
[page requirements](design.md#4-the-report-for-people), [packet](design.md#agent-packet)
and [guidance structure](../../standards/agent-skills.md#progressive-disclosure).

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
No new saved field: this step reads rule 3 as 06 wrote it. Homes, cards, the three totals and
SARIF results stay as [03](03-shared-cards.md) and [04](04-saved-cards-and-sarif.md) made them.
The v1 packet keeps its closed shape. A registration gives no status and no home. A tie is
never shown as a call. An entry is never called protected because a function is registered.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `A/{registration_view,registration_view_test}.go` | Group rows by definition, join problems by span, count entries and outcomes. No presentation text. |
| N | `C/{registration_context,registration_context_test}.go` | The Agent's own grouping, join by span and counts from the saved rule. It cannot import the scanner. |
| N | `R/{registrations,registrations_test}.go`, `R/testdata/registrations-section.html` | The part, its rows and rosters. |
| M | `R/{review,homes,html,html_types,text}.go`, `R/report.html`, `R/report-sort.js` | Part order, route lines, links, filters and the text output. |
| M | `C/{packet_v2,packet_context,packet_shared,wire_shape}.go`, `C/packet_v2_test.go`, `agent/cli/{scan_packet_v2,scan_packet_shared}_test.go` | Fill the reserved fields within the limits of 05. |
| M | `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json` | The inner shape of the reserved fields. |
| M | `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/shared-code.md`, `agent/install/shared_code_guide_test.go` | What a registration means for a repair and its order. |
| M | `docs/scan/{README,glossary,interpreting-results,running-scans,nextjs-support}.md` | The new part, its words and its limits. |
| M | `scan/cli/{shared_code_test,registrations_test}.go` | End-to-end journeys on the fixtures of 06. |

**Excluded** · No scanner or adapter edit, no saved field, no model request, no SARIF result
for a registration, no status. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **One row for each registered definition, with its lines under it.** Group the saved rows
  by definition. An inline function is its own definition. Sort the part by the key of
  [impact](design.md#impact-what-to-repair-first): worst active outcome of the problems inside,
  then entries with an active outcome, then all entries, then file and offset. For a registered
  function with an active problem inside, both numbers are the entries behind it. A function
  with a problem inside therefore stands above one that is only registered.
- **Unknown reach is a limit, not zero.** The count behind a function holds only the entries
  of the two ties of 06. An untied function says “Entries behind it: not established” and
  stands after every row of the same worst outcome with a known count, in this part, in the
  list “Repair once, check each caller” and in `repair_order`. Untied rows of function entries
  on one object are one line of the part and one item of the list, “`gql` · 2 function entries handed to it, 2 with
  problems inside · Entries behind them: not established”, with a link that opens them. A
  single such row stands alone, as `publicScope` does.
- **Find the problems inside by position.** A use belongs to a registered definition when
  its sink lies inside the definition's span in the same file and digest. This covers a
  function, a class with all its methods and an inline function with one rule. It needs no
  name. The problems keep their homes: a shared card when two entries reach the line,
  otherwise the entry that reached it. The row links there. The problem's own page gets one
  line back: “Inside `publicScope()`, which is registered. See its entries.”
- **Count the entries behind a function honestly.** Use these words and no others.

  | What is known | Wording |
  | --- | --- |
  | Tie by own lines | “In the registration of N recorded entries” |
  | Tie by the same object | “Handed to `bus`. N recorded entries are registered on `bus`” |
  | Objects handed to that object | “and M on objects handed to `bus`” |
  | No tie | “No recorded entry shares its line or object. Entries behind it: not established” |
  | A `placement` from an existing reader | “Runs before the handler (read from the registration order)” |
  | A `placement` from the model, after 08 | “Runs before the handler (model answer)” |
  | Limit `conditional` | “Handed over inside a branch or loop: it may not be registered on every run” |
  | Limit `object_unresolved` | “The object could not be followed to one binding: entries on other names of it are not counted” |
  | Limit `definition_unresolved` | “The value handed over could not be followed to a function of the project” |
  | Limit `lines_left_out` | “N more lines that hand it over were not saved” |
  | Limit `entries_left_out` | “The roster of `bus` was cut: N more entries were not saved” |
  | Scan-wide `untied_left_out` | “N more untied rows were not saved in this scan” |

  A row with `conditional` or `object_unresolved` never contributes to a count without its
  limit beside it, in the part, in the list and on the route.

  Without a placement every row ends with “Whether and when it runs is not established.”
  Every row without a problem inside says “What it checks is not established.” Counts name
  the kinds when they are mixed: “12 entries · 9 routes · 3 function entries”.
- **Compare inside one object, never across.** For a function tied by own lines, the other
  entries on the same object are its neighbors: “Not in the registration of 3 other routes
  on `router`”. Show ten and a link to the roster of the object. This replaces the earlier
  comparison of all routes in a folder: an object is what the code itself groups by, in any
  framework. No comparison for a function tied by the object, for an untied one, or when the
  roster carries `entries_left_out`. The sentence states a fact of the registrations. It is
  no finding and names no missing protection.
- **A route shows its own registered functions.** Under each entry: the functions of its
  own lines, in source order, and one line for its object, “7 functions are handed to `app`”,
  with a link. Never copy the whole list of an object under each of its entries.
- **Fold what is only context.** Untied rows without a problem inside and the count of
  values from packages are folded behind their numbers. A cut of a budget is said in the
  words of the table above.
- **The packet.** Fill `registrations` and `objects` once for each response with the rows and
  objects of the requested entries and of the selected items' enclosing definitions, in the
  [shape below](#the-packet-shape). The Agent builds its grouping, join by span and counts
  itself in `C/registration_context.go`, because it cannot import the scanner. It must give
  the page's numbers on the same input (07.5). The schema of v2 gets the inner shape in this
  change. The notice for rule 3 is one sentence: “Only recorded registrations
  are shown. Whether they run and what they check is not established. Others may exist.”
  Omit the old middleware notice of v1 for rule 3 and add no string to v1's closed list.
- **Repair order.** A registered definition with an active problem inside enters the list
  “Repair once, check each caller” of [03](03-shared-cards.md#4-decisions) and `repair_order`
  of the packet, with the entries behind it as its count and the words of the table above.
  Its `repair_order` row is `{"kind":"registered","id":<fn:v1: ID>,"worst":…,"entries_active":N,"entries_total":N,"count_source":…}`
  with both numbers equal and `count_source` as on its context row, or both numbers and
  `count_source` null when not established.
  The guide says: repair the function once, then check each entry behind it, and do not
  assume that it runs for all of them.
- **Old reports.** Without rule 3 the part says “Registered functions were not recorded by
  this scan” and the packet keeps `null`. A newer rule shows its notice.

### The packet shape

Every key below is required in a v2 response. Null means that the report has no rule 3. The
packet keeps its conventions: paths relative to the scan root, lines from one, IDs sorted.

| Key | Type | Meaning |
| --- | --- | --- |
| `registrations` | array or null | Each saved row of [design 2.4](design.md#24-registered-functions) that the response refers to, keys unchanged, plus `definition_id`: the `fn:v1:` ID of the definition span ([design 2.5](design.md#25-identity-validation-and-compatibility)), or null with the limit `definition_unresolved`. |
| `objects` | array or null | One row for each referenced object: `id`, `label`, `path`, `start_line`, `entry_ids` (the selected entries and up to 128 others), `entries_total` (the whole saved roster), `entries_omitted`, `entries_left_out` (cut by the scanner's budget), `handed_to` (object IDs) and `package_values_total`. Numbers are integers. |
| `registration_context` | array or null | One row for each registered definition with a known span, below. A row with `definition_unresolved` appears only in `registrations`. |
| `registration_ids`, on an entry | array or null | The rows tied by the entry's own lines. Empty when there are none. |
| `registered_in`, on a selected item | string or null | The ID of the smallest registered definition whose span holds the sink. |

| Key of a context row | Type | Meaning |
| --- | --- | --- |
| `id` | string | The `fn:v1:` ID of the definition span, also for an inline function |
| `name` | string or null | The display label |
| `path`, `start_line`, `end_line` | string, integer, integer | The span |
| `registration_ids` | array of strings, at least one | Its rows |
| `entries_own_lines` | integer | Distinct entries tied by their own lines |
| `entries_on_object` | integer | Distinct entries on its objects, less those whose handler it is and, for a function entry, other function entries, not already counted |
| `entries_handed_on` | integer | Distinct entries on objects handed to its objects, not already counted |
| `entries_total` | integer or null | The distinct entries behind it. The sum of the three counts, or the model's count after 08. Null when not established. |
| `count_source` | string or null | `ties`, `model_application` or `model_scan` (after 08, “application not identified”), null when not established |
| `placements` | array | `{"registration_id","source","runs","reach"}` for each of its rows that has a placement. Empty when none. |
| `limits` | array of strings | The limits of its rows, and `untied_left_out` when the scan cut untied rows |
| `outcomes` | object | The problems inside by status, counted by use |
| `kinds` | object or null | The entries behind it by kind, when the kinds are mixed |

The worked example is the row “Handed to `bus`. 2 recorded entries are registered on `bus`”
of the wording table, for the code of [06 section 0](06-middleware.md#0-capability). The
saved `site` and `definition` of the row are abbreviated to one key each.

```json
{
  "registrations":[{"id":"reg:v1:17…","site":{"kind":"value"},"definition":{"name":"check_token"},"definition_id":"fn:v1:5c…",
    "object_id":"obj:v1:9a…","entry_ids":[],"placement":null,"limits":[]}],
  "objects":[{"id":"obj:v1:9a…","label":"bus","path":"app.py","start_line":1,
    "entry_ids":["e1","e2"],"entries_total":2,"entries_omitted":0,"entries_left_out":0,
    "handed_to":[],"package_values_total":0}],
  "registration_context":[{"id":"fn:v1:5c…","name":"check_token","path":"auth.py",
    "start_line":4,"end_line":9,"registration_ids":["reg:v1:17…"],
    "entries_own_lines":0,"entries_on_object":2,"entries_handed_on":0,
    "entries_total":2,"count_source":"ties","placements":[],"limits":[],
    "outcomes":{},"kinds":null}]
}
```

The context row of `publicScope` has the three counts at zero, `entries_total` and
`count_source` null and `outcomes` `{"needs_review":2}`: the row “Entries behind it: not
established”. Its `repair_order` row has `entries_active` and `entries_total` null and stands
after every place of the same worst outcome with a known count.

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
| 07.1 | The four parts stand in the stated order in HTML and text. The three totals of 03 are unchanged on the same input. | `TestReportPartOrder`, existing `TestHomesOutputs` |
| 07.2 | Each state of the wording table renders with exactly its words: own lines, same object, objects handed on, untied, placement from a reader, each of the five limits and the scan-wide cut. A row with `conditional` or `object_unresolved` shows its limit beside every count it adds to. Untied rows of function entries on one object form one line. No row says that a function ran or protects. | `TestHTMLRegistrations`, `TestRegistrationsText` |
| 07.3 | A problem inside a function, a method of a registered class and an inline function is linked from its row and links back. Its home, status and card are the same as without the part. | `TestRegistrationProblems` |
| 07.4 | A function in the registration of two of five entries on one object lists the other three as neighbors. No comparison for the object tie, the untied row or a cut roster. | `TestRegistrationNeighbors` |
| 07.5 | A selected item and an entry without work carry their rows, objects and context in v2, valid under the extended schema and the shape of section 4, with totals and omissions at each limit and the limits of each row. On shuffled input the Agent's `entries_own_lines`, `entries_on_object`, `entries_handed_on`, `entries_total`, outcomes and `repair_order` equal the page's numbers and order. Old data gives `null`. v1 bytes are unchanged. | `TestPacketV2Registrations` |
| 07.6 | In the list, the part, the text and `repair_order`: a registered function with an active problem and 140 entries tied through its object stands above a card with two callers of the same outcome. A registered function with 10 tied entries stands above a card with 50 entries of which 3 have an active outcome, where ordering by all entries would reverse them. An untied registered function of the same outcome says “Entries behind it: not established” and stands after both. | `TestRepairOrder` |
| 07.7 | Links work with keyboard, script off, print and filters. A roster of 2,000 entries opens within the page budget of 00. Hostile names render literally. | Navigation audit and `TestHTMLRegistrations` |
| 07.D | A reader can tell a registration from a problem, explain the entry count of one function and say what is not established. | [User guide walkthrough](README.md#user-guide-walkthrough) 07 |
| 07.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 07.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 07.** From the scan index follow “Middleware and registered
functions” to one function with a problem inside, to its entries and back. Then start at
a route and reach the same function. Compare with an older report. Replace the sentence
that says middleware is not listed, and the CLI sample. Check the glossary, the Next.js
page and the Agent guide against the wording table.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Use the blind fixtures and the capture of 06. Build the remaining states with neutral
records. Compare expanded member sets and exact sentences, never a screenshot alone. In
`TestRegistrationProblems` put one problem in a function reached by two entries (a card) and
one in a function reached by one (local), both registered. Expect two links and two unchanged
homes. In `TestPacketV2Registrations` use 129 entries on one object and a selected entry
past the cutoff. Validate every reference and both omitted counts.

**Sample audit.** On the pinned applications of the [06 inventory](06-middleware.md#7-test-strategy)
read each row of the part against the source and record wrong, missing and unclear rows.
For the NestJS gateway check that the problems inside `publicScope` are linked from its row
and that the row names no entry it cannot show. Sample names stay in the audit.

**Use and cost** · Build the view once from the saved rule. One roster for each object.
Count rows, links and bytes added to the page and the packet. Measure the page with the
largest roster. Run [00](00-performance.md#7-test-strategy) before and after. Use
`go test ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli ./agent/install -count=1`
for the focused run. Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Fail the part order and one row of the wording table on the capture of 06.
2. Build the view in `A` and the Agent's own in `C`: group, join by span, count. Compare both on shuffled input.
3. Render HTML and text together. Add route lines, rosters and neighbors.
4. Fill the packet fields and extend the v2 schema. Replay old and new packets.
5. Update the guides and the installed guidance. Run both audits, parity and performance.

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

- Pending owner decision 14: whether middleware is a part of its own, as written here, or
  lives inside the shared code part, as on the owner's mock-ups, with “also used by” and
  “similar routes without it” on the cards. Switching to three parts changes the page layout
  of this step (section 0's sketch, the part order of section 4, 07.1 and the walkthrough).
  It changes no saved field, no packet key, no count and no repair order. Do not build the
  page until the owner has decided.

Report any contradiction with an owner decision before proceeding.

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
Look for a sentence that says a registered function ran or protects an entry.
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
