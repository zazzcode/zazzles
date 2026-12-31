# Build the accepted recommendations

Read this in phase 6. The examples are invented.

## Group and stack

- One pull request holds items that change the same rules or the same code, and can be reviewed as one change.
- Stack a pull request only when it needs the one below it or edits the same files. Everything else starts from `stage`.
- Keep a list in `status.md`: pull request, items, base, worktree, builder with model, state. It becomes the merge order.
- An item with a tool part and a text part becomes two pull requests with different builders. The text that relies on the
  tool stands on it.
- Each contract names its layer and base, which is the assignment that the [gh-stack](../../gh-stack/SKILL.md) skill asks
  for. Plan sizes with [PR slices](../../../../.zazz/standards/pr-slices.md).
- When an accepted item belongs to a pull request whose review is finished, put it in the next layer. If its review has not
  started, send it to that builder.

Tell the owner when you start agents:

| Agent | Role | Model |
|---|---|---|
| `[opus] tests-first rules builder` | Builds and fixes the skill text of recommendations 4 and 5 | opus |

## Builder brief

`builder-brief.md` is one shared file without the section "Your task". Each builder gets that section as its own prompt,
with the agreed text copied from the record.

```markdown
# Brief: build accepted recommendations

You build, have the change reviewed, and fix it. The lead checks the result. The owner merges.

## Your task (separate for each builder)
- Items: <numbers>. Build exactly the "Agreed text or behavior" in <decisions file>, records <numbers>. The decisions win
  over <recommendations file>, which has the evidence.
- Worktree: <path>. Branch: <name>. Base: <`stage` or parent branch>. You are its only writer.
- Files you may change: <paths>. Other builders own: <paths>.
- Outcome: <what is true afterwards>. Not part of this: <limits>.

## Read
`AGENTS.md`, the standards that match your files in `.zazz/standards/index.yaml`, `.zazz/standards/pr-process.md`,
`.zazz/standards/pr-slices.md`, and the checks in `docs/contributing.md`.

## Rules
- Check path, branch and Git identity before each commit. Commit only your own files. Do not stash, reset, rebase a pushed
  branch, force-push or merge a pull request. Never push to `stage` or `main`.
- Write a short contract in `.zazz/specifications/` with a row in its index. Other builders add rows there too: change
  only yours, and resolve a conflict by keeping both. Write a test that fails without the change. For skill text, test
  that the installed copy has the rule, and name in the contract the case that shows in the next run whether agents follow
  it.
- A change of behavior also updates its rule for users, in `docs/audit/` for Audit or in `docs/remediation/` for the
  remediation agent, in the same pull request.
- For Code Scan, read the scan rows of the task table in `AGENTS.md` first. Test the general code shape with invented
  code, a safe case that must stay quiet, and a case that stays unresolved. Name no sample application in the product.
- Public text has no local paths, secrets, private evidence, names of private notes or recommendation numbers. Describe
  the problem and the change so that a reader without the notes understands them.
- Make no paid model calls. A judged scan is one, and needs a line in your task that allows it.
- If a decision is missing, two decisions conflict, or the agreed text is wrong, stop that part, go on with the rest, and
  report it. Do not decide for the owner.
- Open the draft with this line in its first description: "Workflow: zazzles-improvement-loop. Phase 8 coordinator check required."
  Keep this designation through every edit, even after verification. Include any owner hold without private details.
- Take it through review and fixes with the skill `pr-review-fix-loop`. Reviewers
  are independent and get the change, the contract and the decisions, not your conclusions. They run on <model>. The rule on
  public text holds for their comments too: say so to them.
- The coordinator acts as the author’s lead. Send extension issue text and
  any unresolved challenge to the coordinator,
  who brings owner-level decisions to the owner. A pending owner challenge holds Ready.
  At the review limit with any open blocker, report the outcomes and recommendation and
  wait in draft for the owner before any fix, further review or promotion; a clean fourth
  pass still proceeds to phase 8 and Ready.
- Finish the review of one pull request before you stack the next on it. Pause in draft until the lead's
  phase 8 check. Then resume the Ready step of `pr-review-fix-loop` for that PR.
- When you end, delete your scratch files: temporary builds, clones and caches that only you used. Reviewers do the same.
- Pass an explicit model to every agent you start, and begin its description with that model.

## Return
Pull request links. What changed. Review passes with counts for each size. Rejected findings. Checks and results. What is
not tested. Every difference from the agreed text. Decisions that are missing. The model of every agent.
```

When a decision changes while its builder works, send the new record at once and say which earlier text it replaces.

## Large tool change

Give it its own builder and stack. The first step is a contract with the behavior, the data it needs, the limits and the
tests. An independent agent reviews that design before any code is written. If it turns out larger than agreed, the builder
stops and reports, and the owner chooses between a smaller part, more pull requests or an issue.

## Issue for a large item

The lead creates it when the owner agrees. An issue for an extension from a review needs no question: the
[PR process](../../../../.zazz/standards/pr-process.md#review-passes-run-in-series) requires it before the pull request is
ready. Both get the type Feature, set through the API, and the labels `enhancement` and the area: `code scan`,
`dependency audit` or `remediation framework`. Write it for someone who has not seen this loop:

```markdown
Title: <what the tool should do>
## Problem       <what a user or agent sees today, with an example that anyone can reproduce>
## Wanted        <the result, and where it appears: report, data file, command>
## Example       <input and expected output>
## Acceptance    <checks that can pass or fail>
## Until then    <what an agent does in the meantime>
## Not included  <limits>
```
