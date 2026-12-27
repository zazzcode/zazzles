# Java script source

## Outcome and dependencies

In a supported [HTTP handler](java-http-context.md), distinguish a request field used as script
source from a fixed script, a data argument and [template source](java-template.md).
The first binding uses an instance field with a declared interface. An engine parameter does
not become a route input. The [redirect contract](java-redirect.md)
is pending in [#694](https://github.com/zazzcode/zazzles/pull/694). Use the traversal from
[the pending implementation in #709](https://github.com/zazzcode/zazzles/pull/709)
after it passes its own gates. The contract alone enables no coverage.

Read [code injection](../../../docs/scan/analysis/code-injection.md#verified-operations),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [the two readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

JS/TS distinguishes a global evaluator or imported VM from its data context. Python
resolves the built-in evaluator and compiler. PHP recognizes language constructs such as
`eval`. All three retain a path to the code operand. Java has no corresponding global
evaluator here. The declaration of the receiver supplies the interface and the string
argument supplies the script. A context object or binding name cannot replace that path.

1. Find a call that passes a string as the sole argument to a method on a declared receiver.
   Preserve its input, argument and target before deciding the operation. Test the same rule on
   the Java scripting interface, an expression evaluator declared by a different library and
   an invented engine with the same method. Change field and helper names. An `eval` spelling alone
   cannot tell whether the argument is script source. Keep a located gap for unresolved candidate
   calls. No claim can be decided from a name.
2. The [Java 21 scripting interface](https://docs.oracle.com/en/java/javase/21/docs/api/java.scripting/javax/script/ScriptEngine.html#eval(java.lang.String))
   identifies the string in `javax.script.ScriptEngine.eval(String)` as script source. This works
   across implementations. The declaration does not establish an installed engine, language,
   sandbox, privileges or actual execution. Other overloads and chained receivers are outside
   this binding. Do not infer a restriction from an engine or method name.
3. Extend the existing per-class field collection once. Preserve every shadowing name and all
   logger checks. Accept a unique, non-array, final instance field declared with a qualified
   type or unambiguous explicit import. Retain its declaration, the import when used and the
   call. An identifier can refer to that field only if no parameter hides it. An explicit
   `this` resolves the instance field. Reject static callers, inherited or ambiguous members,
   wildcard imports, local type collisions, aliases and unsupported statement prefixes.
   Keep the syntax and excerpt bounds. Never infer initialization, runtime type or dispatch.
4. Retain the invocation, the actual and formal lists at one non-overridable helper call and the
   source of the exact query or header. A fixed helper actual stays fixed. Record each input
   before noting the current call as a prior use. Preserve uncertainty from earlier operations
   on the same field. A different field cannot inherit it. Reuse the bounded prior-call and
   evidence machinery. Leave all older uses, their order and budgets intact.
5. Require `code_execution_candidate`, `CodeFacts`, execution context `server`, one `code` slot
   and the verified Java API together. Keep the shared questions. Selection must reject an
   otherwise valid Java operation with the template kind or context. A family language list
   alone cannot advertise both claims. Keep the template row unchanged until its own binding.

## Scope and ownership

One implementation PR, estimated at 21–29 counted files. The dedicated reader implementer owns
the first row. The lead integrates the rest, including any assigned tests. Preserve `parse.HoldsUse`.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/code.go`, `scan/internal/langjava/code_test.go` | Prove the script operand and emit the common facts. |
| Edit or add | `scan/internal/langjava/logging.go`, `scan/internal/langjava/invocation.go`, `scan/internal/langjava/fields.go`, `scan/internal/langjava/fields_test.go` | Reuse one field index, including shadows and earlier calls. |
| Edit | `scan/internal/analysispacks/code_redirect.go`, `scan/internal/analysispacks/families.go`, `scan/internal/analysispacks/families_test.go`, `scan/internal/analysispacks/select.go`, `scan/internal/analysispacks/code_redirect_test.go` | Bind the Java contract, guidance, entry and kind. Preserve earlier component identities. |
| Add | `scan/internal/analysispacks/java_code_test.go`, `scan/internal/judge/java_code_request_test.go`, `scan/internal/pipeline/java_code_test.go`, `agent/cli/scan_java_code_test.go` | Exercise selection, preview, mixed entries and real bundles. |
| Edit or add | `internal/scanreceipt/java_code.go`, `scan/internal/analysis/saved_evidence.go`, `agent/internal/codescan/wire_indices.go`, `agent/internal/codescan/wire_protection.go` | Share the saved association check across the two native representations. |
| Edit | `scan/internal/report/docs_lists_test.go`, `docs/scan/analysis/code-injection.md`, `docs/scan/detection-capabilities/code-injection.md`, `docs/scan/detection-capabilities.md`, `docs/scan/running-scans.md`, `.zazz/architecture/analysis-packs.md` | Publish the verified operation and its limits. Regenerate both tables. |
| Update | `.zazz/specifications/scan/java-code.md`, `.zazz/specifications/spec-index.md`, `.zazz/learnings/scan-adding-new-language/README.md` | Record the verified scope, results and lessons after the contract lands. |

## Acceptance and implementation

1. Start with failing `TestJavaCodeSource` and `TestJavaFieldReceiver`. Trace a header and query
   in reversed caller order to a shared helper, then swap actuals at equal totals. Assert exact
   UTF-8 byte ranges, digest, call identity, source, field, transfer and terminal operand. Include
   comments, repeated calls, a fixed sibling, an unrelated receiver, a hidden field and each
   rejected shape above. No project code or script is executed.
2. In `TestJavaCodeSelection`, reject a foreign contract, entry, kind or context in each direction.
   Require the actual `code-components-v2` questions in `TestJavaCodeRequest`. Check source,
   binding, callable, control flow and `code_operand` in the offline preview. Test supplied
   answers for a complete raw path and a missing or earlier check. An incomplete path cannot
   support protection. Keep existing request bytes and rule wording for other selections.
3. In `TestJavaCodeEntries`, exercise all [common selection modes](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   In `TestJavaCodeReceipts` change the owner, digest, API, operation, execution context,
   dependency and operand citation independently. Both readers must accept the original and
   reject the mutations in paired and standalone forms. Verify class and family rows separately.
4. Run `go test -count=3 -run '^TestJava(Code|FieldReceiver)' ./scan/internal/... ./agent/cli`
   and the common gates. Measure nodes, allocations, time and preview bytes at 1, 32 and 128
   repeated helper calls. Verify a single field collection per class. Exercise budget exhaustion
   with older operations before and after the new call. Compare saved uses and previews directly.

The lead records failures and adjustments in the local run log. Stop on missing caller evidence,
a changed legacy result, reader disagreement or an unexplained work increase. Revert the writer,
association checks and support claim together. Complete fresh independent passes and green CI.
The owner merges. No open design choice blocks the inert tests.

- [ ] Script source, input, field and caller proved independently.
- [ ] Both readers, prior languages, mixed entry checks, independent reviews and CI passed.

## Change log

Initial contract. The sibling template claim keeps its own operation, context and acceptance tests.
