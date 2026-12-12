# Refactor without losing a finding

Open design work before changing callers, runtime, public behavior or ownership.
Inventory every caller and API, normal and error behavior, data flow, public
contract, rollback and affected tests. Mark authentication, persistence, trust
boundaries and public API changes consequential. Review the design independently.

Map missing assertions to case IDs. Supply tests for each gap. Run baseline,
candidate and negative controls using the same reviewed harness and runner.
Compare actual values to explicit expectations. Preserve setup, exit, teardown,
executed counts and original logs. A green empty suite, skipped case or control
that still passes is insufficient. Document the reason for every changed
expectation and obtain approval for the exact migration specification.

Run suites with mutable fixtures separately from a fresh state. Keep initial
failures and investigate any difference from CI. After the last manifest edit,
regenerate only justified snapshots and check the diff against a fresh baseline.
Record expected behavior changes and preserve positive and rejection coverage.

Rehearse the reviewed design in an authorized isolated environment. Qualify source,
runtime and behavior independently. Keep every finding open until verification.
