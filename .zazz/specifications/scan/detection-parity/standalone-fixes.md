# Standalone fixes

Small fixes that stand alone and are not part of the design of the packages. "S" numbers them. Each has one branch, one review and
one draft pull request, follows the [shared contract](contract.md), and is checked offline on all saved applications before and after.
Paths are under `scan/internal/`.

The session that wrote this plan may still do S2, S3, S5, S6, S7 and S8. **Each of them may be done before a package starts; check
`stage`** and the open pull requests, and mark it here. Whatever is open when a package starts and is needed by it is wave 0 of that
package.

| # | Fix | Needed before | Paid, at most | State, 2026-12-15 |
| --- | --- | --- | ---: | --- |
| S1 | A function called through its module | | | Merged, pull request 231. Its follow-ups: 1b is [09](package-1-following-code/09-helper-results.md), 1c is [03](package-1-following-code/03-work-budget.md) |
| S2 | Password record protected against its own facts | 20 | 0, replay only | May be done before a package starts; check stage |
| S3 | Chained route registration | 13a | 30 | May be done before a package starts; check stage |
| S5 | PHP fields at a branch join | 05 | 20 | May be done before a package starts; check stage |
| S6 | WSGI: fixed registry name and a crash | 13a | 30 | May be done before a package starts; check stage |
| S7 | Compiling code is not running it | none | 0 | May be done before a package starts; check stage |
| S8 | Run manifest over its size limit | 90 | 0 | May be done before a package starts; check stage |
| S9 | A web project without entries says so | none | 0 | Open |
| S10 | URL fetches by functions of PHP in every project | none | 30 | Open |

S4 is not used: the helper depth in Python is owned by [04](package-1-following-code/04-visible-stops.md). Paid total, if all are open:
140.

## S2 Password record protected against its own facts

`judge/account.go:193-196` makes a password record Protected whenever the model answers "not a password", with any probability, also
when the record rests on a hasher setting or a hasher class. A weak hasher that is in use could be cleared. It happened: in
the first scan round the `md5` hasher of vuln-symfony (`config/packages/security.yaml:5`, basis `configuration`) was Protected. The
same rule stands in both saved-report readers (`analysis/saved_protection.go:99`, `agent/internal/codescan/wire_protection.go:277`).

- For the bases `configuration` and `hasher_class`, the answer `not_password` is a contradiction and the record stays in Review.
- For the other bases it gives Protected only when nothing in the recorded basis says that the value is a credential; otherwise Review.
- Tests with stubbed answers for each basis. No request changes. The status changes on saved answers are listed by a replay without new
  requests. Pass: no record moves toward Protected.

## S3 Chained route registration

`app.route("/x").get(f).put(g)` gives no entry, so whole handlers are invisible (`langjs/analysis.go:112-122`).

- One entry for each verb in the chain, with the path, for an application and a router, with several handlers for each verb and with
  `all`.
- A chain on an object that is not a verified receiver gives nothing new.
- Earlier handlers of the same chain count in the middleware order as Express runs them.
- No existing entry or record changes (`recorddiff`). New records judged: standard pass rule.

## S5 PHP fields at a branch join

`phpCombine` keeps the fields of the first branch only (`langphp/values.go:254-256`). A request value that is written to an array element
in one branch disappears when the other branch writes the same element.

- `phpJoin` joins fields one by one, as `phpJoinProps` does for objects. A field that only one branch has keeps its dependencies and is
  marked unknown. Depth at most 8.
- Combining two values in one expression keeps today's rule.
- Cases: assign in both branches, append in one, `switch`, nested arrays, `elseif`, two request sources.
- Equal gaps and evidence are kept once at this join, so the fix does not make [pattern 11](01-patterns.md#11-work-that-doubles) worse.
  A test counts the size of the lists after 20 joins. Pass: linear growth.

## S6 WSGI: fixed registry name and a crash

The reader finds paths only through a registry with one fixed name from a sample (`langpy/entry_adapters.go:348,389`). Evidence built
with a node of another module can crash the whole scan (`langpy/dynamic_factories.go:155`).

- The registry is found by its use: a mapping that the server callback, or a function it calls, reads with a value from the request
  path. Its name does not matter.
- Evidence always uses the module that owns the node. A test with two modules of different length covers it.
- A panic in one entry or module is caught, gives a gap with the position, and the scan goes on.
- The general case, a callback without a registry, is [13](package-1-following-code/13-handler-registration.md).

## S7 Compiling code is not running it

Python `compile(text, ...)` is recorded as code execution (`langpy/code_redirect.go:22`). It builds an object.

- A call of `compile` alone gives no code execution record. Its result is a value that carries its sources and the fact "compiled code".
- `exec` or `eval` of that value gives the record, with the request source, also through a variable, a helper and a field.
- `re.compile` and a project function named `compile` are unaffected.
- Every removed record is listed: each is a `compile` whose result is never run. A result that leaves the read code keeps a record in
  Review.

## S8 Run manifest over its size limit

The run manifest is limited to 16 MiB. A scan of a large project writes its findings and then fails on the manifest, so remediation
cannot use it.

- A report with 5,000 entries gets a valid manifest, or the same information in a split form that both readers accept, or the limit is
  raised with a measured reason.
- A failed manifest says what was too large and does not hide that the findings were written.
- The choice is written down. The manifest schema stays closed: a new form is a new version.

## S9 A web project without entries says so

Taken from 13 on review. An empty report of a web project looks clean today.

- If the project imports a package that has a framework line or a connector, or a registration form of
  [13](package-1-following-code/13-handler-registration.md#41-a-registration) appears, and no entry came out, the report says so at the
  top, with the positions of the imports or forms. The text and JSON outputs carry the same notice.
- A project without such imports or forms shows no notice.
- Tests: a Flask project whose application is built in a function (no entry today: notice), a Flask project at module level (entries:
  no notice), a library without a web package (no notice). No record and no request changes.

## S10 URL fetches by functions of PHP in every project

`file_get_contents`, `fopen`, `readfile`, `file`, `copy`, `curl_init`, `curl_setopt` and `curl_setopt_array` with a request value in the
address give an SSRF record only in Symfony projects: `symfonyURLBuiltin` returns when `f.symfony == nil`
(`langphp/php_url_open.go:21`). These functions belong to the language and its bundled extensions, so the framework does not matter.

- The URL functions record in every PHP project, with the contract of today (`php-url-open-v1`).
- Only adds: in a project that is not a Symfony project, the path traversal record of a stream with a fixed remote address stays, as
  today. The suppression of that record stays for Symfony projects.
- Tests: plain PHP with `file_get_contents("http://" . $_GET['h'])`, `curl_init($_GET['url'])`, `curl_setopt` with `CURLOPT_URL`; a
  fixed address with a request value only in the path; a local file path. Pass: SSRF records for the first three, none for a local path.
- Paid check: the new records, at most 30 requests, standard pass rule.
- The SSRF coverage page stops saying "Symfony projects".

## Known misses without a plan

Recorded so that they are not lost. No work is proposed here.

- The field rules of a form that one handler renders and another receives (`langpy/validation.go:20-57`); the same in PHP.
- Conversions and escapes before a SQL call in PHP are not explained to the model ([pattern 34](01-patterns.md#34-conversions-and-escapes-before-sql)).
- One sink shown several times: two entries times two call ways, plus copies.
- No test notices that a saved-report reader lacks the rule for Protected of a kind. It needs one saved protected record for each kind.
- An unknown name after `--only-family` gives a message about excluded options and does not say that the name is unknown.
