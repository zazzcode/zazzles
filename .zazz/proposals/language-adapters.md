# Language Adapters: small tables of syntax answers, one for each language and shared function

**Draft for the owner · 2026-12-24 · Code Scan.** Nothing here is approved or built. Every statement about the code was read on the branch `python-checks-proposal`; what is only an opinion says so.

## Decision requested

1. **A Language Adapter is a small part, not a whole language.** It is the table of functions through which one language answers the syntax questions of one shared function.
2. **The shared function holds the algorithm and writes the record. The adapter only answers.** The first work that needs it is in [Python checks](python-checks.md).
3. **Adapters live as files `adapter_<name>.go` in today's language packages.** No new package and no moved folder.
4. **Five adapters exist already, without the name.** Register them first, then build the first new one with [call options](../specifications/report-shared-code-middleware/10-call-options.md).

## What it is

> A **Language Adapter** is a small table of functions and node names that tells one shared function how one language writes the forms that this function reads.

The shared function is in `scan/internal/parse` and knows no language. It asks, the adapter answers, and the shared function decides what is recorded.

**It is not** a language package, a framework reader or an analyzer. It finds no weakness, writes no record, leaves no record out, and names no framework or library.

### This pattern is in the code today

`parse` already has five such tables. Each language package fills them in:

| Table in `parse` | What the shared function does | JavaScript, TypeScript | Python | PHP |
|---|---|---|---|---|
| `GuardLang` (`guard_climb.go`) | Finds the conditions around a call | `langjs/guard_lang.go` | `langpy/guard_lang.go` | None |
| `BindingForms` (`bindings.go`) | Finds where a name gets a value | `langjs/log_content.go` | `langpy/log_content.go` | None |
| `ReturnGrammar` (`operation_function.go`) | Says whether a function is the returned value | `langjs/operation_function.go` | `langpy/operation_function.go` | `langphp/operation_function.go` |
| `UnreadCallForms` (`unread_calls.go`) | Shows the code of a call that was not followed | `langjs/unread_calls.go` | `langpy/unread_calls.go` | None |
| `RegistrationFacts` (`registrations.go`) | Collects the lines that hand a function over | `langjs/registrations.go` | `langpy/registrations.go` | `langphp/registrations.go` |

Three cells say "None". **Nothing in the code says whether PHP has no such form or whether nobody built it.** That is the gap this proposal closes.

The rest of the language-specific code has another shape. Each language has its own producer, with its own algorithm, and writes the record itself. Three facts, read in two languages each:

| Fact | JavaScript | PHP | What differs, for the same fact |
|---|---|---|---|
| Cookie flag set to false | `langjs/configuration.go`, `cookieSettings` | `langphp/configuration_cookies.go`, `sourceCookies`, `falseFlag` | JavaScript reads it here only inside `express-session` and `cookie-session`, and follows one constant. `next_practice_values.go` reads the same flags a second time, for Next.js. PHP follows every write to the variable and can say "false on some path". The configuration record is built twice: `recordConfiguration` and `emitConfig` |
| Fast digest of a password | `langjs/account.go`, `passwordHashCandidates` | `langphp/password_hash.go`, `account_plain.go` | JavaScript holds a list of digest names and of Sequelize and Mongoose setters. PHP reads Symfony hasher settings and SQL text. Both build `PasswordHashFacts` on their own |
| Change of a record that the request chooses | `langjs/authorization.go` (599 lines), `authorization_reads.go` | `langphp/authorization.go` (581), `authorization_guards.go` (629) | JavaScript lists Sequelize methods. PHP marks Doctrine values in its value flow. I read only the first 60 lines of each |

Python has none of the three. `families.go` lists `configuration`, `account` and `authorization` for JavaScript, TypeScript and PHP only.

My reading: the five tables stayed small and alike, and the producers drifted apart, because a producer with its own algorithm has nothing that holds it to the others.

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
| 3 | Can the shared function get the answer from an adapter that exists? | The table of adapters, see below. Reuse comes first |
| 4 | Does the answer differ between two grammars, for a form that the **language** defines? | Two fixture rows, in two languages, that fail without the new function. A form that only a library defines is a connector |

