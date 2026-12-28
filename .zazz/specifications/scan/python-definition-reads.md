# Python names of a function around a handler, and what a definition computes

[Issue 767](https://github.com/zazzcode/zazzles/issues/767) covers one repair in `scan/internal/langpy`. A handler can use a value that the reader does not know, or compute something
in the header of a nested function, and the report shows nothing about it.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## The two rules

1. **One walk over the names, whatever the statement.** `noteReads` in `name_reads.go` visits each identifier in the body of the handler, and of each function that it calls. The scope rule
   of Python says whose name it is at that place. A name of a function around whose value is not known leaves one gap `python_value_unresolved` on the route, at the name.
2. **A header is read where it stands.** What a `def` or a `class` in a handler computes at that place is read there once, like any other expression: default values, decorators and base
   classes (`definition_headers.go`). A call of the function gets the default values from there.

These readers share this since [slice 5 of the reading repairs](python-reading-repairs.md#slice-5-calls-that-were-missing) (#771), which reads each call of a statement that nobody read:

| Reader | What it takes from a header |
|---|---|
| `readHere` | The names and the request sources. It gives no record of a call |
| `readRest` of slice 5 | The calls, once each, with their records, limits and gaps |
| `defaultValue` | A default that a call uses, with the names, conditions and path of the `def`. So the record of `stage` for it stays, and it equals the one of `readRest`. The imports and the limit of nested calls are those of the call, as on `stage`. The conditions around the `def` say nothing about the code below the call |
| `readAside` | A value that goes on to a place that is not followed (`**x`, `make(c)()`). It leaves one gap `python_value_unresolved` on the route and is not joined to the result |

The walk knows which places set a name. Every other place counts as a read, so a form that the walk does not know adds a gap and never hides one. The flow still adds its own gaps, and no
record of `stage` depends on the walk.

Each read gets the gap, also `except thing` and a default that only names `thing`. The reader cannot tell what the name stands for, and a list of harmless uses would be a list of forms again.

The walk also marks a name of the handler that a nested function reads and that is set again after that function is made. The flow reads the nested function with the first value, so the
later one is not in the result.

## What the reader does not follow

The reader does not follow when a lambda or a generator runs. It reads the body of both where they stand, in a default as in an assignment on `stage`. Earlier versions of this repair
followed returned functions, consumed generators and the moment of a call. Three reviews each found one more form, so that code is gone.

These expressions are read now because a header can hold them, and they are read the same way elsewhere: a computed key and `**` in a dictionary, the object and the key that an assignment
sets, and the expression that a call runs, as in `make(c)()`. `readHere` reads them too, with its own limit of helper calls, so the statements around them are followed as far as before.
The records of their calls come from `readRest`.

## Acceptance

1. Each route of the first program in the issue has a gap that names `thing`.
2. The second program has one command record, whether the inner function runs, gets a value or is never called.
3. The gap does not depend on the place. `TestNameReadPlaces` builds programs from one template for each place that reads a name, six meanings of the name, and a statement with and without
   request data. It fails when a kind of node of the grammar is in no template and has no reason to be left out. The list of kinds comes from the Tree-sitter grammar at test time.
4. A name with a known value leaves no gap: a constant that a call hands over, a name of the file, a local of the handler, a function of the language.
5. Every operation record of `stage` stays, except the two that the first and third limits below name. No page goes from `raw` to `unknown`. No value counts as protected that did not
   before, except for a command in a default whose `def` stands under a condition (third limit). `TestDefaultStateAtCall` holds the code after the call. An input validation record can fold into the operation record of its
   field or stand at another reading of the same field.
6. A name that the nested code binds itself leaves no gap (`TestNameReadScopes`).

## Design questions

1. **Pattern:** code uses a value that the reader does not know, or runs at a place that the reader passes over, and the report does not say so.
2. **Rule:** the two rules above. A base class, a pattern of a `match` and a nested function that is never called are three different cases of the first.
3. **Languages:** the question is the same for each reader. The comparison is below.
4. **Simplest version:** the first rule alone. It would leave the command of the second program without a record.
5. **Failure:** a binding that the walk does not know gives one gap too many on the route, where a reader of the report sees it.

## Limits

- `def inner(a, b=a)`: the default is now the `a` outside, as in Python. `stage` took the parameter, so its record for `inner(request.args['q'])` with `b` in the page is gone.
- A command in a lambda or a generator is recorded also when it never runs.
- A default that a call uses has one record, on the path of the `def`. `stage` since #771 has two: that one, and one on the path of the call. With `if w in ('a', 'b'):` around the `def`, the one that stays is guarded, because the default is computed only there. The `raw` one of the call is gone. This also covers the body of `lambda w: os.system(w)`, whose parameter can get another value than the `w` that was checked. `stage` does the same for a lambda that is assigned under a condition (#868). A `lambda: os.system(w)` in such a default is also only guarded when the handler sets `w` again before the call. The route then has the gap for a name that is set again. At the limit of nested calls, a used default can have two records on the path of the `def`, one of them with `work_limit`.
- The value of `{**w}` or `make(w)()` is not followed further. Its names, sources and calls are read and the route has a gap, but a page that shows only that value has no record, as on `stage`. Joining it would make a page `unknown` that is `raw` through another value.
- A default is read at the nesting of the call. Below the limit of nested calls, a command that only the call shows, as with the parameter of a lambda, is missing, as on `stage`.
- A name that is set again below a nested function gives a gap, and no record with the later value.
- A name that the handler sets through `nonlocal` counts as not known everywhere in the handler.
- The variable of a lambda or a comprehension that is spelled like an open name also has a gap, as on `stage`.
- The body of a nested class, the type in `except`, and a target in `for` or `with` give gaps for names. A command in them has no record, as on `stage`.

## Comparison with the other readers

The defect without syntax has two parts. Part 1: a handler reads a name of the function around it whose value is not known, and
the route has a gap only when the name is used in a plain call. Part 2: code that the language runs at a definition is not read.
Offline probes at `da29e80c7`; the other readers are unchanged from stage `a292a47c1`. Each probe ran the plain form as a control.

| Reader | Part | Same defect? | Tracked in |
|---|---|---|---|
| Python | 1 and 2 | Yes | This change |
| JavaScript and TypeScript | 1 | Not reproducible as stated: a plain `thing.go(input)` whose result is not used has no gap that names `thing` either, so there is no control to differ from. When the value reaches a dangerous call, the gap is there in most forms | – |
| JavaScript and TypeScript | 2: a default value of a function that is called, a key in an assignment target, a class definition (static block, static field, computed member name, `extends`, a TypeScript `enum` and a decorator) | Yes. The first two have no record and no gap; a class has a gap and no record | [Issue 812](https://github.com/zazzcode/zazzles/issues/812) |
| PHP | 1 | Not applicable: a captured parameter is a source of the record, not an unknown value | – |
| PHP | 2: `new` in a default value of a nested function; an object creation as an argument of a dangerous call | Yes, without a gap. PHP runs no other code with request data at a definition: constant expressions hold no variables | [Issue 813](https://github.com/zazzcode/zazzles/issues/813) |
| Java | 1 | Not applicable: the reader has no gap for a value that is not resolved | – |
| Java | 2 | Not specific to definitions: any dangerous call inside `if` or `try`, or assigned to a local, has no record and no gap | [Issue 814](https://github.com/zazzcode/zazzles/issues/814) |

Another defect seen on the way, in JavaScript and TypeScript: a spread argument of a dangerous call and a value returned by a
function of the handler have no record and no gap ([Issue 815](https://github.com/zazzcode/zazzles/issues/815)).

A rule that the readers can share: every expression that the language evaluates on the way through a statement is read, or the
statement gets a gap. Which expressions a language evaluates at a definition stays with each reader.

## Verification

One PR against `stage`. The programs are synthetic: `TestDefinitionReadsIssue`, `TestNameReadPlaces`, `TestNameReadScopes`, `TestNameSetAgain`, `TestDefinitionHeader`,
`TestDefaultThatRunsLater`, `TestDefaultStateAtCall`, `TestDefinitionHeaderLimit` and `TestHeaderAndCallsReadAlone`. Run them on the code of `stage` first, then the Python package under the race detector, the Scan suites, vet and the documentation checks.
Follow the [testing rules](../../standards/testing.md) and the [rules for bug fixes](../../standards/bug-fixes.md).
