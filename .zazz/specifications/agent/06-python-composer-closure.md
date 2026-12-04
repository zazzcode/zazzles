# Remediation Skills 06: Python, Composer and series closure — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-06-closure`, stacked on `agent-05-tier-3`
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 06 of 6
**Deliverable:** Python and Composer support in every step, the complete user documentation installed
with the skill, and the closing trial across all five samples
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch, top of the series stack
**Review artifact:** one draft PR into `agent-05-tier-3` while it is open
**Approved review shape:** one PR
**Decomposition rationale:** The tiers are ecosystem-neutral once npm and pnpm prove them; Python and
Composer add only ecosystem files and answer keys. Documentation and the cross-sample check close the
series, so they come last.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `06 Closure`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent; a Sonnet Contributor Agent may draft the three answer keys
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

The skill now plans and carries out remediation for Python projects (pinned requirements files through
pip-audit, and uv, Poetry, Pipenv, PDM and `pylock.toml` lockfiles through OSV-Scanner) and Composer
projects, as Dependency Audit reports them, including test work items written with `pytest`,
`unittest` or PHPUnit as each project already uses them. The user documentation is complete in
`docs/agent/` and is installed with the skills under `.zazzles/docs/`. A closing trial plans every
sample from the installed files, with a second coding agent repeating one plan to show the skills do
not depend on one tool, and one work item carried out with its implementer and reviewer started as
separate sessions from the printed prompts, the path a coding tool without subagents uses.

---

## 1. Required Reading For The Implementor

- This specification, the [contract](contract.md), and 01 to 05 as built.
- [Audit 03 Python](../audit/03-python.md) and [Audit 04 PHP](../audit/04-php.md): scope rules,
  `directness_unknown`, Composer's missing fix targets, abandoned packages.

---

## 2. Invariants

Contract §2. In particular:

### INVARIANT 1 — Manifests, not hand-edited lockfiles