"Only when needed" stays true later by two tests: every function of an adapter is called by shared code, and an adapter with no fixture row fails. Both are in [the rot table](#how-it-is-kept-from-rotting).

## The interface

**Plain functions in a struct, declared in `parse` beside the function that asks.** This is what the five tables do today. No interface type, no registration at start, no new package.

```go
// scan/internal/parse/call_options.go: the shared function and its adapter type
type CallOptionForms struct {
	Calls    map[string]bool                                        // node kinds of a call
	Options  func(call *sitter.Node) (opts []CallOption, whole bool) // named options, as written
	Constant func(value *sitter.Node) (text string, ok bool)         // "true", "false", a number, a string
}
type CallOption struct { Name string; At, Value *sitter.Node }
func CallOptions(root *sitter.Node, forms CallOptionForms, visit func(call *sitter.Node, opts []CallOption, whole bool))
```

The language package builds the struct and calls the shared function inside its own run, while its syntax trees are open. This is how `parse.ReadUnreadCalls` is called today. `pipeline` does not change: it knows runners, not adapters (`pipeline/pipeline.go`, `productionStages`).

### The three answers that are not a fact

| State | Meaning | How it is said | What the user sees |
|---|---|---|---|
| **Not read** | The form is there and the adapter cannot read this one | The function returns `ok` or `whole` false. The shared function writes the gap | A gap on the record. Never Protected, as [today](../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) |
| **No such form** | The language cannot write this | The table of adapters, with a reason. A function field left `nil`, as `BindingForms.Declares` today | A row "does not exist" in the fixtures and in the generated page |
| **No adapter yet** | Nobody built it | The table of adapters. It is the zero value, so a new language starts here | The generated coverage page. See decision 5 for the scan itself |

The table of adapters is one new file, about 40 lines:

```go
// scan/internal/parse/adapters.go
type AdapterState int
const (
	NotBuilt   AdapterState = iota // nobody wrote it
	NoSuchForm                     // the language has no such form; Reason says why
	Built
)
type AdapterCell struct { State AdapterState; Reason string }
type AdapterRow struct {
	Forms                   string // the adapter type of this package: "GuardLang", "CallOptionForms"
	JavaScript, Python, PHP AdapterCell
}
var Adapters = []AdapterRow{ /* one row for each adapter type */ }
```

Nothing reads this table during a scan. Tests and the generated page read it.

## Where they live

**Recommendation: layout A.**

```text
scan/internal/parse/<name>.go             the shared function and its adapter type
scan/internal/parse/adapters.go           the table: adapter × language
scan/internal/langjs/adapter_<name>.go    one file for each adapter of the language
scan/internal/langpy/adapter_<name>.go
scan/internal/langphp/adapter_<name>.go
scan/internal/analysis/<fact>.go          the fact type, as today
```

| Layout | With Go's import rules | For | Against |
|---|---|---|---|
| **A. Files in today's language packages** | No import changes | An adapter can ask the language's reader. Two of the five need that today: `UnreadCallForms.Definition` calls `calledDefinition`, `GuardLang.Exits` calls `qualified`. No move | The border is a file name and a test, not the compiler |
| B. A sub-package for each language, `langpy/adapters` | `langpy` must import it to hand the table to `parse`. So it cannot import `langpy`, and cannot see `pythonModule`, `pyText` or name resolution | The compiler keeps the border | The reader's types would first have to move to a third package. That is the big move. Only pure tables fit, 2 of the 5 |
| C. A package for each fact, with `js.go`, `py.go`, `php.go` | The same cycle, three times | Three languages side by side. Removing is deleting a folder | Breaks "code one language uses lives in that language's package" ([code structure](../standards/code-structure.md#1-package-layout)). A new package for every fact |

A gives "side by side" in another way: the same file name in three packages, and the table.

**`langpy` imports `langjs`. It does not matter here.** It is one call, `langjs.AnalyzeInlineScripts` in `langpy/browser.go`: scripts inside Python templates are JavaScript. A runner calls another runner. No syntax helper is shared. `langphp` imports `langjs` only in a test. Two things follow. "Language packages never import each other" is not true today, so the rule for adapters is narrower and tested: an adapter file uses nothing of another language package. And what two languages share belongs in `parse`, never in `langjs`.

## How it is kept from rotting

| What goes wrong | The test that fails |
|---|---|
| **An adapter is missing** | `TestAdapterTable`. For each row and language: `Built` needs a function in `adapter_*.go` of that package that returns the type. `NoSuchForm` needs a reason. A type in `parse` whose name is in no row fails |
| **An adapter returns nothing** | The fixture table. Each `Built` cell has a weak, a safe and an unclear program. The weak one must give the fact. One program has a form that hides something (a spread): it must give a gap, not silence |
| **It names a framework** | `TestAdaptersSpeakGrammar`. Every string in an `adapter_*.go` file must be a node kind or a field name of that grammar. The Tree-sitter binding can answer this (`Language.IdForNodeKind`, `FieldIdForName`). Names that the language itself defines, such as `process.exit`, stand in one short list in the test. The fixtures also use invented package names, [as the parity contract asks](../specifications/scan/detection-parity/contract.md#3-tests) |
| **It judges** | The same test reads the file with `go/ast`: no import of `analysispacks`, `judge` or `report`, and no `analysis.CandidateUse`, `Gap` or `Assessment` is built. Tests that read Go source exist (`internal/scanmeaning/owners_test.go`) |
| **It differs from the other languages** | `TestSameFactEveryLanguage`. The same small program in each language gives the same neutral answer, apart from file and position |
| **It is no longer needed** | Every field of an adapter type must be read in `parse`. An unused one fails |

The fixture rows belong in the parity table of [specification 02](../specifications/scan/detection-parity/package-1-following-code/02-parity-table.md), which is not built. Its register of framework names is the stronger check for names; `TestAdaptersSpeakGrammar` is the cheap one that can exist now.

**Removing an adapter.** When a general way gives the same records, [compared record by record](../standards/analyzers.md#merge-or-remove-an-analyzer), delete the shared function and its type. The compiler then fails in each language package until the adapter files are gone. Remove the row from the table. The fixtures stay, as tests of the general way.

## One worked example: an option of a call

Python has no setting facts today. [Specification 22](../specifications/scan/detection-parity/package-3-check-families/22-settings.md) defines the cookie flag by the cookie standard: a key named like `HttpOnly`, with a literal false, in a call. The same weakness:

```text
response.set_cookie("session", token, httponly=False)     Python: a keyword argument
res.cookie('session', token, { httpOnly: false })         JavaScript: a key of an object
setcookie('session', $token, ['httponly' => false]);      PHP: a key of an array
```

The shared producer, written once in `parse`: for each option whose name is a cookie attribute, ignoring case, `_` and `-`, and whose constant is false, build one `ConfigurationFacts` and one record. When `whole` is false, add a gap. The three adapters, as a sketch that I did not compile:

```go
// langpy/adapter_call_options.go
func pyCallOptionForms(m *pythonModule) parse.CallOptionForms {
	return parse.CallOptionForms{
		Calls: map[string]bool{"call": true},
		Options: func(call *sitter.Node) (opts []parse.CallOption, whole bool) {
			whole = true
			args := call.ChildByFieldName("arguments")
			for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
				switch a := args.NamedChild(i); a.Kind() {
				case "keyword_argument":
					opts = append(opts, parse.CallOption{Name: pyText(m, a.ChildByFieldName("name")), At: a, Value: a.ChildByFieldName("value")})
				case "dictionary_splat": // **options: something is hidden
					whole = false
				}
			}
			return opts, whole
		},
		Constant: func(v *sitter.Node) (string, bool) { return v.Kind(), v.Kind() == "true" || v.Kind() == "false" },
	}
}
```
```go
// langjs/adapter_call_options.go, in Options: each pair of each object argument
case "pair":
	opts = append(opts, parse.CallOption{Name: a.ChildByFieldName("key").Utf8Text(m.src), At: a, Value: a.ChildByFieldName("value")})
case "spread_element":
	whole = false

// langphp/adapter_call_options.go, in Options: named arguments, and the elements of an array argument
case "argument": // PHP 8, name: value. The value is the child after the name
	if name := a.ChildByFieldName("name"); name != nil { opts = append(opts, parse.CallOption{Name: phpText(m, name), At: a, Value: a.NamedChild(1)}) }
case "array_element_initializer": // 'key' => value
	opts = append(opts, parse.CallOption{Name: phpText(m, a.NamedChild(0)), At: a, Value: a.NamedChild(1)})
case "variadic_unpacking":
	whole = false
```

The node kinds and fields are those of the grammar versions in `go.mod`. I checked them in the grammars' `node-types.json`. The same adapter serves [10a](../specifications/report-shared-code-middleware/10-call-options.md#10a--what-go-collects), which needs the call and its arguments as written. One adapter, two facts.

**What this does not read: a flag without a name.** PHP also allows `setcookie('s', $t, 0, '/', '', false, false)`, where only the position says which flag is false. `configuration_cookies.go` reads that
today by the position in `setcookie`, a function of the language itself. So `sourceCookies` stays for this form, or the adapter gives such arguments their names. Step 6 decides, and may not lose the form.

## How to get there

Each step is one small pull request and leaves `stage` working. `TestArchitectureBaseline` (`scan/cli`) shows that no record and no request changed.

| Step | What | Changes behavior? |
|---:|---|---|
| 1 | Words: the architecture page, the analyzer standard and code structure take the meanings above | No, documents |
| 2 | `parse/adapters.go` with the five rows of today, and `TestAdapterTable`. Somebody reads PHP and fills its three empty cells with `NoSuchForm` and a reason, or `NotBuilt` | No |
| 3 | The five get their file names. `guard_lang.go` becomes `adapter_guards.go`. Tables inside larger files are cut out: `pyBindingForms` from `log_content.go`, `pyReturnGrammar` from `operation_function.go`, and so on | No, moved code |
| 4 | `TestAdaptersSpeakGrammar`. It will find names in today's files: `flask.abort` and `fastapi.HTTPException` in `langpy/guard_lang.go` (`pythonExitCalls`). They move to a connector table that is handed in | No, if done right. The baseline decides |
| 5 | The first new adapter: `CallOptionForms`, in three languages at once, with 10a | Yes, as 10a specifies: saved rows only |
| 6 | The first shared producer: cookie flags by specification 22. `cookieSettings` and `sourceCookies` are removed only when the records are equal, as [the contract already plans](../specifications/scan/detection-parity/contract.md#9-exceptions-and-replaced-code) | Yes, with its own paid check |

**What is not moved, and why.**

- **The per-language producers that work** (`account.go`, `authorization*.go`, `exposure.go`, `mass_assignment.go` and the like). Each becomes shared only when a specification of the parity plan replaces it. A move without that is risk for request bytes and no gain.
- **The reader of each language:** files, modules, value flow (`pythonFlow`, `phpFlow`, `moduleSet`). It is the language's engine, not an adapter.
- **`value_uses.go`** in each language (1,050 to 1,337 lines). There the language fills a shared shape in its own walk. It works and is tested. Turning it round is a rewrite.
- **Connectors.** They stay where they are and get counted by the register of specification 02.
- **`deployconf`.** Deployment files are no programming language. They are read by shared code that only `langphp` calls today, and [S11](../specifications/scan/detection-parity/standalone-fixes.md#s11-deployment-files-read-in-every-project) repairs that.
- **The type names** `GuardLang`, `ReturnGrammar`, `RegistrationFacts`. New ones end in `Forms`. Renaming the old ones touches many lines for nothing.

## What could go wrong

| Risk | Answer |
|---|---|
| Adapters become the list of forms that [we dropped before](../learnings/tried-and-dropped.md) | An adapter reads what the grammar defines, and a grammar is finite. A list of what a library does is a connector, and the test for names catches the common case. The [warning sign](../standards/tracing.md#how-far-to-trace) still applies: a third review with one more form stops the work |
| The border is only a test. An adapter can call a function of its package that knows a framework | True, and layout B would close it. Invented names in the fixtures are the second check. I think this is enough; it is not proven |
| A shared function bends to one language. `RegistrationFacts.MarksWrapUpward` is such a field today: only Python sets it | Allowed when it says how the language works. A second field of this kind in one type is the sign that the fact has no single definition |
| The interface uses Tree-sitter nodes. A language with another parser cannot answer | All three languages use Tree-sitter. Accepted |
| Two shapes stay: the shared function asks (five tables), or the language fills (`value_uses.go`) | New work uses the first. The second is not moved |
| Step 6 changes request bytes for JavaScript or PHP | The old producer stays until the comparison is equal |

**Rejected.** One Go interface with a method for each question: every language must implement all of it, and it grows with every fact. Registration at program start: hidden order, and the three states cannot be seen. Tree-sitter query files instead of Go: the code has no query today (`NewQuery` occurs nowhere in `scan/`), and two of five adapters need the language's reader. Layouts B and C, above.

**Not checked.** The sketches are not compiled. Of about 380 files in the three language packages I read the five tables, the producers named above, and the start of the two access files. Whether the three empty PHP cells mean "no such form". Whether every string in today's five tables is a grammar word: I read only the two guard files. What moving the cookie producers does to request bytes. The cost in scan time. Draft pull request 616. No answer key and no detection guide was opened.

## Decisions for the owner

| # | Decision | Recommendation |
|---:|---|---|
| 1 | A Language Adapter is one small table for one language and one shared function. The packages are "language packages", and "framework adapter" becomes "connector" | Yes |
| 2 | The adapter never writes a record. The shared function does | Yes. It is the one rule that keeps the languages alike |
| 3 | Layout A: files `adapter_<name>.go` in today's packages, with the table and the tests | Yes |
| 4 | Steps 1 to 4 before any new adapter | Yes. They are small, and they make the first new adapter start under the tests |
| 5 | Should a scan say which facts it did not read for a language that the project has? Today I found no such line | Yes, later, as its own change: it touches saved output and both readers |
