# Saved Code Scan findings

[Code Scan documentation](README.md) · [Running scans](running-scans.md) ·
[JSON Schema](schema/zazzles.scan.findings.v4.schema.json)

`findings.json` stores the evidence and presentation together. Keep the original
bytes when saving evidence for remediation. Standalone HTML and SARIF exports
read the saved presentation as written. Use the persisted JSON for IDs, group
membership, assessment answers and provenance.

A reader reads the report that its own build writes: `schema_version` 4 and
`presentation_version` 7, without `source_schema_version`. The version is checked
first. A report of another version is not converted: `--validate-run` and both
exports exit 1, leave stdout empty and print one message that names the version
found, for example:

```text
scan: this report has schema_version 3; this build reads schema_version 4: rescan the application with this build
```

| Saved report | Offline HTML and SARIF | Remediation reader |
| --- | --- | --- |
| `schema_version` 4 and `presentation_version` 7 | Validate the saved records before rendering | Validate the same persisted evidence. Qualification also needs run provenance, input and coverage evidence, and independent pins |
| Another version, a `source_schema_version`, or shared code of another rule or without `version` | Exit 1 with the message above | Exit 1 with `invalid_schema` and the same message; no inspection or packet |
| A key this build does not write | Read; the key is ignored, except inside a finding's `strategy` and a shared place's `counts`, which are closed and refuse it | The same |
| Malformed input, missing or null `uses` | Exit 1, report the reason on stderr, and leave stdout empty | Reject |

## Structural projection

The [Draft 2020-12 JSON Schema](schema/zazzles.scan.findings.v4.schema.json)
covers the fields an independent reader uses from v4/p7 data.
It permits additional analyzer metadata. Apply the cross-record and
raw-input rules below as well as the schema assertions.

| Record | Required non-null keys |
| --- | --- |
| Report | `schema_version`, `presentation_version`, `uses` |
| Use | `id`, `entry_id`, `invocation_context_id`, `kind`, `sink`, `assessment` |
| Finding | `id`, `use_id`, `entry_id`, `invocation_context_id`, `record_type`, `status`, `assessment_state` |
| Entry | `id`, `kind`, `instance_id`, `location` |
| Registration | `id`, `entry_id`, `origin` |
| Dispatch binding | `id`, `entry_id`, `registration_id`, `mechanism`, `resolution` |
| Callable | `id`, `language`, `definition` |
| Invocation context | `id`, `entry_id`, `dispatch_binding_id` |
| Evidence | `kind`, `text`, `span`, `sha256` |
| Span | `file`, `start_line`, `end_line`, `start_byte`, `end_byte` |
| Dependency | `source` |
| Control edge | `from`, `to`, `kind` |
| Gap | `kind`, `detail`, `at` |
| Assessment | `status` |
| Evidence omission | `kind`, `span`, `bytes` |
| Path-group result | `group`, `key`, `dependencies`, `status` |
| Resolution | `question`, `question_version`, `answer`, `verified` |
| Function around an operation | `id`, `name`, `span`, `sha256` (optional: `parent_id`, `returned`) |

`uses` may be an empty array. `findings` must be an array when present and may
be omitted only when `uses` is empty. The optional finding fields
`grouped_into`, `grouped_use_ids`, `linked_use_ids`, and `related_findings`
must be a string or array of IDs as specified when present. The optional
assessment fields `deduplicated_from`, `request_digest`, and `finding_status`
must be strings when present. Explicit null is invalid for all seven fields.

Catalog collections (`entries`,
`registrations`, `dispatch_bindings`, `callables`, `invocation_contexts`),
`files`, and report `gaps` can be omitted or null when no corresponding
records are supplied. An optional null or omitted field supplies no positive
evidence. Array items in the projection are non-null.

Offline exports cap saved input at 512 MiB. The reader requires one
well-formed JSON value and rejects invalid UTF-8, unpaired Unicode surrogates,
duplicate member names after escape decoding, case aliases of contract fields,
and wrong types. It allows up to 80 levels of nesting and 1,000,000 indexed
records and references. Validation diagnostics identify the failing field
and reason with no raw field contents.

## Persisted references

- Join each finding to exactly one use by `findings[].use_id`; every use has
  exactly one finding. Treat IDs as opaque, nonempty keys. Resolve references
  in their declared namespaces, independent of array order or any ID prefix.
  Keep catalog IDs distinct. Show the Finding ID to people and use the Use ID
  to reach evidence within the same saved report.
- The finding and use identify the same entry and invocation. Follow the
  invocation to its dispatch binding, then the binding to its registration
  and, when known, callable. Owners must agree at each step. A `resolved`
  dispatch has a callable, a `partial` dispatch has a callable and gaps, and
  an `unresolved` dispatch has gaps. Applicable invocation controls must
  reference that invocation and dispatch. Preserve typed HTTP, browser,
  GraphQL, gRPC and function metadata and explicit gaps.
- `grouped_into` references the representative **Finding ID**.
  `grouped_use_ids` lists the folded **Use IDs**. Each membership appears
  exactly once on both sides, with one direct representative per folded
  record. Reject dangling, duplicate, self, nested and cyclic memberships.
  Each member keeps its own assessment and original caller in the JSON.
- A fold requires matching use kind, nonempty sink file, start and end
  byte offsets, presented status, and configured-log class. The latter applies
  to `log_sink_candidate` records with a dependency whose source kind is
  `configuration_source`. Outbound observations also require matching nonempty
  destination proof. Proof uses the contract, binding, destination operand,
  origin and transfers, controls and retained blockers described below.
- `linked_use_ids` is reciprocal and uses Use IDs. It links independent
  claims on a compatible recorded operation and invocation, including nested
  template and rendering operations. `related_findings` uses Finding IDs and
  expresses a directional association between an authorization claim and an
  SSRF claim named in its recorded `authorization.server_side_requests`. Both
  arrays reject self references, duplicates and incorrect endpoints. Preserve
  each claim's assessment.

For outbound folds, compare the destination origin, verified operation, contract,
transport, operand slot, sink and operand evidence, binding evidence, applicable
controls, origin paths and blockers. A request-origin or unestablished
destination, a request path, missing binding/operand/origin evidence, or an
unresolved origin or transform in the destination ledger prevents a fold.
Use `outbound.destination_provenance` when supplied. The recorded external-data
fallback uses a bound API model, destination dependencies and local gaps when
the destination ledger is absent. There is no fallback for an observation with
only sink location and an origin label. The proof comparison sorts and
deduplicates evidence items, and ignores simple alias transfers on paths whose
origin is other than external data. See the
[fold implementation](../../scan/internal/report/outbound_grouping.go).

## Evidence and assessment

Evidence shares the source file's whole-file SHA-256 when the hash is recorded. Digests use 64 lowercase hexadecimal characters.
The optional file inventory can omit auxiliary inputs. Compare known hashes
within each file and check span order and known file bounds. Located spans have
one-based lines and zero-based byte offsets. An unlocated gap can carry an
empty span. For `symfony_config_unread`, `config_file_unread`, and `work_limit`,
a gap may record the unread file with a start line of 1 and zero end line
and byte offsets. The location identifies an unknown observation. Treat saved paths as labels. Excerpts and model-facing text do
not establish the whole-file hash.

Dependencies retain source evidence and ordered transfers. Path-group
`dependencies` and `omitted`, resolution `dependency`, and analyzer-specific
path and control indices refer to zero-based positions in the owning use.
Each recorded path and input-value fact requires its dependency index.
Filesystem path controls index the path's guards. Guard and extractor
records carry a required context index. Command path controls, operand
context indices, and the required indices on upload and deserialization
controls refer to the use's context evidence. Check each
consumed index within its corresponding array. `completeness`
separates required evidence roles, supplied evidence, blockers, coverage
limits, and resolved gaps. A resolution marked `discharged` must be verified
and any referenced blocker and dependency must belong to that claim. An
evidence omission describes what was withheld from a bounded request. A
`lossless` omission records that the same source text was supplied elsewhere.

