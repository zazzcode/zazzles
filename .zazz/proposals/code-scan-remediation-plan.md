# How should the owner choose which Code Scan findings are repaired?

**Status** Draft · **Decision owner** the project owner · **Written** 2026-12-31, revised the same day (model: Claude Opus 5.6)
**Origin** the owner, 2026-12-31, in [their own words](#what-the-owner-said)

[Why now](#why-decide-now) · [The idea](#the-idea-in-one-run) · [One pull request](#1-what-one-pull-request-is) · [Stacked](#2-independent-or-stacked) · [Approval](#3-how-the-owner-approves) ·
[Specification](#4-a-specification-for-each-route) · [Page and files](#5-the-page-and-its-files) · [Objections](#the-strongest-objections) · [Decisions](#owner-decision) · [What follows](#what-follows)

## Why decide now?

For dependencies, Audit saves a plan of pull requests and draws the owner's page from it. For the application's own code there is no plan. Code Scan saves findings, code that
several routes share and an [order of repair](../../docs/scan/interpreting-results.md#the-order-of-repair). Nothing says how many pull requests will come or lets the owner choose between them.

**Not in this proposal:** how accurate findings are, how a weakness is repaired, and merging, which stays with the owner.

### What the owner said

- "for hte scan remediaiton I suspect we willhave a PR for each finding and some of those may be stacked and some may not"
- "the pan should look simialr tothe audit exceprt I suspect it will be more individual PRs instaed of a stack"
- "styling and format should follow what we chreated for audit"
- "I suspect we will want to approve the plan since code scan fixes are not expected to run every night.. I think it will be more interactive by clicking in the scan remediation plan html.. example do this one and do this one. and then the PR would generated with the code fixes... a codes scan remediaiton will probably require a spec"
- "we would have an agent generate the spec and then we could view the spec md (a link in the plan) and then when PR is up we link to that... there should be one PR for the spec and one pr for the fix... stacked?"
- "in some cases we will wan tot fix input validatin and other vulns associated with a route... I would expects the PR would want to fix all findings and poor practice and look more closely are review item is in the route.. does this make sence to make the slaices (each pr) for a given ingress (route orr graphql reslover, etc)"

## The idea, in one run

This is an example with a real sample, nodejs-goof, and an invented choice.

1. The scan writes its findings, and beside them a plan with 8 pull requests and a page. Each is one route.
2. The owner opens the page and clicks two of them. One is `POST /login`.
3. The page shows a line to copy: "Repair pull requests 1 and 4 of the Code Scan plan 9f2c…". The owner gives it to the Agent.
4. For `POST /login` the scan has a NoSQL injection, an open redirect and sensitive data in a log. It also has one Review item: the request fields are perhaps not validated.
5. The Agent looks into the Review item and writes one short specification for the route. The page links to it. Then it repairs, tests the route as a whole, opens a draft, and the page links to that too.
6. The owner reviews and merges. The other routes stay as they are.

## 1. What one pull request is

Counted on 2026-12-31 in the 11 published scans (`docs/samples/*/findings.json`): 291 findings to repair, which are Vulnerable, Exposed and Poor practice.

| Option | Pull requests | For | Against |
|---|---:|---|---|
| **A. As today,** the Agent decides in each run | Not known before | Nothing to build | The owner sees and chooses nothing. Two runs can differ |
| **B. One for each finding** | 291 | Each can be closed alone | Line 529 of `server.ts` in juice-shop has 11 findings. That is 11 pull requests for one line |
| **C. One for each place, with the same repair in one file together** | 198 | Small, one kind of repair | A route with three problems is tested and reviewed three times. Review items belong to nobody |
| **D. One for each route** | 204 | One specification, one test and one review for the whole route, with its Review items | Closing it for one reason holds back the other repairs |

**Recommended: D,** after the owner's idea. The first version of this proposal recommended C. D gives about as many pull requests, and each is a piece that a person knows: "the login is repaired".

"Route" stands for every way into the application that the scan knows: an HTTP route, a GraphQL resolver, a gRPC method, a page in the browser.

### What a route's pull request does

| Result of the scan | What the Agent does |
|---|---|
| **Vulnerable, Exposed, Poor practice** | Repairs it, with a test that failed before |
| **Review,** such as "request-field validation needs review" | Looks into it in the code. When it is real, it is repaired the same way. When it is not, the pull request says why, with a test. When only the owner can know, it asks |

- **It is little extra work:** these 187 routes have 214 Review items, about one for each. 139 of them are about validating request fields, so input validation is repaired with the rest of the route.
- **One commit for each repair.** The owner can ask to drop one and keep the others. 20 of the 204 mix several kinds of repair.
- **Nothing else in the route changes.** No cleaning up beside the repairs.

### Code that several routes share

A place that several routes reach gets a pull request of its own, with a check for each of these routes. In the samples that is 17 of the 204, and the other 187 are routes. A setting of the whole application is the same case.

**Why not in one of the routes:** the other routes would change without anybody seeing it in their pull request.

### Routes that have only Review items

317 routes in the samples have Review items and nothing to repair. They are no planned pull requests, because perhaps nothing is wrong. The page lists them under "Look closer". The owner can choose them too, and the Agent then opens a draft only when it finds something.

## 2. Independent or stacked

| Case | Label |
|---|---|
| Two routes with their own code | **Independent** |
| A route that also uses shared code with a repair | **Stacked** on the pull request of the shared code |
| Two routes whose repairs change the same function | **Stacked** |

- The owner's guess holds in the samples: **13 are stacked and the other 191 are independent.**
- Two routes in one file that change different functions are independent. The Agent merges the chosen ones in a trial, and stacks them only when they conflict.
- One that was not chosen never blocks another. When the shared code was not chosen, the route's pull request says what stays open.

## 3. How the owner approves

| Option | For | Against |
|---|---|---|
| **Repair all, then the owner closes some,** as for dependencies | Nothing waits | Up to 67 drafts in vuln-nextjs that nobody asked for |
| **The owner names numbers in the chat** | Nothing to build on the page | The page and the chat are two places |
| **The owner clicks on the page, and gives the text to the Agent** | The choice is made where the facts are | One step of copying |
| **A button that starts the Agent** | One click | It needs a server that runs on the owner's machine. A saved page cannot know who clicked |

**Recommended: click and copy.** Numbers in the chat work too, because the text is only a sentence. The text names the exact plan, so a choice from an old page is refused. If the code of a chosen place changed since the scan, the Agent scans again
first and shows the new plan.

This is a difference on purpose: for dependencies the [work does not wait for a decision](../standards/remediation-plan-page.md#a-decision). That rule stays there.

## 4. A specification for each route

The Agent writes it before any code, as a Markdown file of at most one page. It says: who may call the route and what it takes in; each finding, and how input gets there; what became of each Review item; the repairs;
what users will notice; the tests.

### One pull request or two

| Option | For | Against |
|---|---|---|
| **A. Two for each route:** the specification, and the fix stacked on it | The owner can correct the approach before there is code. The specification has a place for comments | Two merges for each route: 408 instead of 204 in the samples. When the specification changes, the fix on it changes too |
| **B. One:** the specification is the first commit, the fix follows | One merge. Specification and code are reviewed together | When the approach is wrong, the code was written for nothing |
| **C. One as a rule, two when there is something to decide** | A second merge only where it is worth it | Two forms to know |

The owner suggested A (2026-12-31). **Recommended: C.** The specification gets its own pull request, with the fix stacked on it, when there is a real choice between repairs, or when users will notice the change.
Stricter validation is the usual example: a value that worked yesterday is refused today. For all others the first commit is enough. A project can set "always two".

**Does the fix wait?** Where the specification has its own pull request, yes: the Agent asks its question there, and works on the other chosen routes until the owner answers. Everywhere else it goes on to the code.

### Links on the page

| When | What the box of the route shows |
|---|---|
| Not chosen | The findings and Review items |
| The specification is written | A link to the Markdown file, on the pushed branch |
| A pull request is open | A link to it, its state and the result of the tests. With two, both links |

The Agent writes these links into its work file, and the page is drawn again from it, as the [dependency page after the work](../standards/remediation-plan-page.md#after-the-work). The plan itself never changes.

## 5. The page and its files

The page follows the [standard of the dependency plan](../standards/remediation-plan-page.md): the same header with "Code Scan Remediation Plan", the same boxes, labels and colors. Both pages share one style sheet and template parts.

- **Phase 1** has every route and shared place with something Vulnerable or Exposed (187 of 204), with its Poor practice. **Phase 2** has those with only Poor practice (17). "You can stop here" stands between them. **Look closer** comes last.
- **A box** has: checkbox, number, the route, "independent" or "stacked", what is wrong, the kinds of repair, files and lines, the Review items to look into, and a link to each finding.
- **Files,** as for dependencies: the plan as JSON that never changes, the page drawn from it, and a work file of the Agent with what was chosen and what became of it. The Agent reads the plan through a query and never the HTML.

## The strongest objections

- **One doubtful repair holds back the route.** Separate commits make it easy to drop one, but somebody has to ask for it.
- **A route can be large.** In the samples the most is four places and eight Review items. When a route goes over the [size limits](../../docs/agent/planning-review-units.md#advisory-limits), the Agent splits it into a stack and says why.
- **Still many boxes.** vuln-nextjs gets 67. The order and the choice help: the owner starts with the first few.
- **The samples are weak on purpose,** and often have one weakness for each route. In a real application a route may have more, which speaks for D. A count on one is still missing.

## Owner decision

Open. In this order:

| # | Question | Recommended |
|---:|---|---|
| 1 | What is one pull request? | One route with all its findings and its Review items. Shared code has its own |
| 2 | How does the owner approve? | Click on the page, copy the text to the Agent |
| 3 | One pull request for specification and fix, or two stacked ones? | One as a rule. Two, with the owner's answer before the code, when there is a real choice or users will notice the change |

## What follows

The split into shared places first and then routes was already in the [loop of 2026-12-15](../specifications/agent/source-remediation-workflow/02-the-loop.md#21-a-batch), which was not built. This proposal keeps it, and adds the page, the choice and the Review items.

After a yes, the specifications join the [Audit remediation planner](../specifications/initiatives/audit-remediation-planner/index.md): the plan and its query, the page, the texts for the Agent, the work file.
Building starts after the Agent works from the dependency plan, because its first trial shows whether this form is right.