For a pinned requirements file the pin in that file is the manifest and is edited directly. Every
lockfile (`uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, `pylock.toml`, `composer.lock`) is
written only by its own tool.

### INVARIANT 2 — Unknown directness is not guessed

A Python record with `directness_unknown` is resolved by reading the project's manifests before its
unit is built; if that cannot settle it, the unit says so and C1 asks.

---

## 3. Scope

### In Scope

- `ecosystems/python.md` and `ecosystems/composer.md`, all contract §10.1 sections; Python and
  Composer notes in `process/02-triage.md` (`0.x` minors such as Capital's `fastapi` 0.79.0 to 0.109.1,
  Composer's unresolved targets, abandoned packages as replacement candidates); router entries.
- `agent/testdata/answer-keys/threatbyte.md`, `capital.md`, `vulnerable-symfony.md`.
- `agent/assets/zazzles/docs/`: the installed copy of the user pages, byte-equal to `docs/agent/`
  (`TestInstalledDocsMatch`); 02's installer already copies whatever that folder holds to
  `.zazzles/docs/`. `TestInstalledDocsLinks` checks that no relative link in the copy leaves
  `docs/`, so every page reads correctly in the target.
- `docs/agent/`: `getting-started.md` (new: install, then the installed `.zazzles/SETUP.md` steps,
  with the same prompts as `agent/install/SETUP.md.in`, checked by `TestStarterPromptsMatch`),
  `security.md` (new: what the skills read and run, untrusted input, what never leaves the machine
  without the committer, verifying the installed files in CI), completed `remediation-tiers.md`,
  `remediation-specs.md`, `checkpoints.md`, `safety-tests.md`, `agents-and-reviews.md`,
  `installing.md`, and `README.md` as an index.
- Closure: the implementation plan's Remediation Skills row and status, the root `README.md` module
  table, the root `docs/README.md` index, `agent/README.md`, the spec index states, and the series
  README's state column.

### Out Of Scope

Yarn and Bun (after Audit 06), Code Scan findings, a test-setup skill, a release archive.

---

## 4. Decisions

### D-1 — Python change commands

Pinned requirements: edit the pin, then reinstall in the project's own environment for build and tests.
Lockfiles: the tool's single-package update (`uv lock --upgrade-package`, `poetry update`,
`pipenv update`, `pdm update`) or a constraint change in `pyproject.toml` or `Pipfile` past the range.
Phase 1 verifies each on the installed tool versions and records them. Test detection: `pytest`
configuration, `unittest` discovery, or the project's documented command.

### D-2 — Composer change commands

`composer update <vendor/package> --with-dependencies` within the constraint; `composer require
<vendor/package>:<constraint>` past it. Lockfile updates run with plugins and scripts as the project
configures them; the ecosystem file tells the agent to read `config.allow-plugins` and say what will
run before C3. Tests: PHPUnit through the project's script or `vendor/bin/phpunit`.

### D-3 — Composer targets

Composer gives no fix target, so most VulnerableSymfony records carry `fix.change: unknown`. Target
resolution (contract §5.3) uses the enrichment's OSV ranges, then Packagist's published versions, and
records the source per unit.

### D-4 — Documentation is installed

`docs/agent/` is the single source. `agent/assets/zazzles/docs/` is a copy kept equal by a test, so
the installed `.zazzles/docs/` matches the published pages for the installed version. Pages link
only to each other or to absolute URLs, because links to other parts of this repository would break
in the target.

---

## 5. Agent Implementation Rules

As [01 §5](01-skill-and-plan.md#5-agent-implementation-rules), on branch `agent-06-closure`.

Halt conditions:

1. A Phase 1 tool is not installed: record it and continue with the others; the closing trial lists
   what was not exercised.
2. A trial on a sample would change its upstream pins: trials run on copies only.

---

## 6. Acceptance Criteria

- **AC1 — Structure.** Both ecosystem files have every contract §10.1 section; the router names them.
  Structure tests.
- **AC2 — Installed docs match.** `TestInstalledDocsMatch` and `TestInstalledDocsLinks` pass; an
  install of the real assets writes `.zazzles/docs/` with kind `docs`.
- **AC3 — Python plans.** Installed-file trials on copies of ThreatByte at `ede28f2` and Capital at
  `70c0bfd` produce plans matching their answer keys' units, with Capital's `fastapi` unit not at
  Tier 1 and no Tier 3 unit under-tiered. Recorded.
- **AC4 — Python change.** In the ThreatByte copy, the skills carry out the Tier 1 batch (`pyjwt`,
  `requests`, `werkzeug`, unless the key tiers one higher) and the `flask` 2.2.5 to 3.1.3 unit at the
  key's tier, with the test item the key expects before it, through the full process with separate
  spec reviewer, implementer and PR reviewer, with "no" at C5 and C6. Recorded.
- **AC5 — Composer plan and change.** In a copy of VulnerableSymfony at `086f81f`, the plan resolves or
  raises every `unknown` target with its source, and the agent carries out one Tier 1 batch of
  `symfony/*` patch units. Recorded.
- **AC6 — Closing trial.** One session per sample plans all five samples from installed files and is
  scored against every key; a second coding agent (the one not used in 01, Claude Code or Codex)
  repeats the Juice Shop plan and is scored too. Results and differences are summarized in the
  evaluation file.
- **AC6a — Separate sessions.** One Tier 1 work item in the second coding agent is carried out with its
  implementer and PR reviewer started by hand as separate sessions from the prompts the Lead saved,
  and the Lead resumes from their result files. Recorded.
- **AC7 — Documentation.** The §3 pages are complete; `getting-started.md`'s prompt works as written in
  the AC6 sessions; root and module indexes list the pages; the implementation plan, root README and
  spec index show the delivered state; `doc-check` passes.
- **AC8 — Clean and in scope.** As 01 AC11.

---

## 7. Test Strategy

Structure tests and `TestInstalledDocsMatch` are deterministic. AC3 to AC6a are recorded trials,
asked for first, in disposable copies, with "no" at C5 and C6.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestInstalledDocsMatch(t *testing.T) {
	assertSameFiles(t, filepath.Join("..", "docs", "agent"), filepath.Join("assets", "zazzles", "docs"))
}
```

### Prescriptive Execution Sequence

**Phase 1: Tool facts.** Record pip-audit, OSV-Scanner, uv, Poetry, Pipenv, PDM and Composer versions;
verify D-1 and D-2 commands on scratch projects.

**Phase 2: Ecosystem files and triage notes** (AC1). **Phase 3: Answer keys**, reviewed by the owner.

**Phase 4: Documentation and installed copy** (AC2, AC7).

**Phase 5: Trials** AC3 to AC6a, after asking the owner. **Phase 6: Closure** updates, then AC8.

---

## 9. Definition Of Done

AC1 to AC8 with evidence; the owner has reviewed the three answer keys and the closing summary; an
independent verifier returns PASS per AC without edits; one draft PR. The series README's state column
shows every specification's delivered state.

---

## 10. Open Questions

- **OQ-1 — Second agent.** Which second coding agent repeats the Juice Shop plan in AC6?

---

## 11. Run Log Protocol

As 01, section `06 Closure`.

---

## 12. Agent Implementation Prompt

```text
Implement Remediation Skills 06 in the zazzles worktree remediation-agent-sca-mvp on branch
agent-06-closure, stacked on agent-05-tier-3. Verify the worktree per AGENTS.md. Read the series
README, contract.md, 01 to 06, and Audit 03 and 04. Run log section "06 Closure". Companion skills:
spec-driven, doc-check, gh-stack.

Follow §8. Ask the owner to review the answer keys before scoring, and before each trial; run trials
in disposable copies, answer "no" at C5 and C6, push nothing. Finish with the DoD and an independent
verifier. One draft PR into the parent branch. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.

### 2026-12-04 — Separate agents and test work items

Owner steer: separate agents and test work items. Python and Composer test items; `agents-and-
reviews.md` in the documentation; AC6a exercises separate sessions started from saved prompts.

### 2026-12-04 — Setup guide

`getting-started.md` follows the installed `.zazzles/SETUP.md` (02 D-10) and uses the same prompts.

### 2026-12-04 — Series review answers

Owner accepted the series review's recommendations. 02's installer copies `.zazzles/docs/` already;
this specification adds the pages and `TestInstalledDocsLinks`.
