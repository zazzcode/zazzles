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
| A text, a joined path, an f-string | each part counts |
| A name of the file | no function writes it. Code at the top of a file runs before any request |
| `settings.DIR` | it is a variable of an imported file of the project |
| A name of the function, or of a function around it | one plain assignment gives it its value where it is read, and that value counts |
| A parameter | nothing rebinds it, and the argument of this call counts |
| `app.config[key]` | the receiver is the Flask application and the key counts |

The Flask application is the result of `flask.Flask(...)` under a name with one binding, another name for it, the same in
another file of the project, or `flask.current_app`.

`nameAt` finds the binding by the scopes of Python. A form of binding that is not in the table, such as `with`, `match`,
a loop target, `:=` or `nonlocal`, makes the name open. So a form that nobody thought of cannot give the protection.

Every other directory leaves the path as it is. When the directory shows no request source, the record gets the gap
`python_value_unresolved` at it.

The guard for a prefix check (`pyConstantPath`) and the resolution of gaps accept what they accepted before, minus a receiver that is not the
application and a key that is not constant.

## Acceptance

1. A parameter, a local or a name of a function around the handler hides the application of the file. The path stays raw.
2. The actual application keeps the framework root, also through an alias, a stored value and a key in a local constant.
3. A key with a request part, or a pair of keys, never gives the framework root.
4. Another name for the file's application changes no entry, record, protection or gap.
5. A prefix check keeps the gap at a receiver that is not resolved.

## Verification

- `TestPythonConfigRootNames` generates 1,785 programs: 35 kinds of receiver, 17 lookups and 3 operations. It analyzes each program
  twice, with two names for the application, and compares everything. It also checks the exact set of programs with the framework root.
  Each input of the three reviews is a row of its tables.
- `TestPythonConfigRoots` has the programs of the issue, the other forms of the table above and the limits below.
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

The files decide these directories too, and the path is still raw. On `stage` all but the first and the last had the framework root.

- `app.config.get('DIR')`.
- An application that a function returns (`app = create_app()`), that is given as an argument, or that is imported in the handler.
- A field of a class or of the application (`Config.DIR`, `app.static_folder`), `os.environ['DIR']` in the handler, and the result of a function.
- A local name that gets its value in the branches of an `if`.
- A choice between two texts (`a if x else b`).

These can still give the protection wrongly, as on `stage`:

- A handler that writes a request value into `app.config['DIR']`, or that sets a name of the file through `globals()`.
- A name of the file that stands for an object with a value per request, such as a `LocalProxy`.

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

**Not filled in yet.** Agent 768-X probes the other readers, and the lead adds the result here.
