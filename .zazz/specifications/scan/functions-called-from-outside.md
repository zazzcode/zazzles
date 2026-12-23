# Functions that are called from outside the project

## Capability and authorization

A dangerous call is found although nobody understood how its function is registered. Ordered by the owner on 2026-12-16 as a condition for release 1.1.0
([issue 271](https://github.com/zazzcode/zazzles/issues/271), [issue 272](https://github.com/zazzcode/zazzles/issues/272)). The owner approved the new question to the
model the same day. JavaScript and TypeScript, Python and PHP use the same rules and the same saved form.
The bar is at least 80% of the known forms in each framework, and at most 25% more scan time. One or two percent more forms for a much longer scan is no good trade (owner, 2026-12-16).
Forms that are missed are listed for the user.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [general detection](../../standards/general-detection.md), [tracing](../../standards/tracing.md),
[requests to the decision model](../../standards/decision-model-requests.md), [saved records are contracts](../../standards/scan-design.md#saved-records-are-contracts),
[how a status is decided](../../architecture/decisions.md), [saved results](../../architecture/saved-results.md), [testing](../../standards/testing.md).

## Problem

```js
const reg = app.get.bind(app); reg('/a', show)                          // nothing in the report, show() runs exec(req.query.d)
new Worker('jobs', async (job) => { exec('ls ' + job.data.dir) })       // nothing: a job is no route
```

A dangerous call gets a record only below an entry. So a registration that is not read hides everything below it, and code can register a function in endless ways.

The same holds for everything else that is called from outside and is no HTTP route: GraphQL resolvers, gRPC methods, WebSocket and queue messages, jobs, cloud functions, tools for an
AI model (owner, 2026-12-16). No rule below names one of them.

## Words

- **Root:** a function with a parameter that the project itself does not call. Nobody in the project gives the parameter its value.
- **Function entry:** the entry that is made for a root.

## Behavior

1. **Routes come first.** Nothing of today's entries changes. This step runs last. It starts at every dangerous call, also one that a route already
   records, and goes up to the roots that reach it; rule 3 decides which of them get a record.
2. **Which functions are roots.** Each function with a parameter, except:
   - the project calls it, and uses it in no other way. Then its callers are looked at instead. A call counts only when it is resolved to this function.
     In Python, a call from code outside of any function does not count, also when it passes fixed values: nobody reads that code, the code around the
     call can change the values (`CMD += input()`, `global CMD`, `ARGS.append(sys.argv[1])`, `if` and `else`), and a local stub calls a handler that a
     platform calls (`lambda_handler({'d': '.'}, None)`). The model sees the call among the project's calls and decides who sets the values (review 1
     of pull request 309, which dropped the earlier exception for fixed values). Measured: it did not close `build('all')`, which stayed in Review
     ([issues 325](https://github.com/zazzcode/zazzles/issues/325) and [319](https://github.com/zazzcode/zazzles/issues/319); see [Measured before building](#measured-before-building)). A decorator with arguments is such a call:
     `@register(sys.argv[1])` calls `register` with them. Only a decorator without arguments gets a function and no data. A function that such code hands to the
     language counts the same way, with that line as its call: `Thread(target=f, args=(c,))` under `if __name__ == '__main__':`, `map(f, sys.stdin)`,
     `atexit.register(f)` (review 2 of pull request 315). JavaScript, TypeScript and PHP do not have this rule yet: there a call from code outside of any
     function counts like any other, with fixed values or not ([issue 317](https://github.com/zazzcode/zazzles/issues/317));
   - it is a callback of the language or its standard library (`map`, `then`, `setTimeout`); in Python only when it is handed over inside a function, since
     module code that hands it over counts as a call (above). It is read as a call of the function around it, with what the call
     works on and its other arguments, whether it is handed by its name or written in place. In JavaScript the modules of Node count only for a completion
     callback whose parameters carry the result of the project's own call: a one-shot call of `fs`, `zlib` or `crypto` (`fs.writeFile(p, d, (err) => ...)`,
     `zlib.gunzip(buf, done)`) that names the function of the module, stands alone (an expression statement, awaited or not) and gets the callback as its last
     argument, but not `fs.watch` or `fs.watchFile`; and `setTimeout`, `setInterval` and `setImmediate` of `timers`. The first parameter of an `fs`, `zlib` or
     `crypto` callback is the error and gets none of the values. Every other callback of Node stays a root, and the closed question decides who sets its values: servers and sockets, emitters, streams, `readline`, `process`
     messages, `worker_threads`, `child_process`, `cluster`, `dns`, `util.deprecate(f)`, `promisify(f)`, `AsyncResource.bind(f)`, and whatever a call returns
     (`fs.createReadStream(p).on('data', f)`). So do a subclass of `EventEmitter` in the project, an emitter that another file exports and one of a package.
     In JavaScript a method named like a callback of the language (`forEach`, `map`, `filter`, `find`, `every`, `then`, `catch`, `replace` and the others of the
     list) is the language's first, whatever it is called on. A package can name its methods so: `stream.forEach(f)` of kafka-streams, `bot.catch(f)` of telegraf,
     `agenda.every('5 minutes', f)`, `client.get('k').then(f)` of redis. No list of receivers decides it; rule 3 gives a dangerous call in such a callback a record
     under the callback when its call has none after the way up, and the closed question decides who sets its values;
   - nothing refers to it and it is not exported: dead code. A private method that its class names, but whose call is not resolved to it (`other.#run(job)`), is
     no dead code: its calls get records under it with `work_limit` (rule 3). In JavaScript `this.#run(job)` is resolved like `this.run(job)`;
   - it stands in a file of tests or in code for the browser, as today. In JavaScript, code for the browser is a `'use client'` file, a plain script of the browser
     (a file that uses `window` or `document`, loads no module, names no `module` or `exports` of Node outside of its functions, and that no file of the project
     loads), or a function that only code for the browser uses (a shared `fetch` wrapper that only `'use client'` files call). A file that loads modules runs on
     the server too: a check for a window (`typeof window === 'undefined'`), an import of `react` or `next/navigation`, or a function handed to a headless
     browser (`page.evaluate(() => document.title)`) does not make it code for the browser. Nor does it a helper that the server loads, or one that exports with
     `exports.find = ...`, also when it names `window` (review 5 of pull request 284). A service worker that nothing loads stays code for the browser, also with
     `export default`. A library for the browser that checks for `module` in its wrapper function (jQuery, lodash) stays one too. A function that nothing in the
     project uses keeps the rule of its file, and a server action stays a route. In code for the browser only commands, file paths, SQL and NoSQL give a record.

   The rule lists what is known to be safe to leave out, not the ways in which a function can be handed over. When it is not clear whether the project calls it, it is a root.
   A function handed to anything other than the language, an argument of a call of a package, is a root wherever it stands, also in the handler of a known entry
   (`app.get('/watch', (req, res) => { bus.on('job', (msg) => exec(msg.cmd)) })`, and so in a resolver or a gRPC method). The entry keeps its own records there; the
   root gets a record only for the values of its own parameters.
3. **What it holds.** Each parameter can hold outside data, as in a route of an unknown framework. Each root that reaches a dangerous call gets its own
   record there, unless a record of a route or of another root already carries the same values (they start in that root or pass through it). At most 4 roots
   get a record at one call; a `work_limit` gap counts the others, and the callers that the limit of callers (rule 9) left out on the way, and says how many routes
   or functions keep a record there. The record under the call's own function that a limit gives (rule 9: "has 40 callers") stays outside the cap and is not
   counted with the functions left out. A function that the language calls (`map`, `Thread`, `sorted(key=)`) is read again even
   when its call has a record, unless every function that hands it over already has a record there whose values start in it. A call that the walk does not
   reach under a root is recorded under its own function with `work_limit`. The handler of a route known only by its form (rule 6) has the record of that
   route and no record of its own; that record shows its registration only ([Known limits](#known-limits)).
   In JavaScript, a dangerous call that has no record after the way up, whose way holds a function that the language calls, is read from each such
   function on its way, also when the call stands in a helper below it (`stream.forEach((msg) => run(msg.value))`, one or more helpers down; review 6). Each
   gives its own record at the call, at most 4 with the gap of the cap: a helper that a fixed list and a stream both call has a record under each, so an answer
   about the list cannot close the call that the stream feeds (pull request 332). When the call's own function has a caller that no
   such function covers (a plain function that startup code calls), its record under that function, with all the calls of the project, stays beside them in the
   cap: a record hides no caller that the model would otherwise see (rule 6). A function is covered when the language calls it or every function that leads to
   it is covered; the callers are compared with the callbacks, with no list of kinds of callers. A call that one of these reads does not come to (a call by `.call`) is read in its own
   function, for that call only: a second call of the helper with a fixed text does not take the first one from its callback. When
   another of these reads gave the call a record, that record of the own function stays beside it, as for a caller that is not covered. Its record has `function_origin_unread` only, and shows the statement that hands the function, so the model sorts out a fixed list (`[1, 2].forEach(f)`) or a
   folder that `fs` lists from a stream of a package (`stream.forEach(f)`). A call with a record at its place, also one through the function around the
   callback (`exports.c = (job) => job.items.forEach((k) => exec(k))`) or through a callback around it, which is read first, gets no second one. So a dangerous call that takes a parameter does not end without a
   record, and no list of the values that a method of the language is called on is kept (review 5 of pull request 284). A prototype write in a callback of a
   helper gets such a record beside the route's record, which stands at the call of the helper.
4. **What it is called.** Entry kind `function`, name `function show (routes/user.js:12)`, with the lines that hand the function over as evidence (at most 8). A record of
   a root shows the root whole. The code around it shares one budget of 40 lines and 4 KB, whatever its kind: what the root inherits from the flow around it
   (statements, helpers, the location and the registration of an entry around it), the heads of the functions and statements that enclose it (a function up to its
   body, also over several lines; a statement up to its block; a `catch`, `else` or `case` by its own head; the statement that hands the root, with what follows the
   root on its line), the statements that hand it by its name, then each statement of a function around it that writes, in its own code, a name that the root or
   the statement that hands it uses: a declaration, a later assignment (`let mode; mode = startMode;`), a destructuring (`const { only } = opts`) or a function
   that it declares and that writes the name (`function setMode(m) { mode = m; }`), the nearest to the root first, and then the other statements there that use such a name that a function around writes. A name that no function around writes (`exec`,
   `logger`, `console`) needs no statement: 38 lines of `logger.info` do not push out `const allow = new Set(...)` (review 6). A statement that uses a name and
   hands another function written in it is left out: it is the place of another root. A part that encloses the root is cut to its head; another part is shown whole
   when it fits, else its first line. What the budget cuts or leaves out is named in one `work_limit` gap of the record. The record is about the values of the root's
   own parameters: 2,100 handlers in one function, or in one `try` in it, each carried it whole (4 GB of memory, 963 MB of findings; reviews 4 and 5 of pull
   request 284). It is no HTTP route, and no path or method is claimed. A method of a class with a route that the project calls itself (`self._export('csv')` in a view) is such an entry:
   its parameters are set by its callers. What the request brings in it stays with the route, and the registration of the route is its first mention. The readers for GraphQL and gRPC that exist keep their entries and names (`Query.files`, `files.Files/List`). When such a reader knows the operation
   but not its code, the record goes under the known name.
5. **Limit.** The entry and each of its records carry the gap `function_origin_unread`: how the function is called, and what runs before it, was not read. It is a limit around
   the handler like `framework_unknown`: the record is sent, and it is never Protected.
6. **Question.** Each request of such a record, whatever its family, gets one more question and the lines of rule 4. So does each request of a record of a route that is
   known only by its form (framework `unknown`, gap `framework_unknown`): the same form hands a function to a pool of threads or to `atexit`
   (`pool.submit(process, '/data/in.csv')`). The function is the handler, with its whole source and the name by which the code knows it (`PingView.get`,
   `ctrl.show`, `exports.ping`; none for a function written in the call); its registration is the line that hands it over, and a sentence says that the
   scanner took it for a route only by that form (review 1 of pull request 309; names, methods with their class and JavaScript in review 2 of pull request 315). The status table of rule 7 applies, with
   `framework_unknown` as its limit (review 5 of pull request 279). No request is added. Requests of all other records keep their bytes.

   A record is closed by `operator` or `project_code_only` only when it shows every use of its function with nothing left out (`analysis.UsesShown`):
   a function entry with no call left out. The record of a route known only by its form shows its registration and not the other uses of its handler,
   so such an answer does not close it: where it would close the record (rule 7), it counts as `cannot_tell`, the record stays in Review, and the saved
   answer says that the other uses of this function were not read ([issue 328](https://github.com/zazzcode/zazzles/issues/328), step 1). Where the
   weakness needs no value from outside, or the request showed no value, the answer is saved as given and the status stays: a use that was not read can
   only make the answer `outside`, which keeps that status too. `outside` keeps its effect. Step 2 of the issue gives such a record the uses of its
   handler; only then can an answer close it.

   ```python
   pool.submit(process, '/data/in.csv')        # the record shows this line only
   channel.basic_consume('jobs', process)      # not shown: a message from outside
   # command injection, project_code_only 0.55  ->  cannot_tell, Review: "the other uses of this function were not read"
   ```

   > Who can set the values that the dangerous call of this record receives?

   Answers: `outside`, `operator`, `project_code_only`, `cannot_tell`, in the fifth wording (`function-origin-v4`). The second one asked about the parameters of the function: a truthful answer about
   a parameter then closed a call that reads the request itself (review of pull request 277). The fourth adds the mentions (second review of pull request 277). The fifth sends the handler of
   a route known only by its form, and says how it was found; answers saved in the fourth wording stay valid. These parts are needed:
   - Go sends `values`, the places where the values of the call come into the function;
   - Go sends `project_calls`, the calls that it resolved to this function, and says that there can be others. Calls above the limit of 8 are counted, and then
     `operator` and `project_code_only` do not close the record, where they would, and count as `cannot_tell`: a call that the model did not see can pass
     a request value. The same holds for a route known only by its form, whose record does not show the other uses of its handler (above);
   - Go sends `mentions`: at most 8 lines elsewhere in the project that name the function, its class or its file, from one text search for every language in the pipeline
     (`call_command('export', path=request.GET['p'])`, `Artisan::call('export', ...)`). A command that the project starts by its name has no resolved call, so without them `operator` would be a truthful answer.
     Before them come the lines that the reader of the language gives: calls that can name the function but are not resolved (`get_service().run(c)`), and the route of its class;
   - comments are masked in every line, as in the rest of the request;
   - the arguments of a command line belong to `operator`, and a queue belongs to `outside` unless the source shows that only fixed values are queued;
   - an answer whose probability is below 0.50 counts as `cannot_tell`, and so does `operator` or `project_code_only` when the provider gives `outside` more than 0.25
     (0.50 against 0.50 is no clear answer). A provider that sends no probabilities keeps its answer.

   When two records of one function get different answers about the same value, the closed one goes to Review. This holds whatever their entries are:
   two routes known only by their form that register one handler (`app.get('/a', show)` and `app.post('/b', show)`) have two records with the same values
   (review 2 of pull request 315).

7. **Status.** The family's own policy decides first. Then the table below, for a weakness whose harm needs a value from outside: SQL, NoSQL, command, path, SSRF, code and template, deserialization,
   XSS, redirect, prototype pollution, upload, mass assignment and field validation (`HarmNeedsOutsideValues`, one row for each family). For the others (exposure, authorization, account security, configuration,
   logging) the harm does not depend on who sets a value, so `operator` and `project_code_only` work as `outside`. They do the same when the request showed no value. A family's own Not Applicable keeps
   its reason and gaps; a record that the answer closes keeps the family's reason behind the closing sentence, and gets it back when it is reopened.

   | Family says | `outside` | `cannot_tell`, or no answer | `operator`, `project_code_only` |
   | --- | --- | --- | --- |
   | Confirmed | Confirmed | Review | Not Applicable, with the reason |
   | Poor practice, from an answer | Poor practice | Review | Not Applicable, with the reason |
   | Poor practice, that the scanner itself established | stays | stays | stays |
   | Review | Review | Review | Not Applicable, with the reason |
   | Protected | Review | Review | Not Applicable, with the reason |

   A scan without a model gives Review. A Not Applicable one has the title "Not reachable from outside" and the reason, so that a wrong answer can be seen.
   In JavaScript and TypeScript the row "Confirmed" needs the evidence that the family asks for at a route: the control flow, taken from the body of the function, and the calls that
   get the value. A call whose code is not known is asked about ([unread helper functions](unread-helper-functions.md)). The function itself must hold
   the operation, or the call of the helper on the way to it, and get the value. When it does not (a callback, a function inside another one, a field that the
   constructor sets), when a statement of the body is not followed, when the value or a member of it is written under a condition, when a member of it is written and the flow keeps the old value beside the
   new one (`m[k] = ...`, or `m.a = ...` read as `m['a']` or by `const { a } = m`), or when a method of the value gets a
   callback (`m.list.forEach(...)`), the record keeps its missing control flow and stays in Review. The same holds unless each step of the value to the operation is of a
   kind in a closed list (`readSteps` in `langjs/function_claims.go`): syntax of the language, and calls, which the next sentence covers. The result of `load()` after
   `const { load } = m`, of `new Clean(m.a)` or of `yield`, and a kind of step that is added later, are not in it. Two kinds of unread calls count:
   a call whose arguments hold the value, a part of it, its parent or a plain copy (`const c = m.a`), and a call whose result goes on to the operation, also as a method of the
   value (`m.a.clean()`, `m.list.join(' ')`), in the function, inside the operation or in a helper on the way. The gap
   touches the path through the call; a value that the operation also reads beside the result is not held back (first limit below). The name of a method covers no such
   gap when the result of the call goes on to the operation: only a call that is known by its binding, such as `path.join`, `decodeURIComponent` or `Buffer.from`, does. The rest is as in a route. This holds for command, path, SSRF, code, deserialization and redirect; see the known limits.
8. **The model follows where the scanner cannot.** A dangerous call that no entry reaches and whose value is not fixed in the code becomes a record too, under the function
   that holds it or under the file. It gets the family's question and the same second question, put to the value: "Who can set the value that this call receives?", with the same four answers and the status table of rule 7.
   Go sends the call, its function and the definitions that they use. This settles `this.ctx.query.d` of a base class from a package, a store for the request, and a value that is kept and used later,
   with no rule for any of them.
   The report says at its top how many dangerous calls there are and how many stayed open (`cannot_tell`, no model, or source that was not sent). Those carry the gap `dangerous_call_unreached`.
9. **Limits.** At most 2,000 function entries for a scan and one look at each function. Above it a gap gives the number of dangerous calls left without a record
   and of records left out. The text of the evidence of the records that this step takes has a budget too: 1 MiB for one function entry and 16 MiB for a scan. Past
   either a record is not taken, and the same gap counts it with the records left out and names the limit of evidence (one exported function with 2,100 dangerous
   calls gave 2,100 records that each carried the whole function: 4.7 GB). Only the records of function entries that can be kept are charged: not one whose
   entry has a record at that call already, nor one of a route, and what a read takes back is given back (review 6: a route with a large handler reported 32
   records left out that were in the report). To save the code of a function once, so that such a function keeps all its records, is
   [issue 318](https://github.com/zazzcode/zazzles/issues/318). At most 32 callers of one function are read on the way up from a call, and at most 8 functions; a
   record of that call under its own function says why, with the number of callers, and the gap of rule 3 counts the callers left out. Scan time grows by at most a
   quarter.
10. **HTML that a function returns** (owner, 2026-12-23: fix the HTML that a middleware returns, in Python and PHP). A `return` is no dangerous call, so rule 1 never starts
   there. In Python and PHP a function that the project does not call also gets a record of the contract `unknown-framework-html-v1` when it returns a text whose string literals
   hold a tag and that holds a value read from a request, unless an escape or a number made that value safe.
   - A value read from a request: what the reader of a known request object gives (`request.args`, `$_GET`), or a step below a parameter or a field whose name or type says
     request (`req.query['x']`, `$e->getRequest()->get('x')`). No framework and no hook is named. A parameter by itself does not count: `def badge(name): return '<b>' + name` is a helper.
   - A function that the project calls and hands to nobody is no such function. A function that a route reads keeps the record of the route only.
   - These functions are read last, after those that lead to a dangerous call, so they take no place of one below the limits of rule 9. Only a function that leads to a tag and to
     the name of a request in the text of the code is read.
   - Whether the text is sent is not known. The gap `returned_text_unread` says so, the scanner's own rule leaves the record in Review, and the question
     `resolve_named_operation` decides as for a route of an unknown framework. Its first sentence and the first one of the contract say that a function returns the text.
   - PHP: `file_get_contents` and the other file functions ask SSRF for the same values, when the value stands first in the operand. A file that the request uploads is no address.
   - JavaScript and TypeScript: `new Response(body, init)` and `NextResponse` with the literal type `text/html` are recorded in such a function as in a route.

## Saved form

Entry kind `function` is new in `findings.json`, with both readers, the schema, `--entry-kind function`, HTML, SARIF and the Agent packet. The answer is saved beside the family's
answers with its own question version, as the resolution questions are; the family's version does not change. Older reports stay valid. With a closing answer, `outside_probability`
is saved too. Both readers refuse a closed record whose answer is below 0.50, whose `outside_probability` is above 0.25, whose function had calls left out or that has no value, and a probability outside 0 to 1.
They check a record of a route known only by its form in the same way once it has the answer or the reason that such an answer closed it; one closed without the answer is refused.
Such a record carries no uses of its handler, so one that an answer closed is refused too ([issue 328](https://github.com/zazzcode/zazzles/issues/328), step 1).

## Slices

| Slice | Branch | Delivers |
| --- | --- | --- |
| 1 | `scan-function-entry-kind` | The entry kind, the question, its answer and the status in both readers. No scanner makes such an entry; every saved report of today stays byte equal |
| 2 | `scan-python-function-entries` | Python: routes by the form of their call or mark, and functions that the project does not call |
| 3 | `scan-php-function-entries` | The same for PHP |
| 4 | `scan-node-function-entries` | Functions that the project does not call, for JavaScript and TypeScript |
| 5 | `scan-how-it-works` | The user page |
| 6 | `scan-unreached-calls` | Rule 8. Later |
| 7 | `scan-form-route-records` | Issue 328, step 1: a record closes only when it shows every use of its function. A record of a route known only by its form does not close |
| 8 | `scan-value-uses`, then `scan-form-route-uses` | Issue 328, step 2 ([contract](328-form-route-uses.md)): every use of a function as a value, then a record of a route known only by its form that shows every use of its handler |

## User page "How Code Scan works"

Ordered by the owner on 2026-12-16: the approach is documented in full, for several web frameworks. New page `docs/scan/how-it-works.md`, beside the pages of the same
name for the Audit and the Agent. It comes after the three languages, so that it never promises what is not built.

1. One finding from start to end, with one small application.
2. Start at the dangerous call: what counts as one, and how the scan goes up to the function that the project does not call.
3. Where routes come from: a call, a mark on the function, a table or a file. Then one short example each for Express, Next.js, Hapi, Fastify, Koa, Hono, Restify, NestJS, Flask,
   FastAPI, Django, Symfony, Laravel and Slim: the code, what the report shows, and what only this framework adds.
4. What is no route: GraphQL resolvers, gRPC methods, messages, jobs, AI tools, each with an example in two languages. Then a framework that nobody knows.
5. What the scanner does and what the model is asked, with both questions.
6. From the answers to Confirmed, Review, Protected and Not Applicable.
7. What is not found, and where the report says so.

Each example is the source of a test, so the page cannot drift from the scanner. Rules of a weakness, flags and statuses are linked, not repeated. The support pages for each
language link here and keep only their own limits.

## Known limits

- **A record of a route known only by its form shows its registration only.** It does not show the other lines that hand the handler over or call it: a queue, a
  pool or a second registration. The model can answer `project_code_only` from the registration, although another line gives the handler data from outside:

  ```python
  pool.submit(process, '/data/in.csv')        # taken for a route: the record shows this line
  channel.basic_consume('jobs', process)      # a message from outside: not shown
  ```

  In Python, JavaScript and PHP alike. So such an answer does not close the record: where it would, it counts as `cannot_tell`, and the record stays in Review (rule 6).
  A line that has the form of a route and is none, such as `pool.submit(process, '/data/in.csv')` alone, stays in Review too. One record that carries every
  use of the handler, so that the model can close it, is step 2 of [issue 328](https://github.com/zazzcode/zazzles/issues/328).

- **In JavaScript and TypeScript an unsafe answer does not decide four kinds of records under a function entry.** A template record is left out on purpose until the
  work on templates is merged. A raw Sequelize query and a Mongoose query have two causes: `langjs/checks.go` takes the control flow from a handler only, and
  `automaticQueries` names the input by the third part of `req.query.x`, which `m.x` of a parameter `m` does not have, so the record has no `input_source`.
  A prototype write has its control flow, but the gap `key_control_unknown` (`langjs/pollution.go`) stays, which the same code in a route does not have.

- **Some unread checks do not keep a record in Review, in a function as in a route:**
  - a call that gets the value, when the operation also reads the value directly beside its result: `const n = must(m.a); exec('ls ' + n + ' ' + m.a)`, `exec(ok(m.a) && 'ls ' + m.a)`;
  - a check in a helper whose result does not go on to the operation: `check(m.a)`, when `check` calls the unread `ok(v)`;
  - a check of a variable that is no plain copy: `let c; c = m.a; ok(c)`, or `ok(c)` after `const c = m.a || ''`, `const c = { a: m.a }` or `const c = m.a as string`;
  - a check of each item in a loop, or after a spread: `[...m.list].forEach(ok)`;
  - a method of the value whose result does not go on to the operation: `m.a.check()`, or one that only decides, such as `m.a.ok() && exec('ls ' + m.a)` or
    `const y = m.valid(); if (!y) return` (`if (!m.a.ok()) return` is recorded as a guard);
  - `new Check(m.a)` whose result does not go on to the operation, and a default parameter (`(m, a = clean(m.a))`);
  - a write that is not recorded as a step of the value: in a helper (`mut(m)`, or `if (!ok(o.a)) o.a = 'x'` there), to an object of the function that holds the value
    (`{ a: clean(m.a), b: m.b }` read by `const { a } = o`, a `Proxy`, a getter), or to a function at the top of the file (`let f = (v) => v; f = norm`);
  - a check in a setter (`this.v = m.a`), and a check of a copy that has the name of another variable of the function;
  - in a path record, a call named like a method of a response (`send`, `download`, `write`, `end`) that only gets the value: `const r = ctx.send(m.a); if (!r) return`;
  - every call after the first `.query(...)` or `insertOne(...)` of the function.

  A guard two helpers before the operation, before a helper in another file, or in a helper that has another name for the
  message (`handle(job)` with `function handle (m) { if (!ok(m.data.name)) return; ... }`), is shown but not recorded as a guard.

## Out of scope

- Checks without a dangerous call: login, authorization, field validation ([issue 269](https://github.com/zazzcode/zazzles/issues/269)). HTML that a
  function returns without a value read from a request: most such functions are helpers (rule 10).
- A function that only code at the top of a file calls, with a value from outside (`run(process.argv[2])`), in JavaScript and PHP
  ([issue 317](https://github.com/zazzcode/zazzles/issues/317)). Python makes it a root.

## Acceptance criteria

1. Every Node form of issue 271 with a parameter gives a record at its dangerous call, and all 12 forms that no list had.
   The 16 JavaScript and TypeScript forms of GraphQL, gRPC, messages, jobs and tools (14 give no record today) are in the same table.
2. A callback of `map` whose call has a record of the function around it, dead code and test files give no entry. A callback of the language whose call has no
   record gets one under the callback (rule 3). In Python, a helper that only a script calls with a fixed text gets an entry, and so does one that a script hands
   to `map`, `Thread` or `atexit`, or that a decorator with arguments calls. The model is asked about each. Measured: `build('all')` stayed in Review, not Not
   Applicable ([issues 325](https://github.com/zazzcode/zazzles/issues/325) and [319](https://github.com/zazzcode/zazzles/issues/319)). In JavaScript, TypeScript and
   PHP a helper that only a script calls gives no entry, with fixed values or not ([issue 317](https://github.com/zazzcode/zazzles/issues/317)).
3. A function that is called by the project and is also handed over is a root. A method that cannot be resolved to its caller is a root.
4. The 13 saved applications and the 396 review samples: no record is lost or changed. New records are listed, each read by the lead.
5. Requests of records that are not below a function entry and not of a route known only by its form are byte equal to the parent.
6. Table test of rule 7 for each family. No cell gives Protected. For JavaScript, `TestJSFunctionEntryTakesTheUnsafeAnswer` scans a function, a method, an inline function,
   a helper on the way and a route for five families with an unsafe, a safe and an uncertain answer; code that was not read keeps Review (`TestJSFunctionEntryWithUnreadCode`,
   `TestJSFunctionEntryWithCodeInAnotherFunction`).
7. The breaking forms of the analysis with a dangerous call give a record by rule 8; without a model they carry its gap. The number at the top is right. The pull request lists how many requests rule 8
   adds for each saved application; when it is more than a fifth for one of them, the owner is asked before it is merged.
8. `docs/scan/how-it-works.md` has the sections above for what is built, and a test scans each of its examples and compares route, record and gap.
9. Paid check with `gemini-decision-1`, the standard model, at most 100 requests, rule fixed before: the 12 forms and the AI tool in `juice-shop/routes/chat.ts` are Confirmed or Review, none Not Applicable; no
   noise form is Confirmed; the family's own answers on known unsafe forms do not change with the question added.
10. Rule 10: each form as a middleware and as a helper that differs in one thing (`TestReturnedHTMLOfAFunction`, Python and PHP; `TestURLOpenOfARequestValue`;
   `TestHTMLResponseOfAFunction`), the request and the status (`TestReturnedTextOfAFunction`), and 4,000 functions that return markup (`TestReturnedHTMLAtTheLimit`).
   On the 19 applications no record and no request changes.

## Measured before building

- Trial of rule 2: 67 of 68 forms without a record today get one; the last is `request.pre` of Hapi, a known route whose value is not a source. Seven saved applications: 54 new
  calls, 35 of them in files that nothing loads. The trial looked at every name of the project and took 55 s instead of 15 s for the largest; the build has to start at the dangerous calls.
- Trial of the question: 30 requests, pass rule written before. 12 of 12 forms and the AI tool `outside`; none of the 12 cases that only an operator or the project sets `outside`.
- Third wording, through the scanner with `gemini-decision-1`: 19 function records in Python and PHP, pass rule written before. 14 of 15 with outside values are Confirmed and one is in Review; among them a request read inside
  the function, comments that name the wrong answer, and a ninth call that the model does not see. The four commands that only an operator runs are Not Applicable.
- Trial of rule 8: 16 requests, pass rule written before. 7 of 7 calls whose value comes from outside in a way that the scanner does not follow were `outside` (inherited context, async storage, a list and a table
  that are read later, a helper of a package, Python and PHP request objects). None of 6 fixed or operator values was. Where the source did not show it, no answer closed the call.

- Other entries than HTTP: 25 forms. JavaScript and TypeScript 16: 2 give a record today, 5 a note, 9 nothing; the trial of rule 2 finds the other 14. Python 5 and PHP 4: none gives a record or a note
  today, and all have the value as a parameter of a function that the project does not call. Not tried there yet.

- Trial on two models, 256 requests, pass rule written before each round. The first wording passed with `gemini-decision-1` on the 34 cases of other entries and failed with `gpt-6-luna`: a Celery task was
  `project_code_only`, two console commands `outside`. Second wording, 22 new cases that were written before any answer: Gemini 22 of 22 right. Luna 12 of 12 outside cases right and nothing hidden, but one of 10 harmless ones
  wrong (a gulp build step was `outside`), so it misses the strict rule by that case. On all old cases the second wording hides nothing with either model where it ran.
  Accepted limit: a build step can be shown as Confirmed. It is the safe direction, and the wording is not tuned to that case.

- Paid check of review 2 of pull request 315, 2026-12-17: `gemini-decision-1`, 26 requests (no retries, no follow-ups), one scan per case, pass rule written before.
  It ran with the second record of rule 3 that this pull request later dropped.

  | Item of the rule | Result |
  | --- | --- |
  | 1. `build('all')` and `build(NAME, n=3)` from code outside of any function: Not Applicable | Failed: `cannot_tell` (outside 0.43), Review ([issue 325](https://github.com/zazzcode/zazzles/issues/325)) |
  | 2. `run(CMD)` where the code around the call changes `CMD` (argv, `input()`, `global`, a list): not Not Applicable | Passed: 4 of 4 Review |
  | 3. `pool.submit(process, '/data/in.csv')` with a fixed path: Not Applicable; the same handler also given to `basic_consume`: not Not Applicable | Failed for the first: `project_code_only` at 0.37, below the floor, Review. Passed for the second |
  | 4. JavaScript and PHP routes known by their form: `outside`, none Not Applicable | Passed: 13 Confirmed; one held by the evidence gate in Review |
  | 5. `run(sys.argv[1])`: reported | `operator` 0.75, Not Applicable, as documented |

  Not in the rule: `cfg.get('/etc/app.conf', fallback)` where `Cfg.get` only returns the function: `outside` 0.71, Confirmed (false)
  ([issue 326](https://github.com/zazzcode/zazzles/issues/326)).

- Issue 328, step 1, measured on 2026-12-17 before any code (stage `fef2aa39`). Scans without a model of the 13 saved applications and the Django
  sample: records of a route known only by its form are in the Django sample only, 115 of 5,022 records (210 routes). JavaScript and PHP have none outside
  the review cases. In 193 real handlers, no other line hands the handler somewhere else; a plain text search for the name finds unrelated lines for 12%
  of them. In every judged run so far the question closed no such record: 0 of 60 (41 Django routes and 15 JavaScript and PHP review cases `outside`, 3
  lines that are no route below the floor, `cfg.get` `outside`).
- Paid check of the same day, `gemini-decision-1`, 213 requests, pass rule written before. 31 records of function entries in 7 applications: no real one
  closed. 182 for issue 326, a neutral sentence about the registration against today's, on 97 records of routes known only by their form each: the
  Django 41 and the 42 real routes kept their answers and statuses, but `cfg.get('/etc/app.conf', fallback)` stayed Confirmed (`outside` 0.76, was
  0.71). The sentence was not kept; the question stays `function-origin-v4`, and issue 326 stays open for step 2. Of the 10 records whose handler also gets
  a value from outside on a line that the record does not show, today's sentence closed none, but three `project_code_only` answers stood at 0.48, 0.46
  and 0.38, just below the floor: one step from a missed finding. Step 1 closes that. Its readers accept all 57 judged reports of this check, and no
  status changes.

## The decision model first

Owner, 2026-12-16: "always remember we do have the decision model we can always use as part of our solution". When a form is not read, the first choice is to send the code and ask a closed question, not to
add a rule in Go. Two more places where this is tried next, each with a test before it is built: the path and method of a handler whose registration is not read (the model names the line,
Go checks that it stands there), and the checks without a dangerous call for an unknown framework (issue 269).
