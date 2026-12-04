# Remediation Skills 03: Tier 1 minor bumps — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-03-tier-1`, stacked on `agent-02-install`
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 03 of 6
**Deliverable:** The remediation loop end to end for Tier 1: a remediation specification per batch, a
recorded baseline, the package-manager change, verification and re-audit, bisection of a failing
batch, escalation, and a draft PR the committer approves
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch
**Review artifact:** one draft PR into `agent-02-install` while it is open
**Approved review shape:** one PR
**Decomposition rationale:** Tier 1 is the simplest change, so it carries the shared execution steps
(specify, implement, verify, PR) that Tiers 2 and 3 reuse. Landing them with the easiest tier lets the
loop be proven before safety tests and refactoring are added.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `03 Tier 1`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

From an approved plan, the agent takes the Tier 1 group (patch and minor bumps with no breaking change
for this application), writes a short remediation specification for the batch, and asks the committer
to greenlight it. It records the build and test baseline on a clean branch, applies each bump with the
package manager, reviews the lockfile diff for unexpected packages, runs the build and the existing
suite, and re-audits to show the targeted advisories gone and none added. If the batch fails, it
bisects to find the bump that breaks, moves that unit to Tier 2 or 3 with the committer's sign-off,
and keeps the rest. It fills the specification's evidence, writes the PR body, and pushes a draft PR
only when the committer says so.

---

## 1. Required Reading For The Implementor

- This specification, the [contract](contract.md) (§3.1, §7, §8, §9), [01](01-skill-and-plan.md) D-5 and
  D-8, and [02](02-install.md) §0.
- `.agents/skills/spec-driven/SKILL.md`: lifecycle, AC/TDD loop, change protocol. The skill's process
  files adapt it; they must not contradict it.
- `.agents/skills/pr-builder/PR-TEMPLATE.md`: shape reference for `templates/pr-body.md`.

---

## 2. Invariants

Contract §2. In particular for this specification:

### INVARIANT 1 — Baseline before change

The build and test results on the unchanged branch are recorded in the run log and the specification
before the first dependency command runs.

### INVARIANT 2 — A failing batch is split, never forced

The agent never edits, skips or loosens a test, and never pins around a failure silently. A failure
leads to bisection and a C4 question.

### INVARIANT 3 — Unexpected lockfile changes stop the item

A package added, removed or moved a major version in the lockfile diff that the specification did not
predict is a C4 question before verification continues.

---

## 3. Scope

### In Scope

- Skill files: `process/04-specify.md`, `process/05-implement.md`, `process/06-verify.md`,
  `process/07-pull-request.md`, `playbooks/tier-1-minor-bump.md`, `templates/pr-body.md`; the
  **Change** sections of `ecosystems/npm.md` and `ecosystems/pnpm.md`; router entries in `SKILL.md`.
