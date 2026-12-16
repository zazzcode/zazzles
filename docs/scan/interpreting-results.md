<a id="interpreting-zazzles-results"></a>

# Interpreting Code Scan results

[Documentation index](../README.md) · [Philosophy](../philosophy.md) · [Categories](glossary.md)

## Read one result

Start with the [result status](#result-statuses) and its [color](#status-colors). Then read the
input, the path it takes, the operation it reaches and the controls found on that path
([locations and evidence](#locations-and-evidence)). A record marked [Model-resolved](#model-resolved-records) rests on a model answer verified against the
request, so read its cited spans. [Model's answer](#model-answers) shows what the model answered and
how sure it was; [How Code Scan decides a result](#how-a-result-is-decided) says what that means for the
status. [Repair strategy](#repair-strategy) names the pattern that repairs the finding. Finish with the [remediation workflow](#remediation-workflow) to
decide what to do next. [Counts and categories](#counts-and-categories) explains the totals.

<a id="findings-review-and-protected"></a>

## Result statuses

A claim is a specific security question about an operation. A vulnerability is one possible
answer.

| Column | What it establishes | What an agent should do |
|---|---|---|
| **Findings** | A named problem exists: a vulnerability or poor practice supported by the rule's evidence | Remediate or refactor it and verify the correction |
| **Review** | A problem or sufficient protection has not been established | Resolve the evidence or policy question; decide whether a change is needed |
| **Protected** | The named claim applies and the evidence supports a control that covers the operation | Preserve the control and check other claims separately |
| **Not Applicable** | The evidence establishes that a prerequisite for the named claim is absent | Skip it in the remediation queue. Show it when auditing why the claim was ruled out |

A verified document insert that only stores a value is **Not Applicable** for NoSQL injection
at that call because the API takes no selector or executable expression there. A selector whose
request value is constrained by a verified guard can be **Protected** for injection. A selector
whose input type or guard remains unresolved stays in **Review**.

Applicability is scoped to one operation and claim. An authenticated actor's own interaction
with a shared record can be Not Applicable for an ownership claim and still carry an independent
NoSQL injection claim on how the record is selected. The reason can come from the scanner's API
evidence or an assessment backed by the supplied source.
[NoSQL injection](detection-capabilities/nosql-injection.md) ·
[Missing authorization](detection-capabilities/missing-authorization.md)

Poor practice is actionable. It does not need a demonstrated exploit to justify a correct refactor.
Review is uncertainty about the problem or protection, not an instruction to postpone an established
problem until someone proves exploitation.

Each record's `recommendations` follow its final status. A Finding gets repair actions for the
operation it names; a Review record gets the blockers to resolve and states that its status does not
establish a defect; a Protected record names the control to preserve. A confirmed MongoDB document
operation and a confirmed SQL call with no driver contract get actions that fit the saved
`request_control` answer ([database injection](analysis/database-injection.md)). Recommendations are
text saved at scan time: an older `findings.json`, its HTML and a `remediate scan-packet` from it keep
the saved text, while SARIF export rebuilds it with the current rules.

**Inconclusive** means the available evidence does not support a definitive judgment for that
question. It is a result within Review, not a safe verdict. The human view uses this label for raw
`unknown`, `uncertain`, and `needs_evidence` values. JSON preserves those machine values for
compatibility and audit; `not_run` remains **Not assessed** and `failed` remains **Assessment failed**.

A CWE-502 finding describes the impact of the verified deserializer. A code-capable format
supports code execution by design. PHP object injection depends on the classes available to the
application. Unresolved loaders, schemas or required versions leave the record in Review.
[Unsafe deserialization coverage](detection-capabilities/unsafe-deserialization.md)

<a id="how-a-result-is-decided"></a>

### How Code Scan decides a result

A result combines two things: what the scanner can show in your source, and what the decision model
answers about it. The model is not asked "is this vulnerable?". It gets narrow questions with a fixed
list of answers, for example what a request value can do to a query. Scanner rules then turn the
answers into a result.

| Result | What it takes |
|---|---|
| **Findings** (vulnerability) | The model's answers name a problem, agree with each other and with the source, and the rule has the evidence it needs for a finding |
| **Findings** (poor practice) | An established weak construction, from a scanner rule or from the answers |
| **Review** | Anything that settles neither a problem nor a protection |
| **Protected** | The answers name a protection and the scanner has the evidence the rule requires for it |
| **Not Applicable** | The evidence or the answers show that the claim does not apply, for example the call runs no database operation |

A record usually stays in Review for one of these reasons. A record with a saved answer states its
reason: JSON keeps it in the assessment's `reason` and in `blocking_evidence`. A record without one has
`assessment_state` `not_run` or `failed`, and the assessment's `reason` adds detail when the scan saved
it. A scan run with `--run-manifest` also saves an `outcome` and `reason` for every judged or unjudged
use in `scan-run.json` ([what each reason means](findings-schema.md#coverage-and-judgment-evidence)).

- **The model could not tell.** The source it received does not settle the question.
- **The scanner could not follow the code.** A value passes through a function, package or stored
  record that the scanner did not read. An answer of "safe" is then not accepted as protection. In some
  checks missing evidence also holds back an answer of "vulnerable".
- **The answers contradict each other or the source.**
- **The answer "safe" was too weak.** See the next table.
- **No answer was saved.** The scan ran without a judge, the evidence was too large to send, or the
  request failed.

#### Example: a database call

The question behind a database check is: can someone who sends a request change **what the query does**,
or only **which value it looks up or saves**?

Take a login that looks up a user with `{ username: req.body.username }`:

- The request sends `"anna"`. The query looks for the user named anna. The request can only supply a
  value.
- The request sends `{ "$ne": null }`. If nothing stops it, the query now means "any user who has a
  name". The request can change what the query does. That is an injection.

For calls through the MongoDB Node.js driver (npm package `mongodb`), and for SQL calls that the scanner
has no driver rules for, the report shows the answers `operation` (what the call is) and
`request_control` (what the request can change in it). When the model answers that a MongoDB call is
a database query, or that an SQL call runs SQL:

| What the model answers | Result |
|---|---|
| The request can change what the query does, for example add an operator or SQL text, act as a search pattern, or choose a field or table | **Findings**, at any probability |
| It cannot tell | **Review** |
| The request can only supply a value (`data_only`), but the scanner did not follow all the code on the way to the call | **Review**, at any probability |
| The request can only supply a value, with a probability below 0.95 | **Review** |
| The request can only supply a value, with a probability of 0.95 or more, and the scanner followed the code | **Protected** |

An answer that the call is not a database operation makes the record Not Applicable. An answer that
the model cannot tell what the call is keeps it in Review.

When the model answers that a MongoDB call only stores a document, such as an insert, the record is a
finding if the request chooses the field names it writes (`written_fields`). It is Not Applicable when
the request can only supply a value (`data_only`, at any probability) and the scanner followed the code.
It is Review in every other case: the model could not tell, the scanner did not follow all the code on
the way to the call, or the model also answered an operator, an expression, a pattern or a name, which
does not fit "only stores a document".

For a MongoDB call, missing required evidence keeps the record in Review whatever the model answers,
a stored document included. For an SQL call, code the scanner did not follow rules out only Protected:
the model reads that code and can still report a finding.

An SQL call with no driver rules also stays in Review in these three cases:

- Only stored values reach the call, such as values read back from the session or the database.
  Whether a request wrote them is not judged here, so any answer except "runs no SQL" leaves the
  record in Review.
- The model answers that the request changes the statement, yet every request value is passed as a
  separate parameter (`bound_parameters_only`).
- The model answers that the request changes the statement, and the statement is a tagged template
  whose tag function is not in the scanned source (`template_tag_unresolved`).

In these two kinds of database call, and nowhere else, a probability takes part in the decision as a
limit: the probability the provider reported for the answer `data_only`. A missing probability counts as below the
limit, and the confidence figure is not used. The probability only decides between Review and
Protected; a low probability never turns a finding into Review. The limit is strict because a model can
be wrong and sure: in one test it answered "can only supply a value" at 0.98 for a query that the
request could change. So 0.95 is not a guarantee either, and Protected always also needs the scanner's
evidence.

#### What Review means for you

Review is not a weak finding, and it is not "probably safe". It says: look here, the scan could not
settle it. Real vulnerabilities can be in Review. Start with the stated reason and the model's answers,
read the missing code, then repair the problem or record why the code is safe.

## Status colors

The HTML uses soft fills with readable text and explicit labels:

- **Soft red:** a definitive vulnerability judgment supported by scanner analysis.
- **Soft orange:** established poor practice to remediate or refactor.
- **Soft blue:** Review; the problem or adequate protection remains unresolved.
- **Soft green:** protection supported for the named claim.
- **Not applicable to this claim:** a separately labeled analysis outcome.
None reported uses plain muted text without a shaded box; it means no category records for the
source entry.

Red is reserved for a definitive scanner verdict. The bounded query classifier can emit a
source-supported static vulnerability when its injection-specific assessment and evidence gates
pass. This is not runtime exploit confirmation or a claim of general detection accuracy.
A user-confirmed example is an acceptance target for improving analysis, not an automatic red override.
An advisory model answer alone is also insufficient to promote a record. Labels remain visible so
color is never the only way to understand status.

## Locations and evidence

**Declaration location** points to the entry registration or schema declaration. **Finding location** inside the expanded row
points to the recorded operation; it can be in another file. Inspect the operation excerpt, inputs,
transfers, relevant context, guards, and gaps before applying a change. No resolved request dependency
means external control is unknown, unless there is positive evidence of a constant or trusted source.
A string-built query whose values have no request, storage, file, fetched, browser or API-response
origin presents as Review with `external_origin_not_established`, not as a poor-practice finding.
An XSS record whose output context is `unknown` shows protection `unknown`; per-path protection keeps
what each path showed.

A record held at Review by `storage_origin_unresolved` carries `stored_origin`: for each storage key
it reads, every write found in scanned source (with `literal` when the written values are source
literals), `static_read` when the read query is a literal, and `closed_store` (`closed` when the
schema and every writer are in scanned source, `open` when the schema is not, otherwise `unknown`).
These are evidence for review; they never change the status by themselves.

A field's business validation and its destination protection are separate questions. SQL binding,
NoSQL operator/type constraints, numeric conversion, escaping, and arbitrary string filters have
different effects. An ORM search value containing interpolation is not automatically executable SQL.
Missing modeled validation alone does not establish that every runtime path lacks validation.

<a id="model-answers"></a>

### Model's answer

Directly under a finding's summary, and for each caller of a group, the HTML report shows every saved
answer of a completed assessment, for example "Model's answer: `xss_exposure` = vulnerable 0.44 ·
next: unknown 0.37 · confidence 0.23". The two numbers beside the answers are probabilities: the
probability the provider reported for each answer, the chosen one first and then the most probable
other choice. Confidence, shown apart, is the provider's separate figure for how sure the model was. Neither
is the probability that the code is vulnerable. Compare the answer's probability with the next one,
never with the confidence. Scores are the provider's saved values rounded to two decimals, and values
of different providers or models are not comparable. A missing probability is left out, a missing
confidence reads "confidence not reported", and a record without a completed assessment reads "No
model answer". The line names the path group whose answers the scanner kept; the record's status
combines every group, while the line shows that one group's answers. It says "The status comes from a
scanner rule, not from these answers." when a scanner rule set the status. The document and SQL text
operation protocols leave out `injection_protection`, which the scanner writes itself.

Confidence changes no status, count or order. A probability takes part only in the database calls
described in [How Code Scan decides a result](#how-a-result-is-decided). Use confidence to decide what
to check first and how hard to look, never to skip or close a finding. The technical section keeps every option probability. The
[Agent packet](../agent/code-scan-evidence.md#hand-one-item-to-an-implementer) carries the same rows,
and the meaning of each answer under `answer_meanings`.

<a id="repair-strategy"></a>

### Repair strategy

Above the recommendation, the HTML report names the finding's repair strategy, for example "Repair
strategy: Restrict where outbound requests and redirects go `restrict-destination`". The scanner chooses it from
the finding kind, the final status, the saved answers of a completed assessment and three closed
scanner codes: query text built from a value, a response that returns credential fields, and an
access record the scanner classes as data exposure. It never reads a language, a framework, a package, a file or a confidence,
and it never changes a status, count or order. The same answers in any language give the same
strategy.

- A Review record's strategy reads "pattern to check": the pattern to look for, not an established
  defect.
- "also" names up to two other strategies that fit the same record.
- A Protected or Not Applicable record, and an observation such as an outbound request, has none.
- A strategy ID that this build does not know, from a report of another build, is shown as written.

The strategies and the families whose findings can name them:

<!-- begin generated repair-strategies: go test ./scan/internal/report -run TestGeneratedLists -update -->

| ID | Title | Families |
|---|---|---|
| `bind-values` | Bind outside values apart from the statement | `sql` |
| `build-structure-in-code` | Build query structure in code | `nosql` |
| `constrain-the-process-call` | Constrain the process call | `command` |
| `contain-file-paths` | Contain file paths under a fixed root | `path` |
| `copy-named-fields` | Copy only named fields | `mass-assignment`, `nosql` |
| `encode-for-the-output` | Encode for the output context | `xss` |
| `enforce-the-field-policy` | Enforce the field policy on the server | `input-validation` |
| `escape-or-compare-patterns` | Escape patterns or compare plain values | `nosql` |
| `guard-object-keys` | Keep outside keys away from object prototypes | `pollution` |
| `hide-account-existence` | Answer the same whether an account exists | `account` |
| `keep-secrets-out-of-output` | Keep secrets and personal data out of logs and responses | `authorization`, `exposure`, `logging` |
| `limit-records-to-the-caller` | Limit records and functions to the caller | `authorization` |
| `map-names-to-a-list` | Map names to a fixed list | `nosql`, `sql` |
| `parse-plain-data` | Parse outside bytes as plain data | `deserialization` |
| `protect-account-recovery` | Protect account recovery | `account` |
| `remove-dynamic-code` | Keep outside values out of evaluated code and expressions | `code`, `nosql` |
| `restrict-destination` | Restrict where outbound requests and redirects go | `redirect`, `ssrf` |
| `restrict-stored-files` | Restrict stored upload types and names | `upload` |
| `secure-the-setting` | Secure the deployed setting | `configuration` |
| `store-passwords-with-a-slow-hash` | Store passwords with a slow hash | `account` |

<!-- end generated repair-strategies -->

The recommendation is unchanged and stays the short version for a reader. The saved `strategy` field,
SARIF's `scan.strategy` property and the Agent packet carry the same choice; the
[findings schema](findings-schema.md) describes the field.

<a id="shared-code"></a>

### Shared code

The "Shared code" section, directly after the whole-report totals, lists the places in the code that two
or more entries reach:

- **Operation**: the same operation, such as one query in a helper that several routes call.
- **Function the input passes through**: a function on the path of a request value, such as a helper that
  reads a cookie and returns it. Each entry line says whether the analyzer recorded the input inside that
  function ("input recorded here"), outside it, or both. That is where the read was recorded, not
  necessarily where the code reads it.
- **Wrapper**: a function that the framework analysis recorded around several handlers. The row also
  names the entries in the same folders with no listed wrapper and, apart from them, those with a
  different listed wrapper.

Each row names the file and line of the place and how many entries, findings and Review items reach
it. An operation row names the function that holds the operation ("Operation at `lib/db.js:5`, in
`function find(name) {`") or, when none is recorded, the operation's own first line; other rows show
the first line of the function. A function assigned to a name shows its own first line, such as
`(value) => {`, because the saved evidence does not hold the name. Expanded, it lists the entries with a finding first, then those without one, each linked
to its record; an entry folded into a group links to its line in the group's caller list. Each record in
turn links to its places, at most five.

Only entries with a recorded use are listed, and a wrapper lists the entries that record it, so the
section is not a complete list of callers: search the code for other callers before changing a shared
place. A run of selected entries counts places within those entries only and says so; a place shared
with an entry outside the selection is not shown, so "No shared place" then speaks only of the
selection.

Read it as a map, not as advice. Sharing is a fact: it does not show that one repair is enough. Callers of
one place can need different repairs, an item can meet several places, and a repair at one place covers
only the values that pass through it. An entry without a finding is listed so that it is checked, not
because it is safe. Rule version 1 lists no middleware, so a missing middleware proves nothing.
Connection and session helpers that only hold the object an operation runs on are not listed as
functions the input passes through. A report written before this list was saved says so in its
Scope section. SARIF names each result's places as related locations, and the saved `shared_code`
object is described in the [findings schema](findings-schema.md#shared-code).

## Remediation workflow

- For Findings, identify the named practice/weakness and its source evidence. Apply the smallest
  correct remediation, including complementary improvements when each is independently established.
- For Review, resolve the specific unknown first. Examples include confirming the actual driver,
  reading a validator body, checking middleware order, and defining the field's business policy.
- Skip Not Applicable during remediation. To audit why a claim was ruled out, select **Show
  Not Applicable results** in HTML. Each linked claim retains its own outcome.
- Preserve existing supported protection. Test intended normal input, malformed input, and the
  operation-specific safety property after making a change.

Report examples are illustrative, not applied or verified patches. JSON includes `entries`, `uses`,
`gaps`, `files`, `limitations`, presentation `findings`, `finding_types`, and `presentation_version`.
Human records reference `use_id`, `entry_id` and `invocation_context_id`; raw assessments preserve provider/model, answers,
completion status, blockers, and scope. HTML and SARIF are offline views of that evidence.

## Counts and categories

Categories identify related risk families and may overlap. One query-construction record can carry
SQL Injection and Input Validation labels without proving two independent defects. A category name
is not a vulnerability verdict. Select a pill for a definition and its coverage.

JSON keeps one presentation record per raw use. HTML, text and SARIF show one row per **sink
group**: records of one kind at one sink span with one presented status. The first record in report
order represents the group; it lists the others in `grouped_use_ids`, they carry `grouped_into`, and
its summary names the record count, the entry count and the origins across them. Records with
different statuses never share a row, so a finding is never hidden behind a Review row. A grouped
SARIF result carries `partialFingerprints.zazzlesSinkGroup/v1` (kind and sink span), the other
entries as related locations, and `properties.scan.groupedUseIds`. HTML counts Findings, Review,
Protected and Not Applicable separately after grouping. The Not Applicable count includes
rows hidden by default. JSON and SARIF retain the records. Category counts can overlap.
One record may contain multiple field or protection concerns. Distinct claim-level counting is a
planned improvement: independent established problems should ultimately count separately, with
shared operation/evidence links. Shared helper records can also repeat for multiple routes.

Each record carries `assessment_state`: `not_run` (unjudged), `completed` or `failed`. An unjudged
Poor practice, Review or Not Applicable is an offline scanner result; HTML shows a "Not judged"
badge and SARIF an `assessmentState` property. Review records list `blocking_evidence` entries
(`kind`, `detail`, `source` = `policy` for judged verdict gates or `scanner` for candidate gaps and
missing required evidence). Independent claims of different families on one operation, such as an
open redirect and a DOM XSS on the same navigation, stay separate and list each other in
`linked_use_ids`. SARIF carries both lists under `properties.scan`.

## Model-resolved records

Some records reach their status through a **model-resolved** fact: the scanner could not establish
a flow, a stored origin or a witness itself, asked the decision model a specific question, and
verified the evidence chain the model cited against the request. Such a finding has the same
status as a scanner-proven one and carries a **Model-resolved** badge (JSON `model_resolved`, SARIF
`scan.modelResolved`) naming the provider, model, question version, cited evidence IDs and spans,
and the blockers it resolved. Every answer, verified or rejected, stays in
`assessment.resolutions`.

Treat the mark as a review pointer: read the cited spans before remediating. A model-resolved fact
does not make a record Protected unless the scanner holds the coverage fact itself.

## Outbound observations and SSRF

Outbound observations carry `outbound.destination_origin` for the destination operand. Verified
Node observations can also carry `outbound.destination_provenance`, with the binding, operand,
origin paths and destination-specific gaps. A configured source and its parameter default can
appear on the same path. JSON also retains the raw call and response coverage gaps on every use.

Repeated observations of one call share a row when the destination evidence, binding, relevant
controls, blockers and status agree. The row states how many records and distinct entries it
represents. Raw JSON keeps every member under its invocation and connects the members using
`grouped_use_ids` and `grouped_into`. Grouped SARIF results carry the member IDs, related entry
locations and a destination-specific fingerprint. Request-derived outbound observations appear
individually. SSRF claims report destination control, restriction and coverage separately.
See [SSRF analysis](analysis/ssrf.md).

## Reference

### Current presentation statuses

Each saved status, the label the HTML report shows and the column it counts in.

<!-- begin generated finding-statuses: go test ./scan/internal/report -run TestGeneratedLists -update -->

| Saved value | Label | Column |
|---|---|---|
| `confirmed_vulnerability` | Confirmed vulnerability · static analysis | Findings |
| `poor_practice` | Poor practice · remediate | Findings |
| `needs_review` | Analysis needs review | Review |
| `needs_evidence` | Inconclusive | Review |
| `supported_potential` | Potential vulnerability · review | Review |
| `protected_for_claim` | Protection supported for this claim | Protected |
| `not_applicable` | Not applicable to this claim | Not Applicable |

<!-- end generated finding-statuses -->

- `confirmed_vulnerability` needs judgment specific to the weakness and the claim's evidence.
- `poor_practice` comes from a scanner rule, such as string-built SQL or an executable NoSQL `$where`
  built from at least one value with an outside origin.
- `needs_review` covers cases such as unmodeled document types, unclear validators and unknown APIs.
- `needs_evidence` stays in Review unless a separate poor-practice conclusion already holds.
- `supported_potential` keeps the model's answer without presenting it as an established vulnerability.
- `protected_for_claim` is scoped to the named claim.
- `not_applicable` has its own HTML total and SARIF level `none`.

The renderer preserves the evidence-gated scanner judgment; an advisory practice answer alone
does not establish a vulnerability. See the [analysis rules](analysis/database-injection.md).
Its deterministic poor-practice findings remain actionable if assessment was omitted, failed, or
cannot decide exploitability. A model-supported protected injection claim also does not automatically
remove a separately established string-construction practice finding: the two address different
properties. Raw model answers and statuses stay in the evidence record.

### Request size and omitted evidence

A decision request is limited to 65,536 bytes. A request under the limit is sent unchanged. Over the
limit the scanner first uses its lossless compact form, then leaves out whole context evidence items
(text already inside another item first, then context in other files, then same-file context furthest
from the operation). Dependency, control and required evidence is never left out. The request states
the omissions in an `evidence_omitted_for_size` gap as counts by kind and one line range per file,
and the record lists each one in `assessment.evidence_omissions`. If the required evidence alone is
too large, no request is sent and the record stays **Inconclusive** with a reason starting `evidence_too_large:` and the bytes by section.

### Completion and compatibility

`not_run`, `failed`, and `completed` describe semantic-assessment execution, independently of whether
static analysis establishes poor practice. Exit 0 means the scan ran to the end; incomplete assessments
are warned about on stderr and explained per record. Exit 1 indicates a setup or execution failure,
or a judge stopped by an account failure or an unresponsive decision model; a retained report may
still contain useful findings.
Exit 2 means invalid CLI usage. There is currently no finding-severity CI gate.

Presentation version 3 introduces this distinction. Older schema-v1 evidence remains exportable:
regenerating HTML/SARIF rebuilds the current interpretation from raw uses. Legacy `observed_pattern`
is not a new verdict. Saved source evidence and model assessments are preserved; previously generated
views remain snapshots until regenerated. Independent review and runtime confirmation are separate.

### Entry identities and coverage

Start with the entry. Use the HTTP method and exact route pattern, the
GraphQL operation and `Type.field`, the qualified gRPC service and method,
or the browser event and target. Duplicate labels can identify different
registrations. Expand the group to inspect each caller and record its
**Finding ID** with the private report reference. Open the evidence to get the
contextual Use ID, invocation, declaration and operation. A label or
fingerprint helps find candidates. Confirm the typed caller, check, operation
and claim in the saved report. Follow related claims separately. Each caller
can be reached from its own entry, even when another entry owns the
representative. Following an evidence link can reveal a target hidden by a
filter. Whole-report totals stay fixed. Native disclosure and links remain
available by keyboard with scripts disabled.

Check run conditions, selected surfaces and exclusions before comparing
results. The whole-report totals count contextual records, displayed groups
and practice observations separately. Filtered counts describe the current
view. A checked zero requires recorded completion for its scope. A route
or ID that disappears after narrowing scope supplies no remediation proof.
Require comparable coverage from a full rescan on the final revision and
independent behavior evidence for each affected caller before closing the claim.
[Compare and verify saved runs](../agent/code-scan-evidence.md#compare-two-saved-runs) ·
[Shared-helper example](../agent/code-scan-evidence.md#keep-every-affected-caller-in-scope)

A paired view shows the original scanner from the saved manifest and the
current renderer separately. Standalone historical views label their
regenerated presentation. Compare the saved revision, scope and original
findings digest before relying on a reference in a ticket. Use the
independently retained digest when qualifying the run.

When the run records claim evidence, review active blockers, resolved gaps,
coverage limits and unclassified gaps separately. Use omissions to identify
evidence left out of the model request. The judgment view distinguishes a
partially completed split, a skipped use and a failed attempt; consult the
recorded reason or missing path group before drawing a conclusion. Long
navigation labels use short forms and link to their full values. The full
Finding ID and contextual Use ID remain available in the evidence.

Unknown kinds and historical unresolved associations remain inspectable
with a fallback label. Declaration, registration, dispatch and invocation
locations describe the caller. The finding location identifies the operation.

A Symfony route entry shows its access in the entry view: `required` plus the role
names the configuration listed, or `none`. A guarded authorization record is Protected
when the assessment says a recorded guard or that access covers the operation. The
record still lists the guard. Protection is the model's answer, not a scanner decision.

Zero-use entries and unresolved alternatives remain coverage records. Hiding protected
results retains rows with coverage gaps. A Protected count names scoped claims; it never
certifies an entire entry, including its unexamined alternatives. Counts are contextual
uses, so a shared callable can appear under several independently assessed entries.

SARIF keeps the operation/sink primary, with entry declaration, registration/schema/proto
and callable locations related. Namespaced properties retain typed entry and invocation
metadata. Entry/scan gaps without uses appear in invocation metadata/notifications, without
fabricated security results. Saved report exports preserve raw historical answers and do
not rerun analysis or transfer those answers onto changed requests.

### Evidence wire versions and historical judgments

Current model requests use evidence wire version 8. Compact evidence rows retain file
and line ranges, put source text last and omit trailing empty columns; context facts
refer to evidence IDs, and dependencies preserve each source, transfer, operand slot and
storage key (a transfer run shared by several dependencies is stated once in
`shared_transfer_tails`). Entry, invocation, dispatch and candidate identifiers are sent
as request-local aliases (`i0`, `i1`, …) where they occur more than once and left out
where they occur once; identifier lists such as `xss.related_entries` become a count plus
the aliases that recur. Full identifiers, source hashes, byte coordinates and selected
component digests remain in local report and trace provenance.

Wire representation changes invalidate exact saved-request replay. Historical reports
remain readable with their original model answers; a current scan needs a fresh
judgment when its evidence or protocol changed. Source-proven transparent JavaScript
and TypeScript wrappers can resolve dispatch, while wrappers with mutations,
argument changes, repeated calls or unknown effects retain coverage limits.
