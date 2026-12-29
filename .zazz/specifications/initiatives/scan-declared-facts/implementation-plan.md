# Declared facts · Implementation plan

**A plan · 2026-12-28 · Code Scan.** This is the second plan of the initiative
[Declared facts](index.md). It replaces the first one, which is in git at commit `e5306342e`.
Contract 20, [the first slice](#the-first-slice-the-command-calls-of-python), is built and not merged; nothing
else here is built. A plan gives no permission to implement: the owner approves the plan and
each specification first.

**Why the first plan was replaced.** Every deliverable of the first plan did two things at once:
it moved names into a table, and it changed when a name counts. The second part is why each
review found records that move, why the builtin proof for PHP failed two reviews, and why the
design needed lock-file readers, a hand-kept list of 462 known exceptions, new saved fields and
rewritten standards before the first name had left a reader. The owner agreed on 2026-12-28 to
separate the two, and said: "I'm not worried about the cost of replanning... that is way cheaper
than the cost of implementing the wrong functionality."

**How this plan stands to the launch of version 1.0.0.** The owner, 2026-12-28: "we are trying to
get ready for v 1.0.0 launch in a few days so want the scan to be awesome... and we can improve
more over time", and on the order: "do cheap items first but we will do all, we have a couple of
days and this will run over night". So nothing in this plan waits for the launch. Track 1 is
worked on over the next days, overnight runs included, although it changes no finding by design.
[The order of work](#the-order-of-work) is in "Pull requests". The larger lever for the launch,
the records that were never sent to the model, runs beside this plan in its own worktree,
`scan-issues-350-429`.

Every existing file, function, table and test that this plan names was read in this checkout on
2026-12-28, on the branch `scan-declared-facts-plan`. Every name that the plan proposes is marked
**new**. [Not verified](#not-verified) lists what was not checked.

## Contents

- [Why we need this](#why-we-need-this)
- [The approach: centralize first, tighten second](#the-approach-centralize-first-tighten-second)
- [Shared design](#shared-design)
- [The first slice: the command calls of Python](#the-first-slice-the-command-calls-of-python)
- [Track 1 · The roadmap](#track-1--the-roadmap)
- [Track 2 · One change of behavior at a time](#track-2--one-change-of-behavior-at-a-time)
- [The existing contracts](#the-existing-contracts)
- [Deferred](#deferred)
- [The standards](#the-standards)
- [Findings metrics](#findings-metrics)
- [Centralization](#centralization)
- [S12 · Sample excerpts as regression fixtures](#s12--sample-excerpts-as-regression-fixtures)
- [Decisions for the owner](#decisions-for-the-owner)
- [Specifications to write](#specifications-to-write)
- [Pull requests](#pull-requests)
- [User documentation](#user-documentation)
- [Verification and review](#verification-and-review)
- [The five questions](#the-five-questions)
- [Language-specific conditionals in shared code](#language-specific-conditionals-in-shared-code)
- [Risks, and who sees each failure](#risks-and-who-sees-each-failure)
- [Scope and next decisions](#scope-and-next-decisions)
- [Appendix: the decisions of the first plan](#appendix-the-decisions-of-the-first-plan)

## Why we need this

### The goals, in the owner's words

All quotes are the owner's, of 2026-12-28, with the spelling corrected.

| # | Goal | The owner's words | Measure |
| ---: | --- | --- | --- |
| 1 | **Centralize the names** | "I also do not want any library or function names hard coded — this is what we built this [for]". "The idea was to centralize 'names' for functions and libraries in the Go data structure instead of scattered through the code." "And we would have a file (Go data structure) for each language" | Names quoted in reader code, for each reader, at the base and after each pull request ([centralization](#centralization)) |
| 2 | **Decide more records, and decide them right** | "We need less 'review' and more vulnerable or protected." "The goal of this work is to improve our scan findings metrics"; "we have to demonstrate this new feature improves finding quality" | [The decided share](#the-headline-number-the-decided-share): the records that end as a finding or as Protected, against the records in Review, with each decided record checked as right |
| 3 | **Know the library, so that the model is asked the right thing** | "Language specific library and function detection so these items will be identified and as needed sent to the judge" | Records that a row creates or changes, and what the model answers for them, at a judged checkpoint |
| 4 | **Stay general** | "Our goal is to be better than commercial scanners and also be as general as possible so we do not need explicit support for frameworks, drivers, etc by leveraging the capability of the decision model." | A row is never needed to find a weakness. [The trial](#the-trial) compares a row with the model reading the source |
| 5 | **Stay fast and simple** | "I also need the scan to be performant and will this design make it fragile or too much indirection?" | A lookup is one map read with no allocation. Scan time on a sample before and after. One level of indirection for the author of a reader ([the lookup](#the-lookup-and-its-cost)) |

### The accuracy pattern

The lead gave the owner this example: "DOMPurify through isomorphic-dompurify on vuln-nextjs: two
safe-control pages sit in Review today because the call is unresolved. A checked row could clear
them." The owner answered: **"this is exactly what I mean by increasing accuracy"**. On three more
candidates of the same sort the owner said: "these kinds of accuracy improvements are also great".

So the pattern that goal 2 names is this. A library or builtin call that the scanner cannot
resolve leaves a safe record in Review, or leaves a weak one without the right record. A checked
row for that call, bound to the package that the project really imports, lets the record be
decided correctly. A wrong Protected or a wrong Confirmed is worse than a record in Review, so
"decided" always means "decided and right".

These words define the accuracy goal. For the two DOMPurify records themselves the mechanism is
not yet shown: [the review of this plan found](#t2-1--the-demonstration-dompurify) that they are
in Review because of the model's answer, and no trial has yet shown that a checked row changes
it.

### One example, as the code is today

`scan/internal/langpy/command.go` holds the command calls of Python in a table of its own:

```go
var pythonCommandOps = map[string]struct {
	contract string
	shell    bool // always a shell command string (os.*)
	keyword  string
}{
	"os.system":      {analysispacks.PythonOSContract, true, "command"},
	"subprocess.run": {analysispacks.PythonSubprocessID, false, "args"},
	// 26 more
}
```

A second table of that file, tables in `path.go`, `http_clients.go` and `code_redirect.go`, and
`switch` arms in many functions hold more names. A person who wants to know which functions of
Python the scanner knows must read the whole package. Nothing stops the next change from adding
one more quoted name in one more file. Nobody recorded which of the names were ever checked
against the real library.

| Today | After the change | Who benefits |
| --- | --- | --- |
| Names of libraries, frameworks and builtins stand at 983 places in four readers and the shared core | One Go file for each language holds them. A reader asks the table where it compared strings | A person who adds or reviews support for a library |
| A name that was moved can be quoted in a reader again, and every check passes | A test fails when one literal of a reader holds the whole name, and its message names the rows files. A pattern, a prefix or a name in parts still passes | The owner and the reviewer |
| Nobody knows which names were checked | Each row says `unverified` or `checked`. The unverified rows are the list of what still rests on a spelling | The owner and every reviewer |
| A library call that the scanner cannot vouch for leaves a safe record in Review | A checked row states what the call does, to the model and to the policy. Whether that decides the record is [tried first](#t2-1--the-demonstration-dompurify) | A person who reads a report |

**If we leave it.** Each review of a reader finds one more name that decides by its spelling, and
each new library adds reader code. The Review pile stays where one row could decide a record.

## The approach: centralize first, tighten second

| | Track 1 · Centralize | Track 2 · Tighten |
| --- | --- | --- |
| What a pull request does | Moves existing name lists and `switch` arms, as they are, into the rows file of their language. The reader asks the table | Changes when one group of names counts: a binding by origin, a row checked against the real library, a repair of a wrong credit |
| Behavior | **None changes.** Scan output is byte-identical | One small change, chosen by the baseline |
| Acceptance | Mechanical: the output is equal, and the count of names in reader code falls | A table of the records that moved, under the [pass rule of contract 09](09-findings-baseline.md#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed) |
| Paid scans | None. An equal offline output cannot change a request | Judged scans of the samples on which a record moved |
| Owner decisions it needs | Those on the form, which are [answered](#answered) | The rule on crediting is answered. Versions and wording are asked when an item starts |

**Why this is the simpler order.** In track 1 a reviewer checks one thing: nothing moved. A row
needs only what the reader already holds, so no lock-file reader, no saved field and no rewritten
standard comes first. The hand-kept list of known exceptions is not needed at all: a name that
was moved and not yet checked is a row with the status `unverified`, and that is data which a
test counts. In track 2 each change stands alone, with its own records, and can be judged, kept
or reverted alone.

**The honest expectation for findings.** Track 1 moves no record, by design. Every gain of goal 2
comes from track 2, and [it is at most tens of records, not hundreds](#the-scale-said-plainly).

## Shared design

The design detail of the first plan stays in the
[proposal's implementation plan](../../../proposals/unread-code-facts-implementation.md). It is a
reference for track 2. Track 1 uses only what this section gives.

### How the readers match names today

Read in the code, to find the smallest row that serves them.

| Form of the match | Example | Where |
| --- | --- | --- |
| A qualified name, after the reader resolved the imports | `pythonCommandOps[q]` with `q == "subprocess.run"` | `langpy/command.go` |
| A member of a module or package that the reader resolved | `childProcessModule(path)` and `nodeCommandOps["exec"]`; `jsTemplateEngines[imp.module]` | `langjs/command_node.go`, `code_redirect.go` |
| A method of a receiver whose class the reader resolved | `jsIndependentResults["builtin:Date"]["now"]`; the receiver class of a Java binding | `langjs/call_effects.go`, `langjava/template.go` |
| A bare name of the language | `phpCommandOps["system"]`, then `f.builtin(qname)` | `langphp/calls.go` |
| The last member name, with no proof of the receiver | `mongooseReads["findById"]`, `sqlSinkMethods["query"]` | `langjs/authorization_reads.go`, `account.go` |
| A pattern, or a part of the spelling | `^(requests\|httpx)\.\w+$`; `strings.CutPrefix(q, "os.exec")` | `langpy/dangerous_calls.go`, `command.go` |

Beside a name a reader holds a contract constant of `analysispacks`, a parameter name, a saved
word, a role or a flag.

### The row and the table

All of it is in `scan/internal/analysispacks`, which every reader imports already. Both type
names are **new**.

**The code below is the sketch of this plan.** Contract 20 built it with
[a simpler type](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup): the fields of
`Table` are not exported, `declare` takes the language, the tag and the rows, `TableInfo` and
`DeclaredTables` are exported for the names test, the row type is `PythonCommandCall`, and there is
no `Checked` until a slice brings a checked row. The contract holds where the two differ.

```go
// declared_facts.go (new): shared by every language
type Tag string

type Table[T any] struct {
	Language string            // analysis.Group…
	Tag      Tag               // the category: a weakness family of the scanner, such as Command
	Rows     map[string]T      // the name as the reader matches it → what the reader held beside it
	Checked  map[string]string // name → where its check is recorded; a name that is absent is unverified
}

func (t *Table[T]) Get(name string) (T, bool) // one map read
func (t *Table[T]) Names() []string           // sorted, made once

// what the package list holds: no T, so tables of every row type fit in one slice
type tableInfo struct {
	Language string
	Tag      Tag
	Names    []string          // sorted
	Checked  map[string]string
}

var tables []tableInfo

func declare[T any](t Table[T]) *Table[T] // appends a tableInfo, returns &t

// declared_facts_python.go (new): every table of Python
var PythonCommandCalls = declare(Table[CommandCall]{Language: analysis.GroupPython, Tag: Command,
	Rows: map[string]CommandCall{
		"os.system": {Contract: PythonOSContract, Shell: true, Param: "command"},
		// …
	}})
```

- **A row is a name and what the reader held beside it.** `T` is the type of that data: the
  struct that the reader's own table had, made a named type. No field is added that no reader
  reads.
- **The status is derived.** A name without an entry in `Checked` is `unverified`: moved as it
  was. Track 1 writes no entry. So the zero value is the honest one, and a row can only become
  `checked` by a line that names its check.
- **A duplicate name does not compile,** because `Rows` is a map literal.
- **`declare` registers the table** in one package list, so that the count, the test and a later
  page see every table. The list holds a `tableInfo` without the row type: the names, the tag
  and the status are all that the count needs. A reader never goes through that list.
- **The rows files are the owner's layout:** `declared_facts_php.go`,
  `declared_facts_javascript.go` for JavaScript and TypeScript, `declared_facts_python.go`,
  `declared_facts_java.go`, beside the shared `declared_facts.go`. The JavaScript file is not called
  `_js.go`, because Go compiles a file of that name only for a browser. The owner's decision of one
  rows file for each language stands. A file is made with the first table of its language.
- **What the second move adds.** A member of a resolved module needs a key of two parts, the
  module and the member. That is one more method, `GetIn(in, name)` with a struct key, still one
  map read. It is built with the first table that needs it, not before
  ([elegant before complex](../../../standards/design-principles.md#3-elegant-before-complex)).

### The tags: one table for each category

The owner asked on 2026-12-28 whether the rows are "grouped by function or category", with the
example "`systemaccess`: `subprocess.run`, `os.system`, `os.popen`". The answer, which the owner
accepted: **yes, by category. Each language file has one table for each category, and a category
is named after a weakness family that the scanner already has:** `command`, `sql`, `path`,
`ssrf` and so on. No new word is made where a family has one.

The example of the first slice: `declared_facts_python.go` holds the table `PythonCommandCalls`
of the category `command`, with `subprocess.run`, `os.system`, `os.popen` and 25 more. A person
who asks "which process calls of Python does the scanner know?" reads that one table.

- **The tag of a table is its category.** A test fails for a table whose tag is no family of the
  scanner. It asks `FamilyForName`, so no second list of categories is kept.
- **What a row states** follows from the row type of its table: `CommandCall` states an
  operation of the family. Where a family later has names of a second sort, such as what
  protects against it, they are a second table of the same category with its own row type. The
  proposal's [ten kinds](../../../proposals/unread-code-facts-implementation.md#the-ten-kinds)
  name those sorts, and a table says which kind its rows are when the meaning is exactly that
  kind's.
- **A name that belongs to no family** gets a category of its own, with one sentence of meaning,
  shared across languages where the meaning is the same. The pull request that adds it shows the
  sentence to the owner. `jsIndependentResults`, "this call reads no request source of its own",
  is such a case. So are framework names: an entry, an input, an access rule, a data model, a
  setting. Each is decided when its first table moves.

### The lookup and its cost

- **Compiled in, indexed once.** The rows are Go literals in the binary. A map literal is built
  when the package loads. `Names` sorts on each call and is for building an index once.
- **One map read, no allocation.** `Get` is `t.rows[name]`. The first slice proves it with
  `testing.AllocsPerRun` in a test, so that an allocation fails the build, and adds
  `BenchmarkDeclaredLookup` (**new**).
- **Scan time.** No tool records the scan time of a sample today: `BenchmarkPipelineMixed` in
  `scan/internal/pipeline` runs one fixture, and neither `scan/cli` nor the pipeline measures a
  run. The first slice records the wall time of the offline scan of the largest Python sample
  and of Juice Shop, five runs each, before and after, and `BenchmarkPipelineMixed` before and
  after. A median that is more than 2% slower is looked into before the pull request is ready.
  That is a threshold for a look, not a hard limit, and the owner can set another.
- **One level of indirection.** The author of a reader writes
  `analysispacks.PythonCommandCalls.Get(q)` where the code said `pythonCommandOps[q]`. Go to
  definition lands on the rows. A lookup goes through no interface and no registry, there is no
  lookup by a kind at run time, and no second table to keep in step.

### Enforcement by a test, not by a list

`TestReaderNames` (**new**) is the ratchet. It runs with `go test` and in CI. The first review of
this plan showed that a collection by the place of a literal gives false alarms and is easy to
evade, so the collection is the wide one of
[C3 in contract 09](09-findings-baseline.md#d-12--the-centralization-metric).

**What it collects.** Every string literal in the Go files of `langjs`, `langpy`, `langphp`,
`langjava` and `parse` that are no test, wherever it stands: a `case`, a map key, a call
argument such as `f.builtin("mysqli_real_escape_string")`, a constant, a struct field. A literal
that is a list of words, as in `strings.Fields("eval exec …")`, counts once for each word. Left
out are the words of the tracked list that 09 makes: node kinds and field names of the grammars,
and the scanner's own kinds, gap codes and evidence words.

**As built by contract 20,** the test fails when one string literal of any reader holds the whole
name of a row, and when a reader names a table of another language. It does not see a name in a
pattern such as `^subprocess\.(run|call)$`, a prefix, a name in parts, a name joined to another word
by a slash or a hyphen, or a table used through an import of `analysispacks` under another name. There is no generated file: how many words each reader quotes is printed and
fails nothing, so a library name that is no row yet can still be added to a reader. The contract
gives [the reasons](20-python-command-calls.md#d-6--the-names-test), and the owner decides at the
merge and after the launch whether the count becomes a gate. The rest of this section describes
the wider test that the plan proposed.

**The unit** is one occurrence: a package, a file, the enclosing top-level function or
declaration, and the literal. Line numbers are not part of it.

| Rule | How |
| --- | --- |
| No new quoted name in a reader | The occurrences are compared with a generated file. An occurrence that is not in the file fails. The message names the rows file |
| A moved name does not come back | An occurrence of a row's name in the package of its language fails, unless the tracked table of exceptions has it |
| A reader asks only its own language | No language package names a table of another language |
| The rows are counted | `TestDeclaredFactsCount` (**new**) stores, for each table, its rows by status. A pull request that adds a row edits that number, so growth shows in review |

**Exceptions are keyed by place and meaning.** `exec` becomes a row of `child_process` at T1-2.
The same literal means the `exec` of an SQL client in `langjs/account.go`, `sql_libraries.go`
and `pglite.go`. Each such occurrence is one line of a small tracked table: the package, the
function, the literal and what it means there. Putting `exec` into the list of words would hide
the real ones, so that is not done. An exception line is added only with the reviewer's reading.

**"Nothing new is unverified" is checked between two commits,** not inside one. The `compare`
step of 09 reads the base and the head: every row that is unverified at the head and was no row
at the base must have had an occurrence of its name in that package at the base. The unit is a
distinct row name for each table. A row that is new and was nowhere before must arrive
`checked`.

**The generated file would not only shrink.** A move takes occurrences out, but ordinary work on a
reader adds words: the last 30 pull requests that changed a reader would have added 330 and removed
2 (review of contract 20). Contract 20 does not build the file.

**It is the single counter of names.** The owner decided it on 2026-12-28: "yes automatic test
option A". `TestReaderNames` is a gate of the test suite, and the names page of contract 09 and
its `compare` step are produced from the output of this test. 09 does not count a second time
with a script of its own.

**One search with every contract.** A table is often not the only place that quotes its names.
Every contract of track 1 attaches the search for each row name in its package, and lists every
place that the search returns.

### Where the tag approach fails or is weak

The lead's claim was that a row which needs only a tag can hold every name, framework names
included. Tested against the code, it holds for names in tables and fails or costs more here:

| Case | Evidence | What follows |
| --- | --- | --- |
| **Behavior hidden in the spelling of a name** | `programArguments` in `langpy/command.go` reads `os.exec` and `os.spawn` as prefixes, then the letters `v` and `e` of the name. `commandCall` compares with `"subprocess.Popen"` to read positional options | The row must hold as data what the spelling said. The first slice does this, and it costs fields |
| **A `switch` in which each arm runs other code** | 37 `case` lines in `langphp/calls.go`, 62 each in `langjs/web_request.go` and `callable_summary_scan.go` | The arm's behavior becomes a small closed value in the row, and the reader switches on that. Where every name has code of its own, the name stays code and is counted |
| **A name inside a pattern** | `clientCall` in `langpy`; about 18 package-level patterns of `langjs`, such as `zodTypeOnlyRule` and `sequelizeStringType` | A pattern is built from the rows, or it stays and is counted |
| **A method name with no proof of its receiver** | `mongooseReads`, `sequelizeReads`, `sqlSinkMethods` | It can be centralized. It can never be `checked` before the receiver is bound. This is where the first plan's limit of about 1,600 of 3,492 occurrences now applies: to rows that can be checked, not to rows that can be moved |
| **A word that is a name and a word of the language** | `open`, `exec`, `get`, `join` | The ratchet counts by place, and the list of words settles the rest |
| **A shared table with names of two languages** | `pathTransformKinds` in `scan/internal/parse` holds names of JavaScript and Python in one map | One file for each language would split it, and a split can change which name matches where. It moves last, with a decision |
| **Names that are data already** | 33 `ProtectionForm` rows and 91 operation contracts in `analysispacks`; `php_builtins.txt` | They are central but not in a rows file. Track 1 does not merge them. [T1-3](#track-1--the-roadmap) decides it for the six packages of the XSS catalog |

Only 143 package-level tables hold names, with about 1,320 quoted strings, some of them no names.
The inventory counted 3,492 occurrences. So well under half of the names move as tables. The
rest are arms and comparisons, which move one function at a time.

## The first slice: the command calls of Python

**Why we need this.** It proves the whole of track 1 on the smallest real case: the type, the
lookup, the rows file, a reader that asks, the names test and the proof that nothing moved. A row of
this table only makes a record of the family `command`, so no row of this slice can wrongly mark anything
Protected.

**Verified in the code,** with a search for each of the 28 names in `scan/internal/langpy`.

- `pythonCommandOps` in `command.go` has 28 qualified names: 2 of the contract
  `PythonOSContract`, 5 of `PythonSubprocessID` and 21 of `PythonProcessContract`.
- Three places read the table: `commandOperation` and `commandCall` in `command.go`, and
  `dangerousNames` in `dangerous_calls.go`.
- **Four places read the spelling of a name.** `programArguments` compares with
  `"asyncio.create_subprocess_exec"` and cuts the prefixes `"os.exec"` and `"os.spawn"`.
  `commandCall` compares with `"subprocess.Popen"`.
- **A second list holds 16 of the 28 names.** `nativeCall` in `summary_witness.go` names them in
  one `case`, beside nine names of other libraries. The 12 that it does not name are
  `os.execlpe`, the eight `os.spawn*`, the two `asyncio` names and `pty.spawn`. So asking the
  table there as it is would change behavior. The review of this plan found this list. The
  lead's count and the first draft of this plan missed it.

So the 28 names stand as 48 literals: 28 keys, 4 at the spelling reads and 16 in the second list.

**What is in it,** as built. One pull request, with its consumer.

| Part | Content |
| --- | --- |
| A test that is green on the base first | `TestPythonCommandCallShapes` (**new**), as the first commit, on the unchanged reader. For each of the 28 names it pins the operand slots, the argv shape, the shell mode and the gaps, in each form that the reader tells apart: the arguments one by one, a list, no list, a mode first, an environment last, and the options of `Popen` by position and by keyword |
| `declared_facts.go` | `Tag`, `TagCommand`, `Table`, `Get`, `Names`, `declare`, `TableInfo`, `DeclaredTables`. No list of categories: a test asks for the family of each tag |
| `declared_facts_python.go` | `PythonCommandCalls`: the 28 rows of the type `PythonCommandCall`: the contract, the shell flag, the parameter name; what the spelling said: how the arguments are laid out, whether a mode comes first, whether an environment comes last, and the positions of the two options that `Popen` takes by position; and one flag for whether `nativeCall` takes the name as a native call, true for the 16 |
| The Python reader | The three places ask the table. The four places and `nativeCall` read the row in place of the spelling. `pythonCommandOps` is deleted |
| The tests | The allocation test and the benchmark. `TestReaderNames`, which fails for the name of a row in a reader and prints a count of quoted words, with the tests of its collector. No generated list of words. `TestDeclaredFactsCount` |
| The rule | The short rule in the standard ([the standards](#the-standards)) |
| The proof | `TestPythonCommandCallShapes` passes unchanged after the move. `TestArchitectureBaseline` passes with its golden file not in the diff. `TestCompareApplications` in its equal mode shows no difference on the eight samples. No existing test file is edited. The scan time is recorded |

**Why the equal output is not enough.** No golden fixture and no record of a sample has a call of
`os.exec*`, `os.spawn*`, `asyncio.*` or `pty.spawn`, and the one `Popen` call of a fixture uses
keywords only. Those are the four spelling reads that the slice replaces. An equal output would
pass a wrong row for any of them. So the test above comes first and must not change.

- **Names that leave:** 48 literals. All 28 names leave the reader, and with them two prefixes and
  one parameter name: 31 words.
- **What stays, named:** the keyword names `shell` and `executable`; the prefixes `"os."` and
  `"subprocess."` in `summary_witness.go`, which are module names and no rows of this slice; the
  nine other names of that `case`; and the other table of `command.go`, `pythonCommandBlockers`.
  They are later moves.
- **Not in it:** no change of a binding. No saved field. No lock file. No check of a row against
  Python. No page under `docs/`. No standard beyond the short rule. No row for another family.
- **Size:** about 13 counted files, and one generated file, the golden file of the first test.

## Track 1 · The roadmap

Ordered by names moved for each pull request and by risk. **How the counts were made:** a script
of 2026-12-28 counted the quoted strings in the package-level tables of each reader at this
commit. They are upper bounds, because a table can hold words that are no names. Counts marked
"inventory" are occurrences from the
[inventory](../../../evaluation/unread-code-facts-inventory.md) at `f726a044b`.

| Step | What moves | Names | Risk | Needs |
| --- | --- | ---: | --- | --- |
| T1-1 | [The command calls of Python](#the-first-slice-the-command-calls-of-python) | 28 | Low | Nothing |
| T1-2 | JavaScript: the operations of `child_process` and `fs`. `nodeCommandOps` with 6 names at three places, `nodeFSOps` with 24 at two, and the module spellings. `sensitiveMiddlewareCallees` in `path_chain.go` repeats the six command names with another meaning, and `next_practice.go` the module names | 30 | Low for the tables. The second places need a flag or an exception each | T1-1, and the key of two parts |
| T1-3 | JavaScript: what an output library and a template engine do. `marked` and `SafeString` in `xss_protection.go`, the 7 modules of `jsTemplateEngines`, `storePackages`, and the six packages of the XSS catalog | About 30 | Low. It decides whether the six packages become rows that the catalog reads | T1-2 |
| T1-4 | PHP: `phpCommandOps` with 6 names, read at two places, with four of them again at two places of `summary_witness.go` and `shell_exec` in `flow.go`; and the 33 builtins that credit, each with its saved word as data | 39 names; 105 occurrences of the 33 in 12 files | Medium: `switch` arms. Byte-identical, so the first plan's question about selectors is gone | T1-1 |
| T1-5 | Python: the other operation tables. `pyDirectoryOps` 44, `pyNetworkClients` 30, `pyModeledPathCalls` 21, `pythonRedirects` 18, `pyPathlibOps` 18, `pyArchiveOpens` 18, and the list in `dangerousNames` | About 200 | Low | T1-1 |
| T1-6 | JavaScript: tables by a resolved receiver. `jsIndependentResults` with 60 strings | About 60 | Low. A tag of its own | T1-2 |
| T1-7 | JavaScript: method names with no proof of the receiver, such as the finders of Sequelize, Mongoose and Prisma | About 80 | Low to move. None can be `checked` before its receiver is bound | T1-6 |
| T1-8 | Java: `requestMethods` with 74 strings, and the bindings by receiver class | About 100 | Medium: neither the golden fixtures nor the eight samples hold Java, so the equal output proves nothing here. A test that is green on the base comes first. The first framework tag, for an input | T1-2 |
| T1-9 | The arms and comparisons, one large function at a time, the largest first | 1,849 less the tables above, inventory | Medium. Each needs its behavior as row data | The steps above |
| T1-10 | Framework names: entries, inputs, access rules, data models, settings | 957, inventory | Medium. New tags, each seen by the owner | T1-8 |
| T1-11 | The shared tables of `parse` | 86 strings | Medium. The split by language | A decision |
| — | Words of a language and of public standards | 686, inventory | They are no names of a library. They stay | |

**Two rules for every step,** from the review of this plan. Its contract attaches the search for
each row name in the package and lists every place. And where no fixture and no sample runs the
code that a move replaces, a test that is green on the base pins that code first.

T1-1 to T1-3 are planned as contracts. T1-4 to T1-8 are outlines: each becomes a contract when
its turn comes, with the count made again at its base. T1-9 to T1-11 are outlines whose order
the count of names decides.

### The answer for JavaScript and TypeScript

The owner asked: "are there any good applications for this new feature for any of our TS/JS
apps?" Yes, in both tracks.

- **The best first moves** are T1-2 and T1-3: about 60 names that are bound by an import today,
  with no receiver problem.
- **The receiver problem comes first** for T1-7 only, and only for checking those rows.
- **What can change a finding** on Juice Shop, vuln-nextjs or oss-oopssec-store is in track 2:
  [the DOMPurify demonstration](#t2-1--the-demonstration-dompurify), then
  [the builtins, the control helpers and the hidden names](#the-ordered-list).

## Track 2 · One change of behavior at a time

**Why we need this.** Track 1 moves no record. Goal 2 is met only here. Each item lands alone,
with the table of the records that moved and, where a record moved, a judged checkpoint.

### T2-1 · The demonstration: DOMPurify

**Why we need this.** It is the example on which the owner said "this is exactly what I mean by
increasing accuracy". Two safe pages are in Review, and a person must read them.

**What the reports show.** Verified in `docs/samples/vuln-nextjs/findings.json` and in the
[fresh run](#the-fresh-run-of-2026-12-28). Both give the same.

| Record | Status | Protection in the request | The model's answers | Blocking gaps of the policy |
| --- | --- | --- | --- | --- |
| Stored XSS, `pages/xss/sanitized/comments.js` | `needs_evidence` | `sanitized` | Exposure, encoding, sanitizer and all paths: `unknown` | None |
| Reflected XSS, `pages/xss/sanitized/reflected.js` | `needs_evidence` | `sanitized` | The same four: `unknown` | None |
| For comparison: `pages/xss/safe/script-context.js` | Protected | — | Protected, effective, all paths yes | None |

**The cause is the model's answer.** The first draft of this plan said that two gaps block the
records. That was wrong, and the review of the plan corrected it.

- Both records carry the gaps `unknown_transfer` for `DOMPurify.sanitize` and `unknown_value` for
  `DOMPurify`. They come from the value flow, which does not know the call that
  `verifiedOutputProtection` knows. But the policy lists no blocking gap for either record.
- The record of `script-context.js` carries the same kinds of gap, `conditional_merge` included,
  and is Protected. So the gaps alone do not keep a record in Review.
- The report shows the gaps under "blocking evidence" because `p5_explain.go` lists every gap
  when the policy has none. That is why the census read them as blockers.
- The request already said `sanitized`. The model answered `unknown` to all four questions.

**What a checked row could add.** Two things, and neither is shown to work yet.

| Where | What the row adds | Open question |
| --- | --- | --- |
| The request | In place of two gaps that say the effect of the call is unknown, one statement: this call is `sanitize` of `isomorphic-dompurify`, bound by the import, checked at these versions, and it returns markup that is safe as HTML text | Does the model then answer "protected"? |
| The policy | For a checked row, bound and inside its versions, in the context that it was checked for, the protection may rest on the row | Answered: [the rule on crediting](#the-rule-on-crediting) |

**The first step is a cheap trial, before anything is built. It starts now.** The two requests
of the fresh run are taken as they were sent. Each is changed by hand as the first row of the
table says, and sent again, beside the request of one page of the sample that is known to be
weak, as a control against a model that says "protected" to everything. That is six requests to
`gemini-decision-1`, which the owner approved.

- If the answers change to "protected" on the two and stay on the control, the rest of T2-1 is
  built: the rows, the check, and the request text.
- If they do not, T2-1 is a question about the request or about the policy. The rule on crediting
  allows the policy to rest on the row, and the contract then says which of the two it builds.

| The build needs | State |
| --- | --- |
| The names | They are data already: the XSS catalog in `analysispacks` has rows for `dompurify` and `isomorphic-dompurify`, and no file of `langjs` quotes either name. So T2-1 needs nothing from T1-2 or T1-3. It needs contract 20 only for the place where a check is recorded |
| The proof of the import | It exists: `verifiedOutputProtection` reads the import table, `shadowed` and `bindingReassigned` |
| The version | `packageVersion` and `exactVersion` in `xss_versions.go` already read the version that a file resolves to. No new lock-file reader is built |
| The check against the real package | A script runs `sanitize` of both packages in Node on a small set of payloads. The source of the wrapper is read to show that its `sanitize` is DOMPurify's, with a window from `jsdom`. So the check needs the source of both packages, at the versions that vuln-nextjs locks |
| The downloads | `dompurify`, `isomorphic-dompurify` and `jsdom` with what it needs are approved ([answered](#answered)), into the scratch folder |
| The report | [What a Protected rests on](#what-a-protected-rests-on): contract 24 lands with or before the first checked crediting row |

**What is expected to move.** Not known before the trial. At most the two records.

**How the judged checkpoint shows it.** Both records have a changed request, so both are in the
table of contract 09. The evaluator checks each against the safe controls of the key, and
[no known weakness becomes Protected](09-findings-baseline.md#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed).

### The rule on crediting

Decided by the owner on 2026-12-28: "yes, a checked row with a proven origin may credit". A row
may credit a protection from code that the scanner did not read only when all of these hold:

1. **The origin is proven,** never the spelling: the reader shows where the name comes from.
2. **The row is checked** against the real library or language at stated versions, and the check
   is recorded and can be repeated ([the download rule](#the-download-rule)).
3. **For a package, the version that the project locks is inside the checked range.**
4. **Never from a model answer at scan time, and never from a file of the scanned project.**

Today's credits that do not meet these are the known exceptions. They are counted, not hidden:
an unverified row of a table that can credit, and before its move a name that a reader still
quotes. Nothing may be added to them: a reviewer refuses a new name in a reader, which
`TestReaderNames` does not see before the name is a row, and a new row must arrive `checked`. The two sentences of
[tracing](../../../standards/tracing.md) and [scan design](../../../standards/scan-design.md)
that say otherwise are rewritten when the first checked crediting row lands.

### What a Protected rests on

The owner asked on 2026-12-28: "for the case of a library like sanitize... should we call that
out in the scan report why marked protected?", and then: "yes add that requirement".

**No row that can credit a protection ships before the report says what the Protected rests on:**

- the library call that gave the protection;
- that the row was checked, and against which versions;
- how the project's use of that library is proven: the import, and the locked version;
- the limit that the row states.

It is in the HTML report, the text report and the saved JSON. So every record that rests on a
row can be found if the row proves wrong.

**So a slim contract returns in place of the first plan's 03,** as contract 24. It holds the saved reference on the record
and the line of the report, and nothing that a first crediting row does not need: no summary of
misses, no field for a proof that no row uses yet. It lands with or before the first checked
crediting row, T2-1 or whichever comes first. A row that only adds a record, as in the first
slice, does not need it.

### The download rule

Decided by the owner on 2026-12-28: "we will not commit these libraries to our repo, correct,
these are downloaded for testing and validation", and "yes, add the download rule to the plan".

- The source of a package that a row is checked against is downloaded to a scratch folder
  outside the repository. It is used for the check and never committed. No third-party code
  enters the tree.
- What is committed is ours: the row with its package, symbol, checked range of versions and a
  public link to the tagged source; the record of the check with how, which versions and the
  date; and the check script. Anyone who downloads the same versions can repeat the check.
- Each download of a package source needs the owner's approval. Approved so far: `dompurify`,
  `isomorphic-dompurify`, and `jsdom` with what it needs to run the wrapper.
- This is apart from [test fixtures cut from sample applications](#s12--sample-excerpts-as-regression-fixtures),
  which are committed and so depend on the licence of each sample.

### The ordered list

Ranked by the Review records that an item can decide, after the demonstration. T2-9 is listed
where its contracts stand, although its count is the second largest: most of it waits for #864. The evidence
column says how each number is known.

| Item | What it changes | Records it can decide | Evidence | Needs | Contract |
| --- | --- | --- | --- | --- | --- |
| **T2-1** | [DOMPurify](#t2-1--the-demonstration-dompurify) | 0 to 2, vuln-nextjs | The records are measured. **The mechanism is not shown:** the trial comes first | The trial, which is approved; then 20 and 24 | New |
| **T2-2** | Rows for the builtins of JavaScript that convert or parse: `Number`, `JSON.parse`, `Object.fromEntries` and the like. Some records move toward a finding, not toward Protected: a result that keeps the structure of the request helps the model confirm | Not known. 29 Review records of vuln-nextjs and 11 of Juice Shop **name** such a call. That is no count of records that it blocks: by the reviewer's count, of 30 NoSQL records with such a gap 19 stopped at "Protection would rest on code the scanner did not follow itself" and 11 at a weak answer. A row removes neither by itself. The first is what the rule on crediting now allows for a checked row | The naming is measured on saved reports. What a row would do to a record was not tried | The trial of T2-1, contract 24, and the proof that a name is the builtin | New |
| **T2-3** | The control helpers: `nodeControlHelperGaps` skips a gap for `JSON.parse`, `includes` and `indexOf`, which can lead to Protected for a Mongoose `findById` | Unknown. If it is real, it is a wrong Protected, which is worse than a Review | Read in code by a reviewer. **Not reproduced by a scan.** The first step is a fixture that reproduces it | T1-7 for the names | New |
| **T2-4** | Hidden names in JavaScript ([#808](https://github.com/zazzcode/zazzles/issues/808)): six forms of a name that is bound again and still trusted | None known on a sample. It repairs wrong credits | Stated by the issue. No sample is known to have a case | T2-2 uses its proof | New |
| **T2-5** | **Not in this plan.** The proof of where a PHP function name comes from ([#809](https://github.com/zazzcode/zazzles/issues/809)) follows the rework of the PHP reader's function lookup, which the owner moved to a Feature issue on 2026-12-28 | It withdraws wrong credits. No Review record | [Why](#the-php-function-lookup-is-a-feature-issue) | That issue | None here |
| **T2-6** | The PHP builtins become `checked`, and the wrong credits of [#860](https://github.com/zazzcode/zazzles/issues/860) and [#861](https://github.com/zazzcode/zazzles/issues/861) are repaired | It withdraws wrong credits | Read in code and run with the builtin. Not reproduced by a scan | T1-4. It waits for the Feature issue on the PHP function lookup and for #809, which is built after it | To write anew when it starts. The first plan's 08 is in git at `75f739b9a` |
| **T2-9** | **The named target for PHP:** on vuln-symfony 14 XSS records went from Protected to Review between the saved report and the fresh run, with the reason that the markup before the field does not establish where the escaped value appears | 14, vuln-symfony. By the first plan's count a checked row alone gives back about 2, and [#864](https://github.com/zazzcode/zazzles/issues/864) about 7 more | Measured on the fresh run. The cause is likely [#788](https://github.com/zazzcode/zazzles/pull/788). **Not bisected** | #864, which is outside this initiative, then the Twig path | [Deferred](#deferred). To write anew |
| **T2-7** | Framework calls of Python: `get_object_or_404`, `objects.filter` | Up to 10, vuln-django-play-plus | Measured on a saved report | T1-10 for the tag, and a decision | Outline |
| **T2-8** | [The trial](#the-trial): the model reads the source of an unread callee | It measures goal 4 | Not run | T2-1 | Outline |

**Review records that name an unresolved library or builtin call in their blocking evidence,**
from the [verified census](#the-gap-census): vuln-nextjs 29, vuln-django-play-plus 4 and 10 with
framework calls, vulnapp-python 0 and 2 with framework calls, and none on Juice Shop,
vuln-symfony, DVWA and ThreatByte. [The census says](#the-gap-census) why this is an upper bound
and not a count of blocked records. So the accuracy pattern is to be looked for in JavaScript
first and in Django second. In PHP the gain is correctness, and the 14 records of T2-9.

### The cheap items first

The owner: "do cheap items first but we will do all". The two cheap items start now. Neither
changes the scanner.

| Item | It needs | What it settles |
| --- | --- | --- |
| The trial of T2-1 | Six requests, approved. No code | Whether a checked row changes the model's answer for the two records |
| T2-3, the fixture that reproduces it | One fixture and one offline scan | Whether `nodeControlHelperGaps` gives a wrong Protected. If it does, the repair is decided by itself |

Everything else follows in [the order of work](#the-order-of-work). The 14 records of
vuln-symfony are the largest known loss, and their repair is
[#864](https://github.com/zazzcode/zazzles/issues/864), outside this initiative.

### The trial

Arm M of the proposal asks whether the decision model, reading the source of a called function,
can replace a row. It is the measure of goal 4. Its first run rides on T2-1, where the source of
both packages is on the computer for the check anyway: the same two records, once with the row
and once with the source in the request and no row. The requests are within the approved judged
scans. It works only where the source of the package is there to read.

## The existing contracts

The first plan had nine contracts. Seven of them, 01 to 06 and 08, were written for the replaced
design and are **not in the tree.** They were removed so that a reviewer of the pull request
reads what is being built. Each can be read in git at `75f739b9a`, under
`.zazz/specifications/initiatives/scan-declared-facts/`, with the file name of the table.

| Contract of the first plan | File at `75f739b9a` | State now | What replaces it |
| --- | --- | --- | --- |
| 01 · The table and the lookup | `01-table-and-lookup.md` | Superseded | Contract 20, the first slice. Its kinds, proofs and check script stay a reference for the first `checked` rows |
| 02 · The standard and the list of known exceptions | `02-standard-and-known-exceptions.md` | Superseded. The list of 462 places is not built | The unverified rows and the ratchet. The rewritten sentences land with the first checked crediting row |
| 03 · The saved fields, both readers and the report | `03-saved-fields-and-readers.md` | Superseded in this form | A new, slim contract for [what a Protected rests on](#what-a-protected-rests-on): the saved reference on the record and the line of the report. It is written before the first checked crediting row |
| 04, 05, 06 · The Twig path | `04-twig-lock-proof.md`, `05-twig-names-leave-the-reader.md`, `06-encore-rows.md` | Deferred | Nothing yet. If the Twig path reopens, its contracts are written anew from this plan |
| 08 · The builtins of PHP that credit, as rows | `08-php-builtin-rows.md` | Waits for track 2: T2-6 | Written anew from this plan when it starts. T1-4 moves the 33 names first with no change of behavior, so the new contract only checks rows and repairs the two issues |

One contract of the first plan is in the tree.

| Contract | State now |
| --- | --- |
| [09 · The baseline, the census and the sample fixtures](09-findings-baseline.md) | **Stays.** Its pass rule D-5 is the only pass rule, and the owner approved its two parts. Three amendments are decided: the names page is produced from `TestReaderNames`; the decided share is reported first and a fourth gain is added; and its text follows this plan where it still describes the first one |

### The PHP function lookup is a Feature issue

The proof of where a PHP function name comes from, the first plan's contract 07, is no deliverable
of this initiative any more. The owner moved the work to a GitHub issue of the type Feature on
2026-12-28 and removed it from this plan. It is [#892](https://github.com/zazzcode/zazzles/issues/892).

**Why.** Four independent reviews of two contracts each found one more form in which a record was
lost or a right credit was withdrawn. The cause is in the PHP reader itself: it looks a function
up by its bare name, without PHP's rules for resolving a name in a namespace and through its
imports. Every version of the contract ran into that routine. So the stop rule was applied
([nothing fragile](../../../standards/design-principles.md#4-nothing-fragile)): the routine is
reworked first, as work of its own, and it is larger than a change before the launch should be.

**What waits for it.** [#809](https://github.com/zazzcode/zazzles/issues/809) is built after that
issue. T2-6, the PHP builtins as checked rows, waits for both. T1-4 does not wait: it moves the
names with no change of behavior.

**Where the contract is.** It is not in the tree. Its last version is in git at `03968432d`, as
`.zazz/specifications/initiatives/scan-declared-facts/07-php-builtin-proof.md`, with the record
of its reviews.

## Deferred

| What | Why | What reopens it |
| --- | --- | --- |
| The Twig path, the first plan's 04 to 06 | It changes no status, or only withdraws credits | The baseline shows Twig pages on which a checked row would give a field its place, or [#864](https://github.com/zazzcode/zazzles/issues/864) is built |
| The parts of the first plan's 03 beyond the reference on the record and the line of the report | No row needs them yet | A row that needs one of them |
| Lock-file proofs beyond the version reading that exists | T2-1 does not need one | A crediting row for a name that no import binds |
| A fact file of a scanned project | Later, as in the proposal | The owner asks for it |
| The first plan's outlines 10 to 17 | Their content is in the roadmap and the ordered list above | — |

## The standards

**Track 1 needs one short rule,** and it lands with the first slice in
[general detection](../../../standards/general-detection.md), which already owns what must be
answered before code names a library:

> A name of a library, a framework or a builtin that a reader matches MUST be a row in the rows
> file of its language (`scan/internal/analysispacks/declared_facts_<language>.go`). A reader
> MUST NOT quote such a name. `TestReaderNames` enforces it. A row is the known answer for a
> name. It MUST NOT be needed to find a weakness.

**Track 1 does not use** the rule on crediting, the rule on
versions, the wording of the first plan, a list of known exceptions, or a standard of its own.
It changes no behavior, so every sentence of the standards is as true after it as before.

**Track 2 brings the rest, with the first checked crediting row.** The owner decided
[the rule on crediting](#the-rule-on-crediting). The two sentences of `tracing.md` and
`scan-design.md` that say code which was not read never leads to Protected are rewritten when
that row lands, not before
([the proposal's decision 1](../../../proposals/unread-code-facts.md#decision-1-in-full-a-credit-from-code-that-was-not-read)).
The download rule and what a check must record land in the same pull request, in a standard of
their own if they need more than a section.

## Findings metrics

### The headline number: the decided share

The owner: "we need less 'review' and more vulnerable or protected".

- **Review** is `needs_review` and `needs_evidence`. **Decided** is every other record: Confirmed
  vulnerability, Confirmed data exposure, Poor practice, Protected and Not applicable, as
  [the guide](../../../../docs/scan/interpreting-results.md) groups them.
- **The decided share** is decided, divided by all records, for each sample and each language
  group. It is the first number of every judged checkpoint.
- **The condition.** A decided record counts only when it is right. A wrong Protected or a wrong
  Confirmed is worse than a Review. Part A of the pass rule of 09 is that condition: no known
  weakness becomes Protected, no wrong finding is added, and every moved record is read.

#### The fresh run of 2026-12-28

The lead ran a judged scan of the eight samples on 2026-12-28, with scanner code equal to `stage`
at `fb85dfe7b`, `gemini-decision-1` and 1,004 requests. It is kept outside the repository, at
`<container>/_test-findings/sample-baseline/run-20261228-stage-fb85dfe7b/`, with its tables in
`report.md`. The first number of each pair is from the saved reports of the scanner at `676776b3d`.

| Group | Sample | Records | Protected | Review | Decided share |
| --- | --- | ---: | ---: | ---: | ---: |
| JavaScript and TypeScript | Juice Shop | 379 → 381 | 5 → 5 | 309 → 311 | 18.5% → 18.4% |
| | vuln-nextjs | 447 → 447 | 35 → 35 | 337 → 337 | 24.6% → 24.6% |
| | oss-oopssec-store | 131 → 131 | 0 → 0 | 106 → 106 | 19.1% → 19.1% |
| PHP | DVWA | 435 → 435 | 41 → 41 | 62 → 62 | 85.7% → 85.7% |
| | vuln-symfony | 84 → 85 | 25 → 11 | 3 → 18 | 96.4% → 78.8% |
| Python | ThreatByte | 66 → 66 | 44 → 44 | 13 → 13 | 80.3% → 80.3% |
| | vuln-django-play-plus | 207 → 228 | 0 → 0 | 138 → 158 | 33.3% → 30.7% |
| | vulnapp-python | 157 → 157 | 5 → 5 | 123 → 123 | 21.7% → 21.7% |
| **All** | | **1,906 → 1,930** | **155 → 141** | **1,091 → 1,128** | **42.8% → 41.6%** |

In the fresh run 572 records are Confirmed, 562 as a vulnerability and 10 as a data exposure, 74
are Poor practice, 141 are Protected and 1,128 are in Review.

**vuln-symfony fell from 96.4% to 78.8%.** 14 XSS records went from Protected to Review. That is
[T2-9](#the-ordered-list), the named target for PHP.

**This run is not the baseline of contract 09.** 09 specifies scripts, rules for the identity of
a record and a control for the noise of the model, and none of them exists yet. 09 can reuse
from it: the archives of the eight sources at their pins and the list of commands; the request
count for each sample, for its list of judged scans; the grouping of the Review records by what
blocks them; and one observation that supports its rule on noise: on every record with an
unchanged request the answer was the same as in the saved report. 09 still takes its own baseline
at its own base.

**What contract 09 adds,** so that this number agrees with its pass rule. The owner: "yes to
both additions", 2026-12-28.

1. The share itself, for each sample and group, as the first line of each judged page: once over
   all records, marked as holding the noise of the model, and once as the net of records with a
   changed or new request that went from Review to decided, less those that went back.
2. A gain that part B lacks. B1 counts records that left Protected. B2 counts new records. B3
   counts safe records that left Review for Protected. A weak record that leaves Review for a
   finding, as T2-2 expects for `JSON.parse`, is in none of them. It needs a fourth gain, the
   mirror of B3.

### The scale, said plainly

In the fresh run 1,128 of 1,930 records are in Review.

- **913 of them were never sent to the model.** 531 are observations about input validation, of
  which 530 were not sent. 135 are about the flow of a rendering, 81 about outbound requests and
  43 about one log line. No fact about a callee moves these.
- **The next groups are not about a library name either:** 53 NoSQL records that were judged
  without a strong enough answer on the protection, and 31 SQL records of DVWA that rest on the
  unresolved value `$_DVWA`.
- **What a fact about a callee can move** was counted on the older saved reports of seven
  samples, in [the census](#the-gap-census): 334 of 985 Review records, of which 61 name a
  library or a builtin and 33 show that call in their blocking evidence. That is an upper
  bound: [29 of the 33 are no blockers of the policy](#the-gap-census).

So this initiative can decide at most tens of the 1,128 records, and how many is not shown yet.
Each one is a record that a person no longer reads. It is not the larger lever.

**The larger lever is outside this initiative, and it has started.** The records that were never
sent are the subject of [#350](https://github.com/zazzcode/zazzles/issues/350) and
[#429](https://github.com/zazzcode/zazzles/issues/429). It changes what is sent to the model and
which outcomes exist, not where names live. The owner created the worktree `scan-issues-350-429`
for it, so it runs beside this plan and not inside it, as the initiative `scan-review-finding-reduction`.
A proposal on input validation without a field policy is being written there. It can use the
same baseline and the same headline number.

### The samples

The eight samples of [contract 09](09-findings-baseline.md#d-2--the-sample-set), as in the table above.

### The gap census

A saved report names the unread callee in the detail of a gap, so the census is a script over
`findings.json` and needs no change of the scanner. It was measured on 2026-12-28 **on the saved
reports of the scanner at `676776b3d`, not on the fresh run,** and verified independently. Every
number of this table and every count by callee in this plan is from those reports. By the
owner's decision `input_helper_unresolved` joins the gap kinds when 09 makes the census again. Contract 09 [makes it again](09-findings-baseline.md#d-6--the-census) at its base.

| Sample | Records | In Review | Movable by a callee fact | Of those, naming a library or builtin | Of those, in the blocking evidence |
| --- | ---: | ---: | ---: | ---: | ---: |
| Juice Shop | 379 | 309 | 121 | 11 | 0 |
| vuln-nextjs | 447 | 337 | 70 | 29 | 29 |
| vuln-symfony | 84 | 3 | 3 | 1 | 0 |
| DVWA | 435 | 62 | 62 | 0 | 0 |
| ThreatByte | 66 | 13 | 9 | 0 | 0 |
| vuln-django-play-plus | 207 | 138 | 58 | 17 | 4 |
| vulnapp-python | 157 | 123 | 11 | 3 | 0 |
| **All** | **1,775** | **985** | **334** | **61** | **33** |

**The last column is not a count of blocked records.** The report lists every gap of a record
under "blocking evidence" when the policy recorded no blocking gap (`scan/internal/report/p5_explain.go`).
The review of this plan found that this is the case for every record of vuln-nextjs behind the
29. So 29 of the 33 name such a call, and the policy did not stop on it.

**Its limits.** A gap on a record does not prove that the gap is why the record is in Review. The
census sets no ceiling for wrong credits that are withdrawn or for new records, because neither
shows as a gap. oss-oopssec-store was not in the census.

### The checkpoints

| When | What is reported | Paid |
| --- | --- | --- |
| The baseline, by 09 | The offline metrics, one judged scan of each sample and a repeat of three samples for the noise, the census, the decided share, and the count of names | Yes. Approved |
| Each pull request of track 1 | The names that moved, the count for each reader before and after, the equal output, and the scan time. **No judged scan:** an equal output sends equal requests | No |
| Each item of track 2 | The table of records that moved, by 09's procedure. One small judged scan for each change that moves records, with the decided share first | Yes. Approved for `gemini-decision-1`, with the ceiling of 09's list |
| The end of each language's first track 2 item | "Improved", "no harm, not improved" or "harmed" for that group, by part B | Yes |

### Who reads a key

As [contract 09 rules](09-findings-baseline.md#d-8--who-reads-a-key): the agents that write rows,
readers and fixtures never open an answer key. One evaluator, who writes no row, scores the
judged runs and reads the moved records. The owner approved it on 2026-12-28: a separate
evaluator agent on Opus, used for nothing else, reads the keys and the labels and reports totals
only.

## Centralization

It is goal 1 and the first measure.

- **The number** is the count of names quoted in reader code, for each reader package. Contract 09
  defines it as [C2 and C3](09-findings-baseline.md#d-12--the-centralization-metric) and takes
  the baseline. C1, the count of rows, comes from the registered tables of this plan and not from
  the export of the first plan's deliverable 01.
- **Each pull request of track 1 reports** the names that left, the names that it leaves in the
  reader with the reason for each, and the rows by status.
- **The rule:** a name that has left does not come back, and nothing new is unverified.
  `TestReaderNames` enforces the first part for a whole name in one literal. For the other forms the
  reviewer does. The count of words that the test prints can rise with ordinary work.
- **What "left" means.** A name has left when no code of its language package quotes it. The
  first slice shows why the strict meaning matters: moving the 28 keys would have left four
  places that read the spelling and a second list with 16 of the names.
- **The base, from the inventory:** 1,849 occurrences of names of the nine kinds at 390 places,
  957 of framework names and 686 words of a language or a public standard.

## S12 · Sample excerpts as regression fixtures

The owner allowed it on 2026-12-28: "we can also include samples from our sample apps in the
integration-regression tests". [Contract 09 owns](09-findings-baseline.md#d-9--the-sample-fixtures)
the layout and the test `TestDeclaredFactSamples`. This plan changes two things for the new
approach.

- **Our own tests and fixtures are the main coverage.** The owner, 2026-12-28: "we can make our
  own tests and fixtures to cover expected behaviour.. the sample apps is just a starting point".
  Each change is proven by tests and fixtures written for the behavior that is expected, with
  other names and other shapes. An excerpt of a sample is a starting point beside them.
- **Track 1 adds no case.** Its proof is the test that was green on the base and the equal
  output on the whole samples.
- **An item of track 2 may add or update one small case** cut from a real sample of its
  language. The diff of its `expected.json` is then the list of records that moved. T2-1 cuts the
  two pages of vuln-nextjs.
- **The exception in the standard** is one sentence in
  [general detection](../../../standards/general-detection.md#general-patterns-not-sample-fixes),
  which the owner approved with the four samples below.

### The licences of the samples

A case is committed, so the licence of its sample decides. The owner approved the four samples
marked "Yes" on 2026-12-28. This is
apart from [the download rule](#the-download-rule), under which nothing is committed.

| Sample | Licence | May a case be cut from it? |
| --- | --- | --- |
| Juice Shop, ThreatByte, vuln-nextjs | MIT | Yes, with the licence file |
| DVWA | GPL, version 3, as this repository | Yes, with the licence file |
| oss-oopssec-store | MIT | **No. Contract 09 holds it out,** so no builder reads its code for a case |
| vulnapp-python | Apache 2.0 | **No. Contract 09 holds it out** |
| vuln-symfony | CC BY-NC-SA 4.0 | No |
| vuln-django-play-plus | No licence file | No, until the owner says which files are ours |

This agrees with [the sample set of 09](09-findings-baseline.md#d-2--the-sample-set). A held-out
sample is scanned and counted, and never cut.

## Decisions for the owner

### Answered

| Decision | Answer |
| --- | --- |
| The format | Typed rows in Go. 2026-12-27 |
| The layout | One rows file for each language. 2026-12-28 |
| The purpose | No library or function name hard coded in a reader. 2026-12-28 |
| The approach | Centralize first, tighten second. The owner agreed to the lead's recommendation on 2026-12-28 |
| The first slice | The command calls of Python. 2026-12-28 |
| The accuracy pattern | "this is exactly what I mean by increasing accuracy", and for the three further candidates "these kinds of accuracy improvements are also great". 2026-12-28 |
| The headline measure | "we need less 'review' and more vulnerable or protected". 2026-12-28 |
| Judged scans | Approved with `gemini-decision-1` for the baseline and each checkpoint. Another provider or model needs approval. 2026-12-28 |
| The download of `dompurify` | "approve the download of the dompurify package source". 2026-12-28 |
| The download of `isomorphic-dompurify` | "approve the isomorphic-dompurify download too". 2026-12-28 |
| [The download rule](#the-download-rule) | Downloaded for testing and validation, never committed. 2026-12-28 |
| N-1 · The one counter of names | "yes automatic test option A": `TestReaderNames` is the single counter and a gate of the test suite, and 09's names page is produced from its output. 2026-12-28 |
| The grouping of rows | The owner asked whether rows are "grouped by function or category". Accepted: [one table for each category](#the-tags-one-table-for-each-category) in each language file, named after the scanner's weakness families. 2026-12-28 |
| N-2 · The additions to 09 | "yes to both additions": the decided share first, and a fourth gain for a weak record that leaves Review for a finding. 2026-12-28 |
| N-3 · Crediting | "yes, a checked row with a proven origin may credit", under [the four conditions](#the-rule-on-crediting). 2026-12-28 |
| The report | "yes add that requirement": [no crediting row ships before the report says what the Protected rests on](#what-a-protected-rests-on). 2026-12-28 |
| N-4 · The download of `jsdom` | "approve the jsdom download", into the scratch folder, under the download rule. 2026-12-28 |
| N-5 · Sample excerpts in tests | "yes, approve those four with the exception and we can make our own tests and fixtures to cover expected behaviour.. the sample apps is just a starting point": Juice Shop, ThreatByte, vuln-nextjs and DVWA, with the one-sentence exception in `general-detection.md`. 2026-12-28 |
| N-6 · The records that were never sent to the model | Yes: they are an effort of their own beside this one: the owner created the worktree `scan-issues-350-429`. 2026-12-28 |
| N-7 · The decisions of contract 09 | "yes, agree to all of these": both meanings of "false positive" are reported; a separate evaluator on Opus reads the keys; the list of judged scans with its ceiling: the baseline, a repeat of three samples for the noise, one small scan for each change of track 2 that moves records, and none for track 1; `input_helper_unresolved` joins the gap kinds of the census; the pass rule in two parts. 2026-12-28 |
| N-8 and N-9 · The order, and the trial | "do cheap items first but we will do all, we have a couple of days and this will run over night". The six requests of the trial are approved. Track 1 does not wait for the launch. 2026-12-28 |
| The PHP builtin proof | "adopt the fresh 07 and include it before launch", 2026-12-28. Its four questions were accepted twice, the second time on the condition of a clean second review, which was not met. Then, on 2026-12-28: the owner moved this work to [a Feature issue](#the-php-function-lookup-is-a-feature-issue) and removed it from this plan. It is [#892](https://github.com/zazzcode/zazzles/issues/892) |
| The launch | "we are trying to get ready for v 1.0.0 launch in a few days so want the scan to be awesome... and we can improve more over time". 2026-12-28 |

### Needed now

Nothing is open today. The owner answered N-1 to N-9 on 2026-12-28. The next questions come
with a contract: the open questions of contract 20, and each [decision that waits for track 2](#waiting-for-track-2).

**Decided by the plan, and open to the owner's revision.** The rows of the first slice hold what
the spelling of a name said and one flag for the second list, so that all 28 names leave. No
page under `docs/` is generated before the first `checked` row. New contracts are numbered from
20. The build of T2-1 comes directly after contract 20, if its trial passes.

### Waiting for track 2

Each is asked when its item starts, with the count that the baseline gives.

- Must a crediting row of a package always have an exact version in a checked range? T2-1 assumes
  yes for its own rows.
- Does a row of the language itself apply at any version of the language? T2-2 and T2-6.
- How a row is found for a call with named or unpacked arguments, with T2-6.
- The wording of the two rewritten sentences, with the first checked crediting row.
- The first tag for a framework name, with T1-8, and the tags for entries, access rules and data
  models, with T1-10.
- Whether framework calls of Python get rows, with T2-7.
- How the shared tables of `parse` are split by language, with T1-11.
- The Twig path, when it reopens.

## Specifications to write

| # | Contract | State |
| ---: | --- | --- |
| 20 | T1-1 · The table, the lookup, the ratchet and the command calls of Python | [Written](20-python-command-calls.md), built on 2026-12-28, not merged |
| 21 | T1-2 · The module operations of JavaScript, and the key of two parts | To write |
| 22 | T1-3 · The output libraries and template engines of JavaScript | To write |
| 24 | The saved reference on a record and the line of the report: what a Protected rests on | To write as a new, slim contract. Before the first checked crediting row |
| 23 | T2-1 · The DOMPurify demonstration, the rewritten sentences and the download rule | To write, after its trial |
| — | T2-6, the PHP rows | To write anew from this plan when it starts |
| — | T1-4 to T1-11, T2-2 to T2-4, T2-7, T2-8 | Outlines. Each needs the count at its base before it is a contract |

Numbers 10 to 19 are not used: the first plan gave them to outlines, and contract 09 and the
history cite them.

## Pull requests

One worktree, one active branch at a time. The plan and the contracts are one documentation pull
request to `stage`, on `scan-declared-facts-plan`.

### The order of work

The owner, 2026-12-28: "do cheap items first but we will do all, we have a couple of days and
this will run over night".

1. **The two cheap items, now:** the trial of T2-1 and the fixture that reproduces T2-3.
2. **Contract 20, the first slice:** written, reviewed, then built.
3. **The PHP builtin proof is not in this order.** It is
   [a Feature issue](#the-php-function-lookup-is-a-feature-issue) of its own.
4. **The next moves of track 1** in the order of [the roadmap](#track-1--the-roadmap): one
   reviewed pull request at a time, each with its proof that the output is byte-identical.
5. **Items of track 2** as their trials justify them. The slim contract for what a Protected
   rests on comes before the first one that credits.

Contract 09 gives the baseline. No move of track 1 waits for its judged part, because track 1
needs no judged scan. Each move needs the counter of names, which contract 20 builds, and the
comparison of two offline runs, which `TestCompareApplications` gives today.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 20 · T1-1 | `scan-declared-facts-20-python-command-calls` | `scan-declared-facts-plan` | 13 | Its contract, reviewed | `TestPythonCommandCallShapes` unchanged. Equal output on the eight samples. `TestReaderNames` | 28 names are rows. No behavior differs |
| 09 | `scan-declared-facts-09-findings-baseline` | `scan-declared-facts-plan` | As 09 states | Its three amendments | Its counts are the same twice | The baseline exists. No behavior differs |
| 21 · T1-2 | `scan-declared-facts-21-js-module-operations` | The branch of 20 | 8 | 20, reviewed | Its test on the base. Equal output | 30 more |
| 22 · T1-3 | `scan-declared-facts-22-js-output-libraries` | The branch of 21 | 10 | 21, reviewed | The same | About 30 more |
| 24 · What a Protected rests on | `scan-declared-facts-24-protected-basis` | The branch of 20 | To estimate in its contract | 20, reviewed | A hand-made report through every reader of it | A record can name its row. No status differs |
| 23 · T2-1 | `scan-declared-facts-23-dompurify` | The branch of 24 | 14 | Its trial, 20, 24 | The two records of vuln-nextjs, and no other record moved | The first `checked` rows, and the report says what the Protected rests on |

- **Review before stacking.** A branch is the base of the next one only after its review passes
  are done and their findings resolved
  ([review before stacking](../../../standards/pr-process.md#review-before-stacking)).
- **20 owns the shared types.** Later slices add tables and at most one method, and never change
  the meaning of `Get`.
- **Backing out** a slice of track 1 is a revert of one pull request: the reader's own table
  comes back, and no saved output ever differed.

**What can run unattended,** overnight included: writing a contract for review, building a slice
whose contract is reviewed and has no open question, its review passes and the fixes of their
findings, the offline comparison, and a judged scan of the approved list.

**What needs the owner:** every merge; the answers to the open questions of a contract; a
download that is not yet approved; a paid call outside the approved list; and a change of
scope, acceptance or review shape.

## User documentation

- **Track 1 changes nothing that a user sees.** No guide is updated.
- **The first checked crediting row is the first change that a user sees.** The report then says
  [what a Protected rests on](#what-a-protected-rests-on), and
  [interpreting results](../../../../docs/scan/interpreting-results.md) explains that line. The
  Contract 24 owns both.
- **T2-1 changes the texts of its two packages.** The repair forms for the two packages in the
  XSS catalog say today that the scanner does not read the version of `dompurify`. T2-1 updates
  those texts and the matching [analysis guide](../../../../docs/scan/analysis/README.md), and a
  walkthrough on the cut case follows the guide against the real output.
- **The generated page** `docs/scan/declared-facts.md` (**new**) is not in the first slice. It
  comes with T2-1, when a row has something to tell a user: what was checked, at which versions,
  with a link to the source.

## Verification and review

**The combined check.** One example is followed through both tracks. `subprocess.run` is a quoted
key in the Python reader at the base. After 20 it is a row, the reader asks the table,
`TestReaderNames` refuses the quoted name, and the scan of every sample is equal. `DOMPurify.sanitize`
is a row of the XSS catalog at the base, and the model answers `unknown` for the two records.
The trial shows whether the statement of a checked row changes that answer. After 23 the row is
`checked`, the request states it, and the two records are judged again.

| What | Named check | Track |
| --- | --- | --- |
| Nothing moved on the fixtures | `TestArchitectureBaseline`, with its golden file not in the diff | 1 |
| Nothing moved on the samples | `TestCompareApplications` in its equal mode, or the comparison of 09 | 1 |
| No existing expectation was edited | No existing test file is in the diff ([protect existing tests](../../../standards/testing.md#protect-existing-tests-during-a-repair)) | 1 |
| Names left, and none came back as a whole literal | `TestReaderNames`, and the counted words of the base and the head compared | 1 |
| The code that a move replaces is run | A test that is green on the base first and unchanged after: `TestPythonCommandCallShapes` for 20 | 1 |
| The lookup is free | The allocation test, `BenchmarkDeclaredLookup`, and the scan time before and after | 1 |
| A record moved, and rightly | The table of 09's procedure, the evaluator's reading, and the cut case | 2 |
| The rule is general | Generated programs with other names and other shapes, for at least three rows of the tag | 2 |

**Review.** Each pull request gets its review passes in series, by an agent that did not build it
([review passes](../../../standards/pr-process.md#review-passes-run-in-series)). The stop rule
holds: when a third review finds one more form of the same problem, the approach changes.

### Not verified

- **The source of the samples was not on this computer.** That vuln-nextjs imports
  `isomorphic-dompurify` and locks it at 4.7.0 is taken from the first plan. Which version of
  `dompurify` it resolves to was not read.
- **Whether `packageVersion` resolves the version of a dependency of a dependency** was not read.
  T2-1 binds the version of the package that the file imports.
- **What the model answers** for the two records with a changed request is not known. The trial
  of T2-1 asks it. The reviewer's count of 19 and 11 NoSQL records was not made again here.
- **The count of T1-7 and T1-8** is an estimate from the table sizes. T1-9 and T1-10 use the
  inventory's occurrences at an older commit.
- **The fields of `CommandCall`** for the argument layout are a design, not code that was run.
  Contract 20 proves them with `TestPythonCommandCallShapes`.
- **The second places of T1-2 and T1-4** are those that the review named. The search for every
  row name was run for the first slice only.
- **#350 and #429 were read by their titles only.**
- **Why the 14 records of vuln-symfony moved** was not bisected. #788 is the likely cause.
- **The broken links of the first draft are repaired.** No tracked file of the initiative or of
  the two proposals points at a removed contract or at a heading of the first plan.

## The five questions

1. **Which pattern is this?** A reader decides by comparing a name from the scanned code with a
   name that it holds. The names are data, and data belongs in one place. The comparison stays
   in the reader.
2. **Which rule finds it, and which three cases show that?** The reader asks the table at the
   place where it compared strings. A qualified name through the imports (`subprocess.run`), a
   member of a resolved module (`exec` of `child_process`) and a bare name of the language
   (`system` in PHP) are the three forms of the first four moves.
3. **Does it hold in every language?** Yes. `analysispacks` owns the type and every table. Each
   language package keeps its own reading and asks its own tables. No reading is added.
4. **What is the simplest version, and what would be lost?** Moving each map into one file with
   no type, tag or status. The count, the ratchet and the status `unverified` would be lost, so
   nothing would stop the next quoted name, and track 2 would have no place to record a check.
5. **How does it fail, and does somebody see it?** [Risks](#risks-and-who-sees-each-failure).

## Language-specific conditionals in shared code

- **Track 1 adds none.** `declared_facts.go` has no branch on a language. A table is a variable
  that only the package of its language reads, and `TestReaderNames` fails when another package
  names it. The field `Language` is a registration entry: it is data for the count and the page,
  and no behavior reads it.
- **The rows files are language-specific data in a shared package.** That is the owner's layout,
  and `analysispacks` holds language-specific contracts in the same way today.
- **The shared tables of `parse` are the open case.** Splitting `pathTransformKinds` by language
  puts a choice by language into shared code. T1-11 needs the justification that
  [principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language)
  asks for, in its contract.
- **Track 2 changes shared decisions only by a typed fact.** The rule of T2-1 is stated for a
  tag, not for a language or a package.

## Risks, and who sees each failure

| Risk | How it shows | Who sees it |
| --- | --- | --- |
| **Fragility:** a moved row differs from what the reader held | The test that was green on the base fails, or the output is not equal | The builder, before the pull request opens |
| **A second list of the same names is missed,** as in the first draft of this plan | The search for every row name, attached to the contract. `TestReaderNames` fails on an occurrence that stays | The builder and the reviewer |
| **Fragility:** a name stays behind in the spelling logic, as in the first slice | `TestReaderNames` fails for a whole name. The search of the contract finds a prefix | The builder and the reviewer |
| **A new quoted name** | A name of a row: `TestReaderNames` fails. A name that is no row yet: only the printed count rises, until the count is a gate | The author, in CI; the reviewer |
| **Indirection grows:** a second lookup method, then a third | Each new method is in the diff of `declared_facts.go`, which contract 20 owns | The reviewer and the owner |
| **Categories multiply** beyond the scanner's families | The count test fails for a tag that is no family. A category that is no family needs one sentence, and one that repeats another's is refused | The owner, in each pull request that adds a tag |
| **The matching forms of the readers drift apart,** so that one row means two things | A table has one row type and one category. A name with two meanings is two rows in two tables | The reviewer |
| **Unattended work builds on a branch that was not reviewed, or past an open question** | The order of work: a branch is a base only after its review, and an open question stops the slice | The lead, each morning |
| **The scan gets slower** | The allocation test, and the scan time in each pull request | The builder and the owner |
| **A row is `checked` on a weak check** | The record of the check names how, and the check script is committed | The reviewer of track 2 |
| **A wrong Protected from a checked row** | Rule A2 of 09: no known weakness becomes Protected | The evaluator |
| **A row proves wrong after it shipped** | Every record that rests on it names it in the saved JSON and in the report, so all of them can be found. No crediting row ships without that | A person who reads a report, and whoever corrects the row |
| **Track 1 is done and no finding improved** | It is the stated expectation. The two cheap items come first | The owner, at the first judged checkpoint |
| **The count of names falls because names moved somewhere the counter does not read** | The counter reads every Go file of the reader packages and the files that they embed | The reviewer |

## Scope and next decisions

**Excluded.** A change of behavior in track 1. Lock-file readers. Saved fields that no row
needs yet. A list of known exceptions as a page. The Twig path. A fact file of a scanned project.
The records that were never sent to the model, which
[#350](https://github.com/zazzcode/zazzles/issues/350) and
[#429](https://github.com/zazzcode/zazzles/issues/429) own, in the worktree `scan-issues-350-429`.

**What the owner decides now:** nothing is open. [N-1 to N-9 are answered](#answered).

**The next authorized steps** are the two cheap items, contract 20 written with `spec-builder`,
and the amendments of contract 09. No slice is built before its contract is reviewed and its
open questions are answered, and the owner merges.

## Appendix: the decisions of the first plan

The first plan numbered 45 decisions. Their text is in git at `e5306342e`.

| Old number | State now |
| --- | --- |
| 4, 19, 32 | Answered: the approach, the first slice and the order of this plan |
| 10, 18, 27, 40 | Answered: judged scans are approved. The list is 09's, in N-7 |
| 1, 31 | Answered on 2026-12-28, as N-3 and N-5 |
| 35, 42, 43 | Answered on 2026-12-28, as N-7 |
| 41 | Replaced by N-2, which is answered |
| 2, 3, 39 | Waiting for track 2: versions and proofs |
| 12, 14, 26 | Waiting for track 2: the wording, with T2-1 |
| 13, 15, 16, 21, 25 | No longer needed: there is no list of known exceptions, the count is a generated file, and the review shape is this plan's |
| 6, 17 | Asked again with contract 24 |
| 22, 45 | No longer needed: T1-4 moves the saved word as data, with equal output |
| 23, 44 | Waiting for track 2, with T2-6 |
| 24, 36, 37 | No longer in this plan: they go with the Feature issue on the PHP function lookup |
| 38 | Waiting for track 2: the meaning of the check of an encoding row |
| 5, 7, 8, 9, 20 | Deferred with the Twig path |
| 11 | Later, as before |
| 28 | Replaced by the download rule: each package is asked for |
| 29, 30 | Waiting for track 2: T2-4 and T1-11 |
| 33 | Open, outside this plan: #864 stays an issue |
| 34 | Waiting for track 2: T2-7 |
