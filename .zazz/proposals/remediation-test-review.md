# Reviewing test changes during unattended remediation

**Under consideration · 2026-12-27** · For a separate framework session. This proposal changes no
installed instruction, test selection, approval or automation. It needs an owner decision before
implementation.

## The decision

A training application may have a passing test that requires the very flaw being repaired.
Suppose a test shows that one customer can read another customer's invoice. Keep that demonstration
on the original version. Add a check that the second customer is refused and a control that the
invoice owner can still read it. Losing access for both customers would be a broken repair.

How far should an unattended agent go while approval for a test change is pending? I recommend
preparing the separate review unit early, continuing independent repairs, and holding only the work
that needs the decision. If a team wants every dependent repair completed in one run, it needs an
explicit, bounded decision before that run or a way to resume after approval. Silence grants nothing.

## What needs its own draft

| Situation | Proposed treatment |
| --- | --- |
| Missing coverage | Add a regression and a working control. Keep existing expectations. Follow the existing tests-first stack for shared setup. |
| Setup failure or failing ordinary test | Record the failure on the original revision and investigate it. Preserve the assertion, inputs and test selection. |
| Expectation appears wrong | Open a separate proposal draft. Show the current and proposed behavior, evidence, risk and affected callers. Obtain owner approval before editing. |
| Intentional demonstration | Run the existing case on the original. Propose a separate baseline-only run for named cases. Changing selection requires approval even with zero test file edits. |
| New test written during this repair | Refine it while developing, then replay the same final test on both revisions. Explain any change after review and renew that review. |

A test is not an intentional demonstration just because it fails after a fix. Require evidence of
its purpose. Preserve the original exercise and its data. A skipped test cannot prove either result.
An approved baseline-only case must actually run against the pinned original, with its own reported
count. Run the replacement on the original and repaired revisions. Show the intended assertion failure
before and successful rejection after, plus passing ordinary behavior. Any unexplained drop in coverage,
unavailable original, missing proof or unapproved selection keeps the affected repair open.

## The owner sees the decision first

Open a draft for the test decision, separate from implementation. A short proposal can be its first
commit where the target permits one. Use the target's review system, with no dependency on GitHub
Issues. If a target cannot take a draft, record a separate review request through its permitted
channel and keep the affected edit pending. Keep sensitive case details and raw logs private.

| First line of the PR description | What appears directly under it |
| --- | --- |
| **🚨 Test change requested — owner approval required** | Test IDs, current and proposed expectations or selection, reason, before evidence, risk, replacement checks and decision needed. |
| **🚨 Existing tests changed — additional review required** | Affected cases and selection, approval link and scope, before and after counts and results, dependent repair links. |

An additions-only draft should say which coverage it adds. A reviewer compares the diff, fixtures,
snapshots, runner settings and CI filters against the parent and original baseline. A missing or
misleading warning blocks review. The repair links back to the test decision. A warning never
authorizes the change. If the requested scope changes, the earlier authorization is insufficient.

## Plan the stack and the unattended run

1. Keep [Step 0](../../agent/assets/remediate/references/prepare-text.md) about text. Preserve test
   behavior, expected results and selection. Keep lists of planted flaws out of the remediation context.
2. After Step 0, establish the original run. Use the existing [working tests](../../agent/assets/remediate/references/tests.md)
   plan. Record test IDs, version, counts and evidence. Distinguish a broken runner from a changed expectation.
3. Put the decision draft early in the remediation plan, after required setup and before the affected repair.
   Record its parent, head, scope, evidence, review verdict, owner decision and which units depend on it.
   Independent work can build on the last verified parent. A proposal alone contributes no changed tests.
4. Review the **request** on its merits. Reviewers must not ask the agent to implement the pending
   test edit just to complete review. An owner can approve the specific request without merging it.
   On approval, carry only authorized test work in that draft. Renew review and CI on the changed head.
   Keep implementation in its own draft. Preserve a passing merge path. Where the expectation only
   passes with the repair, verify the pair together and plan integration before either change lands.
