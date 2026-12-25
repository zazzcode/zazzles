---
name: zazzles-improvement-loop
description: "Improve zazzles itself (Remediation Framework, Dependency Audit, Code Scan): lead agents that remediate sample applications as a test bench, find the gaps, combine them into one list of recommendations, discuss it with the owner one at a time, build the accepted ones as zazzles pull requests, and run again. Use to start or resume at any phase, such as a first or next run on the test applications, or only discussing a list. Not for the agent that remediates, upgrades or repairs an application; that is the installed `remediate` skill."
---

# Zazzles improvement loop

This skill makes **zazzles itself** better: the Remediation Framework (installed skill, installed standards, `remediate`
tool), Dependency Audit and Code Scan. A few sample applications go through the remediation process from start to end. They
are only the test bench. The result is a list of recommendations, the owner's decision on each, and pull requests in
zazzles.

**Wrong skill?** To remediate somebody's application, upgrade its packages or repair its findings, use the
[remediate skill](../../../agent/assets/remediate/SKILL.md) that is installed there. This skill MUST NOT be copied or
installed into a target application, and an agent that remediates one MUST NOT read it. The installer ships only the skills
under `agent/assets/`; do not move this one there.

You are the **lead**: you talk with the owner, start the agents, check their work and keep the records.

## What the owner decides

Stop and wait at these points. Everything between them goes on without asking.

