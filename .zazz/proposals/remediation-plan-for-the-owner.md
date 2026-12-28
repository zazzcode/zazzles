# The remediation plan and its page for the owner

**Draft for the owner · 2026-12-27, second version (first version 2026-12-26) · Dependency Audit and the remediation
Agent, every ecosystem.** Nothing here is approved or built. It records what the owner asked for on 2026-12-26 and
2026-12-27 and a design to discuss. The series that specifies it is
[Audit remediation planner](../specifications/initiatives/audit-remediation-planner/index.md).

> **States since this version (2026-12-27, late).** The first version of this page is on `stage` with #734, with a note
> at its top. Where this page says "draft #761", "draft #759" or names #803 as open: all three are merged. The
> specification `agent/owner-decisions.md` is merged and not built. The accepted page for verademo carries the older rule
> for the Java raise and for forced versions, in its sections 1, 4 and 5; a generated page follows the rule of that
> specification, also in its picture and its rows.
>
> **Scope since 2026-12-28, by the owner.** Release 1.0.0 ships no Java support. The plan and the page are generated
> for npm, pnpm, Yarn, Python and PHP. Nothing is generated for Maven or Gradle: the page made by hand for verademo
> stays a mockup, and no generator has to reproduce it. Where this page says "every supported ecosystem" with Maven
> and Gradle, measures "one Maven sample", or checks a generated page against the accepted one for verademo, the
> [initiative](../specifications/initiatives/audit-remediation-planner/index.md#scope) and its
> [outline](../specifications/initiatives/audit-remediation-planner/series-outline.md) hold instead. The structure
> must still take a Java plan later:
> [what the plan must hold for Java](../specifications/initiatives/audit-remediation-planner/java-requirements.md).
> The Java numbers and examples below stay as the record of what Java asks.
>
> **One statement below is not settled** (reviews of 2026-12-28). "What each ecosystem has today" says that the saved
> plan of npm, pnpm, Yarn and PHP is plan B, and that plan A is that plan without its steps across a line. The second
> half is wrong: a plan inside the line can hold a smaller step that the saved plan passed over. The first half
> depends on what Option B prefers where several releases clear, which is open: see the
> [initiative](../specifications/initiatives/audit-remediation-planner/index.md#what-the-owner-gets). A fork is
> possible in a shipped ecosystem.

[What is asked](#what-is-asked) · [In short](#in-short) · [Words](#words) · [One plan](#one-plan-for-every-ecosystem) ·
[Examples](#three-examples-and-one-project-without-a-plan) · [Stated or open](#what-a-plan-states-and-what-it-marks-as-open) ·
[The page](#the-page) · [When it is made](#when-it-is-made) · [The unattended run](#the-unattended-run) ·
[Data](#where-the-data-comes-from) · [Documents](#documents-that-it-needs) · [Decided](#decided-by-the-owner) ·
[Questions](#questions-for-the-owner) · [Five questions](#the-five-questions) · [Not in this proposal](#what-this-proposal-does-not-do) ·
[What to do first](#what-to-do-first) · [Sources](#sources-and-what-was-not-verified)

Related: [Java remediation plans](audit-java-remediation-plan.md), which made the need visible and now is one input;
[how the framework's documents are organized](remediation-framework-documents.md); the
[first page, made by hand](remediation-plan-for-the-owner/verademo-first-version.html).

## What is asked

The owner is the person who approves a plan and merges the pull requests. Today the owner reads Audit's report, and
later the text of each pull request. Nothing in between shows the whole repair in one place: which pull requests will
come, how they stand on each other, where a choice is to be made, and what was decided for which reason.

**Asked on 2026-12-26:** one page for the owner, in HTML, for every ecosystem, that explains the remediation plan and
the decisions, with pictures. It is made also when no decision is needed. It is a deliverable of its own, and it should
get better over time.

**Asked on 2026-12-27:**

- The plan is generated for every supported ecosystem: npm, pnpm, Yarn, Python, PHP, Maven and Gradle. It is an
  initiative of its own and no longer a part of the Java work. How the steps of a Maven project are found stays in
  the [Java recommendations](../specifications/audit/38-java-remediation/README.md), as one input.
- The page has the same design for every language. The accepted page is the reference.
- Two option stacks, A and B. The remediation Agent prepares both, also in a run that nobody attends, such as
  overnight. The owner looks at both afterward and chooses which to merge.
- First Audit's report is completed and tested for the three Java samples. Then a new session works on this.

## In short

1. **One record of a plan for every ecosystem.** A plan is a list of steps, and each step has a place.
2. **One order of pull requests:** tests, removals, the steps that both options hold, then the options. A runtime
   change stands directly below what needs it.
3. **Two options only where two plans differ.** Option A stays inside the line of every version. Option B does not.
   Where A lies wholly inside B there is one stack, and the owner chooses how far up to merge.
4. **One page**, the same for every ecosystem, made by Go code in two stages.
5. **A statement is made only when what was read decides it.** Everything else is marked open, with the reason and
   where to look.
6. **A run that nobody attends never asks and never waits.** It prepares both options and lists what only the owner
   can decide, each with the line that answers it.

## Words

| Word | Meaning |
|---|---|
| Step | One change that the plan names: the edit of one or more values in the project's files, with what it clears |
| Line | The releases of a package that its publisher keeps compatible by the ecosystem's convention: the same major number, or the same minor number below 1.0. Audit's records use it today (`change_size`, `refactor_required`) |
| Unit | One pull request. It holds one or more steps, or work that is no step of the plan, such as tests |
| Place | Where a step or a unit stands: tests, removals, runtime, common, Option A, Option B, beside the stack |
| Fork | The commit from which two option stacks start |
| Open | Not decided by what was read. An open statement names its reason and where to look |

## One plan for every ecosystem

### The order of the pull requests

```text
base commit
└─ tests              working tests that can fail, on the runtime as it is
   └─ removals        packages that nothing uses, where there are some
      └─ common       the steps that both plans hold with the same edits
         ├─ OPTION A  the compatible upgrades: one pull request, or slices
         └─ OPTION B  the migration: the steps across a line and their code changes, in slices
(runtime)             directly below the lowest unit that needs it
(beside the stack)    a marked pull request for a fix that is younger than the minimum age
```

| Rule | State |
|---|---|
| Tests that can fail come first, on the original runtime | Decided 2026-12-26 |
| Removals of unused packages come second, in a pull request of their own | The framework's rule today ([branches](../../agent/assets/remediate/references/stack.md#choose-review-units)). The accepted page has no such unit: Audit's usage scan reads npm, pnpm and Yarn projects only |
| The plan for the stack is made on the head of the tests and removals | Proposed. Both change what is installed, so a plan of the base commit can be wrong above them |
| The steps that both options hold stand below the fork, once | Decided 2026-12-26, in discussion |
| Two options, and not more. Other ways are named with the reason | Decided 2026-12-26, in discussion |
| An option that is too large for one pull request is a stack of slices: "merge only one stack" | Decided 2026-12-26. The card's change is draft #754, not merged |
| A pull request aims at under 50 counted files | Decided 2026-12-26; also draft #754. The card's upper size is 100 |
| A fix that is younger than the minimum age stands beside the stack, marked, with nothing on top | Built 2026-12-24 ([cooldown period](../../agent/assets/remediate/references/cooldown.md)) |
| The Agent merges nothing and closes nothing | The framework's rule today |

**The runtime has two questions:** which line (Java 8, Node.js 22, PHP 8.1), and who publishes the build that runs.
They give three cases, and each has one place.

| The runtime row says | The unit | Its place | State |
|---|---|---|---|
| The line is at its end of life | Raise the line | Above the tests, below every step that needs the new runtime | Decided 2026-12-26: tests, then the runtime, then the upgrades. [Question 2](#questions-for-the-owner) asks where the steps stand that do not need it |
| The line is maintained, and the steps of one option need a newer one | Raise the line | The first unit of that option | As on the accepted page: "B, 1 of 2" |
| The line is maintained upstream, and the publisher of this build has ended it | Change the build, keep the line | A unit below the fork | **Proposed, not decided:** [question 1](#questions-for-the-owner) |

The third case showed with verademo: its Java is the package of Ubuntu 20.04, past standard security maintenance
since May 2025, while OpenJDK maintains line 8 (specification 37h, on draft #761). It is not special to Java. A
Node.js or PHP that an operating system's package installs has the same two questions.

### The two options, defined once

The planner makes the plan twice for the project as it is. The two plans differ in one bound.

| | Plan A, compatible | Plan B, migration |
|---|---|---|
| The bound | No step writes a version outside the line of the version that it replaces | None |
| What decides it | The version text before and after each value. Nothing is predicted | — |
| What is expected | No code change. This is a hint, never a promise | Code changes |

A step is **common** when both plans hold it with the same edits, and it clears something when it stands alone. The
check is by working it out, not by a rule: the project with the common steps alone, with common and A, and with common
and B. The last two must equal the two plans, package for package. A step that fails the check leaves the common unit.

The result is one of five shapes. The page is made for all five.

| Common | Only A | Only B | Shape | The owner decides | Seen in |
|---|---|---|---|---|---|
| Some or none | Some | Some | **Fork:** two option stacks | Which stack to merge | verademo 4, 5, 1; `boot27` 0, 3, 1 (measured for draft #765) |
| Some | None | Some | **One stack, the migration on top** | How far up to merge | BenchmarkJava 2, 0, 2 (measured). Expected for the npm sample below; **not verified** |
| — | Some | No plan B | **One stack** | Nothing, or only what a merge cannot answer | WebGoat (measured); the PHP sample below |
| None | None | Some | **A migration alone** | Whether to merge it | Not measured in any project |
| — | — | — | **No ordered plan** | — | The Python sample below; Gradle; a Maven project with a package that Maven Central does not hold |

**Why not always two stacks.** Two options exist when a merge of one excludes the other. Where every step of A is also
a step of B, merging A does not exclude B: it is the lower part of the same stack. An empty "Option A" beside it would
be a second pull request with the same content. This is [question 3](#questions-for-the-owner).

**Where this definition came from.** The Java planner had it as "the first part writes no value across a major line"
(rule 4 of the [Java proposal](audit-java-remediation-plan.md#the-design-as-rules)). It names no Java thing, and
Audit's records for the other ecosystems carry the same fact today.

### What each ecosystem has today

Checked on 2026-12-27 against the guides under `docs/audit/` and three saved sample bundles under
`docs/samples/dependency-audit/`, made on 2026-12-22. A bundle of that day can be older than today's code.

| Ecosystem | The steps today | Plan A and plan B | The plan counts |
|---|---|---|---|
| npm | Built: `candidates[].plan` in `remediation.json`, and rows in `digest.md` with commands | One plan. See below | Affected copies |
| pnpm | Built. No command is printed for any pnpm version ([why](../../docs/audit/reference/rules/planning.md#pnpm-commands)) | One plan | Affected copies |
| Yarn | Built. Commands for Yarn 1 and Yarn 4 only | One plan | Affected copies |
| PHP (Composer) | Built in `candidates[].plan`. No copy rows in the digest ([records](../../docs/audit/reference/records.md)) | One plan | Packages: Composer holds one version of each |
| Python with a lockfile | In `candidates[].plan` when recommendations were computed, by the guide. **Not verified:** no saved sample has one | One plan. No line: see below | Packages |
| Python with flat requirements | `candidates[].groups`: a fix target for each pinned package, without an order | None | Packages |
| Maven | Not in the repository. A prototype makes two parts for seven projects ([Java proposal](audit-java-remediation-plan.md#what-exists-and-what-it-has-shown)) | Its two parts are plan A and plan B | Packages. Copies for each module come with slice 38a |
| Gradle | None. Audit reads an inventory that the build wrote | None | — |

**For npm, pnpm, Yarn and PHP, Audit makes one plan.** It takes a route inside the line first and a step across a line
only where nothing inside clears the copy ([how a route is chosen](../../docs/audit/how-it-works.md#how-a-route-is-chosen)).
So the saved plan has no bound: it is plan B. Plan A is that plan without its steps across a line. What plan A alone
clears is not in the saved record, because the plan is judged with all its steps together
([combined graph](../../docs/audit/reference/rules/planning.md#plan-on-the-combined-graph)). Whether the saved evidence
can be judged again without those steps, with no new search, is **not verified**. It is the first thing to measure.

The Maven prototype orders its plan B the other way: it begins with the raises that cross a line. That is why its two
plans can differ in the same value, and why a fork is more usual there. The order inside plan B is its planner's.

**For Python the order of versions states no line.** The digest gives a Python row the hint `unknown` with the reason
`versioning_not_semantic`. So plan A cannot be bounded by reading. A Python project gets one stack, and each step says
"code change: not known from the version". The Agent's trial decides.

### What differs by ecosystem, and where it lives

The record, the places, the shapes, the order of units, the page and the owner's decisions are shared and name no
ecosystem. An ecosystem differs in how its steps are found, and in five small readings. Each reading is a
Language Adapter in the sense of the [design principles](../standards/design-principles.md): it answers one question
of the shared code, and it never judges.

| Question of the shared code | Differs because | Exists today |
|---|---|---|
| Does this version leave the line of that one? Yes, no, or not stated | Each ecosystem has its own order of versions | Yes, as `change_size`; Maven's order is in `audit/internal/mavenorder` |
| Which file and which value does a step edit, and what stands there now? | A command, a range in a manifest, a value in a `pom.xml` | For npm, pnpm, Yarn. For Maven: slice 38d of the Java series |
| What must be installed after the step? | A lockfile, or for Maven a digest of the packages that the project resolves to | The lockfile check exists. The digest is proposed in the Java proposal |
| Where is the runtime declared, and who publishes its build? | Each runtime has its own files | For Node.js, Python and PHP. Java: specification 37h, slice 1 built and not merged |
| Which page of the publisher shows this release? | Each registry has its own addresses | New. A table of data |

How the steps are found is not shared and is not designed here: Audit's engine for npm, pnpm, Yarn, PHP and Python as
it is built, and the search by trial for Maven in the Java series.

## Three examples and one project without a plan

The Java numbers are those of the accepted page. The others are read from the saved sample bundles named above.

| | verademo (Maven) | juice-shop, project `.` (npm) | vuln-symfony (PHP) | ThreatByte (Python, flat requirements) |
|---|---|---|---|---|
| What the plan holds | 33 vulnerable packages. 4 common steps clear 4. A: 5 more steps, 13 cleared in all. B: 1 more step, 25 cleared in all. 8 stay open with either | 35 actions: 1 runtime upgrade, 29 inside the line, 5 across a line. 34 copies covered, 24 left. The plan is `partial`, with 12 reasons | 23 actions: 1 runtime upgrade, 22 of size patch or minor. 22 packages covered, 7 left: 5 blocked by a Composer conflict, 1 by a runtime value that is not bound, 1 by a route that is not verified | No recommendations and no plan (`flat_directness_unknown`). 3 groups, each a published fix for one pinned package |
| The runtime | Java 8 from Ubuntu 20.04's package. The migration needs a newer line | Node.js 22.0.0 is the declared floor, `ending`: its support ends on 2027-04-30. Target 26.x. One step across a line, `sanitize-html`, needs the upgrade first | PHP 8.1.0 is the declared floor, `eol` since 2025-12-31. Target 8.6.x, fallback 8.3.x | No Python is bound. The project row is `unknown` |
| Shape | Fork | One stack, migrations on top. **Not verified** | One stack | No ordered plan |
| The owner decides | Which stack. The raise of Java and to which line. Six forced versions | How far up to merge. The raise of Node.js | Only the raise of PHP, which a merge cannot answer | Nothing at stage 1 |
| Open at stage 1 | Whether anything builds. The size of the migration. The severity of 8 advisories that are new after A | What the 29 actions clear without the 5. The size of each migration | Which PHP runs: the row is a floor, not a measured release. The age of every target: Audit applies no minimum age to Composer | The order, and what must move together. The Agent plans it ([its rules](../specifications/agent/python-php-planning.md)) |

What the examples show:

- **The fork is one shape of five.** Of these four projects only verademo has it.
- **"Across a line" is not "another major number".** juice-shop's `pdfkit` goes from 0.11.0 to 0.18.0, and Audit
  marks it as a change that needs a refactor, because it is below 1.0.
- **A runtime step is ordinary.** The npm plan and the PHP plan each have one, and a package step that waits for it.
  On the accepted page the same unit was added by hand. In the PHP sample the step waits because the requirement of
  its release is not known (`release_requirement_unknown`): the record already marks what it could not read.
- **A plan can be partial.** The npm and PHP plans are, and the accepted page has no place that says so.
- **A page without a plan is still a page.** It says that Audit made no ordered plan, why, and what it has instead.

## What a plan states, and what it marks as open

**The rule.** A statement stands on the page only when a fact that was read decides it. Otherwise the page says "not
known", with the reason and where to look: a file and line, a query of the bundle, or the unit whose trial will
answer. Nothing that was not read counts as good.

**Why.** In review, Audit's readers for Java named a Java line as sure although an unread parent or an unread form of
a Gradle file could change it. The repair was not one more reader for each form. The reader accepts the forms that it
reads and reports the rest as open, with the place. A plan must do the same.

| Statement | Stated when | Otherwise the page says |
|---|---|---|
| A step changes this value from one text to another | The value was read in the file at the plan's commit | The step is not written. When the text in the file differs later, the Agent holds the step and runs Audit again |
| A step clears a copy | The project after the step was worked out again, and the copy is gone or at a version whose advisories are known | "Not confirmed", with the package to check. Audit has this today: a `?` in the digest and `clears.unconfirmed` |
| What else a step moves | It was read off the project after the step | "Not known before the package manager runs". The lockfile's difference fills it at stage 2 |
| A step is common to both options | The three looks of [the options](#the-two-options-defined-once) were worked out and are equal | The step stands in each option, not below the fork |
| No code change is expected | As a hint with its reason: no value leaves its line | "Not known from the version", where the order of versions states no line. Never "no code change is needed" |
| The size of a unit | Stage 1: the files that the plan's edits name. Stage 2: the difference of the pull request | "At least N files. The size shows by trial" |
| A runtime line is supported, ending or at its end | The saved schedule states it. The row links the publisher's page and the day it was read | `unknown`, with the file and the reason. "Maintained upstream; the publisher of this build was not found" is said in those words |
| A target needs a newer runtime | The release's own data states it | "Not known". The step stands behind the runtime unit |
| A release is older than the minimum age | The time that was read is the publish time | "Age not known". For Maven the time of a POM on Maven Central is the upload time, not the publish time (specification 37g, draft #759). For Python and Composer Audit applies no minimum age, and the page says that nobody checked |
| An advisory is known to be exploited | The known-exploited list was read in this run | No statement. A source that failed is named |
| The project builds, its tests pass, it behaves as before | Never at stage 1. At stage 2 from a recorded trial of that unit | "Not tried" |
| A recommendation | Stage 1: a fixed rule over the plan's numbers, printed with them. Stage 2: the Agent's, with its reason | Stage 1 always adds "if its trial holds" |
| A link to a publisher's page | The run read the page. Or the link is made by the registry's rule for a release | A link made by rule is marked as not read |

Every statement about support, the age of a release or a fix links the publisher's page, with the day on which it was
read (owner, 2026-12-26).

## The page

### Content, in this order

The order is the accepted page's. The names are those of every ecosystem.

1. **The header line** "Zazzles · Dependency Audit · Remediation Plan", so that the page is not taken for a
   remediation plan of Code Scan. The title below it is the project's name alone. Then the project, the commit, the
   stage and the version of the page.
2. **A box** that says which stage the page shows and what was not built or tested.
3. **What you must decide.** Its first sentence follows the shape: "One decision: which option stack is merged",
   "No option to choose: you decide how far up to merge", or "Nothing to decide".
   - The two options side by side, each with what it fixes, leaves open, costs and risks. With one stack: the two
     stopping points in the same two columns.
   - The recommendation, its reason and what must hold for it.
   - What a merge cannot answer. Each point with its entry in the preferences, what each answer changes, what the
     run did without an answer, and **the exact line that answers it**.
4. **The picture.** The tree of pull requests. Then bars by severity: today, after the common units, after Option A,
   after Option B. The same numbers as a table behind a fold.
5. **Each pull request in a row:** what it changes, what it clears, its size and its state: planned, open, checks
   green, merged, with the mark "needs your word" where it applies, and its link when it exists. Steps behind a fold.
6. **Warnings,** each with a short label ([the set](#warnings-a-closed-set)).
7. **What stays open after everything,** each with its reason and what would clear it. Then what stays open only
   with one option.
8. **Where it came from:** the sources, what was checked, what was not, and what changed since the version before.
9. **References:** the publishers' pages behind the plan. Links also stand at the place of use.

The decisions and the picture come first, and nothing stands above them but the box. The first draft asked for "one
screen for both". The accepted page is longer than a screen there, and it is right: a decision needs its four parts.

### Warnings: a closed set

The first draft named five. The accepted page has eleven, and they are the better list. One is added: a plan can be
partial. Amber marks what needs the owner's eye, gray is information.

| Label | Shown when | Read from |
|---|---|---|
| Across a line | A step writes a version outside its line, or moves a package across one | `change_size`, `refactor_required`; for Maven the project before and after the step |
| Runtime | A unit changes the runtime, or a runtime row is `eol`, `ending` or `unknown` | `findings.runtimes`; the plan's runtime step and the steps that wait for it |
| Limits of this plan | The plan is partial, or a search stopped at a bound | The project's status and reasons. **New** |
| What the plan cannot see | Always | The plan's own claim: it says nothing about compiling, running or an API that moved to another name |
| Tests | Stage 1: "not looked at". Stage 2: the project has no tests that can fail | The Agent's notes |
| New advisories | A step moves a package to a version with advisories that the project does not have today | The advisories of every version that a step installs |
| A does not lead to B | There is a fork, and a plan made on top of Option A does not reach what Option B reaches | A second plan on the project with A. Else "not checked" |
| Forced versions | A forced version is a step, or one is known and left out | The override set; the next steps of the copies that stay open |
| Known to be exploited | An advisory of the project is on the known-exploited list | The source `kev` of the Audit run |
| Under the minimum age | A target is young, a young release was passed over, or an age is not known | The saved release times and the project's minimum |
| Size | A unit is above the aim, or its size is not known | The outline; at stage 2 the Agent's notes |
| Libraries that get another version than they ask for | The count changes with a step | Each ecosystem states it in its own way: a misfit in Maven, an unmet peer in npm, a conflict in Composer. The page shows the ecosystem's fact and does not add them up |

### The pictures

| Picture | Shows | How |
|---|---|---|
| The tree | The base, the units below the fork, the option stacks side by side, the box beside the stack. Each unit with its size and state | Drawn by Go inside the page, with no script and no network |
| Before and after | The plan's count by severity at up to four states | Bars, the same way |
| What a step moves | For one pull request: the packages that change version, and those that cross a line | A table, on demand |

**The unit of every number is the plan's own:** affected copies for npm, pnpm and Yarn, packages for the others. The
page names the unit beside the bars and never adds two units ([question 5](#questions-for-the-owner)).

The text of the plan's pull request carries the same tree as a diagram that GitHub draws from a few lines of text.
That GitHub draws it as wanted is **not verified**.

### Styling

One HTML file with no script and no network, and the pictures inside the page. The colors and type of Audit's
`report.html`. Option A is green and Option B is violet. Severity is one blue from dark to light, and gray for
unknown. A statement that is general knowledge and not measured carries the mark "not verified". The page follows the
[standard for HTML reports](../standards/html-reports.md): it opens offline, reads without scripts, and no color
carries a meaning without a text label. Two points of the accepted page differ from that standard:
[question 10](#questions-for-the-owner).

### The reference, and what a generated page changes on purpose

[The first page](remediation-plan-for-the-owner/verademo-first-version.html) was made by hand on 2026-12-26 for
verademo, from the plan that the prototype of the Java planner saved and the Audit run of the same day. **The owner
accepted it on 2026-12-26 as the reference for content and styling.** A generator must give this page for this run
before it changes anything.

It cannot give it letter for letter, because parts of it are not in any record. So "the same page" needs a meaning
([question 6](#questions-for-the-owner)): the same sections in the same order, the same labels and colors, and the
same numbers wherever the record has them. These differences are intended:

| On the accepted page | On a generated page | Why |
|---|---|---|
| "First version, made by hand" | The stage and the version of the page | It is generated |
| The points that a merge cannot answer, as text | Each with its entry, the fallback that the run took, and the exact line | Decided 2026-12-26, after the page |
| "The Agent does not do this without your word", for the Java raise | "Prepared as a pull request marked 'needs your word'" | A run that nobody attends cannot ask (specification `agent/owner-decisions.md`, D-1) |
| The imports, the JSP pages and the files of the Java raise, counted by hand | Stage 1: "not known at this stage". Stage 2: from the Agent's notes | Audit does not read them |
| "Not verified" beside the Java that a target needs | The measured level, when the Java series has it | It is then a fact |
| "The saved rows carry no publish time" | The age of each target, or "age not known" | Specification 37g |
| "After PR 1 and PR 2": the advisories are "not in the plan" | The number, from the look of the common steps | The common look is worked out |
| The recommendation in the writer's words | One sentence of a fixed rule, with the numbers | Stage 1 has no judgment |
| References linked by hand and not read | Links that the run read, or links by rule, marked | The rule on links above |
| — | The warning "Limits of this plan" | A plan can be partial |

**Made by hand on the reference, and not in the prototype's plan:** the grouping into pull requests with the common
layer; the pull request that raises Java; the migration and its code changes as one pull request; severity and the
known-exploited list, from the Audit run; the counts in the sample's sources; the recommendation. These are what the
record of the planner and the notes of the Agent must carry.

## When it is made

In two stages, and the page says which one it shows.

| Stage | Who | What is known | The page says |
|---|---|---|---|
| 1 | Audit's Go code, from a saved bundle | The plan, the places of its steps, the units, what each clears and leaves open, what was passed over and why. Nothing was built or tested | "This plan comes from Audit's data alone" |
| 2 | The same Go code, from the bundle and the Agent's notes | What stage 1 has, and what the Agent found: whether the project builds and its tests pass before any change; which tests are missing; the size and the result of each unit; its recommendation at a fork, with the reason | "This plan was made from Audit's data and the Agent's investigation", with what was tried |

- **Stage 1 is made twice in a run:** on the base commit, and again on the head of the tests and removals. The second
  one is the plan for the stack.
- **The page is made again** when the plan changes: a trial fails and a target goes back to the planner, an option
  turns out to be too large, a pull request is merged. Each version is kept, with what changed.
- **The Agent writes facts and reasons into a notes record. It writes no HTML.** Go code draws the page, so two runs
  on the same records give the same page. A note adds; it never replaces a number of Audit. A note that contradicts
  the record is refused.

## The unattended run

The owner's picture: the Agent runs overnight. In the morning the owner finds the plan and both option stacks, looks
at them, and merges one.

**What the run does, in order.**

1. Audit runs on the base commit. Stage 1 of the page exists.
2. The Agent reads the project's preferences: the standing answers.
3. It opens **the plan's pull request**, as a draft of its own, with the page and every decision that it holds.
4. Tests, if the project has none that can fail. Then removals. Audit runs again on their head, and the page is made
   again.
5. The units below the fork, each tried on its parent: build, tests, a new Audit run and the comparison.
6. Option A and Option B, each as a stack from the fork, each unit tried the same way. Every title carries the option
   and the place, such as `OPTION A, 2 of 3 (merge only one stack):`, and links the first pull request of the other.
7. A marked pull request beside the stack for a fix that is younger than the minimum age. It never waits.
8. Stage 2 of the page, pushed to the plan's pull request. The run ends. Nothing is merged and nothing is closed.

**What the run decides without the owner.** Nothing. For each decision that a merge cannot answer it takes the
fallback of that entry, and the plan shows the line that would change it. The entries and their fallbacks are those of
the specification `agent/owner-decisions.md` (draft #761; specified, not built):

| Entry | Without an answer, the run |
|---|---|
| Runtime raise | Prepares the raise as a pull request marked "needs your word", and the work that depends on it on top. Work that does not depend on it goes on |
| Forced version | Applies one inside the same line as an ordinary step, and names it. Does not apply one that the library does not support, and names it with what it would clear |
| A younger release that fixes nothing more | Takes the older release, with one line that names the younger and its publish time |
| Migration across a line | Prepares both options, unless the migration is larger than the size below |
| Size at which a migration is reported and not prepared | Reports the size and prepares it, until the first measured migrations set a default |

**When something goes wrong at night.** The run goes on with what does not depend on it, and the page says what
happened.

| What happens | What the run does | Source |
|---|---|---|
| A step fails its trial, and no small code change repairs it | The target goes back to the planner, at most twice for one value. Then the step is taken out of its unit and named | [Java proposal, the workflow](audit-java-remediation-plan.md#the-workflow-two-option-stacks-from-one-base), step 6. Proposed here for every planner |
| A step of the common unit fails | It is taken out and planned again on the base, both options are made again, and the page gets a new version | Draft #765, risks |
| The file no longer holds the text that a step replaces | The step is held, and Audit runs again | The plan is of its commit |
| The run ends before a unit is made | The unit stays "planned" on the page. Nothing says more than was done | — |

**What the owner does in the morning.**

1. Opens the plan's pull request: the decisions, the tree, the state of each unit.
2. Answers what is held: commits the shown line to the preferences file, or answers in a comment. The next run reads
   the file first, then the comments.
3. Merges from the bottom: the tests, the removals, the common units. Then one option stack, from its bottom.
4. Leaves or closes the other stack. After a merge the rest of the plan is stale, and the next run starts with Audit.

## Where the data comes from

| Part of the page | Source | State |
|---|---|---|
| Steps, what they clear, what stays open | `remediation.json`: `candidates[].plan`; for flat Python requirements `candidates[].groups` | Built for npm, pnpm, Yarn, PHP. Python with a lockfile: **not verified**. Maven: the Java series, not built. Gradle: none |
| The place of each step, the shape, the units | A function in Go: steps in, units out | New. This series |
| What plan A alone clears, for an engine that makes one plan | A second judgment of the saved evidence | New. **Not verified** that it needs no new search |
| The runtime rows, the steps that wait for the runtime | `findings.runtimes`; `basis` and `prerequisite` on a plan action | Built for Node.js, Python, PHP. Java: 37h, slice 1 built, not merged |
| The age of a release | The saved release times | Built for npm, pnpm, Yarn. Maven: 37g, draft #759. Python and Composer: no minimum age |
| Severity, the known-exploited list | `findings.json`, joined by the advisory's ID | Built |
| The files that name a package | Audit's usage scan, a hint | Built for npm, pnpm and Yarn only ([usage evidence](../../docs/audit/reference/rules/maintenance.md#usage-evidence)) |
| The pull requests, their parents and sizes | The Agent's table of review units and the plan that `remediate stack` reads | Built. **Not verified** that it holds a place and an option |
| Build and test results, the size of code changes, the recommendation | The Agent's notes record | New |
| The state of each pull request | GitHub | Read when the page is made |
| The owner's answers | The data block of the preferences file; comments on the plan's pull request | Specified on draft #761, not built |

## Documents that it needs

- **For the Agent:** a card that says when the plan's pull request is opened, when the page is made again, and what
  the Agent must record for it. Framework text.
- **For the owner:** a guide that says how to read the page, what each warning means, how to choose between two
  options, and how to answer what a merge cannot.
- **For both:** one place that states the rule "two options with different benefits or risks give two pull requests,
  and the owner chooses", with the common units below the fork and "two and not more"
  ([the framework's documents](remediation-framework-documents.md)).
- **A name.** On the page and in titles, Option A and Option B are the two stacks of the plan. The framework also
  names two pull requests for one package so: an older and a younger release, own code and another library. The
  two meanings need two names before both can stand in one run.

No text under `agent/assets/` changes without the owner's approval, and this proposal proposes none.

## Decided by the owner

| Day | Decision |
|---|---|
| 2026-12-26 | Where two options have different benefits or risks, the workflow opens both, and the owner merges one. Two options and not more |
| 2026-12-26 | Tests first, then the upgrades that both options hold, then two option stacks from that base. Said for a Java plan. The Agent's time for both is accepted |
| 2026-12-26 | Fixes are grouped: each pull request under 50 counted files where possible, a large piece is a stack of slices |
| 2026-12-26 | A fix that attackers already use must not wait: a release under 24 hours old gets its marked pull request |
| 2026-12-26 | Planning stays in Go code, deterministic and replayable, with no model. The Agent brings the judgment: it tries, learns what breaks, and gives a failed target back |
| 2026-12-26 | A page for the owner, for every ecosystem, also when nothing is to decide, in two stages |
| 2026-12-26 | The hand-made page for verademo is the reference for content and styling. Its header line and its title |
| 2026-12-26 | Supporting references belong in the report and in the plan |
| 2026-12-26 | How the owner answers what a merge cannot answer: a standing default in the project's preferences; the plan's pull request, when a run has nobody to ask; the conversation. Five entries. This answered the first draft's questions 1 and 2: the page is a gate only for what a merge cannot answer, and it lives in a draft pull request of its own in the target repository |
| 2026-12-26 | Java gets the runtime rule of Node.js: tests first on the original runtime, then the raise, then the upgrades |
| 2026-12-27 | The generation of the plan is an initiative for every supported ecosystem, apart from the Java work |
| 2026-12-27 | The Audit report for the three Java samples is completed and tested first |

## Questions for the owner

| # | Question | Recommendation |
|---:|---|---|
| 1 | A runtime that is at its end only because of who publishes the build: does the plan get an early pull request below the fork that changes the build and keeps the line? | Yes, as one rule for every runtime and not for verademo alone. A raise of the line stays where a step needs it |
| 2 | When the runtime must change and waits for your word: do the upgrades that do not need the new runtime stand above it, as decided, or below it? | Below it. Then nothing that you can merge at once waits for a pull request that needs your word |
| 3 | When Option A lies wholly inside Option B, is it right that there are no options: one stack, and you merge up to where you want? | Yes. The page still shows the two stopping points side by side |
| 4 | Are the two options defined in the same way for every ecosystem: A writes no version outside its line, B has no such bound; and Python, whose versions state no line, gets one stack? | Yes. Measure it on one npm and one PHP sample before anything is built |
| 5 | The unit of the numbers: affected copies where Audit counts copies, packages elsewhere, always named? | Yes. It is the unit of each ecosystem's saved plan today |
| 6 | Does "the generator gives the accepted page" mean the same sections, order, labels, colors and recorded numbers, with the listed differences? | Yes. Approve the list of differences with the first generated page |
| 7 | The plan's pull request: does it stand beside the stack or below it, and what does its text show? | Beside it, so that no merge waits for it. Its text shows the decisions, the tree and the held decisions with their lines; the page is a file in it |
| 8 | Is stage 1 a file of its own, made by a command from a saved bundle, or a section of `report.html`? | A file of its own. `report.html` and its saved test results stay as they are; the first draft recommended the opposite |
| 9 | Does stage 1 give a recommendation? | Yes, as on the accepted page: by a fixed rule that the box prints, with "if its trial holds". The Agent's replaces it at stage 2 |
| 10 | The accepted page shows severity as one blue, and its warnings in their own amber. Audit's report and the standard for HTML reports use other colors for both. Which holds? | The accepted page, for the bars. Write the difference into the standard, so that it is a rule and not an accident |

**Defaults that stand unless the owner says otherwise.** They were questions of the first draft.

| Point | Default |
|---|---|
| One page for a repository, or one for each project in it | One for the repository, with a part for each project |
| Advisories that are new after an option have no severity in the saved data | They are shown as "unknown" in the bars, and the table says how many |
| The box "Beside the stack: none" when there is no young fix | Shown, as accepted |
| Which ecosystem first | The page from a saved npm bundle and from verademo's plan as a record written by hand, side by side. Maven joins when its planner exists |

## The five questions

The [design principles](../standards/design-principles.md) ask them before anything is built.

1. **Which pattern is this?** A project has dependencies with known weaknesses. Some repairs change only versions,
   some need changes of the project's own code, and some exclude each other. A person who was not there when the
   work was prepared must see the whole of it, choose, and merge.
2. **Which rule covers it, and which three cases show that?** Every step gets a place from two facts that are read:
   does a version leave its line, and do both plans hold the step with the same edits. The places give the shape,
   and the shape gives the units and the page. Cases: a Maven project whose two plans differ (a fork); an npm
   project whose steps across a line stand on its compatible steps (one stack, migrations on top); a PHP project
   with compatible steps and a runtime at its end (one stack, one held decision). A fourth, a Python project with
   flat requirements, shows the page without a plan.
3. **Does it hold in every supported language?** Yes for the record, the places, the shapes, the units, the page and
   the owner's decisions. The five readings of [what differs](#what-differs-by-ecosystem-and-where-it-lives) are
   Language Adapters. Where a reading has no answer, as the line of a Python version, the answer is "not stated",
   and the shared rule has a result for it.
4. **What is the simplest version, and what would be lost?** One list of steps in order, with no options and no
   page: Audit's digest today. Lost: the owner cannot see or choose the migration, nothing shows the tree, and a
   decision that a merge cannot answer has no place. The next simplest is stage 1 alone. Lost: every size, every
   build and test result, and the Agent's recommendation.
5. **How does it fail, and does somebody see it?** A step without a place fails a balance check, and no page is
   written. A field that is missing prints "not known", with where to look. A note that contradicts the record is
   refused. A preferences block that cannot be read counts as "not decided" and is reported. A plan of another
   commit is seen when the file's text differs: the step is held.

What was tried and dropped is on [one page](../learnings/tried-and-dropped.md). Two rows matter here: a guard for
each case in which a printed pnpm command is wrong (five reviews, each with a new case), and `osv-scanner fix` for a
Java plan. Both say: do not predict what a package manager does. This design predicts nothing. It reads what a
planner worked out, and marks the rest.

## What this proposal does not do

- **It does not design a search.** How the steps of a Maven project are found is in the
  [Java proposal](audit-java-remediation-plan.md) and the Java series. How Audit finds them for the other ecosystems
  is built and stays as it is.
- **It does not promise that an application compiles or runs.** Stage 1 says so in its box.
- **It does not plan a Gradle project,** a Maven project with a package that Maven Central does not hold, or a
  Python project with flat requirements. Their page says why.
- **It proposes no text of the framework's cards** and no answer by a model.
- **It gives the owner no more than two options.**

## What to do first

1. An independent review of this proposal, before any specification is written. Four reviews of the Java plan pages
   each found a flaw of a new kind, and each came after the design was written down.
2. A measurement, without a pull request: derive the places and the units by hand from the saved plans of one npm,
   one PHP and one Maven sample, and see what the page could and could not say for each.
3. Then the first specification of [the series](../specifications/initiatives/audit-remediation-planner/index.md): the record
   of a plan and the order of its pull requests.

## Sources, and what was not verified

- **Read for this version:** the first version of this page; the accepted page; the Java proposal; the draft
  implementation plan of the Java planner and its open questions (draft #765); the specification
  `agent/owner-decisions.md` and specification 37h (draft #761); the cards `strategy.md`, `stack.md`, `cooldown.md`
  and `runtimes.md` as they are in this checkout, and the change of draft #754; the guides under `docs/audit/` and
  `docs/remediation/`; the saved bundles of juice-shop, vuln-symfony and ThreatByte.
- **Taken from other pages and not run again:** every number of the Java samples and of the prototype; the states
  of the draft pull requests.
- **Not verified:** that plan A of an npm, pnpm, Yarn or PHP project can be judged from the saved evidence without a
  new search; a Python plan from a lockfile; that the saved bundles of 2026-12-22 equal what today's code writes;
  that GitHub draws the tree in the text of a pull request as wanted; that the Agent's table of review units can
  carry a place and an option; that one piece of Go code can draw the page for Audit and for the Agent; that a change
  of the build of a runtime inside one line changes nothing that the plan read.
