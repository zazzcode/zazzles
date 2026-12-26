# Registered Java methods

## Capability and scope

Show a line that passes a project method as a value to other code. A line such as
`bus.install(this::observe)` can establish that handoff when the method and receiver are known.
It does not tell the scanner when the framework runs the method or which routes it protects.
Preserve the report's existing distinction between a registration and a traced call.

Follow [the Java sequence](../../project/scan-language-foundation.md#java-after-the-first-logging-binding),
[the shared registration contract](../report-shared-code-middleware/06-middleware.md#2-invariants-and-cross-branch-contract)
and [what was tried](../../learnings/report-shared-code-middleware/README.md#verdicts).
Use one PR and the [common gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
Keep the existing route finder, collector and grading rules.

## Implementation files

Assign the first two rows to a dedicated Java implementer. The lead owns the rest.
Recheck the map against the integrated base before editing. Record any change of scope here.

| Action | Repository files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/value_uses.go`, `scan/internal/langjava/value_uses_test.go` | Implementer collects references and checks source ranges. |
| Add | `scan/internal/langjava/registrations.go`, `scan/internal/langjava/registrations_test.go` | Implementer supplies the collector facts and verifies object identity. |
| Edit | `scan/internal/langjava/operation_function.go`, `scan/internal/langjava/source.go` | Lead collects facts before tree release and saves selected rows. |
| Edit | `scan/internal/langjava/http_test.go`, `scan/internal/langjava/logging_test.go`, `scan/internal/langjava/operation_function_test.go` | Exercise the same entry point as the pipeline. |
| Edit | `scan/internal/langjava/http.go` | Retain the controller annotation while its class is open. |
| Edit | `scan/internal/pipeline/pipeline.go` | List Java registrations through the existing debug switch. |
| Add | `scan/internal/pipeline/java_registration_test.go` | Check ties, suppression and mixed selection. |
| Add | `scan/cli/java_registration_test.go`, `agent/cli/scan_java_registration_test.go` | Check the listing and exercise both saved readers. |
| Edit | `.zazz/architecture/README.md`, `.zazz/architecture/saved-results.md` | Describe package ownership and saved Java rows. |
| Edit | `docs/scan/how-it-works/middleware-by-language.md`, `docs/scan/running-scans.md` | State supported references and limits. |
| Edit | `.zazz/specifications/scan/java-registration.md`, `.zazz/specifications/spec-index.md` | Record verification and status. |

## Decisions

The other readers already separate value collection from deciding which registrations to save. Feed
`parse.ValueUses` and `parse.RegistrationFacts` to `parse.CollectRegistrations` and `parse.SavedRegistrations`.
Use the same inventory and registration debug listing as the other readers. Capture facts while each file's tree
is open. Keep only immutable spans, names, bindings and file digests between files. Use the existing sorted
`parse.HoldsUse` check wherever an enclosing argument can repeat a collected value.

Start with a method reference passed directly as a call argument inside a top-level class.
The initial case is a private instance method without parameters or type parameters. The receiver is a
`final` local with one declarator, constructed without arguments from a top-level class in the same file.
Reject inherited member-type ambiguity and shadowing. Exclude uncertain Unicode preprocessing. Exclude method names
inherited from `Object`. Check independent zero-argument calls throughout the containing class, including
nested classes. An unresolved call with the same name and arity can suppress an untied row. The HTTP mapping
and controller annotations identify the owning method and class for the shared collector. A handoff inside
a recorded handler or its class supplies neither a row nor a candidate. Require a uniquely
resolved project method on `this` and an unambiguous, source-backed receiver binding for the registration object.
Restrict the initial proof to a single file and non-overridable method. Do not resolve by spelling across files.
A direct invocation, a method reference assigned elsewhere or a reference to a library method cannot establish
this handoff. Exclude constructor references, inferred overload choice, reflection and runtime-generated chains.
Retain a measurable limit where applicable. A saved row does not authorize analyzing a middleware body as if it
were reached from every entry. That requires an independently supported entry or invocation.

## Acceptance and execution

1. Start with `TestJavaRegistrationFacts` in the Java package. Use inert examples with different object, method
   and registration names. Check definition, argument, receiver binding and call spans against original bytes.
   Require a single value for a single reference. Verify a direct call, overloaded method, shadowed receiver,
   unrelated class and conditional binding do not become certain registrations. Keep conditional execution unknown.
2. In `TestJavaRegistrationOwnership` in the pipeline, compare a known handoff, a direct call and a mixed report
   with an external script. Use existing collector controls for own-line, same-object and untied rows. Require
   only the ties supported by each fixture. A bound object without matching entries stays untied. The project-call check must
   exclude the registration's own line and preserve independent calls. Do not infer a route from a shared name.
3. In `TestJavaRegistrationReceipts` generate a CLI pair. Include a supported HTTP handler in a separate
   top-level class in the same file. In a class with no handlers, bind a project object `bus` in an earlier
   statement. Pass `bus.install(this::observe)` where `observe` is a unique, otherwise uncalled private method
   with no arguments. No entry uses `bus`. Require exactly one untied row in `shared_code.registrations` in both
   readers. Check the definition, handoff, object binding, `ObjectTieNone` and empty `EntryIDs`. Add
   `this.observe()` on another line while retaining the handoff. Both readers must then show zero saved
   registration rows for that method. Repeat the original case with an unresolved receiver and require zero
   saved rows for it. Candidates kept in memory for judgment do not count as saved registrations.
   Verify bounded totals when calls or files are unread.
   Require both readers to reject inconsistent digests, invalid ranges and false object ties. Show that adding
   registration evidence alone cannot change a judgment, control or a proven invocation. Compare debug output
   and saved records independently.
4. Follow the common gates. Stop if an unavailable binding would have to be invented to satisfy the collector.
   Record that case as unsupported and revisit the prerequisite before enabling it.

**Implementation brief.** Work from the merged base in the assigned checkout. Make the first assertion fail,
add the Java value collector, then integrate through the existing registration pipeline. Give the lead a tested
positive, unresolved case and cost measurements. The lead owns shared edits and the run log. No open question
blocks the initial fixture.

- [ ] The three test groups and cross-language checks pass on the final revision.
- [ ] A fresh reviewer verifies the handoff and absence of invented execution. CI passes and the owner accepts.

## Implementation and review change log

Initial plan for the middleware evidence requested alongside shared Java methods.

Required one saved untied method, independent direct-call suppression and a file map.

Distinguished saved rows from candidates retained only in memory. Added the unresolved receiver control.

### 2026-12-25 · Java method references

The reader shares the callable table built by HTTP discovery. It collects a direct reference on a simple
receiver inside an instance method. A supported call inside an `if` retains the conditional limit. A nested
block that declares locals is outside the first binding. Owners with a superclass or implemented interfaces
are excluded because inherited types can hide the name of a receiver. A separate call inside the same class
or its nest suppresses the row. A candidate with no resolved object stays in memory.

`TestJavaRegistrationFacts` and `TestJavaRegistrationIdentity` check the four ranges and independent owners.
`TestJavaRegistrationOwnership` checks routes and the separate browser entry. `TestJavaRegistrationListing`
compares the optional listing and the saved rows. `TestJavaRegistrationReceipts` checks both readers, including
three damaged records and a valid report beside an unread file. These tests run with
`go test -run '^TestJavaRegistration' ./scan/internal/langjava ./scan/internal/pipeline ./scan/cli ./agent/cli`.

On one inert file, five repetitions with no references cost one additional allocation per run at the median.
At 128 references the reader with registration used 14,265 allocations against 3,643 with collection disabled.
The saved rows stopped at 64 while the collector retained the candidates for the existing in-memory protocol.
These trials measure the cost of collecting evidence. They do not evaluate judgment accuracy or establish
which entries run a callback.

### 2026-12-26 · Registration review

The handler and controller annotations now reach the shared collector. The collector excludes the class
that owns a registered handler. Two same-named handoffs remain distinct because neither calls the
zero-argument target. Names inherited from `Object` remain unverified. The new controls are
`TestJavaRegistrationControllerScope`, `TestJavaRegistrationReceiverArity` and
`TestJavaRegistrationImplicitOverload`.

`TestJavaRegistrationFolder` checks the same folder set with and without a sibling reference and across
both file orders. Every registered handler supplies its marks, even when its class has no reference.
The folder set can include an HTTP entry. The saved registration still has no entry link.

The callable walk now groups invocations by top-level declaration only for files that contain `::`.
The registration reader reuses those nodes before the tree closes. `TestJavaRegistrationCalls` covers
an initializer, nested classes and a separate class that declares a method of the same name.
In five runs on an inert class with one handoff and 4,000 unrelated calls, removing the second walk
reduced median allocations from 120,888 to 64,771. The same class without a handoff stayed near 56,380.
These counts describe this fixture only.

After registration moved into the runner, only eight tests still called the two-result wrapper.
Those tests now call `RunWithRegistrations` directly and discard the collector rows where unnecessary.
