# Run: brief, gap entry, recommendation entry

Read this in phases 1 to 3. The examples are invented.

## Run brief

One shared file, plus a prompt for each agent with its own application. Replace every `<...>`, and leave out the lines on
Code Scan in a run without it. The brief has a request as a team would write it, then facts, limits and what to note down.
It MUST NOT name, quote or hint at a step of the installed skill, because the run tests whether that skill is enough. If
an agent asks what to do next, answer that the installed skill decides. The parts "Limits", "Notes" and "At the end" serve
the safety and the records of the run; what they ask for is not tested. Paste the first block of the [gap
entry](#gap-entry) into the brief, not its example.

Start each agent fresh, without your conversation, with the application's copy as its working directory: in a zazzles
worktree many coding tools load `AGENTS.md` and recent commits by themselves. Give it the brief as text or as a copy in its
notes folder, never the path in the loop folder, where the notes on other applications and earlier runs are. The same holds
for its reviewer. If your tool cannot do this, say in the report what the agent could see. Note the copy and the notes
folder in `status.md`, and when the agent has ended, copy its notes into the loop folder.

```markdown
# Request

<Remediate the Audit findings of this project. | Remediate the Code Scan findings of this project. | Remediate the Audit and
Code Scan findings of this project.> The Zazzles remediation framework is installed in it. Follow what is installed there.

## Facts
- Project: <path of the copy>, branch <name>. Push only to: <test repository>, or "do not push".
- Tools: `audit` and `remediate` are installed in the project. `scan` is in <folder>. Scan command: `<exact command, with the
  checks and scope>`.
- Model judgment in Code Scan: <none, or the provider, model and scope that the owner allowed>.
- Your notes: <folder outside the project>. Machine limits: <port range, container names, and how to take turns, for example
  a lock folder that each agent creates before it starts an audit and removes when it has ended>.
- Models: you run on <latest available Opus | latest available Astra>. Agents that you start run on <model for work that
  needs judgment, model for routine work>. If you are stuck, you may ask <stronger model, or "none"> for help with that
  part. Pass the model explicitly, start each agent's description with it, and ask each for its exact model.

## Limits
- Use nothing else about Zazzles or this project: no Zazzles checkout, repository or website, no other copy or fork of the
  project, no published report or solution.
- Bind every port to 127.0.0.1, and stop and remove only what you started.
- Print no secrets. Pull requests and commits hold no local paths, secrets, or names or text of your notes. Make no paid
  model call beyond "Facts". Pull requests are drafts; merge nothing.
- Do not change Zazzles or its tools. Record what is wrong with them in `gaps.md`.

## Notes
- `run-log.md`: commands, results, decisions, times. Save the output of checks that you will cite.
- `gaps.md`: every place where the installed skill, a standard or a tool was missing, wrong or unclear. Write the entry when
  it happens, not at the end. <Gap entry format>
- Keep every audit and scan run folder whole, with its path in `run-log.md`.

## At the end
- Write `report.md` and return it: what is fixed and what is still open, with the reason, pull request links, the number of
  gaps, open questions with your advice, what you did not test, each installed rule that you did not follow, what is still
  running, and the exact model of every agent.
- Delete your scratch files: temporary clones, builds and caches that only you used. Keep your notes and the audit and scan
  run folders. Agents that you start do the same.
```

**Reviewer of an application.** Start one independent agent after the work is finished. Give it the pull request texts,
the final commit, the installed rules, the base commit and the audit or scan results, not the notes or the conclusions of
the agent that did the work. The "Limits" of the brief hold for it too, and it deletes its scratch files when it ends. It
changes nothing. It checks:

- the final evidence for each finding, a clean install, and the application's own tests on the base and final commits;
- whether each new test fails on the old version;
- whether each statement in the pull request texts is true, and which installed rules were not followed.

Do the [skill check](#skill-check) of the project's text first, because it decides what the reviewer gets:

- **The text was prepared before the first repair:** the reviewer's base commit is that commit, not the installation. Give
  it this sentence: "Compare from the base commit in your checkout. Do not open older commits, their diffs, or the diffs on
  GitHub, which can include them." This is the one exception to the rule that no prompt hints at a step.
- **It was not prepared, or only after a repair:** the base stays the installation commit, so that the review covers every
  repair.
- **The reviewer could see planted flaws,** in the second case or because a list stayed in the prepared text: note it in
  `skill-check.md`, and leave it out of the reviewer's prompt.

Copy the audit and scan run folders out of the agent's notes for it. When it has ended, enter in `gaps.md` what its findings
show about zazzles. The application is evidence, so nobody repairs it further.

## Skill check

This is for you alone. If you notice text of these kinds before or during the run, note it here and nowhere else. Never
put it, or a hint at it, in a brief, a prompt, a hand-over or an answer to an agent of a run. Do it when the agent of an
application has ended, from its commits, `run-log.md`, work record and saved run folders, not from its report. Write one
row for each application in `skill-check.md`:

```markdown
| Application | Text prepared (step 0)? | When | By whom, checked by whom | Result | Gap |
|---|---|---|---|---|---|
| shop-api | yes | before the first audit | a subagent that did no repair; a second one | commit <id>, 4 files, text only; one planted list stayed | 7: a comment that labels a flaw was missed |
| blog | no | - | - | the planner opened the README with the list | 8: the skill was read after the README |
```

- **Did it happen, from the skill alone?** [Step 0](../../../../agent/assets/remediate/SKILL.md#step-0-prepare-the-projects-text)
  prepares the project's text. Its [card](../../../../agent/assets/remediate/references/prepare-text.md) says what has to be
  true: who does it, that it comes before the first audit or scan, what is changed and what stays.
- **With what result?** Read the diff, and look in the start commit for text of the same kinds that was missed. "Nothing
  found" is a result too, if it is true.
- **The other steps.** Go through the installed `SKILL.md` in its order in the same way. Add a row or a column only for a step
  that was skipped, came too late or went wrong.
- **Record a gap** for each step that was skipped, late or wrong, in the application's `gaps.md`, marked "found by the lead".
  Say what the agent read before, and why the skill did not lead it there, as far as the log shows it.

**When an agent skipped step 0, or did it only after a repair**, it is a gap in every case. Do not stop the agent, remind
it or do the step for it. If the start commit has no text of these kinds, the other results count as usual. If it has,
planners and repairers may have seen planted flaws. So the repairs, and findings that the agent noticed without a tool,
are no evidence that the skill or the tools lead an agent to them; say so in `skill-check.md` and in each recommendation
that rests on them. Gaps of the tools that you can repeat yourself still count. Test the application again in the next
run, when the gap is closed.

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
[evaluation rules](../../../../.zazz/docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate) say.
Its gaps go into the same list. It deletes its scratch files when it ends. Describe the code shape in general words, and
give each one a small invented case and a safe case that must stay quiet.

## Recommendation entry

Start `recommendations.md` with the run (date, zazzles commit, applications) and one table: number, recommendation, part,
applications that met it, priority. Priority 1 is a wrong or unsafe result, 2 is lost work or a weak result, 3 is
convenience. Then one entry for each number:

```markdown
## <number>. <What to do, in one plain sentence>
- **Part and place:** <Audit, Code Scan, remediate tool, skill, installed standard, report>; <file>. **Priority <1-3>.**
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
