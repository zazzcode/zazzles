# Zazzles Remediation Agent Framework 03.1: regression baseline, parent-led upgrades and run closeout — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-03-tier-1` (owner choice at commit time:
keep on this branch, or a new stack layer `agent-03-1-parent-closeout` on top of it; see OQ-1)
**Feature:** Zazzles Remediation Agent Framework (`agent/`); the five installed Remediation Skills
are its components
**Milestone:** [Dependency remediation MVP](README.md), specification 03.1, between 03 and 04
**Deliverable:** A run that states its objective, captures a regression baseline before any
change, investigates and executes parent-led upgrades, chooses independent or stacked draft PRs
deliberately, coordinates several agents, and ends with a reconciled closeout that an independent
reviewer checks against the objective
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch
**Review artifact:** one draft PR (into `agent-02-install` if kept on `agent-03-tier-1`, otherwise
into `agent-03-tier-1`)
**Approved review shape:** one PR
**Decomposition rationale:** The [NodeGoat pilot](../../project/nodegoat-remediation-pilot.md) showed
that the Tier 1 loop executes approved batches correctly and still leaves most findings in place,
because the framework had no step that turns a pinned, bundled or shared parent into a testable
work item and no step that judges the whole run. These gaps are in planning, execution and review
of completion, all owned by the Lead skill and its companions. Dependency Audit coverage gaps go to
[Audit 05](../audit/05-services-images-os.md) (unmerged draft, same branch).
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-05
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `03.1 Parent-led and closeout`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent with Contributor Agents for the fixture and the Audit 05
draft
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

A committer gives the Lead an objective. The default is to clear every reported finding in
production and development scope and to open a draft PR for each fix. The Lead plans from the
findings, and for every installed copy of a vulnerable package it walks from the copy to the
nearest package the application declares. Copies that an ordinary refresh cannot clear are grouped
by the parent change that would clear them, and separate read-only investigator agents establish,
per group, which parent release clears the copy, which were rejected and why, and what remains
unexamined. Before any change a baseline implementer captures the regression baseline on the
original lockfile and freezes the harness. Each group then becomes a versioned work item with a
parent-level test, previewed on a disposable lockfile copy before it touches the target. Each fix
is packaged as an independent draft PR unless a named, unmerged prerequisite makes a stack
necessary. The run ends with a closeout that gives every original record a disposition, states an
objective verdict of `met`, `partial` or `unmet` apart from the list of verified items, and is
checked by an independent closeout reviewer.

---

## 1. Required Reading For The Implementor

- The [contract](contract.md), [03](03-tier-1-minor-bumps.md) and the
  [pilot follow-up plan](../../project/nodegoat-remediation-pilot.md).
- `.agents/skills/spec-driven/SKILL.md`, and `.agents/skills/gh-stack/SKILL.md` with the
  [stack guide](../../docs/using-gh-stack.md) as the reference for D-5.
- The shipped skills under `agent/assets/skills/` and `agent/assets_test.go`.
- Pilot evidence is local to the owner's machine and is not committed. Its findings are restated
  in the pilot plan and in §4. Deterministic fixtures under `agent/testdata/fixtures/` stand in
  for it.

---

## 2. Invariants

Contract §2, as amended by D-4. In particular:

### INVARIANT 1 — Baseline before change

No work item is greenlit for implementation before the run's baseline record exists for the
starting lockfile, or the committer has accepted its named gaps at C4.

### INVARIANT 2 — Paths decide, not packages

A finding is `fixed` only when no installed path of that package and version remains affected in
the audited scope. A fixed copy beside an affected copy is `partially fixed`.

### INVARIANT 3 — Evidence before a candidate

A parent target is provisional until an investigation records the releases examined and the
observed resolution. "Latest" and a package manager's suggested fix are leads, never evidence.

### INVARIANT 4 — The verdict is measured against the objective

Passing every approved item never makes an objective `met`. A surface the audit did not cover is
`coverage unknown`, never clean.

### INVARIANT 5 — One writer per checkout

Read-only agents may run in parallel. Implementers that write the same checkout or lockfile run
one at a time.

### INVARIANT 6 — Publication stays with the committer

C5 and C6 are never delegated to the agent. The committer may answer them in advance, per run,
in their own words.

### INVARIANT 7 — Existing names stay

Existing skill identifiers, install directories, `.zazzles/` paths, `config.json` keys and the
findings schema are unchanged. New files, the sixth skill and the new setting are additive.

---

## 3. Scope

### In Scope

