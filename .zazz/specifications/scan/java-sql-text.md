# Java SQL statement text

## Capability and scope

In review. Record when an input of a supported [Java HTTP handler](java-http-context.md) reaches an argument of
a call containing SQL statement text. Retain the specific call, the text operand and the argument associations.
The text can also occur in a printing call. The existing question decides the operation's role. A text match
alone establishes neither a database driver nor execution.

Read [the three independent questions](../../../docs/scan/analysis/database-injection.md#three-independent-questions),
[the Java sequence](../../project/scan-language-foundation.md#java-after-the-first-logging-binding),
[language binding](../../standards/analyzers.md#bind-another-language) and
[the common gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
One implementation PR on `scan-java-sql-text`. Its immediate base is the reviewed
[Java path change](https://github.com/zazzcode/zazzles/pull/688) on `scan-java-path` until the
owner merges that change into `stage`. It supplies the pending read and earlier-call handling.
Verify the parent and recheck the comparison after integration. Hold this PR for that merge.
Retain the statement-text protocol. Roll back this binding and selection together. No driver contracts.

## Implementation files

Assign the first row to a dedicated Java implementer. The lead owns the rest.
Recheck the map against the integrated base before editing. Record any change of scope here.

| Action | Repository files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/sql_text.go`, `scan/internal/langjava/sql_text_test.go` | Implementer extracts and tests the ordered statement pieces. |
| Edit | `scan/internal/langjava/invocation.go`, `scan/internal/langjava/source.go` | Lead bounds expression handling, schedules by phase and preserves the per-file budget. |
| Add | `scan/internal/langjava/sql_order_test.go`, `scan/internal/langjava/sql_source.go` | Check continuation and reuse the shared source index. |
| Edit | `scan/internal/analysispacks/families.go`, `scan/internal/analysispacks/families_test.go`, `scan/internal/analysispacks/select.go` | Restrict Java activation to the supported operation and HTTP dispatch. |
| Edit | `scan/internal/guidelines/families.go` | Load Java guidance only for the SQL family. |
| Add | `scan/internal/guidelines/sql_java.md` | Describe the evidence available to the existing text question. |
| Add | `scan/internal/analysispacks/java_sql_text_test.go` | Check selection and exclusions across languages. |
| Add | `scan/internal/pipeline/java_sql_text_test.go` | Test mixed selection, filters and workers. |
| Add | `scan/internal/judge/java_sql_text_request_test.go` | Compare request evidence, guidance and bytes. |
| Add | `agent/cli/scan_java_sql_text_test.go` | Generate CLI pairs and exercise both readers. |
| Edit | `docs/scan/detection-capabilities.md` | Regenerate the class table and explain the Java scope. |
| Edit | `docs/scan/analysis/database-injection.md`, `docs/scan/detection-capabilities/sql-injection.md` | Document verified forms and exclusions. |
| Edit | `docs/scan/running-scans.md` | Regenerate the family table and explain the Java selection. |
| Edit | `.zazz/architecture/analysis-packs.md` | Identify the enabled Java binding in the catalog map. |
| Edit | `.zazz/specifications/scan/java-sql-text.md`, `.zazz/specifications/spec-index.md` | Record verification and status. |
| Edit | `.zazz/learnings/scan-adding-new-language/README.md` | Record how to check repeated calls and compatible evidence before Go. |

After activation, the lead runs `go test ./scan/internal/report -run TestGeneratedLists -update` and checks
both tables and the Java scope paragraphs. The class inherits the family languages in
`scan/internal/report/docs_lists_test.go`. Keep that rule. Require `go test ./scan/internal/report -run TestGeneratedLists`
to pass without an update. Check `scan/internal/report/finding_types.go`. The existing SQL coverage says “bounded analysis” and
requires no language list. Verify it still fits the text-only binding.

## Decisions and dependency

Compare Python, PHP and JS readers with `parse.SQLStatementText` and the shared placement and excerpt helpers.
Build `[]parse.SQLTextPiece` in source order and pass it to `parse.SQLStatementText`. Use its
`parse.SQLTextMatch` with the original argument spans to construct an `analysis.CandidateUse` under
`analysispacks.SQLTextContract`. Keep separate roles for statement text and other arguments even when the
same value appears in both. Preserve exact spans, string ordering and repeated occurrences. Start with simple
receivers, ordinary unescaped string literals, parentheses, string concatenation with a bound string and
separate bound identifier arguments. Include one already-supported helper. Defer text blocks, interpolation
helpers, local assignments, prepared statement objects, dynamic dispatch and multi-hop flow.

Before implementation, inspect the merged versions of the
[measurement](https://github.com/zazzcode/zazzles/pull/669),
[invocation identity](https://github.com/zazzcode/zazzles/pull/670),
[request](https://github.com/zazzcode/zazzles/pull/671) and
[source selection](https://github.com/zazzcode/zazzles/pull/672) work. Those changes belong to their existing
owner. Use the integrated caller and source contracts after verification. Do not copy draft code or add
a competing call identity. If an incoming call cannot be distinguished, retain that limit and withhold activation.

## Acceptance and execution

1. Start with failing `TestJavaSQLTextSlots`. Use an inert method call with a literal statement fragment, a
   bound string and a second argument. Test the same value in two positions. Check statement pieces, source
   spellings, argument spans and the distinct text and parameter slots. Repeat with a different receiver and a
   printing call. Keep a fixed-only call, ordinary prose and an ambiguous statement as controls. Verify no
   driver identity is invented.
2. In `TestJavaSQLTextCallers` use two handlers, a repeated helper with different actual arguments and two
   statement sites in one body. Reverse declaration order, then move a binding between callers without changing
   totals. Check each source, invocation, actual and formal, statement and request preview as a tuple. Mutate one
   caller expectation and require failure. Check comments, non-ASCII offsets, long excerpts and work limits.
   Preserve every recorded use and its uncertainty when the source selection is incomplete.
3. In `TestJavaSQLTextSelection` verify only the text contract under Java HTTP, the correct Java guidance and
   every required evidence role. Reject a Java record claiming a driver binding from another language and an
   unsupported entry. Require both saved readers to accept compatible archives and reject mismatched versions
   with guidance to rescan. Compare the exact preview and digest of each unaffected binding. Prove that the
   logging adapter keeps its original arguments.
4. Run the common gates. Measure reuse of excerpts and hashes and bounded traversal on increasing statement
   sizes. Stop if a caller, quote boundary, argument role or required evidence is lost. Keep evidence of the
   failure and do not add a local replacement for the shared contract.

**Implementation brief.** Recheck the dependency on the assigned branch before coding. Add the failing slot
test, then local statement extraction, then the shared binding and reader controls. The lead owns shared edits,
the run log and integration. No decision is needed to prepare the inert examples.

- [x] The integrated source and identity prerequisites pass the repeated-caller controls.
- [ ] The two readers, compatibility checks, independent reviews and CI pass. The owner accepts the binding.

## Implementation and review change log

Initial contract. The source and invocation prerequisites are external to this binding.

Specified the statement types, compatibility checks and implementation files.

Assigned the generated class and family tables to the lead and added a finding coverage check.

### Integration on the reviewed path reader

The shared identity, request and source changes are in `stage` at `e75bd2830`. The Java call carries
the helper site. Two identical calls on one line can have identical question bytes. Their byte offsets
and record IDs still differ. A changed actual or a different line changes the request. The source
test also checks omissions and comment handling. The selection records Java guidance. The shared
statement question uses its existing query-language notes.

Follow the [file-read precedent](java-path.md) for limitations. The runner runs before filtering.
A family-specific sentence there can survive removal of every related call. Keep the existing partial
coverage and bounded SQL glossary. Test the selected records after filtering instead. Keep interleaved
operation tests in their own file and the source adapter next to the SQL reader.

Two separate queues changed operation order. An early return for any receiver with a method named
`readString` also lost an unrelated statement. One ordered list now handles both phases. Check the
exact order, source ranges, gaps and prior input on each side of an interruption. Repeating the test
at every remaining budget checks that a later pass cannot displace an earlier result.

Five single-CPU trials used 1, 32 and 128 inert helper calls. Time is the median in this workspace
with other tasks running. The parent produced only logs. The new reader produced a statement per
call as well. The parent and new reader preserved the same 161 logging records and request bytes.

| Calls | Charged nodes before / after | Allocations before / after | Median ms before / after |
|---|---|---|---|
| 1 | 51 / 86 | 937 / 1,660 | 0.23 / 0.73 |
| 32 | 1,632 / 2,752 | 5,877 / 11,537 | 2.13 / 2.63 |
| 128 | 6,528 / 11,008 | 21,147 / 42,076 | 7.62 / 10.64 |

At 128 calls, logging previews totaled 1,289,152 bytes in both versions. Statements added 876,704
bytes. The 128 shared source excerpts accounted for 276,608 bytes before request encoding.
The index is reused inside the reader. Each independent request still carries its own evidence.
No live judgments or accuracy measurements.

### Review 1 · Argument and excerpt limits

The statement could sit beyond the inspected arguments. With 16 bound strings and a final statement,
the first test returned no records and no gaps. Moving the statement to the front showed a gap.
Check the argument count before matching. `TestJavaSQLTextLimits` verifies both orders with 16 and
17 arguments. An over-limit call now reports incomplete inspection without claiming to recognize SQL.

For the second trial one handler called `save(clé)` and `save(tag)` on separate lines. Both reached
the same `port.emit` call in one helper. Pad a literal inside a quoted value to vary the byte length of
the entire call, including the receiver and parentheses. Then hold it at 256 bytes while adding more
occurrences of the helper parameter inside those quotes. A hole is one such occurrence.

Each row measures one file read with those two callers. Five uninstrumented single-CPU trials gave the
medians below. Timing varied with concurrent work. Nodes measure the change in the expansion budget.
Excerpt bytes sum the two source blocks before request encoding.

| Call bytes | Holes | Nodes | Excerpt bytes | ns/op | B/op | Allocations/op |
|---:|---:|---:|---:|---:|---:|---:|
| 64 | 1 | 132 | 892 | 708023 | 66191 | 1586 |
| 128 | 1 | 132 | 1020 | 615439 | 67631 | 1586 |
| 192 | 1 | 132 | 1148 | 612423 | 69103 | 1586 |
| 255 | 1 | 132 | 1274 | 508367 | 70576 | 1586 |
| 256 | 1 | 132 | 1276 | 507159 | 70575 | 1586 |
| 257 | 1 | 112 | 0 | 284771 | 31436 | 847 |
| 256 | 2 | 144 | 1276 | 486809 | 75816 | 1639 |
| 256 | 4 | 168 | 1276 | 506792 | 88828 | 1735 |
| 256 | 8 | 216 | 1276 | 609585 | 108192 | 1911 |
| 256 | 11 | 252 | 1276 | 647293 | 135630 | 2044 |
| 256 | 12 | 264 | 1276 | 666365 | 137478 | 2085 |
| 256 | 13 | 276 | 1276 | 738623 | 143984 | 2124 |

A separate probe counted the Java file hash, the first SQL source index construction and the fallback
hash in the shared source reader. Across 12 files it counted 12 file hashes, 11 index constructions and
zero fallback hashes. Each accepted file built one index for both calls. Independently recomputing the
file digest and checking the exact source ranges verified the two callers, sinks and excerpts. Each
record carried its own copy of the source text up to the final newline.

At 257 bytes the two calls produced two located work-limit gaps and no index. With 12 holes the
numbered placement and all quoted positions were present. At 13 both records retained all 13 dependencies
and marked the missing placement as a limit on judgment. Each extra occurrence charged 12 more nodes
across both calls.
