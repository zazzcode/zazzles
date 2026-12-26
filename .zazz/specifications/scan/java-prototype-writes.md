# Prototype writes in a project with Java

## Decision

Keep the [prototype-write analyzer](../../../docs/scan/analysis/prototype-pollution.md) limited to JavaScript
and TypeScript. Its claim concerns a write through keys to `Object.prototype`. A Java map update does not
establish that operation. A project can contain both. Choose the analyzer from the language and entry of
the actual operation. A Java handler, a browser action and a JavaScript service can share a repository
without sharing a call.

This is the applicability check in the [Java rollout](../../project/scan-language-foundation.md#java-analyzer-rollout).
It exercises the [binding checklist](../../standards/analyzers.md#bind-another-language) without enabling a binding.
Keep the existing family, question protocol, inputs and saved format. Exclude embedded script engines, generated
scripts and cross-language links. Keep [Java entry coverage](java-http-context.md) unchanged.

## Files and ownership

One test and documentation change, estimated at four to six files. A dedicated implementer owns
`scan/internal/pipeline/java_prototype_test.go`. The lead owns this contract, the
[specification index](../spec-index.md), the [coverage page](../../../docs/scan/detection-capabilities/prototype-pollution.md)
and the [language lessons](../../learnings/scan-adding-new-language/README.md). A fresh reviewer checks the
positive and negative controls together. No production edit, generated table update or new dependency is planned.

## Acceptance

1. Build an inert Java HTTP fixture with a bound string used as a map key. Include an existing logging
   operation after the map update. Check the handler, log source and operation as positive evidence that
   the file was followed. Require zero prototype-write records. Exercise both the direct form and a helper.
2. Use an existing supported JavaScript server write with a request-derived key. Repeat with TypeScript.
   Before adding Java, require exactly one prototype-write record with a selected component digest, no
   selection failure and the expected source, key operand, sink and caller. Compare that complete record
   before and after adding Java. Check Java-only, script-only and full selections with one, two and default
   workers. Keep external browser files in the [existing UI checks](../../../scan/internal/pipeline/web_ui_test.go).
   A browser action alone is outside the prototype-write entry set.
3. Starting with that valid script record, change the operation file to a Java file in a separate copy.
   Require `analysispacks.Select` to reject it for the language. Check the original again. A malformed
   record rejected for missing evidence would not prove this boundary. Compare the supported languages
   in the catalog with the coverage page.
4. Demonstrate test sensitivity with an offline overlay that breaks the expected language boundary or
   loses the script record. Run `go test -count=3 -run '^TestJavaPrototype|^TestWebUIContexts' ./scan/internal/pipeline`
   and the [common regression checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   Record which comparisons ran. No new request, writer, reader or traversal is introduced. A change in an
   existing report or request requires investigation before delivery.

## Implementation and review

Start with the positive controls and the failing overlay. Keep temporary probes local. Use the public pipeline,
existing fixture helpers and a copy of the selected record. Keep Java and script source separate. If the
catalog accepts Java or the mixed scan loses a script use, preserve the failing case and revise this plan before
changing production code. Use inert source only. No applications, downloads or live model requests.

- [x] The lead verified both script extensions and both Java cases, including the sensitivity check.
- [ ] Documentation, both independent review axes and CI passed. The owner decides whether to merge.

## Change log

Initial contract. The existing analyzer stays available to supported scripts in mixed projects.

The mixed fixture uses the script handler body and its source span. The current script reader leaves the
inline handler name empty. Checking the name failed for both extensions. The test checks the handler,
route, file and operation directly. Its full record comparison also checks the ID. The two Java logs
use different query keys to expose a swapped binding.

The lead repeated both failing overlays on the original base. Bypassing the language guard failed the
rejection check because selection reached the missing Java language component. Omitting the nested write
failed the one-record check for both file types. The unchanged pipeline passed three runs.
