# 350 M · One entry for each way to a route

Shared code in Code Scan results · A · 2026-12-21. The project owner is the deliverable owner.
One tracked contract, one future draft from `report-mount-identity` to `stage`, human merge only.
**Built at the owner's request** (session 13, 2026-12-21). Building and checking it sends no request
to the decision model. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A route that is written on a router has two possible paths: the router's own, and the one it has after
the router is mounted.

```js
// routes/erase.js
router.post('/', eraseAccount)         // own path: POST /
// server.js
app.use('/dataerasure', router)        // the route that runs: POST /dataerasure
```

An older build recorded both for one sample: `POST /` and `POST /dataerasure`, each with its own
records. The current build records only the mounted one. A comparison of two judged runs then showed
seven records as lost, and a person had to prove by hand that nothing real was gone.

**What was verified for this plan** (2026-12-21, the D2 build, free scans of the 15 applications,
three synthetic Node fixtures and three Python ones):

| Question | Result |
| --- | --- |
| Were the seven records duplicates? | Four were: the same input-validation records exist on the mounted entries. Three were XSS records at the render calls, on the unmounted copy only. |
| Did the unmounted copy hold a real finding? | No. On the mounted entry the template is found. The render call of the form page became two records at the template's outputs, both Review. The result page prints no request value: the private answer key lists it as a safe case, and the file read through the same call is still Confirmed. |
| Does any of the 15 applications still show a route twice, once without its prefix? | No. No two entries share a registration and differ only by a prefix. |
| Is the rule pinned by a test? | In Node, mostly. `TestMounts` pins the records of 18 forms of mounting for two providers, one of them invented, and so that no unmounted copy exists. No test pins that a mounted entry keeps the records it has when its file is scanned alone, and no test of this rule exists for Python and PHP. |
| Is a path without its prefix ever shown with nothing that says so? | Yes, in Node. A router that is handed to a function which mounts it keeps its own path, and no saved fact says that a prefix is missing. Python says it with the gap `route_mount_unresolved` for a router mounted twice or not at all, but not for a prefix that is not literal text: that prefix is left out with no gap, as the [Supported scenarios](../../../docs/scan/detection-capabilities.md) table says since pull request 412. |
| Can the comparison of two saved reports tell a folded duplicate from a lost record? | No. It matches entries by name, so an entry that is gone looks the same in both cases. |

So the behavior for the sample is right today. What is missing is the rule as a contract, its tests,
one silent case and a comparison that explains such a difference by itself.

### What changes

1. **The rule is written down and tested** in JavaScript, TypeScript, Python and PHP (section 4, rule M).
2. **The silent case says so.** A Node route whose router is handed to code that was not read gets
   one saved fact: its path can lack a prefix. The fact is shown, not sent to the model.
3. **The comparison of two saved reports matches entries by their registration,** not by their name,
   and lists the records of a duplicate reading one by one (section 7).
4. **A Python router with two or more read mounts gives one entry per mount** (owner, M.8), as Node
   and the generated Python routes already do.
5. **A Python prefix that is not literal text gives the existing gap** `route_mount_unresolved`, at a
   mount and where the router is made. Today it is left out with no gap.

