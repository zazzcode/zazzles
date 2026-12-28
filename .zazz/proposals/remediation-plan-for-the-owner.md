# The remediation plan, as a page for the owner

**Draft for the owner · 2026-12-26 · Dependency Audit and the remediation Agent, every ecosystem.** Nothing
here is approved or built. It records what the owner asked for on 2026-12-26 and a first design to discuss.

> **Later than this page (2026-12-27).** This is the first version, kept as the record. A longer second version is on
> the branch `audit-remediation-planner`, not merged on that day. Generating the plan is an initiative of that name now,
> for every ecosystem. The search for Java is one input of it.
>
> - **Is the page a gate?** Decided: no run waits for it.
>   [Owner decisions](../specifications/agent/owner-decisions.md) has the rule. What a merge can decide, the Agent
>   prepares as a marked draft of its own, also a forced version, a runtime raise and a migration. What a merge cannot
>   answer, the plan lists with the line to add to the preferences file. This replaces the recommendation under
>   "Is it a gate", the answer to question 1, and every sentence here that makes the Agent wait for the owner's word.
> - **Where does the page live?** On a draft pull request of its own. Whether it is also a tracked file is open.
> - **The first page for verademo** stays the reference for content and styling, and is not edited. It carries the older
>   rule wherever it speaks of the Java raise and of forced versions: in section 1 under "Also needs your word, because a
>   merge cannot answer it", in section 4 under "Runtime", and in section 5. By the rule of today a merge can answer both,
>   and each gets a marked draft. A generated page follows the rule of today, also in its picture and its rows.

