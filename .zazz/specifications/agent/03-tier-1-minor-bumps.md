# Remediation Skills 03: Tier 1 minor bumps and the agent loop — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-03-tier-1`, stacked on `agent-02-install`
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 03 of 6
**Deliverable:** The remediation loop end to end, with separate agents, for Tier 1: a remediation
specification per batch with its review, implementation by a separate agent (baseline, package-manager
change, verification, re-audit, bisection, escalation), a draft PR the committer approves, review of
that PR by another separate agent, rework and C6; and the companion skills `zazzles-spec-driven`,
`zazzles-pr-builder` and `zazzles-pr-review`, plus review mode in `zazzles-spec-builder`
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch
**Review artifact:** one draft PR into `agent-02-install` while it is open
**Approved review shape:** one PR
**Decomposition rationale:** Tier 1 is the simplest change, so it carries the shared execution steps
(specify, review the specification, implement, verify, PR, review the PR) and the roles that Tiers 2
and 3 and test work items reuse. Landing them with the easiest tier lets the loop and the role
separation be proven before safety tests and refactoring are added.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `03 Tier 1`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

From an approved plan, the Lead agent takes a Tier 1 work item (patch and minor bumps with no breaking
change for this application), writes a short remediation specification for the batch with
`zazzles-spec-builder`, checks it against the review checklist (or has a separate spec reviewer do so
when the committer asked at C2), and asks the committer to greenlight it. It then starts a separate
**implementer**, a subagent or a separate session given only the specification and the files it
names, which loads `zazzles-spec-driven`: it records the build and test baseline on a clean branch,
applies each bump with the package manager, reviews the lockfile diff for unexpected packages, runs
the build and the existing suite, and re-audits to show the targeted advisories gone and none added.
If the batch fails, it bisects to find the bump that breaks and stops for C4; the Lead relays the
question, and the unit moves to Tier 2 or 3 with the committer's sign-off while the rest stays. The
implementer fills the evidence and, with `zazzles-pr-builder`, prepares the branch and PR body. After
C5 the Lead starts a separate **PR reviewer** with `zazzles-pr-review`, which reviews the draft PR (or
the local branch) and writes a report; the implementer reworks the findings, and C6 decides whether
the rework is pushed.

---

## 1. Required Reading For The Implementor

- This specification, the [contract](contract.md) (§3.1, §7, §8, §9), [01](01-skill-and-plan.md) D-5 and
  D-8, and [02](02-install.md) §0.
- `.agents/skills/spec-driven/SKILL.md`: lifecycle, AC/TDD loop, change protocol. The skill's process
  files adapt it; they must not contradict it.
- This repository's `.agents/skills/spec-builder/`, `spec-driven/`, `pr-builder/` and `pr-review/`
  (including `PR-TEMPLATE.md`, `standards-axis.md`, `spec-axis.md` and `shared-rules.md`): the sources
  the companion skills adapt (D-7).

---

## 2. Invariants

Contract §2. In particular for this specification:

### INVARIANT 1 — Baseline before change

The build and test results on the unchanged branch are recorded in the run log and the specification
before the first dependency-changing command runs. Record the runtime, package-manager version,
services and fixtures so the implementer can repeat the same functional checks after the batch.
A required runtime change returns to the owner at C4 as a separate prerequisite.

### INVARIANT 2 — A failing batch is split, never forced

The agent never edits, skips or loosens a test, and never pins around a failure silently. A failure
leads to bisection and a C4 question.

### INVARIANT 3 — Unexpected lockfile changes stop the item

A package added, removed or moved a major version in the lockfile diff that the specification did not
predict is a C4 question before verification continues.

### INVARIANT 4 — Separate roles

Contract §2.12. The Lead never runs a dependency command; the implementer never reviews; reviewers
change no file outside their report in the run directory. Each agent's prompt and result are kept in
the item's run directory, so a trial can show who did what.

### INVARIANT 5 — Portable companions

The companion skills contain nothing specific to this repository: no `.zazz/` path, Zazz Board,
`gh-stack`, `stage` branch, `zazzcode`, or this repository's standards by name. They discover the
target repository's agent rules, standards, PR template and integration branch, and say what they
found.

