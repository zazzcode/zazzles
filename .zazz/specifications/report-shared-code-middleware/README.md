# Shared code in Code Scan results and reports

After step 05, [issue 350](350-result-columns.md) governs result labels, counts, repair ordering and
SARIF. Earlier examples describe their original captures. The checkpoint uses the build of 350 C.
[Issue 352 PR 3](352-current-reports-only.md#pr-3--listed-specified-later) supplies the later sample build.

## Why we need this

**Show a shared problem once. From any route, show how that problem affects this caller.**

### DVWA · One shared PHP helper serves 25 routes

Suppose you open `/about.php` in the [DVWA PHP sample](../../../docs/samples/dvwa/README.md).
The report points to `dvwaHtmlEcho()`, a helper that renders pages. Is the problem
specific to the About page? The [saved scan](../../../scan/testdata/saved-reports/dvwa/findings.json.gz)
contains **83 records from 25 routes** at the same line in `dvwa/includes/dvwaPage.inc.php:388`.
Only one of those records belongs to `/about.php`.

In the proposed report, follow the link from `/about.php` to its evidence on one
`dvwaHtmlEcho()` card. From there, see all 25 routes, compare the values each page
supplies and return to the About page. The repair Agent gets the same caller list
and can check each route separately.

### OWASP Juice Shop · 42 routes share one webhook function

In [OWASP Juice Shop](../../../docs/samples/juice-shop/README.md), **42 routes call
the same `notify()` function**, directly or through other code. Code Scan flags two
potential vulnerabilities in that shared function. Both carry the status **Review**.
The [saved scan](../../../scan/testdata/saved-reports/juice-shop/findings.json) leaves two questions open.

- At `lib/webhook.ts:18`, is the destination of the outbound request appropriate?
- At `lib/webhook.ts:40`, could logging the webhook URL expose a credential?

The scan records 70 uses at the first line and 42 at the second. One card for `notify()`
shows both questions and lists the 42 routes once. The reader can check each caller's
evidence without treating 112 records as 112 separate vulnerabilities.

The counts in these two examples are those of the published captures. A fresh scan also has
function entries, so it gives 44 callers of `notify()` and 26 of `dvwaHtmlEcho()`.

### A gateway with three services · One hook, registered once

The NestJS development application is the development example for Node.js and TypeScript:
a gateway, three services and GraphQL. It is not a published sample. Its gateway hands one function, `publicScope`, to the server object.
That function removes the security headers and answers any origin with credentials. No route
calls it and no reader names its framework. Today its problems sit under one function entry,
as if they concerned one place.

With steps 06 and 07 the record of that function entry says: two problems inside a
registered function, handed to the server object, entries behind it not established. No
route's own line names that object, so the syntax ties no entry to it, and the report does
not invent a count. Read by hand, the hook runs for every route of the gateway.
Without step 08 the hook therefore gets no card and stands in the repair list after places
of the same outcome with a known count. Step 08 asks the model whether it runs,
and for which of the groups of entries listed in the request: groups by object and by folder,
built from saved facts. An answer of before the handler with the group of the routes in
the gateway's folder, at or above the floor, gives “N recorded routes in” the deepest folder that holds them, “(count from the model)”, a card, and a verification list. Its rank depends on evidenced impact. Without a chosen
group the count stays “not established”. Services such as a webhook client that several resolvers and routes use
are shared code cards in the same report.

### What changes for readers and the repair Agent

| Part | What changes | Where to review it |
| --- | --- | --- |
| A · Saved scan results and repair Agent | Record the enclosing function or method, its shared operations and their callers. Carry those relationships into a compact repair packet. | [Research](research-scan-data.md), [data contract](design.md#2-data-contract) and [packet](design.md#agent-packet) |
| B · Report for people | Explain each problem once. Show which problems belong to the route and which it shares. Keep the same membership in HTML, text and SARIF. | [Page design](design.md#4-the-report-for-people) and [other outputs](design.md#5-other-outputs) |

### What changes inside the scanner?

The current scan can record the same operation for many callers without preserving
which method contains it. **The scanner changes how it relates, saves and checks those
records. The rules that decide whether a problem exists stay the same.**

- **Record relationships.** Capture definition locations, setting scope and the lines that
  hand a function to other code, while the language adapter still has the source open.
- **Name no framework.** Go collects lines by the grammar of the language. Where a judgment
  is needed, the decision model gets a closed question ([rule 5](#rules-for-every-implementation)).
- **Build the result once.** Index recorded operations and callers, choose one place to
  explain each problem, and reuse that result across outputs. Validate the saved links
  independently in the scanner and the Agent.
- **Measure the cost.** Compare elapsed time, peak memory and output sizes before and
  after each change. Look for repeated work that can be removed.
- **Preserve existing findings.** With the same source and inputs, steps 01–07 preserve the
  existing findings, judgments and model requests. A new caller relationship or a change
  in the number of displayed problems does not mean a new finding. Step 08
  adds one new request and changes no finding or existing request. The detection steps 10b,
  11, 12 and 13 each add one request and findings of their own, and change no existing
  finding or request. Step 09 remains an outline for a separate decision.

### How well do we recognize shared code today?

**Keep the exact-location rule. Improve how the scanner identifies the enclosing
function and check which callers it records.** In [six of the seven saved test captures](research-scan-data.md#how-well-does-code-scan-recognize-shared-code-today)
the shared operations matched the recorded uses. That comparison cannot reveal a
caller the scanner missed. Today the scanner can also lose the connection between
two operations inside one function.

Tree-sitter supplies syntax and source positions. Code Scan supplies the route links.
The [fingerprint](design.md#how-the-scanner-recognizes-shared-code) identifies a place
in one revision. Two distinct recorded entries at that place establish sharing.
Copying the same code into a second file produces two places.

Before changing the scanner in [02](02-functions.md#7-test-strategy), trace callers
from small source examples independently of the scan. Compare them with the saved uses,
then check the enclosing definitions and [03's cards](03-shared-cards.md#7-test-strategy).
Record missed, unexpected and unresolved links separately. If an existing caller is
missing upstream, show the example and assess a separate change before expanding scope.

### What counts as shared code?

Start with the **operation**, the exact place in the source that a record describes.
For ordinary code, two distinct recorded entries reaching that operation make it shared.
An entry of any kind counts: a route, a resolver, a queue handler or a function that the
project never calls itself ([decision 12](#owner-decisions)).
When we know the **enclosing callable** (the function or method containing it), one card
holds the shared operations from that definition. Without a reliable name, keep one card
per shared operation. The [home rules](design.md#3-assigning-homes-and-counting-problems)
also handle included pages and settings.

For example, 20 routes reach an operation in `OrderService.calculateTotal()` and 10 of
those routes also reach an operation in `OrderService.sendReceipt()`. Show two cards with
20 and 10 callers respectively. Grouping by the service or a shared object would imply
that all 20 routes send receipts. A line reached by only one route stays with that route,
even if it is in the same method.

The same rule works for a utility function, a method on an object, a service method or
a callback. Current adapters cover JavaScript, TypeScript, Python and PHP. Go, Java,
Rust and Ruby are future design examples only. The [language design](design.md#shared-code-across-languages) explains how
adapters supply those facts and how future languages fit.

### Why settings and middleware appear in this plan

Both can affect several routes. The report needs to distinguish a setting's reach,
a callback's registration and a problem in the callback itself.

- **Settings.** Code Scan already reads application configuration. Four settings in a
  Symfony scan appear under `ANY /admin` because that route was available to carry
  the records. A project option from `framework.yaml` belongs with application settings.
  A directory listing enabled only at `/ftp` stays there. No new settings file is needed.
  Step 01 places the settings that are recorded today. A setting of a server library that no
  reader knows, such as the GraphQL options of the NestJS development application, is not recorded yet. That
  is new detection and belongs to [10 · Options of a call](10-call-options.md).
- **Middleware.** Suppose `GET /orders` and `GET /orders/:id` both name `requireLogin` in
  their registration. Show it on both routes and link to its definition. A problem recorded
  inside that function follows the same rule as other shared code: it is on a card when two or
  more entries reach the function, and else at the function's own entry, with its routes not
  established. A route without a function that its
  similar routes have shows that fact at the route. A registration alone creates no finding
  and cannot tell us whether the function ran.

### Why no adapter for each framework

The first version of this plan had one middleware adapter each for Flask, Django and Symfony,
beside the existing Express and Next.js readers. Each would have known its framework's
names. The next frameworks were easy to list, and that is the sign of a wrong approach:
recognizing things in frameworks that Zazzles has never seen is the point of Code Scan
(owner, 2026-12-17).

```python
bus = Pipeline()                    # no reader knows Pipeline
bus.before(check_token)
bus.route("/orders", list_orders)
```

| Approach | What the report shows for this code |
| --- | --- |
| An adapter for each framework | Nothing, until someone writes an adapter for `Pipeline` |
| General collection, [06](06-middleware.md) and [07](07-middleware-report.md) | “`check_token` is handed to `bus`. One recorded entry is registered on `bus`. Whether and when it runs is not established.” |
| With the question, [08](08-registration-question.md) | The same, and “Runs before the handler (model answer)” |

**2026-12-23: no route finder.** The paid proof of 08 failed twice, so 08 gives no card a route
([decision](07-middleware-report.md#owner-decisions)). Where this page says otherwise, that decision holds.

The same three facts, the line, the object and the tie, describe a route, a GraphQL
resolver, a gRPC method and a queue handler. More kinds of entry are coming and need no
new middleware code.

Steps 02–05 deliver shared functions, cards, exports and repair context. Step 01 handles
the settings exception before assigning records to cards. Steps 06–07 add registered
functions to the cards, the route records and the packet. Step 08 is built with 06 and 07 (owner, 2026-12-21).
The original finding IDs, evidence and decision requests stay intact. Only [350 E](350-result-columns.md#what-earns-exposed) reclassifies established results.

## What the six examples should prove

Counting cards alone could hide a caller or give it another caller's outcome. Use these
examples to review the design. The linked acceptance points name the checks to run during
implementation. The counts describe the reference examples, never matching rules.

| Example | Expected result | Acceptance points |
| --- | --- | --- |
| 1 · One helper, different outcomes | `getFromCookie()` has 12 callers. Keep 11 Confirmed vulnerability and one Review. From `ANY /reset` go directly to its own Review evidence. | [03.2 and 03.9](03-shared-cards.md#6-acceptance-criteria) |
| 2 · Two lines in one function | `notify()` has one definition, two problems and 42 callers listed once. Selecting one item in the Agent reveals both lines without selecting other work. | [02.3](02-functions.md#6-acceptance-criteria), [03.3](03-shared-cards.md#6-acceptance-criteria), [05.1](05-agent-packet.md#6-acceptance-criteria) |
| 3 · Different values at one line | `dvwaHtmlEcho()` keeps 83 records for 25 routes, including overlapping origins and outcomes. `/about.php` links to its own result. | [03.4, 03.8 and 03.9](03-shared-cards.md#6-acceptance-criteria) |
| 4 · Settings | Move four broad settings out of `/admin`. Keep `/ftp` local and carry the deployment qualifier to the Agent. | [01.1–01.4](01-app-wide-settings.md#6-acceptance-criteria), [05.2](05-agent-packet.md#6-acceptance-criteria) |
| 5 · Middleware | Keep the two lines in `requireApiToken` together. Show where `requireLogin` is registered and defined without claiming what it checks or that it ran. Count the entries behind it. | [05.3](05-agent-packet.md#6-acceptance-criteria), [06.2](06-middleware.md#6-acceptance-criteria), [07.2–07.4](07-middleware-report.md#6-acceptance-criteria) |
| 6 · Wrapper | `asyncHandler` wraps 64 routes. The 118 handler records keep their own homes. | [03.6](03-shared-cards.md#6-acceptance-criteria) |

**Check the whole journey.** For example 2, trace the saved uses through the two
[reader checks](04-saved-cards-and-sarif.md#6-acceptance-criteria). Reconcile the same
112 IDs across HTML, text and SARIF. Expand the packet references for those two lines.
Only the requested item is selected. A different result for one caller must survive the
round trip. Repeat the reader checks with a report of another rule, which gets the rescan message, and a damaged current index.
Use [00](00-performance.md#6-acceptance-criteria) to compare elapsed time, peak memory
and output sizes without dropping a single record.

## How to read this work bundle

This **work bundle** brings together the material needed to review one outcome. This
implementation plan is the starting point. Each **slice** below is a change a reviewer
can assess on its own. A broader initiative can contain several work bundles.

| Review question | Start here |
| --- | --- |
| Why does the Agent lose the scope or function name? | [Source-to-packet research](research-scan-data.md#1-where-does-each-fact-go) |
| Who owns each fact, and how does it travel? | [Data contract](design.md#2-data-contract) and [assembly and lifetime](design.md#construction-and-lifetime) |
| What does a reader see and where can they go? | [Report layout](design.md#4-the-report-for-people) and [route-to-card flow](design.md#reading-and-returning) |
| How does the owner choose a layout? | [Compare the four sections](mockups/section-layouts.html), [report styling](../../standards/html-reports.md) and [project settings](../report-detail-views.md) |
| What will the public guides explain? | [User documentation by step](#user-documentation-with-each-change) and the [walkthrough](#user-guide-walkthrough) |
| How do we know the change helped? | [Measurement protocol](00-performance.md) and the acceptance tests in each linked specification |

The first draft, from `report-shared-code-middleware` to `stage`, brought the work bundle
and the planning skill and template guidance used to describe it. A second draft, from
`report-shared-code-general`, revises it after the owner's direction of 2026-12-17. It
withdraws the three framework adapters and adds general collection. Neither draft contains
product implementation. Implementation requires a later assignment. Only the owner merges.

## Delivery order

Large scans already repeat evidence. Measure the current cost before changing how any
records are saved. Then add the facts that let the report and the Agent agree on scope
and caller membership.

| Step | Why we need this | Part A · Scan data and repair Agent | Part B · What people see |
| --- | --- | --- | --- |
| [00 · Performance](00-performance.md) | A smaller file can still take longer to open. Measure both. | Establish cost before 01 and 02, repeat for every change and compare the integrated build with the original. | Measure opening and navigating the page and reading the exports. No product change. |
| [01 · Scope of application settings](01-app-wide-settings.md) | Four project settings look like problems in one admin route. | Add normalized scope and proven project membership. Both readers validate. The packet still has its old shape. | Settings come first in HTML and text. Individual mounts stay local. |
| [02 · Functions and methods](02-functions.md) | Two lines in one function can look unrelated. | Check caller coverage against source. Save each named enclosing definition once and reference it from its uses. Both readers validate it. | JSON readers can identify the enclosing function. Existing pages and packets are unchanged by this step. |
| [03 · Cards](03-shared-cards.md) | A different outcome can be hard to find under the first route. | Compute homes in memory using the first two steps. Keep the saved shared rule at 1. | HTML and text show the three totals, cards, caller evidence and route links. |
| [04 · Saved cards](04-saved-cards-and-sarif.md) | Tools need the same membership and counts as the page. | Rule 2 publishes the same memberships. Both readers reject broken references and incomplete cards. | SARIF groups across outcomes and preserves caller detail. HTML uses validated saved membership. |
| [05 · Packet](05-agent-packet.md) | Repeated peers obscure which callers need separate checks. | A v2 request brings homes, callers, scope and existing access facts into a compact response. Keep v1. | Installed guidance explains the evidence, limits and one-by-one checks. |
| [350 · Result columns](350-result-columns.md) | A proven disclosure can disappear into Poor practice. | Rule 3 adds six counts and one final status per claim. | Exposed and Vulnerable share repair priority and SARIF error severity. |
| [363 · Hold triggers once](363-hold-triggers-once.md) | A v2 response repeats the full text of every hold trigger on every item. | The v2 response stores each distinct trigger once in `hold_triggers`; a hold names its triggers by position. Packet v1 is unchanged. | Both guides resolve the positions in their reading rule. |
| [465 · A packet site needs an operation](465-packet-site-operation.md) | Two settings without a range in one file became one packet site. | A site needs an operation by the scanner's `OperationOf`; a sink without a byte range or file digest has no site and no v1 peers. Groups follow in a later pull request. | Both guides and the v2 schema say when `site` is null. |
| [A route-group closure is no handler](php-route-group-closure.md) | A PHP closure that registers routes became a route `ANY /`, and the 06 span rule then dropped the registration lines of its class. | A closure whose body is made only of calls on its own parameters, one of them a registration, is a group body; a call without a verb that gets it gives no route. | The PHP guide states the rule and its limits. |
| [06 · Registered functions](06-middleware.md) | A function can run for many entries that never call it. A reader for each framework is a list that never ends. | One collector for three languages saves the line, the object and the tie as rule 4. It names no framework. Existing readers add order where they already know it. | Nothing yet. The JSON reference explains the fields. |
| [06c · Candidates for the judge](06c-judge-candidates.md) | 06 saved an untied line only with a positive sign, so the model could never be asked about most middleware. | The collector keeps every untied or same-object line before the positive sign in memory, with the entry sets; function entries handed over are members; the importers of a file and "this line is in a file of tests" are facts on the candidate, and Go leaves nothing out as test support. No saved byte changes. | Nothing. |
| [07 · Registered functions in the report](07-middleware-report.md) | A problem inside a registered function looks local, though many entries may stand behind it. | The v2 packet carries registrations and objects as facts. Rule 5 gives a card the entries that tracing finds; no registration gives it one. | Three homes across four sections. A function that two or more entries reach is one card with every problem inside; a problem in middleware without known routes is still shown as one. Route records name only the functions the code ties to them or an answer settles, and count the rest on their object. One repair list. |
| [13 · No limit on login attempts](13-login-attempts.md) | A login route with no cap on attempts lets a password be guessed without limit. | One closed question for each route that checks or sets a credential, found from saved account facts. Built first after 07. | “No limit on login attempts was found in the scanned code.” Poor practice at most. |
| [10a · Options of a call, collected](10-call-options.md) | A library can be told to be unsafe, or left unsafe because an option was not given. A reader for each library is a list that never ends. | One collector for three languages saves a call on a value that is not project code, with its whole argument list, in three places. It names no library and no option. | Nothing yet. The JSON reference explains the rows. |
| [10b · Options of a call, asked](10-call-options.md#10b--the-closed-question) | Only the model can say whether the arguments, and the options that are absent, leave a weakness. | One closed question for each saved row, measured first. | Confirmed vulnerability when an input can exploit the call and the path was read whole, Poor practice for a weak setting, “in the code that was scanned”. |
| [12 · Cross-site change](12-cross-site-change.md) | A route that changes state and trusts a cookie can be driven from another site. | One closed question for each state-changing route that reads a cookie, with the rows of 06 and 10a. | A cross-site request forgery finding, Confirmed or Review. |
| [11 · Route checks](11-route-checks.md) | A route can lack the check its path neighbours have, or have a check too weak for what it does. | A comparison by path on the rows of 06, and one closed question for each selected route. The bound of 07 stays. | Missing authorization, Confirmed on whole text, otherwise Review, “found by comparison”. |
| [08 · Question](08-registration-question.md) | Syntax cannot say whether a registered function runs. | One closed question to the decision model for each row tied only by its object and each untied row, within a budget, floor 0.6, measured first. No status from an answer. | “Runs before the handler (model answer)” and the entries it holds for. |
| [14 · What a middleware function does](14-middleware-behavior.md) | A weakness in middleware often holds no dangerous call, so nobody is asked about it. | Two closed questions for each function that 08 places: what the code does, then whether that is weak. Built right after 08. | A Review item on the function's card, with the behavior and the line. Review at most. |
| [09 · Headers and deployment](09-security-headers.md) | A proxy can set a header that the application never mentions. | Outline for a separate decision, after 01. Settings of a library that no reader knows moved to 10. | One qualified settings result where warranted, with unknown deployment behavior visible. |

Read 01 and 02 as independent inputs. Settings are useful immediately. Definition identity solves
the ambiguity of assigned functions. 02 is stacked on 01 and 03 on 02, so 03 has one base that holds both. Exercise the
projection before persisting it. This separates navigation review from compatibility review.
05 consumes that index. [Issue 350](350-result-columns.md#review-model) adds six outcomes and a
single check answer. 06 adds registrations to the saved facts. 07 presents them. **08 is built together with 06 and 07**
(owner, 2026-12-21): the model settles the rows that the code cannot prove. The three are one lane of stacked pull
requests, 07 on 06 and 08 on 07, merged in that order. 07 is complete offline and gives a card only the entries that tracing finds; 08
asks, writes placements, builds the path from them to a card, and merges when its paid check passes. The sample refresh waits for 08.

**Detection steps after 07** (owner, 2026-12-21, not yet approved for building). 13 and 10 to 12 add
detection for weaknesses that only registration or setting facts can show. They follow 07, in this
order: 13, 10a, 10b, 12, 11. 13 is built first: it needs 06 and 07 only. 12 needs 10a. 11 needs 07
only and may be built beside 10; it is last because it has the most requests and the most uncertain
answers. **A step's number is its name, not its place.** 08 is built with 06 and 07, not beside
them. 10b, 11, 12 and 13 are exceptions to [rule 1](#rules-for-every-implementation), like 08 and
350 O. Each is built only on the owner's word and merged only when its paid check passes. Their
paid checks run after 07 and can share one judged scan of each application, each with its own pass
rule and its own count of requests. They follow the [rules for steps 10 to 13](#rules-for-steps-10-to-13).

**[14](14-middleware-behavior.md) is built right after 08, before the detection steps above** (owner, 2026-12-22). It asks what a
placed middleware function does and whether that is weak. Its findings are Review only.

**Two proposals from the checkpoint** (2026-12-21, not yet approved for building).
[350 M · One entry for each way to a route](350-router-mount-identity.md) pins how a mounted route is
identified and sends no request. [350 O · Who chooses the destination of an outbound request](350-outbound-destination.md)
adds one closed question for outbound records, such as the `notify()` example above. Like 08 it is an
exception to [rule 1](#rules-for-every-implementation). Middleware (06 and 07) is completed before any
paid run, so the paid check of 350 O runs after 07.
[350 H · A smaller report page](350-page-size.md) prints each repeated text of the HTML page once; it is
built before the published samples are exported again, which happens after 07.
[350 L · Logging a whole configured address](350-log-configured-address.md) gives Poor practice by a
scanner rule, with the repair “log the host only”; it sends no request.

**Checkpoint on 350 C.** Keep 06–08 on hold pending the owner's decision.

1. Apply [350 section 7](350-result-columns.md#comparison-with-the-parent) to the build of C.
   Write the pass rule before the first paid request. The checkpoint covers one judged scan each of
   juice-shop, dvwa and vuln-symfony with `gemini-decision-1`, judging every finding that needs it.
   Report request counts, the transition ledger and any discrepancies. Keep outputs private.
2. Complete D1 and D2 alongside the checks. Inspect the rendered pages with the owner. Include the
   [layout checks](350-result-columns.md#html-layout-and-interaction) and both installed copies.
3. Prepare the [Agent transfer](../scan/result-outcomes/README.md#review-and-transfer). The separate
   remediation session owns the installed walkthrough and shared-function control. The unresolved
   `notify()` example illustrates Review and is not a confirmed disclosure.
4. Record the evidence locally and stop. The owner decides whether middleware precedes the one sample
   refresh. Revise the unbuilt contracts in light of that decision before starting them.

## End state: published samples and the remediation framework

- [352 PR 3](352-current-reports-only.md#pr-3--listed-specified-later) owns the **single** paid sample
  refresh. State the app and request counts and obtain owner approval first. Build that PR with presentation 8
  before the run. Include the regenerated samples, wall time, peak memory and request and finding counts in
  that PR. Report timings in both READMEs. If middleware comes first, use the resulting current rule.
- D2 updates views without rewriting saved reports. Steps 01–13 never change a published sample.
- The [remediation workflow](../agent/result-outcomes/01-installed-workflow.md) follows the checkpoint.
  Plan once per shared item and verify every caller separately ([issue 338](https://github.com/zazzcode/zazzles/issues/338)).
- VCX-nestjs-key is a development and measurement application only. It is not one of the
  published sample applications (owner, 2026-12-17).
- What the remediation framework needs from this plan: packet v2 of 05 with `cards`, callers,
  `entries_total`, `outcomes`, `repair_order` as the list of what to fix, each record's own
  protection answer and `protections` with `runs` for each entry, then `registrations`, `objects` and
  `registration_context` of 07. v1 stays for the clients that ask for it. Omissions and “not established”
  are stated, never filled in.

## User documentation with each change

**Why we need this.** A reader who sees one problem and twelve routes needs to know
why the report counts it once, which callers to check and how much the scan could see.
The current [results guide](../../../docs/scan/interpreting-results.md#shared-code)
describes a list of places. It also says middleware is absent. Those instructions will
become misleading as the individual features ship.

Update the public guides **in the same implementation PR as the behavior**. The
planning PR leaves today's user guides accurate for the released product. Make
[Interpreting Code Scan results](../../../docs/scan/interpreting-results.md) the main
explanation. Keep the existing `#shared-code` link working. Add a `#middleware` section
when 07 lands. Link to these sections from the [Code Scan guide](../../../docs/scan/README.md#read-and-use-the-result).
Keep field definitions in the [JSON reference](../../../docs/scan/findings-schema.md).
Users should be able to answer the following questions without opening a specification.

| Step | Reader question | What the guide must show |
| --- | --- | --- |
| 01 | Why did a setting move out of my route? | Show settings discovered in the scanned application, their scope and uncertainty. Contrast a deployment option with one directory mount and explain filtered scans. Add “Where each problem is shown” in the [results guide](../../../docs/scan/interpreting-results.md): what is true after 01: a setting for an application or a group is shown in the settings part, a setting of one mount stays at that route, every other record stays at its entry, and the shared code list is as today. Later steps of the rule are not named as built. Link the section from the Code Scan guide's “Read and use the result”, the Settings and Shared code sections and the glossary. |
| 02 | Why does the saved function differ from my route handler? | Show an enclosing method, its source range and an unknown definition in the JSON reference. Describe the current outputs accurately until 03 lands. |
| 03 | Why is this shared and what do I check next? | Walk from totals to a card, a caller's different outcome and back. Show the reverse journey from a route. Explain the counts, filters, printed and script-free views, copies, wrappers and partial coverage. Update the index, glossary and CLI example. Replace “Where each problem is shown” in the [results guide](../../../docs/scan/interpreting-results.md) with the full rule as built by 03: a setting for an application or a group in the settings part, a setting of one mount at that route; any other record on the page that includes its file, else on a shared code card when two or more entries reach the line, else at its entry, with the `notify()` example. |
| 04 | Why do I see fewer SARIF results than JSON records? | Follow the same two callers through HTML, text, JSON and SARIF. Show where to find the per-caller evidence and what older exports retain. |
| 05 | Why does the repair packet mention other routes, and how do I query by card? | In the [Agent guide](../../../docs/agent/code-scan-evidence.md), distinguish selected work from context, omitted callers and individual verification. Show how to list cards with the index, select by `card_ids`, read `repair_order` and each record's own protection answer beside the lines that run for it. In the Agent guide add one paragraph: each work ID is in exactly one repair item, its home; selectors and index lines are queries and may overlap. The sentence on registrations waits for 07. Link it to “Where each problem is shown” in the [results guide](../../../docs/scan/interpreting-results.md). |
| 350 | What does Exposed mean? | Explain established disclosure, unresolved sensitivity, labels, priority, six totals, a mixed card and the separate check answer. |
| 06 | What are `registrations` and `objects` in the saved file? | In the JSON reference show one function, the line that hands it over, its object and the entries on it. Say that a tie is not a call. Existing pages are unchanged by this step. |
| 07 | What does a route say about middleware? | Explain why a registered function matters to an entry, what the count behind it means and what is not established. Distinguish a registration from a problem inside it. Show the repair list. Update the scan index, glossary, CLI example, Next.js and Agent guidance. In the [Agent guide](../../../docs/agent/code-scan-evidence.md) show how to read the lines that name a function for an entry, with `entry_ids`. In “Where each problem is shown” in the [results guide](../../../docs/scan/interpreting-results.md) keep the card step “on a shared code card when two or more entries reach the function”, and show with `requireApiToken()`, reached by one entry and in the registration of nine, that its problem stays at its own entry until step 08. Before that, with the pull request that builds 07.16, show the `audit()` card with its two weaknesses: one place to repair, the entries once, and each weakness with its own status, line and evidence, for middleware and shared helpers in all four languages. Add that a registration is a fact about the entries behind a place, never an owner, and explain a problem in middleware whose routes are not established. Add the same sentence on registrations to the Agent guide's paragraph. |
| 08 | Why does a row say “model answer”? | Show one row before and after. Explain that an answer changes the count behind a function and protects nothing, and what the question costs. |
| 13 | Why is a login route Poor practice, and what did the scan read? | In [Supported scenarios](../../../docs/scan/detection-capabilities.md#supported-scenarios) add the row “A login or credential route with no limit on attempts”: Poor practice with a decision model for JavaScript and PHP, offline “saved, not judged”, partial for Python (“no field census yet”) and for a login done wholly inside a package. Remove “rate limits” from “Coverage boundaries”. Explain that a limit that was seen protects nothing else. |
| 10 | What is a saved call row, and what does “options checked (model answer)” mean? | With 10a show one row in the JSON reference. With 10b add the rows “Options handed to a library call” and “A cookie set by the application”, per language: supported with a decision model, partial offline. Remove XML external entities and token verification from “Coverage boundaries”. Show one example on each language page and explain “in the code that was scanned”. |
| 12 | Why is a form route a cross-site request forgery finding, or only Review? | Add the row “A state-changing route authorized by a cookie”: supported with a decision model, partial where a token check lives in a proxy or in a settings list with no tie. Remove cross-site request forgery from “Coverage boundaries”. |
| 11 | What does “found by comparison” mean, and why is my route asked about? | Add the rows “A route without the check of its neighbours” and “A check that is present but too weak for the route”, with the partial cells for Python and for routes that touch no account data. Say in “Coverage boundaries” that a role the code never names cannot be found missing. Explain that “check judged enough” is a model answer and protects nothing. |

### User guide walkthrough

A matching heading alone cannot show that the instructions work. For each `.D` check,
use `doc-check` and [documentation hygiene](../../standards/docs-hygiene.md). Start at the
public guide for that slice, follow its links and reproduce its example with the slice's
own test output. Record the guide section, input, expected and actual answer and evidence
in the run log. Confirm the guide explains **what was recorded, why Code Scan shows it,
what to do next and what remains unknown**. For 01, 03, 05 and 07 also check that
“Where each problem is shown” in the [results guide](../../../docs/scan/interpreting-results.md),
linked from the Code Scan guide, the settings and shared code sections and the glossary,
states the one-home rule as far as that step has built it. Check old output where the wording changes.
Remove superseded instructions in the same change. Older reports are not read
([design 2.5](design.md#25-identity-validation-and-compatibility)): the guides say that a report of
another version asks for a rescan, and keep no qualification for older reports. Run the [documentation gates](#implementation-gates), including
`go test ./tools/docguard -count=1`. Missing or misleading guidance fails the slice.
Step 00 measures the work and 09 remains an outline. Neither ships new user behavior.

## Pull requests

A reviewer needs to see the result of each change on its own, especially when a change
adds saved data. Keep each writer and both readers together. Separate
adapters can ship independently once the shared format has landed.

The first two rows are the planning deliverables. [PR slices](../../standards/pr-slices.md#plan-the-slices-before-implementation)
and [size settings](../../settings.yaml) apply per base. Estimates exclude fixtures. 00 is recurring verification and 09 is an outline.
The rows after the two document rows describe future implementation only. Performance evidence belongs with each measured PR.

| Slice | Branch | Base | Est. counted | Requires | Boundary check | State of `stage` after merge |
| --- | --- | --- | ---: | --- | --- | --- |
| Documents | `report-shared-code-middleware` | `stage` | 19 | Merged | 15 bundle documents, planning skill and two specification templates, links and lint | Design, contracts and measurement protocol only |
| Revision | `report-shared-code-general` | `stage` | 17 | Owner review | 12 documents changed or new, 4 withdrawn, 1 renamed, links and lint | The plan follows the general rule. No product change |
| 01 | `report-settings` | `stage` | 46 | Revision and baseline | Scope round trip and request parity | Settings separated, rule 1 and packet v1 |
| 02 | `report-functions` | `report-settings`, then `stage` | 36 | 01 | Four language forms, both readers | Definition references available |
| 03 | `report-cards` | `report-functions`, then `stage` | 27 | 02 | ID partition, impact order and accessible links | New HTML and text, old JSON membership and SARIF |
| 04 | `report-card-index` | `report-cards` | 54 to 60 | 03 | Corruptions, SARIF membership and export parity | Rule 2 checked, old packet still usable |
| 05 | `report-packet` | `stage` | 41 | 04 | Old and compact packets, impact counts, installed guidance | v2 available, registration fields null |
| 350 plan | `report-columns-spec` | `report-packet` | 17 originally, 29 with both reporting packages | 05 | Independent review of the standard, plans and HTML mockups | Implementation contract and plans |
| [350](350-result-columns.md#review-model) | A, A2, B, E, P1, P2, C1, C2, D1, D2 | `stage` then immediate parent | Per slice | Reviewed plan | Six outcomes, impact order and one saved protection answer | C supplies the checkpoint build |
| [363](363-hold-triggers-once.md) | `packet-hold-triggers` | `stage` | 16 | 05 merged | Exact reconstruction of every v2 item, refused older saved responses, sizes before and after | Each hold trigger stands once in a v2 response |
| [Group closure](php-route-group-closure.md) | `php-route-group-closure` | `stage` | 7 | None | A handler stays a handler, a group body's records stay under the function, 15-application parity | A PHP group body is no route |
| 06 | `report-registrations` | `stage` after the approved predecessor | about 87, one pull request by an `atomic` exception (owner, 2026-12-21) | 350 and owner checkpoint approval, [328 part 2 A](../scan/328-form-route-uses.md) (PR 418) merged or 06 stacked on it, the free measurement passed | Rule 4, the rescan message for another rule, blind fixtures, no framework name | Registrations saved and validated. No page change |
| [06c](06c-judge-candidates.md) | `registrations-candidates` | `stage` | 19 | 06 merged, the owner's approval of the design (2026-12-22) | Byte-equal outputs on 15 applications, no framework name, the cost bar of 06.P | Candidates for the judge in memory; nothing saved changes |
| 07 | `report-middleware` | `registrations-candidates` | 75 at most | 06c | Wording of every state, one card per function by the entries that tracing finds (rule 5) in both readers, route lists by the owner's bar, packet limits | Both audiences get registered functions on cards and routes, and the repair order |
| 13 | `report-login-attempt-limit` | `stage` after 07 | 18 | 06 and 07 merged, the free count passed, the owner's request, the paid check passed (cap 40 requests) | Request parity, nothing above Poor practice, no word about a proxy | Credential routes get a Poor practice finding when no limit on attempts is seen |
| 10a | `report-call-options` | `stage` after 07 | 34 | 07 merged, [issue 328](https://github.com/zazzcode/zazzles/issues/328), the free count passed | A new saved rule with both readers, three places, no library or option name, nothing else changes | Call rows saved and validated. No page change and no request |
| 10b | `report-call-options-question` | `report-call-options` | 24 | 10a, the owner's request, the paid check passed (cap 250 requests) | Request parity, a limit forbids Confirmed and `safe_as_written`, one claim one finding | Saved rows carry a model answer; six new finding types |
| 12 | `report-cross-site-change` | `stage` after 10a | 16 | 07 and 10a merged, the free count passed, the owner's request, the paid check passed (cap 60 requests) | Request parity, an unread registration gives Review | State-changing routes that read a cookie are judged |
| 11 | `report-route-checks` | `stage` after 07 | 30 | 07 merged, the owner's answer to the fork on set F, the free count passed, the owner's request, the paid check passed (cap 180 requests) | Request parity, the bound of 07 and all access facts unchanged, Go never decides a check is enough | Routes selected by path neighbours, account data or fixed content are judged |
| 08 | `report-registration-question` | `report-middleware` | about 27 | Built together with 06 and 07 (owner, 2026-12-21), 07 below it, the free count passed, the owner's word, the paid check passed (cap 200 requests) | Request parity, no status from an answer, the path from a placed registration to a card from three proven shapes, one accounting phase | Rows tied only by their object and untied rows carry a model answer in judged scans |
| 14 | `report-middleware-behavior` | `stage` after 08 | to be estimated | 08 merged, two behaviors reworded, the paid check on new rows passed | Review at most, silence never called protection, request parity, no framework name | Middleware weaknesses without a dangerous call get a Review item |

The rows 13 to 11 stand in build order. Together they are about 122 counted files and a paid cap of
530 requests. A cap is a proposal: no paid request is authorized by this plan. Free counts cost nothing.

The base of a step is its parent's branch while the parent is open. Each pull request
targets that parent, is retargeted to `stage` when the parent lands, and its parity compares
with the stacked parent. Only the owner merges. The [delivery order](#delivery-order) places the checkpoint on 350 C.

06 is one pull request (owner, 2026-12-21): about 87 counted files with 06.R, the collection of
registrations, rule 4 and the facts of the existing readers. It is over the counted-file cap by an
`atomic` exception that its body declares in the `pr-size` block, so that no saved field lands
unread and the free measurement is reviewed with the code it measures. There is no split into
06a, 06b and 06c. The withdrawn adapters needed three new pinned samples and about 34 files.
The general plan needs neither.

07 now includes the two version files and the two validator files of 06 with their tests (spec refresh of
2026-12-22), bringing its estimate to about 54. Rule 5 covers the writer, both
validators, the schema, the field guide, the architecture page and SARIF. The estimate reaches the configured warning,
so plan a split at section 8 step 2. Keep rule 5 and both readers together before the page changes.
Update the slice table with the owner before starting a new layer.

04 rose from 49 to 54 to 60 counted files with its design check: the export path, the
prepared presentation, its notices and the architecture page. That is at or over the size
warning. One pull request is the default; when `prsize` warns, its section 8 names the split
after the third commit: rule 2, both readers and the prepared path first, then SARIF, the
page pin and their guides.

Estimates include the listed non-fixture paths even where some parity checks may stay
untouched. The estimates of 01 and 02 rose with the design review against `fef2aa39`:
producer tests, the architecture page and the contract correction.

01 owns the first optional findings additions. 02 owns separate fields on the same schema
and, stacked on 01, builds on its schema, fixtures and reader hunks without repeating them.
Run both suites together. 03 owns the evaluator, 04 its saved encoding,
05 the v2 packet, 350 rule 3, 06 rule 4, 07 rule 5 and its presentation, 08 the one question. Review the lower layer before stacking.
If a parent has landed, base the child on updated `stage`. The single assigned lane is reused.
Use [stack maintenance](../../docs/using-gh-stack.md#sync-versus-rebase) only for dependent work.
Rebase unpublished children on the parent, then on `origin/stage` after it lands. For published
branches merge the updated base into the feature branch. Never rewrite published history.
Roll back dependents first, retaining readable historical captures. Never rewrite old bundles.

```mermaid
sequenceDiagram
    participant A as Scanner
    participant R as Report
    participant V as Both readers
    participant P as Repair Agent
    A->>V: 01 scope and 02 function references
    A->>R: 03 assign each record one home
    R->>V: 04 publish rule 2 membership
    V->>P: 05 compact packet by explicit request
    R->>V: 350 rule 3, six outcomes
    A->>V: 06 rule 4, lines, objects and ties
    V->>R: 07 registered functions on cards and routes, repair order
    V->>P: 07 registrations in the packet
    A-->>V: 08, model answer on open rows
```

## Owner decisions

| Decision | Consequence |
| --- | --- |
| 1 | Two distinct entries at the same operation constitute sharing. |
| 2 | A card holds all shared problems at its place. |
| 3 | Give a shared problem its full explanation once. Each route links with its own outcome. |
| 4 | A known function or method is the card. Retain separate lines inside it. |
| 5 | Present app-wide settings, shared code, then routes. |
| 6 | Similar mistakes at different sites remain separate. |
| 7 | Protected callers remain accessible, folded and labelled by claim. |
| 8 | Missing security headers have a later outline after settings exist. |
| 9 | The chosen examples guide structure. The shipped page must work without JavaScript. It takes the look of the owner's mock-up, colors included, with one palette (2026-12-17). |
| 10 | A directly openable file reached through one other page belongs with that page, with a direct-access note. |
| 11 | A setting specific to one route stays there. |

Decisions of 2026-12-17.

| Decision | Consequence |
| --- | --- |
| 12 | An entry of any kind is a caller on a shared card: a route, a route known by its form, a function entry, a resolver. The card says “entries” and names the kinds when they are mixed. Reason · a function entry is a possible way in from outside, and in a framework that no reader knows it is how a queue handler or a resolver appears. |
| 13 | Go names no framework, queue or library. It collects lines, and the decision model judges with a closed question. The adapters for Flask, Django and Symfony are withdrawn. Code for a kind of entry is allowed. Code for one provider is not. |
| 14 | The report keeps three homes for settings, shared code and entries. See decision 21 for the four sections. Middleware belongs under shared code. A flaw inside a middleware or protection is a shared code card when two or more entries reach it. The comparison of routes belongs to [11](11-route-checks.md) (owner, 2026-12-22). A function that two or more entries reach has one card, and every problem inside is its own item on it (owner, 2026-12-22); with fewer its problems stay at their entry, shown as problems in middleware when it is registered. A registered function without a problem has no card: its facts stand on the route records and in the packet. One repair list. Saved rule 4, the packet, the counts and the order do not depend on the layout ([07](07-middleware-report.md#4-decisions)). |
| 15 | Every place that is repaired once for many entries shows how many entries stand behind it and their outcomes, in the report and in the packet, or says that the number is not established. The count orders the work, and an unknown count stands after known ones of the same outcome. Each caller is still checked. |
| 16 | No application is held out. The NestJS development application is the main development example for Node.js with several services and GraphQL. Steps 06 and 08 follow the [held-out check](00-performance.md#held-out-check). |
| 17 | The repair Agent keeps its query interface and gets more of it: selectors by card, registration and protection line, the `scan-index` command that lists them in pages, and pages for a selection of more than 256 items. It also gets a list of what to fix: `repair_order`, grouped by item and ordered as the report. There are three kinds: `setting`, one setting group, ranked with other items by [impact](350-repair-impact.md#sequence-repairs-by-impact), `card`, a shared place (a shared function, also one that is a registered function or middleware with a flaw), and `route`, an entry's own problems. Each work ID is in exactly one item: the item of a record is its home (a setting record: its setting group or its single mount's entry, never a card; any other record: the page of an included file, the card of its place, or its entry). A registration is a fact about the entries behind a place and never an item. A protection is never a blanket: each record shows its own saved protection answer for its own claim, and a protection line shows only whether it runs for the entry. Which line protects a record is [issue 340](https://github.com/zazzcode/zazzles/issues/340). |
| 18 | Align all section headers and entry summaries on the [six-column grid](350-result-columns.md#html-layout-and-interaction). Count each problem once by its `zazzlesProblem/v1` key. Show caller reach on a shared row, e.g. “5 entries · 3 routes · 2 browser”. Decision 21 updates the entry labels and navigation. |
| 19 | Item = home of the record (Fable, owner-delegated, 2026-12-17). `repair_order`, the page rows, the index, the packet's `home` and the totals read one function of the record's own operation: a setting record goes to its setting group or its single mount's entry, never a card; any other record to the page of its included file, else the card of its function when two or more entries reach the function (from rule 5; owner, 2026-12-22), else its own entry. A registration is never an owner and gives no entry to a card (owner, 2026-12-22: “No routes until 08”). Step 07 saves a card for every eligible function (rule 5, one definition in design 2.5), so SARIF and every reader follow the same saved card. Selectors and index lines are queries and may overlap. |


Decision of 2026-12-18.

| Decision | Consequence |
| --- | --- |
| 20 | Older reports are not read (owner, 2026-12-18: no backward compatibility for saved reports at this time). A reader given a report of another schema, presentation or `shared_code` rule says so and asks for a rescan; it never converts. New saved facts may be required. Unknown words in open strings are retained. Closed statuses are validated. The rule is in [scan design](../../standards/scan-design.md#saved-records-are-contracts) and [design 2.5](design.md#25-identity-validation-and-compatibility); issue 352 removes the existing compatibility code (its PRs 1a, 1b and 2 before step 05, PR 3 built before the single approved sample run). |

Decisions of 2026-12-19.

| Decision | Consequence |
| --- | --- |
| 21 | Use [four sections](350-repair-impact.md#html-navigation-for-a-shared-fix) for settings, shared code and middleware, Server / API and browser. Separate Shared findings from Entry-specific findings. Count each repair once and show Review separately. Let readers filter entries from a shared finding and return to its card. |
| 22 | Use the [target repository setting](../report-detail-views.md) to set the starting view. Default to Report cards. Let readers switch among Report cards, Expandable rows and Split view. Keep surrounding code optional in each. Reuse the same setting and visual components when Audit adopts the design. |

Decisions of 2026-12-21.

| Decision | Consequence |
| --- | --- |
| 23 | The detection gaps that need registration or setting facts join this bundle as steps 10 to 13. 09 keeps headers and deployment. The options of a call are step [10](10-call-options.md): 10a collects for free, 10b asks. |
| 24 | Step [11](11-route-checks.md) also asks whether a route's check is strong enough for what it does, for routes that touch user or role data. The owner accepts more requests and more `cannot_tell`. |
| 25 | A missing limit on login attempts is Poor practice at most, never a vulnerability, in its own step [13](13-login-attempts.md). The application's own code should cap attempts, so the finding names no proxy or gateway. 13 is built right after 07 and depends on 06 and 07 only. |
| 26 | 10b, 11, 12 and 13 are named exceptions to rule 1. Each is built only on the owner's word and merged only when its paid check passes. |

Open: whether a route that serves fixed content with no check is asked about (set F of [11](11-route-checks.md#10-open-questions)).
The default is Review at most. It is asked when 11 is specified for building.

The owner confirmed decision 12 and decided decisions 14, 17 and 18 on 2026-12-17 and delegated decision 19 to the architect the same day. The held-out
procedure of decision 16 is the architect's recommendation, recorded here for the owner's
review with the revision. The others are the owner's. The missing header proposal stays an outline. Every slice begins with the
problem it solves.

The owner asked for a separate measurement contract and for improvements where possible.
**5% is an investigation signal.** There is no percentage veto. Preserve the independent
resource stops in [00](00-performance.md). Prefer measured reductions in elapsed time and
peak memory even when an earlier implementation would have been acceptable.

## Resolutions and remaining limits

| Question | Decision and reason |
| --- | --- |
| Save cards in 03? | Use one projection in 03 and publish it in 04. Each new wire field lands with both readers. |
| Shared object or service? | Use a qualified method name for context. Never assign an entire object's callers to a method. Runtime instance tracking and service-wide grouping are outside scope. |
| Unknown function or method? | One operation per fallback card. A filename would collapse unrelated work. |
| Groups of routes? | Put them under settings with their qualifier and proven members. Keep uncertain scope in a separate subsection with no effect attributed to callers. |
| Several applications? | Partition by proven application root. Unknown ownership remains explicit. Never use the first invocation or `instance_id` as deployment proof. |
| Pass-through helpers? | Attach value-path notes. Only an operation can earn a problem home. |
| Existing shared list? | Replace its HTML section, retain the saved places and preserve wrapper facts and incoming links. |
| SARIF continuity? | New status-independent problem key, compatible legacy keys only on unambiguous matches. Host-specific deduplication remains unverified. |
| Partial selection? | Count only the selection. State the selection and skipped families even for an empty result. |
| Middleware without problems? | No card. Its facts stand on the route records it is tied to, folded where they are only context. Registration alone gives no verdict. |
| Facts only, or a question to the model? | Facts first, in 06 and 07, with no request. The question is step 08, built with 06 and 07 and measured before it is merged. Facts alone already show every registration that a line names. Only the model can say that a function runs in a framework nobody wrote a reader for. |
| A problem inside a registered function? | Its home is the card of its function when two or more entries reach it (decision 19, from rule 5 on), otherwise its entry, with “Routes: not established”. A registration is a fact, never an owner, and gives no entry to a card. |
| Existing readers that name a framework? | The Express and Next.js middleware readers and the GraphQL and gRPC entry readers in JavaScript stay as they are. They may fill the neutral fields with what they already know. This bundle neither extends nor removes them. |
| Two including pages? | Use the ordinary shared rule because there is no unique owner. |
| One card, one repair? | A card coordinates work. Work IDs, evidence and verification stay individual. |
| Packet compatibility? | Explicit v2 alongside v1. New data cannot fit the closed v1 schema without breaking existing clients. |
| Version conflict? | 04 takes rule 2. 350 takes rule 3. 06 takes rule 4 and supersedes the unbuilt 06c contract of the adapters ([06c · candidates](06c-judge-candidates.md) is a later amendment of 06). 07 takes rule 5: one saved card for every eligible function ([design 2.5](design.md#25-identity-validation-and-compatibility)). |
| Neighbor lists and caps? | One roster for each object and bounded examples. Compare only inside one object. Keep full membership in the report and state packet omissions. |
| Held-out application? | None exists and none is claimed. The cost: nobody can yet say that the collection works on code it was not tuned for. Blind fixtures come first, the owner pins one real application before 06 is accepted, and its scan is judged by a rule written before it. Without it the result says “not held out”, which is no pass. |

### Corrections from the code

At `93ccd381` the [traces](research-scan-data.md#1-where-does-each-fact-go) show why the
design differs from a straightforward move of today's rows.

- `wireConfiguration` passes the whole configuration object. New metadata goes beside it.
  The approved 01 scope includes narrow producer edits. Scopes include environment keys.
  Some cookies preserve the environment only in scope evidence. Retain that qualifier separately.
  The fourth Symfony setting describes a privileged scheduled job.
- `groupSinks` also distinguishes configured logs and outbound proof. Types can overlap.
  `notify` has 112 records across 42 routes. Totals in the examples count different things.
  A historical row count is never a required count of new problems.
- The Agent uses some access facts for validation. It loses them in projection. A Next.js
  stage can already have an order. The order of a whole middleware chain is still unknown.
- A fresh bundle can call `Enrich` three times through CLI, bundle and SARIF. 04
  reuses the prepared result and preserves the independent publication checks.
- The existing packet repeats peers even without shared places. The published captures
  differ from the development measurements. Use paired measurements, never subtract them.
- `ReadSavedPacket` also consumes the packet for review. Upgrade it in 05 to preserve
  the item's entry fields when v2 replaces the embedded entry with a reference.
- `scan-inspect` consumes one capture. The other commands have distinct comparison,
  relocation and verification roles. A report digest changes work IDs across captures.

## Rules for every implementation

These rules govern steps 00–13. The interposed [350 contract](350-result-columns.md#2-invariants)
permits only its enumerated status, wording, count, priority, Agent projection and answer changes. Its [implementation plan](../scan/result-outcomes/README.md)
defines the transfer to the installed skill.

1. Preserve entry, invocation, use and finding IDs for the same source, statuses, assessments,
   strategies, evidence and exact model requests. Keep folds and links on disk. Compare
   work IDs on the same bytes only. No new analysis decisions, paid requests or manifest keys.
   Step 08, and the steps 10b, 11, 12 and 13, are the exceptions: each adds one
   request purpose, and 10b, 11, 12 and 13 add findings of their own. None changes an existing
   finding, status or request.
2. Keep the scanner's projection authoritative. Both readers validate new fields in the same
   PR. Run a common mutation corpus and check native, empty and malformed cases. Older reports
   are not read (owner, 2026-12-18, [design 2.5](design.md#25-identity-validation-and-compatibility)):
   a report of another version or rule gets one message that asks for a rescan, never a conversion.
   The Agent cannot import `scan/internal`. A malformed known rule never silently downgrades.
3. Test with synthetic source and local stubs. Sample names and counts belong only to
   independent acceptance measurements. The held-out application is pinned (owner, 2026-12-21). Follow the
   [held-out check](00-performance.md#held-out-check) and never call a result held out
   when it is not. Keep pinned sources read-only and results private. Do not infer a
   judged split from unjudged output. Preserve original reports for replay.
4. Use [00](00-performance.md) for every step, including an unchanged-output control.
   Investigate avoidable work and report accepted costs. No evidence may be dropped for speed.
5. **Go names no framework, queue or library** ([general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)).
   - Go collects lines by the grammar of the language. Where a judgment is needed, the
     decision model answers a closed question. It never gives a status by itself.
   - **Code for a kind of entry is allowed. Code for a provider is not.** A kind is an HTTP
     route, a GraphQL resolver, a gRPC method or a message handler. A provider is one
     framework or library that offers it. The plan may say “runs before the routes on this
     object” or “wraps every resolver”. Go must not hold the name of a provider's hook.
   - Example · `bus.before(check_token)` is saved as “`check_token` is handed to `bus`”.
     No Go code knows the word `before`.
   - Readers that already name a framework stay as they are and may fill the neutral
     fields. This bundle adds no such reader and removes none.
   - **Warning sign.** A Go list that grows from one review pass to the next means: stop
     and change the approach. Ask whether a closed question to the model settles it.
6. Every brief for an agent that changes or reviews detection or collection carries the
   owner's rule “How far to trace”, as [06](06-middleware.md#2-invariants-and-cross-branch-contract) states it.
7. Coordinate overlapping adapter changes with the owner. No adjacent cleanup, output
   refresh of published samples or broad evidence deduplication
   ([issue 256](https://github.com/zazzcode/zazzles/issues/256)). These have separate risks and owners.
8. **No remediation function is lost** (owner, [issue 338](https://github.com/zazzcode/zazzles/issues/338)).
   Groups, cards, registrations and protections are added to the Agent. Nothing it does today
   is removed or narrowed. On the reports this build reads these keep working: the `scan-inspect`
   intake; lookup by Finding ID, Use ID and entry; packets selected by `work_ids` or
   `entry_ids`; packet v1 and its `capture`, nested without `carry_forward` (a packet request with
   `carry_forward`, even an empty one, is refused today, in v1 and in v2); `scan-inspect` with `carry_forward`; “Hand one item to an implementer”
   and “Keep every affected caller in scope”; planning item by item, by work ID; binding,
   comparing, rescan verification and history checkpoints. Planning by card or registration
   is an addition to item-by-item planning, not a replacement. 05 and 07 each have an
   acceptance row: the existing Agent tests pass unchanged, apart from a refused future
   version number moved out of the way (`/v2` to `/v99` in 05), and today's requests give
   byte-identical responses on identical accepted inputs. Use [350 section 7](350-result-columns.md#comparison-with-the-parent) for regenerated captures.
9. **Each step documents what it supports for users** (owner, 2026-12-21). The user docs keep one
   [Supported scenarios](../../../docs/scan/detection-capabilities.md) table: one row per scenario,
   such as a helper shared by many routes, middleware handed to the server, a middleware factory,
   a mounted router, a guard mark, a middleware list in settings or an outbound request, and one
   column per language, each cell supported, partial (stays in Review, with the reason) or not
   covered. A step that changes what a scenario does updates its rows, the language page
   ([Node.js](../../../docs/scan/analysis/node-inputs.md), [Python](../../../docs/scan/python-support.md),
   [PHP](../../../docs/scan/php-support.md)) and [How Code Scan works](../../../docs/scan/how-it-works.md)
   when needed, in the same pull request. Its acceptance row `.U` checks this.

### Rules for steps 10 to 13

Steps [10](10-call-options.md), [11](11-route-checks.md), [12](12-cross-site-change.md) and
[13](13-login-attempts.md) add detection. These rules hold for each of them, beside the rules above.

- **How far to trace.** Each contract copies the owner's rule into its section 2, as 06 does. Go
  starts at the call and traces back only to collect code. The model decides with a closed question.
  Code that was not read is a limit, and the result is then never Protected and never “safe”.
- **Go names no framework, library, option, header or cookie flag.** Go collects by grammar and by
  kind of entry. HTTP is a kind: Go may know a route's method and path, and the request and response
  objects of a handler. It holds no word such as `cors`, `algorithms`, `httpOnly` or `csrf`.
- **Absence is judged only on whole text.** “Not given” is a fact of the argument list that Go sent.
  “Not registered” is a fact only when every registration row that can cover the route was sent and
  none has a limit (`lines_left_out`, `conditional`, `object_unresolved`). Otherwise the answer is
  read as `cannot_tell`.
- **What the scan cannot see is said, not guessed.** A proxy or gateway outside the scan can add a
  header or a token check. A result from absence carries the words “in the code that was scanned”.
  It is at most Poor practice or Review unless an input reaches the weak call. **Exception (owner,
  2026-12-21):** a limit on login attempts belongs in the application's own code, as input
  validation does. Step 13 names no proxy or gateway, and no answer clears its finding because of
  infrastructure outside the code.
- **One request for one purpose.** Its question and answer choices are fixed in
  `scan/internal/guidelines/` with a version. Safe outcomes are choices of their own. No sentence
  in the request argues for caution.
- **One claim, one finding.** Where two of these steps, or one of them and an existing analyzer,
  could report the same thing at the same place, each contract says which one owns it.
- **Fixtures are synthetic.** They use made-up packages beside known ones: three providers for each
  form, one of them unknown. Sample names appear only in measurements.
- **The applications of every free count,** by name: ThreatByte, dvwa, juice-shop, nodejs-goof,
  oss-oopssec-store, python-insecure-app, vuln-nextjs, vuln-nextjs-pollution-fixtures, vuln-symfony,
  vulnerable-node, vulnerable-python-app, vulnerable-typescript-app, vulnpy, vuln-django-play-plus
  and VCX-nestjs-key. The numbers of juice-shop are reported in a row of their own. The held-out
  application follows the [held-out check](00-performance.md#held-out-check) and is not read for design.
- **Free count first, paid check on the owner's word.** Each pass rule is written before its count
  or its first request. A paid cap in a contract is a proposal, not an authorization.
- **Python has no security-field census yet.** Set A of step 11 and all of step 13 give nothing in
  Python until one exists. Each contract states this as a limit. The follow-up is a Feature, “a
  security-field census for Python”, filed when the first of the two steps is specified for building.

## Implementation gates

Each specification inherits this section. Start from the repository root. Read
[orientation](../../docs/zazzles-agent-orientation.md#task-reading-paths),
[entry rules](../../../AGENTS.md#worktree-location), [execution records](../../docs/agent-execution-discipline.md#execution-records)
and the [standards index](../../standards/index.yaml). Resolve the one local log from the
series slug `report-shared-code-middleware` and the execution-record convention. No tracker.
Use [project preferences](../../standards/project-preferences.md#specifications-and-review),
[scope hygiene](../../standards/spec-hygiene.md#scope-and-exclusions-are-explicit),
[document links](../../standards/docs-hygiene.md#cross-document-linking),
[package boundaries](../../standards/code-structure.md#1-package-layout),
[testing](../../standards/testing.md#9-evidence-expected-on-a-pr),
[scan contracts](../../standards/scan-design.md#saved-records-are-contracts) and
[request isolation](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record).

**Parity.** Capture the parent's request bodies via the existing local HTTP stub on the
same source and options. Compare by use ID and request purpose, including multiplicity and
unsent records. Compare every original record and fold before reviewing additive fields.
Run `TestArchitectureBaseline`, `TestSharedHelperBundle`, `TestStrategyCapture`,
`TestSharedCodeCapture` and `TestOutboundComponentEvidenceParity` on affected scanner
slices. Explain every changed byte class. Pin new projections separately. Preserve the
predecessor fixture for compatibility. Do not rebaseline unexplained changes.

**Scope.** Record the exact parent commit as `BASE`. Inspect `git diff --stat "$BASE" HEAD`,
`git diff --check "$BASE" HEAD` and `git status --short`. Run `go run ./tools/prsize -base "$BASE"`
and report counted, fixture and generated totals. Keep changes within the step's files as
the file-list rule below admits them. Verify the lower contract again on the combined tip.

**File lists.** The file list in a step's section 3 is the planned shape and the basis of
its size estimate, not a fence. A step may also change a file that its list does not name
when the file is one of these:

1. a table that every new saved field enters: `agent/internal/codescan/wire_native.go`,
   `scan/internal/analysis/saved_wire.go` and the `registered_kinds` tests of the analysis
   package, the Agent's `codescan` package and the report package;
2. a test file for the step's own new code;
3. a file that a parent step of this bundle created for the same part.

Each such file gets one line of why in the run log and in the pull request. Any other
unlisted file, of another area or of another step's behavior, is out of scope: the stop of
the step's section 5 holds, and the lead records it and asks the owner.

**Build and test.** Use [contributor verification](../../../docs/contributing.md#verification),
including changed-file formatting, `gofmt -l audit agent scan cmd tools internal`, `go vet ./...`,
`go build ./...`, `go test -race ./... -count=1` and the listed non-race follow-ups.
Run `go run ./tools/mdlint -base "$BASE"` on committed changes. Record exact results,
reviewed golden differences and measured before/after costs. No step hands off a failing gate.

## Review record

Independent reviewers inspected the documents, example pages and code sequentially.
All used GPT-6.3 Astra with high reasoning. The detailed working record stays local.

| Review | Finding and response |
| --- | --- |
| Correctness | Added environment qualifiers, concrete application membership, tests for uncertain route matches, missing renderer test files and packet compatibility at both cutoffs. Existing judged scope and access evidence stay untouched for replay. |
| Report for people | Overlapping groups hid the unique caller count. Added a complete roster, distinct return targets and unknown reach wording. Retained the three-part structure. The examples depend on scripts, so their implementation is unsuitable for the standalone report. Review used HTML and data because local browser access was blocked. Live accessibility and print checks belong to 03. |
| Maintainability | Kept framework names inside adapters, separated old fold prose from new messages and bounded setting rosters. Covered the review log reader and version-specific notices. Retained the closed v1 format to keep existing clients working. |
| Memory and speed | Found three preparations per fresh bundle, repeated page walks and a legacy wrapper list that can exceed the reader budget. Specified one fresh preparation, indexed rosters, visible jumps without full filtering and separate stress lanes. Kept the wrapper wire format for compatibility and require explicit evidence of its limits. |
| Repeat correctness | Added function context for local items without cards and reserved bounded middleware comparison rows in v2. Explicit pre-middleware entry projections keep registration chains out of SARIF results and invocation data. |

The next three paragraphs record reviews of 2026-12-16. The step 07 they name is the
withdrawn set of framework adapters.

The independent follow-up review of step 07 found that two assignments to a Django
URL list can both produce entries. Require the effective registration before attaching
middleware. It also tightened external package evidence and excluded Symfony tags
directed to other dispatchers. The sample audit is still future implementation evidence.

The cross-document review separated the settings total from its app-wide subtotal,
made registration wording consistent even when a callback may never run, and clarified
when all three framework samples are required. The six example checks remain in place.

The final correctness review confirmed the six capture counts. It found that even
empty middleware lists can change saved test fixtures and that selection can remove a
setting's carrier. Step 07 now permits only verified fixture changes. Steps 01 and 05
cover both selections and prohibit inventing a replacement record.

All material findings have been addressed in the contracts. These reviews cover the
documentation. Runtime checks and before-and-after results belong to implementation.

**Revision of 2026-12-17** (architect: Claude Fable 5.2, lead: Claude Opus). The design was
checked against `stage` at `fef2aa39` and against the owner's rule on general detection.

| Review | Finding and response |
| --- | --- |
| Code drift | 268 commits since the contracts. Function entries and routes known by their form are new kinds of entry. Corrected names, file lists and tests in 01 and 02, and the count of test captures. |
| General rule | The former step 07 asked Go to know the registration names of three frameworks, and the former 06 added collection inside the Express and Next.js readers. Replaced by one collector, 06, its presentation, 07, and an optional closed question, 08. The packet no longer fixes a list of framework phases. |
| Repair order | Cards, broad settings and registered functions state the entries behind them and their outcomes, in the report and the packet. |
| Honesty of evidence | No application is held out. The rule that reserved one was replaced by the held-out check. The review that tightened the three adapters is historical: those contracts are withdrawn. |

Review pass 1 of the revision (Claude Fable 5.2) found 8 rocks, 11 pebbles and 2 sand
grains. All were fixed: counts hold only the entries of the two ties, and the NestJS example
says what 06 and 07 give; the first collection case is defined by its exclusions; an entry's
own handler is no registration of it; the GraphQL fixtures and the packet shape are written
out; every limit has its words; 08 covers the packet; the held-out check has a pass rule.
Decision 14 is open for the owner.

Review pass 2 (Claude Fable 5.2) found 4 rocks, 8 pebbles and 1 sand grain. All were fixed:
one exclusion by span and one depth rule in 06, `is_the_handler` and a bounded
`every_entry` in 08 with checks against over-count, the packet's optional keys named in 05,
words for reduced counts and selections, and owner gates for the sample refreshes. The owner
decided decision 14 the same day: three parts, as on the mock-ups, and the page takes the
mock-up's look, colors included ([design](design.md#first-screen-and-order), 01, 03 and 07).

Review pass 3 (Claude Fable 5.2) found 3 rocks and 9 pebbles. All were fixed: 08 asks with
groups of entries built from saved facts and counts only a chosen group, with a table of the
fifteen answer pairs; each record shows its own saved protection answer and a protection line
only whether it runs, with per-line protection deferred to issue 340; `repair_order` has three
kinds, each record in one item; a route gap is Review at its route with its own ID and
selector; the index has its command, rank and order; and the look has a check in 01.

The layout recommendation, accepted by the owner for the first implementation, followed
(`39c69894`): one row per place, problems counted once by the `zazzlesProblem/v1` key, one
grid of eight columns for the three parts, “Entries behind it” and “Shown elsewhere”
(decision 18; six outcome columns since issue 350). The lead then put settings in the repair list as a fourth kind, `setting`,
ranked first (`5450422f`).

Review pass 4 (Claude Fable 5.2) found 1 rock, 12 pebbles and 1 sand grain. All were fixed:
one rule decides the item of every record (setting group, else saved card, else innermost
registered definition, else route); `repair_rank` orders by kind, then entries and worst
outcome; setting items have a `setting:v1:` ID and their work IDs in the index; the
protection answer covers every saved value; a folder group takes its deepest common folder;
06 validates `group`; 01.7 checks the columns; and 07.4 fits the route gap bound.

The overlap that passes 3 and 4 found (which item holds a record inside a registered function)
was settled by decision 19, delegated by the owner to the architect: the item of a record is
its home, and a registration is never an owner. The view card, `fn:v1:` items, null counts on
cards and the place kind `included_file` are gone.

Review pass 5 (Claude Fable 5.2) found 1 rock, 5 pebbles and 1 sand grain. All were fixed:
step 07 saves the cards that exist only by ties (rule 4), so SARIF, the key and every reader
follow one saved card; the card condition reads “two or more entries behind the operation”
everywhere; a card's `entries_total` is the union, with sources apart; the single-mount
setting is named in the rule. The owner asked for the one-home rule in the user
documentation: steps 01, 03, 05 and 07 add it to “Where each problem is shown”.

Review pass 6 (Claude Fable 5.2) found 1 rock and 9 pebbles. All were fixed: one definition
of an eligible operation serves rules 2, 3 and 4 (design 2.5), and rule 4 saves a card for
every eligible operation and adds no other case; SARIF counts the union and keeps the earlier
key in `scan.previousProblemKeys`; a rule 3 report has the homes of rule 2; 08 allows a home
to change only by a chosen group; each entry stands once on a card; `entry_sources` has a
shape; the guide wording is true at each step; 07 has a rule 4 step and a new estimate. The
owner set a checkpoint after 05 (Delivery order).

Review pass 7 (Claude Fable 5.2) found 1 rock and 8 pebbles. All were fixed: the packet
never rejects a record for its saved protection string, reads the assessment first and
carries an unknown string as “not judged” (05 section 4); a file list is the planned shape
with three named exceptions, not a fence (implementation gates); 02 and 03 are stacked on
their parents; the checkpoint's three scans and its record are defined; 03 orders the
settings part and names its columns; 05 states nothing of 07 as built and reads the page
pin of 04; “Shown elsewhere” counts setting groups; an eligible operation is counted over
the selected entries.

Review pass 8 (Claude Fable 5.2) found 1 rock and 4 pebbles; as the fifth pass with a rock
after the fourth, it was a checkpoint, and the owner chose to simplify. All were fixed: a
setting group has one definition, the one 03 built (design 2.5), and the packet's `setting`
item, its index line and the page pin of 04 use its key, `setting:` and its hash, in place
of the second recipe with `setting:v1:`; a setting whose scope is not recorded is the group
of its one problem; the protection answer is never printed without the record's status
when they differ in meaning; `types` names the three steps of the primary type; 04 states
which Agent tests change; the `worst` of a route gap is `review`. With the fix the owner set
one owner per meaning (design 2): Code Scan defines the check answer, the outcome, the
primary type, the problem key and the setting group key once, in `internal/scanmeaning`,
and the Agent calls them; step 05 documents the finding status and the check answer in the
Code Scan guides.

Review pass 9 (Claude Fable 5.2) found 4 pebbles. All were fixed: the owner package takes
saved values, so the setting home and the name of a setting without reliable coordinates move
to `internal/scanmeaning`, and what the Agent still computes over saved rows is held equal by
the pins of 04.7, which gain a capture with two such settings; `scanmeaning.AnswerWords` gives
the words of an answer and whether the status is printed with them, which ends the family of
passes 4, 7, 8 and 9; `TestProtectionWordsHaveMeaning` lives in `scan/internal/judge`, resolves
types and takes the choices of a copied answer; the three package lists name the new package.
With the fix the owner set decision 20: older reports are not read.

2026-12-19 · [Issue 350](350-result-columns.md#4-decisions) reserves rule 3 for six outcomes.
Registration checks use rule 4 and cards based on ties use rule 5. Historical review notes retain their original numbering.

2026-12-19 · Review pass 1 · Delivery order and completion now specify the checkpoint on 350 C, the later Agent walkthrough and one approved refresh.

2026-12-21 · Owner direction · Four detection steps join the bundle: 13 (no limit on login attempts), 10 (options of a
call, in two parts), 12 (cross-site change) and 11 (route checks). The delivery order, rule 1, the slice table, the user
documentation table and the owner decisions name them. 09 keeps headers and deployment. One fork on step 11 is open.

2026-12-22 · Owner amendments · 07 gives one card per function and shows a problem in middleware also without known
routes; route gaps left 07 for 11. Decisions 14, 17 and 19, the slice table and the guide table follow.
