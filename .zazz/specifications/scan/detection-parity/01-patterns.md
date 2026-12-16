# Patterns that Code Scan misses or reports wrongly

Catalog for the [detection parity plan](README.md). Each pattern can occur in any application. The examples are
synthetic. The facts per language and family are in the [inventory](inventory.md).

**How this was made.** The checked results of twelve applications gave the list of causes. The examples were then written
from scratch and scanned offline, without a model, with the scanner of `e888efd1`. The producer code is the same at
`origin/stage` `d644a960`; the commits between them change the judge, the report and the limits. Every "today" below is a
result of such a scan unless it says "read from code". File and line refer to `origin/stage` at `d644a960`, under
`scan/internal/`.

## The answer to the owner's question

*Are these strictly gaps in the Go code, or would this also improve what is passed to the decision model?*

Mostly Go, and not only Go. There are 39 patterns:

| What has to change | Patterns | Count |
| --- | --- | ---: |
| Only the Go part: entries, operations, value flow, bindings | 1 to 9, 11 to 16, 19, 23, 29, 32, 33, 35, 38, 39 | 23 |
| Go, and text that goes to the model with it (a contract, an entry note, a removed limit) | 10, 18, 21, 22, 24, 25, 26, 31 | 8 |
| Go, and a question or a policy | 17, 20, 27, 28 | 4 |
| Not a missing record: evidence, question or policy only | 30, 34, 36, 37 | 4 |

Counted the other way, the Go part takes part in 35 of 39, the evidence text in 11, a question in 4 and a policy in 4. Some
patterns count more than once here.

The same split on known weaknesses, from the checked tables:

| Result in the first round | Rows | What they need |
| --- | ---: | --- |
| Missed: the form is covered and something broke on the way | 17 | Go only. The model never saw any of them |
| Covered in this language in another form, or only in another language | 95 | 42 need only a Go binding to questions that exist. 26 also need a tested question: 22 of access to a chosen record, 4 of a named sensitive field. 9 ask for a CSRF check that no language has, and 18 are single forms outside this plan |
| Known in no language | 95 | Outside this plan, by the owner's decision |

What follows from it:

- A question cannot repair a record that does not exist. The order is therefore: follow the code, recognize the operation,
  then ask.
- What Code Scan knows by name is listed and counted in [specific code](specific-code.md): 86 entries in these families. The general forms in this
  catalog are meant to replace a part of them, not to add to them.
- New operations should bind to the questions that exist. That keeps every measured answer and needs no new wording.
- One new question is needed, for access to a chosen record. It decides 22 of the 95 rows, and its first form failed. It gets
  its own [experiment](package-2-records-and-access/17-experiment-access-and-fields.md) first. One existing question, about file names, gets a clearer choice.

## Legend

- **Silent**: the report gives no hint. *No*: a gap or a Review record shows it. *Half*: a gap exists, but it does not say
  that an operation was lost.
- **Kind**: G = Go part, E = evidence text, Q = question or choices, P = policy.
- **Plan**: the specification that owns the pattern, or the [standalone fix](standalone-fixes.md) (S). Specifications 02 to 13 are in package 1, 12 and 14 to 18 and 29 in package 2, 19 to 28 in package 3.

