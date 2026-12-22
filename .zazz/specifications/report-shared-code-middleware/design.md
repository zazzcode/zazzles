# Shared code in Code Scan results and reports · Detailed design

## Why we need this

When many routes use the same function, the report can scatter its evidence across
callers or fold it under one route. Neither view makes it easy to see all the work in
the function and the differences between callers. The saved results, report and repair
Agent need one answer to which records belong together.

A reader starting at a route should see what needs attention there, including links to everything recorded elsewhere that concerns it. A reader starting at a
function should see which lines, values and routes need separate checks. Both views and the repair packet use the same membership.

[Research and measurements](research-scan-data.md) · [Current saved results](../../architecture/saved-results.md) ·
[Current findings format](../../../docs/scan/findings-schema.md)

## 1. What changes

The scanner already records individual uses and decisions. This design changes the
algorithms that associate those records with source definitions, compute membership,
validate references and prepare the outputs. The analysis rules that identify findings,
the decision model inputs and the interpretation of answers are unchanged.

A card is a way to read related records. Each record retains its finding, use, entry, invocation, status, decision, request bytes, evidence, links, strategy and
verification history. No card confers protection or closes work. Steps 01 to 07 need no additional model request.
The optional [step 08](08-registration-question.md) adds one closed question about registered functions and changes no finding.

| Reader starts at | First answer | Next action |
| --- | --- | --- |
| Totals | How many problems need attention at each of the three homes? | Jump to the highest priority problem or a part. |
| Route | Which problems are local, which are shared, which settings might apply? | Follow a status link to the relevant problem and back. |
| Function | Which lines and values differ across callers? | Open the evidence for one caller. |
| Packet item | Where is its home and what else should I check? | Inspect the other callers and verify each item independently. |

For example, 70 outbound records and 42 logging records can describe **two problems in one function reached by 42 routes**. A page with two separate operations in
the same file may instead need two cards. The deciding fact is the enclosing definition.

### How the scanner recognizes shared code

**Why we need this.** A fingerprint answers “Is this the same source location?”
A separate count answers “Do several entries reach it?” Matching names or identical
source text could merge independent copies. Counting records could turn one busy
route into several callers.

