# Scan review finding reduction 03 · A JSON response is not an XSS claim by itself

[Initiative](index.md) · [Plan](implementation-plan.md) · [Rule](#the-rule) ·
[Reader](#what-the-reader-must-establish) · [What could be hidden](#what-could-be-hidden) ·
[Records](#the-records-of-the-baseline) · [Acceptance](#6-acceptance-criteria) · [Tests](#7-test-strategy) ·
[Open questions](#10-open-questions)

**Branch:** `review-reduction-03-json-response`, from `stage` after 02 has merged, in the assigned worktree
`scan-issues-350-429`.
**Review shape:** one draft PR against `stage`. The reader correction and the rule go together: the rule without the
correction would hide a real weakness.
**State:** This contract belongs to the alternative route of the plan (prove a record harmless and show it as Not
applicable, or drop it). The plan does not recommend that route; see the [plan](implementation-plan.md). The owner decides
([OQ-1](#10-open-questions)). **Project and deliverable owner:** the project owner.
**Prerequisite:** [02](02-fixed-outbound-destination.md) is merged, a fresh adversarial review of the corrected
proof has ended, and the owner has approved this contract.
[What this slice needs from 02](#what-this-slice-needs-from-02).
**Run log:** `.zazz/ephemeral/scan-review-finding-reduction-run-log.md`, section 03. No other tracker.
**Drafted:** 2026-12-28. **Corrected after review:** 2026-12-28, see
[section 13](#13-implementation-and-review-change-log).

## 0. Capability

### Why we need this

The [baseline](implementation-plan.md#the-baseline-and-the-measure) has 135 Review records for lines such as
`res.status(200).json({ rows })`: 110 in `vuln-nextjs` and 25 in `juice-shop`. Each says "API data has no linked
rendering claim to assess". JSON is data, so a browser does not run markup in it. A person is asked to review rows
that have no XSS question.

### What changes

A response that is established as JSON is shown as Not applicable for XSS, with the fact and with what was not
assessed. The scanner sends no request for it, as today. First, the JavaScript reader stops writing
`application/json` into records whose content type it did not establish. Those records stay in Review. The slice adds
no Vulnerable and no Protected result.

### What the record is today

| Question | Answer in the code |
| --- | --- |
| When is it created? | `responseCall` in [xss_response.go](../../../../scan/internal/langjs/xss_response.go) calls `recordXSSData` for `json(value)` and for `send({...})` with an object literal, when the value depends on a source. Nothing else creates the kind `xss_data_candidate` |
| For which frameworks? | Every handler whose response parameter the reader knows: Express, the Next.js Pages Router, Fastify, and handlers whose framework or route is unknown |
| Other languages? | None. Python records nothing for a returned dictionary or a declared non-HTML type ([XSS guide](../../../../docs/scan/analysis/xss.md)). PHP and Java have no such record. `NextResponse.json` and `Response.json` in route handlers record nothing either |
| How is it linked to a browser output? | It is not. `recordProducer` keeps the value in a separate list. `linkCrossTierXSS` in [xss_cross_tier.go](../../../../scan/internal/langjs/xss_cross_tier.go) reads that list and changes only the `xss_candidate` of the browser output |
| What happens to it when a link exists? | Nothing. The server record stays, unchanged, beside the browser record. The text "no linked rendering" is then wrong |
| What is its content type? | The constant `application/json` in [xss_data.go](../../../../scan/internal/langjs/xss_data.go). It is not a fact |

**The last row is a defect that this slice must repair.** Express sets `application/json` in `res.json` only when no
content type is set yet, and `res.send(object)` calls `res.json`. So this handler sends a page that a browser renders:

```js
app.get('/note', (req, res) => { res.type('html').json({ note: req.query.note }); });
```

An offline scan at `fb85dfe7b` records it as `api_json`, `application/json`. A rule on the saved fields alone would
call a reflected XSS Not applicable. The Next.js Pages Router always overwrites the type in `res.json`.

### The rule

**Shared rule, stated once.** `analysis.JSONResponseOnly` is true for a record of kind `xss_data_candidate` whose
XSS facts say: entry kind `server`, output context `api_json`, and a JSON content type (`application/json`, or a type
that ends in `+json`). Such a record is Not applicable. The rule reads no name, framework or language.

### What the reader must establish

The correction in `langjs` is one closed rule:

> The type is established only when the reader **read every use** of the response object, in the handler and in each
> function that runs before it. It is JSON when no use sets another type. Anything that was not read gives `unknown`.

The rule asks what was read, never in which order it runs. A type that is set after the output, in one branch, in a
loop or in a callback counts like any other. It does not use `flow.responseType`, which follows the order.

**1. Uses of the response that count as read.** Everything else is unread.

| Use | Condition |
| --- | --- |
| A call that returns the response: `status`, `cookie`, `clearCookie`, `type`, `contentType`, `set`, `header`, `setHeader`, `append` | **The result is the response again.** It must be dropped as a statement or be the object of the next use of this table, so a chain is read to its end. Stored, passed, returned or used in an expression, it is unread |
| The same calls when they set a header | Exactly two arguments, the first a literal name. `append` with `Content-Type` is unread |
| A call that sends: `json`, `jsonp`, `send`, `end`, `sendStatus`, `redirect`, `render` | It ends the chain. A type set on its result comes too late for the browser |
| `get`, `getHeader`; the properties `locals`, `statusCode`, `statusMessage`, `headersSent` | None |
| An argument of a function of the project | The function is resolved, and its parameter is read under this same rule. One level: a function that passes the response on is unread |
| An argument of a package function | Only in a function that runs before the handler ([limit](#what-could-be-hidden)). In the handler it is unread |

**2. Other ways to the response.** Each of these makes the type `unknown`: a member or a pattern that takes `res` from
an object, as in `req.res`; `arguments`; `this` in a function that is no method. The request object is read in the same
way: named members other than `res`, an object pattern, or an argument of a resolved function whose parameter is read
too. An argument of a package function is allowed.

**3. The functions that run before the handler.** Each of them is read under points 1 and 2. A registration counts as
one that runs before unless the code shows that it does not:

| Registration | Counts, except when |
| --- | --- |
| Every `use` and `param`, and every route of the same method or `all`, on any application or router in the scanned files; the earlier stages of the route itself | It is on the same receiver as the route **and** stands after it in the same function, or has a literal path that cannot match. Two paths cannot match when a plain segment differs. For a path with a pattern, only the plain text before the pattern is compared, less one character |

The function in such a registration has one of these forms. **Every other form gives `unknown`:**

| Accepted form | What is read |
| --- | --- |
| A function, or a name or member that resolves to one, a method of an instance included | Its body. With four parameters it is an error handler, and the response is the third |
| A call of a function of the project: `requireUser()`, `kind('text/html')`, `asyncHandler(show)` | Every value that it returns must have an accepted form. Its parameters stand for the arguments. When a wrapper calls the handler that it got, `run(req, res)`, that argument is read as a function of this table |
| A list of accepted forms; a router, also from another file | Each item; the registrations on the router count by themselves |
| A function of a package, or a call of one: `helmet()`, `i18n.init` | **Not read: the stated limit.** A function of the project that it gets directly as an argument is read |

**4. The application object.** The table above is complete only when no registration is missed. So the uses of an
application or router are closed too: its declaration, import or export; the object of a named member other than
`response`; an argument of `use`; an argument, or a member of an options object, of a package function; an argument of a
function of the project whose parameter the reader already follows as that application. An alias, `app['use'](...)`,
`app(req, res)`, `app.response` or any other use gives `unknown`.

**5. What must be known first.** The route is known, its framework is Express or the Next.js Pages Router, and the
output is one of the calls that were read. For a function without a known route (`function_origin_unread`), an unknown
framework (`framework_unknown`, for example a Nest controller) and every other framework, Fastify included, the type
is `unknown`: the reader does not read what runs before those handlers in the form of this rule. The Pages Router has
no registrations; there the wrappers around the default export are read.

**6. The saved value**, when everything was read:

| Literal types that the read uses set | Saved `content_type` |
| --- | --- |
| None | `application/json`, the default of the call |
| One media type | That type in lower case, without parameters |
| `type('json')`, `type('html')`, the same with `contentType` | `application/json`, `text/html`. Any other short word: `unknown` |
| A header value without `/`, such as `setHeader('Content-Type', 'json')`; a value that is no literal; two different types | `unknown` |

**The work is bounded.** The chain before a route is the same for all its records, so it is read once for each route,
and a function once for each pair of parameters. Factories and wrappers are followed at most eight steps. At the
bound the type is `unknown`.

### The texts

| Record | Text |
| --- | --- |
| Rule holds: title | "A JSON response is not an XSS output" |
| Rule holds: reason and summary | "This response is sent as JSON data, not as a page, so a browser does not run markup in it. This does not show that the data is safe to display: a page or script that writes it as HTML, in this project or outside it, can still be vulnerable, and the scanner does not find every such output. An output that the scanner found has its own record, and XSS is decided there. Also not assessed: a content type that a package or a server in front of the handler sets, and other claims about this response, such as data exposure." |
| Rule holds: protection | "Output protection is decided at the page or script that displays this data, not at this response." |
| Rule holds: advice | The existing text for a Not applicable record, "No remediation for this claim" |
| Rule does not hold: title | "Content type of a JSON response needs review" |
| A type *T* was read: reason and summary | "The code sets the content type *T* for a response that it sends as JSON. If a browser receives this response as a page, a value in it can run as markup." |
| `unknown`: reason and summary | "The scanner did not establish the content type of this JSON response. If a browser receives it as a page, a value in it can run as markup." |
| Rule does not hold: protection | "No protection is established." |
| Rule does not hold: advice | One action before the existing ones: "Send this response with a JSON content type, and set no other type for it in the handler or in a function that runs before it." |

The reason is one constant for linked and unlinked records and is true for both. The text for *T* is true for the
Pages Router too, where `res.json` replaces the type: it says what the code sets, not what the browser gets. A record
without XSS facts, which no reader of this build writes, keeps today's reason.

### What could be hidden

| Case | Result, and where it was checked |
| --- | --- |
| **(a) A browser renders the response as a page.** `send(string)`, `send(JSON.stringify(...))`, a hand-written callback wrapper | Not this kind. They are `xss_candidate` records and the rule cannot reach them |
| **(a)** JSON with an HTML, SVG, variable or conditional type, set anywhere in code that the reader reads | Stays in Review, through the reader correction |
| **(a)** A type set by a package function that runs before the handler or gets the request in it, by a callback in the options of a package, by a change of Node's own response class, or by a server in front | **Limit 1.** Not read. The reason names packages and servers. [OQ-2](#10-open-questions) |
| **(a)** `res.jsonp(...)` | No record today and none after. Unchanged |
| **(b) An output of the repository renders the data and the link exists** | The `xss_candidate` of the browser output carries the claim, the origin and `related_entries`. In the baseline this is so for two of the 135: `routes/authenticatedUsers.ts:14` and `routes/trackOrder.ts:24`. Their three browser outputs are Confirmed and do not change |
| **(c) The link was missed, but the reader knows the request in the client** | The browser output has its own record, which does not depend on the server record. `juice-shop` has 21 client XSS records: 8 Confirmed and 13 in Review because no producing route was matched. `vuln-nextjs` has one, Confirmed |
| **(c) A client of the same repository gets the data in a way the reader does not follow** | **Limit 2.** No browser record exists, today or after. The table below lists the forms. [OQ-3](#10-open-questions) |

**Limit 2 in detail.** One small repository for each form, with the server route in it, scanned offline at `fb85dfe7b`:

| Client code that writes the field as HTML | Browser record |
| --- | --- |
| `fetch` with `then` or `await`, `axios.get`, a small `async` wrapper around `fetch` | Yes |
| `XMLHttpRequest`; a wrapper around it | None |
| jQuery `$.getJSON`, `$.get`, `$.ajax({ success })` | None |
| `useSWR('/api/two', get)` with `dangerouslySetInnerHTML` | None |
| `getServerSideProps` or a server component that fetches the project's own API | None |

For these forms the server row is the only trace in the report. It never named the output or said that one exists, so
no XSS finding is lost. What is lost is a row in Review that told a person to look for a client. The reason keeps that
warning in the record, but Not applicable rows are hidden in HTML until the reader selects them. Narrowing the rule
cannot help, because the scanner does not know that the output exists. Reading these requests is the real repair, and
separate work.

An earlier contract allowed the *removal* of a record only when the response type cannot render HTML
([invariants and D-3c](../../scan/accuracy-false-positive-noise.md#3-invariants)). This rule follows it: it needs an
established JSON type, and it removes nothing.

### The records of the baseline

**129 records become Not applicable and 6 stay in Review.** Measured on 2026-12-28 with a throwaway build of the whole
rule above, offline, on both samples. All 828 record ids were equal and in the same order. The 129 were the only
records with another status, and no other record differed in any use field.

| Sample | Records | Not applicable | Stay in Review |
| --- | ---: | ---: | --- |
| vuln-nextjs | 110 | **All 110**, on 110 lines. In 12 files the response also goes to a helper of the project (`problem`, `person`). The wrapper `endpoint` in `lib/http.cjs` is read | 0 |
| juice-shop | 25 | **19:** `routes/2fa.ts:47`, `routes/authenticatedUsers.ts:14`, `routes/b2bOrder.ts:24` and `:36`, `routes/coupon.ts:26`, `routes/currentUser.ts:55`, `routes/dataExport.ts:108`, `routes/delivery.ts:43`, `routes/orderHistory.ts:18`, `routes/payment.ts:61`, `routes/restoreProgress.ts:33`, `:54` and `:75`, `routes/trackOrder.ts:24`, `routes/vulnCodeFixes.ts:67`, `routes/vulnCodeSnippet.ts:46` and `:49`, `routes/wallet.ts:14` and `:28` | **6:** `routes/login.ts:38`, `routes/vulnCodeSnippet.ts:76` and `:111`, `routes/vulnCodeFixes.ts:89` and `:95`, whose handlers call `res.__(...)`, a method that a translation package adds; `data/static/codefixes/dbSchemaChallenge_1.ts:15`, a function without a known route |
| **Total** | **135** | **129** | **6** |

The other six samples have no record of this kind. The rule was then run on two applications that nobody used to
design it: 5 records in `vulnerable-typescript-app` and 3 in `vuln-demo-app`. All 8 became Not applicable, and their
source shows no use that sets a type. In `vulnerable-node` every record of the kind stayed in Review.

## 1. Required reading

1. This contract, then [the shared design](implementation-plan.md#not-applicable-by-a-scanner-rule) and
   [the checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable) of the plan, and
   [02](02-fixed-outbound-destination.md) as merged.
2. [How a status is decided](../../../architecture/decisions.md): the steps, records that are not sent, what must not
   break. [The two readers](../../../architecture/saved-results.md#the-two-readers).
3. Standards: [design principles](../../../standards/design-principles.md),
   [scan design](../../../standards/scan-design.md), [general detection](../../../standards/general-detection.md),
   [analyzers](../../../standards/analyzers.md), [code structure](../../../standards/code-structure.md),
   [testing](../../../standards/testing.md), [agent execution](../../../standards/agent-execution.md),
   [PR process](../../../standards/pr-process.md) and [docs hygiene](../../../standards/docs-hygiene.md). Check the
   [index](../../../standards/index.yaml) against section 3.
4. In `langjs`: `xss_data.go`, `xss_response.go`, `middleware_context.go`, `guard_order.go`, `helper_resolution.go`,
   `transparent_wrappers.go`, `next_handlers.go`, and `functionsOf`, `resolveRefs` and `returnedValues`.

### What this slice needs from 02

02 is built first and owns the shared part of a Not applicable result that a scanner rule gives: the general form in
`scan/internal/analysis/claim_applicability.go`, the acceptance of a rule as a basis (`RuledOut`) in both readers, the
branch in `sendGate` and `assess` that settles a record without writing `finding_status`, and the tests of all that.

This slice adds to it: the function `JSONResponseOnly` with its texts, its call in each of those places, the same
check in the Agent, and the two fields that the Agent does not decode today (`content_type` and `entry_kind` of the
XSS facts). It keeps 02's tests unchanged. If the owner drops or defers 02, this slice takes over the shared part, and
the plan and this section are corrected first.

## 2. Invariants

1. A record is Not applicable only when its content type is established as JSON. Doubt stays in Review.
2. No `xss_candidate` changes in any field. The list of producers for cross-tier links stays as it is.
3. No record is added or lost, and no record id changes.
4. No Vulnerable, Exposed, Poor practice or Protected status changes, and no request to the model changes.
5. The shared rule gives the same result when only the language differs.
6. No saved field, status or version is added. The **meaning** of one field changes ([D-6](#4-decisions)).
7. No `finding_status` is written for a record that was never assessed.

## 3. Scope

| Path | Change | Reason |
| --- | --- | --- |
| `scan/internal/langjs/response_type.go` | New | Points 1, 2, 5 and 6 of the reader: the uses of the response |
| `scan/internal/langjs/response_chain.go` | New | Points 3 and 4: what runs before the handler |
| `scan/internal/langjs/xss_data.go` | Modified | Save the established type |
| `scan/internal/analysis/claim_applicability.go` | Modified | `JSONResponseOnly`, the single owner of the rule, and the reasons |
| `scan/internal/analysis/saved.go` | Modified | The scanner's reader accepts the rule as a basis |
| `scan/internal/judge/schedule.go`, `client.go` | Modified | `sendGate` and `assess` settle the record; the other reason for the rest |
| `scan/internal/report/xss_findings.go`, `guidance.go` | Modified | Status, texts and advice |
| `agent/internal/codescan/wire_protection.go`, `wire_indices.go` | Modified | The Agent's reader proves the same basis from the saved facts |
| `scan/internal/langjs/response_type_test.go`, `scan/internal/report/json_response_test.go`, `agent/internal/codescan/json_response_test.go` | New | [Tests](#7-test-strategy) |
| The test file of 02 for `claim_applicability.go`; `scan/internal/judge/xss_components_test.go` | Modified, additions only | [Tests](#7-test-strategy) |
| `scan/cli/testdata/architecture-baseline.json`, `scan/internal/judge/outbound_components_test.go`, `scan/internal/langjs/testdata/module_lookup_stage.json` | Modified, **with the owner's approval** | They hold today's result ([list](#existing-tests-that-hold-the-old-result)) |
| `docs/scan/interpreting-results.md`, `docs/scan/analysis/xss.md`, `docs/scan/detection-capabilities/cross-site-scripting.md`, `.zazz/architecture/decisions.md` | Modified | The JSON case beside the stored-document case, with both limits. The XSS guide says that `res.json` is always a negative, which is wrong when a type is set |
| `docs/scan/findings-schema.md` | Modified | The page does not mention `content_type` today. Add its meaning for this kind ([D-6](#4-decisions)) |
| This contract and the two indexes | Modified | Evidence and state |

Estimate: 27 counted files: 11 code, 5 test, 3 that hold the old result, 5 documentation pages, and 3 for the contract
and the indexes. The reader is about 800 lines in the throwaway build.

**Out of scope.** A new XSS claim for JSON that is sent as HTML ([OQ-4](#10-open-questions)). Reading more requests in
clients (limit 2). Better links between client and server. `res.jsonp`. The content type of an `xss_candidate`, which
can still say `html`. Reading what runs before a Fastify, Hapi or Nest handler. Grouping. The published samples.

## 4. Decisions

**D-1 · Not applicable, and not one of the alternatives.**

| Alternative | Why not |
| --- | --- |
| Do not record it at all | What route handlers and Python do today. But it removes 129 rows from the JSON report and changes the totals. It would also hide the reason from someone who asks why the line is not a finding. It can follow later |
| Leave it in Review | Review asks a person to settle something. Here the scanner has the answer |
| Not applicable | Honest: XSS does not apply to this operation. Every view already has the status |

**D-2 · Both readers prove the rule; no assessment word is written.** Writing `finding_status` into an assessment that
never ran would claim an assessment, and both readers would then accept a report without the proof. So the status
comes from the saved facts, offline and judged, and both readers prove it (
[the shared design](implementation-plan.md#not-applicable-by-a-scanner-rule)). An Agent of an older build refuses a report with
such a record, so the scanner and the Agent must ship together.

**D-3 · Accept known uses; do not list dangerous ones.** A list of ways to set a header grows with each review
([nothing fragile](../../../standards/design-principles.md#4-nothing-fragile)). The first draft kept to this in the
handler, but not in the functions before it, and it depended on the order. The same closed rule now covers the response,
the request, the functions before the handler and the application object. An unknown use costs one Review row. The five
`res.__` rows are that cost. Naming the method `__` would be a rule for one package.

**D-4 · A linked record follows the same rule.** The operation of the server record is the response, and that is JSON
whether or not an output renders its data. The rendering output is another operation. `linkCrossTierXSS` gives it its
own record, its own claim and the origin of the value, and it reads the list of producers, not the server record.
Excluding the two linked records would keep a second row for a problem that is already Confirmed at the output. The
reason says that XSS is decided there.

**D-5 · Language-specific code.** Shared code gets no conditional on a language. The list of response methods and the
two frameworks of point 5 stay in `langjs`, because they describe how JavaScript frameworks send a response. The
framework is asked only to know **whether the chain was read**. A missing name leaves the record in Review and never
settles it. A reader of another language that records this kind later gives the same three facts and gets the same
status.

**D-6 · The meaning of the saved `content_type` changes.** For the kind `xss_data_candidate` it is a constant today.
After this slice it is the type that the reader established, or `unknown`.

- **Values:** `application/json`, another literal media type, `text/html` as the one spelling for HTML, or `unknown`.
- **Old reports.** The schema already allows any string, and
  [saved records](../../../standards/scan-design.md#saved-records-are-contracts) may change with the build. An old report has
  the constant and looks the same as an established type. That is harmless: no reader gives a status, so an old record
  stays in Review as it was saved. Both readers still accept it.
- **No version is raised.** The presentation version guards what a reader would misread. No reader changes a saved
  status from this field, and no view shows the field as a fact about an old report. An older Agent refuses a new
  Not applicable record by itself (D-2).

**The five questions of the
[design principles](../../../standards/design-principles.md#before-you-build-five-questions).**

1. *Pattern:* a source value leaves the server as data with a type that a browser does not render.
2. *Rule:* `JSONResponseOnly`. Three cases: a request value in `json`, a storage row in `json`, an object in `send`.
3. *Every language:* yes, the facts are common. Only JavaScript records the kind, so only its reader is corrected.
4. *Simplest version:* the shared rule without the reader correction. It would call real XSS Not applicable. The next
   simplest, a rule for the handler alone, settles a page whose type one line of middleware sets.
5. *How it fails:* an unknown form stays in Review and a person sees it. A type set in a package is not seen, and the
   reason says so in the record.

## 5. Agent implementation rules

- Follow [authorization and delivery](../../../standards/agent-execution.md#authorization-and-delivery) and
  [delegated agents](../../../standards/agent-execution.md#delegated-agents). One implementer is enough. The reviewer and the
  agent that fixes findings are each a different agent from the author. Every agent has an explicit, visible model.
- Commit and push to the feature branch only. A person merges. Run commands from the repository root.
- The implementer makes no paid model call. The lead runs the judged
  [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable) of the plan for this slice with `gemini-decision-1`. Open no answer key or detection guide of a sample.
- Helper names and file layout may differ. The rule, texts, invariants and scope may not, without the owner.
- **Stop and ask the owner** when:
  - the moved records are not exactly the [129 listed](#the-records-of-the-baseline). One more is as serious as one
    less: a `res.__` record that moves means that the check on the uses does not work;
  - an `xss_candidate` or any other record changes, or a file outside section 3 is needed;
  - a test or golden file outside [the list](#existing-tests-that-hold-the-old-result) needs another expected value;
  - the same test fails three times.
- **Stop rule for the approach.** The reviews of this contract have already found two rounds of wrongly settled forms.
  When a review of the build finds one more **class** of response that is settled wrongly, the slice stops. The form
  is not repaired by itself. The lead goes back to the owner with another approach or with the proposal to drop the
  slice. An unlisted form that stays in Review is not such a finding.

## 6. Acceptance criteria

- **AC1 · Shared rule.** `JSONResponseOnly` is true only for the combination in [the rule](#the-rule). It is false for
  each single fact changed: kind, entry kind, output context, `text/html`, `text/plain`, `image/svg+xml`, `unknown`,
  an empty type and missing XSS facts. The language of the file name does not matter. Verified by
  `TestJSONResponseRule`.
- **AC2 · The reader saves the established type.** Each fixture of [section 7](#7-test-strategy) gives the listed type
  and status. Verified by `TestResponseTypeEstablished`, `TestResponseTypeHandler` and `TestResponseTypeBefore`.
- **AC3 · Same status in every path.** With a judge, without one, and with `--skip-family xss`, a covered record is
  Not applicable with record type `analysis`, no request is sent, and its `finding_status` is empty. A record that is
  not covered is `needs_review`. Verified by `TestJSONResponseJudged`.
- **AC4 · Both readers agree.** Offline and judged, each accepts a covered record as Not applicable, and refuses the
  same record when its `content_type` is `text/html` or `unknown`. Each accepts a saved report of the old build, whose
  records keep `needs_review`. Verified by `TestJSONResponseSaved` in both modules.
- **AC5 · Views.** SARIF gives `notApplicable` with level `none`. HTML shows the record only under **Show Not
  applicable results**. A covered record has the advice "No remediation for this claim" and no repair strategy. The
  texts are those of [the table](#the-texts). The counts move from Review to Not applicable. Verified by
  `TestJSONResponseViews`.
- **AC6 · The linked output is untouched.** In a repository where a browser output renders the JSON field, the browser
  record is equal, field by field, before and after, and the server record is Not applicable with the reason that names
  the record of the output. Verified by `TestJSONResponseLinked`.
- **AC7 · Baseline.** The [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable) passes. The moved
  records are exactly the [129 listed](#the-records-of-the-baseline), and the 6 that stay have the cause that is
  listed there.
- **AC8 · Clean.** `go test ./...`, `go vet ./...`, the format check of the
  [contributor guide](../../../../docs/contributing.md#verification) and `doc-check` pass. `git diff stage...HEAD --stat` lists
  only files of section 3. Only the approved existing expectations changed.
- **AC9 · Bounded.** A project with 1,000 routes behind 50 middleware functions reads each middleware function at most
  once for each route, and `TestManyFunctions` keeps its time limit. Verified by a count of read functions in
  `TestResponseTypeBounded`.

## 7. Test strategy

The fixtures are written for these tests, with names that no sample uses. Each table is one table-driven test in
`langjs` that also asks for the status. **Each Review fixture MUST fail on a build that has the shared rule and saves
`application/json` as today.** That run is the red proof, and the run log keeps it.

**`TestResponseTypeEstablished`: Not applicable.** All give `application/json`, except where a type is named.

| Form |
| --- |
| `reply.json({ note: q.query.note })` with other parameter names; `reply.status(201).send({ note })`; a stored row in `json` |
| `type('application/problem+json').status(400).json(...)`: `application/problem+json` |
| `setHeader('X-Trace', id)` or `cookie(...)`, then `json`; `jsonp` on one path and `json` on the other |
| `fail(reply, 400)`, where `fail` only calls `status().json()`, then `json`; the output inside a `then` callback, beside a helper that is declared in the factory around the handler |
| Middleware that sets another header with `append` or `setHeader`; middleware that gives the response to a package function; `helmet()` |
| A project wrapper that only calls its handler, `(fn) => (q, r, next) => Promise.resolve(fn(q, r, next)).catch(next)`; a Pages Router wrapper with a method check |
| A router in another file, mounted behind clean middleware; an `app.use` of HTML after the route in the same function; an `app.use` of HTML at a path that cannot match |

**`TestResponseTypeHandler`: Review.** *T* is the saved type.

| # | Form in the handler | *T* |
| --- | --- | --- |
| H1 | `type('html').json(...)`; `setHeader('Content-Type', 'text/html')`, then `send({...})` | `text/html` |
| H2 | `header('content-type', 'image/svg+xml')`, then `json` | `image/svg+xml` |
| H3 | `cookie('k', '1').type('html'); json(...)`; `clearCookie('k').set('Content-Type', 'text/html')` | `text/html` |
| H4 | `const r = reply.status(200); r.type('html')`; `const out = reply`; `ready(reply).type('html')`, where `ready` returns the response | `unknown` |
| H5 | `status(200).append('Content-Type', 'text/html')`; `status(200).set({...})`; `set({...})`; `append`; `reply['setHeader']`; `format({ html: ... })` | `unknown` |
| H6 | `type('html')`, then `type('json')` behind `&&`, `? :`, `if`, `switch`, in a `try`, in a loop and in a callback | `unknown` |
| H7 | `type('html')` in one `case`; in a branch that returns; in a callback; in an inner function | `text/html` |
| H8 | The output in a callback of a query, in `setImmediate` or in `then`, and `type('html')` after it in the source | `text/html` |
| H9 | `ask.res.type('html')`; `const { res: out } = ask`; `mark(ask)`, where `mark` uses `q.res`; `arguments[1].type('html')` | `unknown` |
| H10 | `Reflect.apply(reply.type, reply, ['html'])`; `Object.assign(reply, { json: ... })`; `reply.json = ...` | `unknown` |
| H11 | A helper that sets `text/html` | `text/html` |
| H12 | A helper that passes the response on; an unresolved function; a package function that gets the response | `unknown` |
| H13 | A type from a request value; `setHeader('Content-Type', 'json')`; `type('svg')` | `unknown` |

**`TestResponseTypeBefore`: Review.** The handler is `reply.json({ memo: ask.query.memo })`.

| # | What runs before it | *T* |
| --- | --- | --- |
| B1 | An `app.use` function, a stage of the route, `route('/a').all(...)`, a `use` on the router, one imported by name, a method of an instance, or one in a list, that sets `text/html` | `text/html` |
| B2 | The same through `set({...})`, `append`, an alias, or a response passed to an unread function | `unknown` |
| B3 | A factory that gets the type: `kind('text/html')`, `asPage('html')`, `make({ type: 'text/html' })` | `unknown` |
| B4 | `app.param('id', ...)`; an earlier route of the same or a matching path that sets `text/html` and calls `next()` | `text/html` |
| B5 | `reply.json = ...` in middleware; `app.response.json = ...`; `express.response.json = ...` | `unknown` |
| B6 | An `app.use` in the file that mounts the router of the route; a `use` on another router that falls through; a function that is declared after the route and called before it; a loop over a list of functions | `text/html` |
| B7 | `app['use'](...)`, `const web = app; web.use(...)`, `setup(app)` in this and in another file, `app.use(...list)`, `list.forEach((f) => app.use(f))` | `unknown` |
| B8 | A server of the project that sets the type and calls `app(q, r)` | `unknown` |
| B9 | Middleware that gives a package a function which sets the type on `this` | `unknown` |
| B10 | A wrapper around the handler that sets `text/html`, in Express and in the Pages Router | `text/html` |
| B11 | Fastify, with and without `type('text/html')`, and with a `preHandler` hook; a Nest controller with `@Header('Content-Type', 'text/html')`; a function without a known route | `unknown` |

B11 stays in Review also when the response is plain JSON. That is the cost of point 5, and no baseline record but one
has it.

**Must stay as they are:** `jsonp` alone (no record); `send(JSON.stringify(x))`, `send(cb + '(' + ... + ')')`,
`send(variable)` and `writeHead` then `end(string)` (an `xss_candidate`); `new Response(..., text/html)` (a finding).

| Other test | Proves |
| --- | --- |
| `TestJSONResponseRule`, a table in `analysis` | AC1 |
| `TestJSONResponseJudged`, with a stub provider: no request, the reason text, no "some assessments are incomplete" caused by a covered record | AC3 |
| `TestJSONResponseSaved`, one table for each reader with the same cases | AC4 |
| `TestJSONResponseViews`: one finding through HTML, SARIF and text | AC5 |
| `TestJSONResponseLinked`: server route and client file, linked; not linked but known; an `XMLHttpRequest` client, where the test asserts that no browser record exists and that the reason warns of it | AC6, limit 2 |

**Reused.** `TestXSSDataOnlyNotAssessed` still proves that nothing is sent. The schedule tests use records without XSS
facts, so the rule does not cover them, and their saved outputs stay because such a record keeps today's reason. The
producer and link tests in `xss_cross_tier_test.go` and `xss_fetch_test.go` stay unchanged.

### Existing tests that hold the old result

The tests of `scan`, `agent` and `internal` were run with the throwaway build, texts and both readers included. These
three hold today's status or text and fail:

| Test | Holds the result in | What changes, and why |
| --- | --- | --- |
| `TestArchitectureBaseline` | `scan/cli/testdata/architecture-baseline.json` | The hash of the report and of the SARIF for 10 fixtures: `deserialization/js`, `deserialization/ts`, `javascript/xss-fetch` and 7 under `pollution/`. They hold 52 uses of the kind. Title, summary and most statuses change; the uses, their ids and their request digests do not |
| `TestOutboundComponentEvidenceParity`, case `javascript/xss-fetch` | A hash in `scan/internal/judge/outbound_components_test.go` | The same, for one report |
| `TestModuleLookupOffEqualsStage` | `scan/internal/langjs/testdata/module_lookup_stage.json` | 33 of 142 cases: the status of the data record in each |

Every other test keeps its expectation. `TestManyFunctions` has a time limit. It failed in the full run on a machine
under heavy load, as in the review, and passed alone. The implementer runs it alone, before and after (AC9).

02 changes none of these files. Its only changed test is
[in `scan/cli/outbound_test.go`](02-fixed-outbound-destination.md#the-existing-test-that-holds-the-old-result). The
[testing standard](../../../standards/testing.md#protect-existing-tests-during-a-repair) asks for the owner's approval
of each such edit and, for an expectation that is wrong, for a separate draft PR. The owner decides which
([OQ-5](#10-open-questions)). The PR explains each golden difference.

**One effect to expect.** The scheduler counts an unsettled observation as an incomplete run. A covered record is
settled at the gate, so it no longer causes that warning. In the run manifest its skip reason changes from
`observation_only` to `evidence_gate`. Both words exist in both readers.

## 8. Execution sequence

**Phase 1 · The reader.** *The saved type becomes a fact before anything depends on it.* Verify that 02 is merged.
Scan the eight samples offline with the base binary. Write the three `langjs` tables and show them red. Build the
reader correction only, scan again and compare the saved types with [the list](#the-records-of-the-baseline): 129 JSON
and 6 `unknown`. A difference stops the slice.

**Phase 2 · The rule.** *Now the saved type is a fact.* Add `JSONResponseOnly` to the shared part of 02, the texts and
both readers, each with its test first. Run `go test ./scan/... ./agent/... ./internal/...`. Change the approved
expectations.

```go
// JSONResponseOnly identifies a server response that is established as JSON data.
// A browser does not render it as a page, so XSS is decided at the output that does.
func JSONResponseOnly(u CandidateUse) bool {
	x := u.XSS
	return u.Kind == "xss_data_candidate" && x != nil && x.EntryKind == "server" &&
		x.OutputContext == "api_json" && jsonMediaType(x.ContentType)
}
```

```go
// jsonResponseType is the content type of a JSON output: the one the reader
// established, or "unknown" when any use of the response was not read.
func (f *flow) jsonResponseType(call *sitter.Node) string
```

**Phase 3 · Documentation and the checkpoint.** *The rule is public behavior.* Update the five pages. Run the
checkpoint. Scan at least two applications that are no baseline sample, before and after, and read every moved record.

**How a person reads the moved lines.** The lead writes one list, grouped by sample, then by call form
(`status(200).json`, `json`, `send({...})`), then by the shape of the value. The 135 have about 40 shapes in
`vuln-nextjs` and 23 in `juice-shop`; the largest are `{ user: session }` and `{ account }` with 13 lines each. Each
group shows its lines, and each line shows the uses of the response in its handler. The reader answers one question
for a group: is this response sent as JSON? Three lines are read alone: the two linked ones and
`routes/dataExport.ts:108`, the only `send({...})`. One wrong line stops the slice.

## 9. Definition of done

- [ ] 02 is merged. Open questions answered by the owner and logged; standards index checked against section 3.
- [ ] AC1 to AC9 pass, each with its evidence in the run log and the PR.
- [ ] The list of moved records is read by the owner or an evaluator who did not build the rule.
- [ ] A fresh agent that did not write the change has tried to settle a response that a browser renders, and failed.
- [ ] An independent reviewer returned no open finding; another agent fixed what was found.
- [ ] The draft PR links this contract. Nothing is merged by an agent.

## 10. Open questions

All are for the owner. The answers are recorded in
[the plan's decisions](implementation-plan.md#decisions-for-the-owner).

- **OQ-1 · Is this slice built?** Recommendation: if the owner chooses this route, once 02 has merged. It adds no verdict and
  removes 129 rows that are noise but not wrong. Its risk is one-sided: an error shows a real reflected XSS as Not
  applicable. The reader is about 800 lines and needs an adversarial review loop of its own. The shared rule must not
  land without the reader correction. **A smaller slice is possible:** without points 3 and 4 of the reader, Express
  joins the frameworks of point 5 that give `unknown`. Then the 110 records of `vuln-nextjs` move and all 25 of
  `juice-shop` stay. It drops the part with the most open forms for 19 records.
- **OQ-2 · Is limit 1 acceptable: a type that a package or a proxy sets before the handler is not read?**
  Recommendation: yes, because the reason names it. The strict alternative leaves nearly every Express record in
  Review, since most applications use such packages.
- **OQ-3 · Is limit 2 acceptable: for a client that the reader does not follow, the only row leaves Review?**
  Recommendation: yes, because the operation itself is no XSS output and the reason warns of such a client. The
  alternative is to read `XMLHttpRequest`, jQuery and server-side requests first, and to build this slice after that.
- **OQ-4 · Should JSON that is sent as HTML become an XSS claim?** It is a real weakness, and today it is a Review
  record with a wrong text. Recommendation: later, as its own change. This slice only keeps it in Review and corrects
  the text. Beside it is a miss of today: `NextResponse.json(x, { headers: { 'Content-Type': 'text/html' } })` and
  `Response.json` with that option give no record at all. Both belong in one issue. No sample has the case.
- **OQ-5 · May the [three listed files](#existing-tests-that-hold-the-old-result) change, and in which PR?**
  Recommendation: yes, in the same PR, because the behavior and its expectation cannot merge apart. The other choice
  is the separate draft PR that the testing standard describes for a repair. Then neither PR is green alone.

## 11. Run log

Use section 03 of the shared run log. Record the answers to section 10, the list from phase 1, red and green test runs,
the checkpoint, deviations and review findings.

## 12. Implementation prompt

```text
Implement .zazz/specifications/initiatives/scan-review-finding-reduction/03-json-response.md on branch
review-reduction-03-json-response, from the current stage, in the assigned worktree. Contract 02 must be merged into
that stage; if it is not, stop. Read AGENTS.md, .zazz/standards/design-principles.md,
.zazz/standards/agent-execution.md, the contract and section 03 of its run log first. Do not start while an open
question has no answer from the owner. Correct the reader first and compare the 135 records with the list of the
contract before you add the rule. Never add the rule without the reader correction. Accept only the uses and forms that
the contract lists; everything else is unknown. Change no existing test beyond the approved list. Make no paid model
call (the lead runs the judged checkpoint of the plan for this slice with gemini-decision-1) and open no answer key. Stop on any condition of section 5, the stop rule for the approach included. Then have a
fresh agent, with an explicit model, verify each acceptance criterion by running its test; it changes no code. Finish
with a draft PR against stage that gives the evidence for AC1 to AC9. Do not merge.
```

## 13. Implementation and review change log

| Date | Event | Findings and consequence |
| --- | --- | --- |
| 2026-12-28 | Independent review of this contract, model opus | 4 blocking, 7 should fix, 5 minor. The review of the plan, also opus, added the golden file, the prerequisite, the stop rule and the file count |
| 2026-12-28 | Correction by a third agent, model opus, with a throwaway build | See below |

What the correction changed:

- **The reader rule** no longer depends on the order and reads chains to their end. The first draft would have settled
  seven groups of handlers that Express sends as `text/html`.
- **The functions before the handler** are read under the same closed rule. The correction added what the review did
  not have: the uses of the application object, `this` in a function, and registrations in other files. The throwaway
  build had settled an alias of the application, `app['use']`, a setup function and a listener on `this` until those
  were closed.
- **The texts** say that a client inside the project can still be vulnerable. Protection text and advice are given. The
  list of clients that the reader does not follow is in the contract, as a limit for the owner.
- **The records** are an exact list, 129 and 6, not an estimate of 130. The sixth is the function without a known route.
  The stop condition is any difference.
- **The existing tests** that change are named. The first draft said that none would.
- **Fastify, unknown frameworks and functions without a route** are decided: `unknown`. The text for the Pages Router
  is true.
- **The saved field** `content_type` is declared as a changed meaning, with one spelling for HTML.
- **02 is the prerequisite** and owns the shared part.
- **D-4 stays**, against the plan's table of cases that must not be settled, which named linked JSON data: the review
  confirmed that the linked output keeps its own record.

**2026-12-28.** Aligned with the reworked plan: release timing removed, plan references updated (routine edit, Sonnet).

**2026-12-28.** Section 7 no longer says that 02 changes two of the listed files (pass 2 of PR 901, Opus).

**2026-12-28.** The prerequisite names the fresh review of the corrected proof, as the plan does (pass 3 of PR 901, Opus).
