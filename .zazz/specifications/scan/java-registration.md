# Registered Java methods

## Capability and scope

Planned. Show a line that passes a project method as a value to other code. A line such as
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

Start with a method reference passed directly as a call argument inside a top-level class. Require a uniquely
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
