# Declared facts · Implementation plan

**A plan · 2026-12-28 · Code Scan.** This is the second plan of the initiative
[Declared facts](index.md). It replaces the first one, which is in git at commit `e5306342e`.
A plan gives no permission to implement: the owner approves the plan and each specification
first. What is written, built or merged is recorded in
[the specification history](../../index.md#declared-facts).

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
  - [Adding roles across languages](#adding-roles-across-languages)
- [Track 2 · One change of behavior at a time](#track-2--one-change-of-behavior-at-a-time)
- [The existing contracts](#the-existing-contracts)
- [Deferred](#deferred)
- [The standards](#the-standards)
- [Findings metrics](#findings-metrics)
- [Centralization](#centralization)
- [S12 · Sample excerpts as regression fixtures](#s12--sample-excerpts-as-regression-fixtures)
- [Decisions for the owner](#decisions-for-the-owner)
- [Pull requests](#pull-requests)
  - [Parallel preparation for Track 1](#parallel-preparation-for-track-1)
  - [Two sessions after Track 1](#two-sessions-after-track-1)
  - [The hold on contract 25](#the-hold-on-contract-25)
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
| 1 | **Centralize the names** | "I also do not want any library or function names hard coded — this is what we built this [for]". "The idea was to centralize 'names' for functions and libraries in the Go data structure instead of scattered through the code." "And we would have a file (Go data structure) for each language" | The rows of each table, and for each move the words that left its reader ([centralization](#centralization)) |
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

These words define the accuracy goal. For the two DOMPurify records themselves
[the trial of 2026-12-28](21-package-evidence-in-requests.md#the-trial-of-2026-12-28) found a cause that is smaller than a
missing row.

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
| A name that was moved can be quoted in a reader again, and every check passes | [The names test](#enforcement-by-a-test-not-by-a-list) fails | The owner and the reviewer |
| Nobody knows which names were checked | Every row is unverified until it is checked, so the rows are the list of what still rests on a spelling | The owner and every reviewer |
| A library call that the scanner knows leaves a safe record in Review, because the request to the model does not show the import and the version that the scanner read | The request shows both, and a checked row says what the Protected rests on ([T2-1](#t2-1--the-demonstration-dompurify)) | A person who reads a report |

**If we leave it.** Each review of a reader finds one more name that decides by its spelling, and
each new library adds reader code. The Review pile stays where one row could decide a record.

## The approach: centralize first, tighten second

| | Track 1 · Centralize | Track 2 · Tighten |
| --- | --- | --- |
| What a pull request does | Moves existing name lists and `switch` arms, as they are, into the rows file of their language. The reader asks the table | Changes when one group of names counts: a binding by origin, a row checked against the real library, a repair of a wrong credit |
| Behavior | **None changes.** Scan output is byte-identical | One small change, chosen by the baseline |
| Acceptance | Mechanical: the output is equal, the moved names are quoted by no reader, and the words that left the reader are listed | A table of the records that moved, by [the rule for a change of track 2](#what-a-change-needs-from-contract-09) |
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
| A member of a module or package that the reader resolved | `childProcessModule(path)` and `NodeCommandCalls.Get("exec")`; `NodeTemplateEngines.Get(imp.module)` | `langjs/command_node.go`, `code_redirect.go` |
| A method of a receiver whose class the reader resolved | `jsIndependentResults["builtin:Date"]["now"]`; the receiver class of a Java binding | `langjs/call_effects.go`, `langjava/template.go` |
| A bare name of the language | `phpCommandOps["system"]`, then `f.builtin(qname)` | `langphp/calls.go` |
| The last member name, with no proof of the receiver | `mongooseReads["findById"]`, `sqlSinkMethods["query"]` | `langjs/authorization_reads.go`, `account.go` |
| A pattern, or a part of the spelling | `^(requests\|httpx)\.\w+$`; `strings.CutPrefix(q, "os.exec")` | `langpy/dangerous_calls.go`, `command.go` |

Beside a name a reader holds a contract constant of `analysispacks`, a parameter name, a saved
word, a role or a flag.

### The row and the table

The types, the lookup and the list of tables are stated once, as built, in
[contract 20](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup). The plan fixes
only this:

- **A row is a name as the reader matches it, and what the reader held beside it.** No field is
  added that no reader reads.
- **One table has one row type and one category,** and a reader asks its table directly.
- **Every row is `unverified` until it is checked.** The first slice with a checked row adds the
  field that says so, with a line that names the check.
- **The rows files are the owner's layout:** one file for each language in
  `scan/internal/analysispacks`, `declared_facts_<language>.go`, beside the shared
  `declared_facts.go`. A file is made with the first table of its language.
- **A member of a resolved module has a key of one part, the member.** The spellings of the
  module are a table of their own ([contract 22](22-js-module-operations.md#d-3--what-the-shared-code-gains)
  has the reason). A key of two parts is built with the first table that needs it, not before
  ([elegant before complex](../../../standards/design-principles.md#3-elegant-before-complex)).

<a id="the-tags-one-table-for-each-category"></a>

### Categories and roles

The owner chose categories so related operations can be found together.
**Each table has one language, one category and one role.** A category
can contain several tables. For example, a Python path operation and a
path transformation share the category `path` and answer different
questions. Use an existing family first and keep its spelling.

A shared category has one meaning across languages, written in lower
snake_case, for example `control_flow`. The Go constant is
`tagControlFlow`. Use an exported row type such as `PythonExitCall`
for the precise role. A tag groups rows for inspection. The reader asks
the specific table after it establishes the binding. Two consumers that
need the same answer for the same key share a lookup. Where the questions
differ, keep the answers independent even if the spelling is the same.
See the [design decision](../../../proposals/declared-facts-roles.md)
and [Scan agent guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name).

The example of the first slice: `declared_facts_python.go` holds the table `PythonCommandCalls`
of the category `command`, with `subprocess.run`, `os.system`, `os.popen` and 25 more. A person
who asks "which process calls of Python does the scanner know?" reads that one table.

- **The tag of a table is its category.** A test requires a family with an adapter for the
  language, or a documented category shared across families. [Contract 33](33-php-numeric-results.md)
  introduces the first such category for numeric results.
- **What a row states** follows from the row type of its table. Where a family later has names of a second sort, such as what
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

The owner asked for a fast scan and little indirection. The plan asks every slice for three
things, and [contract 20](20-python-command-calls.md#d-7--the-count-and-the-cost-of-a-lookup)
has how the first slice proves them.

- **One map read, no allocation,** for a lookup. A test fails on an allocation.
- **The scan is no slower.** No tool records the scan time of a sample today, so a slice
  measures it before and after. A slower median is a reason to look, not a hard limit.
- **One level of indirection.** The author of a reader asks a table where the code compared
  strings, and "go to definition" lands on the rows. A lookup goes through no interface, no
  registry and no kind at run time.

### Enforcement by a test, not by a list

The owner decided on 2026-12-28: "yes automatic test option A". The test is `TestReaderNames`.
What it fails on, what it prints and what it cannot see are stated once, as built, in
[contract 20](20-python-command-calls.md#d-6--the-names-test), and for a name of one word in
[contract 22](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word). The plan adds three things.

- **One search with every contract.** A table is often not the only place that quotes its names,
  and the test does not see every form. Every contract of track 1 attaches the search for each
  row name in its package, and lists every place that the search returns.
- **Its printed count does not become a gate.** The stricter gate is
  [an analyzer](#enforcement-by-an-analyzer), and the test holds until the analyzer covers a
  reader package.
- **The check that nothing new is unverified** compares two commits and belongs to
  [contract 09](09-findings-baseline.md#d-12--the-centralization-metric), not to a move of
  track 1.

### Enforcement by an analyzer

**The owner's direction, 2026-12-29:** "yes add the linter to the plan", and "I like linting
better than 'tests'. test would be fragile". So the analyzer is the planned enforcement of this
initiative. It does not exist yet. Until it covers a reader package, `TestReaderNames` holds
there. It is item 27 in [the table of contracts](#the-contracts-and-their-slices). It has no contract
yet.

**The rule, as a property of code and not as a list of names.** In a reader, a value that is
compared with the name of a callee or a library, switched on, used as a map key for it, or passed
to a matcher of it, comes from a table of declared facts: a row or a lookup of
`scan/internal/analysispacks`. It does not come from a string literal.

| It catches | It cannot catch |
| --- | --- |
| A name that was moved and comes back. A name that is new and no row. A prefix. A name compared in parts. The last three pass the test today ([contract 20](20-python-command-calls.md#what-the-names-test-cannot-see), [contract 22](22-js-module-operations.md#what-passes-the-names-test-after-the-change)) | A name inside a regular expression, and a name that is put together at run time. Those stay with the review |

**The form** is the standard one of the Go ecosystem: an `Analyzer` of
`golang.org/x/tools/go/analysis` over the typed syntax tree of the reader packages,
`scan/internal/lang*` and `parse`. It runs through `go vet -vettool` with a small binary under
`tools/`, and its tests use `analysistest` on small annotated files. Today the repository has no
Go analyzer: `tools/` holds `mdlint`, `docguard`, `prsize`, `testselect` and `context`, CI runs
plain `go vet` on the changed packages, and `go.mod` does not require `golang.org/x/tools`. So
the analyzer is one more tool beside those, one more step beside `go vet` in CI, and one new
module dependency, which its contract asks for.

**When.** It needs the places where a reader matches a name to be few and easy to recognize.
Each move of track 1 brings that about, because it replaces comparisons with literals by a
lookup. So its contract is written after the first moves of two or three languages are merged:
Python and JavaScript first, then PHP. It is turned on for one reader package at a time, when
that package's matching goes through its tables, with an explicit list of what remains, which
only shrinks. `TestReaderNames` is retired for a package when the analyzer is on for it.

**Risks.** If a "place where a name is matched" is defined too widely, the analyzer gives false
alarms on ordinary strings, so its contract defines those places narrowly and tests each with a
string that must pass. And the test and the analyzer must not hold two definitions of a name:
while both exist, the tables are the only source of names for both.

### Where the tag approach fails or is weak

The lead's claim was that a row which needs only a tag can hold every name, framework names
included. Tested against the code, it holds for names in tables and fails or costs more here:

| Case | Evidence | What follows |
| --- | --- | --- |
| **Behavior hidden in the spelling of a name** | `programArguments` in `langpy/command.go` reads `os.exec` and `os.spawn` as prefixes, then the letters `v` and `e` of the name. `commandCall` compares with `"subprocess.Popen"` to read positional options | The row must hold as data what the spelling said. The first slice does this, and it costs fields |
| **A `switch` in which each arm runs other code** | 37 `case` lines in `langphp/calls.go`, 62 each in `langjs/web_request.go` and `callable_summary_scan.go` | The arm's behavior becomes a small closed value in the row, and the reader switches on that. Where every name has code of its own, the name stays code and is counted |
| **A name inside a pattern** | `clientCall` in `langpy`; about 18 package-level patterns of `langjs`, such as `zodTypeOnlyRule` and `sequelizeStringType` | A pattern is built from the rows, or it stays and is counted |
| **A method name with no proof of its receiver** | `mongooseReads`, `sequelizeReads`, `sqlSinkMethods` | It can be centralized. It can never be `checked` before the receiver is bound. This is where the first plan's limit of about 1,600 of 3,492 occurrences now applies: to rows that can be checked, not to rows that can be moved |
| **A word that is a name and a word of the language** | `open`, `exec`, `get`, `join` | Such a place is listed with its meaning ([contract 20](20-python-command-calls.md#d-6--the-names-test)) |
| **A shared table with names of two languages** | `pathTransformKinds` in `scan/internal/parse` holds names of JavaScript and Python in one map | One file for each language would split it, and a split can change which name matches where. It moves last, with a decision |
| **Names that are data already** | 33 `ProtectionForm` rows and 91 operation contracts in `analysispacks`; `php_builtins.txt` | They are central but not in a rows file. Track 1 does not merge them. For the six packages of the XSS catalog, [contract 26](26-js-output-libraries.md#d-3--the-catalog-stays-the-source-of-its-six-names) decided it: the catalog stays their source, and their rows are made from it |

Only 143 package-level tables hold names, with about 1,320 quoted strings, some of them no names.
The inventory counted 3,492 occurrences. So well under half of the names move as tables. The
rest are arms and comparisons, which move one function at a time.

## The first slice: the command calls of Python

**Why we need this.** It proves the whole of track 1 on the smallest real case: the type, the
lookup, the rows file, a reader that asks, the names test and the proof that nothing moved. The
28 process calls of Python stand in a table of the reader already, so the move is mechanical,
and a row of this table only makes a record of the family `command`, so no row can wrongly mark
anything Protected.

[Contract 20](20-python-command-calls.md) is its record: what moves, every place that quotes a
name, the rows, the tests and the proof. Two things that its planning found hold for every later
step, and [the roadmap](#track-1--the-roadmap) makes them rules:

- **A table is not the only place that quotes its names.** The reader read the spelling of four
  names at other places and held 16 of the 28 again in a second list.
- **An equal output is not enough.** No fixture and no sample ran the code for most of the 28
  names, so a test that is green on the base comes first.

## Track 1 · The roadmap

Ordered by names moved for each pull request and by risk. **How the counts were made:** a script
of 2026-12-28 counted the quoted strings in the package-level tables of each reader at this
commit. They are upper bounds, because a table can hold words that are no names. Counts marked
"inventory" are occurrences from the
[inventory](../../../evaluation/unread-code-facts-inventory.md) at `f726a044b`.

| Step | What moves | Names | Risk | Needs |
| --- | --- | ---: | --- | --- |
| T1-1 | [The command calls of Python](#the-first-slice-the-command-calls-of-python) | 28 | Low | Nothing |
| T1-2 | JavaScript: the calls of `child_process` and `fs`, and the spellings of the two modules ([contract 22](22-js-module-operations.md#d-1--the-73-literals-and-what-replaces-each) lists every place) | 36 | Low. It decides how far the names test reaches for a name of one word | T1-1 |
| T1-3 | JavaScript: what an output library and a template engine do ([contract 26](26-js-output-libraries.md#d-1--the-46-literals-and-what-replaces-each) lists every place) | 16 module names in 23 rows | Low for the output, which is equal. Ten of the rows lead to a credit, and none is checked | T1-2 |
| T1-4 | PHP: `phpCommandOps` with 6 names, read at two places, with four of them again at two places of `summary_witness.go` and `shell_exec` in `flow.go`; and the 33 builtins that credit, each with its saved word as data | 39 names; 105 occurrences of the 33 in 12 files | Medium: `switch` arms. Byte-identical, so the first plan's question about selectors is gone | T1-1 |
| T1-5 | Python: the other operation tables. `pyDirectoryOps` 44, `pyNetworkClients` 30, `pyModeledPathCalls` 21, `pythonRedirects` 18, `pyPathlibOps` 18, `pyArchiveOpens` 18, and the list in `dangerousNames` | About 200 | Low | T1-1 |
| T1-6 | JavaScript methods on resolved receivers ([contract 36](36-js-independent-results.md)) | 53 methods on seven receivers | Low. The `independent_result` category | T1-2 |
| T1-7 | JavaScript: method names with no proof of the receiver, such as the finders of Sequelize, Mongoose and Prisma; and `storePackages`, a table of database packages with one row | About 80 | Low to move. None can be `checked` before its receiver is bound | T1-6 |
| T1-8 | Java: `requestMethods` with 74 strings, and the bindings by receiver class | About 100 | Medium: neither the golden fixtures nor the eight samples hold Java, so the equal output proves nothing here. A test that is green on the base comes first. The first framework tag, for an input | T1-2 |
| T1-9 | The arms and comparisons, one large function at a time, the largest first | 1,849 less the tables above, inventory | Medium. Each needs its behavior as row data | The steps above |
| T1-10 | Framework names: entries, inputs, access rules, data models, settings | 957, inventory | Medium. New tags, each seen by the owner | T1-8 |
| T1-11 | The shared tables of `parse` | 86 strings | Medium. The split by language | A decision |
| — | Words of a language and of public standards | 686, inventory | They are no names of a library. They stay | |

**What these moves prepare.** Each one makes the matching of its reader go through a table, which
is what [the analyzer](#enforcement-by-an-analyzer) needs before it is turned on for that reader.

**Two rules for every step,** from the review of this plan. Its contract attaches the search for
each row name in the package and lists every place. And where no fixture and no sample runs the
code that a move replaces, a test that is green on the base pins that code first.

The contract of each step is in [the table of contracts](#the-contracts-and-their-slices).
[Contract 28](28-php-builtins.md) starts T1-4 with process calls, encoders, shell quoting
and type predicates. It includes the matching shell quoting function that the original
inventory omitted. [Contract 34](34-php-digests.md) centralizes six PHP digest names
in T1-4. Only the two unary helpers enter the call index.
[Contract 29](29-python-path-calls.md) starts T1-5 with directory
and archive calls. [Contract 30](30-php-predicates.md) continues T1-4 with six array
and file predicates. [Contract 31](31-python-destinations.md) continues T1-5 with Python
clients and redirects. [Contract 32](32-python-path-tables.md) moves the remaining
four path tables in T1-5. [Contract 36](36-js-independent-results.md) covers the
three JavaScript readers of the same receiver and method pairs in T1-6.
[Contract 37](37-js-model-finders.md) starts T1-7 with
the different lists of JavaScript model finders.
[Contract 38](38-js-store-packages.md) covers the JavaScript
database package table in T1-7.
[Contract 39](39-js-prisma-methods.md) covers the two
Prisma method tables in T1-7.
[Contract 40](40-js-model-writes.md) covers model and
collection writes in T1-7.
[Contract 41](41-js-sql-methods.md) covers SQL
method names in T1-7.
[Contract 42](42-java-servlet-methods.md) covers Java
servlet request methods in T1-8.
[Contract 43](43-java-receiver-names.md) covers two Java
receiver bindings in T1-8.
[Contract 44](44-java-instance-methods.md) covers three Java
instance methods in T1-8.
[Contract 45](45-java-static-bindings.md) covers Java
static binding names in T1-8.
[Contract 46](46-php-string-transforms.md) covers a group
in the PHP call switch in T1-9.
[Contract 47](47-php-string-calls.md) covers six names
in the PHP call switch in T1-9.
[Contract 48](48-php-file-calls.md) covers six file names
in the PHP call switch in T1-9.
[Contract 49](49-php-mysqli-calls.md) covers MySQLi names
in the PHP call switch in T1-9.
[Contract 50](50-php-callbacks.md) covers PHP callbacks in T1-9.
[Contract 51](51-symfony-inputs.md) covers Symfony input methods in T1-10.
[Contract 66](66-php-doctrine-setters.md) shares one T1-9 comparison
for Doctrine setters on two PHP receivers.
[Contract 67](67-php-doctrine-builder.md) keeps the T1-9 argument ranges, roots
and function selection for 21 PHP Doctrine builder methods.
[Contract 68](68-php-doctrine-dbal.md) keeps the T1-9 receiver, result and
startup decisions for twelve PHP Doctrine DBAL methods.
[Contract 69](69-php-doctrine-orm.md) keeps the T1-9 receiver, parameter, result
and startup decisions for 21 PHP Doctrine ORM methods.
[Contract 70](70-php-doctrine-finders.md) keeps the T1-9 distinction between
five complete PHP Doctrine finder names and two prefixes with a field suffix.
[Contract 71](71-php-doctrine-receivers.md) separates the T1-9 class and repository
decisions from the special manager property and exact storage methods.
[Contract 72](72-php-mail-arguments.md) uses one T1-9 answer for the
argument list of each PHP mail method. The reader keeps the spelling
and evidence for every value.
[Contract 98](98-php-account-sources.md) uses one T1-9 lookup for the nine
PHP account sources. The reader keeps argument handling and call order.
[Contract 73](73-php-invocation-order.md) keeps the T1-9 order for
selecting a method when an object stands for a function.
[Contract 74](74-symfony-properties.md) keeps the seven T1-10 request
properties separate from methods and bag drivers in PHP and Twig.
[Contract 52](52-python-final-names.md) covers the remaining Python names for function selection in T1-5.
[Contract 53](53-python-framework-calls.md) covers qualified Python framework calls in T1-10.
Each remaining outline gets a fresh count at its base when its
turn comes. The number of names determines the order of T1-9 to T1-11.

[Contract 35](35-php-content-effects.md) uses the PHP content catalog for
the remaining four names in the T1-4 estimate. The two other functions in
that catalog keep their existing behavior and owner.

### Adding roles across languages

[Contract 99](99-python-qualified-decoders.md) uses the existing
`content_effect` category for five qualified Python decoder calls.
All five transfer argument content. The query checks use narrower
sets, and only `unquote` and `unquote_plus` also appear in the
[Python path table](32-python-path-tables.md).

Michael chose `entry` for names that register or expose a handler.
[Contract 61](61-java-http.md) uses the category for Java class and
method annotations and servlet handler names. The request fields
stay under `input`. The reader keeps separate walks for controller
and servlet declarations because the stopping conditions differ.
The Java registry in the preceding change remains usable on its own.

Michael chose `name_resolution` for names used to decide which
definition a reference can select. [Contract 60](60-java-object-methods.md)
uses `JavaObjectMethod` for names where the Java reader considers a
possible inherited overload. The definition and receiver checks stay
with the Java reader. This addition can land independently.

[Contract 97](97-js-path-operations.md) uses the `path` family for
eight operations on the Node path module. Both import aliases and
member calls use the member name. The four module spellings answer
a separate question. A reference to the module can stand on its own.

[Contract 93](93-js-builtin-objects.md) uses `name_resolution` for
the seven JS/TS objects that can identify a builtin receiver.
`language_global` identifies a name that the language or its runtime
supplies without an import. Michael approved two independent tables
under this category. [Contract 94](94-js-summary-globals.md) lists
ten globals that a callable summary may read as constants.
[Contract 95](95-js-page-globals.md) lists the 32 language and
Node globals that the page reader recognizes. `Boolean` belongs
to both of those lists.
`Infinity` and `NaN` belong only to the first.
Both global checks keep their binding rules. Only the summary
lookup also checks writes.

Michael approved [`language_root`](96-python-language-roots.md) for the first component of a name
that a reader treats as a builtin or standard library name when
ruling out a framework interpretation. Use one Python table for
`os`, `io`, `shutil`, `pathlib`, `posixpath`, `glob`, `subprocess`,
`re`, `functools`, `threading`, `logging`, `tempfile`, `open` and
`print`. The [route reader](../../../../scan/internal/langpy/general_routes.go)
checks the written or qualified root. The
[request reader](../../../../scan/internal/langpy/general_entries.go)
keeps names such as `os.request` intact. A match does not establish
an import or binding. Only the four [client roots](90-python-client-modules.md)
also identify modules for the assigned client object index.

Michael approved `setting` for a name that identifies a configuration
option. [Contract 63](63-java-annotation-elements.md) uses one Java
role to distinguish the default annotation element from three
context-specific aliases. The caller decides which alias applies
and handles missing arguments and competing values.

Michael chose `control_flow` for names a reader uses to decide whether
execution can continue. [Contract 54](54-control-flow.md) applies the
pattern to Python first. It leaves all existing tables in place.
[Contract 55](55-js-exits.md) separates the two exit decisions in the
JavaScript and TypeScript reader from the narrower destination check.
[Contract 56](56-php-exits.md) shares PHP call membership after each
caller prepares its key. Only the bare expression uses a single name.
[Contract 57](57-python-callbacks.md) separates callback names from
the attribute spelling checked before qualification. Builtins, thread
construction and WSGI keep their own subsets.

Michael chose `receiver_read` for methods the reader treats as leaving
the receiver unchanged when counting writes. [Contract 58](58-js-receiver-reads.md)
belongs to T1-7 because the method name is enough for this decision.
The eight names also used in callback checks keep both roles.
[Contract 59](59-js-callbacks.md) uses the same eight spellings in
the JavaScript and TypeScript callback table. Membership leaves the
earlier timer, browser and project binding checks in the reader.

On 2027-01-01 Michael approved two more Track 1 categories.
These decisions preserve the questions the readers already ask.

- `client_module` identifies a module root the reader treats as an
  HTTP client library. The approved Python roots are `requests`,
  `httpx`, `urllib` and `urllib3`. The [route reader](../../../../scan/internal/langpy/general_routes.go)
  excludes client calls from route registration and tracks names
  assigned client objects, such as `session = requests.Session()`.
  The [request reader](../../../../scan/internal/langpy/general_entries.go)
  leaves `urllib.request` intact when interpreting framework request
  names. Keep the language module list separate. The distinction
  is independent of the model–view–controller (MVC) pattern.
  Another language could reuse the category for the same question
  with its own names and binding rules.
- `receiver_write` identifies a method the reader treats as changing
  a collection's contents. In `items.append(value)`, `items` is the
  receiver. Keep the ten [Python methods](../../../../scan/internal/langpy/path_guards.go)
  and eleven [JS/TS methods](../../../../scan/internal/langjs/path_modeled.go)
  in separate sets. A miss in `receiver_read` does not establish a
  write. Keep Python's [stored argument](../../../../scan/internal/langpy/call_effects.go)
  lookup separate. It selects argument zero for `append` and `extend`
  and argument one for `insert`.

[Contract 75](75-js-logger-methods.md) keeps the T1-7 JavaScript
logger memberships under `logging`. Only the six overlapping
spellings are shared with the independent middleware set.

[Contract 76](76-python-logger-methods.md) groups the two T1-5
Python logger lists with their T1-9 comparisons under `logging`.
The qualified fallback excludes `warn`. Package chaining still
uses the full set after the factory check.

[Contract 77](77-express-verbs.md) puts the ten exact T1-10
Express verbs under `entry`. Keep the raw spelling for chains
and the separate interpretation of a computed index.

[Contract 78](78-next-methods.md) keeps the seven T1-10 Next.js
exports under `entry`. Analysis uses method priority and the inventory
keeps source order.

[Contract 79](79-python-http-verbs.md) uses `entry` for seven T1-10
Python HTTP verbs. Only the general reader uses their priority.
Flask-RESTX resource methods keep their declaration order.

[Contract 80](80-python-route-selectors.md) puts the nine T1-10
Python registration selectors under `entry`. Keep the separate
rules for decorators, generated routes and `add_url_rule`.

[Contract 81](81-python-url-patterns.md) separates qualified Python
URL pattern calls from includes under `entry` in T1-10. The reader
keeps the rules for paths, prefixes and registration.

[Contract 82](82-python-log-options.md) groups the three keyword
options under `logging` in T1-5 and T1-9. The reader keeps the
separate rules for traceback, identifiers and package fields.

[Contract 83](83-js-log-options.md) groups the eleven JS/TS
logger options under `logging` in T1-9 and T1-10. The Pino member
check shares a spelling and keeps its own binding rule.

[Contract 84](84-morgan-formats.md) groups the five predefined
Morgan formats under `logging` in T1-10. The reader still checks
a custom format for `:url` only after an exact miss.

[Contract 85](85-python-class-names.md) uses three Python roles
under `name_resolution` in T1-9. A decorator name, its module
and a base class module answer different questions. Selection
and binding remain in the reader.

[Contract 86](86-python-regex-flags.md) applies `setting` to
Python regular expression flags in T1-10. The reader keeps
the written names in order and appends one letter per match.

[Contract 87](87-js-web-collection-methods.md) uses `input` for nine JS/TS
request collection methods in T1-10. Receiver checks, keys,
binding and source records stay in the reader.

[Contract 88](88-js-web-awaitables.md) keeps the nine qualified
names for awaited request reads in a separate JS/TS `input`
role in T1-10. Both callers keep their own transfer rules.

[Contract 89](89-js-upload-fields.md) uses `input` for two JS/TS
upload fields in T1-10. The callback walks share an order.
The reader keeps the separate sort for recorded dependencies.

Each reader gets its own inventory and tests before any moves.

| Reader | Next application | What stays in the reader |
| --- | --- | --- |
| Python | Share the four qualified names between the statement and import checks. | Statement kind, binding, shadowing and source declarations |
| JavaScript and TypeScript | Check Node's `process.exit` separately from the five imported navigation names. Keep the approved 18 receiver reads and 26 callbacks in distinct roles. | Global receiver, module, aliases, local declarations and the independent write and callback decisions |
| PHP | Check the named forms of `exit` and `die` across control flow, response and output handling. | Case handling, arguments, bare forms and the parser's `exit_statement` |
| Java | Exercise the existing servlet rows and 80 controls. Use the pattern for remaining entry, input and logging names. | Receivers and statement syntax, including returns, throws and loop exits |
| A future Go reader | Start only when a reader can establish a binding and has its own contract. | Builtin shadowing and package resolution |

Treat syntax and internal labels separately from library names. Require
a new contract for any behavior change. Keep the [names analyzer](#enforcement-by-an-analyzer)
as separate item 27. Its dependency and CI work stay on hold. Retain the
existing scoped checks and recount the merged inventory by meaning.

### The answer for JavaScript and TypeScript

The owner asked: "are there any good applications for this new feature for any of our TS/JS
apps?" Yes, in both tracks.

- **The best first moves** are T1-2 and T1-3: names that are bound by an import today,
  with no receiver problem.
- **The receiver problem comes first** for T1-7 only, and only for checking those rows.
- **What can change a finding** on Juice Shop, vuln-nextjs or oss-oopssec-store is in track 2:
  [the DOMPurify demonstration](#t2-1--the-demonstration-dompurify), then
  [the builtins, the control helpers and the hidden names](#the-ordered-list).

## Track 2 · One change of behavior at a time

**Why we need this.** Track 1 moves no record. Goal 2 is met only here. Each item lands alone,
with the table of the records that moved and, where a record moved, a judged checkpoint.
See [the two sessions after Track 1](#two-sessions-after-track-1) for what can run in parallel.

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

**The cause is in the request.** The first draft of this plan said that two gaps block the
records. That was wrong, and the review of the plan corrected it: the policy lists no blocking
gap for either record, and `script-context.js` carries the same kinds of gap and is Protected.
The report shows the gaps under "blocking evidence" because `p5_explain.go` lists every gap when
the policy has none. The cause is in the code.

- The questions ask the model to verify the import, the binding and the version of the library.
- The request shows neither. `recordXSS` in `scan/internal/langjs/xss_response.go` adds the
  import lines of the packages on the path only where the protection is `unknown`. Where the
  scanner knows the call and records `sanitized`, the evidence that its own fact rests on is
  left out.

**[The trial of 2026-12-28](21-package-evidence-in-requests.md#the-trial-of-2026-12-28)** is
recorded in contract 21: its six requests, the answers, and what it did not test. The rule on crediting is not needed for these two records: the policy for
XSS already credits the fact `sanitized` when the model agrees.

**What followed: T2-1 is two changes.**

- **The evidence in the request.** Where the scanner proves the import and the exact version of
  a package on the path, the request shows both, and the scanner says nothing about what the
  package does. [Contract 21](21-package-evidence-in-requests.md) is its record, with its
  probes, its checkpoint and its questions for the owner.
- **The checked rows.** The library is run at stated versions, the row is `checked`, a release
  outside the checked range is no longer credited, and the report says
  [what the Protected rests on](#what-a-protected-rests-on). It brings the two rewritten
  sentences and [the download rule](#the-download-rule). It is an outline:

| The build of the checked rows needs | State |
| --- | --- |
| The names | They are data already: the XSS catalog in `analysispacks` has rows for `dompurify` and `isomorphic-dompurify`, and no file of `langjs` quotes either name. T2-1 finds its two rows in the table of T1-3, `NodeOutputLibraries` |
| The proof of the import | It exists: `verifiedOutputProtection` reads the import table, `shadowed` and `bindingReassigned` |
| The version | `packageVersion` and `exactVersion` in `xss_versions.go` read the version that a file resolves to. For pnpm they read the dependencies of an importer and nothing behind them, so the checked rows need a reader of the version of `dompurify` behind the wrapper |
| The check against the real package | A script runs `sanitize` of both packages in Node on a set of payloads. The source of the wrapper is read to show that its `sanitize` is DOMPurify's, with a window from `jsdom` |
| The downloads | `dompurify`, `isomorphic-dompurify` and `jsdom` with what it needs are approved ([answered](#answered)), into the scratch folder |

Both changes are in [the table of contracts](#the-contracts-and-their-slices).

### The rule on crediting

Decided by the owner on 2026-12-28: "yes, a checked row with a proven origin may credit". A row
may credit a protection from code that the scanner did not read only when all of these hold:

1. **The origin is proven,** never the spelling: the reader shows where the name comes from.
2. **The row is checked** against the real library or language at stated versions, and the check
   is recorded and can be repeated ([the download rule](#the-download-rule)).
3. **For a package, the version that the project locks is inside the checked range.**
4. **Never from a model answer at scan time, and never from a file of the scanned project.**

**What the rule does not say yet.** It is about a row that credits. It does not say what holds
when evidence in a request moves a record to Protected on a row of a catalog that credits today
and is not checked. That is [an open question](#needed-now).

Today's credits that do not meet these are the known exceptions. They are counted, not hidden:
an unverified row of a table that can credit, and before its move a name that a reader still
quotes. Nothing may be added to them: a reviewer refuses a new name in a reader, and a new row
must arrive `checked`. The two sentences of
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

**So a slim contract returns in place of the first plan's 03.** It holds the saved reference on the record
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
where its contracts stand, although its count is the second largest: most of it waits for #864.
T2-10 to T2-12 and T2-14 are repairs and are listed where they were found.
See [the hold on contract 25](#the-hold-on-contract-25) for T2-10 and the
separate T2-13 observations. The evidence column says how each number is known.

| Item | What it changes | Records it can decide | Evidence | Needs | Contract |
| --- | --- | --- | --- | --- | --- |
| **T2-1** | [DOMPurify](#t2-1--the-demonstration-dompurify), as two changes: the evidence in the request, then the checked rows | 2, vuln-nextjs | The records are measured. For the mechanism, see [the trial of 2026-12-28](21-package-evidence-in-requests.md#the-trial-of-2026-12-28) | See [the table of contracts](#the-contracts-and-their-slices) | 21 and 23 | |
| **T2-2** | Rows for the builtins of JavaScript that convert or parse: `Number`, `JSON.parse`, `Object.fromEntries` and the like. Some records move toward a finding, not toward Protected: a result that keeps the structure of the request helps the model confirm | Not known. 29 Review records of vuln-nextjs and 11 of Juice Shop **name** such a call. That is no count of records that it blocks: by the reviewer's count, of 30 NoSQL records with such a gap 19 stopped at "Protection would rest on code the scanner did not follow itself" and 11 at a weak answer. A row removes neither by itself. The first is what the rule on crediting now allows for a checked row | The naming is measured on saved reports. What a row would do to a record was not tried | The trial of T2-1, contract 24, and the proof that a name is the builtin | New |
| **T2-3** | The control helpers: `nodeControlHelperGaps` leaves out a gap for some calls, which can lead to a wrong Protected | None on a sample. It repairs a wrong credit | **Reproduced offline on 2026-12-28, for Fastify hooks.** A `JSON` that the module declares itself, and unread helpers that are spelled `trim`, `replace`, `slice`, `substr` or `substring`, lose the gap `http_hook_unresolved`. No sample is affected. Two further defects were found in the Express reader | Nothing here. The owner approved filing the three as issues, and they are with the comparison work in the worktree `scan-comparison-launch` | None here |
| **T2-4** | Hidden names in JavaScript ([#808](https://github.com/zazzcode/zazzles/issues/808)): six forms of a name that is bound again and still trusted | None known on a sample. It repairs wrong credits | Stated by the issue. No sample is known to have a case | T2-2 uses its proof | New |
| **T2-5** | **Not in this plan.** The proof of where a PHP function name comes from ([#809](https://github.com/zazzcode/zazzles/issues/809)) follows the rework of the PHP reader's function lookup, which the owner moved to a Feature issue on 2026-12-28 | It withdraws wrong credits. No Review record | [Why](#the-php-function-lookup-is-a-feature-issue) | That issue | None here |
| **T2-6** | The PHP builtins become `checked`, and the wrong credits of [#860](https://github.com/zazzcode/zazzles/issues/860) and [#861](https://github.com/zazzcode/zazzles/issues/861) are repaired | It withdraws wrong credits | Read in code and run with the builtin. Not reproduced by a scan | T1-4. It waits for the Feature issue on the PHP function lookup and for #809, which is built after it | To write anew when it starts. The first plan's 08 is in git at `75f739b9a` |
| **T2-9** | **The named target for PHP:** on vuln-symfony 14 XSS records went from Protected to Review between the saved report and the fresh run, with the reason that the markup before the field does not establish where the escaped value appears | 14, vuln-symfony. By the first plan's count a checked row alone gives back about 2, and [#864](https://github.com/zazzcode/zazzles/issues/864) about 7 more | Measured on the fresh run. The cause is likely [#788](https://github.com/zazzcode/zazzles/pull/788). **Not bisected** | #864, which is outside this initiative, then the Twig path | [Deferred](#deferred). To write anew |
| **T2-10** | Python’s positions for `executable` and `shell`. For example, `subprocess.Popen` takes `close_fds` at position 7 and `shell` at 8. The reader treats position 7 as `shell`. | To establish in the revised contract. Account for each changed record. | Review of #899 and [the reviews of #921](#the-hold-on-contract-25) | Track 1 complete and merged. Revised contract, independent review and owner decisions before implementation. | 25 · Held |
| **T2-11** | Wrong facts of the JavaScript reader that the review of [contract 21](21-package-evidence-in-requests.md#13-implementation-and-review-change-log) found, each with programs | Not known. Each can give a wrong Protected today | Run by that reviewer | An issue for each | Outline |
| **T2-12** | Three odd readings of the JavaScript reader that T1-2 kept: `node:fs/promises` does not count as a module that only a server can load; the text of the observation NX-BP-05 depends on map order when a file imports two such modules; and `readFileSync` of `fs/promises` counts as a read of a file. **And five that T1-3 kept, which give no wrong Protected:** a direct call of any named import of `marked` is read as the conversion to markup; `handlebars.render` counts as an engine that makes a page, and Handlebars has no `render`; the catalog takes `he.encodeHTML`, `he.escapeHTML` and `entities.escapeHTML`, which the packages do not export; `lodash.template` gives two names of one operation; and the reason of `ineffective` names both `marked` and `sanitize-html`, whichever the path has | None known on a sample | The first three are read in the code ([contract 22](22-js-module-operations.md#10-open-questions)). The five are shown by programs ([contract 26](26-js-output-libraries.md#10-open-questions)) | 22 and 26. The first is a separate Track 2 change under [the owner’s decision](#answered) | Outline |
| **T2-14** | **Wrong facts of the JavaScript reader that contract 26 kept.** In each the record says `encoded` or `sanitized` for a value that no code encoded or sanitized. (1) A direct call of any named import of `sanitize-html` or `escape-html` counts as the sanitizer or the encoder. (2) So does any member after a named import of a listed member, as `sanitize.anything(value)` of `isomorphic-dompurify`, or `encode.anything(value)` of `he` or `entities`. (3) `new SafeString(value)` with `SafeString` bound by its own name from `handlebars`, or `new handlebars.SafeString(value)` with `handlebars` bound by its own name from `hbs`, is `encoded` in a page of Handlebars, which does not escape it. (4) A member of a member, as `m.other.renderFile`, counts as the engine that Express is given. (5) So does any named import of `ejs-locals` | Not known. Each can give a wrong Protected today | Run by the writer and the reviewer of contract 26 ([contract 26](26-js-output-libraries.md#10-open-questions)) | An issue for each | Outline |
| **T2-7** | Framework calls of Python: `get_object_or_404`, `objects.filter` | Up to 10, vuln-django-play-plus | Measured on a saved report | T1-10 for the tag, and a decision | Outline |
| **T2-8** | [The trial](#the-trial): the model reads the source of an unread callee | It measures goal 4 | Not run | T2-1 | Outline |

**The count of this list, in one place.** T2-12 is not in it. Of its readings from contract 22,
two are about a practice observation, which is not sent to the model, and the third needs a call
that Node does not have. Its five from contract 26 give no wrong Protected, and one is counted
when a contract takes it up. Nine items can move a record: T2-1, T2-2, T2-4, T2-6,
T2-7, T2-9, T2-10, T2-11 and T2-14. T2-1 is two changes, so there are **ten changes** that can each
need a judged scan. T2-3 and T2-5 are not built here, and T2-8 is a trial that rides on T2-1.
The ceiling of paid requests in [contract 09](09-findings-baseline.md#d-3--offline-and-judged)
is computed from this number, which is stated nowhere else.

**Review records that name an unresolved library or builtin call in their blocking evidence,**
from the [verified census](#the-gap-census): vuln-nextjs 29, vuln-django-play-plus 4 and 10 with
framework calls, vulnapp-python 0 and 2 with framework calls, and none on Juice Shop,
vuln-symfony, DVWA and ThreatByte. [The census says](#the-gap-census) why this is an upper bound
and not a count of blocked records. So the accuracy pattern is to be looked for in JavaScript
first and in Django second.
[Contract 21 counts](21-package-evidence-in-requests.md#d-2--the-scope-of-the-first-deliverable)
the candidates for showing package evidence, and Python is the next one. In PHP the gain is correctness, and the 14 records of T2-9.

### The cheap items first

The owner: "do cheap items first but we will do all". Both cheap items were done on 2026-12-28.
Neither changed the scanner.

| Item | What it cost | What it settled |
| --- | --- | --- |
| The trial of T2-1 | Six requests | See [the trial of 2026-12-28](21-package-evidence-in-requests.md#the-trial-of-2026-12-28) |
| T2-3, the fixture that reproduces it | Offline scans | The suspected wrong credit is real for Fastify hooks, and no sample has it. The owner approved filing it with two further defects, and the comparison work in the worktree `scan-comparison-launch` has them |

Everything else follows in [the order of work](#the-order-of-work). The 14 records of
vuln-symfony are the largest known loss, and their repair is
[#864](https://github.com/zazzcode/zazzles/issues/864), outside this initiative.

### The trial

Arm M of the proposal asks whether the decision model, reading the source of a called function,
can replace a row. It is the measure of goal 4, and it has not run. It rides on the checked rows
of T2-1, where the source of both packages is on the computer
for the check anyway: the same two records, once with the row and once with the source in the
request and no row. The requests are within the approved judged
scans. It works only where the source of the package is there to read.

## The existing contracts

The first plan had nine contracts. Seven of them, 01 to 06 and 08, were written for the replaced
design and are **not in the tree.** They were removed so that a reviewer of the pull request
reads what is being built. Each can be read in git at `75f739b9a`, under
`.zazz/specifications/initiatives/scan-declared-facts/`, with the file name of the table.

| Contract of the first plan | File at `75f739b9a` | State now | What replaces it |
| --- | --- | --- | --- |
| 01 · The table and the lookup | `01-table-and-lookup.md` | Superseded | Contract 20, the first slice. Its kinds, proofs and check script stay a reference for the first `checked` rows |
| 02 · The standard and the list of known exceptions | `02-standard-and-known-exceptions.md` | Superseded. The list of 462 places is not built | The unverified rows and the names test. The rewritten sentences land with the first checked crediting row |
| 03 · The saved fields, both readers and the report | `03-saved-fields-and-readers.md` | Superseded in this form | A new, slim contract for [what a Protected rests on](#what-a-protected-rests-on): the saved reference on the record and the line of the report. It is written before the first checked crediting row |
| 04, 05, 06 · The Twig path | `04-twig-lock-proof.md`, `05-twig-names-leave-the-reader.md`, `06-encore-rows.md` | Deferred | Nothing yet. If the Twig path reopens, its contracts are written anew from this plan |
| 08 · The builtins of PHP that credit, as rows | `08-php-builtin-rows.md` | Waits for track 2: T2-6 | Written anew from this plan when it starts. T1-4 moves the 33 names first with no change of behavior, so the new contract only checks rows and repairs the two issues |

One contract of the first plan is in the tree:
[09, the baseline, the census and the sample fixtures](09-findings-baseline.md). Its pass rule is
the only pass rule of the initiative. It is in [the table of contracts](#the-contracts-and-their-slices).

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
> file of its language. A reader MUST NOT quote such a name. A row is the known answer for a
> name. It MUST NOT be needed to find a weakness.

That is its substance. The text that lands, with what the test does not enforce, is in
[contract 20](20-python-command-calls.md#d-9--the-rule-in-the-standard).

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

- **The decided share** is the records that are not in Review, of all records, for each sample
  and each language group. [Contract 09](09-findings-baseline.md#d-4--the-metrics-defined)
  defines it and reports it first.
- **The condition.** A decided record counts only when it is right. A wrong Protected or a wrong
  Confirmed is worse than a Review. That is
  [the pass rule](09-findings-baseline.md#d-5--the-pass-rule-the-gains-and-how-each-is-computed).

#### The fresh run of 2026-12-28

The lead ran a judged scan of the eight samples on 2026-12-28, with scanner code equal to `stage`
at `fb85dfe7b`, `gemini-decision-1` and 1,004 requests. It is kept outside the repository, with
its tables in a `report.md`. **This table is the record of that run.** The first number of each
pair is from the saved reports of the scanner at `676776b3d`.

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

**This run is not the baseline of contract 09,** which takes its own. Until then it is
[the judged base of a change of track 2](#what-a-change-needs-from-contract-09).

### The scale, said plainly

In the fresh run 1,128 of 1,930 records are in Review.

- **913 of them were never sent to the model.** 531 are observations about input validation, of
  which 530 were not sent. 135 are about the flow of a rendering, 81 about outbound requests and
  43 about one log line. No fact about a callee moves these.
- **The next groups:** 53 NoSQL records that were judged and stayed in Review, and 31 SQL
  records of DVWA that rest on the unresolved value `$_DVWA`. Of the 53, 29 stopped because the
  answer was not strong enough. **The other 24 stopped because "Protection would rest on code the
  scanner did not follow itself".** That is the reason which the rule on crediting now allows a
  checked row to lift, so these 24 are the group that matters to T2-2.
- **What a fact about a callee can move** was counted on the older saved reports of seven
  samples, in [the census](#the-gap-census): 334 of 985 Review records, of which 61 name a
  library or a builtin and 33 show that call in their blocking evidence. That is an upper
  bound: [29 of the 33 are no blockers of the policy](#the-gap-census).

So this initiative can decide at most tens of the 1,128 records.
Each one is a record that a person no longer reads. It is not the larger lever.

**The larger lever is outside this initiative, and it has started.** The records that were never
sent are the subject of [#350](https://github.com/zazzcode/zazzles/issues/350) and
[#429](https://github.com/zazzcode/zazzles/issues/429). It changes what is sent to the model and
which outcomes exist, not where names live. The owner created the worktree `scan-issues-350-429`
for it, so it runs beside this plan and not inside it, as the initiative
`scan-review-finding-reduction`. It can use the same baseline and the same headline number.

### The samples

The eight samples of [contract 09](09-findings-baseline.md#d-2--the-sample-set), as in the table above.

### The gap census

A saved report names the unread callee in the detail of a gap, so the census is a script over
`findings.json` and needs no change of the scanner. It was measured on 2026-12-28 **on the saved
reports of the scanner at `676776b3d`, not on the fresh run,** and verified independently. Every
number of this table and every count by callee in this plan is from those reports. Contract 09 [makes it again](09-findings-baseline.md#d-6--the-census) at its base.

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
| Each pull request of track 1 | The names that moved, the words that left its reader and those that came, the equal output, and the scan time. **No judged scan:** an equal output sends equal requests | No |
| Each change of track 2 | The table of records that moved, by [the rule for a change of track 2](#what-a-change-needs-from-contract-09), with the decided share first | Where a request changes |
| The baseline, and the verdict for a language group | As [contract 09](09-findings-baseline.md#d-10--the-checkpoint-procedure) states | Yes |

The request budgets are stated once each: the scans of the initiative and their ceiling in
[contract 09](09-findings-baseline.md#d-3--offline-and-judged), and the probes and the scan of
the package evidence in
[contract 21](21-package-evidence-in-requests.md#d-8--the-checkpoint-and-the-pass-rule).

### Who reads a key

The agents that write rows, readers and fixtures never open an answer key. One evaluator, who
writes no row, scores the judged runs and reads the moved records
([contract 09](09-findings-baseline.md#d-8--who-reads-a-key)).

## Centralization

It is goal 1 and the first measure.

- **The measure** is the rows of each table, and for each move the words that left its reader.
  The number that the names test prints is no count of names, and
  [contract 20](20-python-command-calls.md#d-6--the-names-test) says why.
- **Each pull request of track 1 reports** the names that left, the names that it leaves in the
  reader with the reason for each, and the rows by table.
- **The rule:** a name that has left does not come back, and nothing new is unverified
  ([enforcement](#enforcement-by-a-test-not-by-a-list)).
- **What "left" means.** A name has left when no code of its language package quotes it.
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
- **Track 1 adds no sample excerpt.** For [#961 and subsequent moves that preserve
  behavior](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182), use the affected reader's
  fixture projects in the assigned checkout. Run independent tests on the original
  reader first and keep them unchanged. Require byte-identical fixture reports in
  `TestCompareApplications` equal mode, the unchanged `TestArchitectureBaseline`
  golden and [the performance checks](#the-lookup-and-its-cost). List the projects
  covered or name their fixture directory. Report any external comparison separately.
  This evidence covers the tested cases. It cannot establish parity on the eight
  external projects. If a consumer has no coverage, add a case on the original
  reader before moving it. Investigate any output difference or slower median.
- **An item of track 2 may add or update one small case** cut from a real sample of its
  language, once contract 09 has built the layout. The diff of its `expected.json` is then the
  list of records that moved.
- **The exception in the standard** is one sentence in
  [general detection](../../../standards/general-detection.md#general-patterns-not-sample-fixes),
  which the owner approved with the four samples below.

### The licences of the samples

A case is committed, so the licence of its sample decides. That is apart from
[the download rule](#the-download-rule), under which nothing is committed. The owner approved
four samples on 2026-12-28 ([answered](#answered)), and
[contract 09](09-findings-baseline.md#d-2--the-sample-set) has the table of every sample with its
licence and whether a case may be cut from it.

## Decisions for the owner

### Answered

The quotes are the owner's words, with the spelling corrected.

| Decision | Answer |
| --- | --- |
| The format | Typed rows in Go. 2026-12-27 |
| Python language roots | Michael approved one `language_root` table with 14 names. Keep the four HTTP client roots [separate](#adding-roles-across-languages). 2027-01-01 |
| Builtin objects and language globals | Michael chose `name_resolution` for the seven JS/TS builtin objects and `language_global` for the other two [roles](#adding-roles-across-languages). 2027-01-01 |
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
| N-1 · The one counter of names | "yes automatic test option A": the names test is automatic, and the names page of contract 09 is produced from its output. 2026-12-28 |
| The grouping of rows | Michael chose [grouping by category](#the-tags-one-table-for-each-category) on 2026-12-28. On 2026-12-30 he chose `control_flow` with the specific role `PythonExitCall`. Each language keeps its own declarations. |
| N-2 · The additions to 09 | "yes to both additions": the decided share first, and a fourth gain for a weak record that leaves Review for a finding. 2026-12-28 |
| N-3 · Crediting | "yes, a checked row with a proven origin may credit", under [the four conditions](#the-rule-on-crediting). 2026-12-28 |
| The report | "yes add that requirement": [no crediting row ships before the report says what the Protected rests on](#what-a-protected-rests-on). 2026-12-28 |
| N-4 · The download of `jsdom` | "approve the jsdom download", into the scratch folder, under the download rule. 2026-12-28 |
| N-5 · Sample excerpts in tests | "yes, approve those four with the exception and we can make our own tests and fixtures to cover expected behaviour.. the sample apps is just a starting point": Juice Shop, ThreatByte, vuln-nextjs and DVWA, with the one-sentence exception in `general-detection.md`. 2026-12-28 |
| N-6 · The records that were never sent to the model | Yes: they are an effort of their own beside this one: the owner created the worktree `scan-issues-350-429`. 2026-12-28 |
| N-7 · The decisions of contract 09 | "yes, agree to all of these": both meanings of "false positive" are reported; a separate evaluator on Opus reads the keys; the list of judged scans with its ceiling: the baseline, a repeat of three samples for the noise, one small scan for each change of track 2 that moves records, and none for track 1; `input_helper_unresolved` joins the gap kinds of the census; the pass rule in two parts. 2026-12-28 |
| N-8 and N-9 · The order, and the trial | "do cheap items first but we will do all, we have a couple of days and this will run over night". The six requests of the trial were approved and are spent. Track 1 does not wait for the launch. 2026-12-28 |
| The defects of T2-3 | The owner approved filing the reproduced wrong credit and two further defects of the Express reader as issues, with the comparison work. 2026-12-28 |
| Contract 25 scope | “Narrowed version”. Keep the argument accounting rule, corrected positions and `env`. Leave `cwd` unchanged as a listed exception for later work on shared policy. 2026-12-29. The [hold](#the-hold-on-contract-25) remains. |
| The positional `shell` of `Popen` | "lets just fix here and add to the implementation plan and not create a new issue". It is [T2-10](#the-ordered-list). 2026-12-28. See the [subsequent hold](#the-hold-on-contract-25). |
| Unattended work | "keep going, I'll check in the morning", and the expected work product of the night is one or more pull requests ready for review. 2026-12-28 |
| The three questions of contract 20 | "yes to all three": a printed count and no tracked list of words; no status field on a row until the first checked row; the narrow failing rule of the names test now, and the decision on a gate for the count after the launch. 2026-12-29, in the review of [#899](https://github.com/zazzcode/zazzles/pull/899). [Contract 20, section 10](20-python-command-calls.md#10-open-questions) |
| The stricter gate for names | "yes add the linter to the plan", and "I like linting better than 'tests'. test would be fragile". [An analyzer](#enforcement-by-an-analyzer) is the stricter gate that the answer on the names test left for later, in place of a failing count of quoted words. 2026-12-29 |
| The PHP builtin proof | "adopt the fresh 07 and include it before launch", 2026-12-28. Its four questions were accepted twice, the second time on the condition of a clean second review, which was not met. Then, on 2026-12-28: the owner moved this work to [a Feature issue](#the-php-function-lookup-is-a-feature-issue) and removed it from this plan. It is [#892](https://github.com/zazzcode/zazzles/issues/892) |
| The launch | "we are trying to get ready for v 1.0.0 launch in a few days so want the scan to be awesome... and we can improve more over time". 2026-12-28 |
| Contract 22 OQ-1 | “Yes, keep the scoped check.” Check a one-word name in its own reader and shared syntax helpers until the linter covers that reader. Keep dotted names checked across readers. 2026-12-29 |
| Contract 22 OQ-2 | “Yes, keep node:fs/promises as a separate Track 2 change.” Compare both import spellings and list changed NX-BP-05 observations in that change. 2026-12-29 |
| D-12 | Keep both JavaScript project comparisons in the CI step without the race detector. Revisit this when reading becomes concurrent. Leave Python unchanged. 2026-12-29 |
| Track 1 evidence | “Use these checks for #961 and subsequent Track 1 moves”. The [in-worktree checks](#s12--sample-excerpts-as-regression-fixtures) apply to behavior-preserving name moves. Track 2 keeps its separate evidence requirements. 2026-12-29 |

Michael approved the [callback category](50-php-callbacks.md#decisions) on 2026-12-30.

Michael approved four additional framework meanings on 2026-12-30.
Use a family tag or `input` first. Use `entry` for how a framework
registers or exposes a handler, `access_rule` for how it declares who
may use it, `data_model` for how it describes entities, fields or
relationships and `setting` for how it identifies an option.
[Contract 51](51-symfony-inputs.md) uses `input`.

On the same day Michael approved a single language-independent lookup
in `parse` for T1-11. Compose language-owned declarations at startup,
give common spellings one owner and reject conflicts. Preserve the full
set and receiver guards for every file language. Record the shared
design justification before implementation.

Plan the analyzer dependency separately in item 27. Neither
`golang.org/x/tools/go/analysis` nor `analysistest` resolved offline.
The owner decision to plan the dependency leaves adoption and CI open.
Retain the scoped checks. Include comparisons in an already exempt
declaration among the tooling test cases.

On 2027-01-01 Michael approved [two categories](#adding-roles-across-languages)
for Python HTTP client modules and for collection writes in Python
and JavaScript/TypeScript. Each reader keeps its own names.

### Needed now

N-1 to N-9 are answered. **This is the one list of the questions that are open for the owner.**
Each points to its contract or to the decision that must precede implementation.

| Contract | Question | Where it is asked |
| --- | --- | --- |
| 21 | OQ-1 · Build it alone, as an exception to [the requirement on the report](#what-a-protected-rests-on), or together with the checked rows | [Contract 21, section 10](21-package-evidence-in-requests.md#10-open-questions) |
| 21 | OQ-2 · What happens below the minimum release | The same |
| 21 | OQ-3 · Where the minimum release is compared | The same |
| 21 | OQ-4 · Its request budget | The same |
| 25 | Decide acceptable performance limits, whether to approve the two proposed changes to test expectations, any golden file changes and whether to lift the hold. A change to the [agreed scope](#answered) needs a new decision. | [Contract 25 on hold](#the-hold-on-contract-25) |
| 26 | OQ-1 to OQ-3 · Where the six package names of the catalog are written, the rule of the names test for a package name, and whether a reading of T2-14 is an issue of its own | [Contract 26, section 10](26-js-output-libraries.md#10-open-questions) |
| 09 | Its approval as a whole, and which files of vuln-django-play-plus are ours, if a case from it is wanted | [Contract 09, section 10](09-findings-baseline.md#10-open-questions) |

**Three slices were built before their questions were answered.** The rule of this plan is that no
slice is built past an open question. Contract 20 was built overnight on the recommended answer
to each of its three, under the owner's word to keep going unattended. The owner answered all
three on 2026-12-29, as recommended ([answered](#answered)). Contracts 22 and 26 were built the
same way and have since merged. The remaining questions for those merged slices are follow-ups.

**Decided by the plan, and open to the owner's revision.** The rows of the first slice hold what
the spelling of a name said, so that all 28 names leave. No page under `docs/` is generated
before the first `checked` row. New contracts are numbered from 20.

### Waiting for track 2

Each is asked when its item starts, with the count that the baseline gives.
Contract 25 remains [on hold](#the-hold-on-contract-25) pending the [listed decisions](#needed-now).

- Must a crediting row of a package always have an exact version in a checked range? T2-1 assumes
  yes for its own rows.
- Does a row of the language itself apply at any version of the language? T2-2 and T2-6.
- How a row is found for a call with named or unpacked arguments, with T2-6.
- The wording of the two rewritten sentences, with the first checked crediting row.
- Whether framework calls of Python get rows, with T2-7.
- The Twig path, when it reopens.

## Pull requests

Use one active branch per assigned worktree. Keep Track 1 in the
current worktree. See [the two sessions](#two-sessions-after-track-1)
for the separate Track 2 assignments.

### The order of work

**Why we need this.** The Python process call change is on hold. Waiting
for it would delay unrelated work such as checking the package evidence
needed for the JavaScript example. Starting from different inventories
would make the two sessions’ results hard to compare.

Finish the [Track 1 roadmap](#track-1--the-roadmap) first.
Review each move separately and prove byte-identical output. Recount the
names by meaning, account for exclusions and holds, and check the combined results after
all Track 1 changes have merged. Report [item 27](#enforcement-by-an-analyzer)
separately. The analyzer dependency, rollout and any remaining holds need
an explicit disposition at closeout. Keep the scoped names checks in force.

#### Parallel preparation for Track 1

**Why we need this.** The Python reader checks `open` as a builtin
and as a [method](../../../../scan/internal/langpy/http_clients.go) with an argument position.
While one change moves the builtin name, a second reviewer can
trace the method uses.
Combining the two by spelling would give the wrong answer.

Keep one writer in the assigned checkout. During implementation or
hosted checks, reviewers can prepare these inventories in parallel.
Give each reviewer a pinned commit and a separate place for local
notes. Read the files at that commit.

| Preparation | Why we need this | What to return |
| --- | --- | --- |
| Python | The [decoder names](../../../../scan/internal/langpy/decode.go) include qualified calls. Some readers use only a subset. | List each use and its key, including the separate WSGI boundary. |
| JS/TS | The [path reader](../../../../scan/internal/langjs/path_modeled.go) checks both module names and operation names. | Trace the eight operations independently of the four module spellings. |
| PHP | Two [account lists](../../../../scan/internal/langphp/recovery_delivery.go) select different results from one normalized name. | Check the nine names together, including selection order and misses. |
| Across readers | A comparison in a switch can be absent from a list inventory. | Reconcile individual comparisons, shared parser uses and registered names by file, location, spelling and meaning. Record a reason for each exclusion or hold. |

For each candidate record the commit, callers, expected test cases,
shared files, cost checks and unresolved decisions. Select the next
independent move by the [roadmap](#track-1--the-roadmap). Consider
one move for two lists only when they answer the same question on the same key
and fit one review. Keep different answers distinct. An open decision
blocks only the dependent work.

The writer owns contracts, tables, counts, scoped exceptions and
indexes. Recheck each inventory on its actual parent before assigning
a branch or number. Repeat the affected work if the parent changes.
Preparation gives no credit for the independent scope check, original
reader check or PR review. Run Standards and Spec in parallel within
a pass. Finish each pass and its outcome before starting the next.
Keep competing builds out of timing runs. Start a dependent change
only after its parent is reviewed and Ready.

At closeout, reconcile every language, including Java, and the
shared parser on merged `stage`. Include uses outside the lists.
Check each move against its parent and the combined result against
the starting point. If an unrelated change alters a report, isolate
that change and compare both sides with it applied. Keep the original
comparison and explain the difference. Every Track 1 comparison
still requires identical output. Follow the
[order of work](#the-order-of-work) before starting Track 2.

#### Two sessions after Track 1

The owner chose this order on 2026-12-30. Once Track 1 is complete,
merged and verified, fetch `origin/stage` and record the exact commit. Start
two independent sessions in separately assigned worktrees. Each starts a
fresh branch at **that same commit**. Independent PRs target `stage`.
New work in one session never depends on an unreviewed branch in the other.

| Session | Why we need this | First task | What can proceed |
| --- | --- | --- | --- |
| A · T2-10, contract 25 | The reader can lose an argument. | Assess the design and performance of [held draft #921](#the-hold-on-contract-25). | Revise the contract and obtain independent review. The hold stays in place pending the owner’s decisions. |
| B · Other Track 2 items | Unrelated changes need their own evidence. | Reconcile [the baseline](09-findings-baseline.md), the [ordered list](#the-ordered-list) and [open decisions](#needed-now). | Work on independent items as their prerequisites and approvals allow. Contract 21 waits for its [answers](21-package-evidence-in-requests.md#10-open-questions). Contract 24 precedes the first crediting change. Use [the contract table](#the-contracts-and-their-slices) to select the base. |

Session B can start alongside the assessment. It need not wait for #921 to
merge. Defer any item that depends on a decision or change in session A.
Session B coordinates changes to this plan and the shared indexes. Give
one session at a time responsibility for those files. For example, A adds
the revised contract and its index entries in one PR while B leaves the
indexes alone. Agree on a single writer for any other shared file before
editing it. Keep each behavior change in its own reviewed pull request.

Reserve the machine for one performance comparison at a time. After a merge
in either session, both leads fetch stage again, check each open comparison
and repeat affected checks and measurements against the updated base.
If B changes package evidence while A assesses Python calls, A checks
whether the inputs to its comparison have changed. Verify the combined result
against the common starting commit and account for every changed record
using the [checkpoint procedure](09-findings-baseline.md#d-10--the-checkpoint-procedure).

#### The hold on contract 25

**Why we need this.** A value in the environment of a process call could
disappear from the reader’s account of the arguments. More patches to
individual call forms would leave the same risk elsewhere in the family.

The [original contract](https://github.com/zazzcode/zazzles/blob/406abb2c8132a90d437d8e12a85d16bff8f3bc67/.zazz/specifications/initiatives/scan-declared-facts/25-python-subprocess-positions.md)
belongs to **T2-10**. The file `25-python-subprocess-positions.md` in
this initiative is unmerged. Keep [#921](https://github.com/zazzcode/zazzles/pull/921)
in draft and preserve its branch, tests, golden files, [first review](https://github.com/zazzcode/zazzles/pull/921#issuecomment-8174817461),
[first outcome](https://github.com/zazzcode/zazzles/pull/921#issuecomment-8175142212),
[second review](https://github.com/zazzcode/zazzles/pull/921#issuecomment-8175441130)
and [hold](https://github.com/zazzcode/zazzles/pull/921#issuecomment-8175454327).
Do not patch the old approach. **T2-13** is reserved for the
[separate observations from contract 25](https://github.com/zazzcode/zazzles/blob/406abb2c8132a90d437d8e12a85d16bff8f3bc67/.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md#the-ordered-list).

Assess the [narrowed scope](#answered). Keep the exception visible in the
revised contract. The contract must say how to account for every other value and how
to test that rule. Show the owner which records would change and why.
Before implementation, obtain independent review of the revised contract
and the [owner’s decisions](#needed-now). Preserve the original evidence
for comparison.

Agree with the owner on what performance difference would be acceptable
before measuring a candidate. Compare it with fresh stage on the same
inputs, toolchain and machine. Alternate warmed runs and repeat the same
build to measure noise. Report paired changes in CPU time, elapsed time
and allocations per workload, with uncertainty. Record peak memory,
input sizes and the cumulative effect. Claim equivalence only if
the measurements rule out differences beyond the agreed limits. Verify
the intended record changes separately. Neither session gains permission
for downloads, external samples or model calls from this plan.

The PHP builtin proof remains a
[separate Feature issue](#the-php-function-lookup-is-a-feature-issue).

### The contracts and their slices

**This table is the one record of each contract's number, file, branch, base and
prerequisites.** A number without a link has no contract in the tree yet. The state of a written contract,
and its pull request, are in [the specification history](../../index.md#declared-facts), which owns the recorded state. Numbers 10 to 19 are
not used: the first plan gave them to outlines.

For open Track 2 work follow [the two sessions](#two-sessions-after-track-1).
This replaces the original checkout and plan branch assignments. Merged
slices keep their historical bases. Use the recorded `stage` commit for the
first comparison in each session. For each later independent slice pin the
current fetched `stage` commit. Keep the original common start for the combined
check. For a dependent slice compare with its reviewed parent in the same
worktree, or with `stage` once its prerequisites have merged. Check that
the chosen base contains all separately delivered prerequisites.

| # | Item | Contract | Branch | Base | Est. counted | Needs before it is built | Boundary check |
| ---: | --- | --- | --- | --- | ---: | --- | --- |
| 20 | T1-1 · The table, the lookup, the names test and the command calls of Python | [20](20-python-command-calls.md) | `scan-declared-facts-20-python-command-calls` | `scan-declared-facts-plan` | 13 | Its contract, reviewed | Its test that was green on the base, unchanged. Equal output on the eight samples. The names test |
| 25 | T2-10 · Python process call arguments | [Held draft](#the-hold-on-contract-25) | Fresh branch in session A. Keep `scan-declared-facts-25-popen-positions` held | `stage` | Recount on revision | [Session A](#two-sessions-after-track-1) and owner release of the hold | Argument accounting, [records that move](#what-a-change-needs-from-contract-09) and equivalent performance |
| 22 | T1-2 · The module operations of JavaScript: 36 rows, and the names test for a name of one word | [22](22-js-module-operations.md) | `scan-declared-facts-22-js-module-operations` | The branch of 20 | 19 | 20, reviewed. Its contract | Its test on the base. Equal output |
| 26 | T1-3 · The output libraries and template engines of JavaScript | [26](26-js-output-libraries.md) | `scan-declared-facts-26-js-output-libraries` | The branch of 22 | 15 | 22, reviewed. Its contract | Its test on the base. Equal output, and every XSS record of the three JavaScript samples with the same protection |
| 21 | T2-1 · The import and the version of a package, shown to the decision model | [21](21-package-evidence-in-requests.md) | `scan-declared-facts-21-package-evidence` | `stage` | As its contract states | The owner's answers to its four questions, with option (a) of the first. With option (b) it is built together with 23 | As its contract states |
| 24 | What a Protected rests on: the saved reference on a record and the line of the report | — | `scan-declared-facts-24-protected-basis` | `stage` | To estimate in its contract | 20, reviewed | A hand-made report through every reader of it |
| 23 | T2-1 · The checked rows of DOMPurify, the rewritten sentences and the download rule | — | `scan-declared-facts-23-dompurify` | Reviewed branch of 24 or `stage` after it merges | 14 | 24 and the evidence from 21. If the owner combines 21 and 23, revise the contract first | [The records that move](#what-a-change-needs-from-contract-09): the two of vuln-nextjs, and no other |
| 09 | The baseline, the census and the sample fixtures | [09](09-findings-baseline.md) | `scan-declared-facts-09-findings-baseline` | `stage` | As its contract states | The approval of the plan and of its contract. For its names section only: the names test in its base | As its contract states |
| 27 | [The analyzer for reader names](#enforcement-by-an-analyzer) | — | None yet | None yet | To estimate in its contract | The first moves of two or three languages, merged. Its contract, with the new module dependency | Its `analysistest` cases, and a clean run on each reader package that it is turned on for |
| 28 | T1-4 · PHP process calls, output transforms and validators | [28](28-php-builtins.md) | `scan-declared-facts-28-php-builtins` | `stage` | 18 | 20, 22 and 26 merged. Its reader tests on the base | Equal output, zero allocations and the scoped names test |
| 29 | T1-5 · Python directory and archive calls | [29](29-python-path-calls.md) | `scan-declared-facts-29-python-path-calls` | `stage` | 11 | 20 merged and the reader tests on the base | Equal output, scoped names test and allocation check |
| 30 | T1-4 · PHP array and file predicates | [30](30-php-predicates.md) | `scan-declared-facts-30-php-predicates` | `stage` | 18 | 28 merged and the reader tests on the base | Equal output, zero allocations and the scoped names test |
| 31 | T1-5 · Python clients and redirects | [31](31-python-destinations.md) | `scan-declared-facts-31-python-destinations` | `stage` | 14 | 29 merged and the reader tests on the base | Equal output, scoped names test and allocation check |
| 32 | T1-5 · Python path functions, constructors and methods | [32](32-python-path-tables.md) | `scan-declared-facts-32-python-path-tables` | `stage` | 28 | 29 merged and the reader tests on the base | Equal output, scoped names test and allocation check |
| 33 | T1-4 · PHP numeric results | [33](33-php-numeric-results.md) | `scan-declared-facts-33-php-numeric-results` | `stage` | 14 | 30 merged and the reader tests on the base | Equal output, scoped names test and allocation check |
| 34 | T1-4 · PHP digest calls | [34](34-php-digests.md) | `scan-declared-facts-34-php-digests` | `stage` | 19 | 30 merged and the reader tests on the base | Equal output, zero allocations and the scoped names test |
| 35 | T1-4 · PHP content effects | [35](35-php-content-effects.md) | `scan-declared-facts-35-php-content-effects` | `stage` | 16 | 30 merged and the reader tests on the base | Equal output, scoped names test and allocation check |
| 36 | T1-6 · JavaScript independent results | [36](36-js-independent-results.md) | `scan-declared-facts-36-js-independent-results` | `stage` | 16 | 22 merged and the reader tests on the base | Equal output, scoped names test and allocation check |
| 37 | T1-7 · JavaScript model finders | [37](37-js-model-finders.md) | `scan-declared-facts-37-js-model-finders` | `stage` | 24 | T1-6 reviewed and the reader tests on the base | Equal output, scoped names test and allocation check |
| 38 | T1-7 · JavaScript database packages | [38](38-js-store-packages.md) | `scan-declared-facts-38-js-store-packages` | `stage` | 13 | T1-6 reviewed and the reader tests on the base | Equal output, scoped names test and allocation check |
| 39 | T1-7 · JavaScript Prisma methods | [39](39-js-prisma-methods.md) | `scan-declared-facts-39-js-prisma-methods` | `stage` | 14 | T1-6 reviewed and the reader tests on the base | Equal output, scoped names test and allocation check |
| 40 | T1-7 · JavaScript model and collection writes | [40](40-js-model-writes.md) | `scan-declared-facts-40-js-model-writes` | `stage` | 19 | T1-6 reviewed and the reader tests on the base | Equal output, scoped names test and allocation check |
| 41 | T1-7 · JavaScript SQL methods | [41](41-js-sql-methods.md) | `scan-declared-facts-41-js-sql-methods` | `stage` | 19 | T1-6 reviewed and the reader tests on the base | Equal output, scoped names test and allocation check |
| 42 | T1-8 · Java servlet request methods | [42](42-java-servlet-methods.md) | `scan-declared-facts-42-java-servlet-methods` | `stage` | 13 | T1-2 and the Java reader tests on the base | Equal output, scoped names test and allocation check |
| 43 | T1-8 · Java receiver names | [43](43-java-receiver-names.md) | `scan-declared-facts-43-java-receiver-names` | `stage` | 12 | T1-2 and the Java reader tests on the base | Equal output, scoped names test and allocation check |
| 44 | T1-8 · Java instance method names | [44](44-java-instance-methods.md) | `scan-declared-facts-44-java-instance-methods` | `stage` | 16 | T1-2 and the Java reader tests on the base | Equal output, scoped names test and allocation check |
| 45 | T1-8 · Java static binding names | [45](45-java-static-bindings.md) | `scan-declared-facts-45-java-static-bindings` | `stage` | 12 | T1-2 and the Java reader tests on the base | Equal output, scoped names test and allocation check |
| 60 | T1-9 · Java inherited method names | [60](60-java-object-methods.md) | `scan-declared-facts-60-java-object-methods` | `stage` | 12 | Java binding checks on stage | Definition, receiver, candidate and registration identity |
| 61 | T1-10 · Java HTTP names | [61](61-java-http.md) | `scan-declared-facts-61-java-http` | `scan-declared-facts-60-java-object-methods` | 14 + fixture | Java registry and coverage in #1040 | Handler, route, input and gap identities |
| 62 | T1-9 · Java logging method names | [62](62-java-logging.md) | `scan-declared-facts-62-java-logging` | `scan-declared-facts-61-java-http` | 13 | Java registry and HTTP handler checks in #1041 | Logger field, initializer and call identities |
| 63 | T1-10 · Java annotation elements | [63](63-java-annotation-elements.md) | `scan-declared-facts-63-java-annotation-elements` | `scan-declared-facts-62-java-logging` | 13 and a scoped fixture | Registry and Java test baseline after #1042 | Which annotation argument supplies a value |
| 64 | T1-9 · Java implicit type names | [64](64-java-implicit-types.md) | `scan-declared-facts-64-java-implicit-types` | `scan-declared-facts-63-java-annotation-elements` | 15 | Java reader and input test baseline after #1043 | The implicit type of an unbound simple name |
| 65 | T1-9 · Java interpreter names | [65](65-java-interpreter-names.md) | `scan-declared-facts-65-java-interpreter-names` | `scan-declared-facts-64-java-implicit-types` | 11 | Java command reader after #1044 | Exact first operand, common option and saved label |
| 46 | T1-9 · PHP string transform names | [46](46-php-string-transforms.md) | `scan-declared-facts-46-php-string-transforms` | `stage` | 16 | T1-4 and the call index on the base | Equal output, scoped names test and allocation check |
| 47 | T1-9 · PHP string calls with unknown effect | [47](47-php-string-calls.md) | `scan-declared-facts-47-php-string-calls` | `stage` | 13 | T1-4 and the call index on the base | Equal output, scoped names test and allocation check |
| 48 | T1-9 · PHP file call names | [48](48-php-file-calls.md) | `scan-declared-facts-48-php-file-calls` | `stage` | 17 | T1-4 and the PHP startup lists on the base | Equal output, scoped names test and allocation check |
| 49 | T1-9 · PHP MySQLi function names | [49](49-php-mysqli-calls.md) | `scan-declared-facts-49-php-mysqli-calls` | `stage` | 16 | T1-4 and the PHP startup lists on the base | Equal output, scoped names test and allocation check |
| 50 | T1-9 · PHP callback names | [50](50-php-callbacks.md) | `scan-declared-facts-50-php-callbacks` | `stage` | 12 | Approved callback category and T1-4 | Equal output, scoped names test and allocation check |
| 51 | T1-10 · Symfony request, bag and upload method names | [51](51-symfony-inputs.md) | `scan-declared-facts-51-symfony-inputs` | `scan-declared-facts-50-php-callbacks` | 13 | Input category and reviewed PHP registrations in #1007 | Equal output, scoped names test and allocation check |
| 66 | T1-9 · PHP Doctrine fluent setters | [66](66-php-doctrine-setters.md) | `scan-declared-facts-66-php-doctrine-setters` | `stage` | 11 | Existing PHP SQL family | Same receiver and separate flag in both branches |
| 67 | T1-9 · PHP Doctrine builder text and roots | [67](67-php-doctrine-builder.md) | `scan-declared-facts-67-php-doctrine-builder` | `scan-declared-facts-66-php-doctrine-setters` | 12 | Reviewed PHP reader in [#1046](https://github.com/zazzcode/zazzles/pull/1046) | Preserve raw ranges, alias writes, selection priority and one scoped fixture |
| 68 | T1-9 · PHP Doctrine DBAL methods | [68](68-php-doctrine-dbal.md) | `scan-declared-facts-68-php-doctrine-dbal` | `scan-declared-facts-67-php-doctrine-builder` | 12 | Reviewed PHP reader in [#1047](https://github.com/zazzcode/zazzles/pull/1047) | Preserve eligibility, bind positions, projection and one scoped fixture |
| 69 | T1-9 · PHP Doctrine ORM methods | [69](69-php-doctrine-orm.md) | `scan-declared-facts-69-php-doctrine-orm` | `scan-declared-facts-68-php-doctrine-dbal` | 12 | Reviewed PHP reader in [#1048](https://github.com/zazzcode/zazzles/pull/1048) | Preserve receiver choices, cardinality, writes and one scoped fixture |
| 70 | T1-9 · PHP Doctrine finders | [70](70-php-doctrine-finders.md) | `scan-declared-facts-70-php-doctrine-finders` | `stage` | 14 | Merged PHP reader in [#1049](https://github.com/zazzcode/zazzles/pull/1049) | Preserve exact and prefix choices, cardinality, criteria and one scoped fixture |
| 71 | T1-9 · PHP Doctrine receivers and storage | [71](71-php-doctrine-receivers.md) | `scan-declared-facts-71-php-doctrine-receivers` | `scan-declared-facts-70-php-doctrine-finders` | 15 | Reviewed PHP reader in [#1054](https://github.com/zazzcode/zazzles/pull/1054) | Preserve class and binding priority, property evidence, object effects and one scoped fixture |
| 72 | T1-9 · PHP mail arguments | [72](72-php-mail-arguments.md) | `scan-declared-facts-72-php-mail-arguments` | `scan-declared-facts-71-php-doctrine-receivers` | 11 | Reviewed PHP reader in [#1055](https://github.com/zazzcode/zazzles/pull/1055) | Keep operand lists, spelling, order, evidence and one scoped fixture |
| 98 | T1-9 · PHP account sources | [98](98-php-account-sources.md) | `scan-declared-facts-98-php-account-sources` | `scan-declared-facts-97-js-path-operations` | 10 | Existing PHP account family | Preserve builtin checks, both results, argument rules and misses |
| 73 | T1-9 · PHP invocation order | [73](73-php-invocation-order.md) | `scan-declared-facts-73-php-invocation-order` | `scan-declared-facts-72-php-mail-arguments` | 11 | Reviewed PHP reader in [#1057](https://github.com/zazzcode/zazzles/pull/1057) | Keep method priority, receiver, source, routes and one scoped fixture |
| 74 | T1-10 · Symfony request properties | [74](74-symfony-properties.md) | `scan-declared-facts-74-symfony-properties` | `stage` | 11 | [Symfony methods](51-symfony-inputs.md) | Keep exact bag selection in PHP and Twig and one scoped fixture |
| 75 | T1-7 · JavaScript and TypeScript logger methods | [75](75-js-logger-methods.md) | `scan-declared-facts-75-js-logger-methods` | `scan-declared-facts-74-symfony-properties` | 12 | Shared counts and scoped fixture in [#1062](https://github.com/zazzcode/zazzles/pull/1062) | Preserve the three method sets, separate middleware subset and output bytes |
| 76 | T1-5 · Python logger methods | [76](76-python-logger-methods.md) | `scan-declared-facts-76-python-logger-methods` | `scan-declared-facts-75-js-logger-methods` | 14 | Shared counts and scoped fixture in [#1063](https://github.com/zazzcode/zazzles/pull/1063) | Preserve the package and standard sets, narrower fallback and both qualified comparisons |
| 77 | T1-10 · Express registration verbs | [77](77-express-verbs.md) | `scan-declared-facts-77-express-verbs` | `scan-declared-facts-76-python-logger-methods` | 14 | Shared counts and scoped fixture in [#1064](https://github.com/zazzcode/zazzles/pull/1064) | Preserve exact labels, computed expansion, handler order and report bytes |
| 78 | T1-10 · Next.js method order | [78](78-next-methods.md) | `scan-declared-facts-78-next-methods` | `scan-declared-facts-77-express-verbs` | 10 | Shared counts and scoped fixture in [#1065](https://github.com/zazzcode/zazzles/pull/1065) | Keep stable method priority and source order in the inventory |
| 79 | T1-10 · Python HTTP verbs | [79](79-python-http-verbs.md) | `scan-declared-facts-79-python-http-verbs` | `scan-declared-facts-78-next-methods` | 11 | Shared counts and scoped fixture in [#1066](https://github.com/zazzcode/zazzles/pull/1066) | Preserve handler priority, mappings and resource declaration order |
| 80 | T1-10 · Python route selectors | [80](80-python-route-selectors.md) | `scan-declared-facts-80-python-route-selectors` | `scan-declared-facts-79-python-http-verbs` | 12 | Shared counts and scoped fixture in [#1067](https://github.com/zazzcode/zazzles/pull/1067) | Preserve static and generated registration choices and their joined order |
| 81 | T1-10 · Python URL patterns and includes | [81](81-python-url-patterns.md) | `scan-declared-facts-81-python-url-patterns` | `stage` | 11 | Python registry and reader tests in [#1068](https://github.com/zazzcode/zazzles/pull/1068) | Keep path and include roles, mount order and adapter choices |
| 82 | T1-5 and T1-9 · Python logging options | [82](82-python-log-options.md) | `scan-declared-facts-82-python-log-options` | `scan-declared-facts-81-python-url-patterns` | 11 | Python registry and count in [#1070](https://github.com/zazzcode/zazzles/pull/1070) | Keep field positions, keyword selection and traceback order |
| 83 | T1-9 and T1-10 · JS/TS logger options | [83](83-js-log-options.md) | `scan-declared-facts-83-js-log-options` | `scan-declared-facts-82-python-log-options` | 10 and a scoped fixture | Inventory in [#1071](https://github.com/zazzcode/zazzles/pull/1071) | Object keys and Pino stream calls |
| 84 | T1-10 · Morgan formats | [84](84-morgan-formats.md) | `scan-declared-facts-84-morgan-formats` | `scan-declared-facts-83-js-log-options` | 10 and a scoped fixture | Inventory in [#1072](https://github.com/zazzcode/zazzles/pull/1072) | Exact formats before custom text |
| 85 | T1-9 · Python class names | [85](85-python-class-names.md) | `scan-declared-facts-85-python-class-names` | `scan-declared-facts-84-morgan-formats` | 14 and a scoped fixture | Inventory in [#1073](https://github.com/zazzcode/zazzles/pull/1073) | Preserve method and base selection |
| 86 | T1-10 · Python regular expression flags | [86](86-python-regex-flags.md) | `scan-declared-facts-86-python-regex-flags` | `scan-declared-facts-85-python-class-names` | 10 | Inventory in [#1074](https://github.com/zazzcode/zazzles/pull/1074) | Keep exact option letters in source order |
| 87 | T1-10 · JS/TS request collection methods | [87](87-js-web-collection-methods.md) | `scan-declared-facts-87-js-web-collection-methods` | `scan-declared-facts-86-python-regex-flags` | 10 and a scoped fixture | Inventory in [#1075](https://github.com/zazzcode/zazzles/pull/1075) | Keep receiver, field and source decisions |
| 88 | T1-10 · JS/TS awaited request reads | [88](88-js-web-awaitables.md) | `scan-declared-facts-88-js-web-awaitables` | `scan-declared-facts-87-js-web-collection-methods` | 10 | Inventory in [#1076](https://github.com/zazzcode/zazzles/pull/1076) | Preserve earlier receiver handling and both await paths |
| 89 | T1-10 · JS/TS upload field names | [89](89-js-upload-fields.md) | `scan-declared-facts-89-js-upload-fields` | `scan-declared-facts-88-js-web-awaitables` | 12 | Inventory in [#1077](https://github.com/zazzcode/zazzles/pull/1077) | Preserve field visits, origins and dependency order |
| 90 | T1-10 · Python HTTP client module roots | [90](90-python-client-modules.md) | `scan-declared-facts-90-python-client-modules` | `stage` | 12 | Category approved in [#1079](https://github.com/zazzcode/zazzles/pull/1079) | Preserve route exclusions, assigned objects and qualified names |
| 91 | T1-7 · JS/TS collection writes | [91](91-js-receiver-writes.md) | `scan-declared-facts-91-js-receiver-writes` | `scan-declared-facts-90-python-client-modules` | 15 and a scoped fixture | Category approved in [#1079](https://github.com/zazzcode/zazzles/pull/1079) | Keep both collection checks, seven narrower array spellings and all other roles separate |
| 92 | T1-5 · Python collection writes | [92](92-python-receiver-writes.md) | `scan-declared-facts-92-python-receiver-writes` | `scan-declared-facts-91-js-receiver-writes` | 16 and a scoped fixture | Category approved in [#1079](https://github.com/zazzcode/zazzles/pull/1079) and added in [#1081](https://github.com/zazzcode/zazzles/pull/1081) | Keep the ten methods and three stored argument positions independent |
| 93 | T1-9 · JS/TS builtin objects | [93](93-js-builtin-objects.md) | `scan-declared-facts-93-js-builtin-objects` | `stage` | 47 and a scoped fixture | Reviewed registry in [#1082](https://github.com/zazzcode/zazzles/pull/1082) | Keep direct and constructed receivers, the Date constructor check and the two other global lists distinct |
| 94 | T1-9 · JS/TS summary globals | [94](94-js-summary-globals.md) | `scan-declared-facts-94-js-summary-globals` | `scan-declared-facts-93-js-builtin-objects` | 17 | Shared spellings in [#1086](https://github.com/zazzcode/zazzles/pull/1086) | Keep the summary, page and builtin receiver roles separate |
| 95 | T1-9 · JS/TS page globals | [95](95-js-page-globals.md) | `scan-declared-facts-95-js-page-globals` | `scan-declared-facts-94-js-summary-globals` | 47 | Second global table after [#1087](https://github.com/zazzcode/zazzles/pull/1087) | Keep the summary, page and builtin receiver roles separate |
| 96 | T1-10 · Python language roots | [96](96-python-language-roots.md) | `scan-declared-facts-96-python-language-roots` | `stage` | 27 and a scoped fixture | Category approved in [#1091](https://github.com/zazzcode/zazzles/pull/1091) | Preserve both root checks, the separate client cache and every qualified spelling |
| 97 | T1-9 · JS/TS path operations | [97](97-js-path-operations.md) | `scan-declared-facts-97-js-path-operations` | `scan-declared-facts-96-python-language-roots` | 16 and a scoped fixture | Path family and shared resolve spelling in [32](32-python-path-tables.md) | Keep module, binding and operation checks in order |
| 99 | T1-5 and T1-9 · Qualified Python decoder names | [99](99-python-qualified-decoders.md) | `scan-declared-facts-99-python-qualified-decoders` | `scan-declared-facts-98-php-account-sources` | 14 | Reviewed parent [#1097](https://github.com/zazzcode/zazzles/pull/1097) | Keep the decoder, gap, fallback and WSGI roles separate |
| 52 | T1-5 · Python final names for function selection | [52](52-python-final-names.md) | `scan-declared-facts-52-python-final-names` | `scan-declared-facts-51-symfony-inputs` | 19 | Reviewed inventory and scoped fixture in #1009 | Same 104 final names, original consumer subsets, equal output and allocation checks |
| 53 | T1-10 · Qualified Python framework calls | [53](53-python-framework-calls.md) | `scan-declared-facts-53-python-framework-calls` | `stage` | 18 | Merged Python inventory in #1010 | Same compiled comparisons, early returns, narrower uses and project reports |
| 54 | T1-9 · Control flow and Python exit calls | [54](54-control-flow.md) | `scan-declared-facts-54-control-flow` | `scan-declared-facts-53-python-framework-calls` | 18 | Contract 53 reviewed, shared category chosen | Both readers agree on the four names and preserve every decision and declaration |
| 55 | T1-9 · JavaScript and TypeScript exit calls | [55](55-js-exits.md) | `scan-declared-facts-55-js-exits` | `scan-declared-facts-54-control-flow` | 15 | Reviewed control flow role in #1017 | Separate Node and Next exits, two destinations, all earlier results and scope checks |
| 56 | T1-9 · PHP named exits | [56](56-php-exits.md) | `scan-declared-facts-56-php-exits` | `scan-declared-facts-55-js-exits` | 14 | Reviewed inventory in #1028 | Five uses of both names, a narrower bare check and unchanged syntax paths |
| 57 | T1-9 · Python callbacks | [57](57-python-callbacks.md) | `scan-declared-facts-57-python-callbacks` | `stage` | 18 | Merged inventory in #1031 | Qualified and fallback calls, attribute sort and independent narrower checks |
| 58 | T1-7 · JavaScript receiver reads | [58](58-js-receiver-reads.md) | `scan-declared-facts-58-js-receiver-reads` | `scan-declared-facts-57-python-callbacks` | 43 | Reviewed inventory in #1033 | Both write counters, separate callbacks and exact spelling reuse |
| 59 | T1-9 · JavaScript and TypeScript callbacks | [59](59-js-callbacks.md) | `scan-declared-facts-59-js-callbacks` | `scan-declared-facts-58-js-receiver-reads` | 30 | Eight common spellings from [#1037](https://github.com/zazzcode/zazzles/pull/1037) | Keep the caller checks, narrower comparisons and receiver decisions independent |
| — | T2-6, the PHP rows, remaining T1-4 and T1-5, remaining T1-7, T1-8 to T1-11, T2-2, T2-4, T2-7, T2-8, T2-11, T2-14 | Outlines | | | | The count at its base, and for T2-6 the Feature issue | |

### What a change needs from contract 09

**This is the one statement of whether a slice waits for contract 09.** No slice waits for the
build of contract 09. Every change of track 2 follows its rules.

| | Track 1: a move | Track 2, while contract 09 is not built | Track 2, once contract 09 is built |
| --- | --- | --- | --- |
| What it proves | Equal output: its test that was green on the base, `TestArchitectureBaseline` with an unchanged golden file, and `TestCompareApplications` in its equal mode | Every record that moves, listed with its direction and its reason | The same |
| The base | The commit below the change | Offline: a scan of the affected samples at the commit below the change and at its head, compared by `TestCompareApplications`. Judged: where a request changes, one judged scan of those samples at the head. For a record whose request the commit below still sends as on 2026-12-28, the base is [the judged run of that day](#the-fresh-run-of-2026-12-28). For a record whose request an earlier change already changed, the base is the judged scan that the earlier change made at its own head. So the checked rows of T2-1 take the judged scan of the package evidence as their base. No base is scanned a second time: a scan that is not on the approved list needs the owner | The baseline and the last checkpoint of contract 09 |
| The rules | None of contract 09 | Its [pass rule, part A](09-findings-baseline.md#d-5--the-pass-rule-the-gains-and-how-each-is-computed), its [classes of a moved record](09-findings-baseline.md#d-10--the-checkpoint-procedure) and its rule on [who reads a key](09-findings-baseline.md#d-8--who-reads-a-key), applied by hand. The contract of the change states its base and its classes | All of contract 09, with its commands and its page |
| Paid requests | None | One small scan for a change that moves records, as [the approved list](09-findings-baseline.md#d-3--offline-and-judged) has it, counted by the lead | The same, counted on its page |
| The verdict for a language group | None | Not stated: it needs the baseline and the control for noise | Stated, by part B |

So contract 09 is built before the first verdict for a language group is claimed, not before the
first change of behavior.

- **Review before stacking.** A branch is the base of the next one only after its review passes
  are done and their findings resolved
  ([review before stacking](../../../standards/pr-process.md#review-before-stacking)).
- **20 owns the shared types.** Later slices add tables and at most one method, and never change
  the meaning of `Get`.
- **Contract 25 stays separate.** Follow [the hold](#the-hold-on-contract-25).
  The sibling arrangement in [contract 22](22-js-module-operations.md)
  is historical. No new branch starts from the held draft.
- **Backing out** a slice of track 1 is a revert of one pull request: the reader's own table
  comes back, and no saved output ever differed.

Use only the permissions the owner has granted for the current run.

**What can run unattended,** overnight included: writing a contract for review, building a slice
whose contract is reviewed and has no open question, its review passes and the fixes of their
findings, the offline comparison, and a judged scan of the approved list.

**What needs the owner:** every merge; the answers to the open questions of a contract; a
download that is not yet approved; a paid call outside the approved list; and a change of
scope, acceptance or review shape.

## User documentation

- **Track 1 changes nothing that a user sees.** No guide is updated.
- **The package evidence of T2-1 can be the first change that a user sees.** It can move records
  to Protected, and [its contract](21-package-evidence-in-requests.md#3-scope) names the guides
  that it changes.
- **The first checked crediting row changes the report.** The report then says
  [what a Protected rests on](#what-a-protected-rests-on), and
  [interpreting results](../../../../docs/scan/interpreting-results.md) explains that line. The
  contract for what a Protected rests on owns both.
- **The checked rows of T2-1 change the texts of their two packages.** The repair forms for the
  two packages in the XSS catalog say today that the scanner does not read the version of
  `dompurify`. The checked rows update those sentences and the matching
  [analysis guide](../../../../docs/scan/analysis/README.md), and a walkthrough follows the
  guide against the real output.
- **The generated page** `docs/scan/declared-facts.md` (**new**) is not in the first slice. It
  comes with the checked rows, when a row has something to tell a user: what was checked, at which versions,
  with a link to the source.

## Verification and review

**The combined check.** One example is followed through both tracks. `subprocess.run` is a quoted
key in the Python reader at the base. After 20 it is a row, the reader asks the table,
the names test refuses the quoted name, and the scan of every sample is equal. `DOMPurify.sanitize`
is a row of the XSS catalog at the base, and the model answers `unknown` for the two records.
After the package evidence the request shows the import and the version. After the checked rows
the row is `checked` and the report says what the Protected rests on.

| What | Named check | Track |
| --- | --- | --- |
| Nothing moved on the fixtures | `TestArchitectureBaseline`, with its golden file not in the diff | 1 |
| Report bytes stayed equal | `TestCompareApplications` in equal mode on the [projects specified for the move](#s12--sample-excerpts-as-regression-fixtures) | 1 |
| No existing expectation was edited | No existing test file is in the diff ([protect existing tests](../../../standards/testing.md#protect-existing-tests-during-a-repair)) | 1 |
| Names left, and none came back | [the names test](20-python-command-calls.md#d-6--the-names-test), and the words of the base and the head compared | 1 |
| The code that a move replaces is run | A test that is green on the base first and unchanged after | 1 |
| The lookup is free | The allocation test, and the scan time before and after | 1 |
| A record moved, and rightly | [The rule for a change of track 2](#what-a-change-needs-from-contract-09), and the evaluator's reading | 2 |
| The rule is general | Generated programs with other names and other shapes, for at least three rows of the tag | 2 |

**Review.** Each pull request gets its review passes in series, by an agent that did not build it
([review passes](../../../standards/pr-process.md#review-passes-run-in-series)). The stop rule
holds: when a third review finds one more form of the same problem, the approach changes.

### Not verified

- **The reviewer's count of 19 and 11 NoSQL records** was not made again here.
- **The position of `shell` in T2-10** was read in the reader and against Python's signature.
  The position of `executable`, 2, agrees with it. No scan was run for it yet.
- **The count of T1-7 and T1-8** is an estimate from the table sizes. T1-9 and T1-10 use the
  inventory's occurrences at an older commit.
- **The second places of T1-4** are those that the review named. The search for every
  row name is a step of each contract.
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
   no type, tag or status. The count, the names test and the status `unverified` would be lost, so
   nothing would stop a moved name from coming back, and track 2 would have no place to record a check.
5. **How does it fail, and does somebody see it?** [Risks](#risks-and-who-sees-each-failure).

## Language-specific conditionals in shared code

- **Track 1 adds none.** `declared_facts.go` has no branch on a language. A table is a variable
  that only the package of its language reads, and the names test holds that. The field `Language` is a registration entry: it is data for the count and the page,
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
| **A second list of the same names is missed,** as in the first draft of this plan | The search for every row name, attached to the contract, and the names test | The builder and the reviewer |
| **Fragility:** a name stays behind in the spelling logic, as in the first slice | The names test, and the search of the contract for what the test does not see | The builder and the reviewer |
| **A new quoted name** | [the names test](20-python-command-calls.md#d-6--the-names-test), within what it sees. For a name that is no row yet, the reviewer | The author, in CI; the reviewer |
| **Indirection grows:** a second lookup method, then a third | Each new method is in the diff of `declared_facts.go`, which contract 20 owns | The reviewer and the owner |
| **Categories multiply** beyond the scanner's families | The count test rejects unknown categories. A category outside the families needs one sentence, and one that repeats another's is refused | The owner, in each pull request that adds a tag |
| **The matching forms of the readers drift apart,** so that one row means two things | A table has one row type and one category. A name with two meanings is two rows in two tables | The reviewer |
| **Unattended work builds on a branch that was not reviewed, or past an open question** | The order of work: a branch is a base only after its review, and an open question stops the slice. It happened once, with contract 20 ([needed now](#needed-now)) | The lead, each morning |
| **The scan gets slower** | The allocation test, and the scan time in each pull request | The builder and the owner |
| **A row is `checked` on a weak check** | The record of the check names how, and the check script is committed | The reviewer of track 2 |
| **A wrong Protected from a checked row** | [The pass rule](09-findings-baseline.md#d-5--the-pass-rule-the-gains-and-how-each-is-computed): no known weakness becomes Protected | The evaluator |
| **A row proves wrong after it shipped** | Every record that rests on it names it in the saved JSON and in the report, so all of them can be found. No crediting row ships without that | A person who reads a report, and whoever corrects the row |
| **Track 1 is done and no finding improved** | It is the stated expectation. The first change that can decide a record is the package evidence of T2-1 | The owner, at the first judged checkpoint |
| **A name hides where the names test does not read** | The test reads the Go files of the reader packages and not a file that a reader embeds or opens. The search of each contract and the reviewer cover that | The reviewer |

## Scope and next decisions

**Excluded.** A change of behavior in track 1. Lock-file readers. Saved fields that no row
needs yet. A list of known exceptions as a page. The Twig path. A fact file of a scanned project.
The records that were never sent to the model, which
[#350](https://github.com/zazzcode/zazzles/issues/350) and
[#429](https://github.com/zazzcode/zazzles/issues/429) own, in the worktree `scan-issues-350-429`.

**What the owner decides now:** [the open questions](#needed-now).

**The next steps** follow [the order of work](#the-order-of-work). No further slice is built
before its contract is reviewed and its open questions are answered, and the owner merges.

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
| 13, 15, 16, 21, 25 | No longer needed: there is no list of known exceptions, the count of rows is a number in a test, and the review shape is this plan's |
| 6, 17 | Asked again with the contract for what a Protected rests on |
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
