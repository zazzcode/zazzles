# 06 · Registered functions, collected without framework names

Shared code in Code Scan results · A · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-registrations` to `stage` containing the approved predecessor,
human merge only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A function can run for many entries without any of them calling it. The application hands
it to other code, and that code runs it before or after each handler. A problem inside such
a function reaches every one of those entries. Today the report cannot show that.

The earlier plan read these registrations with one adapter for each framework. Each adapter
knew the names of its framework. A framework without an adapter showed nothing.

```python
bus = Pipeline()                    # a framework that no reader knows
bus.before(check_token)             # line 2
bus.route("/orders", list_orders)   # line 3
bus.route("/pay", pay)              # line 4
```

With adapters this needs a new adapter for `Pipeline`. With this step the scanner records,
from the syntax alone: “`check_token` is handed to `bus` at line 2. Two recorded entries are
registered on `bus`: `/orders` and `/pay`. Whether and when it runs is not established.”

### What changes

One collector for JavaScript, TypeScript, Python and PHP records **registrations**. A
registration is a line that hands a function of the project to other code. The collector
names no framework, queue or library. It records three things.

| Fact | Question it answers | Example |
| --- | --- | --- |
| The line | Where is the function handed over, and which function is it? | `bus.before(check_token)` at line 2 |
| The object | On which object is the call made? | `bus` |
| The tie | Which recorded entries does the line share something with? | `/orders` and `/pay` are registered on `bus` |

**The owner's principle (2026-12-21).** The deterministic rules keep only what the code proves.
The decision model settles what the code cannot prove, such as mounts, hooks on a server, provider
lists and settings lists, at a high precision bar, and filters out the noise. A registration shows
beside a route only when the code proves the tie or the model's answer settles it
([08](08-registration-question.md), built with this step and 07). It never changes a status by
itself, and an offline scan shows unsettled registrations only as counts.

It does **not** decide whether the function runs, when it runs or what it checks. A
registration is no finding and gives no status. Nothing is shown on a page yet.
[07](07-middleware-report.md) shows the facts. [08](08-registration-question.md), after its
rewrite in a later pull request, will ask the decision model the two closed questions that syntax
cannot answer: the role of a candidate function, then its placement (owner, 2026-12-22; the
candidates are [06c](06c-judge-candidates.md)). Until then 08 asks its one question about saved rows.

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. **One pull
request** from `report-registrations` holds the whole step, 06.R included (owner, 2026-12-21): about
87 counted files, over the counted-file cap by an `atomic` exception declared in the `pr-size` block of
its body, approved by the owner. There is no split into 06a, 06b and 06c. It
starts after the [checkpoint on 350 C](README.md#delivery-order) and on
[328 part 2 A](../scan/328-form-route-uses.md#2-invariants-and-cross-branch-contract) (PR 418). The
collector, the saved rule and both readers land together so that no saved field is unread.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane.
Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#7-what-does-the-scanner-collect-without-framework-names).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [350 comparison](350-result-columns.md#comparison-with-the-parent) and [05-agent-packet](05-agent-packet.md#2-invariants-and-cross-branch-contract).
Read [the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[tracing](../../standards/tracing.md) and [analyzer tenets](../../standards/analyzers.md#tenets).
Use [registered functions](design.md#24-registered-functions) for the saved shape and
[validation](design.md#25-identity-validation-and-compatibility). The
[original 06c](../scan/remediation-strategies/06-shared-code.md#7-semantics-middleware-definitions-06c)
is historical context only.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
This specification **supersedes section 7 of the original shared-code specification**,
including its deferred 06c references and AC-M1 through AC-M4. Keep implemented 06a and
06b. Rule 3 already carries cards and the six counts of [issue 350](350-result-columns.md#4-decisions). Rule 4 adds `shared_code.registrations` and
`shared_code.objects`. No new entry, use, problem, status, model evidence, access decision,
stage or SARIF result. A registration never feeds `EntryAccess`, controls, gaps or a request.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing
   finds the pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

A protection holds for its own claim only. A function that checks the login does not protect
against SQL injection. For this step the rule means: Go collects lines and ties. It never
concludes that a registered function protects an entry. No status changes because of a row.

**Warning sign.** When a change needs a list of all the ways in which code can register a
function, and a review finds one more way, stop. Section 4 says what to do then.

**What this step takes from [328 part 2 A](../scan/328-form-route-uses.md#2-invariants-and-cross-branch-contract).**
The collection of value uses is built (`parse.ValueUses`). 06 is its first consumer in a scan: it switches the
collection on and reads it. 06 writes no walk of its own. Where 06 needs a fact about a line that the
collection does not hold, it adds the fact to the collection, in the walk and by the rule that exist (328 D4):
whether the line stands in a branch or a loop; a binding of the project that stands as a value (an object
handed to another object); the values on a call on such a binding that name no definition of the project,
counted as values of a package or as not resolved; the places where a definition is called, kept by name and
resolved only for a definition with an untied row; a full name in a text. The owner's revision of 2026-12-21
adds: whether a mark reads a member of an object of the project (`MarkObject`); the function whose body holds
the line (`Within`); a parameter as one binding inside its body, with the parameter bindings listed, and an
object of the project passed to such a parameter as a value on the call; a method written in an object literal
as an inline function (JavaScript); and the manifest unit of a file (JavaScript; the other readers have no
browser entry, so their project is one unit). Round 2 adds whether a value in a mark is what the mark is
about (`MarkSubject`), notes a Python decorator of the project that only wraps as a mark, and gives the
JavaScript binding of a call's bound result as its declarator, the binding of every other use of the name.
Each addition changes
no report and no request, and A's unchanged-output test runs with it.

Step 0 of section 8 tests each addition on the blind fixtures before any other work. When a
language cannot give an addition by the existing rule, stop and report to the owner. Do not write
a second collector.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change the listed paths, their explicitly scoped fixtures and the
unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `internal/reportversion/{reportversion,reportversion_test}.go` | Raise `SharedCodeRule` to 4, update its pinned message and preserve the scanner alias. |
| N | `scan/internal/parse/{registrations,registrations_test}.go` | The neutral part: ties, objects, budgets and interning. |
| N | `scan/internal/{langjs,langpy,langphp}/{registrations,registrations_test}.go` | The table of full names of the language's definitions and the run of the scan with registrations. No walk. |
| M | `scan/internal/parse/{value_uses,value_uses_test}.go`, `scan/internal/{langjs,langpy,langphp}/{value_uses,value_uses_test}.go` | The additions of section 2 to the collection, in its own files. |
| M | `scan/internal/pipeline/pipeline.go` | The scan runs with the collection. |
| M | `scan/internal/langpy/function_uses.go` | Round 2: the language's own decorators (`languageDecorator`) apart from a project wrapper, so the collection notes the wrapper as a mark while the call graph keeps reading it as handing the function to nobody. |
| M | `scan/internal/parse/operation_function.go`, `scan/internal/{langjs,langpy,langphp}/{operation_function,operation_function_test}.go`, `scan/cli/operation_function_test.go`, `scan/internal/report/dynamic_http_test.go`, `A/functions.go`, [02](02-functions.md), `docs/scan/findings-schema.md`, `.zazz/architecture/saved-results.md` | 06.R, and the rule in the JSON reference and the architecture page. `dynamic_http_test.go` is added by review pass 1: it holds the one test of the text and the page of a card on a returned function. Only these captures may change: `scan/cli/testdata/operation-function/`, `scan/internal/langjs/testdata/string-flow/{analysis,checked-analysis}.json`, `scan/cli/testdata/architecture-baseline.json` and `agent/cli/testdata/no-loss/pins.json`. |
| M | `C/wire_native.go` | Native presence of the two arrays. |
| M | `docs/scan/detection-capabilities.md`, `docs/scan/analysis/node-inputs.md`, `docs/scan/{python-support,php-support}.md` | 06.U. |
| M | `docs/scan/how-it-works.md` | What this build saves: only what the code proves, shown nowhere yet; showing rows and asking the decision model are named as planned work (07, 08). Review pass 1, P4. |
| M | `.zazz/specifications/scan/328-form-route-uses.md` | What 06 added to the collection (its section 2, “What 06 gets”). |
| M | `A/function_mentions.go` | Find a full name in text for the definitions of this step. |
| N | `A/{registrations,registrations_test}.go`, `C/{wire_registrations,wire_registrations_test}.go` | Rule 4 types, relations and both validators. |
| M | `A/{analysis,report_entries,shared_code,shared_code_check,shared_code_test}.go`, `scan/internal/parse/assemble.go` | Transport, merge, selection and the rule 4 check. |
| M | `A/{saved.go,saved_wire.go,saved_schema_test.go}`, `C/{wire_scan.go,wire_report.go,shared_code.go,wire_shape_test.go}` | Native presence, reference accounting, schema and independent Agent validation. |
| N | `scan/internal/langjs/registrations_readers.go` | Last phase: pass on what the existing Express and Next.js readers already know. |
| M | `scan/internal/langjs/{middleware_context,express_access,router_mounts,next_config}.go` | Expose those existing facts. No new reading rule. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `.zazz/architecture/saved-results.md` | The rule 4 fields, required under rule 4, and the version condition; a report of another rule gets the rescan message ([design 2.5](design.md#25-identity-validation-and-compatibility)). |
| N | `scan/cli/registrations_test.go`, `scan/cli/testdata/registrations/` | The blind fixtures, the journeys and the capture. |
| M | `scan/cli/{shared_code_test.go,architecture_baseline_test.go,shared_helper_test.go,strategy_test.go}`, `scan/internal/judge/outbound_components_test.go` | Isolate additive bytes and keep old controls. Only affected captures in `scan/cli/testdata/{shared-code-capture/,strategy-capture/,architecture-baseline.json}` may change. |

**Admitted during implementation (06.G)** · Files outside the table above that the implementation changed, each with why.

| Change | Files | Why |
| --- | --- | --- |
| N | `scan/cli/registrations_parity_test.go`, `agent/cli/registrations_parity_test.go`, `scan/cli/testdata/registrations/parity/`, `agent/cli/testdata/registrations-parity/pins.json` | 06.9: pin every output of each rule 3 capture before the rule changes, and prove after it that only the rule number and the two arrays moved. |
| N | `scan/cli/{registrations_capture_test,registrations_limits_test}.go` | 06.5 capture and mutation corpus, and 06.4 budgets and limits by generated fixture; kept apart from `registrations_test.go` for size. |
| N | `scan/internal/langjs/registrations_readers_test.go` | 06.6: the bridge on and off, on the Express and Next.js fixtures under `scan/cli/testdata/registrations/readers/`. |
| M | `scan/cli/value_uses_test.go` | 06.3: the collection changes nothing else; the equal mode of `TestValueUsesCost` also compares the rows. |
| M | `scan/internal/analysis/function_mentions_test.go` | Tests of the table of full names that `A/function_mentions.go` gained. |
| M | `agent/cli/{packet_report_test,scan_other_version_test}.go`, `agent/internal/codescan/{packet_holds_test,shared_code_test}.go` | Their fixtures move from rule 3 to rule 4 and carry the two arrays. |
| M | `scan/cli/testdata/{setting-scope,data-exposure}/`, `scan/testdata/remediation/shared-helper/{SHA256SUMS,reference/}`, `agent/cli/testdata/scan-inspect/` | Captures of rule 3 regenerated as rule 4: the rule number, the two arrays, and the pins and work IDs that follow the findings digest. No other byte. |
| M | `scan/internal/langjs/{function_roots,function_uses,package_origin,modules}.go` | 06.P: the "never calls it" check keeps the call places and default exports it read, and the collection keeps `valueTargets` and `nameDefs` answers while it runs; outputs byte-equal. |
| M | `scan/internal/langpy/{modules,contain}.go` | 06.P: the walk of the uses carries the place of each node (`pyWalkScoped`), so the collection and the uses resolve a name once in a function and climb nothing; outputs byte-equal. |
| M | `scan/internal/pipeline/pipeline_test.go` | `TestRegistrationListing`: the measurement listing of section 7 and a byte-equal report. |
| N | `agent/cli/registrations_budget_test.go` | Review pass 1 (R1): the scan's budget of untied rows for two languages together, read by both readers from one scan. |
| M | `.zazz/specifications/report-shared-code-middleware/design.md` | Design 2.4 states the rules the implementation settled: `entry_ids` with reader entries, `object_tie`, `files_unread`, the 64-per-file budget, the scan's budget after the merge, the exact untied check, objects only with rows, no null definition; design 2.5 the registration ID with `result_handed` and the object (review pass 1). |
| M | `.zazz/specifications/report-shared-code-middleware/07-middleware-report.md` | `definition_unresolved` left the closed list (lead decision 3); 07 no longer words it. |
| M | `.zazz/specifications/report-shared-code-middleware/{README,08-registration-question,09-security-headers,10-call-options,11-route-checks,12-cross-site-change,13-login-attempts}.md`, `.zazz/specifications/spec-index.md` | Specification commits of the series in this pull request and merges of `stage`, not implementation. |

**Excluded** · No page, text or packet change. No model request. No new reader for a
framework and no framework name in the new files. No removal of an existing reader. No
inspection of what a function checks. No unrelated cleanup or refresh of published samples.

**Admitted for `runs` (2026-12-22)** · `scan/internal/parse/registration_runs.go` (N) decides it;
`scan/internal/{langjs,langpy,langphp}/registration_runs_test.go` (N) hold one case for each form;
`scan/cli/testdata/registrations/readers/runs/` (N) is its fixture. The other files are those of [07](07-middleware-report.md#3-scope).

## 4. Decisions

- **Collect lines, by the grammar of the language.** A line is collected for a function,
  method or class of the project, or for an inline function, in three cases.

  | Case | What the line looks like | Example |
  | --- | --- | --- |
  | Name as a value, or a mark on the definition | Defined by what it leaves out, below. | `app.use(requireLogin)`, `[AuthGuard]`, `app.use(limit(10))`, `@bus.before` on `check_token` |
  | Inline function | A function written as an argument of a call, also a method written in an object literal there. | `app.use((req, res, next) => { … })`, `limit({ key(req) { … } })` |
  | Full name in text | A quoted string, or a line of a file that is no program, spells the full module path or namespaced name of the definition. | `'accounts.middleware.Trace'` in a list |

  **The first case is closed by its exclusions, not by a list of positions.** It has two
  directions, both read from the grammar.

  1. **Name as a value.** Every place where the name of a project definition stands as an
     expression of the language's grammar, with three exclusions: its own definition, an
     import or export of it, and a call of it. A name includes its qualified forms
     (`Auth.check`, `self.handle`, `$this->handle`, `Cls::check`). A call is collected after
     all when the whole call expression stands where a name would be collected, as in
     `app.use(limit(10))` or `providers: [new Guard()]`. The row then says that the result
     of the call is handed over (`result_handed`). A type, a parameter and a declaration are
     no expression, so they need no exclusion. The name of a project definition in a
     decorator or attribute on another definition, with or without arguments, counts as
     standing as a value, also where the grammar does not call it an expression, as in a PHP
     attribute: `#[UseGuard(AuthGuard::class)]` on a controller method is a line for `AuthGuard`.
     A project decorator's own name or call is such a value too, with or without arguments,
     also a decorator that only wraps the function it gets:
     `@any_owner` and `@register('x')` give a row of `any_owner` and `register`, with no object.
     A base class, mixin or interface of the project named in a class header is a value of the
     same direction: the row of the base, never of the subclass. It is an own line of the
     entries whose handler the class holds, like a mark on the handler's class.
  2. **Mark on the definition.** A decorator written on the definition whose leftmost name is
     an object of the project: the mark hands the definition to that object. The line of the
     mark is the row's line. `@bus.before` on `check_token` is such a line, with the object `bus`.
     A mark whose leftmost name is a name of a package or a definition of the project gives no
     row of the marked definition (`@Injectable()`, `#[ORM\Column]`, `@any_owner`); the values
     written inside it keep their own rows of direction 1. A mark on a class gives this row for
     the class only, never for its methods; a method keeps only its own marks.

  Each language reader maps its grammar nodes to these three exclusions and two directions,
  and to nothing else. A position that a review finds is either inside this definition and
  collected, or one of the three exclusions. No position is added by name. The first case is
  the collection of 328 part 2 A. The collector selects from it: a use that a call or a mark
  gets (`handed_to` `call` or `mark`), a use assigned to a field of an object, and a base or
  mark on the definition. A use of which only a part is handed (`part`) and a use marked
  `unclear` or `text_name` give no row; the free measurement counts them apart.

  **Exclusions of the language, kept and frozen.** The reused collection already leaves out
  callbacks of the language itself and its standard library: the array and timer callbacks
  of JavaScript (`map`, `forEach`, `setTimeout` and their kin), `property`, `staticmethod`,
  `classmethod` and a few standard modules in Python. They name the language, not a framework.
  The registration collector applies the same exclusions. This step does not extend them and
  adds no other. The free measurement of section 7 reports the untied rows with and without
  them, so that a failed “quiet enough” point is not met by a longer list.

  The third case looks up dotted and namespaced strings in the table of definitions. A string that
  resolves to no definition of the project is dropped. A plain word search is not used
  here: it gave unrelated lines for 12% of the handlers in one measured application.
