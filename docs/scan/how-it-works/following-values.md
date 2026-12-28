# Following values

[How Code Scan works](../how-it-works.md) · [Middleware by language](middleware-by-language.md) · Next: [Decision
model](decision-model.md)

The scan [starts at the dangerous call](../how-it-works.md#start-at-the-dangerous-call) and goes back only to collect the code that the model
needs. This page shows how a value is followed, how a call of an unknown package is recognized, and who can set a value that no route brings.

## How it works

A value is followed through assignments, joined texts, conditions and calls of the project's own functions. Each step is saved with its line,
so the report shows the way from the entry to the call. A step that cannot be read leaves a gap at its place. What differs by language is under
[limits and nuances](#limits-and-nuances).

### Operations known by their name

The dangerous call can belong to a package that Code Scan does not know. In Python and PHP such a call is recorded when its name says what
it does: `get`, `post` or `request` on an object whose class, module or variable is named after HTTP sends a request, and a function or
class with `redirect` in its name redirects. Python also reads SQL by the name of the call, and PHP files, HTML, SQL parts and logs.

```python
# app.py: GET /fetch
import httpx
from flask import Flask, request
app = Flask(__name__)
@app.get('/fetch')
async def fetch():
    async with httpx.AsyncClient() as client:
        answer = await client.get(request.args['url'])
    return answer.text
```

```php
<?php
// routes/web.php: GET /fetch
use GuzzleHttp\Client;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
Route::get('/fetch', function (Request $request) {
  $client = new Client();
  return $client->get($request->query('url'))->getBody();
});
```

Both give a record of a request to another server with the gap `operation_from_name`: what the call does is taken from its name, and the
code of the package was not read. The model sees the line that makes the object. The result is never Protected. A function of the project is
never taken for a package; it is read instead. In JavaScript and TypeScript only the known packages are read
([Python](../python-support.md#operations-that-are-known-by-their-name), [PHP](../php-support.md#operations-that-are-known-by-their-name)).

### Who can set the values of a function

A record below a function that nobody calls gets one more question: **who can set the values that the dangerous call receives?** The model
sees the function, the lines that hand it over, the calls that the scanner found in the project, and up to 8 other lines that name the
function, its class or its file. A command started by its name, such as `call_command('export', ...)`, shows there.

| Answer | Example | Result of an unsafe call |
|---|---|---|
| `outside` | a request, a message, a job with user data, a tool for an AI model | Confirmed vulnerability |
| `operator`: only the person who runs the program | the arguments of a command line tool, a migration | Not applicable, "Not reachable from outside" |
| `project_code_only`: only the project, with fixed values | a helper for a nightly job with a fixed folder | Not applicable, "Not reachable from outside" |
| `cannot_tell` | nothing shows how it is called | Review |

An unsure answer counts as `cannot_tell`: one with a probability below 0.50, a closing answer that gives `outside` more than 0.25, and a
closing answer when calls of the function were left out. Without a model the record stays in Review. Not applicable keeps the reason, so a
wrong answer can be seen. It applies only to weaknesses whose harm needs a value from outside, such as an injection. An exposed `phpinfo()`
page keeps its result whoever calls it ([saved fields](../findings-schema.md#a-function-that-the-project-does-not-call)).

## What it does well

- **It shows the way, not only the end:** the source of the value, each helper on the way, and the checks beside it.
- **A check counts for its own value only.** A check of another field, one whose result is ignored, or one after the call protects nothing.
- **In Python and PHP a call of an unknown package still gives a record** when its name says what it does.
- **Who sets a value is asked, not assumed,** and the reason of a closing answer is saved.

## Limits and nuances

- **How far:** the numbers for each language are in [bounds and gaps](bounds-and-gaps.md#limits-by-language).
- **Words for a call are a list for now.** Asking the model what an unread call does is planned
  ([issue 329](https://github.com/zazzcode/zazzles/issues/329)).

### Routes known by their form

The form of a route can also hand a function to something that is no web server. So the model is asked about each record of such a route who
can set the values. It sees the source of the handler, the line that registers it, and that the scanner took it for a route only by that form.
With `outside` the record keeps its status, with `cannot_tell` it is Review.

A record of such a route shows its registration only, not the other lines that hand the handler over: a queue, a pool or a second
registration. The model then sees one use and not the other:

| Language | The model sees | It does not see |
|---|---|---|
| JavaScript, TypeScript | `store.get('/data/in.csv', processJob)` | `ch.consume('jobs', processJob)` |
| Python | `pool.submit(process, '/data/in.csv')` | `channel.basic_consume('jobs', process)` |
| PHP | `$app->get('/ping', [PingCtl::class, 'show'])` | `$queue->consume('jobs', [PingCtl::class, 'show'])` |

So an answer that nobody outside sets the values does not close such a record; it stays in Review
([issue 328](https://github.com/zazzcode/zazzles/issues/328)).

### JavaScript and TypeScript

- Values given to a React component through its props are followed into one imported component, not further.
- State that changes in a React context, a Redux reducer or a Zustand store is not followed (`react_shared_state_unresolved`).
- Raw SQL with a table or column name that is not literal is not linked to stored values.

### Python

A lookup in a table of the module whose values are all constants, `COLUMNS.get(request.GET['sort'], 'votes')` or
`COLUMNS[key]`, gives one of those constants, so it carries no request data; a call in the key keeps its own records.
It is no single one of them: a template name from it is each of its values, up to 8.
The table must only be read: every use of its name in every module of the scan is its definition, an import,
`TABLE[key]` that nothing assigns or deletes, `TABLE.get(...)` or `key in TABLE`, and no module that sees it uses
`globals()`, `vars()`, `__dict__`, `setattr`, `getattr` or the name in a text. Any other use, such as an alias or
passing the table to a function, keeps the request data.

Values are followed through assignments, string building (f-strings, `%`, `format`, `+`),
conditions, direct helper calls and imports of local modules. A loop variable carries the sources of what its loop
goes over, in a `for` statement and in a comprehension: `for c in request.args.getlist('c')`. A check of the request
method removes the branches that cannot run. So does a comparison when both sides are surely known: a text, a whole number, `True`, `False` or `None`,
written there or in a name that got it from an assignment or a parameter. What a table, a call or a calculation gives is not known, and nor is a
name that is set in a loop, `try`, `with` or `match`, or that is set again when an inner function, a lambda or a generator uses it: both branches are read. The text of an HTTP response is a separate kind of source.

**Each call of a statement** is read, wherever it stands: in a key (`cache[run(word)] = 1`), a slice, an unpacking (`[*run(word)]`), a default
value, a decorator, the body of a class. Where the value does not go on, as with a key, the call is read for its operations only. An entry reads up to 256
such calls and enters up to 24 functions from them, with a depth of 3. Then the report has the gap `work_limit`. A lambda that is called at
once, `(lambda q: run(q))(word)`, gets no values for its parameters.

<a id="python-methods"></a>

**Methods.** From a route, a call `object.name(...)` is followed into a class of the project when the source names the class:

| Object | Example |
|---|---|
| The class itself | `Student.create(conn, name)` |
| An object that the code makes | `Repo(conn).find(x)`, or `repo = Repo(conn)` in the function or once in the module |
| A parameter with a declared type | `repo: Repo`, `repo: "Repo"`, `Optional[Repo]`, `Repo \| None`, `Annotated[Repo, ...]` |
| `self` or `cls` in a method that is followed | `self.other(x)` |

The operation then has a record for each route that calls it, beside the record of the method itself. A route that reaches one operation with two values,
`load(int(q))` and `load(q)` in a method, gets both.

The method that the source names is followed. Code that changes at run time which method runs is not read, as in the other languages: an assignment
`Store.find = other`, `setattr`, a metaclass or `__new__`. The call is not followed, and keeps its gap, when the class statements do not name one method:

- A subclass can replace the method, or the project has another class with this method whose base class is not known.
- Two bases of the class have the method, a base from a package stands before the one that has it, or the class only declares a field of that name (`find: Callable`).
- The method or the class has a decorator that is not known to keep the code. Known are `staticmethod`, `classmethod`, `cache`, `lru_cache` and
  those of `abc`, `typing`, `contextlib` and `dataclasses`.
- A base that a call makes stands before the one that has the method: `class Store(make(), Base)`.
- The method has two definitions, also with `@overload`, or it stands under an `if` in the class, or the class stands in a function.
- For a declared type and for `self`: a file of the project that can have the method cannot be read.
- The name of the module or the class has two imports in the file. `from . import models` beside `from .models import User` counts as two, and so does `from .store import store`.

Not followed either:

- A call on a field (`self.repo.find(x)`), on the result of a function (`get_repo().find(x)`), in a `with` statement on its object (`with db:`, `with Store() as s:`), or on `super()`.
- Another name for a class (`Alias = Store`), a nested class, a class through its full path after `import services.student`, and `Repo[User]` or `"Repo | None"` in quotes as a declared type.
- The code of `__init__`, and a call or a method with `*args` or `**kwargs`.
- The value that a method returns, and a value that the object holds: SQL with `self.q` has a record without the request value.

When other code puts another method in its place, the record shows the method that the source names. No other record goes away because of it. When two programs in one repository have a file of the same name, the import can lead to the other one, as for functions.

An operation has one record for each way of calls that leads to it. When a route calls `run(int(word))` and `run(word)`, the command in `run` has two records, so the checked call does not hide the other one. For a command and a file path the limit is 24 records for each entry; then the entry has the gap `work_limit`. Calls that stand in a key, a target or a similar place count apart and also have a limit of 24.

A statement without a request value has one record for each route, also when the route reaches it a second time without the check of the first way.

A function with a bare `*` among its parameters, `def find(conn, *, name)`, is followed as well, from a route only.
Its result stays unknown, and a value that the call gives by name, `norm(value=q)`, is then missing from that result.

<a id="python-stored-values"></a>

**Stored values.** A value that one entry writes to a SQLite table with `sqlite3` is linked to an entry
that reads the same table and column and shows it on a page. The statements must be literal: an
`INSERT INTO t (col) VALUES (?)` or an `UPDATE t SET col = ? WHERE ...` with the values as parameters,
and a `SELECT ... FROM t`. The link is made for cross-site scripting records. It shows that the value
can flow there, not that a row exists. Joins, ORM calls and the other database drivers are not linked;
such a value stays in Review.

Two imports can give the same name, for example one in `if` and one in `else`, or one in `try` and one in `except`. The last one in the
file is followed. When another import can lead to different code of the project, the entry has the gap `import_uncertain`. An operation that the
entry shows from such a function happens only when the last import applies. The other function is not followed from this entry; an operation
in it is recorded under the function itself.

From then on nothing in that entry counts as protected. Each of its records has the gap too, also one that has nothing to do with the
function: a record that would be Protected is in Review, and an unsafe answer of the model stands. A value that the entry stores in the
database does not count as protected on the page that shows it: that record has the gap too. A value that was stored raw stays raw.
The same holds for a function that a factory or a table hands over, for the target of a thread, for a handler of a path table and for a
call inside a method that is followed. No other record of another entry is affected.

A comparison with a text that the function hands back rules out no branch. The arguments of the call stay in the result as a whole, because
the other function can hand them back. They are not added to its single fields. The form of the result is that of the last function: when it
returns JSON and the other one HTML, there is no cross-site scripting record.

- A later import replaces an earlier one in the same block, in a block inside its own, and in the `try` when it stands in `finally`.
- An import in a `with` replaces nothing before the `with`, because `with suppress(ImportError):` can skip it.
- An import under `if TYPE_CHECKING:` never runs. It raises no doubt about another import after it. When it is the last one, it is followed, with the gap when the others lead to different code.
- An import before an `if` with an `else` raises doubt also when both branches import the name again.
- When the imports behind a name lead through more than 64 places, the rest is not searched and the entry has the gap.
- An import of a package raises no doubt. When it is the last one, the name stands for the package.
- An application, a router, or a view that is registered by its name is taken from the last import without a gap.

**Python names that a file binds again.** The scan reads a name of a file from an import, a `def`, a `class` and an assignment to that one
name. A file can also bind the name in another way, such as `escape, other = raw, 1`, a loop or `global escape` in a function that sets it.
When such a name is also an import, a function of the file or a function of the language, such as `int`, it is not known what the name stands
for when a handler runs.

- **Records stay.** The scan still reads the name as the import or the function. A call of `os.system`, the request object and a function that
  is followed have the same records as before. One common form is `except ImportError: yaml = pickle = None`.
- **Protection goes.** What a call of the name gives does not count as escaped or as a number, and data that the call gets can be in its
  result. A YAML loader does not count as a safe one.
- **No Protected.** A route has two gaps for each such name in the text of its handler, and two for each in a function that is followed:
  `python_value_unresolved` and `import_uncertain`. For a method of a class of the project only `import_uncertain` reaches the route. The text
  includes the decorators, the default values and the types of the parameters. As above, none of the records of that route is Protected. A record
  can still say `encoded` or `guarded`, as with `q: int` in FastAPI, a path that `secure_filename` gives, or a check that calls `abort`, but its
  status is Review.
- **What is followed.** The same holds for a name that leads to one that is not known. From a name in the text of such a function, the scan goes to
  what an import of the name gives (`from m import x`, `import m`, `import a.b as c`) and to each name in an expression that is assigned to the name
  alone, as in `env = Environment(autoescape=True, loader=FileSystemLoader('pages'))`. Each such import and assignment counts, not only the last one:
  in the file, in a function that says `global`, in the function around the handler, in a function directly inside that one that says `nonlocal`, and in
  the handler itself.
- An import, a `def`, a `class`, a parameter and an assignment to one name make a name the function's own. It is not the one of the file. For any
  other binding in the function, such as a loop variable, a `with` target or `except ... as name`, the scan does not decide this, and the name keeps the gap.
- The order of the statements does not count, and `del` counts too.
- A name that is set by its text, as in `globals()['escape'] = raw`, is not noticed.
- **Not covered: a name that the file only assigns**, such as a text, an object or a class of the file. When the file binds it again in another way,
  as in `PAGE, other = '<p>{{ q|safe }}</p>', 1`, the scan keeps the value that it read, without a gap. A record can then still be Protected.
- **Not covered: every other way from a name that is not known to a value that the handler uses.** Examples are the result of a function that runs
  while the file is loaded (`ALLOWED = load()`), an attribute of a class or an object (`Settings.ALLOWED`), an argument of the function around the
  handler (`register(app, env)`), a value from `Depends`, a value that is stored in an object (`app.config['ENV'] = env`, `ALLOWED.update(names())`),
  `import *`, `import a.b` without `as`, and a second name of a module (`x = m`, then `x.names()`). The route then has no `import_uncertain` for that
  name, and a record can still be Protected.
- A very long expression can take long to read when another function of the file uses a name of it for a value that leads to a name that is not known.
  A sum of a thousand terms then takes several seconds.

**Imports of everything.** `from a import *` counts as one more import of each name that `a` gives, and the rules above hold for it,
except the gaps for a name that a file binds again. `a` gives the names in
its `__all__`. Without `__all__`, it gives each name that does not start with `_`, also those that it has from an `import *` itself. A package also gives
a file of its own that `__all__` lists.

| With an `import *` | Example | What the scan does |
|---|---|---|
| The handler of a route | `path('i', index)` | Reads the handler |
| A function that a route calls | `go(word)`, `lib.go(word)` | Follows it, 24 calls for each entry with a depth of 3. Then the report has the gap `work_limit` |
| A method of a class or of an object | `Store().run(word)`, `store.run(word)` | Follows it when nothing else can give the name. A method that is followed without the `import *` keeps its record, with the gap when an `import *` can give another class |

- When the `import *` can replace a function that the entry follows, the entry has the gap `import_uncertain`. If the `import *` is the last import, its function is followed too.
  The gap is also there when the name then stands for a function of a package, or for code that is not found.
- A route keeps the handler that it has without the `import *`. When an `import *` can put other code in the place of the handler or of a base class of its class, the entry has the gap.
- `__all__` counts as known when the file uses it once, for one list of plain texts. After anything else, such as `__all__ += [...]` or `__all__.append(...)`, a called name is followed with the gap.
  So is a file of a package that `__all__` does not list. A handler that only an `import *` gives has no such gap; its route has `framework_unknown`.
- The same holds when only an `import *` gives the name, and the file of another one that applies has a syntax error. That file could give the name.
- The function keeps its record under its own name, `function index (views.py:3)`, beside the record of the route.
- A class that answers requests only with a method for its package, such as `get_queryset` of a list view: the route stays without a handler, and an operation in the method is recorded under the method.
- Not followed: a base class that only an `import *` gives, a name that a function imports itself, the target of a thread, and a value such as a constant.

Not followed completely: loops, comprehensions, [custom decorators](../python-support.md#decorators-on-a-route),
[mounts](entries.md#python-mounts-and-prefixes) that are not read or not made once, exceptions, shared objects, template inheritance, macros and
extensions of libraries. A call that could not be read and a limit that was reached stay visible as gaps and never count as protection.

### PHP

Values are followed through assignments, string building, conditions, `switch`, loops, `die` and
`exit`, helper functions with global variables, constants, and `include` and `require` with a path
that the source fixes.

**Classes.** A class is found by its namespace and `use` lines, when exactly one declaration has the
name. Otherwise `php_class_unresolved` gives the reason. `new C(...)`, `$obj->m()`, `$this->m()`,
`self::`, `static::` and `parent::` are followed through traits and up to 4 parent classes, and
properties are tracked. A class or property name that is chosen at run time is not followed.

**Stored values.** A read of a column is linked to the writes of the same column. The link shows
that the value can flow there, not that a row exists or which request came first. A write whose
values do not match its column list is not linked. A value with no known writer stays in Review, and
one that only the server generates is no request value.

Not followed completely: loops, references, functions called by a variable name, calls through an
interface, and includes whose path is not fixed (`php_dynamic_include`). Composer's autoload
mapping is not read; namespaces are. A limit that was reached stays visible as a gap and never
counts as protection. An argument of a constructor that nothing gives has the gap `php_argument_unresolved`; in a Symfony project the gap is
`symfony_argument_unresolved`.

## Known cases in the samples

The [scanner comparison](../scanner-comparison.md#what-code-scan-misses) lists 12 known weaknesses of Juice Shop that Code Scan checks for, but
in a form that it did not settle or did not see, for example a response property that the request chooses. It does not say for each one
whether following the value was the reason. An open case is
[issue 331](https://github.com/zazzcode/zazzles/issues/331): a PHP getter whose name says URL hides the value that it gets.

## Read more

- The words that make a call known by its name: [Python](../python-support.md#operations-that-are-known-by-their-name) and
  [PHP](../php-support.md#operations-that-are-known-by-their-name).
- Stored values: [JavaScript and TypeScript](../analysis/xss.md#stored-and-browser-analysis) and
  [all languages](../detection-capabilities.md#second-order-and-stored-values).
- [How values are followed, for contributors](../../../.zazz/architecture/evidence-and-claims.md#following-values).
