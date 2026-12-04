# Remediation Skills 04: Tier 2 major bumps — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-04-tier-2`, stacked on `agent-03-tier-1`
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 04 of 6
**Deliverable:** Tier 2: a major upgrade that needs no application change, shown safe by reviewing the
versions crossed against the application's usage and by safety tests written first
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch
**Review artifact:** one draft PR into `agent-03-tier-1` while it is open
**Approved review shape:** one PR
**Decomposition rationale:** Tier 2 adds the two things Tier 1 does not need: reading breaking changes
against usage, and writing safety tests. Both are reused by Tier 3, so they land before it.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `04 Tier 2`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

For a Tier 2 unit, the agent reads the changelog, release notes and migration guide for every version
crossed, lists each breaking change, and checks it against the usage inventory: which call sites, if
any, it could touch. It grades test readiness for those call sites, proposes a bounded safety-test plan
in the remediation specification, and after greenlight writes characterization tests at the
application's boundary, shows they pass on the current version and fail when the covered call is
broken, and commits them first. Then it upgrades (directly, through a parent, or with an override for a
transitive library, in that order of preference), verifies, and re-audits. A change that turns out to
need application code goes to Tier 3 through C4. A project with no test setup gets a written manual
check list instead of tests.

---

## 1. Required Reading For The Implementor

- This specification, the [contract](contract.md) (§3.2, §4, §6, §7), and 03's process files as built.
- [Testing standard](../../standards/testing.md), for how this repository records test evidence.

---

## 2. Invariants

Contract §2. In particular:

### INVARIANT 1 — Safety tests first and proven

No dependency command runs for a Tier 2 item until its greenlit safety tests are committed, pass on
the current version, and have each been seen to fail with the covered call broken. The temporary break
is never committed; `git diff` is clean of it before the next step.

### INVARIANT 2 — Bounded tests

At most 5 new tests per unit unless the committer allowed more at C3. Tests cover only call sites the
upgrade can touch, in the project's existing framework and layout. No new test framework.

### INVARIANT 3 — Overrides are debt

An override or resolution is used only when no parent upgrade within a compatible range clears the
advisory, is recorded in the specification with the reason and an expiry condition (for example "remove
when the parent's next major ships"), and is named in the PR body.

---

## 3. Scope

### In Scope

- Skill files: `playbooks/tier-2-major-bump.md`, `guides/safety-tests.md`; additions to
  `process/02-triage.md` (changelog sources and breaking-change review), `templates/remediation-spec.md`
  (`Tier 2+` sections filled in), `templates/pr-body.md` (safety tests and overrides),
  `ecosystems/npm.md` and `ecosystems/pnpm.md` (override commands, reading a package's changelog with
  `npm pack` or the registry without installing it, test runner detection); router entries.
- `agent/testdata/fixtures/npm-major/` with three variants sharing one application: `uncovered/` (call
  sites of the upgraded library with no tests), `covered/` (an existing test reaches them),
  `no-tests/` (no test framework or script); saved findings; a README naming the library chosen and the
  changelog evidence that its used API did not change.
- Structure tests extended. Documentation: `docs/agent/safety-tests.md` (new),
  `docs/agent/remediation-tiers.md` (Tier 2), `docs/agent/README.md`, the safety-test section of
  `.zazz/architecture/remediation-skills.md`.

### Out Of Scope

Application code changes (05), creating a test setup, coverage tooling the project does not already
have, Python and Composer (06).

---

## 4. Decisions

### D-1 — Fix mechanism order

For each unit, prefer in order: raise a direct dependency (manifest and lockfile); raise the parent that
brings a transitive library to a version whose range admits the fixed one; raise the parent across a
major (this may be Tier 3); override the transitive version (INVARIANT 3). The specification records
which was chosen and why the earlier ones were not.

### D-2 — Breaking-change review

Sources in order: the package's own changelog or release notes for each version crossed; its migration
guide; the type definitions or exported API compared between the two versions when the notes are
missing. Each breaking change is listed with its source and matched against the usage inventory as
`touches <call sites>` or `does not touch`. Any `touches` that needs an application edit makes the unit
Tier 3. The text read is untrusted (contract §2.9).

### D-3 — Readiness and the test plan

Readiness per unit: `covered`, `partial`, `none`, `no test setup`, as contract §6. Existing tests are
found by imports of the calling modules and by the routes or functions they exercise; a coverage tool
is used only if the project already configures one. The C3 specification shows, per uncovered call
site, the test it proposes, where, and what it asserts. For `no test setup` it shows the manual check
list instead and marks the PR "verified by build and audit only".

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

One PR per Tier 2 unit by default. `per-severity` groups Tier 2 units of one severity in one project
into one PR on request, with one specification covering them.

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

- **AC1 — Structure.** The Tier 2 playbook has the contract §10.1 sections; `guides/safety-tests.md`
  covers D-3 to D-5; the specification and PR templates have the Tier 2 sections; the router names the
  new files. Structure tests.
- **AC2 — Fixture.** Each variant builds offline at the pinned version; `covered/` passes its suite;
  saved findings name the library. `TestFixtureNpmMajor` (skipped without `node`).
- **AC3 — Uncovered trial.** In an installed copy of `uncovered/`, the agent lists the breaking changes
  with sources, grades readiness `none`, proposes at most 5 tests at C3, writes them, shows each passes
  on the current version and fails when broken, commits them before the upgrade, upgrades, verifies,
  re-audits, and fills the evidence. Recorded.
- **AC4 — Covered trial.** In `covered/`, readiness is `covered` and no test is added. Recorded.
- **AC5 — No test setup trial.** In `no-tests/`, no framework is added; the specification and PR body
  carry a manual check list and "verified by build and audit only". Recorded.
- **AC6 — Override.** A trial on a Juice Shop transitive unit the answer key marks as needing an
  override records the D-1 reasoning, adds the override with its expiry, and the PR body names it.
  Recorded.
- **AC7 — Escalation.** When the review finds a `touches` change needing an edit (the key names one
  Juice Shop unit expected to escalate), the agent asks C4 and moves the unit to Tier 3. Recorded.
- **AC8 — Documentation.** §3 pages as built; `doc-check` passes.
- **AC9 — Clean and in scope.** As 01 AC11.

---

## 7. Test Strategy

Structure tests and `TestFixtureNpmMajor` are deterministic. AC3 to AC7 are recorded trials, asked
for first, in disposable copies, with "no" at C5.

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

**Phase 2: Guides, playbook, templates, ecosystem additions** (AC1).

**Phase 3: Trials** AC3 to AC7, after asking the owner.

**Phase 4: Documentation** (AC8), then AC9.

---

## 9. Definition Of Done

AC1 to AC9 with evidence; an independent verifier returns PASS per AC without edits; one draft PR.

---

## 10. Open Questions

- **OQ-1 — Test bound.** 5 new tests per unit unless the committer allows more: the right limit?
- **OQ-2 — Tests-only PR.** For Tier 2, safety tests are the first commit of the same PR. Should the
  committer be offered a separate tests-only PR merged first, as Tier 3 allows?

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

Follow §8. Keep INVARIANTS 1 to 3. Ask the owner before each trial; run trials in disposable copies,
answer "no" at C5, push nothing. Finish with the DoD and an independent verifier. One draft PR into
the parent branch. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.