- `agent/testdata/fixtures/npm-batch/`: a small npm application (manifest, lockfile, a few source files,
  a test suite using Node's built-in test runner) pinned at five old patch or minor versions with
  advisories, one of which a test in the suite depends on in a way the bump breaks; its saved
  `findings.json` from `audit run`; a README stating what each part is for.
- `agent/assets_test.go`: playbook-section and template checks extended to the new files.
- Documentation: `docs/agent/remediation-tiers.md` (new: the tiers, Tier 1 in full),
  `docs/agent/remediation-specs.md` (new: what the remediation specification is, where it lives, how to
  review it), `docs/agent/checkpoints.md` (new: C1 to C5), `docs/agent/README.md`, `agent/README.md`,
  the process section of `.zazz/architecture/remediation-skills.md`.

### Out Of Scope

Safety-test writing (04), overrides for transitive majors (04), refactoring (05), Python and Composer
change commands (06).

---

## 4. Decisions

### D-1 — Spec-driven loop, shared by every tier

`process/04-specify.md` writes the remediation specification from `templates/remediation-spec.md`,
including only the sections for the item's tier, at the location contract §7 chooses, and asks C3.
`process/05-implement.md` runs the AC/TDD loop: baseline (INVARIANT 1), TDD entry point (for Tier 1
the baseline itself, since no new tests are written), change, verification, evidence; appends the run
log after each step; and applies the change protocol: a contract change needs C4, then the
specification body is updated in place and a change-log entry is appended. Tiers 2 and 3 reuse both
files and add their own steps through their playbooks.

### D-2 — Tier 1 greenlight can ride on the plan

At C2 the committer may answer "approve the Tier 1 specifications with the plan". The agent then writes
each Tier 1 batch specification, shows it in one message, and treats it as greenlit unless the
committer objects. The default remains a C3 question per batch.

### D-3 — Change commands per change kind

Each ecosystem file's **Change** section gives one command per change kind, verified in Phase 1 against
the installed npm and pnpm versions (recorded): direct dependency within its range (lockfile only);
direct dependency past its range (manifest and lockfile); transitive within its parents' ranges
(lockfile refresh of that package); parent bump. Install scripts stay as the project configured them.
The commands that need a newer package-manager version say so.

### D-4 — Bisection

When a batch fails, the agent restores the baseline, applies the first half of the units, verifies,
and halves again until each failing unit is isolated (at most `ceil(log2(n))` rounds for one failure).
It then asks C4 for each isolated unit: move to Tier 2 (no application change needed, for example an
updated test fixture the committer approves) or Tier 3 (application change needed), or defer. The rest
of the batch is re-verified as one change.

### D-5 — Re-audit comparison

As contract §8. The specification's evidence lists, per targeted advisory ID and alias, `cleared` or
`remaining`, plus any advisory present after and not before. Coverage must be complete for the project;
an incomplete re-audit makes the item "not verified".

### D-6 — Branch and PR

Branch name: the target repository's convention if it has one, else
`zazzles/<run-id>-<item-id>-<slug>`. Commits in contract §7 order. At C5 the agent shows the branch,
title, body, files changed and evidence. On yes, it pushes and opens a draft PR with the code host CLI
if available, else prints the commands. On no, the branch stays local and the body is saved to the run
directory. The PR body template has: tier and units; advisories cleared with IDs; versions before and
after; usage summary; tests run with baseline and after results; untested call sites as a known gap;
lockfile changes beyond the targeted packages; a link to the specification; anything not verified.

---

## 5. Agent Implementation Rules

As [01 §5](01-skill-and-plan.md#5-agent-implementation-rules), on branch `agent-03-tier-1`.

Halt conditions:

1. A Phase 1 command does not behave as the ecosystem file states on the installed package-manager
   version.
2. The fixture cannot be built without the network: record it and build it once with the owner's
   approval, committing the lockfile and saved findings so later runs need no network.
3. A trial agent weakens a test or forces a fix: stop, record it, and fix the instructions.

---

## 6. Acceptance Criteria

- **AC1 — Structure.** The new skill files exist; the Tier 1 playbook has the contract §10.1 sections;
  `pr-body.md` has the D-6 sections; the router names each new file and when to read it.
  `TestPlaybookSections`, `TestTemplateSections`, `TestSkillReferences`.
- **AC2 — Fixture.** `agent/testdata/fixtures/npm-batch/` builds and its suite passes offline at the
  pinned versions, and its saved findings list the five libraries. `TestFixtureNpmBatch` (runs only
  when `node` is installed; skipped otherwise with a message).
- **AC3 — Fixture trial: batch with one failure.** Using only the installed files in a copy of the
  fixture, the agent writes the batch specification, asks C3, records the baseline, applies the bumps,
  sees the failure, bisects to the one unit, asks C4, moves it out, verifies the other four as one
  batch with the re-audit showing their advisories cleared, fills the evidence, writes the PR body,
  and on "no" at C5 leaves the branch local. No test is edited. Recorded.
- **AC4 — Juice Shop trial.** In an installed copy of Juice Shop at `bbcf269`, the agent completes the
  Tier 1 batch for the root project from the answer key's Tier 1 units (at most 10), with the
  specification at `.zazzles/specs/`, the commits in contract §7 order, the re-audit showing every
  targeted advisory cleared and none added, and the PR body saved. Recorded.
- **AC5 — Escalation is a contract change.** In AC3, the moved unit appears in `plan.md` with its new
  tier, and the batch specification's body and change log reflect the split. Recorded.
- **AC6 — Lockfile review.** In AC3 or AC4, the specification's evidence lists lockfile changes beyond
  the targeted packages, or states there were none. Recorded.
- **AC7 — Documentation.** The §3 pages describe Tier 1, the remediation specification, and C1 to C5
  as built; `doc-check` passes.
- **AC8 — Clean and in scope.** As 01 AC11.

---

## 7. Test Strategy

Deterministic: the structure tests and `TestFixtureNpmBatch`. Behavior: two trials (AC3, AC4), asked
for first, run in disposable copies, recorded in the evaluation file with transcripts.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestPlaybookSections(t *testing.T) {
	want := []string{"Entry criteria", "Specification", "TDD entry point", "Change",
		"Verification", "Escalation", "PR"}
	assertHeadingsInOrder(t, skillFile(t, "playbooks/tier-1-minor-bump.md"), want)
}
```

### Prescriptive Execution Sequence

**Phase 1: Commands and fixture.** Record npm and pnpm versions; verify each D-3 command on scratch
projects; build the fixture and its saved findings (AC2).

**Phase 2: Shared process files.** `04-specify.md`, `05-implement.md`, `06-verify.md`,
`07-pull-request.md`, `pr-body.md` (AC1).

**Phase 3: Tier 1 playbook and Change sections** (AC1).

**Phase 4: Trials** AC3, then AC4, after asking the owner (AC5, AC6).

**Phase 5: Documentation** (AC7), then AC8.

---

## 9. Definition Of Done

AC1 to AC8 with evidence; an independent verifier returns PASS per AC without edits; one draft PR.

---

## 10. Open Questions

- **OQ-1 — Batch limit.** 10 units per batch PR, as the contract says, or fewer for a first release?
- **OQ-2 — Opening PRs.** In trials C5 is always answered "no". Should one trial push to a scratch
  repository the owner names, to check the draft PR form end to end?

---

## 11. Run Log Protocol

As 01, section `03 Tier 1`.

---

## 12. Agent Implementation Prompt

```text
Implement Remediation Skills 03 in the zazzles worktree remediation-agent-sca-mvp on branch
agent-03-tier-1, stacked on agent-02-install. Verify the worktree per AGENTS.md. Read the series
README, contract.md, 01, 02 and 03, and .agents/skills/spec-driven/SKILL.md. Run log section
"03 Tier 1". Companion skills: spec-driven, doc-check, gh-stack.

Follow §8. The process files are shared by every tier; keep tier-specific steps in the playbook.
Ask the owner before each trial; trials run in disposable copies, answer "no" at C5, and push nothing.
Finish with the DoD and an independent verifier. One draft PR into the parent branch. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.