[What is asked](#what-is-asked) · [Why now](#why-now) · [When it is made](#when-it-is-made) ·
[What it shows](#what-it-shows) · [The pictures](#the-pictures) · [Is it a gate](#is-it-a-gate) ·
[Where the data comes from](#where-the-data-comes-from) · [Documents](#documents-that-it-needs) ·
[Questions](#questions-for-the-owner) · [What to do first](#what-to-do-first) ·
[The first page](#the-first-page-the-mvp-reference)

Related: [Java remediation plans](audit-java-remediation-plan.md), which made the need visible, and
[how the framework's documents are organized](remediation-framework-documents.md).

## What is asked

The owner is the person who approves a plan and merges the pull requests. Today the owner reads Audit's
report, and later the text of each pull request. Nothing in between shows the whole repair in one place:
which pull requests will come, how they stand on each other, where a choice is to be made, and what was
decided for which reason.

**Asked:** one page for the owner, in HTML, for every ecosystem, that explains the remediation plan and the
decisions, with pictures. It is made also when no decision is needed, so that the owner sees what will be
done and where it came from. It is a deliverable of the audit and remediation process of its own, and it
should get better over time.

## Why now

The plan for Java has a fork: compatible upgrades against a migration to a new major line. The owner
decided on 2026-12-26 that such a fork becomes two stacks of pull requests from one base, and the owner merges
one. That is hard to follow from pull request titles alone.

**Why the other ecosystems seemed to need less.** They do not need less; the page was missing for them too.

| | npm, pnpm, Yarn, Python, PHP | Maven |
|---|---|---|
| What is installed | Written down in a lockfile | Not written down. Maven works it out at each build |
| A step of a plan | A command that the package manager runs, or an edit that it checks | An edit of a value in a `pom.xml`. Only a resolution shows what it does |
| Two libraries want two versions | Often both are installed | One version for the whole application |
| One change moves many packages | Seldom | Usual: a parent or a BOM sets dozens of versions |
| "Compatible" | The publisher's version ranges say it | No such ranges by habit. The planner must find it |

So for Maven the fork is sharper and the shape of the stack matters more. But the same decisions exist for
the others: a major line or the one below, an upgrade or a replacement, a release of the last hours or an
older one. Today they are spread over the texts of the pull requests.

## When it is made

In two stages, and the page says which one it shows:

| Stage | Who | What is known | The page says |
|---|---|---|---|
| 1 | Audit's Go code, when the report is made | The plan and its options from the saved facts: what each step changes and clears, what stays open, which versions were passed over and why. Nothing was built or tested | "This plan comes from Audit's data alone" |
| 2 | The remediation Agent, early in its run in the target repository, before it opens a pull request for an upgrade | What stage 1 has, and what the Agent found: whether the project builds and its tests pass before any change; which tests are missing; how large the code changes of an option are, from a trial; which steps it grouped into which pull request; what it recommends at each fork, and why | "This plan was made from Audit's data and the Agent's investigation", with what was tried |

The page is made again when the plan changes: a trial fails and a target goes back to the planner, an option
turns out to be too large, a pull request is merged. Each version is kept, with what changed.

## What it shows

In this order, the most important first:

1. **What you must decide.** Each decision once, with two options and not more, what each one fixes and
   leaves open, what each costs and risks, and the Agent's recommendation with its reason. When nothing is to
   decide, the page says so in one line.
2. **The picture of the plan:** the base, the pull requests, how they stand on each other, where it forks.
3. **Each pull request in a row:** what it changes, what it clears, its size, its state (planned, open,
   checks green, merged), and its link when it exists.
4. **Warnings that need your eye:** a release under 24 hours old, a forced version, a change of the runtime,
   a step across a major line, a pull request above the size aim.
5. **What stays open after everything, and why.** No plan fixes all, and the page does not hide it.
6. **Where it came from:** the Audit run, its commit, the stage of the page, and what was not checked.

One screen for points 1 and 2. The rest opens on demand.

## The pictures

| Picture | Shows | How |
|---|---|---|
| The tree of branches | The base, the tests, the common upgrades, then the two option stacks side by side, each pull request a node with its size and state | Drawn by Go as a picture inside the page, with no script and no network, as Audit's report is today |
| Before and after | Vulnerable packages by severity: today, after Option A, after Option B | Bars, the same way |
| What a step moves | For one pull request: the packages that change version, and the ones that cross a major line | A small table or graph, on demand |

GitHub draws a diagram of branches in the text of a pull request from a few lines of text. So the overview of
a stack can carry the same tree where the owner already reads. **Verify** that GitHub draws it as wanted.

## Is it a gate

The owner suggested that the page is a gate before the plan is carried out. Today the framework says the
opposite: the Agent implements and tests authorized work without waiting, and the draft pull requests are
the owner's gate. Three ways:

| Way | What happens | For and against |
|---|---|---|
| **The page informs, the merge decides** | The Agent makes the page, then opens the pull requests, both options where there is a fork. The owner chooses by merging | Nothing waits. Fits "the goal is pull requests" and the owner's word that Agent time for two options is fine. The owner sees work that may be thrown away |
| **A gate only for what a merge cannot answer** | As above, and the Agent waits for the owner's word on the points that are no pull request: a forced version, a change of the runtime, a hold, a migration that is too large | Little waiting, and only where the owner's word is needed anyway |
| **Always a gate** | No upgrade pull request before the owner approves the page | The owner steers early. An unattended run stops at the start, and a fix that attackers already use waits too |

**Recommended: the second.** How the owner gives the word must then be decided. The framework already has a
form for it: a design is opened as a draft pull request of its own, and that draft is the owner's gate. The
plan page could travel the same way. A marked draft for a fix under 24 hours old never waits for the page.

## Where the data comes from

| Part of the page | Source | State |
|---|---|---|
| Steps, what they clear, what stays open, versions passed over | Audit's saved record | Built for npm, pnpm, Yarn, Python, PHP. Java: the proposal for Java plans |
| The pull requests, their parents and sizes | The Agent's plan of review units, which its check of a stack already reads | Built. **Verify** that it holds all that the page needs |
| Build and test results, the size of code changes | The Agent's trials | The Agent records trials today; **verify** in which form |
| The state of each pull request | GitHub | Read when the page is made |
| The Agent's recommendation and its reason | Written by the Agent | New |

The page is drawn by Go code from these records, so two runs on the same records give the same page. The
Agent writes facts and reasons into a record; it does not write HTML.

## Documents that it needs

- **For the Agent:** a card that says when the page is made and made again, what the Agent must record for
  it, and what it may not open before the owner's word. Framework text; needs the owner's approval.
- **For the owner:** a guide that says how to read the page, what each warning means, how to choose between
  two options, and how to give the word.
- **For both:** one place that states the rule "two options with different benefits or risks give two pull
  requests, and the owner chooses", which is spread over three cards today
  ([the framework's documents](remediation-framework-documents.md)).

## Questions for the owner

| # | Question | Recommendation |
|---:|---|---|
| 1 | Is the page a gate: never, only for what a merge cannot answer, or always? | Only for what a merge cannot answer |
| 2 | Where does the page live: beside Audit's report, in the target repository, or in a pull request? | In the target repository, in a draft pull request of its own, so that it is reviewed and kept like a design |
| 3 | One page for a repository, or one for each project in it? | One for the repository, with a part for each project |
| 4 | Does stage 1, from Audit alone, appear in Audit's `report.html`, or only as the first version of this page? | In `report.html`, as its plan section, so that an owner without the Agent sees it too |
| 5 | Which ecosystem first? | An ecosystem whose plan is built, such as npm, so that the page does not wait for the Java planner. Java when its plan exists |

## What to do first

1. Read how Audit's report shows a plan today, and what the Agent writes in the overview of a pull request
   and in its plan of review units. Write down what the owner can and cannot learn from each.
2. Draw the page by hand for one real run of a sample, with a fork, and show it to the owner. A picture is
   cheaper to change than a design.
3. Then a specification: the record that the Agent writes, the Go code that draws, the card and the guide.

## The first page: the MVP reference

Step 2 above is done. [The first page](remediation-plan-for-the-owner/verademo-first-version.html) was made by
hand on 2026-12-26 for verademo, from the plan that the prototype of the Java planner saved and the Audit run
of the same day. Open the file in a browser. **The owner accepted it on 2026-12-26 as the MVP for content and
styling.** A generator must give this page for this run before it changes anything, apart from what the note at the top
names.

Nothing on the page was built or tested, and the page says so at its top.

**Content, in this order:**

1. The header line "Zazzles · Dependency Audit · Remediation Plan", so that the page is not taken for a
   remediation plan of Code Scan. The title below it is the project's name alone.
2. A box that says which stage the page shows and what was not built or tested.
3. What you must decide: each decision once, two options side by side, each with what it fixes, leaves open,
   costs and risks. Then the recommendation with its reason and what must hold for it. Then the points that a
   merge cannot answer.
4. The picture: the tree of pull requests (the base, tests, common upgrades, the fork, two option stacks, and
   a box beside the stack for a fix under 24 hours old). Then bars of vulnerable packages by severity: today,
   after the common pull requests, after Option A, after Option B. The same numbers are a table behind a fold.
5. Each pull request in a row: what it changes, what it clears, its size and its state. Steps are behind a
   fold.
6. Warnings, each with a short label: amber for what needs the owner's eye, gray for information.
7. What stays open after everything, and what stays open only with one option.
8. Where it came from: the sources, what was checked and what was not.
9. References: the publishers' own pages behind the plan, such as the targets on Maven Central, the framework's
   support and requirements pages, the Java pages of every vendor, the advisory database and the known-exploited list.
   Links also stand at the place of use: each known-exploited advisory, and each advisory of a package that stays open.
   Section 1 names only this project's own Java and vendor; all vendors are in the references.

**Styling:** one HTML file with no script and no network, and the pictures inside the page. The colors and
type of Audit's `report.html`. Option A is green and Option B is violet. Severity is one blue from dark to
light, and gray for unknown. A statement that is general knowledge and not measured carries the mark "not
verified".

**Made by hand, and not in the prototype's plan:** the grouping into pull requests with the common layer; the
pull request that raises Java (decision 17 of the [Java proposal](audit-java-remediation-plan.md) was open then);
the migration and its code changes as one pull request; severity and the known-exploited list, from the Audit
run; the counts in the sample's sources; the recommendation. These are what the record of the planner and of
the Agent must carry before Go code can draw the page.

**Decided by the owner on 2026-12-26, after the page was shown:**

- **Supporting references belong in the report and in the plan.** Where a statement rests on a publisher's page, the
  page is linked.
- **How the owner answers what a merge cannot answer.** In this order: a standing default in the project's preferences
  file; an answer on the pull request of the plan, when a run has nobody to ask and the default is not set; an answer in
  the conversation, when the run is interactive. The plan's pull request shows each held decision with the exact line
  to add to the preferences file, and it is the record of who allowed what. This answers questions 1 and 2 above: the
  page is a gate only for what a merge cannot answer, and it lives in a draft pull request of its own in the target
  repository. The specification is
  [How the owner answers a decision](../specifications/agent/owner-decisions.md), merged with #761.
- **For verademo:** the project's Java is OpenJDK 8 from the package of Ubuntu 20.04, a release past its standard
  security maintenance. Whether the tree gets an early pull request below the fork for a maintained Java build is
  proposed and not confirmed.

**Questions that the page raised:**

| # | Question |
|---:|---|
| 6 | Does stage 1 give a recommendation, or none before the Agent has tried both options? |
| 7 | The bars color a package by its highest severity today. Advisories that are new after an option have no severity in the saved data. Is that good enough for stage 1? |
| 8 | Is the row "Beside the stack: none" shown when there is no young fix, or only when there is one? |
