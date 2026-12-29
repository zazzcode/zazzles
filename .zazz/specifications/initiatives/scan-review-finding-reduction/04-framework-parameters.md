# Scan review finding reduction 04 · A parameter that the framework fills is not a request field

[Initiative](index.md) · [Plan](implementation-plan.md#pull-requests) ·
[Rule](#the-rule) · [Records](#the-records-of-the-baseline) · [No hidden weakness](#no-real-weakness-is-hidden) ·
[Acceptance](#6-acceptance-criteria) · [Tests](#7-test-strategy) · [Open questions](#10-open-questions)

**Branch:** `review-reduction-04-framework-parameters`, from `stage`, in the assigned worktree `scan-issues-350-429`.
**Review shape:** one draft PR against `stage`, independent of 01 to 03. One reader rule needs no split.
**State:** This contract belongs to the alternative route of the plan (prove a record harmless and show it as Not
applicable, or drop it). The plan does not recommend that route; see the [plan](implementation-plan.md).
See also [risk](#risk-and-timing).
**Project and deliverable owner:** the project owner.
**Prerequisites:** the [plan and contracts](implementation-plan.md#pull-requests) are merged, the owner has answered the
proposal on input validation, the [open questions](#10-open-questions) are answered, and a fresh adversarial review of
the corrected rule has ended.
**Run log:** `.zazz/ephemeral/scan-review-finding-reduction-run-log.md`, section 04. No other tracker.
**Drafted:** 2026-12-28

## 0. Capability

### Why we need this

In `vulnapp-python`, the route `GET /admin/users` has one record: `db: SessionDep`, a request field in Review. No
request has that field. `SessionDep` is the application's name for "call `get_db` and pass the database session". The
report asks a person which rule the field must follow, and there is no field.

59 of the 1,128 Review records of the [baseline](implementation-plan.md#the-baseline-and-the-measure) are parameters
that a provider function or the framework fills. None was sent to the model. This contract removes the 17 of them for
which the reader can establish that the parameter is not taken from the request. The other 42 stay
([the records](#the-records-of-the-baseline)).

### What changes

A handler parameter gets no field-validation record when its declaration, which the scanner read, says that a
provider function or the framework fills it, and neither a request field nor the request object goes into that
provider. The parameter stays a source for every other analyzer, so a value that comes out of a provider is followed
into a dangerous call as today. Every other record stays as it is ([what may change](#what-may-change-in-a-saved-report)).

### What stays wrong

- The saved origin of such a parameter stays `http.query` where the reader does not see the marker, as with
  `db: SessionDep`. That is false, but other records carry it into their requests ([D-3](#4-decisions)).
- The reader does not follow a provider. What a provider reads from the request is not listed, before or after.
- 42 records of the baseline stay in Review although no request field has their name. 38 have a provider that takes the
  request object ([D-5](#4-decisions)). 4 are in a file that calls `setattr` ([D-9](#4-decisions)).
- This work adds no Vulnerable and no Protected result.

### Where the records come from today

All paths are under `scan/internal/langpy/`.

1. `parameters` in `input_adapters.go` takes **every** parameter of a FastAPI handler as request input (the
   condition `f.route.route.Framework == "fastapi"`). The container is `query`, unless the text has `Body(` or `File(`
   or the type is `UploadFile`.
2. `source` in the same file makes the source value and also puts it into `f.inputs`.
3. `finishValidation` in `flow.go` makes one `input_validation_candidate` for each entry of `f.inputs`, unless a SQL
   record already carries that source.
4. `validationGate` in `scan/internal/judge/validation.go` finds no field policy and does not send the record. Only
   a key that starts with `form.` can have a policy (`fieldPolicy` in `validation.go`). The key of these parameters
   starts with `query.`, so **no such record can ever get a policy from the code, or a verdict in a default scan**.

`pythonDependencyBinding` in `input_facts.go` already knows the four names of the provider marker. It only sets the
origin to `unknown`, and it does not follow an alias.

### The rule

A handler parameter is **provided**, and gets no field record, when one of these two holds:

**P1 · A provider function fills it.** All of these are true:

1. **One marker.** The declaration has one provider marker, a call of one of the four names below. It is the default
   value, or it is the only metadata in `Annotated[T, marker]` and there is no default.
2. **The marker was read.**
   - In the default: the annotation is not followed. `T` can be any type, also one from a package outside the project,
     and it can be missing. Only an annotation that is itself written as `Annotated[...]` keeps the record.
   - In the annotation: the annotation is `Annotated[...]`, or a name that leads to it by the strict lookup.
     `SessionDep` is followed to `portal/deps.py` this way.
3. **The provider was read.** The marker's first argument, or its argument `dependency`, is a name or a dotted name,
   `module.provider`, that leads by the strict lookup to one function definition of the project.
4. **The function is called as written.** It has no decorator other than `functools.lru_cache` or `functools.cache`, and
   no `*args` or `**kwargs`.
5. **Nothing of the request goes in.** Each parameter of that function is itself provided (P1 or P2). A function without
   parameters meets this. A parameter that is the request object, a plain field or has no type does not.

**P2 · The framework passes an object that is no request data.** The type is one of the six names below, and there
is no default other than `None`.

**The accepted names.** A name counts only when its import resolves to one of these full names:

| Use | Accepted full names |
| --- | --- |
| Provider marker | `fastapi.Depends`, `fastapi.Security`, `fastapi.params.Depends`, `fastapi.params.Security` |
| Response object | `fastapi.Response`, `fastapi.responses.Response`, `starlette.responses.Response` |
| Background tasks | `fastapi.BackgroundTasks`, `fastapi.background.BackgroundTasks`, `starlette.background.BackgroundTasks` |
| Metadata | `typing.Annotated`, `typing_extensions.Annotated` |

A subclass, such as `JSONResponse`, is not accepted. Its record stays.

**The strict lookup.** Every name on the way has exactly one binding, no `import *` can replace it (`replacedHere`), and
no file on the way changes names by their text. That is `boundTo` with `unchanged` set to true, and not `boundOnce`,
which sets it to false. For a name of a package, the one binding is an import statement in the file that uses the
name, and the same two conditions hold. `boundTo` cannot follow a package, so this needs a small check of its own.

**Everything else keeps its record.** A name of the path template, `{db}`, keeps its record also beside a marker, because
the reader does not decide which one wins. When one of the points is not established, nothing changes for that parameter.

| Declaration in the handler | Result | Why |
| --- | --- | --- |
| `db: Session = Depends(get_db)`, with `Session` from a package | No record | P1 in the default. The type is not followed |
| `db: SessionDep`, alias of `Annotated[S, Depends(get_db)]` | No record | P1 through the alias |
| `db: Session = Depends(database.get_db)`, with `database` a module of the project | No record | The dotted name leads to one function (point 3) |
| `response: Response`, `tasks: BackgroundTasks` | No record | P2 |
| `request: Request` | Record stays | It carries request data |
| `user: CurrentUser` with `def get_current_user(request: Request, ...)` | Record stays | The provider gets the request object (point 5) |
| `payload: dict = Depends(raw_body)` with `return await request.json()` in the provider | Record stays | The same. Here the result is the request body |
| `page: dict = Depends(paging)` with `def paging(skip: int = 0)` | Record stays | `skip` is a request field (point 5) |
| `page: Page = Depends()` or `Depends(Page)` with a class | Record stays | The constructor's parameters are request fields (point 3) |
| `item: Item = Depends(service.load)` with `service` an object | Record stays | A method of an object is not followed (point 3) |
| `token: str = Depends(scheme)`, `key: str = Security(header)` | Record stays | An object, not a function. The value is a credential of the request |
| `user: User = Depends(token_user)` with `def token_user(token: str = Depends(scheme))` | Record stays | `token` is not provided (point 5) |
| `repo: Repo = Depends(get_repo(Repo))` | Record stays | The provider is the result of a call (point 3) |
| `name: Annotated[str, AfterValidator(check)]` | Record stays | No provider marker, although it takes a function |

**FastAPI's own code agrees** (`fastapi/dependencies/utils.py`, version 0.115.0). It refuses to start with a marker in the default
beside a marker or a field declaration in `Annotated`. It passes the response and background-task objects by type.

### The records of the baseline

Counted from `findings.json` of the judged run on 2026-12-28. All 59 are in `vulnapp-python`, in Review, not sent.

| Parameter form | Records | Leave | Stay | Provider and its parameters |
| --- | ---: | ---: | ---: | --- |
| `db: SessionDep` | 19 | **15** | 4 | `get_db`, none. The 4 are in `search.py`, which calls `setattr` ([D-9](#4-decisions)) |
| `response: Response` | 2 | **2** | 0 | None, P2 |
| `user: CurrentUser` | 36 | 0 | 36 | `get_current_user`: `request: Request`, `db: SessionDep` |
| `admin: AdminUser` | 2 | 0 | 2 | `require_admin`: `user: CurrentUser` |
| **Total** | **59** | **17** | **42** | |

**The 17 that leave,** one declaration each, in `portal/routers/`:

| File | `db: SessionDep`, line | `response: Response`, line |
| --- | --- | --- |
| `admin.py` | 15, 20, 25, 33, 41, 65 | |
| `auth.py` | 31, 80, 92 | 31, 41 |
| `reports.py` | 12, 17, 22, 28, 37, 43 | |

**95 of the 112 field records of `vulnapp-python` stay:** the 42 above, 12 `request: Request`, 35 other FastAPI
parameters, and 6 Flask form and query reads. All records of the other seven samples stay.

**Effect on the numbers, and the two choices behind them.** The owner decides the first
([question 2](#10-open-questions)). The second is [D-9](#4-decisions).

| A provider that takes the request object counts as provided? | Lookup | Leave | Stay | Records, from 1,930 | Review, from 1,128 | Decided |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| **No (recommended)** | **Strict** | **17** | **42** | **1,913** | **1,111** | **41.9%** |
| No | `boundOnce` | 21 | 38 | 1,909 | 1,107 | 42.0% |
| Yes | Strict | 47 | 12 | 1,883 | 1,081 | 42.6% |
| Yes | `boundOnce` | 59 | 0 | 1,871 | 1,069 | 42.9% |

Verdicts stay 787 in every row. With the recommendation, this sample goes from 157 records to 140 and from 123 in Review to 106.

**Outside the eight: `capital`,** read during this design, so it is no unseen test. An offline scan gives 63 field
records, 53 of them with `Depends(...)` as the default. **Only 6 leave; 47 stay,** in each row of the table above.

| Records | Form | Result |
| ---: | --- | --- |
| 6 | `Depends(get_app_settings)`, a cached function with no parameters | Leave |
| 12 | Providers with a declared request field: an article, a profile or a comment by its path value, and a filter with `tag`, `author`, `favorited`, `limit` and `offset` | Stay, and must |
| 35 | Providers made by a call, such as `get_repository(X)` | Stay. The reader does not read which function the call returns |

**How the numbers were made.** A throwaway build of `fb85dfe7b` with P1 and P2 as written here scanned both
applications offline, once for each row. It is not in the repository. It checks that the rule can be built and what it
does. It is no proof of the later implementation.

### What may change in a saved report

Measured with that build: base against change on `vulnapp-python`, `capital` and a fixture of about 60 handlers.

| Part of `findings.json` | What happens |
| --- | --- |
| `uses`, `findings` | Exactly the 17 listed records go (6 in `capital`). None is new. Every other one is equal, its id included |
| `entries`, `registrations`, `dispatch_bindings`, `callables`, `invocation_contexts`, `gaps`, `shared_code` | Equal. A context keeps its inputs, `controls` and id, also when its route has no record left |
| `functions` | One row goes: `list_users` in `portal/routers/admin.py`. The table has a row for a function only while a record names it. `capital` loses none |
| `limitations` | In a judged run, the count of unsent validation records falls from 112 to 95 |
| Counts and ranks in the report | They follow the records |

One route loses its only record, `GET /admin/users`. It stays in the list of entries, as eight routes without a
record do today. **This is acceptable:** the function row described a record that is gone, and nothing refers to it.

**Where the records are removed decides this.** Skipping them in `finishValidation` looks simpler, and it changes other
records. An invocation context takes its `controls` from the records of its route, its id from the controls,
and each record takes its id from the context (`enrichInvocationEvidence` and `rekeyInvocations` in
`scan/internal/parse/entry_context.go`). In the fixture, a shell-command record got another id because the field
record beside it was skipped. No sample shows this, so [D-2](#4-decisions) removes the records after the ids are made.

**If the owner chooses "yes" in question 2,** 47 records go and seven function rows: `list_users`, `list_users_v2`, `reindex`, `me`,
`me_v2`, `remember_device` and `revenue_report`. With `boundOnce` as well, one `value_step` place in `shared_code` goes
too, at `portal/services/storage.py` 6 to 11. It stands on two field records in two routes, and one of them is a
`user: CurrentUser`. The two Confirmed path records at that helper do not change.

### No real weakness is hidden

The cases were scanned offline on `fb85dfe7b` with small fixtures, before and after. The tests of section 7 cover all of them.

| Case | What the scanner does today | After the change |
| --- | --- | --- |
| **(a1)** A provider returns a request value, and the handler puts the result into SQL or a shell command | The operation is recorded, with the parameter as its source (`sort: Sort`). The provider itself is not followed, and no gap says so | The same record, byte for byte |
| **(a2)** The provider itself has a dangerous call | With the request object as its parameter, the provider becomes an entry of its own kind, `function`, and the operation is recorded there. Without parameters, a shell call on a context variable has no record | The same in both cases |
| **(a3)** The provider declares its own request fields | No record names `skip` or `limit`. The handler parameter is the only trace of them | The handler record stays (point 5) |
| **(a4)** The provider takes the request object. It returns the body (`raw_body`), a header, or a user found by a cookie | No record names the body, header or cookie. The handler record is their only trace | The handler record stays (point 5). With "yes" in [question 2](#10-open-questions) it goes |
| **(a5)** The provider has no parameter and returns a request value that a middleware put into a context variable or a global | One record for the handler parameter. Nothing says where the value comes from | **The record goes.** This is an [accepted limit](#risk-and-timing) |
| **(b)** The whole request object | One record | The same |
| **(c)** Alias, provider or class that the reader did not read, or two markers | One record | The same |
| **(d)** A security scheme object | One record | The same. The value is a request credential |

**Three baseline records use such a parameter as a source.** One SQL record in `reports.py` (Poor practice) and two path
records in `portal/services/storage.py` (Confirmed) have `user: CurrentUser` as a source. A change that removed the source would
damage them. This is why the change is made to the field record and not to the source ([D-2](#4-decisions)). No record other
than a field record has a `db` parameter as a source.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), [design principles](../../../standards/design-principles.md) and
  [agent execution](../../../standards/agent-execution.md).
- [General detection](../../../standards/general-detection.md): "the general rule first" and "When something is not detected".
- The [plan](implementation-plan.md): "Shared design and decisions" and "The checkpoint of every deliverable".
- [Scan design](../../../standards/scan-design.md): "One rule for every language", "Facts are true of the lines they cite"
  and "Recall first". [Analyzers](../../../standards/analyzers.md): "Tests for every form and language".
- [Testing](../../../standards/testing.md): "Evidence for readers and shared decisions" and "Protect existing tests".
- [How a status is decided](../../../architecture/decisions.md#records-that-are-not-sent) and
  [entry records](../../../architecture/common-entry-dispatch.md#the-records).
- [Input validation analysis](../../../../docs/scan/analysis/input-validation.md).
- Code: the functions named in [where the records come from](#where-the-records-come-from-today), `boundTo`,
  `replacedHere`, `bindingsOf` and `declaredClass` in the same package, and `FinalizeEntries` in `scan/internal/parse`. Check the
  [standards index](../../../standards/index.yaml) again before coding.

## 2. Invariants

1. A parameter loses its field record only when P1 or P2 is established from declarations that the reader read.
   Every doubt keeps the record.
2. Every other record keeps its id, status, sources, trace, gaps, input facts and request bytes.
3. The entries and invocation contexts do not change: gaps, inputs, `controls` and ids stay. A route that loses its last
   record keeps its entry and its context. Rows of `functions` that no record names any more go. With "yes" in question 2,
   a shared place that needs a removed record can go too. Nothing else in the saved report changes, apart from counts and ranks.
4. No status, saved field, schema, question, policy or protocol changes.
5. The rule answers whether a declared parameter is a request field. It says nothing about real fields, their policy
   or their protection.
6. A parameter whose provider gets the request object or a request field keeps its record.

## 3. Scope

| Path | Change | Reason |
| --- | --- | --- |
| `scan/internal/langpy/provided_parameters.go` | New | P1 and P2 |
| `scan/internal/langpy/flow.go` | Modified | `finishValidation` notes the record of a provided parameter |
| `scan/internal/langpy/modules.go` | Modified | `report` removes the noted records after `FinalizeEntries` |
| `scan/internal/langpy/input_facts.go` | Modified | The four marker names move into one function that both callers use. No change of behavior |
| `scan/internal/langpy/provided_parameters_test.go` | New | The cases of section 7 |
| `docs/scan/analysis/input-validation.md` | Modified | Which parameters are request fields |
| `docs/scan/detection-capabilities/input-validation.md` | Modified | A row under "Not recorded", and case (a5) as a limit |
| `docs/scan/python-support.md` | Modified | The entry table says "Parameters of the handler". It names the exception |
| This contract, `index.md` beside it, `.zazz/specifications/index.md` | Modified | Evidence and state |

Eleven files at most, five of them Go. Any other file stops the work.

**Consumers, checked on `fb85dfe7b`. None has to change.** A missing record needs no reader: the scanner's saved-report
reader and the Agent read the list of uses that is there. An older saved report keeps its rows. The line in
`limitations` that counts unsent validation records falls by itself, from 112 to 95 on this sample. `--validate-run` of the base accepts
a report of the throwaway build. The published samples are refreshed separately (the owner's decision on
[refreshing the published sample reports](implementation-plan.md#decisions-for-the-owner)).

**Out of scope**

- Any decision about a real field or a missing field policy.
- Following a provider, or a record for what it reads. This would settle most of the 47 records of `capital`.
- The wrong container of `Form(...)`, `Header(...)` and `payload: dict`, and the false origin of an aliased provider.
- Text on other records, such as "No complete business-policy enforcement established for query.user".
- Reading what a provider returns. It would let a session or a user leave and keep a body, and settle most of the 36 `user` records.
- Providers in a router or decorator (`dependencies=[Depends(...)]`). They are no parameters and make no field record.

## 4. Decisions

**D-1 · No record, not a Not applicable record.** This needs the owner's answer on
[whether an injected parameter is recorded at all](implementation-plan.md#decisions-for-the-owner).

| | Not recorded (recommended) | Not applicable |
| --- | --- | --- |
| Meaning | The record's claim "this is a request field" was false, so it is not made | The claim is made and then ruled out |
| Records | 1,930 → 1,913. 17 ids disappear, all in the listed class | 1,930 stay. 17 ids change status |
| Decided share, 04 alone | 802 of 1,913, 41.9% | 819 of 1,930, 42.4%, for rows that were never a claim |
| Checkpoint, "no record is lost" | The 17 are the only allowed loss. Each id is listed in the PR | Holds without an exception |
| Saved results and the Agent | Nothing new | Nothing new in the schema, but a new typed fact and a new branch in `scan/internal/judge` |
| What a person sees | Nothing about the parameter | 17 rows about database sessions and response objects |

**D-2 · Note in `finishValidation`, remove after `FinalizeEntries`.** `finishValidation` is the only place that makes these
records and it knows the handler. It makes the record as today and notes its entry and sink. `report` in `modules.go`
removes the noted records after `FinalizeEntries` and `readUnreadCalls`, and before `attachFunctions`. So every step that
makes ids, contexts and links sees the same records as today ([why](#what-may-change-in-a-saved-report)). Two other places were weighed:

- Skipping in `finishValidation` is one step less, and it can change the id of another record in the same route.
- Changing `parameters` or `source` would remove the source that three baseline records use and could hide a flow (a1).

**D-3 · The saved origin is not corrected here.** The [input facts](../../../architecture/common-entry-dispatch.md#the-records)
of other records carry it into their requests. Two of the three affected records are Confirmed. A corrected origin
changes request bytes, needs a judged comparison and is a slice of its own.

**D-4 · A provider with a declared request field keeps the handler record.** The reader does not record the provider's
own fields, so the handler record is the only trace of them. `capital` shows it: `limit` and `offset` exist only in
a provider. Without point 5, 12 more of its records would go, and with them the only sign of real fields.

**D-5 · A provider that takes the whole request object does not count as provided.** This is a recommendation. The owner
decides it in [question 2](#10-open-questions). The reader does not read what a provider returns, and the result can be
the request itself:

```python
async def raw_body(request: Request) -> dict:
    return await request.json()

@app.post("/wallet")
async def wallet(payload: Annotated[dict, Depends(raw_body)]):
    WALLETS[payload["owner"]] = payload["balance"]
```

The record of `payload` is the route's only trace of the body. The same handler with `await request.json()` inside keeps
its `request: Request` record, so dropping `payload` would give two results for the same code. A user found
by a cookie looks the same to the reader. The cost of "no" is that 30 more records stay in Review (17 leave and not 47).
**The owner's other option, "yes":** 47 leave, or all 59 with `boundOnce`. Then a route like `/wallet` can
lose its only trace of the request body, and nobody sees it.

**D-6 · Two decorators are accepted.** `functools.lru_cache` and `functools.cache` are defined by Python and keep the
function's signature. Any other decorator can change what the framework binds, so the record stays. One trap was found:
`bindingsOf` counts `@lru_cache` itself as one more binding of that name. The check of P1 MUST ignore bindings of the kind
`decorator`, or no cached provider is accepted. `bindingsOf` itself does not change, because other analyzers use it.

**D-7 · The names are needed, and why a general rule is not enough.** The general rule would be: a parameter whose
declaration takes a function is filled by that function. It is false. `Annotated[str, AfterValidator(check)]` and
`Query(default_factory=make)` take a function and are request fields. The response object has no marker at all:
`response: Response` and `item: Item` look the same. Only the framework's own names tell
[which argument is bound](../../../standards/general-detection.md#when-something-is-not-detected), an accepted
reason for specific code. The names add precision only. Without them every record is found as today. This rule
finds nothing and removes only a wrong label, so a framework that it does not know loses nothing.

**D-8 · The language-specific reading, justified.** All of it is in `scan/internal/langpy`. Shared code gets no conditional.

| Form that is read | Why shared code or an existing reader cannot do it | What is the same for every language |
| --- | --- | --- |
| A marker in a Python default or in `Annotated` metadata | Only Python writes a binding there. `declaredClass` reads the first part of `Annotated`, the class, and drops the metadata | "The framework binds this parameter from the request", yes or not established |
| Python names of the response and background-task classes | They are Python imports | The same fact |

**D-9 · The strict lookup, at the price of 4 records.** `boundOnce` accepts a file that sets names by their text, as with
`globals()`, `exec` or `setattr`. Such a file can replace a provider, and a wrong drop is silent, so this rule refuses it. The
existing check is coarse: it refuses a file for any `setattr` call. `search.py` has `setattr(user, field, value)`, which changes a user
and no name of the file, so its 4 `db` records stay (12 with "yes"). They stay visible, which is the safe side. A finer
check would be a new rule for 4 records, so it is not proposed.

### Other languages

`input_validation_candidate` is made in two places only: `scan/internal/langpy/flow.go` and
`scan/internal/langjs/query_shape.go`.

| Language | Field records in the baseline | An injected parameter among them? |
| --- | ---: | --- |
| Python | 202: 80 Django, 10 ThreatByte, 112 vulnapp-python | 59, all FastAPI. Django's are path parameters |
| JavaScript and TypeScript | 335: 157 vuln-nextjs, 91 juice-shop, 87 oss-oopssec-store | None. The sink texts are reads of the request, such as `req.body.key`, or its named parameters |
| PHP | 0 in two samples | The reader makes no such record |
| Java | No sample in the eight | The reader makes no such record |

A NestJS fixture with `@CurrentUser()` and `@Res()` parameters gave no field record. So no other reader needs a change now.
A reader that starts to make field records from handler parameters MUST answer the same
question first, from its own declarations: argument decorators in NestJS, services and value resolvers in Symfony,
argument annotations and types in Spring.

### Relation to the proposal on field policy

The proposal (`.zazz/proposals/input-validation-without-field-policy.md`, unmerged, draft, no PR) sorts all 530
unsent field records. Its class A is the 59, and it also proposes no record for them. This contract decides nothing about
the other classes. **The two documents differ, and the owner should see both:**

| Point | The proposal | This contract |
| --- | --- | --- |
| How many of the 59 leave | All 59. It does not look at what a provider takes | 17. A provider can hand on the request body (D-5) |
| `capital` | "53 more on capital", from a count on older reports | 6 leave and 47 must stay. The 53 are all records with `Depends(...)` |
| Other records that hold such a value | "2 SQL records list `db` as a request value" | Not found, by the author or by the reviewer. Three other records have such a source, all `user: CurrentUser`: one SQL and two path records |

The proposal asks the owner whether the reader may stop making these records, whether they get no record or a Not
applicable row. This is question 1 below.
If the answer differs from this contract, this changes:

- **The records stay as observations, shown apart:** the rule stays as the way to recognize them, and they are marked
  and not removed. That needs a saved field and a new version of this contract.
- **They become Not applicable:** D-1, the scope and the checkpoint change as its table says.
- **They stay in Review:** this slice is dropped.

### The five questions

1. **Pattern:** a handler parameter that something other than the request fills.
2. **Rule and three cases:** P1 and P2. An alias to a provider, a provider in the default, and an object that the
   framework passes. `vulnapp-python` shows the first and third, `capital` the second.
3. **Every language:** the fact is common. Only `langpy` makes the wrong record, so `langpy` owns the reading (D-7, D-8).
4. **Simplest version:** drop every parameter with a marker. It would hide the filter fields of `capital` and every
   security credential.
5. **How it fails:** an unread form keeps its Review record, which a person sees. A wrong drop is not visible in the
   report. That is why each point needs a read declaration, and why a person reads all 17 and the 6 of `capital`.

### Risk and timing

**Recommendation: not recommended now. This slice can stand alone or wait for Declared Facts.**

- It removes rows and adds no result. A wrong drop is silent, unlike a wrong label in 01 to 03.
- [Recall first](../../../standards/scan-design.md#recall-first-confidence-informs) asks to reduce false findings with
  better evidence and never by hiding them. This contract holds that a parameter that is no request data is no finding. The owner
  should confirm that reading ([question 1](#10-open-questions)).
- The gain is the smallest of the slices: 17 rows in one of eight samples, and 6 of 53 in `capital`.
- It depends on neither 02 nor 03. It changes only the Python reader, so the order can change without rework.

**Accepted limits.** The first two can drop a record, and no report shows it. The third keeps one:

- A provider without parameters can return a request value that a middleware put into a context variable or a global (a5).
  The reader does not read what a provider returns. The guide names this limit.
- An application can replace a provider while it runs, with `app.dependency_overrides` or by setting a name of another
  module. FastAPI documents the first for tests.
- `import shop.db` with `Depends(shop.db.get_db)` is not followed by the existing lookup. The record stays.

## 5. Agent implementation rules

- Follow [authorization and delivery](../../../standards/agent-execution.md#authorization-and-delivery) and
  [delegated agents](../../../standards/agent-execution.md#delegated-agents). One implementer is enough. The reviewer and
  the agent that fixes findings are each a different agent from the author. Every agent has an explicit, visible model.
- Commit and push to the feature branch only. A person merges.
- Run commands from the repository root. The implementer makes no paid model call. The lead runs the judged
  [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable) of the plan for this slice with `gemini-decision-1`. Open no answer key.
- No name from a sample goes into code or fixtures.
- **Stop and ask the owner** when an existing test needs an edit, a file outside section 3 is needed, a record moves
  that is not in the listed class, any other record or context differs in a byte, or a review finds a third form that drops request data.

## 6. Acceptance criteria

- **AC1 · Provided parameters get no field record.** For each "leaves" case of section 7, no
  `input_validation_candidate` has that parameter as its sink. Verified by `TestProvidedParameters`.
- **AC2 · Request fields keep theirs.** For each "stays" case, exactly one such record exists, with the same sink, gap and
  id as on the base. Verified by the same test for the sink and gap, and by AC5 for the ids.
- **AC3 · Flows are kept.** A provider result that reaches a SQL text and one that reaches a shell command give the same record as on the
  base, with the parameter as source. A provider with a dangerous call is still an entry of its own. The context of each route keeps
  the handler among its `controls`. Verified by `TestProvidedParameterStaysASource`.
- **AC4 · Existing tests pass unchanged,** among them `TestPythonInputAnnotationAndPathFacts`, which holds the origin of a
  direct marker. The throwaway build needed no edit to a test in `scan` or `internal`.
- **AC5 · The baseline moves as listed.** Steps 1 to 4 of the
  [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable), offline and compared by use id: exactly the
  [17 listed records](#the-records-of-the-baseline) are gone, none is new, and every remaining record is equal as JSON
  apart from its rank. The other parts change only as [the table](#what-may-change-in-a-saved-report) says: `entries`,
  `invocation_contexts` and `shared_code` are equal, and `functions` loses the one row `list_users`. A person reads all 17 declarations.
- **AC6 · `capital` is reported apart.** The 6 records of `get_app_settings` are gone, the other 57 field records stay, and every
  other part of the report is equal.
- **AC7 · The gates pass.** `gofmt -l scan` prints nothing. `go vet ./...` and `go test ./...` pass.
- **AC8 · The guides say it.** The three pages of section 3 name what is not a request field and the limit (a5).
  `go test ./tools/docguard` passes.
- **AC9 · The scope is clean.** `git diff stage...HEAD --stat` lists only files of section 3.

## 7. Test strategy

Two tests in `scan/internal/langpy/provided_parameters_test.go`, on synthetic sources with the existing helper
`pythonFixture`. Names and shapes differ from the samples.

**`TestProvidedParameters`**, one table. Each handler also has a plain field, `note: str`, that must stay.

| Leaves | Stays |
| --- | --- |
| Marker in the default, with a type from a package outside the project; with no type; `Security` with a function and scopes; `use_cache=False` | Alias from a package that is not in the project; alias with two bindings; alias through `import *` |
| `Depends(module.provider)`, with a module of the project | `Depends(service.method)` on an object; a dotted name after `import package.module` |
| Marker in `Annotated`, in the handler | Provider that is imported and unread; provider that a call returns; a lambda |
| Alias in the same file; alias through an import with another name; `module.Alias` | Class as provider; `Depends()` with no argument |
| `dependency=` by name | Provider with a plain field; provider whose own provider has one, two levels down |
| Provider that is async, or yields | Provider with `*args`; with `**kwargs`; with an unknown decorator |
| Provider with `lru_cache`; with `cache` | Token scheme and key scheme as objects; provider that takes a token scheme |
| Provider whose only parameter is provided; provider that takes the response object | **Provider with the request object that returns the body**; the same one level down |
| Each accepted response and background-task name; one under an import alias; `response: Response = None` | `Annotated` with the marker and a `Query()`; a marker in the default beside `Annotated` metadata |
| Marker under an import alias; `fastapi.Depends` | Provider with a parameter that has no type |
| | A parameter named in the path template; `Annotated[str, AfterValidator(f)]`; the whole request object; `JSONResponse` |
| | A class of the project named `Response`; a function of the project named `Depends` |
| | Provider in a file that calls `globals()`; handler in a file that calls `setattr`; provider name that a later `import *` can replace |
| | Two providers that name each other: the scan ends and both records stay |

**`TestProvidedParameterStaysASource`**: a provider without parameters returns the value of a context variable, so its parameter
is provided. The handler puts the result into a SQL text in one route and a shell command in another. A second provider takes the request object
and runs a SQL text with a cookie. Assert the kind, source text and entry kind of each record.
In the route with the shell command, the provided parameter is the only field, and the context MUST still hold the handler in
`controls`. A build that skips the record in `finishValidation` fails there (D-2). All these cases MUST pass on the base too, because they guard what
must not change.

**Red and green.** On the base, all "leaves" cases MUST fail and all "stays" cases MUST pass. Then disable point 5 alone:
the "plain field" and "request object" cases MUST fail. This shows that the test holds the point that matters most.

**Not tested again.** `validationGate` and the report have tests, and this change does not touch them. No second
language has a test, because no other reader makes the record.

## 8. Execution sequence

1. Verify the checkout, the branch and the standards index. Record the answers to section 10 in the run log.
2. Scan the eight samples and `capital` offline with the base binary. Keep the output outside the repository.
3. Add both tests. Run `go test ./scan/internal/langpy -run 'TestProvidedParameter' -count=1`. Expect only the "leaves"
   cases to fail.
4. Add the check. The shape, with names free to change:

   ```go
   // providedParameter reports a parameter of the handler that the code declares as filled by a
   // provider function or as an object of the framework. What was not read is not provided.
   func (f *pythonFlow) providedParameter(source analysis.Evidence) bool {
       p := f.handlerParameter(source) // nil when the source is not a parameter of the handler
       return p != nil && !pythonPathParameter(f.route.route.PathPattern, parameterKey(p)) &&
           f.set.provided(f.route.module, p)
   }

   // provided is P1 or P2. Its answer for a provider function is kept in the set by function, so
   // that a shared provider is read once. While it is being read the answer is no, so a cycle ends.
   func (s *pythonSet) provided(m *pythonModule, parameter *sitter.Node) bool
   ```

   `finishValidation` calls it when it has the sink, and notes the entry id and the sink. The record is made as today.
   `report` removes the noted field records between `readUnreadCalls` and `attachFunctions` (D-2). The marker is resolved in the
   module that declares it, which for an alias is not the handler's module.
5. Run the package tests, the point 5 control of section 7, then the gates of AC7.
6. Scan again and compare (AC5, AC6). List the 17 declarations with file and line in the PR.
7. Update the three guides and both indexes. Run `doc-check`. Open the draft PR and start the
   [review-fix loop](../../../../.agents/skills/pr-review-fix-loop/SKILL.md).

## 9. Definition of done

- [ ] The open questions are answered and logged, and the owner has answered the proposal.
- [ ] AC1 to AC9 pass, with commands and results in the PR.
- [ ] A person who did not build the rule has read all 17 declarations and the 6 of `capital`.
- [ ] The PR gives the 17 ids as the only lost records, and `capital` apart from the eight.
- [ ] A fresh agent that did not write the change has verified each criterion.

## 10. Open questions

The answers are in the plan's [decisions for the owner](implementation-plan.md#decisions-for-the-owner), by subject.

1. **Is a parameter that the framework fills simply not recorded** (the plan's decision on not recorded or Not applicable, D-1)?
   This includes that "recall first" does not cover a record whose claim is false. Recommended: yes.
2. **Does a provider that takes the whole request object count as provided** (the plan's decision on that provider, D-5)?
   Recommended: **no**. 17 records leave and 42 stay. Every parameter whose provider gets the request object keeps its record.
   **The other option, yes:** 47 leave and 12 stay, or all 59 leave with the looser lookup of D-9. A route whose provider
   returns the request body can then lose its only trace of it. The guide would have to say so, and the "request object" cases of
   section 7 would move to "leaves".

## 11. Run log

Use section 04 of the shared run log named above. Record the answers to section 10, the red and green runs, the point 5
control, the comparison counts, deviations and review findings.

## 12. Implementation prompt

```text
Implement .zazz/specifications/initiatives/scan-review-finding-reduction/04-framework-parameters.md on branch
review-reduction-04-framework-parameters, from the current stage, in the assigned worktree. Read AGENTS.md,
.zazz/standards/design-principles.md, .zazz/standards/general-detection.md, .zazz/standards/agent-execution.md, the
contract and section 04 of its run log first. Do not start while an open question or the proposal on field policy has
no answer from the owner. Take the offline base scans, then write the tests and show the "leaves" cases failing. Change only whether a
field record is in the report: every id, context, source, trace, origin and request stays as it is. Make no paid model call (the lead
runs the judged checkpoint of the plan for this slice with gemini-decision-1), open no answer key and edit no existing test. Stop on any condition of section 5. Finish with a draft PR against stage that
gives the evidence for AC1 to AC9. Do not merge.
```

## 13. Implementation and review change log

| Date | Change | Reason and evidence |
| --- | --- | --- |
| 2026-12-28 | Independent review of the first draft, reviewer model opus: 2 blocking, 4 should fix, 3 minor. All nine taken in by a separate agent, model opus. Nothing is implemented | Offline scans with a throwaway build of the rule. No paid call |
| 2026-12-28 | Aligned with the reworked plan: release timing removed, plan references updated (routine edit, Sonnet) | The plan no longer gates on a release |
| 2026-12-28 | The prerequisites name the fresh review of the corrected rule, as the plan does | Pass 3 of PR 901, model opus |

What the review changed:

| Finding | Severity | Change |
| --- | --- | --- |
| Skipping the records changes invocation contexts | Blocking | The records are removed after the ids are made (D-2). Contexts and the shared place are now equal, and one function row goes. The check also found that skipping can change the id of another record, which the review had not seen |
| A provider with the request object can return the body | Blocking | D-5 and question 2 now recommend "no". Point 5, invariant 6 and all counts follow |
| Point 2 excluded `db: Session = Depends(get_db)` | Should fix | With the marker in the default, the annotation is not followed |
| `Depends(module.provider)` had no test case | Should fix | Added, with `Depends(service.method)` as the case that stays |
| Differences to the proposal were not named | Should fix | A table in the section on the proposal |
| Stale and missing decision numbers | Should fix | Decisions are named by subject, without a number |
| A name of the path template "is always a request field" | Minor | Corrected: the reader does not decide which one wins |
| The accepted names were not listed | Minor | Listed in the rule |
| `boundOnce` accepts a file that sets names by text | Minor | The strict lookup. It keeps 4 more records, so 17 leave and not 21 (D-9) |
