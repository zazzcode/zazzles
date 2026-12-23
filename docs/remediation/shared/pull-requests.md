# Pull requests

[How the remediation agent works](../README.md) · [Shared rules](README.md)

## Keep each pull request small

**What the agent does.** It plans the drafts before it writes code. Each draft has one topic, installs
and passes its checks alone. A draft builds on another one only when it needs that change. Independent
changes stand side by side.

**Why.** A small change can be reviewed carefully and undone alone.

**Example.** A runtime upgrade is the first draft. A package that needs the new runtime is a second
draft on top of it. A fix in another part of the project is a separate draft.

**In the pull request.** You see which draft it builds on, the planned size and the real size. A draft
that had to be larger gives the reason. Merge a stack from the bottom up.

**Can you change it?** Yes. Your project's own rules on size, branches and changes that belong together
come first. The usual limits are in [Plan review units](../../agent/planning-review-units.md).

[Instructions for the agent](../../../agent/assets/remediate/references/stack.md)

## Offer two solutions only when both are good

**What the agent does.** Normally it proposes the best solution in one draft. If two solutions exclude
each other and each has real advantages, it opens one draft for each.

**Why.** A choice helps you only when the difference matters.

**Example.** One draft upgrades a library and changes many places. The other replaces the library.

**In the pull request.** The two drafts link to each other. Each compares the advantages, tests, remaining
findings and how to undo it. The agent recommends one. Merge only one of them.

**Can you change it?** You choose the solution. The agent does not close the other draft.

[Instructions for the agent](../../../agent/assets/remediate/references/stack.md#compare-mutually-exclusive-options)

## Never weaken a check to get a green result

**What the agent does.** When a check fails, it looks for the first step that failed and compares it with
the version before the change. It repairs the cause. It does not skip tests, accept less from a test or
switch off a protection.

**Why.** A green result that was forced hides the problem that the check should find.

**Example.** A check is green but ran no tests. The agent treats this as a problem and not as a pass.

**In the pull request.** You see the cause, the repair, the number of tests and the checks that are still
open.

**Can you change it?** You decide which checks your project runs. No setting lets the agent weaken them.

[Instructions for the agent](../../../agent/assets/remediate/references/ci.md)

## Have every change reviewed

**What the agent does.** Another agent, which did not write the change, reviews the exact draft and its
evidence. The first agent fixes the findings. The final version is reviewed again.

**Why.** The author of a change easily misses its mistakes.

**Example.** The reviewer finds a route without a test. The agent adds the test and runs the checks
again. The reviewer then looks at the new version.

**In the pull request.** Open checks and problems are listed. The review reports are kept with the agent's
private records of the run, so ask for them if you want to read them.

**Can you change it?** You can add your own reviewers and rules. The agent does not drop its own review.

[Instructions for the agent](../../../agent/assets/remediate/references/stack.md#publish-and-maintain)

## Leave every decision to merge to you

**What the agent does.** It opens draft pull requests only, and only if it is allowed to publish. It never
marks a draft ready, turns on automatic merging, merges or closes a pull request.

**Why.** You are responsible for your application, so the last decision is yours.

**Example.** All checks are green and the review passed. The draft still waits for you.

**In the pull request.** The status stays "Draft" until the owner changes it.

**Can you change it?** You can be stricter, for example with a rule that you approve the plan before the
agent writes code. No setting lets the agent merge.

[Work in draft PRs](../../agent/running-a-remediation.md#work-in-draft-prs) ·
[Instructions for the agent](../../../agent/assets/remediate/references/stack.md#publish-and-maintain)

## Say what is still open

**What the agent does.** When something is missing, such as a permission or a decision, it holds only the
work that depends on it. It goes on with the rest and reports what is open.

**Why.** One open question should not stop the whole run. It also must not disappear.

**Example.** One package cannot be upgraded without your decision. The other upgrades are finished, and
the report names the open one.

**In the pull request.** Remaining findings, checks that did not run and risks are listed. Unknown results
stay marked as unknown.

**Can you change it?** You can answer the open question or give the missing permission. The report itself
cannot be switched off.

[Instructions for the agent](../../../agent/assets/remediate/references/recovery.md)