1. **Locate the operation.** Tree-sitter supplies syntax nodes and byte positions.
   The language adapter associates source evidence with a recorded use and its entry.
   The scanner identifies the operation by file, file digest and exact byte range.
   Keep the existing [place ID](research-scan-data.md#how-well-does-code-scan-recognize-shared-code-today)
   for links. An edit elsewhere in the file can change its digest. This ID describes
   one source snapshot and makes no promise of continuity across edits.
2. **Establish sharing.** Count distinct recorded entry IDs at that operation in the
   selected scan. If A contributes two uses and B contributes one, there are three
   records and two callers. A alone gives one caller. Apply the exceptions in
   [section 3](#3-assigning-homes-and-counting-problems) when assigning the home.
3. **Identify the enclosing definition.** Step 02 records a separate [function ID](#25-identity-validation-and-compatibility)
   using the definition's full range. Step 03 groups qualifying operations with that
   ID. If A and B reach one line and B and C reach another, one card lists A, B and C.
   Only B links to both lines. A third line reached by A alone stays local. If A and
   B each reach only a different line, the function can have two callers and no
   shared operation. Keep both lines local.

No syntax node, function ID or matching name establishes an additional caller.
[Step 02](02-functions.md#7-test-strategy) checks source against the saved caller sets.
[Step 03](03-shared-cards.md#7-test-strategy) checks those sets against the page.
This separates an unrecorded relationship from one lost during presentation.

### Shared code across languages

**Why we need this.** A class, object, service or module may contain several independent
operations. Two callers can use the same service without executing the same method.
Conversely, two different objects can run code from the same definition. A common
report needs a rule based on the code that the scan actually recorded.

| Concept | Question it answers | Evidence used |
| --- | --- | --- |
| Entry | Which route, event or other entry reached this operation? | Recorded entry ID, even when labels coincide. |
| Operation | Which exact part of the source do these records describe? | File, revision digest and byte range. Sharing is decided here. |
| Enclosing callable | Which function or method contains the operation? | The innermost callable, with a name or without. A card groups the sites of its [block](07-middleware-report.md#the-block-of-a-function): a callback is part of the function around it. |
| Owner | Where is that callable declared? | A class, object binding, service, module, receiver or type can qualify the display name when the adapter can prove it. |
| Registration | Where is a function handed to other code, and which entries share that line or object? | A recorded line and its tie. A registration by itself never transfers ownership of an operation and never shows that the function ran. |

The technical term **callable** includes a function, method or bound closure. For readers
prefer “function or method” or the actual qualified name. The saved `functions` table
and `function_id` in section 2.2 refer to enclosing callables. Keep these separate from
the existing `Callable` and `DispatchBinding.CallableID` in `scan/internal/analysis/entries.go`,
which describe dispatch to an entry handler. The handler and enclosing method can differ.
No new owner ID, class directory, runtime object identity or service graph is needed.

| Language context | Illustrative source label | How the rule applies |
| --- | --- | --- |
| JavaScript and TypeScript | `calculateTotal` or `OrderService.calculateTotal` | A bound function or method has one source definition, even if callers use aliases. |
| Python | `calculate_total` or `OrderService.calculate_total` | A module function and a class method stay distinct. |
| PHP | `calculateTotal` or `OrderService::calculateTotal` | The declaring method can label a card even when the entry is a separate controller. |

**Future design considerations only.** A Go receiver method, an overloaded Java method,
a Rust associated function or trait implementation, and a Ruby instance or class method
can all be described as callables. These examples do not add language runners, tests,
delivery steps or commitments. An adapter supplies the precise definition and a useful
label. Shared logic never parses separators, requires a class, uses an object address
or chooses an implementation from the name of an interface. Overloads, overrides and
same-named definitions remain separate by source identity. An unresolved dispatch cannot
create a caller link. Where only the operation is known, retain its exact-site fallback.

**Worked example.** Suppose 20 entries reach the same operation in one service method.
Ten of them reach another operation in a second method. Show two cards with 20 and 10
entries. If the first method also has a line reached only by one caller, link to that
caller's local work without inflating either shared roster. Two different instances
using the same implementation retain each caller's separate evidence and outcomes.
These counts describe recorded uses, never every invocation of the service.

## 2. Data contract

**One owner per meaning** (owner, 2026-12-18: one language between Code Scan results and the remediation Agent). Code Scan defines
each meaning that the Agent reads once, in Go; the Agent calls it, prints the words it returns and never restates it. The Agent cannot
import `scan/internal`, because Go allows an `internal` package only below its parent, so the owner is a package at the module root,
`internal/scanmeaning`, shared as `internal/sensitivefields` is today; `scan/internal/analysis` keeps its function names and calls it.
**The owner takes saved values, never values a caller prepared** (review pass 9): each function below reads the fields as they
are saved, so the Agent passes saved rows and computes no input of its own. Step 05 puts these meanings there, on plain values:
`ProtectionAnswer`, the answer of one check (`protects`, `does_not_protect` or `not_judged`, [05](05-agent-packet.md#4-decisions));
`AnswerWords`, the words of that answer and whether the record's status and reason must be printed with them ([section 4](#4-the-report-for-people));
`OutcomeOf` with five words and keys at step 05, extended to six by [350](350-result-columns.md#4-decisions); `PrimaryType`; `ProblemKey` with `SettingTarget`; `SettingHomeOf`, the home of a setting
from its saved `setting_scope` and its configuration scope, which is only the qualifier when `setting_scope` has none (every setting of a report of this build records
`setting_scope`; nothing is inferred from scope text);
`SettingRecordName`, the name of a setting without reliable coordinates ([2.5](#25-identity-validation-and-compatibility)); and
`SettingGroupKey` ([2.5](#25-identity-validation-and-compatibility)). The packet carries each saved finding
status as Code Scan saves it, for example `confirmed_vulnerability`, which people read as Confirmed vulnerability. Step 05 preserves saved values.
Issue 350 adds `confirmed_data_exposure` and moves the following remaining copies to the shared owner — `answeredPathGroup` in `agent/internal/codescan/packet_answers.go`, the outcome of a status in
`shared_code.go` and `intake.go`, the status tests of `strategy.go` and the status list of `wire_report.go` of the same package.
The two readers of saved data keep their own checks by design ([saved results](../../architecture/saved-results.md#the-two-readers)),
such as the Protected rule of `wire_protection.go` and `wire_assessment.go`, and so do the computations that this plan has both
readers do over saved rows, each held equal by a shared corpus or a pin: the eligible count of 2.5, the registration context of 07,
and what `C/packet_homes.go` computes itself, which is the home of a record over the saved relations, the members of a setting
group (those of its application or its listed group) and the order of the groups and items. The pins of
[04.7](04-saved-cards-and-sarif.md#6-acceptance-criteria) hold these three equal to the page.

The examples are fragments. Short strings such as `u1` and `e1` stand for existing IDs. Digests and digest-based IDs are abbreviated. All file coordinates are
relative to the scan root. Keep schema 4, presentation 7 and the closed run manifest. Introduce these extensions in their own steps. Within a present
extension require the fields shown except where a field is explicitly optional or nullable. Empty collections are arrays. An absent extension means that this
build's writer had no such fact to save, never an older writer: older reports are not read ([2.5](#25-identity-validation-and-compatibility)).

### 2.1 Settings and applications

Keep the original `uses[].configuration` verbatim. Its `scope` is part of the model request, and can be an environment, directory or mount. A new sibling
`uses[].setting_scope` describes the reach of the setting. The optional application reference joins to `applications` in the report. An application is a source
project or distinct application root established by the adapter. Its label describes that boundary only.

```json
{
  "applications": [
    {"id":"app:v1:abc…","root":"shop","entry_ids":["e1","e2","e3"]}
  ],
  "uses": [
    {"id":"u1","entry_id":"e1","configuration":{"check":"csrf_disabled","scope":"project"},
     "setting_scope":{"kind":"application","application_id":"app:v1:abc…"}},
    {"id":"u2","entry_id":"e2","configuration":{"check":"directory_listing","scope":"/files"},
     "setting_scope":{"kind":"entry","entry_ids":["e2"]}},
    {"id":"u3","setting_scope":{"kind":"group","entry_ids":["e1","e3"]}},
    {"id":"u4","setting_scope":{"kind":"unknown"}}
  ]
}
```

| Kind | Producer evidence and presentation |
| --- | --- |
| `application` | A project or deployment setting, including a proven application session cookie. Keep the environment or deployment qualifier. Say “Application setting · deployment” even if recorded on just one entry. |
| `group` | A bounded directory, prefix, environment-specific subset of routes or other common registration. Say “For these routes” with exact members, or “For this scope” with the recorded qualifier when enumeration is incomplete. |
| `entry` | One proven registration, including a directory listing recorded at its individual mount. One member is required and equals the use's entry. A single selected caller does not establish this. |
| `unknown` | Missing, contradictory or unresolved mapping. Show under “Scope not recorded” in the settings part, with the recorded location and any raw qualifier. Do not include in a route's affected count. |

Only configuration uses may carry this object. Require `entry_ids` for `entry`, allow it for a `group` only with exact membership (at least two distinct entries),
forbid it otherwise. Use the raw scope as qualifier unless an adapter knows a more specific environment or mount.
For that case only, allow an optional `setting_scope.qualifier` distinct from raw scope, for
example `{"kind":"application","qualifier":"when@prod"}` on a project cookie. Require a
valid label under section 2.5 on known kinds only. Both readers enforce these constraints.
Use the effective qualifier in presentation, in the packet's `setting_scope`, in the setting target and in the key of a `group`
([setting group](#25-identity-validation-and-compatibility)); the settings of one application under several qualifiers are one setting group. An
unrepresentable qualifier makes scope unknown. An environment limiting the whole deployment qualifies `application`. A
web directory such as `public` qualifies `group` unless proved to cover the application. Both appear in part one. A path string alone cannot distinguish a single
mount from a prefix. Preserve conflicts as unknown.

Use producer evidence where it exists. In `langjs/configuration.go` distinguish the mount registration in `directoryListing` from `cookieSettings`. In
`langphp/configuration*.go` use the scope facts passed to `emitConfig`, including directory mapping gaps and the project root. These are narrowly bounded additions
to step 1. Inferring semantics from arbitrary scope text would misclassify a directory named like an environment or a session setting in a registration.

Emit an application row only for a proven root with unambiguous ownership. Use `.` for a proven repository root. Key it by root, never by `instance_id`, first
entry, path prefix alone or scan root alone. Omit the optional `application_id` when ownership is uncertain, including two applications sharing an indistinguishable
root. Members may be empty. Require disjoint member sets and that explicit scope members belong to the cited application. Do not require an incidental carrier to be
a member for a broad setting. Separate known applications in part one. Otherwise display “Application not identified” once and link to “Settings in this scan”
without attributing them to every route. A blanket assignment would cross project boundaries.
An `applications` row is a settings fact only. The groups of entries that
[step 08](08-registration-question.md#4-decisions) offers the model are built from saved objects and folders and are not
`applications` rows.

### 2.2 The function containing an operation

Save definitions once in optional `functions`. A use can reference one with `function_id`.

```json
{
  "functions": [
    {"id":"fn:v1:abc…","name":"Notifier.send","sha256":"0123…",
     "span":{"file":"src/events.ts","start_line":12,"end_line":45,"start_byte":290,"end_byte":1390}}
  ],
  "uses":[{"id":"u5","function_id":"fn:v1:abc…"},{"id":"u6","function_id":"fn:v1:abc…"}]
}
```

Use the smallest definition enclosing the entire sink in the same file and revision. For a method, qualify with its proven declaring owner where available. A uniquely bound local
arrow, lambda or closure can take its declaration's name. A bare anonymous callback is no reason to move a handler's work to the wrapper that receives it. Stop at
an unnamed callable boundary, always: that callable is a definition of its own, labelled by its file and line as its entry is, `function (no name) (server.js:12)`. A rule that continued past it for callbacks that run at once would need a list of library methods, and that list grows with every review ([02](02-functions.md#4-decisions)). The row of a callback names the function directly around it (`parent_id`), and the row of a function that another returns names that one (`returned`), so that a card can hold the whole [block](07-middleware-report.md#the-block-of-a-function) without a list. No unique holder, top-level code or unavailable syntax means no reference. A present
table with no reference means “Function unknown or outside a function”. An absent table means “Function not recorded”.

The language adapters already own syntax and bindings. Capture spans while those trees are alive, using a lexical stack or a single ordered walk over sink positions
per module. Carry the result through final use assembly without feeding ID, context or request builders. Intern only referenced definitions after selection. Reject
inconsistent references at one operation. Parsing a saved title loses assigned names. Reading the checkout again can read another revision.

### 2.3 Cards and included pages

Keep `shared_code.places` for tools that read operations, transfers and wrappers. Rule 1 retains its meaning. Step 3 uses an in-memory projection. Step 4 writes
rule **2**, with required `cards` and `included_pages` arrays alongside `places`. No second list of callers is necessary. A place's entries name the use IDs, and
each use joins to exactly one finding.

```json
{
  "shared_code":{
    "version":2,
    "places":[
      {"id":"place:v1:a…","role":"operation","location":{"file":"src/events.ts","start_line":18},
       "entries":[{"entry_id":"e1","use_ids":["u5"]},{"entry_id":"e2","use_ids":["u7"]}]},
      {"id":"place:v1:b…","role":"operation","location":{"file":"src/events.ts","start_line":40},
       "entries":[{"entry_id":"e1","use_ids":["u6"]},{"entry_id":"e2","use_ids":["u8"]}]}
    ],
    "cards":[{"id":"card:v1:c…","function_id":"fn:v1:abc…",
              "place_ids":["place:v1:a…","place:v1:b…"]}],
    "included_pages":[]
  }
}
```

Each place must resolve to a single definition across all known references. When some uses lack a reference, use the one consistent recorded definition for the
place. A card without `function_id` contains exactly one operation place. An included page row is
`{"place_id":"place:v1:d…","owner_entry_id":"e1","direct_entry_id":"e2"}`. It replaces a card for that place. Configuration members take the scope path first and
never enter a card, even on a mixed span. Rule 2 states two predicates apart. A place row is rule 1's row without its active filter, so shared operation
places with only quiet statuses have rows too; rule 1 omitted these. A place is eligible for a card when two entries have a non-setting use there; a place of
settings only stays a row and is in no card. Existing place IDs and the other roles stay stable.

The function table can include functions without cards. Rules 2 to 4 give a card to the operations of a function that two entries reach and leave a single-entry
operation of the same function at its route. From rule 5 a card is one code item, as a route is (owner, 2026-12-22): it holds every operation of its function, and
each problem shows the entries that reach it ([2.5](#25-identity-validation-and-compatibility)).

### 2.4 Registered functions

**Why we need this.** A function that the application hands to other code can run for many
entries that never call it. The saved report has to say where it is handed over and which
entries stand beside it, for any framework, without a reader that knows the framework.

[Issue 350](350-result-columns.md#4-decisions) owns rule **3**. It keeps rule 2 membership,
splits repair counts into Vulnerable, Exposed and Poor practice and defines the six outcomes for both readers.
Its counting, display and priority rules supersede the earlier report examples once 350 lands.

Step 6 owns rule **4**. It keeps rule 3 cards and adds two required arrays, `shared_code.registrations` and `shared_code.objects`. This replaces the unbuilt
[06c section 7](../scan/remediation-strategies/06-shared-code.md#7-semantics-middleware-definitions-06c), including its proposed version number, role storage and
sibling lists. Sections describing the implemented 06a and 06b remain historical contracts. [Step 06](06-middleware.md#4-decisions) owns the rules of collection, including the two that keep rows meaningful: no row from inside an entry's handler or from a class whose methods are entries, apart from the marks on them, which are the entry's own lines, nor for a definition that holds the handler of an entry with a registration of its own; and two function entries are never tied to each other.

```python
bus = Pipeline()                    # app.py line 1
bus.before(check_token)             # line 2
bus.route("/orders", list_orders)   # line 3, entry e1
bus.route("/pay", pay)              # line 4, entry e2
```

```json
{
  "shared_code":{"version":4,
    "objects":[
      {"id":"obj:v1:9a…","label":"bus","binding":"app.py:1-1@0-3",
       "entry_ids":["e1","e2"],"entries_left_out":0,"entries_outside_selection":0,"handed_to":[],
       "package_values":{"total":0,"lines":[]},"unresolved_values":0}
    ],
    "file_digests":[],
    "registrations":[
      {"site_kind":"value","site":"app.py:2-2@18-41","name":"check_token","result_handed":false,
       "definition":"auth.py:4-9@80-225",
       "object_id":"obj:v1:9a…","object_tie":"all_entries","entry_ids":[],"placement":null,"limits":[],"lines_left_out":0}
    ],
    "untied_left_out":0,"untied_without_object":0}
}
```

| Field | Meaning |
| --- | --- |
| Location | A string `<file>:<start line>-<end line>@<start byte>-<end byte>`, lines one-based and the end byte exclusive: `site`, `definition`, an object's `binding`, the `line` of `handed_to` and the `lines` of `package_values`. A `definition` in the site's file leaves out `<file>:`, as `4-9@80-225`, and a definition in another file names it; the long form never names the site's file. The digest of a location's file is the `sha256` of its row in the report's `files`, or, for a file that `files` does not list, such as a configuration file that holds a `text` site, the `sha256` of its row in `shared_code.file_digests`. |
| `file_digests` | On `shared_code`: `[{"file","sha256"}]`, sorted by file, one for each file that a location names and `files` does not list, and no other. Usually empty. |
| `registrations` | In source order: by site (file, start byte, end byte, start line, end line), then `site_kind`, then definition, then `result_handed` (false first), then `object_id` (null first). Two equal rows are one. A row saves no ID: each reader derives `reg:v1:` from the row ([section 2.5](#25-identity-validation-and-compatibility)) and refuses a second row with the same ID, such as a copy that differs only in a line number. |
| `site_kind` | `value` (the name stands as a value, or a mark or base clause on the definition), `inline` (a function written in the call), `text` (a full name in a string or in a file that is no program) or `reader` (supplied by an existing reader, with no line that hands the function over). |
| `name`, `definition`, `result_handed` | The function, method, class or inline function of the project: its display name or null, and its location. `result_handed` is true when the line calls it and hands over the result of the call, as in `app.use(limit(10))`. Never null: a value that names no definition is the count `unresolved_values` of its object, not a row. |
| `object_id` | The object the call is made on, or null. An object row is saved once, only when a saved row names it (by `object_id` or a placement group), and holds the entries whose own lines name it; `handed_to` lists only saved objects. |
| `object_tie` | Which entries of the object row the row is tied to: `none`, `all_entries`, or `not_function_entries` (those not of the kind `function`: the row of a function entry, as the same object alone never ties two function entries to each other). A settled group can hold function entries: they are members like routes ([step 07](07-middleware-report.md#2-invariants-and-cross-branch-contract)). Any value but `none` needs an object and reaches at least one of its entries. A row states its ties: a reader reads them from `entry_ids` and `object_tie`, never from the object row for a row whose `object_tie` is `none`. |
| `entry_ids` | The entries tied by their **own lines**: the registration of the entry or a mark on its handler. Entries tied through the object are those of the object row that `object_tie` names. When an existing reader adds entries (`placement` with the source `reader`), `entry_ids` holds the own lines and the entries that the reader records, and the `reach` `these_entries` says that the reader records every one of them. A tie by the same object stays on the object row, which `object_tie` names, and is never mixed into `entry_ids`: proven and unproven entries stay apart (the Owner bar of step 06). |
| `placement` | Null, or `{"source":"reader","runs":"before_the_handler","reach":"these_entries","group":null,"order":0}`. `source` is `reader` or `model`. `runs` is `before_the_handler`, `after_the_handler`, `is_the_handler` (the function is itself the handler of an entry), `not_for_requests` or `cannot_tell`, and from rule 5 ([step 07](07-middleware-report.md#2-invariants-and-cross-branch-contract)) also `called_inside_handlers` (handlers call it in their own code) and `answers_unmatched_requests` (a fallback, which answers only requests that no recorded entry handles), which only the source `model` writes and which settle no entry. `reach` is `these_entries`, `group` or `cannot_tell`. `group` is null unless `reach` is `group`, which only the source `model` writes: then `{"by","object_id","path","kind"}` names one group of entries of one kind that [step 08](08-registration-question.md#4-decisions) listed, with `by` `object` (the row's object and objects handed to it), `named_object` (another object, by `object_id`) or `folder` (by `path`). Both readers count its members again from the saved rows. `order` is a number only from a reader that knows a whole chain. |
| `limits` | A sorted subset of `conditional`, `object_unresolved`, `lines_left_out`, `entries_left_out` and `files_unread`. 06 does not set `entries_left_out`. |
| `lines_left_out` | On a row: the further lines of the same definition after the budget of 64, more than 0 exactly with the limit `lines_left_out`. |
| `unresolved_values` | On an object: the values handed to it that name no definition and no package. A name that the language binds in every module, as Python's `__name__`, is a value of the language and not counted; each language decides it by its own grammar and runtime, never by a framework. |
| `untied_left_out`, `untied_without_object` | On `shared_code`: the untied rows cut by the budgets (64 in a file, 512 in a scan), and the untied lines without a positive sign, counted and not saved. |
| `entries_outside_selection` | On an object: the number of its entries that `SelectEntries` removed. Zero in a scan of all entries. The page then says that they are not shown, never that no entry shares the object. |
| `handed_to` | On an object: `[{"object_id":"obj:v1:…","line":"app.py:6-6@90-120"}]` for each line that hands this object to another one. |

All keys of a row are required. Go fills everything except a `placement` with the source `model`, which only [step 08](08-registration-question.md) writes.
A `placement` with the source `reader` comes from the existing Express and Next.js readers and from no new one. There is no list of framework phases: the
values of `runs` describe an entry of any kind, a route, a resolver, a service method or a queue handler.

A registration describes a line. It does not prove that the function is invoked for any request. It is no finding, gives no status and never makes a result
Protected. It stays out of ID inputs, dispatch, `EntryAccess`, controls, gaps and request serialization. A function that checks the login protects, at most, its
own claim, and what it checks is not read here.

Save one roster for each object and never one for each row. A function handed to an object with 2,000 entries costs one reference. A function in the registration
of twelve routes is twelve rows with one entry each. The reader groups rows by definition. Join a registered definition to problems by position only: a use belongs
to it when the sink lies inside the definition's span in the same file and digest. Never join by name or by a list of routes. From rule 5 an entry of a row's `entry_ids` (source
`ties`), and an entry that a saved placement of the source `model` settles (source `model`: before or after the handler, with `these_entries` the entries of
the row's object that `object_tie` names, with `group` the group's members), stands behind the place: it is listed with the card's callers, marked by its
source, has no result of its own, and [section 3](#3-assigning-homes-and-counting-problems) counts it. An entry tied only by the same object, without such a
placement, is a fact and a count on the object, never an entry behind the place ([step 07](07-middleware-report.md#2-invariants-and-cross-branch-contract)).

Budgets are 64 saved lines for one definition, 64 untied rows for one file and 512 untied rows for one scan. The scan-wide cut is `shared_code.untied_left_out`.
A language applies the budgets of a definition and a file; the scan applies the budgets of a file and of the scan once, after the languages merge. A row is untied
when it states no entry: an empty `entry_ids` and the `object_tie` `none`. The scan's last budget and both readers count the same rows. Count the two arrays and
every reference against the existing reader budgets. `SelectEntries` keeps only present entry IDs on objects and rows.

For presentation, a card may list as a fact the entries on the same object that do not have the function in their own lines. The list gives no status and no
Review; the comparison that can is [step 11](11-route-checks.md). Show ten with an exact remainder and a
link to the roster of the object at the fragment `review-object-` followed by the hexadecimal part of the object ID. No comparison across objects, folders or
applications, and none when a roster is cut. Say “Registered” and “Handed to”, never “runs”, unless a placement says so. Then name its source. Beside a route
stand only the rows whose `entry_ids` hold it and the rows that a model placement settles for it; the other rows on its object are one count with a link
to the roster.

### 2.5 Identity, validation and compatibility

Use lowercase SHA-256 over compact Go JSON arrays of the following ordered values, prefixed on output by the indicated ID prefix. A coordinate means file, file
digest, start byte and exclusive end byte, in that order. Lines are one-based. Keep `SharedPlaceID` unchanged.

| Prefix | Hash input |
| --- | --- |
| `app:v1:` | `["application",root]` |
| `fn:v1:` | `["function",file,digest,start,end]` |
| `card:v1:` | `["card",function_id]` or `["operation",place_id]` |
| `obj:v1:` | `["object",file,digest,start,end]` of the place that binds the object |
| `reg:v1:` | `["registration",site kind,site file,site digest,site start,site end,definition file,definition start,definition end,result_handed,object ID or null]`: one line that hands a function over and the result of calling it, or names two objects, gives two rows. Not saved: each reader derives it from the row, with the site's digest from `files` or `file_digests` ([section 2.4](#24-registered-functions)) |
| `prot:v1:` | `["protection",file,digest,start,end]` of a protection line: the saved span of an access source or, for a registration, the row's site. Written in the packet by step 05 with these coordinates in the row, so that both packet readers recompute it |
| `setting:` | `["application",application ID]`, `["group",qualifier or null,sorted exact entry IDs or null]` or `["unknown",problem]`: the key of a setting group, defined below. Computed by the one function of [section 2](#2-data-contract), which the page and the packet call, so step 01 saves nothing new |

**Setting group, one definition for the page, the packet and the index.** A setting group is one group of the settings part, and the
same set of records is one `setting` item of `repair_order`, one `setting` line of the index and one `setting_groups` row of the packet.
Step 03 built it as `analysis.SettingGroupKey`, which step 05 moves to `internal/scanmeaning` ([section 2](#2-data-contract)); the page,
the pin of 04 and the packet use its key, `setting:` and the hash above, as the group's ID, and no reader has a second recipe. An
`application` setting is in the group of its application, whatever its qualifier: one application with settings under `project`,
`deployment` and `when@prod` is one group, and the application ID is empty when the application is not identified. A `group` setting
is in the group of its qualifier and its exact members. A setting whose scope is not recorded (`unknown`) is a group of its own
problem: `problem` is its `zazzlesProblem/v1` key, so the records of one problem are one group; a setting without reliable coordinates
has no key and is named by `scanmeaning.SettingRecordName` from its saved fields: the text `record`, its finding ID and its occurrence
among the records of that ID, ordered by use ID, entry ID, invocation context ID, sink file, start line and sink text, ties in saved
order. A report of this build has unique finding IDs, so the occurrence is 0 there; the order matters only on the plain values of the
function's table test. A single mount (`entry`) is in no group: it stays at its entry. Each record keeps its own kind, qualifier and members in its
setting target and its `setting_scope`. The members of a group are the members of its application or the listed members of a
`group`; any other group, an application not identified included, has no recorded members: its reach is not recorded, its counts
are null and it stands after the known counts. The prefix has no version part because the key is used as 03 built it; a later
change of the hash input takes `setting:v2:`.

Names are display labels. Accept valid, nonempty single-line labels up to 120 Unicode characters without control or line separator characters. A writer unable to
supply a valid function label omits the reference. Use the existing safe path, digest, and span checks. Cross-check file digests wherever available. A function
reference must contain the sink. Require unique IDs, no unused definitions, no dangling references, sorted unique ID lists and tables by ID, included pages by place
ID, and the existing order for `places`. Count all new tables and references against existing reader budgets. For rule 4 both readers also check that every
object and entry reference resolves, that a row with entries of its own lines or an object is not counted as untied, that each kind and limit is a known value,
that a `placement` has a known source and values, and that every location in a file that `files` lists lies within that file's lines and bytes.

**Eligible for a card, one definition.** Under rules 2 to 4 an operation is eligible when two or more entries reach it. Under rule 5
([step 07](07-middleware-report.md#2-invariants-and-cross-branch-contract)) the unit is the **function** whose
[block](07-middleware-report.md#the-block-of-a-function) holds the operation: the innermost recorded function, or for a callback the function around it, and
the operation itself when no function is recorded. A function is eligible when two or more distinct entries stand behind it, without the function entries of its own
block, or when two or more entries reach one operation in it. The entries behind it are the union over its operations of three sources: `roster`, the entries that reach them with a record that is no setting; and, by the registered definitions behind each
operation, `ties`, the rows' `entry_ids`, and `model`, the entries that a saved model placement settles
([section 2.4](#24-registered-functions)). A row counts for the function that its line hands over: the definition itself, or with `result_handed` the function that
the definition returns, and then never the definition's own code. When the function that is handed over returns one of its own (a row of `functions` with `returned` names it), neither
has the entries, and no function further in ever has: the rows do not say which of the two a request runs. The definitions behind an operation are the registered definition that the function of its block is
(its rows without `result_handed`) or that returns this function directly (its rows with `result_handed`), and the same for the function of each function entry that reaches it, so
that the entries behind a registered caller stand behind the helper it calls
([table](07-middleware-report.md#who-gets-the-entries-of-a-registration)). A registered class, or a registered function around a named one, gives its entries to no other function inside its span: the code does not
say which one runs. A tie by the same
object alone counts for no home. When exactly the two entries of an included page reach a function, it is on no card: an operation that both reach is on the
page, and one that a single entry reaches stays at that entry.

An eligible function has one card, with the `places` row of **every** operation in its block, also of one that a single entry reaches. `count_sources` and
`entries_by_source` hold the distinct entries of each source for the function. The scanner and the Agent each implement the rule once over the saved rows, from
this definition (a reader's check that [section 2](#2-data-contract) names), and the shared corpora compare the two. Both count what the saved rows hold and
require equality: a cut of the scanner is the row's limit beside the count, never a tolerance of it. Both readers require exactly one card or included-page
relation for each such place and reject any other. The key of a problem does not depend on its card. The scanner's `A/homes.go` writes the
cards; the Agent only follows the saved cards and the saved index.

| Boundary | Responsibility |
| --- | --- |
| Writer | `analysis.AnalysisReport` and the relevant use and entry types. Emit facts only on new scans. Keep `configuration`, existing access, gaps, invocation controls and input stages outside this change. Compare exact serialized model requests, including `wireInvocation`. |
| Scanner | `analysis/saved_wire.go`, `ReadSaved` and `validateSavedWire` check presence, types, keys and limits. `ValidateSaved` and `validateSavedSharedCode` check relations and recompute the rule of this build. `report.ValidateSavedGroups` still validates the saved folds. |
| Agent | `agent/internal/codescan/wire_scan.go`, `decodeReport`, `wire_report.go`, `index`, and `shared_code.go`, `validateSharedCode` check the same new fields, references and coverage constraints on independent wire types. Read primary type IDs where needed. Use a shared corpus of valid and mutated JSON through both CLIs. |
| Published contract | Change `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md` and both readers in the field's first PR. Exercise schema, scanner `saved_schema_test.go` and Agent `wire_shape_test.go`. Keep `scan-run.json` closed. |

Both readers check each operation of an eligible function (above) against the saved uses at that span, including omitted places, and require exactly one matching card or
included-page relation. Reject missing, doubled, split, misplaced or forged members, even with corrected counts. Check page evidence and function equality. No
consumer may recompute a different home as a fallback for an invalid known rule. The Agent verifies relations, then follows the saved index. The scanner alone
builds it. No reader can establish from JSON alone that a source label is truthful. Preserve the distinction between consistent records and a trusted capture.

**Older reports are not read** (owner, 2026-12-18; the rule is in [scan design](../../standards/scan-design.md#saved-records-are-contracts)). Each reader accepts the schema, the
presentation and the `shared_code` rule that its own build writes. Given a report of another version, older or newer, a rule 1 file
under a rule 2 build included, it says so once, names the version it found and asks for a rescan with this build; it never converts,
regenerates, derives a local view or falls back. A step's new saved facts may be required under the rule they come with, and both
readers change in the same change. The pinned captures and published samples are regenerated by the change that changes them.
Request bytes, Finding IDs and Use IDs stay unchanged unless the change is about them. Compare work IDs on identical findings bytes only. Inside a report of this build an
open saved string is still never rejected: a word that no table knows, such as a new protection word, is kept and read as not
judged ([05](05-agent-packet.md#4-decisions)). Issue 352 removes the compatibility code that existed before this plan (the compatibility decoder, the rule 1 checks and
notices, the occurrence queues of converted reports) before step 05, and the older readings of a setting's scope with its PR 3; no step of this
plan adds a notice, a conversion or a test for an older report. A missing required array under this build's rule is invalid. Keep all records of a report of this build accessible.
Native HTML uses saved findings at the presentation version of its build.
Show a session label without asserting universal reach. The Agent reads native reports only. Never write back to a saved report.

## 3. Assigning homes and counting problems

Use one pure projection in `scan/internal/analysis`, provisionally `BuildHomes`. It takes the report's saved facts and final findings. It returns the index of
homes, card memberships, per-entry links and totals. Keep presentation strings out. The entry key is always the entry ID, including for events, pages, resolvers and
services with identical labels.

1. Index entries, invocations, dispatch, places, uses and findings by ID. Pair a use with its
   finding via `use_id`. A report of this build repeats no ID; issue 352 removes the occurrence
   queues of `report.BuildReview` (2.5).
2. Partition settings first by the scope rules in section 2.1. One proven entry scope goes to
   that route. All other settings go to part one, in the setting groups of [2.5](#25-identity-validation-and-compatibility). Fold repeated records for the same setting,
   respecting distinct applications and scope qualifiers. Keep every check and its evidence.
3. For other records collect the set of distinct entries per source-backed operation, across
   kinds and statuses. Use file, digest and byte range. The displayed line is the start line.
   Two calls on the same line have distinct ranges. Missing reliable coordinates disable sharing.
   Two uses from one route count as one entry. Include quiet callers before computing reach.
   An entry of any kind counts: a route, a route known only by its form, a function entry, an event or a resolver (owner decision 12).
   Never read the kind to decide a home.
4. For exactly two entries, check for one direct page. Require a `server_file_mapping` dispatch
   with registration and callable covering the same file root as its entry and containing
   the operation. Match the digest and span. The second entry must be a page registered in a different file.
   File mapping is saved dispatch evidence, independent of file extension. The other page owns
   the full record set. Say “Also recorded through direct access” and link both ways. Without
   explicit include evidence avoid asserting how control reached the file. Two including pages,
   multiple possible owners or insufficient proof leave the shared operation on a card.
5. Otherwise two or more entries **behind** the operation put it on a card: the entries that reached it and, from rule 5 on, the entries
   behind the registered definition that its function is or that returns it ([2.5](#25-identity-validation-and-compatibility)). From rule 5 the
   count is that of the operation's function, and all operations of its block stand on its one card. Ties and a model group count
   for the home from rule 5 on; a report of rule 4, written by the build of 06, has the homes of rule 3 and shows its tie counts as facts on the
   record, and a build of 07 asks for a rescan of it ([2.5](#25-identity-validation-and-compatibility)). A registration is never an
   owner. The same home is the item of `repair_order` (decision 19). From step 07 the scanner saves a card for every eligible
   function ([2.5](#25-identity-validation-and-compatibility)) under rule 5, with its `places` row, so that every reader and SARIF follow
   the saved card. Group by referenced function ID,
   falling back to one card per precise operation. Leave the operations of a function with one entry behind it with their route.
   A wrapper or transfer by itself cannot own a problem. An operation inside one follows the
   same rule as any other. A wrapper used by 64 routes must never acquire their 118 handler rows.
6. Attach the home to **every** record before rendering folds. Use existing `grouped_into`
   for evidence navigation only. Partition a group spanning homes or types into local
   subsets without copying the representative's verdict, evidence or counts across them.
   For every entry retain links to its shared and included records, even when it owns no items.
   A record whose entry is not in the report gets an unresolved route row. No finding disappears.

Write headlines, counts and origin descriptions from the current membership. `groupSinks`
already appends aggregate prose to a representative's saved `Summary`. Show that unchanged
text only as labelled original record detail, never as the message for a new home. Do not
parse prose to recover fields.

A problem is a distinct operation and primary finding type within its home. Use the first `type_ids` member emitted by `findingTypeIDs`, falling back to the
underlying check kind or use kind when absent. Keep additional labels searchable. For settings use the setting site, primary type and effective scope with its
target. Show different checks at the same site as distinct details of one row, counted once by its worst outcome. Never merge operations by matching prose, names or filenames alone.
Step 03 defines this key once, as `analysis.ProblemKey` (the `zazzlesProblem/v1` key of [SARIF](#sarif-210)); SARIF writes it from step 04.

Count an active problem once if it contains Vulnerable, Exposed, Poor practice or Review. Use [350 priority and tie breaks](350-result-columns.md#priority-ordering-and-units). The Review family includes `needs_review`,
`needs_evidence` and `supported_potential`. Keep raw statuses in details. Fold Protected and Not applicable separately. A quiet-only problem contributes zero to the
headline and remains available. Report distinct operation places, function cards, entries and underlying records separately.

Within a problem group by status and the set of recorded input origins. Use the dependency slot, source kind, source coordinate and digest, and stored-origin
evidence when available. Normalize duplicates within a use. Preserve multiple sources as one set. Missing evidence gets “Origin not recorded”. A different proof,
configured logging variant, remedy or blocker remains individually readable. Never transfer a representative's explanation to other members. Deduplicate entry IDs
within each displayed group. A route can belong to several groups. Document overlap beside the counts.

For the DVWA design example, on the judged capture of 2026-12-15, the headline is 2 settings, 6 shared problems at 3 operations, 82 local problems and 174 entries. At line 388 the 71 Confirmed vulnerability output
records include 67 reflected and 4 stored: two problems, two primary types and two keys, shown as two problem blocks under one line. The 24 distinct Confirmed vulnerability callers
overlap with other groups. One information exposure record, nine Poor practice records and two Review records complete the 83 records. The exact figures describe
this example only; the free scan of `8be1fb68` gives 3 settings, 8 shared problems at 5 places, 122 local problems and 179 entries.

### Construction and lifetime

`report.Enrich` keeps `describe`, links, `groupSinks` and `explainOutcomes` in order. The last `analysis.SharedCode` stage supplies the operation index. Share its
operation collector with `BuildHomes` so quiet records need no second candidate search. Step 1 introduces the setting partition. Step 3 adds the remaining homes.
Step 4 serializes their compact relations. A loaded known index supplies the same memberships after validation. Discard transient maps after rendering. The
projection never opens a source file or reads a decision model.

`report/review.go` keeps its caller, claim, answer, run and gap joins. Replace attachment of a full item to the first representative's route with attachment by
home. Replace `buildSharedCodeView` in `report/shared_code.go` and the matching `report.html` block. Keep transfer notes at affected problems and wrapper facts in a
folded registration index, including entries with no uses. Preserve the existing shared place IDs for incoming links. No second list repeats card findings.

A fresh CLI bundle currently prepares records three times. `runAnalysisConfigured` calls
`Enrich`, `writeBundle` repeats it and `SARIF` repeats it again. Text or SARIF on stdout
can also trigger fresh work. In 04 prepare once, after final outcomes and before coverage.
Pass an explicit prepared presentation through bundle and stdout renderers. Retain raw
standalone entry points. A report of another version is not regenerated: the export says so and asks for a rescan (2.5). Do not overwrite a validated saved index,
recompute statuses on native HTML, or change run publication and read-back verification.

## 4. The report for people

### First screen and order

Keep the report title, run identity, limitations and limited-run warning prominent. Explain
the three homes in one sentence. The [Juice Shop mockup](mockups/juice-shop-report.html) splits the entry home into server and browser sections
([decisions 14 and 21](README.md#owner-decisions)). Put middleware under shared code. Lead with the
distinct findings that require repair and separate totals for Review, Protected, Not applicable and
entry points. In the mockup, 43 findings and 159 Review results give 202 active problems. The
212 grouped results represent 358 evidence records. Section links count items, including 179 server
entries and 14 browser entries. See the [breakdown](350-repair-impact.md#html-navigation-for-a-shared-fix).
“Start here” follows the [global impact sequence](350-repair-impact.md#sequence-repairs-by-impact).
Use the highest-priority problem in that home, breaking ties by file, byte offset, primary type and ID.
For settings count distinct proven members
only. Say “Reach not recorded” for missing or empty rosters and “N recorded in this selection”
for a known partial selection. A carrier is never proof of reach. When `SelectEntries` in
`analysis/report_entries.go` excludes the carrier, its use is no longer present. Preserve
that selection. If no settings remain, HTML and text say “No settings recorded in this
selection”. The Agent sees only retained records and the existing scope information.
Absence in a filtered capture cannot establish absence elsewhere. With no active problems
state that alongside limitations and unjudged work. Disclose record and group totals, gaps
and definitions separately.

1. **Settings** has separate counts for “App-wide settings”, “For this scope” and “Scope
   not recorded”, on one summary line. Its setting groups follow the setting order of `repair_rank`; rows inside a group follow worst
   outcome, file and offset. List known applications separately. Give each setting its location, scope, status, reason and
   evidence. Link to an exact member roster where known. List application membership once.
2. **Shared code and middleware** shows one row per function or fallback code line, in the card order of
   `repair_rank` ([impact](#impact-what-to-repair-first)). A row shows kind, name, file and lines, problem counts
   (Vulnerable, Exposed, Poor practice, Review, Protected, Not applicable), entries behind it and categories, under the same column header
   as the entries part. Opening it reveals operations in line order, each excerpt once, then one
   block for each problem, worst first, then one list of callers for the place.
   With [step 07](07-middleware-report.md#4-decisions) a problem inside a registered function is on a card here when two or more entries
   stand behind its function, roster, ties and settled entries joined, with “Also used by” and, as a fact, “Similar routes without it”. A flaw inside a middleware or protection stands on that card, each problem as its own item. Before rule 4 exists the
   part says once that registered functions were not recorded.
3. **Routes** (the entries part) retains its two tables, “Server / API entries” and “Browser / client-side”, other entry kinds, registration
   locations, sorting, gaps and entries with no local problem. A row counts only its own problems, and the
   column “Shared findings” counts linked repair findings owned elsewhere,
   each once by its `zazzlesProblem/v1` key: on a card, at an including page or in a setting group whose members include the entry.
   Use the [350 default count sort](350-result-columns.md#priority-ordering-and-units), then
   linked findings, label and ID. Keep links for shared Review and context separately. Follow the [filter walkthrough](350-repair-impact.md#middleware-filter-walkthrough).
   Entries with neither local nor shared active work stay listed last, as today; step 03 does not fold them behind a count. Each has an
   addressable summary, its own gaps and access to settings. With step 07 each route record also shows the registered functions of its own
   lines, of its reader's records and of a model answer that settles it, whether they run (“not established” unless a placement says so),
   and one count line for the other functions on its object. A problem with fewer than two entries behind its function stays here. Inside a
   registered function it says Kind “Registered function” and “Routes: not established”: the weakness is shown for repair, and unknown routes are a limit. The facts of a registered function without
   a problem inside stay here too.

After step 05, [the six-column layout and checks](350-result-columns.md#html-layout-and-interaction) govern the grid, labels, sorting, filters, contrast, narrow screens and print.

**The look of the page** follows the [reporting reference](350-repair-impact.md#html-navigation-for-a-shared-fix).
Preserve the existing palette and named variables. The four sections each open with a
heading and one muted line under it. Cards and routes are white panels (`--paper`) with a thin border (`--line`) and rounded corners on the
light page background (`--bg`). A row of any part uses the entries grid with six result columns and a shared header — the name in monospace with a green disclosure marker
(`--green`), the counts, then the categories. Opening it shows the operations and problems, separated by thin rules. Status chips are
rounded pills with a light tint, a darker border and dark text of the same hue: red for Vulnerable, dark magenta for Exposed, amber for Poor practice, blue for
Review, green for Protected and grey for Not applicable. Route links are green monospace. “Show more” is a small rounded button. A row
gets a faint tint on hover, and a link target gets a teal outline. Narrow screens stack the columns. There is one palette: the report's
existing base variables in `:root` stay, and each new color, such as the tint, border and text of each chip, the hover tint and the
target outline, becomes a variable there. Step 01 styles the settings part this way, step 03 brings the cards and the rest of the page
to it, and step 07 adds facts only, with no new styling.

A protection fact on the page names the record and its claim, never the line as the cause: “Runs here; this record's check answer for SQL
injection: protects”, or “not judged”. A line that runs for a route is a fact about running. Which line protects a record is not saved
today ([issue 340](https://github.com/zazzcode/zazzles/issues/340)). Never “protects” without the claim. The words of an answer,
and whether the record's status and reason are printed with them, come from Code Scan's one function `scanmeaning.AnswerWords`
([section 2](#2-data-contract), [05](05-agent-packet.md#4-decisions)), which the page, the packet's words and the installed guide
all use; none of them states the condition. This ends the family of the answer words found in review passes 4, 7, 8 and 9 (missing
values, `vulnerable`, the function entry in the packet, the function entry on the page): each was a copy of the condition, and no
copy is left.

Keep framework observations, scope and limitations and glossary after the four sections. Red means Vulnerable, dark magenta Exposed, orange Poor
practice, blue Review, green Protected for the named claim only. Use neutral labels for Not applicable and for facts. “None found in this scan”, “Not recorded” and
“Only selected entries were scanned” have different meanings. Always say “Recorded routes only. Other callers may exist.” Use `sharedEntryScoped`, `only_families`,
`skipped_families` and available run coverage to qualify the counts. A single selected route can have a local home without establishing exclusive use.

### Impact: what to repair first

**Why we need this.** A repair in a shared function, a registered function or a broad setting is made in one place and reaches many entries. A repair in a
handler reaches one. A person or the repair Agent who orders the work needs that number on every place, counted in one way.

| Place | Entries behind it | Outcomes shown |
| --- | --- | --- |
| Shared card | The distinct recorded entries of its roster | Problem counts by worst outcome on the row; distinct entries for each outcome on each problem line |
| Application setting | The distinct members of its application, or “reach not recorded” | The setting's own status |
| Setting for a group | Its exact members, or its qualifier when members are not listed | The setting's own status |
| Card of a registered function with a problem inside | The card of the function. Its count is the union of its roster and the entries behind its definition ([2.4](#24-registered-functions)): entries tied by their own lines or a reader's records, and the entries that a model answer of [08](08-registration-question.md) settles, the object's entries or one listed group, each source named. Entries on its object and on objects handed to it that no answer settled are shown as a count, not joined. A problem with fewer than two entries behind its operation stays with its entry, which says “Entries behind it: not established” when the ties are unknown | The outcomes of the problems inside |

- Name the kinds when they are mixed: “44 entries · 42 routes · 2 function entries”.
- Use [350 P](350-repair-impact.md#sequence-repairs-by-impact) for repair order. Keep the default
  settings and shared rows in relative rank order within each part. Entry tables keep their own sort.
  Display the global rank independently. Count affected entries once at the highest repair priority of
  each item. Keep registration-only connections in the verification scope. They cannot raise the
  evidenced count. The same entry behind multiple problems can require several checks.
- Unknown reach is a limit, not zero. A problem with fewer than two entries behind its operation stays with its entry, and the record
  says when the tie count is not established.
- The shared code part starts in this order and says “Repair once, check each caller” in its muted line. There is no separate list.
  [Step 07](07-middleware-report.md#4-decisions) adds registered functions as rows, each its own row.
  Broad settings keep their own part above and their own counts. The packet carries the same order as `repair_order`.
- With several applications in one scan, such as a gateway and three services, give each known application its own subtotal in the summary
  line at the top of the page, so that the work of one service can be planned alone.
- A connection through an object alone cannot establish that the function runs for an entry.

Example · a hook has two problems on a single function entry. A helper of equal priority with two
evidenced callers takes precedence. A third function with evidence on nine distinct routes comes
first. In 08 the hook can gain a card through a model-selected group, the routes of the gateway's folder.
Show the source of that count and verify those routes. Its impact remains one evidenced entry,
so the helper and the nine-route function still come first.

### Reading and returning

```text
▾ Function  notify()   lib/webhook.ts:18, 40     0 Vulnerable  0 Exposed  0 Poor practice  2 Review  0 Protected  0 Not applicable   42 routes   Outbound Request Safety · Review  Sensitive Data Logging · Review
  2 problems at this place need investigation.

  Line 18   [code excerpt, once]
    [Review] Outbound Request Safety · affects 42 routes
      Review · 42 routes                                  ▸ Why, and what to change
  Line 40   [code excerpt, once]
    [Review] Sensitive Data Logging · affects 42 routes
      Review · 42 routes                                  ▸ Why, and what to change

  All 42 routes behind this place        each caller once, with its own result for each problem here
    POST /api/Feedbacks       line 18 Outbound Request Safety: Review   line 40 Sensitive Data Logging: Review
    … 9 more shown …                                                    [show 32 more]
  Review each operation here and check each caller.

POST /api/Feedbacks     0 Vulnerable  0 Exposed  0 Poor practice  0 Review  0 Protected  0 Not applicable   0 Shared findings   2 shared Review results
  Shared Review results for this entry ·  notify() →  Outbound Request Safety: Review here · Sensitive Data Logging: Review here
```

Give each card one list, “All N routes behind this place” (or “N entries”, with the kinds when mixed), deduplicated by entry ID across lines,
origins and statuses, including quiet outcomes. Opening the card reveals up to ten route
names. Use a labelled checkbox and a remainder count for the rest. Keep origin and subset
lists collapsed initially, with their counts. Link identical sets to the same roster.

Each line of the list is one addressable target for its card and entry. It names each problem the entry reaches with that entry's
outcome, links to the proof and back to the entry. Refer to these
contexts from subsets. Keep route-specific outcomes in the route summary and links even
for mixed statuses. An included file links to its owning page with the direct caller's own
status. One click from the route reveals the relevant problem and its membership. One click
returns. Use the same return link with or without script. Preserve fragment history and Back.

Use deterministic `review-` anchors from opaque IDs for routes, cards, problems and individual findings. Keep unique member anchors, linked claims, glossary and
caller evidence. The existing `report-sort.js` only visits articles within entry rows. Extend filtering to all homes, links and disclosures. Show folded quiet
counts even when details are filtered. Following a hidden target enables its filter, opens its ancestors and focuses the heading or summary. Filtering never changes
the headline, conceals a mixed active group or strands a link. Combine click and hash
handling so each navigation reveals its target once. Visible jumps visit only the target
and its ancestors. Reapply a global filter only when its state changes.

### Without scripts, on narrow screens and in print

Render all content and hrefs through `html/template`. Use real headings, labelled landmarks, native links, `details` and `summary`. Keep destination headings
visible outside closed evidence. Use fragment targets with CSS `:target` to expose the addressed problem or route and its return links even without the script. Give
each route-to-problem link a distinct destination at that route’s membership row. Reveal a targeted row even beyond ten, with its direct return link. Put these
targets and essential rosters outside closed native details. Use native disclosures for supporting evidence and a labelled checkbox with CSS for longer rosters so
print can expand them. Do not put a link inside a summary toggle. Disable unavailable controls, including sorting, until the built-in script runs. Leave the full
quiet disclosures reachable by default.

Require visible focus, meaningful link names including route and status, keyboard activation, text status announcements and a polite filter count. At 320 CSS pixels
and at 200% zoom stack columns, wrap long names, and limit horizontal scrolling to code. Print all problem summaries, origins, locations and memberships without
controls or clipping. Keep essential print text outside native closed content or use a tested print expansion that works without script. No second hidden copy of
the report. Check the worst problem, the `/about.php` route and all callers of one function with keyboard, screen reader, script off and print.

Use the single-file content policy and hash of the built-in script in `renderReviewHTML`. Escape all labels, filenames, excerpts and reasons, including text in
links. Use text nodes for enhancements. Allow no remote resources or application-supplied markup, URLs or script. Keep hostile-text and repeated-label fixtures.
Avoid building a second page from embedded JSON.

## 5. Other outputs

### Text

`report.Text` uses the same homes. Print the totals, settings, cards and routes, then retain check matches, practice observations, gaps and limits. Include
identifiers for following a reference in plain text. Print full recorded memberships once, with folded outcomes in labelled subsections. Preserve assessment,
operation, model and blocker details under their home. Nothing about shared code is written to stderr, and JSON stdout carries only JSON.

```text
To check   Settings 1   Shared problems 2 in 1 function   Local problems 0   Routes 42
Settings   S1  Deployment · Review
Shared     C1  notify() · lib/webhook.ts · 42 entries
  18  Outbound request · Review       all C1 routes
  40  Sensitive data logging · Review all C1 routes
  C1 routes  E1 GET /one, E2 GET /two, … [abbreviated here]
Routes     E1 GET /one · no local problem · C1 lines 18, 40 Review · see S1
```

### SARIF 2.1.0

`report/sarif.go` emits one result per card problem across statuses. Apply the same aggregation to settings and page-owned problems. Keep existing local results
where already equivalent. Use the worst member's `resultKind`, `ruleIdentity`, primary operation and message context, with [350 worst-member ordering](350-result-columns.md#priority-ordering-and-units) and remaining ties by finding ID. Preserve every
member's rule, status, entry, finding and use IDs in properties. Keep different outbound proofs separate inside that result. Do not present the first proof as
common. Keep rule definitions, entry locations, supported flows with their originating use, manifest limits and invocation notifications. Index route metadata once
per run. Use explicit pre-06 entry fields for `scan.entry` and invocation `scan.entries`.
Neither may embed registration rows or dangling references to them. Avoid a scan of all entries or all uses for each result.
SARIF of a native report reads the saved findings and the saved cards, as the page does, and runs no `Enrich`; a report of another version gets
the message of [2.5](#25-identity-validation-and-compatibility) and no result. A problem with one record gives today's result plus the added keys. A problem whose members have two rules is one result with
the worst member's rule; the other rule stays in `scan.members`. `scan.groupedUseIds` is no longer written on a result; `scan.finding.grouped_use_ids`
stays as saved. A file of another rule is a report of another version ([2.5](#25-identity-validation-and-compatibility)).

```json
{
  "ruleId":"scan/unsafe-deserialization","kind":"fail","level":"error",
  "message":{"text":"2 recorded routes. Confirmed vulnerability on 1, Review on 1."},
  "locations":[{"physicalLocation":{"artifactLocation":{"uri":"src/Prefs.php"},"region":{"startLine":36}}}],
  "partialFingerprints":{"zazzlesProblem/v1":"abc…"},
  "properties":{"scan.home":"shared","scan.cardId":"card:v1:abc…",
    "scan.members":[
      {"entryId":"e1","useId":"u1","findingId":"f1","status":"confirmed_vulnerability","ruleId":"scan/unsafe-deserialization"},
      {"entryId":"e2","useId":"u2","findingId":"f2","status":"needs_evidence","ruleId":"scan/unsafe-deserialization"}
    ]}
}
```

SARIF reads the saved cards, so a problem on a card that rule 5 adds (step 07) is a card result with `scan.home` `shared`, its
`scan.cardId` and the card form of the key, like any other card problem. Its message counts the union, as the page does: “10 entries:
Review on 1 recorded route, 9 in the registration”. `scan.members` keeps only the roster members with a result. A
problem that one entry reaches keeps the key with that entry ID on a card too, so a registration that is added or a group of step 08 that is chosen changes no key.

For `zazzlesProblem/v1` hash compact Go JSON [file, start byte, exclusive end byte, primary type].
Append the setting target [kind, application ID or null, effective qualifier or null, sorted
exact entry IDs or null] for settings. For local results, and for a card problem that one entry reaches, append that entry ID.
Every result whose record has reliable coordinates carries the key, a single record included; without reliable coordinates omit it. Exclude status, incidental callers, representative and card ID. From step 04 SARIF keeps only `zazzlesProblem/v1`: no
earlier key (`zazzlesSinkGroup/v1`, `zazzlesOutboundGroup/v1`) is carried and there is no `scan.previousFingerprints` (owner direction, no compatibility for
saved reports). Publish a migration note. Compare exports for caller changes, status changes, file moves and mixed proofs. No claim
about a host's alert continuity without a host test. GitHub code scanning uses only `primaryLocationLineHash`, which zazzles never wrote, so neither old key was
its alert identity; merged results or a result that keeps the worst member's rule can still move an alert. Do not emit fixes or middleware-only results.

### Agent packet

Keep the closed [v1 schema](../../../docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json) and v1 requests working. A v2 request selects the compact response.
Never send v2 to an unsuspecting v1 client. The installed guide uses v2 with the matching binary. An older binary needs v1. A report of another version
gets the message of [2.5](#25-identity-validation-and-compatibility) under both packet versions; facts that this build does not record are explicit unknowns.

```json
{
  "schema":"zazzles.agent.scan-packet/v2",
  "packets":[
    {"work_id":"w1","use_id":"u1","function_id":"fn1","home":{"kind":"shared","card_id":"c1"}},
    {"work_id":"w2","use_id":"u2","function_id":null,"home":{"kind":"settings"},"setting_scope":{"kind":"application","qualifier":"deployment"}}
  ],
  "entries":[
    {"id":"e1","label":"GET /one","access":{"authentication":"unresolved",
      "sources":[{"kind":"access_middleware","label":"prepare","path":"src/routes.js","start_line":22}],
      "gaps":["access_guard_unmodeled"]},"registration_ids":null},
    {"id":"e2","label":"GET /two","access":null,"registration_ids":null}
  ],
  "functions":[{"id":"fn1","name":"send","path":"src/events.ts","start_line":12,"end_line":45,
                "card_id":"c1","other_members":[],"other_total":0,"other_omitted":0}],
  "cards":[{"id":"c1","function_id":"fn1",
            "entry_ids":["e1","e2"],"place_ids":["p1","p2"],"entries_omitted":0,
            "entries_total":2,"entry_sources":{},"outcomes":{"review":2}}],
  "repair_order":[{"kind":"card","id":"c1","repair_rank":1,"impact_entries":null,"place_kind":"shared_function","worst":"review","entries_active":2,
                   "entries_total":2,"count_sources":["roster"],"entries_by_source":{"roster":2},"entry_id":null,"function_id":"fn1","work_ids":["w1","w3","w4","w5"]}],
  "registrations":null,"objects":null,"registration_context":null,
  "members":[
    {"use_id":"u1","finding_id":"f1","work_id":"w1","entry_id":"e1","status":"needs_review","selected":true},
    {"use_id":"u3","finding_id":"f3","work_id":"w3","entry_id":"e2","status":"protected_for_claim","selected":false},
    {"use_id":"u4","finding_id":"f4","work_id":"w4","entry_id":"e1","status":"needs_evidence","selected":false},
    {"use_id":"u5","finding_id":"f5","work_id":"w5","entry_id":"e2","status":"needs_review","selected":false}
  ],
  "places":[{"id":"p1","line":18,"members":[0,1]},{"id":"p2","line":40,"members":[2,3]}]
}
```

The fragment shows only the card members and omits ordinary packet evidence. In a complete response all zero-based references resolve. Keep selected packets in work ID
order. Build a single directory of entries, definitions, places and members for the response. Each member carries its primary type and origin references too. Order
members by work ID. Use compact indexes for relationships, including `group`, `same_operation` and `linked`. Store each repeated group or site roster once and
derive self-exclusion from the selected item. Preserve distinct roles, source location, caller, configured facts, uncertainty, coverage, selection and all v1
evidence semantics. This replaces expanding full peer objects in v2.

Each selected item references its recorded enclosing definition via nullable `function_id`,
independently of the dispatched caller and home. A response `functions` row links to the
optional shared card and indexes other known members of the function once. Include it
even for an entirely local function. Null table means unrecorded, null item reference with
a present table means no known name. Do not count other members towards card reach.

Home kinds are `settings`, `shared` (card ID), `route` (owner entry ID, including page exceptions) and `unknown` (state the reason). Each selected setting carries
the normalized kind, application or exact member references if known and its recorded qualifier. The carrier remains visible. A referenced application joins to one response `applications` row, for example
`{"id":"app:v1:abc…","root":"shop","entry_ids":["e1"],"entries_total":1,"entries_omitted":0}`.
Reference exact group rosters once by target. Apply the 128 additional-entry limit per
application or group and the global context limits below, with the same counts. Include
selected members even beyond the cap. No extra work IDs are selected. Project access authentication, roles, source kind, safe bounded label, location, gap codes and `rejects_all` (true or null), once per entry.
Use null for unavailable access or registrations. Keep access separate from registration references, whose rows use the response directory. Include
requested entries with no work items. Keep the empty-selection and hold semantics.

Step 05 reserves four nullable fields and fixes no inner shape: `registrations`, `objects` and `registration_context` on the response and
`registration_ids` on each entry. They are null before rule 4 and before [step 07](07-middleware-report.md#4-decisions), which defines their shape in the
change that first writes them. Step 05 also names the optional keys and values that step 07 adds: `registered_in` on a selected item, the
`repair_order` value `registered` for `place_kind`, `ties` and `model` in `count_sources`, and protection lines
with the source `registration`.
[Step 07](07-middleware-report.md#the-packet-shape) gives every key, type and nullability, with a worked
example. In short, `registrations` and `objects` hold the rows and objects that the requested entries and the selected items' enclosing
definitions refer to, once each. `registration_context` has one row for each registered definition, keyed by the `fn:v1:` ID of its span, with
the three counts of entries kept apart, its limits and its placement. The Agent computes these rows from the saved rule independently of the
scanner. Include selected entries plus up to 128 others for each object within the global limits, with the same counts. A fragment names a section of the matching
HTML report when available. It never authorizes opening an external URL. Avoid recursive expansion of registrations reached only through context.

Each `cards`, `applications` and `setting_groups` row carries `entries_total` and `outcomes` over the full recorded roster, as
[impact](#impact-what-to-repair-first) defines them, and `kinds` when the roster is mixed. On a `cards` row `entries_total` is the union of
roster and ties, as on its item; `entries_by_source` holds the counts by source, `entry_ids` every entry behind it with tied ones marked in
`entry_sources`, and `outcomes` the roster entries only. `entry_sources` is an object from entry ID to a sorted list of `model`, `roster`
and `ties`, holding only the entries that are not roster-only; it is `{}` in step 05 and on a report without rule 5. For example
`"entry_sources":{"e7":["ties"],"e9":["roster","ties"]}`. Each `cards` row also has `problems`, one row for
each problem with its `zazzlesProblem/v1` key, place, primary type, line, worst outcome, distinct entries for each outcome and work IDs:
`{"key","place_id","type","start_line","worst","outcomes","work_ids"}`. The page, SARIF and the packet use this one key, and a problem inside
a card is still queried by its `work_ids` like any other record. These counts do not shrink when context is omitted.

**A list of what to fix, and a query interface kept and expanded** (owner, 2026-12-17).
Today's interface stays: the private `scan-inspect` intake, lookup by Finding ID, Use ID and entry, and packets by `work_ids` or `entry_ids`.
Step 05 adds the selector `card_ids` and the `scan-index` command, which lists settings and cards in pages of 256 with a cursor.
[350 P](350-repair-impact.md#discover-every-repair-from-the-package) adds route lines to discover every repair before selecting work. Step 07 adds
`registration_ids`, `protection_ids` and index lines for registrations and protection lines. A selection of more
than 256 items through these selectors comes in pages with the same cursor. Nothing the Agent does today is removed or narrowed
([issue 338](https://github.com/zazzcode/zazzles/issues/338)).

`repair_order` is the Agent's list: the referenced items in the order of [`repair_rank` by impact](350-repair-impact.md#sequence-repairs-by-impact). Every referenced work ID is in exactly one item: the item of a record is its home of
[section 3](#3-assigning-homes-and-counting-problems) (setting group, the page of an included file, the card of its place, or its entry),
and nothing else groups work ([step 05](05-agent-packet.md#0-capability), decision 19). A registration is a fact about the entries behind
a place, never an item. Selectors and index lines are queries and may overlap. There are three kinds, also after step 07:

| Kind | What it is | `id` |
| --- | --- | --- |
| `setting` | One [setting group](#25-identity-validation-and-compatibility): the records whose home it is. Use proven members for impact. A setting problem whose scope is not recorded is a group of its own, “scope not recorded” | The group's key, `setting:` |
| `card` | A shared place: one repair, then a check of each caller. `place_kind` is `shared_function` (a shared function, or the shared operation when no function is recorded) or, from step 07, `registered` for a card with `registered_in`. Counted by the union of roster and ties, with `count_sources` and `entries_by_source` | The `card:v1:` ID |
| `route` | The problems whose home is an entry of any kind, including an included file's records on its owning page and records with an unknown home | The entry ID |

A route item with no record left is not written. A registration row without a flaw is a fact, not an item. The comparison of routes is [step 11](11-route-checks.md).

**A protection is never a blanket.** It holds for some attacks and not others. A saved assessment holds one `protection` answer for its
record and a reason, and names no protecting line. So each record shows its own answer for its own claim, from Code Scan's one function `ProtectionAnswer` ([section 2](#2-data-contract),
[05](05-agent-packet.md#4-decisions)): it reads the assessment status first, then the saved word, and gives `protects`, `does_not_protect`
or `not_judged`, with the source `without_model_request` for a record settled as Protected without a model request. A word it does not
know is kept as saved and read as `not_judged`; the packet never rejects a record for this open saved string. The answer is about the
operation; `AnswerWords` gives its words and says when the record's status and reason must be printed with them, which is where the
two differ in meaning, as in “the check answer is protects for this claim; the record's status is Review: what runs around this function was
not read”. That is per attack, because a record has one primary type. `protections`
lists each protection line once with the coordinates its `prot:v1:` ID is hashed from, and `runs` for each entry it concerns: `runs_here`,
`conditional` or `not_established`. A line never claims to be the cause. Example · `checkToken` runs for 40 routes. The SQL injection record
at `orders.js:12` says “runs here; this record's check answer for SQL injection: does not protect”, and the missing authorization record at the
same place says “runs here; this record's check answer for missing authorization: protects”. Which line protects a record, per attack, is
deferred to [issue 340](https://github.com/zazzcode/zazzles/issues/340). [Step 05](05-agent-packet.md#4-decisions) owns the shape and the
mapping from saved facts, and [step 07](07-middleware-report.md#4-decisions) adds lines with the source `registration`. In step 05 the lines
are the entry's recorded access sources only. Controls recorded on an invocation are control-flow facts, not protections, and are not carried.

Selecting one member pulls in the card's other problems, their recorded callers and their statuses, without selecting them for work. Link other local problems in
the same function. On the judged capture of 2026-12-15 the `notify` card lists 42 entries once, with 112 member references split by operation; a fresh scan has 44 entries and 116 records. For a large selection retain all selected items and
their direct facts. Limit additional context per function, card or place to 128 unselected entries and 512 unselected use memberships, in ID order, and the whole response to
4,096 additional memberships. Charge a shared reference once per relation. Bound additional entry-only context to 1,024 distinct entries overall. Include each
omitted count by list, full distinct totals, and `context_complete:false` if anything is omitted. Keep operation summaries even for omitted callers. Never emit a
dangling index. Direct the reader to the full report and a narrower selection for details. If mandatory content exceeds existing byte or reference limits, return
the existing bounded error without emitting a partial document.

`agent/internal/codescan/packet.go` owns selection and encoding. `packet_shared.go` indexes selected memberships before allocating rows. Use `wire_descriptor.go`
and `wire_scan.go` for saved scope and access, keeping descriptor and comparison inputs stable. Update the installed [shared-code
guide](../../../agent/assets/remediate/references/shared-code.md) and [source guide](../../../agent/assets/remediate/references/sources.md), their routing and
installation checks. The saved response also feeds `ReadSavedPacket` in `packet_saved.go`. Accept both
versions and resolve v2 entry references before copying review fields. Only selected items
may enter the review log. A card helps schedule work. Selection, attempts, holds, comparison and closure stay per item. Preserve `scan-inspect` output for identical
bytes. Work IDs for different report digests differ by design.

## 6. Cost and acceptance measurements

| Prior offline reference | Peak memory | Elapsed | `findings.json` | Stress case |
| --- | ---: | ---: | ---: | --- |
| vulnpy | 1.8–1.9 GB | 5.3 s | 229 MiB | 2,214 entries |
| DVWA | 0.45–0.53 GB | 1.7 s | 49 MiB | Large shared sites and a 7.7 MB page |
| Juice Shop | 0.3 GB | 31 s | 15 MiB | Many files and repeated callers |

These historical values establish scale. Compare each change with its own parent on the same machine, revision of the input, options, toolchain and selected entry
set. Use one warm-up and five alternating measured pairs, sequentially and offline. Report raw values, median time, peak resident memory and byte counts for
findings, HTML, SARIF, text and packet. Stop any scan at one minute or 4 GB. A stopped run supplies no passing result. Measure the page from local open to usable
first summary, link activation and expanding a large roster, with and without script. Record browser, viewport, node count and heap where supported. Exercise 2,000
entries and a single high-fan-out function, then double records and edges separately. No application is held out today. The
[held-out check](00-performance.md#held-out-check) says where one is required and what to write when none is pinned.

Use [the performance specification](00-performance.md) before, during and after implementation. Growth of 5% or more prompts investigation.
The percentage alone never blocks acceptance. Report cumulative change from the original base too. For new outputs and zero baselines give absolute values.
Describe variability, identify the cause where possible and explain any trade-off. Preserve every record even when doing so costs space.

Budget additional memory and output proportional to records, entries, definitions and actual membership edges. Index once by ID and coordinate. Traverse
dependencies once per use. Use existing deterministic order or fixed-width ID ordering for indexes. Account separately for display sorts, which can take `n log n`
comparisons. No nested scan over all routes per problem, all uses per group, all definitions per sink or all possible absent neighbors. For comparisons inside
an object compute counts by subtraction from its roster. Walk past recorded members only until ten examples are found. Each skipped member charges to a real edge.
Measure reader validation and manifest publication too.

Legacy wrapper arrays are a separate cost. `sharedSiblings` records unwrapped entries in
each affected folder per wrapper. Even with indexed lookup, a thousand wrappers and two
thousand unwrapped neighbors in one folder require two million sibling references. This
already exceeds the one-million reference budget before new facts. Report this as a
legacy limit. Keep such a report of this build readable within budget and test bounded rejection.
In 04 build sorted eligible lists once by directory and charge output to actual legacy
references. In 03 use one linked folder roster for other wrappers. Never multiply these
lists again for each card. Changing the saved wrapper representation needs its own
versioned decision.

Full digests cost space. For example 112 references to one 70-character function ID spend 7,840 bytes on the values alone. Store the definition once and no source
text on cards. Compare this with the [packet measurements](research-scan-data.md#5-what-does-it-cost). The older caller fields can dominate the response even before
a card is added. Leave deduplication of existing source evidence to [issue 256](https://github.com/zazzcode/zazzles/issues/256). Changing evidence storage here
would combine a format migration with a presentation change.