---

## 3. Scope

### In Scope

- `zazzles-dependency-remediation`: `process/04-specify.md`, `process/05-implement.md`,
  `process/06-verify.md`, `process/07-pull-request.md`, `process/08-review.md`,
  `playbooks/tier-1-minor-bump.md`, `guides/roles.md`, `templates/handoff-prompt.md`; the **Change**
  sections of `ecosystems/npm.md` and `ecosystems/pnpm.md`; router entries in `SKILL.md`; and refreshed
  C3–C6 guidance in the existing `guides/checkpoints.md`.
- `zazzles-spec-builder`: review mode in `SKILL.md`, `review-checklist.md` (contract §7.3),
  `templates/spec-review-report.md`.
- `zazzles-spec-driven/SKILL.md`: the implementer's loop (D-1), adapted from this repository's
  `spec-driven`.
- `zazzles-pr-builder/`: `SKILL.md` and `templates/pr-body.md`, adapted from `pr-builder`.
- `zazzles-pr-review/`: `SKILL.md`, `standards-axis.md`, `spec-axis.md`, `remediation-checks.md`,
  `templates/review-report.md`, adapted from `pr-review`.
- `agent/testdata/fixtures/npm-batch/`: a small npm application (manifest, lockfile, a few source files,
  a test suite using Node's built-in test runner) pinned at five old patch or minor versions with
  advisories, one of which a test in the suite depends on in a way the bump breaks; its saved
  `findings.json` from `audit run`; a README stating what each part is for.
- `agent/assets_test.go`: playbook-section and template checks extended to the new files;
  `TestCompanionPortable` (INVARIANT 5); `TestRoleBoundaries` (each `SKILL.md` states its role's
  "never" list from contract §7.2).
- `agent/testdata/fixtures/npm-batch/flawed-spec.md`: a batch specification with planted defects
  (a missing advisory ID, an acceptance criterion with no check, a target above the lowest clearing
  version) for the spec-review trial.
- Documentation: `docs/agent/remediation-tiers.md` (new: the tiers, Tier 1 in full),
  `docs/agent/remediation-specs.md` (new: what the remediation specification is, where it lives, how to
  review it), `docs/agent/checkpoints.md` (new: C1 to C6), `docs/agent/agents-and-reviews.md` (new:
  the roles, which skill each agent loads, how separate sessions are started when the coding tool has
  no subagents, what the review reports contain), `docs/agent/README.md`, `agent/README.md`, the
  process and roles sections of `.zazz/architecture/remediation-skills.md`.

### Out Of Scope

Safety-test writing (04), overrides for transitive majors (04), refactoring (05), Python and Composer
change commands (06).

---

## 4. Decisions

### D-1 — Spec-driven loop with separate agents, shared by every work item

`process/04-specify.md` (Lead) writes the specification with `zazzles-spec-builder`, including only the
sections for the item's kind and tier, at the location contract §7.5 chooses; runs the spec review
(contract §7.3); and asks C3 with the review report. `process/05-implement.md` (Lead) renders the
implementer prompt from `templates/handoff-prompt.md`, starts the implementer, and relays any C4
question it returns. `zazzles-spec-driven` (implementer) runs the AC/TDD loop: baseline (INVARIANT 1),
TDD entry point (for Tier 1 the baseline itself, since no new tests are written), change,
verification by `process/06-verify.md`, evidence; appends the item's run log after each step; and
applies the change protocol: on a contract change it stops and returns the question, and after the
committer's C4 answer the Lead updates the specification body in place and appends a change-log entry
before the implementer continues. `process/07-pull-request.md` asks C5 with what `zazzles-pr-builder`
prepared. `process/08-review.md` (Lead) starts the PR reviewer, hands its report to the implementer for
rework, and asks C6. Test items, Tiers 2 and 3 and replacements reuse every file and add their steps
through their playbooks.

### D-2 — Tier 1 specifications reviewed together

At C2 the committer may choose to review all Tier 1 batch specifications together (or
`checkpoints.tier1_specs_together` is `true`, contract §9). The Lead then writes each one, shows them
in one message, and asks one C3 question. Only an explicit yes greenlights them; silence or an
unrelated reply does not. The default remains a C3 question per batch.

### D-3 — Change commands per change kind

Each ecosystem file's **Change** section gives one command per change kind, verified in Phase 1 against
the installed npm and pnpm versions (recorded): direct dependency within its range (lockfile only);
direct dependency past its range (manifest and lockfile); transitive within its parents' ranges
(lockfile refresh of that package); parent bump. Install scripts stay as the project configured them.
The commands that need a newer package-manager version say so.

### D-4 — Bisection

When a batch fails, the agent restores the baseline, applies the first half of the units, verifies,
and halves again until each failing unit is isolated (at most `ceil(log2(n))` rounds for one failure).
It then asks C4 for each isolated unit: move to Tier 2 (fixed by a peer dependency or configuration
change, with no application or test change), move to Tier 3 (application change needed), or defer. A
failure that would need a test changed offers instead: accept a baseline, add a test work item, or
defer (contract §3.1). The rest
of the batch is re-verified as one change.

### D-5 — Re-audit comparison

As contract §8. The specification's evidence lists, per targeted advisory ID and alias, `cleared` or
`remaining`, plus any advisory present after and not before. Coverage must be complete for the project;
an incomplete re-audit makes the item "not verified".

The Tier 1 playbook sequences the owner's work from audit through review. It keeps the active plan
and checkpoint records in `.zazzles/runs/`. An owner can keep local audit and test evidence under
a gitignored `.zazzles/ephemeral/` in their application checkout and copy the plan there after
C2. Archive audit bundles containing copied lockfiles or manifests before scanning the checkout
again.

### D-6 — Branch and PR

`zazzles-pr-builder` names the branch by the target repository's convention if it has one, else
`zazzles/<run-id>-<item-id>-<slug>`, and commits in contract §7.5 order. The target's own PR template
comes first; `templates/pr-body.md` fills the remediation content into it, or stands alone when the
target has none. At C5 the Lead shows the branch, title, body, files changed and evidence. On yes, the
Lead pushes and opens a draft PR against the target's integration branch with the code host
CLI if available, else prints the commands. On no, the branch stays local and the body is saved to
the item's run directory. The PR body has: kind, tier and units; advisories cleared with IDs; versions
before and after; usage summary; tests run with baseline and after results; untested call sites as a
known gap; lockfile changes beyond the targeted packages; a link to the specification; the spec review
summary; anything not verified.

The PR and its committed specification retain the decisions, rationale and verification evidence
needed for review. Local plans, raw audit exports and test logs can remain ephemeral.

### D-7 — Adapting the companion skills

Each companion keeps its source's process and drops what is specific to this repository (INVARIANT 5).

| Companion | Kept from the source | Changed or added |
| --- | --- | --- |
| `zazzles-spec-builder` | Intake, ACs that can be checked, TDD entry point, halt conditions, implementer prompt shape, change log | Works from a plan row, not an interview; the remediation and test templates replace the regular and stacked ones; review mode with `review-checklist.md` |
| `zazzles-spec-driven` | Lifecycle, AC/TDD loop, run log, change protocol, review and sign-off | The implementer stops and returns a C4 question instead of asking the owner; review rework loop; reads the playbook and ecosystem file the specification names |
| `zazzles-pr-builder` | Draft first, the target's template first, reviewer notes, title guidance | Remediation PR body; contract §7.5 commit order; push only after C5 or C6 |
| `zazzles-pr-review` | Two axes in separate subagents where the tool allows, pinned base, standards discovery cascade, aggregation | Standards found from the target's own files; `remediation-checks.md` (contract §7.4); no preamble question (the Lead's prompt gives the target, base and specification); report to a file |

