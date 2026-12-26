# Java process launch arguments

## Capability and limits

Plan a binding for one launch with an inline Java string array. An existing
[HTTP handler](java-http-context.md) or its one supported same-class helper supplies the strings.
Keep the executable, each argument and any evidence of an interpreter separate. No code in the
fixture is executed. Require independent verification of the Java API semantics and platform
assumptions before enabling the binding.

Follow [command analysis](../../../docs/scan/analysis/command-injection.md),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
and [the common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).

## Decisions

1. First prove a receiver, a launch operation and an ordered vector of simple strings. For the structural
   test use the same vector on three unrelated types, including a made-up one. They have the same input
   positions. Their method names alone confer no launch semantics. Apply the existing command family rule
   for verified operations. A Java standard library binding supplies the missing overload, timing and
   platform assumptions. Use the direct `Runtime.getRuntime().exec(new String[]{program, item})` form.
   First resolve the vector without relying on the type name. Preserve a visible gap for a plausible
   launch without a verified contract. Neither a project method nor the general array syntax specifies
   how the external API interprets the vector. Require an unambiguous type and receiver on both calls.
   Start with an explicit import of `java.lang.Runtime` or its fully qualified name. Reject shadowing, uncertain imports, other
   overloads and unsupported expressions. Constructing a process builder supplies no launch evidence.
2. Follow the [existing facts](../../../scan/internal/analysis/command.go). Keep array position zero as
   executable and later arguments at their original index. Compare PHP's process vector and Python's
   sequence with the separate JS executable and argument array before choosing slots. Verify the
   single-array contract. Keep API shell mode distinct from effective interpreter use. A literal list
   alone cannot establish either safe arguments or command interpretation. Leave unmodeled interpreters
   uncertain. Keep the POSIX assumption visible. Defer Windows, mutable arrays, string overloads,
   environment, working directory, builders and cross-file flow.
3. Reuse the [invocation walk](../../../scan/internal/langjava/invocation.go). Preserve the earlier call
   on a shared HTTP input when it can affect the launch. A simple literal in one role must not acquire
   the source of another. Charge repeated helper visits. A new expression cannot spend work already
   needed by earlier bindings or restore an unrelated traversal after its stopping point.
4. Keep the existing command protocol. A verified Java contract has a Java owner and HTTP entry. Reject
   a Java source using another language's contract and vice versa. Inspect the two generated classes,
   including [argument injection](../../../docs/scan/detection-capabilities/argument-injection.md).
   If either class cannot be supported, keep activation off until the class table can state the narrower
   scope. Do not alter shared questions or an earlier language's request to make a new case pass.

## Files and ownership

One binding, estimated at 18–28 files. The dedicated Java implementer owns the first row. The lead owns
the remaining edits. Confirm the integrated traversal and collector before starting.

| Change | Repository paths | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/command.go`, `scan/internal/langjava/command_test.go` | Resolve a launch and retain the ordered operands. |
| Edit | `scan/internal/langjava/invocation.go`, `scan/internal/langjava/invocation_test.go` | Bound continuation and preserve other operations. |
| Edit | `scan/internal/analysispacks/command.go`, `scan/internal/analysispacks/families_test.go`, `scan/internal/analysispacks/select.go`, `scan/internal/analysispacks/families.go` | Bind the Java contract and isolate selection. |
| Add | `scan/internal/analysispacks/java_command_test.go` | Check selection and existing digests. |
| Edit | `scan/internal/guidelines/command.go`, `scan/internal/guidelines/command_test.go` | Load Java guidance for this family. |
| Add | `scan/internal/guidelines/command_java.md` | Identify vector semantics and uncertainty. |
| Add | `scan/internal/pipeline/java_command_test.go`, `scan/internal/judge/java_command_request_test.go`, `agent/cli/scan_java_command_test.go` | Exercise mixed selection, previews and both readers. |
| Edit | `scan/internal/report/finding_types.go`, `scan/internal/report/findings.go` | Describe the Java launch only in a report that retains one. |
| Edit | `docs/scan/detection-capabilities.md`, `docs/scan/running-scans.md` | Regenerate and inspect both tables. |
| Edit | `docs/scan/analysis/command-injection.md`, `docs/scan/detection-capabilities/command-injection.md`, `docs/scan/detection-capabilities/argument-injection.md` | Describe only verified coverage. |
| Edit | `.zazz/architecture/analysis-packs.md`, `.zazz/specifications/scan/java-command.md`, `.zazz/specifications/spec-index.md` | Record the binding, decision and checks. |

## Acceptance

1. Start with a failing `TestJavaCommandVector`. Use an inert array with one request-derived executable,
   then a fixed executable and one request-derived argument. Swap two parameters without changing totals.
   Verify all slots, original source, UTF-8 byte offsets, call spans, transfers and caller IDs. Test a repeated
   helper and reversed declarations. Include an all-fixed control, a shadowed type, an unrelated method,
   an unresolved expression and an unstarted builder. Require no fabricated launch.
2. In `TestJavaCommandRequest` verify source, binding, invoked callable, control flow, operands and execution
   configuration in the actual offline preview. Exercise explicit interpreter handling separately. A preceding
   unclassified check, a missing argument or an uncertain launch cannot support a conclusive finding.
   Exercise both command and argument questions. Require the same request bytes on unaffected bindings.
3. In `TestJavaCommandSelection` check the language and entry in both directions. Verify mixed browser and
   server inputs, browser-only and logging-only controls. In `TestJavaCommandReceipts` change the owner,
   source digest and operand index separately. Both readers must accept the original and reject the mutations.
4. Check the report glossary in `TestJavaCommandReceipts`. A selected Java launch must name the
   single-array form and its limits. A logging-only or browser-only selection must keep its old wording.
   Compare the glossary and report digests of the existing languages with the unmodified base.
5. Run `go test -count=3 -run '^TestJavaCommand' ./scan/internal/... ./agent/cli` and the common checks.
   Record steps, allocations, elapsed time and preview bytes at 1, 32 and 128 calls. Test exhaustion with a
   known operation before and after. Stop for a lost earlier result, an unbounded walk or a reader mismatch.

## Implementation brief and completion

Check the integrated base and file map. Start with the failing vector test. On the invocation,
use a bounded `recordCommand(m, call)` to read the array and construct `analysis.CommandFacts`
only for the verified overload. Supply the existing command guidance reader with a Java document
describing the vector, platform and limits. Check the generated descriptors and their compiled owner.
Then verify the request and saved bundle before documenting the binding. The lead owns the append-only
local run log and integration. No open design choice blocks the inert tests. Revert the reader,
selection and guidance together.

Record failed trials and evidence before integration. Use inert source and no paid calls. Verify generated tables
with `go test ./scan/internal/report -run TestGeneratedLists` after regeneration. A fresh reviewer checks
both axes on every pass. Merge belongs to the owner.

- [ ] Receiver, launch and vector semantics verified against the product contract.
- [ ] Both readers, prior languages, review passes and CI passed.

## Implementation and review change log

Initial proposal. No Java command coverage is enabled by this specification.

The first review added a report glossary check after selection. The two generated tables do not control that text.
