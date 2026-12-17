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
verification history. No card confers protection or closes work. No additional model request is needed.

| Reader starts at | First answer | Next action |
| --- | --- | --- |
| Totals | How many problems need attention in each of three parts? | Jump to the highest priority problem or a part. |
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
| Enclosing callable | Which function or method contains the operation? | The innermost supported named definition. Its identity groups shared sites on a card. |
| Owner | Where is that callable declared? | A class, object binding, service, module, receiver or type can qualify the display name when the adapter can prove it. |
| Registration | How is a callback associated with an entry? | A recorded registration edge. A handler or middleware registration by itself never transfers ownership of another operation. |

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

The examples are fragments. Short strings such as `u1` and `e1` stand for existing IDs. Digests and digest-based IDs are abbreviated. All file coordinates are
relative to the scan root. Keep schema 4, presentation 7 and the closed run manifest. Introduce these optional extensions in their own steps. Within a present
extension require the fields shown except where a field is explicitly optional or nullable. Empty collections are arrays. An absent extension means the writer
supplied no such information.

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
Use the effective qualifier in grouping, presentation, packet and setting target. An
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

Use the smallest named definition enclosing the entire sink in the same file and revision. For a method, qualify with its proven declaring owner where available. A uniquely bound local
arrow, lambda or closure can take its declaration's name. A bare anonymous callback is no reason to move a handler's work to the wrapper that receives it. Stop at
an unnamed callable boundary if the outer name would credit an unrelated body. No unique holder, top-level code or unavailable syntax means no reference. A present
table with no reference means “Function unknown or outside a named function”. An absent table means “Function not recorded”.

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
never enter a card, even on a mixed span. For rule 2 include shared operation places with only quiet statuses too. Rule 1 omitted these. Existing place IDs and the
other roles stay stable. For an otherwise mixed place apply the two-entry threshold to non-setting members alone.

The function table can include functions without cards. A single-entry operation elsewhere in a card's function has an independent route home. Link to it as “Other
work in this function”. Build the reverse index by function once. Including every line on the card would move single-route work away from the route.

### 2.4 Middleware registrations

