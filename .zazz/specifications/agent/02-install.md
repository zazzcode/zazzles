# Remediation Skills 02: Install script — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-02-install`, stacked on `remediation-agent-sca-mvp`
**Feature:** Remediation Skills (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 02 of 6
**Deliverable:** `agent/install/install.sh`, which installs the skill set (contract §10.1) into a target
repository's own skill folder and Zazzles' files under `.zazzles/`, and verifies and removes them
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** stacked branch
**Review artifact:** one draft PR into `remediation-agent-sca-mvp` while 01 is open, else `stage`
**Approved review shape:** one PR
**Decomposition rationale:** The installer is shell code with its own tests and security rules, and
reviews apart from skill content. Every later trial installs with it, so it comes second.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-04
**Shared run log:** `.zazz/ephemeral/remediation-skills-run-log.md` (section `02 Install`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

From a Zazzles checkout, `agent/install/install.sh --target ../my-app` inspects the target repository
to find where it already keeps agent skills (folders that already hold skills, skill folders its
`AGENTS.md` or `CLAUDE.md` names, and the coding-agent tools it is set up for), proposes where the
skill set goes, and asks the committer to accept or change that. It shows the exact files it will
write and, on confirmation, writes one full copy of each skill of the set into the chosen skill
folder, a short pointer per skill into each other chosen folder, and `.zazzles/` with a README that
explains how to use the skills with each coding agent, a manifest of SHA-256 hashes, default settings
and an ignored `runs/` folder. Everything Zazzles-specific goes in `.zazzles/`; the installer creates
no `.zazz/` folder and no other folder. It never edits the repository's own agent rules; it prints
the lines to add. The same script updates an installation without overwriting local edits, verifies
the installed files against the manifest for CI, and uninstalls what it wrote. The result works for
local and cloud coding-agent sessions alike once the committer commits it.

---

## 1. Required Reading For The Implementor

- This specification, the [contract](contract.md) §10, and [01](01-skill-and-plan.md) §3.
- [Agent skills standard](../../standards/agent-skills.md): the pointer file's front matter must pass it.
- [Markdown lint guide](../../../docs/markdown-linting.md) and `tools/mdlint/`: the whole-file mode
  added here.
- Current documentation for Codex and Cursor project skill folders (Phase 1 records what it found and
  where).

---

## 2. Invariants

### INVARIANT 1 — Nothing outside the target, nothing unseen

The script writes only regular files inside the target, under `.zazzles/` or a chosen skill folder.
It creates no other folder: no `.zazz/`, no `docs/`, no rule file. It never writes through a symbolic
link: a skill folder that links to another folder inside the target is treated as that folder (D-3),
and any other symbolic link on a write path is refused. It prints the full file plan before writing,
and `--dry-run` stops there.

### INVARIANT 2 — Never overwrite what it did not write

A file not in the previous manifest is never overwritten unless it is byte-identical (then it is adopted)
or named with `--force <path>`. On update, a file whose current hash differs from the previous manifest
is left alone and listed as locally modified.

### INVARIANT 3 — No network, no privilege, no commit

The script copies from the checkout's `agent/assets/`. It makes no network request, never calls `sudo`
or writes outside the target, runs no package manager, and makes no Git commit.

### INVARIANT 4 — The repository's own rules are not edited

`AGENTS.md`, `CLAUDE.md` and other rule files are never changed. The script prints a three-line section
for the committer to paste.

### INVARIANT 5 — Non-interactive runs ask nothing and guess nothing

With no terminal on standard input and none of `--detected`, `--harness` or `--skills-dir`, the script
prints what it found, its proposal and the flags to pass, writes nothing, and exits 2. `--detected`
accepts the proposal only when D-3 settles it without a choice; otherwise it also exits 2 and lists
the candidates. A coding agent asked to install therefore has to show the committer what was found and
ask.

---

## 3. Scope

### In Scope

- `agent/install/install.sh` (POSIX `sh`), `agent/install/harnesses.conf` (data table),
  `agent/install/pointer-SKILL.md.in` and `agent/install/zazzles-README.md.in` (templates),
  `agent/VERSION`.
- `agent/assets/zazzles/`: `config.json` (defaults), `runs.gitignore`.
- `agent/install/install_test.go` (§7).
- `tools/mdlint`: a whole-file mode, `-all <dir>`, reusing the existing rules; its tests.
- `.github/workflows/ci.yml`: steps for `go run ./tools/mdlint -all agent/assets` and
  `sh -n agent/install/install.sh`.
- Documentation: `docs/agent/installing.md` (new), `docs/agent/README.md`, `agent/README.md`,
  `docs/markdown-linting.md` (whole-file mode), the installation section of
  `.zazz/architecture/remediation-skills.md`.

### Out Of Scope

A Go installer binary, a release archive, PowerShell, harness rows other than §4 D-2's, user-level
skill folders in the home folder, agent definition files, editing rule files, Code Scan assets.

---

## 4. Decisions

### D-1 — A shell script for the MVP

POSIX `sh` with `find`, `cp`, `mkdir`, `mktemp` and `sha256sum` or `shasum -a 256` (whichever exists;
neither is an error). **Why:** the owner asked for an install script; there is no release pipeline yet
and every installed file is text. **Trade-off:** shell is fragile with paths and JSON; the script stays
under about 400 lines, quotes every expansion, writes JSON only from fixed keys and validated relative
paths (no spaces, no quotes, no control characters; the asset tree is checked by a test), and moves to
Go if it outgrows that. Windows users run it from WSL or Git Bash; PowerShell is later.

### D-2 — Inspect the target for skill folders

The script reads only inside the target. It never reads the home folder, so user-level skill folders
are not considered. It collects three kinds of evidence:

1. **Folders that already hold skills.** A folder that has at least one `<name>/SKILL.md` child. The
   script searches the D-2a folders and any folder named `skills` up to three levels deep. It skips
   `.git`, `.zazzles`, `node_modules`, `vendor`, `.venv` and `venv`. It lists each folder with its
   number of skills.
2. **Skill folders the rule files name.** A path in `AGENTS.md` or `CLAUDE.md` that ends in `skills`
   or `skills/` and names a folder inside the target. This repository's own `AGENTS.md`, for example,
   says skills live in `.agents/skills/`. The script reads these paths as evidence only and follows
   nothing else in the files.
3. **Tools the repository is set up for.** The markers in D-2a, which matter when no skills exist yet.

#### D-2a — Harness table

`harnesses.conf` has one line per harness: `id|name|markers|skills_dir|status`. Adding a harness is a
data change with a test case.

| id | Detected by | Skill folder | Status |
| --- | --- | --- | --- |
| `agents` | `.agents/` or `AGENTS.md` | `.agents/skills/` | Known; read by several tools |
| `claude` | `.claude/` or `CLAUDE.md` | `.claude/skills/` | Known |
| `codex` | `.codex/` | `.agents/skills/` | Confirm in Phase 1; if Codex reads another folder, change the row |
| `cursor` | `.cursor/` | `.cursor/skills/` | Confirm in Phase 1; ship the row only if confirmed |

When two selected harnesses share a skill folder, they get one copy.

### D-3 — Proposal, then the committer chooses

The script proposes one **primary** folder for the full copies and zero or more **pointer** folders:

| Situation | Primary proposed | Settled without a choice |
| --- | --- | --- |
| One folder already holds skills | That folder | Yes |
| Several folders hold skills, and a rule file names exactly one of them | The named folder | Yes |
| Several folders hold skills, and the rule files name none or several | None: the committer picks | No |
| No skills yet, and a rule file names a skill folder | The named folder | Yes |
| No skills yet, markers only | `.agents/skills/` when `agents` is detected, else the first detected row | Yes |
| Nothing found | None: the checklist shows every row unticked with `agents` recommended | No |

The pointer folders proposed are the other folders that hold skills, plus the skill folders of the
other detected harnesses.

**Symbolic links.** A skill folder that is a symbolic link resolving to another candidate folder
inside the target is an alias of it. A common example is `.claude/skills` pointing to
`.agents/skills`. The full copies go to the real folder only, and the alias gets no pointers, because
its tool already sees the copies through the link. A link that resolves outside the target is refused.

**The interactive run** shows the evidence, the proposal and the file plan. The committer accepts it,
or makes any of these changes:

- picks another primary from the list;
- unticks pointer folders;
- types another folder inside the target, such as `tools/agent-skills/`.

**The non-interactive run** takes the choice from flags (D-7). The flags are:

- `--detected`: accept a settled proposal;
- `--harness ID[,ID…]`: use the D-2a folders of the named rows, with `.agents/skills/` primary when
  it is among them, else the first named row;
- `--skills-dir DIR`: any folder inside the target as the primary;
- `--pointer-dir DIR`: a pointer folder, repeatable; `--pointer-dir none` writes no pointers.

Each pointer folder gets, per skill, `<skill>/SKILL.md` rendered from `pointer-SKILL.md.in`. It has
the same `name` and `description` as the full copy, and a body that says to read
`<primary>/<skill>/SKILL.md` and to resolve that skill's relative paths from its folder.

The installer discovers the set as every directory under `agent/assets/skills/`, installs all of it
or none of it, and keeps the skills side by side so the cross-skill references of contract §10.1
resolve. A skill already present under the same name and not written by an earlier install is a
conflict (INVARIANT 2).

**Why:** the skills belong where the repository's agents already look, and the repository shows that
better than a fixed table. One copy cannot drift. Pointers let each tool discover each skill in the
folder it reads. Separate agents (contract §7.2) can each load only their own skill.

### D-4 — Nothing is guessed

When the evidence does not settle the primary (D-3), the interactive run asks and the
non-interactive run exits 2 with the candidates (INVARIANT 5). The script never picks between two
folders that both hold skills.

### D-5 — `.zazzles/` contents

`.zazzles/` holds everything Zazzles-specific in the target; nothing Zazzles-specific is written
anywhere else except the skill folders.

- `README.md`, rendered, with these sections:
  - **What is installed:** the version, source commit, primary folder and pointer folders.
  - **Using the skills with your coding agent:** for each chosen tool, where it finds the skills,
    how to start the Lead skill, and the first prompt to paste.
  - **Local and cloud sessions:** commit the skill folders and `.zazzles/` (its `runs/` is ignored),
    so a cloud session of the same tool sees the same files.
  - **Update, verify and uninstall:** the commands for each.
  - **The lines to paste into the rule files.**
- `manifest.json`.
- `config.json`, copied only when absent.
- `runs/.gitignore`, containing `*` and `!.gitignore`.

`docs/` arrives in 06. The skill creates `specs/` when first needed; the installer does not.

### D-6 — Manifest

```json
{
  "schema": "zazzles.agent.manifest/v1",
  "version": "0.1.0-dev",
  "source_commit": "<git rev-parse HEAD of the checkout, or unknown>",
  "installed_at": "<RFC 3339 UTC>",
  "primary": ".agents/skills",
  "pointer_dirs": [".claude/skills"],
  "linked_dirs": [],
  "skills": ["zazzles-dependency-remediation", "zazzles-pr-builder", "zazzles-pr-review",
             "zazzles-spec-builder", "zazzles-spec-driven"],
  "harnesses": ["agents", "claude"],
  "files": [
    {"path": ".agents/skills/zazzles-dependency-remediation/SKILL.md", "sha256": "…", "kind": "skill"},
    {"path": ".claude/skills/zazzles-dependency-remediation/SKILL.md", "sha256": "…", "kind": "pointer"},
    {"path": ".zazzles/config.json", "sha256": "…", "kind": "config"}
  ]
}
```

Paths are target-relative and sorted. `kind` is `skill`, `pointer`, `zazzles` or `config`.
`linked_dirs` lists alias folders that are symbolic links to the primary (D-3); nothing is written in
them. An update reuses the manifest's folders unless a folder flag changes them.

### D-7 — Commands and exit codes

```text
install.sh --target DIR [--detected | --harness ID[,ID…] | --skills-dir DIR]
           [--pointer-dir DIR|none]… [--dry-run] [--yes] [--force PATH]…
install.sh --target DIR --verify
install.sh --target DIR --uninstall [--dry-run] [--yes]
```

Exit 0 success; 1 verify found modified or missing files, or a write was refused; 2 usage error, a
folder flag naming a path outside the target, or a non-interactive run whose folders are not settled.
`--yes` skips only the final confirmation.

### D-8 — Update, verify, uninstall

Install over an existing manifest is an update: unmodified files are replaced, locally modified files
are kept and listed, files dropped from the new asset tree are deleted only if unmodified, and the
manifest is rewritten. `--verify` reports each manifest file as `match`, `modified` or `missing`, and
each extra file inside an installed skill's folder as `unknown`; `config` files report but do not fail. `--uninstall`
deletes unmodified manifest files and the directories it created once empty, keeps modified files and
`config.json` if edited, and never touches `.zazzles/runs/` or `.zazzles/specs/`.

### D-9 — Whole-file lint of shipped assets

`go run ./tools/mdlint -all agent/assets` applies the existing rules (hidden characters, HTML comments,
prompt-override patterns, conflict markers, final newline) to every Markdown file under the directory.
The diff mode is unchanged. A stricter shipped profile (allow-listed link hosts, fenced-command
allow-list) is later.

---

## 5. Agent Implementation Rules

As [01 §5](01-skill-and-plan.md#5-agent-implementation-rules), on branch `agent-02-install`, plus
`go test ./tools/mdlint/... -count=1` and `sh -n agent/install/install.sh`. Use `shellcheck` if
installed and record its result; it is not required.

Halt conditions:

1. Phase 1 cannot confirm a harness row's folder from current documentation: ship without that row and
   record it.
2. Inspection would need to read outside the target or follow instructions in a rule file: stop.
3. A required test case would need the network or a real home folder.
4. The script grows past about 400 lines: stop and ask whether to move to Go.

---

## 6. Acceptance Criteria

- **AC1 — Inspection and proposal.** `TestDetect` covers these fixture targets:

  | Fixture target | Expected result |
  | --- | --- |
  | Each D-2a marker set | That row |
  | `.agents/` plus `CLAUDE.md` | `agents` and `claude` |
  | Skills only under `.claude/skills/` | `.claude/skills/` proposed as primary and settled |
  | Skills under `tools/agent-skills/`, named in `AGENTS.md` | That folder found and proposed |
  | Skills in both `.agents/skills/` and `.claude/skills/`, neither named | `--detected` exits 2 and lists both |
  | `.claude/skills` a symbolic link to `.agents/skills` | One copy, no pointers, nothing written through the link, `linked_dirs` set |
  | Skills under `node_modules/x/skills/` | Ignored |
  | No markers and no skills | Empty set, not settled |
- **AC2 — Primary and pointers.** `agents,claude` writes every skill of the set in full under
  `.agents/skills/` and one pointer per skill under `.claude/skills/`; `claude` alone writes them in
  full under `.claude/skills/`; `agents,codex` writes one copy. Each pointer passes the skills
  front-matter validation. A fixture asset tree with one more skill directory installs it too, with
  no change to the script. `TestPlacement`.
- **AC3 — Non-interactive refusal.** No terminal and no folder flag: exit 2, the evidence, the proposal
  and the flags printed, the target unchanged. `--skills-dir ../elsewhere` exits 2.
  `TestNonInteractiveRefusal`.
- **AC4 — Plan and dry run.** `--dry-run` prints every path it would write and writes nothing.
  `TestDryRun`.
- **AC5 — Manifest.** After install, `manifest.json` lists every written file with the correct SHA-256,
  sorted, with D-6 fields. `TestManifest`.
- **AC6 — Conflicts.** An existing different file at a target path is refused (exit 1) unless
  `--force` names it; an identical file is adopted. `TestConflicts`.
- **AC7 — Symlinks and escape.** A skill folder that links outside the target, a symlinked `.zazzles`,
  or a symlinked file at a write path is refused with nothing written. `TestSymlinkRefusal`.
- **AC8 — Update.** With one installed file edited and an asset changed and another removed, the
  update keeps the edit and lists it, replaces the changed file, deletes the removed one, and keeps
  `config.json`. `TestUpdate`.
- **AC9 — Verify.** `match`, `modified`, `missing` and `unknown` reported correctly; exit codes per D-7.
  `TestVerify`.
- **AC10 — Uninstall.** Removes unmodified files and empty created folders in every harness folder;
  keeps edits, edited config, `runs/` and `specs/`. `TestUninstall`.
- **AC11 — Rule files untouched, nothing else created.** `AGENTS.md` and `CLAUDE.md` are byte-identical
  after install, and the suggested lines are printed. Every path the install writes is under
  `.zazzles/` or a chosen skill folder; no `.zazz/` folder exists afterwards.
  `TestRuleFilesUntouched`.
- **AC12 — Whole-file lint.** `mdlint -all` flags each rule on a fixture tree and passes on
  `agent/assets`; CI runs it. `TestLintAll` and the CI log.
- **AC13 — Trials.** Install into three disposable copies:
  - Juice Shop, which has no agent folders, so the run asks;
  - `VCX-nestjs`, which has `AGENTS.md`;
  - a second `VCX-nestjs` copy with a `.claude/skills/` folder added that holds one skill of the
    sample's own, so the proposal puts the set beside it.

  Then repeat the 01 AC5 planning trial in the `vuln-nextjs`
  copy using only the installed files. Recorded in the evaluation file.
- **AC14 — Documentation.** `docs/agent/installing.md` covers inspection, the proposal and how to
  change it, the harness table, primary, pointers and linked folders, the skill set and which agent
  loads which skill, what to commit (everything except
  `.zazzles/runs/`) so cloud sessions see the skills, update, verify in CI with an
  example job, uninstall, and Windows via WSL or Git Bash; the other §3 pages are updated;
  `doc-check` passes.
- **AC15 — Clean and in scope.** As 01 AC11, for this branch's diff against its parent.

---

## 7. Test Strategy

`agent/install/install_test.go` runs `sh install.sh` with `--from` pointing at a small fixture asset
tree and at the real `agent/assets`, in `t.TempDir()` targets, with standard input not a terminal
except where a test supplies answers through a pseudo-input file and the documented
`ZAZZLES_INSTALL_ASSUME_TTY=1` test hook. Skipped on Windows. A further test checks every path under
`agent/assets/` is free of spaces, quotes and control characters (D-1).

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestNonInteractiveRefusal(t *testing.T) {
	target := fixtureTarget(t, "AGENTS.md", ".claude/")
	out, code := runInstall(t, "--target", target)
	if code != 2 || !strings.Contains(out, "--skills-dir") {
		t.Fatalf("exit %d, output %q; want 2 and the flags to pass", code, out)
	}
	assertTreeUnchanged(t, target)
}
```

### Prescriptive Execution Sequence

**Phase 1: Harness facts.** Confirm the Codex and Cursor rows from their current documentation; record
URLs and dates in the run log; finalize `harnesses.conf`.

**Phase 2: Inspection, proposal, plan, refusal** (AC1, AC3, AC4).

**Phase 3: Write, manifest, conflicts, symlinks** (AC2, AC5, AC6, AC7, AC11).

**Phase 4: Update, verify, uninstall** (AC8 to AC10).

**Phase 5: Lint mode and CI** (AC12).

**Phase 6: Trials and docs** (AC13, AC14), then AC15.

---

## 9. Definition Of Done

AC1 to AC15 with evidence; an independent verifier returns PASS per AC without edits; one draft PR.

---

## 10. Open Questions

- **OQ-1 — Cursor in the first cut.** Ship the row if Phase 1 confirms the folder, or leave Cursor for
  later regardless? Default: ship if confirmed.
- **OQ-2 — Pointer or full copy per harness.** Default D-3 pointers. Alternative: a full copy in every
  selected folder, kept equal by the manifest.

---

## 11. Run Log Protocol

As 01, section `02 Install`.

---

## 12. Agent Implementation Prompt

```text
Implement Remediation Skills 02 in the zazzles worktree remediation-agent-sca-mvp on branch
agent-02-install, stacked on remediation-agent-sca-mvp with the gh-stack workflow. Verify the
worktree per AGENTS.md. Read the series README, contract.md, 01 and 02. Run log section
"02 Install". Companion skills: spec-driven, doc-check, gh-stack.

Follow §8. Keep install.sh POSIX sh, quote every expansion, and keep INVARIANTS 1 to 5. Tests use
temporary directories only. Ask the owner before the AC13 trial session. Finish with the DoD and an
independent verifier (no edits, PASS or FAIL per AC). One draft PR into the parent branch. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-04 — Drafted

Initial draft.

### 2026-12-04 — Separate agents and test work items

Owner steer: separate agents. The installer installs the whole skill set, discovered from
`agent/assets/skills/`, with one pointer per skill; the manifest lists the skills.

### 2026-12-04 — Target-side folders

Owner steer: the installer puts the remediation skills and their support files into a target
repository that needs remediation. In that repository, Zazzles keeps its config, docs and run files
in `.zazzles/` and creates no `.zazz/` folder; `.zazz/` stays this repository's own documentation
root. The installer now inspects the target for folders that already hold skills, skill folders its
rule files name, and harness markers. It proposes the primary and pointer folders, and asks when the
evidence does not settle them (D-2 to D-4). Symbolic-link skill folders inside the target are treated
as aliases. New flags `--skills-dir` and `--pointer-dir` replace `--primary`. The `.zazzles/README.md`
explains how to use the skills with each coding agent, locally and in cloud sessions. AC1, AC3, AC7,
AC11, AC13 and AC14 are updated.
