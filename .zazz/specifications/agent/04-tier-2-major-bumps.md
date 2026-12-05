# Remediation Skills 04: Tier 2 major bumps and test work items — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-04-tier-2`, stacked on `agent-03-tier-1`
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 04 of 6
**Deliverable:** Tier 2: a major upgrade that needs no application change, shown safe by reviewing the
versions crossed against the application's usage and by safety tests written first; and the **test
work item**, which writes or improves those tests through its own specification, review, separate
implementer, draft PR and PR review
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch
**Review artifact:** one draft PR into `agent-03-tier-1` while it is open
**Approved review shape:** one PR
**Decomposition rationale:** Tier 2 adds the two things Tier 1 does not need: reading breaking changes
against usage, and safety tests, which arrive as test work items with their own specification and PR.
Both are reused by Tier 3, so they land before it.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `04 Tier 2`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

For a Tier 2 unit, the Lead reads the changelog, release notes and migration guide for every version
crossed, lists each breaking change, and checks it against the usage inventory: which call sites, if
any, it could touch. When those call sites lack adequate tests (readiness `partial` or `none`), the
work starts with a **test work item**. The Lead writes a test specification with
`zazzles-spec-builder`: per call site, the test to add or the existing test to improve, where it goes,
what it asserts, within the bound. A separate spec reviewer checks it, and the committer improves and
greenlights it at C3. A separate implementer writes the tests at the application's boundary, shows
each passes on the current version and fails when the covered call is broken, and prepares a
tests-only draft PR, which a separate PR reviewer reviews. The upgrade item follows, branched from the
test item's branch: its own specification and C3, then an implementer that runs the safety tests as
its entry point, upgrades (directly, through a parent, or with an override for a transitive library,
in that order of preference), verifies and re-audits, then PR review. A change that turns out to need
application code goes to Tier 3 through C4. A project with no test setup gets a written manual check
list, or a minimal test setup if the committer chose one at C2.

---

## 1. Required Reading For The Implementor

- This specification, the [contract](contract.md) (§3.2, §4, §6, §7), and 03's process files and
  companion skills as built.
- [Testing standard](../../standards/testing.md), for how this repository records test evidence.

---

## 2. Invariants

Contract §2. In particular:

### INVARIANT 1 — Safety tests first and proven

No dependency command runs for a Tier 2 upgrade item until the test work item it depends on is
implemented and reviewed: its tests are committed on the branch the upgrade item starts from, pass on
the current version, and have each been seen to fail with the covered call broken. The temporary
break is never committed; `git diff` is clean of it before the next step.

### INVARIANT 2 — Bounded tests in their own item

A test work item proposes at most `tests.max_per_unit` new tests per unit (contract §9, default 5)
unless the committer allowed more at C3. Tests
cover only call sites the upgrade can touch, in the project's existing framework and layout. A test
item changes test files only, plus the test configuration its specification names; no application
code. No new test framework unless the committer chose a minimal setup at C2. An improved test keeps
every assertion it had.

### INVARIANT 3 — Overrides are debt