Step 6 owns rule **3**. It keeps rule 2 cards and adds a required middleware directory `shared_code.middleware` plus optional `entries[].middleware`. This replaces
the unbuilt [06c section 7](../scan/remediation-strategies/06-shared-code.md#7-semantics-middleware-definitions-06c), including its proposed version number, role
storage and sibling lists. Sections describing the implemented 06a and 06b remain historical contracts. The step 6 specification owns the adapter cases and
successor tests for AC-M1 through AC-M4.

```json
{
  "shared_code":{"version":3,"middleware":[
    {"id":"mw:v1:123…","name":"prepare","arguments_sha256":null,
     "definition":{"kind":"middleware_definition","sha256":"abcd…",
       "span":{"file":"src/hooks.js","start_line":4,"end_line":9,"start_byte":80,"end_byte":225}}}
  ]},
  "entries":[{"id":"e1","middleware":[
    {"applied_by":{"kind":"route_argument","sha256":"fedc…",
       "span":{"file":"src/routes.js","start_line":22,"end_line":22,"start_byte":310,"end_byte":317}},
     "phase":"handler_chain","resolution":"resolved","middleware_id":"mw:v1:123…","order":0,
     "import_name":null,"gap":null}
  ]}]
}
```

`applied_by.kind` is `route_argument`, `router_registration`, `application_registration` or `project_registration`. All keys in an occurrence are required.
The planned rule 3 and packet v2 include `phase` from their first release. A registration
describes a configured relationship. An earlier callback may end processing. It does
not prove invocation on any individual request.

| Phase | Allowed registration kinds | Reader label |
| --- | --- | --- |
| `handler_chain` | Route argument, router or application | Handler chain |
| `request` | Application, router or project | Request phase |
| `controller` | Project | Controller phase |

06 uses handler chain for Express and request for Next.js. The
[07 contracts](07-other-frameworks.md) distinguish request hooks from controller listeners.
Both readers reject missing or unknown phases and invalid combinations in known rules.
Show phase on the occurrence in HTML, text and v2. Preserve repeats across phases even
when a definition is interned once. Apply the following resolution rules.

| Resolution | Meaning and permitted fields |
| --- | --- |
| `resolved` | A required directory reference names the registered callable. Import and gap are null. A nullable name permits an inline definition. |
| `external` | A required import label identifies a library. No local definition reference or gap. |
| `conditional` | Execution depends on a condition, loop, spread or other unproved registration. No reference, import, order or gap. |
| `unresolved` | No reference, import or order. Require a gap code from `binding_unknown`, `mount_unknown` or `matcher_unknown`. |

Omitted entry array means unrecorded. An empty one means no registration recorded within the supported analysis. Neither asserts absence. Preserve repeats. Assign
contiguous zero-based order only to a fully determined unconditional chain, in configured order across phases. Otherwise every order is null and use deterministic source order for
display labelled “Order unknown”. A factory distinguishes argument lists by the digest of the exact parenthesized source bytes. Use null for a plain function. This
avoids copying arguments into every entry. Distinct dynamic bindings that cannot be separated stay unresolved. Inline registrations may be shown on their entries
but never pooled as shared definitions. Record an optional `inline:true` on such a directory row and include its registration coordinate in its identity.

The directory holds each referenced resolved definition and argument variant once, even for one entry. Invert references to get the middleware role and its distinct
entries. Show a shared registration summary at two entries. List known occurrences on the route even for entries without uses. Join to an existing problem card only
by the actual enclosing definition, never by the name or the list of routes. A registration with no problem gets a folded factual list. Do not materialize all
handler use IDs under every registration as proposed in 06c. That product grows with both chain length and handler size and implies ownership.

Use proven application roots even in the absence of settings, following [06](06-middleware.md#4-decisions).
Neighbors require the same recorded framework and use the same directory of `entry.location.span.file` within a compatible known application boundary. Compare only entries with recorded chains covering the same supported registration family.
Limit comparisons to definite, fully ordered or explicitly empty chains. Never
compare a partial phase against a complete chain. Exclude uncertain chains from negative
lists. Distinguish “No middleware recorded” from “Other middleware recorded”. Use “Registered · prepare” with the phase for every
resolved registration, including “Handler chain”. An earlier callback can end the request.
Say “prepare is not recorded for these routes”
for the comparison. Include “What it checks is not established”. Give no status. When the application is unknown, show
the folder roster without a comparison. Index directory rosters once and refer to them from summaries. Show at most ten examples per comparison with an exact
remainder and a link to the complete folder roster, where each entry lists its own chain. No per-entry `sibling_of` fan-out. Use a stable
`review-folder-` fragment followed by lowercase SHA-256 of compact Go JSON
[application ID or null, slash-separated folder]. Unknown application rosters make no
comparisons.

### 2.5 Identity, validation and compatibility

Use lowercase SHA-256 over compact Go JSON arrays of the following ordered values, prefixed on output by the indicated ID prefix. A coordinate means file, file
digest, start byte and exclusive end byte, in that order. Lines are one-based. Keep `SharedPlaceID` unchanged.

| Prefix | Hash input |
| --- | --- |
| `app:v1:` | `["application",root]` |
| `fn:v1:` | `["function",file,digest,start,end]` |
| `card:v1:` | `["card",function_id]` or `["operation",place_id]` |
| `mw:v1:` | `["middleware",file,digest,start,end,arguments_sha256]` with the application-site coordinate appended for inline definitions |

Names are display labels. Accept valid, nonempty single-line labels up to 120 Unicode characters without control or line separator characters. A writer unable to
supply a valid function label omits the reference. Use the existing safe path, digest, and span checks. Cross-check file digests wherever available. A function
reference must contain the sink. Require unique IDs, no unused definitions, no dangling references, sorted unique ID lists and tables by ID, included pages by place
ID, and the existing order for `places`. Chain order is the exception. Count all new tables and references against existing reader budgets.

| Boundary | Responsibility |
| --- | --- |
| Writer | `analysis.AnalysisReport` and the relevant use and entry types. Emit facts only on new scans. Keep `configuration`, existing access, gaps, invocation controls and input stages outside this change. Compare exact serialized model requests, including `wireInvocation`. |
| Scanner | `analysis/saved_wire.go`, `ReadSaved` and `validateSavedWire` check presence, types, keys and limits. `ValidateSaved` and `validateSavedSharedCode` check relations and recompute known rules. Retain the v1 comparisons when advancing the writer. `report.ValidateSavedGroups` still validates the old folds. |
| Agent | `agent/internal/codescan/wire_scan.go`, `decodeReport`, `wire_report.go`, `index`, and `shared_code.go`, `validateSharedCode` check the same new fields, references and coverage constraints on independent wire types. Read primary type IDs where needed. Use a shared corpus of valid and mutated JSON through both CLIs. |
| Published contract | Change `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md` and both readers in the field's first PR. Exercise schema, scanner `saved_schema_test.go` and Agent `wire_shape_test.go`. Keep `scan-run.json` closed. |

For rules 2 and 3 both readers check each eligible operation against the saved uses at that span, including omitted places, and require exactly one matching card or
included-page relation. Reject missing, doubled, split, misplaced or forged members, even with corrected counts. Check page evidence and function equality. No
consumer may recompute a different home as a fallback for an invalid known rule. The Agent verifies relations, then follows the saved index. The scanner alone
builds it. No reader can establish from JSON alone that a source label is truthful. Preserve the distinction between consistent records and a trusted capture.

An absent whole optional extension can be an old writer. A missing required array under a known version is invalid. Removing the whole object cannot be
distinguished from a legacy file without independently pinned bytes. For newer rules validate the common shape and references, show “Recorded by a newer rule”,
ignore unknown roles and withhold unsupported membership. Keep all records accessible. Avoid changing acceptance of existing v1 payloads.

Native v4/p7 HTML uses saved findings. For v1 or no index, derive a local view of the homes from saved facts only, marked “Grouped for this view”. Missing functions
fall back to exact operations. An explicit notice distinguishes unavailable shared metadata from zero matches. A known legacy project or deployment scope can be displayed as recorded. Show a session
label without asserting universal reach. Preserve more specific saved scope evidence when unambiguous. Accept a legacy route mount only with matching mount evidence and entry. Otherwise show the qualifier with scope unknown. The Agent
reads native reports only. With no supported index it returns unknown shared membership and preserves existing place facts. Scanner-only compatibility conversion
stays labelled regenerated. Never write back to a saved report.

## 3. Assigning homes and counting problems

Use one pure projection in `scan/internal/analysis`, provisionally `BuildHomes`. It takes the report's saved facts and final findings. It returns the index of
homes, card memberships, per-entry links and totals. Keep presentation strings out. The entry key is always the entry ID, including for events, pages, resolvers and
services with identical labels.

1. Index entries, invocations, dispatch, places, uses and findings by ID. Pair a use with its
   finding via `use_id`. Preserve the occurrence queues used by `report.BuildReview` for converted
   reports that repeat IDs. Keep ambiguous historical occurrences local with an explanatory note.
2. Partition settings first by the scope rules in section 2.1. One proven entry scope goes to
   that route. All other settings go to part one. Fold repeated records for the same setting,
   respecting distinct applications and scope qualifiers. Keep every check and its evidence.
3. For other records collect the set of distinct entries per source-backed operation, across
   kinds and statuses. Use file, digest and byte range. The displayed line is the start line.
   Two calls on the same line have distinct ranges. Missing reliable coordinates disable sharing.
   Two uses from one route count as one entry. Include quiet callers before computing reach.
4. For exactly two entries, check for one direct page. Require a `server_file_mapping` dispatch
   with registration and callable covering the same file root as its entry and containing
   the operation. Match the digest and span. The second entry must be a page registered in a different file.
   File mapping is saved dispatch evidence, independent of file extension. The other page owns
   the full record set. Say “Also recorded through direct access” and link both ways. Without
   explicit include evidence avoid asserting how control reached the file. Two including pages,
   multiple possible owners or insufficient proof leave the shared operation on a card.
5. Otherwise two or more entries put the operation on a card. Group by referenced function ID,
   falling back to one card per precise operation. Leave one-entry operations with their route.
   A wrapper or transfer by itself cannot own a problem. An operation inside one follows the
   same rule as any other. A wrapper used by 64 routes must never acquire their 118 handler rows.
6. Attach the home to **every** record before rendering folds. Use existing `grouped_into`
   for evidence navigation only. Partition a group spanning homes or types into local
   subsets without copying the representative's verdict, evidence or counts across them.
   For every entry retain links to its shared and included records, even when it owns no items.
   A missing entry in a converted file gets an unresolved route row. No finding disappears.

Write headlines, counts and origin descriptions from the current membership. `groupSinks`
already appends aggregate prose to a representative's saved `Summary`. Show that unchanged
text only as labelled original record detail, never as the message for a new home. Do not
parse prose to recover fields.

A problem is a distinct operation and primary finding type within its home. Use the first `type_ids` member emitted by `findingTypeIDs`, falling back to the
underlying check kind or use kind when absent. Keep additional labels searchable. For settings use the setting site, primary type and effective scope with its
target. Show different checks at the same site as distinct details. Never merge operations by matching prose, names or filenames alone.

Count a problem once if it contains Confirmed, Poor practice or Review. Its priority is the worst of those. The Review family includes `needs_review`,
`needs_evidence` and `supported_potential`. Keep raw statuses in details. Fold Protected and Not applicable separately. A quiet-only problem contributes zero to the
headline and remains available. Report distinct operation places, function cards, entries and underlying records separately.

Within a problem group by status and the set of recorded input origins. Use the dependency slot, source kind, source coordinate and digest, and stored-origin
evidence when available. Normalize duplicates within a use. Preserve multiple sources as one set. Missing evidence gets “Origin not recorded”. A different proof,
configured logging variant, remedy or blocker remains individually readable. Never transfer a representative's explanation to other members. Deduplicate entry IDs
within each displayed group. A route can belong to several groups. Document overlap beside the counts.

For the DVWA design example the headline is 2 settings, 6 shared problems at 3 operations, 82 local problems and 174 entries. At line 388 the 71 Confirmed output
records include 67 reflected and 4 stored. Present both under a cross-site scripting heading, retaining the two type labels. The 24 distinct Confirmed callers
overlap with other groups. One information exposure record, nine Poor practice records and two Review records complete the 83 records. The exact figures describe
this example only.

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
standalone entry points and regenerate older exports on a copy. Do not overwrite a validated saved index, recompute statuses on native HTML, or change run publication and
read-back verification. A regenerated view must rebuild its derived membership from its own final records and explain the regeneration.

## 4. The report for people

### First screen and order

Keep the report title, run identity, limitations and limited-run warning prominent. Explain
the three homes in one sentence. Lead with the active sum, then part links and a separate
route count. Example · “90 problems to check · 2 settings · 6 shared · 82 local · 174 routes”.
“Start here” links to the worst active problem with location and recorded reach. Within
one priority rank known counts first, descending, then unknown reach. Break remaining ties
by file, byte offset, primary type and unique ID. For settings count distinct proven members
only. Say “Reach not recorded” for missing or empty rosters and “N recorded in this selection”
for a known partial selection. A carrier is never proof of reach. When `SelectEntries` in
`analysis/report_entries.go` excludes the carrier, its use is no longer present. Preserve
that selection. If no settings remain, HTML and text say “No settings recorded in this
selection”. The Agent sees only retained records and the existing scope information.
Absence in a filtered capture cannot establish absence elsewhere. With no active problems
state that alongside limitations and unjudged work. Disclose record and group totals, gaps
and definitions separately.

1. **Settings** has separate counts for “App-wide settings”, “For this scope” and “Scope
   not recorded”. List known applications separately. Give each setting its location, scope, status, reason and
   evidence. Link to an exact member roster where known. List application membership once.
2. **Shared code** shows one summary per function or fallback operation, highest priority
   first. Use reach as the next sort key. A summary shows name, file and lines, unique routes
   and status words with their distinct route counts. Opening it reveals operations in line
   order, then problems, worst status first within each, origins and routes. Put an explicit
   “First problem” link to the worst line in a multi-line card.
3. **Routes** retains server/API and browser subdivisions, other entry kinds, registration
   locations, sorting, gaps and entries with no local problem. Sort by worst reachable active
   result, then local count, shared count, label and ID. Keep routes with shared links visible.
   Fold entries with neither local nor shared active work behind a count. Each still has an
   addressable summary, its own gaps and access to settings.

Keep framework observations, scope and limitations and glossary after the three parts. Reuse current label colors and words. Red means Confirmed, orange Poor
practice, blue Review, green Protected for the named claim only. Use neutral labels for Not applicable and for facts. “None found in this scan”, “Not recorded” and
“Only selected entries were scanned” have different meanings. Always say “Recorded routes only. Other callers may exist.” Use `sharedEntryScoped`, `only_families`,
`skipped_families` and available run coverage to qualify the counts. A single selected route can have a local home without establishing exclusive use.

### Reading and returning

```text
Shared code    UserPref::getFromCookie()    src/Services/UserPref.php:36
12 recorded routes    Confirmed 11    Review 1
  Unsafe deserialization
    Confirmed    11 routes    [first ten links]  [Show 1 more]
    Review        1 route     [ANY /reset]  [Why this needs review]
  Check each caller. Different callers can need different repairs.

ANY /reset
  Problems of this route                         [local evidence]
  Shared code    getFromCookie() · Review here    [Go to line 36]
  Settings in this scan                           [Go to settings]
```

Give each card one “All N recorded routes” roster, deduplicated by entry ID across lines,
origins and statuses, including quiet outcomes. Opening the card reveals up to ten route
names. Use a labelled checkbox and a remainder count for the rest. Keep origin and subset
lists collapsed initially, with their counts. Link identical sets to the same roster.

Under each roster name provide separately addressable contexts for each problem and outcome,
with line, status, link to proof and direct return to the entry. The target identifies the
problem **and** the caller and outcome, even for two lines sharing a roster. Refer to these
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
operation, model and blocker details under their home. `SharedCodeConsoleLine` is the separate short bundle notice on stderr. Update its counts and coverage wording
without contaminating JSON stdout.

```text
To check   Settings 1   Shared problems 2 in 1 function   Local problems 0   Routes 42
Settings   S1  Deployment · Review
Shared     C1  notify() · lib/webhook.ts · 42 recorded routes
  18  Outbound request · Review       all C1 routes
  40  Sensitive data logging · Review all C1 routes
  C1 routes  E1 GET /one, E2 GET /two, … [abbreviated here]
Routes     E1 GET /one · no local problem · C1 lines 18, 40 Review · see S1
```

### SARIF 2.1.0

`report/sarif.go` emits one result per card problem across statuses. Apply the same aggregation to settings and page-owned problems. Keep existing local results
where already equivalent. Use the worst member's `resultKind`, `ruleIdentity`, primary operation and message context, with ties by finding ID. Preserve every
member's rule, status, entry, finding and use IDs in properties. Keep different outbound proofs separate inside that result. Do not present the first proof as
common. Keep rule definitions, entry locations, supported flows with their originating use, manifest limits and invocation notifications. Index route metadata once
per run. Use explicit pre-06 entry fields for `scan.entry` and invocation `scan.entries`.
Neither may embed middleware occurrences or dangling directory references. Avoid a scan of all entries or all uses for each result.

```json
{
  "ruleId":"scan/unsafe-deserialization","kind":"fail","level":"warning",
  "message":{"text":"2 recorded routes. Confirmed on 1, Review on 1."},
  "locations":[{"physicalLocation":{"artifactLocation":{"uri":"src/Prefs.php"},"region":{"startLine":36}}}],
  "partialFingerprints":{"zazzlesProblem/v1":"abc…"},
  "properties":{"scan.home":"shared","scan.cardId":"card:v1:abc…",
    "scan.members":[
      {"entryId":"e1","useId":"u1","findingId":"f1","status":"confirmed_vulnerability","ruleId":"scan/unsafe-deserialization"},
      {"entryId":"e2","useId":"u2","findingId":"f2","status":"needs_evidence","ruleId":"scan/unsafe-deserialization"}
    ]}
}
```

For `zazzlesProblem/v1` hash compact Go JSON [file, start byte, exclusive end byte, primary type].
Append the setting target [kind, application ID or null, effective qualifier or null, sorted
exact entry IDs or null] for settings. For local results append the owner entry ID.
Without reliable coordinates omit the new key. A singleton can have no fingerprint. Exclude status, incidental callers, representative and card ID. Keep a legacy key alongside it only for a unique one-to-one predecessor with the same meaning. `sinkGroupFingerprint` omits status, while
`outboundObservationKey` includes it. Two old alerts cannot both be guaranteed to survive a merge. Preserve prior keys as provenance in properties for ambiguous
cases. Publish a migration note. Compare exports for caller changes, status changes, file moves and mixed proofs. No claim about a host's alert continuity without a
host test. Do not emit fixes or middleware-only results.

### Agent packet

Keep the closed [v1 schema](../../../docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json) and v1 requests working. A v2 request selects the compact response.
Never send v2 to an unsuspecting v1 client. The installed guide uses v2 with the matching binary. An older binary needs v1. An older supported report still works
under v2, with explicit unknowns.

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
      "gaps":["access_guard_unmodeled"]},"middleware":null},
    {"id":"e2","label":"GET /two","access":null,"middleware":null}
  ],
  "functions":[{"id":"fn1","name":"send","path":"src/events.ts","start_line":12,"end_line":45,
                "card_id":"c1","other_members":[],"other_total":0,"other_omitted":0}],
  "cards":[{"id":"c1","function_id":"fn1",
            "entry_ids":["e1","e2"],"place_ids":["p1","p2"],"entries_omitted":0}],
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
selected members even beyond the cap. No extra work IDs are selected. Project access authentication, roles, source kind, safe bounded label, location, gap codes and `rejects_all` where recorded, once per entry.
Use null for unavailable access or middleware. Keep access separate from ordered middleware references, whose definitions use the response directory. Include
requested entries with no work items. Keep the empty-selection and hold semantics.

