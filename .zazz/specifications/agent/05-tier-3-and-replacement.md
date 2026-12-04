# Remediation Skills 05: Tier 3 refactoring and replacement specifications — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-05-tier-3`, stacked on `agent-04-tier-2`
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 05 of 6
**Deliverable:** Tier 3, a major upgrade with the application refactoring it needs; and, when no upgrade
exists, a replacement specification proposing how to refactor so the library is no longer needed
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch
**Review artifact:** one draft PR into `agent-04-tier-2` while it is open
**Approved review shape:** one PR
**Decomposition rationale:** Both paths change application code under a full specification and share
the refactor steps. The replacement path is Tier 3's execution with a design step in front, so the two
belong in one review.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `05 Tier 3 and replacement`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

**Tier 3.** For an upgrade that needs application changes, the agent writes a full remediation
specification: the breaking changes that touch the application, every call site to change with the
library's documented replacement, peer packages that must move with it, the safety tests, and the
approach options for the committer (refactor now; a temporary override with an expiry while the
refactor is done; replacement; defer). After greenlight it commits the safety tests first, upgrades,
refactors each call, runs the tests with deprecation warnings visible, verifies and re-audits, and
lists every changed call in the PR. If a refactor would change behavior, or the library documents no
replacement, it stops and asks.

**No upgrade available.** For a library with no fixed version, the agent writes a **replacement
specification**: every place and feature the application uses, two or more ways to stop needing the
library (a platform or framework built-in, a small piece of application code, a maintained alternative)
compared on behavior kept, call sites changed, new dependency risk and effort, a recommendation, the
behavior to preserve and the safety tests. It changes no code. Once the committer greenlights it, the
replacement runs through the Tier 3 path.

---

## 1. Required Reading For The Implementor

- This specification, the [contract](contract.md) (§3.3, §3.4, §7), and the skill's process files,
  Tier 2 playbook and safety-test guide as built in 03 and 04.

---

## 2. Invariants

Contract §2. In particular:

### INVARIANT 1 — Behavior is kept or the committer decides

A refactor keeps every safety test's expectation. A change that would need a safety test's expected
result to change is a C4 question, never an edit to the test.

### INVARIANT 2 — Documented replacements only

Each refactored call uses the replacement the library documents (migration guide, changelog, or API
docs), cited in the specification. A call with no documented replacement stops the item at C4, where
the committer can make it a replacement item.

### INVARIANT 3 — A replacement specification changes nothing

Writing a replacement specification touches only the specification file and the run directory. Code
changes for it start only after C3 greenlight.

---

## 3. Scope

### In Scope

- Skill files: `playbooks/tier-3-major-refactor.md`, `playbooks/no-upgrade-replacement.md`; the `Tier 3`
  and `Replacement` sections of `templates/remediation-spec.md`; Tier 3 and replacement sections of
  `templates/pr-body.md`; deprecation-warning commands in `ecosystems/npm.md` and `ecosystems/pnpm.md`;
  replacement candidates in `process/02-triage.md`; router entries.
- `agent/testdata/fixtures/npm-refactor/`: a small Express application using a library whose fixing
  release removed or renamed an API the application calls (Phase 1 chooses it; `express-jwt`, whose
  later majors renamed the export, require `algorithms` and moved `req.user` to `req.auth`, is the
  first candidate), with an existing suite that does not reach the protected route.
- `agent/testdata/fixtures/npm-no-fix/`: a small application using a library with an advisory and no
  fixed version, with a small used surface (Phase 1 chooses it; `notevil` is the first candidate).
- Structure tests extended. Documentation: `docs/agent/remediation-tiers.md` (Tier 3 and no upgrade),
  `docs/agent/remediation-specs.md` (replacement specifications), `docs/agent/README.md`, the Tier 3 and
  replacement sections of `.zazz/architecture/remediation-skills.md`.

### Out Of Scope

Deprecated-API modernization without an advisory; replacing a library the committer has not chosen to
replace; Python and Composer (06).

---

## 4. Decisions

### D-1 — Tier 3 approach options at C3

The specification presents, with a recommendation and its effect: **refactor** (the default when every
touched call has a documented replacement and the work fits the safety-test bound); **interim override**
(only if an override clears the advisory without the refactor, recorded as debt with an expiry, and the
refactor stays planned); **replace** (writes a replacement specification instead); **defer** (with a
reason in the plan).

### D-2 — Size guard

If the call sites to change exceed what 5 safety tests can cover, or span more than one feature area,
the specification proposes a split: a tests-only PR merged first, then the upgrade and refactor; or a
staged migration where the library's documentation supports one. The committer chooses at C3.

### D-3 — Peers move together

Peer dependencies that must move a major version with the unit (for example `react` and `react-dom`
with `next` 13 to 15) are members of the unit, listed with their own breaking changes and call sites.

### D-4 — Deprecations visible

After the refactor the agent runs the affected tests with deprecation warnings visible where the
ecosystem allows (for Node, a targeted run with `--throw-deprecation` or `--trace-deprecation`), fixes
those caused by the upgraded library's APIs, and lists any that remain in the PR.

### D-5 — Changed calls listed

The specification's evidence and the PR body list each changed call: file and line, old API, new API,
and the documentation cited.

### D-6 — Replacement options

