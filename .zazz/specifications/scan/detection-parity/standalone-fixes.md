# Standalone fixes

Small fixes that stand alone and are not part of the design of the packages. "S" numbers them. Each has one branch, one review and
one draft pull request, follows the [shared contract](contract.md), and is checked offline on all saved applications before and after.
Paths are under `scan/internal/`.

The session that wrote this plan may still do S3, S6 and S8. **Each of them may be done before a package starts; check
`stage`** and the open pull requests, and mark it here. Whatever is open when a package starts and is needed by it is wave 0 of that
package.

| # | Fix | Needed before | Paid, at most | State, 2026-12-15 |
| --- | --- | --- | ---: | --- |
| S1 | A function called through its module | | | Merged, pull request 231. Its follow-ups: 1b is [09](package-1-following-code/09-helper-results.md), 1c is [03](package-1-following-code/03-work-budget.md) |
| S2 | Password record protected against its own facts | 20 | 0, replay only | Done on branch scan-password-record-basis |
| S3 | Chained route registration | 13a | 30 | May be done before a package starts; check stage |
| S5 | PHP fields at a branch join | 05 | 20 | Open, not small |
| S6 | WSGI: fixed registry name and a crash | 13a | 30 | May be done before a package starts; check stage |
| S7 | Compiling code is not running it | none | 0 | Open, not small |
| S8 | Run manifest over its size limit | 90 | 0 | May be done before a package starts; check stage |
| S9 | A web project without entries says so | none | 0 | Open |
| S10 | URL fetches by functions of PHP in every project | none | 30 | Open |
| S11 | Deployment files read in every project | 22 | 20 | Open |
| S12 | JavaScript: a member of `module.exports` that is replaced later | none | 20 | Open |

S4 is not used: the helper depth in Python is owned by [04](package-1-following-code/04-visible-stops.md). Paid total, if all are open:
150.

## S2 Password record protected against its own facts

Done on branch scan-password-record-basis, with its own [specification](../password-record-basis.md). Before it, the answer "not a
password" made every password record Protected. In the first scan round that cleared the `md5` hasher of a sample application.
Now no answer clears such a record: it stays in Review, for every basis. The SQL column and the JavaScript setter are weak evidence
that the value is a password; [20](package-3-check-families/20-credential-storage.md) tightens them.

## S3 Chained route registration

`app.route("/x").get(f).put(g)` gives no entry, so whole handlers are invisible (`langjs/analysis.go:112-122`).

- One entry for each verb in the chain, with the path, for an application and a router, with several handlers for each verb and with
  `all`.
- A chain on an object that is not a verified receiver gives nothing new.
- Earlier handlers of the same chain count in the middleware order as Express runs them.
- No existing entry or record changes (`recorddiff`). New records judged: standard pass rule.

## S5 PHP fields at a branch join

Looked at on 2026-12-15 and left open: it is not a small fix. A request value that is written to an array element in one branch
disappears when the other branch writes the same element. In 15 small pages, 7 lost a value. There are two causes:

- Branches share one field map with the code before them (`clone` in `langphp/control.go`), so a write in one branch changes the array
  of the other, and the last one wins.
- `phpCombine` keeps the fields of the first array only (`langphp/values.go`). `phpJoin` uses it.

The shared map also carries PHP references today: `$b = &$a`, a `&$parameter`, `global` and `use (&$a)`. Copying on every write would
lose those records.

- Each branch gets its own copy of the arrays. Two names for one array still share the copy, and the joined result goes back into the
  array of before. A called function may have written it, so the names that a branch assigned are not enough.
- `phpJoin` joins fields one by one, as `phpJoinProps` does for objects. A field that only one branch has keeps its dependencies and is
  marked unknown. A branch value that is no known array, such as `$_GET`, keeps its own sources. Depth at most 8.
- Combining two values in one expression keeps today's rule. An array that is the same in both branches stays as it is.
- Cases: assign in both branches, two array literals, append in one, `switch`, `try`, nested arrays, `elseif`, two request sources, a
  write in a function called from one branch, and each reference form above as a record that must stay.
