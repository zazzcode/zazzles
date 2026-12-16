# 12 An operation under any name

Branch `scan-operation-names`, base `stage` after package 1. Package 2, wave 1, lane A.
Patterns 15 and 16 (settings and logs). Parent: [package 2](README.md) · [shared contract](../contract.md)

## 1. Capability

Code Scan recognizes an operation by the function it reaches, not by how the code writes its name: imported at the top, inside a function, with `await import`, through an alias, an object made by
the library, or another module of the project.

## 2. Why

`await import("child_process")`, `require` inside a handler, `const run = cp.exec` and `requests.Session().get` give no record
([pattern 15](../01-patterns.md#15-an-operation-under-another-name)). A settings or log call in a start function or another module is not found either.

## 3. Behavior

1. **Reference to an external function.** A value can be a path into a module: package, member path, import position. `child_process` → `exec`. It moves as the callables of [06](../package-1-following-code/06-functions-and-elements.md) do: assignment, field, argument, return, export and re-export.
2. **Where it starts**, as each language defines it:

   | JavaScript | Python | PHP |
   | --- | --- | --- |
   | `import` in all forms, `require` at any place, `await import(literal)`, `import(literal).then(m => …)`, `process.getBuiltinModule` | `import` at any place, `importlib.import_module(literal)`, `__import__(literal)` | a function or class name, `use` aliases, a name in a variable with one literal value |

3. **Objects of a library.** A call or construction on such a reference gives an object with its **origin**: package and member path. A method call on it is the reference `package.member().method`. Python and PHP get the origin search that JavaScript has for database packages
   (`langjs/package_origin.go`), as a property of the flow's values and not as a second search. The superclass step is included: `class A(Base)` has the origin of `Base`; a method that `A` defines or overrides is project code and is followed as such.
4. **Recognition compares references.** The tables of command, path, outbound, deserialization, code, template, log and settings calls compare the package and member path instead of source text. A literal comparison of callee text, such as `name == "axios"` (`langjs/flow.go:1163`) or
   `strings.HasPrefix(q, "requests.")` (`langpy/calls.go:325-335`), goes away.
5. **Registration calls.** Settings and log middleware are found wherever the application receiver arrives, with the receiver following of [13](../package-1-following-code/13-handler-registration.md): in a start function, in another module, with `app.use(require("x")())`. `logAccess` reads each import form (`langjs/log_access.go:300`).
6. **Aliases in a function.** `run = os.system; run(c)` gives a record today only at module level; inside a handler the alias is lost. A reference held in a local name, a field or a parameter is the same reference.
7. **Unknown.** A module name that is not a literal, a reference that is reassigned, or two possible targets: no guess, today's result, and a stop record when a request value goes in.
8. **An unknown package** that receives a request value is the stop `unknown_package` of [04](../package-1-following-code/04-visible-stops.md). If [29](29-experiment-package-operations.md) passes, [15](15-record-operations.md) adds its Review records.

## 4. Cost and bounds

References are values and cost what values cost. Following a reference into code that today's walk does not enter happens in the second walk of [03](../package-1-following-code/03-work-budget.md). The superclass step: 8 levels. The existing backwards search stays for database packages until [15](15-record-operations.md) replaces it; its scan time is the base to beat. At most 0 to 8 more requests for a typical application.

## 5. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Command, file, outbound, code, deserialization, template, output, log and setting operations, each with every start form of the table and with an alias, a field, a re-export and a library object, in JavaScript, Python and PHP |
| AC-2 | Shadowed, reassigned and computed names keep today's result; a local alias in a handler gives the record |
| AC-3 | A local module with the name of a package is not the package |
| AC-4 | An invented HTTP client, logger and process library: a stop record names package and member path, in three languages |
| AC-5 | No record is lost apart from the named loss of [contract, section 9](../contract.md#9-exceptions-and-replaced-code) (records of a local module with a package's name), each listed. IDs of records with unchanged sinks are equal |
| AC-6 | The register loses the entries whose comparison by text goes away, or the pull request says why it stays |

AC-1 to AC-4 are package tests in the three languages; AC-5 is `recorddiff` on all saved applications; AC-6 is `TestSpecificEntries`.

## 6. Measurement

New judged records only, at most 60 requests, standard pass rule.

## 7. What stays specific, and why

The tables of functions that run a command, open a file or send a request. A function of the standard library is defined by the language. For packages the tables stay (decision 3 of [package 2](README.md#decisions-for-the-owner)). An unknown package is named in the report.

## 8. Out of scope

Monkey patching, dependency injection containers, names computed at run time.

## 9. Change log

- 2026-12-15 · Drafted. About 35 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
