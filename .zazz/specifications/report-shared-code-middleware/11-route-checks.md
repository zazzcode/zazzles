# 11 · Route checks: missing beside neighbours, or too weak for the route

Shared code in Code Scan results · A and B · 2026-12-21. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-route-checks` to `stage`, human merge
only. **Proposal: it is built when the owner asks for it, and merged only when its paid check
passes.** Lead with bounded contributors, local series log, no tracker.

**One owner fork is open** ([section 10](#10-open-questions), set F). It is asked when this step
is specified for building.

## 0. Capability

### Why we need this

Two weaknesses about who may use a route are invisible to
[07](07-middleware-report.md#4-decisions), which compares no routes.

- **A route lacks the check its neighbours have.**

  ```js
  app.patch('/products/:id/reviews', requireLogin, update)
  app.post('/products/reviews', requireLogin, create)
  app.put('/products/:id/reviews', replace)        // no check
  ```

- **A route's check is weaker than what the route does, or it has none.** Example: a list of all
  accounts that asks only for a login where an administrator role is needed.

An application that hangs all its routes on one object and gives its checks by path can have no
gap under the bound of 07. The comparison by path is this step.

### What changes

Go selects the routes to ask about, from saved facts. In a judged scan each selected route gets
one request with one closed question.

```text
Is what runs before this route's handler enough for what the handler does?
answer:  lacks_a_check_it_needs | check_is_weaker_than_the_route_needs | enough | public_by_design | cannot_tell
needs:   login | role | ownership | other        (only with the first two answers)
```

The first two answers give a Confirmed vulnerability of the type missing authorization when the
handler and everything that covers the route were read whole, otherwise Review. `enough` and
`public_by_design` give no finding. Go never decides that a check is enough. An offline scan
sends nothing and shows the fact that selected the route.

### Review model

One independent pull request against `stage` after 07 has landed. It adds a model request, so
it is reviewed alone, with its paid check. It is independent of [10](10-call-options.md),
[12](12-cross-site-change.md) and [13](13-login-attempts.md) and is built last: it has the most
requests and the most uncertain answers, so its free count is read first. See
[branch ownership](README.md#pull-requests) for the base, the estimate and the cap.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates), the
[rules for steps 10 to 13](README.md#rules-for-steps-10-to-13) and
[performance](00-performance.md#7-test-strategy).
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract) and
[07-middleware-report](07-middleware-report.md#4-decisions). The route gap, its bound, its ID and its selector `gap_ids` left 07 on
2026-12-22 (owner); where this file still says “of 07” for them, this step owns and builds them.
Read [requests to the decision model](../../standards/decision-model-requests.md),
[how far to trace](../../standards/tracing.md#how-far-to-trace),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md), the
[authorization guide](../../../docs/scan/analysis/authorization.md), the
[mass assignment guide](../../../docs/scan/analysis/mass-assignment.md) for the field census and
[credentials and live model calls](../../../AGENTS.md#credentials-and-live-model-calls).
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold and
strategy. **Every existing model request keeps its exact bytes.** The new request has its own
purpose and is counted apart.

This step is a named exception to [rule 1](README.md#rules-for-every-implementation), as 08 is.
It adds these things and changes no other:

- one request purpose;
- findings of the existing type missing authorization, Confirmed or Review, on selected routes;
- one fact line on a selected route.

The bound of 07, the collector of 06, every existing access fact and every existing request stay
as they are.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing
   finds the pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

For this step the rule means: Go selects routes and collects what covers them. A covering
function that was not read, such as a package call or a factory Go could not follow, is sent as
its call line and import lines with the limit stated. The answer can then be `enough`, but the
result is never Confirmed.

**A protection holds for its own claim only.** A neighbour's check says nothing about this
route. `enough` closes only this question for this route. The existing access analyzers still
judge each operation. `enough` never gives Protected.

**Go names no framework, library or model.** Go knows “user or role data” from the field
census, which takes roles from evidence and never from a field name.

**Warning sign.** A route is selected by one of three sets (section 4). A fourth set found in
review is the warning sign: stop and ask whether the question settles it.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests). Paths
are relative to the repository root. `A` means `scan/internal/analysis`, `J` means
`scan/internal/judge`, `R` means `scan/internal/report`, `C` means `agent/internal/codescan`.
M means modify and N means new. The [file-list rule](README.md#implementation-gates) applies.
About 30 counted files.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `A/{route_checks,route_checks_test}.go` | Cover, neighbours and the three sets, from the saved rows, the census and the saved storage facts. |
| M | `A/{registrations,registrations_test}.go` | The fact line of a selected route, beside the rows of 07. |
| M | `scan/internal/{langjs,langpy,langphp}/` storage readers, with tests | Only to save every stored read of a handler, by the existing storage forms, when the free count shows the need (section 4). |
| N | `J/{route_checks,route_checks_test}.go` | The request, the answer, its floor and the result. |
| M | `J/{bundle,accounting}.go` | Send and count the new purpose. Existing purposes untouched. |
| N | `scan/internal/guidelines/` entry for the question, with its version | The fixed question text and answer choices. |
| M | `R/{registrations,registrations_test,findings,findings_test}.go` | The fact lines, “check judged enough (model answer)” and the words of each result. |
| M | `C/{registration_context,registration_context_test}.go`, `agent/cli/scan_packet_v2_test.go` | The Agent computes the same selected routes; the packet's `gap_ids` return them with their set. |
| N | `scan/cli/route_checks_test.go`, `scan/cli/testdata/route-checks/` | Stub journeys, request parity and the fixtures of three languages. |
| M | `docs/scan/detection-capabilities.md`, `docs/scan/analysis/{authorization,node-inputs}.md`, `docs/scan/{python-support,php-support,interpreting-results,decision-models,findings-schema}.md`, `docs/agent/code-scan-evidence.md` | The two scenarios, their limits and what the question costs. |

**Excluded** · No change to the bound of 07 or to its route gaps. No field census for Python. No
question for every route. No status from Go. No request that chooses the owner of a created
record: that is [issue 427](https://github.com/zazzcode/zazzles/issues/427). No retry or
fallback beyond the existing transport rules. No refresh of published samples.

## 4. Decisions

### What Go computes

- **Covered.** A function covers a route when it is in the route's own lines, or when a
  registration row on the same object has a string literal as first argument that is the route's
  path or a leading part of it. Go does not decide the order in which they run. The lines are sent.
- **Neighbours.** Two routes are neighbours when their paths are equal after the parameter
  segments are taken out. `/products/:id/reviews` and `/products/reviews` are neighbours. Only
  routes are compared. A path built at run time has no literal and is never a neighbour.
- **A route is selected when it is in at least one of three sets.** One route gives one request,
  also when it is in two sets.

  | Set | Grammar or saved fact |
  | --- | --- |
  | **N · Neighbours have a check, this route has not** | A project function covers at least two, and more than half, of the route's neighbours of the same direction, and does not cover it. The direction is changing, for any method but GET, HEAD and OPTIONS, or reading |
  | **A · The route touches the account model** | A stored read or write reached from the route's handler, or the saved record of a generated route, is on a stored model or table that has a field with the census role `credential`, `login_identifier` or `role_source`. Covered or not |
  | **F · Fixed content, no check, no input** | No function covers the route apart from those registered for every route of its object, the handler reads no request value, and it sends a file or stored rows |

- **Set A is how Go knows “user or role data” without a name** (owner, 2026-12-21: the question
  whether a check is strong enough is asked for routes that touch user or role data). The
  security-field census gives a field a role from evidence: a setter that stores a digest, a
  column that a query compares with a digest, the field a login provider reads. The stored model
  with such a field is the account model. The owner accepts the cost: more requests and more
  `cannot_tell`.

  Rejected: asking the model for every route whether it touches user data. That is one request
  per route before the real question, and the answer would rest on names. Rejected: dropping
  routes whose every access is the session user's own row. That would be Go deciding that a
  check is enough. It is kept only as a narrowing step when the free count is above its bound.
- **Where the census cannot be resolved,** set A is empty for that model and the route's fact
  line says so (`security_fields_unresolved`).
- **A stored read in a handler must be a saved fact.** Today a read is saved where an existing
  analyzer made a record. The free count shows how many routes that leaves out. The collectors
  may then be widened to save every stored read of a handler, by the existing storage forms only.
- **A selected route is not a finding.** Offline it is shown as 07 shows a fact without a
  status, for example “`requireLogin` is registered for 2 neighbouring routes by path, not here”
  or “reads the stored model `User` (fields with a census role: `password`); check not judged”.

### The closed question

- **One request per selected route.** It carries the route's registration line and handler, and
  for a generated route the saved resource record with the line that makes it. It carries every
  registration row that covers the route, with the head and body of each project function up to
  the existing size limit and the import lines of each package call. For set N it adds the
  neighbours' registration lines, at most eight with the cut stated, and the function they have.
  For set A it adds the model's fields with their census roles and the saved access: read,
  write, selected by the request, all rows, or the session user's row. For set F it adds the
  file path or the model as written. The sets are stated as facts. No sentence argues for caution.
- **The answers and their results.**

  | Answer | Meaning | Result |
  | --- | --- | --- |
  | `lacks_a_check_it_needs` | Nothing checks the caller, and the handler acts for a user, changes data or returns data that is not public | **Confirmed vulnerability**, missing authorization, when the handler and every covering row were sent whole. With a limit: **Review**. For a route in set F alone: **Review** at most |
  | `check_is_weaker_than_the_route_needs` | A check runs, and it proves less than the route needs. `needs` says what is missing | **Confirmed vulnerability**, missing authorization, such as “the check proves a login; the route needs a role”, on whole text. With a limit: **Review** |
  | `enough` | The covering functions or the handler check what the route needs | No finding. The row says “check judged enough (model answer)”. Never Protected |
  | `public_by_design` | Such as a product list or a login form | No finding |
  | `cannot_tell`, or an answer below the existing confidence floor | | **Review**, “found by comparison” |

- **A generated handler is not whole text.** A route that a library generates from a model has
  no handler in the project. Its saved resource record is sent, and the result is Review at
  most. Why: code that was not read is a limit. Section 10 names this as a point the owner may
  change.
- **One claim, one finding.** Where an existing missing authorization finding sits at the same
  route for the same thing, such as `needs: ownership` beside an object-level record, the new
  one is not added. Issue 427 owns “the request chooses the owner of a created record”. This
  step owns “the route lacks a check or its check is too weak”.
- **The report and the Agent compute the same selected routes** from the saved rows. The
  packet's `gap_ids` return them with their set.
- **Cost is visible.** The run accounting shows the number of these requests apart.

**Limits, stated in the user docs.**

- **Python has no field census yet.** The census exists for JavaScript and PHP. Set A gives no
  route in Python, and 11.U says partial with that reason. Sets N and F work in Python. The
  follow-up is the Feature “a security-field census for Python”, the same one that
  [13](13-login-attempts.md#4-decisions) names. It is not part of this step.
- A role that the code never names cannot be found missing.
- A path built at run time is never a neighbour.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Paid requests need the owner's word for this check, use `gemini` with `gemini-decision-1` unless
the owner names another, and are counted before they are sent. Only publish a draft with owner
permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the pass rules, the free count, the paid check and its count, local log and final commands |
| Reader of the sample, for the free count | Calls each of 20 selected routes “clearly public by design” or not, from the source alone |
| Labeller, before any request | A hand label of the answer and `needs` for every selected route of the check, from the source alone |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for the open fork of section 10, an
unresolved decision, a changed byte in an existing request, a changed access fact, a failed pass
rule, three consecutive failures of the same test or contract drift. Record the issue and
obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 11.1 | Neighbours, cover and the three sets are exactly those of section 4 on fixtures in three languages: a prefix registration, a parameter segment, a group with exactly half covered (not in set N), a row with a limit, a model with and without a census role, an unresolved census (not in set A, and the fact line says why), a handler that reads a request value (not in set F). | `TestRouteCheckSets` |
| 11.2 | With the local stub each answer gives exactly its result of section 4. A limit turns Confirmed into Review. A generated handler gives Review at most. Set F alone never gives Confirmed. An existing missing authorization finding for the same claim suppresses the new one. Offline: the fact line only. | `TestRouteCheckAnswers` |
| 11.3 | The report and the Agent compute the same selected routes from the saved rows. The packet's `gap_ids` return them with their set. | `TestPacketV2RouteChecks` |
| 11.4 | Every existing request body is byte for byte the pinned one. The new requests are counted under their own purpose. The route gaps of 07 and every access fact are unchanged. | `TestRouteCheckParity` |
| 11.5 | The free count and the paid check of section 7 passed, with their tables and the count of requests in the pull request. | Count and paid check record |
| 11.6 | The held-out result passed under the rule of the held-out check, or the pull request says “held out: failed” or “not held out”. Neither of the two is a pass: acceptance then needs the owner's recorded word. | [Held-out check](00-performance.md#held-out-check) |
| 11.U | [Supported scenarios](../../../docs/scan/detection-capabilities.md#supported-scenarios) rows: “A route without the check of its neighbours”: supported on one object (07) and by path (11). “A check that is present but too weak for the route”: supported with a decision model for routes that touch the account model, JavaScript and PHP; partial for Python (“no field census yet”) and for routes that touch no account data (the words that the fork of section 10 settles). “Coverage boundaries” says: a role that the code never names cannot be found missing. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| 11.D | A reader knows what “found by comparison” means, that `enough` is a model answer and protects nothing, and why a result is Review. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| 11.P | Requests, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 11.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Count first, at no cost

**The pass rule, written before the count.**

1. These three routes of juice-shop are selected, each in its set: the PUT route of the product
   reviews at `server.ts:661` in N; `GET /api/Users` at `server.ts:391` in A; the premium route
   at `server.ts:680` in F.
2. At most 60 selected routes for one application, and at most a quarter of its routes. Above
   that, narrow by a saved fact, never by a name: first set A to accesses that are selected by
   the request or that read all rows.
3. A reader calls at most half of a sample of 20 selected routes “clearly public by design”.
4. The count of routes whose handler reads a stored model with no saved read fact is reported.

Then count, on the [15 applications](README.md#rules-for-steps-10-to-13) and from 07's saved
reports: selected routes per application and per set, with 07's route gaps beside them;
juice-shop in a row of its own, against its 229 routes. The free measurement of
[06](06-middleware.md#7-test-strategy) already reports the comparison by path, computed by hand
for three groups of routes.

Estimate from the source read for this plan, to be replaced by the count: on juice-shop about 3
routes in N, about 30 in A and about 8 in F. That is about 40 requests, 17% of the routes, and
10 to 15 new Review results. Without set F it is about 32 requests. The plan did not check
whether the list route of a generated resource has a saved read fact. The count checks that first.

### The paid check

Proposed, not requested. It needs the owner's word. `gemini` with `gemini-decision-1`.

**The pass rule, written before any request.**

1. **Labels first.** A labeller writes the answer and `needs` for every selected route of the
   check from the source, before a request is sent. The labels are not changed afterwards.
2. **Gaps are found.** Every labelled gap gets one of the two finding answers with the labelled
   `needs`.
3. **Few false findings.** Of the routes labelled enough or public, at most one in ten gets a
   finding answer, and none is Confirmed. This measures the costly mistake: the model guesses a
   policy that the owner of the application never had.
4. **Safe twins.** Each safe twin in the fixtures, the same route with the role check added,
   gets `enough`.
5. **Nothing else moves.** No existing finding, status or request differs from the run without
   the question.
6. **Cost.** At most 180 requests for the whole check. Report the number sent, the time and the
   share of each scan.

Scope: all selected routes of juice-shop, vulnerable-node, VCX-nestjs-key and vuln-symfony, and
the fixtures; vuln-django-play-plus for sets N and F only. A failed point means the step is not
merged.

**Expected on juice-shop** (to be measured, not promised): the PUT route of the reviews, the
challenge forgedReview, gets `lacks_a_check_it_needs` with `needs: login`, Confirmed on whole
text. `GET /api/Users`, the challenge adminSection, gets `check_is_weaker_than_the_route_needs`
with `needs: role`, Review, because its handler is generated and its check is a package call
behind one project function. The premium route, the open half of premiumPaywall, gets Review at
most.

**Generalization test.** The same rule, with no change in Go, gives the same result for these forms.

| Set | JavaScript | Python | PHP |
| --- | --- | --- | --- |
| N | Three routes under one path, two with a login function in their lines | Three views under one path group, two with a login mark; a prefix registration on a sub-application | Route attributes on controller methods where two of three name a guard attribute; a route declared outside a group with a middleware list |
| A | A list route of the account model with a login check only; its twin with a role check | The same view, partial until a census exists | A controller action that returns all users, with a logged-in rule only; its twin with a role |
| F | A route that sends one fixed file, no check | A view that returns one fixed file | A script that reads one fixed file and prints it |

Fixtures are synthetic. Each form uses three providers, one of them a made-up package. Use the
local HTTP stub for every automated test. Pin the request bodies of the parent by use ID before
the first change, as in every step. Use
`go test ./scan/internal/judge ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Obtain the owner's answer to the fork of section 10. Write the free pass rule.
2. Build cover, neighbours and the sets behind `TestRouteCheckSets`. Count. Check the pass rule.
   Widen the stored reads only when point 4 of the count shows the need.