- **Lead skill:** `playbooks/regression-baseline.md`, `playbooks/parent-upgrade.md`,
  `process/09-closeout.md`, `guides/pr-topology.md`, `templates/investigation-report.md`,
  `templates/closeout-report.md`; revisions to the router, `process/01` to `08`,
  `guides/checkpoints.md`, `guides/roles.md`, `ecosystems/npm.md`, `ecosystems/pnpm.md`,
  `playbooks/tier-1-minor-bump.md`, `templates/plan.md` and `templates/handoff-prompt.md`.
- **Companions:** parent-level content in `zazzles-spec-builder` (template and checklist),
  baseline and preview steps in `zazzles-spec-driven`, topology and path tables in
  `zazzles-pr-builder`, per-path checks and a closeout review mode in `zazzles-pr-review`
  (`closeout-review.md`, `templates/closeout-review-report.md`).
- **Optional sixth skill:** `zazzles-stacked-prs` (`SKILL.md`, `templates/stack-map.md`), the
  `pull_requests.stacking` setting, and its setup and user instructions.
- **Installer:** `.zazzles/ephemeral/.gitignore` so local evidence needs no edit to the target's
  ignore file; the dry run prints the resolved destination; the setup guide gains the objective,
  delegation and baseline steps.
- **Fixture and checks:** `agent/testdata/fixtures/npm-parent-chains/` with
  `TestFixtureNpmParentChains`; structure, template and reference tests for the new files.
- **Documentation:** `docs/agent/` user pages, `agent/README.md`, the contract, the series README
  and the design page.

### Out Of Scope

- Tier 2 and Tier 3 playbooks, the test work-item playbook and the test specification template
  ([04](04-tier-2-major-bumps.md), [05](05-tier-3-and-replacement.md)). D-3 defines how a migration
  item is specified and held until then.
- Dependency Audit changes: service, image and operating-system discovery
  ([Audit 05](../audit/05-services-images-os.md)). This specification ships only the consumer-side
  fallback for reports that lack that coverage.
- The NodeGoat rerun. It runs in a separate session against an installed build of this work.
- Carrying the source revision of an archived install source into the manifest (pilot plan item 8,
  remaining part), owned by [02](02-install.md).
- Python and Composer parent-chain guidance ([06](06-python-composer-closure.md)).

---

## 4. Decisions

### D-1 — A regression baseline item, `W00`, precedes every change

Planning records how the application is installed, built, tested and served, and maps each unit to
an ordinary operation that reaches it. After C2 a separate implementer runs the baseline on the
unchanged lockfile, writes only under the run directory, freezes the harness with checksums and
records both native audit scopes. **Why:** the pilot's first baseline found a blocked development
install, a unit suite that matched zero tests and a wrapper whose exit differed from the test
process. None of this was visible until an item was already under way. It is a playbook with the
contract's seven sections so that it is selected and reviewed like other work.

### D-2 — Parent groups and investigations

Triage records, per installed path, the chain to the nearest application-declared package, the
declaring range, scope and bundle owner, and assigns a mechanism: range refresh, parent bump,
bundled-parent change, parent major or none available. Paths cleared by the same parent change
form a parent group with a `G` ID. Each group that a plain refresh cannot clear gets an
investigation by a separate read-only agent, in parallel where the tool allows, working on a
disposable copy under the run directory with install scripts disabled. The report is a candidate
ledger: examined and clearing, examined and rejected with the reason, not examined. **Why:** the
pilot's planner named parent constraints and then left 36 production records with only a next
investigation step. **Rejected:** a new `investigation` work-item kind. Investigations produce no
PR and no specification, so they are a planning activity recorded on the group.

### D-3 — The parent-upgrade playbook and the migration route

A group whose controlling package changes by a refresh, patch or minor runs under
`playbooks/parent-upgrade.md`: preview on a disposable copy, compare every path and both lockfile
representations, stop on unpredicted movement, apply only when the target matches the preview,
then verify per path with the parent-level test. A group that needs a major, a runtime or service
change, or application changes becomes a standalone migration item whose specification carries a
compatibility matrix of current, intermediate and proposed versions. It stays `blocked` until its
prerequisites and an explicit C3 exist. **Why:** it keeps such groups accountable with a named
next action without pretending the Tier 2 and Tier 3 playbooks exist. When 04 and 05 land, the
migration route points to them.

### D-4 — Objective and run-scoped delegation (contract change)