- **Tie a line to entries in two ways, and no third.**

  | Tie | Rule | Example |
  | --- | --- | --- |
  | Own lines | The line is the entry's registration, or a mark on its handler or on the handler's class. For a function entry the own lines are its handed-over lines. | `router.get("/orders", requireLogin, list)` ties `requireLogin` to `GET /orders` |
  | Same object | The line is a call on an object, or a mark through it. An entry whose own lines name the same object is tied. | `bus.before(check_token)` and `bus.route("/pay", pay)` share `bus` |

  The object is the receiver of the call when it is a variable, parameter or field of the
  project. When the call is made on an imported name, the object is the name that the result
  is bound to: `server = make_server(interceptors=[audit])` gives `server`. Two names are the
  same object only when the language reader already resolves them to one binding. Otherwise
  they stay two objects and the row carries the limit `object_unresolved`.

  A line that is an entry's registration ties by its own line only: it is not also tied by the
  same object to the other entries on that object. `router.get("/orders", requireLogin, list)`
  ties `requireLogin` to `GET /orders` and to no other route of `router`.
  A mark is an own line of an entry only when the mark's target holds the entry's handler (a
  mark on the handler or on its class), or when the mark itself holds the registration. A
  reader that records a whole class as the registration of each of its routes does not make a
  mark on one method an own line of another method's route.

  A parameter is one binding inside its function body, unless the body assigns it again: two
  uses of it there are the same object. A call of a project function that passes an object of
  the project to that parameter hands the object over, one step, recorded as `handed_to` like a mount.

  **Ties are checked against the row (owner, 2026-12-21, after the failed free measurement).** An
  own line holds the row's value in the entry's origin itself: not inside a function written in
  the origin, and with the smallest origin that holds the value, so that in
  `app.route(p).get(a).put(b)` the value `b` ties to the PUT entry only. A tie at a mark line, or
  at a function entry's handed-over line, holds for a row of a marked definition only when that
  definition holds the entry's handler. The objects of an entry come only from uses outside its
  handlers. At a mark that hands a function entry over, a value written in the mark ties to that
  entry by its own line only when it is what the mark is about, the mark's own name or call or a
  value standing by itself as a positional argument of the mark (the guard in
  `@guarded(AuthGuard)`), and only when the mark's target holds the entry's function; a function
  written in the mark (a type thunk) and a value under a keyword or a name (`sender=Model`) stay
  untied. **The order of marks is the language's** (review pass 1, P2): in a language that applies
  the marks of a definition from the one nearest to it upward, each to what the mark below returns
  (Python), a mark written above the mark that registers an entry wraps the function after it was
  registered and does not run for that entry. It is no own line of the entry; it may still be a row,
  untied or by its object. The language says so (`RegistrationFacts.MarksWrapUpward`); no name decides it.

  `object_unresolved` is for a line whose object is a name of the project that could stand for
  more than one binding, such as a parameter that its body assigns again. A line whose receiver is a name of a package (the
  leftmost name of the call or mark is an import from outside the project) has no object and no
  limit. So a definition of the project named inside a decorator or attribute on a handler's
  class, as in `@guarded(AdminGuard)` on a controller class, ties by its own line, with the object
  null and no limit.
