# Declared facts 25 — The positions of `executable` and `shell` in the `subprocess` calls of Python

**State:** in [the specification history](../../index.md#declared-facts). A track 2 contract: one small change of behavior.

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-25-popen-positions`
**Initiative:** [Declared facts](index.md), item T2-10 of [track 2](implementation-plan.md#the-ordered-list)
**Milestone:** none assigned
**Deliverable:** the Python reader reads `executable` as the third and `shell` as the ninth positional value of
`subprocess.Popen`, `run`, `call`, `check_call` and `check_output`, as Python does. To count values rightly it no
longer counts a comment as a value, in any process call. Every record that moves is listed
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one branch, one pull request to `stage`. The second slice (22) touches other files
**Base of the pull request:** `stage`. The branch is cut from `origin/stage`. The first slice is merged there
(pull requests [#894](https://github.com/zazzcode/zazzles/pull/894) and
[#899](https://github.com/zazzcode/zazzles/pull/899), 2026-12-29)
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 EST, which is 2026-12-29 UTC (model: Fable), from the code of `origin/stage` at `7640881a8` and from a prototype
that was built and run for this page. Revised after its review on the same day
([the change log](#13-implementation-and-review-change-log))
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "25" · **Tracking:** the run log only. There is
no GitHub issue, by [the owner's decision](#the-decisions-that-were-given)
**Implementation:** one lead (Opus). It needs no subagent but the verifier
**Review:** Opus, in two to four passes on the draft pull request. Fable if a second pass finds one more form of one
problem ([models for each role](../../../standards/project-preferences.md#models-for-each-role))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [the fault](#d-1--the-fault-and-its-cause) · [Python](#d-2--what-python-does) ·
[rows](#d-3--the-rows) · [reader](#d-4--the-reader) · [records](#d-5--the-records-that-move) ·
[golden file](#d-6--the-golden-file-changes-on-purpose) · [new tests](#d-7--the-new-cases) ·
[check](#d-8--the-comparison-with-python-and-the-status-of-a-row) · [samples](#d-9--the-samples-and-the-judged-scan) ·
[other readers](#d-10--the-other-readers) · [comments and stars](#d-4--the-reader) · [not repaired](#d-11--found-and-not-repaired-here) ·
[conditionals](#language-specific-conditionals) · [five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read at `7640881a8`. *Run*: run for this contract on 2026-12-28 in a copy of
that tree in a scratch folder outside the repository, with Go 1.27.3 and Python 3.14.7. *Prototype*: the change of
[section 8](#8-execution-sequence), built in that copy and run. *Review*: run by the independent reviewer of this
page (Opus) and not again here. *New*: a name that this deliverable creates.

**The prototype** is outside the repository and may be gone when this is built. This page is complete without it:
it holds the whole change of the product files and the whole text of the two new tests. Where a file of the
prototype and this page differ, this page holds.

## 0. Capability

### Why we need this

Review pass 2 of pull request #899 found that the Python reader reads the positional `shell` of
`subprocess.Popen` one value early. The fault is older than that pull request: contract 20 moved the position
faithfully into the row. Two programs show what a user gets today (*run*):

```python
subprocess.Popen(cmd, -1, None, None, None, None, None, True)          # close_fds=True, no shell
subprocess.run(cmd, -1, None, None, None, None, None, True, True)      # shell=True
```

The report says that the first call runs a shell, and no gap warns the reader. It says that the second call runs
no shell, and calls `cmd` an executable. The first can become a shell injection that is not there. The second hides
one that is.

### What changes

| Today | After this change |
| --- | --- |
| The row `subprocess.Popen` has `ShellAt: 7`. Python has `close_fds` there | `ShellAt: 8`, where Python has `shell` |
| The rows `subprocess.run`, `call`, `check_call` and `check_output` have no positions, so the reader reads their `executable` and `shell` only by keyword | The four rows have `ExecutableAt: 2` and `ShellAt: 8`. The functions hand their positional values to `Popen` unchanged |
| A second positional value of one of the four makes the gap "unexpected positional process arguments" | The value is read as what Python makes of it. The branch that made the gap is deleted, because no row reaches it |
| `run(['x', '-c', 'ls'], -1, cmd)` gives no record | One record: `cmd` is the program that runs |
| A comment between the arguments of a process call counts as a value. In `Popen` a comment line can be read as the program or as the shell option. In every process call a comment before the command gives no record | A comment is no value, in any of the 28 process calls |
| A value after a starred value is read at the place where it stands in the text | The options are read up to the first starred value and no further. A request value after it stays in the record as `argument:*`, a value of unknown place. The blocker for the spread stays |
| `**options` counts as a positional value, so it can be read as the program or as the shell option | In the five functions it stands at no position. A request value in it is kept as `argument:*`, under the same blocker |
| A call that begins with a starred value gives no record | A record, open, when a request value reaches it |
| Nothing compares a position of a row with Python | A test asks the installed Python and fails when `ExecutableAt` or `ShellAt` of a row of `subprocess` differs |

### What it gives up, said plainly

- **No sample shows the gain.** No Python file of the eight samples gives one of the five functions more than one
  positional value (*run*). The equal mode of the comparison passes with no difference. The repair is for code that
  the samples do not have.
- **The rows stay `unverified`.** The new test compares two fields of seven rows. A row is checked when all that it
  says about Python is compared ([D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row)).
- **A literal `None` at the place of `executable` is still recorded as an operand.** `Popen` does this today, and
  the four functions now do it too. It is listed for track 2 ([D-11](#d-11--found-and-not-repaired-here)).
- **A call that Python refuses is still read.** `check_output` with five or more positional values raises
  `TypeError`. The reader reads such a call as `Popen` would bind it, so it can report a shell for a call that
  never starts a process ([D-5](#d-5--the-records-that-move) counts these apart).
- **A shell option that is a literal other than `True` or `False` is left open,** not decided: `1`, `0`, `None`,
  `'yes'`. That is the reader's rule for the keyword too, and it is not changed here.
- **A record can move toward Protected.** Where a needless blocker goes, a guard that the shared rule accepts
  can now decide the record, as it does today for the same call without the extra value.
- **The names of two forms of the existing shape test no longer say what they hold.** `options-shell` and
  `options-shell-dynamic` give a value as the eighth, which is `close_fds`. The test file is not edited. The new test
  has the forms with true names.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.** Then
  [agent execution](../../../standards/agent-execution.md).
- [Bug fixes](../../../standards/bug-fixes.md), [protect existing tests](../../../standards/testing.md#protect-existing-tests-during-a-repair)
  and [the test change alert](../../../standards/pr-process.md#test-change-alert). This change edits one existing
  expectation on purpose.
- The plan: [the approach](implementation-plan.md#the-approach-centralize-first-tighten-second),
  [the ordered list](implementation-plan.md#the-ordered-list) with T2-10,
  [the contracts and their slices](implementation-plan.md#the-contracts-and-their-slices) and
  [what a change needs from contract 09](implementation-plan.md#what-a-change-needs-from-contract-09).
- Contract 20: [the shape test](20-python-command-calls.md#d-2--the-test-that-is-green-on-the-base-first),
  [the rows](20-python-command-calls.md#d-4--the-rows), [how the reader asks](20-python-command-calls.md#d-5--how-the-reader-asks)
  and [the two commands of the comparison](20-python-command-calls.md#d-8--the-proof-that-nothing-moved).
- Standards: [scan design](../../../standards/scan-design.md#one-rule-for-every-language),
  [tracing](../../../standards/tracing.md), [code structure](../../../standards/code-structure.md),
  [pull request process](../../../standards/pr-process.md) and [sizes](../../../standards/pr-slices.md). Look the final
  file list up in `.zazz/standards/index.yaml`.
- Code (*code*):

| What | Where |
| --- | --- |
| The rows and the two fields | `PythonCommandCall` and `PythonCommandCalls` in `scan/internal/analysispacks/declared_facts_python.go` |
| The one place that reads the two fields | `(*pythonFlow).commandCall` in `scan/internal/langpy/command.go`, the block under `spec.ShellAt > 0` |
| The existing pin | `TestPythonCommandCallShapes` in `scan/internal/langpy/command_call_shapes_test.go`, and `scan/internal/langpy/testdata/command-call-shapes.golden.txt` |
| Test helpers that the new test uses | `pythonFixture` in `routes_test.go` and `commandRoutes` in `command_test.go`, both in `scan/internal/langpy` |
| The two proofs on fixtures and samples | `TestArchitectureBaseline` and `TestCompareApplications` in `scan/cli` |

## 2. Invariants

1. **A position of a row is the place at which the value reaches `Popen`.** `ExecutableAt` and `ShellAt` of every
   row of `subprocess` equal what the installed Python gives, counted from 0 at the command. For `check_output`
   the place of `shell` cannot be reached by a call that runs.
2. **A call that gives its options by keyword keeps its record.** So does a call with one positional value.
3. **The reading does not depend on the spelling of a value or of the call.** A value at a position is read by its
   position, whatever expression it is, under any binding of the function. A comment is no value. A value after a
   starred value has no known position: it is not read as an option, and a request value there is not dropped. The
   same holds for `**options` of the five functions.
4. **Only the golden file of the shape test changes among existing expectations,** in the 87 lines of
   [D-6](#d-6--the-golden-file-changes-on-purpose). Its test file is not edited. No other existing test, fixture or
   golden file changes.
5. **No name comes into a reader.** `TestReaderNames` stays green and is not edited.
6. **No status, confidence, question or text of the shared rule changes.** The reader gives the same typed facts
   from the right value.

## 3. Scope

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 25 | `scan-declared-facts-25-popen-positions` | `stage` | 8, and 1 fixture | [Start gates](#start-gates) | Criteria 1, 5, 6 and 9 of [section 6](#6-acceptance-criteria) |

| File | State | Why |
| --- | --- | --- |
| `scan/internal/analysispacks/declared_facts_python.go` | Modified | Five rows and one comment ([D-3](#d-3--the-rows)) |
| `scan/internal/langpy/command.go` | Modified | In `commandCall`: comments dropped, the options read up to the first starred value, request values of unknown place kept, one dead branch deleted ([D-4](#d-4--the-reader)) |
| `scan/internal/langpy/command_positions_test.go` | New | `TestPythonSubprocessPositions` and `TestPythonCommandCallCommentsAreNoValues` ([D-7](#d-7--the-new-cases)) |
| `scan/internal/analysispacks/declared_facts_python_test.go` | New | `TestPythonSubprocessPositionsMatchPython` ([D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row)) |
| `scan/internal/langpy/testdata/command-call-shapes.golden.txt` | Modified, a fixture, made by its test | 87 of 1,316 lines ([D-6](#d-6--the-golden-file-changes-on-purpose)) |
| This page, `index.md`, `implementation-plan.md`, the root `.zazz/specifications/index.md` | Modified | The change log, the state, and what [section 10](#10-open-questions) asks of the plan |

**Strict scope.** Product code changes in two files, by the diff of [D-3](#d-3--the-rows) and
[D-4](#d-4--the-reader) and nothing else. Nothing under `scan/internal/analysis`, `judge`, `report`, `pipeline`,
`parse`, `langjs`, `langphp` or `langjava` changes. `declared_facts.go` does not change, so this slice and 22 touch no
common file. `pyArgs` in `modules.go` does not change: its other callers are not part of this repair.

**Out of scope.** Each stays as it is today.

- Every row that is no row of the five functions, and every other field of the five rows.
- A status field on a row, a field for versions, a generated page.
- The positional `cwd` and `env`, at 9 and 10. They stay behind the gap for values after `shell`.
- The text of that gap. It names `Popen`, whose options these are for all five functions.
- What [D-11](#d-11--found-and-not-repaired-here) lists.
- Any edit of `command_call_shapes_test.go`, and any standard or page under `docs/`.

### Start gates

The lead settles these under the owner's delegation ([the decisions that were given](#the-decisions-that-were-given)).

1. The first slice is merged to `stage`, and this contract passed its review.
2. The base is as this page read it: `git diff --quiet 7640881a8 -- scan/internal/langpy scan/internal/analysispacks`
   on the base. If it differs, make the golden file's hash of the base
   ([D-6](#d-6--the-golden-file-changes-on-purpose)) the first check, and report a difference before any edit.
3. The lead names the folder `<SAMPLES>` with the eight samples, as for
   [contract 20](20-python-command-calls.md#start-gates).
4. `python3` is installed where the tests run. Without it the test of
   [D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row) is skipped, and criterion 3 is not met.

### The decisions that were given

| Decision | By whom, and when |
| --- | --- |
| The fault is repaired in this initiative, with no GitHub issue | The owner, 2026-12-28: "lets just fix here and add to the implementation plan and not create a new issue" ([the plan's answers](implementation-plan.md#answered)) |
| All five functions are repaired, not `Popen` alone | The owner, 2026-12-29: "I agree - fix the whole family". It is one fault with one cause |
| The golden file is changed in this pull request, with the test change alert and every changed line listed. **The owner's approval of that edit is pending** | The lead, decision D-02 of the lead's log, under the owner's delegation of judgement of 2026-12-29. The owner approved the repair of the whole family in words, not the edit of the expectation. The owner confirms or refuses in the review of the pull request ([OQ-1](#10-open-questions)) |
| A comment is dropped from the positional values in `commandCall`, for every process call | The lead, decision D-06 of the lead's log, on review finding C25-01. Open for the owner in the review of the pull request |
| The options are not read after the first starred value, and a request value of unknown place stays in the record | The lead, decision D-06, on review finding C25-05, and the lead's ruling on finding P1-Spec-1 of the pull request. Open for the owner in the review of the pull request |

## 4. Decisions

### D-1 · The fault and its cause

**Without the words of a language:** a process call takes an option by position, and the reader reads the option
from another position, or reads it only by name. So the reader says that a shell runs where none does, and misses
one that does.

**The cause** (*code*). `commandCall` reads `positional[spec.ExecutableAt]` and `positional[spec.ShellAt]` when
`spec.ShellAt > 0`, and puts a gap at `positional[spec.ShellAt+1]`. One row sets the fields:
`"subprocess.Popen": {…, ExecutableAt: 2, ShellAt: 7, …}`. The four other rows of the contract
`PythonSubprocessID` set neither, and fall into the branch that makes the gap "unexpected positional process
arguments" for a second positional value.

**A second cause, found by the review** (*code*, *run*). `commandCall` takes its positional values from `pyArgs`,
which returns every named child of the argument list that is no keyword argument. The grammar makes a comment a
named child. So a comment counts as a value: `Popen(cmd,  # the command` followed by eight values has `shell` at
place 9 for the reader. With the right position and this fault, the four functions would start to read comment
lines as options. A third: a value after a starred value is read at its place in the text, although the starred
value can hold any number of values.

**The reproduction** (*run*). Save a program as `app/app.py`:

```python
import subprocess
from flask import Flask, request

app = Flask(__name__)

@app.get('/a')
def a():
    cmd = request.args['cmd']
    subprocess.Popen(cmd, -1, None, None, None, None, None, True)
    return 'ok'
```

```bash
go build -o "$SCRATCH/scan" ./scan/cmd/scan
"$SCRATCH/scan" --analyze --json app
```

The record of the call has `api_shell_mode` `enabled`, `cmd` as `shell_command` and no gap. Python runs no shell
here. The control `subprocess.Popen(cmd, shell=True)` gives the same record, rightly. The table of
[D-5](#d-5--the-records-that-move) has every other program, as a call that replaces the one above.

**Where the checkpoints of the bug standard are kept.** There is no issue, so the checkpoints of
[bug fixes](../../../standards/bug-fixes.md#issue-checkpoints) go into the run log and the pull request body: the
base and the plan at the start, each failed attempt, and before Ready the tests and the comparison of
[D-10](#d-10--the-other-readers).

### D-2 · What Python does

Read with `inspect.signature` on Python 3.14.7 (*run*):

```text
Popen.__init__(self, args, bufsize=-1, executable=None, stdin=None, stdout=None, stderr=None, preexec_fn=None,
               close_fds=True, shell=False, cwd=None, env=None, universal_newlines=None, startupinfo=None,
               creationflags=0, restore_signals=True, start_new_session=False, pass_fds=(), *, user=None, …)
run(*popenargs, input=None, capture_output=False, timeout=None, check=False, **kwargs)
call(*popenargs, timeout=None, **kwargs)
check_call(*popenargs, **kwargs)
check_output(*popenargs, timeout=None, **kwargs)
```

| Function | `executable` | `close_fds` | `shell` | Positional values at most | How it was shown (*run*) |
| --- | ---: | ---: | ---: | ---: | --- |
| `Popen` | 2 | 7 | 8 | 17 | The signature. An eighteenth value raises `TypeError` |
| `run`, `call`, `check_call` | 2 | 7 | 8 | 17 | With `Popen` replaced by a recorder, nine values reach it unchanged, at their own positions |
| `check_output` | 2 | cannot be given | cannot be given | 4 | The same. It adds `stdout` by keyword, so a fifth positional value raises `TypeError: got multiple values for argument 'stdout'`. With four it runs |

Positions count from 0 at the command. Three runs confirm the meaning (*run*):
`run("echo hi", -1, None, None, None, None, None, True, True)` prints `hi`; the same call without the last value
raises `FileNotFoundError: 'echo hi'`; and `run(["x", "-c", "echo viaexe"], -1, "/bin/sh")` prints `viaexe`.

The order of the parameters up to `shell` is the same in Python 3.9.6, 3.10, 3.12, 3.14.7, 3.14.11 and 3.15.2,
and `check_output` raises `TypeError` from five values in 3.9.6, 3.14.7 and 3.15.2 (*review*). The test of [D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row) runs it on
whatever Python is installed.

### D-3 · The rows

The whole change of `declared_facts_python.go` and of `command.go` (*prototype*):

```diff
--- a/scan/internal/analysispacks/declared_facts_python.go
+++ b/scan/internal/analysispacks/declared_facts_python.go
@@ -35,8 +35,10 @@ type PythonCommandCall struct {
 	// argv, env) and its like leave it false although they take an environment too.
 	EnvLast bool
 	// ExecutableAt and ShellAt are the positions at which the call also takes its options
-	// "executable" and "shell" without a keyword. A row sets both or neither: the reader asks
-	// ShellAt whether there are any. Without them the call takes the options only by keyword.
+	// "executable" and "shell" without a keyword, counted from 0 at the command. A row sets
+	// both or neither: the reader asks ShellAt whether there are any. Without them the call
+	// takes the options only by keyword. subprocess.run, call, check_call and check_output
+	// hand their positional arguments to Popen unchanged, so their positions are Popen's.
 	ExecutableAt, ShellAt int
 	// Summarized: a helper function that makes this call can be summarized (nativeCall).
 	Summarized bool
@@ -46,11 +48,11 @@ type PythonCommandCall struct {
 var PythonCommandCalls = declare(lang.Python, TagCommand, map[string]PythonCommandCall{
 	"os.system":               {Contract: PythonOSContract, Shell: true, Param: "command", Summarized: true},
 	"os.popen":                {Contract: PythonOSContract, Shell: true, Param: "cmd", Summarized: true},
-	"subprocess.run":          {Contract: PythonSubprocessID, Param: "args", Summarized: true},
-	"subprocess.Popen":        {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 7, Summarized: true},
-	"subprocess.call":         {Contract: PythonSubprocessID, Param: "args", Summarized: true},
-	"subprocess.check_call":   {Contract: PythonSubprocessID, Param: "args", Summarized: true},
-	"subprocess.check_output": {Contract: PythonSubprocessID, Param: "args", Summarized: true},
+	"subprocess.run":          {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
+	"subprocess.Popen":        {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
+	"subprocess.call":         {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
+	"subprocess.check_call":   {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
+	"subprocess.check_output": {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
 
 	"subprocess.getoutput":            {Contract: PythonProcessContract, Shell: true, Param: "cmd", Summarized: true},
 	"subprocess.getstatusoutput":      {Contract: PythonProcessContract, Shell: true, Param: "cmd", Summarized: true},
--- a/scan/internal/langpy/command.go
+++ b/scan/internal/langpy/command.go
@@ -3,6 +3,7 @@ package langpy
 import (
 	"fmt"
 	"path/filepath"
+	"slices"
 	"strings"
 
 	sitter "github.com/tree-sitter/go-tree-sitter"
@@ -239,7 +240,8 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 	if spec.Shell {
 		b.facts.APIShellMode, b.facts.EffectiveShellMode = "enabled", "enabled"
 	}
-	positional := pyArgs(call)
+	// A comment between the arguments is a named child of the argument list, and no value.
+	positional := slices.DeleteFunc(pyArgs(call), func(n *sitter.Node) bool { return n.Kind() == "comment" })
 	for i := uint(0); call.ChildByFieldName("arguments") != nil && i < call.ChildByFieldName("arguments").NamedChildCount(); i++ {
 		c := call.ChildByFieldName("arguments").NamedChild(i)
 		if c.Kind() == "list_splat" || c.Kind() == "dictionary_splat" || c.Kind() == "parenthesized_expression" && strings.HasPrefix(pyText(m, c), "*") {
@@ -252,24 +254,34 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 	} else {
 		first = pyKeywordIn(m, call, spec.Param)
 	}
-	if first == nil || first.Kind() == "list_splat" {
+	if first == nil {
 		return pythonValue{}, true
 	}
+	star := slices.IndexFunc(positional, func(n *sitter.Node) bool { return n.Kind() == "list_splat" })
 	shellNode := pyKeywordIn(m, call, "shell")
 	executableNode := pyKeywordIn(m, call, "executable")
+	var unplaced []*sitter.Node
 	if spec.ShellAt > 0 {
-		// Popen accepts bufsize, executable, ..., shell positionally.
-		if len(positional) > spec.ExecutableAt && executableNode == nil {
-			executableNode = positional[spec.ExecutableAt]
+		// The call accepts bufsize, executable, ..., shell positionally. Where a value after a
+		// starred one stands is not known, and **options after the command stand at no position.
+		end := star + 1
+		if end == 0 {
+			end = len(positional)
+			for end > 1 && positional[end-1].Kind() == "dictionary_splat" {
+				end--
+			}
+		}
+		placed := positional[:end]
+		unplaced = positional[end:]
+		if len(placed) > spec.ExecutableAt && executableNode == nil {
+			executableNode = placed[spec.ExecutableAt]
 		}
-		if len(positional) > spec.ShellAt && shellNode == nil {
-			shellNode = positional[spec.ShellAt]
+		if len(placed) > spec.ShellAt && shellNode == nil {
+			shellNode = placed[spec.ShellAt]
 		}
-		if len(positional) > spec.ShellAt+1 {
-			b.gap("command_options_unresolved", "positional Popen options beyond shell are not modeled", positional[spec.ShellAt+1])
+		if len(placed) > spec.ShellAt+1 {
+			b.gap("command_options_unresolved", "positional Popen options beyond shell are not modeled", placed[spec.ShellAt+1])
 		}
-	} else if !spec.Shell && len(positional) > 1 && spec.Contract == analysispacks.PythonSubprocessID {
-		b.gap("command_options_unresolved", "unexpected positional process arguments", positional[1])
 	}
 	b.context = append(b.context, m.evidence("execution_configuration", call))
 	if !spec.Shell {
@@ -303,6 +315,8 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 	items := programArguments(spec, positional)
 	listed := items == nil
 	switch {
+	case first.Kind() == "list_splat": // it can hold the command and any value after it
+		b.facts.ArgvShape = "unknown"
 	case len(items) > 0 || first.Kind() == "list" || first.Kind() == "tuple":
 		b.facts.ArgvShape = "literal_list"
 		for i := uint(0); listed && i < first.NamedChildCount(); i++ {
@@ -361,6 +375,20 @@ func (f *pythonFlow) commandCall(call, fn *sitter.Node) (pythonValue, bool) {
 		}
 		b.operand(slot, first, f.quiet(first))
 	}
+	// A request value without a known place can be the command, the program or the shell option.
+	// The record keeps it and says no more of it: the gap for the spread leaves the call open.
+	// A starred value that holds the only request value of the call is kept in the same way.
+	loose := func(nodes []*sitter.Node) {
+		for _, n := range nodes {
+			if v := f.quiet(n); len(v.deps) > 0 {
+				b.operand(analysis.CommandSlotArgvUnknown, n, v)
+			}
+		}
+	}
+	loose(unplaced)
+	if !b.request && star >= 0 {
+		loose(positional[star:])
+	}
 	if !b.request {
 		return pythonValue{}, true
 	}
```

- **Five rows, one value each.** `Popen` gets `ShellAt: 8`. The four others get `ExecutableAt: 2, ShellAt: 8`. No
  field and no row is added.
- **The gap for a value after `shell` follows by itself,** because the reader puts it at `ShellAt+1`: from the tenth
  value on.
- **`check_output` gets `ShellAt: 8` although no running program reaches it.** A row sets both fields or neither,
  and the reader asks `ShellAt` whether a row has positions. A third value, `executable`, can be reached and must be
  read. A call with nine values raises `TypeError` in Python before any process starts, so what the reader says of
  it harms nobody. A field for "at most four values" would be a rule for code that does not run.

### D-4 · The reader

Six things change in `commandCall` of `command.go`. They are in the diff of [D-3](#d-3--the-rows).

- **A comment is dropped from the positional values.** `pyArgs(call)` is filtered once, where `commandCall` takes
  it: a node of the kind `comment` is no value. This is needed for a position to be read rightly at all. **It
  holds for every one of the 28 process calls, not only for the five,** because every row is read from the same
  list: the command, the program, the mode, each argument and the environment are found by counting too.
  [D-5](#d-5--the-records-that-move) lists what moves by it. `pyArgs` itself is not changed: it has 38 callers in
  the reader (*code*), and what a comment does at each of them was not looked at
  ([D-11](#d-11--found-and-not-repaired-here)).
- **The options are read up to the first starred value and no further.** A starred value holds any number of
  values, so the place of a value after it is not known. The starred value itself stands at a known place and is
  still read there. The blocker `command_spread_unresolved` is made as before, so such a call stays open.
- **A request value of unknown place is kept and not interpreted.** It becomes an operand in the slot `argument:*`,
  which the readers already use for an argument vector that they cannot follow. The record does not say that it is
  the program, or that it turns a shell on or off. Without this a call such as
  `Popen(['viewer', 'page'], *[-1], A)`, which starts the program `A`, would lose its record. A starred value is
  kept in the same way when no other operand holds a request value. That is so in every process call, because the
  base kept some of these records only by counting a comment.
- **`**options` stands at no position** in the five functions. A request value in it is kept as `argument:*` too:
  the dictionary can hold `executable` or `shell`. In the other process calls `**options` is read as before.
- **A call that begins with a starred value is read.** Before, it gave no record. Its command is not known, so its
  shape is `unknown`.
- **The branch `else if !spec.Shell && len(positional) > 1 && spec.Contract == analysispacks.PythonSubprocessID` is
  deleted.** The five rows with that contract are the five rows that now have `ShellAt > 0`, so no row reaches the
  branch (*code*). A row field cannot say this: it is code that nothing runs, and it is removed
  ([anti-slop rules](../../../standards/code-structure.md#4-anti-slop-rules)). With it the gap text "unexpected
  positional process arguments" leaves the scanner. No test, fixture or page but the golden file of the shape test
  holds that text (*run*: searched in the whole tree).
- **Why no row field can say the first two.** A row says where a function takes a value. What counts as a value in
  the text of a call is a fact of the syntax, the same for every row, and belongs to the reader.
- **Nothing else changes.** The reader already reads both positions from the row, takes a keyword before a
  position, reads a value that is neither `True` nor `False` as an open shell option, and puts the gap after
  `ShellAt`. The gap text `positional Popen options beyond shell are not modeled` stays: it is saved output, and the
  options of all five functions are `Popen`'s.

### D-5 · The records that move

36 forms were scanned for each of the five functions on the base and with the whole change (*run*, *prototype*). `Q`
is the function. `A`, `B` and `C` are three different request values. `N5` stands for
`None, None, None, None, None`. Forms 22 to 36 came from the review.

**How a record is written here.**

- **exe `A`, open:** no shell. `A` is `executable`. The gap and blocker `command_argv_unresolved`, because `A` is
  no literal. It is the record of `Q(A)`.
- **shell `A`:** the shell is `enabled`. `A` is `shell_command`. No gap. It is the record of `Q(A, shell=True)`.
- **+beyond:** the gap and blocker `command_options_unresolved`, "positional Popen options beyond shell are not modeled".
- **+unexpected:** the gap and blocker `command_options_unresolved`, "unexpected positional process arguments".
- **+dynamic:** the shell is `unknown`, the value is the operand `shell_option`, and the gap and blocker
  `command_options_unresolved`, "dynamic shell option".
- **+spread:** the gap and blocker `command_spread_unresolved`.
- **override `C`:** `C` is the operand `executable_override`.
- **loose `C`:** `C` is an operand in the slot `argument:*`, at no known place.

The four functions `run`, `call`, `check_call` and `check_output` give the same record for every form, on the base
and after. After the change all five give the same record. **For `check_output` the column "Runs in
`check_output`" says whether Python runs the call at all:** from five positional values on it raises `TypeError`
before any process starts, and the record then describes a call that does not run.

| # | Call | Python, for `Popen`, `run`, `call`, `check_call` | Runs in `check_output` | `Popen` today | The four today | All five after |
| ---: | --- | --- | --- | --- | --- | --- |
| 1 | `Q(A)` | No shell | Yes | exe `A`, open | exe `A`, open | Unchanged |
| 2 | `Q(A, shell=True)` | A shell | Yes | shell `A` | shell `A` | Unchanged |
| 3 | `Q(A, B)` | `B` is `bufsize` | Yes | exe `A`, open | exe `A`, open +unexpected | exe `A`, open |
| 4 | `Q(A, -1, N5, True)` | `close_fds`, no shell | No | **shell `A`** | exe `A`, open +unexpected | exe `A`, open |
| 5 | `Q(A, -1, N5, B)` | `close_fds` is `B`, no shell | No | **exe `A`, open +dynamic from `B`** | exe `A`, open +unexpected | exe `A`, open |
| 6 | `Q(A, -1, N5, True, True)` | A shell | No | shell `A` +beyond | **exe `A`, open +unexpected** | shell `A` |
| 7 | `Q(A, -1, N5, False, True)` | A shell | No | **exe `A`, open +beyond** | **exe `A`, open +unexpected** | shell `A` |
| 8 | `Q(A, -1, N5, True, False)` | No shell | No | **shell `A` +beyond** | exe `A`, open +unexpected | exe `A`, open |
| 9 | `Q(A, -1, N5, True, B)` | A shell if `B` is true | No | **shell `A` +beyond** | **exe `A`, open +unexpected** | exe `A`, open +dynamic from `B` |
| 10 | `Q(['ls', A], -1, N5, True)` | Runs `ls`, no shell | No | **shell `'ls'`, `A` is `argument:1`** | exe `'ls'`, `A` is `argument:1` +unexpected | exe `'ls'`, `A` is `argument:1` |
| 11 | `Q(['ls', A], -1, N5, True, True)` | A shell runs `ls` | No | shell `'ls'`, `A` is `argument:1` +beyond | **exe `'ls'`, `A` is `argument:1` +unexpected** | shell `'ls'`, `A` is `argument:1` |
| 12 | `Q('ls ' + A, -1, N5, True, True)` | A shell | No | shell from the text +beyond | **exe from the text, open +unexpected** | shell from the text |
| 13 | `Q(['x', '-c', 'ls'], -1, A)` | Starts the program `A` | Yes | override `A`, exe `'x'` | **no record** | override `A`, exe `'x'` |
| 14 | `Q([A, B], -1, C)` | Starts the program `C` | Yes | override `C`, exe `A`, `B` is `argument:1` | **exe `A`, `B` is `argument:1` +unexpected; `C` is not read** | As `Popen` today |
| 15 | `Q(A, -1, C, None, None, None, None, True, True)` | A shell, started by `C` | No | override `C`, shell `A` +beyond | **exe `A`, open +unexpected** | override `C`, shell `A` |
| 16 | `Q(A, -1, N5, True, True, C)` | A shell, `cwd` is `C` | No | shell `A` +beyond | **exe `A`, open +unexpected** | shell `A` +beyond |
| 17 | `Q(A, -1, N5, True, True, executable=C)` | A shell, started by `C` | No | override `C`, shell `A` +beyond | **override `C`, exe `A`, open +unexpected** | override `C`, shell `A` |
| 18 | `Q(A, -1, N5, True, shell=True)` | A shell | No | shell `A` | shell `A` +unexpected | shell `A` |
| 19 | `Q(A, -1, N5, True, False, shell=True)` | `TypeError`: `shell` twice | No | shell `A` +beyond | shell `A` +unexpected | shell `A` |
| 20 | `Q(A, -1, N5, True, True, None, None, None, None, 0, True, False, (), B)` | `TypeError`: 18 values | No | shell `A` +beyond | **exe `A`, open +unexpected** | shell `A` +beyond |
| 21 | `Q(A, -1, None, None, None)` | No shell | No | exe `A`, open | exe `A`, open +unexpected | exe `A`, open |
| 22 | `Q(A, -1, N5, True, 1)` | A shell: `1` is true | No | shell `A` +beyond, right by the wrong value | **exe `A`, open +unexpected** | exe `A`, open +dynamic from `1` |
| 23 | `Q(A, -1, N5, True, 0)` | No shell | No | **shell `A` +beyond** | exe `A`, open +unexpected | exe `A`, open +dynamic from `0` |
| 24 | `Q('ls', -1, N5, True, B)` | A shell if `B` is true | No | **no record** | **no record** | exe `'ls'` +dynamic from `B` |
| 25 | `Q('ls', -1, N5, B)` | `close_fds` is `B`, no shell | No | **exe `'ls'` +dynamic from `B`** | no record | no record |
| 26 | `Q(['sh', '-c', A], -1, N5, True, False)` | Runs `sh -c A`, no shell option | No | **shell `'sh'`, `A` is `argument:2` +beyond** | The interpreter `sh -c`, `A` is `shell_command` +unexpected | The interpreter `sh -c`, `A` is `shell_command` |
| 27 | `Q('ls -l', -1, C)` | Starts the program `C` | Yes | override `C`, exe `'ls -l'` | **no record** | override `C`, exe `'ls -l'` |
| 28 | `Q(A,  # one` ⏎ `cwd='/tmp',  # two` ⏎ `)` | No shell | Yes | **override from the comment `# two`**, exe `A`, open | exe `A`, open +unexpected | exe `A`, open |
| 29 | `Q(['ls', A],  # 1` ⏎ seven comment lines ⏎ `cwd='/tmp')` | Runs `ls`, no shell | Yes | **override from `# 2`, +dynamic from `# 7`, +beyond** | exe `'ls'`, `A` is `argument:1` +unexpected | exe `'ls'`, `A` is `argument:1` |
| 30 | `Q(A,  # command` ⏎ `-1, N5, False, True)` | A shell | No | **exe `A`, open, override `-1`, +dynamic from `None`, +beyond** | **exe `A`, open +unexpected** | shell `A` |
| 31 | `Q(` ⏎ `# one` ⏎ `A, shell=True)` | A shell | Yes | **no record** | **no record** | shell `A` |
| 32 | `Q(A, *[-1, None], None, None, None, None, True, True)` | A shell | No | shell `A` +spread, right by counting the starred value as one | exe `A`, open +unexpected +spread | exe `A`, open +spread |
| 33 | `Q(A, *[], -1, N5, True)` | `close_fds`, no shell | No | **exe `A`, open, override `-1`, +dynamic from `None`, +beyond +spread** | exe `A`, open +unexpected +spread | exe `A`, open +spread |
| 34 | `Q(['ls'], -1, *request.args.getlist('o'))` | Starts the first value of the list as the program | If the list is short | override from the starred value, exe `'ls'` +spread | **no record** | As `Popen` today |
| 35 | `helper(A)`, where `def helper(c): Q(c, -1, N5, False, True)` | A shell | No | **exe, open +beyond** | **exe, open +unexpected** | shell from `c` |
| 36 | `Q(A, -1, N5, True, True, **{})` | A shell | No | shell `A` +beyond +spread | **exe `A`, open +unexpected +spread** | shell `A` +spread |

A cell in bold says something of the call that Python does not do, or misses the call. Where three or more values
are given, the literal `None` at the place of `executable` is also an operand `executable_override` without a
dependency, on the base for `Popen` and after for all five
([D-11](#d-11--found-and-not-repaired-here)). The table leaves it out.

**157 of the 180 records differ:** 25 of `Popen` and 33 of each of the four. Unchanged are forms 1 and 2 for all,
form 25 for the four, and forms 3, 13, 14, 16, 18, 20, 21, 27 and 34 for `Popen`.

| Direction | `Popen` | `run`, `call`, `check_call`, each | `check_output`, in a call that runs | `check_output`, in a call that raises `TypeError` |
| --- | ---: | ---: | ---: | ---: |
| A shell that was missed is now seen | 3: forms 7, 30, 35 | 11: forms 6, 7, 11, 12, 15, 16, 17, 20, 30, 35, 36 | 0 | 11 |
| A call is no longer read as a shell, or as an open shell option, where Python has none | 6: forms 4, 5, 8, 10, 29, 33 | 0 | 0 | 0 |
| The shell text is now the right value | 1: form 26 | 0 | 0 | 0 |
| A shell option that is neither `True` nor `False` is now read from the right value, and left open | 3: forms 9, 22, 23 | 3: forms 9, 22, 23 | 0 | 3 |
| A shell that was read by miscounting is now left open under the blocker for the spread | 1: form 32 | 0 | 0 | 0 |
| A record appears | 2: forms 24, 31 | 5: forms 13, 24, 27, 31, 34 | 4: forms 13, 27, 31, 34 | 1: form 24 |
| A record goes: it reported an open shell option where Python has `close_fds` | 1: form 25 | 0 | 0 | 0 |
| A program given by position is now seen | 0 | 1: form 14 | 1 | 0 |
| The reading was right, and a needless blocker or a stray operand goes | 8: forms 6, 11, 12, 15, 17, 19, 28, 36 | 13: forms 3, 4, 5, 8, 10, 18, 19, 21, 26, 28, 29, 32, 33 | 3: forms 3, 28, 29 | 10 |
| **All** | **25** | **33** | **8** | **25** |

- **One of the 36 forms loses its record, and it was wrong.** Form 25 for `Popen`: the only request value stood at `close_fds`, and the
  base called it a shell option. After the change no request value reaches an operand, so there is no record. No
  record of a real process operand is lost.
- **For `check_output`, 25 of the 33 moves are in calls that Python refuses.** In 11 of them the reader now reports
  a shell although no process starts. That is harmless and it is not true of the program, and it is said here and
  in [D-11](#d-11--found-and-not-repaired-here).
- **Forms 22 and 23: a literal that is no `True` or `False` is left open.** For `Popen` form 22 was a reported
  shell, right by the wrong value, and is now an open option with two blockers. That is a step back for this one
  form, and the honest reading under the reader's rule for the option.
- **Forms 16 and 20 keep the blocker +beyond on purpose.** A value after `shell` is `cwd` or a later option, which the
  reader takes only by keyword. Form 36 keeps the one for the spread.
- **Form 32 is not decided.** After a starred value the reader does not know where `True` stands. The blocker for
  the spread keeps the record open.
- **Forms 19 and 20 do not run in any of the five.** They show that the reader stays within the row and reports
  what it left open.

**A move can open Protected** (*run*, with the stub of a decision model that the tests of the judge use; no network).
Where the reading was right and a needless blocker goes, a record that was held at "needs evidence" can now be
decided, in either direction. With the guard `if a not in ('x', 'y'): return`:

| Call | Base | After | Why |
| --- | --- | --- | --- |
| `run(['/bin/ls', a])`, the control | Protected | Protected | No blocker |
| `run(['/bin/ls', a], 0)` | Needs evidence, 1 blocker | Protected | The blocker for the second value goes. The call is the control with a buffer size |
| `run(['/bin/ls', a], -1, N5, True)` | Needs evidence, 1 blocker | Protected | The same |
| `run(['/bin/ls', a],  # x` ⏎ `check=True)` | Needs evidence, 1 blocker | Protected | The comment was counted as a second value |
| `run(['/bin/ls', a], -1, N5, True, True)` | Needs evidence, no shell seen | Protected, shell seen | The guard holds the value to two constants, with or without a shell |
| `Popen(['/bin/ls', a], -1, N5, True)` | Protected, on a shell that does not run | Protected, no shell | The status is the same. Its facts are now right |
| `Popen(['/bin/ls', a], *[-1, None], None, None, None, None, True, True)` | Needs evidence | Needs evidence | The blocker for the spread stays |

The reason is the same in each: the status follows the facts and the blockers of the record, and the shared rule
did not change. A record without such a guard moves the other way, toward a finding, when its shell is seen.

**What the dropped comment moves in the other process calls** (*run*). `A` and `B` are request values.

| Call | Today | After |
| --- | --- | --- |
| `os.system(` ⏎ `# c` ⏎ `A)` | **No record** | shell `A`: a record appears |
| `os.popen(` ⏎ `# c` ⏎ `A, 'r')` | **No record** | shell `A`: a record appears |
| `subprocess.getoutput(` ⏎ `# c` ⏎ `A)` | **No record** | shell `A`: a record appears |
| `pty.spawn(` ⏎ `# c` ⏎ `[A])` | **No record** | exe `A`: a record appears |
| `os.execl(A,  # c` ⏎ `'x', B)` | exe `A`; **`'x'`, the name, is `argument:1`**, `B` is `argument:2` | exe `A`, `B` is `argument:1` |
| `os.execv(A,  # c` ⏎ `['x', B])` | exe `A`; **the comment is `argument:1`; `B` is not read** | exe `A`, `B` is `argument:1` |
| `os.execle(A, 'x', B,  # c` ⏎ `{})` | exe `A`, `B` is `argument:1`; **the comment is `argument:2`** | exe `A`, `B` is `argument:1` |
| `os.spawnl(os.P_WAIT,  # c` ⏎ `A, 'x', B)` | **The comment is the executable**; `'x'` is `argument:1`, `B` is `argument:2` | exe `A`, `B` is `argument:1` |
| `asyncio.create_subprocess_exec(A,  # c` ⏎ `B)` | exe `A`; **the comment is `argument:1`**, `B` is `argument:2` | exe `A`, `B` is `argument:1` |

**A record can also go when a comment is no value any more** (*run*). In each case the base counted the comment, so
the value of another parameter stood at the place of an operand. The same call without the comment gives no
record, on the base and after.

| Call, with a request value only at `A` | Today | After | Why it is right |
| --- | --- | --- | --- |
| `os.execle('ls', 'ls', 'x', {'P': A}  # c` ⏎ `)`, and `execlpe`, `spawnle`, `spawnlpe` | `argument:2` is the environment | No record | The environment is no argument |
| `os.execl('ls',  # c` ⏎ `A, 'x')`, and every `execl*` and `spawnl*` | `A` is `argument:1` | No record | `A` is the name that the program is told, not what starts and not an argument |
| `os.spawnl(  # c` ⏎ `A, 'ls', 'ls', 'x')`, and every `spawn*` | `A` is the program | No record | `A` is the mode, a number |
| `Popen('ls',  # c` ⏎ `A)` | override `A` | No record | `A` is `bufsize` |
| `Popen('ls', -1, None, None, None, None,  # c` ⏎ `A)` | +dynamic from `A` | No record | `A` is `preexec_fn`, a function. With more comments `stdin` stood at the same place |

**Starred values and `**options`** (*run*). Each form is the same for all five functions after the change.

| Call | `Popen` today | The four today | All five after |
| --- | --- | --- | --- |
| `Q(['ls'], *[-1], A)` | override `A` +spread | **No record** | exe `'ls'`, loose `A` +spread |
| `Q('ls', *[-1], A, shell=True)` | override `A`, shell `'ls'` +spread | **No record** | shell `'ls'`, loose `A` +spread |
| `Q(['ls', B], *[-1], A)` | override `A`, exe `'ls'`, `B` is `argument:1` +spread | exe `'ls'`, `B` is `argument:1` +unexpected +spread | exe `'ls'`, `B` is `argument:1`, loose `A` +spread |
| `Q(['ls'], *[], -1, A)` | **No record** | **No record** | exe `'ls'`, loose `A` +spread |
| `Q(['ls'], *[-1, A])` | **No record** | **No record** | exe `'ls'`, loose `*[-1, A]` +spread |
| `Q('ls', -1, N5, *request.args.getlist('o'))` | +dynamic from the starred value +spread | **No record** | exe `'ls'`, loose starred value +spread |
| `Q(*[A], shell=True)` | **No record** | **No record** | The shell is `enabled`, loose `*[A]` +spread |
| `Q(['cat'], -1, **{'input': A})` | **override `**{…}`** +spread | No record | exe `'cat'`, loose `**{…}` +spread |
| `Q('ls', -1, N5, True, **{'cwd': A})` | No record | No record | exe `'ls'`, loose `**{…}` +spread |
| `Q(['ls', B], -1, **{'cwd': '/tmp'})` | **override `**{…}`**, exe `'ls'`, `B` is `argument:1` +spread | exe `'ls'`, `B` is `argument:1` +unexpected +spread | exe `'ls'`, `B` is `argument:1` +spread |

The records for `input` and `cwd` say only that a request value reaches the call at a place that was not read. The
reader does not read the keys of the dictionary.

**Which records go, in all** (*run*). The builder scanned the 304 calls of the first review pass, and 80,338 made
calls: one request value at each place of each of the 28 process calls, with a comment, a starred value or both at
every place. Of the 304 no record goes. Of the 80,338, 1,606 go. Every one is a form of the table above or form 25,
and in none does the request value stand in or after a starred value. No record goes of a call from which Python
can run a command that the request value chooses.

So the existing fault that a comment before the command gives no record is repaired by this change, for every
process call: four records appear in the table above, and form 31 for the five. A comment after the only
positional value, as in `os.system(A  # c` ⏎ `)`, moved nothing and moves nothing.

### D-6 · The golden file changes on purpose

`TestPythonCommandCallShapes` pins what the reader did when contract 20 was built, and says so
([what it gives up](20-python-command-calls.md#what-it-gives-up-said-plainly)): "where today's reading of a call is
odd, it stays odd". This change repairs one of the odd readings, so the pin of it must change.

**Exactly 87 of the 1,316 lines change** (*prototype*). The number of lines and the 296 lines `no record` stay.
The dropped comments and the limit at a starred value change no line of it: the file was made once with the rows
and the deleted branch alone and once with the whole change, and both have the hash below. The shape test has no
comment between arguments, and its two starred forms give no further value.

| | Base | After |
| --- | --- | --- |
| SHA-256 | `40d5bb468883cbd9f8aa11709c1e40f3d736beb66aad2882e4d3c8de03dfc3ca` | `164b0e3f6f6b6074e2fcef8cbddce4a19877c25979cff478dc2bbc634997ad38` |

**The 3 lines of `subprocess.Popen`,** lines 173 to 175:

| Line | Form | Call | Before | After |
| ---: | --- | --- | --- | --- |
| 173 | `options-shell` | `Q(A, 0, N5, True)` | shell `A` | exe `A`, open |
| 174 | `options-shell-dynamic` | `Q(A, 0, C, None, None, None, None, B)` | override `C`, exe `A`, open +dynamic from `B` | override `C`, exe `A`, open |
| 175 | `options-beyond` | `Q(A, 0, N5, True, D)` | shell `A` +beyond | exe `A`, open +dynamic from `D` |

**The 84 lines of the four functions,** 21 for each, the same 21 forms. After the change each of these lines
equals the line of `subprocess.Popen` for the same form, but for the name.

| Function | Lines |
| --- | --- |
| `subprocess.run` | 97 to 100, 105 to 112, 125 to 129, 133, 136, 138, 139 |
| `subprocess.call` | 191 to 194, 199 to 206, 219 to 223, 227, 230, 232, 233 |
| `subprocess.check_call` | 238 to 241, 246 to 253, 266 to 270, 274, 277, 279, 280 |
| `subprocess.check_output` | 285 to 288, 293 to 300, 313 to 317, 321, 324, 326, 327 |

| What changes in the line | Forms | For each function |
| --- | --- | ---: |
| Only the gap and blocker +unexpected go | `two`, `first-list`, `first-tuple`, `first-empty-list`, `first-list-of-one`, `options-keyword-wins`, `spread` | 7 |
| The gap goes, and the third value is the operand `executable_override` | `three`, `four`, `five`, `first-list-last`, `mode-list`, `mode-tuple`, `mode-list-last`, `options-executable`, `options-shell`, `options-shell-dynamic`, `interpreter-mode`, `imported-name`, `module-alias` | 13 |
| The same, and the ninth value `D` is an open shell option | `options-beyond` | 1 |

**How the file is made.** Once, with the test's own flag, after the rows and the reader are changed:

```bash
go test ./scan/internal/langpy -run 'TestPythonCommandCallShapes$' -count=1          # fails: 87 lines
go test ./scan/internal/langpy -run 'TestPythonCommandCallShapes$' -count=1 -update
go test ./scan/internal/langpy -run 'TestPythonCommandCallShapes$' -count=1          # ok
shasum -a 256 scan/internal/langpy/testdata/command-call-shapes.golden.txt
```

The first run must name exactly the 87 lines above. If it names another line, stop: do not make the file.

**The test change alert.** The first line of the pull request body is
`🚨 Existing tests changed — additional review required`. Below it stand: the test and its file; the two tables of
this section with the 87 line numbers; why (this section's first paragraph); the evidence of
[D-2](#d-2--what-python-does); the risk, which is that a wrong new reading is pinned, and what covers it, which is
[D-7](#d-7--the-new-cases) with expectations written by hand and [D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row);
and the words "**The owner's approval of this edit is pending.** The lead went on under the owner's delegation
(decision D-02). The owner approved the repair of the whole family, not the edit of the expectation."

**Where this departs from the standard, plainly.** [Testing](../../../standards/testing.md#protect-existing-tests-during-a-repair)
asks for a separate draft that proposes the edit, and for the owner's approval before the edit is made. Here the
edit is made in the pull request of the repair, before that approval, on the lead's decision. The lead's reasons:
the expectation belongs to this initiative's own test of 2026-12-28, which pinned the reader's output and not what
is right; and changing that output is the purpose of the repair, so a draft of the edit alone would show the
same 87 lines. The pull request is not merged before the owner has answered [OQ-1](#10-open-questions).

### D-7 · The new cases

`TestPythonSubprocessPositions` (*new*) is the regression test. Its expectations are written by hand, from what
Python does, and not made from the reader's output. It has 32 cases, each under 3 bindings of each of the 5
functions: 480 subtests. `TestPythonCommandCallCommentsAreNoValues` (*new*) has 8 cases for process calls of the
other layouts. On the base 475 of the 488 fail and 13 pass (*run*). Twelve are four cases of `Popen` that the base
reads rightly: the program as third value, the shell by keyword, a starred value last, and a value after the shell,
which the base gets right by counting wrongly twice. The last is a comment before a starred value in `os.execl`,
whose record the base kept. With the change all 488 pass.

| Cases | What they hold |
| --- | --- |
| 11, of the first draft | The eighth value is `close_fds`; the ninth is `shell`, as `True`, `False` and an expression; the third is the program; a value after `shell`; a keyword beside the values |
| 4, of review finding C25-01 | The reviewer's three programs: a comment after the command, eight comment lines before a keyword, a comment between the values. And a comment before the command |
| 2, of review finding C25-05 | The reviewer's two programs: values after a starred value that holds two values, and after one that holds none |
| 15, of review finding P1-Spec-1 and P1-Spec-2 of the pull request | A starred value first, in the middle and last, with request values before, in and after it. `**options` at the place of the program and of the shell, after the shell, and without a request value |
| 8, in the second test | Two with a starred value after the comment. A comment in `os.system`, `pty.spawn`, `os.execv`, `os.spawnl`, `os.execle` and `asyncio.create_subprocess_exec` |

**For `check_output`** the cases with five or more values describe a call that raises `TypeError` in Python. They
are kept for it, because they pin how the reader reads the row. The comment of the test says so.

**Other names and other shapes than the programs of this page.** The request values are a local name, a form
field, a cookie, a joined text, a formatted text and a comparison. The calls are `subprocess.Q`, `sp.Q` after
`import subprocess as sp`, and `start` after `from subprocess import Q as start`. The other values are `-1`, `0`,
`4096`, `PIPE`.

This is the whole of `scan/internal/langpy/command_positions_test.go`:

```go
package langpy

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// subprocessPositionCases give a call of the subprocess family that takes "executable" or
// "shell" by position. Q is the call as the route binds it. The request values have other
// names in each case, so that the reading cannot rest on one spelling.
var subprocessPositionCases = []struct {
	name, body string
	shell      string            // the shell mode of the record
	slots      map[string]string // the text of an argument, and the slot that it goes to
	blockers   string
}{
	{"the eighth value is close_fds, not a shell",
		"job = request.args['job']\n    Q(job, -1, None, None, None, None, None, True)",
		"disabled", map[string]string{"job": "executable"}, "command_argv_unresolved"},
	{"a request value as close_fds is no shell option",
		"Q(request.form['tool'], 4096, None, None, None, None, None, request.form['keep'])",
		"disabled", map[string]string{"request.form['tool']": "executable"}, "command_argv_unresolved"},
	{"the ninth value is the shell",
		"line = 'du -sh ' + request.args.get('folder')\n    Q(line, 0, None, None, None, None, None, False, True)",
		"enabled", map[string]string{"line": "shell_command"}, ""},
	{"a formatted text with a shell by position",
		"Q(f\"grep {request.args['needle']} notes.txt\", -1, None, PIPE, PIPE, PIPE, None, True, True)",
		"enabled", map[string]string{"f\"grep {request.args['needle']} notes.txt\"": "shell_command"}, ""},
	{"a list with a shell by position",
		"Q(['tar', request.values['archive']], -1, None, None, None, None, None, True, True)",
		"enabled", map[string]string{"'tar'": "shell_command", "request.values['archive']": "argument:1"}, ""},
	{"a list with a false shell by position",
		"Q(['tar', request.values['archive']], -1, None, None, None, None, None, True, False)",
		"disabled", map[string]string{"'tar'": "executable", "request.values['archive']": "argument:1"}, ""},
	{"a shell that is no literal",
		"Q(request.args['what'], -1, None, None, None, None, None, True, request.args['how'] == 'sh')",
		"unknown", map[string]string{"request.args['what']": "executable", "request.args['how'] == 'sh'": "shell_option"}, "command_argv_unresolved,command_options_unresolved"},
	{"the third value is the program",
		"Q(['viewer', '--plain', 'page'], 0, request.cookies['viewer'])",
		"disabled", map[string]string{"request.cookies['viewer']": "executable_override", "'viewer'": "executable", "'--plain'": "argument:1", "'page'": "argument:2"}, ""},
	{"a value after the shell is left open",
		"Q(request.args['task'], -1, None, None, None, None, None, True, True, request.args['where'])",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, "command_options_unresolved"},
	{"a keyword beside the values by position",
		"Q(request.args['task'], -1, None, None, None, None, None, True, True, executable=request.args['shell'])",
		"enabled", map[string]string{"request.args['task']": "shell_command", "request.args['shell']": "executable_override"}, ""},
	{"the shell by keyword after close_fds by position",
		"Q(request.args['task'], -1, None, None, None, None, None, False, shell=True)",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, ""},
	{"a comment after the command is no value",
		"Q(\n        request.args['task'],  # the command\n        cwd='/srv',  # where it runs\n    )",
		"disabled", map[string]string{"request.args['task']": "executable"}, "command_argv_unresolved"},
	{"eight comments do not reach the shell",
		"Q(\n        ['du', request.args['dir']],  # 1\n        # 2\n        # 3\n        # 4\n        # 5\n        # 6\n        # 7\n        # 8\n        cwd='/srv',\n    )",
		"disabled", map[string]string{"'du'": "executable", "request.args['dir']": "argument:1"}, ""},
	{"a comment between the values does not move the shell",
		"Q(\n        request.args['task'],  # the command\n        -1, None, None, None, None, None, False, True)",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, ""},
	{"a comment before the command",
		"Q(\n        # the command\n        request.args['task'], shell=True)",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, ""},
	{"a value after a starred value has no known position",
		"Q(request.args['task'], *[-1, None], None, None, None, None, True, True)",
		"disabled", map[string]string{"request.args['task']": "executable"}, "command_argv_unresolved,command_spread_unresolved"},
	{"the program after a starred value stays, at no known place",
		"Q(['viewer', 'page'], *[-1], request.args['tool'])",
		"disabled", map[string]string{"'viewer'": "executable", "'page'": "argument:1", "request.args['tool']": "argument:*"}, "command_spread_unresolved"},
	{"request values before and after a starred value",
		"Q(['viewer', request.args['page']], *[-1], request.args['tool'])",
		"disabled", map[string]string{"'viewer'": "executable", "request.args['page']": "argument:1", "request.args['tool']": "argument:*"}, "command_spread_unresolved"},
	{"a starred value in the middle",
		"Q('viewer', 0, *[], request.form['tool'], PIPE, PIPE)",
		"disabled", map[string]string{"'viewer'": "executable", "*[]": "executable_override", "request.form['tool']": "argument:*"}, "command_spread_unresolved"},
	{"a value after a starred value beside a shell by keyword",
		"Q('ls', *[-1], request.args['tool'], shell=True)",
		"enabled", map[string]string{"'ls'": "shell_command", "request.args['tool']": "argument:*"}, "command_spread_unresolved"},
	{"two values after a starred value, one where the shell could be",
		"Q('ls', *[0, None], None, None, None, request.args['a'], True, request.args['b'])",
		"disabled", map[string]string{"'ls'": "executable", "request.args['a']": "argument:*", "request.args['b']": "argument:*"}, "command_spread_unresolved"},
	{"a starred value in the list and a value after a starred argument",
		"Q(['tar', *request.args.getlist('f')], *[-1], request.args['tool'])",
		"disabled", map[string]string{"'tar'": "executable", "*request.args.getlist('f')": "argument:*", "request.args['tool']": "argument:*"}, "command_spread_unresolved,python_call_unresolved"},
	{"a starred value last",
		"Q(request.args['task'], 0, None, *[PIPE])",
		"disabled", map[string]string{"request.args['task']": "executable"}, "command_argv_unresolved,command_spread_unresolved"},
	{"a starred request value that can reach the shell",
		"Q('ls', -1, None, None, None, None, None, *request.args.getlist('o'))",
		"disabled", map[string]string{"'ls'": "executable", "*request.args.getlist('o')": "argument:*"}, "command_spread_unresolved,python_call_unresolved"},
	{"a starred value first",
		"Q(*['viewer', 0], request.args['tool'])",
		"disabled", map[string]string{"request.args['tool']": "argument:*"}, "command_spread_unresolved"},
	{"a starred request value first",
		"Q(*[request.args['line']], shell=True)",
		"enabled", map[string]string{"*[request.args['line']]": "argument:*"}, "command_spread_unresolved"},
	{"a starred request value that can reach the program",
		"Q(['viewer'], *[-1, request.args['tool']])",
		"disabled", map[string]string{"'viewer'": "executable", "*[-1, request.args['tool']]": "argument:*"}, "command_spread_unresolved"},
	{"options from a dictionary are no program",
		"Q(['cat'], -1, **{'input': request.args['text']})",
		"disabled", map[string]string{"'cat'": "executable", "**{'input': request.args['text']}": "argument:*"}, "command_spread_unresolved"},
	{"constant options from a dictionary are no operand",
		"Q(['du', request.args['dir']], -1, **{'cwd': '/srv'})",
		"disabled", map[string]string{"'du'": "executable", "request.args['dir']": "argument:1"}, "command_spread_unresolved"},
	{"options from a dictionary at the place of the shell",
		"Q('ls', -1, None, None, None, None, None, True, **{'cwd': request.args['dir']})",
		"disabled", map[string]string{"'ls'": "executable", "**{'cwd': request.args['dir']}": "argument:*"}, "command_spread_unresolved"},
	{"options from a dictionary after the shell",
		"Q(request.args['task'], -1, None, None, None, None, None, True, True, **{'cwd': '/srv'})",
		"enabled", map[string]string{"request.args['task']": "shell_command"}, "command_spread_unresolved"},
	{"nine values after an empty starred value",
		"Q(request.args['task'], *[], -1, None, None, None, None, None, True)",
		"disabled", map[string]string{"request.args['task']": "executable"}, "command_argv_unresolved,command_spread_unresolved"},
}

// TestPythonSubprocessPositions shows that Popen, run, call, check_call and check_output
// take "executable" as the third and "shell" as the ninth value, under three bindings of
// the call. Python gives close_fds as the eighth. A comment is no value. A request value after
// a starred one, or in a dictionary of options, has no known position and stays in the record
// as argument:*. check_output raises TypeError in Python from the fifth
// value on: for it the cases with more say how the reader reads a call that does not run.
func TestPythonSubprocessPositions(t *testing.T) {
	bindings := []struct{ name, imports, call string }{
		{"qualified", "import subprocess\nfrom subprocess import PIPE\n", "subprocess.%s"},
		{"module alias", "import subprocess as sp\nfrom subprocess import PIPE\n", "sp.%s"},
		{"imported name", "from subprocess import PIPE, %s as start\n", "start"},
	}
	for _, function := range strings.Fields("Popen run call check_call check_output") {
		for _, binding := range bindings {
			src := strings.ReplaceAll(binding.imports, "%s", function) + "from flask import Flask, request\napp = Flask(__name__)\n"
			for i, c := range subprocessPositionCases {
				src += fmt.Sprintf("@app.post('/c%d')\ndef c%d():\n    %s\n    return ''\n", i, i, strings.ReplaceAll(c.body, "Q", strings.ReplaceAll(binding.call, "%s", function)))
			}
			r, err := Analyze(pythonFixture(t, map[string]string{"app.py": src}), "")
			if err != nil {
				t.Fatal(err)
			}
			routes := commandRoutes(r)
			for i, c := range subprocessPositionCases {
				t.Run(function+"/"+binding.name+"/"+c.name, func(t *testing.T) {
					uses := routes[fmt.Sprintf("/c%d", i)]
					if len(uses) != 1 {
						t.Fatalf("%d command records, want 1", len(uses))
					}
					u := uses[0]
					if u.Command.APIShellMode != c.shell || u.Command.EffectiveShellMode != c.shell {
						t.Errorf("shell mode %s and %s, want %s", u.Command.APIShellMode, u.Command.EffectiveShellMode, c.shell)
					}
					got := map[string]string{}
					for _, o := range u.Command.Operands {
						for _, at := range o.Context {
							got[u.Context[at].Text] = o.Slot
						}
					}
					for text, slot := range c.slots {
						if got[text] != slot {
							t.Errorf("%s is %q, want %q; operands: %v", text, got[text], slot, got)
						}
					}
					for text, slot := range got {
						if _, listed := c.slots[text]; !listed && text != "None" {
							t.Errorf("%s is %q, want no operand", text, slot)
						}
					}
					var blockers []string
					if u.Completeness != nil {
						for _, g := range u.Completeness.Blockers {
							blockers = append(blockers, g.Kind)
						}
					}
					slices.Sort(blockers)
					if s := strings.Join(slices.Compact(blockers), ","); s != c.blockers {
						t.Errorf("blockers %q, want %q", s, c.blockers)
					}
				})
			}
		}
	}
}

// TestPythonCommandCallCommentsAreNoValues shows for process calls of other layouts that a
// comment between the arguments is not read as an argument, the program or the command.
func TestPythonCommandCallCommentsAreNoValues(t *testing.T) {
	cases := []struct {
		name, call string
		slots      map[string]string
	}{
		{"before a shell command", "os.system(\n        # the command\n        request.args['job'])", map[string]string{"request.args['job']": "shell_command"}},
		{"before a list", "pty.spawn(\n        # the program\n        [request.args['tool']])", map[string]string{"request.args['tool']": "executable"}},
		{"after the program of a list layout", "os.execv(request.args['tool'],  # the program\n        ['tool', request.args['file']])", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
		{"after the mode", "os.spawnl(os.P_WAIT,  # the mode\n        request.args['tool'], 'tool', request.args['file'])", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
		{"before the environment", "os.execle(request.args['tool'], 'tool', request.args['file'],  # the last argument\n        {})", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
		{"before a starred name and arguments", "os.execl('/bin/ls',  # the program\n        *['ls', request.args['file']])", map[string]string{"'/bin/ls'": "executable", "*['ls', request.args['file']]": "argument:*"}},
		{"before a starred program", "asyncio.create_subprocess_exec(\n        # the program\n        *[request.args['tool']])", map[string]string{"*[request.args['tool']]": "argument:*"}},
		{"between a program and its arguments", "asyncio.create_subprocess_exec(request.args['tool'],  # the program\n        request.args['file'])", map[string]string{"request.args['tool']": "executable", "request.args['file']": "argument:1"}},
	}
	src := "import asyncio, os, pty\nfrom flask import Flask, request\napp = Flask(__name__)\n"
	for i, c := range cases {
		src += fmt.Sprintf("@app.post('/c%d')\ndef c%d():\n    %s\n    return ''\n", i, i, c.call)
	}
	r, err := Analyze(pythonFixture(t, map[string]string{"app.py": src}), "")
	if err != nil {
		t.Fatal(err)
	}
	routes := commandRoutes(r)
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			uses := routes[fmt.Sprintf("/c%d", i)]
			if len(uses) != 1 {
				t.Fatalf("%d command records, want 1", len(uses))
			}
			got := map[string]string{}
			for _, o := range uses[0].Command.Operands {
				for _, at := range o.Context {
					got[uses[0].Context[at].Text] = o.Slot
				}
			}
			if !maps.Equal(got, c.slots) {
				t.Errorf("operands %v, want %v", got, c.slots)
			}
		})
	}
}
```

### D-8 · The comparison with Python and the status of a row

**The recommendation, built into this contract:** this change adds the first comparison of a row with the language,
and it does **not** add the status field.

**What is added.** `TestPythonSubprocessPositionsMatchPython` (*new*) takes every row whose name starts with
`subprocess.`, seven today, and asks the installed `python3` where the function takes `executable` and `shell` by
position. `Popen` is asked for its signature. Every other function is called with as many values as `Popen` takes
while `Popen` is replaced by a recorder, so no process starts. On the base the test fails for five rows (*run*):

```text
subprocess.Popen: the row has executable at 2 and shell at 7, Python 3.14.7 has them at 2 and 8
subprocess.call: the row has executable at 0 and shell at 0, Python 3.14.7 has them at 2 and 8
```

and the same for `check_call`, `check_output` and `run`. `getoutput` and `getstatusoutput` take one positional
value, and their rows rightly have none. With the change the test passes.

**Why it is here.** This fault lived because a number in a table was never compared with Python. A second number
written by hand, 8, deserves no more trust than the 7 did. The test is one file, needs no download and no network,
and fails with the name of the row and both numbers.

**Why the status field does not come with it.**

- **A status is of a row, and this test compares two fields.** `Param`, `Args` and `Shell` of the same rows say
  more about Python, and the test does not look at them. Calling the rows `checked` would say more than was done.
- **The plan gives the field to the first checked row,** "with a line that names the check"
  ([the row and the table](implementation-plan.md#the-row-and-the-table)), and
  [contract 20](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup) gives it to slice 23. The owner agreed
  to that order ([the three questions of contract 20](implementation-plan.md#answered)). The field changes
  `declared_facts.go`, which this slice leaves alone and 22 edits.
- **Nothing would read it.** A command row cannot credit, so no rule asks whether it is checked.

So every row is `unverified` after this change, as before. What the plan can take from here is the pattern: a test
beside the rows file that asks the real language and names the row.

**How it fails, and its limits.**

- **Without a `python3` that runs, the test is skipped, and the skip says why:** that `python3` is not installed,
  or the error and the error output of the interpreter (*run*, with a `python3` that exits with an error).
- **A skip shows only with `-v`.** Without the flag a skipped test and a passed test print the same `ok`. So
  criterion 3 asks for the `-v` output with the version line.
- **In the workflow of the repository the test is not seen to run.** Its jobs use `ubuntu-latest`, whose `python3`
  one job already calls, and they run `go test` without `-v` (*code*: `.github/workflows/ci.yml`; not run). The
  builder's `-v` run is the evidence.
- **It says what the installed Python does,** not what the Python of a scanned project does. A row has no version.
- **For `check_output` it reports 2 and 8,** the positions at which values reach `Popen`. That a fifth value raises
  `TypeError` there is stated in [D-2](#d-2--what-python-does) and in the comment of the test, and not tested.

This is the whole of `scan/internal/analysispacks/declared_facts_python_test.go`:

```go
package analysispacks

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// subprocessPositions asks Python where each function of subprocess that is named takes
// "executable" and "shell" by position, counted from 0 at the command, with 0 for an option
// that cannot be given so. Popen is asked for its signature. Every other function is called
// with as many values as Popen takes while Popen is replaced by a recorder, so no process
// starts: the values that reach Popen at their own positions are Popen's. check_output hands
// its values on as the others do and adds stdout by keyword, so the real Popen raises
// TypeError from its fifth value on: its "shell" position is where the value would stand.
const subprocessPositions = `
import inspect, json, subprocess, sys
real = subprocess.Popen
names = [p.name for p in inspect.signature(real.__init__).parameters.values() if p.kind == p.POSITIONAL_OR_KEYWORD][1:]
class Reached(Exception):
    pass
def recorder(*values, **options):
    raise Reached(values)
subprocess.Popen = recorder
marks = tuple(range(len(names)))
calls = {}
for name in sys.argv[1:]:
    got = marks
    if name != "Popen":
        try:
            getattr(subprocess, name)(*marks)
            got = ()
        except Reached as reached:
            got = reached.args[0]
        except TypeError:
            got = ()
    calls[name] = {o: names.index(o) if got[:names.index(o) + 1] == marks[:names.index(o) + 1] else 0 for o in ("executable", "shell")}
print(json.dumps({"version": sys.version.split()[0], "calls": calls}))
`

// TestPythonSubprocessPositionsMatchPython compares ExecutableAt and ShellAt of every row
// of the module subprocess with the Python that is installed. It checks these two fields
// and no other, so it makes no row checked. Without a python3 that runs it is skipped, and
// the skip says why: run it with -v to see that it was not skipped.
func TestPythonSubprocessPositionsMatchPython(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not installed")
	}
	var functions []string
	for _, name := range PythonCommandCalls.Names() {
		if function, ok := strings.CutPrefix(name, "subprocess."); ok {
			functions = append(functions, function)
		}
	}
	command := exec.Command(python, append([]string{"-I", "-c", subprocessPositions}, functions...)...)
	var problem strings.Builder
	command.Stderr = &problem
	raw, err := command.Output()
	if err != nil {
		t.Skipf("%s did not run: %v\n%s", python, err, problem.String())
	}
	var answer struct {
		Version string
		Calls   map[string]map[string]int
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		t.Fatal(err)
	}
	t.Logf("Python %s, %d functions", answer.Version, len(functions))
	for _, function := range functions {
		row, _ := PythonCommandCalls.Get("subprocess." + function)
		if at := answer.Calls[function]; row.ExecutableAt != at["executable"] || row.ShellAt != at["shell"] {
			t.Errorf("subprocess.%s: the row has executable at %d and shell at %d, Python %s has them at %d and %d", function, row.ExecutableAt, row.ShellAt, answer.Version, at["executable"], at["shell"])
		}
	}
}
```

`TestDeclaredFactsCount` does not change: no table and no row is added.

### D-9 · The samples and the judged scan

By [the rule for a change of track 2](implementation-plan.md#what-a-change-needs-from-contract-09): the affected
samples are scanned offline at the commit below the change and at its head, and compared by
`TestCompareApplications`. A judged scan is made only where a request changes.

**The result** (*run*, *prototype*), for all eight samples and so for the three with Python, ThreatByte,
vuln-django-play-plus and vulnapp-python: 3,429 lines written on the base, and at the head
`0 lines gone and 0 lines new, with 0 reports that have another digest`. It was run a second time with the whole
change of this page, on `origin/stage`, with the same result.

**Why.** The three samples call the five functions at 16 places, and every call gives one positional value and its
options by keyword (*run*: searched). Forms 1 and 2 of [D-5](#d-5--the-records-that-move) do not move. No process
call of a sample has a comment that moves a record: the comparison is equal.

**So no judged scan is made, and no paid request is spent.** No record of a sample moves, so no request changes.
The classes of a moved record of contract 09 have nothing to class. The pass rule, part A, holds trivially: nothing
is lost. No verdict for a language group is stated.

**If a record of a sample did move toward Protected** by a blocker that goes
([D-5](#d-5--the-records-that-move)), its request would change, and the rule asks for one judged scan of that
sample. The equal mode is the check that this is not so.

The two commands are those of [contract 20](20-python-command-calls.md#d-8--the-proof-that-nothing-moved), with the
base written at the commit below the change. The builder runs them again and does not open the two files of lines.

### D-10 · The other readers

[Bug fixes](../../../standards/bug-fixes.md#compare-tracing-defects-across-readers) asks for the same operation in
every reader. The operation is: a process call takes the option that turns a shell on, or the program to run, as a
positional value.

| Reader | Does the operation exist? | Read for this page (*code*, not run) |
| --- | --- | --- |
| Python | Yes: the five functions | This contract |
| JavaScript and TypeScript | Not by position. `child_process` takes `shell` as a key of an options object | `nodeShellOption` in `scan/internal/langjs/command_node.go` reads `props["shell"]` of the object, wherever the object stands |
| PHP | No. The process functions take command text and have no shell option | `phpCommandOps` in `scan/internal/langphp/command.go`: every listed operation passes its text to a shell |
| Java | No. `ProcessBuilder` and `Runtime.exec` have no shell option | `scan/internal/langjava/command.go` |

The builder confirms each line in the pull request with the revision and one named test or command for each
reader, as the standard asks, and says "not applicable" with this reason where the operation does not exist. If
the builder finds the operation in another reader, it is a halt condition, not a second repair here.

**Can a shared rule use the same fact?** It does already. The readers give `APIShellMode`, `EffectiveShellMode`
and the operand slots of `analysis.CommandFacts`, and the shared rule reads those. This change corrects which value
the Python reader puts into them. Which position holds an option is a fact of one function of one language, and
belongs in its row.

### D-11 · Found and not repaired here

Each is for [the ordered list of track 2](implementation-plan.md#the-ordered-list). None is touched by this change.

| # | What | How it is known |
| ---: | --- | --- |
| 1 | **A literal `None` as `executable` is recorded as an operand `executable_override`.** `executable=None` means "no other program" | *Run*: `Popen(A, -1, None)` gives `executable_override<-None` |
| 2 | **The two arms of the `if` on `executableNode` in `commandCall` are the same statement,** so the test of the literal decides nothing | *Code* |
| 3 | **`Param` of `os.execl` and `os.execle` is `"path"`. Python's parameter is `file`** | *Run*: `inspect.signature`. The effect is small: with only a keyword the call has no arguments and Python raises |
| 4 | **`os.execv` takes its parameters only by position,** so its `Param` can never apply | *Run*: the signature is `(path, argv, /)` |
| 5 | **Positional `cwd` and `env`, at 9 and 10, are not read.** By keyword a request value there makes the gap `command_configuration_request_controlled`. By position the call gets the broader gap for values after `shell` | *Code*, and form 16 |
| 6 | **`check_output` with five or more positional values is read as if it ran** | [D-2](#d-2--what-python-does), and the last column of the directions in [D-5](#d-5--the-records-that-move) |
| 7 | **`os.execve`, `os.execvpe`, `os.spawnve` and `os.spawnvpe` take an environment after the list, and the reader takes nothing after the list** | Stated by the comment of `EnvLast` in the rows file. Not run here |
| 8 | **A shell option that is `0`, `None`, `1` or another literal than `True` and `False` is read as unknown,** by keyword and by position. Python decides it by truth | *Run*: forms 22 and 23 |
| 9 | **`**options` counts as a positional value in the 23 other process calls,** and as the command of the five functions when the command is given as `args=`: `run(args=['ls', A], **{})` gives no record | *Run* by the builder. Repaired for the options of the five functions |
| 10 | **The 38 other uses of `pyArgs` in the Python reader count a comment as a value** where they count at all. None was looked at here. Issue [#848](https://github.com/zazzcode/zazzles/issues/848) has the fault, with programs for file, SQL and process calls. This change repairs its process calls only | *Code*, and the issue |
| 11 | **Two form names of the shape test, `options-shell` and `options-shell-dynamic`, say `shell` for the eighth value** | [What it gives up](#what-it-gives-up-said-plainly) |
| 12 | **A comment before the command hides a process call in PHP too.** `system($_GET["b"])` gives a record and `system(/* c */ $_GET["b"])` gives none. The first argument of `mysqli::query` does the same. JavaScript and Java read the command rightly. #848 asks to check every reader | *Run* by the builder, offline |
| 13 | **A starred request value is not named when another operand holds a request value:** `run(A, *request.args.getlist('o'))`. The record stands and is open, but does not list the starred value. Listing it changes lines of the golden file beyond the 87 | *Run* by the builder |

**They are written into the plan by this change:** step 6 of [section 8](#8-execution-sequence) and criterion 15.

### Language-specific conditionals

**There is none in shared code, and none is added.** The change of `scan/internal/analysispacks` is data of five
rows of the Python table and one comment. `declared_facts.go` is not touched. The deleted branch and the changed
comment and the two changes of what counts as a value are in `scan/internal/langpy`, the package of the language. The new test in `analysispacks` selects rows by
the prefix `subprocess.`: it is a test of rows of one language, beside their rows file, and changes no result of a
scan.

For the shared rule, hold the typed facts constant: a record with the shell mode `enabled` and a request value as
`shell_command` gets the same status, reason and advice as before, whatever reader made it. This change alters
which facts the Python reader gives for a call, not what any rule does with a fact.

### The five questions

1. **Which pattern is this?** A call takes an option by position. The reader must read the option from the
   position that the called code gives it, and a function that hands its values on has the positions of the
   function that it hands them to.
2. **Which rule finds it, and which three cases show that?** The row holds the position, and the reader reads the
   value there, whatever expression it is. It counts values only: a comment is none, and after a starred value the
   count is not known. The three cases: a value at the place before the option is not the
   option (form 4); the option at its place is read (form 7); a function that hands its values on reads them as the
   function behind it (form 6 for `run`, and form 13, where a record appears).
3. **Does it hold in every supported language?** The rule does. Among the supported languages the operation exists
   only in Python ([D-10](#d-10--the-other-readers)). `analysispacks` owns the rows, `langpy` reads them. No new
   reading is added: the reader already reads a position from the row.
4. **What is the simplest version, and what would be lost?** `ShellAt: 8` on one row. Lost: the four functions
   that most code calls instead of `Popen` would still miss a positional shell, and form 13 would stay without a
   record. The owner chose the whole family. One step simpler than the note on the fault was taken: the gap text is
   not reworded, so no saved text changes but those of the moved records. The comments could not be left out: with
   them the four functions would read comment lines as options.
5. **How does it fail, and does somebody see it?** A wrong position fails
   `TestPythonSubprocessPositionsMatchPython` with the row and both numbers, and fails the hand-written cases of
   `TestPythonSubprocessPositions`. A reading that changes beyond the 87 lines fails the shape test at step 3 of
   [section 8](#8-execution-sequence), before the golden file is made. A sample that moves fails the equal mode. A
   skipped comparison with Python shows in the `-v` output that the pull request must carry.

## 5. Agent implementation rules

- Work only in the assigned checkout and branch. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- Follow [section 8](#8-execution-sequence) in order.
- No paid model call, no judged scan, no download.
- Scan only the folder `<SAMPLES>` that the lead named. Do not open the files of lines that
  `TestCompareApplications` writes.
- Put scratch files and the two files of lines outside the repository.
- A subagent gets an explicit model, and its description starts with the model in brackets. The report lists each
  one with its model. No Fable subagent.
- Record phases, deviations and evidence in the run log.
- This is one implementation attempt of [three](../../../standards/bug-fixes.md#count-attempts-separately-from-reviews).

**Halt and tell the lead when**

- the golden file on the base has another hash than [D-6](#d-6--the-golden-file-changes-on-purpose) gives;
- a new test does not fail on the base as [D-7](#d-7--the-new-cases) and
  [D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row) say, or does not pass after the change;
- the shape test, after the change and before `-update`, names a line that is not one of the 87, or fewer lines;
- any other existing test, fixture or golden file fails or would have to change. Never edit one to make it pass;
- the equal mode of `TestCompareApplications` reports a difference. Then a sample has a positional form after all:
  report the number of differing lines for each sample, and the lead decides on a judged scan;
- `TestArchitectureBaseline` or `TestReaderNames` fails;
- the installed Python gives other positions than [D-2](#d-2--what-python-does);
- another reader turns out to have the operation of [D-10](#d-10--the-other-readers);
- the diff of a product file differs from [D-3](#d-3--the-rows), or a file outside [section 3](#3-scope) is needed.

## 6. Acceptance criteria

1. **The product change is the diff of [D-3](#d-3--the-rows),** and no other line of a file that is no test changes.
   *Check:* `git diff --numstat <base> HEAD -- scan ':!*_test.go' ':!scan/internal/langpy/testdata'` shows two
   files: `9 7` for the rows file and `39 11` for `command.go`.
2. **The new cases fail on the base and pass at the head.**
   *Check:* `go test ./scan/internal/langpy -run 'TestPythonSubprocessPositions$|TestPythonCommandCallCommentsAreNoValues$' -count=1 -v`.
   With the two product files as on the base: 475 subtests fail and 13 pass. At the head: 488 pass.
3. **The positions are Python's.**
   *Check:* `go test ./scan/internal/analysispacks -run 'TestPythonSubprocessPositionsMatchPython$' -count=1 -v`
   passes and prints `Python <version>, 7 functions`. It is not skipped. On the base it names five rows.
4. **The 36 forms of [D-5](#d-5--the-records-that-move) give the records of its last column** for each of the five
   functions, and the nine calls of its last table give theirs. *Check:* the builder scans them once with the built binary, or with a scratch test that is not
   committed, and puts the table into the pull request.
5. **The golden file changes in exactly the 87 lines of [D-6](#d-6--the-golden-file-changes-on-purpose).**
   *Check:* `git diff --numstat <base> HEAD -- scan/internal/langpy/testdata/command-call-shapes.golden.txt` prints
   `87 87`; the hash is the one of D-6; `git diff -U0` of the file names the line ranges of D-6 and no other; and
   `TestPythonCommandCallShapes` is green.
6. **The shape test's code is unchanged.**
   *Check:* `git diff --exit-code <base> HEAD -- scan/internal/langpy/command_call_shapes_test.go`.
7. **No other existing test file, fixture or golden file is in the diff.**
   *Check:* `git diff --name-status <base> HEAD -- '*_test.go' '**/testdata/**'` shows `A` for the two new test
   files, `M` for the golden file of the shape test, and nothing else.
8. **The fixtures give equal output.** *Check:* `go test ./scan/cli -run 'TestArchitectureBaseline$' -count=1` is
   green with `scan/cli/testdata/architecture-baseline.json` not in the diff.
9. **No record of a sample moves.** *Check:* the equal mode of `TestCompareApplications` on the eight samples, with
   its summary line `0 lines gone and 0 lines new, with 0 reports that have another digest`.
10. **No name comes into a reader.** *Check:* `go test ./scan/cli -run 'TestReaderNames' -count=1 -v` is green. With
    `ZAZZLES_READER_WORDS` at the base and at the head, the `diff` of the two files is one line, `< langpy	unexpected`:
    the word of the deleted gap text. `langpy` goes from 1,652 words at 6,790 places to 1,651 at 6,789.
11. **The test change alert leads the pull request body,** with what [D-6](#d-6--the-golden-file-changes-on-purpose)
    lists below it. *Check:* the reviewer compares the notice with the diff.
12. **The other readers are compared** as [D-10](#d-10--the-other-readers) asks. *Check:* the table in the pull request.
13. **The packages are green:** `gofmt -l scan` prints nothing; `go vet ./scan/...`;
    `go test ./scan/internal/langpy/... ./scan/internal/analysispacks/... ./scan/cli/... ./scan/internal/pipeline/... -count=1`.
14. **The documents agree.** The plan and the two indexes are changed as
    [what this page asks of the plan](#10-open-questions) lists. *Check:* `go test ./tools/docguard`;
    `go run ./tools/mdlint -base <base>`.
15. **What was found and not repaired is in the plan.** Each of the 13 lines of
    [D-11](#d-11--found-and-not-repaired-here) stands in [the ordered list of track 2](implementation-plan.md#the-ordered-list),
    as one new item T2-13 "Faults of the Python command rows and their reader" or under an item that names it.
    *Check:* the reviewer finds each of the 13 in the diff of the plan.
16. **The size is reported:** `go run ./tools/prsize -base <base>` with its summary line, 8 counted files
    estimated and 1 fixture.

## 7. Test strategy

| Test | Layer | Asserts | Criteria |
| --- | --- | --- | --- |
| `TestPythonSubprocessPositions`, new | The Python reader, through `Analyze` on generated source | For 32 calls, 3 bindings and 5 functions: the shell mode, the slot of every operand, the blockers. Written by hand | 2 |
| `TestPythonCommandCallCommentsAreNoValues`, new | The same | For 8 calls of other rows: one record, and the slot of every operand | 2 |
| `TestPythonSubprocessPositionsMatchPython`, new | The rows, against the installed Python | `ExecutableAt` and `ShellAt` of the 7 rows of `subprocess` | 3 |
| `TestPythonCommandCallShapes`, existing, its golden file changed | The Python reader | 1,316 lines, 87 of them new | 5, 6 |
| `TestArchitectureBaseline`, existing, unchanged | The fixtures | Equal output | 8 |
| `TestCompareApplications` in its equal mode, existing, unchanged | The eight samples | Equal output | 9 |
| `TestReaderNames`, `TestDeclaredFactsCount`, existing, unchanged | The readers and the tables | No name in a reader; 28 rows | 10, 13 |

```bash
go test ./scan/internal/langpy -run 'TestPythonSubprocessPositions$|TestPythonCommandCallCommentsAreNoValues$|TestPythonCommandCallShapes$' -count=1
go test ./scan/internal/analysispacks -run 'TestPythonSubprocessPositionsMatchPython$|TestDeclaredFactsCount$' -count=1 -v
go test ./scan/cli -run 'TestArchitectureBaseline$|TestReaderNames' -count=1
go test ./scan/internal/langpy/... ./scan/internal/analysispacks/... ./scan/cli/... ./scan/internal/pipeline/... -count=1
```

- **One existing expectation changes, with the alert.** The two new tests are listed as new coverage.
- **The regression fails for the reported reason on the original.** Its failures on the base name the shell mode
  and the slot of the value, which is the fault.
- **Other names and other shapes:** [D-7](#d-7--the-new-cases).
- **Not tested here:** any field of a row but the two positions; any Python but the installed one; a judged
  answer. Offline evidence says nothing about a paid verdict.
- **`TestALongSumIsReadInBoundedTime` in `langpy` measures time** and can fail on a busy computer. Run it alone
  before anything else is concluded from it ([contract 20](20-python-command-calls.md#d-8--the-proof-that-nothing-moved)).

On the prototype with the whole change (*prototype*): `langpy` `ok` in 125 s, `analysispacks` in 1 s, `scan/cli`
in 78 s and `pipeline` in 27 s, and `go vet ./scan/...` prints nothing.

## 8. Execution sequence

`<base>` is the commit of `origin/stage` from which the branch was made.

1. **The base.** Check the start gates. Check the hash of the golden file. Run `TestCompareApplications` for the
   file of lines of the base, and write the counted words with `ZAZZLES_READER_WORDS`
   ([D-9](#d-9--the-samples-and-the-judged-scan)). Nothing is committed.
2. **The two new tests, red.** Add `command_positions_test.go` from [D-7](#d-7--the-new-cases) and
   `declared_facts_python_test.go` from [D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row). Run both
   and record the failures: 475 subtests, and five rows. Do not commit a red test: go on.
3. **The rows and the reader.** Make the edits of [D-3](#d-3--the-rows). The two new tests pass. Run the shape
   test: it fails for exactly the 87 lines of [D-6](#d-6--the-golden-file-changes-on-purpose). Record the line
   numbers that it names.
4. **The golden file.** Make it with `-update`, run the test without the flag, compare the hash. Commit steps 2 to
   4 together: two product files, two new tests, the golden file.
5. **The proof.** Run every check of [section 6](#6-acceptance-criteria): the equal mode, the architecture baseline,
   the names test and the words, the packages, the 36 forms and the nine calls, the comparison of the readers.
6. **The documents.** Make every change that [what this page asks of the plan](#10-open-questions) lists, in the
   plan and in the two indexes. Write the 11 lines of [D-11](#d-11--found-and-not-repaired-here) into the ordered
   list of track 2. Update the change log of this page. Run `mdlint` and `docguard`. Commit.
7. **The draft pull request** against `stage`, with the body of
   [section 12](#12-agent-implementation-prompt), and `pr-review-fix-loop`.

## 9. Definition of done

- [ ] All 16 criteria of [section 6](#6-acceptance-criteria) hold, each with its command and result in the pull request.
- [ ] The pull request body starts with the test change alert, which says that the owner's approval is pending, and
      has the 87 lines, the table of the 36 forms before and after, the directions of the records that move, the summary line of the equal mode, the version
      line of the comparison with Python, the comparison of the readers, and the `pr-size` block.
- [ ] The run log has each phase with its commit, and the checkpoints of the bug standard.
- [ ] The review passes are done and their findings resolved.
- [ ] The owner answered OQ-1 and OQ-2 and merged. No agent merges.

## 10. Open questions

**For the owner, in the review of the pull request.** Both are open. The contract is written on the recommended answer.

- **OQ-1 · The changed golden file. The owner's approval is pending.**
  [Testing](../../../standards/testing.md#protect-existing-tests-during-a-repair) asks for a separate draft and for
  the owner's approval before an existing expectation is edited. This contract departs from that on the lead's
  decision D-02 ([why](#d-6--the-golden-file-changes-on-purpose)). **Recommended:** the owner approves the 87 lines
  in the review of this pull request, before its merge. If the owner wants the separate draft, the builder moves the golden file into
  it and this pull request waits for it.
- **OQ-2 · The two decisions of the lead on the reader** (D-06): a comment is no value in any process call, and the
  options are not read after a starred value, while a request value there stays in the record. **Recommended:** confirm both. Without the first the repair makes the
  four functions read comments as options.

**Decided here by the lead's delegation, for the owner to see.**

- **The first comparison of a row with the language is built, and no status field**
  ([D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row)). The rows stay `unverified`.
- **The gap text keeps the word `Popen`,** and the branch for "unexpected positional process arguments" is deleted
  ([D-4](#d-4--the-reader)).

**What this page asks of the plan and of the indexes.** The line numbers are those of the plan at `7640881a8`.

| Where | Today | To be |
| --- | --- | --- |
| The plan, [the ordered list](implementation-plan.md#the-ordered-list), T2-10, line 438 | One row, `ShellAt`. "Records it can decide: not known" | Five rows, one deleted branch, comments that are no values, and the limit at a starred value. Records on a sample: none, measured. Contract: this page |
| The same list | — | The 11 lines of [D-11](#d-11--found-and-not-repaired-here), as criterion 15 says |
| The plan, [the order of work](implementation-plan.md#the-order-of-work), line 800 | "on a small branch above the first slice" | "on a small branch from `stage`, where the first slice is merged" |
| The plan, [the contracts and their slices](implementation-plan.md#the-contracts-and-their-slices), line 820 | No link; base "The branch of 20"; 4 counted; needs "20, reviewed" | The link to this page; base `stage`; 8 counted, four of code and four documents; needs "20, merged" |
| The same table, lines 821 and 824, for 22 and 24 | Base "The branch of 20" | For the lead to decide: with 20 merged their base is `stage` too |
| The plan, line 850 | "25 and 22 are siblings above 20. Both change `declared_facts.go` or a rows file" | Both start from `stage`. 25 changes the Python rows file and not `declared_facts.go`; 22 adds the JavaScript rows file. They share no file |
| The plan, "Not verified", line 909 | The position "was read", and "no scan was run for it yet" | Run against Python 3.14.7, and by the reviewer against five more releases. The eight samples were scanned: no record moves |
| The plan, [the answered decisions](implementation-plan.md#answered) | The owner's sentence of 2026-12-28 | Add the owner's "I agree - fix the whole family", 2026-12-29, and that the lead's D-02 and D-06 wait for the owner |
| The root index `.zazz/specifications/index.md`, line 363 | Contract 20 is "ready for the owner's review … Not merged", and line 20 says "Nothing merged" | 20 is merged (#894, #899, 2026-12-29). A line for this page with its state |
| The initiative's `index.md`, "Documents by date" | No line for 25 | A line for this page. The page keeps no state |

**Not verified.**

- The order of `Popen`'s parameters in other releases than Python 3.14.7 was run by the reviewer, not here.
- That a record moves toward Protected was shown with the stub of a decision model that the tests of the judge
  use. No judged scan and no real model was asked.
- What a comment does at the 38 other uses of `pyArgs` was not looked at.
- That the workflow's runner has `python3` was read in the workflow file and not run.
- The other readers were read and not run ([D-10](#d-10--the-other-readers)).
- No judged scan was made, and none is needed by the rule.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "25": the standards lookup, the base commit, the folder
`<SAMPLES>`, the version of Python, each step with its commit and command result, the failures of step 2, the 87
line numbers of step 3, the hash of the golden file, the summary line of the equal mode, the checkpoints of
the bug standard, deviations, and the review findings. Never a key or a secret.

## 12. Agent implementation prompt

```text
You implement deliverable 25 of the initiative "Declared facts" in Zazzles (Code Scan): a repair of track 2.
You are an Opus agent. The Python reader reads the positional "shell" of subprocess.Popen one value early, and
does not read the positional "executable" and "shell" of subprocess.run, call, check_call and check_output at
all. It also counts a comment between the arguments of a process call as a value, and reads values after a
starred value as if their place were known. You correct five rows of one table and three things in one
function of the reader, add two test files, and make the golden file of one existing test anew, on purpose.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-25-popen-positions, created by the lead
from origin/stage. Verify with pwd, git branch --show-current and git status before any edit. Use no other
worktree and no copy of the repository.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind this
   change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/25-python-subprocess-positions.md, end to end. It is
   the contract. It holds the whole diff of the two product files and the whole text of the two new test files.
3. .zazz/standards/bug-fixes.md, the section "Protect existing tests during a repair" of testing.md and the
   section "Test change alert" of pr-process.md.
4. The code that section 1 of the contract names.

The lead gives you: the folder <SAMPLES> with the eight samples. If it is missing, stop and ask. python3 must
be installed and must run.

Do, in the order of section 8 of the contract:
1. On the unchanged base: check the hash of the golden file, write the lines of the eight samples with
   TestCompareApplications, and write the counted words of the readers.
2. Add scan/internal/langpy/command_positions_test.go and
   scan/internal/analysispacks/declared_facts_python_test.go exactly as D-7 and D-8 give them. Run them and
   record that they fail: 475 of 488 subtests, and five rows.
3. Make the edits of D-3 in declared_facts_python.go and command.go, and nothing else. The new tests pass.
   Run TestPythonCommandCallShapes: it must fail for exactly the 87 lines of D-6. Record the line numbers.
4. Only then make the golden file with -update, run the test without the flag, and compare the hash with D-6.
   Commit the five files together.
5. Run every check of section 6 and record each command with its result. Scan the 36 forms of D-5 for the five
   functions and the nine calls of its last table, and compare with the columns "after". Compare the other
   readers as D-10 asks.
6. Change the plan and the two indexes as the table "What this page asks of the plan and of the indexes" in
   section 10 lists, write the 11 lines of D-11 into the ordered list of track 2, and update the change log of
   the contract.

Do not: edit command_call_shapes_test.go; edit any other existing test, fixture or golden file; make the golden
file before step 3 has named exactly the 87 lines; change pyArgs or any of its other callers; add a field, a row
or a table; add a status of a row; change the text of a gap; repair anything that D-11 lists; make a paid model
call or a judged scan; download anything; open the files of lines that TestCompareApplications writes.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and list
every subagent with its model in your report. Do not use Fable for a subagent. Name
.zazz/standards/design-principles.md as required reading in its brief.

Deliver: commits on the branch, and a draft pull request against stage. The first line of its body is
"🚨 Existing tests changed — additional review required". Directly below: the test and its golden file, the 87
lines by number with what changes in each group, why, the evidence from Python, the risk and what covers it,
and these words: "The owner's approval of this edit is pending. The lead went on under the owner's delegation
(decision D-02). The owner approved the repair of the whole family, not the edit of the expectation." Say also
that the testing standard asks for a separate draft and approval before the edit, and that this pull request
departs from it on the lead's decision, with the reasons of D-6. Then: the size line of tools/prsize and the
pr-size block; the invariants of section 2; the table of the 36 forms before and after and the table of the
directions with the separate columns for check_output; that a move can open Protected, with the table of D-5;
what the dropped comment moves in the other process calls; the failures of the new tests on the base and their
result at the head, listed as new coverage; the -v output of the comparison with Python, with its version line;
the summary line of the equal mode, and that no judged scan was made and why; the words of the readers before
and after; the comparison of the other readers; the 11 lines of D-11 and where each stands in the plan; the two
open questions for the owner; and every command of section 6 with its result. Then run pr-review-fix-loop. Do
not merge.
```

## 13. Implementation and review change log

### 2026-12-28 23:00 EST — Drafted

**Source.** The owner's two decisions and the lead's decision D-02
([the decisions that were given](#the-decisions-that-were-given)), and the verified note on the fault from the
review of pull request #899.

**Changed Sections.** All: the first draft.

**Rationale.** The plan's item T2-10 named one row. Run against Python, the fault covers five functions and one
branch of the reader.

**Summary.** The prototype corrected the note's count: each of the four functions changes 21 lines of the golden
file, not 20, so 87 lines change and not 83. The comparison ran on all eight samples. The gap text is not reworded. A comparison of the positions with the installed Python is added, and the rows
keep the status `unverified`.

**Verification Impact.** None yet: nothing is built in the repository.

### 2026-12-28 23:11 EST — The review: comments, starred values, the base and the moved records

**Source.** The independent review of this contract (Opus), "ready after the listed changes", findings C25-01 to
C25-10, with 44 programs run before and after. The lead decided on C25-01 and C25-05 under the owner's delegation
(D-06). Each finding was run again for this page before it was taken in.

**Changed Sections.** The header, [0](#0-capability), [2](#2-invariants), [3 with its gates and decisions](#3-scope),
[D-1](#d-1--the-fault-and-its-cause), [D-2](#d-2--what-python-does), [D-3](#d-3--the-rows), [D-4](#d-4--the-reader),
[D-5](#d-5--the-records-that-move), [D-6](#d-6--the-golden-file-changes-on-purpose), [D-7](#d-7--the-new-cases),
[D-8](#d-8--the-comparison-with-python-and-the-status-of-a-row), [D-9](#d-9--the-samples-and-the-judged-scan),
[D-11](#d-11--found-and-not-repaired-here), [5](#5-agent-implementation-rules) to [10](#10-open-questions) and
[12](#12-agent-implementation-prompt).

**Rationale.** The right position alone would have made the four functions read comment lines as options, and
three statements of the first draft on the moved records were false.

**Summary.**

- C25-01: a comment is no positional value in `commandCall`, for all 28 process calls. A call with a comment before
  its command gave no record and now gives one. Four cases of the reviewer's programs and a second test.
- C25-02: "no form moves toward a credit" was false and is gone. A blocker that goes can open Protected.
- C25-03: the table has 36 forms, with the reviewer's moves. "No record is lost" was false: one record of `Popen`
  goes, which reported an open shell option where Python has `close_fds`.
- C25-04: the base is `stage`. The plan's and the indexes' lines to change are listed.
- C25-05: the options are read up to the first starred value. Taken more narrowly than the reviewer's trial: only
  the options stop there, so no other row moves. Two cases.
- C25-06: `check_output` has its own column in D-2 and D-5, and its own counts.
- C25-07: the comparison with Python skips with its reason when `python3` is absent or does not run.
- C25-08: the alert says that the owner's approval is pending, and the departure from the testing standard is stated.
- C25-09: D-11 has 11 lines, and a step and a criterion write them into the plan.
- C25-10: the releases that the reviewer ran are named.

**Verification Impact.** The golden file is the same with the whole change: 87 lines, the same hash. The product
diff of `command.go` grew from 1 line added and 3 removed to 15 and 10. The new tests grew from 165 subtests to 261.
The equal mode on the eight samples and the packages were run again on `origin/stage` with the whole change.

### 2026-12-28 23:22 EST — Built

**Source.** The implementation (Opus), on the branch of the header.

**Changed Sections.** [D-11](#d-11--found-and-not-repaired-here) and criterion 15 of [section 6](#6-acceptance-criteria).

**Rationale.** The comparison of the readers found one more fault, and a number of the plan was taken.

**Summary.** The product diff, the two new tests and the golden file are as this page gives them. Four things
differ from the page or were not in it:

- The new item of the plan is T2-13. The pull request of contract 22 has T2-12.
- D-11 has a line 12: a comment before the command hides a process call in PHP. Line 10 names issue #848, which
  already has the fault of `pyArgs`. The sections above that say "11 lines" mean the lines 1 to 11.
- The plan's list of questions that are open for the owner has the two of this page. [Section 10](#10-open-questions)
  did not ask for that.
- The bases of 22 and 24 in the plan's table are left as they are: section 10 leaves them to the lead.

**Verification Impact.** Every criterion was run. The results are in the pull request.

### 2026-12-29 00:08 EST — Review pass 1 of the pull request

**Source.** [Review pass 1 of #921](https://github.com/zazzcode/zazzles/pull/921#issuecomment-8174817461) (Opus), findings
P1-Spec-1 to P1-Spec-3 and P1-Std-1, and the lead's ruling on the first.

**Changed Sections.** [0](#0-capability), [2](#2-invariants), [3](#3-scope), [D-3](#d-3--the-rows) to
[D-5](#d-5--the-records-that-move), [D-7](#d-7--the-new-cases), [D-11](#d-11--found-and-not-repaired-here), criteria 1, 2
and 15, [7](#7-test-strategy), [8](#8-execution-sequence), [10](#10-open-questions) and [12](#12-agent-implementation-prompt).

**Rationale.** The limit at a starred value treated "place not known" as "not there". It lost the record of a call
that starts a program chosen by the request.

**Summary.**

- P1-Spec-1: a request value of unknown place stays in the record as `argument:*`, and nothing is concluded from it.
  A call that begins with a starred value is read too.
- P1-Spec-2: `**options` of the five functions is no positional value. Reading it as the program was older for
  `Popen`, and this change had brought it to the four others.
- P1-Spec-3: the records that go are listed with their reasons, from 80,338 made calls.
- P1-Std-1: the time of the entry on the contract's review was wrong. It is corrected to the commit of the contract.

**Verification Impact.** The golden file is unchanged: 87 lines, the same hash. The tests are now 488 subtests. The
packages, the equal mode on the eight samples, the names test and the 36 forms were run again.
