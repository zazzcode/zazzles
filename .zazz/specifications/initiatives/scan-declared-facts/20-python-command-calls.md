# Declared facts 20 — The table, the lookup, the names test and the command calls of Python

**State:** in [the specification history](../../index.md#declared-facts). A track 1 contract: it changes no finding.

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-20-python-command-calls`
**Initiative:** [Declared facts](index.md), item T1-1 of [track 1](implementation-plan.md#track-1--the-roadmap), [the first slice](implementation-plan.md#the-first-slice-the-command-calls-of-python)
**Milestone:** none assigned
**Deliverable:** the 28 process calls of Python are rows of one table in `scan/internal/analysispacks`. The Python
reader asks the table and quotes none of the names. A test fails when a reader quotes the whole name of a row. Scan
output is byte-identical
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one branch, one pull request, on the branch of the plan and the contracts
**Base of the pull request:** `scan-declared-facts-plan`, a documentation-only pull request to `stage`. It does not
wait for contract 09 ([the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09))
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable), from the code and from a prototype that was built and run for this page
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "20" · **Tracking:** the run log only
**Implementation:** one lead (Opus). It needs no subagent but the verifier
**Review:** Opus, in two to four passes on the draft pull request. Fable if a second pass finds one more form of one
problem ([models for each role](../../../standards/project-preferences.md#models-for-each-role))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [literals](#d-1--the-48-literals-and-what-replaces-each) ·
[first test](#d-2--the-test-that-is-green-on-the-base-first) · [types](#d-3--the-shared-types-and-the-lookup) ·
[rows](#d-4--the-rows) · [reader](#d-5--how-the-reader-asks) · [names test](#d-6--the-names-test) ·
[count and cost](#d-7--the-count-and-the-cost-of-a-lookup) · [proof](#d-8--the-proof-that-nothing-moved) ·
[standard](#d-9--the-rule-in-the-standard) · [seam](#the-seam-what-the-next-slices-rely-on) ·
[conditionals](#language-specific-conditionals) · [five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout on 2026-12-28, at `12d8df2dd`; no file under `scan/`
changed up to `fa8ebf0ad`, and `scan/internal/langpy` and `scan/internal/analysispacks` were last changed at
`5c41ed7c2`. *Run*: run for this contract on 2026-12-28 in a
copy of the tree outside the checkout. *Prototype*: the change of [section 8](#8-execution-sequence), built in that
copy and run. *New*: a name that this deliverable creates; `rg` finds none in `scan/` today.

**The prototype** is outside the repository and may be gone when this is built. This page is complete without it.

- `prototype.diff` in a scratch folder outside the repository: every hand-written file, 1,186 lines.
- `prototype-with-generated.diff` beside it: the same with the two generated files.

Where a file of the prototype and this page differ, this page holds.

## 0. Capability

### Why we need this

The owner, 2026-12-28: "I also do not want any library or function names hard coded", and "the idea was to
centralize 'names' for functions and libraries in the Go data structure instead of scattered through the code".
The plan answers with [one table for each category in one file for each language](implementation-plan.md#the-tags-one-table-for-each-category).
This slice proves that whole approach on the smallest real case, and builds the parts that every later move uses.

`scan/internal/langpy` quotes the 28 process calls of Python at 48 places in two files (*code*). A person who asks
"which process calls of Python does the scanner know?" must read both files and four pieces of string logic.
Nothing stops the next change from quoting one more name.

### What changes

| Today | After this slice |
| --- | --- |
| `pythonCommandOps` in `command.go` holds 28 names with three values each | `PythonCommandCalls` (*new*) in `scan/internal/analysispacks/declared_facts_python.go` (*new*) holds the 28 rows |
| Four places of `command.go` read the spelling of a name: one whole name, two prefixes, one whole name, and then the letters `v` and `e` | The row says as data what the spelling said. The reader reads the row |
| `nativeCall` in `summary_witness.go` names 16 of the 28 again | The row has one flag. `nativeCall` reads it |
| A name that was moved into a table can be quoted in a reader again, and every check passes | `TestReaderNames` (*new*) fails for the whole name in one literal, and its message names the place and the rows files |
| Nobody can count the quoted words | The same test prints, with `-v`, how many words each reader quotes. The count fails nothing |

**A scan gives the same bytes.** No record, gap, status or text differs. A row of this table only makes a record of
the family `command`, so no row can mark anything Protected.

### What it gives up, said plainly

- **No row is checked.** Every row is moved as the reader held it. Whether `os.spawnlpe` really takes its
  arguments as the row says was not compared with Python. That is track 2.
- **Where today's reading of a call is odd, it stays odd.** [D-2](#d-2--the-test-that-is-green-on-the-base-first)
  pins what the reader does, not what Python does.
- **The names test sees a whole name in one literal, and nothing else.** A moved name passes it in a pattern, as a
  prefix or in parts ([what it cannot see](#d-6--the-names-test)). The reviewer looks for those.
- **A new library name in a reader does not fail the test.** The test protects the names that were moved into a table.
  A name that is no row yet passes when it is added to a reader ([D-6](#d-6--the-names-test)). What is planned for that
  is [in the plan](implementation-plan.md#enforcement-by-an-analyzer).
- **No finding improves.** That is the [stated expectation](implementation-plan.md#the-approach-centralize-first-tighten-second) for track 1.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.** Then
  [agent execution](../../../standards/agent-execution.md).
- The plan: [the approach](implementation-plan.md#the-approach-centralize-first-tighten-second),
  [shared design](implementation-plan.md#shared-design) with its five parts,
  [the first slice](implementation-plan.md#the-first-slice-the-command-calls-of-python),
  [centralization](implementation-plan.md#centralization), [the standards](implementation-plan.md#the-standards) and
  [verification](implementation-plan.md#verification-and-review). The plan links to this page for the types and
  for the names test, and states neither itself.
- Standards: [the general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
  [code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md#protect-existing-tests-during-a-repair),
  [scan design](../../../standards/scan-design.md#one-rule-for-every-language),
  [pull request process](../../../standards/pr-process.md) and [sizes](../../../standards/pr-slices.md). Look the
  final file list up in `.zazz/standards/index.yaml`.
- Code (*code*):

| What | Where |
| --- | --- |
| The table, and the four places that read a spelling | `pythonCommandOps`, `programArguments`, `commandOperation` and `commandCall` in `scan/internal/langpy/command.go` |
| The second list | `nativeCall` in `scan/internal/langpy/summary_witness.go` |
| The third reader of the table | `dangerousNames` in `scan/internal/langpy/dangerous_calls.go` |
| The contract constants, and the families | `PythonOSContract`, `PythonSubprocessID` and `PythonProcessContract` in `scan/internal/analysispacks/command.go`; `Families` in `families.go`; `FamilyForName` in `command_descriptors.go` |
| The languages | `lang.Python` in `scan/internal/lang/lang.go` |
| Test helpers that the new test uses | `pythonFixture` in `routes_test.go`, `commandRoutes` and `commandUses` in `command_test.go`, `pythonWitnessTestFixture` in `summary_witness_test.go`, `pythonReport` in `function_roots_test.go`, the flag `update` in `analyze_test.go`, all in `scan/internal/langpy` |
| The two proofs of equal output | `TestArchitectureBaseline` in `scan/cli/architecture_baseline_test.go`; `TestCompareApplications` in `scan/cli/compare_applications_test.go` |

## 2. Invariants

1. **Scan output is byte-identical.** For any scanned tree the report of the head equals the report of the base.
2. **No name of a row is quoted in the reader of its language.** After this slice no file of `scan/internal/langpy`
   that is no test holds one of the 28 names, or one of the two prefixes, as a string.
3. **A lookup is one map read and allocates nothing.** A reader goes through no interface and no registry.
4. **The first test is not edited.** `TestPythonCommandCallShapes` and its golden file are the same bytes in the
   commit that adds them and at the head.
5. **No existing test, fixture or golden file changes.**
6. **`analysispacks` imports no reader.** Each reader asks only the tables of its own language.
7. **A row is never needed to find a weakness.** This slice adds no detection and removes none.

## 3. Scope

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 20 | `scan-declared-facts-20-python-command-calls` | `scan-declared-facts-plan` | 13, and 2 fixtures | [Start gates](#start-gates) | Criteria 2, 9, 10 and 13 of [section 6](#6-acceptance-criteria) |

| File | State | Why |
| --- | --- | --- |
| `scan/internal/langpy/command_call_shapes_test.go` | New | `TestPythonCommandCallShapes` ([D-2](#d-2--the-test-that-is-green-on-the-base-first)) |
| `scan/internal/langpy/testdata/command-call-shapes.golden.txt` | New, a fixture, made by the test on the base | What the reader does today, 1,316 lines |
| `scan/internal/analysispacks/declared_facts.go` | New | `Tag`, `TagCommand`, `Table`, `Get`, `Names`, `TableInfo`, `DeclaredTables`, `declare` ([D-3](#d-3--the-shared-types-and-the-lookup)) |
| `scan/internal/analysispacks/declared_facts_python.go` | New | `PythonArguments`, `PythonCommandCall`, `PythonCommandCalls` ([D-4](#d-4--the-rows)) |
| `scan/internal/analysispacks/declared_facts_test.go` | New | The count, the allocation test, the benchmark ([D-7](#d-7--the-count-and-the-cost-of-a-lookup)) |
| `scan/internal/langpy/command.go` | Modified | `pythonCommandOps` is deleted. Three functions read the row ([D-5](#d-5--how-the-reader-asks)) |
| `scan/internal/langpy/summary_witness.go` | Modified | `nativeCall` reads the row for the 16 names |
| `scan/internal/langpy/dangerous_calls.go` | Modified | `dangerousNames` takes the names from the table |
| `scan/cli/reader_names_test.go` | New | `TestReaderNames` and its collector ([D-6](#d-6--the-names-test)) |
| `scan/cli/reader_names_collector_test.go` | New | The tests of the collector |
| `scan/cli/testdata/reader-names-other-meanings.txt` | New, a fixture | Two comment lines. No entry yet |
| `.zazz/standards/general-detection.md` | Modified | One paragraph ([D-9](#d-9--the-rule-in-the-standard)) |
| This page, `index.md`, `implementation-plan.md`, the root `.zazz/specifications/index.md` | Modified | The change log, the state, and what [section 10](#10-open-questions) asks of the plan |
| `.zazz/proposals/unread-code-facts.md`, `unread-code-facts-implementation.md` | Modified | The name of the JavaScript rows file only |

**Strict scope.** Product code changes only in the two new files of `analysispacks` that are no test and in the
three files of `langpy`. Nothing under `scan/internal/analysis`, `judge`, `report`, `pipeline`, `parse`, `langjs`,
`langphp` or `langjava` changes.

**Out of scope.** Each stays as it is today.

- Any change of a binding: `commandOperation` decides as today which call is which name.
- Any saved field, report line, generated page, lock-file reader or check of a row against Python.
- Every other table of `langpy`, and `pythonCommandBlockers` in `command.go`.
- **What `langpy` still quotes beside the rows, named:** the keyword names `shell`, `executable`, `cwd` and `env`
  and the interpreter names in `commandCall`; the prefixes `"os."`, `"subprocess."` and `"logging."` in
  `summary_witness.go`, which are module names; the nine other names of the `case` in `nativeCall`
  (`shlex.quote`, `html.escape`, `markupsafe.escape`, five of `urllib.parse` and `importlib.import_module`); and the
  word list in `dangerousNames`. They are later moves of [the roadmap](implementation-plan.md#track-1--the-roadmap).
- A second lookup method, a key of two parts, a field for the status of a row. [The seam](#the-seam-what-the-next-slices-rely-on)
  says which slice adds each.
- Any standard beyond the one paragraph, and any page under `docs/`.
- Any change of an existing test, fixture or golden file.

### Start gates

1. The owner answered [OQ-1 to OQ-3](#10-open-questions), and this contract passed its review.
2. The lead names the folder `<SAMPLES>` with the eight samples of
   [contract 09](09-findings-baseline.md#d-2--the-sample-set), one folder for each. For the run of this page it
   was a scratch folder outside the repository with eight links into the sources of the run of 2026-12-28.
3. The five reader packages are as at the pinned base `4e81c2983`:
   `git diff --quiet 4e81c2983 -- scan/internal/langjava scan/internal/langjs scan/internal/langphp scan/internal/langpy scan/internal/parse`
   on the base. If `langpy` differs, do [step 1](#8-execution-sequence), then stop and tell the lead which lines of the
   golden file differ from the hash of [D-2](#d-2--the-test-that-is-green-on-the-base-first). If only another package
   differs, its counts in [D-6](#d-6--the-names-test) change and nothing else does: go on.

## 4. Decisions

### D-1 · The 48 literals, and what replaces each

Searched with `rg` for each of the 28 names, quoted, in every Go file under `scan/` and `tools/`, and with `gopls`
for the uses of `pythonCommandOps` and `programArguments` (*code*). Line numbers are of `5c41ed7c2`.

| # | File and line | Literal | What reads it today | After |
| ---: | --- | --- | --- | --- |
| 1 to 28 | `command.go:21` to `27` and `29` to `49` | The 28 keys of `pythonCommandOps` | `commandOperation` at line 171, `commandCall` at line 276, `dangerousNames` in `dangerous_calls.go:22` | The keys of `PythonCommandCalls`. `Get` at the first two, `Names` at the third |
| 29 | `command.go:56` | `"asyncio.create_subprocess_exec"` | `programArguments`: every argument is the program or one of its arguments | `Args == PythonArgumentsEach` |
| 30 | `command.go:59` | `"os.exec"`, a prefix | `programArguments`: the rest of the name is the form. Line 69 reads its first letter `v`, line 80 its last letter `e` | `Args` is `PythonArgumentsNamedEach` or `PythonArgumentsNamedList`; `EnvLast` |
| 31 | `command.go:61` | `"os.spawn"`, a prefix | The same, and the first argument is a mode | The same fields, and `ModeFirst` |
| 32 | `command.go:300` | `"subprocess.Popen"` | `commandCall`: the options `executable` and `shell` are also read at positions 2 and 7, and an argument at position 8 is a gap | `ShellAt > 0`, with `ExecutableAt: 2` and `ShellAt: 7`. The gap is at `ShellAt+1` |
| 33 to 41 | `summary_witness.go:286` | `os.system`, `os.popen`, `os.execl`, `os.execle`, `os.execlp`, `os.execv`, `os.execve`, `os.execvp`, `os.execvpe` | `nativeCall`: a helper that makes this call can be summarized | `Summarized: true` |
| 42 to 48 | `summary_witness.go:287` | `subprocess.run`, `call`, `check_call`, `check_output`, `Popen`, `getoutput`, `getstatusoutput` | The same | `Summarized: true` |

- **46 of the 48 are whole names, and two are prefixes.** No other file under `scan/` or `tools/` that is no test
  quotes one of the 28 names (*code*).
- **The 12 names that `nativeCall` does not list** are `os.execlpe`, the eight `os.spawn*`, the two of `asyncio`
  and `pty.spawn`. They keep `Summarized: false`. Asking the table without the flag would change behavior.
- **`pythonCommandOps` has no other reader,** and `programArguments` has one caller, `commandCall` (*code*).
- **Tests of `scan/internal/langpy` quote the names several hundred times.** Tests are not part of a reader, and
  none is edited. 15 of the 28 names stand in no test of the package today: `subprocess.check_call`,
  `subprocess.getstatusoutput`, seven of `os.exec*`, and six of `os.spawn*` (*code*).
- **The search that proves it,** attached to the pull request with its output. It must print nothing:

```bash
for n in os.system os.popen subprocess.run subprocess.Popen subprocess.call subprocess.check_call \
  subprocess.check_output subprocess.getoutput subprocess.getstatusoutput asyncio.create_subprocess_shell \
  asyncio.create_subprocess_exec pty.spawn os.execl os.execle os.execlp os.execlpe os.execv os.execve \
  os.execvp os.execvpe os.spawnl os.spawnle os.spawnlp os.spawnlpe os.spawnv os.spawnve os.spawnvp \
  os.spawnvpe os.exec os.spawn; do
  rg -n -F "\"$n\"" scan tools -g '*.go' -g '!*_test.go' -g '!scan/internal/analysispacks/declared_facts_python.go'
done
```

`TestReaderNames` makes the same check on every run ([D-6](#d-6--the-names-test), rule A). The search is the
second, independent look: it also covers the other packages and the two prefixes.

### D-2 · The test that is green on the base first

**Why it comes first.** No golden fixture and no record of a sample has a call of `os.exec*`, `os.spawn*`,
`asyncio.*` or `pty.spawn`, and the one `Popen` call of a fixture uses keywords only
([the review of the plan](implementation-plan.md#the-first-slice-the-command-calls-of-python)). So equal output
would pass a wrong row for exactly the code that this slice replaces. `TestPythonCommandCallShapes` (*new*) runs
that code for every name, and it is written and green before any product code changes.

**What it does.** For each of the 28 names it scans one generated Flask file with 45 routes. Each route makes the
call in one argument form. `A` to `E` are five different request values, so the record shows which argument went
to which slot. Each record becomes one line: the operation, the contract, the two shell modes, the argv shape, the
interpreter, each operand with its slot and the text of its argument, each path with its protection, and the gaps.
A route without a record gives the line `no record`. Two more lines for each name pin `nativeCall` (is a helper
that makes the call summarized?) and `dangerousNames` (is the call found in a function that nothing calls?). The
lines are compared with a golden file.

**The forms.** `Q` is the call.

| Group | Forms | What it tells apart |
| --- | --- | --- |
| The number of arguments | `Q()` · `Q(A)` to `Q(A, B, C, D, E)` · `Q('ls')` · `Q('ls ' + A)` | Which position is the program, the name, an argument, the mode, the environment |
| A list first | `Q([A, B, C])` · `Q((A, B, C))` | The ordinary argv form |
| A list second | `Q(A, [B, C, D])` · `Q(A, (B, C, D))` · `Q(A, [B, C, D], E)` · `Q(A, [])` · `Q(A, [B])` | `os.execv`: the program, then a list. With and without an environment after it |
| A list third | `Q(A, B, [C, D])` · `Q(A, B, (C, D))` · `Q(A, B, [C, D], E)` | `os.spawnv`: a mode first |
| The first argument by keyword | `Q(command=A)` · `cmd` · `args` · `program` · `argv` · `path` · `file` | The parameter name of each row: exactly one of the seven gives a record |
| The shell option | `Q(A, shell=True)` · `Q([A, B], shell=True)` · `Q([A, B], shell=False)` · `Q(A, shell=B)` | The shell mode, and a row whose first argument is always shell text |
| Options by position | `Q([A, B], 0, C)` · `Q(A, 0, None, None, None, None, None, True)` · the same with `C` and `B` · the same with a ninth argument · positions and keywords together | `Popen`: `executable` at 2, `shell` at 7, a gap at 8, and a keyword wins |
| Other options | `Q([A, B], executable=C)` · `Q([A, B], cwd=C, env=D)` | |
| An interpreter | `Q(['sh', '-c', A])` · `Q('sh', 'sh', '-c', A)` · `Q(B, 'sh', 'sh', '-c', A)` · `Q('sh', ['sh', '-c', A])` · `Q(['cmd', '/c', A])` | That the name which the program sees as its own is left out, in each layout |
| A spread | `Q(A, *rest)` · `Q([A, *rest])` | |
| Another binding | `from module import name as zz` · `yy = module.name` | That the row is found by the resolved name, not by the spelling of the call |

**The whole test,** as it ran (*prototype*). It takes its 28 names from its own list on purpose, not from the
code under test.

```go
package langpy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// commandCallShapeNames are the process calls whose reading this test pins. The list is
// written out here on purpose: the test must not take its names from the code under test.
var commandCallShapeNames = strings.Fields(`
	os.system os.popen
	subprocess.run subprocess.Popen subprocess.call subprocess.check_call subprocess.check_output
	subprocess.getoutput subprocess.getstatusoutput
	asyncio.create_subprocess_shell asyncio.create_subprocess_exec pty.spawn
	os.execl os.execle os.execlp os.execlpe os.execv os.execve os.execvp os.execvpe
	os.spawnl os.spawnle os.spawnlp os.spawnlpe os.spawnv os.spawnve os.spawnvp os.spawnvpe`)

// commandCallShapeForms are the argument forms. Q stands for the call, and A to E for five
// different request values, so that the record shows which argument went to which slot.
var commandCallShapeForms = []struct{ name, call string }{
	{"none", "Q()"},
	{"one", "Q(A)"},
	{"two", "Q(A, B)"},
	{"three", "Q(A, B, C)"},
	{"four", "Q(A, B, C, D)"},
	{"five", "Q(A, B, C, D, E)"},
	{"constant", "Q('ls')"},
	{"text", "Q('ls ' + A)"},
	{"list", "Q([A, B, C])"},
	{"tuple", "Q((A, B, C))"},
	{"first-list", "Q(A, [B, C, D])"},
	{"first-tuple", "Q(A, (B, C, D))"},
	{"first-list-last", "Q(A, [B, C, D], E)"},
	{"first-empty-list", "Q(A, [])"},
	{"first-list-of-one", "Q(A, [B])"},
	{"mode-list", "Q(A, B, [C, D])"},
	{"mode-tuple", "Q(A, B, (C, D))"},
	{"mode-list-last", "Q(A, B, [C, D], E)"},
	{"keyword-command", "Q(command=A)"},
	{"keyword-cmd", "Q(cmd=A)"},
	{"keyword-args", "Q(args=A)"},
	{"keyword-program", "Q(program=A)"},
	{"keyword-argv", "Q(argv=A)"},
	{"keyword-path", "Q(path=A)"},
	{"keyword-file", "Q(file=A)"},
	{"shell-true", "Q(A, shell=True)"},
	{"shell-true-list", "Q([A, B], shell=True)"},
	{"shell-false", "Q([A, B], shell=False)"},
	{"shell-dynamic", "Q(A, shell=B)"},
	{"executable-keyword", "Q([A, B], executable=C)"},
	{"options-executable", "Q([A, B], 0, C)"},
	{"options-shell", "Q(A, 0, None, None, None, None, None, True)"},
	{"options-shell-dynamic", "Q(A, 0, C, None, None, None, None, B)"},
	{"options-beyond", "Q(A, 0, None, None, None, None, None, True, D)"},
	{"options-keyword-wins", "Q([A, B], 0, C, None, None, None, None, True, executable=D, shell=False)"},
	{"cwd-env", "Q([A, B], cwd=C, env=D)"},
	{"interpreter-list", "Q(['sh', '-c', A])"},
	{"interpreter-each", "Q('sh', 'sh', '-c', A)"},
	{"interpreter-mode", "Q(B, 'sh', 'sh', '-c', A)"},
	{"interpreter-first-list", "Q('sh', ['sh', '-c', A])"},
	{"windows-list", "Q(['cmd', '/c', A])"},
	{"spread", "Q(A, *request.args.getlist('r'))"},
	{"spread-in-list", "Q([A, *request.args.getlist('r')])"},
	{"imported-name", "zz(A, B, C, D, E)"},
	{"module-alias", "yy(A, B, C, D, E)"},
}

const commandCallShapesGolden = "testdata/command-call-shapes.golden.txt"

// TestPythonCommandCallShapes pins how the reader reads each process call in each argument
// form: the operation, the contract, the shell mode, the argv shape, which argument goes to
// which slot, and the gaps. It also pins whether a helper that makes the call is summarized,
// and that the call is found in a function that nothing calls. It was written and green
// before the names of these calls moved into a table, and must pass unchanged after.
func TestPythonCommandCallShapes(t *testing.T) {
	var out []string
	for _, q := range commandCallShapeNames {
		module, function, _ := strings.Cut(q, ".")
		var src strings.Builder
		fmt.Fprintf(&src, "import %s\nfrom %s import %s as zz\nfrom flask import Flask, request\nyy = %s\napp = Flask(__name__)\n", module, module, function, q)
		for _, form := range commandCallShapeForms {
			call := strings.ReplaceAll(form.call, "Q", q)
			for _, v := range "ABCDE" {
				call = strings.ReplaceAll(call, string(v), "request.args.get('"+strings.ToLower(string(v))+"')")
			}
			fmt.Fprintf(&src, "@app.route('/%s')\ndef %s():\n    %s\n    return ''\n", form.name, strings.ReplaceAll(form.name, "-", "_"), call)
		}
		r, err := Analyze(pythonFixture(t, map[string]string{"app.py": src.String()}), "")
		if err != nil {
			t.Fatal(err)
		}
		routes := commandRoutes(r)
		for _, form := range commandCallShapeForms {
			uses := routes["/"+form.name]
			if len(uses) == 0 {
				out = append(out, fmt.Sprintf("%s\t%s\tno record", q, form.name))
			}
			for _, u := range uses {
				out = append(out, fmt.Sprintf("%s\t%s\t%s", q, form.name, commandCallShape(u)))
			}
		}

		// A helper that makes the call: is its body summarized, and does it have an effect?
		s, m, _, _ := pythonWitnessTestFixture(t, "import "+module+"\ndef f(x):\n y="+q+"(x)\n return y\n")
		p := s.witnessPlan(m, m.funcs["f"])
		out = append(out, fmt.Sprintf("%s\thelper\treason=%q effectful=%v", q, p.reason, p.effectful))

		// A function that nothing calls: the call is found by its last name.
		root := pythonReport(t, map[string]string{"main.py": "import " + module + "\ndef job(a, b, c, d):\n    " + q + "(a, b, c, d)\n"})
		out = append(out, fmt.Sprintf("%s\tfunction\t%d command records", q, len(commandUses(root))))
	}
	got := strings.Join(out, "\n") + "\n"
	if *update {
		if err := os.WriteFile(filepath.FromSlash(commandCallShapesGolden), []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(filepath.FromSlash(commandCallShapesGolden))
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

// commandCallShape gives one record as one line. An operand is written with the text of the
// argument that it was read from, with A to E for the five request values.
func commandCallShape(u analysis.CandidateUse) string {
	short := func(text string) string {
		for _, v := range "abcde" {
			text = strings.ReplaceAll(text, "request.args.get('"+string(v)+"')", strings.ToUpper(string(v)))
		}
		return text
	}
	f := u.Command
	line := fmt.Sprintf("operation=%s contract=%s model=%v api=%s effective=%s argv=%s interpreter=%q joined=%v", f.Operation, f.ContractID, u.APIModel != nil && u.APIModel.ID == f.ContractID, f.APIShellMode, f.EffectiveShellMode, f.ArgvShape, f.Interpreter, f.JoinedShellText)
	var operands []string
	for _, o := range f.Operands {
		var texts []string
		for _, i := range o.Context {
			texts = append(texts, short(u.Context[i].Text))
		}
		operands = append(operands, fmt.Sprintf("%s<-%s constant=%q dynamic=%v dependencies=%d", o.Slot, strings.Join(texts, "+"), o.Constant, o.Dynamic, len(o.Dependencies)))
	}
	var paths []string
	for _, p := range f.Paths {
		paths = append(paths, p.Operand+":"+p.Protection)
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
	blockers, coverage := "", ""
	if u.Completeness != nil {
		blockers, coverage = gaps(u.Completeness.Blockers, false), gaps(u.Completeness.Coverage, false)
	}
	return fmt.Sprintf("%s | operands: %s | paths: %s | gaps: %s | blockers: %s | coverage: %s", line, strings.Join(operands, "; "), strings.Join(paths, "; "), gaps(u.Gaps, true), blockers, coverage)
}
```

**The golden file** is made on the base with the existing flag `update`, and never again:

```bash
go test ./scan/internal/langpy -run 'TestPythonCommandCallShapes$' -count=1 -update
go test ./scan/internal/langpy -run 'TestPythonCommandCallShapes$' -count=1
shasum -a 256 scan/internal/langpy/testdata/command-call-shapes.golden.txt
wc -l scan/internal/langpy/testdata/command-call-shapes.golden.txt
```

On `5c41ed7c2` the file has 1,316 lines, of which 296 are `no record`, and the SHA-256
`40d5bb468883cbd9f8aa11709c1e40f3d736beb66aad2882e4d3c8de03dfc3ca` (*run*). The test takes 4 to 8 seconds. A file
under a folder `testdata` is a fixture for the count of the pull request, and the folders of
`scan/internal/langpy/testdata` are fixtures of `TestArchitectureBaseline`: a file directly in it is not (*code*).

**What the golden file says about each row,** for a reviewer who checks the rows against it (*run*):

| Rows | The record of `Q(A, B, C, D, E)` | Helper summarized |
| --- | --- | --- |
| `os.system`, `os.popen`, `subprocess.getoutput`, `subprocess.getstatusoutput` | `shell_command` from `A` | Yes |
| `asyncio.create_subprocess_shell` | `shell_command` from `A` | No |
| `subprocess.run`, `call`, `check_call`, `check_output` | `executable` from `A`, argv unknown, and the gap "unexpected positional process arguments" | Yes |
| `subprocess.Popen` | `executable_override` from `C`, `executable` from `A`, argv unknown | Yes |
| `pty.spawn` | `executable` from `A`, argv unknown | No |
| `asyncio.create_subprocess_exec` | `executable` from `A`, then `B`, `C`, `D`, `E` as arguments 1 to 4 | No |
| `os.execl`, `os.execlp` | `executable` from `A`; `B` is left out; `C`, `D`, `E` as arguments 1 to 3 | Yes |
| `os.execle` | The same without `E` | Yes |
| `os.execlpe` | The same without `E` | No |
| `os.execv`, `os.execve`, `os.execvp`, `os.execvpe` | `executable` from `A`, argument 1 from `B`. With a list second, the items of the list after its first | Yes |
| `os.spawnl`, `os.spawnlp` | `A` is left out; `executable` from `B`; `C` is left out; `D`, `E` as arguments 1 and 2 | No |
| `os.spawnle`, `os.spawnlpe` | The same without `E` | No |
| `os.spawnv`, `os.spawnve`, `os.spawnvp`, `os.spawnvpe` | `A` is left out; `executable` from `B`; argument 1 from `C` | No |

Every name gives one command record in a function that nothing calls.

**The test is strong enough** (*prototype*). Ten wrong rows were tried one by one, and each failed it: the flag
`Summarized` set for `os.execlpe` (1 line), `ModeFirst` dropped from `os.spawnl` (22), `EnvLast` dropped from
`os.execle` (16), `ShellAt: 6` (4), `ExecutableAt: 1` (20), the parameter of `pty.spawn` as `args` (2), the layout
of `asyncio.create_subprocess_exec` dropped (36), `os.execv` with the layout of `os.execl` (21), `os.popen` without
`Shell` (33), and `subprocess.getoutput` with the contract of `subprocess.run` (35). One change fails nothing,
rightly: `EnvLast` on a row with a list layout is not read, as the letter `e` was not read after a `v`.

### D-3 · The shared types and the lookup

Everything is in `scan/internal/analysispacks`, which every reader imports already and which imports no reader
(*code*: `go list -deps` shows `scan/internal/lang`, `analysis` and `guidelines` of the scanner, and no reader).
This is the whole of `declared_facts.go`:

```go
package analysispacks

import (
	"maps"
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// Declared facts: the names of libraries, frameworks and builtins that a reader matches are
// rows of one file for each language, declared_facts_<language>.go, with javascript for
// JavaScript and TypeScript, because Go leaves a file named _js.go out of the build. A
// reader asks its table where it would have compared strings. A row is the known answer for
// a name; it is never needed to find a weakness (.zazz/standards/general-detection.md).

// Tag is the category of a table: the name of a weakness family of Families.
type Tag string

// TagCommand marks the process calls that make a record of the family "command".
const TagCommand Tag = "command"

// Table holds the rows of one category of one language: the name as the reader matches it,
// and what the reader holds beside it.
type Table[T any] struct {
	rows map[string]T
}

// Get returns the row of name. It is one map read and allocates nothing.
func (t *Table[T]) Get(name string) (T, bool) {
	row, ok := t.rows[name]
	return row, ok
}

// Names returns the names of the table, sorted. It makes a new list: use it to build an
// index once, not in a loop over scanned code.
func (t *Table[T]) Names() []string { return slices.Sorted(maps.Keys(t.rows)) }

// TableInfo is what the package list holds of a table. It has no row type, so tables of
// every row type are in one list. The count and the names test read it; no reader does.
type TableInfo struct {
	Language lang.Language
	Tag      Tag
	Row      string // the name of the row type, one of its own for each table
	Names    []string
}

var tables []TableInfo

// DeclaredTables lists every table, in the order of declaration.
func DeclaredTables() []TableInfo { return slices.Clone(tables) }

// declare makes a table and enters it in the package list.
func declare[T any](language lang.Language, tag Tag, rows map[string]T) *Table[T] {
	t := &Table[T]{rows: rows}
	tables = append(tables, TableInfo{Language: language, Tag: tag, Row: reflect.TypeFor[T]().Name(), Names: t.Names()})
	return t
}
```

- **One table has one row type,** and `Get` returns that type. So a reader gets typed fields, and "go to
  definition" on `PythonCommandCalls` lands on the rows.
- **The list of tables holds no row type.** A `Table[T]` of each `T` is another Go type, so one slice cannot hold
  them. `declare` therefore enters a `TableInfo` with what the count and the names test need: the language, the
  category, the name of the row type and the sorted names. No interface is needed. No reader goes through the
  list.
- **A duplicate name does not compile,** because the rows are a map literal with constant keys.
- **The order of initialization does not matter.** `tables` has no initializer, so it is empty before any table is
  declared, and nothing reads the order of the list but a test, which sorts by key.
- **The rows of a `Table` are not exported.** A reader has two methods and cannot change a row.
- **`Names` sorts the keys on each call.** The table keeps no second list. It is for building an index once, as `dangerousNames` does. `Get` is for every call.
- **Each table needs a named row type of its own,** because the count tells tables by it. `TestDeclaredFactsCount` fails
  for `bool`, `string` or an unnamed struct.
- **The category of a table is the name of a family** of `Families`, such as `command`. `TagCommand` is its only
  constant today. No second list of categories is kept: `TestDeclaredFactsCount` asks `FamilyForName`, and also
  that the family has an adapter for the language of the table. A category that is no family, which
  [the plan expects later](implementation-plan.md#the-tags-one-table-for-each-category), brings its own list with
  its first table.

**What is left out, and why**
([do not build for a need that nobody has yet](../../../standards/design-principles.md#3-elegant-before-complex)):

| Left out | Who adds it | Why not now |
| --- | --- | --- |
| A field `Checked` for the status of a row | The first slice with a checked row | No row is checked in track 1, so nothing would read it. Until then every row is `unverified` by definition ([OQ-2](#10-open-questions)) |
| `GetIn`, a key of two parts | The first table whose key is a member of a module | No table of this slice has a member of a module as its key |
| A field for versions, a proof, an origin | Track 2 | The same |
| A generated page | The first slice with a checked row | No row has anything to tell a user yet |

### D-4 · The rows

This is the whole of `declared_facts_python.go`:

```go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/lang"

// PythonArguments says how a process call of Python takes the program and its arguments.
type PythonArguments int

const (
	// PythonArgumentsFirst: the first argument is the command text or the whole argument list.
	PythonArgumentsFirst PythonArguments = iota
	// PythonArgumentsEach: the program, then each argument, as create_subprocess_exec(program, *args).
	PythonArgumentsEach
	// PythonArgumentsNamedEach: the program, the name that the program sees as its own, then
	// each argument, as os.execl(path, arg0, *args).
	PythonArgumentsNamedEach
	// PythonArgumentsNamedList: the program, then one list that starts with the name that
	// the program sees as its own, as os.execv(path, argv).
	PythonArgumentsNamedList
)

// PythonCommandCall is what the Python reader holds for a process call.
type PythonCommandCall struct {
	Contract string // the operation contract
	Shell    bool   // the first argument is always the text of a shell command
	// Param: the keyword name of the command text, the argument list or the program. It is
	// read only when the call has no positional argument.
	Param string
	Args  PythonArguments
	// ModeFirst: a mode stands before the program, as in os.spawnl(mode, file, ...). It is
	// read only with the two layouts that hold a name.
	ModeFirst bool
	// EnvLast: the last of the arguments given one by one is the environment, as in
	// os.execle(path, arg0, ..., env). It is read only with PythonArgumentsNamedEach. With
	// PythonArgumentsNamedList the reader takes nothing after the list, so os.execve(path,
	// argv, env) and its like leave it false although they take an environment too.
	EnvLast bool
	// ExecutableAt and ShellAt are the positions at which the call also takes its options
	// "executable" and "shell" without a keyword. A row sets both or neither: the reader asks
	// ShellAt whether there are any. Without them the call takes the options only by keyword.
	ExecutableAt, ShellAt int
	// Summarized: a helper function that makes this call can be summarized (nativeCall).
	Summarized bool
}

// PythonCommandCalls are the process calls of Python by their qualified name.
var PythonCommandCalls = declare(lang.Python, TagCommand, map[string]PythonCommandCall{
	"os.system":               {Contract: PythonOSContract, Shell: true, Param: "command", Summarized: true},
	"os.popen":                {Contract: PythonOSContract, Shell: true, Param: "cmd", Summarized: true},
	"subprocess.run":          {Contract: PythonSubprocessID, Param: "args", Summarized: true},
	"subprocess.Popen":        {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 7, Summarized: true},
	"subprocess.call":         {Contract: PythonSubprocessID, Param: "args", Summarized: true},
	"subprocess.check_call":   {Contract: PythonSubprocessID, Param: "args", Summarized: true},
	"subprocess.check_output": {Contract: PythonSubprocessID, Param: "args", Summarized: true},

	"subprocess.getoutput":            {Contract: PythonProcessContract, Shell: true, Param: "cmd", Summarized: true},
	"subprocess.getstatusoutput":      {Contract: PythonProcessContract, Shell: true, Param: "cmd", Summarized: true},
	"asyncio.create_subprocess_shell": {Contract: PythonProcessContract, Shell: true, Param: "cmd"},
	"asyncio.create_subprocess_exec":  {Contract: PythonProcessContract, Param: "program", Args: PythonArgumentsEach},
	"pty.spawn":                       {Contract: PythonProcessContract, Param: "argv"},
	"os.execl":                        {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedEach, Summarized: true},
	"os.execle":                       {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedEach, EnvLast: true, Summarized: true},
	"os.execlp":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, Summarized: true},
	"os.execlpe":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, EnvLast: true},
	"os.execv":                        {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedList, Summarized: true},
	"os.execve":                       {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedList, Summarized: true},
	"os.execvp":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, Summarized: true},
	"os.execvpe":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, Summarized: true},
	"os.spawnl":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true},
	"os.spawnle":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true, EnvLast: true},
	"os.spawnlp":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true},
	"os.spawnlpe":                     {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true, EnvLast: true},
	"os.spawnv":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
	"os.spawnve":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
	"os.spawnvp":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
	"os.spawnvpe":                     {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
})
```

- **The row type is the struct that the reader's table had, made a named type,** with what the spelling said as
  five more fields and the flag for the second list. Every field is read by the reader. `EnvLast` is read only
  with `PythonArgumentsNamedEach`, as the letter `e` was read only when the form did not start with `v`.
- **It is named for Python.** The command tables of the other readers hold other values (*code*: `nodeCommandOps`
  has a contract and a flag, `phpCommandOps` one word). Each gets its own row type when it moves. A shared
  `CommandCall` would have fields that one language sets and no other reads.
- **28 rows:** 2 with `PythonOSContract`, 5 with `PythonSubprocessID`, 21 with `PythonProcessContract`. 16 have
  `Summarized`. 4 have `EnvLast`, 8 have `ModeFirst`, 1 has the two positions.

### D-5 · How the reader asks

The whole change of the three files of `langpy` (*prototype*). Nothing else in them changes.

```diff
--- a/scan/internal/langpy/command.go
+++ b/scan/internal/langpy/command.go
@@ -11,62 +11,24 @@ import (
 	"github.com/zazzcode/zazzles/scan/internal/parse"
 )
 
