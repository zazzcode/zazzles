# Shared code in Code Scan results and reports

## Why we need this

**Show a shared problem once. From any route, show how that problem affects this caller.**

### DVWA · One shared PHP helper serves 25 routes

Suppose you open `/about.php` in the [DVWA PHP sample](../../../docs/samples/dvwa/README.md).
The report points to `dvwaHtmlEcho()`, a helper that renders pages. Is the problem
specific to the About page? The [saved scan](../../../docs/samples/dvwa/findings.json.gz)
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
The [published scan](../../../docs/samples/juice-shop/findings.json) leaves two questions open.

- At `lib/webhook.ts:18`, is the destination of the outbound request appropriate?
- At `lib/webhook.ts:40`, could logging the webhook URL expose a credential?

The scan records 70 uses at the first line and 42 at the second. One card for `notify()`
shows both questions and lists the 42 routes once. The reader can check each caller's
evidence without treating 112 records as 112 separate vulnerabilities.

### What changes for readers and the repair Agent

| Part | What changes | Where to review it |
| --- | --- | --- |
| A · Saved scan results and repair Agent | Record the enclosing function or method, its shared operations and their callers. Carry those relationships into a compact repair packet. | [Research](research-scan-data.md), [data contract](design.md#2-data-contract) and [packet](design.md#agent-packet) |
| B · Report for people | Explain each problem once. Show which problems belong to the route and which it shares. Keep the same membership in HTML, text and SARIF. | [Page design](design.md#4-the-report-for-people) and [other outputs](design.md#5-other-outputs) |

### What changes inside the scanner?

The current scan can record the same operation for many callers without preserving
which method contains it. **The scanner changes how it relates, saves and checks those
records. The rules that decide whether a problem exists stay the same.**

- **Record relationships.** Capture definition locations, setting scope and middleware
  registrations while the language adapter still has the source open.
- **Build the result once.** Index recorded operations and callers, choose one place to
  explain each problem, and reuse that result across outputs. Validate the saved links
  independently in the scanner and the Agent.
- **Measure the cost.** Compare elapsed time, peak memory and output sizes before and
  after each change. Look for repeated work that can be removed.
- **Preserve existing findings.** With the same source and inputs, steps 01–07 preserve the
  existing findings, judgments and model requests. A new caller relationship or a change
  in the number of displayed problems does not mean a new finding. Step 08 remains an
  outline for a separate decision.

### How well do we recognize shared code today?

**Keep the exact-location rule. Improve how the scanner identifies the enclosing
function and check which callers it records.** In [six saved test captures](research-scan-data.md#how-well-does-code-scan-recognize-shared-code-today)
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
- **Middleware.** Suppose `GET /orders` and `GET /orders/:id` both register
  `requireLogin`. Show the registration on both routes and link to its definition.
  A problem recorded inside that callback follows the same rule as other shared code.
  Registration alone creates no finding and cannot tell us whether the callback ran.

Steps 02–05 deliver shared functions, cards, exports and repair context. Step 01 handles
the settings exception before assigning records to cards. Steps 06–07 add middleware.
The original finding IDs, statuses, evidence and decision requests stay intact.

## What the six examples should prove

Counting cards alone could hide a caller or give it another caller's outcome. Use these
examples to review the design. The linked acceptance points name the checks to run during
implementation. The counts describe the reference examples, never matching rules.

| Example | Expected result | Acceptance points |
| --- | --- | --- |
| 1 · One helper, different outcomes | `getFromCookie()` has 12 callers. Keep 11 Confirmed and one Review. From `ANY /reset` go directly to its own Review evidence. | [03.2 and 03.9](03-shared-cards.md#6-acceptance-criteria) |
| 2 · Two lines in one function | `notify()` has one definition, two problems and 42 callers listed once. Selecting one item in the Agent reveals both lines without selecting other work. | [02.3](02-functions.md#6-acceptance-criteria), [03.3](03-shared-cards.md#6-acceptance-criteria), [05.1](05-agent-packet.md#6-acceptance-criteria) |
| 3 · Different values at one line | `dvwaHtmlEcho()` keeps 83 records for 25 routes, including overlapping origins and outcomes. `/about.php` links to its own result. | [03.4, 03.8 and 03.9](03-shared-cards.md#6-acceptance-criteria) |
| 4 · Settings | Move four broad settings out of `/admin`. Keep `/ftp` local and carry the deployment qualifier to the Agent. | [01.1–01.4](01-app-wide-settings.md#6-acceptance-criteria), [05.2](05-agent-packet.md#6-acceptance-criteria) |
| 5 · Middleware | Keep the two lines in `requireApiToken` together. Show where `requireLogin` is registered and defined without claiming what it checks. | [05.3](05-agent-packet.md#6-acceptance-criteria), [06.5–06.6](06-middleware.md#6-acceptance-criteria) |
| 6 · Wrapper | `asyncHandler` wraps 64 routes. The 118 handler records keep their own homes. | [03.6](03-shared-cards.md#6-acceptance-criteria) |

**Check the whole journey.** For example 2, trace the saved uses through the two
[reader checks](04-saved-cards-and-sarif.md#6-acceptance-criteria). Reconcile the same
112 IDs across HTML, text and SARIF. Expand the packet references for those two lines.
Only the requested item is selected. A different result for one caller must survive the
round trip. Repeat the reader checks with missing legacy data and a damaged current index.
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
| What will the public guides explain? | [User documentation by step](#user-documentation-with-each-change) and the [walkthrough](#user-guide-walkthrough) |
| How do we know the change helped? | [Measurement protocol](00-performance.md) and the acceptance tests in each linked specification |

One draft from `report-shared-code-middleware` to `stage` contains the work bundle
and the planning skill and template guidance used to describe it. The draft contains
no product implementation. Step 07 includes three full specifications.
Implementation requires a later assignment. Only the owner merges.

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
| [06 · Middleware](06-middleware.md) | The handler alone does not explain which middleware is registered. | Rule 3 adds Express and Next.js registration facts and carries them into v2. | A route shows its recorded chain. Shared registrations link to callers and, where supported, folder comparisons. |
| [07 · Further frameworks](07-other-frameworks.md) | Python hooks and PHP listeners attach to routes in different ways. | Extend rule 3 through three independent adapters after 06. | Show each recorded registration at its request or controller phase. |
| [08 · Headers](08-security-headers.md) | A proxy can set a header that the application never mentions. | Outline for a separate decision on missing header evidence after 01. | One qualified settings result where warranted, with unknown deployment behavior visible. |

Read 01 and 02 as independent inputs. Settings are useful immediately. Definition identity solves
the ambiguity of assigned functions. Let both land before 03 so it has one base. Exercise the
projection before persisting it. This separates navigation review from compatibility review.
05 consumes that index and upgrades the installed guidance once. Splitting access into an early
packet would force a second migration. 06 then extends an established representation.
[07](07-other-frameworks.md) uses that contract for three independent adapters.
[Flask](07a-flask.md), [Django](07b-django.md) and [Symfony](07c-symfony.md) can land
in any order after 06. This lets Django wait for a representative project without
delaying Flask or Symfony. Only 08 remains an outline.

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
when 06 lands. Link to these sections from the [Code Scan guide](../../../docs/scan/README.md#read-and-use-the-result).
Keep field definitions in the [JSON reference](../../../docs/scan/findings-schema.md).
Users should be able to answer the following questions without opening a specification.

| Step | Reader question | What the guide must show |
| --- | --- | --- |
| 01 | Why did a setting move out of my route? | Show settings discovered in the scanned application, their scope and uncertainty. Contrast a deployment option with one directory mount and explain filtered scans. |
| 02 | Why does the saved function differ from my route handler? | Show an enclosing method, its source range and an unknown definition in the JSON reference. Describe the current outputs accurately until 03 lands. |
| 03 | Why is this shared and what do I check next? | Walk from totals to a card, a caller's different outcome and back. Show the reverse journey from a route. Explain the counts, filters, printed and script-free views, copies, wrappers and partial coverage. Update the index, glossary and CLI example. |
| 04 | Why do I see fewer SARIF results than JSON records? | Follow the same two callers through HTML, text, JSON and SARIF. Show where to find the per-caller evidence and what older exports retain. |
| 05 | Why does the repair packet mention other routes? | In the [Agent guide](../../../docs/agent/code-scan-evidence.md), distinguish selected work from context, omitted callers and individual verification. |
| 06 | What does a middleware row mean? | Explain why a registered callback matters to a route. Show phase, order, source, uncertainty and links to other routes. Distinguish a registration from a problem inside it. Update the scan index, glossary, CLI example, Next.js and Agent guidance. |
| 07a–c | Which registrations can my framework show? | Each adapter adds one supported example and one limit to its framework guide, with a link from the common explanation. Describe only adapters present on the merged branch. |

### User guide walkthrough

A matching heading alone cannot show that the instructions work. For each `.D` check,
use `doc-check` and [documentation hygiene](../../standards/docs-hygiene.md). Start at the
public guide for that slice, follow its links and reproduce its example with the slice's
own test output. Record the guide section, input, expected and actual answer and evidence
in the run log. Confirm the guide explains **what was recorded, why Code Scan shows it,
what to do next and what remains unknown**. Check old output where the wording changes.
Remove superseded instructions in the same change. Keep historical qualifications where
older reports differ. Run the [documentation gates](#implementation-gates), including
`go test ./tools/docguard -count=1`. Missing or misleading guidance fails the slice.
Step 00 measures the work and 08 remains an outline. Neither ships new user behavior.

## Pull requests

A reviewer needs to see the result of each change on its own, especially when a change
adds data that older reports lack. Keep each writer and both readers together. Separate
adapters can ship independently once the shared format has landed.

The first row is the entire current deliverable. [PR slices](../../standards/pr-slices.md#plan-the-slices-before-implementation)
and [size settings](../../settings.yaml) apply per base. Estimates exclude fixtures. 00 is recurring verification and 08 is an outline.
The rows after Documents describe future implementation only. Performance evidence belongs with each measured PR.

| Slice | Branch | Base | Est. counted | Requires | Boundary check | State of `stage` after merge |
| --- | --- | --- | ---: | --- | --- | --- |
| Documents | `report-shared-code-middleware` | `stage` | 19 | Owner review | 15 bundle documents, planning skill and two specification templates, links and lint | Design, contracts and measurement protocol only |
| 01 | `report-settings` | `stage` | 38 | Documents and baseline | Scope round trip and request parity | Settings separated, rule 1 and packet v1 |
| 02 | `report-functions` | `stage` | 33 | Documents and baseline | Four language forms, both readers | Definition references available independently of 01 |
| 03 | `report-cards` | `stage` | 25 | 01 and 02 merged | ID partition and accessible links | New HTML and text, old JSON membership and SARIF |
| 04 | `report-card-index` | `report-cards` | 49 | 03 | Corruptions, SARIF membership and export parity | Rule 2 checked, old packet still usable |
| 05 | `report-packet` | `report-card-index` | 29 | 04 | Old and compact packets, installed guidance | v2 available, no inferred middleware |
| 06 | `report-middleware` | `report-packet` | 60 | 05 | Rule 3, old reports, uncertain chains | Both audiences get Express and Next.js registrations |
| 07a | `report-flask-hooks` | `stage` | 12 | 06 merged and a pinned positive Flask sample for acceptance | App versus blueprint reach and mount ambiguity | Adds Flask request hooks to the report and v2 |
| 07b | `report-django-middleware` | `stage` | 11 | 06 merged and a pinned positive Django sample from the owner for acceptance | Settings profile and URLconf binding | Adds configured Django request middleware |
| 07c | `report-symfony-listeners` | `stage` | 11 | 06 merged and a pinned positive Symfony sample for acceptance | Listener phases and project boundary | Adds Symfony request and controller listeners |

Each adapter needs a real project demonstrating a supported registration. The current
controls do not demonstrate one. Select Flask and Symfony examples and use the planned
owner-provided Django project. Until each is pinned, continue independent fixture work
and leave that adapter's sample audit and acceptance pending.

Each 07 row adds only its own support to whatever siblings have landed. No sibling
changes the common wire format. Reconcile overlapping adapter files and guides against
current `stage`. Rerun all landed siblings and the 06 controls. On the last sibling
repeat [00](00-performance.md) against the original base.

Estimates include the listed non-fixture paths even where some parity checks may stay
untouched. At the size warning in 06, check the green boundary after native readers and
registration facts. Plan to separate the remaining output integration if substantial.
If only a small final set remains, record why keeping the packet and guidance together
is easier to review. Apply the base's cap and obtain owner agreement for a new slice.

01 owns the first optional findings additions. 02 owns separate fields on the same schema.
Whichever sibling lands second reconciles shared schema, fixtures and reader hunks against
updated `stage`. Run both suites together. 03 owns the evaluator, 04 its saved encoding,
05 the v2 packet, 06 the middleware extension. Review the lower layer before stacking.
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
    A->>V: 06 rule 3 registrations
    A->>V: 07a, 07b and 07c add producers independently
    V->>R: Entry facts and links
    V->>P: Definition and order when recorded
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
| 9 | The chosen examples guide structure. The shipped page must work without JavaScript. |
| 10 | A directly openable file reached through one other page belongs with that page, with a direct-access note. |
| 11 | A setting specific to one route stays there. |

The owner included Flask, Django and Symfony in the work bundle and kept the missing
header proposal as an outline. Every slice begins with the problem it solves.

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
| Middleware without problems? | Use folded factual lists. Registration alone gives no verdict. |
| Two including pages? | Use the ordinary shared rule because there is no unique owner. |
| One card, one repair? | A card coordinates work. Work IDs, evidence and verification stay individual. |
| Packet compatibility? | Explicit v2 alongside v1. New data cannot fit the closed v1 schema without breaking existing clients. |
| Version conflict? | 04 takes rule 2. 06 takes rule 3 and supersedes the unbuilt 06c contract. |
| Neighbor lists and caps? | One roster per folder and bounded examples. Keep full membership in the report and state packet omissions. |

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

1. Preserve entry, invocation, use and finding IDs for the same source, statuses, assessments,
   strategies, evidence and exact model requests. Keep folds and links on disk. Compare
   work IDs on the same bytes only. No new analysis decisions, paid requests or manifest keys.
2. Keep the scanner's projection authoritative. Both readers validate new fields in the same
   PR. Run a common mutation corpus and check native, legacy, absent, empty and future cases.
   The Agent cannot import `scan/internal`. A malformed known rule never silently downgrades.
3. Test with synthetic source and local stubs. Sample names and counts belong only to
   independent acceptance measurements. Reserve one application unused during development
   before changing code. Keep pinned sources read-only and results private. Do not infer a
   judged split from unjudged output. Preserve original reports for replay.
4. Use [00](00-performance.md) for every step, including an unchanged-output control.
   Investigate avoidable work and report accepted costs. No evidence may be dropped for speed.
5. Keep framework syntax in adapters. Coordinate overlapping adapter changes with the owner.
   No adjacent cleanup, output refresh of published samples or broad evidence deduplication
   ([issue 256](https://github.com/zazzcode/zazzles/issues/256)). These have separate risks and owners.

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
and report counted, fixture and generated totals. Keep changes within the step's listed files.
Verify the lower contract again on the combined tip.

**Build and test.** Use [contributor verification](../../../docs/contributing.md#verification),
including changed-file formatting, `gofmt -l audit agent scan cmd tools`, `go vet ./...`,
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