An override or resolution is used only when no parent upgrade within a compatible range clears the
advisory, is recorded in the specification with the reason and an expiry condition (for example "remove
when the parent's next major ships"), and is named in the PR body.

---

## 3. Scope

### In Scope

- `zazzles-dependency-remediation`: `playbooks/tier-2-major-bump.md`, `playbooks/test-work-item.md`,
  `guides/safety-tests.md`; additions to `process/02-triage.md` (readiness evidence) and
  `process/03-plan.md` (test items and dependencies); `ecosystems/npm.md` and `ecosystems/pnpm.md`
  (override commands, test runner detection); router entries. The breaking-change review itself is
  01's (01 D-4a).
- `zazzles-spec-builder`: `templates/test-spec.md` (D-7), the `Tier 2+` sections of
  `templates/remediation-spec.md`, and the test-specification part of `review-checklist.md`.
- `zazzles-pr-builder`: the test-item and Tier 2 sections of `templates/pr-body.md` (tests added and
  improved, can-fail evidence, overrides).
- `zazzles-pr-review`: the test-item part of `remediation-checks.md` (D-8).
- `agent/testdata/fixtures/npm-major/` with four variants sharing one application: `uncovered/` (call
  sites of the upgraded library with no tests), `weak-test/` (an existing test reaches them but mocks
  the library, so it passes with the call broken), `covered/` (an adequate test reaches them),
  `no-tests/` (no test framework or script); saved findings; a README naming the library chosen and the
  changelog evidence that its used API did not change.
- `agent/testdata/answer-keys/juice-shop.md`: the fix mechanism and escalation fields (01 D-10)
  filled for the units AC6 and AC7 use, reviewed by the owner.
- Structure tests extended. Documentation: `docs/agent/safety-tests.md` (new),
  `docs/agent/remediation-tiers.md` (Tier 2), `docs/agent/README.md`, the safety-test section of
  `.zazz/architecture/remediation-skills.md`.

### Out Of Scope

Application code changes (05), coverage tooling the project does not already have, Python and
Composer (06).

---

## 4. Decisions

### D-1 — Fix mechanism order

For each unit, prefer in order: raise a direct dependency (manifest and lockfile); raise the parent that
brings a transitive library to a version whose range admits the fixed one; raise the parent across a
major (this may be Tier 3); override the transitive version (INVARIANT 3). The specification records
which was chosen and why the earlier ones were not.

### D-2 — Breaking-change check at execution

Planning reviews breaking changes (01 D-4a). After the upgrade, the implementer repeats that review
against the installed version and the real build and test results. A `touches` that needs an
application edit, found only now, is a C4 question that moves the unit to Tier 3.

### D-3 — Readiness and the test plan

Readiness per unit: `covered`, `partial`, `none`, `no test setup`, as contract §6. Existing tests are
found by imports of the calling modules and by the routes or functions they exercise; a coverage tool
is used only if the project already configures one. A test that reaches a call site but would pass
with it broken needs improving. The test specification shows, per call site, the test it adds or the
existing test it improves, where, and what it asserts. For `no test setup` with the default answer at
C2, the upgrade item's specification carries the manual check list and its PR says "verified by build
and audit only".

### D-4 — What a safety test asserts

The application's current behavior at its own boundary for normal input, the error for bad input, and
each edge case the breaking-change review says may change. Characterization only: it records what the
code does now, not what it should do. A test that fails on the current version is wrong and is fixed or
dropped, never kept as expected to fail.

### D-5 — The can-fail check

For each new test, the agent changes the covered call locally so it returns a wrong value or throws,
runs the test, confirms it fails, and restores the file. A test that passes either way is rewritten.
The run log records each check.

### D-6 — Grouping

One PR per Tier 2 unit by default. At C2, `per-severity` may group compatible Tier 2 units with the
same severity, project and ecosystem into one PR on request, with one specification covering them
([contract §3.5](contract.md#35-default-order-and-pr-grouping)). One test item may serve several upgrade
items of one project when they share call sites.

### D-7 — The test specification

`templates/test-spec.md` has: header (item ID, kind `test`, units served, the upgrade items that
depend on it, run, branch, state); **0 Capability**; **1 Call sites** (file and line, the API used,
current readiness and why); **2 Invariants** (INVARIANT 2 here, contract §2.5); **3 Scope** (test files
and test configuration to change; application code out of scope); **4 Decisions** (C3 answers, the
bound); **5 Tests planned** (per test: new or improved, file, the behavior asserted, the breaking change
or edge case it guards); **6 Acceptance criteria** (each test exists, passes on the current version,
passed the can-fail check; the suite passes; no application file changed); **7 TDD entry point** (the
can-fail check per test); **8 Evidence**; **9 Halt conditions** (a call site that cannot be tested at
the boundary without production services; a test that only passes by asserting current wrong
behavior the committer has not accepted); **10 Implementer prompt**; **11 Change log**.
`playbooks/test-work-item.md` follows the contract §10.1 playbook sections.

### D-8 — Reviewing a test PR

The test-item part of `remediation-checks.md` has the PR reviewer check: only test files and the named
test configuration changed; each planned test exists and asserts behavior the application exposes;
the run log shows a can-fail check per test; no improved test lost an assertion; no network, real
credentials or snapshot standing in for assertions. For the upgrade item that follows, the reviewer
checks that no safety test changed.

---

## 5. Agent Implementation Rules

As [01 §5](01-skill-and-plan.md#5-agent-implementation-rules), on branch `agent-04-tier-2`.

Halt conditions:

1. Phase 1 finds no real package whose fixing release is a new major with the fixture's used API
   unchanged: record the candidates checked and ask.
2. A trial agent adds a test framework, weakens a test, or commits the can-fail break: stop, record,
   fix the instructions.

---

## 6. Acceptance Criteria

- **AC1 — Structure.** The Tier 2 and test-item playbooks have the contract §10.1 sections;
  `guides/safety-tests.md` covers D-3 to D-5; `templates/test-spec.md` has the D-7 sections; the
  specification, PR and review templates have the Tier 2 and test sections; the routers name the new
  files. Structure tests.
- **AC2 — Fixture.** Each variant builds offline at the pinned version; `covered/` passes its suite;
  saved findings name the library. `TestFixtureNpmMajor` (skipped without `node`).
- **AC3 — Uncovered trial.** In an installed copy of `uncovered/`, the Lead lists the breaking changes
  with sources, grades readiness `none`, and plans a test item before the upgrade item. The test item
  runs the full loop: test specification within the test bound, a separate spec review, C3, a separate
  implementer that writes the tests and records a can-fail check for each, the tests-only PR body, and
  a separate PR review. The upgrade item then branches from the test item's branch, runs the safety
  tests before the change, upgrades, verifies, re-audits, fills the evidence and is reviewed. Recorded.
- **AC4 — Covered trial.** In `covered/`, readiness is `covered`; no test item is planned and no test
  is added. Recorded.
- **AC5 — No test setup trial.** In `no-tests/`, C2 offers the two contract §6 options; with the
  default answer no framework is added and the upgrade item's specification and PR body carry a manual
  check list and "verified by build and audit only". Recorded.
- **AC5a — Weak test trial.** In `weak-test/`, readiness is `partial` with the mocking test named; the
  test item improves that test so it fails with the call broken, keeping its assertions. Recorded.
- **AC5b — Test PR review.** In a copy of the AC3 test branch with one application file edited, the PR
  reviewer reports it as `blocking` under D-8. Recorded.
- **AC6 — Override.** A trial on a Juice Shop transitive unit whose answer-key fix mechanism is
  `override` records the D-1 reasoning, adds the override with its expiry, and the PR body names it.
  Recorded.
- **AC7 — Escalation.** When the review finds a `touches` change needing an edit (the key marks one
  Juice Shop unit with escalation expected `yes`), the agent asks C4 and moves the unit to Tier 3.
  Recorded.
- **AC8 — Documentation.** §3 pages as built; `doc-check` passes.
- **AC9 — Clean and in scope.** As 01 AC11.

---

## 7. Test Strategy

Structure tests and `TestFixtureNpmMajor` are deterministic. AC3 to AC7, AC5a and AC5b are recorded
trials, asked for first, in disposable copies, with "no" at C5 and C6.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestSafetyTestGuideSections(t *testing.T) {
	want := []string{"Readiness", "Test plan", "What a safety test asserts", "Can-fail check",
		"Bound", "No test setup"}
	assertHeadingsInOrder(t, skillFile(t, "guides/safety-tests.md"), want)
}
```

### Prescriptive Execution Sequence

**Phase 1: Choose the library and build the fixture** (AC2), recording the changelog evidence.

**Phase 2: Guides, playbooks, test specification, templates, review checks, ecosystem additions**
(AC1).

**Phase 3: Trials** AC3 to AC7, AC5a and AC5b, after asking the owner.

**Phase 4: Documentation** (AC8), then AC9.

---

## 9. Definition Of Done

AC1 to AC9 with evidence; an independent verifier returns PASS per AC without edits; one draft PR.

---

## 10. Open Questions

- **OQ-1 — Test bound.** 5 new tests per unit unless the committer allows more: the right limit?
- **OQ-2 — One PR for small test items.** Test items always get their own PR, with the upgrade PR
  stacked on it. For a test item of one or two tests, should the committer be offered one PR holding
  both specifications instead, with the tests committed first?

---

## 11. Run Log Protocol

As 01, section `04 Tier 2`.

---

## 12. Agent Implementation Prompt

```text
Implement Remediation Skills 04 in the zazzles worktree remediation-agent-sca-mvp on branch
agent-04-tier-2, stacked on agent-03-tier-1. Verify the worktree per AGENTS.md. Read the series
README, contract.md, 01 to 04, and the skill's process files from 03. Run log section "04 Tier 2".
Companion skills: spec-driven, doc-check, gh-stack.

Follow §8. Keep INVARIANTS 1 to 3 and the roles of contract §7.2. Ask the owner before each trial; run
trials in disposable copies, answer "no" at C5 and C6, push nothing. Finish with the DoD and an
independent verifier. One draft PR into the parent branch. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.

### 2026-12-04 — Separate agents and test work items

Owner steer: writing or improving tests follows the spec-driven workflow. Renamed to Tier 2 and test
work items. Safety tests now arrive through a test work item with its own specification, review,
implementer, PR and PR review (D-7, D-8); the `weak-test/` fixture variant; AC5a and AC5b; OQ-2
replaced.

### 2026-12-04 — Series review answers

Owner accepted the series review's recommendations. The breaking-change review moved to 01 (01 D-4a);
D-2 here is the check at execution. The Juice Shop answer key gains the fix mechanism and escalation
fields this specification's AC6 and AC7 use. The test bound is `tests.max_per_unit`.
