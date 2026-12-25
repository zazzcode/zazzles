# Java path handling

## Capability and scope

Planned. Trace a bound string input to a file-read operand in a supported [Java HTTP handler](java-http-context.md)
or one existing same-class helper. Begin with the inert expression `Files.readString(Path.of(value))`.
Prove both bindings before recording the operation. A field name, a string argument or a method named
`readString` alone says nothing about the role of the value.

Follow [the Java sequence](../../project/scan-language-foundation.md#java-after-the-first-logging-binding),
[the path analysis](../../../docs/scan/analysis/path-traversal.md#what-is-verified),
[language binding](../../standards/analyzers.md#bind-another-language) and
[the common gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
One PR. A dedicated implementation agent owns new `scan/internal/langjava/path.go` and `path_test.go`.
The lead owns the bounded change in `langjava/invocation.go`, catalog and guidance under
`scan/internal/analysispacks` and `scan/internal/guidelines`, request and reader tests and public coverage.

## Decisions

The existing argument reader stops at a nested expression. Establish the nested operand in the engine first.
Preserve the original call and argument spans and the original stopping behavior for unrelated expressions.
Do not convert a nested expression into a simple input that other analyzers could use. Restrict the first
binding to an explicit import or qualified type on each call, the single-argument forms and a proven string
argument. Check lexical shadowing of both qualifiers. A name introduced by an uncertain import proves nothing.

Keep `analysis.PathFacts` and the existing path family. Compare the JS and Python completeness paths and PHP
operand indexing before binding the Java operation. Verify the declared API contract and record its assumptions
in the catalog before activation. Keep the analyzer's declared platform assumption visible. Do not infer runtime
filesystem state or adequate containment. Writes, other overloads, archives, aliases, dynamic dispatch, path
normalization and additional guards are outside this binding.

## Acceptance and execution

1. Start with failing `TestJavaPathOperand`. Give the registered handler a named query value and a header
   value, then pass one to the read operation and the other to logging. Check the outer file operand, inner
   source identifier and helper transfer in byte order. Test imported and qualified forms and a renamed helper.
   A fixed literal has no request source. Shadowed types, an unrelated reader and an unproved overload must
   never yield a verified filesystem contract. Show the applicable gap or unresolved state.
2. In `TestJavaPathBoundaries`, swap two callers at equal counts. Verify the second caller cannot inherit the
   first caller's argument. Compare preceding and subsequent logging with the parent on the supported prefix.
   Exercise comments, wide arguments, malformed syntax, a guarded branch and exhaustion. Preserve existing
   bounds. Skip no unsupported expressions to manufacture reachability. Reuse the per-file expansion budget.
3. In `TestJavaPathSelection` check the Java HTTP selector, correct file slot, path transform, declared limits
   and guidance in a request preview. Reject a Node-only binding on Java, the Java operation on another language
   and a Java function with no supported dispatch. An unknown guard cannot justify Protected. Exercise the
   existing policy tests, validate both saved readers and compare all unaffected request bytes.
4. Run the common gates. Report existing unsupported forms and the limits of offline verification. Stop before
   activation if contract semantics, source identity, platform assumptions or reader support remain ambiguous.

**Implementation brief.** In the assigned checkout, first prove the nested argument boundary without enabling
the family, then add the local adapter, then serialize catalog selection, guidance, receipt checks and coverage.
Return failing and passing controls to the lead for the run log. No open question blocks the inert trial.

- [ ] Each supported use retains the exact file operand and caller in the report and preview.
- [ ] Independent review, both readers, prior language controls and CI pass. The owner accepts the binding.

## Implementation and review change log

Initial contract for one Java path operand. No implementation or measured detection result yet.
