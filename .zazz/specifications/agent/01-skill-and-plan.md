# Remediation Skills 01: Skill foundation and planning — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `remediation-agent-sca-mvp`, the bottom branch of the stack
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 01 of 6
**Deliverable:** The `zazzles-dependency-remediation` skill's foundation: it reads `findings.json`, builds
remediation units, assigns provisional tiers, grades test readiness, and writes a plan of work items the
committer approves, changing no code; and the `zazzles-spec-builder` skill's remediation specification
template
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch, bottom of the series stack
**Review artifact:** one draft PR into `stage`, whose first commit is the series' specification documents
**Approved review shape:** one PR
**Decomposition rationale:** Planning is read-only and useful alone: a committer gets a tiered plan of
every vulnerable library before any upgrade code exists. It fixes the unit, tier and template formats
every later specification uses, so it lands first.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `01 Skill and plan`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent; a Sonnet Contributor Agent may draft the answer keys, which the Lead reviews
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

A committer points their coding agent at a Dependency Audit `findings.json` and asks it to plan the
remediation. Following the installed skill, the agent checks the findings are for the current
lockfiles, builds one remediation unit per package change, merges units that one upgrade clears
together, resolves missing fix targets, records how the application uses each package, and assigns
each unit a provisional tier (1, 2 or 3) or marks it for a replacement specification. It grades each
unit's test readiness and turns the units into **work items**: upgrade items, three items per
replacement (replacement, test and refactor), and a test item before any Tier 2 or Tier 3 upgrade
whose call sites lack adequate tests (contract §6), with the dependencies between them. It shows the
committer a summary (C1), then the plan (C2), records every answer in `plan.md`, and changes nothing
outside `.zazzles/runs/`. The remediation specification template that 03 to 05 use is defined here, in
the `zazzles-spec-builder` skill.

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read it end to end, then the [contract](contract.md) in full.

### 1.b Feature / Milestone Context

- [Series index](README.md): delivery, samples, open questions.
- [Findings schema](../../../docs/audit/findings-schema.md): every field §5.1 of the contract names.
- [Audit rules](../../../docs/audit/rules.md): how fix targets and change sizes are computed.

### 1.c Prior Specifications In This Delivery Effort

- [Audit 01](../audit/01-node.md) and [Audit 02](../audit/02-enrichment.md): the findings file and the
  enrichment fields (OSV ranges, `fixed_release`, `affected_symbols`).

### 1.d Standards

- [Agent skills](../../standards/agent-skills.md): front matter, progressive disclosure, validation.
- [Code structure](../../standards/code-structure.md): file size and incremental discovery.
- [Docs hygiene](../../standards/docs-hygiene.md) and [testing](../../standards/testing.md).

### 1.e Existing Code References

- `.agents/skills/spec-driven/SKILL.md` and `.agents/skills/spec-builder/regular-specification-template.md`:
  the process and template the remediation specification adapts for a target repository.
- `docs/samples/dependency-audit/juice-shop/findings.json` and `vuln-nextjs/findings.json`: trial inputs.

### 1.f Project Orientation

