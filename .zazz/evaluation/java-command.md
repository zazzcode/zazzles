# Java command argument checks

## Contract and ownership

The [Java launch contract](https://github.com/zazzcode/zazzles/blob/22a3839d653bd7aab068696c5286f96bfd765184/.zazz/specifications/scan/java-command.md)
was recorded before implementation in [#694](https://github.com/zazzcode/zazzles/pull/694).
That change owns the contract and index. Keep both there while it is under review. This implementation
uses the [SQL traversal](../specifications/scan/java-sql-text.md) on `scan-java-sql-text` at
`3d3861cab`. Merge only after the contract and traversal reach `stage`. Until then, the lower
layers provide their own coverage and make no claim about Java launches. Revert the Java binding,
guidance and matching reader checks together.

The 28 files are within the 18–28 estimate. Compared with the initial file list, the interleaving
test sits with the new reader tests. The file-level phase lives in `langjava/source.go`.
The existing path reader now shares the static receiver check with command handling.
A standalone report with a changed API ID passed both readers in the first trial. This required
a common [association check](../../internal/scanreceipt/java_command.go) and calls from
[Scan](../../scan/internal/analysis/saved_evidence.go) and
[Agent](../../agent/internal/codescan/wire_indices.go). No schema change.

## One vector and one invocation

Unlike a JavaScript call with a separate executable and array, the [Java overload](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/Runtime.html#exec(java.lang.String%5B%5D))
supplies one vector, like a Python process sequence or a PHP process array. Position zero supplies
the executable. The first argument remains at position one. A verified interpreter may give one
position a command role. The platform is an assumption. See the [analysis limits](../../docs/scan/analysis/command-injection.md#java-process-arguments).

The adapter reads the array shape before interpreting the binding. Three receivers share that shape
in `TestJavaCommandArrayShape`. The verified binding requires a resolved type, getter and method.
A helper keeps both its formal and its actual, including a fixed actual in a vector with another
request-derived position. The launch runs in the last traversal phase. A completed file read on
the same input supplies earlier-call evidence for a later launch. This separate witness preserves
the previous treatment of two file reads. The first interleaving test missed that witness.
An oversized array originally produced a generic unresolved gap. The reader now records the limit.

## Verification

- `TestJavaCommandVector`, `Helper`, `Receiver`, `Limits`, `EvidenceLimit`, `Expansion` and `Interleaved`
  check ranges, names, fixed and dynamic slots, prior calls, exhausted work and order across handlers.
- `TestJavaCommandSelection` checks the binding in both directions, older selections and mixed
  browser and HTTP filtering with one, two and default workers.
- `TestJavaCommandRequest` checks the actual offline request, roles and content digest.
  `TestJavaCommandReview` checks incomplete evidence against the shared policy.
  `TestJavaCommandDecision` supplies fixed answers. A literal interpreter with a known command
  position can support a finding. An opaque utility and a request-selected program stay in Review.
- `TestJavaCommandReceipts` checks a CLI bundle and standalone reports with both readers. It mutates
  the invocation, API, operation, contract, source digest and operand references separately. Logging
  and browser selections keep their glossary. Regenerate both class rows and the family row together.

```sh
go test -count=3 -run '^TestJavaCommand' ./scan/internal/... ./agent/cli
go test -count=1 -run '^TestGeneratedLists$' ./scan/internal/report
go test -run '^$' -bench '^BenchmarkJavaCommandRepeated$' -benchmem -cpu=1 ./scan/internal/langjava
```

## Cost with existing operations

One handler repeatedly called the same helper with one query field. The helper logged the value, passed
it beside a statement, read a file and then supplied the value as a program argument. The last call
was the only new record. The numbers below measure a full file read with all four calls, separate
from the launch-only benchmark above. Five trials used one CPU. The medians reflect concurrent load.

The [measurement attachment on #703](https://github.com/zazzcode/zazzles/pull/703)
contains the standalone `compare.py` driver and the four raw logs, `base/langjava.log`,
`base/judge.log`, `head/langjava.log` and `head/judge.log`. The assigned checkout was the only
permitted workspace. No separate shared run directory or published preview bodies are available.
The driver uses Git objects for the two revisions and local Go overlays. It checks each pair of
serialized records and preview bodies before printing the medians. Use Python 3.9.6 and Go 1.27.3
on darwin/arm64 with the dependencies already present. From the repository root, run

```sh
GOPROXY=off python3 compare.py 3d3861cabcabaab1ec1252041c6b2a70e8f81d30 e2de45c9fc8afd27a88cb25e844816a225d4f37b
```

Each benchmark uses `-cpu=1 -benchmem -benchtime=200ms -count=5`. These measurements precede
the first review fixes. The fixture uses one dynamic position per vector. It does not measure
the later change that shares one earlier call among multiple paths.

| Calls | Charged nodes before / after | Allocations before / after | Median ms before / after | Added preview bytes |
|---|---|---|---|---|
| 1 | 151 / 195 | 2,276 / 2,445 | 0.91 / 1.38 | 16,817 |
| 32 | 4,832 / 6,240 | 15,662 / 20,210 | 5.42 / 10.12 | 537,989 |
| 128 | 19,328 / 24,960 | 57,056 / 75,141 | 18.86 / 29.52 | 2,154,479 |

All 483 existing records and preview bodies matched byte for byte. At 128 calls their preview sizes
were 1,337,828 bytes for logging, 870,182 for SQL and 2,056,597 for file reads. The fixtures were
inert. No program was launched and no decision model was called. Accuracy remains unmeasured.


## Review corrections

A valid context index could point at another vector position. Both readers now match command
operands in source order inside the launch. A fixed helper argument can supply the next reference.
An earlier call can intervene between positions. Tests change the index without changing the
number of operands, swap positions and repeat an index. When multiple positions cite the same
earlier input, each path records uncertainty and the preview retains each distinct span once.

A second review found that a fixed position could borrow a dynamic input and a helper could
lose its second reference. The shared reader now walks the whole vector in source order.
A fixed position retains its literal or both its formal and the caller's literal. Each dynamic
position names exactly the next dependency and its matching path, sink slot and final transfer.
The tests exchange two otherwise valid positions, repeat one input, change the interpreter
slot and remove a helper reference. Both readers check both forms of the saved report.
