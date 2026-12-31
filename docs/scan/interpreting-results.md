<a id="interpreting-zazzles-results"></a>

# Interpreting Code Scan results

[Code Scan documentation](README.md) · [Glossary](glossary.md) · [Detection capabilities](detection-capabilities.md) · [Remediation philosophy](../philosophy.md)

This page explains what a result means, why it got its status, and what to do with it.

## Read one result

1. Read the [status](#result-statuses). It says whether there is something to repair, something to
   find out, or nothing to do.
2. Read the input, the path it takes, the operation it reaches and the controls on that path
   ([locations and evidence](#locations-and-evidence)).
3. Read the [model's answer](#model-answers) and, for Review, the stated reason
   ([how a result is decided](#how-a-result-is-decided)).
4. For a finding, read the [repair strategy](#repair-strategy), then look in [shared code](#shared-code) for
   other callers of the same place.
5. [Act on it](#remediation-workflow).

<a id="findings-review-and-protected"></a>

## Result statuses

Each record answers one security question about one operation. The question is called a claim. A
vulnerability is one possible answer.

The columns of the report count the problems with each result. Where one result is named, on a
problem, a record or a caller, **Vulnerable** reads **Confirmed vulnerability** and **Exposed** reads
**Confirmed data exposure**; the other four words stay the same.

| Column | What it says | What to do |
|---|---|---|
| **Vulnerable** | The evidence establishes a weakness that an attacker can use. Nobody has to have run an exploit | Repair it and verify the repair |
| **Exposed** | The code sends sensitive data to a place or a person that should not get it | Stop the disclosure and verify the repair |
| **Poor practice** | The construction is weak or breaks a rule for a field, and the rule's evidence supports it. Its effect on security is not shown | Repair it and verify the repair |
| **Review** | Neither a problem nor sufficient protection is established | Settle the open question, then decide whether a change is needed |
| **Protected** | The claim applies, and the evidence supports a control that covers the operation | Keep the control. Check other claims separately |
| **Not applicable** | The evidence shows that the claim does not apply here | Skip it when you repair. Read it when you want to know why the claim was ruled out |

A status holds for one claim at one operation, not for the whole entry or application. The same
operation can be Not applicable for an ownership claim and still have a NoSQL injection finding on how
the record is selected. The pages of the [weaknesses](detection-capabilities.md#vulnerability-families)
say what each status needs.

**Poor practice** does not need a demonstrated exploit to be worth a repair. **Inconclusive** is the
label of a Review record that was judged and not settled. It is not a safe verdict.

<a id="current-presentation-statuses"></a>

### Saved values and labels

Each saved status, the label the HTML report shows and the column it counts in.

<!-- begin generated finding-statuses: go test ./scan/internal/report -run TestGeneratedLists -update -->

| Saved value | Label | Column |
|---|---|---|
| `confirmed_vulnerability` | Confirmed vulnerability · static analysis | Vulnerable |
| `confirmed_data_exposure` | Confirmed data exposure · static analysis | Exposed |
| `poor_practice` | Poor practice · remediate | Poor practice |
| `needs_review` | Analysis needs review | Review |
| `needs_evidence` | Inconclusive | Review |
| `supported_potential` | Potential vulnerability · review | Review |
| `protected_for_claim` | Protection supported for this claim | Protected |
| `not_applicable` | Not applicable to this claim | Not applicable |

<!-- end generated finding-statuses -->

- `confirmed_vulnerability` needs judgment specific to the weakness and the claim's evidence.
- `confirmed_data_exposure` is an established disclosure of sensitive data: a secret or personal data in a log, internal
  state in an output, or a credential field in a response ([what makes a result Exposed](#confirmed-data-exposure)).
- `poor_practice` is an established weak construction, for example SQL text built from a value with an
  outside origin. It stays when no model ran, when the assessment failed, and when the injection
  claim on the same operation is protected: these are two different questions.
- `needs_review` is a record that was not judged and that no scanner rule settles.
- `needs_evidence` was judged, and neither a problem nor a protection is established.
- `supported_potential` keeps the model's answer without presenting it as an established vulnerability.
- `protected_for_claim` holds for the named claim only.
- `not_applicable` has its own total in HTML and level `none` in SARIF.

Each record also has an `assessment_state`: `not_run` (not judged), `completed` or `failed`. HTML marks
a record that was not judged with "Not judged". In JSON, the raw answers `unknown`, `uncertain` and
`needs_evidence` stay as they are; people see "Inconclusive".

<a id="status-and-check-answer"></a>

### A finding's status and a check's answer

A report says two different things about protection. The **status** is the result of the whole finding.
A **check's answer** is about one check in front of one operation.

| | Words | It is about |
|---|---|---|
| A finding's status | **Confirmed vulnerability**, **Review** or **Protected**, and the other [statuses](#result-statuses) above | The finding: everything that was read for this claim |
| One check in front of an operation | **protects**, **does not protect** or **not judged** | That check, for this claim only |

How to read them:

1. Read the status first. It is the result.
2. Code Scan turns the word saved for the check, such as `sufficient`, into one of the three answers.
   One function does this for every reader.
3. A word that the function does not know is kept as it was saved and reads **not judged**. It is never
   refused and never reads as protection.
4. A check that protects holds for its own claim only. A check against SQL injection says nothing about
   script injection at the same line, and it does not make the finding Protected.
5. Code that was not read is a limit. A finding with such a limit is never Protected.

**Example.** A function builds a query with bound values, so its own check reads *protects*. What
calls the function was not read, so the finding's status is Review. The answer is then shown together
with the status and its limit: "protects; the status is Review, because what runs around this function
was not read". Code Scan shows the status beside the answer whenever the two differ in meaning.

The Remediation Framework reads exactly these words from Code Scan and has no list of its own.

### Status colors

- **Soft red:** a Confirmed vulnerability, and nothing else.
- **Soft magenta:** a Confirmed data exposure.
- **Soft orange:** a poor practice to repair.
- **Soft blue:** Review.
- **Soft green:** protection for the named claim.
- **Plain muted text, "None reported":** no record of the category for this entry. It is not a safe verdict.

Not applicable has its own label. The label is always written out, so you never need the color.
Both confirmed results are conclusions from source. Nobody ran the application to prove them, and a
Confirmed data exposure does not say that anyone read the data.

<a id="how-a-result-is-decided"></a>

### How Code Scan decides a result

A result combines two things: what the scanner can show in your source, and what the decision model
answers about it. The model is not asked "is this vulnerable?". It gets narrow questions with a fixed
list of answers, for example what a request value can do to a query. Scanner rules then turn the
answers into a result.

| Result | What it takes |
|---|---|
| **Vulnerable** | The model's answers name a problem, agree with each other and with the source, and the rule has the evidence it needs for a finding |
| **Exposed** | The claim is that sensitive data reaches a log, an output or a response that should not have it, and the model's answers establish it as they do for Vulnerable. For a credential of the request in a log a scanner rule can establish it without the model |
| **Poor practice** | An established weak construction, from a scanner rule or from the answers |
| **Review** | Anything that settles neither a problem nor a protection |
| **Protected** | The answers name a protection and the scanner has the evidence the rule requires for it. For rendering and log lines a scanner rule can also establish it without the model |
| **Not applicable** | The evidence or the answers show that the claim does not apply, for example the call runs no database operation |

A record usually stays in Review for one of these reasons:

- **The model could not tell.** The source it received does not settle the question.
- **The scanner could not follow the code.** A value passes through a function, package or stored
  record that the scanner did not read. An answer of "safe" is then not accepted as protection. In some
  checks missing evidence also holds back an answer of "vulnerable".
- **The answers contradict each other or the source.**
- **The answer "safe" was too weak.** See the next table.
- **No answer was saved.** The scan ran without a judge, the evidence was too large to send, or the
  request failed.

The reason is in the record: in JSON, the assessment's `reason` and `blocking_evidence`. A scan with
`--run-manifest` also saves an `outcome` and a `reason` for every use in `scan-run.json`
([what each reason means](findings-schema.md#coverage-and-judgment-evidence)).

<a id="confirmed-data-exposure"></a>

#### When a result is Exposed

Three claims are about a disclosure. When one of them is established, the result is Confirmed data
exposure and not Confirmed vulnerability or Poor practice:

| Claim | Exposed | Not Exposed |
|---|---|---|
| Sensitive data in a log | A route logs the `Authorization` header, or the answers say that a password reaches the log unmasked | The line logs only whether the header was present: Protected. It logs a whole request body and no model ran: Review |
| Internal state in an output | The answers say that a route without a restriction returns the memory figures of the process or a stack trace | A recorded guard restricts the route: Protected. What the output holds stays open: Review |
| A credential field in a response | The answers say that a response holds the stored password hash of a related record | What the serializer leaves out was not read: Review |

- **A scanner rule can establish it without a model.** This holds for a credential of the request that
  reaches a logger the scanner verified, as in the first row. The record then reads "Not judged" or shows a
  failed or open assessment, and `strategy.basis` is `practice_rule`. The rule's result stays Poor practice
  when the logger is known only by its name, when the record names no source of the value (a request, a
  literal with personal data or storage), or when the scanner did not read what runs around the function.
  It also stays Poor practice when a completed answer of the model speaks against the disclosure: the line
  is protected or not applicable, the data is not sensitive, no content is written, or the content is
  redacted. Such an answer counts even when the assessment as a whole stays open. A blocking gap of the
  assessment stops the rule too, unless it only repeats a limit that the record already lists. So a
  record gets the same result without a model and with a model that confirms it.
- **The saved assessment does not change.** `assessment.finding_status` keeps the word that the answers
  gave, such as `confirmed_vulnerability`, beside the result `confirmed_data_exposure`.
- **Every other claim keeps its result.** An injection or a missing access check stays Vulnerable, also when
  it lets someone read data. When one operation has both an access defect and a disclosure, the report has
  two records with two results.
- A record in Review never becomes Exposed because a model was absent or failed.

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
`request_control` (what the request can change in it). When the model answers that the call runs a
query:

| What the model answers | Result |
|---|---|
| The request can change what the query does, for example add an operator or SQL text, act as a search pattern, or choose a field or table | **Vulnerable**, at any probability |
| It cannot tell | **Review** |
| The request can only supply a value (`data_only`), but the scanner did not follow all the code on the way to the call | **Review**, at any probability |
| The request can only supply a value, with a probability below 0.95 | **Review** |
| The request can only supply a value, with a probability of 0.95 or more, and the scanner followed the code | **Protected** |

- When the call is **not a database operation**, the record is Not applicable.
- When a MongoDB call **only stores a document**, such as an insert, it is a finding if the request
  chooses the field names (`written_fields`), and Not applicable if the request can only supply a value
  and the scanner followed the code. Everything else is Review.
- An SQL call with no driver rules also stays in Review when only stored values reach it.
- An answer that the request changes the SQL statement gives Review and not a finding in two cases:
  every request value is passed as a separate parameter (`bound_parameters_only`), or the tag
  function of a tagged template is not in the scanned source (`template_tag_unresolved`).
- For a MongoDB call, missing required evidence keeps the record in Review whatever the model answers.
- Code that the scanner did not follow never allows Protected. It does not stop an SQL finding: the
  model reads that code.

A probability takes part in the decision in two places only. The first is these two kinds of database call. It is
the one that the provider reported for `data_only`. A missing one counts as below the limit. It only
separates Review from Protected; there a low probability never turns a finding into Review. A model can be
wrong and sure: in one test it answered "can only supply a value" at 0.98 for a query that the request
could change. So 0.95 is not a guarantee either, and Protected always also needs the scanner's evidence.

The second place is a function that the project does not call itself. The model also says who can set its
values. Below 0.50 that answer does not count. An answer that nobody outside sets them does not count either
when the model gives "someone outside" a probability above 0.25. Nor does it close a record that does not show
every use of the function: calls were left out, or the route is known only by the form of its registration
([routes known by their form](how-it-works/following-values.md#routes-known-by-their-form)). The result is then Review. Such an answer
closes only a weakness that needs a value from outside, such as an injection; an exposed `phpinfo()` page or
a password hash with `md5` stays. The report shows the probability.

The complete rules, for every weakness, are in
[how a status is decided](../../.zazz/architecture/decisions.md).

#### What Review means for you

Review is not a weak finding, and it is not "probably safe". It says: look here, the scan could not
settle it. Real vulnerabilities can be in Review. Start with the stated reason and the model's answers,
read the missing code, then repair the problem or record why the code is safe.

## Evidence and answers

### Locations and evidence

**Declaration location** is where the entry is registered, such as the route. **Finding location**,
inside the expanded row, is the operation. It can be in another file. Read the operation, the
inputs, the steps between them, the guards and the gaps before you change anything.

- When no request value is linked to the operation, outside control is unknown, unless the evidence
  shows a constant or a trusted source.
- An SQL text built from values with no outside origin is in Review with
  `external_origin_not_established`. It is not a poor practice.
- A value read from storage whose writer was not found is in Review with
  `storage_origin_unresolved`. Its `stored_origin` lists every write that the scanner found for the
  same storage key, whether the read query is fixed (`static_read`), and whether all writers are in
  the scanned source (`closed_store`: `closed`, `open` or `unknown`).
- A function that gets the request value and that the scanner did not read is named as a limit
  (`input_helper_unresolved`). The record is judged with that limit, and one more question asks
  what the function lets through. It can be a Confirmed vulnerability or in Review
  (`unread_call_unresolved`), and is never Protected. Look at the named function first, because a
  check inside it is not known to the scanner.
- Checking a value against a business rule and protecting the operation are separate questions. SQL
  binding, type checks, number conversion and escaping have different effects. A missing check in the
  report does not prove that every path lacks one.
- An XSS record with an unknown output context has unknown protection. Each path still shows what was
  found on it.

<a id="model-answers"></a>

### Model's answer

Under a finding's summary, and for each caller of a group, the HTML report shows the saved answers, for
example "Model's answer: `xss_exposure` = vulnerable 0.44 · next: unknown 0.37 · confidence 0.23".

- The numbers beside the answers are **probabilities** that the provider reported: the chosen answer
  first, then the most probable other one. Compare these two with each other.
- **Confidence** is a separate figure of the provider for how sure the model was. It changes no status,
  count or order. Use it to decide what to check first, never to skip or close a finding.
- None of them is the probability that the code is vulnerable. Values of different providers or
  models are not comparable.
- A missing probability is left out. A missing confidence reads "confidence not reported". A record
  without a completed assessment reads "No model answer".
- When a scanner rule set the status, the line says "The status comes from a scanner rule, not from
  these answers."
- When a record was judged in several parts, the line names the part whose answers were kept. The
  status combines all parts.

The technical section of the record keeps the probability of every option. What each answer means is in
the `answer_meanings` of the [Agent packet](../agent/code-scan-evidence.md#hand-one-item-to-an-implementer).

<a id="model-resolved-facts"></a>

### Model-resolved records

Sometimes the scanner cannot settle one point itself: whether a value survives an unknown function,
whether a stored value came from a request, which path reaches the operation, or which missing
definition would help. For path, SQL, command and XSS records it can ask the model about that point.
The model has to cite evidence from the request, and the scanner checks the citation before the
answer counts.

A finding that rests on such an answer has the same status as any other and the mark
**Model-resolved**, with the provider, the model, the question version, the cited evidence and the point
it settled. Read the cited lines before you repair. Such an answer leads to Protected only when the
scanner itself knows every writer of the stored value. Every answer, accepted or not, is in
`assessment.resolutions`.

## Act on a result

### Remediation workflow

- **Findings:** name the weakness and its evidence. Make the smallest correct repair. Add other
  improvements only when each is established on its own.
- **Review:** settle the open point first. Read the validator, find out which driver runs, check the
  order of the middleware, or define the rule for the field.
- **Protected:** keep the control. After a change, test normal input, malformed input and the security
  property of the operation.
- **Not applicable:** skip it. To audit it, select **Show Not applicable results** in HTML.

The `recommendations` of a record follow its status: repair steps for a finding, open points for
Review, the control to keep for Protected. Examples are illustrations, not tested patches. The text is
saved with the scan. HTML of a report in the current format shows the saved text; SARIF export writes
it again with the current rules.

A finding of unsafe deserialization describes what the deserializer can do. A format that can carry
code allows code execution by design. What PHP object injection does depends on the classes in the
application. [Unsafe deserialization](detection-capabilities/unsafe-deserialization.md)

<a id="repair-strategy"></a>

### Repair strategy

Above the recommendation, the HTML report names the pattern that repairs the finding, for example "Repair
strategy: Restrict where outbound requests and redirects go `restrict-destination`". It follows from the
kind of finding, its status and the saved answers, not from a language, framework, package or
confidence. It changes no status, count or order.

- In a Review record it reads "pattern to check": what to look for, not an established defect.
- "also" names up to two other strategies that fit the same record.
- A Protected or Not applicable record, and an observation such as an outbound request, has none.
- A strategy that this build does not know, from a report of another build, is shown as written.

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

JSON, SARIF (`scan.strategy`) and the Agent packet carry the same choice
([the saved field](findings-schema.md)).

<a id="where-each-problem-is-shown"></a>

### Where each problem is shown

A **problem** is one operation, such as one query call, and one type, such as SQL Injection, in one
place. It can stand for many records: one for each entry and each way the value reaches it. The report
shows each problem once, with all its records, in one place: its home. Every other place that concerns
it links there. The rule asks four questions in this order:

1. **Is it a setting that holds beyond one entry?** Then its home is the [Settings](#settings) part.
   A setting written for one entry, such as a directory listing at one mount, stays at that entry.
2. **Is it in a file that one page includes and one other entry opens directly?** Then its home is
   that page, at its entry row. The row says that the other entry also opens the file, with that
   entry's own result.
3. **Do two or more entries reach the function that holds it?** Then its home is the row of
   that function in [Shared code and middleware](#shared-code), together with every other problem of
   the function, also one that a single entry reaches. An entry reaches the function when the scan
   follows its code to an operation in it. A route that only names the function, in its registration or
   in a mark, does not count: the scan did not establish that the function runs for it. A route, a
   browser entry and a function entry count alike, and an entry whose result is Protected or Not
   applicable counts too. The function's own function entry does not count, but one operation that two entries reach is always here. When the report records no function
   around an operation, its code line has the row.
4. **Otherwise** its home is its entry.

Two entries make a shared place, never one entry reaching the same line twice. A wrapper that only
registers several handlers does not move their records: each handler's records stay at its entry. A
record whose place the scan cannot pin down, such as a line read in two versions, stays at its entry.
The report saves these homes as [`shared_code.cards` and `included_pages`](findings-schema.md#shared-code),
and [SARIF](#why-sarif-has-fewer-results) has one result for each problem.

The figures at the top and the six result columns count each problem once, in its home, by its worst
result. A problem with a vulnerability and an exposure counts as Vulnerable and says "also Exposed"
beside that count and on its head, without a second number; open it to see both. An entry row counts
only the problems whose home it is: its entry-specific findings. Its **Shared findings** column
counts, each once, the problems it reaches whose home is a row of shared code, an including page or a
settings group, where its own result there asks for a repair: an entry of an application with four
application settings to repair shows 4 for them. Open the row to follow the links, with the entry's
own result for each; its other results there are listed apart, under "Other shared results", and are
not counted as its findings.

<a id="one-function-one-place-to-repair"></a>

**One function is one place to repair.** A row holds the function with the callbacks written in it, such
as the function in `.then(...)`. This middleware has two weaknesses, the second one in a callback:

```js
function audit(req, res, next) {
  if (!req.query.user) return res.status(400).end();
  db.query("SELECT id FROM users WHERE name = '" + req.query.user + "'").then((rows) => {
    exec("logger " + req.query.user);
    next();
  });
}
app.get("/orders", audit, (req, res) => { res.end("orders"); });
app.get("/pay", audit, (req, res) => { res.end("pay"); });
```

The report has one row for it. In a test scan it reads:

| Kind | Place | Location | Vulnerable | Review | Entries behind it |
|---|---|---|---|---|---|
| Function | `audit()` | `node/server.js:11, 12` | 1 | 1 | 2 routes |

- **The routes are listed once**, `GET /orders` and `GET /pay`, each with its own result for line 11 and
  for line 12.
- **Each weakness has its own status, line and evidence**: SQL Injection at line 11 is a Confirmed
  vulnerability, Command Injection at line 12 is a Review. The open row says "2 problems at this place.
  Each needs its own repair and its own check."
- **Fixing one does not close the other.** After a repair of line 12, the next scan still shows line 11
  with the same status.

It works the same for a shared helper that several routes call, and in JavaScript, TypeScript, Python and
PHP. Some functions inside another one still have their own row or stay at their entry: a function with a
name, a method, the handler of a route, a function that is registered itself, and a function that the outer
one returns, such as the middleware that `limiter("search")` gives. A callback that the middleware hands to
the application object itself, as in `bus.after_response(lambda res: ...)`, has its own row too, so one
middleware can then stand in two rows.

**Example: `notify()` in juice-shop.** The function in `lib/webhook.ts` sends a request at line 18
and writes a log line at line 40. A free scan finds 43 routes and one function entry that reach it,
so it is one row of shared code with 44 entries behind it and three problems: at line 18 Outbound
Request Safety, reached by the 43 routes, and Server-Side Request Forgery, reached by the function
entry; at line 40 Sensitive Data Logging, reached by the 43 routes. Each problem is shown once, on
that row. Each route links to 2 problems there and the function entry to 1, counted under Shared
findings where the entry's own result asks for a repair; each has its own line, with its own result,
in the list of callers below the row.

**Example: `dvwaHtmlEcho()` in dvwa.** The function at line 388 of
`dvwa/includes/dvwaPage.inc.php` writes a page for 25 routes and one function entry. Reflected and
stored XSS at that line are two problems, two blocks of one row: you repair each in its own way.
Records of one problem that reach it with different results or from different value origins form
their own groups, each with its reason and repair.

### The order of repair

Every place with problems has one rank over the whole report: a settings group, a row of shared code,
and an entry with problems of its own. The page, the text output and the Agent give the same ranks.

1. Repair first: Vulnerable and Exposed together, then Poor practice. Then Review, to investigate,
   then the rest.
2. Inside a repair result, the place whose repair affects the most distinct entries comes first. An
   entry counts when its own worst result there is the place's top result: more records on one entry
   do not raise the count. A setting counts the entries it holds for; a place whose reach is not
   recorded comes after the places of its result with a known count.
3. Then settings, shared places and entries, then a fixed identifier.

On the page, **Start here** names the first two repairs, and the settings groups and the shared places
stand in this order. Each row to repair prints its rank label, and its body repeats it: "Repair 2 · 1
Exposed · 10 affected routes · 3 additional routes to verify". Text output has `rank=` and `impact=`
on each settings group, shared place and entry. The additional entries behind a shared place are
still to verify: they reach it with a lower result or none. An open shared place lists its callers in
two parts, **Affected** and **Additional entries to verify**.

<a id="settings"></a>

### Settings

The "Settings" part comes first, before shared code and the entries. It lists the settings that Code
Scan read in your files, such as a framework option, a deployment file or a middleware option, when
the setting holds beyond one entry:

- **App-wide settings** hold for the whole application: a project or deployment option. A scan of
  several projects shows one block for each project root, and "Application not identified" when the
  scan could not prove the root.
- **For a scope** holds for a part of the application: a directory, a path prefix such as `/admin`, or
  the listed entries. Entries under a directory or prefix are listed only when the scan could list them
  all.
- **Scope not recorded** means the reach is missing, contradictory or unresolved. Do not count such a
  setting as affecting every entry, or only the entry it was recorded on.

A setting written for one entry, such as a directory listing at one mount, stays with that entry
([where each problem is shown](#where-each-problem-is-shown)).

The part opens with one line that counts its rows by reach: App-wide, For a scope and Scope not
recorded. Its groups, one for each application or scope, come in [repair order](#the-order-of-repair). Inside a
group the worst result comes first, then the file and the place in it.

Each row is one setting problem: one place and what it holds for. Several checks read at one place,
such as two cookie options on one call, are one row whose checks are its details, each with its own
record; the row counts once, by its worst result. Its columns are those of the entry rows, with
**Entries behind it** after the six result columns: the entries the setting covers, such as "6 entries of the
application". A setting for a directory or prefix whose entries are not listed shows its scope
("under public"), and a setting whose reach is not recorded says "not recorded". Unknown reach is a
limit, not zero. The status chips count records; the six result columns count rows.

Every record needs an entry, so Code Scan records each setting on one: the carrier route. That entry is
not the cause of the setting, and changing it does not change the setting. Its row links to the
settings recorded on it, and each setting names its carrier routes. IDs, statuses and the saved
record do not change; only where the report shows the record.

A run of selected entries shows only the settings recorded on them, and says so. A setting recorded on
an entry outside the selection is not shown and is not moved to a selected entry. Entries behind it
then reads "2 entries recorded in this selection", or "none of its entries in this selection" when
the selection holds none of the application's entries; the application is still recorded, and "not
recorded" stays the words of an unknown reach. A report written before settings had a scope keeps
project and deployment settings as app-wide, keeps a mount with its entry only when the record proves
it, and shows every other setting, such as a listed directory, under Scope not recorded.

A setting whose reach Code Scan read but cannot save as one short label, such as an environment block
with a very long name, is under Scope not recorded, with a report gap `setting_scope_unrecorded`.

JSON has the reach in [`setting_scope`](findings-schema.md#settings) of the use.

<a id="shared-code"></a>

### Shared code and middleware

The "Shared code and middleware" part comes after the settings. Each row is one function that two or
more entries reach, with the callbacks inside it, or one code line when the
report records no function around it ([where each problem is shown](#where-each-problem-is-shown),
[one place to repair](#one-function-one-place-to-repair)). A function without a name, such as the one in
`app.use((req, res, next) => { ... })`, is shown by its file and line, `function (no name) (server.js:12)`. The rows start in
[repair order](#the-order-of-repair). Select a result column to sort by that column alone, and **Report order**
beside the sort line to get the repair order back.

**Routes of middleware are often not established.** Middleware that the scan traces from two or more
routes, such as [`audit`](#one-function-one-place-to-repair), has a row with these routes. Any other
middleware is shown for repair too, with its weakness and its function, under its own `function` entry.
The scan did not establish the routes that it runs for, so no route is counted for it, also when route
lines name the function. The page shows what the lines say as facts: see
[registered functions](#registered-functions).
[Supported scenarios](detection-capabilities.md#supported-scenarios)

A row has the columns of the entry rows. The six result columns count the problems at the
place, each once, by the worst result among its callers. **Entries behind it** counts the distinct
entries that reach it, by kind when the kinds differ: "44 entries · 43 routes · 1 function entry".
Open the row to see each line of the place with its problems. Each problem names how many entries it
affects and how many have each result, such as "Confirmed vulnerability · 1 route" and
"Protected · 1 route". Its records form groups by result, check and value origin:

- Every record gives its own reason and repair. Each distinct reason and repair is shown once, with
  the records that give it under it, group by group; a group whose records give two reasons has a
  line under each. **Its reason and repair** on a record links to it.
- A reason leaves out a part, such as the repair, that an earlier reason of the problem gives in the
  same words, and links to it: "Given above, the same text: repair".
- Each group is one line: its result, its origin, such as "Value from request query at
  routes/a.js:3", or "Origin not recorded", and the number of records. Open the line to see them.
  A group is counted once in **Displayed groups**, and in **Confirmed vulnerability groups** or
  **Confirmed data exposure groups** when that is its result, also when it has a line under two reasons.
- No record stands for another. Every record keeps its ID, its link to its entry and its result.
- Lists, such as the controls and values of the input evidence, the inputs with their transfers, the
  conditional value paths and the additional source context: a line of two or more records first
  shows, under "In all N records below", the items that every record of the line has. Each record,
  the first included, then lists only its other items. A record's list is the two together.
- Blocks that are one value, such as the model answer, the observed operation or the decision
  answers and declared checks: a later record leaves out a block that is the same as that of its
  group's first record, IDs aside. One line names what is left out and links to the first record:
  "Same as the first record of its group: model answer, observed operation".
- A source excerpt is shown in full once on the row. Every later use, in another record or in the
  same one, names its place, says "shown above" and links to the text. **Additional source
  context** lists only places that the record does not show otherwise. A line such as
  "[not shown in full in this file: GET /ping]" names the statements that the model did not get
  in full.
- The summary the scanner wrote for a whole saved fold is never a reason. Its first record shows it,
  labelled **Saved text of this record**. When the fold holds other records than its group, the
  label adds that its counts are not current, as on entry rows. That record's reason shows the
  summary of another record of its group or its fold that gives the same reason, when the saved text
  begins with it, and otherwise no summary.
- **Settings** rows show their problems the same way.
- **Text output** writes every record on its own lines: title, result, ID, entry, context, inputs,
  gaps, judgment, assessment, blocking and linked counts, and its check. No line stands for another
  record. Only a summary is written once in a problem, as `summary 1: …`, and each record names it
  with `summary=1`. A saved fold's text stands on its record, labelled as in HTML.

Below an open row, a list such as **All 3 routes that reach this function** has each caller once, with its
own result for each problem there and links to its record and back to its entry. The first ten are shown; the rest
open with one control. A link from an entry row shows that caller's line even when the row is
closed.

Read it as a guide to repair, not as proof:

- Repair once, check each caller. One repair does not have to be enough for all: callers can need
  different repairs, and a repair covers only the values that pass through it.
- A caller without a finding is listed so that you check it, not because it is safe.
- Recorded callers only: others may exist. Search the code before you change a shared place.
- A run of selected entries sees only those, and says so; a place shared with other entries can then
  stay at its entry.
- A function that is missing on a route proves nothing: the scan records the lines that it can read.
- A report without function rows, written before they were recorded, shows one row for each shared
  code line and says so.

The part ends with a folded list, **Functions an input passes through, wrappers and other shared
lines**. These are facts about which entries a place serves, and no record is counted there:

- **Function the input passes through**: a function on the path of a request value, such as a helper
  that reads a cookie and returns it. "Input recorded here" says that the analyzer recorded the input
  inside that function, which is not necessarily where the code reads it.
- **Wrapper**: a function that the framework analysis recorded around several handlers. The entry
  names the entries in the same folders that have no listed wrapper or another one. A wrapper lists
  the entries that record it, so it is not a complete list of callers.
- **Operation**: a shared line whose records are shown elsewhere, such as at an including page.

A function assigned to a name shows its own first line, such as `(value) => {`, because the saved
evidence does not hold the name. In SARIF each problem of a row is one result with the row's
`scan.cardId`, and names the places as related locations, each with its own count: "reached by 1 of
the 2 entries that reach its function". JSON has the places and the rows in
[`shared_code`](findings-schema.md#shared-code).

<a id="registered-functions"></a>

### Registered functions

A **registered function** is a function of your project that a line hands to other code, such as
`check` in `app.use(check)`. The page shows which line hands which function to which object, here
`app`. These are facts about lines. A registration is not a problem, it does not say that the
function runs for a route or protects it, and it changes no count, result or order of repair.

| Where | What you see |
|---|---|
| Below the rows of shared code and middleware | The folded list **Registered functions, such as middleware**: for each object with a recorded route its entries, the functions handed to it with their lines, and links to the problems inside them. Of the functions without a recorded route it lists those with a problem inside and counts the rest. The list also has marks and base classes, which the scan saves in the same way |
| On a row or a problem inside such a function | The kind **Registered function** on the row, and a sentence that names the lines and the object |
| On a route or another entry with a handler | **Other functions, facts about lines**: the functions that a line names for this entry, or that the scan read as a step of it, and one count for the rest of its object. A function entry has none, because the scan knows no handler for it |

What holds for the whole list stands once above it: whether a function runs for a route is not established,
unless its line says so, and the scan can miss lines, functions and routes. When a function without a problem
has a recorded route through one line, a further line of it without a route is neither listed nor counted.
The [JSON report](findings-schema.md#registered-functions) has it.

For the [small shop](how-it-works/introduction.md#one-example-a-small-shop), where `shop.use(audit)` hands
`audit` to the router of two routes, the report says:

- At each of the two problems in `audit`: "Registered function `audit()`, handed to `shop` at app.js:8.
  2 routes are recorded on `shop`; whether it runs for them is not established."
- On `GET /shop/orders`: "Handed to `shop`, the object of this route: 1 function, whether it runs here is not
  established." The route does not name `audit`, because its own line does not. A function on the same
  object can be added after the route, run at the start only, or answer other requests. The link opens the
  list of `shop`, which names it.

How to read the other sentences:

- **"Recorded for this route: `check` (auth.js:3), at app.js:9"**: the scan saved this line for the route. It can
  stand in the call of the route or above it, or be a mark or a base class of its controller. A line can also
  remove the function from the route, such as `->withoutMiddleware(...)` in Laravel. The saved row does not
  tell these apart: read the line.
- **"Recorded for 3 routes"**: the same, counted at the function. It is no count of routes that reach it. That count stands under **Entries behind it** and has only entries that the scan followed into the
  function, so the two can differ.
- **"Routes: not established"**: the problem is real work, but the scan cannot say which routes it concerns.
  Read the weak line and its conditions to find them ([how](how-it-works/middleware-routes.md#what-you-do-instead)).
- **"Runs before the handler (read by the scan)"**: an existing reader, such as the one for
  Express, read the order for each entry of this line. The sentence is missing when a line has a handler on each
  side of the function, or when the route has a second handler that this line does not cover.
- **"The result of `limiter()`"**: the line calls `limiter()` and hands over what it returns.
- **"A line that names it is inside a branch or loop"**, **"Only selected entries were scanned"** and similar
  sentences name what the scan did not read.

The text output has the same sentences. SARIF has none of them. The JSON report has the [rows](findings-schema.md#registered-functions).
The [Agent packet v2](../agent/code-scan-evidence.md#registered-functions) has the lines of the entries and items that it is asked for.

<a id="xss-and-remediation-view"></a>

## Use the HTML report

- The page reads from the whole to the detail: the figures, the record line, the totals of the whole
  report, **Coverage & limitations**, the note on the six results, **Start here**, then the three
  parts with the problems, Settings, Shared code and middleware, and the entries. **Evidence** closes
  the page with the settings of the run.
- **Coverage & limitations** and **Run settings** are closed. The closed line names the entry points,
  a limited test run, the uses with gaps, the gaps of the report and the analyzers that were selected
  or not used; open it for the details. Print shows the content of both, the lists inside them
  included.
- The record line counts every record by its own result: "54 evidence records · 5 Vulnerable, 7
  Exposed, 3 Poor practice, 32 Review, 5 Protected, 2 Not applicable".
- Six tiles stand at the top. **Findings** counts confirmed security problems (**Vulnerable** and
  **Exposed** only), each once, and splits them into entry-specific, shared and in settings.
  **Poor practice** stands in its own separate category tile for weak constructions and hardening
  items (never added to **Findings**). **Review** is visually de-emphasized and leads with
  unresolved security claims, noting any non-claim observations underneath; a **Code that should be
  reviewed** table directly below categorizes every Review item by reason (unresolved security claims
  vs observations). **Protected** and **Not applicable** count the other problems, and **Entry
  points** the server and browser entries, with links to their tables. The chips below split
  confirmed findings by result and show **Poor practice** apart, zero included: "Findings 2
  Vulnerable 1 Exposed · 0 Poor practice". The entries part opens with the same confirmed count:
  "Entry-specific findings · 3 across 40 entry points".
- **Start here** lists the first two repairs of the [repair order](#the-order-of-repair): a setting group,
  a shared place or an entry. Each names its rank, the item's problems by result, the entries its
  repair affects and those still to verify, and its place: "Repair 1 · 1 Exposed · 10 affected routes ·
  logRequest() at lib/log.js:12". A line below counts the rest: "3 more findings · 2 Vulnerable and 1
  Poor practice". With only Review left it shows the first item to investigate; with nothing to repair
  or investigate there is no panel. Text output starts with the first line. For a problem in an
  included file, the item names the page that owns it and counts that page alone, one entry of one;
  the entry that opens the file directly is named apart, not as an additional entry: "1 affected route
  · 1 route opening the file directly to verify". A row of Start here leads to its item, opens it
  and moves the keyboard focus there: to the row of a shared place, or to the first setting of a
  group, whose settings all open.
- A shared place whose repair affects known entries offers **View 10 routes** (and **View 1 browser
  entry** for browser entries, counted apart). Without JavaScript it leads to the place's Affected list.
  With it, it filters the table of entries to those routes and shows a bar above it: the place, its
  problem types and result, how many rows show of all and how many are linked. Types of Vulnerable
  and of Exposed problems are named apart, each with its result. The bar stays at the top of the
  window while the table scrolls, above the table head on a wide screen, and leaves with the table.
  **Hide protected results** narrows the set further, in either order, and a sort keeps it. **Return
  to shared code** opens the place and moves the keyboard focus to its row; the filter stays.
  **Clear filter** shows every row again, and a link to an entry outside the
  set clears the filter. "No entry matches" says when the filters together hide every linked row.
- **Previous report ↗** opens the report of the run before this one in a new tab. It appears only
  when the program that renders the page is given that earlier report. No command gives it yet, so no
  report written by a scan or an export has the link today.
- In the entries part each row is one entry. Server entries and browser entries have separate
  tables. A browser row names a component or source file instead of a route.
- Entry rows with the most Vulnerable and Exposed problems together come first, then Poor practice,
  Review and Protected, then the most problems reached elsewhere. Select **Entry**, one of the six
  result columns or **Shared findings** to sort by that column alone, and again to reverse. Under
  **Exposed** a row whose mixed problem says "also Exposed" comes before the other rows of its count,
  and after them when the sort is reversed; the sort line says so. Other equal rows keep the order
  of the report, and each table sorts its own rows. Select **Report order** beside the
  sort line of a table to get its first order back; the filters stay as they are. The Settings part
  has no sort. On a narrow screen each number stands above its label.
- Select a category to open its definition, coverage and repair approach. All definitions are also
  in the glossary below the rows. A category has the colour and the word of the worst result among
  its records. The number in brackets counts only the records with that result: "Sensitive Data
  Logging · exposed (2)". The number after the plus counts the records with any other result:
  "Sensitive Data Logging · exposed (2) +1 other record". Vulnerable and Exposed are equally urgent,
  and a category with both would name both, with the colour of Vulnerable. A scan of this version
  gives a category one of the two: a record of the three disclosure categories is never Vulnerable,
  and no other record is Exposed.
- **Hide protected results** leaves Vulnerable, Exposed, Poor practice and Review. It also hides rows that have only protected
  results, no coverage gap and nothing reached elsewhere. **Show Not applicable results** adds those.
  Neither changes the totals or the saved files.
- A filter that hides every record of a group line, a reason or a problem hides that line or block
  too; a group line then says "1 of 2 records shown". A group stays one shown group while one of its
  lines is shown. A link to a hidden record turns its filter off.
- A link to an old anchor of a grouped row or a setting still leads to the record it stood for.
- A record that stays at its entry although its place is shared says why in one line: its place has
  no byte range or file digest, its file was read in two versions, or its entry is not in the report.
- The page needs no server and no network. Without JavaScript you see every row, the most urgent first, and
  can open rows and follow links, but cannot sort or filter. A printed page shows every caller and
  leaves out the filter controls.

The report contains excerpts of your source. Protect it like the source.

## Counts and categories

- **Categories overlap.** One record about a query can carry SQL Injection and Input Validation and is
  still one record. Do not add the counts of categories. A category is not a verdict.
- **The columns count problems**, each once, in its home, by its worst result: a problem with one
  caller that is a Confirmed vulnerability and one that is Protected counts once in Vulnerable and not
  in Protected. A problem whose every
  caller is Protected counts in Protected only. The **Vulnerable** and **Exposed** columns of a part
  sum to its share of **Findings** (in settings, shared or entry-specific), and the three shares to
  **Findings**; the **Poor practice** columns sum to the separate **Poor practice** category; the
  **Review** columns sum to **Review**.
- **Records keep their own lines.** Inside a problem the records form groups by raw status, check and
  value origin. HTML still groups records of one kind at the same operation with the same status in
  one row of an entry; such a saved group is shown only where its records have their home. Text
  output writes each record of such a group on its own lines. Records with different statuses are
  never grouped, so a finding is not hidden behind a Review row.
- **JSON keeps every record.** The first one of a saved group lists the others in `grouped_use_ids`;
  they carry `grouped_into`. SARIF no longer follows the saved group.
- **SARIF has one result for each problem**, with every record in `scan.members`
  ([below](#why-sarif-has-fewer-results)).
- **Independent claims on one operation**, such as an open redirect and a DOM XSS on the same
  navigation, are separate records and name each other in `linked_use_ids`.

<a id="why-sarif-has-fewer-results"></a>

### Why SARIF has fewer results than JSON has records

JSON keeps one record for each entry and each way a value reaches an operation. SARIF gives one
result for each problem, the unit the page counts, so it has fewer results than JSON has records.
No record is lost: each result lists all of its records in `properties.scan.members`.

**Example: one query, three callers.** In a small PHP application, `lookup()` in `lib/store.php`
runs a query at line 8 for three pages:

| Where | What it shows |
| --- | --- |
| HTML | One row of shared code, `lookup()`. Its problem at line 8 says "Confirmed vulnerability · 1 route", "Poor practice · 1 route" and "Review · 1 route"; the callers' list gives each page its own result. |
| Text | Each of the three records on its own lines, under the problem. |
| JSON | Three records with their own `status`: `confirmed_vulnerability` for `/a.php`, `poor_practice` for `/b.php`, `needs_review` for `/c.php`. |
| SARIF | One result, `kind` `fail`, level `error`, at `lib/store.php` line 8, with the message "SQL Injection at lib/store.php:8: 3 records from 3 entries: Confirmed vulnerability on /a.php; Poor practice on /b.php; Review on /c.php." `scan.members` holds the three records. |

The result takes the rule, level and evidence of its worst record, here the Confirmed vulnerability. The
others keep their own status and rule in `scan.members` and their entries as related locations.
A result never claims a protection that a member lacks: a problem with one Protected caller and one
that is a Confirmed vulnerability is a failing result.

An export from an earlier build of the same report has three results at line 8, one for each
status. At line 9 it has two: the Review record of `/a.php`, and a saved fold of the
`/b.php` and `/c.php` records with `zazzlesSinkGroup/v1`. Now line 9 is one result with three
members, keyed by `zazzlesProblem/v1` alone: keys of an earlier build are not carried.
[What changed in SARIF](running-scans.md#sarif-migration)

<a id="outbound-observations"></a>

## Outbound observations and SSRF

An outbound observation says that the code calls another system and where the address comes from. It has
no security judgment and no model request: it stays in Review as "not run", and a judged scan warns
that an assessment is incomplete. Use `--skip-family outbound` to leave observations out of the
assessment. When a request can choose the address of a call that the
[SSRF check](detection-capabilities/server-side-request-forgery.md) covers, there is also an SSRF record,
which is judged.

- **The languages differ.** JavaScript and TypeScript record an observation for every origin of the
  address, also the environment or a constant. Python and PHP record one only when the address comes
  from stored data or from the response of another request. A call to an address from the environment
  or a constant gives no record there. Java records a [fixed string](analysis/ssrf.md#java-fixed-destinations)
  passed to `RestOperations.headForHeaders(String)`. Its destination evidence identifies the literal and, when a helper forwards
  it, the caller's argument and the receiving parameter.
- `outbound.destination_origin` names the origin of the address. In JavaScript and TypeScript,
  `outbound.destination_provenance` can add the source, the steps and the gaps, for example a setting
  and its default value.
- Observations of the same call share a row when the evidence for the address, its controls, its
  gaps and the status agree. The row says how many records and entries it stands for. Observations
  whose address comes from a request are shown one by one.

[SSRF coverage](detection-capabilities/server-side-request-forgery.md) ·
[SSRF analysis](analysis/ssrf.md)

## Reference

### Entry identities and coverage

**Find a record again.** Name the entry by its HTTP method and route pattern, GraphQL operation and field,
gRPC service and method, or browser event and target. Two registrations can have the same label, so
also note the **Finding ID** and keep the report it comes from. IDs belong to one report; a new scan
of changed code can give new ones. Each caller in a group can be reached from its own entry.

**Check what was covered.** Read the run conditions, the selected entries and the exclusions before you
compare two reports or trust a zero. A zero means something only where the report says that the
scope was completed. An entry without records, or with an unresolved handler, stays listed as a coverage
record. A route or ID that is gone after a narrower scan proves no repair. Compare a full scan of
the final revision and test the behavior of each affected caller.
[Compare two runs](../agent/code-scan-evidence.md#compare-two-saved-runs) ·
[Keep every caller in scope](../agent/code-scan-evidence.md#keep-every-affected-caller-in-scope)

**A path that can lack a prefix.** An entry that says “The path can lack a prefix: the router is
handed to code that was not read.” shows the route's own path. The router is passed, together with the
application or another router, to a call that the scan did not follow, such as a mount function of a
package, and that code can put the router under a prefix, so the address in your application can be
longer. Open the place shown beside the sentence, find the prefix, and use the full path when you test
the route. The sentence changes no status and is not sent to the decision model. A router that a
package mounts on an application of its own, `plugins.register(router)`, gets no sentence: compare the
paths of such routers with your application
([details and known limit](how-it-works/entries.md#a-path-that-can-lack-a-prefix)).

**Read the gaps.** For a run with claim evidence, the report shows active blockers, resolved gaps,
limits of coverage and unclassified gaps apart. Omissions name evidence that was not sent to the
model. The judgment view tells a partly judged record, a skipped one and a failed attempt apart.

**Access of a Symfony route.** The entry shows `required` with the role names from the configuration,
or `none`. An authorization record is Protected when the assessment says that a recorded guard or that
access covers the operation. The record still lists the guard.

**Views of a saved run.** A view made with the run manifest shows the scanner that wrote the report and
the program that rendered it. A view without the manifest says that the run's origin is not available.

**SARIF** keeps the operation as the primary location and the entry, its registration and its
handler as related locations. Gaps of the scan that belong to no record are notifications, not
results.

### Request size and omitted evidence

A request to the decision model is limited to 65,536 bytes. If it is too large, the scanner first
writes markup characters directly in JSON. This keeps all the evidence and questions intact.

If the request still exceeds the limit, the scanner leaves out whole pieces of surrounding context.
It starts with text another piece contains, then drops broad excerpts before targeted evidence.
The scanner marks an omission as lossless only if the request still contains the text. It keeps
the operation, its controls and required evidence. The request describes missing context in
`evidence_omitted_for_size`, and the record lists omissions in `assessment.evidence_omissions`.

A large XSS record can be split across several requests. When required evidence alone is too large
to send, the record stays in Review with a reason that starts with `evidence_too_large`.

### Completion and compatibility

Exit 0 means that the scan ran to the end, not that the application is safe. Exit 1 is a setup or
execution failure, or a judge that stopped
([reliability](decision-models.md#judged-scan-reliability)); a report that was written can still
hold useful findings. Exit 2 is a wrong argument. There is no severity and no gate on findings.

A report of another version asks for a rescan: when its `schema_version` or
`presentation_version` differs from what this build writes, or its shared code was saved under
another rule, `--validate-run` and both exports stop before any other check with one message that
names the version or rule found and asks for a rescan with this build. The remediation Agent
reads the same reports and gives the same message.
[Which versions are accepted](findings-schema.md)

<a id="evidence-wire-versions-and-historical-judgments"></a>

### Evidence wire versions and saved answers

The format of the request to the model has a version, now 9. A change of the format or of the questions
means that saved answers cannot be reused for a new request, so a new scan needs new answers. A report
holds the answers of its own scan, each with the question version it was asked under.

| Version | What changed in the request |
| --- | --- |
| 9 | Only the request about a call that runs [SQL text](analysis/database-injection.md). It names the calls that lead from the handler to the operation (`reached_through`), names each request value as the source reads it where the read follows directly, and orders the source along those calls. In JavaScript, TypeScript and Python it sends a slice of each file instead of the whole file or the lines around the call, and one line names the statements that are left out. Such a record saves the same slices, so its ID differs from that of an earlier build. Two routes behind one middleware that holds the call are two requests, each with its own route, where one answer could serve both before. It no longer states whether a value sits inside a quoted literal (`statement`); the source shows it. Every other request is the same as in version 8 |
| 8 | Repeated identifiers and source lines are sent once, under short names |

The run manifest of a judged scan records the version as `evidence-v9`. `--validate-run`, an export with
`--run-manifest-file` and the remediation Agent accept only the version of their build. They refuse the manifest of a judged scan of version 8 with
`invalid_reference`: scan the application again. Its `findings.json` can still be exported without the manifest. What a request holds and how it is made smaller is in
[request size and evidence relevance](../../.zazz/architecture/request-size-and-evidence-relevance.md).
