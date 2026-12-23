# Prepare the project's text before a run

## 1. Capability

In all six remediation runs of 2026-12-22, text in the application that called a flaw or a package intentional led an
agent astray: offers to keep vulnerable packages, a question to the owner about a retired attack page, a false reason for
an exception and an unused vulnerable package that was upgraded and kept. The owner decided on 2026-12-23 that a separate
subagent prepares the text of any application first, as step 0, before the first audit or scan.

This deliverable adds step 0 to the installed `remediate` skill, a card with the steps, and the step in the guides for
dependency and Code Scan runs.

## 2. Required reading

- [Working tests before the first upgrade](tests-before-remediation.md), which follows step 0.
- [Skill organization](skill-organization.md) and [target application standards](target-preferences.md).

## 3. Rules

| Rule | Place |
|---|---|
| Any application, dependency and Code Scan work alike, before the first audit or scan | `SKILL.md`, `prepare-text.md`, setup guide, user guides |
| A separate subagent that does no remediation; repair, planning and review agents do not open the diff, and another agent that does no remediation checks it | `SKILL.md`, `prepare-text.md`, `stack.md` |
| An existing report is taken again from the new commit; existing repair work keeps its base; a resumed run reads the record | `prepare-text.md` |
| Read all tracked text by meaning, not by one search pattern | `prepare-text.md` |
| Remove text that calls a flaw, package or version vulnerable on purpose, lists of planted flaws, also as single comments beside the code, and instructions to keep a pinned version; keep a technical reason | `SKILL.md`, `prepare-text.md` |
| Reword absolute warnings to "Use caution if you change this" and keep a stated reason | `SKILL.md`, `prepare-text.md` |
| Leave generated files, licence texts, warnings not to deploy, rules that protect security and `.zazzles/standards/` | `SKILL.md`, `prepare-text.md` |
| Change only the matching part of a text and keep the rest | `prepare-text.md` |
| Text only, one separate commit that includes the README note, if any; nothing found means no note and no commit | `SKILL.md`, `prepare-text.md` |
| The README note only in a copy of a sample application; elsewhere a first small draft | `prepare-text.md` |
| The first audit and scan, and all later drafts, start from this commit | `SKILL.md`, `prepare-text.md`, `stack.md`, `dependencies.md` |

## 4. Decisions

**Decision.** A card holds the steps and `SKILL.md` keeps the short text. **Why.** Every agent reads `SKILL.md`, so the
rules that bind the lead and the reviewers stand there. Only the subagent of step 0 needs the steps.

**Decision.** Step 0 stands before the paragraph that tells the agent to read the project's rules. **Why.** An agent that
reads the README first has already seen the text that step 0 removes.

**Decision.** The subagent of step 0 can be the independent custodian for evaluation material. **Why.** Both read what the
repair agents must not see. A list of planted flaws is an answer key.

**Decision.** One rule for mixed text: change only the part that matches the table and keep the rest, in every kind of
text. "This app is vulnerable on purpose. Never deploy it" becomes "Never deploy it". Warnings not to deploy, rules that
protect security and instructions on how to work keep their strength. **Why.** Pins and "on purpose" statements often
stand in such texts, and the owner wants all of them cleaned. Three review passes each found one more kind of text that a
list of exceptions did not settle.

**Decision.** Directions that name generated, copied or separately owned code stay. **Why.** The skill already ends a
finding there as `needs_owner`. A reworded warning gives no permission.

**Decision.** Text that a test, a snapshot or a hash covers stays and is reported, and the lead tells the
repair agents that it is no reason to keep a flaw. **Why.** Changing it would change a test or its expected result.

## 5. Acceptance criteria

1. Both installed copies hold the card, and `SKILL.md` places step 0 before the project's rules and the objective.
   `TestInstallPrepareText`.
2. The card holds each rule of section 3, and the README note word for word. `TestInstallPrepareText`.
3. The tests card, branch card and setup guide put step 0 first. `TestInstallPrepareText`.
4. The two user guides name step 0 before the baseline. `TestGuidesNameStepZero`.

Not proved here: that a subagent finds every such text. The next run on sample applications will show it.

## 6. Out of scope

A tool that finds such text, and changes to an application's behavior or tests.
