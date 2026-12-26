# Java path handling

## Capability and scope

Trace a bound string input to a file-read operand in a supported [Java HTTP handler](java-http-context.md)
or one existing same-class helper. Begin with the inert expression `Files.readString(Path.of(value))`.
Prove both bindings before recording the operation. A field name, a string argument or a method named
`readString` alone says nothing about the role of the value.

Follow [the Java sequence](../../project/scan-language-foundation.md#java-after-the-first-logging-binding),
[the path analysis](../../../docs/scan/analysis/path-traversal.md#what-is-verified),
[language binding](../../standards/analyzers.md#bind-another-language) and
[the common gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
One PR. Keep the path protocol and its common evidence types.

## Implementation files

The Java implementer owns the first row. Test owners cover pipeline, preview and CLI receipts.
The lead integrates shared files and documentation.
Recheck the map against the integrated base before editing. Record any change of scope here.

| Action | Repository files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/path.go`, `scan/internal/langjava/path_test.go` | Implementer extracts and tests the path operand. |
| Edit | `scan/internal/langjava/invocation.go`, `scan/internal/langjava/invocation_test.go` | Lead bounds expression handling and checks continuation. |
| Edit | `scan/internal/langjava/source.go` | Record wildcard imports and Unicode escapes once per file. |
| Edit | `scan/internal/langjava/logging.go`, `scan/internal/langjava/logging_test.go` | Share the class field index and bounded helper evidence with logging. |
| Edit | `scan/internal/analysispacks/families.go`, `scan/internal/analysispacks/select.go` | Restrict Java activation to the supported operation and HTTP dispatch. |
| Edit | `scan/internal/analysispacks/families_test.go` | Pin the explicit Java family set. |
| Edit | `scan/internal/analysispacks/path.go`, `scan/internal/analysispacks/path_descriptors.go` | Register the verified read contract, operand and assumptions. |
| Edit | `scan/internal/guidelines/path.go` | Load Java guidance only for this binding. |
| Add | `scan/internal/guidelines/path_java.md` | Describe the read and path transform. |
| Add | `scan/internal/analysispacks/java_path_test.go` | Check selection and exclusions across languages. |
| Add | `scan/internal/pipeline/java_path_test.go` | Test mixed selection, filters and workers. |
| Add | `scan/internal/judge/java_path_request_test.go` | Compare request evidence, guidance and bytes. |
| Add | `agent/cli/scan_java_path_test.go` | Generate CLI pairs and exercise both readers. |
| Edit | `scan/internal/report/finding_types.go`, `scan/internal/report/findings.go` | Describe the bounded read only in reports with the Java operation. |
| Edit | `docs/scan/detection-capabilities.md` | Regenerate the class table and explain the Java scope. |
| Edit | `docs/scan/analysis/path-traversal.md`, `docs/scan/detection-capabilities/path-traversal.md` | Document verified forms and exclusions. |
| Edit | `docs/scan/running-scans.md` | Regenerate the family table and explain the Java selection. |
| Edit | `.zazz/architecture/analysis-packs.md` | Identify the enabled Java binding in the catalog map. |
| Edit | `.zazz/specifications/scan/java-path.md`, `.zazz/specifications/spec-index.md` | Record verification and status. |

After activation, the lead runs `go test ./scan/internal/report -run TestGeneratedLists -update` and checks
both tables and the Java scope paragraphs. The class inherits the family languages in
`scan/internal/report/docs_lists_test.go`. Keep that rule. Require `go test ./scan/internal/report -run TestGeneratedLists`
to pass without an update. Verify that the rendered path coverage names the Java read without implying Java writes.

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
   first caller's argument. Keep preceding logging identical to the parent. In a separate
   straight-line fixture, bind `@RequestParam("token") String message` and `@RequestHeader("file") String file`.
   Follow `Files.readString(Path.of(file))` with `LOG.info(message)` on a verified logger. The parent stops
   at the nested call and records zero subsequent logs. Require one path use of `file` and one subsequent
   log of `message` from `token` after the change. Replace the read with `Files.readString(other(file))`.
   Both versions must stop with zero path uses and zero subsequent logs.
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

- [x] Each supported use retains the exact file operand and caller in the report and preview.
- [ ] Independent review, both readers, prior language controls and CI pass. The owner accepts the binding.

## Implementation and review change log

Initial contract for one Java path operand.

Pinned logging before and after the nested call and mapped implementation files.

Assigned the generated class and family tables to the lead and added a finding coverage check.

### 2026-12-26 · Independent path binding

The reader and family depend on the Java HTTP context. They do not depend on method registration.
Use the reviewed analyzer contracts as the parent while the registration change has a review hold.
The original reader stopped at the nested file read in all four positive boundary tests.
The corresponding controls for unrelated calls, assignments and branches already stopped as intended.
Keep the single helper evidence limit consistent with the logging binding.

### 2026-12-26 · Reader and report checks

`TestJavaPathOperand` verifies the NIO types, the complete outer argument, the inner identifier and
the helper transfer. The reader reuses the field index and helper evidence from logging. Unsupported
qualifiers, wildcard imports, Unicode preprocessing and inherited names stay outside this binding.
No classpath or package-wide type resolution is implied. `TestJavaPathBoundariesCallers` swaps both
argument positions and declaration order without changing the use count.

`TestJavaPathRequest` checks all five evidence roles, the caller, the source chain, the read contract,
guidance and the path-object conversion. An unclassified guard still needs evidence. In three offline
previews the same request occupied 14,755 bytes. `TestJavaPathReceipts` checks a real CLI pair and
both readers, including an owner change, a wrong source digest and an invalid operand reference.

Changing the shared glossary changed the report digest in all four earlier languages. Use the report's
own copy and add the Java description only for a recorded read. Keep the historical fixtures intact.
`BenchmarkJavaPathRepeated` charged 71, 2,272 and 9,088 nodes for 1, 32 and 128 helper calls. The last
case used a median 23,157 allocations in five runs. These inert checks do not measure judgment accuracy.

### 2026-12-26 · Preserve earlier evidence

A caller can check an input before reaching the read. An earlier call with that input now supplies
control-flow evidence, even when the helper uses a second name for the same argument. The effect stays
unknown and `java_path_prior_call` blocks a conclusion. `TestJavaPathPriorCall` checks real source,
the offline request and both optimistic and unprotected answers. Calls on another input stay separate.

On 4,000 helper calls, immediate path expansion dropped the last log. The original traversal now finishes
before nested reads consume the remaining file budget. Resume the interrupted prefixes in source order.
`TestJavaPathLateLog` checks both logs, partial reads and the limit gap. A report without a read keeps
its earlier limitations. Logging-only JSON and SARIF matched byte for byte. Only the renderer binary
digest changed in HTML. All four logging previews and their caller and candidate IDs matched.

Five single-CPU trials of `BenchmarkJavaPathRepeated` compared the same inert helper calls with the
parent `54d9e10fe`. Times and allocations are medians per file. Each side emitted one logging use with
10,051 preview bytes. The parent emitted no path uses. The revised reader emitted one per call.
Repeated calls have more context because the earlier call remains visible.

| Calls | Nodes before / after | Microseconds before / after | Allocations before / after | Path preview bytes before / after |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 40 / 71 | 300 / 368 | 1,075 / 1,172 | 0 / 14,433 |
| 32 | 1,280 / 2,272 | 900 / 1,990 | 3,966 / 7,174 | 0 / 509,627 |
| 128 | 5,120 / 9,088 | 2,930 / 6,603 | 12,895 / 25,708 | 0 / 2,043,131 |

### 2026-12-26 · Input identity and filtered coverage

Within one invocation, different parameters can name the same HTTP input. For the earlier-call check
compare the query key exactly or the header name without regard to case. Keep query and header roles
separate. Retain the exact parameter and transfers that supplied the read. Keep one earlier witness per
input, including an identifier used as a receiver. For a long call, preserve the input identifier,
the method name when it fits, and a blocking excerpt-limit gap.

`TestJavaPathPriorCall` exercises duplicate bindings, header case, distinct roles and long calls through
the offline policy. `TestJavaPathCoverage` compares a read, a log and browser-only selection. The runner
executes before the user filters a report, so leave its limitations unchanged. The report glossary alone
adds the read description for a selected read. This removes `operation_function.go` from the change.

### 2026-12-26 · Repeated reads after a long call

Capture the method node while visiting the earlier call. Looking up the name in each read can scan
the same comments again. An offline counter on a call with 32,000 comments found 1, 32 and 1,024
name lookups for 1, 32 and 1,024 reads. The revised traversal does one in each case. The 1,024 reads
still charge 25,600 nodes. With comments before the method name, two runs took 594 and 542 ms
before the change and 115 and 113 ms after it. Times vary with machine load.
`TestJavaPathRepeatedPrior` checks both comment positions. Each read retains the method, input,
unknown effect and both blockers.