Each companion's `SKILL.md` names its source skill and the Zazzles commit it was adapted from.

### D-8 — Handoff prompt and result

`templates/handoff-prompt.md` has, per role: the role and its "never" list (contract §7.2); the
specification path; the files to read (playbook, ecosystem file, guides); the run directory; the
expected result file (`run-log.md` and evidence for the implementer, `spec-review-<n>.md` or
`review-<n>.md` for reviewers); and when to stop and return a question. When the coding tool can start
a subagent or a separate session, the Lead does so with the rendered prompt; otherwise it shows the
prompt and asks the committer to start a new session with it, and waits for the result file.

### D-9 — Review rounds

Spec review and PR review each run at most two rounds before the Lead asks the committer how to
proceed. A finding is `blocking`, `should fix` or `note`. The implementer fixes `blocking` and
`should fix` findings that change no contract, re-verifies, and records each disposition; a
contract-changing finding goes to C4. A `note` is listed at C6 and needs no change.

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

- **AC1 — Structure.** The new skill files exist in all five skills; the Tier 1 playbook has the
  contract §10.1 sections; `pr-body.md` has the D-6 sections; `handoff-prompt.md` has the D-8 parts
  for each role; each router names each new file and when to read it. `TestSkillStructure`,
  `TestPlaybookSections`, `TestTemplateSections`, `TestSkillReferences`, `TestRoleBoundaries`.
