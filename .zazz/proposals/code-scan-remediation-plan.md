# How should the owner choose which Code Scan findings are repaired?

**Status** Draft · **Decision owner** the project owner · **Written** 2026-12-31 (model: Claude Opus 5.6)
**Origin** the owner, 2026-12-31, in [their own words](#what-the-owner-said)

[Why now](#why-decide-now) · [The idea](#the-idea-in-one-run) · [One pull request](#1-what-one-pull-request-is) · [Stacked](#2-independent-or-stacked) · [Approval](#3-how-the-owner-approves) ·
[Specification](#4-a-specification-for-each-repair) · [Page and files](#5-the-page-and-its-files) · [Objections](#the-strongest-objections) · [Decisions](#owner-decision) · [What follows](#what-follows)

## Why decide now?

For dependencies, Audit saves a plan of pull requests and draws the owner's page from it. For the application's own code there is no plan. Code Scan saves findings, code that
several routes share and an [order of repair](../../docs/scan/interpreting-results.md#the-order-of-repair). Nothing says how many pull requests will come or lets the owner choose between them.

**Not in this proposal:** how accurate findings are, how a weakness is repaired, and merging, which stays with the owner.

### What the owner said

- "for hte scan remediaiton I suspect we willhave a PR for each finding and some of those may be stacked and some may not"
- "the pan should look simialr tothe audit exceprt I suspect it will be more individual PRs instaed of a stack"
- "styling and format should follow what we chreated for audit"
- "I suspect we will want to approve the plan since code scan fixes are not expected to run every night.. I think it will be more interactive by clicking in the scan remediation plan html.. example do this one and do this one. and then the PR would generated with the code fixes... a codes scan remediaiton will probably require a spec"

## The idea, in one run

This is an example with a real sample and an invented choice.

1. The scan of juice-shop writes its findings, and beside them a plan with 35 pull requests and a page.
2. The owner opens the page and clicks numbers 1, 4 and 7.
3. The page shows a line to copy: "Repair pull requests 1, 4 and 7 of the Code Scan plan 9f2c…". The owner gives it to the Agent.
4. The Agent writes a short specification for each of the three, then the code and the tests, and opens three drafts.
5. For number 7 it finds two right ways to repair. It asks the owner about this one and finishes the other two.
6. The owner reviews and merges. The page shows what became of each. The other 32 stay as they are.

## 1. What one pull request is

Counted on 2026-12-31 in the 11 published scans (`docs/samples/*/findings.json`): 291 findings to repair, which are Vulnerable, Exposed and Poor practice. A **place** is one operation in the code.

| Option | Pull requests | What goes wrong |
|---|---:|---|
| **A. As today,** the Agent decides in each run | Not known before | The owner sees and chooses nothing. Two runs can differ |
| **B. One for each finding** | 291 | Line 529 of `server.ts` in juice-shop serves many routes and has 11 findings. That is 11 pull requests for one line |
| **C. One for each shared place, then one for each route,** as in the [loop of 2026-12-15](../specifications/agent/source-remediation-workflow/02-the-loop.md#21-a-batch) | About 203 | One route can mix a query, a password and a file path. Closing it for one reason loses the others |
| **D. One for each place** | 244 | capital has six places in one file with the same repair. That is six reviews for one thing |
| **E. One for each place, and the same repair in one file together** | 198 | Closing it loses all places of that group |

**Recommended: E.** It is close to "one for each finding": 171 of the 198 have one place. The scan already saves the place and the kind of repair for all 291, so no model is asked, and no language or framework is named.
Each finding is still listed and tested alone.

## 2. Independent or stacked

| Case | Label |
|---|---|
| Nothing connects them | **Independent** |
| Two change the same function | **Stacked** |
| One needs what the other adds, such as a common check | **Stacked.** The Agent finds this while it writes the specification |

- The owner's guess holds in the samples: **185 are independent and 13 stacked,** and the longest stack has three.
- Two in one file that touch different functions are independent. The Agent merges the chosen ones in a trial, and stacks them only when they conflict.
- One that was not chosen never blocks another. A chosen one then stands on the next chosen one below it, or on none.

## 3. How the owner approves

| Option | For | Against |
|---|---|---|
| **Repair all, then the owner closes some,** as for dependencies | Nothing waits | Up to 63 drafts in vuln-nextjs that nobody asked for |
| **The owner names numbers in the chat** | Nothing to build on the page | The page and the chat are two places |
| **The owner clicks on the page, and gives the text to the Agent** | The choice is made where the facts are | One step of copying |
| **A button that starts the Agent** | One click | It needs a server that runs on the owner's machine. A saved page cannot know who clicked |

**Recommended: click and copy.** Numbers in the chat work too, because the text is only a sentence. The text names the exact plan, so a choice from an old page is refused. If the code of a chosen place changed since the scan, the Agent scans again
first and shows the new plan.

This is a difference on purpose: for dependencies the [work does not wait for a decision](../standards/remediation-plan-page.md#a-decision). That rule stays there.

## 4. A specification for each repair

At most one page, as the first commit of the draft. It says: what is wrong and how input gets there; every caller that the change affects; the repair; what users will notice; the test that fails before.

| Option | For | Against |
|---|---|---|
| The owner approves each one before the code | Full control | Each repair waits, also the obvious ones |
| **The Agent goes on, and asks only when there is a real choice or users will notice the change** | Only real questions reach the owner | The owner sees the others first in the draft |
| No specification | Fast | Callers and side effects are missed, and the reviewer has nothing to compare with |

**Recommended: the middle one.** When a finding turns out to be wrong, the specification says why and there is no code.

## 5. The page and its files

The page follows the [standard of the dependency plan](../standards/remediation-plan-page.md): the same header with "Code Scan Remediation Plan", the same boxes, labels and colors. Both pages share one style sheet and template parts.

- **Phase 1** has Vulnerable and Exposed (188 of 198), **Phase 2** only Poor practice (10). "You can stop here" stands between them.
- **A box** has: checkbox, number, "independent" or "stacked", what is wrong, the kind of repair, file and line, affected routes, a link to the finding.
- **What stays open** counts the records in Review (902 of 1,461 in the samples). They cannot be chosen.
- **Files,** as for dependencies: the plan as JSON that never changes, the page drawn from it, and a work file of the Agent with what was chosen and what became of it. The Agent reads the plan through a query and never the HTML.

## The strongest objections

- **Still many boxes.** vuln-nextjs gets 63, nearly all in files of their own. The order and the choice help: the owner starts with the first few. If owners always choose the same repair over many files, one checkbox for each kind of repair would be the next step.
- **Copying is a step that a button would not need.** It keeps the page a plain file that works anywhere, also when it is sent to somebody.
- **The samples are weak on purpose.** For a real application the numbers are not known. A count on one could change the recommendation for section 1.

## Owner decision

Open. In this order:

| # | Question | Recommended |
|---:|---|---|
| 1 | What is one pull request? | One place, with the same repair in one file together |
| 2 | How does the owner approve? | Click on the page, copy the text to the Agent |
| 3 | Does the owner read each specification before the code? | Only when there is a real choice or users will notice the change |

## What follows

After a yes, the specifications join the [Audit remediation planner](../specifications/initiatives/audit-remediation-planner/index.md): the plan and its query, the page, the texts for the Agent, the work file.
Building starts after the Agent works from the dependency plan, because its first trial shows whether this form is right.