| Stop | What you need from the owner |
|---|---|
| Start | The scope below, confirmed once |
| Each recommendation | One decision, before the next one is shown |
| A decision is missing, agreed wording turns out wrong, an accepted item is too large, a review finding is rejected, or the last allowed review pass still finds something | A decision for that item; other items go on |
| A paid model call, such as a judged scan | Their word for that scope, as [AGENTS.md](../../../AGENTS.md#credentials-and-live-model-calls) says |
| Merge | The owner merges. Agents never do |
| Next run | Their word, after the merges |

**Confirm the scope once**, in one short message with one question: is this right? Take what the owner has already said as
settled and propose a value for the rest. Leave out what the entry phase does not need. Record the answer in `status.md`.

- Always: the phases; the model of each role; any owner instruction to keep drafts open, and one worktree for each
  independent stack when needed.
- For a run: the applications; one clean worktree at the recorded commit; whether it starts from Audit, Code Scan or both;
  the test repositories, which the owner creates empty and where agents may push; paid model calls.
- For a discussion: the topics in the order you propose.

## Limits

- Agents MUST NOT merge, force-push, or push to `stage` or `main` of zazzles.
- Every agent has an explicit model, shown to the owner: [model for each role](references/zazzles.md#agents-and-models).
- Notes stay in the git-ignored `.zazz/ephemeral/`. Public text (commits, pull requests, issues, tracked files) MUST NOT hold
  local paths, secrets, private evidence, names of private notes, or a recommendation's number, which nobody else can look up.
- [AGENTS.md](../../../AGENTS.md) owns authorization, worktrees and delegated agents. They bind every agent.

## The loop at a glance

The commands, folders, samples, places for a fix and repository rules are in one file, [zazzles facts](references/zazzles.md).
Read it before phase 1, 3 or 6. Files without a folder are in the [loop folder](#records).

| Phase | Goes in | Who | Comes out, and where | Owner decides |
|---|---|---|---|---|
| 1 Prepare | Sample applications, empty test repositories, one zazzles commit | Lead | Clean copies with the framework installed, `test-bench.md`, `run-brief.md` | Scope, once |
| 2 Run | Prepared copies, run brief | One agent per application, its reviewer; for Code Scan an evaluator | `<application>/gaps.md` and `report.md`; draft pull requests in the application's copy; `skill-check.md` | Only what the skill cannot settle |
| 3 Combine | Gap files, evidence | Lead | `recommendations.md` | - |
| 4 Order | The list | Lead | `decisions.md`, all rows `open` | - |
| 5 Discuss | One recommendation, its evidence, current `stage` | Lead and owner | Decision and record in `decisions.md` | Every recommendation |
| 6 Build | Accepted records, builder brief | Builders | Draft pull requests in zazzles, or issues | Missing decisions; issue or not |
| 7 Review and fix | Each draft | Its builder, independent reviewers | Review and fix comments on the pull request | Rejected findings |
| 8 Finish | Reviewed drafts | Lead and builders | Verified PR states, `final-report.md` with merge order, `handover.md` | Merges |
| 9 Run again | `handover.md`, `test-bench.md`, new zazzles commit | Lead of a new session, new agents | `comparison.md`, then a new list | Go for the next run |

## Find the phase

Look for an earlier loop first: `.zazz/ephemeral/improvement-loop/` in your worktree, then, read only, in the sibling
worktrees that `git worktree list` names, or where the owner says. The newest loop counts. Enter at the first row that fits:

| What exists | Enter at |
|---|---|
| A hand-over for the next run, and the final report was sent | Phase 9. If an accepted item is not merged, it says what to do first |
| Open recommendations, and also accepted items not built or open pull requests of this loop | Phases 5 and 6 side by side |
| A list with open recommendations | Phase 5; phase 4 first if it has no order or decision table |
| Every recommendation decided, some not built | Phase 6 |
| Draft pull requests of zazzles not finished | Phase 7 |
| Pull requests of zazzles ready, or finished and left as drafts by the agreed scope, not all merged | Phase 8 |
| A test bench record, no combined list, and an application whose run or review has not ended | Phase 2, or phase 1 for a copy that is not prepared |
| Gap files of all applications, no combined list | Phase 3; after an earlier run first [compare the gaps](references/next-run.md#compare-the-gaps) |
| Everything merged | Phase 9 |
| Nothing | Phase 1 |

**After a lost context** the decision table and GitHub are the truth, not your memory. Compare `status.md` and
`decisions.md` with the pull requests, branches and `stage`, and correct the notes. Check that no builder is still running
in a worktree before you start one there. Tell the owner in a few lines where things stand, then go on. Never ask for a
decision that is recorded.

**A list with thin evidence**, or from elsewhere, can enter at phase 4 too. Keep its numbers. Read the current text or
behavior in `stage` yourself, and tell the owner for each item which evidence is missing.

## Records

One folder per loop, `.zazz/ephemeral/improvement-loop/<date the loop started>/`; a new run is a new loop. Confirm with
`git check-ignore` that it is ignored. Stay in the folder of a list that has one; copy a list from another place into a new
one.

| File | Holds | Written by |
|---|---|---|
| `test-bench.md`, `final-report.md`, `handover.md`, `comparison.md` | Start commits; report of phase 8; what the next session needs; gaps of two runs | Lead |
| `status.md` | Agreed scope, zazzles commit, phase, agents with role and model, each application's copy and notes folder, pull requests | Lead |
| `run-brief.md`, `builder-brief.md` | The briefs | Lead |
| `<application>/gaps.md`, `<application>/report.md` | Gaps and result of one application | Its agent |
| `<application>/review.md`, `<application>/evaluation.md` | Independent review; missed and false Code Scan findings | Reviewer; evaluator |
| `skill-check.md` | What each agent did from the installed skill alone. No agent of a run sees it | Lead |
| `recommendations.md`, `decisions.md` | The numbered list; order, decision table, agreed wording | Lead |

Copy the folder to another worktree of the repository before this one is removed. For a move to another session use the
[handoff](../handoff/SKILL.md) skill.

## Phases in detail

### 1. Prepare the test bench

- Use the set of applications that the owner confirmed. For a first run propose some (a next run keeps the recorded ones)
  that cover different languages, frameworks and package managers, and for Code Scan different weaknesses:
  [samples](references/zazzles.md#sample-applications). Build and install as [the commands](references/zazzles.md#build-install-audit-scan) show.
- Record one zazzles commit. Every application of the run uses it, and nothing in zazzles changes for the run until it ends.
- Check the [free disk space](../../../.zazz/docs/terminal-cheat-sheet.md#disk-space): at least 100 GB. Build caches and
  scratch folders grew to about 350 GB in one run.
- Set each application up like somebody who just cloned it. The owner creates an empty test repository for each one. [Fill
  it](references/zazzles.md#sample-applications) from the original source at the start commit. Never push to the original
  project. Write the start commit, before the installation, in the [test bench
  record](references/next-run.md#test-bench-record).
- Then install the framework, commit it separately and push it to the test repository's default branch. The agent starts
  from this **base commit**; note it in `status.md`.
- **Change nothing else in the application**, its documents and comments included, and tell nobody in the run what you left.
  The run shows whether the installed skill alone leads an agent to everything it asks for. A step that you do, or that a
  brief mentions, is not tested.
- Agents of a run MUST NOT see results, notes or pull requests of earlier runs, or a published answer key. Lists of planted
  flaws inside the application are the installed skill's part: it says who may read them and who may not.

### 2. Run

Start one agent per application with an ordinary request, such as "Remediate the Audit findings of this project", and the
limits of the [run brief](references/run.md#run-brief). No text for this agent, or for one that it starts, names a step of
the installed skill. The agent finds the skill, runs the tools itself, as a team would, and records [every
gap](references/run.md#gap-entry) when it happens. It runs on the [model for an application
agent](references/zazzles.md#agents-and-models). It does not repair zazzles. You freeze and reconcile its first Code Scan
report by the [pilot guide's evidence rules](references/zazzles.md#which-text-owns-what). Check the results against the
evidence, not against the agent's report. After a Code Scan run a separate evaluator looks for [missed and false
findings](references/run.md#code-scan-gaps).

When an agent has ended, do the [skill check](references/run.md#skill-check): what did it do from the skill alone? Do not
remind an agent of a step while it works. Then an independent agent [reviews the application's pull
requests](references/run.md#run-brief).

### 3. Combine

Write one numbered list over all applications in the [recommendation format](references/run.md#recommendation-entry). Merge
gaps with the same cause and name every application that met it. A repair in a sample application is evidence, never the
product: each recommendation must hold for any application. Put it
[where the cause can be fixed for good](references/zazzles.md#where-a-fix-belongs): Audit, Code Scan, the `remediate` tool,
the installed skill, the installed standards or the report. Prefer one simple rule for any application to several
special cases.

### 4. Order

Group by topic. First what gives a wrong or unsafe result or blocks others, then what more applications met. Write the
[decision table](references/discussion.md#decision-table) with every number, all `open`. Show the owner the topics in a few
lines, not the whole list; when you start here, do it in the scope message.

### 5. Discuss, one at a time

Read [how to discuss a recommendation](references/discussion.md) before the first one. For each:

1. Read its evidence again. Check in current `stage` and in the open pull requests that the problem is still there.
2. Present one recommendation: the problem with an example, the change, how sure you are, your advice, what it depends on.
3. Ask one question and wait. A question or a remark from the owner is not a decision.
4. Record the decision and the agreed wording at once.
5. Hand it to a builder at once if it is accepted, then present the next one.

### 6. Build while the discussion goes on

- **Accepted means built in this session**, not noted for later. Do not wait for related items that are still open; they
  become the next layer.
- Include the workflow designation in every builder brief and opening draft as [how to build](references/build.md) specifies.
  Verify that it is visible on GitHub before the first pass. Related items share a pull request, and dependent items are
  stacked. Tell the owner the grouping.
- Each independent stack has one [worktree](../../../.zazz/docs/worktree-setup.md) that you create from current `stage` within
  the agreed scope. It belongs to the stack, not to an agent. One writer at a time works on a set of files.
- A large tool change (a new data source, a new kind of analysis, or more than one pull request) gets its own agent and an
  independent review of its design before any code.
- An item that is too large for now becomes a [GitHub issue](references/build.md#issue-for-a-large-item) if the owner agrees.

### 7. Review and fix

The builder leads [pr-review-fix-loop](../pr-review-fix-loop/SKILL.md) for each draft. Finish the passes before
stacking the next PR. Pause at Ready for phase 8. You create issues for extensions and take
rejected findings or open findings at the pass limit to the owner.

### 8. Finish

Read each diff, posted review and check yourself. Compare with `decisions.md`. Return mismatches to the builder for
correction and review. Once they match, post phase 8 evidence on that PR. Name the checked base and head branches
and commit IDs and confirm the comparison with the agreed decisions. Repeat this check if either pin moves.
Have its loop lead resume [Ready](../pr-review-fix-loop/SKILL.md#ready) and report the confirmed state.
Respect any owner hold. Never change draft status outside that loop.
Give the owner the [final report with the merge order](references/report.md).

### 9. Run again

The next run is a new session on the same clean applications, with every accepted recommendation in `stage`. Read
[the next run](references/next-run.md).

- With the final report, write the [hand-over](references/next-run.md#hand-over-to-the-new-session), enough to start from alone.
- After the owner has merged and says go, check that each accepted item is in the new zazzles commit. Then start at phase 1
  from exactly the recorded start commits, where the agents cannot see the earlier run.
- When the run has ended, compare the gaps, not the number of advisories:
  [gone, still there, new](references/next-run.md#compare-the-gaps).
