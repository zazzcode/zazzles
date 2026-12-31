# The Zazz Methodology

Zazz gives a person and an agent a shared way to answer three questions. What result
do we want? Which part can we work on now? What evidence would let someone else accept it?

[Milestones](#milestones) · [Choose a contract](#the-implementation-contract) · [Flowchart](#from-a-request-to-a-contract) · [Follow an initiative](#from-an-initiative-to-a-work-bundle) · [Deliver and review](#specification-driven-delivery-cycle) · [Find a rule](#section-guide) · [Improve the framework](#learning-from-delivery)

## Milestones

Stakeholders use a **milestone** to answer “What can we expect, and when?”
It can be an internal target date or a release window. The roadmap or tracker links
each commitment to the [implementation contract](#the-implementation-contract)
that defines the outcome and how to check it.

Imagine a team introducing a shared export across its reports. In this illustrative
Gantt chart, bars show the planned work and diamonds mark delivery commitments.

```mermaid
gantt
    title Example delivery plan for March and April 2027
    dateFormat YYYY-MM-DD
    axisFormat %b %d
    section Export initiative
    Agree on the format    :format, 2027-03-01, 2027-03-15
    Update the first report :first, 2027-03-16, 2027-04-05
    Update the second report :second, 2027-03-22, 2027-04-12
    section Independent issue
    Correct the help link :help, 2027-04-05, 2027-04-09
    section Milestones
    Internal demo :milestone, demo, 2027-03-15, 0d
    April release :milestone, release, 2027-04-15, 0d
```

| Milestone | What stakeholders can expect | Contracts scheduled |
| --- | --- | --- |
| Internal demo on 15 March | See an example of the agreed file format | The format specification from the export initiative |
| April release on 15 April | Download the same format from two reports and see a corrected help link | Two report specifications from that initiative and an unrelated issue |

A single issue or specification has at most one target milestone at a time. Work can
remain unscheduled. An initiative can span milestones because its deliverables can
have different targets. If the demo slips, the roadmap shows the new target. The
contract still explains what counts as success, and the history still shows when
the work was first recorded. See [milestone planning](../standards/implementation-planning.md#milestones-and-delivery-dates).

## The implementation contract

An **implementation contract**, usually shortened to **contract**, is the agreement about
the outcome, limits and proof of a change. Begin with the smallest record that lets another
person verify the result. The [contract standard](../standards/spec-hygiene.md#where-the-contract-lives)
defines when each form applies.

Start with a **proposal** when a decision is open, or an **issue** when
the request is concrete. A feature, enhancement or bug can start as an issue.
Use [proposal-builder](../../.agents/skills/proposal-builder/SKILL.md) to
compare approaches with the owner. A successful trial supplies evidence.
The owner decides whether to proceed. Record the reason and link the original
discussion. Approval alone does not authorize implementation or set a date.

### From a request to a contract

```mermaid
flowchart TD
    I["Issue for a feature,<br/>enhancement or defect"] -->|Approach settled| C{"Is an issue sufficient<br/>under project rules?"}
    I -->|Open choice| P
    Q["Open product, architecture<br/>or delivery decision"] --> P["Compare options in a proposal"]
    P --> D["Record the owner's decision<br/>and its rationale"]
    D -->|Proceed| C
    D -->|Defer or decline| H["Record why and stop"]
    C -->|Yes| T["Create or update the issue<br/>as the contract"]
    C -->|No| M{"Do several deliverables<br/>need to work together?"}
    M -->|No| S["Write one standalone specification"]
    M -->|Yes| A["Create or reuse an initiative"]
    A --> L["Write the implementation plan<br/>and shared checks"]
    L --> U["Write a spec for each deliverable"]
    T --> G["Confirm scope and authorization"]
    S --> G
    U --> G
    G -->|Authorized| B["Build, verify and open a draft PR"]
    G -->|Planning only| W["Stop with the agreed contract"]
    B --> R["Independent review and separate response"]
    R -->|All gates met| F["Human review and merge decision"]
```

For an open choice within an issue, link the proposal and return to the
issue once the owner decides. Link the decision and governing contract in
both directions. An accepted proposal can go directly to an initiative and
its plan. Follow the delivery path for each authorized slice and verify the
combined result against the plan. A separate feature document is optional.

For a small issue record the requested outcome, limits, acceptance checks
and required proof. For a defect include the reproduction, observed and
expected results and regression coverage. Apply the project's
[mandatory spec rules](../standards/spec-hygiene.md#where-the-contract-lives)
even if the issue is detailed. At review, follow the
[pass and owner stop rules](../standards/pr-process.md#review-passes-run-in-series).

### Three examples

Imagine three requests about the same export.

| Request | Contract | What a reviewer can check |
| --- | --- | --- |
| Correct the spelling of a column heading | **Issue** | The issue names the old and new headings and a sample export. The heading changes and every data row stays the same. A narrow bug or a small enhancement can end here. |
| Repair quoting for commas, quotes and newlines | **Standalone specification** | One specification lists examples and compatibility decisions. Reading each exported file back yields the original fields. |
| Introduce a shared export across several reports | **Initiative** | An implementation plan connects the format, individual report changes and migration. Each specification proves one deliverable. A shared example verifies that all reports agree. |

These are alternatives. There is no required progression through all three. If a correction
reveals a change to the meaning of a column, the owner and lead revisit the scope before
continuing. The issue can link to the new contract and keep the original discussion intact.

The contract defines the work. The [owner's request](../standards/agent-execution.md#authorization-and-delivery)
identifies which part the agent may carry out. Asking for a plan can end with a plan.

## From an initiative to a work bundle

The **initiative** names the outcome. The **work bundle** is everything gathered to achieve
it. They share a directory. The initiative's `index.md` is the way in, `implementation-plan.md`
explains dependencies and delivery order, and each spec gives an implementer a bounded
assignment. A phase can group slices. One checkout can serve several branches in sequence.
Independent work can use separately assigned checkouts. See the
[layout and worktree choices](../standards/implementation-planning.md#where-to-put-the-work).

For a real example, open [Java dependency support](../specifications/initiatives/java-dependency-audit/index.md).
The first phase, [Audit 37](../specifications/audit/37-java/README.md), covers inventory and
reporting. [Audit 38](../specifications/audit/38-java-remediation/README.md) builds on those
results to recommend changes. The original phase plans remain in their README files.

Follow [37c, saved inventory](../specifications/audit/37-java/37c-saved-inventory.md).
Its plan explains why 37a and 37b come first. The specification describes what to save
and how to check it. The next implementer can see what is available without rereading
the entire initiative.

A work bundle can also include [HTML mockups](../specifications/report-shared-code-middleware/mockups/section-layouts.html),
sample data, diagrams or research. In the [report example](../specifications/report-shared-code-middleware/README.md#how-to-read-this-work-bundle),
a reviewer can compare layouts, then use sample data and the specification to check the
chosen behavior. The mockup illustrates the decision. The acceptance check proves it.

## Specification-Driven Delivery Cycle

| Stage | What a reviewer should be able to see |
| --- | --- |
| Plan a milestone when scheduled | Stakeholders can see which outcomes are targeted for a release or internal date and which remain unscheduled |
| Frame the work | A goal in the [project](../project.md) or [plan](../project/implementation-plan.md), with a [proposal](../proposals/) when the direction is uncertain |
| Establish scope | An explicit request and a tracked [contract](../standards/agent-execution.md#authorization-and-delivery) identifying the outcome, constraints and evidence |
| Plan review | One independently checkable change or a [slice plan](../standards/pr-slices.md#plan-the-slices-before-implementation) with the order and checks for each PR |
| Build and verify | A scoped diff, evidence for each acceptance criterion and a current contract reflecting accepted changes |
| Review | A draft linked to the contract, [independent passes](../standards/pr-process.md#review-passes-run-in-series), separate review and response comments, verified outcomes and a human decision |
| Learn | Updated product, architecture and standards pages, with [learnings](../learnings/README.md) and measurements where relevant |

A roadmap entry alone does not authorize implementation. The
[project plan](../project/implementation-plan.md) gives the current direction.

A reviewer should be able to follow the same example from the request to the evidence.
For the quoting repair, keep a failing input, demonstrate the original problem, then show
the same case and unaffected cases passing. If a reviewer finds an omitted case, decide
whether it falls inside the contract. Fix a missed requirement in the change. For a new
requirement, [record the owner's decision](../standards/spec-hygiene.md#halt-conditions-and-contract-changes)
and revisit the affected checks. Hand off the verified result, open questions and next
prerequisite to the next person or agent.

## Bug fixes

A narrow bug can start with the [issue itself](../standards/bug-fixes.md#define-the-contract).
The same issue shows the [investigation and resolution](../standards/bug-fixes.md#issue-checkpoints).
Use [test protection](../standards/testing.md#protect-existing-tests-during-a-repair) for
an existing expectation and the [test change alert](../standards/pr-process.md#test-change-alert)
for its review. The bug standard distinguishes implementation attempts from review passes.

## Roles

| Role | Responsibility |
| --- | --- |
| Project Owner | Human accountable for project direction and durable context |
| Deliverable Owner | Human accountable for intent, scope, acceptance and review decisions. The Project Owner may fill both roles. |
| Contributor | Human engineer who may also own a deliverable |
| Lead Agent | Coordinates the change, integrates work and evidence, and reports to the owner |
| Contributor Agent | Performs the assigned implementation, testing, investigation or documentation |
| Verifier or QA Agent | Checks the result independently |
| PR reviewer | A fresh independent subagent for Pass 1 and each triggered fresh pass (Pass 1's reviewer may also verify fixes and answer push-back). Reports observable effects and how to check them. Stays read-only for the PR. |
| Fixer | The author or another agent outside the review team. Verifies the claim, chooses a solution or brings contrary evidence to the owner. |

The [execution standard](../standards/agent-execution.md#delegated-agents) covers delegated
work. The [PR standard](../standards/pr-process.md#evidence-and-human-review) covers human
review and sign-off.

## Section Guide

In Zazzles, [AGENTS.md](../../AGENTS.md#start-here) starts a session.
[Orientation](zazzles-agent-orientation.md#documentation-map) locates project documents.
The [standards index](../standards/index.yaml) selects the rules by task and path.
The last column below gives a local procedure or example.

| Decision | Governing standard | Procedure |
| --- | --- | --- |
| What is due, and when? | [Milestone planning](../standards/implementation-planning.md#milestones-and-delivery-dates) | [Project roadmap](../project/implementation-plan.md) |
| Which approach should we choose? | [Design principles](../standards/design-principles.md) | [Proposal builder](../../.agents/skills/proposal-builder/SKILL.md) and [proposal index](../proposals/proposals.imdex.md) |
| How does the current system work? | [Design principles](../standards/design-principles.md) | [Architecture map](../architecture/README.md) |
| Who authorized this work and where can it happen? | [Agent execution](../standards/agent-execution.md#authorization-and-delivery) | [Worktree setup](worktree-setup.md#start-or-resume-in-an-existing-worktree) |
| Is an issue enough? | [Contract selection](../standards/spec-hygiene.md#where-the-contract-lives) | [Issue evidence](../standards/agent-execution.md#evidence-for-bugs-and-simple-tasks) |
| Where do I start an initiative? | [Initiative layout](../standards/implementation-planning.md#where-to-put-the-work) | [Initiative builder](../../.agents/skills/initiative-builder/SKILL.md) and [dated history](../specifications/index.md) |
| How do related specifications fit together? | [Implementation planning](../standards/implementation-planning.md) and [Markdown structure](../standards/markdown-structure.md#document-length) | [Implementation planner](../../.agents/skills/implementation-planner/SKILL.md) and [plan template](../../.agents/skills/implementation-planner/references/plan-template.md) |
| How do I write a standalone or slice specification? | [Spec hygiene](../standards/spec-hygiene.md) | [Spec builder](../../.agents/skills/spec-builder/SKILL.md) |
| How do I carry out an assignment? | [Agent execution](../standards/agent-execution.md) | [Spec-driven workflow](../../.agents/skills/spec-driven/SKILL.md) |
| What happens when feedback changes the contract? | [Scope and authority](../standards/agent-execution.md#authorization-and-delivery) | [Change protocol](../../.agents/skills/spec-driven/SKILL.md#change-protocol) |
| What proves the result? | [Testing](../standards/testing.md#9-evidence-expected-on-a-pr), [execution records](../standards/agent-execution.md#execution-records) | [Contributor checks](../../docs/contributing.md#verification), `doc-check` |
| What happens to run output? | [Run artifacts](../standards/run-artifacts.md) | [Working protocol](zazzles-agent-orientation.md#working-protocol) |
| How should the change be reviewed? | [PR process](../standards/pr-process.md), [slices](../standards/pr-slices.md) | [Human review guide](human-in-loop-pr-review-strategy.md) and [stack operations](using-gh-stack.md) |
| Where should a new rule go? | [Standards catalog](../standards/README.md#types), [maintenance](../standards/contextual-split.md#maintenance-rules) | [Documentation map](zazzles-agent-orientation.md#documentation-map) |

## Core Model

Zazzles uses a Git-backed [documentation model](../../AGENTS.md#document-model).
Project and feature context live in [project documents](../project/). Architecture describes
the current implementation. Proposals explore decisions. Specifications bound a change.
[Local notes](../standards/agent-execution.md#execution-records) help resume it.
A durable rule belongs in the standard an agent will load when making that decision.

After merge, deployment, monitoring, support and maintenance may expose a new need.
A focused conformance PR can apply a named standard to an existing area. A change in product
direction can reopen the proposal or plan.

## Skills

The [local skills](../../.agents/skills/) implement the workflow. For a particular task
use the [startup table](../../AGENTS.md#load-context-by-task). For reusable Zazz skills and local extensions
like `zazzles-improvement-loop`, follow
[Zazz framework skill authoring](../standards/zazz-framework-skill-authoring.md).
For skills shipped from `agent/assets/`, follow [Remediation skill authoring](../standards/remediation-skill-authoring.md),
including [independence in the target](../standards/remediation-skill-authoring.md#independence-from-the-development-framework).

### Copying skills to another project

For the full PR workflow copy **four complete directories** as siblings under
the receiving project's skills root. Keep the folder names, templates and
briefs. The [review loop](../../.agents/skills/pr-review-fix-loop/SKILL.md#project-rules)
contains the fallback procedure. The [two example posts](../../.agents/skills/pr-review-fix-loop/references/pass.md#comment-on-the-pull-request)
show a fixer choosing a simpler solution.

| Copy together | Responsibility | Keep with it |
| --- | --- | --- |
| [pr-builder](../../.agents/skills/pr-builder/SKILL.md) | Prepare and refresh the draft | `PR-TEMPLATE.md` and `references/content.md` |
| [pr-review](../../.agents/skills/pr-review/SKILL.md) | Check Standards and Spec independently | `references/report.md`, `shared-rules.md`, `standards-axis.md`, `spec-axis.md` and `README.md` |
| [pr-fix-findings](../../.agents/skills/pr-fix-findings/SKILL.md) | Verify each claim and answer by ID | The disposition table in `SKILL.md` |
| [pr-review-fix-loop](../../.agents/skills/pr-review-fix-loop/SKILL.md) | Assign fresh reviewers, recover unfinished work and check readiness | `references/pass.md` and the decision table in `SKILL.md` |

For example, from the source checkout, set `DEST` to an empty skills directory
in the receiving project. Check for existing versions before copying.

```sh
cp -R .agents/skills/pr-builder .agents/skills/pr-review \
  .agents/skills/pr-fix-findings .agents/skills/pr-review-fix-loop "${DEST:?set the destination skills directory}"
```

Use the receiving project's own instructions to locate its standards and
specs, verification commands, pass limits and permission to publish or mark
Ready. None of the four needs this guide, a Zazzles checkout or a Go tool.
The host needs independent subagents for counted passes and access to the
PR for publication. Without either, record the missing step and keep the draft.
Check the copy by following the relative links and running a read-only review
against a local change. Confirm both axes use that project's requirements.
The loop targets 1 pass for doc/prose-only PRs and 2–3 passes for code/behavior PRs,
with a four-pass cap: a clean fourth pass proceeds to Ready automatically, while any
open blocker after the fourth pass hard-stops in Draft for an owner decision. Keep
local earlier stops. Resolve any existing reviewer-as-fixer rule before activating the group.

### Choose skills by task

Copy each named directory in full. A reference is part of its skill.
Read it when the entry point calls for it. Start with the smallest set that
covers the job. The [PR group](#copying-skills-to-another-project) always
travels together.

In Zazzles start with [contract selection](#the-implementation-contract).
Use an issue, one specification or an initiative with a plan and slice
specifications. The [proposal skill](../../.agents/skills/proposal-builder/SKILL.md)
works on its own. Copy the entire folder, including its template, references
and license. The receiving project can name a storage location, index, local
identifiers and product records in its startup instructions. Without a clear
destination, the skill returns Markdown.

For example, a portal and service can share a [walkthrough](../../.agents/skills/proposal-builder/references/bundles.md)
while the owner decides retry behavior and partial visibility separately.
One decision can stay open after the other is accepted. Grouping proposals
does not commit the team to an initiative. When delivery requires coordinated
changes, the API and screen behavior can each have a specification.

| Task | Copy | What else is needed |
| --- | --- | --- |
| Discuss, compare or revise an open decision | `proposal-builder` | Copy alone. Add planning skills only for an assigned handoff. |
| Optionally maintain a capability across releases | `feature-doc-builder` | A project that maintains these records or an explicit request. Omit from the default Zazzles set. |
| Write one contract | `spec-builder` | The regular template is bundled. Choose the stacked pair only for dependent PRs. |
| Plan and specify an initiative | `initiative-builder`, `implementation-planner`, `spec-builder` | Keep the plan and slice contracts in the receiving project. Each authoring task can also use existing local formats. |
| Execute an approved issue or contract | `spec-driven` | Add the four PR skills for the review loop. Add `spec-builder` to author a new contract. |
| Triage and start a GitHub bug issue | `bug-intake` | Uses the bug issue as the contract. Add `spec-driven` and the four PR skills for delivery, plus `worktree` when using Worktrunk. |
| Write standards, check documentation or transfer work | `standard-builder`, `doc-check` or `handoff` individually | Use local examples, checks or the project's ignored notes location respectively. |
| Manage sibling worktrees | `worktree` | Optional integration for Git and Worktrunk (`wt`). Requires a suitable checkout layout. |
| Publish dependent drafts | `gh-stack` | Optional integration for Git and GitHub CLI. Explicit PR bases work without the stack extension. Add the PR group to run reviews. |

Keep `zazzles-improvement-loop` local. It coordinates Zazzles-specific work.
Skills shipped to applications by Remediation have a separate lifecycle.

### Adapt a receiving project

1. Stage the folders in an empty directory. Check links and names against
   existing skills, startup instructions, templates, standards and active PRs.
   Keep local-only skills. Resolve incompatible rules with the owner before
   switching. For example, replace old `pr-feedback-resolution` routing with
   `pr-fix-findings` and retire any instruction assigning repairs to reviewers.
   Preserve review history, holds and any earlier stop for design concerns.
2. In the receiving project's startup instructions name the integration branch,
   local standards index, contract location, allowed tools and review authority.
   Select checks by changed path. The skills should not guess project names
   or depend on the source repository's guides.
3. Trial a read-only review on a local change. For example, a CLI change may
   need command output and an exit status. A portal screen may need a browser
   walkthrough, loading and empty states. A service may need contract and
   persistence checks. For a change spanning both, verify the same example
   through both layers. Derive actual pass criteria from the local contract.
4. Before activating the group, confirm the draft, reviewer and fixer roles,
   owner checkpoint and required checks agree. Switch the routing and skills
   together. Keep the previous version available until the trial succeeds.

## Learning from delivery

A useful lesson starts with a specific decision that was hard to make or a check that missed
something. Record what happened and what evidence would change the conclusion. For example,
if two agents interpret the same initiative differently, compare the plan and the handoff
each read. Was the shared decision missing, was the right standard hard to find, or did the
skill skip a step?

Keep observations in [learnings](../learnings/README.md). When the owner adopts a change,
put a durable rule in its standard, a repeatable procedure in its skill and an explanation
or worked example here. Try the change on another assignment. Check whether a fresh agent
can choose the right contract and produce evidence without the original conversation.

## Reference Implementation

Zazzles adapts selected material from [zazz-skills](https://github.com/zazzcode/zazz-skills).
[zazz-board](https://github.com/zazzcode/zazz-board) is a separate reference implementation.
Other projects can declare a different integration branch, tracker or storage surface,
including a Git-backed wiki or Confluence. An external source needs a stable pointer with
title, owner, status and link. Those choices belong to each project.

For an upstream refresh, separate reusable practices such as a tracked contract, evidence,
review passes and one owner per rule from local choices such as the `stage` branch, sample
paths and model permissions. Compare the [local adaptations](README.md#sync-discipline)
before bringing changes back.