[Agent orientation](../../docs/zazzles-agent-orientation.md#contents), sections on documentation owners.

---

## 2. Invariants

Contract §2 applies in full. For this specification in particular:

### INVARIANT 1 — Planning changes nothing

A planning session writes only under `.zazzles/runs/<run-id>/`, and to `.zazzles/config.json` only
when the committer asks to keep an answer for every run (contract §2.2). `git status --porcelain` in
the target after a trial lists nothing else.

### INVARIANT 2 — Every library accounted for

Every pair of a library record and the workspace member that brings it in, in every audited npm
or pnpm project of the input, appears in `plan.md` as a member of exactly one unit or replacement
item, or as deferred with the committer's reason (contract §3). Preserve the original records of
other ecosystems and identify their projects at C1 and in Coverage as outside the current planner.
A Go test cannot check a model's plan, so the trials check it against the answer key's library count.

### INVARIANT 3 — Self-contained skills

Every file a skill names is inside its own directory and named by a path relative to the skill root,
or is a file of another skill of the set named by that skill's name (contract §10.1), or is a
**target path**. A target path names a file in the target repository, not in a skill: it starts with
`.zazzles/` or `.github/`, or is one of `AGENTS.md`, `CLAUDE.md` and `CONTRIBUTING.md`. Run files are
always named in full, such as `.zazzles/runs/<run-id>/plan.md`. Skill content is never read from
`.zazzles/`. No absolute path, home folder, `..` path or harness-specific tool name.

---

## 3. Scope

### Approved Review Shape

One PR. First commit: the series documents in `.zazz/specifications/agent/` and the spec-index entry.

### Strict Scope Constraint

Only the paths below. No upgrade, test-writing or PR-opening behavior: those are 03 to 05.

### In Scope

- `agent/assets/skills/zazzles-dependency-remediation/`:
  - `SKILL.md` routing to the files that exist after this specification;
  - `process/01-intake.md` (D-12), `process/02-triage.md` (including the breaking-change review of
    D-4a), `process/03-plan.md`;
  - `guides/usage-inventory.md`, `guides/checkpoints.md` (all six checkpoints, question style,
    Decisions record, the settings and presets of contract §9, unattended stop),
    `guides/untrusted-input.md`;
  - `ecosystems/npm.md` and `ecosystems/pnpm.md`: the **Detect**, **Inspect** (including changelog
    sources and reading a package's changelog with `npm pack` or the registry without installing it),
    **Test and build** and **Re-audit** sections (03 adds **Change**);
  - `templates/plan.md`, `templates/run-log.md`.
- `agent/assets/skills/zazzles-spec-builder/`: `SKILL.md` (front matter, when to use, the authoring
  steps from a plan row; 03 adds review mode) and `templates/remediation-spec.md` (D-8).
- `agent/doc.go` (package comment) and `agent/assets_test.go` (§7).
- `agent/testdata/answer-keys/juice-shop.md` and `vuln-nextjs.md`.
- `.zazz/architecture/remediation-skills.md`: design page (the skill set and its roles, units and
  tiers, work items, process, checkpoints), linked from `.zazz/architecture/README.md`.
- `agent/README.md`: module page updated to describe the skill and the series.
- `docs/agent/README.md`: status and a short "what planning gives you" section.
- `.zazz/evaluation/remediation-skills-results.md`: created, section 01.

### Out Of Scope

Install script (02); any change command, safety test, specification writing, spec or PR review, or
PR flow (03 to 05); the test specification template (04); Python and Composer (06); a Go triage helper
(series OQ-5).

---

## 4. Decisions

### D-1 — A skill set split by role, each skill composed of small files

The set is the five skills of contract §10.1. The split follows the agents, not the steps: the Lead
loads `zazzles-dependency-remediation` and `zazzles-spec-builder`; a spec reviewer loads
`zazzles-spec-builder`; an implementer loads `zazzles-spec-driven` and `zazzles-pr-builder`; a PR
reviewer loads `zazzles-pr-review`. **Why:** each separate agent starts with only its own role's
instructions, which keeps reviewers independent of the author's context. Everything the steps share
(tiers, playbooks, guides, ecosystem commands) stays in one skill, `zazzles-dependency-remediation`,
and a specification names the playbook and ecosystem file its implementer reads. Each `SKILL.md` is a
router under 150 lines; process steps, playbooks, guides, ecosystem files and templates are siblings
read when the router says. This specification creates the first two skills; 03 adds the other three.

### D-2 — Playbooks live under the skill

Playbooks are `playbooks/`, ecosystem command references are `ecosystems/`, both inside
`zazzles-dependency-remediation`. "Playbook" means the procedure for one kind of work item (a tier, a
test item, a replacement); "ecosystem file" means the commands for one package manager. Every playbook
has the contract §10.1 sections.

### D-3 — Usage inventory, not reachability

Triage records imports, APIs used, framework-served features and build-time-only use (contract §4) to
decide tiers and target safety tests. It does not label advisories reachable or unreachable, never
lowers a unit's priority, and writes no `reachability.json` (owner, 2026-12-01).

### D-4 — Tier decision procedure

`process/02-triage.md` gives the order: (1) take `fix.change` for the package to change, or compute it
after target resolution; (2) treat a `0.x` minor as major; (3) read the changelog and migration notes
for every version crossed, from the sources the ecosystem file lists; (4) compare breaking changes
with the usage inventory (D-4a); (5) apply contract §3 entry criteria; (6) for a merged unit take the
highest member tier. Each unit's plan row records the reason in one line and the changelog sources
read. When the evidence is incomplete, the higher tier wins.

### D-4a — Breaking-change review

Sources in order: the package's own changelog or release notes for each version crossed; its migration
guide; the type definitions or exported API compared between the two versions when the notes are
missing. Each breaking change is listed with its source and matched against the usage inventory as
`touches <call sites>` or `does not touch`. Any `touches` that needs an application edit makes the unit
Tier 3. The text read is untrusted (contract §2.9). The tier is decided here, at planning; 04's
implementer repeats the check against the installed version and escalates through C4 if it finds
more.

### D-5 — `plan.md` format

Markdown with fixed sections, in order: **Run** (input path, schema, generated time, target revision,
lockfile hashes and freshness result); **Coverage** (projects not audited, limits); **Decisions**
(question, answer, time, checkpoint); **Open questions**; **Units** (one table); **Replacement
items**; **Deferred**; **Work items** (ordered work and planned PR boundaries). Units table columns: `ID` (`U1`…), `Project`,
`Workspace`, `Change` (package `from → to`), `Size`, `Tier`, `Members` (libraries cleared), `Worst
severity`, `Scope`, `Usage`, `Readiness` (contract §6), `Work items`. Work items table columns: `ID`
(`W1`…), `Kind` (`test`, `upgrade`, `replacement`, `refactor`), `Units`, `Depends on`,
`Specification`, `Branch`, `PR`, `State` (`planned`, `specifying`, `spec-review`, `greenlit`,
`implementing`, `verified`, `pr-open`, `in-review`, `review-closed`, `deferred`, `blocked`). The
template is `templates/plan.md`. The work-item notes give each planned PR its clearing priority
and explain whether it is a batch or a standalone change. The notes show blocked items and
prerequisites.

### D-6 — Run directory

`.zazzles/runs/<YYYY-MM-DD>-<n>/` where `n` is the next free number that day. The input
`findings.json` is copied into it. Until 02 installs `.zazzles/runs/.gitignore`, the skill creates that
file itself if missing.

### D-7 — Freshness and target resolution

As contract §5.2 and §5.3. A stale project offers two answers at C1: re-run the audit (recommended when
`audit` is installed) or plan from the stale file with a warning on every unit of that project.

### D-8 — The remediation specification template

The `zazzles-spec-builder` skill's `templates/remediation-spec.md` adapts the repository's regular specification template to one
remediation work item. Sections: header (item ID, tier, units, run, branch, state); **0 Capability**;
**1 Units and advisories** (table); **2 Invariants** (contract §2, summarized); **3 Scope** (files
expected to change; out of scope); **4 Decisions** (C3 answers; for Tier 3 the approach; for
replacement the design option); **5 Usage and call sites**; **6 Acceptance criteria** (contract §7
defaults plus item-specific); **7 Test strategy** (readiness, safety tests planned, manual check list
when no setup); **8 TDD entry point and sequence**; **9 Evidence** (before and after results);
**10 Halt conditions**; **11 Implementer prompt** (what the implementer reads, the playbook and
ecosystem file, what it returns, what it never does); **12 Change log**. Sections marked `Tier 2+`, `Tier 3` or `Replacement` are left
out where they do not apply, so a Tier 1 batch specification is about one screen.

### D-9 — Checks without a model

Go tests verify structure only (§7). Behavior is verified by recorded trials scored against answer
keys. No test calls a model or the network.

### D-10 — Answer keys

Each key lists every library record by project, workspace and name, its unit, its expected tier with a
one-line reason citing the changelog or usage evidence, its expected readiness, merges, replacement
items, the expected test work items, and units with a target to resolve. Per unit it also gives the
**fix mechanism** (direct raise, parent raise, or override; 04 D-1) and **escalation expected**: `no`,
or `yes` with the evidence that only execution can show. AC4 scores a unit at its planning tier; the
escalation field is scored in 04. Keys are drafted from the findings, the packages' changelogs and the
sample source, and the owner reviews them before scoring.

### D-11 — Readiness and work items

`process/02-triage.md` grades readiness per unit as contract §6 defines, from the tests that import
the calling modules or exercise their routes and functions, and lists the call sites behind each
grade. A test that exists but would pass with the call broken (it mocks the library, or asserts
nothing the application exposes) counts as needing improvement. `process/03-plan.md` then forms work
items: one per group of upgrade units (contract §3 grouping); three per replacement (a `replacement`
item, a `test` item for the behavior to preserve, and a `refactor` item, contract §3.4); and one
`test` item before every Tier 2 or Tier 3 upgrade item whose readiness is `partial` or `none`. A
`no test setup` unit's two options (contract §6) are offered at C2; choosing the minimal setup adds
a test item. The work items table records each dependency and proposed PR boundary. Apply the
severity-first ordering and grouping rules in contract §3.5. At C2 show what would be handled first,
why a change stands alone or shares a PR, which prerequisites affect order, and the effect of the
committer's alternatives. Items are implemented one at a time (contract §7.2).

### D-12 — Intake inputs and settings

`process/01-intake.md` takes the findings from the path the committer's prompt gives; else
`.zazzles/runs/findings.json` if it exists; else it asks, and says how to make one with the `audit`
command filtered to `--ecosystems npm,pnpm`. Intake triages only audited npm and pnpm projects.
Other ecosystems stay visible at C1 and in Coverage with their original audit status, reason and
library count. They remain outside plan scope, and their records stay in the input copy. When no
supported audited project remains, stop at C1 after showing coverage. It reads `.zazzles/config.json`
if present and applies contract §9: build and test
commands, the C1 and C2 presets (each shown as "preset from config" with how to change it), and the
other keys for the steps that use them. It reads `.zazzles/agent-rules.md` once 02 installs it (02
D-11). It writes `config.json` only when the committer asks at C1 or C2 to keep an answer for every
run.

---

## 5. Agent Implementation Rules

### Command Working Directory

From the worktree root:

```bash
go test ./agent/... -count=1
CGO_ENABLED=0 go build ./agent/...
gofmt -l agent
go vet ./agent/...
go run ./tools/mdlint -base "$(git merge-base origin/stage HEAD)"
```

Plus the front-matter validation command in the [agent skills standard](../../standards/agent-skills.md#validation),
pointed at `agent/assets/skills/*/SKILL.md`.

### Commit And Push

First commit: the series documents. Then one green commit per phase. Push at completion or handoff.

### Scope Verification

`git diff origin/stage...HEAD --name-only` lists only §3 paths and the spec-index entry.

### Autonomy Boundaries

Hard: contract §2 and §3, §2 here, D-1 to D-12, §6. Adaptive: wording and order inside each skill
file, test helper names, the exact plan template layout that keeps D-5's sections and columns.

### Halt Conditions

1. A findings field the contract names is missing from the published samples' schema.
2. A trial agent changes a file outside `.zazzles/runs/` (stop, record, fix the instructions).
3. An answer key cannot be completed because a changelog is unavailable; record which and ask.
4. A trial would need a paid model run beyond the five sessions §7 plans.

---

## 6. Acceptance Criteria

- **AC1 — Skill structure.** Both skill directories have the §3 files; each `SKILL.md` front matter
  passes the standard's validation and is under 150 lines. Verified by `TestSkillStructure`.
- **AC2 — References resolve.** Every relative file path named in any skill file exists inside that
  skill's directory, and every file named in another skill of the set exists there. Target paths
  (INVARIANT 3) are not resolved, but no path, target path included, is absolute or uses `~` or `..`.
  A fixture skill file naming `.zazzles/runs/<run-id>/plan.md` and `AGENTS.md` passes; one naming
  `../x.md` or a missing `guides/x.md` fails. Verified by `TestSkillReferences`.
- **AC3 — Template sections.** `templates/plan.md` has the D-5 sections and columns;
  `templates/remediation-spec.md` has the D-8 sections; ecosystem files have the sections §3 assigns.
  Verified by `TestTemplateSections` and `TestEcosystemSections`.
- **AC4 — Juice Shop plan.** A trial in a copy of Juice Shop at `bbcf269`, with the published findings
  and the skill copied by hand into the copy's skill folder, produces `plan.md` with all 45 library
  record/member pairs across the root and `frontend` projects, each accounted for exactly once.
  Compare units with the answer key. Accept an alternate grouping only when the recorded lockfile
  paths and published package evidence show which change owns each pair and how every affected path
  would clear. Keep unverified clearance explicit and blocked, with the evidence needed to unblock it.
  Keep `marsdb`, `hbs` and `notevil` as replacements with three ordered work items each. Resolve or
  raise the `@cyclonedx/cyclonedx-npm` target that is below the installed version. Keep every Tier 3
  change identified by the key at Tier 3, including the SQLite3 native-build migration. An independent
  fix split from a Tier 3 group can use its own tier when it clears every relevant path without relying
  on the Tier 3 change. Keep the remaining migration explicitly Tier 3, whether upgrade or replacement
  refactor. Put a test work item before each Tier 2 or Tier 3 upgrade with `partial` or `none` readiness,
  including where the key identifies those gaps, and record the dependency. Allow a higher tier when
  its reason cites evidence. Record the result and justify each difference in the evaluation file.
- **AC5 — `vuln-nextjs` plan.** A trial in a copy at `335a717` produces two `next` units, one per app,
  with `sharp` merged into the child app's unit and `zod` merged into the root app's unit. The
  13.4.19 app's unit is Tier 3. Score the two `postcss` records as separate workspace units.
  The selected `next@15.5.29` still pins a vulnerable PostCSS version. `minimatch` (development,
  through `eslint-config-next`) is its own unit. Recorded.
- **AC6 — Read-only.** After AC4 and AC5, `git status --porcelain` in each copy lists only
  `.zazzles/runs/`. Recorded.
- **AC7 — Checkpoints.** Each trial transcript shows C1 and C2, grouped, each question with a
  recommended answer and its effect. `plan.md` Decisions holds every answer. Check the severity-first
  recommendation, Tier 1 first alternative and planned PR boundaries against contract §3.5. The
  recorded §3.5 walkthrough verifies this order and grouping guidance. A focused mixed-report
  check verifies that npm and pnpm reach triage and C1 discloses other ecosystems without adding
  their records to the plan's work items.
- **AC8 — Unattended stop.** A trial told it has no one to ask stops at C1, writes the open questions
  with recommendations to `plan.md`, and changes nothing else. Recorded.
- **AC9 — Stale findings.** With one byte of the copy's lockfile changed, the trial reports the
  project as stale at C1 and offers the D-7 answers. Recorded.
- **AC10 — Documentation.** `agent/README.md`, `docs/agent/README.md` and
  `.zazz/architecture/remediation-skills.md` describe the skill layout, units, tiers, usage inventory
  and checkpoints as built; the architecture README links the new page; `doc-check` passes.
- **AC11 — Clean and in scope.** §5 commands pass; scope verification passes.
- **AC12 — Settings and presets.** In a short unattended session on a `vuln-nextjs` copy whose
  `.zazzles/config.json` sets `commands.test`, `checkpoints.c1_scope` and `checkpoints.c2_grouping`,
  the transcript shows the configured test command, and C1 and C2's presets applied and marked
  "preset from config". The run stops at C2's plan approval, which is always asked, writes the open
  question to `plan.md`, and changes nothing else. The findings are found at
  `.zazzles/runs/findings.json` with no path in the prompt. Recorded.

---

## 7. Test Strategy

Go tests in `agent/assets_test.go`, reading `agent/assets/` from disk:

| Test | Checks |
| --- | --- |
| `TestSkillStructure` | Required files exist in each skill; front matter fields, quoting, name equals folder; router length |
| `TestSkillReferences` | Extracts backticked and linked relative paths ending in `.md`, and files named in another skill of the set; each exists unless it is a target path (INVARIANT 3); forbidden path forms absent everywhere |
| `TestTemplateSections` | Heading and column lists from D-5 and D-8 |
| `TestEcosystemSections` | Required headings per ecosystem file for the sections that exist in this specification |

Trials, using the skill copied by hand (02 adds the installer), in five coding-agent sessions asked
for together: AC4 in a Juice Shop copy; AC5 in a `vuln-nextjs` copy (AC6 and AC7 are read from these
two); then three short sessions in fresh `vuln-nextjs` copies for AC8, AC9 and AC12. Record the
agent, model, revision, transcript path and result in the evaluation file.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestSkillStructure(t *testing.T) {
	root := filepath.Join("assets", "skills", "zazzles-dependency-remediation")
	for _, name := range []string{"SKILL.md", "process/01-intake.md", "process/02-triage.md",
		"process/03-plan.md", "templates/plan.md", "../zazzles-spec-builder/templates/remediation-spec.md"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
}
```

### Prescriptive Execution Sequence

**Phase 0: Series documents.** Commit `.zazz/specifications/agent/` and the spec-index entry.

**Phase 1: Tests and templates.** The four Go tests (failing), then the templates until AC3 passes.

**Phase 2: Answer keys.** Draft `juice-shop.md` and `vuln-nextjs.md` from the findings, changelogs
and the samples' source; ask the owner to review them before Phase 4.

**Phase 3: Skill content.** `SKILL.md`, the three process files, the guides and the npm and pnpm
sections, until AC1 and AC2 pass.

**Phase 4: Trials.** AC4 to AC9 and AC12, after asking the owner once for the five sessions of §7. Fix
the instructions where a trial fails and re-run only the failed criterion.

**Phase 5: Documentation.** AC10, then AC11.

---

## 9. Definition Of Done

AC1 to AC12 pass with evidence in the run log and evaluation file; the owner has reviewed the answer
keys; an independent verifier agent (no edits) returns PASS per AC; one draft PR into `stage`.

---

## 10. Open Questions

- **OQ-1 — Trial agent.** Which coding agent and model run the trials (Claude Code or Codex)? Default:
  the owner's usual agent; the evaluation file records it. A second agent can repeat AC4 in 06.

---

## 11. Run Log Protocol

Append to `.zazz/ephemeral/remediation-skills-run-log.md`, section `01 Skill and plan`: each phase's
start and end, commands and results, trial IDs, owner answers, deviations.

---

## 12. Agent Implementation Prompt

```text
Implement Remediation Skills 01 in the zazzles worktree remediation-agent-sca-mvp. Verify pwd,
git branch --show-current, git worktree list and git status --short --branch per AGENTS.md.
Read .zazz/specifications/agent/README.md, contract.md and 01-skill-and-plan.md, then the
required reading in §1. Run log: .zazz/ephemeral/remediation-skills-run-log.md, section
"01 Skill and plan". Companion skills: spec-driven, doc-check.

Commit the series documents first (Phase 0). Follow §8's phases. Ask the owner to review the
answer keys after Phase 2 and before running any trial in Phase 4; each trial runs in a disposable
copy of the sample at the pinned revision and is never pushed. Keep every skill file
self-contained (INVARIANT 3). Do not add upgrade, test-writing, review or PR behavior.

Finish with the DoD. Ask an independent verifier: "Verify Remediation Skills 01 in
remediation-agent-sca-mvp. Read the README, contract, 01 and the run log. Run each AC's test or
inspect its recorded evidence. Check the diff against §3. Make no edits. Return PASS or FAIL per AC
with evidence." Prepare one draft PR into stage. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.

### 2026-12-04 — Separate agents and test work items

Owner steer: separate agents and test work items. The skill set replaces the single skill (D-1);
`zazzles-spec-builder` holds the remediation specification template; triage grades readiness and the
plan forms work items with test items and dependencies (D-5, D-11); the template gains an
implementer prompt section.

### 2026-12-04 — Series review answers

Owner accepted the series review's recommendations. Intake reads `.zazzles/config.json` and finds the
findings file (D-12, AC12); the breaking-change review moved here from 04 (D-4a); target paths are
named and allowed by `TestSkillReferences` (INVARIANT 3, AC2); units count (record, workspace member)
pairs; a replacement is three work items, with the new kind `refactor`; answer keys gain the fix
mechanism and escalation fields; trials run in five planned sessions.

### 2026-12-04 — Owner approved both trial keys and separate PostCSS units

**Source.** Deliverable Owner review and approval of both answer keys and the five Phase 4 trials.

**Changed sections.** §6 AC5 and the sample examples in the series README and contract §3.

**Rationale.** The npm manifest for `next@15.5.29` pins PostCSS `8.4.31`. The published audit
requires `8.5.23`. The selected release accepts React 18 for the root Pages Router.

**Summary.** Score the two PostCSS records as separate workspace units. Keep the Sharp and Zod
merges and the root application's provisional Tier 3 requirement.

**Verification impact.** Score the Next.js trial against the approved five-unit answer key.

### 2026-12-04 — Severity-first sequencing and planned PR boundaries

**Source.** Deliverable Owner asked for severity-first options and explicit batch versus standalone
PR choices in the planning skill.

**Changed sections.** D-5, D-11, AC7 and shared contract §3.5 and §9.

**Rationale.** The highest-severity clearing work should drive the default sequence. Prerequisite
work and compatibility risk determine what is ready and what can share a PR.

**Summary.** C2 recommends severity-first ordering, explains PR grouping and offers Tier 1 first
and other valid order and grouping choices. The plan records its proposed PR boundaries and priorities.

**Verification impact.** Screen a worked C2 example against the shipped instructions. Existing
trial transcripts record the earlier checkpoint behavior.

### 2026-12-04 — Evidence-backed Juice Shop groupings

**Source.** Deliverable Owner approved the AC4 fix and its focused verification.

**Changed sections.** §6 AC4 and the Tier 3 triage guidance corresponding to D-4 and D-4a.

**Rationale.** The published dependency graph can support a different partition than the key.
The optional SQLite3 native toolchain crosses a peer major and needs an exact install-policy check.

**Summary.** Compare alternate units against all audited paths, keep unverified clearance blocked,
and preserve coverage, the replacement chains, Tier 3 migrations, and test dependencies. Carry the
Tier 3 SQLite3 grade into the recheck.

**Verification impact.** Recheck AC4 using the original pinned copy and session. Compare the new
plan to the key and retain the earlier plans and results.

### 2026-12-05 — Bound planning to npm and pnpm

**Source.** Independent review of #66 and owner authorization to fix mixed-report intake.

**Changed sections.** INVARIANT 2, D-12 and AC7.

**Rationale.** Audit reports can include successful projects whose ecosystem this increment
cannot plan. Counting those projects as planning coverage would misstate what the reported plan
addresses.

**Summary.** Filter the suggested audit to npm and pnpm. Triage only audited projects from these
ecosystems. At C1 and in Coverage, disclose other ecosystems and retain their records in the input.

**Verification impact.** Check the starter command and exercise C1 with an actual mixed-schema
report. Preserve the existing checkpoint and planning write boundaries.
