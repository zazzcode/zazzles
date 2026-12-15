# Small standalone fixes

Fixes that stand alone and are not part of the design of this package. The session that wrote the package works on them and may not finish all. The lead updates the last column when that session closes. Whatever is open
then belongs to wave 0 of the [plan](README.md): one branch, one review and one draft for each, in this order. The rules of the [shared contract](contract.md) apply. Paths are under `scan/internal/`, at `origin/stage`
`d644a960`.

| # | Fix | Needed before | State, 2026-12-15 |
| --- | --- | --- | --- |
| S1 | A function called through its module | 03 | In review, pull request 231 |
| S2 | Password record protected against its own facts | 20 | Open |
| S3 | Chained route registration | 13 | Open |
| S5 | PHP fields at a branch join | 05 | Open |
| S6 | WSGI: fixed registry name and a crash | 13 | Open |
| S7 | Compiling code is not running it | none | Open |
| S8 | Run manifest over its size limit | 90 | Open |

S4 is not used: the helper depth in Python is owned by [04](04-visible-stops.md).

## S1 · A function called through its module

JavaScript loses every operation in a function that is called as `store.find(x)` when the module exports an object. Specification and history: [following a function called through its module](../js-module-member-calls.md).

- Its acceptance table holds, its third review has no open blocking finding, and the paid check passed on the final head.
- The output of an unmodeled query behind a destructured or same-file helper is not part of it: [09](09-helper-results.md).

## S2 · Password record protected against its own facts

`judge/account.go:193-196` makes a password record Protected whenever the model answers "not a password", with any probability, also when the record rests on a hasher setting or a hasher class. A weak hasher that is in use could be
cleared. Reproduce it first with a stubbed answer.

- For the bases `configuration` and `hasher_class`, the answer `not_password` is a contradiction and the record stays in Review.
- For the other bases it gives Protected only when nothing in the recorded basis says that the value is a credential; otherwise Review.
- Tests with stubbed answers for each basis. No request changes. The status changes on saved answers are listed by a replay without new requests.

## S3 · Chained route registration

`app.route("/x").get(f).put(g)` gives no entry, so whole handlers are invisible (`langjs/analysis.go:112-122`).

- One entry for each verb in the chain, with the path, for an application and a router, with several handlers for each verb and with `all`.
- A chain on an object that is not a verified receiver gives nothing new.
- Earlier handlers of the same chain count in the middleware order as Express runs them.
- No existing entry or record changes.

## S5 · PHP fields at a branch join

`phpCombine` keeps the fields of the first branch only (`langphp/values.go:254-256`). A request value that is written to an array element in one branch disappears when the other branch writes the same element.

- `phpJoin` joins fields one by one, as `phpJoinProps` does for objects. A field that only one branch has keeps its dependencies and is marked unknown. Depth at most 8.
- Combining two values in one expression keeps today's rule.
- Cases: assign in both branches, append in one, `switch`, nested arrays, `elseif`, two request sources.
- Equal gaps and evidence are kept once at this join, so the fix does not make [pattern 11](01-patterns.md#11-work-that-doubles) worse. A test counts the size of the lists after 20 joins.

## S6 · WSGI: fixed registry name and a crash

The reader finds paths only through a registry with one fixed name from a sample (`langpy/entry_adapters.go:348,389`). Evidence built with a node of another module can crash the whole scan (`langpy/dynamic_factories.go:155`).

- The registry is found by its use: a mapping that the server callback, or a function it calls, reads with a value from the request path. Its name does not matter.
- Evidence always uses the module that owns the node. A test with two modules of different length covers it.
- A panic in one entry or module is caught, gives a gap with the position, and the scan goes on. It is never silent.
- The general case, a callback without a registry, is [13](13-handler-registration.md).

## S7 · Compiling code is not running it

Python `compile(text, …)` is recorded as code execution (`langpy/code_redirect.go:22`). It builds an object.

- A call of `compile` alone gives no code execution record. Its result is a value that carries its sources and the fact "compiled code".
- `exec` or `eval` of that value gives the record, with the request source, also through a variable, a helper and a field.
- `re.compile` and a project function named `compile` are unaffected.
- The removed records are listed: each is a `compile` whose result is never run. Until values are followed further, a result that leaves the read code keeps a record in Review.

## S8 · Run manifest over its size limit

The run manifest is limited to 16 MiB. A scan of a large project writes its findings and then fails on the manifest, so remediation cannot use it.

- A report with 5,000 entries gets a valid manifest, or the same information in a split form that both readers accept, or the limit is raised with a measured reason.
- A failed manifest says what was too large and does not hide that the findings were written.
- The choice is written down. The manifest schema stays closed: a new form is a new version.

## Known misses without a plan

Recorded so that they are not lost. No work is proposed here.

- The field rules of a form that one handler renders and another receives (`langpy/validation.go:20-57`); the same in PHP.
- Conversions and escapes before a SQL call in PHP are not explained to the model ([pattern 34](01-patterns.md#34-conversions-and-escapes-before-sql)).
- One sink shown several times: two entries times two call ways, plus copies.