5. Continue independent work without an interactive prompt. Where safe, prepare dependent source edits
   and new checks against the unchanged parent. Keep those units in draft if their proof is incomplete.
   Exclude unapproved test changes from integration. Record each outstanding decision and next action.
6. On resume, verify the live approval, scope, base and head. A rejection leaves the original suite
   intact. Reassess affected drafts, rerun checks, renew independent review and update the plan.
   Report which cases ran on each revision. Never count a pending unit as fixed.

For example, the plan could contain the following entries.

| Unit | Parent | Evidence and decision | Next action |
| --- | --- | --- | --- |
| Working tests | Step 0 | Original cases executed | Use this parent for independent work |
| Invoice test request | Working tests | Demonstration reproduced, request reviewed, owner decision pending | Leave tests and selection intact |
| Invoice repair | Working tests until decision | New denial and owner controls run, original demonstration now fails | Hold closure, then recheck on the approved test parent |
| Independent repair | Working tests | Unrelated checks and review passed | Follow normal delivery policy |

## What Ready would mean

The [installed skill](../../agent/assets/remediate/SKILL.md) reserves Ready for the owner.
[Branch management](../../agent/assets/remediate/references/stack.md#publish-and-maintain) checks
that the host still reports a draft. An internal review can finish while a PR remains a draft.
The Zazzles repository's own review loop cannot grant a target agent new authority.

- **Keep today's authority.** Report “review complete, awaiting owner” in the plan. The owner changes
  the host status. Run other work without waiting in chat.
- **Consider delegated Ready for the request only.** Permit the orchestrator to mark a proposal
  Ready after independent review, required checks and host verification. This needs an explicit policy
  change and compatible host readback, restart, signed evidence and review rules. A Ready request
  still awaits owner approval. Review new commits again before delivery. Never auto-merge.

The next session should decide who can mark each kind of PR Ready, how a target records approval
against an exact proposal revision, and how to handle a host that dismisses approvals after a push.

## Proposed wording for the next session

These two candidate rules are for review in a future framework session. The current installer
does not ship them.

> Keep existing tests, fixtures and expected results unchanged. If an expectation appears wrong, open a separate draft PR explaining the current behavior, proposed expectation, evidence and risk. Obtain explicit owner approval before editing the test. Keep implementation changes out of that PR. Link the decision from the repair PR.

> Step 0 never changes which tests run. If a test requires an intentional flaw, run it unchanged on the original version. Before moving it to a baseline-only run, obtain owner approval in a separate draft PR listing the test IDs, evidence, reason, risk and replacement coverage. Keep the original tests intact. Run the new checks on both versions and report baseline-only results separately. Hold the repair if proof or approval is missing.

## Where to implement and verify later

- [Managed agent section](../../agent/install/agents-section.md) for target AGENTS.md and CLAUDE.md,
  [general testing standard](../../agent/install/standards/writing-tests.md) for the rule and
  [installed index](../../agent/install/standards/index.yaml) for routing. Preserve team edits and old
  published hashes when updating starters. Check fresh installs, upgrades and customized copies.
- [Behavior and PR body](../../agent/assets/remediate/references/behavior.md#pr-body) for the first-line
  warning above the overview, [draft review checklist](../../agent/assets/remediate/references/stack.md#draft-pr-review-checklist)
  for verification, and [migration](../../agent/assets/remediate/references/migration.md) for the same
  constraints during refactoring. Resolve the current same-PR instruction in the writing standard
  and the direction to revise obsolete expectations in the behavior card together.
- Verify both installed guide copies, public documentation, plan and host checks with a normal app and
  an intentionally vulnerable app. Include no tracker, no owner response, approval, rejection,
  unapproved filters, stale evidence, moved parents and a resumed run. Demonstrate independent work
  completes and the test exception cannot be applied silently.
