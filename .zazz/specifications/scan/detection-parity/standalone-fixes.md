# Standalone fixes

Small fixes that stand alone and are not part of the design of the packages. "S" numbers them. Each has one branch, one review and
one draft pull request, follows the [shared contract](contract.md), and is checked offline on all saved applications before and after.
Paths are under `scan/internal/`.

The session that wrote this plan did S2, S3, S6 and S8, and looked at S5 and S7. **A fix that is done may still be in an open pull
request; check `stage`** and the open pull requests, and mark it here. Whatever is open when a package starts and is needed by it is wave 0 of that
package.

| # | Fix | Needed before | Paid, at most | State, 2026-12-16 |
| --- | --- | --- | ---: | --- |
| S1 | A function called through its module | | | Merged, pull request 231. Its follow-ups: 1b is [09](package-1-following-code/09-helper-results.md), 1c is [03](package-1-following-code/03-work-budget.md) |
| S2 | Password record protected against its own facts | 20 | 0, replay only | Merged, pull request 253 |
| S3 | Chained route registration | 13a | 30 | Merged, pull request 251 |
| S5 | PHP fields at a branch join | 05 | 20 | Open, not small |
| S6 | WSGI: fixed registry name and a crash | 13a | 30 | Merged, pull request 252 |
| S7 | Compiling code is not running it | none | 0 | Open, not small |
| S8 | Run manifest over its size limit | 90 | 0 | Merged, pull request 254 |
| S9 | A web project without entries says so | none | 0 | Open |
| S10 | URL fetches by functions of PHP in every project | none | 30 | Open |
| S11 | Deployment files read in every project | 22 | 20 | Open |
| S12 | JavaScript: a member of `module.exports` that is replaced later | none | 20 | Open |
| S13 | Express: routes that are dropped without a word | none | 20 | Merged, pull request 262, [specification](../express-dropped-routes.md) |
| S14 | Express: a guard that does not run before the handler is credited | none | 10 | Merged, pull request 262 |
| S15 | Fastify and Hapi: routes in a plugin or on a server made in a function | 13a | 30 | Merged, pull request 263, [general rule](../general-node-routes.md) |
| S16 | Next.js: a page that is a class | none | 20 | Open, pull request 267 |
| S17 | The limit of references | 90 | 0 | Open |
| S18 | Python: missed log calls, and a log record that is Protected beside a raw secret | none | 0 | Merged, pull request 258, [specification](../python-log-calls.md) |
| S19 | One project list of sensitive field names for Code Scan and the Agent | none | 0 | Merged, pull request 260, [specification](../project-sensitive-fields.md) |

The review of S6 found one more fix, which has no number: [every branch of a Python `elif` chain](../python-elif-chains.md) is followed,
pull request 255.

S4 is not used: the helper depth in Python is owned by [04](package-1-following-code/04-visible-stops.md). Paid total, if all are open:
230. S13 to S16 were found on 2026-12-15, after the plan was counted; their 80 requests are not part of its approval.

## S2 Password record protected against its own facts

Merged in pull request 253, with its own [specification](../password-record-basis.md). Before it, the answer "not a
password" made every password record Protected. In the first scan round that cleared the `md5` hasher of a sample application.
Now no answer clears such a record: it stays in Review, for every basis. The SQL column and the JavaScript setter are weak evidence
that the value is a password; [20](package-3-check-families/20-credential-storage.md) tightens them.

## S3 Chained route registration

Merged in pull request 251, with its own [specification](../express-route-chains.md).
Before it, `app.route("/x").get(f).put(g)` gave no entry, so whole handlers were invisible.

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

Merged in pull request 252; the [specification](../wsgi-path-registry.md) owns the behavior. Before it, the reader found
paths only through a registry with one fixed name from a sample, and evidence built with a node of another module could crash the whole
scan.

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

Merged in pull request 254, with its own [specification](../run-manifest-limit.md): the limit is now 128 MiB.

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

## S13 Express: routes that are dropped without a word

Done with S14, in one pull request: [specification](../express-dropped-routes.md).

On a verified receiver these forms give no entry, no record and no gap in `--analyze` (lead, 2026-12-15):

```js
app.options('/x', h); app.head('/x', h)          // verbs that are not read
app.route('/x').options(h)                       // the same verbs in a chain
app.get(PATH, h); app.get(/^\/x/, h)             // the path is no literal text
app.get(`/x`, h)                                 // a template string, also without a value in it
app.get('x', h)                                  // the path does not start with "/"
app.get('/x', h /* note */)                      // a comment after the last handler
app.get('/x', (h)); app.get('/x', on ? h : h2)   // a handler in parentheses or a choice; in TypeScript also `h as any`
app.use(gate).get('/x', h)                       // a registration or a chain behind another call
ROUTES.forEach(r => app.get(r.path, r.handler))  // a loop that is not for...of; also a counting loop
for (const m of LIST) app.use(m)                 // `use` in a loop
```

