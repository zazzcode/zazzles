# Java template source

## Outcome and dependencies

Identify a named query or header used to compile a template in a supported
[Java HTTP handler](java-http-context.md). Keep render data, template names, script source
and browser output separate. Use the reviewed field collection and invocation evidence from
[Java script source](java-code.md#decisions). Reuse its field and shadowing checks in full.
The script implementation must pass first. This contract adds no language claim by itself.

Follow the [template rules](../../../docs/scan/analysis/code-injection.md#server-side-template-injection),
[general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[analyzer checklist](../../standards/analyzers.md#bind-another-language),
[common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [both readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

The JS/TS reader follows imported compilers such as Handlebars. Python distinguishes
a Jinja template constructor from render data. PHP recognizes a Twig environment that
creates a template. Each binds the source string independently of the later render
context. In Java the field supplies the compiler type. A resource lookup on the same
field has no inline source counterpart. Keep Python, PHP and JS/TS output links tied
to their own invocations.

1. Trace a supplied string to a template compiler before resolving the provider. Compare
   inline source, resource lookup and a value supplied only to rendering. Exercise the
   argument and receiver rule on Handlebars, a different compiler such as Mustache and an
   invented package. Preserve the same transfer when the compiler spelling changes.
   A name or a single string cannot prove that the string is the template itself.
2. The [Handlebars Java API](https://experienceleague.adobe.com/en/tools/aem-api-documentation/6-5/javadoc/com/github/jknack/handlebars/Handlebars.html)
   distinguishes `com.github.jknack.handlebars.Handlebars.compileInline(String)` from
   compilation of a named resource. Its [Template interface](https://github.com/jknack/handlebars.java/blob/master/handlebars/src/main/java/com/github/jknack/handlebars/Template.java)
   receives data later. Require the one-string inline operation on the verified field.
   Retain a located gap on an unresolved inline call. Exclude other overloads, a file
   location passed to `compile`, a render context passed to `apply`, and constants.
   Never infer helper availability, sandbox policy, rendering, execution or HTML output.
3. Emit `template_injection_candidate` under the `code` family with execution context
   `template_engine`, operand `code` and the template contract. Keep a distinct source
   witness, operation, helper call, input and API. A template compile alone supplies no
   script or XSS claim. Keep actual XSS links in the existing languages unchanged.
   Preserve the selection and request bytes of the script implementation. If the existing
   language guidance is insufficient, add precision to the template operation component.

## Scope and ownership

One implementation PR, estimated at 16–24 files on the validated script implementation.
The dedicated template implementer owns the first row. The lead owns integration and review.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/template.go`, `scan/internal/langjava/template_test.go` | Establish the inline operation and its exact source position. |
| Edit | `scan/internal/langjava/code.go`, `scan/internal/langjava/invocation.go` | Reuse verified receiver and path evidence without merging the two claims. |
| Edit | `scan/internal/analysispacks/code_redirect.go`, `scan/internal/analysispacks/select.go`, `scan/internal/analysispacks/code_redirect_test.go`, `internal/scanreceipt/java_code.go` | Enforce kind, context, API and operation together in selection and saved records. |
| Add | `scan/internal/analysispacks/java_template_test.go`, `scan/internal/judge/java_template_request_test.go`, `scan/internal/pipeline/java_template_test.go`, `agent/cli/scan_java_template_test.go` | Test both directions of the claim boundary and both readers. |
| Edit | `scan/internal/report/docs_lists_test.go`, `docs/scan/analysis/code-injection.md`, `docs/scan/detection-capabilities/template-injection.md`, `docs/scan/detection-capabilities.md`, `docs/scan/running-scans.md`, `.zazz/architecture/analysis-packs.md` | Regenerate the tables and describe only verified compilation. |
| Update | `.zazz/specifications/scan/java-template.md`, `.zazz/specifications/spec-index.md` | Record evidence, limitations and status after the specification lands. |

## Acceptance and implementation

1. Start with failing `TestJavaTemplateSource`. Use a direct call and two routes calling
   one private helper. Reverse callers and swap two arguments without changing counts.
   Verify field binding, imports, UTF-8 spans, source digest, exact operand, caller IDs and
   helper arguments. Cover all exclusions above, a shadowed field, a fixed helper actual,
   unresolved calls and an earlier check on the same field versus another field.
2. In `TestJavaTemplateSelection` reject script and template contract exchanges, the wrong
   execution context and a Java API on every other language. In `TestJavaTemplateRequest`
   inspect the actual three `code-components-v2` questions, template-specific semantics,
   binding, invocation, control flow and source-to-operand path. With supplied answers,
   prove an incomplete path cannot produce protection. A script sibling keeps its request.
3. In `TestJavaTemplateEntries` run the common HTTP, mixed UI, filtered and worker checks.
   In `TestJavaTemplateReceipts` use a real CLI pair and the standalone report. Mutate the
   owner, source digest, context, operand citation, API and kind independently. Require
   both readers to reject the exchanged records, including exchanges at equal totals.
   The supported template class now includes Java. The script class and family keep their
   earlier languages. Compare existing request bodies, reports and XSS links.
4. Run `go test -count=3 -run '^TestJava(Template|Code)' ./scan/internal/... ./agent/cli`
   and the common gates. Measure charged work, allocations, elapsed time and preview bytes
   at 1, 32 and 128 calls. Interleave script, template and older operations at the work limit.

Keep the existing containment function. Use only inert source and compatible saved evidence.
Record failures before fixing them. Stop on any changed prior binding, lost association or
reader disagreement. Roll back template selection and its producer together, preserving
the script binding. Independent reviews and green CI precede owner merge.

- [ ] Inline template source distinguished from render input, resource lookup and script.
- [ ] Both readers, compatibility, measured cost, independent review and CI passed.

## Change log

Initial contract. No unresolved choice blocks an offline test.