| # | Pattern | JS/TS | Python | PHP | Silent | Kind | Plan |
| ---: | --- | --- | --- | --- | --- | --- | --- |
| 1 | A value set in one arm of a choice statement | partly | lost | partly | yes | G | [05](package-1-following-code/05-branch-paths.md) |
| 2 | Code inside a function that is passed on or declared locally | lost | partly | lost | yes | G | [06](package-1-following-code/06-functions-and-elements.md) |
| 3 | An element of a collection in a loop or comprehension | lost | lost | found | half | G | [06](package-1-following-code/06-functions-and-elements.md) |
| 4 | A value written into a part of an object or list | partly | lost | found | yes | G | [07](package-1-following-code/07-bindings-and-objects.md) |
| 5 | A binding that takes a value apart | partly | partly | lost | half | G | [07](package-1-following-code/07-bindings-and-objects.md) |
| 6 | A method of an object the code creates | lost | lost | found | yes | G | [07](package-1-following-code/07-bindings-and-objects.md) |
| 7 | A field lost where branches join | found | found | lost | yes | G | S5 |
| 8 | An operation behind the helper limit | half | lost | lost | yes | G | [03](package-1-following-code/03-work-budget.md), [04](package-1-following-code/04-visible-stops.md) |
| 9 | Output of a call nobody models, behind a helper | lost | not checked | not checked | yes | G | [09](package-1-following-code/09-helper-results.md) |
| 10 | Standard functions of the language treated as unknown | Review | Review | Review | no | G E | [08](package-1-following-code/08-standard-operations.md) |
| 11 | Work that doubles with every branch or call | slow | stops | stops | yes | G | [03](package-1-following-code/03-work-budget.md) |
| 12 | Routes registered in a function, a chain, a table or by a decorator | lost | lost | not a form | yes | G | S3, [13](package-1-following-code/13-handler-registration.md) |
| 13 | The handler lives in another module or a class | partly | lost | found | half | G | [13](package-1-following-code/13-handler-registration.md) |
| 14 | A server callback without a framework | lost | lost | not a form | yes | G | S6, [13](package-1-following-code/13-handler-registration.md) |
| 15 | An operation under another name | lost | partly | not checked | yes | G | [12](package-2-records-and-access/12-operation-names.md) |
| 16 | A setting, log or form in another function or module | lost | lost | lost | yes | G | [12](package-2-records-and-access/12-operation-names.md), separate |
| 17 | The request chooses a record | partly | lost | partly | yes | G Q P | [14](package-2-records-and-access/14-statement-columns.md), [15](package-2-records-and-access/15-record-operations.md), [17](package-2-records-and-access/17-experiment-access-and-fields.md), [18](package-2-records-and-access/18-record-access.md) |
| 18 | Who may call this entry | Express | none | Symfony | yes | G E | [16](package-2-records-and-access/16-entry-access.md), [18](package-2-records-and-access/18-record-access.md) |
| 19 | The request chooses which fields are written | ORM only | none | objects | yes | G | [19](package-3-check-families/19-field-writes.md) |
| 20 | A named sensitive field comes from the request | none | none | Symfony | yes | G Q | [17](package-2-records-and-access/17-experiment-access-and-fields.md), [19](package-3-check-families/19-field-writes.md) |
| 21 | A password stored with a fast digest or as text | one form | none | partly | yes | G E | [20](package-3-check-families/20-credential-storage.md) |
| 22 | Server state or an error inside a response | whole body | none | partly | yes | G E | [21](package-3-check-families/21-state-exposure.md) |
| 23 | A credential field of a row inside a response | ORM relation | none | Symfony | yes | G | [21](package-3-check-families/21-state-exposure.md) |
| 24 | A weak setting in code or a deployment file | cookies | none | most | yes | G E | [22](package-3-check-families/22-settings.md) |
| 25 | Operations of a document database | found | none | none | yes | G E | [23](package-3-check-families/23-document-databases.md) |
| 26 | Answers that reveal an account; weak recovery | partly | none | found | yes | G E | [24](package-3-check-families/24-account-flows.md) |
| 27 | The reply of another service used as data | lost | partly | lost | yes | G P | [25](package-3-check-families/25-service-replies.md) |
| 28 | A function that keeps only the file name | wrong | wrong | partly | no | G E Q | [26](package-3-check-families/26-file-name-controls.md) |
| 29 | A value picked from a fixed list | partly | wrong | partly | no | G | [11](package-1-following-code/11-fixed-choices.md) |
| 30 | Which sanitizer, and which version | Review | not checked | not checked | no | E | cut |
| 31 | A URL attribute that cannot run script | wrong | not a form | not a form | no | G E | [28](package-3-check-families/28-browser-values.md) |
| 32 | Browser values that reach the page another way | lost | not a form | not a form | yes | G | [28](package-3-check-families/28-browser-values.md) |
| 33 | Browser script inside a page the server builds | partly | partly | lost | yes | G | [28](package-3-check-families/28-browser-values.md) |
| 34 | Conversions and escapes before a SQL call | explained | not checked | wrong | no | E Q | separate |
| 35 | Compiling code without running it | not a form | wrong | not a form | no | G | S7 |
| 36 | An answer accepted against the record's own facts | all | all | all | yes | P | S2 |
| 37 | A limit far from the operand blocks the claim | no | no | one family | no | P | cut |
| 38 | A URL fetch by a function of the language | found | found | Symfony only | yes | G | S10 |
| 39 | A model declared by a call instead of a class | partly | not checked | not a form | yes | G | [15](package-2-records-and-access/15-record-operations.md), [18](package-2-records-and-access/18-record-access.md), [19](package-3-check-families/19-field-writes.md) |

