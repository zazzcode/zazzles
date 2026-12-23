# Final report

Read this in phase 8. The examples are invented. Save it as `final-report.md` and send it to the owner.

The first line says whether the owner can merge now. Then the merge order, then what needs a decision. Give links, not
branch names alone.

```markdown
**<N> pull requests are ready to merge. <M> are not finished.**

## Merge in this order
| Step | Pull request | What it does | Base | Before you merge it |
|---|---|---|---|---|
| 1 | <link> | Tests are counted before an upgrade | `stage` | nothing |
| 2 | <link> | Compare behavior after a major upgrade | step 1 | check that its base now reads `stage` |
| any time | <link> | Clearer text in the audit report | `stage` | nothing |

## Not ready
<pull request, what is missing, who does it>

## Needs your decision
<one line each, with your advice>

## Decided but not built
<item, reason, issue link>

## Reviews and checks
| Pull request | Passes, with findings by size | Checks | Not tested |

## Differences from the agreed text
<each one and why, or "none">

## Agents
| Agent | Role | Model |
```

If the agreed scope leaves finished pull requests as drafts, say so in the first line and put "mark it ready" in the last
column.

Before you send it:

- read each pull request's state on GitHub: base, draft flag, checks, conflicts;
- check that the lowest pull request of each stack still merges with `stage`, and test-merge independent stacks that touch
  the same files;
- count from the decision table: every number is merged, ready, in an issue, deferred, rejected or named as not built.

In a stack, merge from the bottom up. The [PR process](../../../../.zazz/standards/pr-process.md#draft-first-human-merge)
says what happens to the upper pull request when its parent is merged. Never merge for the owner. Say in one line that a new
run can start after the merges, give the path of the [hand-over](next-run.md#hand-over-to-the-new-session), and wait.
