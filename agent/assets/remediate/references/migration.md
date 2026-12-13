# Refactor without losing a finding

## Propose the design in the target repository

Reserve a separate specification for refactors. Keep routine compatible
dependency updates and CI repairs in the work plan and implementation PR.
A change to runtime behavior, callers, ownership or a public contract needs
a design even when the dependency version change looks small.

Read `.zazzles/specs/README.md`. Add a specification and a row in
`.zazzles/specs/specs-index.md`. Follow target conventions for any required
alternative location and link the document from the index. Identify affected
findings and the owner. When authorized, open a specification-only draft.
Get independent review of the design. Pin the reviewed revision in the
index and link each implementation draft. Repeat review if the design changes.
The draft PR is the owner review gate. Implement and test authorized changes
without waiting for owner approval unless explicit target rules require it.
Treat an [end-of-life runtime](runtimes.md) as early migration work. Carry
the design through to a tested draft even if no package advisory is open.
A proposal stays a proposal until approved and merged. Record these events
separately. Preserve signed review, dispatch and delivery requirements.

Keep every PR in draft through independent agent review, fixes and re-review
of the final head. Only the owner marks it ready after review passes and
they are satisfied. Follow [branch management](stack.md) for alternatives.

## Verify the refactor

Open design work before changing callers, runtime, public behavior or ownership.
Inventory every caller and API, normal and error behavior, data flow, public
contract, rollback and affected tests. Mark authentication, persistence, trust
boundaries and public API changes consequential. Review the design independently.

Map missing assertions to case IDs. Supply tests for each gap. Run baseline,
candidate and negative controls using the same reviewed harness and runner.
Compare actual values to explicit expectations. Preserve setup, exit, teardown,
executed counts and original logs. A green empty suite, skipped case or control
that still passes is insufficient. Document the reason for every changed
expectation and flag it for the owner and any required signed approval.

Run suites with mutable fixtures separately from a fresh state. Keep initial
failures and investigate any difference from CI. After the last manifest edit,
regenerate only justified snapshots and check the diff against a fresh baseline.
Record expected behavior changes and preserve positive and rejection coverage.

Rehearse the reviewed design in an authorized isolated environment. Qualify source,
runtime and behavior independently. Keep every finding open until verification.