## A. Following the code

### 1. Choice statements

A value is set in one arm and used in the same arm, in the next one, or after the statement. Any injection family.

```js
switch (req.query.m) { case 'a': c = 'ping ' + req.query.h; exec(c); break }   // no record
```

```python
match request.args["m"]:
    case "a": c = "ping " + request.args["h"]
    case _:   c = "ls"
os.system(c)                    # no record. `case {"h": host}` gives no value to host either
```

```php
switch ($_GET['m']) { case 'a': $c = 'ping ' . $_GET['h']; case 'b': system($c); }  // no record: falls through
```

| Language | Cause |
| --- | --- |
| JavaScript | Each statement of a case runs alone from the state before the `switch` (`langjs/flow.go:391-411`), so an assignment never reaches the next statement of the arm. A value used after the statement is found today |
| Python | `match_statement` has no case in `stmt` (`langpy/control.go:84-85`). Its children are evaluated in one line, so the last arm overwrites the first, a `return` inside an arm is not a return, and captured names get no value |
| PHP | Each case starts from the state before the `switch` (`langphp/control.go:428-449`), so fallthrough is lost. `langphp` has no case for `match`: the default case of `evalNative` (`langphp/flow.go:274`) combines all children, so the arm values are found and the tested value is wrongly counted as part of the result |

JavaScript leaves the gap `unsupported_control_flow`; Python and PHP leave nothing. Zazzles issue 168 covers JavaScript.

### 2. Functions as values

A function is written in place, passed by name, held in a variable or declared inside the handler.

```js
hosts.forEach(h => exec('ping ' + h)); setTimeout(() => exec(c), 1); function go(x) { exec(x) } go(req.query.h)
```

```python
list(map(lambda h: os.system("ping " + h), hosts)); run(go, request.args["h"])   # run(fn, v) calls fn(v)
```

```php
array_map(function ($h) { system('ping ' . $h); }, $_POST['hosts']); $go = function ($v) { system($v); }; $go($_GET['h']);
```

Today: no record in any of these, and no gap that names the operation. Python does follow a function declared in the
handler and called by its name. PHP walks a closure body with the outer variables, so only its parameters are lost.

| Language | Cause |
| --- | --- |
| JavaScript | A function argument is walked only as a model callback, a promise continuation or when it sends the response (`langjs/flow.go:1066-1080`). Any other gives `unsupported_callback` (`:785-791`). Continuation parameters are always unknown (`:1497-1507`). A function declared in the handler is skipped (`:232`) |
| JavaScript, authorization | Every call inside a nested function is left out (`langjs/authorization.go:88-91`), so a record operation in a plain `.then` disappears |
| Python | A callable is followed only when a local name holds it (`langpy/calls.go:171`). The name of a module function or a `lambda` given as an argument is evaluated to an unknown value |
| PHP | A callee that is a variable matches no function (`langphp/calls.go:17-22`) |

Part of Zazzles issue 224.

### 3. Elements of a collection

```js
for (const h of req.body.hosts) exec('ping ' + h)                                 // no record
```

```python
for h in request.json["hosts"]: os.system("ping " + h)                            # no record
[os.system("ping " + h) for h in request.json["hosts"]]                           # no record, no gap
```

PHP `foreach` binds the element and gives a record (`langphp/control.go:354-397`). JavaScript runs the body without a value for
the loop name (`langjs/flow.go:233-240`). Python does the same (`langpy/control.go:55-59`), and a comprehension evaluates its
body before any binding (`langpy/values.go:222-226`).

### 4. A value written into a part

```python
o = {}; o["c"] = "ping " + request.args["h"]; os.system(o["c"])                   # no record, no gap
```

```js
const a = []; a.push('ping ' + req.query.h); exec(a[0])                           // no record
```