- **AC2 — Fixture.** `agent/testdata/fixtures/npm-batch/` builds and its suite passes offline at the
  pinned versions, and its saved findings list the five libraries. `TestFixtureNpmBatch` (runs only
  when `node` is installed; skipped otherwise with a message).
- **AC3 — Fixture trial: batch with one failure.** Using only the installed files in a copy of the
  fixture, the Lead writes the batch specification and asks C3; a separate implementer records the
  baseline, applies the bumps, sees the failure, bisects to the one unit and returns the C4 question;
  the Lead asks it and moves the unit out; the implementer verifies the other four as one batch with
  the re-audit showing their advisories cleared, fills the evidence and writes the PR body; on "no" at
  C5 the branch stays local; a separate PR reviewer reviews the local branch and writes its report;
  the implementer reworks any finding; on "no" at C6 nothing is pushed. No test is edited. Recorded.
- **AC4 — Juice Shop trial.** In an installed copy of Juice Shop at `bbcf269`, the agent completes the
  Tier 1 batch for the root project from the answer key's Tier 1 units (at most 10), with the
  specification at `.zazzles/specs/`, the commits in contract §7.5 order, the re-audit showing every
  targeted advisory cleared and none added, and the PR body saved. Recorded.
- **AC5 — Escalation is a contract change.** In AC3, the moved unit appears in `plan.md` with its new
  tier, and the batch specification's body and change log reflect the split. Recorded.
- **AC6 — Lockfile review.** In AC3 or AC4, the specification's evidence lists lockfile changes beyond
  the targeted packages, or states there were none. Recorded.
- **AC7 — Documentation.** The §3 pages describe Tier 1, the remediation specification, the roles and
  reviews, and C1 to C6 as built; `doc-check` passes.
- **AC8 — Clean and in scope.** As 01 AC11.
- **AC9 — Roles kept apart.** In AC3 and AC4, the run directory holds a prompt and a result per
  agent; the Lead ran no dependency command; `git status` and `git diff` are unchanged across each
  review; the PR reviewer was not the implementer. Recorded.
- **AC10 — Spec review catches defects.** A separate spec reviewer given
  `fixtures/npm-batch/flawed-spec.md` reports each planted defect as `blocking`; the Lead fixes them
  and the second round passes. Recorded.
- **AC11 — PR review finds a planted problem.** In a copy of the AC3 result branch with one test
  assertion loosened, the PR reviewer reports it as `blocking` under the remediation checks. Recorded.
- **AC12 — Portable companions.** `TestCompanionPortable` passes; each companion names its source skill
  and commit (D-7).

---

## 7. Test Strategy

Deterministic: the structure tests, `TestCompanionPortable`, `TestRoleBoundaries` and
`TestFixtureNpmBatch`. Behavior: trials AC3, AC4, AC10 and AC11, asked for first, run in disposable
copies, recorded in the evaluation file with transcripts and the run directory's prompts and reports.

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

**Phase 2: Companion skills.** Adapt `zazzles-spec-driven`, `zazzles-pr-builder` and
`zazzles-pr-review`, and add review mode to `zazzles-spec-builder` (D-7), until AC12 passes.

