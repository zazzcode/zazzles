# How should the owner choose which Code Scan findings are repaired?

**Status** Draft · **Decision owner** the project owner · **Written** 2026-12-31, revised the same day (model: Claude Opus 5.6)
**Origin** the owner, 2026-12-31, in [their own words](#what-the-owner-said)

[Why now](#why-decide-now) · [The idea](#the-idea-in-one-run) · [One piece of work](#1-what-one-piece-of-work-is) · [Stacked](#2-independent-or-stacked) · [Approval](#3-how-the-owner-approves) ·
[Specification](#4-a-specification-for-each-route) · [Page and files](#5-the-page-and-its-files) · [Objections](#the-strongest-objections) · [Decisions](#owner-decision) · [What follows](#what-follows)

## Why decide now?

For dependencies, Audit saves a plan of pull requests and draws the owner's page from it. For the application's own code there is no plan. Code Scan saves findings, code that
several routes share and an [order of repair](../../docs/scan/interpreting-results.md#the-order-of-repair). Nothing says how many pull requests will come or lets the owner choose between them.

**Not in this proposal:** how accurate findings are, how a weakness is repaired, and merging, which stays with the owner.

### What the owner said

On 2026-12-31, with the spelling corrected:

- "For the scan remediation I suspect we will have a PR for each finding, and some of those may be stacked and some may not."
- "The plan should look similar to the audit, except I suspect it will be more individual PRs instead of a stack."
- "Styling and format should follow what we created for audit."
- "I suspect we will want to approve the plan, since code scan fixes are not expected to run every night. I think it will be more interactive, by clicking in the scan remediation plan HTML. Example: do this one and do this one. And then the PR would be generated with the code fixes. A code scan remediation will probably require a spec."
- "In some cases we will want to fix input validation and other vulnerabilities associated with a route. I would expect the PR would want to fix all findings and poor practice, and look more closely at review items in the route. Does this make sense, to make the slices (each PR) for a given ingress (route or GraphQL resolver, etc.)?"
- "We would have an agent generate the spec, and then we could view the spec MD (a link in the plan), and then when the PR is up we link to that. There should be one PR for the spec and one PR for the fix, stacked?" And: "Separate PRs are fine, because there may be iteration on the spec."

## The idea, in one run

This is an example with a real sample, nodejs-goof, and an invented choice.

1. The scan writes its findings, and beside them a plan with 8 routes to repair and a page.
2. The owner opens the page and clicks two of them. One is `POST /login`.
3. The page shows a line to copy: "Repair routes 1 and 4 of the Code Scan plan 9f2c…". The owner gives it to the Agent.
4. For `POST /login` the scan has a NoSQL injection, an open redirect and sensitive data in a log. It also has one Review item: the request fields are perhaps not validated.
5. The Agent looks into the Review item and writes one short specification for the route. It opens a pull request with it, and the page links to it. After the owner's yes it repairs, tests the route as a whole, and opens the fix on top. The page links to that too.
6. The owner reviews and merges. The other routes stay as they are.

## 1. What one piece of work is

Counted on 2026-12-31 in the 11 published scans (`docs/samples/*/findings.json`): 291 findings to repair, which are Vulnerable, Exposed and Poor practice.

| Option | Pieces of work | For | Against |
|---|---:|---|---|
| **A. As today,** the Agent decides in each run | Not known before | Nothing to build | The owner sees and chooses nothing. Two runs can differ |
| **B. One for each finding** | 291 | Each can be closed alone | Line 529 of `server.ts` in juice-shop has 11 findings. That is 11 pull requests for one line |
| **C. One for each place, with the same repair in one file together** | 198 | Small, one kind of repair | A route with three problems is tested and reviewed three times. Review items belong to nobody |
| **D. One for each route** | 204 | One specification, one test and one review for the whole route, with its Review items | Closing it for one reason holds back the other repairs |

**Recommended: D,** after the owner's idea. The first version of this proposal recommended C. D gives about as many, and each is a piece that a person knows: "the login is repaired".

Each piece has [two pull requests](#two-pull-requests-stacked), the specification and the fix. "Route" stands for every way into the application that the scan knows: an HTTP route, a GraphQL resolver, a gRPC method, a page in the browser.

### What happens to each result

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

- This is about the fixes of different routes. The specification of a route always stands below its own fix.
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

### Two pull requests, stacked

**Decided by the owner on 2026-12-31:** the specification has a pull request of its own, and the fix is stacked on it, "because there may be iteration on the spec".

1. The Agent opens the pull request of the specification. It has only the Markdown file.
2. The owner comments, and the Agent changes the specification, as often as needed.
3. The owner says yes. The Agent writes the code and opens the fix on top.
4. The owner merges the specification first, then the fix.

- **What it costs:** two merges for each route, 408 instead of 204 for all routes of the samples. The owner chooses a few routes at a time, so the real number is small.
- **Rejected:** one pull request with the specification as its first commit. When the approach is wrong, the code was written for nothing.
- **When the specification changes after the fix exists,** the Agent carries the change into the fix and tests it again.
- **When nothing has to be repaired,** the specification says why, and there is no second pull request.

**The code waits for the owner's yes** (owner, 2026-12-31: "Yes, wait"), for each route alone. The Agent writes the specifications of all chosen routes first, so the owner can read them in one go, and no route waits for another.

### Links on the page

| When | What the box of the route shows |
|---|---|
| Not chosen | The findings and Review items |
| The specification is written | A link to the Markdown file, on the pushed branch |
| A pull request is open | A link to it, its state and the result of the tests. The specification and the fix each have their own |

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

Numbers 3 and 4 are decided (owner, 2026-12-31). The others are open:

| # | Question | Recommended |
|---:|---|---|
| 1 | What is one piece of work, with its two pull requests? | One route with all its findings and its Review items. Shared code has its own |
| 2 | How does the owner approve? | Click on the page, copy the text to the Agent |
| 3 | One pull request for specification and fix, or two stacked ones? | **Decided: two,** the fix stacked on the specification |
| 4 | Does the code wait for the owner's yes to the specification? | **Decided: yes,** for each route alone |
| 5 | Can the owner choose a route that has only Review items? | Yes, under "Look closer" |

## What follows

The split into shared places first and then routes was already in the [loop of 2026-12-15](../specifications/agent/source-remediation-workflow/02-the-loop.md#21-a-batch), which was not built. This proposal keeps it, and adds the page, the choice and the Review items.

After a yes, the specifications join the [Audit remediation planner](../specifications/initiatives/audit-remediation-planner/index.md): the plan and its query, the page, the texts for the Agent, the work file.
Building starts after the Agent works from the dependency plan, because its first trial shows whether this form is right.