- **One exclusion by span, and how deep the collector reads.** The collector reads
  top-level statements, the bodies of functions that are not handlers of an entry with a
  registration of its own, the body of a function entry, and the marks on handlers and on
  their classes. Nothing more.
  - **No row from inside an entry.** No line inside the span of the recorded handler of an
    entry with a registration of its own is saved as a registration row, and no line inside a
    class or object whose methods are such entries. **The marks are outside this exclusion:**
    the marks on a handler and on its class are that entry's own lines (below), and in such a
    class the collector reads the marks only. This covers a marked controller or resolver
    class and every inline callback inside a handler. Code inside a handler is the handler's
    own code. The trace reads it from the dangerous call; the collector does not.
  - **No row for the entry itself.** A definition whose span contains the recorded handler of
    an entry with a registration of its own (a route, including one known by its form, a
    resolver, a service method) gives no row, tied or untied: the handler, its class, and an
    object literal whose methods are entries. An object on which entries are registered,
    such as `bus`, is no such definition. A function entry is the exception below.
    At an entry's registration line its handler gives no row: `bus.route("/pay", pay)` gives
    none for `pay`.
  - **An entry's own lines** are the direct arguments of its registration call and the marks
    on its handler and on the handler's class, never a line inside the body of a function
    written there. The marks on a controller class are its routes' own lines, so a guard
    class named in such a mark gives a row tied to those routes, while the class itself gives none.
  - **A function entry** has no registration line of that kind. The lines that hand it over
    give rows for it, and its own function entry is left out of its ties. **Two function
    entries are never tied to each other.** Syntax cannot tell a hook from a handler when
    both are handed to one object (`gql.use(audit)` beside `gql.resolve("Query.orders", listOrders)`),
    so a tie between them would count every resolver as behind every other one. A function
    entry is tied only to entries with a registration of their own. **Its body is read like
    the body of a setup function.** An application factory that the project never calls and
    that holds one dangerous call is a function entry, and each line inside it that hands a
    function or a router over gives its row, without a tie to that function entry.
  - **Inside the bodies that are read,** a value or inline function handed over can give a
    row, tied or untied, like one at top level. The free measurement reports rows at top
    level and rows inside bodies apart.
  - **When a review finds yet another form** of an entry's own code being saved as a row,
    the answer is one of the two closed questions that the rewritten
    [08](08-registration-question.md) will ask in a later pull request (the role of the
    function, then its placement; owner, 2026-12-22), not a new case or a new exclusion here.

  Two edge cases, both in 06.2:
  - One handler in two registrations, `bus.route("/a", pay)` and `bus.route("/b", pay)`: no
    row at either line. `pay` is the handler of both entries.
  - A handler that is also handed to the object without a route, `bus.before(pay)` beside
    `bus.route("/pay", pay)`: no row either. `pay` is the handler of `/pay`, and a handler
    gives no row. Whether it also runs before the other handlers on `bus` is a limit of
    this rule, written in the guide, and the trace still reads `pay` from its dangerous calls.