3. Pin the parent's request bodies. Fail `TestRouteCheckAnswers` and `TestRouteCheckParity`.
4. Build the request and the answer with the stub. Render the words. Add the Agent's part.
5. Write the labels. State the count. With the owner's word, run the paid check once.
6. Update the guides. Run parity, performance, the held-out check and the gates.

## 9. Definition of done

- [ ] The owner asked for this step and answered the fork of section 10. The free count and the paid check passed and are recorded.
- [ ] Every section 6 row has passing evidence. Existing request bytes are unchanged.
- [ ] Public guidance ships with this change.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

**Open owner fork: set F.** It is asked when this step is specified for building. Until then the
contract is written with the default, (a).

The owner put a route that serves paid content with no check in scope, and scoped the question
to routes that touch user or role data. Such a route sends one fixed file and reads no model, so
set A cannot hold it. Only set F reaches it, and there the model has only the words of the path
and the directory of the file to go on.

| Choice | Effect |
| --- | --- |
| **(a) Keep set F with Review at most.** The default | The route is asked about. About 8 more requests on juice-shop. A wrong answer on a page that is public on purpose costs one Review row. The open route shows as Review, not as found |
| (b) Set F with Confirmed on whole text | The open route can become found. A public page that the model calls private becomes a false Confirmed vulnerability. The paid check would have to prove that this is rare |
| (c) Drop set F | Fewer requests and no guess from names. The open route stays a stated limit: “a route that serves fixed content with no check is not judged” |

