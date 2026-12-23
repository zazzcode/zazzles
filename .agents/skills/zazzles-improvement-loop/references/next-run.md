# The next run

Read this in phase 1 for the test bench record, and in phase 9 for the rest. The examples are invented.

The next run shows whether the accepted recommendations work. So everything stays the same except zazzles: the same
applications, the same clean start commits, agents that know nothing of the earlier run.

## Test bench record

`test-bench.md`, written before step 0 of the first run. A later loop copies the application table unchanged and fills in
the first paragraph anew:

```markdown
Zazzles commit of this run: <full commit>. Tools built from it: <checksums>. Started from: <Audit | Code Scan | both>.
Code Scan: <checks, scope, provider and model, or "no model">. Agent model: <exact model>. Advisory data read on: <date>.

| Application | Original source | Clean start commit | Tree | Runtime and package manager | Pushed to |
|---|---|---|---|---|---|
| shop-api | <repository> | <full commit> | <full tree> | Node.js 20, npm 10 | <repository, or "local only"> |
```

The clean start commit is the application before anything of ours: no text preparation, no installed framework, no repair. If
the copy got a history of its own, record the commit of the original as well, and check that both have the same tree.

## Start from exactly there

1. Check in the merged code of `stage`, item by item, that each accepted recommendation is there. A run without an accepted
   item cannot show whether that item works, so tell the owner what is missing and ask: finish it first, or run without it?
   To finish it, take it through phases 7 and 8 with a new builder if the earlier one is gone.
2. Record the new zazzles commit and build the tools from it.
3. Make a new copy of each application at the clean start commit, and compare commit and tree with the record. Do not reuse,
   reset or clean the copy of the earlier run.
4. Do step 0 and the installation again with the new zazzles commit. They are part of what is tested.

If a start commit can no longer be fetched, or an application cannot start from it, tell the owner and leave that
application out of the comparison.

## Keep the earlier run out of sight

- **Copy:** it has no branches, tags or remote of the earlier run. Fetch only the start commit.
- **Pull requests:** push to a repository without the earlier branches and pull requests, or work locally. Creating a
  repository needs the owner's word. The "Pushed to" repository of the earlier run holds its pull requests, so it does not
  qualify.
- **Notes:** the agents get a new folder and no path to the earlier one. Their brief says nothing about earlier gaps, about
  what was changed since, or that anything will be compared. The reviewers get the same limits.
- **Zazzles:** its repository shows what was changed and holds expected findings. The agents get the built tools and what is
  installed in the application, not a checkout.
- **You** may read the hand-over, the test bench record and the decisions. Open the earlier gap files only after the last
  agent has ended.
- An agent that saw the earlier run is replaced, and its application starts again. Say so in the report.

## Hand-over to the new session

Write `handover.md` with the final report, and update it when the owner has merged. The new session has none of this
conversation: every line must make sense to someone who reads only this file and this skill. Follow the
[handoff](../../handoff/SKILL.md) rules for safety and privacy, but with this name and content:

```markdown
# Hand-over: next run of the zazzles improvement loop

Start: open the skill `zazzles-improvement-loop`, phase 9. The owner <has said go on <date> | still has to say go>.

- **State:** merged <pull requests>; open <pull requests, what is missing>.
- **Accepted recommendations:** for each one the agreed behavior in one line, its pull request, and where to see it in `stage`.
- **Not in this run:** deferred, rejected and issues, one line each.
- **Decisions:** <path of decisions.md>. **Test bench:** <path of test-bench.md>. Applications that change, and why.
- **Agreed scope:** what the owner confirmed: pushes, models, paid calls, marking ready. What must be asked again: <...>.
- **New push targets:** <a repository without the earlier pull requests for each application, or "local only", or "to be agreed">.
- **Machine:** limits that the first run met, such as one audit at a time, ports, disk space. Leftovers to avoid: <...>.
- **Owner's working rules:** corrections from the last loop that this skill does not have yet.
- **Only after the run has ended:** the earlier gaps and results, <path>.
```

A working rule that the owner had to give twice belongs in this skill: propose it as a recommendation. The notes are
git-ignored and exist only in their worktree, so give the owner the full path, and copy the folder before that worktree is
removed.

## Compare the gaps

Start only when all agents of the new run have ended. Name both zazzles commits and everything else that differed, such as
models or dates. Save it as `comparison.md`.

```markdown
| Gap | First run | Second run | Result | Why |
|---|---|---|---|---|
| A test command that ran no tests counted as passed | 1 of 5 | 0 of 5 | gone | shop-api still has the case; the agent followed the new rule |
| A query in a shared helper was reported for one caller only | 2 of 5 | 1 of 5 | still there | solved for one language |
| The report gives two different totals | not seen | 1 of 5 | new | came with the new report text |
| A package index that timed out | 1 of 5 | not met | not tested | no timeout this time |
```

- **Gone** needs the same situation, handled correctly. If it did not come up, write "not tested".
- **Still there** although its recommendation was built: the change did not work or was not followed. Say which.
- **New** can come from our own change. Check that first.
- Do not compare the number of advisories: new ones are published every day. A different number is no gain or loss of zazzles.
- For Code Scan compare each caller and finding, with the same checks, scope and model settings. A finding that is no longer
  reported is not a repair and not a gap that is gone; look at the code.

Gaps that are still there and new ones go into a new list, and the loop goes on at phase 3.
