# Java request-selected fields

## Goal

Keep a property name distinct from the value assigned to that property.
Show one write on a freshly allocated object. The contract does not
establish persistence or a privileged field.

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

1. Find the general shape first. A request field selects a member of a
   named class. The result immediately receives a write with a fresh
   instance of that class and a separate request value. The method returns
   the same instance. Test three provider namespaces for the controller
   and input annotations, including an invented one, before attaching
   operation semantics. Also test three selector and writer spellings on
   this shape. Preserve the selector and outer call as located
   `java_member_selection_unresolved` and `java_property_write_unresolved`
   gaps where the binding is uncertain. Neither a fixed key nor a value
   supplied by the request alone establishes a request-selected member.
2. The [JDK member lookup](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/Class.html#getDeclaredField(java.lang.String))
   identifies a field declared by that class. [Field.set](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/reflect/Field.html#set(java.lang.Object,java.lang.Object))
   supplies the receiver and value positions. The class literal supplies
   the lookup receiver. Only that verified pair can select the binding.
   Compare [PHP reflection](../../../scan/internal/langphp/mass_assignment.go)
   and the [JS/TS model reader](../../../scan/internal/langjs/mass_assignment.go).
   The dynamic key is shared with PHP. The Java operation carries a single
   field instead of a request bag. Neither reader's evidence about stored
   models or owner associations transfers to a Java object. Python has
   no binding for this family and remains a control.
3. Accept a literal POST mapping with exactly two named String inputs,
   query or header. Bind by parameter identity in either order. Require the
   handler return type to match a plain top-level class in the same file.
   Accept one to eight distinct public, mutable, instance String fields
   in declaration order. Require one field per declaration. No other
   members, annotations, initializers, explicit constructor, base classes
   or interfaces. Use a no-argument construction with an optional `final`
   local and no alias. The following is the full body without a guard.
   The handler may declare a checked exception.

   ```java
   Draft draft = new Draft();
   Draft.class.getDeclaredField(field).set(draft, text);
   return draft;
   ```

   Optionally precede it with `if (!"title".equals(field)) return null;`
   where the unescaped literal is a declared field. This is the only
   `key_allow_list`. Check the tested local, branch direction and return.
   Reject a late check, an existence check used as an allow-list, a second
   key, a different receiver, reassignment, aliases, stored targets,
   helper calls and extra statements. Preserve located uncertainty for
   apparent but unsupported dynamic writes. A property name ending in
   `Id` adds no account, credential or association evidence.
4. Emit one `mass_assignment_candidate` at the complete outer call. Set
   [MassAssignmentFacts](../../../scan/internal/analysis/mass_assignment.go)
   to `reflection_property_write` with the simple class name, `TargetStored`
   equal to `no` for this local write, `MappedFields` in declaration order,
   an explicit empty `SecurityFields` array and the one optional key guard.
   The class has no storage or association contract. Record no wildcard
   storage write or privileged role. Record a guard only on its positive
   path. Preserve separate dependencies in key then value order, each
   from the corresponding formal to its exact argument. Use existing
   dependency fields and no API model. The class and method remain bound
   to one invocation, even when callers use identical local names.
5. Set `ClaimKind` to `mass_assignment`. Cite the key formal as
   `input_source`, the actual selector argument as `key_origin`, the
   outer call as `property_write` and the full class as `target_class`.
   `control_flow` preserves the optional rejection, allocation, write and
   return in order. Retain the method signature, mapping, two parameters,
   complete body, lookup, argument positions and field declarations as
   bounded source evidence. Finalization supplies the entry, dispatch
   and invocation roles. Check overlapping text, spans, digest and
   ownership. Keep the policy and presentation separate from extraction.
6. Select `language.mass-assignment.java` with `mass-assignment-components-v1`.
   Keep [the three questions](../../../scan/internal/analysispacks/mass_assignment.go)
   in order, `key_control`, `key_restriction` and `field_impact`. No
   `owner_reference`, version 2 question or association inference is valid
   on this shape. Preserve the [policy](../../../scan/internal/judge/mass_assignment.go).
   Without a verified key list the claim stays in Review. An adequate
   answer requires the recorded guard. Privileged impact without a
   security field cannot confirm a defect. Keep recorded hints distinct
   from roles in the existing consumers.

## Delivery

One implementation PR. A dedicated implementer owns the producer and
source tests. The lead owns all shared edits and serializes the class
lookup with [record authorization](java-authorization.md). The first
consumer provides the lookup. The second reuses the verified helper.
Compare both forms before changing any shared semantics.

| Change | Files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/mass_assignment.go` and `mass_assignment_test.go` | Prove the object, key, value, guard and bounded class. |
| Add or edit | `scan/internal/langjava/source.go` and `local_class.go` | Test the deferred visit and file-local declaration lookup first. |
| Edit or add | `scan/internal/analysispacks/families.go`, `families_test.go`, `descriptors.go`, `select.go`, `scan/internal/guidelines/families.go` and `mass_assignment_java.md` | Limit eligibility and guidance to the supported Java operation. |
| Add or edit | `internal/scanreceipt/java_mass_assignment.go`, `scan/internal/analysis/saved_java_objects.go`, `saved_evidence.go`, `agent/internal/codescan/wire_evidence.go`, `wire_indices.go` and `wire_report.go` | Project all facts and require one coherent object in both saved forms. |
| Add | `java_mass_assignment_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, plus `agent/cli/scan_java_mass_assignment_test.go` | Verify guidance, wire, policy, selection and report integrity. |
| Edit | `scan/internal/report/finding_types.go`, `application_findings.go`, `guidance.go`, `docs/scan/running-scans.md`, `detection-capabilities.md`, `detection-capabilities/mass-assignment.md` and `analysis/mass-assignment.md` | Preserve older advice, update actual Java scope and regenerate the language tables. |
| Edit | `.zazz/architecture/analysis-packs.md`, this contract, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record limits, measurements and lessons before Go. |

## Acceptance and rollback

1. First fail `TestJavaMassAssignmentSource`. Exercise the index before
   candidate production, three namespaces, all three operation pairs,
   both input orders, comments, UTF-8, fixed keys, guard variants,
   duplicate classes, all exclusions and both sides of the work limit.
   Check exact bytes, positions, gaps and a preceding supported operation.
2. `TestJavaMassAssignmentSelection` and `TestJavaMassAssignmentRequest`
   verify actual offline previews and the three questions. Require
   `protected_for_claim` only with a proven guard and adequate restriction.
   Require `needs_evidence` for an absent list, a contradictory answer
   or no privileged field without a guard. Preserve PHP reflection,
   JS/TS whole-bag and existing owner-reference v2 requests byte for byte.
3. `TestJavaMassAssignmentEntries` and `TestJavaMassAssignmentGlossary`
   cover file, whole, route, entry, family, browser and mixed selections
   with one, two and default workers. `TestJavaMassAssignmentReceipts`
   accepts standalone and paired reports. Change key, value, owner,
   class, order, guard, role, storage, field list, protocol, location,
   coverage and result separately. Refresh pair digests. Both consumers
   reject each inconsistent version, including a fabricated owner role.
   Verify the export and installed remediation routing for each outcome.
   The unresolved write appears once in Review with its missing evidence
   or contradiction visible. The guarded write with adequate restriction
   appears once as Protected. Neither enters the repair queue.
4. Run `go test -count=3 -run '^TestJavaMassAssignment' ./scan/internal/... ./agent/cli`
   and the [common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   Measure visits, time, allocations and preview bytes at 1, 32 and 128
   handlers. Use inert source and compatible saved runs only.

Stop if the key and value can trade places, a name creates a security role,
a reader disagrees or an unrelated request changes. Revert the producer,
selection and both projections together. Keep any separately verified
class lookup used by another binding.

- [ ] The positive, unresolved and fixed cases have distinct evidence.
- [ ] Both readers, compatibility, measurements, independent review and CI passed.

## Implementation and review change log

Initial contract for one request-selected member of a local object.

Pass 1 required export and installed routing and linked the pending contracts.