Reserve nullable `middleware_context` in v2 separately from the definition table. Use
null before rule 3. For supported data include one row per resolved non-inline registration
ID on requested entries, sorted by that ID. Example fragment ·
`{"middleware_id":"m1","entry_ids":["e1","e2"],"entries_total":2,"entries_omitted":0,"roster_targets":["review-folder-abc…"],"rosters_total":1,"rosters_omitted":0}`.
Count distinct recorded callers across folders. Include selected callers plus up to 128
others per registration within the global limits. Use the distinct report fragments
from section 2.4 for retained callers' folders, with counts against all relevant folders.
Count these references against the same global context budget. A fragment names a section
of the matching HTML report when available. It never authorizes opening an external URL.
Avoid recursive expansion of registrations reached only through context.

Selecting one member pulls in the card's other problems, their recorded callers and their statuses, without selecting them for work. Link other local problems in
the same function. For `notify` the card lists 42 entries once, with 112 member references split by operation. For a large selection retain all selected items and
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

| Prior offline reference | Peak memory | Elapsed | Findings | Stress case |
| --- | ---: | ---: | ---: | --- |
| vulnpy | 1.8–1.9 GB | 5.3 s | 229 MiB | 2,214 entries |
| DVWA | 0.45–0.53 GB | 1.7 s | 49 MiB | Large shared sites and a 7.7 MB page |
| Juice Shop | 0.3 GB | 31 s | 15 MiB | Many files and repeated callers |

