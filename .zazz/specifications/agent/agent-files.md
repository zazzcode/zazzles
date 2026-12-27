# The installer connects AGENTS.md and CLAUDE.md

## 1. Capability

Coding agents read `AGENTS.md` or `CLAUDE.md` when a session starts. Until now the installed framework was found only by an
agent that opened the `remediate` skill or `.zazzles/SETUP.md`. The owner decided on 2026-12-26 that the installation adds the
way there itself. The first installer prepared such a section too; the rebuild of 2026-12-12 dropped it without a recorded reason.

## 2. Rules

| Rule | Place |
|---|---|
| One section, the same for Audit and Code Scan work: the remediation guide before an audit, a scan or a repair; the standards before any change to code | `agent/install/agents-section.md` |
| Both files get the section at the end. A missing file is created with it. They are written after the bundle that the section names | `agent/install/agent_files.go` |
| Text outside of the section never changes. A section that somebody edited stays, and the installer says so | The same file |
| `remove` takes the section out, and deletes a file that held nothing else | The same file |
| The team sees the installation, with these edits, in a pull request of its own before any repair | `docs/agent/installing.md`, the last lines that `install` prints |
| Onboarding is the installation and then [step 0](prepare-project-text.md), before any audit, scan or repair | `docs/agent/installing.md`, the setup guide |

## 3. Decisions

**Decision.** The two files are no managed files in the manifest. **Why.** A managed file must match byte for byte, and the team
owns these. As with the starters, `starters.sha256` lists every text of the section, so that an edited one is recognized.

**Decision.** A file that cannot be changed safely never stops the installation. **Why.** The framework works without the section.
This holds for a link out of the project, a damaged section and a file that is not plain text.

**Decision.** Both files get the same section, also a `CLAUDE.md` that imports `AGENTS.md`. **Why.** One rule. A first version wrote
the import `@AGENTS.md` and left such a file alone. The review showed two ways in which Claude Code then got nothing and nobody was
told: an import in a code block, and a link between the files. Two copies of a short text do no harm.

**Decision.** The section begins and ends with visible lines, not with HTML comments. **Why.** A comment can hide instructions from a
reader, so [our own check](../../../docs/markdown-linting.md#html-comments-and-generated-lists) refuses it, and a team can have the same
rule. Later texts of the section keep both lines, because the installer finds it by them.

**Decision.** The section names `.zazzles/docs/remediation/SKILL.md`, not the setup guide. **Why.** The setup guide has two possible names.

**Decision.** No other tool's file is written, such as `GEMINI.md`. **Why.** Nobody asked for one yet, and most tools read `AGENTS.md`.

## 4. Acceptance

| Check | Test |
|---|---|
| Install, repeat, update, rollback and remove for eight starting points; `remove` restores the files byte for byte | `TestAgentFilesLifecycle` |
| Text around the section stays, and an earlier section is renewed | `TestAgentFilesKeepRulesAroundTheSection` |
| Edited and damaged sections and other formats stay, with the reason | `TestAgentFilesThatStay` |
| A failed installation leaves both files as they were | `TestAgentFilesWaitForTheBundle` |
| Links between the two files, and out of the project | `TestAgentFilesAndLinks` |
| The section names Audit, Code Scan and only installed files | `TestAgentsSectionLeadsToInstalledFiles` |

Two differences remain after `remove`: a file without a line end at its end has one, and a file of zero bytes is gone.
