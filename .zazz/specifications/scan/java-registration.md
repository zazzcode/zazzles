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
The Java implementer owns new `registrations.go`, `value_uses.go` and their tests under `scan/internal/langjava`.
The lead integrates with that reader's file walk, `scan/internal/pipeline`, both CLI test suites, the package map
and middleware coverage. Do not add a second route finder, grading rule, provider list or general resolver.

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
   only the ties supported by each fixture. An unmatched receiver stays untied. The project-call check must
   exclude the registration's own line and preserve independent calls. Do not infer a route from a shared name.
3. In `TestJavaRegistrationReceipts` generate a CLI pair. Verify the saved definition and handoff where selected
   by the collector, the current behavior for untied rows, and bounded totals when calls or files are unread.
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
