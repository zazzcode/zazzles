# Java GraphQL resolver entries

## Goal and boundaries

Show which Java method a Spring GraphQL field declares as its resolver and
which argument supplies a logged value. Keep the parent type, field, external
argument and Java parameter separate. The source can establish a declaration.
It cannot confirm that the schema is installed, that a bean is active or that
a request arrived. This is the first of two independent protocol bindings.
Implement before [Java unary gRPC](java-grpc.md). The preceding
[response contracts](https://github.com/zazzcode/zazzles/pull/724) are
pending. They add no protocol support.

Read the [common entry model](../../architecture/common-entry-dispatch.md#the-records),
[protocol plan](../../project/scan-language-foundation.md#protocol-work),
[general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[analyzer checklist](../../standards/analyzers.md#bind-another-language),
[request standard](../../standards/decision-model-requests.md),
[Java HTTP context](java-http-context.md), [Java logging](java-logging.md),
[project field list](sensitive-data-fields.md) and
[both saved readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

1. Discover a GraphQL registration without checking a provider's identity.
   A class-level `Controller` mark, one method annotation carrying an explicit
   GraphQL coordinate (`SchemaMapping` with `typeName` and `field`, or
   `QueryMapping` or `MutationMapping` with an explicit field) and named
   `Argument` formals together anchor the declaration. Resolve annotations
   to unambiguous imported or qualified names. Test this rule first on
   three distinct namespaces including one invented library. Require the
   same typed entry, coordinate, source ranges, registration and candidate
   method on all three. A simple `Controller`, field or annotation name
   alone, or a non-GraphQL key/value annotation pair, proves nothing.
   Keep apparent mappings with broken coordinate evidence as located gaps.
   In a declared coordinate with uncertain provider semantics, record
   `java-graphql-declaration` as the registration framework. Use
   `parse.RegisterInvocation` with no callable, no inputs and a located
   `java_graphql_binding_unresolved` gap. Cite the candidate declaration in
   `DerivedFrom`. Retain logger call evidence as an unresolved operation at
   its actual location. Never infer a binding, a completed analysis or
   protection from the declaration. The named API adds dispatch and argument
   semantics only after this independent discovery.
   The [Node adapter](../../../scan/internal/langjs/graphql_entries.go)
   uses schema and resolver objects. A Java annotation supplies a different
   registration witness. PHP and Python supply no corresponding resolver here.
2. For resolved dispatch, require a concrete top-level class with the unambiguous
   `org.springframework.stereotype.Controller` annotation and one concrete,
   public, non-static, non-overloaded resolver method per coordinate. A class
   can have several resolvers. Use explicit imports or fully qualified
   annotations from `org.springframework.graphql.data.method.annotation`.
   Follow [Spring's controller model](https://docs.spring.io/spring-graphql/reference/controllers.html).
   Support `SchemaMapping` with explicit literal `typeName` and `field`,
   and `QueryMapping` or `MutationMapping` with one explicit literal field
   name, positional or `name`. For the latter two, use `Query` and `Mutation`
   respectively. Allow one explicitly named `Argument` on each of one to
   sixteen distinct String formals, positional or `name`. Keep literal
   GraphQL names case-sensitive. Accept only simple unescaped names matching
   `[_A-Za-z][_0-9A-Za-z]*` outside the reserved double-underscore prefix.
   Reject aliases used together, inferred names, duplicate names, unknown
   parameters, inherited or composed mappings, subscriptions, overloaded
   targets, shadows, wildcards and ambiguous imports. Do not infer a
   controller from a method name. Keep HTTP mappings independent.
3. Within the selected Java inventory group by parent and field before entry
   filtering. Two competing declarations of a coordinate leave a located gap
   on each and no resolved entry for it. Include recognizable declarations
   with an unsupported signature in that comparison. Preserve identical
   field names on different types. A malformed or unbound apparent mapping
   leaves a source gap. Never run a resolver through the HTTP argument walk.
4. Create an `analysis.EntryPoint` of kind `graphql` named `Type.field`.
   Populate `GraphQLEntryMetadata` with operation `query` for Query,
   `mutation` for Mutation or `field` otherwise. Use the complete method
   mapping as `java_graphql_mapping`, the concrete controller declaration
   to distinguish instances and `parse.SnapshotID` for source identity.
   For the resolved case use `parse.RegisterKnownInvocation` with the inventoried `java_method`,
   mechanism `java_graphql_resolver` and registration framework
   `spring-graphql`. Retain controller and literal coordinate evidence in
   `DerivedFrom`. Preserve exactly one registration, resolved dispatch and
   invocation. Each `analysis.InputBinding` has role `graphql.args`, local
   parameter, one external name in `Projection`, external origin and the
   exact annotated parameter as evidence. No constant, HTTP metadata,
   transport, parent value, context or execution info is implied.
5. Enable only `logging` on this binding. Start at a bound argument, then
   use the [existing Java logger](../../../scan/internal/langjava/logging.go)
   directly or via one proven same-class helper. Use the external argument
   for `parse.LogDataClass` with container `graphql.args`. Keep the exact
   field-list match. A field called `authorization` has no HTTP credential
   semantics. Use `log_sink_candidate` and the existing four questions.
   Reject other Java families and mismatched protocol or origin in
   `analysispacks.Select`, including families without an entry list.
   A valid mapping with zero operations remains visible.
   Select `language.logging.java.graphql` in place of the HTTP component
   only on a proven Java resolver. Supply one language guideline explaining
   the external argument, projection and local name. Omit HTTP key and Node
   input instructions. Preserve the current HTTP descriptor and bytes.
6. In both saved forms compare mapping literals, type, field, operation,
   controller, method, parameter order, origin, projection, call evidence
   and source digest. Join the registration to the actual class and method.
   Tie each logged operand to its own invocation and argument. Preserve
   earlier HTTP and syntax-only records. Report partial Java coverage only
   for selected supported entries, keep unresolved scope visible and reject
   a complete or fabricated result. Keep the HTTP route listing HTTP-only.
   Display the typed resolver with the existing entry presentation.

## Delivery and file ownership

One implementation PR, estimated at 24–38 counted files. The dedicated
implementer owns the first row. The lead serializes the remaining changes.
Add files only where the owner has no existing counterpart.

| Change | Files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/graphql.go` and `graphql_test.go` | Collect annotations, bind the controller and record exact scalar arguments. |
| Edit | `scan/internal/langjava/source.go`, `operation_function.go`, `invocation.go`, `logging.go` and `registrations.go` | Finalize coordinates across files, associate the callable and follow the bounded logging path. |
| Edit | `scan/internal/analysispacks/select.go`, `descriptors.go`, `material.go` and `scan/internal/guidelines/families.go` | Select one protocol-specific logging component and verify its material. |
| Add | `scan/internal/guidelines/logging_java_graphql.md` and `scan/internal/judge/java_graphql_test.go` | Supply resolver guidance and test actual request bytes. |
| Add or edit | `internal/scanreceipt/java_http.go`, `java_graphql.go`, `scan/internal/analysis/entry_validation.go`, `coverage_validation.go` and `saved_evidence.go` | Share mapping, input, ownership and operation checks. |
| Edit | `agent/internal/codescan/wire_evidence.go`, `wire_coverage.go`, `wire_scope.go` and `wire_report.go` | Apply the same checks to Agent records and source pins. |
| Add | `java_graphql_test.go` in `scan/internal/analysispacks` and `scan/internal/pipeline`, plus `agent/cli/scan_java_graphql_test.go` | Verify selection, registration, filtering, evidence and both consumers. |
| Update | `docs/scan/running-scans.md`, `detection-capabilities.md`, `detection-capabilities/sensitive-data-logging.md`, `analysis/sensitive-data-logging.md` and `.zazz/architecture/common-entry-dispatch.md` | State the supported declarations, inputs, selection and limits. |
| Update | `.zazz/specifications/scan/java-graphql.md`, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record measured results, open limits and recommendations before Go. |

## Acceptance and rollback

1. Fail `TestJavaGraphQLSource` first. Use inert text for Query, Mutation,
   two object types sharing a field, reordered annotations, comments, UTF-8,
   multiple parameters and all three libraries. Assert three typed discoveries
   with the same coordinate in separate inventories, then the resolved
   Spring invocation and two gap-only dispatches. Assert byte ranges, local and
   external names, exact coordinates, exclusions above, a duplicate across
   files and an empty resolver. Reverse file order. Bound discovery by the
   existing byte, node, depth, excerpt and remaining expansion limits.
2. `TestJavaGraphQLSelection` and `TestJavaGraphQLRequest` verify the logger,
   two callers of one helper, fixed and unrelated values, a renamed external
   field and a local name that looks sensitive. Check ordered preview bytes,
   four questions and offline outcomes. Verify the resolver guideline is
   present, no HTTP key or Node input guidance leaks and old HTTP previews
   are byte-identical. Reject every unrelated Java family,
   foreign bindings and forged HTTP credential facts. Retain `parse.HoldsUse`.
3. `TestJavaGraphQLEntries` compares full, file, `--entry-id`,
   `--entry-kind graphql`, HTTP path and browser filters at one, two and default
   workers. Compare separate SPA and embedded UI files. Preserve method groups,
   registration-only records, zero-use mappings and exact earlier reports.
   `TestJavaGraphQLReceipts` accepts standalone and paired reports. Refresh
   digests after mutating each coordinate, registration, dispatch, input role,
   parameter, projection, evidence range, source pin, coverage and grouping.
   Reject a promoted unresolved dispatch, inserted inputs or removed gaps.
   Exchange two callers at equal totals. Require both consumers to reject each.
4. Run `go test -count=3 -run '^TestJavaGraphQL' ./scan/internal/... ./agent/cli`
   and the [common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   Record charged work, allocations, time and preview bytes for 1, 32 and
   128 mappings sharing a helper. Verify earlier protocol requests and
   archived compatible records. No schema server, application or paid call.

Stop on a reader disagreement, changed earlier request, unsupported family
selection or lost identity. Revert producer, selection, coverage and readers
together after removing dependent bindings in reverse order.

- [ ] Coordinates and logged arguments survive every supported filter.
- [ ] Both readers, prior comparisons, cost checks, review and CI passed.

## Change log

Initial contract for explicit resolver declarations and logging.