-// pythonCommandOps lists the verified process operations. Contract IDs are
-// owned by the catalog; selection happens only after the binding is verified.
-var pythonCommandOps = map[string]struct {
-	contract string
-	shell    bool // always a shell command string (os.*)
-	keyword  string
-}{
-	"os.system":               {analysispacks.PythonOSContract, true, "command"},
-	"os.popen":                {analysispacks.PythonOSContract, true, "cmd"},
-	"subprocess.run":          {analysispacks.PythonSubprocessID, false, "args"},
-	"subprocess.Popen":        {analysispacks.PythonSubprocessID, false, "args"},
-	"subprocess.call":         {analysispacks.PythonSubprocessID, false, "args"},
-	"subprocess.check_call":   {analysispacks.PythonSubprocessID, false, "args"},
-	"subprocess.check_output": {analysispacks.PythonSubprocessID, false, "args"},
-
-	"subprocess.getoutput":            {analysispacks.PythonProcessContract, true, "cmd"},
-	"subprocess.getstatusoutput":      {analysispacks.PythonProcessContract, true, "cmd"},
-	"asyncio.create_subprocess_shell": {analysispacks.PythonProcessContract, true, "cmd"},
-	"asyncio.create_subprocess_exec":  {analysispacks.PythonProcessContract, false, "program"},
-	"pty.spawn":                       {analysispacks.PythonProcessContract, false, "argv"},
-	"os.execl":                        {analysispacks.PythonProcessContract, false, "path"},
-	"os.execle":                       {analysispacks.PythonProcessContract, false, "path"},
-	"os.execlp":                       {analysispacks.PythonProcessContract, false, "file"},
-	"os.execlpe":                      {analysispacks.PythonProcessContract, false, "file"},
-	"os.execv":                        {analysispacks.PythonProcessContract, false, "path"},
-	"os.execve":                       {analysispacks.PythonProcessContract, false, "path"},
-	"os.execvp":                       {analysispacks.PythonProcessContract, false, "file"},
-	"os.execvpe":                      {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnl":                       {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnle":                      {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnlp":                      {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnlpe":                     {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnv":                       {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnve":                      {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnvp":                      {analysispacks.PythonProcessContract, false, "file"},
-	"os.spawnvpe":                     {analysispacks.PythonProcessContract, false, "file"},
-}
-
 // programArguments returns the program and its arguments of a call that takes them one by
 // one, as create_subprocess_exec(program, *args) and os.execl(path, name, *args) do, or
 // nil. The name that the program sees as its own is left out: it selects nothing.
-func programArguments(q string, positional []*sitter.Node) []*sitter.Node {
-	if q == "asyncio.create_subprocess_exec" {
+func programArguments(spec analysispacks.PythonCommandCall, positional []*sitter.Node) []*sitter.Node {
+	if spec.Args == analysispacks.PythonArgumentsFirst {
+		return nil
+	}
+	if spec.Args == analysispacks.PythonArgumentsEach {
 		return positional
 	}
-	form, ok := strings.CutPrefix(q, "os.exec")
-	if !ok {
-		if form, ok = strings.CutPrefix(q, "os.spawn"); ok && len(positional) > 0 {
-			positional = positional[1:] // the mode
-		}
+	if spec.ModeFirst && len(positional) > 0 {
+		positional = positional[1:] // the mode
 	}
-	if !ok || len(positional) < 2 {
+	if len(positional) < 2 {
 		return nil
 	}
 	args := positional[1:]
-	if form[0] == 'v' {
+	if spec.Args == analysispacks.PythonArgumentsNamedList {
 		if k := args[0].Kind(); k != "list" && k != "tuple" {
 			return []*sitter.Node{positional[0], args[0]}
 		}
@@ -77,7 +39,7 @@ func programArguments(q string, positional []*sitter.Node) []*sitter.Node {
 				args = append(args, c)
 			}
 		}
-	} else if strings.HasSuffix(form, "e") && len(args) > 1 {
+	} else if spec.EnvLast && len(args) > 1 {
 		args = args[:len(args)-1] // the environment
 	}
 	return append([]*sitter.Node{positional[0]}, args[min(1, len(args)):]...)
@@ -168,8 +130,7 @@ func (f *pythonFlow) commandOperation(fn *sitter.Node) (string, []analysis.Evide
 			declaration = imp.node
 		}
 	}
-	op, ok := pythonCommandOps[q]
-	if !ok {
+	if _, ok := analysispacks.PythonCommandCalls.Get(q); !ok {
 		return "", nil, false
 	}
 	module := strings.Split(q, ".")[0]
@@ -183,7 +144,6 @@ func (f *pythonFlow) commandOperation(fn *sitter.Node) (string, []analysis.Evide
 			declaration = imp.node
 		}
 	}
-	_ = op
 	evidence := []analysis.Evidence{}
 	if declaration != nil {
 		evidence = append(evidence, m.evidence("sink_binding", declaration))
@@ -273,10 +233,10 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 	if !ok {
 		return pythonValue{}, false
 	}
-	spec := pythonCommandOps[q]
+	spec, _ := analysispacks.PythonCommandCalls.Get(q)
 	m := f.module
-	b := &pyCommandBuilder{f: f, names: map[string]bool{}, facts: &analysis.CommandFacts{Operation: q, ContractID: spec.contract, Platform: "posix", APIShellMode: "disabled", EffectiveShellMode: "disabled", ArgvShape: "none", Operands: []analysis.CommandOperand{}, Paths: []analysis.CommandPath{}}}
-	if spec.shell {
+	b := &pyCommandBuilder{f: f, names: map[string]bool{}, facts: &analysis.CommandFacts{Operation: q, ContractID: spec.Contract, Platform: "posix", APIShellMode: "disabled", EffectiveShellMode: "disabled", ArgvShape: "none", Operands: []analysis.CommandOperand{}, Paths: []analysis.CommandPath{}}}
+	if spec.Shell {
 		b.facts.APIShellMode, b.facts.EffectiveShellMode = "enabled", "enabled"
 	}
 	positional := pyArgs(call)
@@ -290,29 +250,29 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 	if len(positional) > 0 {
 		first = positional[0]
 	} else {
-		first = pyKeywordIn(m, call, spec.keyword)
+		first = pyKeywordIn(m, call, spec.Param)
 	}
 	if first == nil || first.Kind() == "list_splat" {
 		return pythonValue{}, true
 	}
 	shellNode := pyKeywordIn(m, call, "shell")
 	executableNode := pyKeywordIn(m, call, "executable")
-	if q == "subprocess.Popen" {
+	if spec.ShellAt > 0 {
 		// Popen accepts bufsize, executable, ..., shell positionally.
-		if len(positional) > 2 && executableNode == nil {
-			executableNode = positional[2]
+		if len(positional) > spec.ExecutableAt && executableNode == nil {
+			executableNode = positional[spec.ExecutableAt]
 		}
-		if len(positional) > 7 && shellNode == nil {
-			shellNode = positional[7]
+		if len(positional) > spec.ShellAt && shellNode == nil {
+			shellNode = positional[spec.ShellAt]
 		}
-		if len(positional) > 8 {
-			b.gap("command_options_unresolved", "positional Popen options beyond shell are not modeled", positional[8])
+		if len(positional) > spec.ShellAt+1 {
+			b.gap("command_options_unresolved", "positional Popen options beyond shell are not modeled", positional[spec.ShellAt+1])
 		}
-	} else if !spec.shell && len(positional) > 1 && spec.contract == analysispacks.PythonSubprocessID {
+	} else if !spec.Shell && len(positional) > 1 && spec.Contract == analysispacks.PythonSubprocessID {
 		b.gap("command_options_unresolved", "unexpected positional process arguments", positional[1])
 	}
 	b.context = append(b.context, m.evidence("execution_configuration", call))
-	if !spec.shell {
+	if !spec.Shell {
 		if shellNode != nil {
 			if value, known := pyBool(shellNode); known && value {
 				b.facts.APIShellMode, b.facts.EffectiveShellMode = "enabled", "enabled"
@@ -340,7 +300,7 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 		}
 	}
 	shellEnabled := b.facts.EffectiveShellMode == "enabled"
-	items := programArguments(q, positional)
+	items := programArguments(spec, positional)
 	listed := items == nil
 	switch {
 	case len(items) > 0 || first.Kind() == "list" || first.Kind() == "tuple":
@@ -395,7 +355,7 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 		slot := analysis.CommandSlotExecutable
 		if shellEnabled {
 			slot = analysis.CommandSlotShell
-		} else if _, lit := pyLiteral(m, first); !lit && !spec.shell {
+		} else if _, lit := pyLiteral(m, first); !lit && !spec.Shell {
 			b.facts.ArgvShape = "unknown"
 			b.gap("command_argv_unresolved", "process arguments are not a string or list literal", first)
 		}
@@ -415,7 +375,7 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 	all.gaps = b.gaps
 	u := f.addUse("command_execution_candidate", call, all)
 	u.Command = b.facts
-	u.APIModel = analysispacks.CommandContract(spec.contract)
+	u.APIModel = analysispacks.CommandContract(spec.Contract)
 	u.Dependencies = make([]analysis.Dependency, len(b.deps))
 	for i, d := range b.deps {
 		u.Dependencies[i] = d.dep
--- a/scan/internal/langpy/dangerous_calls.go
+++ b/scan/internal/langpy/dangerous_calls.go
@@ -8,6 +8,7 @@ import (
 
 	sitter "github.com/tree-sitter/go-tree-sitter"
 	"github.com/zazzcode/zazzles/scan/internal/analysis"
+	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
 	"github.com/zazzcode/zazzles/scan/internal/parse"
 )
 
@@ -19,7 +20,7 @@ import (
 var dangerousNames = func() map[string]bool {
 	names := map[string]bool{}
 	last := func(q string) { names[q[strings.LastIndexByte(q, '.')+1:]] = true }
-	for q := range pythonCommandOps {
+	for _, q := range analysispacks.PythonCommandCalls.Names() {
 		last(q)
 	}
 	for method := range pyPathlibOps {
--- a/scan/internal/langpy/summary_witness.go
+++ b/scan/internal/langpy/summary_witness.go
@@ -5,6 +5,7 @@ import (
 	"strings"
 
 	sitter "github.com/tree-sitter/go-tree-sitter"
+	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
 )
 
 const pythonWitnessInstructionLimit = 4096
@@ -282,10 +283,11 @@ func (c *pythonWitnessCompiler) nativeCall(n *sitter.Node) bool {
 	}
 	q := c.set.qualified(m, name)
 
+	if row, ok := analysispacks.PythonCommandCalls.Get(q); ok && row.Summarized {
+		return true
+	}
 	switch q {
-	case "os.system", "os.popen", "os.execl", "os.execle", "os.execlp", "os.execv", "os.execve", "os.execvp", "os.execvpe",
-		"subprocess.run", "subprocess.call", "subprocess.check_call", "subprocess.check_output", "subprocess.Popen", "subprocess.getoutput", "subprocess.getstatusoutput",
-		"shlex.quote", "html.escape", "markupsafe.escape", "urllib.parse.quote", "urllib.parse.quote_plus", "urllib.parse.unquote", "urllib.parse.unquote_plus", "urllib.parse.urlencode",
+	case "shlex.quote", "html.escape", "markupsafe.escape", "urllib.parse.quote", "urllib.parse.quote_plus", "urllib.parse.unquote", "urllib.parse.unquote_plus", "urllib.parse.urlencode",
 		"importlib.import_module":
 		return true
 	}
```

- **`commandOperation` and `commandCall`** call `analysispacks.PythonCommandCalls.Get(q)` where they read
  `pythonCommandOps[q]`. `commandCall` passes the row to `programArguments` in place of the name.
- **`programArguments`** has the same statements in the same order. Each test of a spelling is a test of a field.
- **`nativeCall`** asks the table first and then keeps its `case` for the nine other names. The order of the two
  tests does not matter: both return true, and no name is in both.
- **`dangerousNames`** loops over `Names()` once, when the package starts.
- **`pythonCommandOps` is deleted,** with its comment. `commandOperation` loses the unused `op`.
- **The gap text `positional Popen options beyond shell are not modeled` stays as it is.** It is saved output. It
  holds the word `Popen` and not the name of a row.

### D-6 · The names test

`TestReaderNames` (*new*) is in `scan/cli/reader_names_test.go`, beside `TestArchitectureBaseline`. `scan/cli`
links every reader, so a change of any reader runs it (*code*: the review ran `tools/testselect`, which picks
`scan/cli` for a Go change in a reader).

**Two rules fail, and one count is printed.** The lead decided this on 2026-12-28 on the review of this contract
([the change log](#13-implementation-and-review-change-log)). The owner accepted it on 2026-12-29
([OQ-3](#10-open-questions)).

| What | What fails | The message says |
| --- | --- | --- |
| Rule A · A reader does not quote the name of a row | The whole name of a row of any declared table, in one string literal of `langjava`, `langjs`, `langphp`, `langpy` or `parse`, at a place that the file of other meanings does not list | The place, and the rows files to ask |
| Rule B · A reader asks only its own language | A use of `analysispacks.<table>` in a reader, where another language's rows file declares that table. `parse` may use none | The file and the table |
| The count | Nothing. With `-v` the test prints how many words each reader package quotes, at how many places | — |

**What this protects, and what it does not.** It protects the names that were moved into a table, where one literal
holds the whole name. [What the test cannot see](#what-the-names-test-cannot-see) lists the forms that pass. **A library name that
is no row yet does not fail when it is added to a reader.** It raises the printed count, and a reviewer has to see it.

**Why the count is no gate** (review finding C20-01). A failing count needs a tracked list of every word, 10,262
lines. It would be a generated baseline, which [testing](../../../standards/testing.md#protect-existing-tests-during-a-repair)
protects in a repair. 22 of the last 30 pull requests that changed a reader would have had to regenerate it, 10 of
them with no name in the change. And a pull request that was green before can merge while the list lacks its word,
which turns `stage` red. What is planned in its place is [in the plan](implementation-plan.md#enforcement-by-an-analyzer).

**The collector.** `quotedWords(dir, pkg string) ([]quotedWord, error)` (*new*) reads one reader package.

1. **The files** are the Go files directly in the folder that are no test. A text file that a package embeds is not
   read. `langphp/php_builtins.txt` holds 2,570 names as data. In one set with the code it would hide a new quoted
   builtin such as `"ldap_search"` (review finding C20-02).
2. **The literals** are all string literals, raw or not, inside any top-level declaration: in a `case`, as a map
   key, as an argument of a call, in a constant, as a field of a struct value, in a function literal. Import paths
   and struct tags are left out.
3. **The words of a literal** are two sets together. The first is every match of
   `[A-Za-z_$][A-Za-z0-9_$]*(?:(?:\.|::|\\|/|-)[A-Za-z_$][A-Za-z0-9_$]*)*`: identifiers, also joined by a dot, a
   double colon, a backslash, a slash or a hyphen. So `"subprocess.run"` is one word, a list such as
   `"eval exec compile"` is three, and a pattern such as `^(requests|httpx)\.\w+$` gives `requests` and `httpx`.
   The second is every part between spaces. A word of the second set is marked **whole**.
4. **The place of a word** is the package, the file, the top-level declaration and the word. The declaration is
   `Type.method` for a method, the name of a function, the first name of a `var` or `const` line, or the name of a
   type. Two literals of one declaration with the same word are one place, and it is whole when it is whole in one
   of them.

**When rule A sees a name.** A name with a dot counts wherever it stands in a literal, so `"subprocess.run("` and a
message that holds `subprocess.run` are found (review finding C20-06). A name of one word, such as `exec`, counts only
as a whole literal or between spaces, because inside a longer text it is an ordinary word. Rule A does not use the
words of the grammars, so a word that is also a node kind cannot hide from it.

**The file of other meanings** `scan/cli/testdata/reader-names-other-meanings.txt` (*new*) is for a word that is the name
of a row and stands in a reader with another meaning. One line is
`package<TAB>file<TAB>declaration<TAB>word<TAB>what the word means there`. A line starting with `#` is a comment. A
line without a meaning fails. A line at whose place no row name stands any more fails, so the file cannot keep stale
entries. In this slice it has two comment lines and no entry. A line is added only with the reviewer's reading.

**The printed count.** It counts, for each package, the distinct words that have the form of item 3 and are no word of
a grammar. The test takes the named node kinds and the field names from the six tree-sitter grammars that the
readers use, so no list of them is kept by hand.

- **What it is:** a number that lets a reviewer compare two commits. With `ZAZZLES_READER_WORDS=<absolute path>` the
  test writes the counted words to that file, one line `package<TAB>word` for each, so that `diff` shows which words
  left and which came.
- **What it is not:** a count of names, or a number that only falls. It holds gap codes, evidence kinds and words of
  messages, and ordinary work on a reader raises it: the last 30 pull requests that changed a reader would have
  added 330 words and removed 2 (review finding C20-05).

**The tests of the collector** are in `scan/cli/reader_names_collector_test.go` (*new*). `TestReaderNamesCollector`
writes a small package into a temporary folder and asserts the exact words with their places.

| Form in the test package | Asserted |
| --- | --- |
| `const constantName = "lib.constant"` | Found, at `constantName` |
| A map key, `{"lib.key": true}` | Found |
| `strings.Fields("lib_first lib.second " + "lib_third")` | Three words, each whole |
| A field of a struct value by name, `{Name: "lib.field"}`, and by position, `{"lib.positional"}` | Both found |
| A struct tag with `lib_tag` | Not found |
| A raw string with a pattern, `^(lib_alpha\|lib_beta)\.\w+$` | `lib_alpha` and `lib_beta`, not whole |
| `case "lib.case", "lib.second_case", "lib_embedded_and_quoted":` in a method | All three, at `reader.match` |
| `q == "lib.compare"` and `strings.HasPrefix(q, "lib.prefix.")` | `lib.compare`; `lib.prefix` and the whole word `lib.prefix.` |
| `strings.HasPrefix(q, "lib.opened(")` | `lib.opened`, not whole, and the whole word `lib.opened(` |
| An argument of a call, `r.builtin("lib_argument")` | Found. This is the form `f.builtin("mysqli_real_escape_string")` of the PHP reader |
| A literal inside a function literal | Found, at the enclosing method |
| A word inside a message, `"the call lib.in_message is not modeled"` | Found |
| A file named by `//go:embed` | Its lines are not found. A name that stands in it and in a `case` is found at the `case` |
| A literal in a `_test.go` file | Not found |
| The counted lines | A grammar word is left out; a word at two places gives one line; `lib.prefix.` gives no line |
| Rule A | A row name is found as a whole literal, as a word of a list, with a dot inside a longer literal, and when an embedded file holds it too. A single word inside a pattern is not found, and neither is a listed place |

`TestRowsFileIsCompiled` (*new*) shows that a rows file whose name Go leaves out of the build, such as
`declared_facts_js.go`, fails the names test.

`TestReaderAsksOnlyItsOwnTables` writes one Go file that uses a table of its own rows file, a table of another
and a name that no rows file declares, and asserts that only the second is reported.

#### What the names test cannot see

Review pass 1 of the pull request tried these, and the test stayed green for each. No form is added to the test for
them: a list of forms would grow with each review. The reviewer of a change to a reader looks for them.

- A library name that is no row yet.
- A pattern that stands for a name: `^subprocess\.(run|Popen|call)$`, or `^os\.system$`.
- A prefix, such as `"os.exec"`. The search of [D-1](#d-1--the-48-literals-and-what-replaces-each) covers the two of
  this slice.
- A name in parts: `"subprocess" + ".run"`, or the module and the last name compared apart.
- A name joined to another word by a slash or a hyphen, such as `"call/subprocess.run"`.
- For rule B, a table used through an import of `analysispacks` under another name.
- A name in a file that a reader embeds or opens.

**The numbers,** at the pinned base `4e81c2983` and after this slice (*run*):

| Package | Words at the base | Words after this slice | Places at the base | Places after |
| --- | ---: | ---: | ---: | ---: |
| `langjava` | 464 | 464 | 1,750 | 1,750 |
| `langjs` | 3,048 | 3,048 | 18,715 | 18,715 |
| `langphp`, without the embedded file | 1,933 | 1,933 | 7,827 | 7,827 |
| `langpy` | 1,683 | 1,652 | 6,846 | 6,790 |
| `parse` | 798 | 798 | 1,863 | 1,863 |

- **Exactly 31 words leave `langpy`, and none comes:** the 28 names, the prefixes `os.exec` and `os.spawn`, and
  `argv`, the parameter name of `pty.spawn`, which no other code of the package quotes. This is the criterion. The
  other numbers are for reading only: a merge of any reader change moves them.
- **56 places leave:** the 28 names and the 7 parameter names in `pythonCommandOps`, 4 in `programArguments`, 1 in
  `commandCall` and 16 in `nativeCall`.
- The test takes under one second.

### D-7 · The count and the cost of a lookup

All in `scan/internal/analysispacks/declared_facts_test.go` (*new*; *prototype*).

- **`TestDeclaredFactsCount`** (*new*) holds a map from `language/category/row type` to the number of rows:
  `"python/command/PythonCommandCall": 28`. A change that adds or removes a row edits that number, so growth
  shows in review. It also fails for two tables with one key, for a category that `FamilyForName` does not know,
  for a family without an adapter for the language, for a row type without a name of its own, and for names that are
  not sorted or are empty.
- **`TestDeclaredLookupAllocatesNothing`** (*new*) runs `Get` for two names that are rows and two that are not,
  under `testing.AllocsPerRun`, and fails when the result is not 0.
- **`TestDeclaredTableNames`** (*new*): `Names` gives sorted names, each of them a row; `subprocess.run` is a row and
  `run` alone is not.
- **`BenchmarkDeclaredLookup`** (*new*) measures one lookup that finds a row and one that finds none.
  `BenchmarkReaderMapLookup` (*new*) does the same on a plain map with the same keys, which is what the reader had.

On an Apple M6, with other work running: 23 to 27 ns for the two lookups through the table, 27 to 29 ns on the
plain map, 0 allocations for both (*prototype*). So the table costs what the reader's own map cost.

**How scan time is measured.** No tool records it today
([the lookup and its cost](implementation-plan.md#the-lookup-and-its-cost)). The builder makes one binary before
the reader changes and one at the head, and runs them in turn:

```bash
go build -o "$SCRATCH/scan-base" ./cmd/scan     # after step 2 of section 8
go build -o "$SCRATCH/scan-head" ./cmd/scan     # at the head
for i in 1 2 3 4 5; do for b in base head; do
  /usr/bin/time -p "$SCRATCH/scan-$b" --analyze "<SAMPLES>/vuln-django-play-plus" > /dev/null
  /usr/bin/time -p "$SCRATCH/scan-$b" --analyze "<SAMPLES>/juice-shop" > /dev/null
done; done
go test ./scan/internal/pipeline -run '^$' -bench 'BenchmarkPipelineMixed$' -benchmem -count=5
```

`$SCRATCH` is a folder outside the repository. Where a sample folder is a link, give its real path: a linked
folder as scan root gives an empty report (*code*: the comment in `TestCompareApplications`). The benchmark is run
once at each of the two commits. The pull
request reports the five times and the median for each sample and binary, and `ns/op` and `allocs/op` of the
benchmark.

- **Wall times are recorded and gate nothing** (review finding C20-04). A median that is more than 2% slower is a
  reason for a look, and can only be judged on a quiet computer: with other work running, Juice Shop took from 18 to
  86 s on unchanged code (*run*). What gates is [criterion 12](#6-acceptance-criteria): allocations, and the lookup
  beside a plain map in one run.
- Juice Shop has no Python. Its time is the control: a difference there is noise.

### D-8 · The proof that nothing moved

| What | Command | On the base (*run*) | With the change (*prototype*) |
| --- | --- | --- | --- |
| The code that the slice replaces | `go test ./scan/internal/langpy -run 'TestPythonCommandCallShapes$' -count=1` | Green, by construction | Green, test and golden file unchanged |
| The package | `go test ./scan/internal/langpy/... -count=1` | Green but for one timing test, see below | `ok`, 127 s |
| The fixtures | `go test ./scan/cli -run 'TestArchitectureBaseline$' -count=1` | `ok` | `ok`, the golden file `scan/cli/testdata/architecture-baseline.json` not in the diff |
| The eight samples | The two commands below | 3,429 lines written | `0 lines gone and 0 lines new, with 0 reports that have another digest` |
| The whole of `scan/cli`, `analysispacks` and `pipeline` | `go test ./scan/cli ./scan/internal/analysispacks ./scan/internal/pipeline -count=1` | Not run | `ok`: 97 s, 2 s and 41 s |

```bash
# on the base, after step 2 of section 8; all paths absolute
ZAZZLES_COMPARE_APPS="<SAMPLES>" ZAZZLES_COMPARE_OUT="$SCRATCH/lines-base.txt" \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
# at the head: the equal mode fails on any difference
ZAZZLES_COMPARE_APPS="<SAMPLES>" ZAZZLES_COMPARE_OUT="$SCRATCH/lines-head.txt" \
  ZAZZLES_COMPARE_WITH="$SCRATCH/lines-base.txt" ZAZZLES_COMPARE_EQUAL=1 \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
```

- The test is skipped without `ZAZZLES_COMPARE_APPS`, so `-v` is needed to see that it ran. The first run took
  78 s and the second 34 s (*run*).
- **`TestALongSumIsReadInBoundedTime` in `langpy` measures time** and failed once on the base while other agents
  used the computer ("2,000 terms took 1.7 s, 8,000 took 18.1 s"). Alone it passed in 4 s, and it passed in the
  full run with the change (*run*). If it fails, run it alone before anything else:
  `go test ./scan/internal/langpy -run 'TestALongSumIsReadInBoundedTime$' -count=1`.
- **No judged scan.** An equal offline output cannot change a request to the model.
- **Two samples are held out** by [contract 09](09-findings-baseline.md#d-2--the-sample-set). The builder does not
  open the two files of lines. The summary line of the test is the evidence. If the equal mode fails, the builder
  reports the number of differing lines for each sample and stops.

### D-9 · The rule in the standard

One paragraph is added at the end of
[the general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
with this text:

> **A name that a reader matches is a row.** A name of a library, a framework or a builtin that a reader matches
> MUST be a row in the rows file of its language (`scan/internal/analysispacks/declared_facts_<language>.go`). A
> reader MUST NOT quote such a name. `TestReaderNames` fails when one string literal of a reader holds the whole
> name of a row. It does not see the name in a pattern, as a prefix or in parts, or a library name that is no row yet,
> so the reviewer MUST look for both. The readers still quote names from before this rule, and each move takes some of them out. A row is the known answer for a name. It MUST NOT be needed
> to find a weakness.

The three sentences in the middle say what the test does not enforce. Without them the
paragraph would say that the test enforces the whole rule and that no reader quotes a name. No other sentence of a
standard changes: the slice changes no behavior, so each is as true after it as before.

### The seam: what the next slices rely on

- **`Get` keeps its meaning:** one map read by the name as the reader matches it. A later slice adds a table, and
  at most one method, and never changes `Get`.
- **A table is declared with `declare(language, tag, rows)`** in the rows file of its language, as a package-level
  variable named `<Language><What>`.
- **A row type belongs to one table.** Its fields are what the reader holds beside the name.
- **`DeclaredTables()` and `TableInfo`** are what a count, a page or contract 09 reads. `quotedWords` is the one
  collector of quoted words.
- **Every move compares the counted words of its base and its head** with `ZAZZLES_READER_WORDS`, and its contract names
  the words that leave.
- **The rows file of JavaScript and TypeScript is `declared_facts_javascript.go`.** Go compiles a file whose name ends in
  `_js.go` only for a browser.
- **The first move of JavaScript adds** `declared_facts_javascript.go`, the first entries of the file of other
  meanings, and `GetIn`. The first slice with a checked row adds the field for it.
- **The first move of JavaScript must decide how far rule A reaches for a name of one word.** Rule A asks for the names of every table in every
  reader. For the 28 names of this slice that costs nothing, because each has a dot. `exec` of `child_process` is
  quoted in eight files of `langjs` with another meaning (review finding C20-07), and also in `langjava`, `langphp` and
  `langpy`. Either each place is a line of the file of other meanings, or a name of one word is asked for only in the
  reader of its language.

### Language-specific conditionals

**There is none in shared code.** `declared_facts.go` has no branch on a language. `lang.Python` in the
declaration of `PythonCommandCalls` is a registration entry: no behavior reads it, only the count and the names
test. `PythonCommandCall` and `PythonArguments` are data types for one language in a shared package, as
`PythonOSContract` and `python_inputs.go` are today; only `langpy` reads them, and rule B of the names test fails
when another reader does.

The test `TestReaderNames` holds one table, `readerPackages`, from a reader package to its rows file.
It is the selection rule "a reader asks only the tables of its own language", stated once, in a test.
It changes no result of a scan.

### The five questions

1. **Which pattern is this?** A reader decides by comparing a name from the scanned code with a name that it
   holds. The names are data, and data belongs in one place. The comparison stays in the reader.
2. **Which rule finds it, and which three cases show that?** The reader asks the table where it compared strings.
   The three cases of this slice are a lookup by a whole name (`commandOperation`), a behavior that was read from
   the spelling (`programArguments`, with a prefix and two letters), and a second list of some of the names
   (`nativeCall`). The collector is shown on a `case`, an argument of a call, a constant, a struct field, a word
   list and a pattern.
3. **Does it hold in every supported language?** The types and the names test are shared and name no language.
   `analysispacks` owns them. This slice moves names of Python only. No form needs new reading: the reader
   resolves a call to its qualified name as it does today.
4. **What is the simplest version, and what would be lost?** Moving the map into `analysispacks` with no type and
   no test. Lost: the four spelling reads and the second list would stay, and nothing would notice a moved name
   that a reader quotes again. Several steps simpler than the first draft of this page were taken: no status field, no second
   lookup, no list of words, no second list of names in the table.
5. **How does it fail, and does somebody see it?** A row that differs from what the reader held fails
   `TestPythonCommandCallShapes`. A whole name that stays behind or is quoted again fails `TestReaderNames`. A lookup that
   allocates fails its test. A missed place is in the search of [D-1](#d-1--the-48-literals-and-what-replaces-each).
   The builder sees each before the pull request opens.

## 5. Agent implementation rules

- Work only in the assigned checkout and branch. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- Follow [section 8](#8-execution-sequence) in order. Step 1 is committed before any product file is touched.
- No paid model call, no judged scan, no download.
- Scan only the folder `<SAMPLES>` that the lead named. Do not open the files of lines that
  `TestCompareApplications` writes.
- Put scratch files, the two binaries and the two files of lines outside the repository.
- A subagent gets an explicit model, and its description starts with the model in brackets. The report lists each
  one with its model. No Fable subagent.
- Record phases, deviations and evidence in the run log.

**Halt and tell the lead when**

- the golden file of step 1 has another hash than [D-2](#d-2--the-test-that-is-green-on-the-base-first) gives while
  `langpy` is at `5c41ed7c2`, or the test is not green on the base;
- `TestPythonCommandCallShapes` fails after the change, and the cause is not a slip in a row or in the edit of
  [D-5](#d-5--how-the-reader-asks). Never edit the test or its golden file to make it pass;
- the equal mode of `TestCompareApplications` reports a difference, or `TestArchitectureBaseline` fails;
- an existing test, fixture or golden file would have to change;
- the search of [D-1](#d-1--the-48-literals-and-what-replaces-each) prints a place that this page does not list;
- the words that leave `langpy` are not exactly the 31 of [D-6](#d-6--the-names-test), or a word comes into any reader;
- the diff needs a file outside [section 3](#3-scope), or more than one exported method on `Table`;
- a step cannot be built as written. Do not change a definition: report it.

## 6. Acceptance criteria

1. **The first commit** adds only `command_call_shapes_test.go` and its golden file, and the test is green on it.
   The golden file has the hash of [D-2](#d-2--the-test-that-is-green-on-the-base-first). *Check:* the commands of D-2 at that commit.
2. **The first test is unchanged at the head.**
   *Check:* `git diff --exit-code <first commit> HEAD -- scan/internal/langpy/command_call_shapes_test.go scan/internal/langpy/testdata/command-call-shapes.golden.txt`,
   and the test is green at the head.
3. **`declared_facts.go` is as [D-3](#d-3--the-shared-types-and-the-lookup) gives it:** the same exported names and
   signatures, no exported field on `Table`, no interface. *Check:* review, and `go doc ./scan/internal/analysispacks Table`.
4. **`PythonCommandCalls` has the 28 rows of [D-4](#d-4--the-rows),** field by field.
   *Check:* `TestDeclaredFactsCount`, `TestDeclaredTableNames`, and criterion 2.
5. **`pythonCommandOps` is gone,** and the three functions and `nativeCall` read the row as
   [D-5](#d-5--how-the-reader-asks) shows. *Check:* `rg -n pythonCommandOps scan` prints nothing.
6. **No name of a row and neither prefix is quoted outside the rows file.**
   *Check:* the search of [D-1](#d-1--the-48-literals-and-what-replaces-each) prints nothing; its output is in the pull request.
7. **`TestReaderNames` is green,** and each of its two rules fails when it is broken. *Check:* the test; and the
   builder shows it once, by hand: a quoted `"subprocess.run"`, and a quoted `"subprocess.run("`, in a file of `langpy`;
   a quoted `"os.system"` in a file of `parse`; and a use of `analysispacks.PythonCommandCalls` in a file of `langphp`.
   A new word in a file of `langjs` passes and raises the printed count by one. Each is reverted. The pull request
   gives the messages.
8. **The collector sees every form of [D-6](#d-6--the-names-test).**
   *Check:* `TestReaderNamesCollector` and `TestReaderAsksOnlyItsOwnTables`, with every row of the table of forms asserted.
9. **Exactly the 31 words of [D-6](#d-6--the-names-test) leave `langpy`,** and no word comes into or leaves another reader.
   *Check:* `ZAZZLES_READER_WORDS=<file> go test ./scan/cli -run 'TestReaderNames$' -count=1 -v` at the commit of step 3,
   whose reader packages equal the pinned base `4e81c2983`, and at the head. `diff` of the two files has 31 lines
   `< langpy` and no other. The printed counts of `langpy` go from 1,683 to 1,652 words and from 6,846 to 6,790 places.
   The search of criterion 6 is the second look.
10. **The output is equal on the fixtures and on the eight samples.** *Check:* `TestArchitectureBaseline` green
    with `scan/cli/testdata/architecture-baseline.json` not in the diff; the equal mode of
    `TestCompareApplications` with its summary line `0 lines gone and 0 lines new, with 0 reports that have another digest`.
11. **A lookup allocates nothing.** *Check:* `TestDeclaredLookupAllocatesNothing`.
12. **The cost is as before.** In one run of
    `go test ./scan/internal/analysispacks -run '^$' -bench 'DeclaredLookup|ReaderMapLookup' -benchmem -count=5` the median
    of `BenchmarkDeclaredLookup` is at most 1.5 times the median of `BenchmarkReaderMapLookup`. The median `allocs/op` of
    `BenchmarkPipelineMixed` is within 0.1% of the base. The wall times of [D-7](#d-7--the-count-and-the-cost-of-a-lookup)
    are recorded and gate nothing.
13. **No existing test file, fixture or golden file is in the diff.**
    *Check:* `git diff --name-status scan-declared-facts-plan...HEAD` shows only `A` for test files and files under `testdata`.
14. **`analysispacks` imports no reader.**
    *Check:* `go list -deps ./scan/internal/analysispacks | grep -E 'scan/internal/(lang(js|py|php|java)|parse)$'` prints nothing.
15. **The paragraph of [D-9](#d-9--the-rule-in-the-standard) is in the standard,** and no other sentence of a standard changed.
    *Check:* the diff of `.zazz/standards/`; `go test ./tools/docguard`; `go run ./tools/mdlint -base <base>`.
16. **The packages are green:**
    `gofmt -l scan` prints nothing; `go vet ./scan/...`; `go test ./scan/internal/langpy/... ./scan/internal/analysispacks/... ./scan/cli/... ./scan/internal/pipeline/... -count=1`.
17. **The size is reported:** `go run ./tools/prsize -base <base>` with its summary line, 13 counted files
    estimated, and the golden file declared as `generated` with its command.

## 7. Test strategy

| Test | Layer | Asserts | Criteria |
| --- | --- | --- | --- |
| `TestPythonCommandCallShapes` | The Python reader, through `Analyze` on generated source | 1,316 lines: every name in every form, the helper summary, the function root | 1, 2, 4, 5 |
| `TestDeclaredFactsCount` | The package list | Rows by table; the category is a family with an adapter for the language; a named row type | 4 |
| `TestDeclaredTableNames` | `Table` | `Names` and `Get` | 3, 4 |
| `TestDeclaredLookupAllocatesNothing`, `BenchmarkDeclaredLookup`, `BenchmarkReaderMapLookup` | `Table` | 0 allocations; the cost beside a plain map | 11, 12 |
| `TestReaderNamesCollector`, `TestReaderAsksOnlyItsOwnTables` | The collector, on a package in a temporary folder | Every form that could hide a name; the two rules on made-up names | 8 |
| `TestReaderNames` | The five reader packages as they are | No row name in a reader; no table of another language; the printed count | 6, 7, 9 |
| `TestArchitectureBaseline`, existing | The fixtures | Equal output | 10 |
| `TestCompareApplications` in its equal mode, existing | The eight samples | Equal output | 10 |

- **New coverage only.** No existing test changes, so the pull request needs no
  [test change alert](../../../standards/pr-process.md#test-change-alert). It lists the new tests as new coverage.
- **Other names and other shapes.** `TestPythonCommandCallShapes` covers all 28 names, not the ones of a sample.
  The collector tests use made-up names.
- **Not tested here:** whether a row is right about Python. No row claims that yet.

## 8. Execution sequence

Each step ends with a commit. `<base>` is the tip of `scan-declared-facts-plan` from which the branch was made.

1. **The first test, on the unchanged reader.** Add `command_call_shapes_test.go` from
   [D-2](#d-2--the-test-that-is-green-on-the-base-first). Make the golden file with `-update`, run the test without
   the flag, compare the hash and the line count. Commit only these two files.
2. **The base for the comparisons.** Build `scan-base`, and run `TestCompareApplications` for `lines-base.txt`
   ([D-7](#d-7--the-count-and-the-cost-of-a-lookup), [D-8](#d-8--the-proof-that-nothing-moved)). Run the benchmark
   of the pipeline. Nothing is committed.
3. **The shared types and the names test, with no table yet.** Add `declared_facts.go`, `declared_facts_test.go`
   with `TestDeclaredFactsCount` and an empty map, the two test files of `scan/cli`, and the file of other
   meanings. Write the counted words of the unchanged readers with `ZAZZLES_READER_WORDS`. Commit. This commit is the
   base of criterion 9.
4. **The rows.** Add `declared_facts_python.go`. Put the count of 28 into `TestDeclaredFactsCount`, and add the
   other tests of [D-7](#d-7--the-count-and-the-cost-of-a-lookup). `TestReaderNames` now fails by rule A, at each
   place of D-1 that holds a whole name: that is the failing test for the next step. Do not commit a red test: go on to step 5.
5. **The reader.** Make the edits of [D-5](#d-5--how-the-reader-asks). `TestPythonCommandCallShapes` is green
   unchanged. Rule A passes.
6. **The words that left.** Write the counted words again. The `diff` is the 31 words. Commit steps 4 to 6 together.
7. **The proof.** Run every check of [section 6](#6-acceptance-criteria): the search, the equal mode, the
   architecture baseline, the packages, the scan time with `scan-head`, the failures of criterion 7.
8. **The standard and the documents.** Add the paragraph of [D-9](#d-9--the-rule-in-the-standard). Update the state
   in `index.md` and in the plan, and the change log of this page. Run `mdlint` and `docguard`. Commit.
9. **The draft pull request** against `scan-declared-facts-plan`, with the body of
   [section 12](#12-agent-implementation-prompt), and `pr-review-fix-loop`.

## 9. Definition of done

- [ ] All 17 criteria of [section 6](#6-acceptance-criteria) hold, each with its command and result in the pull request.
- [ ] The pull request body has the search of D-1 with its empty output, the 31 words that left, the words
      and places for each reader before and after, the summary line of the equal mode, the benchmark of the
      lookup, the scan times, and the `pr-size` block.
- [ ] The run log has each phase with its commit.
- [ ] The review passes are done and their findings resolved.
- [ ] The owner merged. No agent merges.

## 10. Open questions

**Answered by the owner on 2026-12-29,** in the review of pull request #899: "yes to all three". Each is decided as
recommended and as built. No question of this contract is open.

- **OQ-1 · No tracked list of words.** A test that fails on any new quoted word needs a generated file of every
  quoted occurrence. Measured for the first design of this page, that is 41,771 places, or 10,262 lines by package
  and word. **Decided:** no such file. The count is printed ([D-6](#d-6--the-names-test)).
- **OQ-2 · No status field yet.** No row is checked before the first slice with a checked row, so this slice has no
  field for a status, and every row is `unverified` by definition. **Decided:** as written
  ([D-3](#d-3--the-shared-types-and-the-lookup)).
- **OQ-3 · When does the count become a gate?** The owner chose the automatic test: "yes automatic test option A".
  Built is the part that protects moved names. A brand-new library name that is added to a reader does not fail the
  test. **Decided:** the narrow failing rule. The owner's later answer on a stricter check replaces the rest of this
  question. It is [in the plan](implementation-plan.md#enforcement-by-an-analyzer).

**Not verified.**

- The scan times of [D-7](#d-7--the-count-and-the-cost-of-a-lookup) were taken on a busy computer.
- No row was compared with Python.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "20": the standards lookup, the base commit and the
commit of `langpy`, the folder `<SAMPLES>`, the owner's answers to OQ-1 to OQ-3 with their date, each step with its
commit and command result, the hash of the golden file, the words that left, the summary line of the
equal mode, the scan times, deviations, and the review findings. Never a key or a secret.

## 12. Agent implementation prompt

```text
You implement deliverable 20 of the initiative "Declared facts" in Zazzles (Code Scan): the first slice of
track 1. You are an Opus agent. You move the 28 process calls of Python out of the Python reader into a table,
and you build the test that fails when a reader quotes the whole name of a row. You change no behavior: scan output must be
byte-identical.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-20-python-command-calls, created by the
lead from scan-declared-facts-plan. Verify with pwd, git branch --show-current and git status before any edit.
Use no other worktree and no copy of the repository.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind this
   change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/20-python-command-calls.md, end to end. It is the
   contract. It holds the full text of the first test, of the two new product files and of the reader change.
3. The sections of the plan that its section 1 names. Where the plan and the contract differ, the contract holds.
4. The code of the table in its section 1.

The lead gives you: the folder <SAMPLES> with the eight samples, and the owner's answers to OQ-1 to OQ-3. If
either is missing, stop and ask.

Do, in the order of section 8 of the contract, with a commit at each step:
1. Add scan/internal/langpy/command_call_shapes_test.go exactly as D-2 gives it. Make its golden file on the
   unchanged reader with -update, run it green, and check the hash and the 1,316 lines. Commit these two files
   alone, before you touch any product file. Never edit either again.
2. Build the base binary and write the lines of the eight samples with TestCompareApplications.
3. Add declared_facts.go as D-3 gives it, the names test and its collector tests as D-6 specifies, and the file of
   other meanings under scan/cli/testdata. Write the counted words of the unchanged readers to a scratch file.
4. Add declared_facts_python.go as D-4 gives it and the tests of D-7. Make the reader edits of D-5. Delete
   pythonCommandOps. Write the counted words again: exactly 31 words of langpy leave.
5. Run every check of section 6 and record each command with its result.
6. Add the paragraph of D-9 to .zazz/standards/general-detection.md. Update index.md, the plan's state and the
   change log of the contract.

Do not: edit an existing test, fixture or golden file; edit the first test or its golden file after step 1;
change which call is bound to which name; add a field, a method or a table that the contract does not give;
add a saved field, a report line, a page under docs/ or a second standard change; make a paid model call or a
judged scan; download anything; open the files of lines that TestCompareApplications writes.

Stop and report to the lead on any halt condition of section 5. In particular: if the first test fails after
your change, the row or your edit is wrong. Fix that. Never change the test.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and list
every subagent with its model in your report. Do not use Fable for a subagent. Name
.zazz/standards/design-principles.md as required reading in its brief.

Deliver: commits on the branch, and a draft pull request against scan-declared-facts-plan. Its body has: the
size line of tools/prsize with the estimate of 13 counted files and the pr-size block that declares
scan/internal/langpy/testdata/command-call-shapes.golden.txt as generated, with its command; the invariants of
section 2; the search of D-1 with its empty output; the 31 words that left; words and places for each reader before
and after; what the names test does not catch, stated for the owner; the summary line of the equal mode; the
lookup benchmark; the scan times with the statement whether the computer was quiet; the failure messages
of criterion 7; the new tests listed as new coverage; and every command of section 6 with its result. Then run
pr-review-fix-loop. Do not merge.
```

## 13. Implementation and review change log

### 2026-12-28 19:14 EST — Built before the review ended

**Source.** The owner, 2026-12-28: "yes start building contract 20 when the spec lands".

**Changed Sections.** The status line.

**Rationale.** The build started on the recommended answers to OQ-1, OQ-2 and OQ-3, which stay open for the owner at the
merge. The independent review of this contract ran beside it.

**Summary.** No decision changed at that point.

**Verification Impact.** The search of [D-1](#d-1--the-48-literals-and-what-replaces-each) needs `rg` in the shell that
runs it. Without it the search also prints no match. Run it on the base too: it finds 48 literals there.

### 2026-12-28 19:36 EST — The names test protects moved names, and the count is printed

**Source.** The independent review of this contract (Opus), "ready after the listed changes", findings C20-01 to C20-08.
The lead decided on it on 2026-12-28. The owner decides finally at the merge.

**Changed Sections.** [0](#0-capability), [3 and its start gates](#3-scope), [D-3](#d-3--the-shared-types-and-the-lookup),
[D-6](#d-6--the-names-test), [D-7](#d-7--the-count-and-the-cost-of-a-lookup), [D-9](#d-9--the-rule-in-the-standard),
[the seam](#the-seam-what-the-next-slices-rely-on), the halt conditions of [5](#5-agent-implementation-rules),
criteria 7, 9, 11, 12 and 17 of [6](#6-acceptance-criteria), [7](#7-test-strategy), [8](#8-execution-sequence),
[10](#10-open-questions) and [12](#12-agent-implementation-prompt).

**Rationale.** A tracked list of 10,262 words as a failing gate conflicts with the testing standard, would have to be
regenerated by most reader changes, and can turn `stage` red after a clean merge.

**Summary.**

- C20-01: the tracked list and the flag `-update-reader-names` are gone. The broad rule is a printed count.
- C20-02: an embedded file is not read, so it cannot hide a quoted builtin.
- C20-03: the base is pinned for the five packages, and the criterion is the 31 words that leave.
- C20-04: criterion 12 rests on allocations and on the lookup beside a plain map. Wall times gate nothing.
- C20-05: the page no longer says that the count only falls. The plan and the index are corrected with it.
- C20-06: a row name with a dot is found inside a longer literal. Rule A covers every table in every reader, and `parse`.
- C20-07: the seam names the choice that the contract of the module operations of JavaScript, now numbered 22, has to make for `exec`.
- C20-08: `Table` keeps no second list of names, and a row type needs a name of its own.

**Verification Impact.** Every check of [section 6](#6-acceptance-criteria) was run again on the rebuilt commits. The first
test and its golden file, the rows and the edit of the reader did not change.

### 2026-12-28 20:27 EST — What the names test does not see, and the name of the JavaScript rows file

**Source.** Review pass 1 of [pull request #899](https://github.com/zazzcode/zazzles/pull/899#issuecomment-8170394797)
(Opus), P1-Standards-1 to 3, P1-Spec-1 and 2, and the review of the parent pull request #894.

**Changed Sections.** [0](#0-capability), [3](#3-scope), [D-3](#d-3--the-shared-types-and-the-lookup), [D-4](#d-4--the-rows),
[D-6](#d-6--the-names-test), [D-7](#d-7--the-count-and-the-cost-of-a-lookup), [D-9](#d-9--the-rule-in-the-standard),
[the seam](#the-seam-what-the-next-slices-rely-on), [the five questions](#the-five-questions) and [10](#10-open-questions).

**Rationale.** The documents said that a moved name cannot come back. It can, in a form that the test does not read.
Go would have left the next slice's `declared_facts_js.go` out of the build.

**Summary.** D-6 lists the forms that pass. The JavaScript rows file is `declared_facts_javascript.go`, and the names
test fails for a rows file that Go does not compile. The comments of four fields of the row type say when the reader
reads them. No row changed. Paths of one computer are gone from this page.

**Verification Impact.** The names tests, `analysispacks` and the shape test were run again. Its golden file is
unchanged.

### 2026-12-28 — Review passes 2 and 3 of the pull request of the plan

**Source.** Review passes 2 and 3 of pull request #894 (Opus), P2-Std-1, P3-Spec-1 and P3-Spec-2.

**Changed Sections.** The header, [D-3](#d-3--the-shared-types-and-the-lookup),
[D-9](#d-9--the-rule-in-the-standard), [the seam](#the-seam-what-the-next-slices-rely-on) and
[10](#10-open-questions).

**Rationale.** Three review passes found sentences in one document about another that were no longer true. So each
fact has one place of record, and this page says nothing about the text, the number or the state of another
document.

**Summary.** Pass 2: the copy of `declared_facts.go` in D-3 equals the built file again. Pass 3: this page is the
one record of the types and of what the names test and `TestDeclaredFactsCount` do, and the plan and contract 09
link to it. The questions for the owner no longer say what the plan defines. The list of where this page differed
from the plan is removed. Later slices are named by what they do, not by a number. Whether a slice waits for
contract 09 is a link to the one rule of the plan.

**Verification Impact.** None. No decision, row, criterion or test changes.

### 2026-12-29 — The owner's answers to OQ-1 to OQ-3

**Source.** The owner, 2026-12-29, in the review of pull request #899: "yes to all three". Recorded with review pass 4
of pull request #894, finding P4-Spec-1.

**Changed Sections.** [10](#10-open-questions).

**Rationale.** The three questions were open while the slice was built on their recommended answers.

**Summary.** OQ-1, OQ-2 and OQ-3 are answered as recommended: a printed count and no tracked list of words, no status
field until the first checked row, and the narrow failing rule now, with the decision on a gate for the count after
the launch.

**Verification Impact.** None. The answers are what was built.

### 2026-12-29 — The question on a gate for the count is settled in the plan

**Source.** Review pass 2 of [pull request #904](https://github.com/zazzcode/zazzles/pull/904#issuecomment-8172890621)
(Opus), P2-Spec-1.

**Changed Sections.** [0](#0-capability), [D-6](#d-6--the-names-test) and [10](#10-open-questions).

**Rationale.** This page still left the question for later. The owner answered it on 2026-12-29, after "yes to all three".

**Summary.** The three places link to [the plan](implementation-plan.md#enforcement-by-an-analyzer), which is the place of record.

**Verification Impact.** None. The test and what it fails on are the same.
