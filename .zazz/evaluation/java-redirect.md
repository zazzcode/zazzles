# Java servlet redirect verification

The [contract](https://github.com/zazzcode/zazzles/blob/22a3839d653bd7aab068696c5286f96bfd765184/.zazz/specifications/scan/java-redirect.md)
and its index entry belong to [#694](https://github.com/zazzcode/zazzles/pull/694).
This implementation follows the traversal in [#703](https://github.com/zazzcode/zazzles/pull/703).
Keep the implementation behind both changes. Revert its handler, reader, selection, saved
checks and support claim together.

## What establishes a redirect

An invented response, a project reply type and an unrelated HTTP response all preserved the
declaration, receiver and string association in `TestJavaRedirectDeclaredReceiver`. The call
spelling alone established no redirect. The [single-string servlet contract](../../docs/scan/analysis/open-redirect.md#java-servlet-destinations)
identifies the operation, status and destination. JS and TS have verified response methods,
Python has response constructors and PHP can set a Location header. A header write needs its
own status evidence. The Java binding makes no such inference.

An explicit response parameter now permits some HTTP handlers that previously had an unsupported
signature. Their work runs after the older traversal phases. A trial that visited those handlers
immediately lost an existing log under the per-file limit. `TestJavaRedirectBudget` checks earlier
work and source order across logs, reads, statements, launches and redirects. A direct servlet
call requires no helper expansion. Each helper invocation pays for its declaration and body.

## What changed during verification

- Matching every method name containing “redirect” produced a spurious gap on a counter
  and a same-class helper. Requiring the declared response and the exact operation keeps
  the helper distinct. The boundary test also rejects inherited types and an extra response.
- The first preview test looked inside the evidence for the questions. The envelope carries
  them separately. Checking the actual answers then exposed an unnecessary question about
  the request's own path. The invocation identifies a named header or query field by its
  exact origin evidence. Missing or conflicting evidence keeps the origin uncertain. Explicit
  input facts still take precedence. No question, answer or verdict rule changed.
- Both standalone readers accepted a changed API identity. Both paired readers also accepted
  a changed library. Each reader now verifies the identity, destination reference and cited
  span. The regression changes each association separately in standalone and paired reports.
  No schema change was needed.

## Checks and ownership

The [handler](../../scan/internal/langjava/http.go) uses the existing parameter and name limits.
The [invocation](../../scan/internal/langjava/invocation.go) transfers the receiver separately.
The [file traversal](../../scan/internal/langjava/source.go) preserves the older phases.
The extra paths beyond the planned list are the traversal, the order test, the shared selection
control, the [origin check](../../scan/internal/judge/destination_start.go) and the
[shared receipt check](../../internal/scanreceipt/java_redirect.go) with its two callers.
The handler and invocation tests live alongside the new reader. The contract and index stay
in their own PR.

```sh
go test -count=3 -run '^TestJavaRedirect' ./scan/internal/... ./agent/cli
go test -count=3 -run '^Test(DestinationStart|Redirect)' ./scan/internal/judge
go test -count=1 -run '^TestGeneratedLists$' ./scan/internal/report
go test -run '^$' -bench '^BenchmarkJavaRedirectRepeated$' -cpu=1 -benchmem -benchtime=200ms -count=5 ./scan/internal/langjava
go test -run '^TestJavaRedirectGrowth$' -v -count=1 ./scan/internal/judge
```

The PR records the raw benchmark and offline preview output at the tested revision. The growth
test checks distinct callers and uncertainty on repeated uses. The evidence comes from inert
fixtures and compatible saved results. No application ran and no model judged these examples.
Accuracy remains unmeasured.

A project type in the same compilation unit can contradict even a fully qualified
response name. Read the package once and check it against the declared type.
An unrelated package can still use the real interface by its qualified name.
This file-local check cannot establish which types other source files supply.
Resolve local helpers before recording an unresolved receiver. An exact-name
helper can contain a verified operation or no redirect at all.

Both saved readers project native evidence into the same check for the API,
destination, final transfer and completeness citation. The request tests check
the envelope and questions, evidence and supplied answers separately.

A second review found that the project type might own a nested member.
Strip the compilation unit's package only at a segment boundary. The first
remaining identifier can name a local type, even when more identifiers follow.
Test one and two levels of nesting, a conflicting interface, partial package and
type names, both declaration orders, explicit imports and qualified parameters.
An unresolved operation keeps its gap.
