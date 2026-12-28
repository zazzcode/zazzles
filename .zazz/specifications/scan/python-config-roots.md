# Python Flask configuration roots

[Issue 768](https://github.com/zazzcode/zazzles/issues/768) covers one repair in `scan/internal/langpy`.
`send_from_directory(app.config['DIR'], name)` got the protection "framework root" whenever a name `app` in the
handler was spelled like the Flask application of the file. It got it also when `app` was a parameter, a local or a
name of a function around the handler, so a request could choose the directory.

**The defect without syntax:** a protection was credited because the reader saw no request source in a value that it had
not read, and a name elsewhere in the file decided whether it had read it.

## The rule

The framework root counts only for a directory that the files decide before a request arrives. `settledPath`
(`settled_paths.go`) reads these forms and no others:

| Form | It counts when |
|---|---|
| A text, adjacent texts, a number, `True`, `False`, `None`, a joined path, an f-string | each part counts, and a called name is the file's import of `os.path` or `pathlib` |
| A name of the file | no function of the project assigns to it. Code at the top of a file runs before any request |
| `settings.DIR` | it is a variable of an imported file of the project, and no function of the project assigns to it |
| A name of the function, or of a function around it | one plain assignment gives it its value where it is read, and that value counts |
| A parameter | nothing rebinds it, the argument counts in every call that reaches this operation, no place takes the function as a value, and the entry has no call at which the reader stops (its limits of depth and number, a function that calls itself) or that it refuses (`*v`, `**v`). [Which calls these are](#calls-that-are-not-followed) |
| `app.config[key]` | the receiver is the Flask application and the key counts |
| `app.root_path`, `app.static_folder`, `app.instance_path` | the receiver is the Flask application, each argument of its `Flask(...)` counts, and no function of the project assigns to an attribute with this name, for `static_folder` also not to `root_path`, from which Flask joins it at each read |
| `parent`, `name`, `stem`, `suffix` of an object | the object is a path that the reader read: `Path(...)`, a path made from it, or a name with one assignment to one, also in another file of the project |

The Flask application is the result of `flask.Flask(...)` under a name with one binding, another name for it, the same in
another file of the project, or `flask.current_app`. A call `Flask(...)` that stands in the expression itself is not one: `stage`
credits none, and nothing has filled its configuration yet.

`functionWrites` (`settled_uses.go`) is the one record of what a function assigns through an object: each target that Python's
grammar has (also in a tuple, `for`, `with`, `del`) and `setattr`, with the imports of the file and of the function. A folder is
looked up by its name alone, whatever the object is, except `self` of a class without base classes, or whose base classes all stand in the
project and were read. A base class of a package can extend Flask, so `self` can be the application there.

A function is taken as a value when `onlyCalled` finds a place that stores it, hands it over, returns it, has it as a default value or marks
another function with it, a mark that can replace it, or a call through an import inside a function. A plain name with its spelling
counts as such a place when no binding of the name is found, as after an `import *`.

### Calls that are not followed

**They belong to the entry, not to a function.** When the reader stops at any call in an entry or refuses one, no directory of
that entry that comes through a parameter counts. The call could reach any function. Three reviews found one more way in which a record per
function was wrong, so the [stop rule](../../standards/design-principles.md#4-nothing-fragile) applied and that record is gone.

- **It stops** at a function that calls itself, more than 3 deep, after 24 calls (96 late in a handler, 256 in keys and similar places), and
  where the reading of a method fails.
- **It refuses** a function with a parameter `*v` or `**v`. A bare `*` before parameters that are given by name only, or a `*` in the text of
  a default (`n=2*3`, `pat='*.txt'`), is no such parameter: the reader follows these functions, and they keep the root.
- **The second pass counts too.** `followMethods` reads the methods of the project's classes, the functions with a bare `*` and those that only an
  `import *` gives, after everything else and each into a report of its own. It leaves a call out at its limits and when the call itself has
  `*args` or `**kwargs`.

- **The second walk counts too.** It reads an entry again with the rules of [slice 5](python-reading-repairs.md#slice-5-calls-that-were-missing), for
  example a call in a key or in the `else` of a loop. What it leaves out or refuses counts for the same entry, also for the records of the first walk.
- **A call behind a star,** `[*serve(ROOT)]`, is read from a second parse of the file, in which the scopes are not known. Every name in it is open.

`leavesCall` only notes the entry, and `opensRoot` the operation that an open directory reaches. `dropRoots` takes the root away once, when all is
read, so the order of the calls cannot matter. Each record with a framework root has a twin without it that was made at the same place, and the twin
gets the same later facts (`input_facts`).
A function that the project does not call has no second pass. Its records are never Protected, so a method that it calls changes nothing there.

Files of tests do not count. The name of the file decides that, as everywhere in the reader, also when the application imports it.

An `import *` after a binding counts as one more binding when its file gives the name another meaning.

`nameAt` finds the binding of a name at its place by the scopes of Python, also for the first name of a called function.
Every form of the table uses it. A form of binding that is not in the table, such as `with`, `match`, a loop target, `:=` or
`nonlocal`, makes the name open. So a form that nobody thought of cannot give the protection.

Every other directory leaves the path as it is. When the directory shows no request source, the record gets the gap
`python_value_unresolved` at it. An operation has one record for each way of calls that leads to it
([slice 5](python-reading-repairs.md#slice-5-calls-that-were-missing)). When one way brings an open directory, the record of each way keeps its
sources, loses the framework root and gets that gap. The order of the calls does not matter.

The guard for a prefix check (`pyConstantPath`) and the resolution of gaps accept what they accepted before, minus a receiver
that is not the application, a key that is not constant, a called name that is not the import, and an attribute of an object
that is not a path. They also read a called name in brackets, such as `(os.path.join)('/srv', 'x')`, as the base of a check.

## Acceptance

1. A parameter, a local or a name of a function around the handler hides the application of the file. The path stays raw.
   It holds also for a called name (`Flask`, `Path`, `join`). Tests: `TestPythonConfigRootNames` and the cases `parameter …`,
   `local …` and `loop over …` of `TestPythonConfigRoots`.
2. The actual application keeps the framework root, also through an alias, a stored value, a key in a local constant and its
   folders. Test: `TestPythonConfigRootNames`.
3. A key with a request part, a pair of keys, or a key or directory from an object that was not read (`g.name`) never gives
   the framework root. Test: `TestPythonConfigRootNames`.
4. For routes that are registered on the file's application, another name for that application changes no entry, record,
   protection or gap. Test: `TestPythonConfigRootNames`.
5. A prefix check keeps the gap at a receiver or a key that is not resolved. Test: `TestPythonConfigRootPrefix`.
6. An open argument in one of several calls removes the framework root from the record of each way of calls. Tests: `TestPythonConfigRootWalks`, the cases `second call …`, `first call …` and
   `open argument …` of `TestPythonConfigRoots`.
7. An open argument of `Flask(...)` and a function that assigns a folder or a name remove the framework root. For a directory that comes
   through a parameter, so do a function on the way that is taken as a value, and any call of the entry that the reader stops at or
   refuses, in either pass or walk, in any order. A function that also reaches the operation through a call that the reader does not
   resolve or does not read is a limit. A function with parameters by name only keeps the root. Tests: `TestPythonConfigRootNames`, `TestPythonConfigRootUses`,
   `TestPythonConfigRootPaths`, `TestPythonConfigRootFailure`, `TestPythonConfigRootFunction`, `TestPythonConfigRootWalks`. The record without the root is the same in every field,
   whichever pass finds the call: `TestPythonConfigRootRecords`. A call with a spread enters no function with parameters by name only,
   also in a key: `TestPythonConfigRootSpread`.
8. Of the generated programs, none has the framework root that `stage` does not have. One form outside them has it: a called name in
   brackets, `(join)('/srv', 'x')` or `(os.path.join)('/srv', 'x')`, which `stage` did not read. The files decide that directory, and
   each part of it still has to count. Test: the cases `called … in brackets` of `TestPythonConfigRootUses`.

## Verification

- `TestPythonConfigRootNames` generates 1,365 programs: 49 kinds of receiver with 21 lookups each, and for 8 of the receivers
  (`rootWide`) also the other two operations. It analyzes the programs of these 8 again with a second name for the application and
  compares everything. It checks the exact set of programs with the framework root.
- `TestPythonConfigRoots` has the programs of the issue, the other forms of the table above, and the limits below.
  `TestPythonConfigRootUses` has what the rest of the project can do to a directory. A case whose name starts with "limit:" pins a
  protection that is still wrong.
- 220 changes of one condition each were run against these tests. 218 make a test fail. The other two remove one of the two limits at which
  `note` leaves a call out. The next limit, of depth in `boundHelper` or of work in `followMethods`, then notes the entry instead. After the merge of [#771](https://github.com/zazzcode/zazzles/pull/771), 39 changes of the
  merged lines were run against the whole package. 38 are caught. The other one is again the limit of depth in `note`.
- Run them under the race detector, then the packages, vet and the documentation checks, by the
  [testing rules](../../standards/testing.md).

## The five questions

1. **Pattern.** A protection depends on a value that the reader did not read.
2. **Rule.** Credit it only for forms that are read. Three different cases: a parameter with the name of the application, a pair of
   keys, a name that `:=` replaces.
3. **Languages.** See the comparison below. The scopes of Python belong to its reader.
4. **Simplest version.** Only literal forms in the call. It would lose `base = app.config['DIR']` and a key in a constant, which are the same code.
5. **Failure.** A form that is not read loses the protection, and the gap names the directory.

## Limits

**Safe directories that stay raw.** The files decide these too. On `stage` most had the framework root. The owner accepted this
cost on 2026-12-27 ("accept the cost for #781, file the follow-up issue").
[Issue 818](https://github.com/zazzcode/zazzles/issues/818) reads more of them. Each has a case in `TestPythonConfigRoots` or
`TestPythonConfigRootUses`.

- `app.config.get('DIR')`, a stored configuration (`cfg = current_app.config`) and a nested one (`app.config['U']['dir']`).
- An application that a function returns (`app = create_app()`) or gives to a name of the file with `global`, that is given as an
  argument, that gets two names in one statement (`application = app = Flask(__name__)`), that is made in both branches of an `if`, or
  that is made by a subclass of Flask. Also an application before an `import *` of a package.
- A name that is imported inside a function, such as `current_app` or `os`.
- A folder of an application with an argument that is not in the table, such as `Flask(__name__.split('.')[0])` or a parameter of the
  factory, and a folder that a factory sets itself.
- A parameter of a function that has a mark of a package or the project (`@login_required`), or that is also used as a value.
- A parameter in an entry with any call that the reader stops at or refuses, such as a call of `def log(*args)`, also as a
  method, before or after it.
- An operation whose directory is settled on one way of calls and open on another: `serve('/srv')` in one branch and `serve(g.x)` in the other.
  Each way has its own record, so the first one could keep the root.
- A parameter of a function that is called behind a star or in brackets, `[*serve('/srv')]` or `(serve)('/srv')`.
- A folder when a class with a base class of a package, such as a `MethodView`, sets `self.root_path` or `self.static_folder`.
- A field of a class (`Config.DIR`, `self.root`), a dictionary or a list of the file (`DIRS['up']`), the folder of a blueprint
  (`bp.root_path`), `os.environ['DIR']` in the handler, and the result of a function.
- A method of a path in the handler, such as `Path(__file__).resolve().parent / 'x'`. The same expression at the top of the file
  counts. Reading the method would need one more form in the reader that prefix checks share.
- A local name that gets its value in the branches of an `if` or in a `try`, or that is replaced under `if not base:`, and a
  choice between two texts (`a if x else b`). Also a local name from `d = e = '/a'` or `d, e = '/a', '/b'`, one that `d += '/x'` changes, and one
  that is set inside `with` and read after it. These last four have no case.

**Directories that a request can choose and that still get the protection,** as on `stage`. Each is pinned by a case "limit: …".

- A function that writes into `app.config`, also with `update` or before the request. The factory of an ordinary project writes there
  too, so a write alone decides nothing.
- A folder of `current_app` when the call that made the application has an open argument: the reader does not know which
  application serves the request.
- A name of the file that is set through `globals()`, and a variable of another file that is set through another name for the
  module (`s = settings`), through its dictionary (`vars(settings)`) or with `setattr(*args)`.
- A function of a package that the project replaces (`os.path.join = …`), or that an `import *` of a package after its import replaces.
- More generally, a write that is neither an assignment to the attribute nor a call of `setattr` by its name: `builtins.setattr`,
  `__setattr__`, `exec`, `sys.modules[…]`, `app._static_folder`, `vars(app)[…]`, or `app.config = …` as a whole. Two of them have a case.
  `setattr` by its name is missed too when the name of the attribute is computed and the object is a parameter or `self`.
- A folder that is set on `self` in a class whose own base classes are not Flask, when an application's class extends that class too.
  When the name of a base class has two bindings, the class of the project wins, and a class with a decorator counts as a plain one.
- A parameter of a function that is also called by its name as text (`globals()['serve']`, `getattr`), under a name that two imports
  rename one after the other, or of a method that is also called through an object that the reader does not know.
- A parameter of a function that also reaches the operation through a call that the reader does not resolve or does not read. In the examples
  `z(v)` calls `serve(v)`.
  - Not resolved: a constructor whose `__init__` calls it, `super()`, a function under another name, a lambda, `__call__`, and a caller that is
    handed over, such as `g.pool.submit(z, g.x)`, `T = {'a': z}` or `partial(z, g.x)`.
  - Not read: a decorator of the project around the handler whose wrapper calls it, and a function inside the handler that is returned or
    handed over.
  - A method call behind a star that is not resolved, `[*Shop().give(g.x)]`, keeps the root of `serve('/srv')` beside it.
  - A failure while the handler itself is read does not count for the entry, only that of a method does. The entry has the gap
    `python_analysis_failed`.

  The question whether a function is taken covers the functions that
  the reader followed to the operation. Asking it for each other caller needs to know which argument comes from its parameter, or else
  each view with a URL parameter that calls a helper would lose the protection.
- A name of the file, or an import from a package that was not read, that stands for an object with a value per request, such as
  a `LocalProxy`.

**Outside this repair.** A route that is registered on a parameter named like the file's application is recognized as Flask by
that spelling ([issue 811](https://github.com/zazzcode/zazzles/issues/811)). A prefix check whose base comes from a request counts
as a guard ([issue 821](https://github.com/zazzcode/zazzles/issues/821)).

A request value in the key of a lookup is not a source of the path record. The gap at the directory shows the lookup.

## Cross-reader comparison

The defect without syntax: a protection is credited because a name spells like a trusted object of the framework, although at
that place the name stands for something else. Offline probes at `05ea511cc`; the other readers are unchanged from stage
`a292a47c1`. Each probe ran a control, the hidden form and a renamed form.

| Reader | Trusted name or read | Same defect? | Tracked in |
|---|---|---|---|
| Python | `app.config[…]` of a name that is not the file's Flask application | Yes | This change |
| JavaScript and TypeScript | Send root from `process.cwd()`, `path.sep`, `__dirname`, a module constant; `path.join`; an encoder import; a module allowlist; `Object.hasOwn`; `Number`; `URL`; `encodeURIComponent` in a Next client request | Yes, when a destructured name, an arrow parameter, `catch`, `for…of` or an inner function hides the name | [Issue 808](https://github.com/zazzcode/zazzles/issues/808) |
| JavaScript and TypeScript | `app.get('dir')` and `config.dir` as a send root | No: never trusted | – |
| PHP | A function of the project with the name of a builtin (`htmlspecialchars`, `intval`, `basename`, `escapeshellarg`, `is_numeric`, `md5`) in another file of the namespace or through `use function … as` | Yes | [Issue 809](https://github.com/zazzcode/zazzles/issues/809) |
| PHP | A parameter or local with a trusted name; `$this->getParameter(…)` | Not applicable or correct: variables are a separate namespace, and the controller is checked by its qualified name | – |
| Java | Any protection or guard | Not applicable: the reader credits none; paths are raw or unknown | – |

A rule that the readers can share: a protection from a trusted name is credited only when the reader has resolved the name to the
trusted binding at that place, through one function that every credit uses. How a name is bound stays with each reader.
