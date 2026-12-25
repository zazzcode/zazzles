# Final report

Read this in phase 8. The examples are invented. Save it as `final-report.md` and send it to the owner.

Start with the verified review status. Give the merge order after human approval, then list open decisions.
Link each PR.

```markdown
**<N> pull requests are ready for human review. <M> remain drafts.**

## Merge in this order after human approval
| Step | Pull request | What it does | Base | Additional prerequisites |
|---|---|---|---|---|
| 1 | <link> | Tests are counted before an upgrade | `stage` | none |
| 2 | <link> | Compare behavior after a major upgrade | step 1 | check that its base now reads `stage` |
| any time | <link> | Clearer text in the audit report | `stage` | none |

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

List held drafts under "Not ready" with the reason. After the owner lifts a hold, resume `pr-review-fix-loop`.

Before you send it:

- read each pull request's state on GitHub: base, draft flag, checks, conflicts;
- check that the lowest pull request of each stack still merges with `stage`, and test-merge independent stacks that touch
  the same files;
- count from the decision table: every number is merged, ready, in an issue, deferred, rejected or named as not built.

In a stack, merge from the bottom up. The [PR process](../../../../.zazz/standards/pr-process.md#draft-first-human-merge)
says what happens to the upper pull request when its parent is merged. Never merge for the owner. Say in one line that a new
run can start after the merges, give the path of the [hand-over](next-run.md#hand-over-to-the-new-session), and wait.
