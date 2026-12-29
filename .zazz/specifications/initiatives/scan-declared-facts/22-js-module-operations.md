# Declared facts 22 — The calls of `child_process` and `fs` of the JavaScript reader, as rows

**State:** in [the specification history](../../index.md#declared-facts). A track 1 contract: it changes no finding.

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-22-js-module-operations` (*new*)
**Initiative:** [Declared facts](index.md), item T1-2 of [track 1](implementation-plan.md#track-1--the-roadmap)
**Milestone:** none assigned
**Deliverable:** the 6 process calls of `child_process`, the 24 file calls of `fs` and the 6 spellings of the two
modules are 36 rows of four tables in `scan/internal/analysispacks/declared_facts_javascript.go` (*new*). The reader of
JavaScript and TypeScript asks the tables at the 73 places in 7 files where it quoted these names. The names test
looks for a name of one word only where it can be matched. Scan output is byte-identical
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one branch, one pull request, stacked on the first slice
**Base of the pull request:** `scan-declared-facts-20-python-command-calls` (draft pull request #899), at
`9c4e0b98e` or later. It becomes a base only after its review passes are done
([review before stacking](../../../standards/pr-process.md#review-before-stacking))
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable), from the code and from a prototype that was built and run for this page
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "22" · **Tracking:** the run log only
**Implementation:** one lead (Opus). It needs no subagent but the verifier
**Review:** Opus, in two to four passes on the draft pull request. Fable if a second pass finds one more form of one
problem ([models for each role](../../../standards/project-preferences.md#models-for-each-role))

**The number, and the sibling slice.** This slice is 22 in
[the plan's table of contracts](implementation-plan.md#the-contracts-and-their-slices). Slice 25, the positional
options of `subprocess.Popen`, is also stacked on the first slice. The two touch different files: 25 changes the rows
file and the reader of Python, and 22 those of JavaScript, the names test and one passage of a standard. Whichever of
the two is built second is rebased by the lead on the other, or merges it. Neither waits for the other.

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [literals](#d-1--the-73-literals-and-what-replaces-each) ·
[first test](#d-2--the-test-that-is-green-on-the-base-first) · [shared code](#d-3--what-the-shared-code-gains) ·
[rows](#d-4--the-rows) · [reader](#d-5--how-the-reader-asks) · [names test](#d-6--the-names-test-and-a-name-of-one-word) ·
[cost](#d-7--the-count-and-the-cost-of-a-lookup) · [proof](#d-8--the-proof-that-nothing-moved) ·
[what stays](#d-9--what-stays-in-the-reader-named) · [conditionals](#language-specific-conditionals) ·
[five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read on 2026-12-28 in an export of the first slice's branch at `9c4e0b98e`;
`scan/internal/langjs` was last changed at `73d35daaa` and `scan/internal/parse`, `langjava` and `langphp` at
`9111eb06f`. *Run*: run for this contract on 2026-12-28 in that export, outside the checkout. *Prototype*: the change
of [section 8](#8-execution-sequence), built in a second export and run. *New*: a name that this deliverable creates;
`rg` finds none in `scan/` today.

**The prototype** is in a scratch folder outside the repository and may be gone when this is built. The lead names
the folder to the implementer. This page is complete without it.

- `prototype.diff`: every hand-written file of the change, 877 lines in 14 files, against the export with the
  first test.
- `node_module_call_shapes_test.go` and `node-module-call-shapes.golden.txt`: the first test and its golden file.
- `out/`: the output of each run of [D-8](#d-8--the-proof-that-nothing-moved).

Where a file of the prototype and this page differ, this page holds.

## 0. Capability

### Why we need this

The owner, 2026-12-28: "I also do not want any library or function names hard coded", and "the idea was to
centralize 'names' for functions and libraries in the Go data structure instead of scattered through the code".
[The first slice](20-python-command-calls.md) built the table, the lookup and the names test, and moved the process
calls of Python. This slice is the first move for JavaScript and TypeScript, and the first with names of one word.

`scan/internal/langjs` quotes the calls of `child_process` and `fs`, and the spellings of the two modules, at 73
places in 7 files (*code*). A person who asks "which functions of `fs` does the scanner know?" finds one table in
`path_node.go`, and then five more files that compare the same names again, each with a meaning of its own. The plan
knew of three of the seven files.

### What changes

| Today | After this slice |
| --- | --- |
| `nodeCommandOps` in `command_node.go` holds 6 names, and `nodeFSOps` in `path_node.go` holds 24 | `NodeCommandCalls` and `NodeFSCalls` (*new*) in `declared_facts_javascript.go` (*new*) hold the 30 rows |
| `childProcessModule` and `fsCoreModule` compare a module with 6 spellings. `serverOnlyReason`, `templateCall` and four functions of `node_builtins.go` compare with some of them again | `NodeCommandModules` and `NodeFSModules` (*new*) hold the 6 spellings as rows. Each of those places asks them |
| `sensitiveMiddlewareCallees` in `path_chain.go` names the 6 process calls again | It takes them from the table, as `dangerousNames` of the Python reader does |
| `templateCall` and `fileDocumentation` compare with `readFile` and `readFileSync` | The row says as data that the call gives the content of a file, and how |
| `serverOnlyReason` lists five spellings and not `node:fs/promises` | The row of each spelling says it. The odd one stays odd, and it is visible as one field of one row |
| The names test looks for `exec` in every reader. `langjava`, `langphp` and `langpy` quote that word for a method of their own language | A name of one word is looked for in the reader of its language and in `parse`. A name with a dot is looked for everywhere, as before |

**A scan gives the same bytes.** No record, gap, status or text differs.

### What it gives up, said plainly

- **No row is checked.** Every row is moved as the reader held it. Whether `fs.open` only reads was not compared with
  Node. That is track 2.
- **Where today's reading is odd, it stays odd.** [D-2](#d-2--the-test-that-is-green-on-the-base-first) pins what the
  reader does, not what Node does. Three such places are named in [section 10](#10-open-questions).
- **`exec` and `open` stay quoted in `langjs`,** at 12 places with another meaning, and each is one line of the file of
  other meanings. `fs` and `child_process` stay in one list of the modules of Node.
  [D-6](#d-6--the-names-test-and-a-name-of-one-word) gives the lines.
- **Not every name of `fs` leaves.** Five member names that are no row of the two tables stay quoted, with the modules
  `zlib`, `crypto`, `timers` and `path`. [D-9](#d-9--what-stays-in-the-reader-named) names each.
- **The names test changes, and reaches less far.** It is an existing test, so the pull request carries a
  [test change alert](../../../standards/pr-process.md#test-change-alert). One passage of a standard changes with
  it. [D-6](#d-6--the-names-test-and-a-name-of-one-word) says what passes the test after the change.
- **No finding improves.** That is the [stated expectation](implementation-plan.md#the-approach-centralize-first-tighten-second) for track 1.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.** Then
  [agent execution](../../../standards/agent-execution.md).
- [Contract 20](20-python-command-calls.md), end to end, with its change log. This page builds on its code and uses its
  words: the row, the rows file, the names test with rule A and rule B, the file of other meanings, the counted words.
- The plan: [the approach](implementation-plan.md#the-approach-centralize-first-tighten-second),
  [shared design](implementation-plan.md#shared-design), [the roadmap](implementation-plan.md#track-1--the-roadmap),
  [the order of work](implementation-plan.md#the-order-of-work) and
  [verification](implementation-plan.md#verification-and-review). Where the plan differs from this page, this page
  holds, and [section 10](#10-open-questions) lists the differences.
- Standards: [the general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
  [code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md#protect-existing-tests-during-a-repair),
  [scan design](../../../standards/scan-design.md#one-rule-for-every-language),
  [pull request process](../../../standards/pr-process.md) and [sizes](../../../standards/pr-slices.md). Look the
  final file list up in `.zazz/standards/index.yaml`.
- Code (*code*):

| What | Where |
| --- | --- |
| The shared types, and the table of the first slice | `scan/internal/analysispacks/declared_facts.go`, `declared_facts_python.go`, `declared_facts_test.go` |
| The names test | `scan/cli/reader_names_test.go`, `reader_names_collector_test.go`, `testdata/reader-names-other-meanings.txt` |
| The two tables, and the two functions that know a module | `nodeCommandOps`, `childProcessModule`, `nodeCommandBinding` and `commandCall` in `scan/internal/langjs/command_node.go`; `nodeFSOps`, `fsCoreModule`, `fsMember`, `nodeFSBinding` and `pathCall` in `path_node.go` |
| The five other files | `sensitiveMiddlewareCallees` in `path_chain.go`; `serverOnlyReason` in `next_practice.go`; `readFileValue` and `templateCall` in `xss_template_flow.go`; `fileDocumentation` in `rendered_document.go`; `nodeCompletion`, `nodeErrorFirst`, `nodeModuleOf` and `nodeModule` in `node_builtins.go` |
| The contract constants, and the families | `NodeShellContract` and `NodeArgvContract` in `scan/internal/analysispacks/command.go`; `NodeFSContract` in `path.go`; `Families` in `families.go` |
| Test helpers that the new test uses | `writeTree` in `command_test.go`, `nextRepo` in `nextjs_test.go`, the flag `update` in `parse_test.go`, all in `scan/internal/langjs` |
| The two proofs of equal output | `TestArchitectureBaseline` in `scan/cli/architecture_baseline_test.go`; `TestCompareApplications` in `scan/cli/compare_applications_test.go` |

## 2. Invariants

1. **Scan output is byte-identical.** For any scanned tree the report of the head equals the report of the base.
2. **No name of a row is quoted in the reader of its language,** but at the places that the file of other meanings
   lists with their meaning.
3. **A lookup is one map read and allocates nothing.** A reader goes through no interface and no registry.
4. **The first test is not edited.** `TestNodeModuleCallShapes` and its golden file are the same bytes in the commit
   that adds them and at the head.
5. **No existing test, fixture or golden file changes,** with three exceptions that this page names: the two files of
   the names test, the count in `TestDeclaredFactsCount`, and the file of other meanings.
6. **`analysispacks` imports no reader.** Each reader asks only the tables of its own language.
7. **`Get` keeps its meaning,** and `Table` gains no method.
8. **A row is never needed to find a weakness.** This slice adds no detection and removes none.

## 3. Scope

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 22 | `scan-declared-facts-22-js-module-operations` | `scan-declared-facts-20-python-command-calls` | 19, and 2 fixtures | [Start gates](#start-gates) | Criteria 2, 8, 9 and 12 of [section 6](#6-acceptance-criteria) |

| File | State | Why |
| --- | --- | --- |
| `scan/internal/langjs/node_module_call_shapes_test.go` | New | `TestNodeModuleCallShapes` ([D-2](#d-2--the-test-that-is-green-on-the-base-first)) |
| `scan/internal/langjs/testdata/node-module-call-shapes.golden.txt` | New, a fixture, made by the test on the base | What the reader does today, 2,373 lines |
| `scan/internal/analysispacks/declared_facts_javascript.go` | New | Three constants, five types and four tables ([D-4](#d-4--the-rows)) |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | New | The names of the modules, the allocation test, two benchmarks ([D-7](#d-7--the-count-and-the-cost-of-a-lookup)) |
| `scan/internal/analysispacks/declared_facts.go` | Modified | One constant, `TagPath` ([D-3](#d-3--what-the-shared-code-gains)) |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified, an existing test | Four lines in the count of `TestDeclaredFactsCount` |
| `scan/internal/langjs/command_node.go`, `path_node.go` | Modified | The two tables are deleted. The functions read the rows ([D-5](#d-5--how-the-reader-asks)) |
| `scan/internal/langjs/path_chain.go`, `next_practice.go`, `xss_template_flow.go`, `rendered_document.go`, `node_builtins.go` | Modified | Each asks a table where it quoted a name |
| `scan/cli/reader_names_test.go`, `reader_names_collector_test.go` | Modified, existing tests | Rule A for a name of one word ([D-6](#d-6--the-names-test-and-a-name-of-one-word)) |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified, a fixture | The first 16 lines |
| `.zazz/standards/general-detection.md` | Modified | One passage: how far the names test reaches ([D-6](#the-sentence-of-the-standard-and-the-comment-of-the-test)) |
| This page, `index.md`, `implementation-plan.md`, `.zazz/specifications/index.md` | New and modified | The contract, the state, and what [section 10](#10-open-questions) asks of the plan |

**Strict scope.** Product code changes only in the two files of `analysispacks` that are no test and in the seven
files of `langjs`. Nothing under `scan/internal/analysis`, `judge`, `report`, `pipeline`, `parse`, `langpy`, `langphp`
or `langjava` changes. One passage of one standard changes: the paragraph that the first slice added to
[general detection](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) says how
far the names test reaches, and that changes here.

**Out of scope.** Each stays as it is today.

- Any change of a binding: `nodeCommandBinding` and `fsMember` decide as today which call is which member of which
  module.
- Any saved field, report line, generated page, lock-file reader or check of a row against Node.
- Every other table of `langjs`, and every name of [D-9](#d-9--what-stays-in-the-reader-named).
- A second lookup method, a key of two parts, a field for the status of a row
  ([D-3](#d-3--what-the-shared-code-gains)).
- A repair of one of the three odd readings of [section 10](#10-open-questions). Each is a change of behavior.
- Any other sentence of a standard, and any page under `docs/`.

### Start gates

1. This contract passed its review, and the lead settled for the build that [OQ-1 and OQ-2](#10-open-questions) are
   taken as recommended. The owner authorized on 2026-12-28 that each next slice is built unattended on the
   recommended answers of its contract, as a draft pull request stacked on the one before. The owner answers both
   questions at the merge, as for contract 20. The build does not wait for the owner.
2. The review passes of the first slice are done and their findings resolved.
3. The lead names the folder `<SAMPLES>` with the eight samples of
   [contract 09](09-findings-baseline.md#d-2--the-sample-set), one folder for each.
4. The code under `scan/` on the base equals `9c4e0b98e`: `git diff --quiet 9c4e0b98e <base> -- scan`. If it does
   not, list the files that differ. If a file of `scan/internal/langjs` differs, do [step 1](#8-execution-sequence),
   then stop and tell the lead which lines of the golden file differ from the hash of
   [D-2](#d-2--the-test-that-is-green-on-the-base-first), and run the search of
   [D-1](#d-1--the-73-literals-and-what-replaces-each) again. If only other files differ, go on: tell the lead in the
   report, and expect other line numbers in [D-1](#d-1--the-73-literals-and-what-replaces-each) and other counts in
   [D-6](#d-6--the-names-test-and-a-name-of-one-word) for the packages that changed.

## 4. Decisions

### D-1 · The 73 literals, and what replaces each

Searched with `rg` for each of the 36 names, quoted, in every Go file under `scan/` and `tools/`; for each name
inside a longer literal and inside a raw string; and for every use of the two tables and of the eight functions that
read them (*code*). The names test of the prototype made the same search with the collector of the first slice, and
found the last two places of this table. Line numbers are of `73d35daaa`.

| # | File and line | Literal | How it is matched today | After |
| ---: | --- | --- | --- | --- |
| 1 to 6 | `command_node.go:17` to `22` | The 6 keys of `nodeCommandOps`: `exec`, `execSync`, `execFile`, `execFileSync`, `spawn`, `spawnSync` | By the name of the member, at lines 73, 83 and 188. The module is proven before or after, by `childProcessModule` | The keys of `NodeCommandCalls`. `Get` at the three places |
| 7, 8 | `command_node.go:26` | `child_process`, `node:child_process` | `childProcessModule`: the whole module name of an import or a `require`, at lines 32, 66, 90 and 95 | The keys of `NodeCommandModules`. `childProcessModule` asks `Get` |
| 9 | `command_node.go:189` | `child_process.`, a prefix | It is no match: the saved name of the operation, `child_process.exec` | The constant `NodeChildProcess`, and the dot in the reader |
| 10 to 33 | `path_node.go:22` to `39` and `41` to `46` | The 24 keys of `nodeFSOps` | By the name of the member, at lines 199 and 325, after `fsMember` proved the module | The keys of `NodeFSCalls`. `Get` at the two places |
| 34 to 37 | `path_node.go:51` and `53` | `fs`, `node:fs`, `fs/promises`, `node:fs/promises` | `fsCoreModule`: the whole module name, with the answer whether it is the promises object. Seven callers in two files | The keys of `NodeFSModules`. `fsCoreModule` asks `Get` and returns `Promises` |
| 38 | `path_node.go:71` | `fs/promises` | No match: the name given to `require('fs').promises` | The constant `NodeFSPromises` |
| 39, 40 | `path_node.go:104` and `106` | `fs`, `fs/promises` | No match: the first part of the saved name of the operation, `fs.readFile` or `fs/promises.readFile` | The constants `NodeFS` and `NodeFSPromises` |
| 41 to 46 | `path_chain.go:17` and `18` | The 6 process names again, in `sensitiveMiddlewareCallees` | **By the last name of a member on any receiver, or by a bare name, with no proof of a module** (lines 57 and 63). The meaning is another: a stage of a route that holds such a call is read as a handler | The loop over `NodeCommandCalls.Names()`, once, when the package starts |
| 47 to 51 | `next_practice.go:317` | `fs`, `node:fs`, `fs/promises`, `child_process`, `node:child_process` | `serverOnlyReason`: the whole module name of any import. **`node:fs/promises` is not in the list** | `ServerOnly` of the row of `NodeFSModules`, and `childProcessModule` |
| 52 | `xss_template_flow.go:101` | `readFile` | No match. It is the third argument of `modelCallback`, which only asks whether it ends in `.then`, `.forEach` or `.map` (`xss_storage.go:167`) | The empty string, which ends in none of them either |
| 53, 54 | `xss_template_flow.go:121` | `readFile`, `readFileSync` | By the name of the member, after `nodeFSBinding` | `Content` of the row is not `NodeFSContentNone` |
| 55 to 58 | `xss_template_flow.go:142` | The four spellings of `fs` | The whole module name that `libraryObject` returns: a second way of proving the module, apart from `fsMember` | `fsCoreModule` |
| 59, 60 | `xss_template_flow.go:143` | `readFile`, `readFileSync` | By the name of the member. The promises object is not asked for, so `readFileSync` of `fs/promises` counts here | `Content` of the row, the same way |
| 61 | `rendered_document.go:215` | `readFileSync` | By the name of the member, after `fsMember`, and not of the promises object | `Content` of the row is `NodeFSContentReturned` |
| 62 to 65 | `node_builtins.go:34` and `50` | `fs`, `fs/promises`, twice | After `strings.TrimPrefix(module, "node:")`: so the four spellings | `fsCoreModule` |
| 66 to 71 | `node_builtins.go:95`, `107` and `117` with `96`, `108` and `118` | `fs` three times, each followed by `fs/promises` | After the same `TrimPrefix`: `fs` or `node:fs`, then the member `promises`. The second literal is the name that is returned | `fsModuleItself` (*new*), and the constant `NodeFSPromises` |
| 72, 73 | `node_builtins.go:129` | `fs`, `fs/promises` | After the same `TrimPrefix` | `fsCoreModule` |

- **No name is matched by a part of its spelling.** There is no test of the suffix `Sync`, no prefix and no pattern
  with one of the names in `langjs` or `parse` (*code*). `node:` is cut at eight places, in `node_builtins.go`,
  `call_index.go` and `page_calls.go`. It is a word of how Node spells a module and no name of a library, and it stays.
- **A destructured `require` and an import are no second lists.** `readCommandDestructuring` and `readFSDestructuring`
  keep the member names of the scanned file in `commandNames` and `fsNames`, and the reader asks the table with them.
- **The tables have no other reader.** No test and no document outside the proposals names `nodeCommandOps`,
  `nodeFSOps`, `childProcessModule` or `fsCoreModule` (*code*).
- **What quotes a row name after the move** is listed in [D-6](#d-6--the-names-test-and-a-name-of-one-word): 16 places
  with another meaning. `analysispacks/command.go` and `path.go` quote `child_process` and `fs` as the library of an
  operation contract. They are no reader, and they are not part of this slice.
- **Tests of `scan/internal/langjs` quote the names many times.** Tests are not part of a reader, and none is edited.
- **The search that proves it,** attached to the pull request with its output. A line that is a comment is left out.
  On the base it prints 86 lines: the 73 literals and the 13 below. At the head it must print exactly the 13 lines of
  whole literals of [D-6](#d-6--the-names-test-and-a-name-of-one-word) (*run*, *prototype*):

```bash
for n in exec execSync execFile execFileSync spawn spawnSync readFile readFileSync writeFile writeFileSync \
  appendFile appendFileSync createReadStream createWriteStream unlink unlinkSync rm rmSync open openSync \
  copyFile copyFileSync rename renameSync readdir readdirSync stat statSync lstat lstatSync \
  child_process node:child_process fs node:fs fs/promises node:fs/promises child_process.; do
  rg -n -F "\"$n\"" scan/internal/langjs scan/internal/parse -g '*.go' -g '!*_test.go'
done | rg -v '^[^:]+:[0-9]+:\s*//'
```

`rg` must be in the shell that runs it: without it the loop prints nothing either, so the 86 lines on the base are
part of the proof. One comment of `xss_template_flow.go` quotes `"fs/promises"` in an example, on the base and at the
head; the last filter leaves it out. The search finds a name as a whole literal. `TestReaderNames` looks for the same
form on every run, in `langjs` and `parse`. Neither sees the forms that
[D-6](#what-passes-the-names-test-after-the-change) lists.

### D-2 · The test that is green on the base first

**Why it comes first.** The fixtures and the samples do not run all of the code that this slice replaces (*code*,
counted in the sources of the three JavaScript samples and in the fixtures of `scan/internal/langjs/testdata` and
`scan/cli/testdata`):

| Form | Fixtures | Juice Shop, vuln-nextjs, oss-oopssec-store |
| --- | --- | --- |
| `import { execSync } from 'child_process'`, and from `node:child_process` | Yes | Yes |
| `const cp = require('child_process')`, and `const { exec } = require(...)` | Yes | **No.** So `readCommandDestructuring` never runs on a sample |
| `import fs from 'fs'`, `from 'node:fs'`, `from 'fs/promises'`, `from 'node:fs/promises'` | All but `fs/promises` without `node:` | Yes, all four |
| `const { readFileSync } = require('node:fs')` | One file | **No** |
| `fs.promises`, in any of its eight forms | One file, `require('fs').promises` | **No** |
| `import * as cp from 'child_process'`, a `require` with `node:child_process` | **No** | **No** |
| A module of a Next.js project that client code imports and that imports `node:fs/promises` | **No** | Not known: the equal output would show a change, not that the form is there |

So equal output on the samples would pass a wrong row for several of the 36 names. `TestNodeModuleCallShapes` (*new*)
runs the replaced code for every name, and it is written and green before any product code changes.

**What it does.** It writes 394 small projects, reads each with `Analyze`, and writes each report as lines that it
compares with a golden file.

| Part | Projects | What it tells apart |
| --- | ---: | --- |
| 1 · Every way of binding, for every spelling | 15 ways × 5 spellings of `child_process`, and 23 ways × 7 spellings of `fs` | `require` and `import`; a default, a namespace and a named import; a destructured and a renamed member; `var`; TypeScript; the eight forms of the promises object; a binding that is assigned again, shadowed or missing. Three of the spellings of each module are controls that are no row: a local file, a longer path and another package |
| 2 · Every member in every argument form | 8 members of `child_process` × 28 forms, and 30 members of `fs` × 15 forms, 6 of them again on the promises object | A text, a template, an array, an options object with `shell` as `true`, `false`, a text and a value, a callback, a spread, an interpreter, an awaited call and a call whose result is sent. The last members of each list are controls that are no row: `fork`, `existsSync`, `realpathSync`, `watch`, `mkdir`, `access`, and a made-up name |
| 3 · The other places that ask for the member | One for each of the 38 members | A stage before the last one, by a member of anything and by a bare name; a helper that makes the call; a callback, by which of its two parameters holds the value; a function that nothing calls; a guard with `realpathSync`; a module that is only named |
| 4 · A document read from a file | One for each of the 38 members | `yaml.load(m.K('documents/contract.yaml', 'utf8'))` shown by a page: only `readFileSync` gives the document |
| 5 · A module that only a server can load | 11 spellings × 4 kinds of import | The practice observation NX-BP-05, with its text. `node:fs/promises` gives none today |

- **A line** is the project, the entry, and one record. A command record and a path record are written in full: the
  operation, the contract, the shell modes or the role, each operand with its slot and the text of its argument, each
  path with its protection, the gaps with their text, the blockers. Any other record is written with its kind, the
  number of its dependencies and the kinds of its gaps and blockers, because what a call returns shows there. The
  records of input validation are left out. In a binding project the records of one member are one line. A project
  without a command record, a path record and an observation is one line. The last line of a project counts its
  entries and names those that are no route.
- **`A`, `B` and `C`** are `req.query.a`, `b` and `c`, so a line shows which argument went to which slot.
- **The whole reports, for the builder.** With `ZAZZLES_NODE_SHAPES_REPORTS=<absolute path>` the test also writes
  every report as JSON, with the temporary folder replaced. Two commits can then be compared byte for byte. The
  golden file holds chosen fields only, so that an unrelated change of a reader does not have to rewrite it.

**The whole test,** as it ran (*prototype*). It takes its names from its own lists on purpose, not from the code under
test.

```go
package langjs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The names and module spellings below are written out on purpose: the test must not take
// them from the code under test. The last names of each list are controls: members and
// spellings that are no row, which must keep giving no record.
var (
	nodeShapeCommandNames = strings.Fields(`exec execSync execFile execFileSync spawn spawnSync fork zzz`)
	nodeShapeFSNames      = strings.Fields(`
		readFile readFileSync writeFile writeFileSync appendFile appendFileSync createReadStream createWriteStream
		unlink unlinkSync rm rmSync open openSync copyFile copyFileSync rename renameSync
		readdir readdirSync stat statSync lstat lstatSync
		existsSync realpathSync watch mkdir access zzz`)
	// The members that the binding projects call. Every member is called in the form projects.
	nodeShapeFSBindingNames = strings.Fields(`readFile readFileSync rename open statSync createReadStream existsSync zzz`)

	nodeShapeCommandModules  = strings.Fields(`child_process node:child_process ./child_process child_process/promises other-lib`)
	nodeShapeFSModules       = strings.Fields(`fs node:fs fs/promises node:fs/promises ./fs fs-extra node:fs/other`)
	nodeShapePracticeModules = strings.Fields(`child_process node:child_process fs node:fs fs/promises node:fs/promises zlib node:zlib path fs-extra ./fs`)
)

// A nodeShapeBinding is one way in which a file binds a module and calls its member K.
// head has S for the module spelling, NAMES for the members by their own names and
// RENAMED for the members with other local names; call has K for the member.
type nodeShapeBinding struct{ name, file, head, call string }

var nodeShapeBindings = []nodeShapeBinding{
	{"require", "app.js", "const m = require('S');", "m.K"},
	{"require-var", "app.js", "var m = require('S');", "m.K"},
	{"require-direct", "app.js", "", "require('S').K"},
	{"require-destructured", "app.js", "const { NAMES } = require('S');", "K"},
	{"require-destructured-renamed", "app.js", "const { RENAMED } = require('S');", "z_K"},
	{"import-default", "app.mjs", "import m from 'S';", "m.K"},
	{"import-namespace", "app.mjs", "import * as m from 'S';", "m.K"},
	{"import-named", "app.mjs", "import { NAMES } from 'S';", "K"},
	{"import-named-renamed", "app.mjs", "import { AS } from 'S';", "z_K"},
	{"import-equals", "app.ts", "import m = require('S');", "m.K"},
	{"typescript-default", "app.ts", "import m from 'S';", "m.K"},
	{"reassigned", "app.js", "let m = require('S'); m = other();", "m.K"},
	{"shadowed", "app.js", "const m = require('S');", "((m) => m.K)(other())"},
	{"unbound", "app.js", "", "m.K"},
	{"unbound-name", "app.js", "", "K"},
	// The promises object of fs.
	{"promises-member", "app.js", "const m = require('S');", "m.promises.K"},
	{"promises-direct", "app.js", "", "require('S').promises.K"},
	{"promises-alias", "app.js", "const p = require('S').promises;", "p.K"},
	{"promises-destructured", "app.js", "const { NAMES } = require('S').promises;", "K"},
	{"promises-of-destructured", "app.js", "const { promises } = require('S');", "promises.K"},
	{"promises-import-default", "app.mjs", "import m from 'S';", "m.promises.K"},
	{"promises-import-named", "app.mjs", "import { promises } from 'S';", "promises.K"},
	{"promises-import-renamed", "app.mjs", "import { promises as p } from 'S';", "p.K"},
}

// The argument forms. Q stands for the call, and A to C for three request values, so that
// the record shows which argument went to which slot.
var (
	nodeShapeCommandForms = []struct{ name, text string }{
		{"none", "Q()"},
		{"one", "Q(A)"},
		{"constant", "Q('ls')"},
		{"text", "Q('ls ' + A)"},
		{"template", "Q(`ls ${A}`)"},
		{"two", "Q(A, B)"},
		{"array", "Q(A, [B, C])"},
		{"array-constant", "Q('ls', ['-l', A])"},
		{"array-empty", "Q(A, [])"},
		{"array-spread", "Q(A, [...B])"},
		{"spread", "Q(...A)"},
		{"shell-true", "Q(A, { shell: true })"},
		{"shell-false", "Q(A, { shell: false })"},
		{"shell-text", "Q(A, { shell: '/bin/sh' })"},
		{"shell-dynamic", "Q(A, { shell: B })"},
		{"array-shell-true", "Q(A, [B], { shell: true })"},
		{"array-shell-false", "Q(A, [B], { shell: false })"},
		{"array-shell-text", "Q('ls', [A], { shell: 'cmd.exe' })"},
		{"options-other", "Q(A, { cwd: B, env: C })"},
		{"options-spread", "Q(A, { ...B })"},
		{"options-name", "Q(A, B, C)"},
		{"callback", "Q(A, (err, out) => { res.send(out) })"},
		{"array-callback", "Q(A, [B], (err, out) => { res.send(out) })"},
		{"options-callback", "Q(A, { cwd: B }, function (err, out) { res.send(out) })"},
		{"interpreter", "Q('sh', ['-c', A])"},
		{"interpreter-windows", "Q('cmd', ['/c', A])"},
		{"awaited", "await Q(A)"},
		{"result", "res.send('<p>' + Q(A) + '</p>')"},
	}
	nodeShapeFSForms = []struct{ name, text string }{
		{"none", "Q()"},
		{"one", "Q(A)"},
		{"constant", "Q('notes.txt')"},
		{"text", "Q('files/' + A)"},
		{"template", "Q(`files/${A}`)"},
		{"encoding", "Q(A, 'utf8')"},
		{"two", "Q(A, B)"},
		{"three", "Q(A, B, C)"},
		{"options", "Q(A, { encoding: B })"},
		{"callback", "Q(A, (err, data) => { res.send(data) })"},
		{"two-callback", "Q(A, B, (err, data) => { res.send(data) })"},
		{"awaited", "res.send(await Q(A))"},
		{"result", "res.send('<p>' + Q(A) + '</p>')"},
		{"result-two", "res.send('<p>' + Q('notes.txt', A) + '</p>')"},
		{"spread", "Q(...A)"},
	}
)

// The forms in which a member of the promises object of fs is called too.
var nodeShapePromisesForms = strings.Fields(`one two three callback awaited result`)

const (
	nodeModuleCallShapesGolden = "testdata/node-module-call-shapes.golden.txt"
	// With this variable set to an absolute path, the test also writes every whole report
	// to that file, so that two commits can be compared byte for byte.
	nodeModuleCallShapesReports = "ZAZZLES_NODE_SHAPES_REPORTS"
)

// TestNodeModuleCallShapes pins how the reader reads the calls of child_process and of fs:
// in each way of binding the module, for each spelling of the module, for each member and
// in each argument form. It also pins the other places that ask for these names: a stage
// of a route before the last, a helper that makes the call, a callback that the module
// calls, a document that is read from a file, and a module that only a server can load.
// It was written and green before the names moved into tables, and must pass unchanged after.
func TestNodeModuleCallShapes(t *testing.T) {
	var out []string
	reports := map[string]json.RawMessage{}
	run := func(project string, files map[string]string, next bool) {
		var root string
		if next {
			root = nextRepo(t, files)
		} else {
			root = t.TempDir()
			writeTree(t, root, files)
		}
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, nodeShapeLines(project, r)...)
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		reports[project] = json.RawMessage(strings.ReplaceAll(string(raw), root, "<root>"))
	}
	values := func(text string) string {
		for _, v := range "ABC" {
			text = strings.ReplaceAll(text, string(v), "req.query."+strings.ToLower(string(v)))
		}
		return text
	}
	const prelude = "const app = express();\n"
	express := func(file string) string {
		if file == "app.js" {
			return "const express = require('express');\n"
		}
		return "import express from 'express';\n"
	}

	for _, kind := range []struct {
		name            string
		modules, names  []string
		binding         []string
		forms           []struct{ name, text string }
		promisesMembers bool
	}{
		{"command", nodeShapeCommandModules, nodeShapeCommandNames, nodeShapeCommandNames, nodeShapeCommandForms, false},
		{"fs", nodeShapeFSModules, nodeShapeFSNames, nodeShapeFSBindingNames, nodeShapeFSForms, true},
	} {
		// 1. Every way of binding, for every spelling of the module.
		for _, module := range kind.modules {
			for _, b := range nodeShapeBindings {
				if strings.HasPrefix(b.name, "promises-") && !kind.promisesMembers {
					continue
				}
				var renamed, as []string
				for _, k := range kind.binding {
					renamed, as = append(renamed, k+": z_"+k), append(as, k+" as z_"+k)
				}
				head := strings.NewReplacer("S", module, "NAMES", strings.Join(kind.binding, ", "), "RENAMED", strings.Join(renamed, ", "), "AS", strings.Join(as, ", ")).Replace(b.head)
				var src strings.Builder
				src.WriteString(express(b.file) + head + "\n" + prelude)
				for _, k := range kind.binding {
					q := strings.NewReplacer("S", module, "K", k).Replace(b.call)
					fmt.Fprintf(&src, "app.get('/%s/call', (req, res) => { %s; res.end() });\n", k, values(q+"(A, B)"))
					fmt.Fprintf(&src, "app.get('/%s/result', (req, res) => { %s });\n", k, values("res.send('<p>' + "+q+"(A) + '</p>')"))
					fmt.Fprintf(&src, "app.get('/%s/callback', (req, res) => { %s });\n", k, values(q+"(A, (err, data) => { eval(data) })"))
				}
				run(kind.name+" binding "+b.name+" "+module, map[string]string{b.file: src.String()}, false)
			}
		}
		// 2. Every member in every argument form, and with the promises object of fs.
		for _, k := range kind.names {
			var src strings.Builder
			src.WriteString(express("app.js") + "const m = require('" + kind.modules[0] + "');\n" + prelude)
			for _, form := range kind.forms {
				fmt.Fprintf(&src, "app.get('/%s', async (req, res) => { %s });\n", form.name, values(strings.ReplaceAll(form.text, "Q", "m."+k)))
				if kind.promisesMembers && slices.Contains(nodeShapePromisesForms, form.name) {
					fmt.Fprintf(&src, "app.get('/promises/%s', async (req, res) => { %s });\n", form.name, values(strings.ReplaceAll(form.text, "Q", "m.promises."+k)))
				}
			}
			run(kind.name+" forms "+k, map[string]string{"app.js": src.String()}, false)

			// 3. The other places that ask for the member.
			other := express("app.js") + "const m = require('" + kind.modules[0] + "');\nconst { " + k + " } = require('" + kind.modules[1] + "');\n" + prelude +
				// A stage before the last one: is it read as a handler of its own?
				"app.get('/stage/member', (req, res, next) => { thing." + k + "(1); eval(req.query.a); next() }, (req, res) => { res.end() });\n" +
				"app.get('/stage/name', (req, res, next) => { " + k + "(1); eval(req.query.a); next() }, (req, res) => { res.end() });\n" +
				// A helper that makes the call.
				"function helper(x) { return m." + k + "(x) }\n" +
				"app.get('/helper', (req, res) => { res.send('<p>' + helper(req.query.a) + '</p>') });\n" +
				"function wrapped(x, done) { m." + k + "(x, done) }\n" +
				"app.get('/wrapped', (req, res) => { wrapped(req.query.a, (err, data) => { res.send(data) }) });\n" +
				// A callback that the module calls: which of its parameters holds what the route gave?
				"app.get('/callback/error', (req, res) => { m." + k + "(req.query.a, (err, data) => { eval(err) }) });\n" +
				"app.get('/callback/data', (req, res) => { m." + k + "(req.query.a, (err, data) => { eval(data) }) });\n" +
				// The same in a function that nothing calls.
				"function later(err, data) { eval(data) }\n" +
				"function job(p) { m." + k + "(p, later) }\n" +
				"function inline(p) { m." + k + "(p, (err, data) => { eval(data) }) }\n" +
				"function kept(p) { const w = m." + k + "(p, (err, data) => { eval(data) }); return w }\n" +
				// A guard on the resolved path, and a module that is only named.
				"app.get('/guard', (req, res) => { const full = require('path').resolve('/srv/files', req.query.a); if (!m.realpathSync(full).startsWith('/srv/files/')) { return res.end() } m." + k + "(full); res.end() });\n" +
				"app.get('/reference', (req, res) => { const lib = m; const base = m.constants; lib." + k + "(base + req.query.a); res.end() });\n"
			run(kind.name+" other "+k, map[string]string{"app.js": other}, false)

			// 4. A document that is read from a file and shown by a page.
			run(kind.name+" document "+k, map[string]string{
				"server.js":               "const express = require('express'); const ui = require('swagger-ui-express'); const m = require('" + kind.modules[0] + "'); const yaml = require('js-yaml'); const app = express();\nconst doc = yaml.load(m." + k + "('documents/contract.yaml', 'utf8')); app.use('/reference', ui.serve, ui.setup(doc));\n",
				"documents/contract.yaml": "openapi: 3.0.0\ninfo: {title: Service, version: '1.0'}\npaths: {}\n",
			}, false)
		}
	}
	// 5. A module of a Next.js project that client code imports: is it one that only a server can load?
	for _, module := range nodeShapePracticeModules {
		for _, style := range []struct{ name, text string }{
			{"default", "import m from 'S';"}, {"named", "import { k } from 'S';"}, {"namespace", "import * as m from 'S';"}, {"bare", "import 'S';"},
		} {
			run("practice "+style.name+" "+module, map[string]string{
				"app/page.tsx": "\"use client\";\nimport { label } from '../lib/tool';\nexport default function Page() { return <p>{label}</p> }\n",
				"lib/tool.ts":  strings.ReplaceAll(style.text, "S", module) + "\nexport const label = 'x';\n",
			}, true)
		}
	}

	if path := os.Getenv(nodeModuleCallShapesReports); path != "" {
		raw, err := json.MarshalIndent(reports, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := strings.Join(out, "\n") + "\n"
	if *update {
		if err := os.WriteFile(filepath.FromSlash(nodeModuleCallShapesGolden), []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(filepath.FromSlash(nodeModuleCallShapesGolden))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(out) {
		t.Errorf("%d lines, want %d", len(out), len(want))
	}
	for i := 0; i < len(out) && i < len(want); i++ {
		if out[i] != want[i] {
			t.Errorf("line %d\n got: %s\nwant: %s", i+1, out[i], want[i])
		}
	}
}

// nodeShapeLines gives one report as lines. A command record and a path record are written
// in full. Another record is written with its kind and the kinds of its gaps, because
// what a call returns shows there; the records of input validation are left out. In a
// binding project the records of one member are one line. A project without a command
// record, a path record and an observation gives one line.
func nodeShapeLines(project string, r *analysis.AnalysisReport) []string {
	short := func(text string) string {
		for _, v := range "abc" {
			text = strings.ReplaceAll(text, "req.query."+string(v), strings.ToUpper(string(v)))
		}
		return strings.Join(strings.Fields(text), " ")
	}
	gaps := func(list []analysis.Gap, detail bool) string {
		var kinds []string
		for _, g := range list {
			if detail {
				kinds = append(kinds, g.Kind+"("+short(g.Detail)+")")
			} else {
				kinds = append(kinds, g.Kind)
			}
		}
		sort.Strings(kinds)
		return strings.Join(slices.Compact(kinds), ",")
	}
	operands := func(u analysis.CandidateUse, slot string, context []int, constant string, dynamic bool, dependencies int) string {
		var texts []string
		for _, i := range context {
			texts = append(texts, short(u.Context[i].Text))
		}
		return fmt.Sprintf("%s<-%s constant=%q dynamic=%v dependencies=%d", slot, strings.Join(texts, "+"), constant, dynamic, dependencies)
	}
	binding := strings.Contains(project, " binding ")
	names := map[string]string{}
	for _, e := range r.Entries {
		names[e.ID] = e.Kind + " " + e.Name
	}
	var lines []string
	decided := false
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			continue
		}
		blockers := ""
		if u.Completeness != nil {
			blockers = gaps(u.Completeness.Blockers, false)
		}
		line := fmt.Sprintf("%s dependencies=%d [gaps: %s] [blockers: %s]", u.Kind, len(u.Dependencies), gaps(u.Gaps, false), blockers)
		switch {
		case u.Command != nil:
			f := u.Command
			decided = true
			line = fmt.Sprintf("%s %s %s api=%s effective=%s argv=%s", u.Kind, f.Operation, f.ContractID, f.APIShellMode, f.EffectiveShellMode, f.ArgvShape)
			if !binding {
				var slots, paths []string
				for _, o := range f.Operands {
					slots = append(slots, operands(u, o.Slot, o.Context, o.Constant, o.Dynamic, len(o.Dependencies)))
				}
				for _, p := range f.Paths {
					paths = append(paths, p.Operand+":"+p.Protection)
				}
				line += fmt.Sprintf(" model=%v interpreter=%q joined=%v | operands: %s | paths: %s | gaps: %s | blockers: %s", u.APIModel != nil && u.APIModel.ID == f.ContractID, f.Interpreter, f.JoinedShellText, strings.Join(slots, "; "), strings.Join(paths, "; "), gaps(u.Gaps, true), blockers)
			}
		case u.Path != nil:
			f := u.Path
			decided = true
			line = fmt.Sprintf("%s %s %s role=%s", u.Kind, f.Operation, f.ContractID, f.Role)
			if !binding {
				var slots, paths []string
				for _, o := range f.Operands {
					slots = append(slots, operands(u, o.Slot, o.Context, o.Constant, o.Dynamic, len(o.Dependencies)))
				}
				for _, p := range f.Paths {
					paths = append(paths, p.Operand+":"+p.Protection)
				}
				line += fmt.Sprintf(" model=%v guards=%d | operands: %s | paths: %s | gaps: %s | blockers: %s", u.APIModel != nil && u.APIModel.ID == f.ContractID, len(f.Guards), strings.Join(slots, "; "), strings.Join(paths, "; "), gaps(u.Gaps, true), blockers)
			}
		}
		if strings.Contains(project, " document ") && u.Completeness != nil {
			var kinds []string
			for kind, list := range u.Completeness.Evidence {
				if strings.HasPrefix(kind, "document") {
					kinds = append(kinds, fmt.Sprintf("%s=%d", kind, len(list)))
				}
			}
			sort.Strings(kinds)
			line += " | evidence: " + strings.Join(kinds, ",")
		}
		lines = append(lines, project+"\t"+names[u.EntryID]+"\t"+line)
	}
	for _, p := range r.Practice {
		lines = append(lines, fmt.Sprintf("%s\tpractice\t%s %s %s", project, p.ID, p.Status, p.Detail))
		decided = true
	}
	if !decided && !strings.Contains(project, " other ") && !strings.Contains(project, " document ") {
		return []string{fmt.Sprintf("%s\tno command record, no path record and no observation, in %d entries", project, len(r.Entries))}
	}
	entry := func(line string) string { return strings.SplitN(line, "\t", 3)[1] }
	sort.SliceStable(lines, func(i, j int) bool { return entry(lines[i]) < entry(lines[j]) })
	if binding {
		// One line for each member: its routes are /<member>/call, /result and /callback.
		var joined []string
		for _, line := range lines {
			parts := strings.SplitN(line, "\t", 3)
			route := strings.SplitN(strings.TrimPrefix(parts[1], "http GET /"), "/", 2)
			if len(route) != 2 {
				joined = append(joined, line)
				continue
			}
			head := project + "\t" + route[0] + "\t"
			if n := len(joined); n > 0 && strings.HasPrefix(joined[n-1], head) {
				joined[n-1] += " || " + route[1] + ": " + parts[2]
			} else {
				joined = append(joined, head+route[1]+": "+parts[2])
			}
		}
		lines = joined
	}
	var entries []string
	for _, e := range r.Entries {
		if e.Kind != "http" {
			entries = append(entries, e.Kind+" "+e.Name)
		}
	}
	sort.Strings(entries)
	return append(lines, fmt.Sprintf("%s\tentries\t%d of http; %s", project, len(r.Entries)-len(entries), strings.Join(entries, "; ")))
}
```

**The golden file** is made on the base with the existing flag `update`, and never again:

```bash
go test ./scan/internal/langjs -run 'TestNodeModuleCallShapes$' -count=1 -update
go test ./scan/internal/langjs -run 'TestNodeModuleCallShapes$' -count=1
shasum -a 256 scan/internal/langjs/testdata/node-module-call-shapes.golden.txt
wc -l scan/internal/langjs/testdata/node-module-call-shapes.golden.txt
```

On `73d35daaa` the file has 2,373 lines, of which 168 are a project without a record, and the SHA-256
`2b9496c05f6d916375e855d2ebf5e69c28bd3ef17d8c3b52509c3ad51315e1ea` (*run*). The test takes 8 to 12 seconds. A file directly in
`scan/internal/langjs/testdata` is a fixture for the count of the pull request and no fixture of
`TestArchitectureBaseline`, which reads the folders (*code*).

**What the golden file says about today's reading,** for a reviewer who checks the rows against it (*run*):

| What | Today |
| --- | --- |
| `exec`, `execSync` | The contract of a shell command. The first argument is shell text whatever `shell` says, and `shell: false` gives the gap `command_shell_option_ignored` |
| `execFile`, `execFileSync`, `spawn`, `spawnSync` | The contract of an argument list. An array is the arguments. `shell: true` joins them into shell text |
| `fork`, and every member that is no row | No command record |
| The 12 members of `fs` that the promises object has too | A path record as `fs.<member>`, and as `fs/promises.<member>` on the promises object |
| The 12 other members | A path record as `fs.<member>`. None on the promises object |
| `writeFile`, `writeFileSync`, `appendFile`, `appendFileSync` | The second argument is the content |
| `copyFile`, `copyFileSync`, `rename`, `renameSync` | The second argument is a second path |
| `readFile`, `readFileSync` | What the call gives is the content of a file, and no longer the value of the request |
| `import m = require('fs')` of TypeScript | No record for any member. It is pinned as it is |
| A member of `fs` that is no row, as `m.existsSync` | No path record. Its callback is still read as one that gets the error first |
| A module that imports `node:fs/promises` | No observation NX-BP-05. The five other spellings give one |

**The test is strong enough** (*prototype*). 29 wrong changes were tried one by one, and each failed it:

| Wrong change | Fails |
| --- | --- |
| `exec` without `Shell`; `execFile` with it; `spawn` with the contract of `exec` | Yes, each |
| No row `node:child_process`; no row `node:fs`; `node:fs` as the promises object; `fs/promises` not as the promises object | Yes, each |
| `node:fs/promises` with `ServerOnly`; `fs/promises` without it | Yes, each |
| `readFile` without `Promises`; `readFileSync` with it | Yes, each |
| `readFile` without `Content`; `readFile` with the content returned; `readFileSync` with the content later; `stat` with `Content` | Yes, each. The second and the third by one line, of part 4 |
| `writeFile` without `Write`; `createWriteStream` with it; `rename` without `DualPath`; `unlink` with the role `read` | Yes, each |
| No row `lstatSync`; a row `existsSync`; a row `fork` | Yes, each |
| The constant `NodeFSPromises` as `fs/promise`; `NodeChildProcess` as `child-process` | Yes, each |
| `sensitiveMiddlewareCallees` without the six names | Yes |
| `nodeModule` without `fs`; `nodeErrorFirst` without `fs`; `fsModuleItself` true for the promises object; `nodeCompletion` without the test of `watch` | Yes, each |

The first run of the trials let two of them pass: `nodeErrorFirst` without `fs`, and `nodeCompletion` without `watch`.
Two routes of part 3 were added for them, `/callback/error` and `/callback/data`.

### D-3 · What the shared code gains

**One constant.** `declared_facts.go` gains this and nothing else:

```go
// TagPath marks the file calls that make a record of the family "path".
const TagPath Tag = "path"
```

`path` is a family of `Families` with an adapter for JavaScript and for TypeScript (*code*: `families.go`), so
`TestDeclaredFactsCount` accepts it.

**No key of two parts, and no `GetIn`.** The plan expected one more method for "a member of a resolved module"
([the row and the table](implementation-plan.md#the-row-and-the-table)). The code does not need it (*code*):

- **The reader asks for the module and for the member at different places.** `readCommandDestructuring` asks
  `childProcessModule` when it reads a `require`, long before a call. `nodeCommandBinding` asks for the member first,
  for every call with a member in the scanned code, and for the module only when the member is known. `fsMember`
  proves the module and returns the member, and four callers do not ask for a row at all.
- **So a key of two parts would be asked with a part missing.** The reader would need a second question, "is this a
  module of the table?", and with it a second method. Two tables with a key of one part are what the reader has today:
  a set of spellings, and a map by member.
- **A key of two parts would also repeat rows.** Each module has two or four spellings. 30 rows would become 96, or the
  reader would cut `node:` before it asks, which is spelling logic of the kind that this initiative takes out.
- **The cost is unchanged:** one map read for a member, and one for a module, where the reader made one map read and
  one or two string comparisons.

So this slice declares four tables with `declare(language, tag, rows)` as the first slice built it, and
[the seam](20-python-command-calls.md#the-seam-what-the-next-slices-rely-on) holds: `Get` keeps its meaning, and
`Table` gains no method. `GetIn` stays unbuilt until a table needs it
([do not build for a need that nobody has yet](../../../standards/design-principles.md#3-elegant-before-complex)).

**The language of the four tables is `lang.JavaScript`.** The reader of `langjs` reads JavaScript and TypeScript, and
the rows file is one for both. The names test now fails for a table whose language has no rows file
([D-6](#d-6--the-names-test-and-a-name-of-one-word)), so a table of `lang.TypeScript` cannot be declared by mistake.

### D-4 · The rows

This is the whole of `declared_facts_javascript.go` (*prototype*). The file is not named `declared_facts_js.go`: Go
compiles a file whose name ends in `_js.go` only for a browser. The first slice found it, tests it with
`TestRowsFileIsCompiled`, and corrected the plan. The owner's layout of one rows file for each language stands.

```go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/lang"

// The modules of Node whose calls the reader of JavaScript and TypeScript knows, by the
// name that a record shows: "child_process.exec", "fs.readFile", "fs/promises.readFile".
const (
	NodeChildProcess = "child_process"
	NodeFS           = "fs"
	NodeFSPromises   = "fs/promises"
)

// NodeCommandModule is a spelling under which a file loads the module child_process.
type NodeCommandModule struct{}

// NodeCommandModules are the spellings of child_process in an import or a require.
var NodeCommandModules = declare(lang.JavaScript, TagCommand, map[string]NodeCommandModule{
	"child_process":      {},
	"node:child_process": {},
})

// NodeCommandCall is what the reader holds for a function of child_process.
type NodeCommandCall struct {
	Contract string // the operation contract
	Shell    bool   // the first argument is always the text of a shell command
}

// NodeCommandCalls are the functions of child_process that start a process, by the name of
// the member. A name makes a record only when the reader also bound the call to the module.
// sensitiveMiddlewareCallees takes the names alone, as a member of anything.
var NodeCommandCalls = declare(lang.JavaScript, TagCommand, map[string]NodeCommandCall{
	"exec":         {Contract: NodeShellContract, Shell: true},
	"execSync":     {Contract: NodeShellContract, Shell: true},
	"execFile":     {Contract: NodeArgvContract},
	"execFileSync": {Contract: NodeArgvContract},
	"spawn":        {Contract: NodeArgvContract},
	"spawnSync":    {Contract: NodeArgvContract},
})

// NodeFSModule is a spelling under which a file loads the module fs or its promises object.
type NodeFSModule struct {
	// Promises: the module is the promises object of fs, as "fs/promises".
	Promises bool
	// ServerOnly: a module of a Next.js project that imports this spelling is one that only a
	// server can load (serverOnlyReason).
	ServerOnly bool
}

// NodeFSModules are the spellings of fs in an import or a require. "node:fs/promises" is not
// ServerOnly, on purpose: serverOnlyReason did not list it before the move, although Node loads
// the same module as for "fs/promises". It is recorded for a later repair.
var NodeFSModules = declare(lang.JavaScript, TagPath, map[string]NodeFSModule{
	"fs":               {ServerOnly: true},
	"node:fs":          {ServerOnly: true},
	"fs/promises":      {Promises: true, ServerOnly: true},
	"node:fs/promises": {Promises: true},
})

// NodeFSContent says whether a call gives the whole content of a file, and how.
type NodeFSContent int

const (
	// NodeFSContentNone: the call gives no content, or not the whole of it.
	NodeFSContentNone NodeFSContent = iota
	// NodeFSContentLater: the content comes to a callback or a promise, as with readFile.
	NodeFSContentLater
	// NodeFSContentReturned: the content is the result of the call, as with readFileSync.
	NodeFSContentReturned
)

// NodeFSCall is what the reader holds for a function of fs. The first argument is always
// the path.
type NodeFSCall struct {
	Role string // read, write or delete
	// Write: the second argument is the data that is written.
	Write bool
	// Promises: the promises object of fs has the function too.
	Promises bool
	// DualPath: the second argument is a path of its own, as in copyFile and rename.
	DualPath bool
	// Content: the call gives the whole content of the file.
	Content NodeFSContent
}

// NodeFSCalls are the functions of fs that read, write or delete a file, by the name of the
// member. A name makes a record only when the reader also bound the call to the module.
var NodeFSCalls = declare(lang.JavaScript, TagPath, map[string]NodeFSCall{
	"readFile":          {Role: "read", Promises: true, Content: NodeFSContentLater},
	"readFileSync":      {Role: "read", Content: NodeFSContentReturned},
	"writeFile":         {Role: "write", Write: true, Promises: true},
	"writeFileSync":     {Role: "write", Write: true},
	"appendFile":        {Role: "write", Write: true, Promises: true},
	"appendFileSync":    {Role: "write", Write: true},
	"createReadStream":  {Role: "read"},
	"createWriteStream": {Role: "write"},
	"unlink":            {Role: "delete", Promises: true},
	"unlinkSync":        {Role: "delete"},
	"rm":                {Role: "delete", Promises: true},
	"rmSync":            {Role: "delete"},
	"open":              {Role: "read", Promises: true},
	"openSync":          {Role: "read"},
	"copyFile":          {Role: "write", Promises: true, DualPath: true},
	"copyFileSync":      {Role: "write", DualPath: true},
	"rename":            {Role: "write", Promises: true, DualPath: true},
	"renameSync":        {Role: "write", DualPath: true},
	// Directory listing and metadata reads disclose names, sizes and times.
	"readdir":     {Role: "read", Promises: true},
	"readdirSync": {Role: "read"},
	"stat":        {Role: "read", Promises: true},
	"statSync":    {Role: "read"},
	"lstat":       {Role: "read", Promises: true},
	"lstatSync":   {Role: "read"},
})
```

- **Each row type is what the reader held beside the name.** `NodeCommandCall` and `NodeFSCall` are the two unnamed
  structs of the reader's tables, made named types. `NodeFSCall` gains one field, `Content`, for the two places that
  compared with `readFile` and `readFileSync`. `NodeFSModule` holds the answer of `fsCoreModule` and one field for the
  list of `serverOnlyReason`. `NodeCommandModule` is empty: the reader held a set.
- **Every field is read by the reader.** `ServerOnly` exists because the list of `serverOnlyReason` lacks one of the
  four spellings. It is false in one row. [OQ-2](#10-open-questions) asks whether that row is repaired later.
- **`Content` has three values,** because the two places differ: `templateCall` takes both calls, and
  `fileDocumentation` takes only the one whose result is the content.
- **Two tables for each family.** The category of a table is its family, and
  [a family with names of a second sort has a second table with its own row type](implementation-plan.md#the-tags-one-table-for-each-category):
  the calls, and the spellings of the module that has them.
- **The three constants are the names that a record shows.** They are the first part of the saved name of an
  operation, and each is also a key of a table, which `TestNodeModuleNames` holds.
- **36 rows:** 6 and 2 of the category `command`, 24 and 4 of the category `path`. 2 calls have `Shell`. 12 have
  `Promises`, 4 have `Write`, 4 have `DualPath`, 2 have `Content`. 3 spellings have `ServerOnly`.

### D-5 · How the reader asks

The change of the seven files of `langjs` (*prototype*). Nothing else in them changes. The full diff is
`prototype.diff`; this section gives every hunk that is more than the new name of a field.

**`command_node.go`.** `nodeCommandOps` is deleted with its comment.

```diff
+// childProcessModule reports a spelling of the module child_process.
 func childProcessModule(module string) bool {
-	return module == "child_process" || module == "node:child_process"
+	_, ok := analysispacks.NodeCommandModules.Get(module)
+	return ok
 }
@@ nodeCommandBinding, an identifier
-		if _, known := nodeCommandOps[b.name]; !known || bindingReassigned(m, name) {
+		if _, known := analysispacks.NodeCommandCalls.Get(b.name); !known || bindingReassigned(m, name) {
@@ nodeCommandBinding, a member
-		if _, known := nodeCommandOps[op]; !known {
+		if _, known := analysispacks.NodeCommandCalls.Get(op); !known {
@@ commandCall
-	spec := nodeCommandOps[op]
-	b := &jsCommandBuilder{f: f, facts: &analysis.CommandFacts{Operation: "child_process." + op, ContractID: spec.contract, Platform: "posix", APIShellMode: "disabled", EffectiveShellMode: "disabled", ArgvShape: "none", Operands: []analysis.CommandOperand{}, Paths: []analysis.CommandPath{}}}
+	spec, _ := analysispacks.NodeCommandCalls.Get(op)
+	b := &jsCommandBuilder{f: f, facts: &analysis.CommandFacts{Operation: analysispacks.NodeChildProcess + "." + op, ContractID: spec.Contract, Platform: "posix", APIShellMode: "disabled", EffectiveShellMode: "disabled", ArgvShape: "none", Operands: []analysis.CommandOperand{}, Paths: []analysis.CommandPath{}}}
```

Every other change of the file is `spec.shell` read as `spec.Shell`, at 9 places of `commandCall`, and
`spec.contract` as `spec.Contract` at 1 more.

**`path_node.go`.** `nodeFSOps` is deleted with its comment.

```diff
+// fsCoreModule reports a spelling of the module fs, and whether it is the promises object.
 func fsCoreModule(module string) (core, promises bool) {
-	switch module {
-	case "fs", "node:fs":
-		return true, false
-	case "fs/promises", "node:fs/promises":
-		return true, true
-	}
-	return false, false
+	row, ok := analysispacks.NodeFSModules.Get(module)
+	return ok, row.Promises
 }
@@ readFSDestructuring
 	if member == "promises" {
-		path = "fs/promises"
+		path = analysispacks.NodeFSPromises
 	}
@@ fsMember
-		label := "fs"
+		label := analysispacks.NodeFS
 		if promises {
-			label = "fs/promises"
+			label = analysispacks.NodeFSPromises
 		}
@@ nodeFSBinding
-	spec, known := nodeFSOps[b.op]
-	if !known || (b.promises && !spec.promisesToo) {
+	spec, known := analysispacks.NodeFSCalls.Get(b.op)
+	if !known || (b.promises && !spec.Promises) {
@@ pathCall
-	spec := nodeFSOps[binding.op]
+	spec, _ := analysispacks.NodeFSCalls.Get(binding.op)
 	if !ok {
 		if binding, ok = f.expressSendBinding(call, fn); ok {
 			contract = analysispacks.ExpressSendContract
-			spec.role, spec.write = "read", false
+			spec.Role, spec.Write = "read", false
 		}
 	}
```

Every other change of the file is `spec.role`, `spec.dualPath` and `spec.write` read as `spec.Role`, `spec.DualPath`
and `spec.Write`, at one place each of `pathCall`. `pathCall` asks the table before it knows whether the binding was
found, as it read the map: an empty name gives the zero row.

**`path_chain.go`,** with the import of `analysispacks`:

```diff
-var sensitiveMiddlewareCallees = map[string]bool{
-	"sendFile": true, "sendfile": true, "download": true, "render": true,
-	"extractAllTo": true, "extractAllToAsync": true,
-	"query": true, "exec": true, "execSync": true, "execFile": true, "execFileSync": true,
-	"spawn": true, "spawnSync": true,
-	// XSS-shaped response bodies (not bare res.end()/write() which almost every mw uses).
-	"send": true, "json": true,
-	"find": true, "findOne": true, "findAll": true, "findById": true, "findByPk": true,
-	"info": true, "error": true, "warn": true, "debug": true, "verbose": true, "silly": true,
-	"createLogger": true,
-	// Outbound clients (not Express router verbs).
-	"fetch": true, "axios": true,
-}
+var sensitiveMiddlewareCallees = func() map[string]bool {
+	names := map[string]bool{
+		"sendFile": true, "sendfile": true, "download": true, "render": true,
+		"extractAllTo": true, "extractAllToAsync": true,
+		"query": true,
+		// XSS-shaped response bodies (not bare res.end()/write() which almost every mw uses).
+		"send": true, "json": true,
+		"find": true, "findOne": true, "findAll": true, "findById": true, "findByPk": true,
+		"info": true, "error": true, "warn": true, "debug": true, "verbose": true, "silly": true,
+		"createLogger": true,
+		// Outbound clients (not Express router verbs).
+		"fetch": true, "axios": true,
+	}
+	// A call of a process function by its last name, whatever it is a member of.
+	for _, name := range analysispacks.NodeCommandCalls.Names() {
+		names[name] = true
+	}
+	return names
+}()
```

**`next_practice.go`,** with the import of `analysispacks`:

```diff
 	for _, imp := range m.imports {
+		file, _ := analysispacks.NodeFSModules.Get(imp.module)
 		switch {
-		case imp.module == "fs" || imp.module == "node:fs" || imp.module == "fs/promises" || imp.module == "child_process" || imp.module == "node:child_process":
+		case file.ServerOnly || childProcessModule(imp.module):
 			return "imports " + imp.module
```

**`xss_template_flow.go`,** with the import of `analysispacks`:

```diff
@@ readFileValue
 	if isFunction(last) {
-		f.modelCallback(last, v, "readFile")
+		// No method name: the callback gets the error first and the content second.
+		f.modelCallback(last, v, "")
 	}
 	return v
 }
 
+// fileContentCall reports a function of fs that gives the whole content of a file.
+func fileContentCall(member string) bool {
+	row, _ := analysispacks.NodeFSCalls.Get(member)
+	return row.Content != analysispacks.NodeFSContentNone
+}
+
@@ templateCall, an identifier
-		if b, ok := f.nodeFSBinding(call, fn); ok && (b.op == "readFile" || b.op == "readFileSync") && args.NamedChildCount() > 0 {
+		if b, ok := f.nodeFSBinding(call, fn); ok && fileContentCall(b.op) && args.NamedChildCount() > 0 {
@@ templateCall, a member
-	if library == "fs" || library == "node:fs" || library == "fs/promises" || library == "node:fs/promises" {
-		if (method == "readFile" || method == "readFileSync") && args.NamedChildCount() > 0 {
+	if core, _ := fsCoreModule(library); core {
+		if fileContentCall(method) && args.NamedChildCount() > 0 {
```

**`rendered_document.go`,** with the import of `analysispacks`:

```diff
 	binding, ok := fsMember(m, read, readFn)
 	encoding, encodingKnown := stringLiteral(readArgs[1], m.src)
-	if !ok || binding.op != "readFileSync" || binding.promises || !encodingKnown ||
+	row, _ := analysispacks.NodeFSCalls.Get(binding.op)
+	if !ok || row.Content != analysispacks.NodeFSContentReturned || binding.promises || !encodingKnown ||
```

**`node_builtins.go`,** with the import of `analysispacks`:

```diff
@@ nodeCompletion
-	switch strings.TrimPrefix(module, "node:") {
-	case "timers":
+	file, _ := fsCoreModule(module)
+	switch plain := strings.TrimPrefix(module, "node:"); {
+	case plain == "timers":
 		return (name == "setTimeout" || name == "setInterval" || name == "setImmediate") && sameNode(argumentAt(args, 0), arg)
-	case "fs", "fs/promises":
+	case file:
 		if name == "watch" || name == "watchFile" {
 			return false
 		}
-	case "zlib", "crypto":
+	case plain == "zlib", plain == "crypto":
 	default:
 		return false
 	}
@@ nodeErrorFirst
 	module, _ := s.nodeFunctionOf(m, calleeOf(call))
+	if file, _ := fsCoreModule(module); file {
+		return true
+	}
 	switch strings.TrimPrefix(module, "node:") {
-	case "fs", "fs/promises", "zlib", "crypto":
+	case "zlib", "crypto":
 		return true
 	}
@@ nodeModuleOf, a member
-		if strings.TrimPrefix(s.nodeModuleOf(m, unwrapTS(n.ChildByFieldName("object"))), "node:") == "fs" && textNode(n.ChildByFieldName("property"), m.src) == "promises" {
-			return "fs/promises"
+		if fsModuleItself(s.nodeModuleOf(m, unwrapTS(n.ChildByFieldName("object")))) && textNode(n.ChildByFieldName("property"), m.src) == "promises" {
+			return analysispacks.NodeFSPromises
 		}
@@ nodeModuleOf, an import
-			if imp.name == "promises" && strings.TrimPrefix(imp.module, "node:") == "fs" {
-				return "fs/promises"
+			if imp.name == "promises" && fsModuleItself(imp.module) {
+				return analysispacks.NodeFSPromises
 			}
@@ nodeModuleOf, a require
-				case len(ref.fields) == 1 && ref.fields[0] == "promises" && strings.TrimPrefix(path, "node:") == "fs":
-					return "fs/promises"
+				case len(ref.fields) == 1 && ref.fields[0] == "promises" && fsModuleItself(path):
+					return analysispacks.NodeFSPromises
@@ nodeModule
 func nodeModule(path string) bool {
+	if file, _ := fsCoreModule(path); file {
+		return true
+	}
 	switch strings.TrimPrefix(path, "node:") {
-	case "fs", "fs/promises", "zlib", "crypto", "timers":
+	case "zlib", "crypto", "timers":
 		return true
 	}
 	return false
 }
 
+// fsModuleItself reports a spelling of the module fs that is not its promises object.
+func fsModuleItself(module string) bool {
+	core, promises := fsCoreModule(module)
+	return core && !promises
+}
```

- **Why each is the same set.** After `strings.TrimPrefix(module, "node:")` the two names `fs` and `fs/promises` are
  exactly the four keys of `NodeFSModules`, and `fs` alone is exactly the two keys without `Promises`.
  `childProcessModule` compared with exactly the two keys of `NodeCommandModules`.
- **`serverOnlyReason`** reads `ServerOnly` in place of three comparisons. Its loop goes over a map of imports, so a
  module that imports two of these names one of them at random, today and after
  ([section 10](#10-open-questions)).
- **`readFileValue`** gave `modelCallback` the word `readFile`. `modelCallback` only asks whether the word ends in
  `.then`, `.forEach` or `.map`. The empty string ends in none, so the callback is read as before, and the literal
  leaves.
- **`sensitiveMiddlewareCallees`** is built once, when the package starts. `analysispacks` is initialized before
  `langjs`, which imports it.
- **The gap text `a disabling shell option does not turn exec into a safe argument-array API` stays as it is.** It is
  saved output. The word `exec` in it is one line of the file of other meanings.

### D-6 · The names test and a name of one word

**The problem.** Rule A of the first slice fails when one literal of any reader holds the whole name of a row. The 28
names of the first slice have a dot, so no reader holds one by chance. This slice brings names of one word. With the
rule as built, and the reader changed as [D-5](#d-5--how-the-reader-asks) gives it, the test fails at 53 places
(*prototype*):

| Package | Places | The words |
| --- | ---: | --- |
| `langjs` | 14 | `exec` 9, `open` 3, `fs` 1, `child_process` 1 |
| `parse` | 2 | `fs`, `open` |
| `langjava` | 4 | `exec`: the method of `Runtime` |
| `langphp` | 17 | `exec` 7, `unlink` 7, `open` 3: functions and methods of PHP |
| `langpy` | 16 | `exec` 5, `open` 8, `unlink` 2, `stat` 1: builtins and methods of Python |

37 of the 53 are in the reader of another language, where the word is a name of that language. A line of the file of
other meanings for each would say 37 times that a PHP function is no function of Node.

**The decision: a name of one word is looked for where it can be matched.** A reader reads the code of its own
language and no other. So a name of a table of JavaScript in `langphp` is never a moved name that came back. Rule A
becomes:

- A name **with a dot** is looked for in every reader and wherever it stands in a literal. This is the rule as built,
  unchanged, for all 28 names of the first slice.
- A name **of one word** is looked for in the reader of the language of its table and in `parse`, whose helpers
  every reader uses. There it counts as a whole literal or between spaces, as built.
- A table whose language has no rows file fails the test.

**What was weighed** against [nothing fragile](../../../standards/design-principles.md#4-nothing-fragile):

| Answer | What it costs | Why not, or why |
| --- | --- | --- |
| Lines of other meanings for all 53 places, as the plan gives it | 53 lines now, keyed by file and declaration. T1-4 makes `exec` and `unlink` rows of PHP, and each language's words then need lines in every other reader | **No.** In the last 40 merges to `stage` that changed a reader, 3 would have broken such lines, 2 of them by moving code in `langpy` and `langphp` with no name in the change (*run*). It is a list that each review extends |
| Rows keyed by module and member, so that the name of the row is `child_process.exec` and the word `exec` is no name | A key of two parts, which the reader does not need ([D-3](#d-3--what-the-shared-code-gains)). No line at all | **No. It hides the real case.** A reader that quotes `"execSync"` or `"readFile"` again, with the module proven by the table, would pass. Those are 28 of the 30 call names |
| The word `exec` on a list of ordinary words, for a package | One line for a word | **No.** The plan refused it for the same reason: a new `"exec"` that means the process call would pass |
| **A name of one word only in the reader of its language and in `parse`,** with a line for each place of another meaning there | 16 lines. One more argument of one function of the test | **Yes.** In the same 40 merges none would have touched a line (*run*). A whole name of a row in a literal of `langjs` or `parse` still fails. What passes is listed below |

**The cases, shown on the prototype** (*prototype*). Each was added to a copy, the test was run, and the copy was
restored.

| Change | Result |
| --- | --- |
| `"execSync"` in a new function of `langjs` | Fails: `langjs quotes the name of a row (package, file, declaration, word): langjs zz_a.go zzA execSync` |
| `"exec"` in a new declaration of `langjs` | Fails, the same way. Only the 9 listed places may hold it |
| `"readFile"` as a word of a list, `strings.Fields("alpha readFile beta")`, in `langjs` | Fails |
| `"node:fs/promises"` in `parse` | Fails |
| `"subprocess.run"` in `langjs` | Fails, as before: a name with a dot is looked for in every reader |
| `"exec"`, `"unlink"` and `"child_process"` in a new declaration of `langphp` | **Passes.** This is the change |
| `analysispacks.NodeFSCalls` in `langpy` | Fails by rule B: `zz_h.go uses NodeFSCalls of declared_facts_javascript.go` |
| A table declared with `lang.TypeScript` | Fails: `a table of "typescript": no reader has a rows file declared_facts_typescript.go` |
| `sqlSinkMethods` in `account.go` gets another name | Fails twice: the new place quotes a row name, and the line of the old place is stale. This is the cost of a line keyed by its declaration. It is loud, and the repair is one line |

#### What passes the names test after the change

The owner decides [OQ-1](#10-open-questions) on this list. Each line was tried on the prototype, by the writer or by
the reviewer of this page (*prototype*).

| Passes | Because | Before this slice |
| --- | --- | --- |
| A name of one word of JavaScript in `langphp`, `langpy` or `langjava`: `"exec"`, `"readFileSync"`, `"child_process"` | **This is the change.** No such reader reads JavaScript, so the word is no moved name there | It failed |
| `"child_process.exec"`, `"fs.readFile"` and `"module:fs"` in `langjs` | The name of the row is `exec`, `readFile` or `fs`. The joined form is no name of a row | The same: the rule as built looks for the name of a row |
| `"child_process."`, the prefix of [D-1](#d-1--the-73-literals-and-what-replaces-each), literal 9 | A name of one word counts only as a whole literal or between spaces | The same |
| `"readFile("` and `".readFileSync"` in `langjs` | The same: the word is a part of a longer literal | The same |
| `Operation == "exec"` inside `nodeShellOption`, or a new `"exec"` in any other declaration that has a line of other meanings | A line is keyed by file, declaration and word, not by the literal | The same: it is how the file of other meanings was built |
| A pattern, a name in parts, a table through an import under another name | [What the names test cannot see](20-python-command-calls.md#what-the-names-test-cannot-see), as built | The same |

So the sentence "a moved name does not come back" holds for one form: the whole name in one literal of the reader that
can match it, outside a listed declaration. For every other form the reviewer of a change to a reader looks, with the
search of [D-1](#d-1--the-73-literals-and-what-replaces-each) and the diff of the counted words. No form is added to
the test for them: a list of forms would grow with each review.

**What fails although it is no name of a library.** An ordinary word that is the name of a row now fails in `langjs`
and `parse` when it stands whole or between spaces: `"rename"`, a message such as `"do not open the file"`, or
`"unlink"` in `parse` (*prototype*). It is loud, and each costs one line of other meanings with the reviewer's
reading. The 24 names of `fs` hold five such words: `open`, `rename`, `stat`, `rm` and `unlink`.

#### The sentence of the standard and the comment of the test

The paragraph that the first slice added to
[general detection](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) says:
"`TestReaderNames` fails when one string literal of a reader holds the whole name of a row." After this slice that is
too wide, and the list of what the test does not see is too short. The passage on the test becomes this, and no other
part of the standard changes:

> `TestReaderNames` looks for the whole name of a row in one string literal of a reader. A name with a dot fails in
> every reader, also beside other text, as in `"subprocess.run("`. A name of one word fails only in the reader of its
> language and in the shared helpers of `scan/internal/parse`, and only as a whole literal or between spaces. A place
> (file, declaration and word) that `scan/cli/testdata/reader-names-other-meanings.txt` lists passes. It does not see
> a name in a pattern, a prefix, a name in parts, a name of one word joined to other text, as in `"fs.readFile"` or
> `"exec,spawn"`, a name with a dot joined to another word, as in `"call/subprocess.run"`, a table reached through an
> import of `analysispacks` under another name, or a library name that is no row yet, so the reviewer MUST look for
> each of these.

The comment of `TestReaderNames` says the same in the same words, in the diff below.

**The change of the test** (*prototype*). In `scan/cli/reader_names_test.go`:

```diff
@@ -184,14 +184,17 @@
 }
 
 // rowNamesInReader gives the places at which a reader quotes the name of a row, less the
-// places of other. A name with a dot, such as subprocess.run, counts wherever it stands in a
-// literal, so "subprocess.run(" is found. A single word, such as exec, counts only as a whole
-// literal or between spaces: inside a longer text it is an ordinary word.
-func rowNamesInReader(words []quotedWord, rows map[string]bool, other map[string]bool) []string {
+// places of other. rows are the names of every table, and own the names of the tables that
+// this reader can match: those of its language, and for the shared helpers those of every
+// language. A name with a dot, such as subprocess.run, counts in every reader and wherever it
+// stands in a literal, so "subprocess.run(" is found. A single word, such as exec, counts only
+// in a reader that can match it, and only as a whole literal or between spaces: inside a
+// longer text, and in the reader of another language, it is an ordinary word.
+func rowNamesInReader(words []quotedWord, rows, own, other map[string]bool) []string {
 	var out []string
 	for _, w := range words {
 		place := strings.Join([]string{w.Package, w.File, w.Declaration, w.Word}, "\t")
-		if rows[w.Word] && (w.Whole || strings.Contains(w.Word, ".")) && !other[place] {
+		if rows[w.Word] && (strings.Contains(w.Word, ".") || w.Whole && own[w.Word]) && !other[place] {
 			out = append(out, place)
 		}
 	}
@@ -263,20 +266,33 @@
 }
 
-// TestReaderNames fails when one string literal of a reader holds the whole name of a row, and
-// when a reader names a table of another language. It does not see a name in a pattern, a
-// prefix, a name in parts or an import of analysispacks under another name. It also prints,
-// with -v, how many words each reader quotes. That count fails nothing: a library name that is
-// no row yet passes when it is added to a reader. With ZAZZLES_READER_WORDS=<absolute path>
-// the test writes the counted words to that file, so that two commits can be compared.
+// TestReaderNames looks for the whole name of a row in one string literal of a reader. A name
+// with a dot fails in every reader, also beside other text, as in "subprocess.run(". A name of
+// one word fails only in the reader of its language and in the shared helpers of parse, and
+// only as a whole literal or between spaces. A place (file, declaration and word) that
+// testdata/reader-names-other-meanings.txt lists passes. It does not see a name in a pattern,
+// a prefix, a name in parts, a name of one word joined to other text, as in "fs.readFile" or
+// "exec,spawn", a name with a dot joined to another word, as in "call/subprocess.run", a table
+// reached through an import of analysispacks under another name, or a library name that is no
+// row yet. It also fails when a reader names a table of another language. With -v it prints
+// how many words each reader quotes. That count fails nothing. With
+// ZAZZLES_READER_WORDS=<absolute path> the test writes the counted words to that file, so that
+// two commits can be compared.
 func TestReaderNames(t *testing.T) {
 	internal := filepath.Join(scanModuleRoot, "internal")
 	grammar := grammarWords()
-	rows := map[string]bool{}
+	rows := map[string]bool{}              // the names of every table
+	byRows := map[string]map[string]bool{} // the names of the tables of one rows file
+	for _, reader := range readerPackages {
+		byRows[reader.rows] = map[string]bool{}
+	}
 	for _, table := range analysispacks.DeclaredTables() {
+		if byRows[string(table.Language)] == nil || table.Language == "" {
+			t.Errorf("a table of %q: no reader has a rows file %s%s.go", table.Language, rowsFilePrefix, table.Language)
+			continue
+		}
 		for _, name := range table.Names {
 			rows[name] = true
+			byRows[string(table.Language)][name] = true
 		}
 	}
+	byRows[""] = rows // the shared helpers of parse read every language
 	declared, err := declaredIn(filepath.Join(internal, "analysispacks"))
 	if err != nil {
 		t.Fatal(err)
@@ -305,10 +321,10 @@
 		lines = append(lines, list...)
 		t.Logf("%s: %d words at %d places", reader.dir, len(list), len(words))
 
-		for _, place := range rowNamesInReader(words, rows, nil) {
+		for _, place := range rowNamesInReader(words, rows, byRows[reader.rows], nil) {
 			standing[place] = true
 		}
-		for _, place := range rowNamesInReader(words, rows, other) {
+		for _, place := range rowNamesInReader(words, rows, byRows[reader.rows], other) {
 			t.Errorf("%s quotes the name of a row (package, file, declaration, word): %s. Ask the table in scan/internal/analysispacks/%s<language>.go instead. If the word means something else there, add the place with that meaning to scan/cli/%s", reader.dir, place, rowsFilePrefix, readerOtherMeaningsFile)
 		}
 		uses, err := tablesOfOtherLanguages(dir, reader.rows, declared)
```

In `scan/cli/reader_names_collector_test.go` the existing call gets the new argument, with the same expectation, and
one test is added:

```diff
@@ -116,7 +116,7 @@
 		rows[name] = true
 	}
 	other := map[string]bool{"reader\treader.go\tlisted\tlib_first": true}
-	found := rowNamesInReader(words, rows, other)
+	found := rowNamesInReader(words, rows, rows, other)
 	if want := []string{
 		"reader\treader.go\tlisted\tlib.second",
 		"reader\treader.go\tmessage\tlib.in_message",
@@ -129,6 +129,32 @@
 	}
 }
 
+// A name of one word is an ordinary word in the reader of another language: it is looked for
+// only where it can be matched. A name with a dot is looked for in every reader.
+func TestReaderNamesOfOneWord(t *testing.T) {
+	words := []quotedWord{
+		{"reader", "a.go", "f", "run", true},
+		{"reader", "a.go", "f", "lib.run", true},
+		{"reader", "a.go", "g", "run", false},
+		{"reader", "a.go", "h", "node:lib", true},
+		{"reader", "a.go", "listed", "run", true},
+	}
+	rows := map[string]bool{"run": true, "lib.run": true, "node:lib": true}
+	other := map[string]bool{"reader\ta.go\tlisted\trun": true}
+	for _, tt := range []struct {
+		name string
+		own  map[string]bool
+		want []string
+	}{
+		{"the reader of the language of the rows", rows, []string{"reader\ta.go\tf\trun", "reader\ta.go\tf\tlib.run", "reader\ta.go\th\tnode:lib"}},
+		{"the reader of another language", map[string]bool{}, []string{"reader\ta.go\tf\tlib.run"}},
+	} {
+		if got := rowNamesInReader(words, rows, tt.own, other); !slices.Equal(got, tt.want) {
+			t.Errorf("%s\n got: %q\nwant: %q", tt.name, got, tt.want)
+		}
+	}
+}
+
 func TestReaderAsksOnlyItsOwnTables(t *testing.T) {
 	dir := t.TempDir()
 	text := "package langone\n\nfunc f(q string) bool {\n\t_, a := analysispacks.OneCalls.Get(q)\n\t_, b := analysispacks.TwoCalls.Get(q)\n\treturn a && b && analysispacks.Shared != \"\"\n}\n"
```

**The file of other meanings** gets its first 16 lines (*prototype*). Its first comment line is extended to say "in
the reader of its language or in `parse`". The fields are separated by tabs.

| Package | File | Declaration | Word | Meaning |
| --- | --- | --- | --- | --- |
| `langjs` | `account.go` | `sqlSinkMethods` | `exec` | a method of an SQL client, matched by its last name on any receiver |
| `langjs` | `code_redirect.go` | `flow.interpreterCall` | `open` | window.open of a browser |
| `langjs` | `command_claims.go` | `jsRegexCall` | `exec` | the method exec of a regular expression |
| `langjs` | `command_node.go` | `flow.nodeShellOption` | `exec` | a word of the saved text of the gap command_shell_option_ignored |
| `langjs` | `page_calls.go` | `nodeStandard` | `child_process` | a module of Node itself, in a list with another meaning: a module that renders no page |
| `langjs` | `page_calls.go` | `nodeStandard` | `fs` | a module of Node itself, in a list with another meaning: a module that renders no page |
| `langjs` | `pglite.go` | `moduleSet.pgliteCall` | `exec` | the method exec of a PGlite database |
| `langjs` | `pglite_storage.go` | `flow.pgliteModelCall` | `exec` | the method exec of a PGlite database |
| `langjs` | `pollution_path_parts.go` | `pollutionExecParts` | `exec` | the method exec of a regular expression |
| `langjs` | `sql_libraries.go` | `moduleSet.sqlLibraryCall` | `exec` | the method exec of a better-sqlite3 database |
| `langjs` | `xss_angular_links.go` | `dialogOpener` | `open` | the method open of an Angular Material dialog |
| `langjs` | `xss_sql_storage.go` | `moduleSet.sqlCensus` | `open` | the scanner's own word for a table whose writes are not all known |
| `langjs` | `xss_sql_storage.go` | `sqlJSCall` | `exec` | the method exec of an SQLite database |
| `langjs` | `xss_storage.go` | `flow.modelCallValue` | `exec` | the method exec at the end of a Mongoose query |
| `parse` | `path_claims.go` | `pathReceivers` | `fs` | the name of a variable that holds a path or file module, matched by its spelling in every language |
| `parse` | `stored_census.go` | `storeCensus.writeSet` | `open` | the scanner's own word for a store whose writes are not all known |

- **13 are whole literals** and are what the search of [D-1](#d-1--the-73-literals-and-what-replaces-each) prints at the
  head. Two are words of the list `nodeStandard`. One is a word of a gap text.
- **`nodeStandard` holds `fs` and `child_process` with the same meaning as a row has: the module of Node.** The list
  has another use, and it is a later table with a category of its own
  ([D-9](#d-9--what-stays-in-the-reader-named)). Until then the two words are listed.
- **A line is added only with the reviewer's reading,** as contract 20 rules. A line at whose place no row name stands
  any more fails the test.

**The numbers,** at the base and with the change (*run*, *prototype*):

| Package | Words at the base | Words after this slice | Places at the base | Places after |
| --- | ---: | ---: | ---: | ---: |
| `langjava` | 464 | 464 | 1,750 | 1,750 |
| `langjs` | 3,048 | 3,019 | 18,715 | 18,639 |
| `langphp`, without the embedded file | 1,933 | 1,933 | 7,827 | 7,827 |
| `langpy` | 1,652 | 1,652 | 6,790 | 6,790 |
| `parse` | 798 | 798 | 1,863 | 1,863 |

- **Exactly 29 words leave `langjs`, and none comes:** the 5 process names without `exec`; the 23 file names without
  `open`; and `fs/promises`. This is the criterion. The other numbers are for reading only.
- **Words that are names of rows and stay counted:** `exec`, `open`, `fs` and `child_process`, at the 14 places of
  `langjs` above. The three spellings with `node:` have no form that the count counts.
- **76 places leave.**

### D-7 · The count and the cost of a lookup

- **`TestDeclaredFactsCount`** gets four lines, in the map that a change of a table edits by design:
  `"javascript/command/NodeCommandCall": 6`, `"javascript/command/NodeCommandModule": 2`,
  `"javascript/path/NodeFSCall": 24` and `"javascript/path/NodeFSModule": 4`. The line of Python does not change.
  These are new cases of an existing test, and the pull request names them.
- **`declared_facts_javascript_test.go`** (*new*; *prototype*) is this:

```go
package analysispacks

import "testing"

// TestNodeModuleNames holds the three names that a record shows to the spellings of the
// modules: each is a row, with node: and without it, and "fs/promises" is the promises object
// in both forms. TestDeclaredFactsCount holds the number of the rows.
func TestNodeModuleNames(t *testing.T) {
	for _, prefix := range []string{"", "node:"} {
		if _, ok := NodeCommandModules.Get(prefix + NodeChildProcess); !ok {
			t.Errorf("%s%s is no row", prefix, NodeChildProcess)
		}
		if row, ok := NodeFSModules.Get(prefix + NodeFS); !ok || row.Promises {
			t.Errorf("%s%s: row %+v, found %v", prefix, NodeFS, row, ok)
		}
		if row, ok := NodeFSModules.Get(prefix + NodeFSPromises); !ok || !row.Promises {
			t.Errorf("%s%s: row %+v, found %v", prefix, NodeFSPromises, row, ok)
		}
	}
	for _, name := range NodeFSCalls.Names() {
		if row, _ := NodeFSCalls.Get(name); row.Role != "read" && row.Role != "write" && row.Role != "delete" {
			t.Errorf("%s: the role %q is not read, write or delete", name, row.Role)
		}
	}
}

// TestNodeLookupAllocatesNothing fails when a lookup of a module or of a member allocates:
// the reader asks for every call with a member of the scanned code.
func TestNodeLookupAllocatesNothing(t *testing.T) {
	names := []string{"execFileSync", "readFile", "node:fs/promises", "node:child_process", "query", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		for _, name := range names {
			if _, ok := NodeCommandCalls.Get(name); ok {
				found++
			}
			if _, ok := NodeFSCalls.Get(name); ok {
				found++
			}
			if _, ok := NodeFSModules.Get(name); ok {
				found++
			}
			if _, ok := NodeCommandModules.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 {
		t.Errorf("a lookup allocates %v times, want 0", allocations)
	}
	if found == 0 {
		t.Error("no name was found")
	}
}

// BenchmarkNodeLookup measures the two lookups that the reader makes for a call with a
// member: one that finds a row and one that finds none. BenchmarkNodeReaderMapLookup is the
// same on a plain map, as the reader had it before.
func BenchmarkNodeLookup(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		NodeFSCalls.Get("createReadStream")
		NodeCommandCalls.Get("findOne")
	}
}

func BenchmarkNodeReaderMapLookup(b *testing.B) {
	files, commands := map[string]NodeFSCall{}, map[string]NodeCommandCall{}
	for _, name := range NodeFSCalls.Names() {
		files[name], _ = NodeFSCalls.Get(name)
	}
	for _, name := range NodeCommandCalls.Names() {
		commands[name], _ = NodeCommandCalls.Get(name)
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = files["createReadStream"]
		_, _ = commands["findOne"]
	}
}
```

On an Apple M6, with other work running: 9.6 to 15.8 ns for `BenchmarkNodeLookup`, median 11.5, and 9.3 to 9.9 ns for
`BenchmarkNodeReaderMapLookup`, median 9.5, with 0 allocations for both (*prototype*). The ratio is 1.21.
`BenchmarkPipelineMixed` gave a median of 33,328 `allocs/op` on the base and 33,327 with the change, and for its second
case 33,355 and 33,357 (*prototype*).

**How many lookups there are.** The reader asked its map for every call with a member, and it asks the table for the
same calls. `serverOnlyReason` now makes one map read for each import where it made five comparisons. The four
functions of `node_builtins.go` make one map read where they compared with two names.

**Scan time** is measured as [contract 20 gives it](20-python-command-calls.md#d-7--the-count-and-the-cost-of-a-lookup),
with Juice Shop as the sample of this slice and vuln-django-play-plus as the control that has no JavaScript. Wall
times are recorded and gate nothing.

### D-8 · The proof that nothing moved

| What | Command | On the base (*run*) | With the change (*prototype*) |
| --- | --- | --- | --- |
| The code that the slice replaces | `go test ./scan/internal/langjs -run 'TestNodeModuleCallShapes$' -count=1` | Green, by construction | Green, test and golden file unchanged |
| The whole reports of its 394 projects | The same with `ZAZZLES_NODE_SHAPES_REPORTS`, then `cmp` | A file of 179 MB | The same bytes: `cmp` prints nothing |
| The fixtures | `go test ./scan/cli -run 'TestArchitectureBaseline$' -count=1` | Not run apart | `ok`, the golden file `scan/cli/testdata/architecture-baseline.json` not in the diff |
| The eight samples | The two commands below | 3,429 lines written | `0 lines gone and 0 lines new, with 0 reports that have another digest` |
| The packages | `go test ./scan/internal/langjs/... ./scan/internal/analysispacks/... ./scan/cli/... ./scan/internal/pipeline/... -count=1` | Not run | `ok`: 82 s, 1 s, 53 s and 19 s |
| Format and vet | `gofmt -l scan` and `go vet ./scan/...` | — | Both print nothing |

```bash
# on the base, after step 2 of section 8; all paths absolute
ZAZZLES_NODE_SHAPES_REPORTS="$SCRATCH/reports-base.json" \
  go test ./scan/internal/langjs -run 'TestNodeModuleCallShapes$' -count=1
ZAZZLES_COMPARE_APPS="<SAMPLES>" ZAZZLES_COMPARE_OUT="$SCRATCH/lines-base.txt" \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
# at the head: the equal mode fails on any difference
ZAZZLES_NODE_SHAPES_REPORTS="$SCRATCH/reports-head.json" \
  go test ./scan/internal/langjs -run 'TestNodeModuleCallShapes$' -count=1
cmp "$SCRATCH/reports-base.json" "$SCRATCH/reports-head.json"
ZAZZLES_COMPARE_APPS="<SAMPLES>" ZAZZLES_COMPARE_OUT="$SCRATCH/lines-head.txt" \
  ZAZZLES_COMPARE_WITH="$SCRATCH/lines-base.txt" ZAZZLES_COMPARE_EQUAL=1 \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
```

- `TestCompareApplications` is skipped without `ZAZZLES_COMPARE_APPS`, so `-v` is needed to see that it ran.
- **What the samples cannot show** is in the table of [D-2](#d-2--the-test-that-is-green-on-the-base-first). The
  whole reports of the 394 projects close that gap for the forms of the test. For a form that neither has, nothing
  is shown.
- **No judged scan.** An equal offline output cannot change a request to the model.
- **Two samples are held out** by [contract 09](09-findings-baseline.md#d-2--the-sample-set). The builder does not
  open the two files of lines. The summary line of the test is the evidence. If the equal mode fails, the builder
  reports the number of differing lines for each sample and stops.
- **The reports of the 394 projects are made by the test and hold no sample.** The builder may read them.

### D-9 · What stays in the reader, named

Each is a name of Node that `langjs` or `parse` still quotes after this slice. None is a row of the four tables.

| What | Where | Why it stays | When it moves |
| --- | --- | --- | --- |
| `promises`, the member of `fs` that is its promises object | `path_node.go` at 6 places, `node_builtins.go` at 3, `path_modeled.go` at 1 | It selects a module and is no call. Making it a row needs a table of members that are no operation | With the members below |
| `realpath`, `realpathSync` | `nodeRealpathCall` in `path_modeled.go` | Members of `fs` that are no operation of `nodeFSOps`: a row in `NodeFSCalls` would make a path record | A next move of this reader: a table of the members of `fs` that change a path |
| `watch`, `watchFile` | `nodeCompletion` in `node_builtins.go` | The same: members that are named to be left out | The same |
| `zlib`, `crypto`, `timers`, `setTimeout`, `setInterval`, `setImmediate` | `node_builtins.go` | Modules and functions of Node of no family | T1-6, with a category of their own |
| `nodeStandard`, the 42 modules of Node | `page_calls.go` | A list with another meaning. Two of its words are rows | T1-6, with a category of its own |
| `path`, `node:path` and the members of `pathModuleOps` | `path_modeled.go` | A module by an import, of the form of this slice. The plan did not list it for T1-2, and the search for its names was not made | The next move of this reader, with its own count |
| The 23 other names of `sensitiveMiddlewareCallees` | `path_chain.go` | Names by the last member on any receiver | [T1-7](implementation-plan.md#track-1--the-roadmap) |
| `sendFile`, `download`, `sendfile` and `express` | `expressSendBinding` in `path_node.go` | Framework names | T1-10 |
| `fs` in `pathReceivers` | `parse/path_claims.go` | A shared table with names of two languages, matched by the spelling of a variable | T1-11 |
| `exec`, `open` with another meaning | The 12 places of [D-6](#d-6--the-names-test-and-a-name-of-one-word) | Each is a name of another library, by the last member | T1-7 for the methods of SQL clients |

### Language-specific conditionals

**There is none in shared code.** `declared_facts.go` gains a constant and no branch. `lang.JavaScript` in the four
declarations is a registration entry: no behavior of a scan reads it. The row types and the constants of
`declared_facts_javascript.go` are data for one language in a shared package, as `PythonCommandCall` is; only `langjs`
reads them, and rule B fails when another reader does.

**The names test now reads the language of a table.** It is a test and changes no result of a scan. The table
`readerPackages` already maps a reader package to its rows file. Rule A uses the same table to say which names a reader
can match: those of the tables of its rows file, and all of them for `parse`. It is one selection rule for every
language, stated once: a reader matches names of its own language. No language is named in the rule.

### The five questions

1. **Which pattern is this?** A reader decides by comparing a name from the scanned code with a name that it holds,
   after it proved where the name comes from. The names are data, and data belongs in one place. The proof and the
   comparison stay in the reader.
2. **Which rule finds it, and which three cases show that?** The reader asks the table where it compared strings. The
   three cases of this slice are a member of a proven module (`nodeCommandBinding`, `nodeFSBinding`), the spelling of
   a module (`childProcessModule`, `fsCoreModule` and the five places that repeated them), and a second meaning of the
   same names (`sensitiveMiddlewareCallees`, `templateCall`, `fileDocumentation`, `serverOnlyReason`).
3. **Does it hold in every supported language?** The types and the names test are shared and name no language.
   `analysispacks` owns them. This slice moves names of JavaScript and TypeScript only. No form needs new reading: the
   reader binds a call to a module as it does today.
4. **What is the simplest version, and what would be lost?** Moving the two maps and leaving the rest. Lost: 43 of
   the 73 literals would stay, in six files, and the names test would fail on them or need a line for each. A key of
   two parts and a list of ordinary words were both tried on paper and left out
   ([D-3](#d-3--what-the-shared-code-gains), [D-6](#d-6--the-names-test-and-a-name-of-one-word)).
5. **How does it fail, and does somebody see it?** A row that differs from what the reader held fails
   `TestNodeModuleCallShapes`, as 29 wrong changes showed. A name that stays behind or comes back fails
   `TestReaderNames`. A lookup that allocates fails its test. A missed place is in the search of
   [D-1](#d-1--the-73-literals-and-what-replaces-each). The builder sees each before the pull request opens.

## 5. Agent implementation rules

- Work only in the assigned checkout and branch. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- Follow [section 8](#8-execution-sequence) in order. Step 1 is committed before any product file is touched.
- No paid model call, no judged scan, no download.
- Scan only the folder `<SAMPLES>` that the lead named. Do not open the files of lines that
  `TestCompareApplications` writes.
- Put scratch files, the two binaries, the reports of the first test and the files of lines outside the repository.
- A subagent gets an explicit model, and its description starts with the model in brackets. The report lists each
  one with its model. No Fable subagent.
- Record phases, deviations and evidence in the run log.

**Halt and tell the lead when**

- the golden file of step 1 has another hash than [D-2](#d-2--the-test-that-is-green-on-the-base-first) gives while
  `langjs` is at `73d35daaa`, or the test is not green on the base, or two runs on the base give different files;
- `TestNodeModuleCallShapes` fails after the change, and the cause is not a slip in a row or in the edit of
  [D-5](#d-5--how-the-reader-asks). Never edit the test or its golden file to make it pass;
- the two files of whole reports differ, the equal mode of `TestCompareApplications` reports a difference, or
  `TestArchitectureBaseline` fails. **One difference is checked first:** `serverOnlyReason` loops over a map, so the
  text of the observation NX-BP-05 names one of two modules at random when a file imports two of the six. Two runs
  of the same code can differ in that text. The eight samples have no such line today and the first test imports one
  module in a file, so the proof was stable in every run for this page. If only such a text differs, run the base
  against the base: when that differs the same way, it is this fault and no halt, and the report says so. A part whose difference cannot be removed without a change of behavior does not
  move in this slice: report it;
- an existing test, fixture or golden file would have to change, other than the three exceptions of
  [invariant 5](#2-invariants);
- the search of [D-1](#d-1--the-73-literals-and-what-replaces-each) prints a place that this page does not list, or
  the names test asks for a line of other meanings that [D-6](#d-6--the-names-test-and-a-name-of-one-word) does not
  give;
- the words that leave `langjs` are not exactly the 29 of [D-6](#d-6--the-names-test-and-a-name-of-one-word), or a word
  comes into or leaves any other reader;
- the diff needs a file outside [section 3](#3-scope), a method on `Table`, or a change of `declare`;
- a step cannot be built as written. Do not change a definition: report it.

## 6. Acceptance criteria

1. **The first commit** adds only `node_module_call_shapes_test.go` and its golden file, and the test is green on it.
   The golden file has the hash of [D-2](#d-2--the-test-that-is-green-on-the-base-first). *Check:* the commands of D-2
   at that commit.
2. **The first test is unchanged at the head.**
   *Check:* `git diff --exit-code <first commit> HEAD -- scan/internal/langjs/node_module_call_shapes_test.go scan/internal/langjs/testdata/node-module-call-shapes.golden.txt`,
   and the test is green at the head.
3. **`declared_facts_javascript.go` is as [D-4](#d-4--the-rows) gives it:** the 36 rows field by field, the three
   constants and the five types. *Check:* `TestDeclaredFactsCount` with its four new lines, `TestNodeModuleNames`, and
   criterion 2.
4. **The shared code gains one constant.** *Check:*
   `git diff <base> HEAD -- scan/internal/analysispacks/declared_facts.go` adds the three lines of
   [D-3](#d-3--what-the-shared-code-gains) and nothing else; `go doc ./scan/internal/analysispacks Table` shows the
   methods `Get` and `Names` only.
5. **`nodeCommandOps` and `nodeFSOps` are gone,** and the seven files read the rows as
   [D-5](#d-5--how-the-reader-asks) shows. *Check:* `rg -n 'nodeCommandOps|nodeFSOps' scan` prints nothing.
6. **No name of a row is quoted in `langjs` or `parse`,** but at the 16 listed places.
   *Check:* the search of [D-1](#d-1--the-73-literals-and-what-replaces-each) prints the 13 lines of whole literals of
   [D-6](#d-6--the-names-test-and-a-name-of-one-word) and no other, and 86 lines on the base; both outputs are in the
   pull request.
7. **`TestReaderNames` is green with the rule of [D-6](#d-6--the-names-test-and-a-name-of-one-word),** and the file of
   other meanings has exactly its 16 lines. *Check:* the test, `TestReaderNamesOfOneWord` and
   `TestReaderNamesCollector`; and the builder shows each row of the table of cases of D-6 once, by hand, and reverts
   it. The pull request gives the messages.
8. **Exactly the 29 words of [D-6](#d-6--the-names-test-and-a-name-of-one-word) leave `langjs`,** and no word comes into
   or leaves another reader.
   *Check:* `ZAZZLES_READER_WORDS=<file> go test ./scan/cli -run 'TestReaderNames$' -count=1 -v` at the commit of step 1
   and at the head. `diff` of the two files has 29 lines `< langjs` and no other. The printed counts of `langjs` go
   from 3,048 to 3,019 words and from 18,715 to 18,639 places when `langjs` is at `73d35daaa`.
9. **The output is equal** on the 394 projects of the first test, on the fixtures and on the eight samples. *Check:*
   `cmp` of the two files of whole reports prints nothing; `TestArchitectureBaseline` is green with
   `scan/cli/testdata/architecture-baseline.json` not in the diff; the equal mode of `TestCompareApplications` gives
   `0 lines gone and 0 lines new, with 0 reports that have another digest`.
10. **A lookup allocates nothing.** *Check:* `TestNodeLookupAllocatesNothing` and `TestDeclaredLookupAllocatesNothing`.
11. **The cost is as before.** In one run of
    `go test ./scan/internal/analysispacks -run '^$' -bench 'NodeLookup|NodeReaderMapLookup' -benchmem -count=5` the
    median of the five values of `BenchmarkNodeLookup` is at most 1.5 times the median of the five of
    `BenchmarkNodeReaderMapLookup`. One slow value fails nothing. Run it when no other build or test runs on the
    computer; if the medians fail under load, run it again quiet before it counts as a failure, and report both runs.
    The median `allocs/op` of each case of `BenchmarkPipelineMixed` is within 0.1% of the base. The wall times of
    [D-7](#d-7--the-count-and-the-cost-of-a-lookup) are recorded and gate nothing.
12. **No existing test file, fixture or golden file is in the diff,** but the four files of
    [invariant 5](#2-invariants). *Check:* `git diff --name-status <base>...HEAD` shows `M` for a test file or a file
    under `testdata` only at `scan/cli/reader_names_test.go`, `scan/cli/reader_names_collector_test.go`,
    `scan/cli/testdata/reader-names-other-meanings.txt` and `scan/internal/analysispacks/declared_facts_test.go`. The
    diff of the last adds four lines and removes none but the one line of Python that `gofmt` aligns again.
13. **The pull request carries the test change alert.** Its first line is
    `🚨 Existing tests changed — additional review required`, and below it: the tests of criterion 12, the old and the
    new rule A, the cases of [D-6](#d-6--the-names-test-and-a-name-of-one-word) with their results, what the change
    gives up with the table of what passes, the changed passage of the standard, and this statement: the owner's
    approval of the changed test is pending, and [OQ-1](#10-open-questions) is built on its recommended answer.
14. **`analysispacks` imports no reader.**
    *Check:* `go list -deps ./scan/internal/analysispacks | grep -E 'scan/internal/(lang(js|py|php|java)|parse)$'` prints nothing.
15. **One passage of one standard changed.** *Check:* `git diff <base>...HEAD -- .zazz/standards` shows only the
    passage of [D-6](#the-sentence-of-the-standard-and-the-comment-of-the-test) in `general-detection.md`, with the
    lines that its new length wraps again; `go test ./tools/docguard`; `go run ./tools/mdlint -base <base>`.
16. **The packages are green:**
    `gofmt -l scan` prints nothing; `go vet ./scan/...`; `go test ./scan/internal/langjs/... ./scan/internal/analysispacks/... ./scan/cli/... ./scan/internal/pipeline/... -count=1`.
17. **The size is reported:** `go run ./tools/prsize -base <base>` with its summary line, 19 counted files
    estimated, and the golden file declared as `generated` with its command.

## 7. Test strategy

| Test | Layer | Asserts | Criteria |
| --- | --- | --- | --- |
| `TestNodeModuleCallShapes`, new | The reader of `langjs`, through `Analyze` on generated projects | 2,373 lines: every spelling, every way of binding, every member in every form, and the five other places | 1, 2, 3, 5, 9 |
| `TestNodeModuleNames`, new | The four tables | The three constants are rows; the two spellings of each; the roles | 3 |
| `TestNodeLookupAllocatesNothing`, `BenchmarkNodeLookup`, `BenchmarkNodeReaderMapLookup`, new | The four tables | 0 allocations; the cost beside a plain map | 10, 11 |
| `TestDeclaredFactsCount`, existing, four new lines | The package list | Rows by table; each category is a family with an adapter for the language | 3 |
| `TestReaderNamesOfOneWord`, new | Rule A, on made-up words | A name of one word is found in its own reader and not in another; a name with a dot in both; a listed place in neither | 7 |
| `TestReaderNamesCollector`, existing, one call changed | The collector | As before | 7 |
| `TestReaderNames`, existing, changed | The five reader packages as they are | No row name where it can be matched; no table of another language; a table has a rows file; the printed count | 6, 7, 8 |
| `TestArchitectureBaseline`, existing | The fixtures | Equal output | 9 |
| `TestCompareApplications` in its equal mode, existing | The eight samples | Equal output | 9 |

- **A test change alert is needed,** for the two files of the names test. The count map and the file of other
  meanings are edited as they were built to be, and the alert names them too.
- **Other names and other shapes.** `TestNodeModuleCallShapes` covers all 36 names, with members and spellings
  that are no row as controls, not the names of a sample. The tests of the names test use made-up names.
- **Not tested here:** whether a row is right about Node. No row claims that yet.

## 8. Execution sequence

There are four commits: step 1 alone; steps 3 to 5 together; step 7; and the fixes of review. Steps 2 and 6 commit
nothing. `<base>` is the tip of `scan-declared-facts-20-python-command-calls` from which the
branch was made.

1. **The first test, on the unchanged reader.** Add `node_module_call_shapes_test.go` from
   [D-2](#d-2--the-test-that-is-green-on-the-base-first). Make the golden file with `-update`, run the test twice
   without the flag, compare the hash and the line count. Commit only these two files.
2. **The base for the comparisons.** Write the whole reports of the first test, the lines of the eight samples and the
   counted words of the readers ([D-8](#d-8--the-proof-that-nothing-moved), criterion 8). Build `scan-base` and run the
   benchmark of the pipeline ([D-7](#d-7--the-count-and-the-cost-of-a-lookup)). Run the search of
   [D-1](#d-1--the-73-literals-and-what-replaces-each): it finds the 73 literals. Nothing is committed.
3. **The rows.** Add `TagPath`, `declared_facts_javascript.go` and `declared_facts_javascript_test.go`, and the four
   lines of `TestDeclaredFactsCount`. `TestReaderNames` now fails by rule A as built, at the literals of D-1 that are a whole name and at the
   places of [D-6](#d-6--the-names-test-and-a-name-of-one-word): that is the failing test for the next two steps. Do
   not commit a red test: go on.
4. **The reader.** Make the edits of [D-5](#d-5--how-the-reader-asks). `TestNodeModuleCallShapes` is green unchanged.
   `TestReaderNames` fails at 53 places.
5. **The names test.** Make the change of [D-6](#d-6--the-names-test-and-a-name-of-one-word), and add the 16 lines.
   `TestReaderNames` is green. Commit steps 3 to 5 together.
6. **The proof.** Run every check of [section 6](#6-acceptance-criteria): the whole reports and `cmp`, the equal mode,
   the architecture baseline, the packages, the words that left, the search, the benchmarks, the scan time with
   `scan-head`, the cases of criterion 7.
7. **The standard and the documents.** Change the passage of
   [D-6](#the-sentence-of-the-standard-and-the-comment-of-the-test) in `general-detection.md`. Update the state in
   `index.md`, in the plan and in the root index, with what
   [section 10](#10-open-questions) asks of the plan, and the change log of this page. Run `mdlint` and `docguard`.
   Commit.
8. **The draft pull request** against `scan-declared-facts-20-python-command-calls`, with the body of
   [section 12](#12-agent-implementation-prompt), and `pr-review-fix-loop`.

## 9. Definition of done

- [ ] All 17 criteria of [section 6](#6-acceptance-criteria) hold, each with its command and result in the pull request.
- [ ] The pull request body starts with the test change alert, and has the search of D-1 with its output on the base
      and at the head, the 29 words that left, the words and places for each reader before and after, the result of
      `cmp`, the summary line of the equal mode, the two benchmarks, the scan times, and the `pr-size` block.
- [ ] The run log has each phase with its commit.
- [ ] The review passes are done and their findings resolved.
- [ ] The owner merged. No agent merges.

## 10. Open questions

**For the owner.** The contract is written on the recommended answer to each.

- **OQ-1 · How far the names test reaches for a name of one word.** The test that the owner chose fails today when
  any reader quotes the whole name of a row. With `exec`, `open`, `unlink` and `stat` as rows of JavaScript, that rule
  needs 37 lines to say that a word of PHP, Python or Java is no function of Node, and the next slices add to them.
  **Recommended, and written:** a name with a dot stays looked for in every reader. A name of one word is looked for
  in the reader of its language and in the shared helpers, with 16 lines for the places of another meaning there.
  **In plain words, what the owner accepts with it:** after this slice the PHP, Python and Java readers may quote
  `exec` or `readFile` and the test stays green, because they cannot read JavaScript. And the test never did, and does
  not now, see `"child_process.exec"`, `"fs.readFile"`, a prefix such as `"readFile("`, or a new `"exec"` inside one of
  the 13 listed declarations of `langjs`: a reviewer has to see those
  ([the list](#what-passes-the-names-test-after-the-change)). The other answer is the 53 lines, with the same blind
  forms. The build takes the recommended answer, and the owner confirms or changes it at the merge.
- **OQ-2 · `node:fs/promises` and the observation NX-BP-05.** A module of a Next.js project that imports `fs`,
  `node:fs` or `fs/promises` is taken as one that only a server can load. One that imports `node:fs/promises` is
  not. It looks like a name that was forgotten. This slice keeps it, as a row with `ServerOnly` false, because track 1
  changes no behavior. **Recommended:** repair it after this slice as a change of its own: one field of one row, with
  the records that move. The owner says whether it is an item of track 2 or an issue. The answer changes nothing in
  this build.

**For the lead: where this page differed from the plan,** and where each point is settled.

- **The number.** The plan numbers this slice 22, the output libraries 26, and the positions of `subprocess.Popen` 25.
  This page agrees.
- **[The roadmap](implementation-plan.md#track-1--the-roadmap), T1-2.** Corrected in the plan. It named 30 names at five
  places. There are 36 rows and 73 literals in 7 files. The plan and its review missed `xss_template_flow.go` with 9,
  `node_builtins.go` with 12 and `rendered_document.go` with 1. `sensitiveMiddlewareCallees` needs no flag and no
  exception: it takes the names from the table.
- **[The row and the table](implementation-plan.md#the-row-and-the-table).** Corrected in the plan: a member of a resolved
  module needs no key of two parts ([D-3](#d-3--what-the-shared-code-gains)).
  [The seam of contract 20](20-python-command-calls.md#the-seam-what-the-next-slices-rely-on) still expects `GetIn` from
  this slice. That page is the record of its own slice and stays as it is. For this slice D-3 holds.
- **[Enforcement by a test](implementation-plan.md#enforcement-by-a-test-not-by-a-list).** The plan now also links to
  [D-6](#d-6--the-names-test-and-a-name-of-one-word) for a name of one word. It names no file of `langjs` any more.
- **Three odd readings that this slice keeps.** Recorded as T2-12 in
  [the plan's list of track 2](implementation-plan.md#the-ordered-list), so that they outlive the slice. Each is a possible
  defect of the reader and none is repaired here:
  `node:fs/promises` in `serverOnlyReason` (OQ-2); `serverOnlyReason` loops over a map, so the text of NX-BP-05 for a
  module that imports two of the six modules can differ between two runs; and `templateCall` takes `m.readFileSync`
  of `fs/promises`, which Node does not have, as a read of a file.
- **Two operation contracts quote the modules.** `analysispacks/command.go` and `path.go` hold `"child_process"` and
  `"fs"` as the library of a contract. They could use the new constants. It is not in this slice, and the plan says
  nothing of it.

**Not verified.**

- The scan times: none was taken for this page.
- The names of `path` and `pathModuleOps` were not searched ([D-9](#d-9--what-stays-in-the-reader-named)).
- Whether a sample has a module that client code imports and that imports `node:fs/promises`.
- That the first slice's branch does not change the code under `scan/` again before this slice starts. Start gate
  4 checks it.
- `tools/prsize` was not run: the count of 19 files is made by hand from the prototype and the documents.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "22": the standards lookup, the base commit and the
commit of `langjs`, the folder `<SAMPLES>`, the lead's word that OQ-1 and OQ-2 are taken as recommended, with its date, each step with its
commit and command result, the hash of the golden file, the result of `cmp`, the words that left, the summary line of
the equal mode, the benchmarks and the scan times, deviations, and the review findings. Never a key or a secret.

## 12. Agent implementation prompt

```text
You implement deliverable 22 of the initiative "Declared facts" in Zazzles (Code Scan): the second slice of
track 1. You are an Opus agent. You move the calls of child_process and fs, and the spellings of the two modules,
out of the reader of JavaScript and TypeScript into four tables, and you change the names test so that a name of
one word is looked for where it can be matched. You change no behavior: scan output must be byte-identical.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-22-js-module-operations, created by the
lead from scan-declared-facts-20-python-command-calls. Verify with pwd, git branch --show-current and git status
before any edit. Use no other worktree and no copy of the repository.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind this
   change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/22-js-module-operations.md, end to end. It is the
   contract. It holds the full text of the first test, of the two new files of analysispacks, of every edit of
   the reader and of the change of the names test.
3. .zazz/specifications/initiatives/scan-declared-facts/20-python-command-calls.md, for the code that you build
   on and for its words.
4. The code of the table in section 1 of the contract.

The lead gives you: the folder <SAMPLES> with the eight samples, and a scratch folder outside the repository.
OQ-1 and OQ-2 of the contract are built on their recommended answers: the lead settled that, and the owner
answers them at the merge. Do not wait for the owner. Check start gate 4 before step 1.

Do, in the order of section 8 of the contract. Commit after step 1, after step 5, and after step 7:
1. Add scan/internal/langjs/node_module_call_shapes_test.go exactly as D-2 gives it. Make its golden file on the
   unchanged reader with -update, run it green twice, and check the hash and the line count. Commit these two
   files alone, before you touch any product file. Never edit either again.
2. Write the whole reports of the first test, the lines of the eight samples and the counted words, all outside
   the repository. Build the base binary. Run the search of D-1.
3. Add TagPath, declared_facts_javascript.go and its test as D-3, D-4 and D-7 give them, and the four lines of
   the count.
4. Make the reader edits of D-5 in the seven files. Delete nodeCommandOps and nodeFSOps.
5. Change the names test as D-6 gives it, with its comment, and add the 16 lines of other meanings.
6. Run every check of section 6 and record each command with its result.
7. Change the one passage of .zazz/standards/general-detection.md that D-6 gives. Update index.md, the plan,
   the root index and the change log of the contract.

Do not: edit an existing test, fixture or golden file other than the four that criterion 12 names; edit the first
test or its golden file after step 1; change which call is bound to which module; add a method to Table or
change declare; add a field, a row or a table that the contract does not give; repair one of the three odd
readings of section 10; add a saved field, a report line, a page under docs/ or a change of a standard beyond
the one passage; add a form to the names test for what D-6 lists as passing; make a
paid model call or a judged scan; download anything; open the files of lines that TestCompareApplications
writes.

Stop and report to the lead on any halt condition of section 5. In particular: if the first test fails after
your change, or the two files of whole reports differ, the row or your edit is wrong. Fix that. Never change
the test. If only the text of an observation NX-BP-05 differs, compare the base with the base first (section 5).

If you start a subagent, give it an explicit model, start its description with the model in brackets, and list
every subagent with its model in your report. Do not use Fable for a subagent. Name
.zazz/standards/design-principles.md as required reading in its brief.

Deliver: commits on the branch, and a draft pull request against scan-declared-facts-20-python-command-calls.
The first line of its body is "🚨 Existing tests changed — additional review required", with what criterion 13
asks below it, and the statement that the owner's approval of the changed test is pending. Then: the size line of tools/prsize with the estimate of 19 counted files and the pr-size block
that declares scan/internal/langjs/testdata/node-module-call-shapes.golden.txt as generated, with its command;
the invariants of section 2; the search of D-1 with its output on the base and at the head; the 29 words that
left; words and places for each reader before and after; the 16 lines of other meanings; what the names test
does not catch, stated for the owner; the result of cmp on the whole reports; the summary line of the equal
mode; the two benchmarks; the scan times with the statement whether the computer was quiet; the messages of
criterion 7; the new tests listed as new coverage; and every command of section 6 with its result. Then run
pr-review-fix-loop. Do not merge.
```

## 13. Implementation and review change log

### 2026-12-28 21:40 EST — The review of the contract is taken in

**Source.** The independent review of this contract (Opus), "ready after the listed changes", findings C22-01 to
C22-13. It found no difference of behavior: 4,260 projects of its own with every report equal, and the counts 73, 53,
16 and 29 confirmed. The lead decided on it on 2026-12-28.

**Changed Sections.** The header, [0](#0-capability), [3 and its start gates](#3-scope),
[D-1](#d-1--the-73-literals-and-what-replaces-each), [D-6](#d-6--the-names-test-and-a-name-of-one-word), the halt
conditions of [5](#5-agent-implementation-rules), criteria 6, 11, 13, 15 and 17 of [6](#6-acceptance-criteria),
[8](#8-execution-sequence), [10](#10-open-questions), [11](#11-run-log) and [12](#12-agent-implementation-prompt).

**Rationale.** The page said more of the names test than the test does, stopped the build for answers that the owner
gives at the merge, and asked for a search result that the command does not print.

**Summary.**

- C22-01: the search leaves comment lines out and prints 13 lines at the head and 86 on the base.
- C22-02: one sentence of `general-detection.md` and the comment of `TestReaderNames` state the new reach. 19 counted
  files.
- C22-03: D-6 lists what passes the test, and OQ-1 says it in plain words. No form is added to the test.
- C22-04: the build takes the recommended answers. The owner answers at the merge, and the alert says that the approval
  is pending.
- C22-05: no path of one computer is on the page.
- C22-06: the number agrees with the plan, slice 25 is named as a sibling, and the stale items of the plan are listed.
- C22-07: the base is `9c4e0b98e`, and start gate 4 compares all of `scan/`.
- C22-08: the page says which steps commit.
- C22-09: the rule for a text of NX-BP-05 that differs between two runs of the same code.
- C22-10, C22-12, C22-13: ordinary words that now fail; the benchmark on a quiet computer; the three odd readings for
  the plan's track 2. C22-11 asked for no change.

**Verification Impact.** The prototype was built again on `9c4e0b98e`. The names test, its collector tests and the
tests of `analysispacks` pass, and the search prints the stated lines. The first test, its golden file, the rows and
the edits of the reader did not change.

### 2026-12-28 21:45 EST — What the build changed on this page

**Source.** The build of this contract (Opus), and the findings of the review passes of the first slice, which the lead
asked the builder not to repeat.

**Changed Sections.** The header, [0](#0-capability), [D-4](#d-4--the-rows), [D-6](#d-6--the-names-test-and-a-name-of-one-word),
[D-7](#d-7--the-count-and-the-cost-of-a-lookup), [D-9](#d-9--what-stays-in-the-reader-named) and [10](#10-open-questions).

**Rationale.** Two comments, one count and one number did not match the code.

**Summary.**

- D-4: the comments of `NodeCommandCalls` and `NodeFSCalls` said that the reader asks only after it bound the call to the
  module. `nodeCommandBinding` asks for the member first, and `sensitiveMiddlewareCallees` takes the names with no module.
  The comments now say so. No row and no type changed.
- D-7: `TestNodeModuleNames` no longer repeats the number of the spellings. `TestDeclaredFactsCount` holds it.
- `nodeStandard` lists 42 modules, not 40. The two lines of other meanings give no number.
- D-6: the comment of `TestReaderNames` is wrapped again.
- 10: the points about the table of contracts and the indexes are done. The other points for the plan are open.

**Verification Impact.** None on the criteria. The first test and its golden file are the bytes that this page gives.

### 2026-12-29 — Review pass 1 of the pull request

**Source.** [Review pass 1 of #904](https://github.com/zazzcode/zazzles/pull/904#issuecomment-8172549426) (Opus),
P1-Standards-1, P1-Standards-2 and P1-Spec-1.

**Changed Sections.** [0](#0-capability), [3](#3-scope), [D-4](#d-4--the-rows), [D-6](#d-6--the-names-test-and-a-name-of-one-word),
criteria 13 and 15 of [6](#6-acceptance-criteria), [8](#8-execution-sequence), [10](#10-open-questions) and
[12](#12-agent-implementation-prompt).

**Rationale.** The standard claimed more than the names test does, and the plan still described a design that this page
refused.

**Summary.**

- P1-Standards-1: the passage of the standard on `TestReaderNames` and the comment of the test say in the same words what
  the test finds and what it does not see. The change is a passage, no longer one sentence. The test itself is the same.
- P1-Standards-2: the comment of `NodeFSModules` says that `node:fs/promises` is not `ServerOnly` on purpose.
- P1-Spec-1: the plan is corrected, and section 10 says where each point is settled.

**Verification Impact.** No code changed but two comments. The names tests and `analysispacks` were run again, and the
golden file of the first test is unchanged.

### 2026-12-29 — Review pass 2 of the pull request, and a section of the plan outside this slice

**Source.** [Review pass 2 of #904](https://github.com/zazzcode/zazzles/pull/904#issuecomment-8172890621) (Opus),
P2-Spec-1, P2-Spec-2 and P2-Standards-1.

**Changed Sections.** None of this page.

**Rationale.** The pull request holds more than this contract asks for, and nothing said so.

**Summary.**

- P2-Spec-2: the pull request also carries [a section of the plan on an analyzer](implementation-plan.md#enforcement-by-an-analyzer), with its row in the table of
  contracts and its row under the answered decisions. **It is outside [the scope of this slice](#3-scope).** It is there by
  the owner's decision of 2026-12-29 and at the lead's instruction. The planner (Claude Fable 5.2) wrote it. This slice
  builds none of it.
- P2-Spec-1: contracts 09 and 20 called a question open that this section settles. They now link to it.
- P2-Standards-1: the plan says that the analyzer is planned and that `TestReaderNames` holds until then.

**Verification Impact.** None. No file under `scan/` or `tools/` changed.
