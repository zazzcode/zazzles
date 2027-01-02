# Pull requests

[How the remediation agent works](../README.md) · [Shared rules](README.md)

## Keep each pull request small

**What the agent does.** It plans the drafts before it writes code. Each draft has one topic, installs
and passes its checks alone. A draft builds on another one only when it needs that change, or when
the plan of the dependency repair puts it there. Independent changes stand side by side. Each draft
opens as soon as its part is done, in your project's own repository and nowhere else.

**Why.** A small change can be reviewed carefully and undone alone.

**Example.** A runtime upgrade is one draft. A package that needs the new runtime is a second draft on
top of it. A fix in another part of the project is a separate draft.

**In the pull request.** You see which draft it builds on, the planned size and the real size. A draft
that had to be larger gives the reason. When drafts build on each other, merge the lowest one first.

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
A large option can be several drafts, one on top of the other. Their titles say `OPTION A, 2 of 3`. Merge one
option with all its drafts, from the bottom, and leave the other.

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

**What the agent does.** Every pull request goes through a loop of review and fixes:

1. A fresh, independent agent reviews the exact change and its evidence. Reviewers report
   problems and never make fixes on that pull request, even in a later round.
2. The author or a new agent fixes any problems and reruns the affected checks.
3. A fresh agent reviews the fixes and the whole change. This agent must be independent of
   everyone who wrote, fixed or reviewed an earlier version.
4. When the final version passes review, the pull request waits for your approval.

If problems remain after four rounds, the agent stops work on that pull request and lists them.

**Why.** The author can miss a mistake. Keeping review separate also lets the author check
the finding and choose a different solution.

**Example.** The reviewer reports a route without a test. The author adds the test and reruns
the checks. A new reviewer checks the test and the rest of the change.

**In the pull request.** A new pull request can still be waiting for its review. Open checks and problems are
listed. If no other agent could review it, the draft says so. The review reports are kept with the agent's private records of the run, so ask for them if you want
to read them.

**Can you change it?** You can add your own reviewers and rules. The agent does not drop its own review.

[Instructions for the agent](../../../agent/assets/remediate/references/stack.md#publish-and-maintain)

## Call in a stronger model when the work is stuck

**What the agent does.** When a check fails again after two different attempts, a review keeps finding problems or a
design question stays open, the agent may ask a stronger model of the same vendor. That model works with the same
permissions and limits.

**Why.** A fresh and stronger look often costs less than more attempts of the same kind.

**Example.** Two different changes did not make a test pass. The stronger model gets the facts and both attempts, and
finds that the cause is in another file.

**In the pull request.** The draft says when a stronger model was used and why. If it did not help, the finding is
listed as not fixed.

**Can you change it?** Your project's instructions can say which models may be used.

[Instructions for the agent](../../../agent/assets/remediate/references/recovery.md#call-in-a-stronger-model)

## Keep secrets out

**What the agent does.** It keeps passwords, keys and real user data out of drafts, reports and tests. It
tests with invented data. Raw logs and recorded requests stay in its private records of the run.

**Why.** Many people can read a pull request, and its text stays in the history.

**Example.** A test for a login log uses an invented name and password. It checks that neither appears in
the log.

**In the pull request.** You see the cause and the result, but no secrets and no raw logs. The tests in the
draft use invented data.

**Can you change it?** No. The [list of sensitive fields](../README.md#what-you-can-change) is about the logs
of your application, not about the drafts.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md#pr-body)

## Leave every decision to merge to you

**What the agent does.** It opens draft pull requests only, and only if it is allowed to publish. It never
marks a draft ready, turns on automatic merging, merges or closes a pull request.

**Why.** You are responsible for your application, so the last decision is yours.

**Example.** All checks are green and the review passed. The draft still waits for you.

**In the pull request.** The status stays "Draft" until the owner changes it.

**Can you change it?** You can be stricter, for example with a rule that you approve the plan before the
agent writes code. No setting lets the agent merge.

[From a fix to the owner's approval](../../agent/running-a-remediation.md#from-a-fix-to-the-owners-approval) ·
[Instructions for the agent](../../../agent/assets/remediate/references/stack.md#publish-and-maintain)

## Say what is fixed, what is not and why

**What the agent does.** Every draft starts with two tables: "Fixed" and "Not fixed, and why". Something that is
undecided, was not checked or waits for your approval counts as not fixed. Questions and required follow-ups
stand below, in full. The agent never waits for an answer. When something is missing, it holds only the work
that depends on it and goes on with the rest.

**Why.** Most runs have nobody watching, and the pull request is what you read. A fact that stands only in a
private report gets lost. One open question should not stop the whole run.

**Example.** One package cannot be upgraded without your decision. The other upgrades are finished, and
the draft lists the open one under "Not fixed, and why", with what it needs from you.

**In the pull request.** Each draft covers its own part. The last draft covers the whole run and links the
others. A run without any draft opens an issue with the same tables, if it is allowed to. That is also what
happens when the server refuses the branches. The agent never goes around such a refusal.

**Can you change it?** You can answer the open question or give the missing permission. The overview itself
cannot be switched off. If your pull requests are public, your preferences can limit what it says about open
weaknesses in your own code to their number and kind.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md#start-with-the-overview)

## Check the whole run before the last message

**What the agent does.** Before its final message, it checks five things. Each pull request has a passed
review of its latest version, or says "Not reviewed by another agent", or "No passed review" with what is still open after the last round. Each review is saved word for word.
A final audit of the last version is saved. With several drafts, one commit that holds every reviewed dependency draft
is checked too. No published branch was rewritten or force-pushed. The last pull request shows the final
state of the whole run. The agent does what is missing without asking, within its other limits.

**Why.** A run can be long and can continue in a new session. A step near the end is then easily lost.

**Example.** The agent changes a draft after its review. The check finds that the latest version has no
review, and the agent asks for one.

**In the pull request.** If the agent cannot do one of the five things, the draft says so under "Not fixed,
and why". An example is a review that still finds problems after the last round. The list and the
proof for each point, such as the reviewed commit, are in the agent's private records of the run.

**Can you change it?** You can ask for more checks in your project's instructions.

[Instructions for the agent](../../../agent/assets/remediate/SKILL.md#before-your-final-message)
