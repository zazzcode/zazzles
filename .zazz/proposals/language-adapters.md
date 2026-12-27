# Language Adapters: small tables of syntax answers, one for each language and shared function

## Outcome

**Declined by the owner on 2026-12-27.** The trial proved too fragile. Keep the
[existing language packages and shared core](../architecture/README.md#language-adapters-and-the-shared-core)
as documented on [`stage` at `a292a47c1`](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/architecture/README.md#language-adapters-and-the-shared-core).
See [design principle 2](../standards/design-principles.md#2-one-rule-for-every-programming-language)
for the current rule.

The [original draft](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md)
of 2026-12-24 described `python-checks-proposal`. The [earlier module experiments](language-module-hybrid-architecture/research-findings.md#layout-and-behavior)
record what was compared and the limits of that evidence.
The requested decisions, terminology, file layout and
migration steps below are historical. None is an assignment or a prerequisite.

## Decision requested

1. **A Language Adapter is a small part, not a whole language.** It is the table of functions through which one language answers the syntax questions of one shared function.
2. **The shared function holds the algorithm and writes the record. The adapter only answers.** The first work that needs it is in [Python checks](python-checks.md).
3. **Adapters live as files `adapter_<name>.go` in today's language packages.** No new package and no moved folder.
4. **Four adapters exist already, without the name.** Name and test them first, then build the first new one with [call options](../specifications/report-shared-code-middleware/10-call-options.md).

## What it is

*Historical proposal. See the [owner decision](#outcome) before using this section.*

> A **Language Adapter** is a small table of functions and node names that tells one shared function how one language writes the forms that this function reads.

The shared function is in `scan/internal/parse` and knows no language. It asks, the adapter answers, and the shared function decides what is recorded.

**It is not** a language package, a framework reader or an analyzer. It finds no weakness, writes no record, leaves no record out, and names no framework or library.

### This pattern is in the code today

`parse` already has four such tables. Each language package fills them in:

| Table in `parse` | What the shared function does | JavaScript, TypeScript | Python | PHP |
|---|---|---|---|---|
| `GuardLang` (`guard_climb.go`) | Finds the conditions around a call | `langjs/guard_lang.go`, and a second version in `langjs/path_component.go` | `langpy/guard_lang.go` | None |
| `BindingForms` (`bindings.go`) | Finds where a name gets a value | `langjs/log_content.go` | `langpy/log_content.go` | None |
| `ReturnGrammar` (`operation_function.go`) | Says whether a function is the returned value | `langjs/operation_function.go` | `langpy/operation_function.go` | `langphp/operation_function.go` |
| `UnreadCallForms` (`unread_calls.go`) | Shows the code of a call that was not followed | `langjs/unread_calls.go` | `langpy/unread_calls.go` | None |

Three cells say "None". **Nothing in the code says whether PHP has no such form or whether nobody built it.** That is the gap this proposal closes.

`RegistrationFacts` (`registrations.go`) looks similar and is **not** an adapter. It answers questions about the project, such as who imports a file, and its JavaScript part changes rows and asks for the framework
(`langjs/registrations_readers.go`). It stays as it is.

The rest of the language-specific code has another shape. Each language has its own producer, with its own algorithm, and writes the record itself. Three facts, read in two languages each:

| Fact | JavaScript | PHP | What differs, for the same fact |
|---|---|---|---|
| Cookie flag set to false | `langjs/configuration.go`, `cookieSettings` | `langphp/configuration_cookies.go`, `sourceCookies`, `falseFlag` | JavaScript reads it here only inside `express-session` and `cookie-session`, and follows one constant. `next_practice_values.go` reads the same flags a second time, for Next.js. PHP follows every write to the variable and can say "false on some path". The configuration record is built twice: `recordConfiguration` and `emitConfig` |
| Fast digest of a password | `langjs/account.go`, `passwordHashCandidates` | `langphp/password_hash.go`, `account_plain.go` | JavaScript holds a list of digest names and of Sequelize and Mongoose setters. PHP reads Symfony hasher settings and SQL text. Both build `PasswordHashFacts` on their own |
| Change of a record that the request chooses | `langjs/authorization.go` (599 lines), `authorization_reads.go` | `langphp/authorization.go` (581), `authorization_guards.go` (629) | JavaScript lists Sequelize methods. PHP marks Doctrine values in its value flow. I read only the first 60 lines of each |

Python has none of the three. `families.go` lists `configuration`, `account` and `authorization` for JavaScript, TypeScript and PHP only.

My reading: the four tables stayed small and alike, and the producers drifted apart, because a producer with its own algorithm has nothing that holds it to the others.

### One meaning for each word

| Word | Meaning from now on | Today |
|---|---|---|
| **Shared engine** | Code that holds for every language: `parse`, `analysis`, `pipeline`, `analysispacks`, `judge`, `report` | The same |
| **Language package** | `langjs`, `langpy`, `langphp`: everything of one language. Its reader (files, names, value flow), its adapters, its connectors, its producers | The [architecture page](../architecture/README.md#3-parsing-and-language-adapters) calls the whole package "language adapter". That use ends |
| **Runner** | The function of a language package that `pipeline` calls (`RunWithRegistrations`, `Routes`) | The same |
| **Language Adapter** | One table of syntax answers, for one language and one shared function | New |
| **Connector** | Code that names one framework, library or driver. The [last step](../standards/general-detection.md#when-something-is-not-detected), with a reason | Also called "framework adapter". That use ends |
| **Producer** | Code that writes the record of one analyzer. The aim is one shared producer, which asks adapters | Mostly one file in each language |
| **Analyzer** | The capability for one weakness, in every language | The same |

## Where the border is

*Historical proposal. See the [owner decision](#outcome) before using this section.*

| In the shared engine, always | In an adapter, allowed | In an adapter, never |
|---|---|---|
| The fact type and its `Validate` | Node kinds and field names of the grammar | The name of a framework, library or driver |
| Which places are read, and the bound | How the language writes a form: keyword argument, decorator, attribute, array key | "Weak", "safe" or any other verdict |
| The record, its evidence roles and its gaps | Which literal is true, false or a number in this language | Leaving a place out because it looks safe |
| Names that a public standard defines, such as the cookie attribute `HttpOnly` | A small algorithm of its own to read one such form | Building a record, a gap text or an evidence kind |
| Question, policy, status, advice | A call into the language's reader: "which definition does this name mean?" | A limit on the status |

An adapter may hold an algorithm of its own, to read a form. It may not hold the algorithm of the fact.

### The test: is an adapter needed?

A pull request that adds an adapter, or one function to an adapter, shows four things. Without all four it is not added.

| # | Question | How it is shown |
|---:|---|---|
| 1 | Does the fact have one neutral definition and a shared function? | The type in `analysis`, the function in `parse`, in this pull request or before |
| 2 | Would a closed question to the model settle it, [as the standard prefers](../standards/scan-design.md#go-establishes-facts-the-model-judges)? | One sentence why not. The usual reason: Go must first find the place to ask about |
| 3 | Can the shared function get the answer from an adapter that exists? | The list of adapters, see below. Reuse comes first |
| 4 | Do two languages write it differently, and does the **language** define the form? | One small test program in each of two languages. Both fail without the new function. A form that only a library defines is a connector |

"Only when needed" stays true later by two tests: shared code uses every part of an adapter, and an adapter without a test program fails. Both are in [the rot table](#how-it-is-kept-from-rotting).

## The interface

**Plain functions in a struct, declared in `parse` beside the function that asks.** This is what the four tables do today. No interface type, no registration at start, no new package.

```go
// scan/internal/parse/call_arguments.go: the shared function and its adapter type
type CallArgumentForms struct {
	Calls     map[string]bool                                           // node kinds of a call
	Arguments func(call *sitter.Node) (args []CallArgument, whole bool) // as written; whole is false when a part is hidden
	Constant  func(value *sitter.Node) (text string, ok bool)           // "true", "false", a number, a string
}
type CallArgument struct { Name string; At, Value *sitter.Node } // Name is empty when only the position counts
func CallArguments(root *sitter.Node, forms CallArgumentForms, visit func(call *sitter.Node, args []CallArgument, whole bool))
```

The language package builds the struct and calls the shared function inside its own run, while its syntax trees are open. This is how `parse.ReadUnreadCalls` is called today. `pipeline` does not change: it knows runners, not adapters (`pipeline/pipeline.go`, `productionStages`).

### The three answers that are not a fact

| State | Meaning | How it is said | What the user sees |
|---|---|---|---|
| **Not read** | The form is there and the adapter cannot read this one | The function returns `ok` or `whole` false. The shared function writes the gap | A gap on the record. Never Protected, as [today](../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) |
| **No such form** | The language cannot write this | The list in the test, with a reason. A function field left `nil`, as `BindingForms.Declares` today | Nothing. There is nothing to miss |
| **No adapter yet** | Nobody built it | The list in the test | Nothing today, see decision 5 |

**The list is test data, not code of the scanner:** one small table in a test, with a row for each adapter type and a cell for each language. A cell says "built", "no such form, because …" or "not built".
When the parity table of [specification 02](../specifications/scan/detection-parity/package-1-following-code/02-parity-table.md) is built, the list moves into it, so that there is one list.

## Where they live

**Recommendation: layout A.**

```text
scan/internal/parse/<name>.go             the shared function and its adapter type
scan/internal/langjs/adapter_<name>.go    one file for each adapter of the language
scan/internal/langpy/adapter_<name>.go
scan/internal/langphp/adapter_<name>.go
scan/internal/analysis/<fact>.go          the fact type, as today
```

| Layout | With Go's import rules | For | Against |
|---|---|---|---|
| **A. Files in today's language packages** | No import changes | An adapter can ask the language's reader. Two of the four need that today: `UnreadCallForms.Definition` calls `calledDefinition`, `GuardLang.Exits` calls `qualified`. No move | The border is a file name and a test, not the compiler |
| B. A sub-package for each language, `langpy/adapters` | `langpy` must import it to hand the table to `parse`. So it cannot import `langpy`, and cannot see `pythonModule`, `pyText` or name resolution | The compiler keeps the border | The reader's types would first have to move to a third package. That is the big move. Only the other two fit |
| C. A package for each fact, with `js.go`, `py.go`, `php.go` | The same cycle, three times | Three languages side by side. Removing is deleting a folder | Breaks "code one language uses lives in that language's package" ([code structure](../standards/code-structure.md#1-package-layout)). A new package for every fact |

A gives "side by side" in another way: the same file name in three packages, and the list in the test.

**`langpy` imports `langjs`. It does not matter here.** It is one call, `langjs.AnalyzeInlineScripts` in `langpy/browser.go`: scripts inside Python templates are JavaScript. A runner calls another runner. No syntax helper is shared. `langphp` imports `langjs` only in a test. Two things follow. "Language packages never import each other" is not true today, so the rule for adapters is narrower and tested: an adapter file uses nothing of another language package. And what two languages share belongs in `parse`, never in `langjs`.

## How it is kept from rotting

| What goes wrong | The test that fails |
|---|---|
| **An adapter is missing** | `TestAdapterList`. Every exported type in `parse` whose name ends in `Forms` is an adapter type and needs a row. "Built" needs an `adapter_*.go` file of that package that fills the type. "No such form" needs a reason |
| **An adapter returns nothing** | The test programs. Each "built" cell has three: one with the form, which must give the answer; one without it; and one that hides a part, such as a spread, which must give "not read" where the adapter can say it, and never a wrong answer |
| **It names a framework** | `TestAdaptersSpeakGrammar`. Every string in an `adapter_*.go` file must be a node kind or a field name of that grammar; for JavaScript, of the JavaScript or the TypeScript grammar. Import paths are left out. The Tree-sitter binding can answer this (`Language.IdForNodeKind`, `FieldIdForName`). Names that the language itself defines, such as `process.exit`, stand in one short list in the test. The fixtures also use invented package names, [as the parity contract asks](../specifications/scan/detection-parity/contract.md#3-tests) |
| **It judges** | The same test reads the file with `go/ast`: no import of `analysispacks`, `judge` or `report`, and no `analysis.CandidateUse`, `Gap` or `Assessment` is built. Tests that read Go source exist (`internal/scanmeaning/owners_test.go`) |
| **It differs from the other languages** | `TestSameFactEveryLanguage`. The same small program in each language gives the same neutral answer, apart from file and position |
| **It is no longer needed** | `TestAdapterList` also asks that code in `parse` reads every field of an adapter type. An unused one fails |

The fixture rows belong in the parity table of [specification 02](../specifications/scan/detection-parity/package-1-following-code/02-parity-table.md), which is not built. Its register of framework names is the stronger check for names; `TestAdaptersSpeakGrammar` is the cheap one that can exist now.

**Removing an adapter.** When a general way gives the same records, [compared record by record](../standards/analyzers.md#merge-or-remove-an-analyzer), delete the shared function and its type. The compiler then fails in each language package until the adapter files are gone. Remove the row from the list. The fixtures stay, as tests of the general way.

## One worked example: an option of a call

Python has no setting facts today. [Specification 22](../specifications/scan/detection-parity/package-3-check-families/22-settings.md) defines the cookie flag by the cookie standard: a key named like `HttpOnly`, with a literal false, in a call. The same weakness:

```text
response.set_cookie("session", token, httponly=False)     Python: a keyword argument
res.cookie('session', token, { httpOnly: false })         JavaScript: a key of an object
setcookie('session', $token, ['httponly' => false]);      PHP: a key of an array
```

The shared producer, written once in `parse`: for each argument whose name is a cookie attribute, ignoring case, `_` and `-`, and whose constant is false, build one `ConfigurationFacts` and one record. When `whole`
is false, add a gap. The Python adapter, as a sketch that I did not compile:

```go
// langpy/adapter_call_arguments.go, the part that reads the arguments
for i := uint(0); i < args.NamedChildCount(); i++ {
	switch a := args.NamedChild(i); a.Kind() {
	case "keyword_argument": // httponly=False
		out = append(out, parse.CallArgument{Name: pyText(m, a.ChildByFieldName("name")), At: a, Value: a.ChildByFieldName("value")})
	case "dictionary_splat", "list_splat": // **options: something is hidden
		whole = false
	case "comment":
	default: // only the position counts
		out = append(out, parse.CallArgument{At: a, Value: a})
	}
}
```

The other two languages do the same with their own node kinds. Four forms are easy to lose there, so each of them is a required test program:

| Form | What must happen |
|---|---|
| A key in quotes: `{ 'httpOnly': false }`, `['httponly' => false]` | The name is the text without quotes |
| Hidden values: `{ ...opts }`, `[...$opts, 'secure' => true]` | `whole` is false. In the PHP grammar the spread stands *inside* an array element |
| An element without a key: `['a']` | No name, and no empty value |
| Options from a variable: `res.cookie('s', t, opts)` | The adapter asks the reader of its language for the definition. Without one, `whole` is false |

**A flag without a name.** PHP also allows flags by position, where only the function says which one is meant. `sourceCookies` reads this today for `session_set_cookie_params(…)` and for `setcookie(session_name(), …)`, and it
does not read any other `setcookie`. These forms may not be lost: `sourceCookies` stays for them.

**One adapter, two facts.** [10a](../specifications/report-shared-code-middleware/10-call-options.md#10a--what-go-collects) needs every argument of a call as written, with or without a name. That is why the type holds
all arguments and not only the named ones.

## How to get there

*Historical proposal. See the [owner decision](#outcome) before using this section.*

Each step is one small pull request and leaves `stage` working. `TestArchitectureBaseline` (`scan/cli`) shows that no record and no request changed.

| Step | What | Changes behavior? |
|---:|---|---|
| 1 | Words: the architecture page, the analyzer standard and code structure take the meanings above | No, documents |
| 2 | The four get their file names and one ending. `guard_lang.go` becomes `adapter_guards.go`, `GuardLang` becomes `GuardForms`, `ReturnGrammar` becomes `ReturnForms`. Tables inside larger files are cut out, such as `pyBindingForms` from `log_content.go` and `componentBindingLanguage` from `path_component.go` | No, moved and renamed code |
| 3 | `TestAdapterList` with the four rows, and the test programs with `TestSameFactEveryLanguage` for them. Somebody reads PHP and fills its three empty cells: "no such form" with a reason, or "not built" | No |
| 4 | `TestAdaptersSpeakGrammar`. It will find names in today's files: `flask.abort` and `fastapi.HTTPException` in `langpy/guard_lang.go` (`pythonExitCalls`). They move to a connector table that is handed in | No, if done right. The baseline decides |
| 5 | The first new adapter: `CallArgumentForms`, in three languages at once, with 10a | Yes, as 10a specifies: saved rows only |
| 6 | The first shared producer: cookie flags by specification 22. `cookieSettings` and the array form of `sourceCookies` are removed only when the records are equal, as [the contract already plans](../specifications/scan/detection-parity/contract.md#9-exceptions-and-replaced-code) | Yes, with its own paid check |

**What is not moved, and why.**

- **The per-language producers that work** (`account.go`, `authorization*.go`, `exposure.go`, `mass_assignment.go` and the like). Each becomes shared only when a specification of the parity plan replaces it. A move without that is risk for request bytes and no gain.
- **The reader of each language:** files, modules, value flow (`pythonFlow`, `phpFlow`, `moduleSet`). It is the language's engine, not an adapter.
- **`value_uses.go`** in each language (1,050 to 1,337 lines). There the language fills a shared shape in its own walk. It works and is tested. Turning it round is a rewrite.
- **Connectors.** They stay where they are and get counted by the register of specification 02.
- **`deployconf`.** Deployment files are no programming language. They are read by shared code that only `langphp` calls today, and [S11](../specifications/scan/detection-parity/standalone-fixes.md#s11-deployment-files-read-in-every-project) repairs that.
- **`RegistrationFacts`,** which is no adapter, as said above.

## What could go wrong

| Risk | Answer |
|---|---|
| Adapters become the list of forms that [we dropped before](../learnings/tried-and-dropped.md) | An adapter reads what the grammar defines, and a grammar is finite. A list of what a library does is a connector, and the test for names catches the common case. The [warning sign](../standards/tracing.md#how-far-to-trace) still applies: a third review with one more form stops the work |
| The border is only a test. An adapter can call a function of its package that knows a framework | True, and layout B would close it. Invented names in the fixtures are the second check. I think this is enough; it is not proven |
| A shared function bends to one language, with a field that only one language sets, such as `BindingForms.Declares` for Python | One such field is fine when it says how the language works. A second one in the same type shows that the languages do not share one question: split it |
| The interface uses Tree-sitter nodes. A language with another parser cannot answer | All three languages use Tree-sitter. Accepted |
| Two shapes stay: the shared function asks (four tables), or the language fills (`value_uses.go`) | New work uses the first. The second is not moved |
| Step 6 changes request bytes for JavaScript or PHP | The old producer stays until the comparison is equal |

**Rejected.** One Go interface with a method for each question: every language must implement all of it, and it grows with every fact. Registration at program start: hidden order, and the three states cannot be seen. Tree-sitter query files instead of Go: the code has no query today (`NewQuery` occurs nowhere in `scan/`), and two of the four adapters need the language's reader. Layouts B and C, above.

**Not checked.** The sketches are not compiled. Of about 380 files in the three language packages I read the tables, the producers named above, and the start of the two access files. Whether the three empty PHP cells mean "no such form". Whether every string in the four tables is a grammar word: I read only the two guard files. What moving the cookie producers does to request bytes. The cost in scan time. Draft pull request 616. No answer key and no detection guide was opened.

## Decisions for the owner

These were the original recommendations. See the [outcome](#outcome) above.

| # | Decision | Recommendation |
|---:|---|---|
| 1 | A Language Adapter is one small table for one language and one shared function. The packages are "language packages", and "framework adapter" becomes "connector" | Yes |
| 2 | The adapter never writes a record. The shared function does | Yes. It is the one rule that keeps the languages alike |
| 3 | Layout A: files `adapter_<name>.go` in today's packages, with the tests | Yes |
| 4 | Steps 1 to 4 before any new adapter | Yes. They are small, and they make the first new adapter start under the tests |
| 5 | Should a scan say which facts it did not read for a language that the project has? Today I found no such line | Yes, later, as its own change: it touches saved output and both readers |