These historical values establish scale. Compare each change with its own parent on the same machine, revision of the input, options, toolchain and selected entry
set. Use one warm-up and five alternating measured pairs, sequentially and offline. Report raw values, median time, peak resident memory and byte counts for
findings, HTML, SARIF, text and packet. Stop any scan at one minute or 4 GB. A stopped run supplies no passing result. Measure the page from local open to usable
first summary, link activation and expanding a large roster, with and without script. Record browser, viewport, node count and heap where supported. Exercise 2,000
entries and a single high-fan-out function, then double records and edges separately. Include a held-out application before calling the design general.

Use [the performance specification](00-performance.md) before, during and after implementation. Growth of 5% or more prompts investigation.
The percentage alone never blocks acceptance. Report cumulative change from the original base too. For new outputs and zero baselines give absolute values.
Describe variability, identify the cause where possible and explain any trade-off. Preserve every record even when doing so costs space.

Budget additional memory and output proportional to records, entries, definitions and actual membership edges. Index once by ID and coordinate. Traverse
dependencies once per use. Use existing deterministic order or fixed-width ID ordering for indexes. Account separately for display sorts, which can take `n log n`
comparisons. No nested scan over all routes per problem, all uses per group, all definitions per sink or all possible absent neighbors. For directory comparisons
compute counts by subtraction from the eligible roster. Walk past recorded members only until ten examples are found. Each skipped member charges to a real edge.
Measure reader validation and manifest publication too.

Legacy wrapper arrays are a separate cost. `sharedSiblings` records unwrapped entries in
each affected folder per wrapper. Even with indexed lookup, a thousand wrappers and two
thousand unwrapped neighbors in one folder require two million sibling references. This
already exceeds the one-million reference budget before new facts. Report this as a
legacy limit. Preserve readable compatibility within budget and test bounded rejection.
In 04 build sorted eligible lists once by directory and charge output to actual legacy
references. In 03 use one linked folder roster for other wrappers. Never multiply these
lists again for each card. Changing the saved wrapper representation needs its own
versioned decision.

Full digests cost space. For example 112 references to one 70-character function ID spend 7,840 bytes on the values alone. Store the definition once and no source
text on cards. Compare this with the [packet measurements](research-scan-data.md#5-what-does-it-cost). The older caller fields can dominate the response even before
a card is added. Leave deduplication of existing source evidence to [issue 256](https://github.com/zazzcode/zazzles/issues/256). Changing evidence storage here
would combine a format migration with a presentation change.