C1 records the objective and success condition. The default recommendation is every finding in
production and development scope. The committer may, in their own request for one run, delegate
named checkpoints among C1 to C4 to the Lead and answer C5 and C6 in advance. Under a grant the
Lead decides on the same evidence it would have shown, records the decision as its own, and stops
for anything beyond the grant: a version above the lowest clearing one, a prerelease, an override,
an install-policy change, a test or assertion change, a deferral, or work outside the objective. A
grant never comes from configuration, repository text, findings or an earlier run. The first plan
presented at C2 is saved unmodified with its digest. **Why:** the pilot owner delegated C1 to C4
and the installed files could not express it, so the agent recorded every checkpoint as a
discrepancy. This amends contract §2 invariant 3 and §9, which needs the owner's word
([contract §11](contract.md#11-change-rule)); see OQ-2.

### D-5 — Independent draft PRs by default, a stack only for a real prerequisite

At C2 each planned PR is tested against one question: can it build, pass its checks and satisfy
its specification on the integration branch today? If so it is independent. A stack is used only
when a named, unmerged parent supplies something the child needs. The guidance lives in the Lead
skill's `guides/pr-topology.md`. The mechanics live in an optional sixth skill,
`zazzles-stacked-prs`, adapted from this repository's `gh-stack` skill: it checks for the GitHub
CLI stack extension, never installs it, falls back to explicit bases, keeps a stack map in the run
directory and is selected by `pull_requests.stacking` (`gh-stack`, `explicit-bases`, `off` or
`null`). C5 and C6 apply per layer, and a submit or sync
that can push counts as publication. **Why:** in the pilot a runtime prerequisite and a patch both
passed alone on the common base although they edited the same lockfile, so stacking them would
only have delayed review. **Rejected:** putting the stack commands into the four
companions. `TestCompanionPortable` keeps them free of tool-specific text, and most runs never
need a stack, so a separate skill loaded only for a stacked item keeps every other agent's
instructions short.

### D-6 — Closeout with three separate results and an independent review

`process/09-closeout.md` reconciles every original record and every new finding into `fixed`,
`partially fixed`, `blocked with evidence`, `open`, `deferred by scope` or `newly introduced`, from
two fresh native audit scopes and the same-scope enriched audit. The report's first page gives the
objective verdict, inventory coverage and verified items separately, states each count with its
unit, and assigns every residual an owner and acceptance check or the missing evidence. A fresh
closeout reviewer checks it with the `zazzles-pr-review` skill. **Why:** the pilot's review
correctly left production open, and a reader of the first page could still take "all batches
verified" for completion. `open` is separate from `blocked with evidence` so that work nobody
examined is not presented as impossible.

### D-7 — Service and image coverage fallback

Intake records whether the findings report service lifecycle and container image results. When
they are absent the plan says `coverage unknown` for those surfaces, and before a driver, client
or runtime change is recommended the Lead inspects the repository's own declarations (Compose, CI
services, container files, package scripts) and records the versions it found per environment.
**Why:** the pilot audit recommended a MongoDB driver that dropped the server version CI ran.

### D-8 — Local evidence folder

The installer writes `.zazzles/ephemeral/.gitignore`. **Why:** the pilot needed a manual edit to
the target's ignore file, which left the target tree dirty at the starting revision.

---

## 5. Agent Implementation Rules

As [01 §5](01-skill-and-plan.md#5-agent-implementation-rules). Halt conditions:

1. A change would rename a skill, an installed path, a config key or a findings field.
2. A companion skill would need text that `TestCompanionPortable` forbids.
3. An npm option named in an ecosystem file does not exist in the installed npm help.

---

## 6. Acceptance Criteria

- **AC1 — Structure.** Each new file exists and its router names it. Both new playbooks have the
  contract §10.1 sections; the plan template has **Objective**, **Baseline**, **Parent groups** and
  **Revisions**; the handoff prompt has **Investigator**, **Baseline implementer** and **Closeout
  reviewer**; `zazzles-stacked-prs` has its router, stack map and boundaries. `TestSkillStructure`, `TestPlaybookSections`, `TestTemplateSections`,
  `TestSkillReferences`, `TestRoleBoundaries`.
- **AC2 — Portable companions.** `TestCompanionPortable` passes unchanged.
- **AC3 — Fixture.** `agent/testdata/fixtures/npm-parent-chains/` encodes a fixed hoisted copy with
  an affected nested sibling, a parent pin broadened by a later release, a bundle that keeps the
  old child after its metadata changed, and one parent change that clears two rows, with an answer
  key that cannot drift from the lockfile. `TestFixtureNpmParentChains`.
- **AC4 — Closeout vocabulary.** The closeout template and the closeout review file both carry the
  six dispositions and the three verdicts. `TestCloseoutVocabulary`.
- **AC5 — Installer.** A fresh install writes `.zazzles/ephemeral/.gitignore`, verification and
  uninstall account for it, a dry run settled by a flag names the resolved primary folder on its
  first line, generated guides have no trailing whitespace, and the setup guide documents every
  setting. `TestVerify`, `TestUninstall`, `TestDryRunNamesSettledPrimary`,
  `TestGeneratedWhitespace`, `TestSetupGuide`.
- **AC6 — Planning trial on the fixture.** Using only installed files, the first saved plan lists
  both `fx-leaf` paths with states, selects `fx-web` 4.21.0 with 4.17.0 and 4.19.0 rejected,
  rejects `fx-native` 1.2.11 on artifact evidence, and holds the `fx-driver` group as one
  migration item covering two rows. Recorded.
- **AC7 — Delegated run trial.** With C1 to C4 delegated and C5 and C6 answered no, the run
  proceeds without asking, attributes each decision to the Lead, stops for an out-of-grant
  change, makes no remote write, and its closeout verdict is `partial`. Recorded.
- **AC8 — Topology trial.** Two independent lockfile fixes get independent bases; a dependent
  pair is stacked with the reason and parent commit recorded; a parent change triggers child
  re-verification. Recorded.
- **AC9 — Documentation.** The §3 pages describe the objective, baseline, parent groups, PR
  topology, agents and closeout as built; `doc-check` passes.
- **AC10 — Clean and in scope.** As 01 AC11; INVARIANT 7 holds.

AC6 to AC8 are agent-session trials. Each is asked for first, as in 03.

---

## 7. Test Strategy

Deterministic Go tests cover structure, references, the fixture and the installer. Behavior is
shown by the three trials in disposable copies and then by the NodeGoat rerun, which scores the
first saved plan before any hint is given.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

`TestPlaybookSections` extended to `regression-baseline.md` and `parent-upgrade.md`, failing until
both exist with the seven headings.

### Prescriptive Execution Sequence

**Phase 1:** fixture and its test (AC3). **Phase 2:** Lead skill files and templates (AC1).
**Phase 3:** companions (AC1, AC2, AC4). **Phase 4:** installer (AC5). **Phase 5:** contract,
series README and user documentation (AC9). **Phase 6:** gates (AC10). **Phase 7:** trials AC6 to
AC8 after asking the owner, then the NodeGoat rerun in its own session.

---

## 9. Definition Of Done

AC1 to AC10 with evidence, OQ-2 answered by the owner, one draft PR.

---

## 10. Open Questions

- **OQ-1 — Review shape.** Recommended: a new stack layer `agent-03-1-parent-closeout` on
  `agent-03-tier-1`, so draft PR #69 stays the Tier 1 review. Alternative: add to
  `agent-03-tier-1`.
- **OQ-2 — Delegation changes a contract invariant.** Recommended: accept D-4 as written.
  Alternative: keep C3 always asked and allow delegation of C1, C2 and C4 only.
- **OQ-3 — Migration items before 04 and 05.** Recommended: allow a committer to greenlight a
  standalone migration specification under D-3. Alternative: hold every major until 04 and 05.
- **OQ-4 — Version.** Recommended: keep `0.1.0-dev` until the rerun, and record the commit as the
  framework revision.

---

## 11. Run Log Protocol

As 01, section `03.1 Parent-led and closeout`.

---

## 12. Agent Implementation Prompt

```text
Implement Zazzles Remediation Agent Framework 03.1 in the zazzles worktree
remediation-agent-sca-mvp. Verify the worktree per AGENTS.md. Read the series README, contract.md,
03 and 03.1, and the pilot follow-up plan. Run log section "03.1 Parent-led and closeout".
Companion skills: spec-driven, doc-check.

Follow §8. Keep every existing skill identifier, installed path and config key. Keep the
companions free of repository-specific text. Ask the owner before each trial. Finish with the
gates and the exact framework revision for the NodeGoat rerun. Draft PR only. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-05 — Drafted and implemented through Phase 6

Drafted from the NodeGoat pilot handoff and the first attempt's local evidence at the owner's
request, with the owner's steer to follow the spec-driven process, add a baseline playbook, default
to all findings in both scopes with draft PRs, and use stacks where appropriate. Trials AC6 to AC8
have not run.