| Field | Values and interpretation |
| --- | --- |
| `assessment.status`, `assessment.path_groups[].status`, `findings[].assessment_state` | `not_run`, `completed`, `failed`. Reflect the same assessment completion state. |
| `assessment.answers` | Raw versioned model choices when present. Keep question version and request digest with the answers. |
| `assessment.finding_status`, `assessment.path_groups[].finding_status` | Recorded assessment outcome when present. It uses the status vocabulary below and can differ from supported presentation. |
| `findings[].blocking_evidence[]` | For a Review record, what stopped a verdict: `kind`, `detail` and `source`. `policy` is a rule that decides after the judgment. `scanner` is a gap of the record or required evidence that is missing. |
| `assessment.follow_up.status` | What happened to the one follow-up question of a record: `sent`, `answered_by_contract` (the request already described the item), `unresolved` (the scanned source does not define the item exactly once), `not_sent` (the record is no assessed Review record of its own) or `failed`. |
| `findings[].model_resolved` | Present when the status rests on a point that the model settled: provider, model, question versions, the cited evidence and the blockers it resolved. |
| `findings[].status` | One of the [saved statuses](interpreting-results.md#current-presentation-statuses). |
| `findings[].record_type` | `finding` for vulnerability and practice outcomes, `protection` for scoped protection, and `analysis` for review and advisory outcomes. |

In SARIF, the properties of a result carry the same facts as `scan.assessmentState`,
`scan.blockingEvidence` and `scan.linkedUseIds`, and `scan.modelResolved` for a
[model-resolved record](interpreting-results.md#model-resolved-records).

`findings[].strategy` is optional. A report from a build before strategies has
none. When present it names the repair pattern that the scanner chose from the
use's kind, the final status, the answers of a completed assessment and three
closed scanner codes. It never sets or changes a status. When present it is an object, never null,
with exactly these six members:

| Member | Values and interpretation |
| --- | --- |
| `primary` | Strategy ID, lowercase words joined by hyphens and at most 64 characters, or null. |
| `also` | Up to two other strategy IDs that also fit, in order. Never the primary or a repeat. |
| `established` | True for `confirmed_vulnerability`, `confirmed_data_exposure` and `poor_practice`. Otherwise the strategy is the pattern to check. |
| `basis` | `answer`, `fact` (a scanner code), `kind` (the kind's default) or `practice_rule` (a scanner rule, not an answer, established the `poor_practice` or `confirmed_data_exposure` status). It is the basis exactly when the status asks for a repair and the assessment did not set it; readers refuse a report that names it otherwise or names another basis there. Without a practice rule it is `answer` when the first matching selector of the kind names an answer, `fact` when it names only a code, and `kind` when none matches. Null without a primary. |
| `matched` | The saved answers of a completed assessment that the first matching selector names, with their values, also under `practice_rule`. Empty when that selector names only a code or none matches. |
| `reason` | Null with a primary. Otherwise `no_repair_for_status` for `protected_for_claim` and `not_applicable`, or `no_strategy_for_kind` for an observation kind. |

Readers accept a well-formed ID that their selector table does not name, so a
report from a build with a new strategy stays readable, and reject a strategy
that breaks these rules. Both readers select again from the use's kind, its
answers and its codes, with the same selector table as the scanner. They
refuse a `basis` or `matched` that the table does not select, a primary for a
kind without a strategy, and `no_strategy_for_kind` for a kind that has one.
A strategy that the table names must be the one it selects for the record:
the primary as `primary`, another as one of `also`. A report that another
selector table wrote is refused where the two differ. Each reader says so and
asks for a new scan.

<a id="settings"></a>

### Settings

A configuration use can carry `setting_scope`: how far the setting reaches, set by the analyzer
that read it. The report can carry `applications`, the project roots that settings name. Both fields
are optional and absent in a report from a build before setting scopes; when present they are never
null, and an `application_id` or `qualifier` is never empty. A reach that cannot be saved is kind
`unknown`, with a report gap `setting_scope_unrecorded`. They change no ID, status, assessment or request.

| Member | Values and interpretation |
| --- | --- |
| `uses[].setting_scope.kind` | `application`: holds for the whole application. `group`: holds for a part of it, such as a directory or a path prefix. `entry`: holds for its own entry only. `unknown`: the reach is missing, contradictory or unresolved. |
| `uses[].setting_scope.application_id` | Only on `application`: a row of `applications` when the analyzer proved the project root. |
| `uses[].setting_scope.entry_ids` | `entry`: exactly the use's own entry. `group`: two or more sorted entries, or absent when the analyzer could not list them all. Absent on `application` and `unknown`. |
| `uses[].setting_scope.qualifier` | Optional label of at most 120 characters on one line, such as `when@prod` or `/admin`. It differs from `configuration.scope` and is absent on `unknown`. |
| `applications[]` | `id` (`app:v1:` and a SHA-256 of the JSON array `["application", root]`), `root` (a clean path relative to the scan root, or `.`) and `entry_ids`: the entries whose file lies under `root` and under no deeper root, entries of every kind. Sorted by ID; member lists are sorted and disjoint. |

A run of selected entries keeps only selected entries in these lists. A group left with fewer
than two loses its list and keeps its kind. Both readers check these rules.

<a id="function-around-an-operation"></a>

### Function around an operation

A use can name the function that holds its operation. In `lib/webhook.ts`, `notify` sends a
request at line 18 and runs a command at line 40. Both uses carry the same `function_id`, and the
top-level `functions` table has one row for `notify`, lines 14 to 44. A reader can then group the
two operations and point to one place in the code without reading the source.

| Member | Values and interpretation |
| --- | --- |
| `uses[].function_id` | The `id` of a row of `functions`. Absent in the cases listed below. Never empty or null. |
| `functions[].id` | `fn:v1:` and the SHA-256 of the ID input below, in lowercase hexadecimal. An edit anywhere in the file gives a new ID. |
| `functions[].name` | The name as the source writes it, on one line of at most 120 characters: a declared name, `Class.method` (PHP `Class::method`, without the namespace), a function's own name, or the name it is assigned to, such as `handler`, `exports.index`, `this.load`, `$this->cb` or `self::$cb`. An unnamed default export is `default`. A function without a name is `function returned by` its factory, or `function (no name) (file:line)`, as described below. The name is a label, not an identity: two methods `execute` of one file are two rows, and so are two functions without a name on one line. |
| `functions[].span`, `sha256` | The whole function with its signature, and the digest of its file. It is the code around the operation, which can differ from the route handler; `callables[]` records the handler. |

The function is the smallest one whose own code holds the operation: the operation lies in its
parameters or its body. Decorators and attributes attached to a function, a method, a class or a
parameter, a computed key and the name are outside the function they are attached to, because they
run when the definition runs. So `@Use(check())` on a method, `@Body(check())` on one of its
parameters, `#[Route(check())]` on a PHP method and `@app.route(check())` on a Python function
belong to the function around the definition, or to none at file level.

A function assigned by a plain assignment or declaration (`=`, not `+=` or `||=`) is named by the
left side when that side consists only of names: identifiers, property or member names, `this`,
`self` or `$this`, and the operators between them, such as `.`, `->` and `::`. The name joins them
as written, without spaces, line breaks or comments, so `$this` on one line and `->cb` on the next is
`$this->cb`. A computed part, an index, a call or a string on the left side gives no name. The key of
an object-literal property, a method or a class field is read by the same rule:
`{ ping: (req, res) => ... }` is `ping`, and a string, number or computed key, such as
`{ 'run-cmd': function () {} }`, gives no name. A function with a name of its own, such as `function namedHandler() {}`, has that name
wherever it is written.

A function without a name of its own that another function returns is named after that function, its
factory: in `function isAuthorized() { return (req, res, next) => { ... } }` the arrow function is
`function returned by isAuthorized`. Returned means the value of a `return` statement or the body of
an arrow function or `lambda`, also inside parentheses, a type wrapper, a branch of a conditional, or an
operand of an operator whose value can be that operand: `??` and PHP's `?:`, `||` and the right side of
`&&` in JavaScript, `or` and the right side of `and` in Python, the last operand of JavaScript's comma
operator, the value of Python's `:=`, and the result of an arm of PHP's `match`. The left side of `&&` or
`and` does not count: a function is truthy, so the value is the right side. Its range is its own, so its
work is never the factory's. A returned function inside another returned one counts as the nearest, named
after the nearest function with a name around it. A returned inner function with a name of its own keeps
that name.

Any other function without a name is a function of its own too, with its own range, and is labelled by its
file and first line, as [its entry](#a-function-that-the-project-does-not-call) is:
`function (no name) (server.js:12)`. A function written in the arguments of a call is this case, such as
`app.use((req, res, next) => { ... })`, a route handler or `items.forEach(...)`, and so are a function called where
it is written, one under a string or computed key, a PHP property hook (`get`, `set`), a function
returned by one without a name, and a closure that a PHP file itself returns
(`<?php return function ($app) { ... };`). When the label would pass 120 characters or one line, it is
`function (no name)`, and `span` has the place. `function_id` never names a function further out,
because the outer function does not run that code itself.

A row says which function is around it, so that a reader can put a callback on the
[card](#shared-code) of the function that it is written in:

- `parent_id` is the row of the function directly around a function without a name, when this one is
  that one's own code. In `function audit(req) { find(req).then((rows) => { ... }); }` the row of the
  callback names `audit`.
- `returned` is `true` when the function of `parent_id` returns this one. A function with a name has a
  `parent_id` only then: in `def limiter(name):` with `def hit(req): ...` and `return hit`, the row of
  `hit` names `limiter`. For a function returned by its name, `returned` is absent as soon as the name
  is written once more in the outer function, as in `hit.marked = True` before `return hit`, or when the
  definition or the `return` is not a statement of the outer function's body itself.
- Neither is present for any other function with a name, a method, a property hook, a function at file
  level, one in a decorator or a computed key, or one inside a function with a syntax error.

A use has no `function_id` in exactly these cases:

- the operation is outside any function's own code: file-level or module code, a class body, and
  the decorators and attributes of the definitions there;
- the smallest function around it contains a syntax error
  anywhere inside it. An unknown function is better than a wrong range;
- that function has a name that cannot be saved: more than 120 characters, or more than one line;
- the operation has no byte range, or its file was not parsed by the scan's adapters, or its digest
  is not that of the parsed file;
- the climb from the operation passes 4,096 syntax nodes without reaching a function.

The ID input is the compact JSON array `["function",file,sha256,start_byte,end_byte]`, in that
order and encoded in UTF-8: no white space, the two byte offsets as decimal integers, and the
strings escaped as Go's `encoding/json` writes them. In a saved path that means `"` as `\"`, the
characters `<`, `>` and `&` as `\u003c`, `\u003e` and `\u0026`, U+2028 and U+2029 as `\u2028` and
`\u2029`, and every other character as itself. A function at bytes 60 to 167 of `R&D/lib/relay.ts`
with the digest `8bd43def1d0a976cc4063aa6083ce66d8343a6c9ed8368e87d4b9a575393b122` hashes

```text
["function","R\u0026D/lib/relay.ts","8bd43def1d0a976cc4063aa6083ce66d8343a6c9ed8368e87d4b9a575393b122",60,167]
```

to the ID `fn:v1:15a5a97f09cb2b2d3b6c446b0d20aec3f0b3cb0d1a1df11500292362a9ee09d6`.

A function entry (see
[A function that the project does not call](#a-function-that-the-project-does-not-call)) is a
different record; nothing ties the two.

The `functions` table is absent in a report from a build before it; a new report always has it,
empty when no operation lies in a function. Rows are sorted by ID. Each is named by a use, or by the `parent_id` of another row, or is the
callback that a function entry of a use is. A run of selected entries keeps only the rows that its
uses need. No field of the table is sent to the decision model, and none changes an ID, status, assessment or request. Both readers
check that a row carries the digest of its file in `files` where the file is listed, that each
reference names a row of the operation's file and digest whose bytes and lines hold the operation,
that no smaller row holds it, that uses at one operation agree, that two rows of one file are
nested or apart, and that `parent_id` names the smallest other row that holds the function. The page names the function on its row of shared code, and a saved card names it
in [`function_id`](#shared-code).

### Shared code

The top-level `shared_code` object is optional. A report from a build before
shared code has none. When present it is never null. It lists the places in the
code that two or more entries reach, and every operation on the card of a function,
also one that a single entry reaches. It is computed after the final statuses from saved
fields only. Sharing is a fact. It does not show that one repair is enough, that a
control is missing, or that an entry without a finding is safe.

| Member | Values and interpretation |
| --- | --- |
| `version` | Rule version, now 5. Rule 4 is rule 3 with the [registered functions](#registered-functions): it lists operations, value steps and wrappers, saves `cards` and `included_pages`, counts each repair outcome on its own, and adds `registrations`, `objects`, `file_digests`, `untied_left_out` and `untied_without_object`. Rule 5 gives one card to each function that two or more entries reach, with every operation inside it, and lists an operation that one entry reaches when it stands on a card. A report of another version asks for a rescan. |
| `places` | Every shared place, without a cap, ordered by `counts.vulnerable` and `counts.exposed` together, then `counts.poor_practice`, `counts.review` and `counts.entries`, each descending, then by `id`. |
| `places[].id` | `place:v1:` and a SHA-256 of the role, file, start and end byte and the file digest. An edit to the file gives a new ID. |
| `places[].role` | `operation`: the operation of a use. `value_step`: a function, recorded as `helper_definition`, that the use's value passes through. `wrapper`: a `wrapper_definition` that the framework analysis recorded for an entry. |
| `places[].evidence_kind`, `location`, `sha256` | The evidence kind, source span and file digest of the place. |
| `places[].title` | First line of the evidence text, at most 120 characters. For an operation, the first line of the smallest function that holds it, when one is recorded. |
| `places[].counts` | `entries`, `entries_to_repair` (the entries with at least one vulnerable, exposed or poor practice use), and the listed uses by [outcome](interpreting-results.md#saved-values-and-labels): `vulnerable`, `exposed`, `poor_practice`, `review`, `protected`, `not_applicable`. Every key is there, zeros included, and no other key: a report of rule 3 that also holds `findings` or `entries_with_finding`, the combined numbers of rule 2, is malformed. |
| `places[].entries[]` | `entry_id`, the `use_ids` of that entry at the place and their distinct final `statuses`, each sorted. Sorted by entry ID. Two or more, or one for an operation that stands on a card. |
| `places[].entries[].input_source_here` | For a value step: `inside` when every recorded source of the values that pass through lies inside the place, `outside` when none does, `mixed` otherwise. It says where the analyzer recorded the input, not where the code reads it. Null for other roles. |
| `places[].siblings_without` | For a wrapper: entries in the folder of an entry that records it, that record neither it nor another wrapper place. Empty for other roles. |
| `cards` | The rows of the shared code part: one card for each [function](#function-around-an-operation) that two or more distinct entries reach, or one for such an operation without a recorded function. The entries of a card are those of its places; no registration gives it one. A card is a code item, as a route is: its places can hold problems of several types, each reached by its own entries. Sorted by `id`. An empty array when there is none. |
| `cards[].id` | `card:v1:` and the SHA-256 of the compact JSON array `["card", function ID]`, or `["operation", place ID]` for a card without a function. |
| `cards[].function_id` | The function's ID; absent for a card without a function. |
| `cards[].place_ids` | Every operation place of the function and of its callbacks, sorted, also one that a single entry reaches. A card without a function holds one. |
| `included_pages` | Shared operations in a file that one page includes and one other entry opens directly; the page's entry owns their records, and they are on no card. Sorted by `place_id`. An empty array when there is none. |
| `included_pages[]` | `place_id` of the operation, `owner_entry_id` of the page, `direct_entry_id` of the entry that opens the file. |

A place is listed when two or more entries reach it and, for a value step, at least one
use there is a finding or Review. An operation whose records are all Protected or Not
Applicable is listed too, because a card shows every caller; so is an operation that one entry
reaches, when it stands on the card of its function; the page and SARIF list as
facts only the operations with a finding or Review. A value step needs a transfer of
one of the use's dependencies inside it whose kind is not `sink_binding`,
`receiver_binding`, `logger_binding`, `module_import` or `call_binding`; those kinds
bind the object an operation is called on, not the value. The use's handler, its entry
registration and the smallest function holding its operation are not value steps. A
wrapper place lists every use of every entry that records it, also an entry without
uses.

A function gets one card when two or more distinct entries reach it, joined over all of
its operations: the entries that reach an operation with a record that is no setting. Its operations are
those of its block: its own, and those of the callbacks written in it, step by step inward. A
function without a name is such a callback unless it is a function of its own, which it is when

- it is the callable of an entry that is not of the kind `function`, such as the handler of a route;
- it is the definition of a [registration](#registered-functions) that ties it to entries: `entry_ids` is
  not empty, `object_tie` is not `none`, or a `model` placement says before or after the handler;
- a function returns it (`returned`); or
- its row has no `parent_id`.

The function entries of the block, such as one for the function and one for a callback, are not
counted toward the two. One operation that two or
more entries reach has a card in any case, whichever entries they are.

**No [registration](#registered-functions) gives an entry to a card**: not a line of a route that names
the function, not a tie by the same object, and no saved `placement`. A row says that a line hands a
function over. It does not say that the function runs for a request. A function that only registrations
connect to routes is shown at its own `function` entry, and its routes are not established.

An operation counts when it has records and its file was read in one version; one
without a recorded function counts for itself. When exactly two entries reach the function, one that opens its file
directly, by a callable registered in that file that holds the operation, and a page registered in
another file that includes it, there is no card: an operation that both reach is an included page,
and one that a single entry reaches stays at that entry. A reader derives the rest from the saved records: the problems, their keys
and counts, the order of the rows and the entries of each.

Both readers check the shape: well-formed unique IDs, known entries and uses, each use
under its own entry, counts that match the listed statuses, known `input_source_here`
values and sorted lists. For cards and pages they check that each ID is well formed and
derived as above, that each place is an operation of the list on one card or page at most,
and that a function is known. The scanner's reader recomputes the list and rejects
any difference; the Agent checks each card and page against the records and the saved rows. Neither
reader reads the cards or pages of another rule. Both readers refuse such a report before
any of these checks and before the keys of `shared_code` are checked, with one message that
names the rule and asks for a rescan: `--validate-run` and the HTML and SARIF exports stop
with it. So a report of rule 2, which has other count names, is asked for a rescan and is
not called malformed. `shared_code` without `version` is another rule too. A `version` that
is not an integer, `null` included, is malformed, as for `schema_version`.

#### Registered functions

A registered function is a function, method, class or inline function of the project that a
line of code hands to other code: `app.use(check)`, `@bus.before` on a function,
`#[UseGuard(AuthGuard::class)]`, or its full name in a text, such as
`MIDDLEWARE = ["accounts.middleware.Trace"]`. Each such line is one row of
`shared_code.registrations`. A row is a fact about the code. It is no finding, gives no status,
never makes a result Protected and changes no other part of the report. The page and the
text export [show the rows as facts](interpreting-results.md#registered-functions); SARIF has none.

| Member | Values and interpretation |
| --- | --- |
| `registrations[]` | One row for each line that hands a function over and can matter for an entry, in source order: by the site's file, start byte and end byte, then `site_kind`, the definition, `result_handed` (false first) and `object_id` (null first). An empty array when there is none. A row saves no ID: a reader that needs one derives `reg:v1:` and the SHA-256 of the compact JSON array `["registration", site kind, site file, site digest, site start byte, site end byte, definition file, definition start byte, definition end byte, result_handed, object_id]`. One line that hands over a function and the result of calling it, `app.use(limit, limit())`, gives two rows. |
| Locations | `site`, `definition`, an object's `binding`, the `line` of `handed_to` and the `lines` of `package_values` are strings `<file>:<start line>-<end line>@<start byte>-<end byte>`: lines from 1, the end byte exclusive. A `definition` in the site's file leaves out `<file>:`, as `4-4@308-373`. The digest of a location's file is its `sha256` in `files`, or in `shared_code.file_digests` for a file that `files` does not list. A location's file is a safe relative path: valid UTF-8, with no `:`, `\`, control character or empty, `.` or `..` part. A line in a file with any other name, such as `Dockerfile.web:prod`, gives no row and no count. |
| `registrations[].site_kind`, `site` | The line that hands the function over. `site_kind` is `value` (the name stands as a value, or as a mark or base clause on the definition), `inline` (a function written in the call), `text` (a full name in a string or in a file that is no program) or `reader` (an existing reader supplies the row, and no line hands the function over). |
| `registrations[].name`, `definition`, `result_handed` | The function: its display name, or null for an inline function, and its location. `result_handed` is true when the line calls the function and hands over what the call returns (`app.use(limit(10))`). The definition is then still the function that the line calls, not the one that it returns. Every row has one: a value that names no definition is counted on its object (`unresolved_values`). |
| `registrations[].object_id` | The [object](#registered-functions) that the call is made on, or null: a receiver that is a package, or no receiver. |
| `registrations[].object_tie` | Which entries of its object the row is tied to: `none`; `all_entries`, every entry of `objects[].entry_ids`; or `not_function_entries`, those of them that are not of the kind `function`. The row of a `function` entry has `not_function_entries`, because two `function` entries are never tied to each other. Any value but `none` needs an `object_id` and reaches at least one entry. |
| `registrations[].entry_ids` | The entries that have this line as their own, their registration or a mark on their handler, and the entries that an existing reader records the line for (`placement` with the source `reader`). The other entries of its object are not listed here: `object_tie` names them. Empty when the row is tied through its object only. Sorted. |
| `registrations[].placement` | Null, or what is known about when the function runs: `source` (`reader` from the Express or Next.js reader, `model` from a later step), `runs` (`before_the_handler`, `after_the_handler`, `is_the_handler`, `called_inside_handlers`, `answers_unmatched_requests`, `not_for_requests` or `cannot_tell`; only the source `model` writes `called_inside_handlers`, called by handlers in their own code, and `answers_unmatched_requests`, a fallback for requests that no recorded entry handles), `reach` (`these_entries`: the row's entries; `group`; `cannot_tell`), `group` (null unless `reach` is `group`, which only the source `model` writes) and `order` (its place in the chain that the reader records, from 0, or null). |
| `registrations[].limits` | What was not read, sorted, from a closed list: `conditional` (the line stands in a branch or a loop), `object_unresolved` (the object has no binding that the scan resolves), `lines_left_out` (see the next member), `entries_left_out` and `files_unread` (a file of tests that was not read may hide a part of the row, because the definition or a tied entry lies in a file of tests). This build does not set `entries_left_out`. |
| `registrations[].lines_left_out` | The further lines of the same definition after its first 64; more than 0 exactly with the limit `lines_left_out`. |
| `objects[]` | One row for each object that a row names, sorted by `id`. An object with entries and no row is not saved. |
| `objects[].id` | `obj:v1:` and the SHA-256 of `["object", file, file digest, start byte, end byte]` of its binding. |
| `objects[].label`, `binding` | The name of the binding or null, and the location where it is bound. |
| `objects[].entry_ids` | The entries registered on the object: those with a registration of their own on it, and the `function` entries whose function a line hands to it. Sorted. |
| `objects[].entries_left_out`, `entries_outside_selection` | Entries not listed: none in this build, and the entries that a [filtered scan](#inputs-and-applied-scope) removed. A page then says that entries outside the selection are not shown, never that no entry shares the object. |
| `objects[].handed_to[]` | Each line that hands this object to another one, such as a router mounted on an application: `object_id` of the other object and the `line`. |
| `objects[].package_values` | `total` of the values from a package handed to the object, such as `app.use(cors())`, and the locations of the first 8 `lines`. They get no row. |
| `objects[].unresolved_values` | The values handed to the object that name no definition and no package, such as a parameter, an element or a spread. They get no row. A name that the language binds in every module, such as Python's `__name__` in `Flask(__name__)`, is no such value. |
| `file_digests` | `[{"file", "sha256"}]` for each file that a location names and `files` does not list, such as a configuration file with a `text` site, sorted by file. Usually empty. |
| `untied_left_out` | The untied rows left out by the budgets: 64 for one file and 512 for one scan. |
| `untied_without_object` | The lines that would be untied rows but show nothing that ties them to the application: no object of the project and no full name in text. They are counted, not saved. |

**How a row is tied.** A row ties a function to entries in one of two ways. The entry has the
line as its own: `app.get('/orders', rateLimit, listOrders)` ties `rateLimit` to `GET /orders`
only, listed in `entry_ids`. Or the row hands the function to the object that the entry is
registered on: `app.use(check)` ties `check` to every entry on `app`, listed once in
`objects[].entry_ids`, and the row says so with the `object_tie` `all_entries`. Two `function`
entries handed to one object are not tied to each other: the row of a `function` entry has
`not_function_entries`. A row states its ties: read them from `entry_ids` and `object_tie` only,
and never from the object's `entry_ids` for a row whose `object_tie` is `none`. A row with no
entry, *untied*, is saved only when the function is never called by the project
and the line names an object of the project or a full name in text. A filtered scan keeps only
the entries it selects; a row that loses every entry stays only when it would have been saved
untied, and is never moved to another entry.

**A tie is not a call.** A tie says that the function is registered beside an entry. It does not
say that the function runs for the entry, in which order, or what it checks. In Express,
`app.use(audit)` written after `app.get('/early', ...)` is tied to `/early` through `app`, but
Express does not run it for that route. Only a `placement` says when the function runs, and it
names its source.

**Find the registrations of one function.** This example is the saved result of
`scan/cli/testdata/registrations/readers/express`, shortened. The functions are in `auth.js`;
`server.js` has `const app = express()` on line 4, `app.get('/early', ...)` on line 7,
`app.use(audit)` on line 8, `app.use(requireLogin)` on line 9 and
`app.get('/orders', rateLimit, ...)` on line 13.

```json
{
  "registrations": [
    {
      "site_kind": "value",
      "site": "server.js:8-8@280-294",
      "name": "audit",
      "result_handed": false,
      "definition": "auth.js:4-4@308-373",
      "object_id": "obj:v1:3243122b…",
      "object_tie": "all_entries",
      "entry_ids": [],
      "placement": null,
      "limits": [],
      "lines_left_out": 0
    }
  ],
  "objects": [
    {
      "id": "obj:v1:3243122b…",
      "label": "app",
      "binding": "server.js:4-4@158-173",
      "entry_ids": ["entry:v1:14e98058…", "entry:v1:77276a9b…"],
      "handed_to": [],
      "package_values": {"total": 0, "lines": []},
      "unresolved_values": 0
    }
  ]
}
```

1. Take the function's file and byte range, here `auth.js` 308 to 373 for `audit`. The rows of
   `registrations` whose `definition` is that range in that file are its registrations; the
   file's digest is in `files`. Its name is shown, but the range decides.
2. Each row's `site` is the line that hands the function over: `server.js` line 8.
3. Its `entry_ids` is empty and its `object_tie` is `all_entries`, so its entries are all those
   of its object: `object_id` leads to the object `app`, whose `entry_ids` are `GET /orders` and
   `GET /early` in `entries`.
4. `placement` is null: nothing says whether `audit` runs for these routes. Here it does not
   run for `GET /early`, which is registered before it. The row of `requireLogin` on line 9 has
   the placement `{"source": "reader", "runs": "before_the_handler", "reach": "these_entries",
   "order": 0}`. The Express reader records it first in the chain of `GET /orders` and,
   through the router mounted on `/admin`, of `GET /admin/stats`. Its `entry_ids` are those
   two, and `these_entries` says that it runs before each of them. `GET /early` is not among
   them: the row keeps it only through `app`, with the `object_tie` `all_entries`, and nothing
   says that `requireLogin` runs for it.

Both readers check every row and object: well-formed locations, object IDs derived as above,
a digest in `files` or `file_digests` for each location's file and no unused or listed file in
`file_digests`, each location in a file that `files` lists within that file's lines and bytes,
rows in source order without duplicates and no two rows of one derived ID, known entries and objects, sorted lists without duplicates, the closed lists of
kinds, limits, object ties and placement values, an `object_tie` that reaches an entry of the
row's object, a `group` only with the reach `group` and never from the source `reader`, the
budgets, and that every object is used. A report of another rule asks for
a rescan, as above.

### List of sensitive field names

The top-level `sensitive_fields` object is optional. A report from a build
before the project's list has none. It says which list of names decided which
logged fields count. See [the project's list](detection-capabilities/sensitive-data-logging.md#project-list).

| Member | Values and interpretation |
| --- | --- |
| `source` | `project_file`, `foundation` (the list in the scanner) or `foundation_and_old_file` (both together). |
| `path` | The project's file that was used. Absent for `foundation`. |
| `entries` | The names in use, by group: `credentials`, `identifiers`, `tax_ids`. The Agent compares them with those of a later scan. |
| `sha256` | Digest of the file at `path`, or of the list in the scanner. |
| `problem` | Why a file of the project was not used. A fixed text that never has a part of the file. |
| `ignored_path` | The older file, when the project also has the newer one. |
| `missing_foundation_entries` | Entries of the foundation list that the project's file does not have, or no longer has in `credentials`. |

A use of a log call can have `sensitive_field_entries`: the entries of the list
that found its fields, such as `*token`. It is absent when the place decided,
such as the `Authorization` header, or when a whole request body is logged.

An assessment outcome of `needs_evidence` can present as Review or as a
source-backed `poor_practice`. Deterministic practice needs recorded support,
such as an interpolated query construction, a credential-bearing logging
surface, an ineffective rendering control or client-controlled upload type.
Confirmed vulnerability and supported-potential results require a matching completed
assessment. Confirmation also requires no assessment blockers. A completed,
unblocked confirmation retains that status or becomes
`confirmed_data_exposure`. Not applicable requires a
recorded basis, such as a stored-document-only operation.

`confirmed_data_exposure` is a final status for an established disclosure of
sensitive data ([when a result is Exposed](interpreting-results.md#confirmed-data-exposure)).
The scanner writes it where a logging, information exposure or credential
response record would otherwise be `confirmed_vulnerability`, and where a
scanner rule proves that a credential of the request reaches a log. Its
`record_type` is `finding`. It requires what one of the other two repair
statuses requires: a completed, unblocked `confirmed_vulnerability` or
`poor_practice` assessment, or the recorded support of a deterministic
practice. The readers do not decide which claim is a disclosure. An
assessment never has this value: `finding_status` keeps its own seven words,
also for a path group, and the readers refuse it there. Below
[a function that the project does not call](#a-function-that-the-project-does-not-call),
an exposure that its assessment established needs one answer about the origin
of its values, `outside`, `operator` or `project_code_only`, as
`confirmed_vulnerability` does. One that a scanner rule established was not
asked and needs none.

A judged Protected result requires a completed `protected_for_claim`
outcome with effective `protection` of `sufficient` (or `protected` for
configuration), source-backed evidence for the required roles, and no
unresolved relevant blocker or judge-only coverage limit. The reader checks
recorded controls and claim-specific answers before display can show a
Protected result. For injection, `injection_protection` determines the
effective result. Preserve the separate raw `protection` answer even when
it differs. Recorded XSS paths require compatible encoding or sanitization in
the resolved rendering context. An unrun assessment can accompany
source-established protection from encoding, sanitization, or supported
non-content logging. An explicit missing-input blocker can explain a
`needs_evidence` presentation.

`assessment.protection_answer` is the
[check answer](glossary.md) of the record: `protects`, `does_not_protect`
or `not_judged`. The scanner derives it once from the assessment status,
the raw `protection` word and the record's final status, and saves it with
every assessment of a new report. It changes no status. The key is optional
until the next schema step: a report without it is read the same way. When
present it must equal the answer that both readers derive, and `null` or an
empty string is refused; a report where it differs asks for a new scan.
In SARIF, the `scan.assessment` property of each result is a copy of the
saved assessment of the result's record, so it carries the same key with the
same word when the report saves it.

`assessment.deduplicated_from` identifies a direct origin by Use ID. Both
assessments must be completed with matching request digest, use kind, question
version, provider and model. Reject reuse chains, cycles and missing origins.
A reused result adds no model usage. Unknown or absent evidence stays
unqualified for comparison. See [interpreting results](interpreting-results.md).

### Package folders

The top-level `package_folders` array is optional. A report from a build before
this field omits it; a fresh scan writes an array (empty when no package file is
present) of sorted, unique, clean root-relative POSIX folder paths (`"."` for the
scanned root itself). Each listed folder contains at least one regular file from
the closed set `package.json`, `pyproject.toml`, `setup.py`, `requirements.txt`,
`Pipfile`, `composer.json`, `pom.xml`, `build.gradle`, `build.gradle.kts` or
`go.mod`, outside directories skipped by the scan walk. Both saved-report
readers refuse `null`, unsorted or duplicate entries, and paths that are not
clean relative folders.

## Run manifest

[Run manifest JSON Schema](schema/zazzles.scan.run.v1.schema.json) describes
the `report`, `inputs` and `coverage` profiles of `zazzles.scan.run/v1`. An opt-in scan publishes
`scan-run.json` last in the same private directory as `findings.json`. The
manifest binds only the named JSON artifact. Publication uses an atomic rename
that fails if the destination already exists. An existing file remains intact.
Keep any HTML and SARIF as separately reproducible views.

Opt-in publication and `--validate-run` require native file safeguards,
currently provided on Darwin and Linux. They fail closed on unsupported
platforms or when the filesystem lacks a required safeguard. Ordinary
three-file scan output remains available.

| Required field | Meaning |
| --- | --- |
| `schema`, `profile` | `zazzles.scan.run/v1` with `report`, `inputs` or `coverage`. New opt-in runs use `coverage`. |
| `producer` | `scanner_version`, `build_revision` and `binary_sha256` of the scanner that produced the run, or explicit null for an unknown value. Version and revision use 1–128 ASCII characters and begin with a letter or digit. Subsequent characters may also include periods, underscores, plus signs and hyphens. |
| `artifact` | Fixed `path` of `findings.json`, exact byte count in `bytes`, lowercase SHA-256 in `sha256`, and `schema_version: 4` and `presentation_version: 7`; other versions get the rescan message. |
| `target`, `scope` | Both null in `report`. In `inputs` and `coverage` they hold target observations and requested and applied scope. |
| `coverage`, `judgment`, `claims` | All null in `report` and `inputs`. In `coverage` they hold typed evidence and counts. An empty array records an observed empty collection. |
| `limits` | A sorted array. `report` includes `coverage_unrecorded` and `inputs_unrecorded`. `inputs` keeps `coverage_unrecorded` and adds observation limits. `coverage` records observation limits and its ledgers record coverage and judgment limitations. Include `binary_sha256_unknown`, `build_revision_unknown`, or `scanner_version_unknown` exactly when its corresponding producer field is null. |

A required field must be present even when its value is null. A null section
carries no measured zero. Readers support the sections declared by their
profile version. They reject unknown core keys and report a reserved but
unsupported profile before attempting to interpret its sections.

The scanner records the binary digest on a best-effort basis by reading the file
at the path returned by `os.Executable`. If it cannot read that file reliably,
the digest is null and `limits` contains `binary_sha256_unknown`. The digest
describes the file observed at that path. Establish the executable identity
needed for later qualification through an independent job record that also
pins repository, revision and scope.

The manifest is compact UTF-8 JSON followed by one LF. Object keys are sorted
recursively by UTF-8 bytes. Sets use their declared ordering. Integers are
decimal, arrays with intrinsic order keep that order, and strings use Go JSON
escaping with HTML escaping disabled. The saved findings retain their
existing encoding. The manifest's byte count and hash include the final
newline in the saved findings when present. Keep both files byte-exact when
moving or retaining a run.

### Offline validation

Use `scan --validate-run DIR` alone, with no other flags or target arguments.
The directory must contain the two fixed sibling files `scan-run.json` and
`findings.json`. Both names must match exactly, including case on volumes with
case-insensitive lookup. The files must be regular, each with a single
directory entry, and stable during reading. The reader refuses symbolic and
hard links at the pair files. The manifest ceiling is 128 MiB and the findings
ceiling is 512 MiB. The wire checks cap JSON depth at 80 and indexed
records or references at 1,000,000 per file. A successful summary contains
`schema`, `profile`, `limits`, `manifest_sha256` and `findings_sha256`. Digests
describe the bytes the reader validated.

| Diagnostic code | Condition |
| --- | --- |
| `incomplete_pair` | A required sibling is missing under its exact name. |
| `unsafe_file` | The directory or a required file is unsafe, linked, nonregular, or changes during reading. |
| `size_limit` | A byte or structural ceiling is exceeded. |
| `invalid_json` | Malformed JSON or Unicode, duplicate member names, case aliases, or trailing data. |
| `invalid_schema` | Unsupported run manifest schema, a version mark that is not an integer, an invalid field shape, or noncanonical manifest bytes. |
| `unsupported_profile` | The manifest declares a reserved profile this reader cannot validate. |
| `digest_mismatch` | Exact findings bytes differ from the manifest's declared count or digest. |
| `invalid_reference` | Saved joins, folds, protection evidence, or other findings references fail validation. |

A report of another version, in the marks of `findings.json` or the artifact marks of `scan-run.json`, and a report of
another shared code rule print the rescan message without a code. The version of `findings.json` is checked after the
file checks (`incomplete_pair`, `unsafe_file` and the byte ceilings of `size_limit`) and before every other check above.
`source_schema_version` is another version whatever its value, `null` or a string included.

Validation checks file safety and limits, wire encoding, schema, artifact
binding and saved relationships. It succeeds only after all applicable checks.
A pair establishes internal consistency. It can be moved and checked efficiently
without navigating the generated HTML or replaying judgment. Keep the operator's
execution record independently of the bundle and retain original pairs and pins
for each accepted run. Later remediation history can refer back to those pins.
See [creating a private bundle](running-scans.md#save-and-verify-a-run-bundle).


### Inputs and applied scope

The `inputs` profile adds a record of the files Code Scan actually consumed,
including auxiliary and late evidence reads, and the selections it applied.
Older `report` bundles remain valid with explicit nulls. Keep the exact
findings and manifest bytes together. The results still need coverage evidence
and independently retained pins to qualify for remediation comparison.

| Field | Meaning |
| --- | --- |
| `target.repository_id` | Optional operator declaration supplied as `--repository-id LABEL` with `--run-manifest`. An omitted or redacted declaration is null with `repository_id_unrecorded`. The declaration needs independent verification. |
| `target.before`, `target.after` | Passive revision, tree, Git object format and working-state observations, taken before acquisition and after evidence collection. |
| `target.revision`, `target.tree`, `target.object_format`, `target.worktree` | Final available pins and the reconciled working state, one of `clean`, `dirty`, `changed` or `unknown`. |
| `target.root_children` | Sorted observed membership of the target root. Null with `directory_inventory_unrecorded` when the listing cannot be established. |
| `target.inputs`, `target.inputs_sha256` | Distinct input observations and a framed digest of the full-read subset. |
| `scope.requested`, `scope.requested_sha256` | Requested selectors, declared checks and requested family and discovery policy, with the canonical policy digest. |
| `scope.applied` | Effective selectors and family settings, selected runners, eligible and selected entry IDs, and observed exclusions with a stage and reason. |

Identity reads use passive Git metadata and existing acquisition observations.
A clean state requires observed directory membership, tracked index agreement
and matching file bytes and modes read during acquisition. The reader checks
the parent and child relationships in a clean directory inventory. Skipped
nonadministrative directory contents remain unobserved, even if the walk
saw the directory name. The receipt records `directory_inventory_unrecorded`
and cannot establish a clean worktree from those observations. Only the
target root's `.git` administrative directory is exempt from this membership
requirement. A nested `.git` keeps the same uncertainty as another skipped
directory, even when its contents happen to be empty. Repository configurations,
callbacks and excluded source files are never opened to infer cleanliness.
The observer reads the checked-out commit as a loose object or as a whole
record in a pack, such as after a clone, and accepts it only when its bytes
hash to the revision. Delta-encoded packed commits, linked Git directories
and unsafe or unreadable metadata leave `git_observation_unavailable`.
Before the final Git observation, each tracked regular file that analysis
did not read, such as documentation, images or scripts, is read once with
role `tree_identity`. Files over 16 MiB, excluded paths and files in skipped
directories are not read. When more than 20,000 such files or 512 MiB remain,
none are read. A present tracked file that was not read leaves `worktree_unrecorded`. The observer checks physical
directory ancestry before using a Git executable or scratch location.
Unavailable and target-local locations stay unqualified, including case
aliases on case-insensitive volumes. `worktree_unrecorded` means the
working-state evidence is incomplete. Known uncommitted work and detected
changes carry `uncommitted_worktree` and `git_target_changed`, respectively.

Each input records a slash-relative `path`, sorted `roles`,
`state`, `bytes`, `sha256`, `reason` and `children`. Full file reads
supply the length and digest. Directory observations supply sorted child
names and types. `missing`, `unreadable`, `partial` and `excluded` carry a
reason and no digest. A `changed` observation may retain the bytes count and
digest actually acquired, with a reason. Repeated identical observations
coalesce. Conflicting observations keep their evidence and prevent binding.
Sort distinct full-read `(path, lowercase SHA-256)` tuples bytewise by path
and then digest. Prepend `scan-inputs/v1` and frame every string separately
with its unsigned 64-bit big-endian UTF-8 byte length. Hash the framed stream.
The digest binds the full reads represented by the receipt. A partial receipt
still has a subset digest and its explicit limits.

The requested scope stores `entry`, `route`, `entry_kind`, `entry_id`,
`checks_sha256`, `check_ids`, `only_families`, `skip_families`,
`discover_routes` and `discovery_limit`. Absent scalar selectors are null.
Set-valued fields are arrays. External checks contribute their exact digest and
safe IDs. Discovery permits a registration-file selector. Route, kind, entry
ID and external checks are unavailable in discovery mode.

The applied scope retains observed cuts and the effective family sets from
the saved findings. Go files have a `runner_unsupported` cut. Earlier receipts
can have the same cut for Java. A selected `java` runner requires a whole-file
`java_syntax` read and matching `java_source` file for each selected path, even
without methods. A coverage receipt records one event on the `java` surface.
Without a selected Java HTTP handler, the event and reason are `syntax_only` and the row is `unsupported`.
With one or more selected handlers the event is `partial`, the row is `unknown` and its reason is `partial_analysis`.
Both rows are incomplete. A `java_http_mapping` registers a single `java_http_handler` dispatch to its enclosing
`java_method`. The invocation records the HTTP input role, the local parameter and the external name in `projection`.
For a servlet the mapping is on the class. Each handler method then has its own entry with that mapping and a
`java_class_handler` dispatch. Its one input is the request object, with the role `http.request` and no `projection`. A
value read from it has the reading call, such as `request.getHeader("x")`, as the source of its dependency.
A mapping that gives no entry leaves a gap `java_servlet_unread`.
A legacy Java cut instead has an `unsupported` event and no Java runner.
See [Java scan scope](running-scans.md#java-scan-scope-and-coverage).
`runner_not_selected` records an available runner omitted by registration
selection. Only a route, kind or exact ID filter makes final
`entry_selection` cuts. A registration-file-only run records its cuts
earlier in acquisition. An unfiltered run has no final-selection cuts.

The receipt derives path exclusions from the same input observations in both
encoding and validation. It records a specific reason once per cut and keeps
independent cuts at separate stages. Early registration selection retains
`entry_inventory_unrecorded`, with `scope_value_redacted` for unsafe scope
values when applicable. A skipped directory outside root Git administration
retains `directory_inventory_unrecorded`. A capped configuration or deployment
list retains `walk_config_truncated` or `walk_deploy_truncated`. The store
package probe reads every candidate file in a receipt run, so new receipts
do not carry `source_probe_truncated`. Saved receipts with that limit and
its `store_package_already_found` cuts stay valid. Recorded size or depth
cuts keep their limiting reason.

A clean target can carry `entry_inventory_unrecorded` when the requested,
applied and saved registration file agree. The selected file and each file
excluded by registration or runner selection require complete byte
observations. Directory membership and Git checks still apply. A narrower
entry inventory leaves the unselected callers outside the verified scope.
Previously saved `unknown` targets remain unqualified.

Pair validation checks the saved selectors, effective family sets, entry
catalog and applicable runners. Check matches link to declared checks and
selected entries. The reader compares available whole-file digests and length
evidence across the input receipt and saved findings, including bytes
retained on changed observations. Changes between a probe and an acquired
file or directory type remain visible in either observation order.
`eligible_entries`, `selected_entries`, and requested and applied
`check_ids` count toward the same 1,000,000 indexed-record/reference wire
ceiling as the other indexed records.

### Coverage and judgment evidence

Coverage rows join a surface, entry, caller, check and component to saved
uses and events. Unmatched declarations have a typed `selector_ref`. Failed
checks retain observed uses. An unresolved operation requires evidence for one
surviving caller and check. Ambiguous or unlocated evidence leaves coverage
unknown. `checked_zero` requires recorded completion and an empty use set.

A declared HTTP `sql_query` check using `python-sqlite3-dbapi-v1` can record
`complete: true` for observed use. The saved caller and operation need typed
`invoked_callable`, `control_flow`, `input_source`, `sink_binding` and
`query_text` witnesses. Match the invoked callable to its saved Python
definition and the saved receiver-and-method prefix to the beginning of
the operation before the query argument. Evidence preserves registration,
dispatch and invocation bindings. Each declared field must
lead from that caller's recorded external input to its `sql_text` or
`sql_parameters` operand. Parameters need a separate `bound_parameters`
argument after the query argument.
Every attached use must qualify. Unresolved or truncated operation evidence
holds completion. Excluded callers keep their inventory record. Completion
describes extraction independently of judgment and protection.

| Row reason | What to verify for a comparison |
| --- | --- |
| `check_completion_unrecorded`, `coverage_completion_unrecorded` | Obtain affirmative completion for the same check and context. |
| `selector_unmatched` | Verify the declaration and inventory, then resolve the intended registration. |
| `entry_excluded` | Include the omitted caller in a suitably scoped run. |
| `partial_analysis` | Java coverage is partial. Check unsupported entry and call forms separately. |
| `syntax_only` | Only syntax was recorded. Obtain analyzer coverage separately. |
| `runner_unsupported` | Obtain coverage for that surface with a separately verified runner. |
| `check_failed` | Resolve the failure and repeat the check. |
| `dispatch_unresolved`, `operation_unresolved` | Establish the dispatch binding, exact caller and operation. |
| `component_unrecorded`, `check_id_redacted` | Establish the comparable component or a safe declared check identity. |

Aggregates count rows, entries, contextual uses, finding statuses,
representatives, folded members, practice observations, report gaps, uses
with gaps and blocked claims separately. A use can appear in multiple rows.

Judgment records configuration, versions, caps, stop state and a terminal
outcome per use. `reused` points to a completed equivalent request in the
same run. Saved digests identify the request without storing its payload.
`primary_request_sha256` and `primary_path_groups` preserve primary provenance.
`requested_model` records the configured model independently of the answer.
Logical requests, attempted uses, retries and transport attempts have separate
totals. Direct assessment, follow-up and discovery requests use index zero.
Split requests use their saved group index. Discovery groups keep proposal order.

`follow_up_base_requests` counts logical assessments before follow-up. The
reader checks the base against actual primary requests, eligible non-reused
slots with saved digests, and the configured use limit. Follow-ups never exceed the base. A
judged run records `follow_up_percent` 100: every record that qualifies gets its one follow-up. Both
readers refuse a judged run that records another share with `invalid_reference`, as any other cap
that contradicts the run. Each dispatched job uses one slot, including a
failed job. Its status, digest when available and path groups stay in
`uses[].follow_up`, even when the primary judgment remains the final result.
A null value means no job was dispatched. A follow-up requires prior transport
for a completed primary assessment or completed primary split group. A zero
base permits zero jobs. Primary and follow-up split requests dispatch every group, and the
aggregate digest covers every group; a digest over fewer groups is refused.

A skipped use records the matching typed `gate`. A `request_cap` gate, written
only by a limited test run, records available and required use slots. Preflight records bytes or tokens per minute. Other
gates have null quantities, and other outcomes have a null gate. See the saved
assessment for the model answer and the finding for the presented status.

| Judgment reason | What to verify |
| --- | --- |
| `judge_disabled` | Review structural evidence or obtain a separately authorized judged run. |
| `model_unrecorded` | Bind the requested model from the independent job record. |
| `question_version_unrecorded` | Establish the applicable question version before comparing answers. |
| `request_digest_unrecorded` | Obtain the original request receipt or repeat the judgment under equivalent authorized inputs. |
| `component_digest_unrecorded`, `guidelines_digest_unrecorded` | Pin the comparable scanner component or guideline material independently. |
| `family_filter` | Include the intended family in the effective judgment policy. |
| `evidence_gate` | Resolve the recorded missing evidence for the same use. |
| `observation_only` | Review the observation and determine whether equivalent judgment coverage is available. |
| `request_cap` | A limited test run left this use unjudged; scan the same entry again without a limit. |
| `request_preflight` | Check request eligibility and configured limits. |
| `assessment_failed` | Resolve the recorded failure before comparing judgment outcomes. |
| `not_reached`, `judge_stopped` | Check the stop state and establish coverage for the affected use. |
| `context_canceled` | Check which work finished, then obtain evidence for the canceled work. |
| `provider_account_stopped`, `provider_outage` | Confirm provider availability and independently reconcile any later attempts. |

Each claim points to its saved finding, use and coverage rows. Its
`claim/v1` descriptor records ingress, caller, operation, claim kind, check,
component and ordered operand roles. `instance_sha256` hashes the bytes
`claim/v1:instance`, a zero byte and the exact saved instance identifier.
It identifies an instance within the saved snapshot and can change during a
refactor. Compare logical ingress, caller and operation independently across
snapshots. Unavailable distinctions have explicit codes. The same symbol can
serve different callers, and the same caller can perform an operation more
than once. Use the registration, dispatch, operation
span and typed operand roles together. The descriptor supports candidate
lookup. For remediation, bind the exact finding in its saved report, check
each related claim separately, and retain unclear matches for review.

| Claim unknown reason | What to verify |
| --- | --- |
| `entry_identity_unrecorded` | Establish the exact registration and logical ingress coordinates. |
| `caller_unrecorded` | Establish the dispatch, invocation and callable for this operation. |
| `claim_kind_unrecorded` | Establish which claim the saved evidence supports. |
| `check_identity_unrecorded` | Bind the recorded check to a comparable safe declaration. |
| `component_unrecorded` | Establish the component version and digest. |
| `operation_unrecorded` | Establish the exact operation and the relevant source span. |
| `operand_unrecorded` | Establish the role of each affected dependency in that operation. |

The claim ledgers separate active blockers, resolved gaps, coverage limits,
unclassified gaps and evidence omissions. Verified discharge addresses its
specific blocker when the cited saved evidence belongs to the same use,
dependency and operation. Line-only citations use their exact saved file and
line range. Byte offsets must agree when available. A discharge that conflicts
with an active assessment blocker invalidates the coverage profile.
Scanner-resolved gaps retain their separate records. A related finding, a resolved gap or a presentational
classification supplies no independent closure proof. Preserve the saved
condition and branch polarity when verifying a control on a later run.

### A function that the project does not call

An entry of kind `function` is a function whose registration was not read, for example a job, a message handler or a route of an unknown framework. `function.name` is its name,
`function.handed_over` the lines that mark it or hand it over, and `function.project_calls` the calls in the project's own code that the scanner found, at most 8 of each. There can be calls that it did not recognize, and `function.calls_left_out`
counts found calls that are not listed. `function.mentions` are at most 8 other lines of the project that name the function, its class or its file, found by a text search with comments masked; such a line can be unrelated. Lines of test files are left out. A file is a test by its name ([the list](../../scan/internal/lang/test_file.go)).
The entry claims no path and no method. `entries[].function` describes the entry; the
[function around an operation](#function-around-an-operation) of a use is another record.

- The entry and its records carry the gap `function_origin_unread`, so none of them is Protected.
- A judged record has one more item in `assessment.resolutions`, with the question `resolve_function_origin`: who can set the values that the
  dangerous call receives. `outside` keeps the status of the weakness. `operator` and `project_code_only` give Not applicable with the reason, when the weakness needs a value from outside
  (an injection, for example) and the request showed the values; the reason of the weakness follows the closing sentence. For another weakness, such as an exposed page or a password hash, they keep its status as `outside` does.
  `cannot_tell` and a missing answer give Review. A poor practice that the scanner itself established stays. The answer cites no evidence, so `verified` is false.
- `probability` is the one that the provider reported for the answer, and `outside_probability`, with `operator` and `project_code_only`, the one for `outside`. Below 0.50 the answer is saved as
  `cannot_tell`, and so is a closing answer with `outside` above 0.25, or one that would close a record with calls left out or a record that does not carry the other uses of its function (below); `rejection` says why.
- When two records of one function get different answers about the same value, the record that the answer closed goes to Review.
- Both readers refuse a report with a Protected record below such an entry, with a confirmed one whose answer is missing or `cannot_tell`, or with one closed for this reason without the
  answer that closes it, with a probability below 0.50, with `outside_probability` above 0.25, with calls left out or without a value. A probability outside 0 to 1 is refused too.
- A record of an `http` entry of framework `unknown` with the gap `framework_unknown`, a route known only by the form of its registration, gets the same question
  about its handler; the registration is the line that hands the function over, and the limit of a Review is `framework_unknown`. The record does not carry the
  other uses of the handler, so `operator` and `project_code_only` do not close it: where they would, they are saved as `cannot_tell`, with the rejection that the
  other uses of this function were not read ([issue 328](https://github.com/zazzcode/zazzles/issues/328)). Once it has an answer, or the reason that such an answer
  closed it, both readers check it as above. A record of such a route that carries the closing reason is refused, whatever answer is saved with it: the record does
  not show the other uses of the handler. A record of such a route saved without an answer and not closed by one stays valid. The answer has the question version `function-origin-v4`; one saved with `function-origin-v3` stays valid.

### A route whose path can lack a prefix

`entries[].http.prefix_unread` is present on a JavaScript or TypeScript route whose router is handed
to code that the scanner did not read, together with a second object of the project that holds
routes, while no way to the router is read: `mount(app, router)` with `mount` from a package, or
`app.register('admin', router)`. The router counts wherever its name stands inside the arguments of
the call. The second object stands inside the arguments too, or is the object that the call is made
on. The route keeps its own path, which can lack a prefix. The value is one source evidence of the
kind `router_handover`: the first such call, in file order and then source order.

A call that gets one such object alone gives no field: `new http.Server(app)`, `console.log(router)`,
and `plugins.register(router)` of a package that holds the application
([known limit](how-it-works/entries.md#a-path-that-can-lack-a-prefix)). A mount that the scanner reads, a call that
it reads as a route, and a call of a function of the project that only uses its parameter as the
object of a member access do not count. Routes that a function of the project writes on its parameter
get the field of the router that the call passes, and the routes of a router mounted on a router with
the field get it too. A route whose way starts at a read mount on an object that is not handed over
never has the field.

- The reports show “The path can lack a prefix: the router is handed to code that was not read.” beside
  the entry, with the place of the call. The Agent's packet v2 shows the same sentence in the entry's
  `prefix_unread`, with the call in `locations`. Check that call and compare the path with your application.
- The field is never sent to the decision model. It changes no ID, status or request, and it is no gap:
  a record below the entry is judged as without it.
- Both readers refuse a report whose `prefix_unread` is `null`, is not source evidence of the kind
  `router_handover`, or has a place outside the file that the report holds.

### Review by ingress and invocation

Start with an ingress label to find candidate records. For HTTP, use method
and exact route pattern. A route filter for `/users` can select two distinct
`GET /users` registrations. Keep the registered operation, application
instance and invocation context for each. For GraphQL, use the operation and
qualified `Type.field`. For gRPC, use the qualified service and method. A
single selected gRPC method can have two independent use records. For browser
entries, use the declared category, target and event. For a function, use its
name and file. Use the original report
digest and Finding ID for work identity, then join the Use ID for the exact
caller and claim. Ingress labels and fingerprints help find candidates for a
comparison. Binding still needs typed caller, check, claim and operation
evidence and equivalent coverage.

Code Scan assembles its entry inventory before intersecting `--entry-kind`,
`--entry-id` and HTTP `--route`. It filters before assessment, and the
registration-file `--entry` option can narrow discovery earlier. Entry IDs
address one snapshot. A listed entry with zero uses has a recorded invocation
and is distinct from a selector that matches no entry. A missing selector
match still exits 1.

Hold an open claim when the next scan omits its ingress, narrows coverage or
leaves its operation ambiguous. An apparently moved ingress needs matching
caller and operation evidence. A deliberately retired ingress needs authorized
retirement, independent behavior proof and a later full-scope check on the
final tree. A missing row alone supplies no retirement evidence.
