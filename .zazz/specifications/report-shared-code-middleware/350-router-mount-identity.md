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
2. **The silent case says so.** A Node route whose router is handed to code that was not read,
   together with a second router or application of the project, gets one saved fact: its path can
   lack a prefix. The fact is shown, not sent to the model.
3. **The comparison of two saved reports matches entries by their registration,** not by their name,
   and lists the records of a duplicate reading one by one (section 7).
4. **A Python prefix that is not literal text gives the existing gap** `route_mount_unresolved`, at a
   mount and where the router is made. Today it is left out with no gap.

One entry per mount of a Python router (M.8) was built here and is taken out again (owner,
2026-12-21): four review passes each found one more way in which the object of a mount is no
outermost application. It is a step of its own, “Python: one entry per mount chain”
([follow-ups](#follow-ups)). A Python router with two or more mounts keeps its one entry with the gap.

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
| N | `scan/internal/langpy/route_identity_test.go`, `scan/internal/langphp/route_identity_test.go` | The same rule in the forms that these languages have, the Python router with two mounts as before this step, with a time bound, and the pins of the silent prefixes left for later. |
| M | `scan/internal/langjs/router_mounts.go`, `scan/internal/langjs/express_routes.go`, `scan/internal/langjs/general_routes.go`, `scan/internal/langjs/route_rows.go` | The saved fact of a router that is handed to code that was not read, set where the entries of a place are made, beside `noteOpen`. `route_rows.go` by the file-list rule: the one predicate of a loop that `rowsOf` and the pass over the calls both ask (review pass 3). |
| M, N | `scan/internal/langpy/routes.go`, `scan/internal/langpy/dynamic_registrations.go` | One collector of the mounts of a router for decorated and generated routes; the gap for a prefix that is not literal text. |
| M | `scan/internal/analysis/entries.go`, `scan/internal/analysis/entry_validation.go`, with tests | The field `http.prefix_unread` and its validation. |
| M | `scan/internal/judge/entry_context.go`, with a test | The request is built from a copy of `http` without the fact, so that it is shown and never sent. |
| M | `scan/internal/report/entries.go` and the Agent's packet entry (`agent/internal/codescan/packet_tables.go`, `packet_impact.go`, `wire_scan.go`, `wire_evidence.go`), with tests | Both readers validate and show the fact. |
| N | `scan/cli/testdata/prefix-unread/mutations.json`, `agent/cli/scan_packet_prefix_unread_test.go` | One corpus of valid and invalid reports that both readers apply, and the packet of a saved report with the fact, read through the Agent's command. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json`, `.zazz/architecture/saved-results.md` | The new saved field and the packet field that shows it. |
| M | `docs/scan/analysis/node-inputs.md`, `docs/scan/findings-schema.md`, `docs/scan/interpreting-results.md`, `docs/scan/python-support.md`, `docs/scan/detection-capabilities.md`, `docs/agent/code-scan-evidence.md` | The table row that says “nothing” today, the field, what a reader does with it, the Python mounts, Supported scenarios row 4 and the packet field (M.U). |

The control row for server templates in `.zazz/evaluation/juice-shop-detection-guide.md` belongs to
the comparison record of M.7. The evaluator writes it with that record; this pull request's diff
does not hold the file until then.

Tables that every new saved field enters (`saved_wire.go`, `wire_native.go` and the `registered_kinds`
tests) change only when the field needs it, by the [file-list rule](README.md#implementation-gates).

**Excluded** · No new reader for a way to mount. No change to PHP behavior. No change to Python
beyond the prefix that is not literal text; no entry per mount of a Python router (M.8, a step of its own). The other prefixes that are left out with
nothing that says so are pinned with today's behavior and fixed in one small follow-up pull request
that uses the same saved fact: a Python router mounted on a router (the outer prefix is not joined),
the Python reader of routes without a framework (`general_paths.go`), and a PHP group whose prefix is
not text (`general_routes.go`). No change to which login a route has. No merge of two entries that
are two real ways to one route. No refresh of published samples.

## 4. Decisions

- **Rule M, for every language.**
  1. **One entry for each way that is read.** A way is the chain of mounts from the outermost
     object to the router. The path of the entry is the prefixes of the way and then the route's own
     path. In Node and PHP a router with two mounts gives each route twice. That is two real
     addresses, not a duplicate. In Python this holds for a router with one mount: one with two or
     more keeps one entry with the gap (below) until [issue 444](https://github.com/zazzcode/zazzles/issues/444).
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
- **The silent case in Node gets a saved fact, not a gap.** The condition is three closed rules of
  the grammar, with no list of callees and no list of argument forms.
  1. **The call names two objects of the project that hold routes** (owner, 2026-12-21, the
     quieter rule). A prefix exists only where a router is hung on another object. The router
     counts wherever its name stands inside the arguments of a call or `new`, at any depth up to
     the body of a function written there: in an object, a list, a condition, a spread or a call,
     and through a name that stands for a list or an object. The second object stands inside the
     arguments too, or is the object that the call is made on, as in `mount(app, sub)` and
     `parent.attach('name', sub)`. It must not be mounted below the first, which could not carry it.
     An object holds routes when a route is registered on it or a router with routes is mounted on
     it, on itself or on a parameter that stands for it, or when the package that makes it makes
     such an object: an application without a route of its own beside a router of its package
     (review pass 3; no framework is named, and the two Express predicates of pass 2 are gone).
     A call that gets one such object alone gives no fact: `new http.Server(app)`,
     `http.createServer(app)`, `console.log(a)`.
  2. **A function of the project reads the router only when every place where its body names the
     parameter is the object of a member access,** as `s` in `s.get(path, handler)`. Any other
     use hands the router on, and the call counts like a call of a package. Inside the function
     the parameter is the router that the call passes, so routes written on the parameter get the
     fact of that router.
  3. **A name stands for the router as far as the scan reads the router of a mount that is written
     at the same place** (review passes 2 and 3): one reader of values serves both, and what it
     does not read is a limit of both. A member, as `this.app`, is a name. A name that a loop
     gives its value is read row by row: `for (const r of [a, b]) { mount(app, r); }` and
     `[a, b].forEach((r) => mount(app, r))`. A parameter of a function of the project stands for
     each object that a call passes for it, also through the parameter of another function: with
     `function keep(r) { pkg.mount(app, r); }` and `keep(a)`, the routes of `a` get the fact at
     `pkg.mount(app, r)`. Two objects that are passed for one parameter are never both in the
     call, so they are no two objects. A mount of the parameter that the mount reader reads
     gives the router no prefix until the parameter is bound in its own file
     ([follow-ups](#follow-ups)), so it is a handover and is cited (review pass 3, rule M.3).
     When a call names the router itself and another names a parameter that
     stands for it, the first kind counts, whatever the order in the source.

  Two calls do not count: a mount of the router that the mount reader reads on an object of the
  project, and a call that the mount reader reads as a route on such an object (the router is
  then a handler of that route). A mount on an object that the project does not make, as
  `plugins.mount(app, sub)`, is such a handover when rule 1 holds. When there are several calls,
  the first in file order and then source order counts. The fact goes to every way whose
  outermost object is handed over: the router itself when nothing mounts it, and each router
  mounted on it (rule M.3, “not wholly”). Each of the two objects inside the arguments gets it,
  since the scanner cannot tell which is hung on the other. The entry then carries
  `http.prefix_unread`: one evidence of the kind `router_handover`, the place of that call. The
  words in the report are “The path can lack a prefix: the router is handed to code that was not
  read.” A router whose way starts at a read mount on an object that is not handed over gets no
  fact, since its entries have their prefix. A router whose own prefix is not read keeps the gap
  `dynamic_path` alone. The login reader's “has a use that is not read” is not reused: it counts
  an export and `app.listen(80)`, has no place and knows Express only.

  *Documented limits.* A package that owns the application and gets the router alone,
  `pkg.register(sub)`, gives no fact ([issue 424](https://github.com/zazzcode/zazzles/issues/424));
  the Supported scenarios row says partial with that reason. More give no fact, are named in
  the Node guide and are pinned as `NO, LIMIT` in `TestRouteIdentityPrefixUnread`: a router
  that one call stores in a member and another call hands over (the value reader does not
  follow a member that a function writes); the object that the call is made on, which is the
  second object and never the one that is handed, so in `r.attachTo('admin', app)` only `app`
  gets the fact (`r.attachTo(app)`, one object alone, is read as a mount without a path); an
  application without a route of its own whose package makes no object with routes, as Koa
  beside `@koa/router`; and the forms that the value reader of rule 3 does not read (another
  name for a parameter, a rest parameter, a list made inside the function or behind a call, a
  named function that a list calls, a function inside a loop that the list does not call, a
  parameter passed on through more than four functions, the routers past the 128 elements
  that a loop reads). The limit “a function of the same file gets it alone and hands it on
  with the application” of review pass 1 is closed by rule 3. A router that a function of the
  same file gets as a parameter and mounts with a read call,
  `function keep(r) { app.use('/v', r); }`, says the sentence at that call until the binding
  of a parameter in its own file gives it the path ([follow-ups](#follow-ups)). Without a
  path, `function keep(r) { app.use(r); }`, the call adds no prefix and gives no fact (review
  pass 4). This rule reads the form of the call, and review pass 5 found both of its edges.
  Too wide: the path is whole only when the object of the mount has no prefix itself, and
  `function keep(r) { b.use(r); }` with `app.use('/api', b)` shows `/b` for `/api/b` with no
  fact. Too narrow: `const add = (s, r) => { s.use(r); }` with `add(app, a)` and
  `function keep(r) { app.use(mark, r); }` add no prefix and say the sentence. No third
  condition is added: it would be one more form of pebble 4 of pass 3 and pebble 5 of pass 4.
  The cause is the parameter that is not bound in its own file, so the three forms are pinned
  (`NO, LIMIT` and two `LIMIT`) for that follow-up. None is worse than the parent, which shows
  these paths with nothing.
- **The fact is shown, never sent.** The request of a record is built from a copy of the entry's
  `http` without `prefix_unread`, and a judge test holds that the request bytes are the same with and
  without the fact.
  *Why not the gap `route_mount_unresolved` that Python has:* a gap of an entry is part of every
  request of the records below it, and this kind blocks a log finding. It would change request bytes
  and could move a confirmed log finding to Review. A fact that is saved and shown changes neither.
  The owner can choose the gap instead ([open questions](#10-open-questions)).
- **A router that nothing mounts gets no fact.** An application object is such a router too, and Go
  names no framework to tell them apart.
- **A Python router with two or more mounts keeps its one entry with the gap** (owner,
  2026-12-21; M.8 is taken out). Its decorated routes get the prefix of the last mount that names
  one and `route_mount_unresolved`, whatever the mounts are made on, as before this step: no
  entry, ID or path of such a router differs from the parent's.
- **A Python prefix that is not literal text gives the gap** `route_mount_unresolved`, at a mount
  and where the router is made, also for the generated routes (one collector of the mounts of a
  router serves both). The entry keeps its ID and the path that is known. A generated route,
  which has a copy for each mount with a text prefix today, gets one more entry with the known
  path and the gap for the mounts that are not read; such a mount was skipped with nothing that
  said so. A dictionary splat (`**options`) at a mount or where the router is made can hold the
  prefix, so the mount is not read, unless the call names the prefix itself: Python refuses a
  keyword that is given twice (review pass 6). `None` where the router is made is no prefix;
  at a mount or as the path of a namespace it counts as not literal (pinned, a follow-up).
- **Only an object that holds routes below an application can have a Python prefix that is not
  read:** a Blueprint, a router, a namespace. An application has none, so its options
  (`FastAPI(**settings)`) and an argument that is not text give no gap, and its routes are as
  on the parent (review pass 5, rock 1).
- **Owner fork 1: decided** (owner, 2026-12-21). Built first as the wide rule: any router handed
  to code that was not read got the fact, also the application handed to a web server. Counted on
  the free comparison, that was 163 of 183 HTTP entries of one sample and 17 of another, all at
  one line that adds no prefix. The owner chose the quieter rule of two objects above. A fixture
  holds that `new http.Server(app)` and `http.createServer(app)` give no fact.
- **Why M.8 is not built here** (review passes 1 to 4). A copy without the gap claims that its
  path is whole, so the object of the mount has to be the outermost object of the way. The builds
  asked this of the object (“is it made as a router”, “is it known as an application”, “does a
  call have it with a second object”), and each review found one more way to make, name or hand
  on the object; the last rule also read what functions return and took minutes on a function
  that calls itself (pass 4, rock 1). That is the warning sign of
  [section 2](#2-invariants-and-cross-branch-contract). The follow-up starts from the other side:
  an entry comes from a chain of mounts that are read.

### Follow-ups

Found in review pass 1, older than this step or outside [What may change](#what-may-change). Each
is its own small pull request. Two are filed as issues: the documented limit (424) and one entry
per mount chain (444).

| Follow-up | Today, pinned or skipped here | Why not here |
| --- | --- | --- |
| A generated Python route on a mounted Blueprint loses every gap of its registration (`copy.gaps = nil`) | Pinned in `TestRouteIdentity` (`langpy`): mounted, the entry has no `python_decorator_unresolved` | It adds a gap to requests of such routes: needs its own row and a Python comparison |
| A Node route written on the parameter of a function of the same file does not get the prefix of the router that the call passes; a router that such a function mounts on its parameter with a read call keeps its own path and says the sentence at that call (review pass 3) | `TestRouteIdentityParameterInItsOwnFile` (`langjs`) holds the wanted path and is skipped; `a read mount of the parameter of a function of the same file` holds the sentence. The edges of the mount without a path (review pass 5) are pinned in `TestRouteIdentityPrefixUnread`: `NO, LIMIT: a read mount of the parameter without a path on a router with a prefix` and the two `LIMIT` cases after it | Entry names and IDs of such routes change: needs the 15-app comparison |
| Packet v1 `same_operation` keeps the first 64 peers by work ID, which depends on the digest of the findings file | Not changed | Changes the v1 order once |
| The other silent prefixes: a Python router mounted once on a router, or once on an application that another one mounts (review pass 3); generated Python routes of a Blueprint that is mounted on routers, on a parameter or on a mounted application (a copy for each mount on a name of the file, no gap, while a decorated route of the same Blueprint keeps the gap; review passes 2 and 3); the Python reader without a framework; a PHP group whose prefix is not text; `None` as the prefix of a Python mount or as the path of a namespace, which has the gap but not the right path (review pass 6) | Pinned in `TestRouteIdentity` (`langpy`, `langphp`); the generated routes as `PIN: a generated route of a Blueprint mounted on two routers` and `PIN: a generated route of a Blueprint mounted twice on an application that another one mounts`; the single include as `PIN: a router included once on an application that another one mounts` | [Excluded](#3-scope), same saved fact |
| **Python: one entry per mount chain** (M.8, taken out of this step by the owner, 2026-12-21; [issue 444](https://github.com/zazzcode/zazzles/issues/444)) | A Python router with two or more mounts keeps one entry with the last prefix and the gap; `TestPythonRouterTwoMounts` (`langpy`) holds it | A spec of its own, opened by the lead: entries come from chains of read mounts; the path is the joined literal prefixes; the top of a chain gets the fact that the path can lack a prefix only when the project puts it together with another object that holds routes somewhere that is not read as a mount. It changes entries and IDs: needs its own rows and a Python comparison |
| A package that owns the application and mounts a handed router itself | Documented limit, [issue 424](https://github.com/zazzcode/zazzles/issues/424) | Owner decision |

### What may change

| Class | Entry, use and finding IDs | Requests | Saved findings |
| --- | --- | --- | --- |
| Node and PHP, every entry | None change | Byte-identical, none new | Only `http.prefix_unread` on the Node entries of the rules above |
| Python route on a router with one literal mount, or on an application | None change | Byte-identical | Nothing |
| Python router with two or more mounts, decorated routes | None change | Byte-identical | Nothing |
| Python route behind a mount or a made-with prefix that is not literal, `**options` included | None change | One more entry gap; a log finding can go to Review | Listed entry by entry in the pull request |
| Python generated routes | None change, except where a mount that was skipped with nothing that says so becomes visible: then one more entry with the gap | Same | Same |
| Python decorated route, two forms that the one collector of mounts reads as it read them for generated routes before (review pass 5; in no sample): a mount written with a space after the dot, `app. register_blueprint(bp, url_prefix='/v1')`, is a mount (before: the own path with the gap); a mount call that names both `url_prefix` and `prefix` joins them (before: `prefix` alone) | The entry ID and path of such a route | Of such a route | Pinned in `TestRouteIdentity` (`langpy`) |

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
| M.1 | A router with one route, mounted once, gives one entry with the prefixed path and none with the own path, for three providers, one of them a package that the scanner has no code for. Mounted twice it gives two entries, nested it gives the joined path. The providers are Node packages; a Python router with two mounts is row M.8. | `TestMounts`, with a third provider |
| M.2 | Scanned alone and scanned mounted, the route has the same records by kind and place. Each record that exists only when scanned alone is in the test's list of replacements, with the records that replace it. | `TestRouteIdentityKeepsRecords` |
| M.3 | A router handed with the application to a function that mounts it gives one entry with its own path and `http.prefix_unread` at that call, wherever its name stands inside the arguments; a router mounted on it has the fact too. A router with a read mount, a router that nothing mounts, a router handed over alone and an application handed to a web server have no such fact (owner fork 1). A function of the project counts as read only when it uses the parameter as the object of member accesses. A member, the variable of a loop and a parameter stand for the router as in a read mount. The request of a record is byte-identical with and without the fact. | `TestRouteIdentityPrefixUnread`, the judge test of the request without the fact |
| M.4 | The Python and PHP fixtures give one entry for a mounted route and none with the own path. A way that is not read gives the existing gap, also a Python prefix that is not literal text, at a mount or where the router is made. The prefixes left for the follow-up are pinned with today's behavior. | `TestRouteIdentity` in `langpy` and `langphp` |
| M.5 | On the 15 free applications every entry, use and finding ID, every status and every request body is identical to the parent's, apart from what [What may change](#what-may-change) permits for Python. The differences in saved findings are the new field and those Python changes, and the pull request lists each entry that has them. | Free comparison, section 7 |
| M.6 | Both readers accept a report with the fact, reject one where its place is not source evidence of the kind `router_handover`, and show the sentence of section 4: the scanner's report beside the entry, the Agent's packet in the entry table. A report of another version gets the rescan message. | Reader tests |
| M.7 | The comparison of the two judged runs of the sample gives no lost record: four records folded into the mounted entries, three listed with their replacement or their answer-key row. | Comparison record |
| M.8 | **Taken out of this step** (owner, 2026-12-21; [follow-ups](#follow-ups)). What holds here: a Python router with two or more mounts gives the parent's one entry with the last prefix and the gap `route_mount_unresolved`, on an application, a router, a parameter or in a function that makes the application, and reading its mounts takes no time that grows with the functions of the project. | `TestPythonRouterTwoMounts`, `TestPythonRouterTwoMountsTime`; the free comparison shows no Python entry that differs but by the gap of a prefix that is not text |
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
- **Two ways in Python: decided twice** (owner, 2026-12-21). First in scope of this step (M.8):
  one entry per mount, as in Node. After review pass 4 the owner took it out: it becomes the step
  “Python: one entry per mount chain” ([follow-ups](#follow-ups)), and this step leaves a Python
  router with two or more mounts as the parent has it.
- **The application handed to a web server: decided** (owner fork 1, 2026-12-21). No fact: the
  call must also get a second router or application of the project (section 4). The case that
  this gives up, a package that owns the application and mounts a handed router itself, is a
  documented limit ([issue 424](https://github.com/zazzcode/zazzles/issues/424)).
- **The other silent prefixes: decided by the lead** (2026-12-21). Pinned here with today's behavior,
  fixed in one small follow-up pull request with the same saved fact (section 3, Excluded, and
  [follow-ups](#follow-ups)).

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

2026-12-21 · Review pass 1 and the owner's decision on fork 1 · Sections 0, 3, 4, 6 and 10. The
Node condition was decided by a list of argument forms (a bare name in the argument list), the
warning sign of section 2. It is now two closed rules: the router counts wherever its name stands
inside the arguments, and a function of the project reads it only through member accesses. The
owner chose the quieter rule: the call must also get a second object of the project that holds
routes, so a web server that gets the application gives no fact (163 entries of one sample before,
none now). A router mounted on a router that is handed over gets the fact (M.3, “not wholly”). A
call counts as a route only when the mount reader reads it as one on an object of the project, not
by its method name. In Python a mount on a router and a mount with `**options` keep the gap that
the parent build gave. Section 3 names the corpus and the Agent command test and no longer lists
the evaluation guide. New: [follow-ups](#follow-ups), with the two older bugs that the review
confirmed, the cap order of packet v1 and issue 424.

2026-12-21 · Review pass 2 · Sections 4 and 6. Three findings were one more form of a problem of
pass 1, so each got a rule in place of the form. Node: the prefilter of two names counts a member
as the reader does, and rule 3 reads a name as the mount reader reads the router of a mount, with
the rows of loops and with what is passed for a parameter. The limit “a function of the same file
gets it alone” is closed; the receiver of a call and a read mount of a parameter are named as
limits. Python: the copy without the gap is made only for a mount on a known application, in place
of the question whether the object is made as a router. New pin: generated routes of a Blueprint
mounted on two routers ([follow-ups](#follow-ups)). Counted on the free comparison of the 15
applications at the tip of pass 1: 0 entries with the fact in all 15 (Juice Shop 0 of 183), so no
call there marks the routes of an application.

*Scan time (step 00, section 4: 5% or more is a signal for a closer look, no veto).* Juice Shop,
three pairs after pass 1: +3.7%, +4.5% and +7.8%, about 0.7 s of 16 s, no clear change in memory.
The cause is one pass over every call and `new` of the read files, which reads what each name and
member inside the arguments stands for when the call has two names; the closed rule needs it,
since a list of callees or of argument forms is what it replaces. The size is linear in the
number of calls: the reviewer measured +8% on a synthetic application of 2,400 routes (9.16 s to
9.90 s), with more than half of the pass in the reading of members such as `req.query.a`, which
was repeated for every call. Pass 2 keeps the answer for a member once for each function and
text, as for a name. On a synthetic application of 1,200 routes the pass is 0.12 s of 5.6 s
(2%). The lead times Juice Shop again after this fix; the pull request holds the numbers.

2026-12-21 · Review pass 3 · Sections 3, 4 and 6. Two rocks were one more form of the Python
question “is it known as an application”, so the answer is two rules in place of the forms: the
object of a mount is read where the mount stands, and an application that a call has together
with a second object that holds routes keeps the gap, with no method name. The first rule also
closes the limit of pass 2: an application made in `create_app()` is known there. Node: the two
Express predicates of pass 2 give way to one rule for any package (an object of the package of an
object with routes holds routes); a read mount of a parameter that stands for the router says the
sentence (M.3) until the parameter is bound; rule 3 says how far a name is read, and the forms
past it are pinned as limits; the loops are known in one place. Section 3 names
`mount_owner.go`, `modules.go` and `route_rows.go`. New pins: the object that the call is made
on, an application of another package than its router, and two more silent Python prefixes
([follow-ups](#follow-ups)).

2026-12-21 · Review pass 4 and the owner's decision on M.8 · Sections 0, 3, 4, 6 and 10. Pass 4
found the Python copies of M.8 open again through three bindings of a name and through an
application handed alone to a package, and the reading of what functions return took minutes on
a function that calls itself. The owner took M.8 out of this step: a Python router with two or
more mounts gives the parent's one entry with the gap again, and `mount_owner.go`, the list of
handed-over applications, the two fields in `modules.go` and the suffix of a copy are removed.
One test holds the two-mount cases, which give the same entries on the parent's reader, and one
holds a time bound on the review's recursive case. What stays for Python: the gap for a prefix
that is not literal text or behind `**options`, one collector of mounts, and the entry with the
gap for a generated route at a mount that is not read. New follow-up: “Python: one entry per
mount chain”. Node: a read mount of a parameter without a path gives no fact, since the call
adds no prefix (pebble 5); the guide says how wide “an object of the package” is (sand 7).

2026-12-21 · Review pass 5 · Sections 4 and 6. Rock 1: the Python application and the router
shared one case, so `FastAPI(**options)` opened a prefix and every route of such an application
got the gap `route_mount_unresolved`. The application reads a literal prefix as on the parent
and never opens one; only an object that holds routes below an application can. Pebble 2: the
Node rule for a read mount of a parameter without a path decides by the form of the call; its
three edges are pinned as limits and get no third condition, the guide says when `/list` is the
whole path. Sand: What may change names two Python forms that the one collector reads
differently; rule M.1 is worded per language; the follow-up of M.8 links issue 444.

2026-12-21 · Review pass 6 · Section 4. Pebble 1: the Node search for calls that are not read
asked for the ways of routers before the routes did, so with routers mounted in a circle or
deeper than 32 levels the entries, the uses and the mount of `router_mount_limit` differed from
the parent's. What the search kept and counted is put back after it; `TestRouteIdentityMountLimitsAsBefore`
holds the parent's entries, uses and limits. Pebble 2: Python options beside a prefix that the
call names open nothing. `None` where a router is made is no prefix, as on the parent; `None`
at a mount (the Blueprint keeps its own prefix) and as the path of a namespace (the path of its
name) keep the parent's path with the gap and are pinned, since the right path moves the ID.
Sand: the guide's sentence on the Blueprint's own prefix, and a pin of the literal prefix among
the options of an application.
