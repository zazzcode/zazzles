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
| A text, a joined path, an f-string | each part counts, and a called name is the file's import of `os.path` or `pathlib` |
| A name of the file | no function of the file writes it. Code at the top of a file runs before any request |
| `settings.DIR` | it is a variable of an imported file of the project, and no function of the project assigns to it through the module |
| A name of the function, or of a function around it | one plain assignment gives it its value where it is read, and that value counts |
| A parameter | nothing rebinds it, and the argument counts in every call that the reader follows to this operation |
| `app.config[key]` | the receiver is the Flask application and the key counts |
| `app.root_path`, `app.static_folder`, `app.instance_path` | the receiver is the Flask application |
| `parent`, `name`, `stem`, `suffix` of an object | the object is a path that the reader read: `Path(...)`, a path made from it, or a name with one assignment to one |

The Flask application is the result of `flask.Flask(...)` under a name with one binding, another name for it, the same in
another file of the project, or `flask.current_app`.

`nameAt` finds the binding of a name at its place by the scopes of Python, also for the first name of a called function.
Every form of the table uses it. A form of binding that is not in the table, such as `with`, `match`, a loop target, `:=` or
`nonlocal`, makes the name open. So a form that nobody thought of cannot give the protection.

Every other directory leaves the path as it is. When the directory shows no request source, the record gets the gap
`python_value_unresolved` at it. When a later call reaches the same operation with an open directory, the record keeps its
sources, loses the framework root and gets that gap. The order of the calls does not matter.

The guard for a prefix check (`pyConstantPath`) and the resolution of gaps accept what they accepted before, minus a receiver
that is not the application, a key that is not constant, a called name that is not the import, and an attribute of an object
that is not a path.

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
6. An open argument in one of several calls removes the framework root. Tests: the cases `second call …`, `first call …` and
   `open argument …` of `TestPythonConfigRoots`.

## Verification

- `TestPythonConfigRootNames` generates 2,583 programs: 41 kinds of receiver, 21 lookups and 3 operations. It analyzes each
  program twice, with two names for the application, and compares everything. It also checks the exact set of programs with the
  framework root.
- `TestPythonConfigRoots` has the programs of the issue, the other forms of the table above, and the limits below. A case whose
  name starts with "limit:" pins a protection that is still wrong.
- Each safety condition of the rule was removed once, and a test failed each time.
- Run both under the race detector, then the packages, vet and the documentation checks, by the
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
[Issue 818](https://github.com/zazzcode/zazzles/issues/818) reads more of them. Each has a case in `TestPythonConfigRoots`.

- `app.config.get('DIR')`, a stored configuration (`cfg = current_app.config`) and a nested one (`app.config['U']['dir']`).
- An application that a function returns (`app = create_app()`), that is given as an argument, that is imported in the handler,
  that gets two names in one statement (`application = app = Flask(__name__)`), or that is made by a subclass of Flask.
- A field of a class (`Config.DIR`, `self.root`), a dictionary of the file (`DIRS['up']`), the folder of a blueprint
  (`bp.root_path`), `os.environ['DIR']` in the handler, and the result of a function.
- A method of a path in the handler, such as `Path(__file__).resolve().parent / 'x'`. The same expression at the top of the file
  counts. Reading the method would need one more form in the reader that prefix checks share.
- A local name that gets its value in the branches of an `if`, and a choice between two texts (`a if x else b`).

**Directories that a request can choose and that still get the protection,** as on `stage`. Each is pinned by a case "limit: …".

- A function that writes into `app.config`, also with `update` or before the request, or that sets `app.static_folder`. The
  factory of an ordinary project writes there too, so a write alone decides nothing.
- A name of the file that is set through `globals()`, and a variable of another file that is set through another name for the
  module.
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