Python assigns only to a name or an unpacked tuple (`langpy/values.go:158-167`). JavaScript has no transfer from an argument
into the receiver of `push`. PHP follows both.

### 5. Taking a value apart

```js
const { h: host = 'x', ...rest } = req.body; exec('ping ' + host)                 // no record; gap unsupported_binding
exec('ping ' + req['query']['h'])                                                 // no record
```

```python
if (h := request.args["h"]): os.system("ping " + h)                               # no record
a, *b = request.json["p"]; os.system(b[0])                                        # no record
```

```php
[$a, $b] = $_POST['p']; system('ping ' . $a);                                     // no record
```

Also lost in all three: a rest, starred or variadic parameter of a helper. Cause: `langjs/flow.go:186-202`, `langpy/values.go:158`
and `langpy/calls.go:284-291`, `langphp/calls.go:801-805`.

### 6. A method of an object the code creates

```js
class Store { constructor(v) { this.v = v } run() { exec(this.v) } } new Store(req.query.h).run()
```

JavaScript and Python give no record, with the value passed to the method or held in the object. Python resolves only
methods of a registered handler class (`langpy/calls.go:108-111`). PHP follows both forms.

### 7. A field lost at a join

When two branches write the same element, PHP keeps only the first branch's fields (`langphp/values.go:254-256`). JavaScript
(`langjs/conditional_flow.go:291-352`) and Python (`langpy/join.go:24-44`) join field by field. Standalone fix S5.

### 8. Behind the helper limit

Helpers are followed three deep in JavaScript and Python and four deep in PHP. Beyond that, a prepared plan of the helper
is used, but only for a body without any branch, loop or `with` (`langpy/summary_witness.go:124-125`).

```python
def f4(v):
    if v: os.system("ping " + v)          # reached as f1 -> f2 -> f3 -> f4: no record, no gap
```

Python and PHP attach the gap to the returned value only (`langpy/calls.go:238-244`, `langphp/calls.go:752-758`). A caller that
ignores the result loses the gap with it. JavaScript puts `helper_call_limit` on the entry (`langjs/helper_flow.go:73-80`) and
does not say that a command or query sits behind it.

### 9. Output of a call nobody models

