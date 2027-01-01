# In which order do we repair all Code Scan findings?

**Status** Accepted with its merge · **Decision owner** the project owner · **Written** 2026-12-31, last change 2027-01-01 (model: Claude Opus 5.6)
**Origin** the owner, 2026-12-31, [in their words](#what-the-owner-said)

[Why now](#why-decide-now) · [Workflow](#the-workflow) · [Items](#1-what-one-item-is) · [Phases](#2-the-phases) · [Choose](#choose-the-first-page) · [Plan](#the-plan-the-second-page) · [Production](#each-phase-goes-to-production-alone) · [Real examples](#3-real-examples) · [Rework](#4-how-much-rework) · [Counts](#5-counts-and-checking-off) ·
[Stacked](#6-independent-or-stacked) · [Approval](#7-how-the-owner-approves) · [Specification](#8-the-specification) · [Page](#9-the-page-and-its-files) · [One design](#10-one-design-for-audit-and-code-scan) · [Objections](#the-strongest-objections) · [Decisions](#owner-decision) · [What follows](#what-follows)

## Why decide now?

For dependencies, Audit saves a plan of pull requests and draws the owner's page from it. For the application's own code there is no plan. Code Scan saves findings, code that
several routes share and an [order of repair](../../docs/scan/interpreting-results.md#the-order-of-repair). Nothing says how many repairs will come, in which order, or how much is left.

**Every finding should be repaired or investigated** (owner, 2026-12-31). So this proposal is about the order: few pull requests, little waiting, no work done twice.

**Not in this proposal:** how accurate findings are, how a weakness is repaired, and merging, which stays with the owner.

### What the owner said

On 2026-12-31, with the spelling corrected:

- "For the scan remediation I suspect we will have a PR for each finding, and some of those may be stacked and some may not."
- "The plan should look similar to the audit, except I suspect it will be more individual PRs instead of a stack."
- "Styling and format should follow what we created for audit."
- "I suspect we will want to approve the plan, since code scan fixes are not expected to run every night. I think it will be more interactive, by clicking in the scan remediation plan HTML. Example: do this one and do this one. And then the PR would be generated with the code fixes. A code scan remediation will probably require a spec."
- "In some cases we will want to fix input validation and other vulnerabilities associated with a route. I would expect the PR would want to fix all findings and poor practice, and look more closely at review items in the route. Does this make sense, to make the slices (each PR) for a given ingress (route or GraphQL resolver, etc.)?"
- "We would have an agent generate the spec, and then we could view the spec MD (a link in the plan), and then when the PR is up we link to that. There should be one PR for the spec and one PR for the fix, stacked?" And: "Separate PRs are fine, because there may be iteration on the spec."
- "I do like the idea of fixing multiple findings in a single file, but I also want to structure around middleware and route. Group by middleware, and then fix all findings along a route. Poor practice in the files the route touches is reasonable. Prioritize the phases by middleware and the certainty of the vulnerability. We may also need to show how much refactor or redesign is required. This way we can check off a route or middleware as remediated, and have metrics: routes with a vulnerability, routes with poor practice, and review items that need investigation."
- "The reality is we will fix all findings. It is just a matter of efficiently sequencing the work." And: "I think the selecting is more about the perceived urgency or severity of the vulnerability."
- "We could have a way to create phases 1, 2, 3 or more, and then bucket the middleware or route, with its associated vulnerabilities, into a phase. Then the Go code could formalize a plan visual, and we would go to the agents creating specs. Some can go in parallel."
- "We also need decisions tracked and visible, like on the dependency remediation plan."
- "Not create a new plan, but update the progress of the plan HTML. We should have items that update as JSON that backs the plan HTML, similar to audit. We just have more PRs and workflow with code scan remediation than audit."
- "Remember, the plan is to fix the findings and poor practice, and also to confirm or disprove the Review concerns."

On the same day the owner worked on this in two sessions. This text joins both drafts. [What came from where](#two-drafts-joined).

## The workflow

| # | Who | What |
|---:|---|---|
| 1 | Scan, then Go | The scan writes the findings. Go makes the plan from them: the items, and what stands on what. Go draws the page to choose from |
| 2 | Owner | Makes phases 1, 2, 3 or more, puts shared functions and routes into them. The page saves them as JSON |
| 3 | Go program | Checks the phases and draws the order: what runs at the same time, and what waits for what. No model is asked |
| 4 | Agents | Write the specifications of phase 1 at the same time, and look into the Review items. Each specification is a pull request |
| 5 | Owner | Comments until a specification is right, then says yes |
| 6 | Agents | Repair, test, and open the fix on top of the specification. Independent fixes run at the same time |
| 7 | Owner | Merges the specification, then the fix. The phase goes to production |
| 8 | Scan | Runs again. What is repaired is [checked off](#checking-off) on the same plan. Back to 4 with the next phase, until nothing is left |

**Entry point** is the word on the page for every way into the application that the scan knows: an HTTP route, a GraphQL resolver, a gRPC method, a page in the browser. This text says "route" for short.

## 1. What one item is

An item is one box on the page, with a specification and a fix. **Each finding belongs to exactly one item.** Code Scan already gives each finding one home, for its report and for the work packets of the Agent. The plan takes the same homes, with one exception below:

| The home of the finding | The item |
|---|---|
| **Settings** of one application, or of one group of routes | One item for these settings |
| **Shared code:** a function that several entry points run through, such as middleware | One item for that function |
| **An entry point** | One item with everything in its own code: the findings and the Review items |
| **A function without a known route** | One item for that function |

**One exception:** a route has only Poor practice to repair, and another route repairs something confirmed in the same file. Then the Poor practice goes to the first such route, in the order of file and line, and it tests both. Review items never move. So the first route still has an item for its own Review items, if it has any.

**One line that many routes reach is one finding.** In juice-shop 43 HTTP routes run through the shared function `notify`. The scan has 116 records for it, and they are 3 findings on two lines. So the owner reads three rows and not 116.

The items come from the scan alone. So moving a route to another phase never changes what is in an item.

- **Every Review item gets an answer.** The Agent looks into the code. When the problem is real, it repairs it. When it is not, the specification says why with file and line, and a test holds that protection. When nothing else of the item is repaired, that test comes into the pull request of the specification, after the owner's yes, and its result stands on the page. When only the owner can know, it asks.
- **The same protection is missing in many routes:** the plan can offer one protection for all of them, such as one check in front of `/admin`. It is an item without findings of its own, and the routes stand on it. The owner takes it by putting it into a phase. After the next scan, each route that it protects is checked off, and the others stay open in their own items. So no finding ever changes its item. The protection itself is checked off when its fix is merged and that scan has run. One that the owner does not take is an offer, and no open work. In the samples this comes up twice: 4 routes of juice-shop and 5 of vuln-symfony.
- **One commit for each repair,** so the owner can ask to drop one. 25 of the 195 items in the samples need several kinds of repair.
- **Nothing else changes.** No cleaning up beside the repairs.

**Why only Poor practice moves:** one item for everything in a file would put all seven routes of vulnerable-flask-app into one pull request, and no route could be checked off alone. 52 of the routes with a repair have it in a file where another route has one too.

**What else was considered:** one pull request for each finding (290), and one for each place in the code. In both, a route with three problems is specified, tested and reviewed three times.

## 2. The phases

**The phases are the owner's.** The page ranks no kind of weakness above another: Code Scan saves no severity, and whether an SQL injection is worse than remote execution depends on the application.

### Choose: the first page

[Try it with the data of juice-shop](../specifications/initiatives/scan-remediation/mockups/own-phases-juice-shop.html): download the file and open it in a browser.
The [first draft](../specifications/initiatives/scan-remediation/mockups/first-draft-juice-shop.html) is kept at the owner's wish and is not followed: it had "waves" in a fixed order, and older numbers.

| On the page | What it is for |
|---|---|
| **Phases 1, 2, 3 or more** | An item goes into the phase that is open. A route brings all its findings with it. In the other phases it stays in the list, grey, with its phase and without a checkbox (owner, 2027-01-01) |
| **Group by** place, kind of weakness or file | "All SQL injections", or "everything in this file", with one checkbox for each group |
| **Filters** for kind and rework | "Everything without rework first" |
| **Start from the suggestion** | Fills the phases as in the table below. The owner then moves what they want |
| **"Take 2 into this phase too"** | Appears when a chosen route runs through shared code that also needs a repair |
| **Saves by itself** | After one click that chooses the JSON file, each change is written to it |
| **Text to copy** | "Phase 1: 1, 2, 16. Phase 2: 10, 26, 35." |

### The suggestion

Counted on 2027-01-01 in the 11 published scans that have findings and are not compressed (`docs/samples/*/findings.json` at `cffd40a5f`): 290 findings to repair at 251 places, 737 entry points.

| Phase | What | Items |
|---|---|---:|
| **1. Shared code, confirmed** | Settings, middleware and shared functions with a confirmed finding (Vulnerable or Exposed) | 19 |
| **2. Routes, confirmed** | Routes with a confirmed finding: 161. Code without a known route: 6 | 167 |
| **3. Poor practice only** | Shared code 1, routes 7, code without a known route 1 | 9 |
| **4. Look closer** | Only Review items, 9 of them in shared code. Each gets an answer. The Agent repairs what turns out to be real | 340 |

- **Why shared code first:** its 19 items finish the confirmed repairs of 44 routes, which need no item of their own. And when it is merged first, a route starts from the repaired code and does not stack on it.
- **Certainty is the result of the scan,** not the model's number. Our rule forbids that number to [reorder an item](../standards/scan-design.md#recall-first-confidence-informs), because wrong answers reached 0.98.
- The second phase is large. The owner can cut it into as many as they like.

### The plan: the second page

Go draws it from the plan and the phases, in the form of the dependency plan. The draft above shows it with "Show the plan". For each phase:

1. **Specifications:** all at the same time, because a specification changes no code. A route on shared code of an earlier phase starts after the scan of that phase, which may have cleared it.
2. **Fixes that stand alone:** at the same time. Each starts when its own specification has the owner's yes.
3. **Fixes on top of another fix** of the same phase. Each waits for the one that it names.
4. **Release and scan again,** with the number of routes that are left.

What Go checks: each item is in one phase at most, and an item without a phase is listed, never lost. When a route comes before its shared code, the plan says that the route is not finished before that. The owner may still want it so.

**How many at the same time** depends on the owner, not on the Agents: each specification waits for a person. Recommended: at most as many as the owner can read in a day.

### Each phase goes to production alone

The owner, 2026-12-31: repaired routes and middleware "can move to production more incrementally and don't wait till all are fixed". This is why each item has its own specification and fix. It needs these rules:

1. **Each fix can be released alone.** It passes all tests on the main branch of its day, and needs no other item that is not merged.
2. **A phase is a release, not a big pull request.** Its items are merged one by one. When one is not ready, the others are released without it, and the owner moves it to the next phase on the page. Its pull requests and answers go with it.
3. **A phase is as small as what the owner can review, and watch after the release.** A shared function with many routes is best a phase of its own.
4. **Some repairs need two releases,** such as new password hashes: first the code reads both forms, later the old form goes. The specification says so. The item then has a second fix, and is not checked off before that one is merged too. The page shows it in the next phase, and after the last one in a list of its own. The plan is not finished, and no next plan is made, before it is merged or the owner drops it.
5. **One full scan for each phase,** not for each item, because a full scan costs model requests. In between, only a route whose code changed is [scanned alone](../../docs/scan/running-scans.md#rescan-one-caller-during-a-repair).
6. **The owner can change later phases at any time.** Go draws the page again. Only an item whose fix is merged stays where it is.
7. **Browser work does not wait for server work.** Both run at the same time, unless a repair changes what goes between them, such as a cookie or the form of an answer. The specification then says so.

## 3. Real examples

| Sample | Item | What is in it |
|---|---|---|
| vuln-symfony | Shared: `UserPref::getFromCookie` | It reads a cookie in an unsafe way. 12 routes run through it, and 11 have the confirmed finding. One item repairs all of them |
| juice-shop | Shared: `configureApp` in `server.ts` | It sets up 25 routes. Mass assignment on 6, missing authorization on 5, sensitive data in a log, error details shown |
| nodejs-goof | Route: `POST /login` | NoSQL injection, open redirect, sensitive data in a log, and one Review item on input validation |
| vuln-symfony | Route: `/reset` | Account enumeration, weak password recovery, missing authorization. Rework is likely |
| vulnapp-python | Routes | Six routes have only Poor practice, in files where another route has something confirmed. It goes with that route. Their Review items stay with them |
| capital | No route: two functions of a database migration | SQL injection. This is not middleware, and the scan knows no route to it |

**One plan as a whole,** juice-shop: 197 entry points and 35 items. In the suggestion phase 1 has 3 items, phase 2 has 26 routes and 4 items without a route, and phase 3 has 2. The 4 without a route are example snippets for a training, and the owner would mark them "no repair", with the reason.

**What the scan does not know:** it does not always find the routes of middleware. Such a function is then "code without a known route". When a line such as `app.use(...)` names it, it counts as middleware. In the samples none of the 7 is middleware. The suggestion then puts it into phase 1.

## 4. How much rework

The page uses the words of the dependency page: "None expected", "Likely", "Not known". The plan can only tell from the kind of repair:

| Rework | The kind of repair | Items |
|---|---|---:|
| **Likely** | Stored data or a login changes: password hashes, account recovery, stored data in an unsafe format | 11 |
| **Not known** | It depends on a rule that only the owner knows: who may see a record, whether users may write formulas | 32 |
| **None expected** | All others. The change stays at the place, such as a bound query value or an encoded output | 152 |

These are five of the 20 kinds of repair that the scan names, and the other 15. An item with several takes the first row that fits.

- Each box also has the facts: how many files, and how many routes run through the code.
- **The specification gives the real answer:** the files that change, what users notice, and whether a redesign is needed. So the owner knows it before any code.
- **A redesign is not a repair.** The specification then says so and stops. The owner decides on a refactor with [its own plan](../../agent/assets/remediate/references/migration.md).

## 5. Counts and checking off

**Each part of the repository is counted alone** (owner, 2026-12-31): backend and frontend are not added together, and each service of a monorepo stands for itself.

juice-shop, as in the draft of the page:

| | Backend | Frontend |
|---|---:|---:|
| | **183 HTTP routes** | **10 browser components, 4 browser events** |
| With a confirmed finding | 36 | 5 |
| With only Poor practice | 1 | 0 |
| With only Review items | 78 | 5 |
| With no open finding | 68 | 4 |
| Review items to investigate | 166 | 14 |

- **One colored container for each part.** Its heading names the kinds of entry points that it has: HTTP routes, GraphQL resolvers, gRPC methods, browser components, browser events.
- Each entry point counts once, by its worst result, also through shared code. Review items are findings, so one entry point can have several.

### Which parts are there?

1. **A part is the nearest folder with a package file,** such as `package.json`, `pyproject.toml` or `go.mod`. This is one rule for every language. The scan knows this folder for some decisions. Its result saves a folder only for applications that the settings name (`applications[]`), so the folder of each entry point is missing.
2. **Inside one folder the browser pages are apart from the server.** A Next.js application has both in one folder.
3. **The name** is "Backend" or "Frontend" when there is only one of it, otherwise the folder.
4. **In the plan** a phase can have items of several parts. They run at the same time, and each part is released alone. A pull request changes one part.
5. **A package that several services use** is a part of its own. Its repair is merged first, and it counts for each service that runs through it.

Checked on 2026-12-31 in the 7 of the 11 samples whose source was at hand: juice-shop and capital have a backend and a frontend, oss-oopssec-store has both in one folder, vulnapp-python has two services (13 and 59 HTTP routes), and 3 have one part. No finding starts in one project folder and ends in another. So rule 5 has no example yet.

**What the rule does not see:** several services in folders without a package file of their own look like one part.

### Checking off

**An item is checked off when each of its findings and Review items is settled.** There are four ways, and the page says which:

| Settled as | When |
|---|---|
| **Repaired** | The fix is merged, a later scan no longer finds it, and the Agent looked. The fix can be that of a protection in front of the route |
| **Cleared by another item** | Shared code or a protection that it runs through was repaired, and a later scan no longer finds it, and the Agent looked |
| **Not real** | The specification says why, with file and line, and has the owner's yes. The scan may still name it |
| **No repair** | The owner said so, with a reason, such as example code |

- **"Left open" settles nothing.** The owner postponed it. So the item and its route stay open, and the page says "3 of 4 settled, 1 left open". The plan can end with such items, and the next plan begins with them, also when the scan misses one that is still there.
- **Go works this out** from the answers, the merged fixes and the scans. Nobody writes "done" by hand.
- **A route is checked off** when all items that it runs through are checked off, also the shared ones.
- **Missing is not repaired.** The weak line can be edited, moved or reached by a renamed route, or stand where the scan can no longer read. So the Agent looks once at each item in which a scan misses something, and says what is still there, with file and line.
- Until the next scan the page says "merged, not scanned again". So nothing looks repaired only because somebody merged something.
- "With no open finding" does not say that a route is safe.

Progress stands in the container of each part, such as "Backend: shared code 2 of 3, HTTP routes 9 of 36, Review items 30 of 166".

## 6. Independent or stacked

| Case | Label |
|---|---|
| Two items with their own code | **Independent** |
| A route that has a finding in shared code which another item repairs | **Stacked** on that item. In another phase the route is not finished before it |
| Two items that change the same function | **Stacked** when they are in the same phase, one after another, shared code first |

- The owner's guess holds in the samples: when everything is done at once, **10 are stacked and the other 185 are independent.** In juice-shop, for example, four routes are written inside `configureApp`, which item 1 repairs. They do not run through it, so none of them waits for it in another phase. This is about different items. Inside an item the fix always stands on its specification.
- **The branches of a stacked item:** its specification is merged first, because it changes no code. Then its fix stands on one branch alone, the fix of the shared code.
- Items in one file that change different functions are independent. The Agent merges the chosen ones in a trial, and stacks them only when they conflict.
- An item that is not picked yet never blocks another. The specification of the route then says what stays open in the shared code.

## 7. How the owner approves

| Option | For | Against |
|---|---|---|
| **The Agent opens everything at once,** as for dependencies | Nothing waits | 67 items in vuln-nextjs at the same time. Nobody can review that, and the later ones grow old |
| **The owner names numbers in the chat** | Nothing to build on the page | The page and the chat are two places |
| **The owner makes phases on the page, and the page saves them as JSON** | The choice is made where the facts are, and the Agent reads exactly that | One click to choose the file |
| **A button that starts the Agent** | One click | It needs a server that runs on the owner's machine. A saved page cannot know who clicked |

**Recommended: choose on the page, and let it save.** The owner, 2027-01-01: no web server, and no save button either, because each change should save by itself.

- **One button makes the file,** `remediation-phases.json`: "Initialize plan" (owner, 2027-01-01). A browser does not let a page write a file before that. The button stands near the top and pulses until the first save, with the steps beside it. Then it is grey. After it, each change in every phase is written at once. A green line says "Saved to … at …", and a yellow one says that a change is not in the file.
- **A file that is already there is opened,** with "Open a saved file", because a browser empties a file that is chosen for saving. When the browser does not allow writing to it, nothing is opened and the phases stay.
- **Replaced phases come back with one click.** "Open a saved file" and "Start from the suggestion" replace all phases. The page keeps those from before and shows "Bring back the phases from before".
- **A newer file is never overwritten.** Before each write the page compares the file with what it wrote last. When somebody else changed it, for example through Git, the page stops and asks: the file, or this page?
- **The browser remembers the phases and the chosen file,** so closing or reloading the page loses nothing. After a reload Chrome may ask once whether the page may write to the file again. Two tabs with the same plan follow each other.
- **The place is `.zazzles/plans/scan/` in the target application** (owner, 2027-01-01), because a plan goes on through several runs. See [where the files lie](#where-the-files-lie).
- **The owner chooses that folder once,** because a page cannot do it alone. The page shows the full path to copy.
- **Chrome can do this, and Edge should.** Firefox and Safari cannot write to a chosen file. There the page has a download button, and says when the last download is no longer up to date.
- **The file has only the choice:** the name of the application, the checksum of the plan, and for each phase the ids of its items. What an item is stands in the plan beside it, so nothing stands in two places.
- **Everything is checked, in the page and again in Go.** A file of another plan, an unknown item or an item in two phases is refused as a whole, and the file is not changed.
- **Copying a text, or numbers in the chat, works too.**

If the code of a chosen item changed since the last scan, the Agent first [scans that route alone](../../docs/scan/running-scans.md#rescan-one-caller-during-a-repair). For shared code it scans a route that runs through it. The result goes into the work file, and the plan stays the same.

This is a difference on purpose: for dependencies the [work does not wait for a decision](../standards/remediation-plan-page.md#a-decision). That rule stays there.

## 8. The specification

The Agent writes it before any code, as a Markdown file of at most one page, in `.zazzles/specs/` of the target application. That folder and its index exist there since the installation. It has four parts:

1. **Decisions needed from the owner,** first, or "None".
2. **Who may call it and what it takes in.** For shared code: every route and job that runs through it.
3. **One row for each finding and Review item,** with its place and the answer: repair, no change, or left open.
4. **The repairs,** the rework, what users will notice, and the tests.

**The owner can set a row to "left open"** before any code is written. So one doubtful repair does not hold back the route.

**Decisions stand on the page,** in the same amber boxes as on the dependency page: open ones first, and answered ones with the answer and the date. An answer for the whole project goes into `project-preferences.md`, so nobody is asked twice.

### Two pull requests, stacked

**Decided by the owner on 2026-12-31:** the specification has a pull request of its own, and the fix is stacked on it, "because there may be iteration on the spec".

1. The Agent opens the pull request of the specification. It has only the Markdown file.
2. The owner comments, and the Agent changes the specification, as often as needed.
3. The owner says yes. The Agent writes the code and opens the fix on top.
4. The owner merges the specification first, then the fix.

- **What it costs:** two merges for each item, 390 instead of 195 for the repairs in the samples, and one for each item with only Review items. A specification is at most one page.
- **Rejected:** one pull request with the specification as its first commit. When the approach is wrong, the code was written for nothing.
- **When the specification changes after the fix exists,** the Agent carries the change into the fix and tests it again.
- **When nothing has to be repaired,** the specification says why, and there is no second pull request. A test that is missing comes into the first one, after the owner's yes.

**The code waits for the owner's yes** (owner, 2026-12-31: "Yes, wait"), for each route alone. The Agent writes the specifications of one phase first, so the owner can read them in one go, and no route waits for another.

### Links on the page

| When | What the box of the route shows |
|---|---|
| Not chosen | The findings and Review items |
| The specification is written | A link to the Markdown file, on the pushed branch |
| A pull request is open | A link to it, its state and the result of the tests. The specification and the fix each have their own |

The Agent writes these links into its work file through a command, and the page is drawn again from it, as the [dependency page after the work](../standards/remediation-plan-page.md#after-the-work). The plan itself never changes.

## 9. The page and its files

The page follows the [standard of the dependency plan](../standards/remediation-plan-page.md): the same header, with "Code Scan Remediation Plan" (owner, 2026-12-31), the same boxes, labels and colors. Both pages share one style sheet and template parts.

- **A box** has: checkbox, number, the route or function, phase, "independent" or "stacked", what is wrong, rework, files and lines, the Review items, and a link to each finding.
- **Sentences name what is there** (owner, 2027-01-01). An application with only HTTP routes says "HTTP routes with a confirmed finding", one with both says "HTTP routes or gRPC methods with a confirmed finding". Never "something". Code that the scan cannot connect to a route has a group of its own, so the sentence is true.

| File | Who writes it | What is in it | Changes |
|---|---|---|---|
| Result of the scan | The scan | The findings | Never |
| `remediation-plan.json` | Go, from the scan | The items with their findings, files and lines, what stands on what, the suggestion. It can be read without the scan, also in another worktree | Never. A new scan does not replace it (owner, 2026-12-31) |
| `remediation-phases.json` | The page, for the owner | Which item is in which phase | With each click |
| `remediation-work.json` | The Agent, through a command | What became of each item: pull requests, answers, decisions, what the next scan found | After each step |
| `remediation-plan.html` | Go, from the three above | The view | Drawn again after each step |

The Agent reads the plan through a query and never the HTML. The drafts of the page are mockups: the findings are real, from the published scans, but a script made the pages. The Go code for it does not exist yet.

### Where the files lie

The owner, 2027-01-01: the plan spans several runs, so it gets a folder of its own, and both remediation plans can be stored there.

| Folder in the target application | What is in it | How long |
|---|---|---|
| `.zazzles/runs/scan/` | Findings and report of one scan | Until nobody needs that scan |
| `.zazzles/plans/scan/` | Phases, plan as JSON and as a page, work file | Until the last phase is done and no second fix is open |
| `.zazzles/plans/audit/` | The same for the dependency plan | Until its last pull request is done |
| `.zazzles/specs/` | The specification of each item, and the index | It stays, as a record of its day |

- **Git keeps `.zazzles/plans/`** (owner, 2027-01-01). So the team and the Agents in other worktrees see the same plan, and its history stays. The setup of the Agent ignores `runs/` and not `plans/`, so nothing has to change there.
- **Warning for a public repository:** the plan names weaknesses that are not repaired yet. So do the specifications. The Agent says so before the first commit of a plan, and waits for a yes. Who does not want the plan in Git adds the line `.zazzles/plans/` to the `.gitignore` of the application. A team can also [keep its designs in a private place](../../docs/remediation/shared/before-a-change.md#write-a-design-for-a-large-change).
- **Saving is not committing.** The page writes the file, and the Agent commits it when the owner gives the phases to it. Only the Agent that leads the work writes the work file, never the pull request of an item. Otherwise each of them changes the same file, and they conflict.
- **One plan for several scans.** The saved id of a route changes when its file is edited, so ids alone are not enough. Go looks for each finding of the plan in the new scan by its kind, its file, the weak code itself and the name of the route, and never by the line. What is missing is not yet gone, because a weak line can move or stand where the scan cannot read. So the Agent looks once at each item in which something is missing, and says what is still there. What is gone stays gone until a scan finds it again. Tried as a simulation with the 251 places of the samples and with many scans in a row: nothing that the scan only missed was ever called gone. A finding that is new since the plan stands in a list of its own, and comes into the next plan.
- **The plan is merged before the work begins.** One small pull request has the plan and the phases. From then on every checkout has them.
- **One pull request for each phase carries the progress.** The Agent that leads the work opens it when the phase starts, and writes each step there. So the pull requests of the items never change the same file. The index of the specifications goes the same way. During the phase the team reads the progress there, and an Agent in another worktree gets its item from the leading one.
- **It is merged last,** after the release, the scan and the Agent's look at what the scan misses. So the results are in it, also for the last phase. A second fix that comes after the last phase gets one more of these pull requests, for its own state and scan.
- **Another folder can be set** (owner, 2027-01-01) in `.zazzles/settings.yaml` of the application: `plans.audit_folder` and `plans.scan_folder`, beside the folders for reports that are there today. Without them the folders above hold. The commands find the folder by themselves, so an Agent never guesses it.
- **This changes a rule for the plan, and not for the scan.** Our guide says ["Do not store scan results in a repository"](../../docs/scan/running-scans.md#run). The result of the scan still stays out. The plan may go in, because a team must see one plan and its history, and its readers can already read the code. The guide has to say so.
- **For Audit the folder is a change of its own.** Its plan lies beside its report today, and that is merged.
- **One file for the progress, in both plans** (owner, 2027-01-01). For Audit it is there already: [`remediation-work.json`](../../docs/audit/guides/remediation-plan.md#two-files-behind-the-page) has the state, address and tests of each pull request, apart from `remediation-plan.json`. But the same states can also be written into the HTML page. That second way goes away: the Agent changes only the work file, and Go draws the page from it. The list in the page stays as a copy to read. This replaces the decision of 2026-12-30 that a person can change the list in the page.

## 10. One design for Audit and Code Scan

The owner, 2027-01-01: plan data and progress should work in a similar way for both. So there is one design, and each tool fills it with its own facts. Audit has most of it today. Code Scan takes it over and does not build a second one.

| File in the folder of the plan | Who writes it | Audit | Code Scan |
|---|---|---|---|
| `remediation-phases.json`: what the owner chose | The page | None: the owner does not work on the plan | The phases |
| `remediation-plan.json`: what to do | Go | Exists | New, with the same frame |
| `remediation-work.json`: what became of it | The Agent that leads the work | Format exists. The Agent does not write it yet | The same entry for a pull request, and also answers and decisions |
| `remediation-plan.html`: the view | Go, from the files above | Exists | New, from the same page parts |

**The same for both:**

1. **One direction.** Choice, then plan, then work, then page. Nobody edits the page, and nothing is read back from it, except the phases that it saves as their own file.
2. **One form for a pull request.** Each planned one is one entry with the same states (planned, open, ready, merged, closed, not made), address, tests and note. An item of Code Scan has two entries, its specification and its fix, and one more for a second release or a new try. Beside them stand the owner's yes, the answers and the decisions, which Audit does not need. So the file around the entries is one of its own. A page of Markdown has no tests, so the yes stands in the place of "ready". Only a specification that carries a test becomes "ready", when that test passed.
3. **One reader in Go** checks these entries for both, and one set of words and colors shows the states.
4. **One way to ask.** The Agent gets the plan through a query with the same form of answer, and not from the file or the page.
5. **One way to connect a new run with the work so far.** Go connects by what an item or a finding is, and the Agent never copies states by hand. What it cannot settle is shown. What happens next differs:
   - **Audit makes a new plan with each run,** because versions and advisories change every day. Today the work file belongs to one plan file, by its SHA-256, and a new audit leaves it behind. Go must carry over what is done.
   - **Code Scan keeps its plan** until the last phase is done and no second fix is open, and the new scan only adds to the work file. So the owner sees the progress on the page that they know.

**Audit runs without the owner in the plan** (owner, 2027-01-01), because it should be much more automated and run often. Audit makes the plan, and the Agent opens the pull requests. The owner only merges or closes them, and that also decides between two options. So:

- A new audit never waits for a person. Go carries the work over by itself, and what it cannot connect is a note on the page and not a question.
- The page of Audit is only for reading. The page of Code Scan is also for choosing, because its repairs change the application's own code and need a specification.

**Different, because the facts are different:** what an item is (a package change, or a route with its findings), how the order comes about (from the lockfile, or from the owner), and how a result is proven (a new audit, or a new scan).

**Order of the work:** the folder and its setting are built first, once for both. Then two lines can go on at the same time: the Agent reads and writes the dependency plan, and Code Scan gets its plan, work file and page. The texts for the Agent of Code Scan come after both. A part is moved to shared code when the second tool needs it, and not before.

## The strongest objections

- **Shared code first is the riskiest first.** One wrong repair there affects many routes. So its specification lists every route, and its tests cover each.
- **One doubtful repair holds back the route.** The owner can set it to "left open" in the specification. After that, separate commits still make it easy to drop one.
- **The exception changes code of another route earlier than its turn.** It is only Poor practice, the box names that route, and its tests run too.
- **An item can be large.** When it goes over the [size limits](../../docs/agent/planning-review-units.md#advisory-limits), the Agent splits the fix into a stack and says why.
- **Without a ranking the owner has to think.** "Start from the suggestion" helps whoever does not want to choose.
- **Two pages instead of one.** The first is for choosing and the second for working. One page for both would change under the owner while Agents work from it.
- **The samples are weak on purpose.** A count on a real application is still missing, and it could change the phases.

## Owner decision

The owner, 2027-01-01: "I like what we have." So the last open points take the recommendation, unless the owner changes one before the merge.

| # | Question | State |
|---:|---|---|
| 1 | What is one item? | The owner's direction: shared code first, then whole routes. The homes of the scan follow it |
| 2 | How are the phases ordered? | The owner's direction: the owner makes them. Everything should be repaired or investigated. The suggestion starts with middleware, then goes by certainty |
| 3 | How does the owner approve? | The owner's direction: put items into phases on the page. It saves them as JSON by itself, and Go draws the plan |
| 4 | One pull request for specification and fix, or two? | **Decided: two,** stacked |
| 5 | Does the code wait for a yes to the specification? | **Decided: yes** |
| 6 | Who takes the Poor practice in a file of several routes? | Accepted with the merge of this proposal: the first route with something confirmed in that file |
| 7 | How is the rework shown before the specification? | Accepted with the merge of this proposal: three words from the kind of repair, and the real answer in the specification |
| 8 | How are kinds of weakness ranked? | The owner's direction: not by the page. Groups and filters help with the choice |
| 9 | Where does the suggestion put things with only Review items? | Accepted with the merge of this proposal: last |
| 10 | How are the parts of a repository separated? | The owner's direction: backend, frontend and each service alone. Recommended: the nearest folder with a package file, and browser pages apart from the server |
| 11 | Where do the plans lie? | The owner's direction: `.zazzles/plans/`, for Code Scan and for Audit, and kept in Git |
| 12 | Do Audit and Code Scan work the same way? | The owner's direction: yes. One design, one form for a pull request, one reader |
| 13 | Does a new scan make a new plan? | The owner's direction: no. The progress is updated on the same plan |
| 14 | Where do the specifications lie? | **Decided:** in `.zazzles/specs/` with the index `specs-index.md` |
| 15 | Where do open decisions stand? | The owner's direction: on the page, as for dependencies |
| 16 | The same protection is missing in many routes? | **Decided:** the plan can offer one shared item, and the owner says yes or no. It has no findings of its own, and the routes stand on it |
| 17 | One JSON file for plan and phases, or two? | **Decided (owner, 2027-01-01):** two, as above. The trials show whether that holds |
| 18 | Is an item done when something in it was left open? | Accepted with the merge of this proposal: no. It stays visible as open |

### Two drafts, joined

| Topic | The draft of the other session | Here, and why |
|---|---|---|
| Phases | Four fixed ones | The owner makes them (owner, later the same day). The four are close to the [suggestion](#the-suggestion) |
| From the page to the Agent | Checkboxes and a text to copy | The page saves a file. The text to copy stays as a second way |
| Folder | Beside the findings of the scan | `.zazzles/plans/scan/` (owner, 2027-01-01) |
| A new scan | Updates the same plan | Kept. An earlier version of this text made a new plan |
| Progress | A format of its own, written by several Agents with a lock | The entry of Audit's work file, written by one Agent. So no lock is needed |
| Poor practice in a file of several routes | Not settled | It goes to the first route with something confirmed there |
| Two pull requests for each item | In the first version, and looked at again after the trials | Decided for two. A trial on a real application measures whether it is worth it |
| A route behind shared code | Its specification waits for the merged repair and a scan | The same when the shared code is in an earlier phase, as in the suggestion. In one phase both specifications are written at once, and the fixes are stacked. The owner chooses by the phases |
| Settings, browser work beside server work, one shared protection, left open, decisions on the page, `.zazzles/specs/`, trials in steps | There | Taken over |

## What follows

The specifications stand in an initiative of their own, **Code Scan remediation**, with eight slices: the folder for both tools, the plan, the work file, the page, the texts for the Agent, the new scans and the decisions, the strategy cards, and the trials. It comes as the next pull request, on top of this one.

The Go parts, which are the plan, the work file and the page, can be built at once (owner, 2027-01-01). The texts for the Agent wait until an Agent has read and written the dependency plan in the [Audit remediation planner](../specifications/initiatives/audit-remediation-planner/index.md), because that first trial shows whether this form is right.
The owner, 2027-01-01, expects to go through the whole way several times and to refine it. So the trials are a slice, and each of them can change this text.

### Texts that have to change

| Text | Says today | Will say |
|---|---|---|
| [Page standard](../standards/remediation-plan-page.md) | The script of the page stores and sends nothing. The list in the page can be changed by hand | The page for choosing stores the phases, and only there. The list is a copy |
| [Guide of the dependency plan](../../docs/audit/guides/remediation-plan.md#write-the-states-into-the-page) | "Write the states into the page" | Only the work file |
| [Running Code Scan](../../docs/scan/running-scans.md#run), [samples](../../docs/samples/README.md) | No scan results in a repository | The same, and that a plan may be there |
| [Installed guide for specifications](../../agent/install/specs/README.md) | A local fix needs none, and the Agent may build without a yes | For an item of a Code Scan plan: always one, and no code before the yes |

The slice that builds a part changes its text. The owner approves each text for the Agent first.

The [loop of 2026-12-15](../specifications/agent/source-remediation-workflow/02-the-loop.md#21-a-batch), which was not built, already had shared places first and then routes. This proposal keeps that, and adds the page, the choice, the phases and the counts. Its [rules that a team cannot change](../specifications/agent/source-remediation-workflow/02-the-loop.md#8-rules-a-team-cannot-change), such as an independent review and a failing test first, stay.
