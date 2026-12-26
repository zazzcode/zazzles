# Java record authorization

## Goal

Show the request field that selects a stored object and the operation on
that exact object. Leave access unresolved when the source cannot establish
who may perform the operation. Keep the record in Review.

Read the [Java rollout](../../project/scan-language-foundation.md#java-analyzer-rollout),
[HTTP contract](java-http-context.md), [general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[binding checklist](../../standards/analyzers.md#bind-another-language),
[request standard](../../standards/decision-model-requests.md),
[entry model](../../architecture/common-entry-dispatch.md#the-records)
and [both saved readers](../../architecture/saved-results.md#the-two-readers).
The [field](java-validation.md) and [cookie](java-configuration.md)
specifications are pending in [#727](https://github.com/zazzcode/zazzles/pull/727). They supply no new runtime prerequisite.

## Reader boundary

Use one public, concrete, unambiguous instance method on an existing HTTP
controller. Exclude inherited or generic types and methods, overloads,
shadowed types, wildcard imports and ambiguous declarations. Keep each
external name distinct from its formal. Reject browser, function, GraphQL
and gRPC entries for this binding.

First prove reachability. The [straight-line walk](../../../scan/internal/langjava/invocation.go)
stops at a local declaration. Add a separate deferred visit after existing
operations. In the language package, index only direct top-level classes
in this source by exact local name once. A duplicate invalidates that
name. Resolve a target only in this file, with no competing import,
nested type or formal. Retain the AST until the visit finishes. Charge
the index and each inspected body to the existing expansion budget.
Test the visit and its limit before adding candidate production. Stop at
a located `work_limit` gap if a proof needs a truncated citation or more
work. Keep the 256-byte limit on each excerpt and the existing source and
argument limits. Preserve earlier calls, registrations and `parse.HoldsUse`.
No global type index or cross-file search.

## Decisions

1. The [shared access question](645-shared-access-check.md#what-the-shared-access-check-is)
   covers Python, JavaScript and TypeScript. This Java binding uses the
   existing authorization family and its operation protocol. Leave the
   shared draft, companion question, research evidence and other language
   adapters alone. Compare the [JS/TS selector](../../../scan/internal/langjs/authorization.go)
   and [PHP entity reader](../../../scan/internal/langphp/authorization.go).
   A selected model and the later operation must stay together. Neither
   Express authentication defaults nor Symfony access rules transfer.
   Python has no current binding for this operation protocol. Keep it as
   an unaffected HTTP control.
2. Find the shape without vendor names. A field receiver accepts a class
   literal and a request value. One local of that class takes the result.
   After a presence test the same receiver consumes that local. First
   test the method pair on three distinct manager types, including one
   invented provider, with renamed receivers and operations. Preserve
   the input, lookup and action positions. Without verified semantics,
   leave `java_record_lookup_unresolved` at the lookup and
   `java_record_operation_unresolved` at the action. An unknown provider
   or action cannot establish a stored operation or protection.
3. Bind [Jakarta Persistence EntityManager](https://jakarta.ee/specifications/persistence/3.2/apidocs/jakarta.persistence/jakarta/persistence/EntityManager.html)
   only. Two-argument `find` looks up the class by primary key and can
   return null. `remove` on that managed object requests removal on
   synchronization. This establishes the intended operation. Never claim
   that a transaction ran, the object existed or a deletion succeeded.
   Require explicit imports or fully qualified references. Use one
   non-static private final field with the resolved manager type.
   Resolve the unqualified field or `this` receiver consistently. Reject
   a shadow, rebind, duplicate field, competing call or second manager.
4. Require a top-level class with the exact
   [entity](https://jakarta.ee/specifications/persistence/3.2/apidocs/jakarta.persistence/jakarta/persistence/Entity.html)
   and [identifier](https://jakarta.ee/specifications/persistence/3.2/apidocs/jakarta.persistence/jakarta/persistence/Id.html)
   annotations. Require one plain protected String ID and an empty
   protected no-argument constructor, no other members, mapping options,
   inheritance or competing types. No inference from a type or field
   name. Require a void, literal POST handler with one named query or
   header String. Allow an optional `final` on the local. This is the
   complete operation pattern with example identifiers.

   ```java
   Ticket row = manager.find(Ticket.class, key);
   if (row != null) {
       manager.remove(row);
   }
   ```

   Allow one braced or unbraced action and no alternative path. The
   null test is about existence. It is never a permission check. Exclude
   a literal or session-only lookup, a request value used only for a
   write, another class or receiver, reassignment, a different local,
   aliases, helpers, earlier statements, extra arguments and nested
   conditions. Preserve located gaps for uncertain selection or operation
   when the apparent lookup and action remain visible.
5. Emit one `authorization_candidate` at the exact action. Use the
   [existing facts](../../../scan/internal/analysis/authorization.go)
   with the sole facet `object_level`, subject class equal to the simple
   declared entity name, provenance `request_selected`, operation `delete`
   at the sink span and `MethodSafe` equal to `no`. Leave the optional
   storage key absent. A source class does not identify a physical table.
   Use empty guard and security field lists. Supply no peers, written or
   response fields, participation or disclosure facts. One dependency
   starts at the request formal. Its ordered transfers cite the actual
   key, result declaration and consumed local.
6. Use `ClaimKind` equal to `authorization`. `subject_selection` cites
   the lookup and key. `protected_operation` cites the action.
   `entry_access` cites the HTTP mapping as the starting point for the
   unresolved access decision. Leave `EntryPoint.Access` absent. Add
   `access_rule_unresolved` at that mapping to the use and its blockers.
   `control_flow` cites the assignment, presence test and action in order.
   `sink_binding` cites the manager field, its required import and the
   receiver on both calls. Preserve the method signature, complete body,
   entity, identifier, required imports, mapping and source digests.
   Finalization adds registration, dispatch and invocation evidence.
   The HTTP mapping cannot establish absence of authentication. Require
   the same uncertainty on both the assessment and displayed result.
7. Register `java-entity-removal-v1` for this operation with library
   `jakarta.persistence.EntityManager` and the verified lookup and removal
   semantics from decision 3. Use it only on Java and reject other contracts
   on this Java shape. Select `language.authorization.java` and the existing
   [authorization protocol](../../../scan/internal/analysispacks/authorization.go)
   `authorization-components-v9` with `subject_control`, `guard_adequacy`
   and `access_adequacy`. Extend the [policy's contract list](../../../scan/internal/judge/authorization.go).
   Preserve existing decisions and other languages. On this Java binding,
   retain the located `access_rule_unresolved` even on an early return
   for `authorization_answers_inconsistent`. The assessment must carry
   both blockers. Even confident answers cannot remove the access gap. A caller-supplied administrator role,
   an operation on another object or a role invented by a reader is
   never evidence of protection.

## Delivery

One implementation PR. A dedicated implementer owns the producer and
source tests. The lead owns shared edits and integrates after the local
lookup in [request-selected fields](java-mass-assignment.md) is tested.
No prerequisite on its family, guidance or judgment.

| Change | Files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/authorization.go` and `authorization_test.go` | Connect the lookup to the action and distinguish existence from access. |
| Edit | `scan/internal/langjava/source.go`, `local_class.go` and `fields.go` as needed | Reuse the tested local lookup and receiver rule. |
| Add or edit | `scan/internal/analysispacks/authorization.go`, `descriptors.go`, `families.go`, `families_test.go`, `select.go`, `scan/internal/guidelines/families.go`, `authorization_java.md` and `scan/internal/judge/authorization.go` | Bind only the verified operation and ordinary questions. |
| Add or edit | `internal/scanreceipt/java_authorization.go`, `scan/internal/analysis/saved_java_objects.go`, `saved_evidence.go`, `agent/internal/codescan/wire_scan.go`, `wire_indices.go` and `wire_report.go` | Retain the subject, operation, evidence and access gap in both projections. |
| Add | `java_authorization_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, plus `agent/cli/scan_java_authorization_test.go` | Exercise source, access, decisions, filters and saved forms. |
| Edit | `scan/internal/report/finding_types.go`, `application_findings.go`, `guidance.go`, `docs/scan/running-scans.md`, `detection-capabilities.md`, `detection-capabilities/missing-authorization.md` and `analysis/authorization.md` | Regenerate language lists and show the access uncertainty. |
| Edit | `.zazz/architecture/analysis-packs.md`, this contract, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record costs, review and lessons for Go. |

## Acceptance and rollback

1. First fail `TestJavaAuthorizationSource`. Exercise the lookup visit
   independently of the adapter. Test three providers and alternative
   names before verification. Cover all exclusions, both input transports,
   comments, UTF-8, exact source ranges, repeated handler names under
   different owners and reversed caller order. Check both sides of the
   budget boundary and an unchanged earlier call.
2. `TestJavaAuthorizationSelection` and `TestJavaAuthorizationRequest`
   verify all roles, contract ownership and real offline request bytes.
   Require `needs_evidence` despite answers claiming adequate access,
   protection or no guard. For `guard_adequacy=adequate` with no guards
   assert both blockers and the mapping location of the access gap.
   Reject a different protocol, a substituted
   manager and a non-HTTP caller. Compare the ordinary JS/TS and PHP
   requests and the distinct participation and disclosure requests.
3. `TestJavaAuthorizationEntries` and `TestJavaAuthorizationGlossary`
   exercise whole, file, route, entry, family and browser filters in
   mixed projects with one, two and default workers. Require independent
   selection by two callers with the same key spelling.
   `TestJavaAuthorizationReceipts` accepts valid standalone and paired
   reports. Mutate the target, location, source digest, key, receiver,
   transfer, role, API, caller, access, guard, blocker, coverage and
   result separately. With the contradictory guard answer, drop each
   blocker in turn and move the access gap away from its mapping.
   Refresh the pair digests. Both readers reject each change. Verify
   the export and installed remediation routing of both unresolved cases.
   Each has one Review outcome with the access reason visible, including
   when the answers conflict. Neither case enters the repair queue.
4. Run `go test -count=3 -run '^TestJavaAuthorization' ./scan/internal/... ./agent/cli`
   and the [common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   Measure visits, time, allocations and preview bytes at 1, 32 and 128
   handlers. Use inert source and compatible saved evidence only.

Stop if the access gap disappears, an operation changes owner, the
readers disagree or a prior request changes. Roll back the Java producer,
contract, selection and readers together. Leave other languages intact.

- [ ] The selected subject, action and unresolved access remain together.
- [ ] Both readers, compatibility, costs, independent review and CI passed.

## Implementation and review change log

Initial contract for request-selected record removal with unresolved access.

Pass 1 required both blockers, export and installed routing, and linked the pending contracts.