A helper returns the rows of a query. The page prints them. When the helper is reached by a destructured name or lies in
the same file, the rows carry nothing, and the output has no record. The rules that failed and the 24 result forms are in
[following a function called through its module](../js-module-member-calls.md#change-log). That is an older gap in JavaScript.

### 10. Standard functions treated as unknown

```js
const b = JSON.parse(req.query.f); const q = Object.fromEntries(Object.entries(b).filter(([k]) => k === 'x')); col.findOne(q)
```

The record exists and stays in Review, because the scanner did not follow `JSON.parse`, `Object.entries` or the inline function.
In one judged scan 14 of 20 such records stopped at built-ins or inline functions (Zazzles issue 224). The same holds for other languages:
`json.loads`, `dict`, `sorted`, `map`, `str.replace`, `bytes.decode` in Python give `python_call_unresolved`, and
`array_keys`, `array_map`, `array_merge`, `json_encode`, `urldecode`, `filter_var` in PHP give `php_call_unresolved`.

Some standard reads are not recognized at all and give no record: `req.get('x')` and `req.param('x')`; `request.url`,
`request.path`, `request.view_args` and `request.get_data()` in Flask; `filter_input` and `getallheaders()` in PHP.

### 11. Work that doubles

One handler with *n* separate `if` statements that each extend the same string, as a search page with optional
filters does. Wall time of one scan on the same machine:

| *n* | JavaScript | Python | PHP |
| ---: | ---: | ---: | ---: |
| 20 | 0.4 s | 0.9 s | 0.1 s |
| 24 | 0.6 s | 7.4 s | 0.1 s |
| 32 | not run | not run | 5.4 s |
| 40 | 1.0 s | stopped after 2 minutes | stopped after 2.6 minutes |

Five helpers that call each other, each *k* times: with *k* = 4, JavaScript 0.5 s, PHP 0.2 s, Python over 40 s. With *k* = 16,
JavaScript 17 s, PHP 5 s, Python over 40 s.

Read from code: joining two branches appends the gaps and the evidence of both without removing equal ones
(`langpy/values.go:36,42`, `langphp/values.go:248-253`). Both branches hold everything from before, so the lists double at each `if`.
JavaScript removes equal gaps above 64 (`langjs/flow.go:916-973`). The cause of the slow helper calls was not isolated. The times depend on the form of
the code, in PHP more than elsewhere: an `if` that assigns a field doubles differently from one that extends a string.

## B. Finding entries and names

### 12. Registration in a function, a chain or a table

```js
app.route('/x').get(h).put(h)                                     // no entry before S3, now one per verb
async function main() { const app = express(); app.get('/x', h); app.listen(1) } main()    // no entry
ROUTES.forEach(r => app[r.method](r.path, r.handler))             // no entry
```

```python
def create_app():
    app = Flask(__name__)
    @app.route("/x")
    def x(): ...
    return app                                                    # no entry, no gap
```

```python
from bottle import route, Bottle
app = Bottle()
@route("/a")                                                     # no entry
def a(): ...
@app.get("/b")                                                   # no entry; only app.route(path, method, callback) is read
def b(): ...
```

JavaScript keeps only top-level receivers (`langjs/modules.go:250-254`) and asks for a plain name before the dot
(`langjs/analysis.go:118-121`). Python reads module variables only (`langpy/routes.go:45-48`). A function that creates and returns the
application is the usual form in Flask. The report of such a project is empty and looks clean. Bottle is read only in the call form
(`langpy/entry_adapters.go:114-133`). PHP files are entries by themselves.

### 13. The handler lives elsewhere

```python
from . import views
urlpatterns = [path("x", views.show), path("y", views.Edit.as_view())]            # no entry, no gap
```

The Django reader accepts a view only when it is defined in the same file as `urlpatterns` (`args[1].module == m`,
`langpy/entry_adapters.go:89-97`). Class views of Flask and Django and `app.add_url_rule` with a plain function name give no entry;
the Flask forms leave `python_registration_unresolved`. In JavaScript a static method or a handler behind a wrapper from a package
leaves an entry without a body.

### 14. A server callback without a framework

A WSGI function that reads `environ` itself and picks no function from a table has no entry; since S6 it leaves the gap
`python_wsgi_paths_unresolved`, and a table has entries under any name (`langpy/wsgi_entries.go`).
A callback of Node's `http.createServer` gave none in the probe.

### 15. An operation under another name

```js
const cp = await import('child_process'); cp.exec(c)              // no record, also with require() inside a function
const run = cp.exec; run(c)                                       // no record
```

```python
fetch = urlopen; fetch(u)                                         # no record. run = os.system; run(c) has one at module level only
s = requests.Session(); s.get(u); http.client.HTTPConnection(host)                # no record
```

JavaScript reads imports at the top level of a file only (`langjs/modules.go:189-243`). Python compares a fixed list of full names
(`langpy/calls.go:325-335`); an alias held in a local name inside a handler gives no record.

### 16. A setting, a log or a form somewhere else

An access log middleware counts only in the route's own module, and only as a default import (`langjs/log_access.go:300`). A
field rule of a form counts only when the handler that receives the form also renders it (`langpy/validation.go:20-57`). The first
half is in this plan ([12](package-2-records-and-access/12-operation-names.md)). The form half is a validation topic and stays separate.

## C. Recognizing the operation

### 17. The request chooses a record

```js
await pool.query('delete from notes where id = $1', [req.params.id])              // SQL record only, about injection
notes.splice(notes.findIndex(n => n.id == req.params.id), 1)                      // nothing
```

```python
cur.execute("delete from notes where id = ?", (note_id,))                         # SQL record only
db.session.delete(Note.query.get(note_id))                                        # nothing
```

```php
$s = $pdo->prepare('delete from notes where id = ?'); $s->execute([$_GET['id']]); // SQL record only
```

The query is safe from injection, so its record closes, and no record asks who may delete the note. JavaScript knows Sequelize,
Mongoose and two collection methods, in Express only (`langjs/authorization.go:66-69,123-150`). PHP reads `UPDATE` and `DELETE` with the value
inside the text, and leaves out bound parameters and `SELECT` (`langphp/authorization_plain.go:17-34`). Python has no producer. The general
question about record access failed its [experiment](../../../learnings/detection-generalization/README.md).

### 18. Who may call this entry

The judge needs the access of the entry. JavaScript reads the middleware chain of Express (`langjs/express_access.go:26-30`), PHP
reads Symfony. Python, Next.js and plain PHP have none. For a Python record nothing would then contradict the answer
"access is adequate" (`judge/authorization.go:41-53`), so access must come before any Python record.

### 19. The request chooses which fields are written

```js
for (const [k, v] of Object.entries(req.body)) sets.push(`${k} = $${i++}`)        // SQL record, no mass assignment
```

```python
note = Note(**request.json)                                                       # nothing
for k, v in request.json.items(): setattr(note, k, v)                             # nothing
```

PHP records the loop over object properties, JavaScript only a whole body that reaches an ORM write
(`langjs/mass_assignment.go:12-18`).

### 20. A named sensitive field

`INSERT INTO users (name, role) VALUES (?, ?)` with `role` from the request. The field name is fixed, so mass assignment does not
apply. Only Symfony role fields are read today, as the `function_level` facet of authorization.

### 21. A password stored weakly

```python
h = hashlib.md5(request.form["password"].encode()).hexdigest(); cur.execute("insert into users (password) values (?)", (h,))
```

Nothing in Python. JavaScript needs a model attribute setter or one text form of a comparison (`langjs/account.go:213-236`). PHP needs a
column that another `SELECT` compares with the digest. A password stored as plain text has no record in any language, apart from one
Symfony setting.

### 22. Server state or an error inside a response

```js
res.json({ env: process.env }); res.status(500).json({ stack: err.stack })        // nothing
```

`langjs/exposure.go:87-95` reads only the first argument itself. An error handler with four parameters is not read. Python has no
producer. PHP reads the environment at any depth and leaves out exception traces.

### 23. A credential field of a row

`res.json(user)` where the row holds a password column. Found in JavaScript for a field reached through an ORM relation, and in
PHP for Symfony. Raw SQL rows, records in memory and all of Python have none.

### 24. A weak setting

`app.run(debug=True)`, `SESSION_COOKIE_HTTPONLY = False`, `WTF_CSRF_ENABLED = False`, Django `DEBUG = True`: nothing. The readers for
Dockerfile, Apache, nginx and cron are shared code, but only PHP calls them (`langphp/configuration.go:18-34`).

### 25. Document databases

PyMongo and the PHP library for MongoDB give no record at all, also for `find_one(request.json)`. JavaScript follows the package
import and asks two questions that name no driver method (`langjs/package_origin.go:37-39`, `analysispacks/nosql.go:95-124`).

### 26. Account flows

An answer that tells whether an account exists: JavaScript only with an ORM finder, Python none. Weak recovery: PHP only
(`judge/account.go:65-75`).

### 27. The reply of another service

`requests.get(url).text` is a source in Python, also from a fixed address (`langpy/values.go:264-267`). `.json()` of the same reply is
not. JavaScript servers and PHP have no such source. One rule for the status is missing too: a path with only a service reply stays in
Review for template injection (`judge/code_redirect.go:51-70`) and is Confirmed for XSS.

## D. Judging what was found

### 28. A function that keeps only the file name

`path.basename(x)` and `os.path.basename(x)` are recorded as plain transfers, so a correct "boundary" answer would be rejected as a
contradiction (`judge/path.go:236-242`). For `secure_filename` one fact says "answer lexical_boundary" (`parse/path_claims.go:210-211`) and another
says "it is not a validator" (`langpy/path_claims.go:90`). The question defines a boundary only as a comparison that rejects
(`analysispacks/path.go:111`).

### 29. A value picked from a fixed list

```python
name = [s for s in ("a", "b") if s == request.args["f"]][0]                       # the request is recorded as the file name
```

The result can only be a constant. The comprehension combines every value inside it (`langpy/values.go:222-226`). A membership test in a
conditional expression is not seen as a guard either.

### 30. Which sanitizer, which version

The accepted forms depend on the package and its version (`analysispacks/protection_forms_xss.go:51-61`). The request of a page rendered by
Next.js shows neither the import nor the version, and no request shows a version.

### 31. A URL attribute that cannot run script

`src`, `href`, `data` and `action` of every element are one kind of sink (`langjs/next_pages.go:112`). A script URL runs in a link, a frame
or an object. It does not run in an image or a video.

### 32. Browser values on other ways

`useRouter().query` into raw HTML and `ref.current.innerHTML = location.search…` give no entry and no record.

### 33. Browser script inside a server page

Python hands literal script blocks of templates to the browser reader (`langpy/browser.go:17-59`). PHP does not. A script inside a
returned string is read in no language.

### 34. Conversions and escapes before SQL

A cast to a number or an escape inside quotes is recorded in PHP, and no text explains it. Text and facts together cleared 5 of 14 false
findings and lost none, below the bar set before ([open leads](../../../learnings/detection-generalization/README.md)). It stays separate:
it changes judged PHP records and needs its own measurement.

### 35, 36, 37. Three small ones

- `compile()` builds a code object and runs nothing (`langpy/code_redirect.go:22`). S7.
- "Not a password" gives Protected, also for a setting whose only purpose is to hash passwords (`judge/account.go:193-196`). S2.
- Every loop in a PHP handler blocks a deserialization claim, also one that never touches the value
  (`langphp/deserialization.go:123`). Other families weigh such a limit. Cut from this plan: a fix would move records toward Protected,
  and the record stays visible in Review.

### 38. A URL fetch by a function of the language

```php
echo file_get_contents("http://" . $_GET['h']);                 // path traversal record only, no SSRF record
$c = curl_init($_GET['url']); curl_exec($c);                     // no SSRF record
```

The PHP reader of URL functions returns when the project is not a Symfony project (`langphp/php_url_open.go:21`). These functions
belong to the language and its bundled extensions. S10.

### 39. A model declared by a call

```js
const Note = sequelize.define('Note', { body: DataTypes.STRING });   // Note.destroy({ where: { id: req.params.id } }): no record
```

The same handlers with `class Note extends Model` and `Note.init(...)` give authorization and mass assignment records. The model
identity accepts a class or `mongoose.model(...)` (`langjs/xss_storage.go:268-343`), not a model returned by another call. The general
model reading of [15](package-2-records-and-access/15-record-operations.md) covers both forms.

The same loss without `define`: a class model that another file loads with `require` (`module.exports = User`) gives no such record
either, while the same model through an ES `import` does (lead, 2026-12-15). 15 needs a test row for each way to load a model.

## Not in this plan

| Topic | Why |
| --- | --- |
| Evidence for each arm of a choice statement (issue 168, second half) | Cut: it finds nothing new and changes judged requests |
| Library name and version in the request (pattern 30) | Cut: evidence only |
| A limit far from the operand in PHP deserialization (pattern 37) | Cut: it moves records toward Protected |
| Hard-coded secrets, login attempt limits, container user, missing CSRF protection, resource limits | In no language. The owner put them out of scope |
| A precise connector for one more framework | Each is work of its own. Specification 13 gives the routes of any framework general entries; without a framework line their records stop at Review |
| Flaws inside a dependency | Dependency Audit, or a version contract of its own |
| One sink shown several times | Presentation |
| Values kept in module or global variables between two requests | Needs a state model. No measured miss |

## Open issues of Code Scan

| Issue | Where | Why |
| --- | --- | --- |
| 224 | In this plan: [06](package-1-following-code/06-functions-and-elements.md) and [08](package-1-following-code/08-standard-operations.md) | Inline functions and standard functions; each criterion is listed there |
| 168 | In this plan: [05](package-1-following-code/05-branch-paths.md) | 05 stops the loss in three languages, with shared labels, `throw` and fallthrough. The evidence for each path and the comparison of revisions stay on the issue |
| 212 | Separate, after [22](package-3-check-families/22-settings.md) | It needs a candidate per written cookie and the code that reads it back. 22 covers framework settings only and gives it the shared checks |
| 207 | Separate, after [18](package-2-records-and-access/18-record-access.md) | Ranking and comparison oracles both read the facts that 18 creates |
| 155, 154 | No relation | New evidence about usage and state limits that no language has |
| 151 | Separate | It binds a report to a revision. [04](package-1-following-code/04-visible-stops.md) gives it better coverage facts |
| 170 | Separate | A fourth language. It can use the neutral contracts of this plan |
