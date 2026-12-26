# Java unary gRPC service entries

## Goal and dependencies

Prove that a gRPC server builder receives one unary service definition, that
the definition binds a specific Java method and that the implementation reads
a particular field of the request. Preserve the registration even when no
supported operation consumes that field. No generated code, application or
network service runs. This binding covers explicit descriptors in Java source.
Generated base classes and external proto discovery remain separate work.

Reuse the Java entry and saved checks introduced by the
[GraphQL contract](java-graphql.md) in this change. The preceding
[response contracts](https://github.com/zazzcode/zazzles/pull/724) are
pending. Read the [protocol plan](../../project/scan-language-foundation.md#protocol-work),
[common entry model](../../architecture/common-entry-dispatch.md#the-records),
[general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[analyzer checklist](../../standards/analyzers.md#bind-another-language),
[request standard](../../standards/decision-model-requests.md),
[Java logging](java-logging.md), [field-list rules](sensitive-data-fields.md)
and [both saved readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

1. Discover the unary registration from the builder structure before
   consulting the package. Require the port builder to receive a nested
   service definition, a literal service name matching the full method
   coordinate, an explicit unary type, request and response codecs, and a
   direct callback reference in the same method registration. Use the
   chained operations below as a shared protocol shape across namespaces.
   Test three libraries, including an invented package, with identical
   structure. Require a typed entry, service, method, candidate callback
   and exact evidence for each. A port, a slash-delimited string or a
   similarly named builder alone cannot establish the protocol. A broken
   chain, conflicting coordinate or stream leaves a located gap.
   For a complete declaration with unverified provider semantics, record
   framework `java-grpc-declaration`. Use `parse.RegisterInvocation` with
   no callable or input, a located `java_grpc_binding_unresolved` gap
   and the candidate callback in `DerivedFrom`. Preserve logger call evidence
   as unresolved at the actual site. Never infer completion or protection.
   The following library checks add verified dispatch and scalar semantics.
   The [Node binding](../../../scan/internal/langjs/grpc_entries.go) links a
   descriptor loaded from a proto file. Here the descriptor and the service
   definition both occur in Java. PHP and Python have no gRPC entry adapter
   in this catalog.
2. For resolved dispatch, require an unshadowed `io.grpc.ServerBuilder.forPort` call with one
   literal port in range 0 through 65535 and an immediate
   [addService](https://grpc.github.io/grpc-java/javadoc/io/grpc/ServerBuilder.html)
   on that result. In a concrete top-level class, accept a direct statement
   in a straight-line instance method. Allow a final server `build()`.
   The argument must be
   [ServerServiceDefinition.builder](https://grpc.github.io/grpc-java/javadoc/io/grpc/ServerServiceDefinition.Builder.html)
   with a literal service name, exactly one `addMethod` and a terminal
   `build()`. This proves registration on that builder. Startup, delivery,
   interceptors and access policy remain unknown.
3. Require an inline [MethodDescriptor](https://grpc.github.io/grpc-java/javadoc/io/grpc/MethodDescriptor.html)
   with `newBuilder`, explicit `StringValue` request and response type arguments,
   one each of `setType`, `setFullMethodName`, `setRequestMarshaller` and
   `setResponseMarshaller`, then `build()`. Require
   `io.grpc.MethodDescriptor.MethodType.UNARY` and a literal
   `package.Service/Method` or `Service/Method` matching the service builder.
   Each name component must match `[A-Za-z_][A-Za-z0-9_]*`. Reject escapes,
   dynamic expressions, repeated or unknown options and aliases.
   Both [marshallers](https://grpc.github.io/grpc-java/javadoc/io/grpc/protobuf/ProtoUtils.html)
   must be `io.grpc.protobuf.ProtoUtils.marshaller` of a direct
   `com.google.protobuf.StringValue.getDefaultInstance()`.
4. The second `addMethod` argument must be
   [ServerCalls.asyncUnaryCall](https://grpc.github.io/grpc-java/javadoc/io/grpc/stub/ServerCalls.html)
   of `this::method`. Resolve that reference to one non-overridable, concrete
   instance method on the same class with void return, one `StringValue`
   request and one `io.grpc.stub.StreamObserver<StringValue>` response observer,
   in order. Support explicit imports and fully qualified names. Refuse
   inherited resolution, overloads, lookalikes, shadowed names, wildcards,
   unknown types, stream variants, other owners and unbound methods. Treat
   two builders as distinct instances even with identical coordinates. An
   uncertain apparent registration leaves a located gap. Never select one
   among competing descriptor names or candidate methods.
5. Create an `analysis.EntryPoint` of kind `grpc` with the full method name,
   `GRPCEntryMetadata` for package, service and method and both streaming
   flags false. Use `parse.SnapshotID` with the builder source for instance
   identity. Use the exact `addService` method token as `java_grpc_mapping`.
   Preserve the ordered builder, service name, descriptor name, unary type,
   codecs, method reference, target declaration and request parameter in
   `DerivedFrom` with separate bounded citations. A large chain must never
   require a truncated proof. Include the enclosing top-level class, builder
   method and target method as three distinct owner spans with bounded
   headers. Each reader must require the same file and digest, the class
   enclosing both distinct methods, the builder method enclosing the entire
   registration and reference, and the exact other method matching the
   callback name and declared signature. Reject a second class
   in the same file even if its method has the same name and signature.
   For an unresolved declaration the target is candidate evidence only.
   Both readers require the candidate and owner spans, the located binding
   gap and an unresolved dispatch with no callable ID, inputs or log claim.
   For a resolved binding both readers additionally require the dispatch
   callable to equal the exact target method identified above.
   For resolved dispatch use `parse.RegisterKnownInvocation` with the
   inventoried `java_method`, `java_grpc_unary` dispatch and `grpc-java`
   registration. The registration belongs to the builder method. Verify
   the callback reference against the separate implementation in the same
   class. Never assume the implementation encloses the registration.
6. Only for resolved dispatch, bind the request formal as `grpc.request`, external, with its own
   declaration evidence and projection `["value"]` for the single supported
   field. Bind the observer as `grpc.callback` with unknown origin, its
   formal evidence and no projection. Preserve both local names. Only an
   exact [getValue()](https://protobuf.dev/reference/java/api-docs/com/google/protobuf/StringValue.html)
   on that unchanged request supplies the scalar. Record the actual getter
   as a transfer before a direct log call or before passing the value through
   one proven same-class helper. Reject an unrelated getter, an observer,
   metadata, a constant, an alias, reassignment or unsupported control flow.
   A field declaration alone creates no log operation.
7. On resolved bindings enable only the existing `logging` family with `log_sink_candidate` on
   this Java route. Use `parse.LogDataClass` with `grpc.request` and the
   external field name `value`. Test with an explicit project field-list
   match and a control without it. The local parameter name cannot supply
   the hint. Preserve the exact matched entry, four questions and destination
   uncertainty. Reject HTTP credential semantics, unrelated families and
   mismatched protocol facts in `analysispacks.Select` and both saved readers.
   Compare the registration, descriptor, callback, formal positions,
   projection, getter and source digest in both forms. Preserve earlier
   Java HTTP, GraphQL and syntax-only reports. Keep partial coverage and
   typed selection distinct from the HTTP route listing.
   Select `language.logging.java.grpc` only for a proven Java unary request.
   Supply one language guideline about the request field and getter.
   Exclude HTTP key, GraphQL argument and Node input instructions. Preserve
   earlier HTTP and GraphQL components and their exact request bytes.

## Delivery and file ownership

One implementation PR after GraphQL, estimated at 24–38 counted files.
The dedicated implementer owns the first row. The lead serializes all
shared edits. Split at a tested reusable boundary if the estimate grows.

| Change | Files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/grpc.go`, `grpc_descriptor.go` and `grpc_test.go` | Collect nested calls, verify the service and bind the unary method. |
| Edit | `scan/internal/langjava/source.go`, `operation_function.go`, `invocation.go`, `logging.go` and `registrations.go` | Retain the callback registration and follow the request getter under existing limits. |
| Edit | `scan/internal/analysispacks/select.go`, `descriptors.go`, `material.go` and `scan/internal/guidelines/families.go` | Select and materialize only the unary logging component. |
| Add | `scan/internal/guidelines/logging_java_grpc.md`, `scan/internal/analysispacks/java_grpc_test.go` and `scan/internal/judge/java_grpc_test.go` | Supply unary guidance and test applicability and logging requests. |
| Add or edit | `internal/scanreceipt/java_grpc.go`, `java_http.go`, `scan/internal/analysis/entry_validation.go`, `coverage_validation.go` and `saved_evidence.go` | Verify separate registration and target, scalar projection and invocation. |
| Edit | `agent/internal/codescan/wire_evidence.go`, `wire_coverage.go`, `wire_scope.go` and `wire_report.go` | Reuse descriptor, source pin, input and control checks. |
| Add | `scan/internal/pipeline/java_grpc_test.go` and `agent/cli/scan_java_grpc_test.go` | Check actual typed filters, mixed UI and both saved consumers. |
| Update | `docs/scan/running-scans.md`, `detection-capabilities.md`, `detection-capabilities/sensitive-data-logging.md`, `analysis/sensitive-data-logging.md` and `.zazz/architecture/common-entry-dispatch.md` | Describe the explicit service definition, scalar field and limitations. |
| Update | `.zazz/specifications/scan/java-grpc.md`, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record evidence, limits and improvements before Go. |

## Acceptance and rollback

1. Fail `TestJavaGRPCSource` first. Verify exact UTF-8 byte ranges with
   comments, reordered descriptor setters, qualified and imported classes,
   differently named targets, repeated method names on different services,
   two builders and all three library comparisons. Assert identical typed
   discovery in three namespaces, verified dispatch for gRPC Java and
   unresolved records for the other two. Reject a lookalike lacking a
   service registration. Cover every exclusion,
   including both streaming flags, bidi, a mismatched descriptor, a discarded
   unregistered definition, duplicate setters and an overloaded handler.
   Preserve byte, node, depth, excerpt, derived-entry and expansion limits.
2. `TestJavaGRPCSelection` and `TestJavaGRPCRequest` verify two callers of a
   shared logger helper, a direct read, a fixed input, a non-request getter,
   a custom sensitive field list and zero operations. Check the exact offline
   questions, choices, field hint, preview and decision controls. Reject every
   unrelated Java family and an invocation with a substituted callback.
   Check for unary guidance, absence of HTTP key, GraphQL and Node input
   instructions, and byte-identical earlier HTTP and GraphQL previews.
3. `TestJavaGRPCEntries` covers full, file, `--entry-id`, `--entry-kind grpc`,
   HTTP path, GraphQL and browser filters, one, two and default workers,
   embedded and separate UI, shared code and registration-only controls.
   `TestJavaGRPCReceipts` first requires both readers to accept all three
   valid fixtures as standalone reports and as pairs. Check both unresolved
   declarations for the candidate evidence and gap, absent callable ID,
   empty inputs and zero claims. Remove the gap or candidate, insert an
   input or attach a callable and require rejection. On the resolved case change
   service, package, method, streaming, descriptor, callback, implementation,
   origin, getter, projection, digest, coverage and grouping separately.
   Replace the class or builder span, substitute an identical callback
   signature from a second class in the same file, and try promoting an
   unresolved declaration to a resolved binding. Swap two valid registrations
   at constant totals. Refresh pair digests
   and require both readers to reject every substitution.
4. Run `go test -count=3 -run '^TestJavaGRPC' ./scan/internal/... ./agent/cli`
   and the [common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   Measure charged work, allocations, time and preview bytes for 1, 32 and
   128 registrations. Verify earlier outputs and compatible saved evidence.
   Retain `parse.HoldsUse`. Use inert source only. No server, code generation,
   dependency download, application test or live assessment.

Stop on any ownership disagreement, changed earlier request, missing source
proof or false completion. Revert the unary reader, selection, saved checks
and coverage together. Leave the verified GraphQL and HTTP bindings intact.

- [ ] Registration and callback identity agree throughout the selected run.
- [ ] Both readers, prior comparisons, cost checks, review and CI passed.

## Change log

Initial contract for Java unary service definitions and logged request fields.
