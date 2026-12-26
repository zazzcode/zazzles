# Java redirect destinations

## Capability and limits

Bind a destination to the existing [redirect question](../../../docs/scan/analysis/open-redirect.md#verified-operations)
in a supported [HTTP handler](java-http-context.md) or its one same-class helper. A response object
provides the operation. A query or header string provides the destination. Keep both declarations.
This contract enables no Java coverage by itself.

Read [the general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[language binding](../../standards/analyzers.md#bind-another-language), [the two readers](../../architecture/saved-results.md#the-two-readers)
and [the common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
Use the existing [redirect facts](../../../scan/internal/analysis/interpreter_redirect.go) and
[selector](../../../scan/internal/analysispacks/select.go).

## Decisions

1. Look for a call on a declared response with one destination. First trace the receiver and
   the string argument independently on three different response types, including an invented one.
   Record the limits of a match by name. A declaration in the project or a method called
   `recordRedirect` does not establish an external redirect. A package spelling cannot establish
   that its implementation is absent. Without a proved operation or proved external provenance,
   keep a visible gap. Withhold the cross-language named contract from Java at this stage.
2. Neither a string transfer nor the package name can establish the status and destination
   argument of an overload. For the first precise binding verify the single-string
   `sendRedirect` contract on a parameter declared as `jakarta.servlet.http.HttpServletResponse`.
   Check the API semantics before activation. Require the fully qualified type or its unique
   explicit import and the unshadowed receiver. Preserve the import or qualified declaration
   and the call. Bound this to a source-level contract. Do not infer deployment, response state,
   runtime dispatch or successful navigation. Compare JS/TS response methods, the Python
   response constructor and PHP Location writes. Header inference requires separate status evidence.
3. Accept one unannotated response formal alongside the supported annotated strings. Include
   it in the arity bound and duplicate-name check. Never give it an external input role.
   Preserve the actual position through a private, final or static helper with the same declared
   type. A fixed string in the other position remains fixed. Reject receiver aliases, fields,
   competing imports, inherited or overloaded targets, uncertain types and rewritten parameters.
   Preserve the stopping rule on unsupported statements.
4. A shared method can receive different destinations. Retain the incoming call and each actual,
   formal, field, destination and source span. An earlier operation on the same field can affect
   a later use even if two parameters refer to it. Keep its uncertainty. Never infer a protection
   from a method name. Do not add a related browser or XSS record from the Java call alone.

## Scope and ownership

One implementation PR, estimated at 18–26 files. A dedicated implementer owns the first row.
The lead owns HTTP inputs, traversal, selection, checks and documentation. Include only these changes.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/redirect.go`, `scan/internal/langjava/redirect_test.go` | Bind the declared response, call and destination. |
| Edit | `scan/internal/langjava/http.go`, `scan/internal/langjava/http_test.go`, `scan/internal/langjava/invocation.go`, `scan/internal/langjava/invocation_test.go` | Preserve separate input and response roles through a single helper. |
| Edit | `scan/internal/analysispacks/code_redirect.go`, `scan/internal/analysispacks/families.go`, `scan/internal/analysispacks/families_test.go`, `scan/internal/analysispacks/select.go` | Add the verified operation, Java guidance and entry restriction. |
| Add | `scan/internal/analysispacks/java_redirect_test.go`, `scan/internal/pipeline/java_redirect_test.go` | Verify selection, workers and associations. |
| Add | `scan/internal/judge/java_redirect_request_test.go`, `agent/cli/scan_java_redirect_test.go` | Exercise request evidence and both saved readers. |
| Edit | `docs/scan/analysis/open-redirect.md`, `docs/scan/detection-capabilities/open-redirect.md`, `docs/scan/detection-capabilities.md`, `docs/scan/running-scans.md` | Explain limits and regenerate the two tables. |
| Edit | `.zazz/architecture/analysis-packs.md`, `.zazz/specifications/scan/java-redirect.md`, `.zazz/specifications/spec-index.md` | Record the tested scope and result. |

## Acceptance and tests

1. Begin with failing `TestJavaRedirectDestination`. Use inert handlers with the response first
   and last. Check the receiver and destination, actual argument positions, signature, incoming
   calls, UTF-8 byte offsets and source digests. Repeat through one helper. Swap destinations
   at equal counts and reverse the callers. Require each actual to stay with its own invocation.
   Keep a literal destination, a similar project method, a missing receiver, an unknown type,
   a conflicting import and a second overload as controls. None can earn the verified contract.
2. In `TestJavaRedirectSelection` accept only the verified contract on Java HTTP. Reject it
   on each other language and reject browser, GraphQL, gRPC, function, named and foreign forms
   on Java. Compare unchanged redirect, code, template, upload and deserialization selections.
   In `TestJavaRedirectRequest` check the exact destination, guidance, control flow, invoked
   callable, binding and input in an offline preview. Test a prior check on the same input
   and on an unrelated one, a duplicate HTTP field, a truncated signature and a source gap.
   Incomplete evidence must prevent a protection conclusion.
3. In `TestJavaRedirectEntries` compare file, full, single-route and browser-only selections
   under one, two and default workers with both script extensions. Preserve later logs, reads
   and SQL operations, including at the work limit. In `TestJavaRedirectReceipts` generate one
   CLI bundle. Both readers must accept it and reject changes to owner, source digest and
   destination reference independently for the intended reason. Check old bundles too.
4. Run `go test -count=3 -run '^TestJavaRedirect' ./scan/internal/... ./agent/cli` and the common
   checks. Record steps, allocations, elapsed time and preview bytes for 1, 32 and 128 helper
   calls. Check identical earlier records and previews. Regenerate with
   `go test ./scan/internal/report -run TestGeneratedLists -update` and repeat without the update.

## Implementation brief and completion

Verify the integrated base and file map. Add the failing tests, then the typed formal and its
transfer, then the operand and catalog. Start with `recordRedirect(m, call, args)` on the
invocation. Require the response declaration and one bound value before constructing
`analysis.RedirectFacts`. Check the actual preview and CLI bundle before documenting support.
The lead records trials and failures in the append-only local run log. Stop activation on
unproved semantics, lost associations, changed unrelated requests or reader disagreement.
No open design choice blocks the inert tests. The owner merges. Revert the writer and
selection together with the support claim.

- [ ] Operation, receiver, role and transfer checks pass.
- [ ] Both readers, compatibility, independent review and CI pass.

## Implementation and review change log

Initial contract for the single-destination form. Other overloads and arbitrary header writes are outside it.
