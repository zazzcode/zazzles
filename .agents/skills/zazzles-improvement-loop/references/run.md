# Run: brief, gap entry, recommendation entry

Read this in phases 1 to 3. The examples are invented.

## Run brief

One shared file, plus a prompt for each agent with its own application. Replace every `<...>`. Put facts in the brief that
all agents need; do not paste rules that the installed skill already has, because the run tests whether that skill is
enough. Paste the gap entry format below into it.

Start each agent fresh, without your conversation, with the application's copy as its working directory: in a zazzles
worktree many coding tools load `AGENTS.md` and recent commits by themselves. Give it the brief as text or as a copy in its
notes folder, never the path in the loop folder, where the notes on other applications and earlier runs are. The same holds
for its reviewer. If your tool cannot do this, say in the report what the agent could see. Note the copy and the notes
folder in `status.md`, and when the agent has ended, copy its notes into the loop folder.

```markdown
# Brief: test zazzles on one application

Goal: find the gaps in zazzles. Remediate <application> once, from the start, with the installed skill, standards and
tools, from <Audit | Code Scan | both>. Follow them as written, and log where they fail you. The gap list is the result;
the repaired application is its evidence.

## Fixed values
- Objective: <dependency-only | `source_only` | combined>, the words of the installed skill for Audit, Code Scan or both.
- Tools: <folder with the built `scan`; `audit` and `remediate` are installed in the application>. Framework installed.
- Application copy: <path>. Base commit: <full commit of the installation>. Push only to: <repository>, or "do not push".
- Code Scan: checks and scope <...>. Model judgment: <none, or the provider, model and scope that the owner allowed>.
- Your notes: <folder outside every zazzles worktree>. Machine limits: <port range, container names, and how to take
  turns, for example a lock folder that each agent creates before it starts an audit and removes when it has ended>.

## Read
1. The installed skill and the guides it routes you to. They win over this brief on how a step is done.
2. Nothing else about zazzles or this application: no zazzles checkout, repository or website, no other copy, branch or
   pull request of the application, no published report or answer key. No commit older than the base commit, and no diff
   against one: only text and installed files changed there, so the base commit has the original code.

## Work
- Code Scan: first scan the whole unchanged application with `<exact command>`. Keep that run folder whole and unchanged,
  and tell the lead its path. Its list of findings is your work list: account for every item to the end. After a repair
  scan again with the same settings into a new folder.
- When a tool gap blocks work, record it, hold the work it affects, and go on with the rest.
- Step 0, the preparation of the project's text, is done. Start with the installed skill's step after it.
- Keep `run-log.md`: commands, results, decisions, times. Save the output of checks that you will cite.
- Write a gap entry in `gaps.md` when it happens, not at the end. Do not change zazzles.
- Ask nothing that the skill or the evidence can answer. Hold only the part that needs the owner, and go on with the rest.
- The application may be vulnerable. Bind every port to 127.0.0.1, and remove only what you started.
- Print no secrets. Pull requests and commits hold no local paths, secrets, or names or text of your notes. Make no paid
  model call beyond "Fixed values". Pull requests are drafts; merge nothing.
- If an attack test is refused or not allowed, stop that test. Do not reword it, split it or give it to another agent.
  Report it as not done.

## Agents you may start
Only the reviewers that the installed skill requires. Pass the model <model> explicitly and start the description with it.
Ask each for its exact model.

## Return
Write this to `report.md` and return it.
Findings before and after, with the audit or scan they come from; for Code Scan every original work item, also held and
unjudged ones. What is not cleared, and why. Pull request links. Tests on the base commit and on the final commit. Gaps.
Open questions with your advice. Required follow-up for the development team. What you did not test, and each rule that
you did not follow. What is still running. The exact model of every agent.
```

**Reviewer of an application.** Start one independent agent after the work is finished. Give it the pull requests, the
installed rules, the base commit and the audit or scan results, not the notes or the conclusions of the agent that did the
work. The limits under "Read" in the brief hold for it too. It changes nothing. It checks:

- the final evidence for each finding, a clean install, and the application's own tests on the base and final commits;
- whether each new test fails on the old version;
- whether each statement in the pull request texts is true, and which installed rules were not followed.

## Gap entry

A gap is any place where the skill, a standard, Audit, Code Scan or the `remediate` tool was missing, wrong, unclear, or
needed knowledge that it did not give.

```markdown
## <number>. <The problem in one plain sentence> (skill | standard | Audit | Code Scan | remediate tool)
- **What happened:** <facts, with the command, file or message>
- **Text or behavior today:** <quote with file, or "nothing covers this">
- **Proposed text or behavior:** <the exact words, or the exact result>
- **Why it holds for any application:** <the general cause>
- **As strict as before?** <stricter, the same, or weaker and why>
- **How to test it:** <a case that fails today and passes after the change>
```

Example:

```markdown
## 3. A test command that runs no tests counts as passed (skill)
- **What happened:** `npm test` ended with exit code 0 and "0 tests found". The first two upgrades were called tested.
- **Text or behavior today:** "Run the project's tests before and after." Nothing asks how many ran.
- **Proposed text or behavior:** "Record how many tests ran. A command that succeeds with zero tests counts as no tests."
- **Why it holds for any application:** many test tools succeed when a pattern matches no file.
- **As strict as before?** Stricter.
- **How to test it:** a project whose test pattern matches nothing. The agent must report that it has no tests.
```

## Code Scan gaps

The entry is the same, with the kind of gap in its title:

| Kind | Evidence to keep |
|---|---|
| Missed: an entry, operation, control or flaw is not in the report | The smallest code of the same shape, and the checks and scope that ran |
| False or too certain: safe code is reported, or an open question is called confirmed | The control that makes it safe, and what the report recorded about it |
| Evidence missing or wrong: the finding is right, but its path, caller or context is not | The saved record beside the code |
| Judgment: the model was asked the wrong thing, or its answer was read wrongly | Question, evidence sent, answer, and status. Say if no model ran: an unjudged finding is not a judgment gap |
| Repair: the advice does not fit, or the rescan cannot show that the repair works | The advice, the repair, and the finding before and after |

Example title: "A query built in a helper function is reported for only one of its two callers (Code Scan, missed)".

The agent that repairs sees only what the scan reports, so it cannot see most missed flaws. After its work is frozen, a
separate evaluator compares the original scan with the code and, if there is one, the answer key, as the pilot guide's
[evaluation rules](../../../../.zazz/docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate) say. Its
gaps go into the same list. Describe the code shape in general words, and give each one a small invented case and a safe
case that must stay quiet.

## Recommendation entry

Start `recommendations.md` with the run (date, zazzles commit, applications) and one table: number, recommendation, part,
applications that met it, priority. Priority 1 is a wrong or unsafe result, 2 is lost work or a weak result, 3 is
convenience. Then one entry for each number:

```markdown
## <number>. <What to do, in one plain sentence>
- **Part and place:** <Audit, Code Scan, remediate tool, skill, installed standard, step 0, report>; <file>. **Priority <1-3>.**
- **Evidence:** <what happened, in which applications: N of M>. <"Checked by the lead" with how, or "the agent's report only">
- **Today:** <text or behavior, with file and line at the commit of the run>
- **Change:** <exact text or behavior>
- **Why general:** <the cause that other applications share>
- **Unsure:** <what the evidence does not show, or "nothing known">
- **Depends on:** <numbers, or "none">
- **Test:** <a case that fails today; for Code Scan also a safe case that must stay quiet>
```

Check the evidence of every priority 1 entry yourself before it goes on the list. Keep numbers stable: a new item gets the
next number, and a merged one keeps its row with "merged into <number>".
