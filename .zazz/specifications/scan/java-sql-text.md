# Java SQL statement text

## Capability and scope

Planned. Record when an input of a supported [Java HTTP handler](java-http-context.md) reaches an argument of
a call containing SQL statement text. Retain the specific call, the text operand and the argument associations.
The text can also occur in a printing call. The existing question decides the operation's role. A text match
alone establishes neither a database driver nor execution.

Read [the three independent questions](../../../docs/scan/analysis/database-injection.md#three-independent-questions),
[the Java sequence](../../project/scan-language-foundation.md#java-after-the-first-logging-binding),
[language binding](../../standards/analyzers.md#bind-another-language) and
[the common gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
One PR. The dedicated SQL implementer owns new `scan/internal/langjava/sql_text.go` and `sql_text_test.go`.
The lead owns integration in `langjava/invocation.go`, the family selector, language guidance, request tests,
coverage and saved-reader tests. Keep the existing statement-text operation and protocol. No driver contracts.

## Decisions and dependency

Compare Python, PHP and JS readers with `parse.SQLStatementText` and the shared placement and excerpt helpers.
Use `analysispacks.SQLTextContract`. Keep separate roles for statement text and other arguments even when the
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
   unsupported entry. Verify both saved readers agree and older reports remain readable. Compare the exact
   preview and digest of each unaffected binding. Prove that the logging adapter keeps its original arguments.
4. Run the common gates. Measure reuse of excerpts and hashes and bounded traversal on increasing statement
   sizes. Stop if a caller, quote boundary, argument role or required evidence is lost. Keep evidence of the
   failure and do not add a local replacement for the shared contract.

**Implementation brief.** Recheck the dependency on the assigned branch before coding. Add the failing slot
test, then local statement extraction, then the shared binding and reader controls. The lead owns shared edits,
the run log and integration. No decision is needed to prepare the inert examples.

- [ ] The integrated source and identity prerequisites pass the repeated-caller controls.
- [ ] The two readers, compatibility checks, independent reviews and CI pass. The owner accepts the binding.

## Implementation and review change log

Initial contract. The source and invocation prerequisites are external to this binding.
