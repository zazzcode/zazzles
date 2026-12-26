# Coding guidelines for Python in target applications

## 1. Capability

The owner asked for it on 2026-12-26, after [PR 738](https://github.com/zazzcode/zazzles/pull/738). A name that two imports can
give is hard to judge for a scanner and for a reviewer: which of two functions protects the page depends on what is
installed. The framework gives every target application a starter with coding guidelines for Python. Its first section says
that imports stand at the top of the file, and that a conditional import needs a technical reason.

## 2. Rules

| Rule | Place |
|---|---|
| Imports at the top and never in the middle or at the end, conditional ones too; one place for each name; the reasons for an exception; no weaker fallback | `agent/install/standards/coding-guidelines-python.md` |
| It is read when Python code is added, changed or reviewed | `agent/install/standards/index.yaml` |
| How other coding agents find the standards | `agent/install/standards/README.md`, `docs/agent/installing.md` |
| A repair does not move imports that it does not touch, and checks every side of a protection | The same standard, rule 5 |

## 3. Decisions

**Decision.** One file with coding guidelines for each language, and imports are a section of it. **Why.** The owner found a standard
only for imports too specific (2026-12-26). Further rules get a section, not a file. The other languages follow in
[issue 749](https://github.com/zazzcode/zazzles/issues/749).

**Decision.** Exceptions are allowed and named. **Why.** Libraries that support two versions, optional extras and
`AppConfig.ready()` need them. A plain ban would be ignored.

**Decision.** The installer does not change `AGENTS.md` or `CLAUDE.md`. The README of the standards gives the line to add. **Why.**
The `remediate` skill reads the index by itself. Those two files belong to the team, and the line is for other coding agents.

**Decision.** The scanner does not change here. **Why.** Reporting imports is a feature of its own, for every language
([issue 746](https://github.com/zazzcode/zazzles/issues/746)).

**Decision.** Each section is short and opens with the reason. **Why.** An agent reads it with every Python change, and
with the reason it can decide a case that the rules do not name.

## 4. How common it is

Counted on 2026-12-26 in the 26 sample applications with Python code, some of them written for our own tests: 683 files, 2,194 imports.

| Place of the import | Count |
|---|---|
| Top of the file | 2,129 |
| Inside a function | 36 |
| Below an `if` | 20 |
| Inside a `try` | 9 |

Only one sample, `vulnpy`, has a `try` whose two sides give the same name: 4 places, each for two versions of Django.

## 5. Acceptance

| Check | Test |
|---|---|
| The skill names the index, so a remediating agent reads the standard | `TestInstallRemediationStandards` |
| The README gives the line for `AGENTS.md` and `CLAUDE.md` | `TestInstallRemediationStandards` |
| The file is installed, routed by an activity, and an edited copy stays | `TestInstallRemediationStandards`, `TestOwnerStandardsSurviveInstallation`, `TestStandardsRejectUnsafePaths` |
| An installed index or README that nobody changed is renewed | `TestStarterTextsAreListed` |
