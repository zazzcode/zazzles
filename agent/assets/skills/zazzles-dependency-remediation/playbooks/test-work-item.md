# Focused tests before a dependency change

## Planning card

Applies when a planned upgrade or replacement has an identified behavior gap that no existing test
or frozen baseline check reaches. Plan it as its own `test` item and PR ahead of the item it
unblocks, naming the gap and that item. Apply the test disposition review in
`guides/gate-evidence.md` to the
planned check. Reuse existing tests and frozen checks first. Choose the
narrowest test that exercises the real behavior on the original dependency:

| Behavior to prove | Usual boundary |
| --- | --- |
| Pure transformations, configuration decisions or error handling | Unit test with the project’s existing runner |
| Request handling, sessions, persistence or service interoperability | Direct API, HTTP or other integration test against disposable fixtures |
| Rendering, navigation or interaction that only a browser can observe | Focused browser test within the project’s normal suite |

For HTTP behavior that lacks sufficient regression coverage, default to a versioned Postman
Collection v2.1 run with pinned Newman. This applies to any application language. Use the
existing suite where it already proves the required behavior.

Include representative normal and error behavior the change can affect. A mocked dependency is
supporting evidence only when the real boundary still lacks a check. Gates: independent
specification review and implementation approval before tests are added, and each new assertion shown to detect a wrong
outcome. If the remediation depends on tests still unmerged, the stacking rule is in
`guides/pr-topology.md`.

A planning session stops reading here; the rest is for specify and implement.

## Specification

Use the repository's test conventions and the `zazzles-spec-builder` skill's `templates/remediation-spec.md`.
Name the missing behavior, the dependency path it exercises, exact commands, assertions,
fixtures, allowed files and configured test bound. Define how to show that each new assertion
detects a representative wrong outcome without weakening existing tests. Obtain independent
specification review and implementation approval before adding tests.

For a collection, bind the exact collection and runner versions, app URL, disposable fixture,
checked seed and required assertions. Run pinned Newman outside the application with a trusted
local environment and a nonzero result on failure. Document how to run the same collection in Postman
with equivalent inputs. Keep credentials and session data outside the collection and logs.
Run the same collection before and after the refactor or upgrade. Keep browser-only checks
in the browser suite.

## TDD entry point

Start an isolated test branch from the approved base. Prove the original dependency can be
materialized under existing policies and that the frozen baseline checks still fit the
new test's environment.

## Change

Add the approved tests against the original dependency. Keep dependency files and production
behavior unchanged. Use disposable local test effects and normal application operations.
Changes to existing tests or policies go through the committer's checkpoint.

## Verification

Run each new test against the original dependency and record pass results by name. Demonstrate
its ability to detect a wrong ordinary result using a temporary controlled fault in a disposable
copy. Restore the copy and verify the proposed diff contains only approved test changes. Then
run the agreed checks and record test process, wrapper and fixture outcomes.

## Escalation

If the check cannot reach the expected behavior or needs a broader fixture, runner or
behavior change, save the named result and bring the actual gap to plan change. Preserve prior
assertions and installation settings.

## PR

Prepare a test-only draft through draft publication. If the remediation depends on those tests and they are
still unmerged, use `guides/pr-topology.md` to target the test branch. Run the same tests on
that layer before and after the dependency change and record the parent commit. When the
tests are already on the integration branch, verify the remediation there.