**Phase 3: Shared process files.** `04-specify.md` to `08-review.md`, `guides/roles.md`,
`handoff-prompt.md` (AC1).

**Phase 4: Tier 1 playbook and Change sections** (AC1).

**Phase 5: Trials** AC10, AC3, AC11, then AC4, after asking the owner (AC5, AC6, AC9).

**Phase 6: Documentation** (AC7), then AC8.

---

## 9. Definition Of Done

AC1 to AC12 with evidence; an independent verifier returns PASS per AC without edits; one draft PR.

---

## 10. Open Questions

- **OQ-1 — Batch limit.** 10 units per batch PR, as the contract says, or fewer for a first release?
- **OQ-2 — Opening PRs.** In trials C5 is always answered "no", so the PR reviewer reviews the local
  branch. Should one trial push to a scratch repository the owner names, to check the draft PR form
  and a review of a real draft PR end to end?
- **OQ-3 — The target's own skills.** When the target repository already has its own spec or PR
  review skills, should the Lead use them instead of the companions, or always the companions, which
  read the target's conventions anyway? Default: always the companions.

---

## 11. Run Log Protocol

As 01, section `03 Tier 1`.

---

## 12. Agent Implementation Prompt

```text
Implement Remediation Skills 03 in the zazzles worktree remediation-agent-sca-mvp on branch
agent-03-tier-1, stacked on agent-02-install. Verify the worktree per AGENTS.md. Read the series
README, contract.md, 01, 02 and 03, and the repository skills D-7 adapts. Run log section
"03 Tier 1". Companion skills: spec-driven, doc-check, gh-stack.

Follow §8. The process files are shared by every work item; keep tier-specific steps in the playbook.
Keep the companions free of anything specific to this repository (INVARIANT 5).
Ask the owner before each trial; trials run in disposable copies, answer "no" at C5 and C6, and push
nothing.
Finish with the DoD and an independent verifier. One draft PR into the parent branch. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.

### 2026-12-04 — Separate agents and test work items

Owner steer: separate agents. Renamed to Tier 1 and the agent loop. Adds spec review, the
implementer handoff, PR review, rework and C6 (D-1, D-8, D-9); the companions `zazzles-spec-driven`,
`zazzles-pr-builder` and `zazzles-pr-review`, and spec review mode (D-7); INVARIANTS 4 and 5; AC9 to
AC12.

### 2026-12-04 — Series review answers

Owner accepted the series review's recommendations. D-2: Tier 1 specifications reviewed together
need one explicit yes. D-4: a Tier 1 failure moves to Tier 2 only for a peer or configuration fix; a
test change is a C4 question. D-6: the Lead pushes after C5 and C6 (contract invariant 12). Items are
implemented one at a time.

### 2026-12-04 — Align the installed checkpoint guide

**Source.** The AC3 Lead encountered conflicting installed guidance. The independent verifier
identified the supporting guide as an omitted scope path.

**Changed sections.** §3 lists the existing checkpoint guide under the Lead skill.

**Rationale.** The guide described C3 through C6 as future work while the new process files carry
out those same checkpoints.

**Summary.** Bring the guide into line with the shipped workflow and record the supporting file
in scope. The checkpoint decisions and acceptance criteria remain as specified.

**Verification impact.** Recheck Markdown, router references and the parent-to-child file list.

### 2026-12-05 — Document the application owner's Tier 1 workflow

**Source.** The owner requested a consistent human and agent workflow for the NodeGoat-fixed
pilot, including local plan and evidence storage and functional checks before and after a fix.

**Changed sections.** INVARIANT 1 records a reproducible baseline and D-5 identifies local evidence
storage. The Tier 1 playbook provides the sequence, linked from the maintainer guide.

**Verification impact.** Check the packaged playbook headings, documentation links and Markdown.
Evaluate whether planning independently identifies an outdated runtime in the application pilot.

### 2026-12-05 — Introduce verification setup before remediation

The application owner requested a testing introduction in the user guide and generated
setup page. Document how to identify an ordinary operation, prepare its fixtures and
services, and compare the original and updated lockfiles using the same assertions.
Verify that a fresh Codex install renders the guidance and passes installer verification.