- Equal gaps, evidence and SQL writes are kept once at this join, so the fix does not make [pattern 11](01-patterns.md#11-work-that-doubles)
  worse. A test counts the size of the lists after 20 joins. Pass: linear growth.

Two neighbors: `$o["x"] = …` without an earlier `$o` is not followed at all, and `$b = $a` shares the array although PHP copies it.

## S6 WSGI: fixed registry name and a crash

The reader finds paths only through a registry with one fixed name from a sample (`langpy/entry_adapters.go:348,389`). Evidence built
with a node of another module can crash the whole scan (`langpy/dynamic_factories.go:155`).

- The registry is found by its use: a mapping that the server callback, or a function it calls, reads with a value from the request
  path. Its name does not matter.
- Evidence always uses the module that owns the node. A test with two modules of different length covers it.
- A panic in one entry or module is caught, gives a gap with the position, and the scan goes on.
- The general case, a callback without a registry, is [13](package-1-following-code/13-handler-registration.md).

## S7 Compiling code is not running it

Looked at on 2026-12-15 and left open: it removes records, so it needs the fact "compiled code" to follow a value through a variable, a
helper and a field first.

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

- If the project imports a package that today's entry readers recognize (the receivers and adapters in `langpy/routes.go:37-117`,
  `langpy/entry_adapters.go`, the JavaScript connectors in `langjs/routes.go`, `next_*.go`, `node_http.go`) and no entry came out, the report says so at the
  top, with the positions of the imports or forms. The text and JSON outputs carry the same notice.
- A project without such imports or forms shows no notice.
- It reads only what exists today, so it may run before package 1. When 13a adds framework lines, the lines join this check.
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

## S11 Deployment files read in every project

Dockerfile, Apache, nginx, cron and deployed environment files are read only when the scan includes PHP files: `finishConfiguration`
(`langphp/configuration.go:17-32`) is called by the PHP runner (`langphp/modules.go:455`). A JavaScript project with nginx
`autoindex on` gives no configuration record and no gap; the same file beside any PHP file gives one (lead, seven projects,
2026-12-15).

- The deployment readers (`scan/internal/deployconf`) run once for each project from the pipeline, whatever the languages.
- **Entry**, as `configEntry` does today (`langphp/configuration.go:73-88`): the first entry under the project root, or under the
  Symfony root where one exists, else the first entry of the report; with no entry, the gap `configuration_entry_missing`. The facts
  that `emitDeploy(out, p.root, p)` adds for a Symfony project stay. Record IDs name the file, line and check (`use:configuration:<file>:<line>:<check>`), so PHP records keep their IDs and
  requests.
- Tests: a JavaScript, a Python and a PHP project, each with a Dockerfile and an nginx file; a project with no entry. Pass: the same
  checks in all three; PHP records and requests byte-identical (`recorddiff --requests`).
- Paid check: the new records, at most 20 requests, standard pass rule. [22](package-3-check-families/22-settings.md) builds on it.

## S12 JavaScript: a member of `module.exports` that is replaced later

After `module.exports = { run }`, a top-level `exports.run = safe` still counts as the last write (`langjs/commonjs.go:85-86`),
although the `exports` name now holds an object that is no longer exported. The flow into the real `run` is lost.

- After `module.exports = <value>` at the top level, a write to `exports.<name>` no longer changes the module's exports, unless the code
  assigned `exports = module.exports` again.
- Records that came only from following the dead write are a named loss: each is listed in the pull request. Records of the real
  function are added.
- Tests: the order `module.exports` then `exports.x`, the reverse order, `exports = module.exports = {...}`, and an ES module.
- **Also here: a member replaced where the reader does not look.** For `module.exports = { run: function ... }` the reader follows the
  first function, also when a function of the module, another name of the object (`const m = module.exports; m.run = ...`) or the
  calling module replaces it later. The new function is not read and no gap is written (lead, 2026-12-15). Within the same module,
  follow the members of the literal and of such writes as alternatives; where a write cannot be resolved, keep the broad result and
  write a gap. A replacement from another module needs writes tracked across modules and stays a known miss.
- Paid check: new and changed records, at most 20 requests, standard pass rule.

## Known misses without a plan

Recorded so that they are not lost. No work is proposed here.

- The field rules of a form that one handler renders and another receives (`langpy/validation.go:20-57`); the same in PHP.
- Conversions and escapes before a SQL call in PHP are not explained to the model ([pattern 34](01-patterns.md#34-conversions-and-escapes-before-sql)).
- One sink shown several times: two entries times two call ways, plus copies.
- No test notices that a saved-report reader lacks the rule for Protected of a kind. It needs one saved protected record for each kind.
- An unknown name after `--only-family` gives a message about excluded options and does not say that the name is unknown.
- Neither saved-report reader checks the floor of 0.95 for Protected of the two database protocols (lead, 2026-12-15).
- A member of `module.exports` replaced from another module (S12 covers the same module).
- A saved report of an older format, or one whose `presentation_version` was lowered, is exported without the checks of a current
  report, so its Protected results are shown unchecked (review of pull request 245, 2026-12-15).
