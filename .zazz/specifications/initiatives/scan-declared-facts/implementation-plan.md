# Declared facts · Implementation plan

**A plan · 2026-12-28 · Code Scan.** This is the second plan of the initiative
[Declared facts](index.md). It replaces the first one, which is in git at commit `e5306342e`.
Nothing here is built. A plan gives no permission to implement: the owner approves the plan and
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
more over time". Track 1 changes no finding by design, so it is planned as work after the launch
unless the owner says otherwise. [Two small items of track 2](#before-the-launch) are candidates
before it. The larger lever for the launch, the records that were never sent to the model, runs
beside this plan in its own worktree, `scan-issues-350-429`.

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
| A new quoted name in a reader passes every check | A test fails, and its message names the rows file | The owner: the count only falls |
| Nobody knows which names were checked | Each row says `unverified` or `checked`. The unverified rows are the list of what still rests on a spelling | The owner and every reviewer |
| A library call that one place of a reader knows and another does not leaves a record in Review | Both places ask the same row, and the record is decided | A person who reads a report |

**If we leave it.** Each review of a reader finds one more name that decides by its spelling, and
each new library adds reader code. The Review pile stays where one row could decide a record.

## The approach: centralize first, tighten second

| | Track 1 · Centralize | Track 2 · Tighten |
| --- | --- | --- |
| What a pull request does | Moves existing name lists and `switch` arms, as they are, into the rows file of their language. The reader asks the table | Changes when one group of names counts: a binding by origin, a row checked against the real library, a repair of a wrong credit |
| Behavior | **None changes.** Scan output is byte-identical | One small change, chosen by the baseline |
| Acceptance | Mechanical: the output is equal, and the count of names in reader code falls | A table of the records that moved, under the [pass rule of contract 09](09-findings-baseline.md#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed) |
| Paid scans | None. An equal offline output cannot change a request | Judged scans of the samples on which a record moved |
| Owner decisions it needs | A few, on the form ([needed now](#needed-now)) | The decisions on crediting, versions and wording, each when its item starts |

**Why this is the simpler order.** In track 1 a reviewer checks one thing: nothing moved. A row
needs only what the reader already holds, so no lock-file reader, no saved field and no rewritten
standard comes first. The hand-kept list of known exceptions is not needed at all: a name that
was moved and not yet checked is a row with the status `unverified`, and that is data which a
test counts. In track 2 each change stands alone, with its own records, and can be judged, kept
or reverted alone.

**The honest expectation for findings.** Track 1 moves no record, by design. Every gain of goal 2
comes from track 2, and [it is tens of records, not hundreds](#the-scale-said-plainly).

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

```go
// declared_facts.go (new): shared by every language
type Tag string

type Table[T any] struct {
	Language string            // analysis.Group…
	Tag      Tag               // what the reader uses these names for
	Rows     map[string]T      // the name as the reader matches it → what the reader held beside it
	Checked  map[string]string // name → where its check is recorded; a name that is absent is unverified
}

func (t *Table[T]) Get(name string) (T, bool) // one map read
func (t *Table[T]) Names() []string           // sorted, made once

// declared_facts_python.go (new): every table of Python
var PythonCommandCalls = declare(Table[CommandCall]{Language: analysis.GroupPython, Tag: Operation,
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
  page see every table. No table can be forgotten in a second list.
- **The rows files are the owner's layout:** `declared_facts_php.go`, `declared_facts_js.go`
  for JavaScript and TypeScript, `declared_facts_python.go`, `declared_facts_java.go`, beside the
  shared `declared_facts.go`. A file is made with the first table of its language.
- **What the second move adds.** A member of a resolved module needs a key of two parts, the
  module and the member. That is one more method, `GetIn(in, name)` with a struct key, still one
  map read. It is built with the first table that needs it, not before
  ([elegant before complex](../../../standards/design-principles.md#3-elegant-before-complex)).

### The tags

A tag says in one sentence what a reader uses the names of a table for.

- **The rule for a new tag.** It has one sentence of meaning in `declared_facts.go`. It is shared
  across languages where the meaning is the same. The pull request that adds it shows the
  sentence to the owner. A test fails for a table whose tag is not in the list.
- **Tags and the proposal's ten kinds.** A tag whose meaning is exactly a
  [kind](../../../proposals/unread-code-facts-implementation.md#the-ten-kinds) uses the kind's
  name. A name is never forced into a kind that it does not mean. `jsIndependentResults` means
  "this call reads no request source of its own", which no kind means, so it gets a tag of its
  own.
- **The first slice has one tag,** `operation`: a call of this name runs an operation of a
  family, and the scanner makes a record of that family for it.
- **Framework names need new tags:** an entry, an input, an access rule, a data model, a
  setting. Each is decided when its first table moves.

### The lookup and its cost

- **Compiled in, indexed once.** The rows are Go literals in the binary. A map literal is built
  when the package loads. `Names` is sorted once at registration.
- **One map read, no allocation.** `Get` is `t.Rows[name]`. The first slice proves it with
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
  definition lands on the rows. There is no interface, no lookup by a kind at run time and no
  second table to keep in step.

### Enforcement by a test, not by a list

`TestReaderNames` (**new**) is the ratchet. It runs with `go test` and in CI.

| It checks | How |
| --- | --- |
| No new quoted name in a reader | It parses the Go files of `langjs`, `langpy`, `langphp`, `langjava` and `parse` with `go/parser`, and collects the string literals at the places where a reader matches a name: a `case`, a map key, an element of a string list, an operand of `==`, an argument of a prefix, suffix or pattern test. The result is compared with a generated file. A line that is new, or a count that rose, fails. The message names the rows file |
| A moved name does not come back | No name of a table stands as a literal at such a place in the package of its language |
| Nothing new is unverified | For each language, one stored number: the names still in the reader plus the unverified rows. It never rises. A move keeps it or lowers it, a check lowers it, and a new row must arrive `checked` |
| A reader asks only its own language | No language package names a table of another language |

**How it avoids false alarms.** Comments are no literals to the parser. Test files and `testdata`
are not read. A literal that is compared with a node kind of a grammar (`n.Kind() == "call"`) is
left out by its syntax, with no list. For the rest, such as a keyword of a language that is also
a function name, the test uses the tracked list of words that
[contract 09 makes](09-findings-baseline.md#d-12--the-centralization-metric). A new word that is
no name costs one reviewed line in that list.

**The generated file only shrinks.** A move regenerates it, and its diff is the list of names
that left. It is made by the test, so it is no page that a person maintains.

**Its relation to the names script of 09.** Contract 09 defines the count of names with a Python
script and two hand-made lists. Two counters with two definitions would disagree. The plan
recommends one: the Go collector of this test, which 09's page reads
([decision N-1](#needed-now)).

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
lookup, the rows file, a reader that asks, the ratchet and the proof that nothing moved. The
names are a table already, so the move is mechanical. A row of the tag `operation` only makes a
record, so no row of this slice can wrongly mark anything Protected.

**Verified in the code.**

- `pythonCommandOps` has 28 qualified names: 2 of the contract `PythonOSContract`, 5 of
  `PythonSubprocessID` and 21 of `PythonProcessContract`.
- Three places read the table: `commandOperation` and `commandCall` in `command.go`, and
  `dangerousNames` in `dangerous_calls.go`.
- **Four more places read the spelling of a name, which the lead's count missed.**
  `programArguments` compares with `"asyncio.create_subprocess_exec"` and cuts the prefixes
  `"os.exec"` and `"os.spawn"`. `commandCall` compares with `"subprocess.Popen"`. So moving the
  28 keys alone leaves two full names and two prefixes quoted in the reader.

**What is in it.** One pull request, with its consumer.

| Part | Content |
| --- | --- |
| `declared_facts.go` | `Tag`, `Table`, `Get`, `Names`, `declare`, the list of tags with `operation` |
| `declared_facts_python.go` | `PythonCommandCalls`: the 28 rows of the type `CommandCall`: the contract, the shell flag, the parameter name, and what the spelling said: how the arguments are laid out, whether a mode comes first, whether an environment comes last, and the positions of the two options that `Popen` takes by position |
| The Python reader | The three places ask the table. The four places read the row in place of the spelling. `pythonCommandOps` is deleted |
| The tests | A test over all 28 rows that the new fields equal what the spelling gave. The allocation test and the benchmark. `TestReaderNames` with its generated file |
| The rule | The short rule in the standard ([the standards](#the-standards)) |
| The proof | `TestArchitectureBaseline` passes with its golden file not in the diff. `TestCompareApplications` in its equal mode shows no difference on the eight samples. No existing test file is edited. The scan time is recorded |

- **Names that leave:** 32 literals. All 28 names leave the reader.
- **What stays, named:** the keyword names `shell` and `executable`, and the other table of that
  file, `pythonCommandBlockers`. They are later moves.
- **Not in it:** no change of a binding. No saved field. No lock file. No check of a row against
  Python. No page under `docs/`. No standard beyond the short rule. No row for another family.
- **Size:** about 11 counted files, and one generated file.

## Track 1 · The roadmap

Ordered by names moved for each pull request and by risk. **How the counts were made:** a script
of 2026-12-28 counted the quoted strings in the package-level tables of each reader at this
commit. They are upper bounds, because a table can hold words that are no names. Counts marked
"inventory" are occurrences from the
[inventory](../../../evaluation/unread-code-facts-inventory.md) at `f726a044b`.

| Step | What moves | Names | Risk | Needs |
| --- | --- | ---: | --- | --- |
| T1-1 | [The command calls of Python](#the-first-slice-the-command-calls-of-python) | 28 | Low | 09 |
| T1-2 | JavaScript: the operations of `child_process` and `fs`. `nodeCommandOps` with 6 names at three places, `nodeFSOps` with 24 at two, and the module spellings | 30 | Low. Bound by `import` or `require` today | T1-1, and the key of two parts |
| T1-3 | JavaScript: what an output library and a template engine do. `marked` and `SafeString` in `xss_protection.go`, the 7 modules of `jsTemplateEngines`, `storePackages`, and the six packages of the XSS catalog | About 30 | Low. It decides whether the six packages become rows that the catalog reads | T1-2 |
| T1-4 | PHP: `phpCommandOps` with 6 names at three places, and the 33 builtins that credit, each with its saved word as data | 39 names; 105 occurrences of the 33 in 12 files | Medium: `switch` arms. Byte-identical, so the first plan's question about selectors is gone | T1-1 |
| T1-5 | Python: the other operation tables. `pyDirectoryOps` 44, `pyNetworkClients` 30, `pyModeledPathCalls` 21, `pythonRedirects` 18, `pyPathlibOps` 18, `pyArchiveOpens` 18, and the list in `dangerousNames` | About 200 | Low | T1-1 |
| T1-6 | JavaScript: tables by a resolved receiver. `jsIndependentResults` with 60 strings | About 60 | Low. A tag of its own | T1-2 |
| T1-7 | JavaScript: method names with no proof of the receiver, such as the finders of Sequelize, Mongoose and Prisma | About 80 | Low to move. None can be `checked` before its receiver is bound | T1-6 |
| T1-8 | Java: `requestMethods` with 74 strings, and the bindings by receiver class | About 100 | Low. The first framework tag, for an input | T1-2 |
| T1-9 | The arms and comparisons, one large function at a time, the largest first | 1,849 less the tables above, inventory | Medium. Each needs its behavior as row data | The steps above |
| T1-10 | Framework names: entries, inputs, access rules, data models, settings | 957, inventory | Medium. New tags, each seen by the owner | T1-8 |
| T1-11 | The shared tables of `parse` | 86 strings | Medium. The split by language | A decision |
| — | Words of a language and of public standards | 686, inventory | They are no names of a library. They stay | |

T1-1 to T1-3 are planned as contracts. T1-4 to T1-8 are outlines: each becomes a contract when
its turn comes, with the count made again at its base. T1-9 to T1-11 are outlines whose order
the count of names decides.

### The answer for JavaScript and TypeScript

The owner asked: "are there any good applications for this new feature for any of our TS/JS
apps?" Yes, in both tracks.

- **The best first moves** are T1-2 and T1-3: about 60 names that are bound by an import today,
  with no receiver problem. T1-3 is the step that the DOMPurify demonstration needs.
- **The receiver problem comes first** for T1-7 only, and only for checking those rows.
- **What can change a finding** on Juice Shop, vuln-nextjs or oss-oopssec-store is in track 2:
  [the DOMPurify demonstration](#t2-1--the-demonstration-dompurify), then
  [the builtins, the control helpers and the hidden names](#the-ordered-list).

## Track 2 · One change of behavior at a time

**Why we need this.** Track 1 moves no record. Goal 2 is met only here. Each item lands alone,
with the table of the records that moved and, where a record moved, a judged checkpoint.

### T2-1 · The demonstration: DOMPurify

**Why we need this.** It is the example that the owner called "exactly what I mean by increasing
accuracy". It is the smallest change that walks the whole path once: a row checked against the
real package, the binding, the record that is decided, and the judged proof.

**What the reports show.** Verified in `docs/samples/vuln-nextjs/findings.json`, of the scanner
at `676776b3d`, and again in the [fresh run](#the-fresh-run-of-2026-12-28): both records are the
same there.

| Record | Status | Blockers |
| --- | --- | --- |
| Stored XSS, `pages/xss/sanitized/comments.js`, line 30 | `needs_evidence`, static protection `sanitized` | `unknown_transfer` for `DOMPurify.sanitize`, and `unknown_value` for `DOMPurify` |
| Reflected XSS, `pages/xss/sanitized/reflected.js`, line 16 | `needs_evidence`, static protection `sanitized` | The same two at line 22, and `conditional_merge` at line 21 |

**Why the name is unresolved.** Read in the JavaScript reader. Two places of one reader disagree
about the same call.

- `verifiedOutputProtection` in `xss_protection.go` knows it. It proves the import, refuses a
  hidden or reassigned binding, finds `isomorphic-dompurify` in the XSS catalog and records
  `sanitized`.
- The value flow does not. In `flow_expressions.go` an identifier that is no local value gets
  `unknown_value`, and an import binding is none. In `flow_calls.go` every call that was not
  followed and has a dependent argument gets `unknown_transfer`.

So the record carries a credit and two gaps that deny it, and the gaps block it.

**The change.** One general rule, not a rule for DOMPurify: a call whose effect a checked row
states, bound by the import, gets no gap that says its effect is unknown, and its import binding
is no unresolved value. Both places ask the same row. It holds for every row of that tag.

| It needs | State |
| --- | --- |
| The rows for `dompurify` and `isomorphic-dompurify` in `declared_facts_js.go` | T1-3 |
| The proof of the import | It exists: `verifiedOutputProtection` reads the import table, `shadowed` and `bindingReassigned`. No new origin function is needed for this case |
| The version | A simpler honest form exists. `packageVersion` and `exactVersion` in `xss_versions.go` already read the version that a file resolves to, for the advisories of `marked` and `sanitize-html`. The row is checked at stated versions, and the gaps go only where the project resolves to an exact version inside them. Otherwise the record is as today. No new lock-file reader is built |
| The check against the real package | A script runs `sanitize` of both packages in Node on a small set of payloads. The source of the wrapper is read to show that its `sanitize` is DOMPurify's, with a window from `jsdom`. So the check needs the source of both packages, at the versions that vuln-nextjs locks |
| The downloads | `dompurify` and `isomorphic-dompurify` are approved ([answered](#answered)). Running the wrapper installs its dependencies, `jsdom` and what `jsdom` needs: [decision N-4](#needed-now) |
| The rule on crediting | [Decision N-3](#needed-now), and with it the [two sentences of the standards](#the-standards) |

**What is expected to move.** The record of `comments.js` has no other blocker, so it leaves
Review if the model's answer about the sanitizer is positive. The record of `reflected.js` loses
two of three blockers and can stay in Review for the third. So the honest expectation is one
record decided, and two at most.

**How the judged checkpoint shows it.** Both records have a changed request, so both are in the
table of contract 09. The evaluator checks each against the safe controls of the key. The decided
share of vuln-nextjs rises by one or two records, and
[no known weakness becomes Protected](09-findings-baseline.md#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed).

### The download rule

Decided by the owner on 2026-12-28: "we will not commit these libraries to our repo, correct,
these are downloaded for testing and validation", and "yes, add the download rule to the plan".

- The source of a package that a row is checked against is downloaded to a scratch folder
  outside the repository. It is used for the check and never committed. No third-party code
  enters the tree.
- What is committed is ours: the row with its package, symbol, checked range of versions and a
  public link to the tagged source; the record of the check with how, which versions and the
  date; and the check script. Anyone who downloads the same versions can repeat the check.
- Each download of a package source needs the owner's approval. Approved so far: `dompurify` and
  `isomorphic-dompurify`.
- This is apart from [test fixtures cut from sample applications](#s12--sample-excerpts-as-regression-fixtures),
  which are committed and so depend on the licence of each sample.

### The ordered list

Ranked by the Review records that an item can decide, after the demonstration. T2-9 is listed
where its contracts stand, although its count is the second largest: most of it waits for #864. The evidence
column says how each number is known.

| Item | What it changes | Records it can decide | Evidence | Needs | Contract |
| --- | --- | --- | --- | --- | --- |
| **T2-1** | [DOMPurify](#t2-1--the-demonstration-dompurify) | 1 to 2, vuln-nextjs | Measured on a saved report. The cause was read in code | T1-3, N-3, N-4 | New |
| **T2-2** | Rows for the builtins of JavaScript that convert or parse: `Number`, `JSON.parse`, `Object.fromEntries` and the like. Some records move toward a finding, not toward Protected: a result that keeps the structure of the request helps the model confirm | Up to 29, vuln-nextjs. 0 on Juice Shop, where 11 records name such a call and none lists it as a blocker | Measured on saved reports. What a row would do to a record was not tried | T2-1, and the proof that a name is the builtin | New |
| **T2-3** | The control helpers: `nodeControlHelperGaps` skips a gap for `JSON.parse`, `includes` and `indexOf`, which can lead to Protected for a Mongoose `findById` | Unknown. If it is real, it is a wrong Protected, which is worse than a Review | Read in code by a reviewer. **Not reproduced by a scan.** The first step is a fixture that reproduces it | T1-7 for the names | New |
| **T2-4** | Hidden names in JavaScript ([#808](https://github.com/zazzcode/zazzles/issues/808)): six forms of a name that is bound again and still trusted | None known on a sample. It repairs wrong credits | Stated by the issue. No sample is known to have a case | T2-2 uses its proof | New |
| **T2-5** | The builtin proof for PHP ([#809](https://github.com/zazzcode/zazzles/issues/809)): decide whether a name is PHP's own function at that place | It withdraws wrong credits. No Review record | Six cases of the issue | 09. No table | [07](07-php-builtin-proof.md), being rewritten |
| **T2-6** | The PHP builtins become `checked`, and the wrong credits of [#860](https://github.com/zazzcode/zazzles/issues/860) and [#861](https://github.com/zazzcode/zazzles/issues/861) are repaired | It withdraws wrong credits | Read in code and run with the builtin. Not reproduced by a scan | T1-4, T2-5 | [08](08-php-builtin-rows.md), being redesigned |
| **T2-9** | **The named target for PHP:** on vuln-symfony 14 XSS records went from Protected to Review between the saved report and the fresh run, with the reason that the markup before the field does not establish where the escaped value appears | 14, vuln-symfony. By the first plan's count a checked row alone gives back about 2, and [#864](https://github.com/zazzcode/zazzles/issues/864) about 7 more | Measured on the fresh run. The cause is likely [#788](https://github.com/zazzcode/zazzles/pull/788). **Not bisected** | #864, which is outside this initiative, then the Twig path | [04 to 06](#deferred), after rework |
| **T2-7** | Framework calls of Python: `get_object_or_404`, `objects.filter` | Up to 10, vuln-django-play-plus | Measured on a saved report | T1-10 for the tag, and a decision | Outline |
| **T2-8** | [The trial](#the-trial): the model reads the source of an unread callee | It measures goal 4 | Not run | T2-1 | Outline |

**Review records whose listed blocker is an unresolved library or builtin call,** from the
[verified census](#the-gap-census): vuln-nextjs 29, vuln-django-play-plus 4 and 10 with
framework calls, vulnapp-python 0 and 2 with framework calls, and none on Juice Shop,
vuln-symfony, DVWA and ThreatByte. So the accuracy pattern pays in JavaScript first and in
Django second. In PHP the gain is correctness, and the 14 records of T2-9.

### Before the launch

Two items are small and sure enough to be candidates. Neither needs track 1.

| Candidate | The smallest form | It needs | How sure |
| --- | --- | --- | --- |
| T2-1, DOMPurify | The value flow asks the XSS catalog row that `verifiedOutputProtection` already reads. No new table, and the rows move into the rows file after the launch | N-3 and N-4, the check of both packages, one judged scan of vuln-nextjs, and a review | The cause was read in code and the two records are the same in the fresh run. What the model answers afterwards is not known. One record, two at most |
| T2-3, the control helpers | Only the fixture that reproduces it. If it is real, it is a wrong Protected, and the repair is then decided by itself | One fixture and one offline scan | Not reproduced yet |

**Not candidates.** The builtin proof for PHP failed two reviews and is being rewritten. T2-2
needs the proof that a name is the builtin. The 14 records of vuln-symfony are the largest known
loss, and their repair is [#864](https://github.com/zazzcode/zazzles/issues/864), outside this
initiative: the owner may want it before the launch more than anything in this plan.

### The trial

Arm M of the proposal asks whether the decision model, reading the source of a called function,
can replace a row. It is the measure of goal 4. Its first run rides on T2-1, where the source of
both packages is on the computer for the check anyway: the same two records, once with the row
and once with the source in the request and no row. The requests are within the approved judged
scans. It works only where the source of the package is there to read.

## The existing contracts

Contracts 01 to 08 were written for the first design. This table says what each is now, and what
the lead does with the file. The least churn that leaves no false statement is a short status
note at the top of each file.

| Contract | State now | What the lead does |
| --- | --- | --- |
| [09 · The baseline, the census and the sample fixtures](09-findings-baseline.md) | **Stays, and is first.** Its pass rule D-5 is the only pass rule | Three amendments: [N-1](#needed-now) on the names counter, [N-2](#needed-now) on the decided share and the missing gain, and its links to this plan ([broken anchors](#not-verified)) |
| [01 · The table and the lookup](01-table-and-lookup.md) | **Superseded** by the first slice. Its kinds, proofs and check script are a reference for the first `checked` rows | Status note. A new contract is written for the first slice |
| [02 · The standard and the list of known exceptions](02-standard-and-known-exceptions.md) | **Superseded.** The list of 462 places is not built: the unverified rows and the ratchet replace it. The rewritten sentences move to T2-1 | Status note |
| [03 · The saved fields, both readers and the report](03-saved-fields-and-readers.md) | **Deferred until a user exists:** a reader of a report who needs the row named in the record | Status note |
| [04](04-twig-lock-proof.md), [05](05-twig-names-leave-the-reader.md), [06](06-encore-rows.md) · The Twig path | **Deferred,** as before. They rest on the design of 01 and need rework before they reopen | Status note |
| [07 · The builtin proof for PHP](07-php-builtin-proof.md) | **A track 2 contract** after the rewrite in progress: T2-5. It uses no table, so it does not wait for track 1 | Nothing by this plan |
| [08 · The builtins of PHP that credit, as rows](08-php-builtin-rows.md) | **A track 2 contract** after the redesign in progress: T2-6. T1-4 moves the 33 names first with no change of behavior, so 08 only checks rows and repairs the two issues | The redesign takes T1-4 as its base |

## Deferred

| What | Why | What reopens it |
| --- | --- | --- |
| The Twig path, 04 to 06 | It changes no status, or only withdraws credits | The baseline shows Twig pages on which a checked row would give a field its place, or [#864](https://github.com/zazzcode/zazzles/issues/864) is built |
| The saved fields, 03 | No reader of a report needs them yet | The owner wants a record to name its row, for example in the report of T2-1 |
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

**Track 1 does not need** the decision on crediting from code that was not read, the rule on
versions, the wording of the first plan, a list of known exceptions, or a standard of its own.
It changes no behavior, so every sentence of the standards is as true after it as before.

**Track 2 brings the rest, with T2-1.** The two sentences that say code which was not read never
leads to Protected are rewritten when the first `checked` crediting row exists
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

**What contract 09 must add,** so that this number agrees with its pass rule
([decision N-2](#needed-now)):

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
  library or a builtin and 33 list that call as a blocker.

So this initiative can decide tens of the 1,128 records. That is worth doing, because each is a
record that a person no longer reads. It is not the larger lever.

**The larger lever is outside this initiative, and it has started.** The records that were never
sent are the subject of [#350](https://github.com/zazzcode/zazzles/issues/350) and
[#429](https://github.com/zazzcode/zazzles/issues/429). It changes what is sent to the model and
which outcomes exist, not where names live. The owner created the worktree `scan-issues-350-429`
for it, so it runs beside this plan and not inside it. It can use the same baseline and the same
headline number.

### The samples

The eight samples of [contract 09](09-findings-baseline.md#d-2--the-sample-set), as in the table above.

### The gap census

A saved report names the unread callee in the detail of a gap, so the census is a script over
`findings.json` and needs no change of the scanner. It was measured on 2026-12-28 **on the saved
reports of the scanner at `676776b3d`, not on the fresh run,** and verified independently. Every
number of this table and every count by callee in this plan is from those reports. Contract 09 [makes it again](09-findings-baseline.md#d-6--the-census) at its base.

| Sample | Records | In Review | Movable by a callee fact | Of those, naming a library or builtin | Of those, as a listed blocker |
| --- | ---: | ---: | ---: | ---: | ---: |
| Juice Shop | 379 | 309 | 121 | 11 | 0 |
| vuln-nextjs | 447 | 337 | 70 | 29 | 29 |
| vuln-symfony | 84 | 3 | 3 | 1 | 0 |
| DVWA | 435 | 62 | 62 | 0 | 0 |
| ThreatByte | 66 | 13 | 9 | 0 | 0 |
| vuln-django-play-plus | 207 | 138 | 58 | 17 | 4 |
| vulnapp-python | 157 | 123 | 11 | 3 | 0 |
| **All** | **1,775** | **985** | **334** | **61** | **33** |

**Its limits.** A gap on a record does not prove that the gap is why the record is in Review. The
census sets no ceiling for wrong credits that are withdrawn or for new records, because neither
shows as a gap. oss-oopssec-store was not in the census.

### The checkpoints

| When | What is reported | Paid |
| --- | --- | --- |
| The baseline, by 09 | The offline metrics, one judged scan of each sample, the census, the decided share, and the count of names | Yes. Approved |
| Each pull request of track 1 | The names that moved, the count for each reader before and after, the equal output, and the scan time. **No judged scan:** an equal output sends equal requests | No |
| Each item of track 2 | The table of records that moved, by 09's procedure. A judged scan of each sample on which a record moved, with the decided share first | Yes. Approved for `gemini-decision-1` |
| The end of each language's first track 2 item | "Improved", "no harm, not improved" or "harmed" for that group, by part B | Yes |

### Who reads a key

As [contract 09 rules](09-findings-baseline.md#d-8--who-reads-a-key): the agents that write rows,
readers and fixtures never open an answer key. One evaluator, who writes no row, scores the
judged runs and reads the moved records.

## Centralization

It is goal 1 and the first measure.

- **The number** is the count of names quoted in reader code, for each reader package. Contract 09
  defines it as [C2 and C3](09-findings-baseline.md#d-12--the-centralization-metric) and takes
  the baseline. C1, the count of rows, comes from the registered tables of this plan and not from
  the export of the first plan's deliverable 01.
- **Each pull request of track 1 reports** the names that left, the names that it leaves in the
  reader with the reason for each, and the rows by status.
- **The rule** is the ratchet: the count never rises, and nothing new is unverified.
- **What "left" means.** A name has left when no code of its language package quotes it. The
  first slice shows why the strict meaning matters: moving the 28 keys would have left four
  places that read the spelling.
- **The base, from the inventory:** 1,849 occurrences of names of the nine kinds at 390 places,
  957 of framework names and 686 words of a language or a public standard.

## S12 · Sample excerpts as regression fixtures

The owner allowed it on 2026-12-28: "we can also include samples from our sample apps in the
integration-regression tests". [Contract 09 owns](09-findings-baseline.md#d-9--the-sample-fixtures)
the layout and the test `TestDeclaredFactSamples`. This plan changes two things for the new
approach.

- **Track 1 adds no case.** Its proof is the equal output on the whole samples.
- **Each item of track 2 adds or updates one small case** cut from a real sample of its language,
  and the diff of its `expected.json` is the list of records that moved. T2-1 cuts the two pages
  of vuln-nextjs. The generated programs and the tests with other names and other shapes still
  prove that the rule is general. Neither replaces the other.

### The licences of the samples

A case is committed, so the licence of its sample decides ([decision N-5](#needed-now)). This is
apart from [the download rule](#the-download-rule), under which nothing is committed.

| Sample | Licence | May a case be cut from it? |
| --- | --- | --- |
| Juice Shop, ThreatByte, vuln-nextjs, oss-oopssec-store | MIT | Yes, with the licence file |
| vulnapp-python | Apache 2.0 | Yes, with the licence file and its notice |
| DVWA | GPL, version 3, as this repository | Yes, with the licence file |
| vuln-symfony | CC BY-NC-SA 4.0 | No |
| vuln-django-play-plus | No licence file | No, until the owner says which files are ours |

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
| Sample excerpts in tests | Allowed. 2026-12-28. Which samples: N-5 |
| N-6 · The records that were never sent to the model | Yes: they are an effort of their own beside this one: the owner created the worktree `scan-issues-350-429`. 2026-12-28 |
| The launch | "we are trying to get ready for v 1.0.0 launch in a few days so want the scan to be awesome... and we can improve more over time". 2026-12-28. Whether track 1 waits: N-8 |

### Needed now

| # | Question | Recommendation | Blocks |
| ---: | --- | --- | --- |
| N-1 | Which is the one counter of names: the Go collector of `TestReaderNames`, which 09's page then reads, or the Python script of 09 as written, with a second definition in the test? | The Go collector. The gate must run with `go test`, and a parser sees a literal exactly. 09 keeps its list of words and its page | The ratchet of the first slice, and D-12 of 09 |
| N-2 | Shall 09 report the decided share first, and get a fourth gain for a weak record that leaves Review for a finding? | Yes | The final text of 09 |
| N-3 | May a checked row, bound by a proven origin, credit a protection from code that the scanner did not read? This is the proposal's decision 1. The owner's words on the DOMPurify example point to yes, and the plan does not take them as the answer | Yes | T2-1 and every crediting row after it. Nothing in track 1 |
| N-4 | Running the check of `isomorphic-dompurify` installs its dependencies, `jsdom` and what it needs, into the scratch folder. Approve that download? | Yes. Reading the source of the two approved packages needs no more, but a check that only reads is weaker than one that runs | The run in the check of T2-1 |
| N-5 | From which samples may a test case be cut? | [The table of licences](#the-licences-of-the-samples) | The cases of 09 and of track 2 |
| N-7 | The decisions of contract 09 that it lists itself: the list of judged scans, the evaluator, the gap kinds of the census and the two meanings of "false positive" | As 09 recommends | 09 |
| N-8 | Does track 1 wait until after the launch, and shall one of the [two candidates](#before-the-launch) be built before it? | Track 1 waits. The reproduction of T2-3 is built now. T2-1 before the launch only if N-3 and N-4 are answered in time | The order of the next days |

**Decided by the plan, and open to the owner's revision.** The rows of the first slice hold what
the spelling of a name said, so that all 28 names leave. No page under `docs/` is generated
before the first `checked` row. New contracts are numbered from 20. T2-1 comes directly after
T1-3 and before the rest of track 1.

### Waiting for track 2

Each is asked when its item starts, with the count that the baseline gives.

- Must a crediting row of a package always have an exact version in a checked range? T2-1 assumes
  yes for its own rows.
- Does a row of the language itself apply at any version of the language? T2-2 and T2-6.
- The three decisions of the builtin proof for PHP, in 07. The decisions of 08 on named and
  unpacked arguments.
- The wording of the two rewritten sentences, with T2-1.
- The first tag for a framework name, with T1-8, and the tags for entries, access rules and data
  models, with T1-10.
- Whether framework calls of Python get rows, with T2-7.
- How the shared tables of `parse` are split by language, with T1-11.
- The saved fields, and the Twig path, when either reopens.

## Specifications to write

| # | Contract | State |
| ---: | --- | --- |
| 20 | T1-1 · The table, the lookup, the ratchet and the command calls of Python | To write first |
| 21 | T1-2 · The module operations of JavaScript, and the key of two parts | To write |
| 22 | T1-3 · The output libraries and template engines of JavaScript | To write |
| 23 | T2-1 · The DOMPurify demonstration, the rule on crediting and the download rule | To write, after N-3 |
| 07, 08 | T2-5 and T2-6 | Being rewritten by another writer |
| — | T1-4 to T1-11, T2-2 to T2-4, T2-7, T2-8 | Outlines. Each needs the count at its base before it is a contract |

Numbers 10 to 19 are not used: the first plan gave them to outlines, and contract 09 and the
history cite them.

## Pull requests

One worktree, one active branch at a time, as a stack on `scan-declared-facts-plan`. The plan and
the contracts are one documentation pull request to `stage`.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 09 | `scan-declared-facts-09-findings-baseline` | `scan-declared-facts-plan` | As 09 states | N-1, N-2, N-5, N-7 | Its scripts give the same counts twice | The baseline exists. No behavior differs |
| 20 · T1-1 | `scan-declared-facts-20-python-command-calls` | The branch of 09 | 11 | 09 | Equal output on the eight samples. `TestReaderNames` | 28 names are rows. No behavior differs |
| 21 · T1-2 | `scan-declared-facts-21-js-module-operations` | The branch of 20 | 8 | 20 | The same | 30 more |
| 22 · T1-3 | `scan-declared-facts-22-js-output-libraries` | The branch of 21 | 10 | 21 | The same | About 30 more |
| 23 · T2-1 | `scan-declared-facts-23-dompurify` | The branch of 22 | 14 | 22, N-3, N-4 | The two records of vuln-nextjs, and no other record moved | The first `checked` rows. One or two records decided |
| 07 · T2-5 | As its contract names | The branch of 09 | As 07 states | 09 | As 07 states | A project function is no builtin |

- **20 owns the shared types.** Later slices add tables and at most one method, and never change
  the meaning of `Get`.
- **07 does not depend on track 1.** It is a sibling above 09 and is built when the worktree is
  free.
- **Backing out** a slice of track 1 is a revert of one pull request: the reader's own table
  comes back, and no saved output ever differed.

## User documentation

- **Track 1 changes nothing that a user sees.** No guide is updated.
- **T2-1 is the first change that a user sees.** The repair forms for the two packages in the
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
is known to one place of the JavaScript reader at the base. After 22 it is a row. After 23 the
row is `checked`, both places ask it, and the record of `comments.js` is decided.

| What | Named check | Track |
| --- | --- | --- |
| Nothing moved on the fixtures | `TestArchitectureBaseline`, with its golden file not in the diff | 1 |
| Nothing moved on the samples | `TestCompareApplications` in its equal mode, or the comparison of 09 | 1 |
| No existing expectation was edited | No existing test file is in the diff ([protect existing tests](../../../standards/testing.md#protect-existing-tests-during-a-repair)) | 1 |
| Names left, and none came back | `TestReaderNames` and its generated file | 1 |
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
- **What the model answers** for the two records once the gaps are gone is not known. Today's
  answers were `unknown`.
- **The count of T1-7 and T1-8** is an estimate from the table sizes. T1-9 and T1-10 use the
  inventory's occurrences at an older commit.
- **The fields of `CommandCall`** for the argument layout are a design, not code that was run.
  Contract 20 proves them with the equal output.
- **#350 and #429 were read by their titles only.**
- **Why the 14 records of vuln-symfony moved** was not bisected. #788 is the likely cause.
- **Anchors of the first plan that the other files cite and that no longer resolve.** In the
  contracts: `#the-core-to-build-now`, `#what-the-core-is`, `#what-the-core-changes-in-the-contracts`,
  `#the-state-after-the-pivot`, `#s1--the-types` to `#s11--existing-tests` except S12,
  `#08-is-two-pull-requests`, the seven headings of the form `#0n--…`, `#the-combined-check`,
  `#what-is-measured-before-and-after`, `#phase-4--the-first-libraries-in-three-language-groups`,
  `#the-rows-by-package`, `#what-cannot-be-specified-before-a-measurement` and
  `#what-the-owner-gets-and-when`. In the two proposals: `#the-core-to-build-now`,
  `#the-state-after-the-pivot`, `#what-moved-since-the-proposal`,
  `#what-the-core-changes-in-the-contracts`, `#s1--the-types`, `#s9--the-standards-wording` and
  `#the-baseline-the-checkpoints-and-the-pass-rule`. The lead has those files updated or noted.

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
| **Fragility:** a moved row differs from what the reader held | The output is not equal | The builder, before the pull request opens |
| **Fragility:** a name stays behind in the spelling logic, as in the first slice | The generated file of `TestReaderNames` still lists it | The reviewer, in the diff of that file |
| **A new quoted name** | `TestReaderNames` fails | The author, in CI |
| **Indirection grows:** a second lookup method, then a third | Each new method is in the diff of `declared_facts.go`, which contract 20 owns | The reviewer and the owner |
| **Tags multiply,** one for each table | The list of tags with one sentence each. A tag that repeats another's sentence is refused | The owner, in each pull request that adds a tag |
| **The matching forms of the readers drift apart,** so that one row means two things | A table has one type and one tag. A name with two meanings is two rows in two tables | The reviewer |
| **The scan gets slower** | The allocation test, and the scan time in each pull request | The builder and the owner |
| **A row is `checked` on a weak check** | The record of the check names how, and the check script is committed | The reviewer of track 2 |
| **A wrong Protected from a checked row** | Rule A2 of 09: no known weakness becomes Protected | The evaluator |
| **Track 1 is done and no finding improved** | It is the stated expectation. T2-1 is placed fourth, or before the launch in its smallest form, so that the first measured gain comes early | The owner, at the first judged checkpoint |
| **The count of names falls because names moved somewhere the counter does not read** | The counter reads every Go file of the reader packages and the files that they embed | The reviewer |

## Scope and next decisions

**Excluded.** A change of behavior in track 1. Lock-file readers. The saved fields. A list of
known exceptions. The Twig path. A fact file of a scanned project. The records that were never
sent to the model, which
[#350](https://github.com/zazzcode/zazzles/issues/350) and
[#429](https://github.com/zazzcode/zazzles/issues/429) own, in the worktree `scan-issues-350-429`.

**What the owner decides now:** [N-1 to N-5, N-7 and N-8](#needed-now). N-1, N-2, N-5 and N-7
block the baseline. N-3 and N-4 block only the demonstration. N-8 sets the order around the
launch.

**The next authorized step** after approval is contract 20, written with `spec-builder`, and the
amendments of contract 09. Nothing is implemented before the owner approves the plan and the
contract.

## Appendix: the decisions of the first plan

The first plan numbered 45 decisions. Their text is in git at `e5306342e`.

| Old number | State now |
| --- | --- |
| 4, 19, 32 | Answered: the approach, the first slice and the order of this plan |
| 10, 18, 27, 40 | Answered: judged scans are approved. The list is 09's, in N-7 |
| 1, 31 | Asked again as N-3, for track 2 only, and as N-5 |
| 35, 42, 43 | In N-7, with contract 09 |
| 41 | Replaced by N-2 |
| 2, 3, 39 | Waiting for track 2: versions and proofs |
| 12, 14, 26 | Waiting for track 2: the wording, with T2-1 |
| 13, 15, 16, 21, 25 | No longer needed: there is no list of known exceptions, the count is a generated file, and the review shape is this plan's |
| 6, 17 | Deferred with the saved fields, 03 |
| 22, 45 | No longer needed: T1-4 moves the saved word as data, with equal output |
| 23, 44 | Waiting for track 2, with 08 |
| 24, 36, 37, 38 | Waiting for track 2: the rewrite of 07, and the meaning of the check of an encoding row |
| 5, 7, 8, 9, 20 | Deferred with the Twig path |
| 11 | Later, as before |
| 28 | Replaced by the download rule: each package is asked for |
| 29, 30 | Waiting for track 2: T2-4 and T1-11 |
| 33 | Open, outside this plan: #864 stays an issue |
| 34 | Waiting for track 2: T2-7 |