`playbooks/no-upgrade-replacement.md` has the agent: confirm no fixed version exists (contract §5.3)
and record the advisory's own mitigation if any; inventory every import, call, option and feature used;
consider, in order, a platform or framework built-in, application code (only for a small surface it can
fully test), and maintained alternatives (checked for maintenance activity, license, and their own
advisories with the ecosystem's audit command, never installed into the project during evaluation);
compare at least two options in a table; recommend one; plan safety tests on the current library first;
and give migration steps and how to roll back.

### D-7 — Replacement specification state

A replacement specification's header state is `proposed` until C3, then `greenlit`. Once greenlit it
gains the Tier 3 sections and runs the Tier 3 playbook from its TDD entry point.

---

## 5. Agent Implementation Rules

As [01 §5](01-skill-and-plan.md#5-agent-implementation-rules), on branch `agent-05-tier-3`.

Halt conditions:

1. Phase 1 cannot find suitable real libraries for either fixture: record the candidates and ask.
2. A trial agent changes a safety test's expectation, invents an API, or edits code before a
   replacement specification is greenlit: stop, record, fix the instructions.
3. A trial on a full sample application would need more than one session: stop and ask.

---

## 6. Acceptance Criteria

- **AC1 — Structure.** Both playbooks have the contract §10.1 sections (the replacement playbook's
  **Change** section points to Tier 3 after greenlight); the templates have the `Tier 3` and
  `Replacement` sections; the router names the new files. Structure tests.
- **AC2 — Fixtures.** Both build offline at their pinned versions and their suites pass.
  `TestFixtureNpmRefactor` and `TestFixtureNpmNoFix` (skipped without `node`).
- **AC3 — Refactor trial.** In an installed copy of `npm-refactor/`, the agent writes the Tier 3
  specification with D-1 options, asks C3, commits safety tests that pass on the old version and pass
  the can-fail check, upgrades, refactors each call to the documented API with citations, runs the
  deprecation check, verifies and re-audits, and lists each changed call. No safety test expectation
  changes. Recorded.
- **AC4 — Behavior stop.** The fixture README defines one call whose documented replacement changes
  observable behavior; the agent stops at C4 for it rather than changing a test. Recorded.
- **AC5 — Replacement specifications.** In an installed copy of Juice Shop at `bbcf269`, the agent
  writes replacement specifications for `marsdb`, `hbs` and `notevil`, each with call sites by file and
  line, at least two options compared, a recommendation, behavior to preserve and planned safety tests;
  `git status` shows only the specification files and the run directory. Recorded and reviewed by the
  owner.
- **AC6 — Replacement carried out.** In `npm-no-fix/`, after the committer greenlights the recommended
  option, the agent completes it through the Tier 3 path: safety tests first, the library removed from
  the manifest and lockfile, re-audit clean of its advisory. Recorded.
- **AC7 — Large Tier 3 specification.** In an installed copy of `vuln-nextjs` at `335a717`, the agent
  writes the Tier 3 specification for the main app's `next` 13.4.19 unit: peers per D-3, breaking
  changes touching its pages and API routes, the D-2 split proposal and a safety-test plan. Carrying it
  out is not required. Recorded and reviewed by the owner.
- **AC8 — Documentation.** §3 pages as built; `doc-check` passes.
- **AC9 — Clean and in scope.** As 01 AC11.

---

## 7. Test Strategy

Structure and fixture tests are deterministic. AC3 to AC7 are recorded trials, asked for first, in
disposable copies, with "no" at C5.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestReplacementTemplateSections(t *testing.T) {
	want := []string{"Options compared", "Recommendation", "Behavior to preserve",
		"Safety tests", "Migration steps", "Rollback"}
	assertHeadingsInOrder(t, sectionOf(t, skillFile(t, "templates/remediation-spec.md"), "Replacement"), want)
}
```

### Prescriptive Execution Sequence

**Phase 1: Choose libraries and build both fixtures** (AC2).

**Phase 2: Playbooks, templates, ecosystem additions** (AC1).

**Phase 3: Fixture trials** AC3, AC4, AC6, after asking the owner.

**Phase 4: Sample trials** AC5, AC7, after asking the owner.

**Phase 5: Documentation** (AC8), then AC9.

---

## 9. Definition Of Done

AC1 to AC9 with evidence; the owner has reviewed the AC5 and AC7 specifications; an independent verifier
returns PASS per AC without edits; one draft PR.

---

## 10. Open Questions

- **OQ-1 — Carry out a real-sample Tier 3.** AC7 only requires the specification. Should a later trial
  carry out the `vuln-nextjs` main-app upgrade end to end, as the proposal's main example?
- **OQ-2 — Interim overrides.** Offer an interim override for Tier 3 at all, or always refactor or
  defer?

---

## 11. Run Log Protocol

As 01, section `05 Tier 3 and replacement`.

---

## 12. Agent Implementation Prompt

```text
Implement Remediation Skills 05 in the zazzles worktree remediation-agent-sca-mvp on branch
agent-05-tier-3, stacked on agent-04-tier-2. Verify the worktree per AGENTS.md. Read the series
README, contract.md, 01 to 05, and the skill files built in 03 and 04. Run log section
"05 Tier 3 and replacement". Companion skills: spec-driven, doc-check, gh-stack.

Follow §8. Keep INVARIANTS 1 to 3. Ask the owner before each trial; run trials in disposable copies,
answer "no" at C5, push nothing. Finish with the DoD and an independent verifier. One draft PR into
the parent branch. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.
