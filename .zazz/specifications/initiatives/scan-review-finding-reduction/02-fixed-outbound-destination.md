# Scan review finding reduction 02 · An outbound call to a fixed address is Not applicable

[Initiative](index.md) · [Plan](implementation-plan.md) · [Rule](#the-rule) · [Shared part](#the-shared-part-that-this-slice-owns) ·
[Records](#the-records-of-the-baseline) · [What must stay in Review](#what-must-stay-in-review) ·
[Acceptance](#6-acceptance-criteria) · [Tests](#7-test-strategy) · [Open questions](#10-open-questions)

**Branch:** `review-reduction-02-fixed-outbound`, from `stage`, in the assigned worktree `scan-issues-350-429`.
**Review shape:** one draft PR against `stage`. The proof, the rule and its two readers are useless or unsafe apart, so
they are not split. If the owner chooses this route, it is built before [03](03-json-response.md), which adds its own rule to
[the shared part](#the-shared-part-that-this-slice-owns). After 03 has merged, this slice can be reverted only after 03.
**State:** This contract belongs to the alternative route of the plan (prove a record harmless and show it as Not
applicable, or drop it). The plan does not recommend that route; see the [plan](implementation-plan.md). The owner decides
([open question 1](#10-open-questions)). **Project and deliverable owner:** the project owner.
**Prerequisite:** the [plan and contracts](implementation-plan.md#pull-requests) are merged, a fresh adversarial
review of the corrected proof has ended, and the owner has approved this one.
**Run log:** `.zazz/ephemeral/scan-review-finding-reduction-run-log.md`, section 02. No other tracker.
**Drafted:** 2026-12-28. **Corrected after review:** 2026-12-28 ([log](#13-implementation-and-review-change-log))

## 0. Capability

### Why we need this

Juice Shop has 72 Review records for one call, `fetch(webhook, ...)` at `lib/webhook.ts:18`. The address comes from
`process.env.SOLUTIONS_WEBHOOK`. No request can choose it, so a review can answer nothing about it. The records say
only "Outbound security assessment is not implemented; this is an observation only."

### What changes

A `fetch` call whose whole address is **proved** fixed on this path becomes Not applicable. The evidence of the record
stays, and no model is asked. These are the texts of the record:

| Field | Text |
| --- | --- |
| Title | "No request value chooses this address" |
| Summary, and the reason in a judged run | "On this path no request value chooses the address of this call: it is fixed in the code or comes from the environment. Another path to the same line has its own record. Not assessed: the data and headers that are sent, redirects, how the name is resolved, client-wide settings such as a proxy, code inside packages or built at run time, and whether this deployment may call the address." |
| Input validation | "Not assessed by this record." |
| Protection | "SSRF protection does not apply to this path, because no request value chooses the address." |
| Uncertainty | "A scanner rule gives this result from the code that the scan read. No model was asked." |

In the summary, the existing sentence that names the evidence follows ("Destination evidence: ..."). The text "Verify the
destination" and "Semantic assessment was not run" do not appear on such a record.

### What does not change

Every other outbound observation and every SSRF record keeps its status, reason and evidence. No new Vulnerable or
Protected result appears.

### The origin alone is not enough

The first idea for this slice was: every origin is a constant or the environment, and the destination has no gap.
**That rule would hide real weaknesses.** The scanner of `fb85dfe7b` was run offline on small Express routes. In
each case below a request can choose where the call goes, or the scanner did not read a part of the address. Each is
recorded today with only the origin `constant` or `environment` and with **no** destination gap:

| Form | Example | Why the record looks fixed |
| --- | --- | --- |
| Options spread | `http.request({ hostname: 'a.invalid', ...req.query })` | `httpOptionsDestination` reads only `key: value` pairs |
| Shorthand option | `http.request({ protocol: 'http:', hostname })` | The same |
| Computed key, getter, socket | `['host' + 'name']: req.query.h`, `get hostname()`, `socketPath: req.query.h` | The same |
| Second argument sets the host | `http.get('http://a.invalid', { hostname: req.query.h })` | Only the first argument is read |
| Client option | `axios.get('/x', { baseURL: req.query.b })`, `proxy: { host: req.query.b }` | The same |
| Write in a callback or closure | `let u = process.env.HOOK; list.forEach(() => { u = req.query.u }); fetch(u)` | The write is a gap of the path, not of the destination |
| Destructuring write | `({ u } = req.query); fetch(u)` and `[u] = [req.query.u]` | The write is not followed |
| Changed object | `Object.assign(o, req.query); fetch(o.u)` | The same |
| Changed environment | `process.env.HOOK = req.query.u; fetch(process.env.HOOK)` | A read of the environment is taken as it is |
| Unread `this` | `fetch(process.env.BASE + this.host)` | `this` gives an empty value and no gap |

The review found three more classes that pass the same first idea, and that the first draft of this contract accepted or left open:

| Class | Example |
| --- | --- |
| A setting of the whole client | `axios.interceptors.request.use(c => { c.url = saved \|\| c.url; return c })`, `setGlobalDispatcher(new ProxyAgent(req.body.p))`, `globalThis.fetch = ...` |
| The environment, changed under another name | `const env = process.env; env.HOOK = req.body.u`, `Object.assign(process.env, req.body)`, `import { env } from 'node:process'` |
| A loop variable with the name of a constant | `const HOOK = 'https://a.invalid'` and `for (const HOOK of req.body.urls) fetch(HOOK)` |

So the absence of a gap proves nothing. The rule needs a positive fact, and that fact must not rest on a list of ways to
change something.

### The rule

**In shared code** (`analysis.FixedDestination`, `scan/internal/analysis/claim_applicability.go`). It is true only when
all of these hold for the use:

1. The kind is `outbound_http_candidate`, `outbound.paths` is empty and `outbound.destination_provenance` exists.
2. The provenance has at least one origin, and each is `constant` or `environment`.
3. The provenance has no gap of any kind.
4. Its `binding` list holds evidence of the kind `fixed_destination`.

Condition 4 is the proof. A record without it stays in Review, whatever language or older report it comes from.
The function names no client, library or language.

**In the language package** (new files `fixed_destination.go` and `shared_objects.go` in `scan/internal/langjs`). The
evidence is added when one sentence holds:

> The reader read the whole address. Every leaf is a string or one environment key. Every name on the way has one
> declaration and is otherwise only read. And `fetch`, the environment and the global object appear in the scanned
> code only in forms that cannot change them.

Each part accepts known forms. **Everything else gives no proof.** Three names are refused because the runtime or a common
package offers them as a way around these forms: `undici`, `setGlobalProxyFromEnv` and `dotenv`. They are a short list, not a
closed form. A new release of Node can add another one, and the review of the build MUST check the current documentation.

| Part of the call | Accepted |
| --- | --- |
| Client | The global `fetch(...)`, verified as today (`outboundOperation`). No other client: Axios and Node `http` and `https` have settings for the whole process or an instance |
| Address | A string. A template, `+`, `\|\|` or `??` whose parts are all accepted. `process.env.NAME` or `process.env['NAME']`. A name as below. TypeScript's `!`, `as` and parentheses change nothing |
| Name | It has exactly one declaration in its file, and every other mention is a [read](#what-counts-as-a-read). The declaration is a `const` with an accepted value, or a parameter whose default is accepted **and** was used on this path (`configuration_default` or `parameter_default` of exactly this parameter is on every origin). Or it is a named `import` of a `const` for which the same holds in the exporting file. `literalConstBinding` is not a proof |
| Start of the address | After names are resolved, **every** alternative starts with a literal `http://` or `https://`, or with an environment value |
| Second argument | None, or an object literal whose keys are all of `method`, `headers`, `body`, `cache`, `credentials`, `mode`, `next`, `signal`, `keepalive`. No spread, getter or computed key. `headers` is an object literal with literal keys, none of them `Host` in any case, because that header can choose a site behind the same address. So the shorthand `{ headers }` is not accepted; `{ method }` is |
| Depth | At most four steps, as in `maxConstFoldDepth` |

| Shared thing | Forms that cannot change it. One other form anywhere in the scanned code gives no proof |
| --- | --- |
| Global object: `globalThis`, `global` | A test of it. A property with a literal name, except `process`, `global` and `globalThis`; `fetch` only as a read. One `const` name for it that is not exported and follows the same rule |
| `fetch`, as a name or a property | A read, such as a call. The text `'fetch'`, the package `undici` and Node's `setGlobalProxyFromEnv` do not appear |
| Environment, needed only when a leaf is an environment key | `process` in a test. A property of `process` from a fixed list that gives no way to the environment (`exit`, `cwd`, `platform`, `on` and similar). `import process from 'node:process'`; no other text `'process'` or `'node:process'`. A property named `process` only as a called method |
| `process.env` | One key that is read, tested with `in`, or deleted. A destructuring declaration. A string written to a literal key. Any other write to a literal key makes **that key** unproved, whatever the case of its letters. Any other use makes every key unproved |
| `dotenv`, which writes the environment | `import 'dotenv/config'`. `config()` without an argument, or with an object of plain strings and booleans |

A deleted key, or a key that gets a string from the code, still has no value from a request. That is why both are harmless.

**What counts as a read.** <a id="what-counts-as-a-read"></a> One table in `shared_objects.go`, used for names, keys and
`fetch`: an operand of an operator that does not assign, an argument, the value of a declaration, property or default, the
right side of an assignment, the object or index of a member access, the function of a call, a part of a template, a
returned value, an array element, a condition, an export. A **test** is `typeof`, `!`, a comparison, or the left side of `&&`. A
type is not a value. A position that is not in the table is not a read.

**Which files.** Every JavaScript and TypeScript file of the scan, not only those that are loaded when the flow runs, so
the order of the files has no effect. In a file with a syntax error, or one that cannot be loaded, the words of the two
shared tables may not appear at all; a file that cannot be read gives no proof. Test files (`testPath`) do not run in the
application and do not count, unless a file outside the tests imports such a path.
A local variable named `process` is another variable: it can hold the real one only through a mention that is refused where it stands.

The global object can also be reached as `this`, `self` or `window`. The rows for `fetch` and for a property named `process` cover
those, because they ask for the name and not for the object.

**Limits. These are accepted. The summary and the uncertainty text of the record cover them:**

- Code inside packages. One can replace `fetch` or write the environment out of sight. `dotenv` is read by name because it
  is common; the name only makes the rule stricter, it never settles anything.
- A name that the code builds at run time, code that is evaluated, and a change of a built-in prototype. Who controls
  those controls more than an address, and other claims cover them.
- Files that the scan leaves out, and how a host name is resolved.

**Common calls that stay in Review:** every Axios and Node `http` call, `fetch(HOOK)` after `const { HOOK } = process.env`,
and headers from a variable. That is right for this slice.

### The shared part that this slice owns

[The plan](implementation-plan.md#not-applicable-by-a-scanner-rule) has one design for a Not applicable result that a
scanner rule gives. This slice delivers:

| Part | What it does |
| --- | --- |
| `analysis.NotApplicableByRule(u)` in `claim_applicability.go` | True when one rule function holds: `StoredDocumentOnly` or `FixedDestination`. The scanner's reader uses it as `RuledOut`, and `finalize` in `schedule.go` uses it, not a saved word, to leave the record out of `blocker_unresolvable` |
| `notApplicableByRule(u)` in the Agent's `wire_protection.go` | The same, on the saved fields. It is a second copy, because the Agent shares no report type with the scanner |
| `sendGate` and `assess` | Return `not_run` with the reason of the rule. **No `finding_status` and no `protection` is written**, because no assessment ran |
| `describe` | Sets the status and the texts from the facts, so offline and judged agree |
| Both readers | Refuse an `outbound_http_candidate` whose assessment has a `finding_status`. An observation carries no decision |
| `claim_applicability_test.go` | A table with a proved and an unproved record for each rule |

The last reader check is needed. `FinalSupport` accepts Not applicable when the assessment says the word **or** `RuledOut`
holds, so without it a report with the word and without the proof is accepted.

03 may rely on all of this. It adds its function to both lists, its branch in `sendGate`, `assess` and its texts, its kind to the
reader check, and rows to the table. It keeps the tests of this slice. `StoredDocumentOnly` keeps its saved word as today.
If the owner drops this slice, 03 takes over the shared part.

### The records of the baseline

Counted on the judged [baseline](implementation-plan.md#the-baseline-and-the-measure). The result was checked on
2026-12-28 with a throwaway build of **this corrected rule**, offline, on the sources of all eight samples at the baseline
pins. The repository was not changed.

| Sample | Line | Records | Origin | Result |
| --- | --- | ---: | --- | --- |
| juice-shop | `lib/webhook.ts:18` | 72 | environment, through a parameter default | Not applicable |
| oss-oopssec-store | `app/api/ai-assistant/route.ts:149` | 2 | constant | Not applicable |
| oss-oopssec-store | `lib/github.ts:19` | 1 | constant, a template of an imported constant | Not applicable |
| **Moves** | **3 lines** | **75** | | |
| oss-oopssec-store | `app/page.tsx:14` | 1 | environment, but through a helper call | Review ([D-5](#4-decisions)) |
| oss-oopssec-store | `app/products/[id]/page.tsx:11` | 1 | request, in the path | Review |
| oss-oopssec-store | `app/vulnerabilities/[slug]/page.tsx:26` | 2 | request, in the path | Review |
| oss-oopssec-store | `app/api/ai-assistant/route.ts:69` | 2 | unestablished | Review |
| **Stays** | **4 lines** | **6** | | |

All 1,930 record ids stayed the same. 75 records changed and the other 1,855 were equal, field by field.

**Two stricter wordings would have lost the 72.** At the pins, `server.ts:769` of `juice-shop` writes
`process.env.BASE_PATH` from a call, so a rule that allows only plain strings fails; here that write costs only its own key.
And 39 of its files have a syntax error, so "a file that was not parsed gives no proof" fails; here the words decide.
The builder confirms the table again at the pins (AC6).

The gaps on the 72 records, such as `unknown_call_result`, are gaps of the path to the call. `destination_provenance.gaps` is
empty on all 75. The rule does not read the path gaps, because the address is the same on every path that uses this default.
`lib/webhook.ts:18` also has an `ssrf_candidate`, on a path where a caller passes the address. It stays as it is.

### How the languages record these calls today

| Language | A call to a fixed address | Code | After this slice |
| --- | --- | --- | --- |
| JavaScript, TypeScript | Recorded for every origin | `outboundDestination` in `langjs/outbound_origin.go`, called from `flow_calls.go` | Not applicable with the proof |
| Python | No record. Only `external_data` (observation) or `request` (SSRF) | `outboundCall` in `langpy/frameworks.go` | The same |
| PHP | No record. The same two origins; a shell client gives only SSRF records | `phpDestinationUse` in `langphp/php_url_open.go`, `emitShellURL` in `php_shell_url_client.go` | The same |
| Java | One form: a literal passed to `headForHeaders`, origin `constant` with provenance | `recordOutbound` in `langjava/outbound.go` | Stays in Review: no proof is written ([D-6](#4-decisions)) |

The difference in **whether** a call is recorded is older than this slice and is documented in
[interpreting results](../../../../docs/scan/interpreting-results.md#outbound-observations-and-ssrf). This slice does
not align it: new Python and PHP records would only add rows that say Not applicable.

### Can the environment be chosen by a request?

Only by a write in the code. In the scanned files the rule accepts only uses that cannot write the key; inside packages it is a
[limit](#the-rule). In PHP under CGI, `getenv('HTTP_...')` is a request header. PHP records no environment address, so
nothing is settled wrongly today. A language package that adds this proof later MUST exclude such names.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), [design principles](../../../standards/design-principles.md) and
  [agent execution](../../../standards/agent-execution.md).
- The [plan](implementation-plan.md): [Not applicable by a scanner rule](implementation-plan.md#not-applicable-by-a-scanner-rule)
  and [the checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable).
- [How a status is decided](../../../architecture/decisions.md): "Records that are not sent" and "What must not break".
- [Saved results](../../../architecture/saved-results.md#the-two-readers): the two readers.
- [Testing](../../../standards/testing.md#protect-existing-tests-during-a-repair) and its section on golden files.
- [Destination origin](../../../../docs/scan/analysis/ssrf.md#destination-origin) in the SSRF guide.
- [General detection](../../../standards/general-detection.md), [scan design](../../../standards/scan-design.md) and
  [analyzers](../../../standards/analyzers.md). Check the [standards index](../../../standards/index.yaml) again before coding.
- Code to mirror: `StoredDocumentOnly` in
  [claim_applicability.go](../../../../scan/internal/analysis/claim_applicability.go) and each place that calls it. It is
  the existing rule that settles a record as Not applicable from scanner facts. Do not copy its saved `finding_status`
  ([D-3](#4-decisions)).

## 2. Invariants

1. A record becomes Not applicable only with the evidence `fixed_destination`. A missing proof never settles anything.
2. The rule never reads or changes an `ssrf_candidate`. A call can have both kinds of record on different paths, as
   `lib/webhook.ts:18` has. The SSRF record keeps its own result.
3. No request, question, status, saved field or version changes. `fixed_destination` is a new value of the
   existing `kind` of an evidence item.
4. The status is the same offline and judged. Both readers prove it from the saved facts in every report, and refuse it
   without the proof. No `finding_status` is written.
5. Record ids stay the same. The id covers the context of a use and not its `outbound` facts (`rekeyInvocations` in
   `scan/internal/parse/entry_context.go`), so the proof belongs in `binding`, not in the context.
6. The texts speak of this path only, are true for a reader who sees only this record, and name what was not assessed.

## 3. Scope

| Path | Change | Reason |
| --- | --- | --- |
| `scan/internal/langjs/fixed_destination.go` | New | The proof: the call, the address and its names |
| `scan/internal/langjs/shared_objects.go` | New | The read positions, and the uses of the environment, the global object and `fetch` |
| `scan/internal/langjs/flow_calls.go` | Modified | Adds the evidence to a verified observation |
| `scan/internal/analysis/claim_applicability.go` | Modified | `FixedDestination`, `NotApplicableByRule`, the evidence kind and the texts |
| `scan/internal/analysis/saved.go` | Modified | The scanner's reader: the basis, and no decision on an observation |
| `scan/internal/judge/schedule.go`, `client.go` | Modified | `sendGate`, `assess` and `finalize` |
| `scan/internal/report/findings.go` | Modified | `describe` sets the status and the texts, also offline |
| `agent/internal/codescan/wire_protection.go` | Modified | The Agent's reader, its own copy of the rule |
| `scan/internal/langjs/fixed_destination_test.go` | New | AC1, AC2: what settles and what must not |
| `scan/internal/analysis/claim_applicability_test.go` | New | AC3: `TestFixedDestinationRule` and the shared table |
| `scan/internal/judge/fixed_destination_test.go` | New | AC4: `TestFixedDestinationJudged`, with a stub provider |
| `scan/internal/report/fixed_destination_test.go`, `agent/internal/codescan/fixed_destination_test.go` | New | AC1 and AC5: the texts and both readers |
| `scan/internal/pipeline/fixed_destination_languages_test.go` | New | Python, PHP and Java stay as they are |
| `scan/cli/outbound_test.go` | Modified, **with the owner's approval** | It holds the old result; see [section 7](#the-existing-test-that-holds-the-old-result) |
| `docs/scan/interpreting-results.md`, `docs/scan/detection-capabilities.md`, `docs/scan/analysis/ssrf.md`, `.zazz/architecture/decisions.md`, `.zazz/architecture/saved-results.md` | Modified | The first four describe such a call as an observation that is not judged. The last gets the basis that both readers prove, and that no word is saved |
| This contract and the two indexes | Modified | Evidence and state |

About 24 counted files: 9 code, 7 test, 5 documentation, and 3 for the contract and the indexes. Any other file stops the work.

**Consumers of the changed status**

| Consumer | Effect |
| --- | --- |
| Counts, HTML, text | Not applicable is an existing outcome. HTML hides it until the reader selects "Show Not applicable results" |
| Shared code | The counts of a place move from Review to Not applicable. In `juice-shop` the place of the webhook call falls in the order of the list, so other places move up |
| Grouping (`outbound_grouping.go`, `outboundKey` in the Agent) | The key holds the status and the binding evidence. The 72 records have the same proof, so they stay one group of 72 |
| SARIF | The status and `outboundProof` change for the 75 records, because the proof covers the status |
| Repair strategy | Still none. The reason changes from `no_strategy_for_kind` to `no_repair_for_status` |
| Judged run | `sendGate` settles them, so they no longer make a run "incomplete". They are saved as skipped by `evidence_gate`, not `observation_only`, and are not counted as `blocker_unresolvable` |
| A report of an older build, read by the new build | Accepted. It has no proof, so its records keep Review |

**An older build that reads a new report refuses it, when the report has such a record.** This holds for offline and judged
reports, because neither has the saved word. It was tried with today's
scanner and Agent on saved reports of both shapes, without a paid run. The whole report is refused, not one record:

- Scanner: "findings[0].status: not-applicable result has no recorded basis".
- Agent: "invalid_reference: presented finding status lacks saved support; if an earlier version wrote this report, scan
  the project again".

The second message points the wrong way, because the report is newer and a new scan does not help. An older build cannot be
corrected. The release notes and `saved-results.md` MUST say: update the scanner and the Agent together. The version of
the report stays the same, because raising it would make every existing report unreadable for the sake of this message.

**Out of scope**

- **The missed SSRF claims in [the table above](#the-origin-alone-is-not-enough).** A request chooses the host and the
  scanner writes only an observation. This slice keeps them in Review. Finding them is separate work
  ([open question 4](#10-open-questions)).
- The sentence "No request value reaches the destination operand" and the reason
  `constant_destination_no_request_dependency` (`constantDestination` in `p5_explain.go`). They use the origin alone,
  so they are wrong for some of those forms. They belong to the same separate work.
- Every client but the global `fetch`. Addresses from a configuration library, from an options object or through a helper call.
- New records in Python and PHP, a proof in Java, grouping ([issue 330](https://github.com/zazzcode/zazzles/issues/330))
  and the 43 log records of the same address ([350 L](../../report-shared-code-middleware/350-log-configured-address.md)).

## 4. Decisions

**D-1 · A positive proof, not the absence of gaps.** The table above has more than ten forms without a gap. Adding a gap
for each would be a list of all the ways to change an address, and the next review would find one more. The proof accepts known forms and fails
towards Review.

**D-2 · One shared rule, one proof in each language package.** Reading syntax belongs to the language package. The
decision belongs to `analysis`, because the judge, the report and the scanner's reader all need it. The
Agent shares no Go type with the scanner, so it has its own copy, as for every such rule.

**D-3 · The status comes from the facts, and no assessment word is saved.** `StoredDocumentOnly` writes `finding_status` into an
assessment that never ran. Copying that would claim an assessment, and both readers would accept a judged report without
the proof: the review showed it. So each reader proves the rule on every report. `describe` sets the same status
offline, where the judge is never called.

**D-4 · Only `fetch`, and only harmless options.** An Axios instance, its interceptors and its defaults, and the global
agent of Node `http`, can change every call. Proving that nobody does so is another reading for each client, and no record of the
baseline needs it. The option keys are a list of what is harmless: a new option leaves the record in Review.

**D-5 · A helper call gives no proof.** `app/page.tsx:14` calls `getBaseUrl()`, which returns an environment value or a
literal. Accepting it means proving that a function returns nothing else. That is more code for one record of 1,930.

**D-6 · Java stays in Review, and Python and PHP record nothing.** The Java client can have a base address that the reader does not
see, and a literal can be relative. Both readers also refuse any decision on a Java observation
(`internal/scanreceipt/java_outbound.go`). The shared rule has no Java condition; the fact is absent. Equal calls still get another
status in another language, which [design principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language)
leaves to the owner ([open question 3](#10-open-questions)). Exit condition: a sample has such a Java record. New Python and
PHP records would only add Not applicable rows.

**D-7 · Uses that cannot change a shared thing, not ways to change it.** The first draft listed the writes to `process.env` that
refuse, and the review found ten others. One table of read positions answers the question for names, for the
environment and for `fetch`. A form that is missing from it costs a Review row, never a hidden SSRF.

**Alternatives weighed**

- **Do not record these calls.** Python and PHP work that way, and it is the smallest result. It loses the evidence that
  the scanner saw the call and why it is harmless. Records would disappear, which the checkpoint forbids. It would also
  need the same proof, or it would hide the forms above without a trace.
- **A separate list of observations outside the result columns.** It fits observations best. It changes the counts, both
  readers, HTML, SARIF and the Agent together, and needs a new presentation version. That is too much for 75 records that
  get no verdict from it, and `not_applicable` already exists in every view.
- **Constants only, without the environment.** It needs no reading of `process.env`. It would settle 3 of the 75 records.

**No language-specific conditional in shared code.** `FixedDestination` and its callers read evidence kinds and
origins. The JavaScript and TypeScript reading stays in `langjs`, which owns that syntax. The names `undici`,
`setGlobalProxyFromEnv` and `dotenv` are in `langjs` only, and each can only refuse a proof
([general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)).

**The [five questions](../../../standards/design-principles.md#before-you-build-five-questions).**

1. Pattern: a call whose complete destination was read and which no request can change.
2. Rule: the four conditions of `FixedDestination`. Three different cases: an environment value through a parameter
   default, a literal, and a template of an imported constant.
3. It holds for every language that supplies the proof. `analysis` owns the rule. Only `langjs` needs a new reading,
   because only it records these calls in general.
4. Simplest version: origin and gaps without the proof. It is about 15 lines and hides the forms above. The proof is about 600
   lines in the throwaway build.
5. Failure: an unknown form stays in Review, and a person sees it. A wrong proof hides an SSRF, and nobody sees that in the
   report. Only the tests, the adversarial review and the stop rule guard against it.

## 5. Agent implementation rules

- Follow [authorization and delivery](../../../standards/agent-execution.md#authorization-and-delivery) and
  [delegated agents](../../../standards/agent-execution.md#delegated-agents). One implementer. The reviewer and the agent
  that fixes findings are each a different agent from the author. Every agent has an explicit, visible model.
- Commit and push to the feature branch only. A person merges. Run commands from the repository root.
- The implementer makes no paid model call. The lead runs the judged
  [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable) of the plan for this slice with `gemini-decision-1`.
- **Stop and ask the owner** when a record outside the 75 changes, one of the 75 does not move, an `ssrf_candidate` changes, a case
  of [what must stay in Review](#what-must-stay-in-review) settles, a file outside section 3 is needed, or an existing
  test other than [the listed one](#the-existing-test-that-holds-the-old-result) fails. Never tune the rule to keep a test.
- **Stop rule.** The first review found three classes of wrongly settled calls, and the approach was changed once. If the
  review loop of the build finds **one more class** of call that settles although a request value chooses the address through
  code that the scan read, this slice stops. It is not repaired form by form, and it does not merge. The owner decides
  on another approach. A [limit](#the-rule) listed above is not such a class.

## 6. Acceptance criteria

- **AC1 · Fixed addresses settle.** Each form of the first list in section 7 gives status `not_applicable`,
  `record_type` `analysis` and all five texts of [What changes](#what-changes). A line with a fixed path and a
  request path gives two records: this one, and an unchanged `ssrf_candidate`. Verified by `TestFixedDestinationSettles` in `langjs`
  and `TestFixedDestinationTexts` in `report`.
- **AC2 · Nothing else settles.** Each case of [what must stay in Review](#what-must-stay-in-review) gives no
  `fixed_destination` evidence and no Not applicable. **Each case also proves that it tests something:** for group A the test
  asserts that conditions 1 to 3 hold, so the case settles when condition 4 is removed. For group B it asserts which of
  conditions 1 to 3 stops it, or that the record is an `ssrf_candidate`. Verified by `TestFixedDestinationNeedsProof`.
- **AC3 · The shared rule fails closed.** Removing the proof, adding any destination gap, adding a path, or changing
  one origin to `request`, `external_data` or `configuration` makes the rule false. The result is the same for a use
  whose file is JavaScript, Python or PHP. Verified by `TestFixedDestinationRule`.
- **AC4 · Offline and judged agree, with no request.** The final status is equal with and without the judge. A stub
  provider gets no call for the record. The assessment is `not_run`, with the reason and without `finding_status` and
  `protection`. The run does not count the record as `blocker_unresolvable`. Verified by `TestFixedDestinationJudged`.
- **AC5 · Both readers prove the rule.** Verified by `TestFixedDestinationSaved` in `report` and in `codescan`, with the same cases:

  | Saved report | Both readers |
  | --- | --- |
  | Settled record, offline shape and judged shape | Accept |
  | The same without the proof, both shapes | Refuse |
  | Without the proof, with `finding_status: not_applicable` | Refuse. Today's build accepts it |
  | With the proof and a `finding_status` | Refuse: an observation carries no decision |
  | A report of the base build | Accept, and the record keeps `needs_review` |

- **AC6 · The baseline moves as listed.** Steps 1 to 4 of the
  [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable), on the sources at the baseline pins, show the same
  1,930 ids, exactly the [75 listed records](#the-records-of-the-baseline) moved, and every other record equal. A checkout of a
  sample at another revision is no evidence. A person has read the 3 lines.
- **AC7 · The pages are true.** The five documents of section 3 say which outbound calls are Not applicable, what was not
  assessed, that Java stays in Review, and that the scanner and the Agent are updated together. `doc-check` passes.
- **AC8 · The gates pass.** `gofmt -l agent scan` prints nothing. `go vet ./...` and `go test ./...` pass. Only the
  approved existing expectation changed.

## 7. Test strategy

The cases use names and shapes of their own, not those of the samples. They are tables of small routes that go
through the real analysis and `report.Enrich`.

**Forms that settle (AC1).** A literal. A template of an imported constant. `process.env.X + '/path'`, `process.env.X || 'https://...'`
in a local `const`, `process.env.X!` and `process.env['X']` in TypeScript. A module `const`. A parameter default when the argument is
omitted and when it is `undefined`. Request data in `body` and in a header other than `Host` is present in several cases.
Harmless uses elsewhere in the scan: `'X' in process.env`, `delete process.env.X`, `const { Y } = process.env`, a request value
written to **another** literal key, `dotenv.config()`, `const shared = globalThis` with `shared.cache = ...`, a local function named
`process`, a queue with a method `process`, a test file that replaces `fetch`, and a file with a syntax error that names nothing shared.
Two paths to one line: `send('m')` settles, and `send('m', req.body.u)` in another route, or in a callback, stays SSRF.

### What must stay in Review

Each code form is a case. All were scanned at `fb85dfe7b`: every case of group A is a constant, environment or mixed origin with
**no** destination gap today. None settled in the throwaway build.

**Group A · Only the proof stops them.** Without condition 4 each one settles, so each one fails on such a build.

| Stopped by | Cases |
| --- | --- |
| Client: not `fetch` | `http.request` with a spread, the shorthand `{ hostname }`, a computed key, a getter, `socketPath`. `http.get(url, { hostname: req... })`. `http.get(url, callback)`. `http.globalAgent = new Agent(req...)`. `axios.get('/x', { baseURL })`. `axios.defaults.proxy = ...` in the same and in another route. `axios.defaults.baseURL` with `allowAbsoluteUrls = false`, with `axios.get(PATH)` and with `axios.get(process.env.P \|\| '/status')`. An interceptor that sets `url`. `axios.post(url, data)` and with a `proxy` option |
| `fetch` or the global object | `globalThis.fetch = ...`, also through a `const` name and with a computed key. `Object.assign(globalThis, ...)`. `Object.defineProperty(global, 'fetch', ...)`. `fetch = ...` in another file. `setGlobalDispatcher` of `undici`. `globalThis[Symbol.for(...)]`. `http.setGlobalProxyFromEnv(...)`. `for (const fetch of ...)` |
| Environment, direct write | `process.env.HOOK = req...` in the route, with other letter case, in a file that nobody imports and that sorts last, in a file with a syntax error. `process.env[k] = ...` in a loop. `\|\|=`. `({ hook: process.env.HOOK } = req.body)`, `[process.env.HOOK] = ...`, `for (process.env.HOOK of ...)` |
| Environment, other name or call | `const env = process.env`. `const { env } = process`. `const p = process`, also `undefined \|\| process`. `import { env } from 'node:process'`. `require('process')`, also with a template string. `globalThis.process`, `self.process`, `this.process`. `process.getBuiltinModule('process')`. `Object.assign`, `Reflect.set`, a project helper that gets `process.env` or `process`, also from an imported test path. `process.env = { ... }`. `process.loadEnvFile(req...)`. `dotenv.populate(process.env, ...)`, `dotenv.config({ path: req... })`, also as a named import |
| Name | `for (const HOOK of ...)`, with a block, with `{ HOOK }`, with `for await`, over an imported constant, over a constant from the environment here and in the exporting file. A class with the name. A `let` written in a callback, by `({ u } = ...)` or by `[u] = [...]`. A parameter written before the call |
| Unread part | `process.env.BASE + this.host`. A changed object: `Object.assign(o, req.query); fetch(o.u)` |
| Start of the address | `fetch('/local')`. `fetch(process.env.HOOK \|\| '/status')`. A template that starts with a constant `ftp` |
| Second argument | `{ dispatcher: ... }`, `{ __proto__: req.body }`. `headers` with `Host: req...`, a spread, a computed key, or a variable that is changed |

**Group B · Conditions 1 to 3, or the SSRF record, stop them today.** They guard against a later change of the reader.

| Stopped by | Cases |
| --- | --- |
| A destination gap | A module `let`. A changed configuration object. `new Request(...)`. `process.env.HOOK ?? pick(req)` with an unread `pick`. `row.url \|\| 'https://...'`. A default that uses another parameter. `const { HOOK } = process.env`. A default inside an array pattern. `const { HOOK } = await load()` over an imported constant. A name bound by `catch`, `switch`, `for (let ...)` or a namespace. An argument that is `this.hook`, an unread call, or a variable written in a callback, by destructuring or by `Object.assign` |
| No provenance | `fetch` imported from a project file |
| The record is an `ssrf_candidate` and stays one | `send('m', ...args)` in all its forms. `send.apply(null, [...])`. A destructured parameter default. `const { HOOK } = req.body`, a callback parameter or an inner `let` with the name of a constant. `new URL(req..., base)`, a changed `URL`. A changed options object of `http.get`. `process.env.HOOK \|\| req.body.u` |

**Other languages.** Python and PHP: one test each that a fixed address still gives no record, and that a stored
address still gives a Review observation. Java: the existing literal observation stays in Review.

### The existing test that holds the old result

The first rule changed five existing tests. **The corrected rule changes one.** With the throwaway build, every other test of
`scan`, `agent` and `internal` kept its expectation, golden files included. (`TestALongSumIsReadInBoundedTime` has a time
limit. It failed once on a loaded machine, and passed alone on the base.)

| Test | What it holds | New expectation |
| --- | --- | --- |
| `TestMixedAssessmentWithOutboundObservations` in `scan/cli/outbound_test.go` | The reason "Outbound security assessment is not implemented" on a `fetch` of a literal address | The reason of this rule on that record. The other assertions stay: no request for it, `not_run`, no request digest |

The other four use the fixtures `javascript/outbound` and `typescript/outbound`. They declare a local `fetch` in the same file, so
the rule gives no proof there.

The [testing standard](../../../standards/testing.md#protect-existing-tests-during-a-repair) asks for the owner's approval and
for a **separate draft PR** before an existing expectation changes. A separate PR cannot be green: the old behavior fails the
new expectation. So this contract asks for an exception from the separate PR ([open question 2](#10-open-questions)).

**Not tested again.** The reading of origins, in `TestOutboundDestinationOrigin`, and the grouping proof, in the tests of
`outbound_grouping.go`.

## 8. Execution sequence

1. Verify the checkout, the branch and the standards index. Record the answers to section 10 in the run log. Scan the
   eight samples offline, at the baseline pins, with the base binary.
2. Write the tests of AC1 to AC3. The AC1 cases MUST fail on the base. Then add the shared rule **without condition 4** for
   one local run: every case of group A MUST fail on it. Log that red run. A case of group A that passes is a wrong case.
3. Add condition 4 and the proof. The shapes, with names free to change:

   ```go
   // FixedDestinationEvidence marks a destination that a language package read
   // completely and that no request can change.
   const FixedDestinationEvidence = "fixed_destination"

   // FixedDestination identifies an observation whose address no request can choose.
   func FixedDestination(u CandidateUse) bool

   // NotApplicableByRule reports whether a scanner rule, not an assessment, rules the
   // claim out. Both readers prove it again. Each rule is one function in this file.
   func NotApplicableByRule(u CandidateUse) bool

   // fixedDestination reports whether every part of the call that can select its
   // address has an accepted form. An unknown form is no proof.
   func (f *flow) fixedDestination(args *sitter.Node, dest int, o *analysis.OutboundFacts) bool

   // sharedObjects says what the scanned files can do to the environment, the global
   // object and fetch. It is built once for a module set, from every file of the scan.
   func (s *moduleSet) sharedObjects() *sharedObjects
   ```

   Index the mentions of a name once for each file, not for each entry. Reading a file for `sharedObjects` MUST NOT change which
   files the scan reports.
4. Add [the shared part](#the-shared-part-that-this-slice-owns): the gate, the texts and both readers, with the tests of AC4 and AC5.
5. Change the approved expectation. No golden file changes; a golden difference stops the work.
6. Update the five documents. Run the gates and the offline comparison of AC6. List the 3 lines for the person who reads them.
7. Update the state in both indexes, open the draft PR and start the
   [review-fix loop](../../../../.agents/skills/pr-review-fix-loop/SKILL.md).

## 9. Definition of done

- [ ] The open questions are answered and logged.
- [ ] AC1 to AC8 pass, with commands and results in the PR.
- [ ] The PR shows the counts by sample and the 3 lines with their source, and says that the number of verdicts is unchanged.
- [ ] The changed expectation of the existing test has its reason in the PR, and so does the red run of group A.
- [ ] A fresh agent that did not write the change has tried to settle a call that a request can steer, with forms that are
      not in this contract, and failed. Another agent fixed what the review found.
- [ ] The release notes say that the scanner and the Agent are updated together.

## 10. Open questions

The owner decides these. The plan lists them in its [decision table](implementation-plan.md#decisions-for-the-owner).

1. **Is this route chosen in place of [05](05-observed-records.md)?** The plan does not recommend it. The first adversarial reading
   found three classes of wrongly settled calls. It adds no verdict, and the 72 records are already one row in HTML.
   A mistake hides a real SSRF. It touches both readers and the judge, and has about 24 files. If the route is chosen, the
   slice is built **only** in the narrow form of this contract (`fetch` alone) and only with a full adversarial review loop. The
   rule without the proof MUST NOT ship.
2. **May the one listed test change, and in the same PR?** Recommended: yes to both. The second is an explicit exception from the
   separate draft PR that the testing standard asks for, because behavior and expectation cannot merge apart. Should the
   build show another existing test that changes, the work stops and this question is asked again.
3. **May the languages differ for now?** Java stays in Review, and Python and PHP keep recording nothing for a fixed
   address. Recommended: yes ([D-6](#4-decisions)), until a sample has such a Java record.
4. **Is an issue opened for the request-controlled addresses that are recorded as fixed?** They get no SSRF claim today:
   [the two tables above](#the-origin-alone-is-not-enough) and group A of [section 7](#what-must-stay-in-review). They exist without this
   slice, and it only makes sure that it settles none of them. Recommended: yes, now, as a defect of its own.

## 11. Run log

Use section 02 of the shared run log named above. Record the answers to section 10, the red and green test runs, the
offline comparison, deviations and review findings.

## 12. Implementation prompt

```text
Implement .zazz/specifications/initiatives/scan-review-finding-reduction/02-fixed-outbound-destination.md on branch
review-reduction-02-fixed-outbound, from the current stage, in the assigned worktree. Read AGENTS.md,
.zazz/standards/design-principles.md, .zazz/standards/agent-execution.md, the contract and section 02 of its run log
first. Do not start while an open question has no answer from the owner. Write the tests first, the cases that must
stay in Review included, and show that group A fails without the proof. Settle a record only with the positive proof.
Save no finding_status. Make no paid model call: the lead runs the judged
checkpoint of the plan for this slice with gemini-decision-1. Change no existing test beyond the approved one. When a review finds one
more class of wrongly settled call, stop: do not repair it. Stop on any condition of section 5. Finish with a draft PR against stage that gives
the evidence for AC1 to AC8. Do not merge.
```

## 13. Implementation and review change log

**2026-12-28 · Review of the draft.** Reviewer: opus, independent of the author. Fixes: opus, neither author nor reviewer.
Findings: 4 blocking, 8 should fix, 6 minor. All were checked against the code or a fixture and taken in. What changed:

- **Client (blocking 1).** Only the global `fetch`. The uses of `fetch`, the global object and the dispatcher are read.
- **Environment (blocking 2).** The list of writes is replaced by accepted uses. The proposed wording was corrected on two
  points, because it would have lost the 72 records at the baseline pins ([why](#the-records-of-the-baseline)).
- **Names (blocking 3).** One declaration of any kind, and only reads. `literalConstBinding` is no proof.
- **Shared design (blocking 4).** No `finding_status`. Both readers prove the rule on every report and refuse a decision on an
  observation. This slice owns the shared part. The claim about older builds is corrected and was tried.
- **Texts (5, 6).** They speak of this path, and all five are fixed. A `Host` header leaves the record in Review.
- **Tests (7, 8, 12, 15 to 17).** Each case must fail without the proof, or name what stops it. The start of the address, the forms that
  the draft left open and the calls that stay in Review are decided. The scope names every test file.
- **Owner decisions (9, 10, 18).** The exception from the separate test PR and the difference between languages are open questions. No
  decision number is quoted.
- **Mixed versions (11), order and link (13, 14).** Stated and corrected.
- **Found while fixing.** The first five changed tests are now one. Added: a write in a file that is not loaded yet, letter case of a
  key, `self.process`, test files that the application imports, and files with a syntax error.
- **Stop rule.** It is stricter: one more class ends the slice.

**2026-12-28.** Aligned with the reworked plan: release timing removed, plan references updated (routine edit, Sonnet).

**2026-12-28.** Section 4 gives the reason against a separate list itself. The linked section did not hold it (pass 1 of PR 901, Opus).

**2026-12-28.** The prerequisite names the fresh review of the corrected proof, as the plan does (pass 3 of PR 901, Opus).