- **Record one link between objects.** A line that hands an object with entries to another
  object is saved as `handed_to` on the first one: `app.use("/orders", ordersRouter)`. The
  report can then say “12 entries on `app` and 30 on objects handed to it”. Go does not
  decide that a function on `app` runs for the entries of `ordersRouter`. A router handed to
  two objects has two links. Each of its entries then stands behind both; which way a request
  takes is not established ([issue 444](https://github.com/zazzcode/zazzles/issues/444)). A
  Python router with two mounts has one entry with the gap `route_mount_unresolved`
  ([350 M](350-router-mount-identity.md#4-decisions)); its rows are tied to that entry. A
  router handed to code that was not read has no link, and its Node entries say so with
  `http.prefix_unread`. The collector adds no entry and reads no chain.
- **Save a line only when it can matter.** Save every tied line, except a line tied only to
  browser entries: code that runs in the browser runs for no request. Save an untied line only
  when all of these hold:
  - the project never calls the definition; the call at the row's own line, the factory call
    whose result is handed over, does not count;
  - the line passes the span rule above;
  - it has a positive sign: its object is an object of the project, a parameter bound to one
    included, or its value is a full name in text. The name that the result of the call at the
    row's own line is bound to (`const server = make(handler)`) is no sign, unless that object
    is handed to an object with entries;
  - its manifest unit (the folder of the nearest manifest of its language) has an entry that
    is not a browser entry, or has no entry.

  The positive sign is **offline only** (owner, 2026-12-22): it decides what a scan without the
  decision model saves. Every untied line before it, and every line tied by its object only, is a
  candidate for the judge, kept in memory ([06c](06c-judge-candidates.md)). Until 08 is rewritten,
  a judged scan saves the same rows.

  Example · `{ provide: GUARD, useClass: SessionGuard }` hands a class that no project code
  constructs, with no object: it is counted, not saved. A service class that holds a route
  handler is not saved: it is the entry. An untied line of a function entry is saved when it
  names an object: such a function is reached from outside only through lines like this one,
  and the object is the one fact the function entry does not already carry. `publicScope` in
  the NestJS development application is such a row. A function entry's line with no object
  gives no untied row. Each untied candidate without a positive sign is counted on the scan as
  `untied_without_object`.
- **Keep budgets and show every cut.** The budgets apply after every narrowing above. At most
  64 saved lines for one definition, 64 untied rows for one file and 512 untied rows for one
  scan, taken in this order: tied rows first, then untied rows with an object, then full names
  in text, each in source order. Each cut is a count on the row or the scan (`lines_left_out`,
  `untied_left_out`). The numbers are starting values that the free measurement sets.
- **Say what was not read.** The closed list of limits is `conditional` (the line stands in
  a branch or loop), `object_unresolved`, `lines_left_out`, `entries_left_out` and `files_unread`, set on a row
  when `FilesHidingUsesOf`, asked with the file of the definition and the files of its tied
  entries, gives a file (328 D9). `files_unread` enters [design 2.4](design.md#24-registered-functions),
  both validators and 06.4 with rule 4. Without it a row in a file of tests reads as complete.
  A row with a limit is still saved with what is known. Never invent a span. 06 has no budget
  of entries for one row and never sets `entries_left_out`; the limit stays in the closed list
  for 07 and 08. There is no `definition_unresolved`: a value that names no definition is a
  count on its object, so every row has a definition (lead decision 3, 2026-12-22).
- **A value from a package is counted, not listed.** `app.use(cors())` hands over no code of
  the project. Each object carries `package_values`, the number of such lines on it, and
  their first eight lines. They get no row of their own and no question.
- **Existing readers add precision through the same fields, last.** The Express and Next.js
  readers already know the order of a chain, which mount covers which route, and the project
  middleware file with its matcher. `registrations_readers.go` passes that on: a `placement`
  with `source: "reader"`, further tied entries, and a row with the site kind `reader` for
  the Next.js project file, which no line hands over. Both readers validate a `placement`
  against [design 2.4](design.md#24-registered-functions) from this step, including its
  closed `group`: null unless `reach` is `group`, rejected with the source `reader`, and
  rejected when `by`, `kind`, `object_id` or `path` is not a valid value or reference. Only
  08 writes a `group`. The Express placement (lead decision 2, 2026-12-22):
  - A row gets one only when its value is a middleware that the access evidence of a route
    records (`access_middleware`), and the route becomes a further tied entry of the row. The
    row's `entry_ids` are then its own lines and these routes; a tie by the same object stays
    on the object and its `object_tie` (review pass 1, P1).
  - `runs` is `before_the_handler`, and `cannot_tell` when a gap `access_guard_uncertain` or
    `middleware_mount_unresolved` covers that item for any of its routes.
  - `reach` is `these_entries`, and `cannot_tell` when an own line of the row ties an entry for
    which the reader records no such item.
  - `order` is the item's index among the `access_middleware` items of the chain, null when
    the index differs between routes or `runs` is `cannot_tell`.
  - The Next.js root middleware gives one row of the site kind `reader`, tied to the entries
    whose matcher it covers, with `before_the_handler`, `these_entries` and a null `order`.

  The general collector runs first and
  alone finds every row that a line can show. A test turns the readers off and still finds
  the Express rows, then with `runs` unknown. This phase adds no reading rule. It is the
  green boundary: when the size warning is reached, it becomes its own pull request.
- **When a review finds one more way to register a function, do not add a fourth case.**
  First check whether the line is one of the three cases and a bug hides it. If it is truly
  another way, write it down as a miss with its example in the run log and in the guide.
  The known ones have no line and no mark at all: a file convention (code found by the name
  or place of its file) and a name built at run time. A class found by its base class or
  attribute is no miss: the mark is a line of the first case. A function entry
  already covers such a function when it holds a dangerous call, and [08](08-registration-question.md)
  asks about it. Anything beyond that is a Feature issue with a measured example.
- **A function returned without a name gets its own reference** (owner, 2026-12-21; this changes
  the [02 rule](02-functions.md)). In `function isAuthorized() { return (req, res, next) => { … } }`
  the returned callable gets a reference of its own: its own span, labelled as the function
  returned by `isAuthorized`. Its work is still never credited to the factory. A called factory
  handed over, `app.use(isAuthorized())`, is then tied through that reference, so the problems
  inside the middleware that runs belong to its registration and to one card. This is the most
  common way to write middleware in Node. It is the first commit of 06, before the
  registrations, with its own free comparison: only the new references and the cards and
  counts they move may differ, each listed with its reason. Statuses, request bytes and
  Finding and Use IDs stay equal. A returned callable inside another returned callable takes
  the nearest one. An argument, an IIFE and top-level code stay without a reference.
- **Every scan collects registrations** (owner, 2026-12-21), a scan of one entry (`--entry`)
  included. This settles, for 06, the stop rule of [328 section 5](../scan/328-form-route-uses.md#5-agent-implementation-rules)
  on a consumer that switches the collection on for a scan of one entry. The collection reads the
  whole application in either mode. Its cost in a scan of one entry is accepted: about 1.4 s on the
  largest JavaScript sample, 15% to 25% more than such a scan without it, small beside its model
  calls. The bar of 06.P holds for whole scans. A paid check of one route then shows the functions
  registered for that route, which 07 and 13 need there.
- **Decisions of the design re-check** (accepted by the lead, 2026-12-21). They make the rules above
  exact. The [shared rules](README.md#rules-for-every-implementation) and the cases above stay binding.
  - *No walk of its own.* The collector reads `parse.ValueUses` and the report's neutral rows. A fact
    that it needs about a line is added to the collection, in the language's `value_uses.go`, by the
    rule that exists there (328 D4). The tests of the collection run unchanged with each addition.
  - *The object of an entry* is the receiver binding of the use at the entry's registration span
    (`ReceiverAt`). An entry whose registration is no call on a binding of the project is on no object.
  - *An own line* is a use whose line lies in the entry's registration span and outside its handler's
    span. Spans come from `EntryPoint.Location`, `DispatchBindings` and `Callables`; no reader is asked.
  - *An object imported from another file is one object.* When the receiver binding gives the export
    and not the declaration, the binding follows the exported name to its declaration (Node, and the
    same check in Python). Without that every mounted router is two objects.
  - *Rows by `handed_to`.* A row comes from a use that a call or a mark gets, a use assigned to a field
    of an object, and a mark or base on the definition. `part`, `unclear` and `text_name` give no row.
  - *A value that names no definition* follows one rule: every direct argument of a call on an object
    with entries that is no literal of the grammar and names no project definition is counted, as a
    value of a package when its leftmost name is an import from outside the project, else as not
    resolved (`unresolved_values` on the object). Neither gives a row (owner, 2026-12-21: the
    measured rows were not quiet enough). No list of kinds of arguments.
  - *`conditional`* is one bit on the use, read in the walk up that exists: an ancestor between the line
    and the next function body, or the top of the file, that the grammar calls a conditional, a loop or
    an exception handler. A short-circuit or ternary inside the line is not a branch of the line.
  - *"The project never calls it"* keeps the call places by name in the walk and resolves them only for
    definitions with a candidate untied row. Unknown counts as called.
  - *`files_unread`* comes from `FilesHidingUsesOf` (328 D9), as section 4 says.
  - *Full name in text* is read in Python (dotted module path of the file and the name) and PHP
    (namespaced name), looked up exactly in a table. JavaScript and TypeScript have none: not covered.
  - *A router mounted twice or handed to unread code* is a stated limit with the words of
    [issue 444](https://github.com/zazzcode/zazzles/issues/444) and [350 M](350-router-mount-identity.md#4-decisions).
    06 adds no entry and no chain of mounts.
  - *The cost bar* is the statistic of 06.P, against the parent of 06, with the collection on.
  - *06.R*: no version change, as the rule of eligibility for rule 3 cards is unchanged. The label of a
    returned callable is `function returned by` and the label of its nearest labelled factory; no
    reference when none has a label or the label passes 120 characters. Returned is the value of a
    `return` or the expression body of an arrow function or lambda, through the expressions whose value
    can be it; one walk (`parse.Returned`) reads them from a grammar table of each adapter, and a
    place where a callable cannot be the value (the left side of `&&` or `and`) is none. A closure
    that a PHP file itself returns has no labelled factory: a stated limit. A callable stored in a
    variable and returned by name keeps its name. A row of `app.use(make())` has the called function `make` as its definition,
    with `result_handed`. The function that `make` returns is in `runs`, when the code proves it.
- <a id="which-function-runs"></a>**Which function runs.** A row saves `runs`: the location of the function that
  its line proves to run for each request, or null. It is the definition itself or a function inside it, in the
  same file. The adapter's syntax trees decide it once, in `parse/registration_runs.go`, from the
  language alone. A reader never decides it again. `runs` is part of no ID.
  - *What each form gives* is the table of [07](07-middleware-report.md#who-gets-the-entries-of-a-registration).
  - *Two questions, two directions.* “`D` returns `F`” gives a route to `F`, so it is strict: one return with a
    value, and that value is `F`. A choice (`? :`, `||`, `??`, `and`, `match`), a second value, a generator and an
    `async` function that is not awaited prove nothing. “`D` returns no function of its own” keeps a route at `D`, so
    it is loose in finding one: a function written in `D`, or its name, in any returned value gives null.
  - *Marks.* Only in Python does the language put the result of a mark in the place of the function below it. A
    decorator of JavaScript or TypeScript by its own name gives null. So does a mark on a class. A value in the
    arguments of a mark, and a mark that is a call on an object of the project, are plain lines.
  - *A mark of the project above another one*, or on the function that is handed over, must use what it gets: the
    function that it returns calls its first parameter or hands it to a call. Otherwise nothing below it is proved.
  - *Missing is not null.* Both readers refuse a row without the member, a location with a file, and one
    outside the definition. Two equal rows with a different `runs` become one with null.
  - *Candidates* ([06c](06c-judge-candidates.md)) do not carry `runs`, so no model request changes.
    [08](08-registration-question.md) must add it when it saves a row from a candidate.
  - **LIMITS, a route that can be wrong.** `return check(req)` and `return view` on a plain line keep the
    definition: what a call or a parameter gives is not read, also for a function written in the arguments,
    as in `return verify(token, () => next())`. A value inside a call in the arguments of a mark,
    `@use(partial(check, 1))`, is a plain line. A mark of a package is taken to call what it gets, and so is a call
    that a wrapper hands its parameter to, `log(view)`. A decorator of the project on a method in JavaScript or TypeScript that
    is handed over, `bus.use(guard.check)`, is not read.
  - **LIMITS, a route that is missing.** `inner.name = "x"; return inner`, `return wraps(view)(inner)` and
    `return guarded(view)` prove no function.
- **Selection.** `SelectEntries` keeps only present entry IDs on objects and rows, and counts
  on each object the entries it removed, `entries_outside_selection`. A row that loses every
  tie stays, as untied in this selection, when it would have been saved untied. Otherwise it
  goes. Never move a row to another entry. The page then says that entries outside the
  selection are not shown, never that no entry shares the object. An object is saved only
  when a saved row names it, after the selection too, and `handed_to` lists only saved
  objects (lead decision 5, 2026-12-22).
- **Owner bar: minimal noise and few false positives** (owner, 2026-12-21, binding). "Having
  all routes return Review does not add value." A row of this step appears beside a route only
  when the grammar proves the tie (the rules above) or the answer of [08](08-registration-question.md)
  settles it: `before_the_handler` or `after_the_handler`, with a reach that names that route's
  group. A row never changes a status by itself and never moves a route to Review on its own.
  Untied or unsettled rows stay out of the route lists; the report shows at most their count per
  object. Measurements score precision first: a row shown beside a route that does not run for it
  is the costly error, and a missed row costs less, as it stays a count.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Fixture author, before the collector exists | The three blind fixtures of section 7 and their expected rows, from section 0 alone |
| Contributor, if used | One language's `registrations.go` and its test. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
Adapt helper names and test mechanics within scope. Stop for an unresolved decision, missing
reference input, unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, a failed pass rule of section 7,
a fourth collection case or contract drift. Record the issue. Obtain owner direction and update
the affected section and change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 06.1 | The three blind fixtures, with invented interface names, give exactly their expected rows, objects and ties in all three languages, apart from differences that come from entries today's readers do not record. Each such difference is listed with its clause and the reader limit in `known-differences.json`, and the test fails on an unlisted difference and on a listed one that no longer occurs. | `TestRegistrationsBlindFixtures` |
| 06.2 | Each collection case and each tie has a positive and a negative example in each language: a called factory, an inline function, a mark through an object, a mark on a handler's class, a base class or interface, and, in Python and PHP, a full name in a list of strings and in a file that is no program. JavaScript and TypeScript have no full name of a definition; the case is not covered there and 06.U says so. Each of the three exclusions of the first case gives no row: the definition, an import or export, a call whose result is not handed over. An equal word that is no full name gives no row. An entry's own handler gives no row at its registration line, also when one handler serves two registrations or is also handed to the object. A marked controller class with two routes gives no row, and a guard class named in a mark on it gives one, tied to both routes. An inline callback inside an inline handler gives no row. A value handed over inside the body of a setup function gives a row, and so does one inside the body of a function entry that is a setup function, with no tie to that entry. A guard named in a mark on a resolver method inside a marked resolver class gives a row tied to that resolver. The PHP attribute form `#[UseGuard(AuthGuard::class)]` gives a row for `AuthGuard`. Two function entries handed to one object are tied neither to each other nor to themselves, and a definition on that object that is no entry is tied to both. The exclusions that 328 part 2 A defines give no row and are not undone: `part`, `unclear` and `text_name`. | `TestRegistrationLines`, `TestRegistrationTies` |
| 06.3 | Identical original IDs, statuses, request bytes, access, gaps, stages, evidence and rule 3 card links on the same inputs, and the collection switched on changes no report: A's test with the mode `equal` passes on the 15 applications with the build of this step. | `TestRegistrationsChangeNothingElse` |
| 06.4 | Untied rows appear only for a definition that the project never calls and only for lines that pass the span rule: none inside a handler or inside a class or object whose methods are entries, none for a definition that holds the handler of an entry with a registration of its own. A function entry handed to an object with no other entries gives an untied row. A function entry's line with no object gives none. Budgets cut after the narrowing, tied rows first, and every cut is counted. Each limit of the closed list is produced by one fixture. A row whose entry or definition lies in a file of tests beside an unread test carries `files_unread`. | `TestRegistrationBudgets`, `TestRegistrationLimits` |
| 06.5 | Both readers accept an empty and a valid rule 4 and reject each mutation of ID, digest, reference, order, duplicate, unknown kind, unknown limit and stray field, and each invalid `placement`: a `group` with `reach` not `group`, a `group` from the source `reader`, and an unknown `by`, `kind`, `object_id` or `path`. A report of another rule gets the rescan message of [design 2.5](design.md#25-identity-validation-and-compatibility); this step adds no notice for one. | `TestSharedCodeRegistrations`, existing `TestReadSharedCode` |
| 06.6 | With the readers of the last phase turned off, the Express fixture keeps every row and tie and loses only `placement`. With them on, order and mount reach equal what the access evidence already records. The Next.js project file gives one row of kind `reader`. No existing stage or access result changes. | `TestRegistrationReaders` |
| 06.7 | The free measurement of section 7 passed before the saved shape was built, and its table is in the pull request. The held-out result passed under the rule of the [held-out check](00-performance.md#held-out-check), or the pull request says “held out: failed” or “not held out”. Neither of the two is a pass: acceptance then needs the owner's recorded word, and no guide calls the design general. | Measurement record and [held-out check](00-performance.md#held-out-check) |
| 06.8 | The collector in `scan/internal/parse/registrations.go` and the three language files `scan/internal/{langjs,langpy,langphp}/registrations.go` name no framework, queue or library, and so do `scan/internal/parse/value_uses.go` and `scan/internal/{langjs,langpy,langphp}/value_uses.go` (one test, one list, as 328 A.4). `registrations_readers.go` is the one bridge to the existing readers. It adds no reading rule, is outside the test and is checked by review. | `TestRegistrationCollectorNamesNothing` and review |
| 06.9 | A rule 4 report gives the same HTML, text, SARIF, v1 packet and v2 packet as the rule 3 report of the same scan, apart from the printed rule number and independently verified digest-bound IDs, pins and cursors per [350 section 7](350-result-columns.md#comparison-with-the-parent). The readers of 03 to 05 accept rule 4 as known and withhold no card membership. A version check that must change is changed in `A/shared_code_check.go` or `C/shared_code.go`, already listed in section 3. A check found elsewhere is added to section 3 before it changes. | `TestRegistrationsOutputsUnchanged` |
| 06.V | Each form of a hand-over gives exactly the function in `runs` that section 4 names, or null. Both readers refuse a missing, malformed or outside location, and a report whose cards follow another function. | `TestRowRuns` (`langjs`, `langpy`, `langphp`), `TestRule5HandedOver`, `TestSharedCodeRegistrations` in both readers |
| 06.R | Each use inside a function returned without a name has a reference to that function, never to its factory. A called factory handed to an object is tied through it. The free comparison of the first commit lists every changed reference, card and count, and shows equal statuses, request bytes and Finding and Use IDs. | `TestReturnedFunctionReference`, the comparison table in the pull request |
| 06.D | A reader of the JSON reference can find the registrations of one function and tell a tie from a call. | [User guide walkthrough](README.md#user-guide-walkthrough) 06 |
| 06.U | The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table and the language pages state what this step supports: middleware handed to the server, a middleware factory, a guard mark and a middleware list in settings, per language. Each changed cell says supported, partial with its reason, or not covered. They also say that a JavaScript route registered by a call not named after an HTTP method, and a PHP `mount(path, Class::class)`, are not entries today, so the registrations beside them tie to function entries or stay untied ([issue 269](https://github.com/zazzcode/zazzles/issues/269), [issue 271](https://github.com/zazzcode/zazzles/issues/271)). | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| 06.P | Paired costs and improvement review for section 7 recorded. The statistic is the bar of [328 section 7](../scan/328-form-route-uses.md#7-test-strategy): the median of five paired whole scans, at most 10% more time and 200 MB more peak memory than the parent of 06 on the largest sample of each language, the collection included. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 06.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Measure first, at no cost

**The pass rule, written before any count.** Build the collector only as far as it can list
rows on standard error. No saved field, no reader. Then:

**The measurement listing.** `ZAZZLES_DEBUG_REGISTRATIONS=1` lists, for each language, the rows
that the collector found, its objects and its counts on standard error, one `registration {json}`
line each (`parse.RegistrationListing`): after the language's budgets of a definition and of a file
and with what the existing readers passed on, before the selection and the scan's budget of untied
rows. A measurement that reads it sees at most 64 untied rows of a file and the counts of the cuts.
It stays after rule 4 saves the rows: the held-out check and the measurements of 07 and 08 read
it. With [06c](06c-judge-candidates.md) it also lists one line for each candidate for the judge. It is a debug aid only: the report is byte-equal with it on and off
(`pipeline.TestRegistrationListing`), and no flag, manifest key or saved field names it.

1. **Found.** Every row of the table below that is neither an expected miss nor a control
   has a collected line. Over the whole hand inventory of the pinned applications and the
   three blind fixtures, at least nine of ten registrations have one. Expected misses and
   controls stay out of that count. Each expected miss is reported by name, and a control
   passes when every row found there is read and explained. Points 1 and 5 count the hand
   rows that today's readers can reach. Each reader limit is named with its count, never
   dropped silently: workspace-package imports (until fixed), the route reader taking a check
   as the handler, wrapped exported handlers, parameter marks and class attributes. The
   relative `.js` import of a TypeScript file is fixed first in its own pull request, so its
   rows count.
2. **True.** Every tie is true as stated: the entry's own line really names that object or
   really holds that function. One false tie fails the rule.
3. **Quiet enough.** At most one saved row in four is a line that a person reading it calls
   “clearly not for requests”, such as a callback of a start call. Count tied and untied rows
   apart, and report the point for each case and direction, for class rows apart from function
   rows, and for rows at top level, rows inside bodies and rows inside bodies of function
   entries apart. A failed point is answered by
   narrowing a case by grammar or by dropping it, never by names. Tied rows: at most one in
   four clearly not for requests. Untied rows: at most one in four after the positive sign of
   section 4, or, when that cannot reach it, after the answers `not_for_requests` of the 08
   probe; 08 then becomes required with 06, by the owner's decision.
4. **Affordable.** No timed application reaches a stop of [00](00-performance.md). The scan
   time and peak memory of each are reported against the base. The saved rows add at most
   1% to `findings.json`.
5. **Tied where the source ties.** The hand inventory states for each registration whether
   its own lines or its object tie it to recorded entries, before the collector runs. Of the
   registrations it marks as tied by its own line, by the same object or through a parameter
   bound to one, at least nine of ten get at least one tied entry. Ties through a mount or
   `handed_to` are measured by the 08 probe and are not required of Go. Report
   beside it, for each application, the share of all inventory registrations whose row has at
   least one tied entry, and the number of entries behind each untied row that the source
   shows by hand. Report also, for each application, the route gaps of
   [07](07-middleware-report.md#4-decisions) with and without the lead's first-version
   bound, and how many the bound drops. This number informs, it passes or fails nothing.
   Report these numbers for juice-shop by name, also when they are zero: the route gaps with
   the bound, the route gaps without it, and the gaps of the path-neighbour comparison of
   [11](11-route-checks.md#4-decisions) computed by hand for the review routes, the routes
   under `/api/Users` and the premium route. This informs 11 and passes or fails nothing.

A failed point stops the step. Report the table to the owner before changing the plan.
Point 5 also informs the owner's choice of [08](08-registration-question.md). An untied row
shows “Entries behind it: not established” in [07](07-middleware-report.md#4-decisions). When
fewer than half of the inventory registrations of an application are tied, the report to the
owner says so for that application and names 08 as the step that can count them. 08 stays
optional. The owner decides.

**Record of the free measurement (2026-12-21).** Free scans of the 15 applications, `capital` excluded, at three
builds: before the revision (8d18e210), after the revision V1 to V9 (000d8f2c) and after its round 2 (399b9f4a).
Reader limits are out of the denominators of points 1 and 5 (287 hand rows: workspace imports 110, parameter marks 87,
a check recorded as the handler 43, wrapped exported handlers 40, class attributes 7). Point 3 counts the rows outside
the controls.

| Point | 8d18e210 | 000d8f2c | 399b9f4a | Rule | Result at 399b9f4a |
| --- | --- | --- | --- | --- | --- |
| 1 Found, a count of the positive sign not found | 117/184 (63.6%) | 125/184 (67.9%) | 128/184 (69.6%) | at least 90% | Fails |
| 1 Found, a count of the positive sign found (lead decision D-C, owner to confirm) | – | 162/184 (88.0%) | 162/184 (88.0%) | at least 90% | Fails by 4 rows; 172/184 (93.5%) with the relative `.js` import fix of PR 458 |
| 1 Minimum rows | 55/63 | 58/63 | 58/63 | all | Fails: the 5 misses are relative `.js` imports (PR 458) |
| 2 True ties | 314 rows with a false tie | 0 false in 1817 pairs | 0 false in 1812 pairs | none false | Passes |
| 3 Quiet, tied rows clearly not for requests | 236/462 (51%) | 20/179 (11%) | 10/174 (6%) | at most 25% | Passes |
| 3 Quiet, untied rows clearly not for requests | 1162/1430 (81%) | 135/157 (86%) | 94/113 (83%) | at most 25% after the positive sign, else after the answers of 08 | Fails after the positive sign: untied rows are counts offline and the answer of 08 settles them (Owner bar; 08 is required with 06) |
| 5 Structural ties | 83/108 (76.9%) | 95/108 (88.0%) | 100/108 (92.6%) | at least 90% | Passes |
| Rows saved, all applications | 2059 | 348 | 296 | – | 174 tied, 122 untied; 693 untied candidates counted without a positive sign |

Applications under half tied, named for 08: VCX-nestjs-key, oss-oopssec-store, vuln-django-play-plus (21%) and vulnpy.
juice-shop: 68 of 133 hand rows tied, 68 of 69 structural ties; route gaps of 07 943 without the bound and 0 with it;
2 gaps by the path-neighbour comparison of 11 (`PUT /rest/products/:id/reviews` without `isAuthorized`, `POST /api/Users`
without `denyAll`). The untied rows of a judged scan wait for the probe of 08.

**Record of point 4, bytes (review pass 1, 2026-12-22).** The bytes of the members of rule 4 (`registrations`,
`objects`, `untied_left_out`, `untied_without_object`, as written) over the rest of `findings.json`, free scans at the
pushed head of the pull request and at the fix of review pass 1 (with `object_tie` and the larger registration ID). The
other 9 applications stay under 1%. Scan time and peak memory are not re-measured here.

| Application | Head of the pull request | Fix of review pass 1 | Rule | Result |
| --- | --- | --- | --- | --- |
| juice-shop | 238,920 bytes, 1.347% | 244,356 bytes, 1.378% | at most 1% | Fails |
| VCX-nestjs-key | 54,418 bytes, 1.635% | 55,648 bytes, 1.672% | at most 1% | Fails |
| vulnerable-node | 43,718 bytes, 1.180% | 44,558 bytes, 1.203% | at most 1% | Fails |
| vulnerable-typescript-app | 6,784 bytes, 0.964% | 6,895 bytes, 0.979% | at most 1% | Passes |
| vuln-django-play-plus | 32,327 bytes, 0.302% | 33,137 bytes, 0.309% | at most 1% | Passes |
| dvwa | 102 bytes of empty members | 102 bytes | at most 1% | Passes |

Point 4 is a pass point, and a failed point stops the step: this record is reported to the owner, and the bar is not
reworded here.

**Record of point 4, bytes, after the size fix (2026-12-22).** Point 4, bytes, passes. The saved form of rule 4 became
compact ([design 2.4](design.md#24-registered-functions)): each location is one string
`<file>:<start line>-<end line>@<start byte>-<end byte>`, a definition in the site's file leaves out its file, a row
saves no ID (each reader derives `reg:v1:` with the recipe of design 2.5, unchanged), rows are in source order, and the
digest of a location's file comes from `files`, or from the new `shared_code.file_digests` for a file that `files` does
not list (the three configuration files of vuln-symfony that hold `text` sites). The same measurement as above, with
`file_digests` among the members, free scans of the 15 applications, `capital` excluded, at the last commit before the
fix and with the fix. Outside these members every `findings.json` is byte for byte the same, and the members hold the
same facts: the rows and objects of the earlier form, converted, equal the new ones in all 15. Both readers accept all
15 reports. Scan time and peak memory are not re-measured here.

| Application | Before the size fix | After the size fix | Rule | Result |
| --- | --- | --- | --- | --- |
| ThreatByte | 102 bytes, 0.003% | 126 bytes, 0.003% | Passes |
| dvwa | 102 bytes, 0.000% | 126 bytes, 0.000% | Passes |
| juice-shop | 244,356 bytes, 1.378% | 129,003 bytes, 0.728% | Passes |
| nodejs-goof | 11,794 bytes, 0.736% | 5,807 bytes, 0.363% | Passes |
| oss-oopssec-store | 8,760 bytes, 0.128% | 4,332 bytes, 0.063% | Passes |
| python-insecure-app | 102 bytes, 0.081% | 126 bytes, 0.101% | Passes |
| vuln-nextjs | 3,472 bytes, 0.169% | 1,833 bytes, 0.089% | Passes |
| vuln-nextjs-pollution-fixtures | 102 bytes, 0.010% | 126 bytes, 0.012% | Passes |
| vuln-symfony | 8,591 bytes, 0.212% | 4,362 bytes, 0.108% | Passes |
| vulnerable-node | 44,558 bytes, 1.203% | 23,488 bytes, 0.634% | Passes |
| vulnerable-python-app | 3,608 bytes, 0.566% | 2,814 bytes, 0.441% | Passes |
| vulnerable-typescript-app | 6,895 bytes, 0.979% | 3,694 bytes, 0.525% | Passes |
| vulnpy | 102 bytes, 0.000% | 126 bytes, 0.000% | Passes |
| vuln-django-play-plus | 33,137 bytes, 0.309% | 15,157 bytes, 0.141% | Passes |
| VCX-nestjs-key | 55,648 bytes, 1.672% | 25,800 bytes, 0.775% | Passes |

**Write the inventory from the source first.** For each pinned application list every line
that registers a function for several entries, by hand, before the collector runs. These
rows are the minimum. They name sample code for the measurement only and enter no rule.

| Application | Must be found | Case and tie |
| --- | --- | --- |
| vulnerable-node | `requireLogin` and `requireApiToken` in the route registrations of `routes/`. The two inline functions on `app` in `server.js`. | Name as a value, own lines. Inline, same object. |
| nodejs-goof | `routes.current_user` on `app` in `app.js` | Name as a value, same object |
| juice-shop | `security.isAuthorized()` on `app` and in route registrations in `server.ts`. Its inline functions on `app`. | Called, same object and own lines. Inline. |
| vulnerable-typescript-app | The two inline functions on `app` in `src/server.ts` | Inline, same object |
| vuln-django-play-plus | The eight project names in the `MIDDLEWARE` list of `vuln_django/settings.py` at the commit pinned below: `api.exceptions.record_queries`, the two in `accounts`, the two in `api.preview`, the one in `workspaces` and the two in `integrations`. The owner built this application with many weaknesses inside middleware; its `tests/catalog.json` is the answer key for them (see below). | Full name in text, untied |
| vulnerable-python-app | The function under `@app.errorhandler` in `app.py` | Mark through an object |
| VCX-nestjs-key | `publicScope` and the two inline hooks on `fastify` in `apps/gateway/src/edge/edge.ts`. `SessionGuard`, `AuthGuard` and `RolesGuard` in their provider lists. `LegacyTokenGuard` named in a decorator on a resolver method. `JsonBodyMiddleware` in `consumer.apply(…)`. | Name as a value, untied. Inline, untied. Name as a value, untied. Name as a value, own lines. Name as a value, untied. |
| oss-oopssec-store | `middleware.ts` | **Expected miss** of the general rule. Found by the existing reader in the last phase. |
| vuln-nextjs | The exported `middleware` in `pages/secure/csp-enabled.js` | **Control.** No tie to any entry. |
| dvwa, vuln-symfony, ThreatByte | No registration found by hand | **Control.** Every row is read and explained. |

**The middleware weaknesses of vuln-django-play-plus** (owner, 2026-12-21). The owner built
this public application to hold many weaknesses inside middleware. Before the base scan of 06,
its pinned copy moves to commit `2ca48b3602bcc7787ca858878011f433b726652b`, and the base is captured
again with the parent build. Its `tests/catalog.json` then lists eight expected findings in
middleware and one safe twin. After 07 the report must tie each to its middleware's
registration, and no finding of the eight may be lost against the base.

| Catalog row | Weakness | Middleware |
| --- | --- | --- |
| ORIG-022, ORIG-023 | Sensitive data in logs (CWE-532) | `RequestLoggingMiddleware` and its settings entry |
| LOG-001 | Sensitive log (CWE-532) | `TraceMiddleware` |
| CALL-002 main and variant | Sensitive log (CWE-532) | `PreviewTrace`, `attach_store_context` |
| CALL-002 twin | Safe: expected no finding | `PreviewTrace` on a listed route |
| ACC-007 | Missing authorization (CWE-862) | `ManageAreaMiddleware` |
| CONF-003 | Cross-origin (CWE-942) | `FeedOriginMiddleware` |
| CONF-006 | Clickjacking (CWE-1021) | `FrameMiddleware` |

The NestJS development application shows why the count matters and where the ties stop. Its hook `publicScope`
removes the security headers and answers any origin. It is handed to the server object once
and, read by hand, runs for every route of the gateway, 140 recorded routes in a free scan
of today. No route calls it, and no route's own line names the server object. The collector
therefore saves an untied row, and 07 says “Entries behind it: not established”. Only the
model's answer of 08 can count them. Point 5 records this case.

**Blind fixtures.** Three small applications, one for each language, with invented names
such as `bus.before`, `hub.attach` and `Pipeline::guard`. Each has a registration on an
object, one in an entry's own line, a full name in text, a start callback as a control,
two unrelated objects in one file, a marked handler class with a mark that names a guard
class, an inline handler with a callback inside, and a value handed over inside a setup function. Their author follows [the held-out check](00-performance.md#held-out-check).
They give exactly their expected rows, objects and ties, apart from differences that come from
entries today's readers do not record. Each such difference is listed with its clause and the
reader limit in `scan/cli/testdata/registrations/blind/known-differences.json`, and the test
fails on an unlisted difference and on a listed one that no longer occurs.

**Other kinds of entry.** A registration can stand before a resolver, a service method or a
queue consumer as well as before a route. `TestRegistrationTies` therefore repeats the two
ties with entries that are not routes. Use the GraphQL and gRPC test applications under
`scan/internal/langjs/testdata/`, which the existing readers already turn into entries, and
add a function to each server object. Add two small GraphQL servers whose library no reader
names. Their resolvers are function entries. Their expected rows follow from the two ties as
written, and the fixture author writes them before the collector runs.

| Fixture | Source, in short | Expected rows |
| --- | --- | --- |
| G1 · resolvers registered on the server | `gql = Server()`, `gql.resolve("Query.orders", listOrders)`, `gql.resolve("Mutation.pay", pay)`, `gql.use(audit)` | `listOrders` and `pay` hold a dangerous call, so they are function entries on `gql`. One row for each, object `gql`, untied: two function entries are not tied to each other. One row for `audit`, which holds no dangerous call and is no entry: object `gql`, tied through it to the two resolver entries. A variant in which `audit` holds a dangerous call makes it a function entry too, and its row is untied. |
| G2 · a schema built from a resolver map | `const resolvers = { Query: { orders: listOrders }, Mutation: { pay } }`, `const schema = build({ typeDefs, resolvers })`, `const handler = serve({ schema, plugins: [audit] })` | The function entries `listOrders` and `pay` have their own lines inside the object literal, which is no call, so they name no object. They give no row: an untied line of a function entry is saved only when it names an object. The line of `audit` has the object `handler`, the name the result of `serve` is bound to at that line, with no entries on it and handed to no object with entries: no positive sign, so it is counted as `untied_without_object` (round 2 of the revision), not saved. |

G2 is the honest limit of the two ties: a binding is no object, and `handed_to` starts at
an object with entries. Widening the object rule once, by grammar, would tie `audit` to both
resolvers: a binding whose value holds an entry's own line counts as an object, and
`handed_to` is followed through bindings for a stated number of steps. The free measurement
counts, on the inventory and the fixtures, how many rows that widening would tie and whether
each such tie is true. It is adopted only by an owner decision recorded in this contract and
its change log, never during implementation. Without it, G2's expected rows stand as above.

**User guide walkthrough 06.** From the JSON reference, find the registrations of one
function in the capture of 06.1, follow its object to the entries, and explain why a tie is
not a call. Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Start with a small synthetic application and the local stub pattern in `scan/cli/shared_code_test.go`.
Pin a new capture, and regenerate the captures that this step changes. Feed identical bytes to `analysis.ReadSaved`
and the Agent via `scan-inspect`, following `agent/cli/scan_packet_shared_test.go`. Mutate one
relation at a time in an unpaired copy so a manifest digest failure cannot mask a reader bug.
Reuse `TestSavedReportSchema`, `TestManifestClosedShapeAndAppliedScope` and the parity gates.
In `TestRegistrationCollectorNamesNothing` scan the new source files for the names of the
frameworks, queues and libraries that the repository's existing readers and test fixtures
mention. The list lives in the test alone.

**Run manifest inputs.** The parity of 06.3 and 06.9 covers `findings.json` and the outputs. With the collection on,
the inputs of `scan-run.json` may gain observations: the lookup of a file's manifest unit records `auxiliary_text` reads
of `package.json` files that are missing (vuln-django-play-plus gains 7, found by review pass 2). `target.inputs_sha256`
is unchanged; the record is true and changes no output.

**06.9 deviation: settings without a byte range.** The two packet v2 answers of `setting-scope/capture-php-rangeless`, by
work and by entry, were re-pinned with the compact form of point 4. They differ from the rule 3 answers in the order of
`sites` and in a site's location. The cause predates 06: the Agent's `operationSite` keys a site on file and bytes and gives
one whenever the file is set, so two settings of `config/packages/framework.yaml` whose sink spans have no bytes (lines 6 and
10) become one site with two peers, located at the first peer in work-ID order, which follows the findings digest. The
scanner gives no operation for such a span (`OperationOf`). Pull request 465 makes `operationSite` give no site for a
span without bytes and re-pins the four packet answers of this capture (v1 and v2, by work and by entry); they no longer
follow the digest, and 06.9 holds for them again (review pass 3).

**Use and cost** · The JavaScript reader resolves the uses of one function on demand. This
step asks for many functions. Measure the scan time on the application with the most entries
and on a synthetic file with 2,000 registrations on one object. Count lines visited, rows,
objects and saved bytes. Store one roster for each object, never one for each row. Run
[00](00-performance.md#7-test-strategy) before and after. Use
`go test ./scan/internal/parse ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp ./scan/internal/analysis ./scan/cli ./agent/internal/codescan ./agent/cli -count=1`
for the focused run. Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

**Step 0.** One failing test per language on the blind fixtures for each addition of section 2,
and one that an object imported from another file is one object. A language that cannot give an
addition by the existing rule is a stop.

1. Commit the blind fixtures and their expected rows. Write the hand inventory. Pin the prior binary and reports.
2. Build the three cases and the two ties as far as a listing. Run the free measurement, with the five points and the count of the widened object rule. Stop on a failed point.
3. Add rule 4, the schema and the two independent readers together. Replay mutation and old cases.
4. Add selection, budgets and limits. Run parity on the pinned requests.
5. Last phase: pass on the facts of the existing readers. Check the green boundary and the size.
6. Run the performance checkpoint and the held-out check.

**Starting shapes** · An adapter returns lines with their definition, receiver and marks.
`parse/registrations.go` builds objects and ties and interns rows. Internal names are
adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] The JSON reference ships with this change. The walkthrough in 06.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] The free measurement passed and its table is recorded. Every section 6 row has passing evidence.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- The two budgets are starting values until the free measurement.
- The held-out application is pinned (owner, 2026-12-21). See the [held-out check](00-performance.md#held-out-check).
- Whether the object rule is widened through bindings (section 7, fixture G2) is an owner
  decision after the free measurement.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 06 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results, each recorded miss and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 06 in the assigned sibling checkout at its root on report-registrations.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/06-middleware.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Copy "How far to trace" from section 2 into every brief of an agent
that changes or reviews the collector. Serialize overlaps and record each phase.
Run 00 before and after. Start with section 8: fixtures, inventory, then the free
measurement with its pass rule. Stop and report when a point of the rule fails.
Verify every criterion on the combined tip. Dispatch a fresh, explicitly modelled verifier
with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Look for a framework, queue or library name in the new files and for a list that grew.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-16 · Owner guidance · Require a public guide walkthrough in 06.D.

2026-12-16 · Bundle review · Test the difference between registration and execution.

2026-12-17 · Owner direction on general detection · Rewritten. One collector for all three
languages replaces the Express and Next.js specific collection and the three adapters of the
former step 07. The page and the packet moved to [07](07-middleware-report.md). The comparison
of neighbors in a folder became the roster of an object.

2026-12-17 · Review pass 1 · The first case is defined by three exclusions and two
directions, and base classes and marks are collected. An entry's own handler gives no row
tied to it, and two function entries are not tied to each other. The capability needed from
issue 328 is stated and checked first. The pass rule counts ties (point 5), excludes
expected misses and controls from point 1, and the GraphQL fixtures have expected rows.
The name test covers the four collector files. 06.9 keeps all outputs unchanged under rule 3.

2026-12-17 · Review pass 2 · One exclusion by span and one depth rule replace the rules on
an entry's own handler: no row from inside a handler or a class whose methods are entries,
no row for a definition that holds such a handler, own lines are the direct arguments and
marks, and the collector reads top-level statements and bodies of functions that are not
handlers. A further form is answered by a closed question in 08. A name in a decorator or
attribute on another definition stands as a value. Point 3 reports by case, direction, class
and depth. Selection counts the entries it removed.

2026-12-17 · Review pass 3 · The span exclusion applies to handlers of entries with a
registration of their own and keeps their marks, which the collector reads in such a class.
The body of a function entry is read like a setup function, and its rows are reported apart.
A placement may carry the `group` that 08 writes ([design 2.4](design.md#24-registered-functions)),
and both readers validate it from 06.

2026-12-17 · Lead decision on the route gap bound · Point 5 reports how many route gaps the
first-version bound of 07 drops on each application.

2026-12-17 · Review pass 4 · The validation of `placement` and its `group` is in section 4
and in 06.5, not only in the change log.

2026-12-17 · Review pass 7 · Section 0 names the checkpoint after 05 as a condition, as
the slice table does. Section 3 admits unlisted files by the file-list rule of the
implementation gates.

2026-12-18 · Owner direction · Older reports are not read (design 2.5): the rule 3 fields
are required under rule 3, a report of another rule gets the rescan message, and 06.5 adds no
notice for one.

2026-12-19 · [Issue 350](350-result-columns.md#4-decisions) reserves rule 3 for six outcomes.
Registration checks use rule 4 and cards based on ties use rule 5. Historical review notes retain their original numbering.

2026-12-19 · Review pass 1 · Sections 3 and 6 pin the version owner and distinguish stable records from digest-bound Agent responses.

2026-12-21 · Owner direction · Section 7 point 5 reports the route gaps of juice-shop by name, with the comparison by path of
[11](11-route-checks.md) computed by hand. It passes or fails nothing.

2026-12-21 · Owner decisions · 06 starts on [328 part 2 A](../scan/328-form-route-uses.md) (PR 418): it reads the
collection of value uses and adds the facts it lacks there, with no walk of its own (sections 2, 3, 4 and 8). Python keeps
the base behaviour of [350 M](350-router-mount-identity.md): a router with two mounts is one entry with a gap. A router
handed to two objects stands behind both until [issue 444](https://github.com/zazzcode/zazzles/issues/444). New limit
`files_unread`. Acceptance rows 06.2, 06.3, 06.4, 06.8 and 06.P and the slice table say so.

2026-12-21 · Owner decisions · Step 06 is one pull request from `report-registrations`, 06.R included, over the counted-file
cap by a declared `atomic` exception; no 06a, 06b or 06c (section 0, slice table). Every scan collects registrations, a scan of
one entry included, with its cost accepted (section 4). The decisions of the design re-check that change what a rule means are
listed in section 4.

2026-12-21 · Lead reading, before the collector · Section 4: a line that is an entry's registration ties by its own line only,
not also by the same object. A receiver that is a name of a package gives no object and no limit, so a definition named in a
mark on a handler's class ties by its own line with the object null; `object_unresolved` is for a name of the project that
could stand for more than one binding.

2026-12-21 · Lead decision on the blind fixtures (owner away; documented rules) · C1: the
contract decides; the lead amended the Python and PHP expected rows so that a definition on an
object that is no entry is also tied to the function entries handed to that object (06.2).
C2 and C3 are reader limits (a JavaScript route by a call not named after an HTTP method, a PHP
`mount(path, Class::class)`): 06.1 and section 7 now allow differences that come from entries
today's readers do not record, each listed with its clause. 06 never sets `entries_left_out`.
06.U names the two reader limits.

2026-12-21 · Implementation, lead-accepted forks · Section 4: a mark ties by its own line
only through a target that holds the handler, or when it holds the registration itself
(`TestRegistrationTiesWholeClassOrigin`). Function entries are known by their kind; a file
that a server opens by its path has no registration of its own.

2026-12-21 · Owner 2026-12-21: revision after the failed free measurement · Section 4: ties are
checked against the row (the value stands in the smallest origin that holds it, outside any
function written there; a marked definition ties at a mark line only when it holds the handler;
entry objects only from outside the handlers); a class mark gives a row of the class only; a
mark gives a row of the marked definition only through an object of the project; a project
decorator's own name or call and a project base in a class header are values (direction 1);
a value that names no definition is a count; a parameter is one binding, and passing an object
to it is one `handed_to` step; object-literal methods are inline functions; untied rows need a
positive sign, the call at their own line is not a call, rows of browser code are not saved;
budgets apply after the narrowing, tied first, per file then per scan. The owner bar (minimal
noise, few false positives) is binding. Section 7: reader limits are named with their counts,
point 5 counts structural ties only, point 3 counts tied and untied rows apart.

2026-12-21 · Review pass 1 of 06.R · "Returned" has one owner: `parse.Returned` walks by a grammar table that each adapter
supplies (`parse.ReturnGrammar`), in place of three hand-written walks. Read in addition, each as one table entry with test
rows: the last operand of JavaScript's comma operator, the value of Python's `:=`, the result of an arm of PHP's `match`. The left
side of `&&` (JavaScript) and `and` (Python) is no longer read as returned, as a function is truthy. A closure that a PHP file
itself returns stays without a label, pinned as a limit and named in the JSON reference and on the PHP page (section 4). Section 3
admits `scan/internal/report/dynamic_http_test.go` for the test of the card's text and page. The Python page says that the entry
and the function of one operation have different names.

2026-12-21 · Owner-directed revision, round 2 (after the re-measure of 000d8f2c) · Section 4: a Python decorator of the
project that only wraps the handler is a mark like any other, so its own name or call ties by the mark line; at a mark that
hands a function entry over, only what the mark is about (its own name or call, or a value standing by itself as a positional
argument) ties by its own line, and only when the mark's target holds the function, so type thunks and `sender=Model` stay
untied; the name bound at the row's own line is no positive sign unless that object is handed to an object with entries. The
further clause "not any local binding" is not taken: measured on the 169 untied rows of the re-measure it would drop 100 rows
clearly not for requests, but it loses 9 hand rows that run for requests. Section 2 and 3 name the additions. Section 7: G2's
plugin row is a count.

2026-12-22 · Lead decisions on the implementer's six points · (1) A row lists every entry it
is tied to, object entries included, when a reader adds entries (design 2.4). (2) The reader
placement as built, stated in section 4. (3) `definition_unresolved` leaves the closed list of
limits: schema, both readers, corpus, docs and 07. (4) Both readers check the untied budgets as a
ceiling, said in a comment at each check and in design 2.4. (5) An object is saved only when a
saved row names it; a name that Python binds in every module (`__name__`) is no unresolved
value, decided in `langpy` by the language. (6) Section 3 admits the files the implementation
changed outside its table, each with why (06.G).

2026-12-22 · Size fix of point 4 · The saved members of rule 4 take a compact form: locations as strings, no saved row
ID, rows in source order and `shared_code.file_digests` for files that `files` does not list. Schema v4, both readers,
the corpus, design 2.4 and 2.5, 07 and the public schema guide follow. Point 4, bytes, passes in all 15 applications
(section 7).

2026-12-22 · Review pass 2 · A location of rule 4 is saved only in a file whose path passes the readers' path rule:
the full-name search reads only safely named configuration and deploy files, and the writer checks the rule for every
location; a line it cuts is counted nowhere, as no count of this contract is for a line the readers could not check. The
Agent's registration ID recipe is pinned to the scanner's vector, and the corpus lists the IDs the scanner's reader
derives for each capture, which the Agent derives again. Row 9 of the supported scenarios states the Python decorator
order; section 7 notes the run manifest's added input observations.

2026-12-22 · Review pass 3 · Both readers check every location of rule 4 in a file that `files` lists against that file's
end line and end byte, as they check every other saved span, and refuse a second row of one derived ID. A package line whose
path fails the readers' rule is not counted in the object's total either, and the object keeps its rows. The scanner refuses
a location number that does not fit its int, as the Agent does. Section 7 records the 06.9 deviation of the settings
without a byte range.

2026-12-22 · Owner approval (design of session 15) · The positive sign is offline only: it decides what a scan
without the decision model saves. The lines before it are the candidates of [06c](06c-judge-candidates.md), and 08
asks two closed questions, the role and then the placement; 08 owns them.

2026-12-22 · Owner decision ("Yes, make it a fact"; review pass 2 of 06c) · Go leaves no candidate out as test
support. That the reader took the file of a line as a file of tests, and which files import it, are facts on the
candidate of [06c](06c-judge-candidates.md) for the decision model. Nothing of this step changes: the rows, the
`handed_to` links and which files the collection reads are as before.

2026-12-22 · Owner's rule "a wrong route is an error, a missing one is not" · Section 4, "Which function runs": the row
saves `runs`. The sentence on `app.use(make())` said that the row names the returned function as its definition. It names the called
one, in the code and in every capture.
