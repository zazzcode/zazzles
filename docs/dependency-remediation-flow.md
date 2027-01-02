# From audit to fixed dependencies

[Zazzles documentation](README.md) · [Dependency Audit](audit/README.md) ·
[Remediation Framework](agent/README.md) · [Remediation rules](remediation/audit/README.md) ·
[Remediation philosophy](philosophy.md)

Audit finds the packages with known weaknesses and writes one plan for their repair. Your coding agent makes the pull requests
of that plan. You decide what is merged. This page shows the way from the first audit to the last merge.

[The workflow](#the-workflow) · [What you do](#what-you-do) · [What can change on the way](#what-can-change-on-the-way) ·
[Who does what](#who-does-what) · [Rule layers](#the-three-rule-layers) · [From prediction to repair](#from-prediction-to-verified-repair)

## The workflow

```mermaid
flowchart TD
    A["Audit your project"] --> B["Save its plan in the project"]
    B --> C["Read the plan's page"]
    C --> D["The agent makes the next pull request of the plan, tests it and has it reviewed"]
    D --> E["The page shows its link, its tests and its state"]
    E --> F{"You merge it or close it"}
    F -->|"More are planned"| D
    F -->|"All are decided"| G["Audit again"]
    G -->|"Something is left that can be fixed"| B
    G -->|"Nothing is left to fix"| H["Done"]
```

The plan is three files in `.zazzles/plans/audit/` of your project:

| File | Who writes it | Who reads it |
|---|---|---|
| `remediation-plan.json` | Audit | The agent. It gives the pull requests, their steps and their order |
| `remediation-work.json` | The agent | Audit, for the page. It says what became of each pull request |
| `remediation-plan.html` | Audit, from the other two | You |

Commit and push them, again after each change, and everybody with a clone sees the same plan and the same progress. The agent leaves them
out of its pull requests.
[More on these files](audit/guides/remediation-plan.md#keep-the-plan-in-your-project)

## What you do

1. **Install the framework once** in your project and commit it. [Install it](agent/installing.md#start-here)
2. **Open your coding agent in the project and say "repair the dependencies".** The agent prepares the project's text, runs Audit and saves
   the plan, with its page in `.zazzles/plans/audit/remediation-plan.html`. To run the audit yourself and read the plan first, follow
   [Get the page](audit/guides/remediation-plan.md#get-the-page).
3. **Read the page.** It says which pull requests are planned, in which order, which need a decision and what stays open.
   [Read the remediation plan](audit/guides/remediation-plan.md)
4. **Decide on each pull request,** from the top of the page. It opens as a draft. When its tests and its review have passed, the page says
   "ready for your decision". Mark it as ready and merge it, or close it. The agent merges nothing.
   [Independent or stacked](audit/guides/remediation-plan.md#independent-or-stacked) says how to merge those that stand on each other.
5. **Say "go on with the plan"** in a later session, also with another agent or on another computer. The agent first asks your host what you merged
   and closed, writes it down, and takes the next planned pull request. It does not make a decided one again.
   On another computer, first [install the framework in the clone](agent/installing.md#install-in-a-clone-of-the-project), because its programs are not
   in Git, and get the newest three files of the plan.
6. **Audit again** when all are decided. New advisories appear every day, so the new plan can have new steps. The progress moves to it
   ([how](audit/guides/remediation-plan.md#when-work-on-an-earlier-plan-has-begun)).

## What can change on the way

| What happens | What the agent does | What you do |
|---|---|---|
| You close a pull request | It writes "closed" and does not make it again. Those that stand on it are built again without it, or closed too when they need it | Close those that the page names |
| The tests of a planned change fail and it cannot be repaired | It makes no pull request, or holds it, and the page says why | Read the reason. The rest of the plan goes on |
| The change needs the repair of your own code | It writes that change into the same pull request, or into one before it | Review it as any change of code |
| One pull request has to hold two planned ones | It gives both the same link | Decide once for both |
| A new audit no longer plans a pull request that is open | When the new plan has other steps for it, it changes the draft to them. Else it leaves it as it is, and the page lists it under "Pull requests of an earlier plan" | Decide on the ones in that list |
| Audit cannot give an order, as for [pinned Python packages without a lockfile](audit/guides/remediation-plan.md#pinned-python-packages) in some cases | It works from Audit's recommendations. When no directory of your project has an order, no plan is saved, and there is no page to follow | Follow the work in the pull requests. The last one covers the whole run |

Dependency work comes before the repair of your own code, because an upgrade can change the code that a finding is in.
[Both kinds of work](remediation/README.md#from-start-to-end)

## Who does what

| Participant | Responsibility |
| --- | --- |
| Dependency Audit | Reports affected copies, project coverage and candidate resolution routes from available evidence. |
| Coding agent | Takes the next pull request of the plan, compares options where there is a choice, trials an authorized change and gathers evidence. |
| Go workflow | Replays Audit evidence, checks signed transitions and compares original targets on the candidate. |
| Operator and independent reviewers | Set allowed effects and approval policy, review exact artifacts and verify the resulting scope and behavior. |

Keep the original Audit bundle intact. The `--remediation-facts` option adds
`remediation.json` with candidate recommendations and supporting actions, and gives
`remediation-plan.json` its ordered steps. The agent takes its pull requests and their order from the plan. It reads the complete recommendation for a route and carries forward
every affected target outside its projection.
[Candidate recommendations](audit/rules.md#candidate-recommendations) ·
[Findings schema](audit/findings-schema.md)

## The three rule layers

| Layer | What it models | Where it lives |
| --- | --- | --- |
| Package-manager behavior | How npm, pnpm, Composer or a Python environment resolves, retains or overrides versions. For example, an override may apply only from the root manifest. | Dependency Audit adapters. [Audit rules](audit/rules.md#how-targets-are-chosen-on-real-graphs) |
| Framework, plugin and runtime conventions | Constraints beyond individual selectors. For example, Symfony Flex can limit the eligible versions of Symfony packages. | Dependency Audit rules, applied when the project provides the corresponding evidence. |
| Remediation guidance | How to choose a strategy, trial the route, preserve behavior and review the result. | [Rules for packages and runtimes](remediation/audit/README.md), [framework architecture](agent/how-it-works.md) |

The first two layers inform the release and route Audit can recommend. The
third guides implementation and verification for the selected objective.
[Contributor guide](contributing.md#audit-and-remediation-rules)

## From prediction to verified repair

Suppose Audit finds an affected package under two declarations. One proposed
parent upgrade reaches both selected copies and projects clearance for one.
The workflow's relationship report retains both paths. The agent trials the
complete recommendation and keeps both targets in scope. If a comparison on
the resulting tree verifies clearance for only one copy, the other remains
open with a viable next trial or a documented hold. If both clear after a
combined change, record the verified outcome for the exact candidate.

Repeat the behavior checks and verify production and all-dependency coverage
on the integrated tree. A migration adds a reviewed specification and caller
tests. The final journal status records the overall workflow outcome.
[How grouping works](agent/how-it-works.md#compare-and-reconcile)

### Follow dependency work with Code Scan

Give the Code Scan agent the Audit report and the dependency report with its
[required follow-ups](../agent/assets/remediate/references/behavior.md#required-follow-up).
[Take over follow-ups from upgrades](remediation/scan/choosing-findings.md#take-over-follow-ups-from-upgrades)
says who does which part.

Start the full source baseline at the integrated dependency commit and tree.
Preserve pre-migration source observations and reconcile their obligations
individually in the new objective. Retain and review a fresh Code Scan capture
for each source batch. For final review, independently designate a distinct
full Scan execution and repeat the caller checks. Bind the fresh Audit result
and acceptance for production and all dependencies to that same execution,
commit and tree. Retain the source and dependency outcomes
alongside each other in the handoff. The owning workflows record independent
acceptance. [Source verification and change checks](agent/code-scan-evidence.md#verify-a-rescan-sequence)