**Other points.**

- **A generated handler.** The plan gives Review at most (section 4). The existing mass
  assignment record treats the saved resource record as the place of a generated route. The
  owner may decide that this record counts as whole text; `GET /api/Users` could then be
  Confirmed. Default: Review.
- **The Python census** is a separate Feature (section 4).
- **More Review rows.** The owner accepts them. The count states how many.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 11 after each phase. Include the owner's answer to the
fork, the pass rules as written before the runs, the labels, each count of paid requests,
deviations, evidence locations and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 11 in the assigned sibling checkout at its root on report-route-checks.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/11-route-checks.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope, the owner's request for this
step and the owner's answer to the fork of section 10 before editing. Copy "How far to
trace" from section 2 into every brief of an agent that changes or reviews the sets or the
question. Start with section 8: the free pass rule and the count. Use the local stub for
all tests. Write the labels and the paid pass rule before any paid request, state the
number of requests, and send them only with the owner's word, once, with gemini and
gemini-decision-1. Verify every criterion on the combined tip. Dispatch a fresh, explicitly
modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row. Check that no existing request or
access fact changed, that Go never decides a check is enough, that no answer gives
Protected, that set F alone never gives Confirmed, and that no framework, library or model
is named in Go or in the question. Return PASS or FAIL with evidence per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner direction · New step. A comparison by path beside the bound of 07, and one
closed question on selected routes. The owner added the question whether a check is strong
enough for routes that touch user or role data, and accepts more requests and more
`cannot_tell`. Set F is an open fork with the default Review at most.

2026-12-23 · From 07 · “Similar routes without it” (07.4) left the page of 07 and belongs here. It compared
only the lines of routes on one object, and listed routes that name the function in another way: a default
parameter (`Depends(check)`), an alias, an inline function that calls it. A list of such routes needs what this step
reads anyway: the code that covers each route.
