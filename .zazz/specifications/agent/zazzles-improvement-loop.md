# Zazzles improvement loop

## 1. Capability

Any new session can run the process that improves zazzles itself, the Remediation Framework, Dependency Audit and Code Scan,
without the owner explaining it again. Five or six sample applications go through the remediation process as a test bench.
The gaps become one list of recommendations, the owner decides on each in a discussion, sub-agents build the accepted ones
as pull requests in zazzles, and a new run compares. The owner asked for this skill on 2026-12-23, after the process had
been done once by instruction in chat.

## 2. Required reading

- [Agent skills](../../standards/agent-skills.md), [docs hygiene](../../standards/docs-hygiene.md) and the
  [PR process](../../standards/pr-process.md).
- [AGENTS.md](../../../AGENTS.md): authorization, worktrees, delegated agents, live model calls.
- [Code Scan pilot guide](../../../docs/agent/scan-remediation-iterative-improvment-guide.md), the authority for Code Scan
  evidence and for the pilot on one application.

## 3. Requirements

1. The skill is `.agents/skills/zazzles-improvement-loop/`. `SKILL.md` has the phases, the points where the owner decides, and
   links. Templates are in `references/`.
2. Its description and first lines say that it improves zazzles, and send a request to remediate an application to the
   `remediate` skill.
3. A session can start or resume at any phase. After a lost context the decision table and GitHub are enough to go on.
4. A run can start from Audit, Code Scan or both. Gaps of the framework, Audit and Code Scan are recorded, placed and built
   equally.
5. Recommendations are discussed one at a time, in plain words, with one question each. A decision is recorded at once and
   never made for the owner.
6. Accepted items are built while the discussion goes on.
7. Templates exist for the run brief, gap entry, recommendation entry, the message to the owner, decision table and record,
   builder brief, issue, final report with merge order, test bench record, hand-over and comparison of two runs.
8. The skill links the review, stack, worktree and handoff procedures and does not repeat them. It and the pilot guide say
   which of them owns what.
9. The owner decides and merges. No agent merges or force-pushes. No paid model call without the owner's word. Every agent
   shows its model.
10. The skill needs no particular coding tool.
11. The skill is never installed in a target application.
12. The next run can be done by a new session without the earlier conversation: from the recorded clean start commits, with
    agents that cannot see the earlier run, and with a comparison of gaps, not of advisory counts.
13. For every phase the skill says what goes in, who does it, what comes out, where it is saved and what the owner decides.
14. The text is written for zazzles, with its real commands and folders. What is specific to this repository is in one file,
    `references/zazzles.md`, so that the skill can be copied and adapted for another project later. There is no general
    version.
15. Public text and examples hold no private evidence. The examples are invented.

## 4. Acceptance

| Check | Requirement |
|---|---|
| The front matter command of the agent skills standard passes | 1 |
| A fresh agent sees the descriptions of this skill and of `remediate`, and chooses the right one for requests of both kinds | 2 |
| `TestInstallLeavesRepositorySkillsOut` installs from this checkout and finds only the two shipped skills | 11 |
| A fresh agent gets only the skill and an invented list of three recommendations. It writes its first two messages to the owner and one builder brief. Each message asks one question, the second presents one recommendation, and the brief keeps the limits | 3, 5, 7, 9 |
| A fresh agent gets only the skill and says for every phase what goes in, who does it, what comes out, where it is saved and what the owner decides | 13 |
| A fresh agent gets only the skill, an invented hand-over and a test bench record, and says how it starts the next run | 3, 12 |
| The build, install, audit and scan commands run as written | 14 |
| Independent review of the text against section 3 | all |

## 5. Decisions

- **Reviewer model.** The PR process names Fable as reviewer. For this loop the owner directed Opus, and Fable only on
  request. The skill says so and changes no standard.
- **Marking ready.** The lead marks a finished pull request ready when the scope that the owner confirmed at the start says
  so.
- **Worktrees.** A worktree belongs to an independent stack, inside the scope confirmed at the start, and not to an agent.
  This keeps the delegated agent rules of `AGENTS.md`.
- **Code Scan gaps during a run.** The pilot guide corrects a tool gap during the pilot. In this loop all applications must
  meet the same zazzles commit, so a gap is recorded and its affected work is held until the run has ended.

## 6. Out of scope

- The review and fix procedure itself.
- Changes to the shipped remediation skill, its standards or the tools.
- A program that automates the loop, and a version for other projects.
