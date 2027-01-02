# Refactor without losing a finding

Use this card when callers, runtime, ownership or a public contract change.
For a source refactor, keep the [Code Scan handoff](sources.md) active.
Apply the shared design and behavior checks below. Use the dependency
sequence only if the change also requires a package or runtime migration.

## Propose the design in the target repository

Use `zazzles-spec-builder` for refactors and other design changes. Keep routine compatible
dependency updates and CI repairs in the work record and implementation PR.
A change to runtime behavior, callers, ownership or a public contract needs
a design even when the dependency version change looks small.

Read `.zazzles/specs/README.md`. Add a specification and a row in
`.zazzles/specs/specs-index.md`. Follow target conventions for any required
alternative location and link the document from the index.
`.zazzles/specs/` is the default place. If the project's preferences or the
owner name another one, use it. When that place is private, keep the same
review and pinned revision, and give the owner its location in the report. In
the PR, state the decision, the reasons, the checks and that a reviewed design
exists, without a link or a local path. Open no specification-only draft for a
private design, and put no link to it in the index or a draft. Identify affected
findings and the owner. Plan the implementation's review units in the
specification before writing code, as described below. When authorized, open
a specification-only draft. Get independent review of the design and its
unit plan: boundaries, parents, estimates and planned exceptions. Save the
report as [branch management](stack.md#publish-and-maintain) says. Pin the reviewed revision in the
index and link each implementation draft. Repeat review if the design changes.
The draft PR is the owner review gate. Implement and test authorized changes
without waiting for owner approval unless explicit target rules require it.
For dependency work, treat an [end-of-life runtime](runtimes.md) as early
migration work. Carry the design through to a tested draft even if no package
advisory is open. For source-only work, record any required runtime migration
separately. Hold only the work that depends on it until authorized and verified.
A proposal stays a proposal until approved and merged. Record these events
separately. Preserve signed review, dispatch and delivery requirements.

Keep every PR in draft through independent agent review, fixes and re-review
of the final head. Only the owner marks it ready after review passes and
they are satisfied. Follow [branch management](stack.md) for alternatives.

## Sequence the refactor

Plan implementation as [review units](stack.md#choose-review-units) that
each install and pass checks. Before implementation, list each layer in the
specification with its branch, parent, prerequisites, review areas, estimated
counted files, checks and any planned exception. For each layer also state what
behavior changes, or that none does, and what will prove it. Include the layers
that need no design of their own, such as a refresh or an override. Keep each layer reviewable by one independent
review agent in one pass. Estimate from the caller inventory: callers, tests, manifests and
locks per group. A unit that outgrows its estimate means re-planning the
remaining work, not cutting up a finished branch.

For a source refactor, group callers by the behavior they share. Pin the
reviewed design and [test each affected path](behavior.md) before changing
the shared code. Recheck the affected group after each slice and return to
the source handoff for final verification.

### Dependency and runtime migration

1. Pin the reviewed design. Inventory callers, intended success and error
   behavior, controls and the rollback plan.
2. Add a small compatibility slice on the existing runtime or dependency: an
   API usable on both versions or a temporary adapter. Add behavior tests
   before moving callers. Verify that the slice installs and runs on its
   supported baseline.
3. Migrate independently reviewable caller groups or modules with their
   tests. Check ordinary success and error behavior and document deliberate
   changes. Keep the adapter until every group that depends on it moves.
4. Apply the final resolver bump or runtime change in its owning layer.
   Remove the temporary adapter and prove every remaining caller works on
   the chosen version. Keep dependency scope evidence and behavior evidence
   distinct, with separate pairs for the original baseline and the immediate
   parent. Recheck the integrated final revision when available.

Example: two small caller modules use an API that changes in a dependency
update that needs a newer runtime. Layer one adds a dual-compatible API or
adapter, moves both caller groups and verifies their success and error
behavior on the existing runtime. The groups share that layer only because
together with the adapter they fit one review pass. Layer two updates the runtime pin with
the minimum resolver changes needed to install, kept together when
separating them would break the install, and verifies the new runtime in
its intended environments. Layer three applies the dependent package bump,
removes the adapter and repeats the scope comparisons and behavior checks.
An independent workspace cleanup is a [sibling](stack.md#what-a-draft-stands-on) of these layers. When
the caller groups do not fit one review pass with the adapter, layer one
holds only the adapter and its tests, and each caller group gets its own
chained layer. Record a `depth` exception with
its reason and checks rather than folding groups together.

## Verify the refactor

Open design work before changing callers, runtime, public behavior or ownership.
Inventory every caller and API, normal and error behavior, data flow, public
contract, rollback and affected tests. Mark authentication, persistence, trust
boundaries and public API changes consequential. Review the design independently.

Use the [regression and PR checklist](behavior.md) for each caller group.
Retain the reviewed design revision with the test evidence.

Run suites with mutable fixtures separately from a fresh state. Keep initial
failures and investigate any difference from CI. After the last manifest edit,
regenerate only justified snapshots and check the diff against a fresh baseline.
Record expected behavior changes and preserve positive and rejection coverage.

Rehearse the reviewed design in an authorized isolated environment. Qualify source,
runtime and behavior independently. Keep every finding open until verification.