In Node and PHP no finding, status, model request or ID changes. Python changes only as
[What may change](#what-may-change) permits.

### Review model

One independent pull request against `stage`. It needs no paid request. It may be built before
[06](06-middleware.md): 06 counts the entries on an object, and this step pins what one entry is.
The judged confirmation of the bundle runs once, after [07](07-middleware-report.md), as the owner
decided on 2026-12-21: middleware is completed before any paid run.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order) and
[implementation gates](README.md#implementation-gates). Read
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[following more code only adds records](../../standards/tracing.md#following-more-code-only-adds-records),
[keep proven facts in the record](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record)
and [values of a route](../../../docs/scan/analysis/node-inputs.md#values-of-a-route).
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, status, judgment, evidence, fold and strategy on
the same source. **Every model request keeps its exact bytes.** No new request. The only exceptions
are the Python changes that [What may change](#what-may-change) lists. The one new saved fact is
optional, never sent to the model, and both readers validate it in the same pull request
([rule 2](README.md#rules-for-every-implementation)).

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing finds the
   pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

A protection holds for its own claim only. A prefix that was read says where a route is. It says
nothing about a login on the way.

**Warning sign.** When the change needs a list of all the ways in which code can mount a router, and
a review finds one more way, stop. The way that is not read gets the saved fact of section 4, not a
new reader.

## 3. Scope

**Approved shape** · One pull request. Paths are relative to the repository root. M means modify and
N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M, N | `scan/internal/langjs/router_mounts_test.go`, `scan/internal/langjs/route_identity_test.go` | A third provider in `TestMounts`. New: the records of a route scanned alone and mounted, the IDs on the same source, and the saved fact. |
| N | `scan/internal/langpy/route_identity_test.go`, `scan/internal/langphp/route_identity_test.go` | The same rule in the forms that these languages have, the Python changes of M.8 and the pins of the silent prefixes left for later. |
| M | `scan/internal/langjs/router_mounts.go`, `scan/internal/langjs/express_routes.go`, `scan/internal/langjs/general_routes.go` | The saved fact of a router that is handed to code that was not read, set where the entries of a place are made, beside `noteOpen`. |
| M | `scan/internal/langpy/routes.go`, `scan/internal/langpy/dynamic_registrations.go` | One collector of the mounts of a router for decorated and generated routes; one entry per mount (M.8); the gap for a prefix that is not literal text. |
| M | `scan/internal/analysis/entries.go`, `scan/internal/analysis/entry_validation.go`, with tests | The field `http.prefix_unread` and its validation. |
| M | `scan/internal/judge/entry_context.go`, with a test | The request is built from a copy of `http` without the fact, so that it is shown and never sent. |
| M | `scan/internal/report/entries.go` and the Agent's packet entry (`agent/internal/codescan/packet_tables.go`, `packet_impact.go`, `wire_scan.go`, `wire_evidence.go`), with tests | Both readers validate and show the fact. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json`, `.zazz/architecture/saved-results.md` | The new saved field and the packet field that shows it. |
| M | `docs/scan/analysis/node-inputs.md`, `docs/scan/findings-schema.md`, `docs/scan/interpreting-results.md`, `docs/scan/python-support.md`, `docs/scan/detection-capabilities.md`, `docs/agent/code-scan-evidence.md` | The table row that says “nothing” today, the field, what a reader does with it, the Python mounts, Supported scenarios row 4 and the packet field (M.U). |
| M | `.zazz/evaluation/juice-shop-detection-guide.md` | The control row for server templates, written by the evaluator, so that the tracked key holds it. |

Tables that every new saved field enters (`saved_wire.go`, `wire_native.go` and the `registered_kinds`
tests) change only when the field needs it, by the [file-list rule](README.md#implementation-gates).

**Excluded** · No new reader for a way to mount. No change to PHP behavior. No change to Python
beyond M.8 and the prefix that is not literal text. The other prefixes that are left out with
nothing that says so are pinned with today's behavior and fixed in one small follow-up pull request
that uses the same saved fact: a Python router mounted on a router (the outer prefix is not joined),
the Python reader of routes without a framework (`general_paths.go`), and a PHP group whose prefix is
not text (`general_routes.go`). No change to which login a route has. No merge of two entries that
are two real ways to one route. No refresh of published samples.

## 4. Decisions

- **Rule M, for every language.**
  1. **One entry for each way that is read.** A way is the chain of mounts from the outermost
     object to the router. The path of the entry is the prefixes of the way and then the route's own
     path. A router with two mounts gives each route twice. That is two real addresses, not a duplicate.
  2. **No unmounted copy.** When one way to a router is read, no entry has the router's own path alone.
  3. **Never silent.** When the way is not read, or not wholly, the entry is still made, with the
     path that is known, and a saved fact says what is missing.
  4. **A mount moves records, it does not remove them.** Every record that the route has when its file
     is scanned alone exists on each mounted entry, at the same place and of the same kind. The one
     exception is a record that is replaced by named records with the same fact: a render call whose
     template is found once the application is known gives the records of the template's outputs.
     The test names each such replacement.

  *Why:* an entry is what a person can call. The route's own path is no address once a prefix is known.
- **The identity of an entry is its registration and its way,** as today: the place of the line that
  registers the route, and for a mounted route the place of the innermost mount and the prefix. It
  holds within one revision of the source. This step changes no ID and adds a test that fails when
  one moves on the same source.
- **The silent case in Node gets a saved fact, not a gap.** The condition is one rule of the
  grammar, with no list of callees: the entry's place has no mount, and a name that resolves to its
  router stands in the arguments of a call or `new` that is not read as a mount of it, in any file
  that the mount reader reads and for any provider. Three calls do not count: a read mount of the
  router, a call that registers a route (it hands over handlers, which the route reader reads), and a
  call of a function of the project that the scanner reads with the router, because it follows the
  parameter (the Express application passed to another file) or because the function hands the
  parameter to no call of its own. When there are several, the first in file order and then source
  order counts. Inside such a function the parameter is the router that the call passes, so routes
  written on the parameter get the fact of that router when one of its ways has no read mount. The entry then carries `http.prefix_unread`: one evidence of the kind
  `router_handover`, the place of that call. The words in the report are “The path can lack a
  prefix: the router is handed to code that was not read.” A call such as `console.log(router)`
  counts too: a list of harmless callees would be the warning sign of section 2. A router with one
  read way and one call that is not read gets no fact, since its entries have their prefix. A router
  whose own prefix is not read keeps the gap `dynamic_path` alone. The login reader's “has a use that
  is not read” is not reused: it counts an export and `app.listen(80)`, has no place and knows
  Express only.
- **The fact is shown, never sent.** The request of a record is built from a copy of the entry's
  `http` without `prefix_unread`, and a judge test holds that the request bytes are the same with and
  without the fact.
  *Why not the gap `route_mount_unresolved` that Python has:* a gap of an entry is part of every
  request of the records below it, and this kind blocks a log finding. It would change request bytes
  and could move a confirmed log finding to Review. A fact that is saved and shown changes neither.
  The owner can choose the gap instead ([open questions](#10-open-questions)).
- **A router that nothing mounts gets no fact.** An application object is such a router too, and Go
  names no framework to tell them apart.
- **A Python router with two or more read mounts gives one entry per mount** (owner, M.8). Each
  copy gets the instance and an ID suffix of the object it is mounted on, exactly as generated
  Python routes do today, and the evidence `mount_binding` of its mount. A router mounted once, or
  not a router, keeps its entry, its ID and its bytes. Two applications that mount one router at
  one path give two entries (lead, by the precedent of Node and of generated routes).
- **A Python prefix that is not literal text gives the gap** `route_mount_unresolved`, at a mount
  and where the router is made, also for the generated routes (one collector of the mounts of a
  router serves both). The entry keeps its ID and the path that is known. When a router has read
  mounts and a mount that is not read, each read mount gives its entry without the gap, and one
  more entry with the known path carries the gap for the rest. A router mounted twice or not at all
  with no prefix read keeps today's single entry and gap.
- **Owner fork 1, built as decided and counted.** A router handed to code that was not read gets
  the fact also when it is the application itself, as in `new http.Server(app)`: then every route
  written on it says that its path can lack a prefix. A fixture holds this case. The lead counts the
  entries per application in the free comparison and asks the owner whether to keep it.

### What may change

| Class | Entry, use and finding IDs | Requests | Saved findings |
| --- | --- | --- | --- |
| Node and PHP, every entry | None change | Byte-identical, none new | Only `http.prefix_unread` on the Node entries of the rule above |
| Python route on a router with one literal mount, or on an application | None change | Byte-identical | Nothing |
| Python router with two or more read mounts, decorated routes | The one entry (last prefix, with the gap) is replaced by one entry per mount with new IDs; the uses and findings below get new IDs | New requests per copy, unless folded; none of them carries the gap | Listed entry by entry in the pull request |
| Python route behind a mount or a made-with prefix that is not literal | None change | One more entry gap; a log finding can go to Review | Listed entry by entry in the pull request |
| Python generated routes | None change, except where a mount that was skipped with nothing that says so becomes visible: then one more entry with the gap | Same | Same |

Nothing else. No request golden is edited. Any other moved ID or changed byte is a stop.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
No paid request. Only publish a draft with owner permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the free comparison, local log and final commands |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a changed
byte in a request, a moved ID, a failing Python or PHP pin, three consecutive failures of the same
test or contract drift. Record the issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| M.1 | A router with one route, mounted once, gives one entry with the prefixed path and none with the own path, for three providers, one of them a package that the scanner has no code for. Mounted twice it gives two entries, nested it gives the joined path. | `TestMounts`, with a third provider |
| M.2 | Scanned alone and scanned mounted, the route has the same records by kind and place. Each record that exists only when scanned alone is in the test's list of replacements, with the records that replace it. | `TestRouteIdentityKeepsRecords` |
| M.3 | A router handed to a function that mounts it gives one entry with its own path and `http.prefix_unread` at that call. A router with a read mount and a router that nothing mounts have no such fact. An application handed to a web server that was not read gets the fact on its own routes (owner fork 1). The request of a record is byte-identical with and without the fact. | `TestRouteIdentityPrefixUnread`, the judge test of the request without the fact |
| M.4 | The Python and PHP fixtures give one entry for a mounted route and none with the own path. A way that is not read gives the existing gap, also a Python prefix that is not literal text, at a mount or where the router is made. The prefixes left for the follow-up are pinned with today's behavior. | `TestRouteIdentity` in `langpy` and `langphp` |
| M.5 | On the 15 free applications every entry, use and finding ID, every status and every request body is identical to the parent's, apart from what [What may change](#what-may-change) permits for Python. The differences in saved findings are the new field and those Python changes, and the pull request lists each entry that has them. | Free comparison, section 7 |
| M.6 | Both readers accept a report with the fact, reject one where its place is not source evidence of the kind `router_handover`, and show the sentence of section 4: the scanner's report beside the entry, the Agent's packet in the entry table. A report of another version gets the rescan message. | Reader tests |
| M.7 | The comparison of the two judged runs of the sample gives no lost record: four records folded into the mounted entries, three listed with their replacement or their answer-key row. | Comparison record |
| M.8 | A Python router with two read mounts gives two entries, one per full path, each with the records of its handler, and no `route_mount_unresolved` gap for them. A mount that is not read still gives the gap. The free comparison lists every new entry. | `TestPythonRouterTwoMounts`, comparison table in the pull request |
| M.D | A reader knows what “The path can lack a prefix” means and what to check. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| M.U | The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table and the language pages state what this step supports: a mounted router and a prefix that was not read. Each changed cell says supported, partial with its reason, or not covered. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| M.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) |

## 7. Test strategy

**Fixtures are synthetic.** Each holds one router, one route with one dangerous call and one render
call, and a file that mounts the router. No name of a sample enters a fixture.

**The comparison of two saved reports.** The test-only comparison script of
[350 section 7](350-result-columns.md#comparison-with-the-parent) gets two steps before it calls a
record lost.

1. **Match entries by registration.** Two entries are the same when the file and the text of the
   registration line and of the handler are equal. An entry that only gained a prefix is then
   “renamed”, whatever its name.
2. **Name a duplicate reading.** When two entries of the older report have one registration, and
   the newer report has one of them, the other is a duplicate reading. Each of its records is
   compared with the records of the entry that stays, by kind, finding type and place. A record that
   is found is “folded”. A record that is not found is listed with “investigate”, and a person
   writes down the record that replaces it or the answer-key row that covers it.

A record is lost only when neither step explains it. For the sample this gives four folded records
and three listed ones: the render call of the form page, replaced by two records at the template's
outputs, and the two render calls of the result page, covered by the control row for server templates.

**Free measurement.** Run the 15 applications with the parent and with the tip, guarded, one at a
time. Count the Node entries that get the fact, by application, and list each Python entry that is
new or gained a gap. State the counts before review. Measure the scan time of the largest Node
application with the parent and the tip ([00](00-performance.md)): the rule reads the arguments of
calls that stand alone as statements, which the mount reader skips today.

Use `go test ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp ./scan/internal/analysis ./scan/internal/judge ./scan/internal/report ./agent/internal/codescan -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Pin the parent's free outputs and request bodies of the 15 applications.
2. Write the fixtures. The third provider in `TestMounts` and `TestRouteIdentityKeepsRecords` are
   expected to pass on the parent: they pin what is built. Report any that fails before changing code.
3. Fail `TestRouteIdentityPrefixUnread`. Add the fact, the wire and both readers.
4. Extend the comparison script. Run it on the two judged runs of the sample.
5. Update the guides and the tracked answer key. Run the free comparison and the gates.

## 9. Definition of done

- [ ] The owner asked for this step.
- [ ] Every section 6 row has passing evidence. No request byte and no ID moved.
- [ ] Public guidance ships with this change.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- **Where the fact of a missing prefix lives: decided** (owner, 2026-12-21). A saved field that is
  shown and not sent, as planned. Not the existing gap (it would change request bytes and need a
  paid check) and not a documented limit only.
- **Two ways in Python: decided** (owner, 2026-12-21). A Python router with two read mounts gets one
  entry per mount, as in Node, instead of one entry with the last prefix and the gap. It is in scope
  of this step (M.8). It adds records; the free comparison lists each new entry, and a judged scan
  may send more requests where the copies are not folded.
- **The application handed to a web server: open** (owner fork 1). As decided, `new http.Server(app)`
  gives the fact to every route written on `app`. Built that way, with a fixture; the lead asks the
  owner with the free count in hand whether to keep it, or to give no fact to an object that other
  routers are mounted on.
- **The other silent prefixes: decided by the lead** (2026-12-21). Pinned here with today's behavior,
  fixed in one small follow-up pull request with the same saved fact (section 3, Excluded).

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest commits
before resuming. Append under 350 M after each phase: the fixtures, the free counts, the comparison
record, deviations and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 350 M in the assigned sibling checkout at its root on report-mount-identity.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/350-router-mount-identity.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware series log.
Confirm path, branch, parent, standards, scope and the owner's request before editing. Copy
"How far to trace" from section 2 into every brief of an agent that changes or reviews route
reading. Start with section 8: pin the parent, then the fixtures. Send no paid request. Verify
every criterion on the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff, repeat the
focused checks and assess each acceptance row. Check that no request byte and no ID changed, that
no framework is named in new Go code and that the fact is true of the line it cites. Return PASS
or FAIL with evidence per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner request at the 350 checkpoint · New proposal. The seven records that a judged
comparison showed as gone were verified as a duplicate reading of one router, removed before issue 350.

2026-12-21 · Design check of session 13 and lead decisions · Sections 0, 2, 3, 4, 6, 7 and 10. The
text that said Python stays as it is predated the owner's M.8 and now follows it, with the exact
permission of [What may change](#what-may-change). The Node condition is one rule of the grammar,
not the login reader's (which counts exports and knows Express only). The fact is kept out of
requests by a copy of `http` in the judge, with a byte test. A Python prefix that is not literal
text gives the existing gap (the silent case of pull request 412), built in its own commit before
M.8 with one collector of mounts. Two Python applications that mount one router at one path give two
entries. The other silent prefixes are pinned and left for a follow-up. Owner fork 1 is built as
decided with a fixture and counted. Section 3 names every file, among them the judge, both Python
route files, both schemas and the guides of M.U.