- `options` and `head` are read as every other verb. A comment is never taken for a handler or a path.
- A template string without a value is a literal path. Parentheses and type assertions around a handler are read through, and a call
  on the result of a registration has the same receiver.
- Each other form gives one report gap at its call: `dynamic_path`, or `dynamic_registration_unresolved` in a loop. Reading the loops is
  the work of [13a](package-1-following-code/13-handler-registration.md).
- A call that is no registration stays silent, such as `app.get('setting')` with one argument.
- Paid check: the new records, at most 20 requests, standard pass rule.

## S14 Express: a guard that does not run before the handler is credited

Done with S13: [specification](../express-dropped-routes.md#behavior-guards).

In `app.post('/x', work, auth, done)` the function `work` runs before `auth`. Its record says that `auth` guards it (`access`
`unresolved`, or `required` for a listed middleware). That can hide a missing check. A route chain already has the right order
([S3](#s3-chained-route-registration)).

The same wrong credit comes from another router of the file. Here `signedIn` never runs for the generated endpoint of `app`, and the
endpoint still gets the access `required`. A `use` call on one router is credited to the routes of another one as well.

```js
const office = express.Router();
office.delete('/parcels/:id', signedIn);
finale.resource({ model: Parcel, endpoints: ['/parcels', '/parcels/:id'] });   // on app
```

- A guard counts only on the receiver of the route, or on one that mounts it.
- A handler is credited only with what runs before it, as `stagesBefore` gives it, in the direct form as well.
- Records move only away from Protected. Each changed record is listed in the pull request.
- Paid check: the changed requests, at most 10, standard pass rule.

## S15 Fastify and Hapi: routes in a plugin or on a server made in a function

```js
async function routes (fastify) { fastify.get('/x', h) }
fastify.register(routes)                                        // no entry, no gap
function build () { const app = Fastify(); app.get('/x', h); return app }   // no entry, no gap
```

This is the usual way to write a Fastify application, so a scan of one can look clean although nothing was read. The same holds for
`server.register(plugin)` of Hapi.

- A function of the project that is passed to `register` of a verified server is read with its first parameter as that server. The
  `prefix` option is joined to the path.
- A server created in a function is followed as [13a](package-1-following-code/13-handler-registration.md#42-the-receiver) follows a
  receiver. If 13a is done first, only the plugins remain here.
- A plugin that cannot be resolved gives a gap at its `register` call.
- Paid check: the new records, at most 30 requests, standard pass rule.

Done in its own [specification](../fastify-hapi-plugins.md), together with [routes of any Node framework](../general-node-routes.md).

## S16 Next.js: a page that is a class

A page `class Page extends React.Component` with `static async getInitialProps(ctx)` gives no entry and no gap, also when it renders a
request value as raw HTML. A page that is a function gives both.

- The class page is an entry as the function page is. `ctx.query` and `ctx.req` are sources, and `this.props` holds the result.
- What cannot be followed gives a gap at the class.
- Paid check: the new records, at most 20 requests, standard pass rule.

Done in its own [specification](../nextjs-class-pages.md).

## Known misses without a plan

Recorded so that they are not lost. No work is proposed here.

- The field rules of a form that one handler renders and another receives (`langpy/validation.go:20-57`); the same in PHP.
- Conversions and escapes before a SQL call in PHP are not explained to the model ([pattern 34](01-patterns.md#34-conversions-and-escapes-before-sql)).
- One sink shown several times: two entries times two call ways, plus copies.
- `react-markdown` with `rehype-raw` renders raw HTML of a request value and gives no record (lead, 2026-12-15).
- No test notices that a saved-report reader lacks the rule for Protected of a kind. It needs one saved protected record for each kind.
- An unknown name after `--only-family` gives a message about excluded options and does not say that the name is unknown.
- Neither saved-report reader checks the floor of 0.95 for Protected of the two database protocols (lead, 2026-12-15).
- A member of `module.exports` replaced from another module (S12 covers the same module).
- A saved report of an older format, or one whose `presentation_version` was lowered, is exported without the checks of a current
  report, so its Protected results are shown unchecked (review of pull request 245, 2026-12-15).

## S17 The limit of references

Found with S8. The scanner reads at most 1,000,000 references in one file (`analysis/saved_wire.go`), the Agent as many in one request
(`agent/internal/codescan/wire.go`). A scan of about 6,700 generated pages with three records each ends at the first limit, after its
findings are written. The Agent refuses 5,000 of them, and a comparison reads two scans in one request. Measure the time and memory of a
higher limit, then set it in both, with a message that says what to do. No paid requests.
