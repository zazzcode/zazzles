# Java remediation plans: build the planner in Zazzles

**Draft for the owner · 2026-12-26 · Dependency Audit and the remediation Agent.** Nothing here is approved.
The search that this proposal describes exists as a prototype outside the repository. It was measured on seven
projects and reviewed four times. It is not ready, and this page says why and what must be true first.

> **Later than this page (2026-12-27).** The page is kept as the record of what was proposed on 2026-12-26. Where it
> differs from this list, the list is right.
>
> - **The plan is for every ecosystem.** Generating it is an initiative of its own now, `audit-remediation-planner` (on a
>   branch of that name, not merged on that day). The search for Maven on this page is one input of it.
> - **How the owner answers a decision** is specified in
>   [owner decisions](../specifications/agent/owner-decisions.md), for every ecosystem. In a run that nobody attends
>   nothing waits. A forced version, a Java raise and a migration are prepared as marked drafts. This replaces the
>   recommendation of decision 16 and the sentences here that hold a forced version, a migration or a raise. A very large migration is
>   prepared too, until a default size is set. "Forced" means outside what the library states that it accepts. A
>   library that names one version and no range, as is usual in Maven, is taken to accept that major line.
> - **Decision 19** was asked after this page: a release under 24 hours old that fixes nothing more. Without an answer
>   the older release is taken and the younger is named. The same specification has it.
> - **Decision 17** was answered with yes. **The Java line is built** ([the rule](../../docs/audit/reference/rules/lifecycle.md#the-java-line), #803): Audit
>   says which Java a project states and what OpenJDK does with it. The Java that a step needs is not built.
> - **The age of a fix target is built**
>   ([the rule](../../docs/audit/reference/rules/ecosystems.md#age-of-a-fix-target), #759). The time of a POM on Maven
>   Central is the upload and not the publication, so it must not be used as the age.
> - **The specifications 38a to 38e on `stage`** are an older version than the pages of #704.
> - **The first measurement (step 0.2a) was made.** #765 reports it, with a draft of an implementation plan: 13 of 14
>   first-part steps build and pass, above the half that decision 18 proposes.

[Decision](#decision-requested) · [Goal](#the-goal-that-this-serves) · [Why build](#why-build-and-not-reuse) · [What exists](#what-exists-and-what-it-has-shown) ·
[Four reviews](#what-four-reviews-taught) · [Start here](#for-the-session-that-builds-this-start-here) · [Design](#the-design-as-rules) · [Two ways to repair](#the-two-ways-to-repair) · [Contract with the Agent](#the-contract-with-the-agent) · [Framework](#what-the-remediation-framework-needs-for-java) ·
[Go code](#the-go-code) · [Proof](#how-it-will-be-proven) · [Validation](#how-the-whole-is-validated-audit-and-the-agent-together) · [Plan](#the-implementation-plan-in-outline) ·
[Limits and risks](#what-it-will-not-do-and-risks) · [Five questions](#the-five-questions) ·
[Owner decisions](#decisions-for-the-owner) · [Sources](#sources)

Beside this page: [the remediation plan as a page for the owner](remediation-plan-for-the-owner.md) and
[how the framework's documents are organized](remediation-framework-documents.md), both for every ecosystem.
Earlier pages: the [proposal for Java](audit-java.md), [every capability](audit-java-capabilities.md), the
[results of step 0](../evaluation/audit-java-step-0.md). The work that this page rests on came in with pull
requests of `zazzcode/zazzles` that are merged into `stage` since 2026-12-26. They are named by number: #691 (the
plan of phase 1), #701, #706, #707, #712, #723 and #728 (the audit slices 37a to 37f) and #719 (the Agent reads a
Maven run). #704 (the plan pages for recommendations, with four review passes) is open and not merged. Raw outputs are under `<container>/_test-findings/`.

## Decision requested

1. **Build the upgrade planner for Java in Zazzles, in Go, in the repository.** No free, maintained tool gives
   what the remediation Agent needs ([why](#why-build-and-not-reuse)).
2. **What it gives the Agent:** for a Maven project, a plan in two parts. Each step is a list of exact edits of
   `pom.xml` files, with what it clears, what else it moves, and what the project must look like after it. The
   Agent applies a step without searching, checks it, and can stop after any step of the first part.
3. **What it costs:** one phase outside the repository that closes five open points and measures a corpus of
   the 25 projects that exist and at least ten new ones, with an owner checkpoint at its end. Then six slices
   in Audit, about 150 counted files, and three for comparing two runs and for the Agent, about 40. The
   numbers are estimates. They leave out the four improvements, the smallest part of the Java runtime that a
   migration needs, and the rounds with the Agent and their reviews.
4. **What it does not promise:** that the application compiles or runs after a step. A plan says what POMs
   state and what Maven resolves, and it says so at its head.
5. **Two ways to repair are planned for:** an upgrade alone, and an upgrade with code changes. The plan says
   which one it expects for a step; the Agent's trial with the project's build and tests decides
   ([the two ways](#the-two-ways-to-repair)).
6. **The search does not move into the repository until a gate passes** that four reviews have shown to be
   necessary: real Maven on a larger corpus, and an independent review that finds no flaw of a new kind
   ([gates](#how-it-will-be-proven)).

## For the session that builds this: start here

This page is long. The critical path is short:

1. **Read** the [decision](#decision-requested), [the two ways to repair](#the-two-ways-to-repair),
   [the workflow](#the-workflow-two-option-stacks-from-one-base) and
   [the decisions for the owner](#decisions-for-the-owner). The workflow section is the one that binds; where
   another section tells the Agent's steps in short, the workflow section is right.
2. **Two decisions are made** (2026-12-26): the plan's two parts are two option stacks from one base, and
   fixes are grouped into pull requests under 50 files (decisions 15 and 13). **Get two more before any
   design:** whether the smallest part of the Java runtime is in scope (decision 17), and what result of the
   first measurement reshapes the work (decision 18). *Since then decision 17 was answered with yes, and the
   measurement of point 3 was made: see the note at the top.*
3. **Run this first,** with the owner's word for the downloads: build the three samples as they are with real
   Maven, then apply the steps of their first parts that the prototype already found, and build and test each
   (step 0.2a). It says whether the samples build at all, and how often an upgrade alone holds.
4. **Then walk the shortest sample by hand,** WebGoat with its three steps, from the Audit run to local
   drafts. It tests the record, the draft card and the container before anything is designed.

An independent review read this page on 2026-12-26 (Opus, read-only). Its findings are worked in. What it
could not check is under [sources](#sources).

## The goal that this serves

Zazzles does not stop at naming a vulnerable package, an unmaintained one or a runtime past its end of life.
The goal is a repaired application: the dependency is updated, the code that the update needs is changed,
and the application is shown to work as before ([remediation philosophy](../../docs/philosophy.md)). The
ecosystem's tools are used wherever they give a reliable result. Zazzles builds what the Agent still lacks.

| Step | Who does it for Java | State |
|---|---|---|
| Find the packages and their advisories | OSV-Scanner and OSV's data, on an inventory that Audit resolves from the POM files | Built: #706 to #728 |
| Say which changes repair them, in which order, and what each one moves | **The planner of this proposal** | Prototype; not in the repository |
| Make the changes, with the code changes that a new major line needs | The remediation Agent, in a trial, as for Node today | The framework exists; it reads a Maven run (#719) and holds planning until a plan exists |
| Show that the application still works | The Agent's trial: the project's own build and tests with real Maven, a fresh Audit run, `audit compare`, the behaviour checks of the framework | The framework exists. `audit compare` for Maven is slice 39a |

The same goal needs four more things for Java that are not part of this proposal. They are smaller, and each
is a list that the Agent acts on, not a search:

| Missing for Java | What it takes | Size |
|---|---|---|
| The Java version and its end of support, as a runtime finding | **Built since (#803),** without the vendor and its end date: see the note at the top. Was: a Java schedule in the saved runtime snapshot. The resolver already reads the Java level of a project | Small |
| The age of a package and whether it is still maintained | A reader of Maven Central's release times in the freshness code, beside the one for npm. The resolver already lists releases and times | Medium |
| Support dates of frameworks, such as a Spring Boot line | A saved snapshot of support dates and a rule from a Maven coordinate to a product | Medium; the rule needs a design |
| The age of a fix target: no target younger than 24 hours without a warning | **Built since (#759):** see the note at the top. Was: a publish time for each release in the saved inventory, and the mark in the report and the digest ([a fix that is younger than 24 hours](#a-fix-that-is-younger-than-24-hours)) | Small; do it before the planner |

The plan should take them in when they exist: a target on a line that loses support within a year is a reason
to look at the next line, as the framework already says for other ecosystems.

## Why build and not reuse

The owner's rule is not to recreate what a maintained free tool does. This section must earn the exception.

**What the Agent needs from a plan,** in one sentence: a set of edits for this project that was checked
against this project's whole resolution, with what was not checked said plainly, saved so that it replays
without network, and made without running the project's build.

| Candidate | What it does | What it does not do for this contract | How we know |
|---|---|---|---|
| `osv-scanner fix` | For a `pom.xml`, proposes patches. On verademo it took 286 s and gave one patch: `tomcat-embed-core` managed at 9.0.124, which clears 45 of 162 advisories. 8 requests to OSV failed. It wrote a `dependencyManagement` block into the file | It gave one change where our prototype finds nine steps inside the major line. It pins a version without asking what the libraries that use the package ask for; that is what our reviews call a forced change. It gives no saved record to replay. It writes the target | **Measured** in [step 0](../evaluation/audit-java-step-0.md#osv-scanner-fix). That the command is marked experimental, and that it reads the graph from deps.dev, is general knowledge: **verify** |
| Renovate, Dependabot | Raise declared versions, properties and parents, and open pull requests | They do not resolve the project's graph for Maven, so they do not say which vulnerable copy a raise clears or what else it moves. They are a bot or a service, not a library that Audit can call offline | General knowledge: **verify**. Not measured in this work |
| OpenRewrite | Recipes that change `pom.xml` files and also source code, such as a migration of a framework | It runs through Maven or Gradle, and Audit never runs either: a build runs code of the repository. A recipe is written for one migration by hand; it is not a search over this project's advisories | General knowledge: **verify** |
| Maven's `versions` plugin | Sets a version, a property or a parent to a newer release | It needs a Maven run. It does not know advisories, and does not check a set of changes together | General knowledge: **verify** |
| Maven's `enforcer` plugin, `requireUpperBoundDeps` | Fails a build when a package is below what a library asks for | It needs a Maven run, and it judges a project, not a change. **Its idea is our fit rule,** made relative to the project before the change | General knowledge of the rule; the relative form is **measured** here |

**What the building session checks first,** in half a day and before any code: the current state of
`osv-scanner fix` on the three samples, and whether any of the tools above has gained a mode that plans a set
of changes against a resolved graph without a build. If one has, this proposal is reopened.

**What Zazzles reuses, and keeps reusing:**

| Reused | For |
|---|---|
| OSV's data and API | Every advisory. Audit writes no advisory of its own |
| OSV-Scanner | Detection, on an inventory that Audit writes (#712) |
| Maven Central's POMs and `maven-metadata.xml` | What a library asks for, and which releases exist |
| `deps.dev/util/maven` | The types of a POM. The resolution itself is Audit's own since #706, because the library's resolver differed from Maven on real projects |
| Maven itself, offline, in a container | The test oracle. Every claim about what Maven does is a saved result of real Maven |
| Audit's own engine | The records, the route order, the digest, the reports, the queries, the Agent's gates |

### Where the ecosystem's tools still do the work

"No build run" binds Audit, not the whole remediation. Audit plans from files, because it runs on any
repository and a build runs that repository's code. The remediation Agent works differently: its coding agent
prepares each change as a trial in an isolated environment that the owner trusts, and a reviewer checks the
trial ([how it works](../../docs/agent/how-it-works.md)). In that trial the project's own build can run. So
the tools that need a build have a place, after the plan and not instead of it:

| Tool | Where it runs | What it does there | State |
|---|---|---|---|
| Maven itself (`dependency:tree`, compile, the tests) | The Agent's trial of a step | Confirms that the changed project resolves to what the plan's row says, and that it still builds and passes its tests. This is the check that a plan cannot make | **Proposed.** The Agent's rules for Java trials are not written; they need the owner's approval |
| Maven's `enforcer` plugin, `requireUpperBoundDeps` | The same trial | A second opinion on fit, from Maven's own rule | **Proposed; verify** what it reports on our measured plans |
| OpenRewrite recipes | The trial of a step of the second part, the migration | Changes the source code that a jump across a major line needs, such as a move from `javax` to `jakarta` or a new major line of a framework. The plan says which versions; a recipe changes the code for them | **Proposed; verify** which recipes exist and what they cover. General knowledge, not measured here |
| The compiler's errors, and the JDK's `jdeps` | The trial of any step | Name the file and the line of an API that is gone, without Audit downloading archives. This may make [improvement 3](#3-the-api-difference-against-the-projects-imports) unnecessary | **Proposed; verify** what `jdeps` covers |
| Maven's `dependency:analyze` | The trial, before the upgrades | A hint for packages that nothing uses. Java has no usage scan, and the framework removes unused packages before it upgrades | **Proposed; verify** how reliable it is |
| Real Maven, offline, in a container | Our own tests | The oracle for the resolver and for every measured plan | **Measured** |

What follows for the design: the plan's row for a step that crosses a major line names the packages and the
versions on both sides, so that a person or the Agent can look for a recipe. And gate B, before the Agent may
act on a plan, includes a trial with real Maven for every step it applies.

## What exists and what it has shown

Everything in this section is measured, and each number names its source.

**The resolver agrees with real Maven.** Audit resolves a `pom.xml` in process, as Maven 3.9.12 does (#706).

| Set | Modules | Equal | Both fail | Maven refuses, the resolver reads | The resolver fails, Maven builds | Different without a word |
|---|---:|---:|---:|---:|---:|---:|
| Saved sets, compared by the tests, at the final head | 5,277 | 4,726 | 104 | 339 | 0 | 0 |
| The builder's random projects, at the head before the last round | 14,545 | 14,473 | 72 | 0 | 0 | 0 |
| The second, third and fourth reviewers' generators | 37,797 | 37,013 | 733 | 50 | 0 | 0 |
| The fifth reviewer's generator, at the final head | 1,950 | 1,919 | 30 | 1 | 0 | 0 |

- Source: the description of #706 and its last comment. Five generators of different designs, four of them
  written by reviewers. 108 more modules differ on record, behind a stated limit or because the resolver keeps
  what Maven drops. One module of the fourth reviewer's generator differs too: a package that relocates to itself.
- **Not run again at the final head:** the builder's random projects and the second and third reviewers'
  generators, 42,580 modules. Their files were deleted before the last round of the resolver. They passed at
  the head before it. The fourth reviewer's generator (9,762 of the 37,797) was run again and passed.
- The three samples equal Maven's own trees: verademo 78 packages, WebGoat 243, BenchmarkJava 132 (#712).

**The resolver can say where a version is written, and try a change.** `Explain` names, for each package, the
value of the project that sets its version. `Apply` changes one value in the files in memory. `Edge.Asked` is
what a library asks for before the project's management replaces it. Eleven cases with their edits equal real
Maven (#706).

**The prototype of the search gives plans that hold against real Maven.** Seven projects, searched live on
2026-12-26. Source: `<container>/_test-findings/audit-38-cases/out-two-parts/README.md`.

| Project | Vulnerable packages | First part: cleared (steps, changes) | Second part: cleared in all; only there | Left with a forced route | Left without a route | Trials | Seconds, live |
|---|---:|---|---|---:|---:|---:|---:|
| verademo | 33 | 13 (9, 11) | 25; 12 | 6 | 2 | 166 | 116 |
| WebGoat | 3 | 3 (3, 3) | none | 0 | 0 | 7 | 12 |
| BenchmarkJava | 15 | 3 (2, 9) | 11; 8 | 0 | 4 | 42 | 27 |
| `boot27` | 20 | 5 (3, 3) | 20; 15 | 0 | 0 | 41 | 27 |
| `scala` | 2 | 2 (1, 3) | none | 0 | 0 | 8 | 3 |
| `guice` | 1 | 0 | none | 1 | 0 | 3 | 3 |
| `netty2` | 10 | 9 (3, 9) | none | 1 | 0 | 44 | 15 |

| Check | Result | Source |
|---|---|---|
| Each part made from its saved rows alone, resolved, compared with the look of the part | Equal for all 20 parts | The same page |
| Real Maven 3.9.12, in a container without network, on each changed project | All 15 different changed projects build; of 1,164 packages none differs | The same page |
| Replay of 24 saved plans from their records, twice | Equal bytes | The same page |
| 22 saved plans read by the fourth reviewer: a cleared package still affected, or a new misfit in a part | None | The fourth review, on #704 |

**What the prototype is:** about 3,100 lines of Go and 2,450 lines of tests, in
`<container>/_test-findings/audit-38-prototype/38-proto/` (`mavenplan/`, and three additions to the resolver that
are not on a branch). It asks OSV with a client of its
own. It has no digest, no report and no record in `remediation.json`.

## What four reviews taught

The plan pages of #704 were reviewed four times by independent reviewers, each with projects of its own and
real Maven or live searches. **Each pass found a flaw of another kind.**

| Pass | The worst finding | What it taught | State |
|---:|---|---|---|
| 1 | A property that an import inside a parent of the registry reads was missed. A 2004 snapshot, `20040902.021138`, was recommended as the fix for `dom4j` 1.6.1 | Where a version is written must be read from the files, case by case with real Maven. A release must never be older than the one in use | Built in the resolver and in the facts |
| 2 | A plan "cleared 30 of 33" with `spring-boot` 3.0.0 pinned beside `spring-boot-autoconfigure` 4.0.7, which asks for 4.0.7. And the row of a pin lacked the scope and the exclusions that the entry needs | A plan must not contradict itself. **The fit rule:** no step leaves a library with less than it asks for. A row is the whole edit | Built and measured |
| 3 | The reader got only a plan whose first step is a migration, Spring Boot 2.3 to 4.2. The nine small steps were found and thrown away. And a step can fit and still be broken: a family over several groups, an API that moved from `javax` to `jakarta` | **Two parts:** what stays inside the major line, and what crosses it. **The honest claim:** the plan says at its head what it read and what it does not see | Built and measured |
| 4 | The second part disappears for a Spring Boot project that has `spring-boot-starter-test`: Spring Boot's own released set of versions holds misfits, and the search refuses every release for them. The same cause refuses Guava above what Guice asks for, which most teams do on purpose | **The fit rule asks the wrong question.** It asks "does a library get less than it asks for". It must ask "who set this version" | **Open.** Five points, listed in the plan below |

**What the pattern means for how to build.** What the search prints as a step is well checked: no reviewer
found a false "cleared". What it leaves out, and what it shows first, was wrong four times, each time on a
project shape that the measurement did not have. Three samples are too few, and all three are alike. So:

- The search is developed against **a larger corpus with real Maven**, chosen by rule and not by hand.
- **Adversarial review comes before the design is frozen** in specifications and slices, not after.
- The parts that held in every review move first: the resolver's facts, the copies, the advisory facts, the
  rows. The search moves last, behind a gate.

## The design, as rules

Each rule is one sentence, then why, then the evidence. **Status:** *measured* means built in the prototype and
measured on the seven projects with real Maven; *built* means built there with tests only; *proposed* means not
built.

| # | Rule | Why | Evidence | Status |
|---:|---|---|---|---|
| 1 | **A change is one value in one file:** a declared version, a managed version, the version of a parent or an import, or a property; raised, or added | A POM has four places for a version, and the format is closed. A reader can make such a change by hand | Eleven cases equal Maven; every row of 20 parts rebuilds its part | Measured |
| 2 | **Every candidate is tried:** the change is made in the files in memory, the project is resolved again, and what moved is read off. No code says what a change will do | Seven behaviours of Maven surprised us in small cases: a managed version that moves one package and leaves its sibling, a property that moves nothing under an import. A rule would have to get each right | The cases of #706; 311 trials for seven projects | Measured |
| 3 | **A plan claims only what was checked, and says at its head what it does not see:** that the project compiles or runs; a family of packages over several groups; an API that moved to another name | Review 3 read the sources: verademo imports `javax.servlet`, and after the migration nothing provides it. No rule without a name of a family sees that | The claim is in the record and in the text of every plan | Measured |
| 4 | **A plan has two parts, each a whole plan for the project as it is.** The first writes no value across a major line. The second is searched when the first leaves a vulnerable package; it begins with the raises that cross a major line | A team must get what it can do today. Measured: a second part on top of the first clears 0 of verademo's 20 left, because the first part's properties hold packages where the parent's raise needs them higher | The table above; `-after-first-part` in the records | Measured |
| 5 | **Each step of a part stands on those before it and clears something,** and each part is resolved once more as a whole | So a part can be stopped after any step, and two changes cannot undo each other unseen | 20 parts confirmed by their own look | Measured |
| 6 | **A step of the first part that moves a package across a major line says so,** and the head counts such steps | A minor raise of a parent moved H2 from 1.4 to 2.1 in a reviewer's project; H2 2 does not open the files of 1.4. "Inside the major line" was true of what the step writes, not of what it moves | Review 4, finding 2 | Proposed |
| 7 | **Fit: an edge fits when the library gets the version it asks for, or a higher one in the same major line.** A step may not add a misfit or make one larger. Three kinds: below, across a major line, apart from a package of its own release | It is `requireUpperBoundDeps`, made relative: the samples start with 5, 10 and 64 misfits | No plan of 22 ends with a new or larger misfit | Measured |
| 8 | **Who set this version** decides what a misfit does. Each package's version traces to one value of the project: its own declaration, pin or property, or the parent, import or library that brings it. **A misfit whose two ends trace to one and the same value is that publisher's own set: it is named and counted, not refused. A misfit whose ends trace to two values is the project's: the step is completed or refused** | Spring Boot 4.2.1 itself holds `hamcrest` 3.0 where `awaitility` asks for 2.1. A plan must not lose the migration for what the publisher released. A pin of the project against what a library asks is another thing, and stays refused | Review 4: with such misfits ignored on a parent, three projects got a second part that clears 19 of 19, 23 of 23 and 26 of 26. That experiment was crude; the rule here is not run | Proposed. [What must be measured](#the-fit-rule-revised) |
| 9 | **A candidate is completed before it is judged.** A declaration that lost its version gets the one it had; a package held below is set to what is asked; of two that are apart, the lower follows. At most sixteen companions; in the first part none crosses a major line | It is what a person does. Each companion is read off the trial | BenchmarkJava's step has seven; verademo's migration has three | Measured |
| 10 | **A value of the project that blocks a raise is named, and can be taken back.** When a raise is refused for any reason, it is tried once more without the project's values that override what the raised parent or import manages. If that works, the step holds those removals | After the first part is merged, a new run found no migration: `jackson-bom.version` made every Boot 4 fail to resolve, `tomcat.version` held Tomcat below. Nothing named the property | Review 4, findings 3 and 4; three one-property projects | Proposed |
| 11 | **A forced change, one that clears and does not fit, is never a step.** It is shown with the copy in full: what it would clear, what it would hold below what, how far the search looked. As an option of the run, forced changes follow each part and are counted apart | Counting such a pin as cleared gave the contradiction of review 2. Hiding it loses the only fix for Guava under Guice | With the option, verademo reaches 31 of 33 and its misfits go from 5 to 23 | Measured; the option in the product is proposed |
| 12 | **The target of a value** is, of the releases that clear, do no harm and fit, the one that leaves the fewest advisories, then the fewest misfits, then the lowest. Not every release is tried: the newest, the lowest, halving, steps that double; six refusals end it | "The lowest that clears" left one family at two versions and misfits that a higher release ends | Against that rule: verademo's parent 2.7.17 and not 2.4.11; 311 trials and not 337 | Measured |
| 13 | **Of releases that leave the same, the newest patch of the lowest minor line.** And where the newest release clears nothing, lower ones are looked at before the value is given up | The built rule stops at 2.7.17 where 2.7.18 exists. One newer release with a late advisory changed a plan in a reviewer's test | Review 4, finding 6 | Proposed |
| 14 | **Three bounds end a search:** trials, seconds, documents. A search that ends in the first part gives the steps so far; one that ends in the second gives the whole first part and no second. The plan says where it stopped | A plan cut short must not look complete | The most used was 166 trials, 1,713 documents, 116 s live, on a busy computer | Measured. The time bound is proposed: the product asks OSV in another way |
| 15 | **Deciding is apart from observing.** Every answer that a search asked for is saved; a replay decides again from the record and resolves nothing | A saved run must give its own plan again, without network and without the checkout | 24 plans, twice, equal bytes | Measured |
| 16 | **Privacy.** Maven Central gets POM and release-list requests for public coordinates. OSV gets names of packages that Maven Central holds. A module of the project at its own version is asked of neither. A project with a package that Maven Central does not hold gets no search | A name that Maven Central does not hold is no public name | The fourth reviewer's test of the request paths | Built |
| 17 | **The minimum age of a release holds for Maven as for npm, pnpm and Yarn.** A release that is younger than the floor, 24 hours unless the project or the run sets more, is not a step's target by default. The plan takes an older release that clears, where one exists, and names the younger one with its publish time. A young release is never lost: it stands in the list "Fixes too new to install" with the time when it can be used, and the record says which advisories only it closes. The same holds for a step that brings in a new package that is too young | A release of the last hours can be harmful, and nobody has noticed yet. But the fix for a weakness that attackers already use can be that release, so the Agent must be able to offer it, marked ([the rule in full](#a-fix-that-is-younger-than-24-hours)) | Audit does this for npm, pnpm and Yarn ([release age](../../docs/audit/reference/rules/candidates.md#release-age)). The older plan pages had the same rule for Maven. A property test over the corpus: no target and no moved package is younger than the floor, and every young release that clears is in the list | **Proposed for Maven.** It fell out of the first draft of this page. Rule 12 tries the newest release first, so without it a plan can name a release of the last hour |

### The fit rule, revised

Rule 8 is the one rule that changes what a plan accepts, and it is not built. Before it is accepted:

| Measure | On | It must show |
|---|---|---|
| Spring Boot projects with `spring-boot-starter-test`, and with `spring-boot-starter-data-jpa` | The fourth reviewer's five projects, and the corpus | Each gets its migration as a second part, with the publisher's misfits named |
| The contradiction of review 2 | Its test, and verademo | Still refused: two pins of the project against each other trace to two values |
| How many misfits are named on one step | The corpus | A number that a row can carry. If it is hundreds, the row shows the count and the first few |
| A raise of a declared library that brings its own tree, such as verademo's SAML library from 1.8 to 26 | verademo | What the plan then says, read by a person: is a step with its publisher's misfits named a step that we want to show |
| Two publishers' sets that the project combines: a parent and an import | The corpus | Whether "two values" is too strict there, and what a companion does |

**The stop rule was reached.** The design principles say: when a third review finds one more form of the
same problem, change the approach. Reviews 2, 3 and 4 each found a form in which fit is wrong. So rule 8 must
be a change of approach and not a fourth repair, and this page must argue it:

- The rule before asked "does a library get less than it asks for". Each review found a case where the answer
  was right and the conclusion wrong. Rule 8 asks another question, "who set this version", and no longer
  judges a publisher's released set.
- That argument is not proven. Rule 8 already has open cases: two publishers' sets in one project, and one
  step with hundreds of misfits.

**So the simpler rule is run beside it on the corpus:** every misfit is named, and a step is refused only for
a contradiction between two values that the plan itself writes. Rule 8 is taken only if it gives better plans
there. If one more review finds a flaw in fit, the simpler rule stays and fit is no longer a reason to refuse.

## The two ways to repair

A vulnerable Java dependency is repaired in one of two ways, and the plan and the Agent must handle both:

| Way | What changes | Who can know it |
|---|---|---|
| **An upgrade alone** | Values in `pom.xml` files. The application's code stays as it is | The plan expects it. The trial shows it: the project compiles and its tests pass |
| **An upgrade with code changes** | The same values, and the code that calls an API that changed, moved or is gone | The plan can only say that it is likely. The trial shows it: the compiler names the places |

A third case is neither: no release clears the advisory. The framework already has a way for it,
[replace the used part or the library](../../agent/assets/remediate/references/substitution.md), and this
proposal adds nothing to it.

**This is not special to Java.** For npm, Python and PHP the plan also comes from files, and the Agent's trial
installs, builds and tests. What is special to Maven is how versions are chosen: one copy of a package for the
whole application, no lockfile, and one value of a parent or a BOM that moves dozens of packages. A compiled
language helps here: an API that is gone fails the build, where a script would fail only when the line runs.

**This section is the part of the proposal to iterate on.** Most of it is proposed and not measured.

### Who decides which way a step goes

The plan gives a first answer from facts that it can read. The trial gives the final answer.

| Sign that code must change | Where the planner reads it | Status |
|---|---|---|
| The step writes a value across a major line, or moves a package across one | The resolution before and after the step | Built in the prototype |
| The target needs a newer Java than the project builds for | The project's Java level is read by the resolver. The level that a release needs would be read from its published archive | **Proposed; verify** how reliably an archive says it |
| The API of the old and the new release differs in something that the project's code imports | A comparison of the two published archives, and the imports in the project's sources. Free tools compare two archives; Audit has no usage scan for Java yet | **Proposed; verify** the tools. General knowledge, not measured |
| The package moved to other coordinates or another namespace, such as `javax` to `jakarta` | A relocation in the POM is read by the resolver. A move of a namespace is not seen | A stated limit of every plan |

A step without any of these signs is expected to be an upgrade alone. It is still tried.

### What the Agent does on each way

**An upgrade alone,** for each step of the first part:

1. Apply the step's rows. Run Audit again: the packages give the step's digest, and `audit compare` names
   the copies that the step clears.
2. Try it with the project's own build: Maven resolves, the project compiles, the tests run.
3. All pass: one commit for the step, in the pull request of its group, with the evidence.
4. The build or a test fails: the step is not an upgrade alone. The Agent either takes it as an upgrade with
   code changes, or tells the planner that this target failed and takes the next plan
   ([below](#what-the-planner-can-do-before-the-agent-starts)).

**An upgrade with code changes,** for a step of the second part, and for a step of the first part that failed
its trial:

1. Choose the version, as the framework says for
   [a row that crosses a major version](../../agent/assets/remediate/references/strategy.md#choose-the-major-version-before-you-build-the-stack):
   support, findings, and the breaking changes matched against the callers in this repository.
2. Try it in a separate checkout. The compiler's errors are the list of work.
3. Where a tested recipe exists for the change, use it in the trial; else change the callers by hand. Which
   recipes exist is **not verified** ([tools](#where-the-ecosystems-tools-still-do-the-work)).
4. Write the design in the target repository and make the code changes as a
   [caller migration](../../agent/assets/remediate/references/migration.md).
5. Show the behavior before and after, as the framework says for
   [every change](../../agent/assets/remediate/references/behavior.md).
6. The draft pull request is the owner's gate. The Agent does not merge it.

Both ways end the same: a fresh Audit run and the comparison show what was cleared, and the build and the
tests show that the application still works.

### A migration often needs a newer Java first

The measured second parts raise Spring Boot to its fourth major line. The declared Java of the samples is
known from [step 0](../evaluation/audit-java-step-0.md#the-java-version): verademo 1.8, WebGoat 25,
BenchmarkJava 8. That the new lines need Java 17 or later is general knowledge and **not verified**. If it
holds, both samples that have a second part need a Java upgrade before their migration, and the framework's
rule is the same as for an end-of-life runtime: the runtime moves first.

The full runtime finding for Java, with a schedule of support dates, is outside this proposal. But a
migration cannot be proven without its smallest part. So this proposal takes in, as decision 17:

- the Java that the project declares, and the Java that a step's packages need
  ([improvement 1](#1-the-java-level-of-a-target));
- a row before the migration that says "raise Java to N first", in the record's existing class for a runtime
  that must change first;
- in the card: where the level is written, in the `pom.xml`, in a Dockerfile and in CI, and that the Agent
  changes all three in one draft.

Without it, migrations are held, and the plan says so.

**What a migration can be expected to reach.** verademo has 14 imports of `javax.servlet`; that is work for
one draft. BenchmarkJava has 13,729, and its own `pom.xml` warns that a newer Hibernate breaks its code
(review 3). Its expected result is a reported hold with the size of the move, not a finished migration.

### What the planner can do before the Agent starts

Each of these makes the sequence better without a build. All run in Go, from files and published data.

| Improvement | What the Agent gains | Status |
|---|---|---|
| Order by risk: the steps inside the major line first, the migration apart, a step that moves packages across a major line marked | It starts with what is expected to be an upgrade alone | In the design: rules of [the two parts](#the-design-as-rules) |
| The Java level of a target, checked against the project's | A step that cannot compile on the project's Java is not offered as an upgrade alone | **Proposed**, as above |
| Which later steps still hold when a step fails | The chain does not end at the first failure: the Agent goes on with the steps that do not need the failed one | **Proposed.** The prototype orders the steps of a part; it does not say which hold without another |
| The API difference against the project's imports | The Agent knows before the first build which steps need code changes, and where | **Proposed; verify.** Build it only if the measurement below shows the need |
| "This target failed" as an input of a run | When a trial fails, the planner leaves that target out and gives the next plan. The Agent does not search for a version itself | **Proposed.** Small: one more reason to pass over a release, saved in the record |

### The four improvements in detail

These are written for the session that makes the implementation plan. Each has what it must answer, what it
reads, a way to build it, what must be researched first, how it is tested on the samples, and where it is
built. **None is built or measured.** "Research first" lists what this page does not know.

#### 1. The Java level of a target

| | |
|---|---|
| **Must answer** | For each step: the lowest Java that the project needs after the step, and whether that is above the Java the project builds for |
| **Reads** | The project's Java level, which the resolver reads from `maven.compiler.release`, `maven.compiler.target` and `java.version`. For each package that the step writes or moves: the level that its new release needs |
| **A way to build it** | Every compiled class starts with a version number that names the lowest Java that can load it. Read that number from the classes of the published archive, without the classes below `META-INF/versions/` and without `module-info.class`, which are often newer than the rest. For each package that the step writes or moves, compare the level of its new release with the level of its release before the step. A step is marked when one of them rises above the Java that the project declares. A package that was already above it before the step does not mark the step. The answers are saved with the run, so that a replay needs no network |
| **The result** | A step that needs a newer Java is not offered as an upgrade alone. The record already has a class of row for a runtime that must change first (`runtime-prerequisite`); the step would stand behind such a row. A package without classes, such as a BOM, says nothing, and the plan says "unknown", not "fits" |
| **What it cannot say** | That the code runs. The number says which Java can load the class, not which behavior changed. And three Javas are apart: the level that the project declares, the Java that builds it, and the Java that runs it. Only the first is in the files; the record names the other two as unknown unless the trial reports them |

**Research first:**

- Audit downloads POM files and lists of versions today, and no archive. Can the number be read without the
  whole archive, by asking Maven Central for a part of the file? If not: how many megabytes does a plan of
  verademo cost, and is a bound needed?
- Do libraries that are built with Gradle publish the Java level in a small file beside the POM, and how many
  of the packages in the samples have it? It would save the download.
- Is the highest number over all classes right, or do some archives hold a few newer classes that are used
  only on a newer Java?
- How does the `runtime-prerequisite` row work for Node today, and does a Java row fit it without a new kind?
  This needs the Java schedule of the runtime findings, which was not built then and is built since (#803), without the vendor
  ([the goal](#the-goal-that-this-serves)).

**Test on the samples:** verademo declares Java 1.8 and its migration raises Spring Boot across two major
lines, so its second part must stand behind a Java row. WebGoat declares Java 25, so no step may be marked.
Then the check against the truth of the first measurement: every step that failed because of the Java level
was marked. Marked steps that built all the same are counted, not forbidden: a class that is too new breaks
the build only when the compiler loads it, and a package that is used only at run time can be too new while
the project compiles.

**Built in:** a small slice after 38c, which gives the facts of a release. It is built only if the first
measurement shows failures that it would have told, like the API difference. Slice 38d reserves the field of
the row either way.

#### 2. Which later steps still hold when a step fails

| | |
|---|---|
| **Must answer** | When step k of a chain fails its trial: which later steps can go on without it |
| **Reads** | Nothing new: the files, the resolver and the facts that the search already has |
| **A way to build it** | By trial, as everything in the search. For each later step: apply it to the project with the steps before k and without k. It holds when it resolves, clears the same copies and adds no misfit. That is one trial for each later step, made when the plan is made, so the answer is in the record before the Agent needs it |
| **The result** | Each step carries the later steps that hold without it, with their digests for that state. The Agent goes on with those and reports the rest as waiting for the failed step |
| **What it cannot say** | Which set of steps a step needs. That takes trials of subsets and is not proposed. Nor that the code of two steps does not meet |

**Why not "independent steps" as separate drafts.** The first draft of this page proposed to mark steps that
stand alone and to open them as sibling drafts from the base. The review showed three reasons against it:

- All three Maven samples have one `pom.xml`. The framework prefers sequential layers where drafts share a
  file, and sibling drafts would edit the same lines.
- The owner wants each step to build on the one before.
- The words `dependent` and `independent` already mean something else in the framework. An action is
  `dependent` when it names a prerequisite, which today is the move of the runtime
  (`agent/internal/intake/recommendations.go`). A Maven step needs other field names.

**Research first:**

- How many more trials does this cost on verademo's nine steps and on the largest plan of the corpus, and
  does it stay inside the bounds of a search?
- Steps that write the same value twice exist: verademo's plan writes `commons-io` in steps 2 and 6. Should
  steps that share a value or a companion be one review unit?

**Test on the samples:** for one step of verademo's first part, real Maven builds the project without it and
with each later step that the record says holds; its tree gives the digest that the record names for that
state. A property test over the corpus: a step that is said to hold without k reads no value that k wrote.

**Built in:** the search, 38e, with the fields of the record reserved in 38d and the Agent's use in 39b.

#### 3. The API difference against the project's imports

| | |
|---|---|
| **Must answer** | For each step: which classes that the project's code names are gone or have moved in the new releases, and in which source files |
| **Reads** | The names of the classes in the old and the new archive of every package that the step moves. The `import` lines of the project's sources |
| **A way to build it** | At the level of classes only. The list of the names in an archive is its table of contents; no class must be unpacked. A class that the old archive has and the new one has not is gone or moved. The project's `import` lines say which classes it names, and the archives of the look before the step say which package each class comes from. Where they meet, the step has a sign, with the file and the line |
| **The result** | A step with a sign is expected to need code changes, and the row lists the classes and the files. A step without a sign says "no sign found", never "no code change needed" |
| **What it cannot say** | A method that changed while its class stayed. A class that is named in a configuration file or by reflection. A change of behavior behind the same API. For these the compiler and the tests remain |

**Why only classes:** to know which method a line calls, the types must be resolved, and that is the work of
a compiler. The trial has one. Free tools compare two archives method by method, but they run on Java, and
they would run in the Agent's trial and not in Audit; this is general knowledge and **not verified**.

**Research first:**

- **Is it worth building at all?** Step 0.5b measures how many steps fail to compile. This improvement is
  built only if it would have told a failure that was measured.
- The repository already reads Java sources for Code Scan with a parser that needs a C compiler to build.
  Audit is built without one. Is a scan of `import` lines enough, with star imports and static imports, or
  must Audit read Java another way? What about Kotlin and other languages of a Maven project?
- The same question as for the Java level: can a table of contents be read without the whole archive?
- A class can be in two packages of one project. Which one counts? Maven takes the first on its class path,
  and the resolver knows that order.
- The other ecosystems have a scan of what the code uses. How does it work, and is this the Java part of the
  same rule or something new? One rule for every language is the principle.

**Test on the samples:** the third review read verademo's sources and found that they import an API under
`javax` that is gone after the migration. The sign must name those classes and files for the second part of
verademo, and name nothing for its first part where the steps compile. Then the check against the truth of
step 0.5b: of the steps that failed to compile, how many had a sign; of the steps with a sign, how many
compiled. Both numbers go into the record of the measurement.

**Built in:** a slice of its own after 38e, only when the measurement shows the need. Its size is not
estimated.

#### 4. "This target failed" as an input

| | |
|---|---|
| **Must answer** | Given the project and a list of targets that failed a trial: the next plan, decided the same way every time, with the failed targets named |
| **Reads** | A list that the Agent or a person writes: the value (file, section, name), the version that failed, the reason (does not compile, a test fails, behavior changed, the owner's decision), and where the evidence is |
| **A way to build it** | One more reason to pass over a release. The search already passes over releases: a pre-release, another flavour, and for the other ecosystems a release that is younger than the minimum age. A failed target is passed over the same way, and the target rule takes the next: fewest advisories left, then fewest misfits, then the lowest. The list is saved with the run, so that a replay gives the same bytes |
| **The result** | The head of the plan says how many targets were passed over because of a report, and each row that took another target says so. When every release that clears is on the list, the copy is left open with that reason, and the Agent reports a hold |
| **What it cannot say** | That the next target works. It is tried like the first |

**How the Agent uses it:** the drafts below the failed step stay. The framework keeps one plan for a stack
and changes only the row whose trial fails
([keep one plan](../../agent/assets/remediate/references/dependencies.md#keep-one-plan-for-the-stack)). So
the later rows that still hold without the failed step stay as they are
([improvement 2](#2-which-later-steps-still-hold-when-a-step-fails)), and only the failed step gets a new
target from a run with the list. The Agent writes an entry only from a recorded trial, never from a guess.

**Three limits that the first draft of this page did not have:**

- **A bound on the tries.** The next patch often fails for the same reason, and each try costs a build. Two
  tries for one value; then the step is an upgrade with code changes, or a reported hold.
- **The entry names the whole step:** the value, its companions and the state that it stood on. A failure
  can come from a companion or from an earlier step.
- **It needs rule 10.** A run on a project that already holds the first part's values finds no migration
  without it: 0 of 20 on verademo.

**Research first:**

- Where does the list live? The framework has settings of a project in the target repository; Audit has
  options of a run. An entry must outlive a session and must be visible to the owner.
- Does one entry pass over one version, or that version and all above it in its minor line? One version is
  the careful default: the next patch can be the repair.
- An entry can hide the only repair. Does it end by itself, for example when a newer release of the package
  appears, or only when a person removes it?
- How is the minimum age of a release passed to the search today, and can the list go the same way?

**Test on the samples:** on verademo, report the target of one step of the first part as failed: the new plan
takes the next release, the counts at the head change, and a replay gives equal bytes. Report every release
that clears one copy: that copy is left with the reason. A property test over the corpus: a version on the
list never stands in a row. And in the test with the Agent: a step that fails its trial leads to an entry, a
new plan, and a stack that goes on from the last good step.

**Built in:** small. The reason to pass over a release in 38c, the list as an input and the text of the head
in 38e, the Agent's entry in 39b.

### What must be measured before this is decided

How often does an upgrade alone hold? Nobody knows yet. So it is measured first, before the corpus and
before any change of the search, on what exists today: the three samples are built as they are, and then
each step of their first parts that the prototype already found is applied, and real Maven compiles the
project and runs its tests in the container. Later the same is done for the corpus. The result is three
counts for every project: steps that pass, steps that fail to compile, steps that fail a test.

**What follows from the result must be agreed before the run** (decision 18). The measurement decides more
than the pre-build checks: if most steps of the first parts do not build, the planner's first part is not
"what a team can do today", and its target rule is looked at again before more is built.

- If nearly all steps of the first parts pass, the API comparison is not worth building: the trial is enough.
- If many fail, the signs of the table above are measured against the failures: which sign would have told.
  Only a sign that tells is built.
- A build needs the new versions' archives, so this measurement downloads from Maven Central and needs the
  owner's word.

## The contract with the Agent

**How the Agent works today,** for npm, pnpm and Yarn
([its card](../../agent/assets/remediate/references/dependencies.md#apply-a-plan-row),
[its design](../../docs/agent/how-it-works.md#choose-and-review-a-candidate)): Audit's digest rows are the plan.
The Agent applies the rows in their order, runs each row's commands, and after every change reads the lockfile:
the target must be there, and nothing else may have moved without a reason. A fresh Audit run on the changed
project and `audit compare` prove what was cleared. Recommendations are planning evidence and never authority.
For a Maven project the Agent lists the findings and holds planning (#719).

**Maven has no command and no lockfile.** So a row must carry the edit itself, and what the project must
resolve to after it.

### What a step carries

| For | The step carries | Status |
|---|---|---|
| **Applying it without searching** | A list of changes in order. Each: the file, the section, the profile, the name, the type and the classifier, the text that stands there when the row is made, the new text, and for a managed version that is added its scope and exclusions. A companion says why it is there. A value that is taken back says so | Measured, except taking back |
| **Not applying it to the wrong project** | The `from` text of each change. Where the file holds another text, the Agent holds the step and runs Audit again | Built: the function that makes rows refuses |
| **Verifying it** | The copies that the step clears, each with its version before and after, or "no longer brought in"; what else moves, with the packages that cross a major line by name; the advisories that an open copy gains; and **a digest of the packages that the project must resolve to after the step** | Measured, except the digest: proposed |
| **Judging the risk** | The values that the step writes across a major line, and the hint that code can change: likely where the step writes or moves something across a major line | Built; the hint from what moves is proposed |
| **Stopping safely** | The part and the step number. Each step of the first part stands on those before it and clears something | Measured |
| **Knowing the limits** | The claim of the plan; the misfits that are named; for a copy that is left, the reason and, where there is one, the forced change in full | Measured; named misfits are proposed |
| **Choosing between major lines** | For a raise of a parent or an import: the newest release that clears in each major line that was tried, as the row's alternatives. The framework compares major versions from them | **Proposed.** Without them the Agent searches for the lower supported line itself |
| **Tracking what was found** | The advisory IDs that each cleared copy had. The framework tracks original advisories, not only copies | **Proposed** |
| **Both scopes** | A Maven run is one pass over all scopes, also when only production is asked for. The card must say what takes the place of the framework's check of both scopes | **Proposed; verify** in `docs/agent/how-it-works.md` |

**The digest of packages** is the lockfile that Maven does not have. Audit resolves in process, so a fresh run
on the Agent's candidate needs no Maven. If the candidate's packages, by module, name, version and scope, give
the digest of the step, the candidate is the project that the search saw. If not, something else moved.

The digest fails on correct work unless these hold, so they are part of the design:

- **The plan is made on the commit that the steps stand on.** The framework puts working tests and the removal
  of unused packages before the upgrades. A test library or a removal changes the resolution, so a plan that
  was made before them has wrong digests. Audit runs again on the head of those drafts, and that run's plan is
  the one for the stack.
- **The digest is compared after the plan's edits and before any code change.** A code change can need a new
  dependency. Each later difference is explained in the draft.
- **A digest that differs must say what differs.** The expected list of packages, or its difference to the
  parent, is saved beside the digest.
- **What it does not see:** the saved inventory holds a package by name, version and scope, without type and
  classifier. A raise of a parent can also change the versions of build plugins, which no list of packages
  shows. And the Java that the trial runs on can switch a profile. All three are stated limits.

### What the Agent does with each part

| Part | The Agent may | The Agent must not |
|---|---|---|
| **First part** | Apply the steps in order, one step as one change with its companions. After each: a fresh Audit run, the digest, and `audit compare`. Stop after any step. Treat a step whose hint is "likely" as it treats a major row today: the size of the refactor is a question for the owner in the pull request | Reorder steps. Apply a step whose `from` text does not match. Count a copy as cleared before the comparison says so |
| **Second part** | Treat it as the framework treats a row that crosses a major version today: [choose the version](../../agent/assets/remediate/references/strategy.md#choose-the-major-version-before-you-build-the-stack) (support, findings, impact on the callers in this repository); try it in a separate checkout: apply the rows, build, run the tests; where callers must change, write the design in the target repository and make the code changes as a [caller migration](../../agent/assets/remediate/references/migration.md), with the draft pull request as the owner's gate. **Its branch is Option B of [the workflow](#the-workflow-two-option-stacks-from-one-base)** | Merge it, or call it done, without the owner's review. Put it on top of the first part without a new Audit run |
| **Forced changes** | Today the framework applies an override set from Audit without an owner decision; a trial must exercise the callers of each library whose asked version it replaces and confirm the clearing by a new run. Java has no usage scan, so those callers cannot be listed. **Recommended for Java until it has one: only by the owner's word.** This is stricter than today's rule and is decision 16 | Apply one as if it were a step of a part |

### How two parts sit in the saved record

Read on the branch of #712 by the fourth reviewer; the building session verifies each line before it writes
the specification.

- A new optional field needs no new schema version, and the Agent's intake reads the record with a plain JSON
  reader, so an old reader sees only what it knows.
- A recommendation has one status, one coverage and one flat list of actions. A row's ID is its declaration's
  ID, and the digest makes one row for each ID and keeps the higher target. A copy has one state.
- So two parts cannot share one recommendation, one row or one copy state.

**Proposed:**

| Thing | Form |
|---|---|
| The lists that exist today: recommendations, the plan's actions, the remaining copies, the copy states | Those of the first part. A reader that knows nothing of parts sees the plan that can be applied today |
| The second part | A second set of the same lists under one new field, with its own recommendations, its own placement and its own copy states |
| IDs | A row and a record of the second part carry the part in their ID. A value with two steps in one part carries the step too |
| On the plan | The claim; the counts, apart: cleared by the first part, cleared only by the second, left by both; for each part the misfits before and after, and the digest of packages |
| On a row of the first part | What the second part does with **every** value that the row writes, companions included: the same, another text, not written there. This is information, not an instruction |
| The record of the search | In the candidate inputs, beside the facts: every look, every release list, every answer about a version. No text of a `pom.xml` beside the values |

### What a person and a tool see

| Output | Shows |
|---|---|
| `digest.md` | The head: the claim, the counts, how to use the two parts. Then "First part" and "Second part", each a table in the order of its steps. Then what both leave, with reasons, forced changes and how far the search looked. A forced change that serves many copies is printed once |
| `report.html` | The same in "Proposed changes", the first part open, the second marked as crossing a major line |
| `dependencies.jsonl`, `audit query deps`, `dep`, `residual` | Each row with its part; what both parts leave; what only the first leaves, with the step of the second that clears it |

**No number adds the two parts.** The second is another plan for the same project.

### What changes in the Agent's intake

| Today | Needed |
|---|---|
| Recommendations are read for `npm`, `pnpm`, `yarn`, `php` and `python`; a Maven project is `unsupported` | `maven` joins, when its candidates were computed |
| **Built since (#803):** a Maven project has runtime rows now; see the note at the top. Was: a project without runtime rows gets `runtime_evidence_missing`, which makes the evidence partial. Audit has no lifecycle for Java yet | A stated limit for an ecosystem whose runtime Audit does not assess, which does not hold planning |
| Any limit of the candidates makes the evidence partial | The limits that every Maven plan has, such as "the Java level of a release is not checked", are statements. Which limits hold planning is the owner's choice |
| `audit compare` decides nothing by version for a Maven run, as the plan pages of #704 found; **verify** | It compares two Maven runs by copy, with Maven's order of versions. Without it no step can be verified |
| The cards have no Maven card | One card: how to make a row's changes in a `pom.xml`, and what the two parts mean. Texts under `agent/assets/` need the owner's approval |
| The Maven projects of a repository are bound together or not at all: one `pom.xml` that cannot be read, such as a broken test project, holds all of them | Count in the corpus how often this holds a real repository. Decide whether planning needs a finer rule |
| "The limits that hold planning" is a sentence | A table of every kind of limit that a Maven run can state, each marked as "holds planning" or "is a statement". The kinds are a closed set in the resolver and the inventory, so the table can be complete and a test can keep it so |

## What the remediation framework needs for Java

The framework's rules are the same for every ecosystem, and most apply to Java as they stand: the
[dependency loop](../../agent/assets/remediate/references/dependencies.md), the
[upgrade strategy](../../agent/assets/remediate/references/strategy.md), the
[branches and drafts of a stack](../../agent/assets/remediate/references/stack.md), the
[proof of behavior](../../agent/assets/remediate/references/behavior.md) and the
[caller migration](../../agent/assets/remediate/references/migration.md). What differs for a package manager
is in its card. **Java has no card,** and the framework says: no card means that the dependency work is on
hold. So Java needs texts of its own, and each one needs the owner's approval.

**All of this section is proposed.** Nothing of it is written or tried.

### The texts that are missing

| Text | What it must say | Why Java needs it |
|---|---|---|
| A card for Maven, and its row in the [list of package managers](../../agent/assets/remediate/references/ecosystems/index.md) | The files (`pom.xml`, parents, BOMs, profiles, `osv-scanner.toml`); that there is no lockfile, so the step's digest of packages takes its place; how a plan row is applied; that a managed version over a library's own choice is a forced change and is treated as an override | No other manager chooses one version for the whole application without a lockfile |
| Rules for a trial of a Java project | Which build command, from the project's own instructions; which Java, the one the project builds for; the container and what it may reach; how Maven's tree is compared with the step's digest; what counts when a project has no tests | The Agent has trial rules for Node, Python and PHP only |
| Strategies that are special to Maven | Raise the parent or the BOM before a single package, because one value moves many; raise a property and not the declarations that read it; keep a companion in the same unit as its step; never pin a package against its framework's set without the owner's word | The plan's rows already follow these. The Agent must know why, to judge a row and to explain it |
| The two parts in the strategy | How the second part relates to the first. Decided on 2026-12-26: [two option stacks from one base](#the-workflow-two-option-stacks-from-one-base) | Today a plan is one list |
| Gradle | Held: Audit reads a Gradle build's inventory and makes no plan for it | So that the Agent reports the hold and borrows no Maven command |

The first status of Java in the list of package managers should be the one that Python and PHP have:
supervised trials only. The work is done and the drafts are opened, and the result cannot be signed.

### A fix that is younger than 24 hours

The framework has a full rule for this, and Java must follow it, not get one of its own
([cooldown period](../../agent/assets/remediate/references/cooldown.md), in the framework since pull request
#624 of 2026-12-24; Audit's part since #612):

| The case | What the Agent opens |
|---|---|
| Only the young release fixes the weakness | After it checked the release: **one draft of its own,** with only this change and nothing on top. The title begins with `🚨 UNDER 24 HOURS OLD:` and the text begins with a red box: when it was published, when the cooldown period ends, the advisory, and why not to wait. The Agent does not merge it and does not accept the risk for the team |
| An older release fixes it too, and the younger also closes a weakness that the older leaves open | **Two drafts from the same parent:** `✅ OPTION A`, the older release, the default; and `🚨 OPTION B, UNDER 24 HOURS OLD`, the younger one, with the red box. Both say "merge only one", and nothing is stacked on either |
| An older release fixes it too, and the younger closes nothing more | The usual draft with the older release, with one line that names the younger one and its publish time |
| The team asked for the young release | One draft with it, checked and kept apart, with the older release named in the box |

**What Java lacks for this rule today:**

| Missing | Where | Size |
|---|---|---|
| **Built since (#759):** see the note at the top. Was: Audit reads no publish time for a Maven release. The fix target of a Java report is chosen from the list of versions alone, so **a report on `stage` can name a fix target that is an hour old, without a word** | The resolver has the function that reads the time of a release's POM from Maven Central; nothing calls it. The saved list of releases holds versions only | Small. It does not need the planner and should come before it |
| The plan's record for Maven carries no publish time, no older release beside a young one, and no "only the younger closes this" | Rule 17 and the record, slice 38d | With the planner |
| The cooldown card names no way for Maven. Maven has no setting for a minimum age (**verify**), so the card's general rule applies: the Agent chooses exact versions itself and looks up the publish time of every changed package after each step | The Maven card | A line of text, with the owner's approval |
| The framework's strategy card does not point to the cooldown card; the dependency loop, the stack card and the skill's table do | `strategy.md` | One line, for every ecosystem, with the owner's approval |

**Where this meets the stack.** A marked draft for a young release, and the two drafts of the table above, have
nothing stacked on them. They are not the Option A and B of the workflow. So a step of
a first part whose only target is young is not a link of the chain: it is taken out, the chain goes on with
the later steps that hold without it ([improvement 2](#2-which-later-steps-still-hold-when-a-step-fails)),
and the young release gets its own draft beside the stack.

### The second part and the first: an open choice

**Decided by the owner on 2026-12-26: A, two plans from one base, each as a stack,** with the upgrades that
both hold below the fork ([the workflow](#the-workflow-two-option-stacks-from-one-base)). The rest of this
section is kept as the record of the choice.

Earlier drafts of this page said three different things about the branch of a migration. They cannot all
hold, because the framework has a rule for each:

| | A. Two plans from one base | B. One chain |
|---|---|---|
| **What it is** | The first part and the second part are alternatives. Each is a plan for the project as it is | The first part is the stack. The migration is its last step, made on top, and takes back what blocks it |
| **The framework's rule** | Mutually exclusive options: sibling drafts from one parent, "merge only one", and no other work is stacked on an option. So the nine drafts of a first part could not stand on their own option; the first part would be one draft | A migration is branched from the compatible layer. This is how the framework works today |
| **What Audit must build** | Two parts in the record, IDs with a part, the fate of every value | Rule 10, which is not built: a run on the project with the first part finds the migration and names what it takes back |
| **Measured** | verademo: first part 13 of 33, second part 25 of 33, each from the base | verademo: 0 of 20 on top of its first part without rule 10. BenchmarkJava: 8 of 12 on top of its first part, and 3 + 8 is the same 11 that its second part reaches |
| **Fits the goal** | The owner compares and merges one | One repaired application by one stack, each step on the one before |

**Recommended:** measure B in the first phase, once rule 10 exists in the prototype. If B reaches the same
end as A on the samples and the corpus, take B: the second record, the IDs with a part and the "merge only
one" drafts are then not needed. That is the test of fewer rules. If B does not reach it, take A and say in
the card that a first part is then one draft. Whichever is taken is tested with the Agent, not only as a
plan. This is decision 15.

### The workflow: two option stacks from one base

**Decided by the owner on 2026-12-26.** Fixes are grouped into fewer pull requests, each under 50 counted
files where that is possible, and a large piece is a stack of slices. Where the plan forks into compatible
upgrades and a migration, the Agent prepares both as two stacks from one base, and the owner merges one. The
owner does not mind the Agent's time for two options: how large the rework of a migration is shows only by
doing it. Two options, and not more.

```text
base commit
└─ tests              working tests that can fail; the base of everything
   └─ common          upgrades that both options hold and that do not depend on the choice
      ├─ OPTION A     the compatible upgrades: one draft, or slices under 50 files
      └─ OPTION B     the migration: the Java raise, the major line, the code changes, in slices
(beside the stack)    a marked draft for a fix under 24 hours old
```

1. **Tests.** If the project has no working tests that can fail, the framework's draft with working tests
   comes first. Without it "still works" means only "still compiles". The removal of unused packages comes
   next, as the framework says; Java has no usage scan, so the card must say how unused packages are found or
   that the removal is skipped.
2. **The plan.** Run Audit on the head of those drafts. That run's plan is the plan for the stack, because
   tests and removals change what Maven resolves. Record the plan and its claim.
3. **The common layer.** The steps that both parts of the plan hold with the same target, and that hold
   without the others, form one draft below the fork. The planner says which steps these are.
4. **Option A.** The other steps of the first part, grouped: one commit for each step, one draft while it
   stays under the size aim, else slices. For each step: apply its rows; run Audit, check the step's digest
   and `audit compare`; build with real Maven and run the tests.
5. **Option B.** From the same parent: the Java raise where the migration needs one, then the rows of the
   second part, then the code changes, sliced by the framework's rules for a caller migration. Each slice is
   checked the same way.
6. **A step fails its trial** and no small code change repairs it: it is taken out of its group and named in
   the draft. The target goes back to the planner, at most twice for one value. The later steps that hold
   without it stay ([improvements 2 and 4](#the-four-improvements-in-detail)).
7. **Titles and texts.** Every draft of an option carries its name and place, such as
   `OPTION A, 2 of 3 (merge only one stack):`, and links the first draft of the other option. Each option
   says what it fixes and leaves open, what it costs and risks, and which one the Agent recommends.
8. **At the top of each option:** one Audit run. It must equal what the plan said that part leaves.
9. **The owner merges** the tests and the common layer, then one option stack from its bottom. The Agent
   merges nothing and closes nothing.

What the framework's texts need for this is in [the framework's documents](remediation-framework-documents.md):
that an option may be a stack comes with #754; that a common layer stands below the fork, and that
there are two options and not more, is not written yet.

**Decided since** (the note at the top): a very large Option B is prepared too, and its size reported, until a
default size is set.
**Not settled on 2026-12-26:** whether Option B is prepared also when the planner's estimate says that it is very large,
as for BenchmarkJava with thousands of imports of an API that is gone. Recommended: then a reported hold with
the size, and the owner asks for it if wanted.

**After Option A is merged** the migration is not gone. A later run must find it from the upgraded project,
which needs rule 10. That rule is no longer needed for the first delivery; it is needed for the second.


## The Go code

Paths are the repository's. "Exists" means on `stage`.

| Package | Its one job | State |
|---|---|---|
| `audit/internal/mavenorder` | Maven's order of versions and its ranges | Exists |
| `audit/internal/parse/maven` | Reads POM files and resolves them as Maven does. Says where a version is written (`Explain`), what a library asks for (`Edge.Asked`), which files it read (`Graph.Files`). Makes one change in files (`Apply`). Lists releases and their times | Exists. To add: the declarations without a version (`Graph.Unversioned`), an edit that writes one, every reader of a value (`Value.Readers`), from the prototype; an edit that takes a value back, new |
| `audit/internal/parse/mavenproject` | Finds the modules of a project and resolves all of them | Exists |
| `audit/internal/inventory`, `audit/internal/parse/maveninv` | The saved inventory; the graph and the facts that the engine reads from it | Exist. To add: the graph of copies |
| `audit/internal/model` | The ecosystem table; which release may follow another by its text (`MavenEligible`) | Exists |
| `audit/internal/freshness`, `audit/internal/facts` | The candidate client: releases and advisories of a package, saved for replay. The types of `remediation.json` | Exist for other ecosystems. To add: a Maven key; "which advisories affect this version, and is that known"; the fields of a row and of a part |
| **`audit/internal/mavenplan`** | **The search.** It reads the resolver and two small interfaces for facts. It knows nothing of the digest, the reports or the command line | New, from the prototype |
| `audit/cli` | Wiring: the aims from the copies, the facts behind the two interfaces, the result written as records, the saved record | To add |
| `audit/internal/digest`, `audit/internal/report`, `audit/cli` queries | Rows, texts and tables. No place asks for the ecosystem to show a change | To add: a row for a value that is no package, a part, the order of a chain, the hint |
| `agent/internal/intake`, `agent/assets` | The Agent's reading of the record; its cards | `source_maven.go` exists in #719. To add: the list of ecosystems, the limits, the card |

**Import directions.** `mavenplan` imports `parse/maven`, `mavenorder` and `model`. It does not import `facts`,
`digest`, `freshness` or `cli`. `cli` imports `mavenplan` and writes its result into the types of `facts`.
`facts` and `digest` import nothing of Maven.

**Inside `mavenplan`,** one rule to a file where it helps:

| File | Holds | From the prototype |
|---|---|---|
| `plan.go` | `Plan`, `Replay`, `Policy`, `Budget`, `Result`, `Part`, `Change`, `Edit`, the reasons, the claim | As it is |
| `planner.go` | The two parts and their order | As it is |
| `search.go` | The search for one value: which releases, the target | As it is; rule 13 is new |
| `fit.go` | The misfits of a look; what a look adds | Rewritten for rule 8 |
| `origin.go` | Which value of the project a package's version traces to | New |
| `companion.go` | The three companions and their bounds | As it is |
| `takeback.go` | Rule 10 | New |
| `record.go`, `live.go`, `state.go` | Every answer of a search, saved; a look at the project after changes; the project after some steps | As they are |
| `result.go` | The parts, the counts, the fate of every written value | Rewritten for companions |
| `apply.go` | `ApplyEdits`: the rows of a part made in files; the packages of a part's look | As it is |

Not moved: the prototype's own client for OSV, its cache, and the command with its text of a plan. The product
asks OSV through the candidate client, and the text is the digest's.

**Rules for maintenance.**

- No name of a package, a group or a framework in code. A test fails when one enters.
- Every rule has a test that fails without it. In the prototype each rule of the last round was changed once
  to see a test fail: 36 changes, each fails a test. That list is kept and run before a release.
- What Maven does is a saved result of real Maven, never the resolver's own output. The saved sets are made
  again by one script and one container, offline, as the page beside them says.
- Fixtures are bounded: a saved set is one compressed file; a real project enters the tests as its POM files
  and Maven's trees, not as a checkout.
- The search's own tests use facts written by hand. They need no network and no Maven.

## How it will be proven

Every gate can fail. Gate A stands before the search's code moves into the repository. Gate B stands before
the Agent may act on a plan.

**The corpus.** The 25 projects that exist and at least ten new ones, each at a fixed commit, read-only.

| Group | Projects | Why |
|---|---|---|
| The samples | verademo, WebGoat, BenchmarkJava | Known, with Maven's trees. VulnerableApp is a Gradle project and gets no plan: nothing outside Gradle resolves a Gradle build, and there is no `pom.xml` to change |
| The reviewers' projects | The four of review 3 that were measured; the eighteen of review 4, among them Spring Boot with `starter-test` at seven versions and the three one-property projects | Each one broke the search once |
| At least ten real open-source projects, **chosen by rule** | One or more of each shape: Spring Boot's parent with `starter-test`; with `data-jpa`; a reactor of several modules that need each other; a build driven by an imported BOM without a parent; a project with its own `dependencyManagement` and properties; one whose profiles change dependencies; one that is not Spring; one with classifiers; one on an old `javax` line; one whose parent has a parent | The measurement so far had none of the shapes that broke it |

**The rule for choosing:** a public repository with a `pom.xml` at its root; a tagged release at least two
years old, so that advisories exist; real Maven writes its dependency tree in the container; the first project
found for a shape by a search that is written down is taken, not the one that works best. Which projects these
are is **not chosen yet**.

| Gate | What must hold | A | B |
|---|---|:-:|:-:|
| Rows give the look | For every part of every plan of the corpus: made from its saved rows alone and resolved, it equals the look of the part, package for package | ✓ | ✓ |
| Real Maven agrees | Maven 3.9.12, offline in the container, builds each changed project, and its tree equals ours | ✓ | |
| Cleared is cleared | No copy that a part counts as cleared is affected at its final version, asked again at OSV by another way than the search's | ✓ | ✓ |
| Properties, over every plan | No step of a first part writes a value across a major line. The counts at the head are true and add up. No row changes nothing. No part ends with a misfit of the project that is new or larger. Every value that the first part writes has a fate | ✓ | |
| The five points of review 4 | Listed in phase 0 below; each has a test, and each test fails without its rule | ✓ | |
| Replay | Every saved plan, decided again from its record twice: equal bytes | ✓ | ✓ |
| Mutation | Every rule changed once fails a test | ✓ | |
| Independent review | A reviewer who has not seen the work, with projects of its own, finds no flaw of a new kind. If it finds one in fit, the stop rule of [the fit rule](#the-fit-rule-revised) applies | ✓ | |
| The way from the first part to the second | On three projects: the first part is made; Audit runs again; the new plan holds the migration | ✓ | |
| The comparison | `audit compare` of the run before and the run after each step of each first part of the samples names the copies that the step says it clears, and no other change | | ✓ |
| The digest of packages | A fresh run on the project with a step applied gives the step's digest | | ✓ |
| The Agent, supervised | On the three samples the Agent applies each first part step by step from the bundle, without a search of its own, and its record shows each check. It opens the tests, the common layer and the two option stacks as [the workflow](#the-workflow-two-option-stacks-from-one-base) says, and merges nothing | | ✓ |
| The samples, end to end | [The test on the sample applications](#the-test-on-the-sample-applications-end-to-end) holds on verademo, WebGoat and BenchmarkJava, and VulnerableApp is reported as held | | ✓ |
| The trial with real Maven | For each step that the Agent applies on the three samples: Maven resolves to the step's digest, the project compiles, and its tests run. A step that fails goes the way of an upgrade with code changes, or back to the planner as a failed target | | ✓ |
| One migration to the end | On one named project the migration ends compiled, tested and audited again, with its Java raised first where that is needed, and with the Agent, not only as a plan. verademo, or a small Spring Boot project with tests from the corpus | | ✓ |
| Projects that can show a broken upgrade | Two corpus projects go through the whole way beside the samples: one with several modules, and one with a chain or a migration and tests that can fail. No sample has both | | ✓ |
| The owner | Reads three plans in `report.html` and approves the Maven card | | ✓ |

### The test on the sample applications, end to end

The gates above test the plan. This test shows that the whole way works: Audit finds, the planner plans, the
Agent changes, and the application is shown to work. It runs on copies of the samples, never in them.

| Sample | What it has | What the prototype's plan says, measured | What the test can show |
|---|---|---|---|
| verademo | One `pom.xml`, Spring Boot. **No test file.** `mvn package` built it in [step 0](../evaluation/audit-java-step-0.md) | First part: nine steps clear 13 of 33 vulnerable packages. Second part: 25 | The nine steps, grouped as the workflow says; each step compiles or names what breaks; the migration as a draft of its own. Without tests, "works" needs the framework's proof of behavior on the running application |
| WebGoat | One `pom.xml`, builds for Java 25, 138 test files | 3 of 3 by the first part | A short stack where tests can decide. Whether its tests run offline in the container is **not verified** |
| BenchmarkJava | One `pom.xml`, one test file | First part 3, second part 11 | A project whose second part matters more than its first. Whether it builds in the container is **not verified** |
| VulnerableApp | Gradle, 70 test files | No plan | The hold: the Agent reports it and changes nothing |

**The test, for each Maven sample:**

1. Clone the sample into a scratch folder at a recorded commit. Run Audit; save the bundle.
2. Build the project as it is, with real Maven in the container, and run its tests. This is the state before:
   a step is not blamed for what was already broken.
3. For each step of the first part, in order: a branch on the one before; apply the rows; run Audit and
   `audit compare`; build and test in the container; record the result as pass, fails to compile, or fails a
   test.
4. For a step that fails: let the Agent make the code changes, and record how large they are. Or give the
   target back to the planner and record the next plan.
5. At the top of the stack: Audit once more. Compare with what the plan said.
6. The second part: a branch from the base, tried the same way. Record what breaks.

**What must hold:**

| Check | Holds when |
|---|---|
| Every step's digest | The Audit run on the branch gives the packages that the step named |
| Every step's clearing | `audit compare` names the copies that the step says it clears, and nothing else changed |
| The end | The top of the stack leaves exactly what the plan said the first part leaves |
| Nothing was already broken | A failure of a step is not in the state before |
| Every failure has a way on | Code changes in the same draft, or the next plan from the planner, or a reported hold |
| The stack is readable | Each draft holds one group of steps with one commit for each step, names its parent, and shows its evidence |

**What this test costs and needs:**

- Maven must download the new versions once, so the first run of each sample needs the network and the
  owner's word. After that the container runs offline.
- The branches stay in the scratch clones. Drafts in the sample repositories on GitHub are opened only when
  the owner says so.
- Three samples are few, and the planner was shaped on them. And they cannot show the hard cases: verademo
  has the long chain and the migration, and no tests; WebGoat has tests, and three easy steps; BenchmarkJava
  has one test file; none has several modules. So a broken upgrade can pass everything on the samples alone.
  Gate B therefore adds two projects of the corpus that can fail.
- The second part needs a row of its own in "What must hold": on the named project of gate B, the migration
  compiles, its tests pass and the new Audit run shows what the plan said.

**Not proven by a plan:** that an application compiles or runs with a step applied. The plan says so itself. The trial of each step shows it for that project ([the two ways to repair](#the-two-ways-to-repair)).

## How the whole is validated: Audit and the Agent together

**The measure of Audit's output is whether the Agent can repair with it.** A plan with good counts that the
Agent cannot apply is a failed plan. So the Audit side and the Agent's side are not finished one after the
other. They are worked in the same session and tested against each other on the sample applications, in
rounds. The repository has a method for exactly this, the
[improvement loop](../../.agents/skills/zazzles-improvement-loop/SKILL.md): sample applications go through
the remediation from start to end, as a test bench, and each gap becomes a recommendation for Audit, for the
framework or for both.

This section is a recommendation of how to do it. The session that builds it should refine it.

**It is a bench test before a real loop, not the loop itself.** In the improvement loop nothing in Zazzles
changes during a run, the owner decides each recommendation, and no text for the agent names a step. Here
repairs happen between rounds and draft texts are tried. So a draft card is installed in the scratch copy as
if it were final, with its row in the list of package managers. Handing it over as an extra brief would show
only that a briefed agent can follow a brief. When the texts are approved, a real loop follows.

### One round

1. **Audit** a copy of a sample at a recorded commit. Save the bundle.
2. **A fresh agent** gets the bundle and the framework's texts, and nothing else: not this proposal, not the
   lead's knowledge of the planner. It works the plan on the copy, step by step, with one branch for each
   step.
3. **Watch where it leaves the plan.** Each of these is a finding:

   | What the agent did | What it shows | Who repairs it |
   |---|---|---|
   | Searched for a version, a file or a place itself | A fact is missing in the record, or it is there and hard to find | Audit: the record or the digest |
   | Guessed, or asked | A rule is missing in the framework | The framework's texts |
   | Applied a row and the result was not the step's digest | The row or the plan is wrong | The planner |
   | Went on after a failed build or test | The workflow does not stop it | The framework's texts |
   | Stopped where it could have gone on | A limit holds too much, or a reason is not clear | Audit's limits, or the texts |
   | Failed on something that was broken before | The state before was not recorded | The test, not the product |

4. **Repair** what the finding names, in Audit or in the texts, and run the same sample again.
5. **Then another sample.** A repair that helps one sample and is not tried on another is not accepted. When
   a third round finds one more form of the same problem, the approach changes
   ([stop rule](../standards/design-principles.md#4-nothing-fragile)).

### What is validated, layer by layer

| Layer | The question | How it is tested | State |
|---|---|---|---|
| Inventory and findings | Does Audit still find the same packages and advisories? | The four samples against the saved runs: packages, findings, limits equal | Built; run after every change of the resolver |
| The plan | Is every row right, and does real Maven agree? | Gate A of [the gates](#how-it-will-be-proven) | Prototype; the gate is not passed |
| The record for the Agent | Can the steps be applied from the record alone? | A script without a model applies each part from its saved rows; the result equals the part's look. Then the fresh agent of a round | The script exists in the prototype; the agent's round is proposed |
| The Agent's intake | Does the Agent read the run, bind it to the commit, and see the plan and its limits? | `remediate coverage`, also in its strict form, on each sample | Built for a run without a plan (#719) |
| The trial of a step | Does the changed project resolve to the digest, compile and pass its tests? | Real Maven in a container, on the branch of the step | Proposed |
| Behavior | Does the application still do what it did? | The framework's [proof of behavior](../../agent/assets/remediate/references/behavior.md), before and after. For verademo, which has no tests, this is the only check beyond the compiler | Proposed. Whether verademo starts in a container without the network is **not verified** |
| The stack of drafts | Is each draft one step on its parent, small enough to review? | The Agent's own check of a stack, and a reviewer who reads the drafts cold | The check exists for the other ecosystems; **verify** that it reads a Maven stack |
| The end | Is what stays open exactly what the plan said? | One Audit run on the top of the stack, and `audit compare` with the first run | Needs `audit compare` for Maven, slice 39a |

### Cases that must fail, and how

A test that only passes proves little. Each of these is set up on purpose:

| Case | What must happen |
|---|---|
| A step whose target is known to break the code | The trial fails; the Agent does not push it through; the target goes back to the planner or the step becomes an upgrade with code changes |
| A row whose `from` text is no longer in the file | The Agent holds the step and runs Audit again |
| A sample that does not build before any change | The round stops at the state before and says so |
| The Gradle sample | The Agent reports a hold and changes nothing |
| A step that compiles and changes behavior | The proof of behavior shows it; the draft is not opened as an upgrade alone |
| A step that resolves only on another Java | The trial names the Java; the step stands behind a Java row |
| A parent draft that changes after its child is open | The child is checked again on the new parent, with a new digest |
| The first part merged, then a new run | The new plan holds what is left, and the migration with what it takes back |
| A fix that is younger than the minimum age, with an older release that also clears | The older one is the step's target; the younger is named with its publish time |
| The same, and the younger closes an advisory that the older leaves open | The record names both and that advisory. The Agent opens two drafts, Option A and Option B, "merge only one" |
| A fix that is younger than the minimum age, and no older release clears | No step takes it. It is in "Fixes too new to install". The Agent may open one marked draft with nothing on top |
| A plan with a limit that says something is missing for this project | The Agent holds planning and names the limit |
| A bundle that is not the one of the commit | The intake refuses it |

### What is saved, and where

Raw outputs stay outside the repository, as the [standard for run artifacts](../standards/run-artifacts.md)
says. For each round: the bundle before; for each step its diff, its bundle, the comparison, Maven's log and
the result of the tests; the agent's work record; and the list of findings with the owner of each. A short
page of results under `.zazz/evaluation/` names the round, the commits and the numbers, and links nothing
outside the repository by a home path.

### What counts

| Measure, for each sample and round | Recommended |
|---|---|
| Steps that the agent applied without a search of its own | All. One search is a finding |
| Steps whose result equals the step's digest | All |
| Steps that build and pass the tests without a code change | Counted, no threshold yet: nobody knows the number ([what must be measured](#what-must-be-measured-before-this-is-decided)) |
| Failed steps that have a recorded way on | All |
| Vulnerable packages cleared at the top of the stack, against what the plan said | Equal |
| Findings of the round, by who repairs them | Falling from round to round. A round without a finding on two samples in a row ends the loop for that layer |
| Time and model cost of a sample | Recorded, so that the owner can judge the price of a repair |

### The order of work that this recommends

- **Do not wait for the planner to be in the repository before the Agent's side starts.** The measured plans
  of the three samples exist from the prototype. A first round can run with them, by hand. It will show which
  facts the record must carry before slice 38d fixes the record's form. That is the cheapest moment to learn
  it.
- **Drafts of the Java texts are tried before they are approved.** A draft of the Maven card and of the trial
  rules is installed in a scratch build of the framework, as if final, and is not merged into
  `agent/assets/`. What survives the rounds goes to the owner for approval.
- **Two tracks, one session.** The planner's first phase and the rounds with the Agent run side by side, and
  each finding is assigned to its track. The owner checkpoint at the end of the first phase shows both: the
  gates of the plan, and what the rounds found.
- **The agent of a round is fresh each time,** and its model is shown. An agent that has seen the plan's
  design repairs gaps from memory and hides them.
- **Nothing leaves the scratch copies** without the owner's word: no branch and no draft in a sample's
  repository on GitHub.

## The implementation plan in outline

For a separate session. It writes the specifications; this is the order and the size.

**Phase 0: close the open points and measure, outside the repository.** No slice, no specification. It ends
with an owner checkpoint.

| Step | Content |
|---|---|
| 0.1 | Check the tools of [why build](#why-build-and-not-reuse) once more, as that section says |
| 0.1b | Answer the "research first" questions of [the four improvements](#the-four-improvements-in-detail), and write for each what was found and whether it is built. They need no code |
| 0.2a | **The first measurement,** with the owner's word for the downloads: build the three samples as they are with real Maven; then apply each step of their first parts from the prototype's saved plans, and compile and test. It also says whether WebGoat and BenchmarkJava build in the container at all ([what must be measured](#what-must-be-measured-before-this-is-decided)) |
| 0.2 | Choose the corpus by the rule, record the commits, and save Maven's tree of each project |
| 0.3 | In the prototype, make the five points of review 4 true: (1) a Spring Boot project with `starter-test` or `data-jpa` gets its migration, with the publisher's misfits named: rule 8; (2) the head says when the first part moves packages across a major line: rule 6; (3) a later run names the project's values that block a raise, also when the trial fails to resolve: rule 10; (4) every value that the first part writes has a fate, and a test proves the way from the first part to the second; (5) the record of two parts is decided |
| 0.4 | Rule 13, the two smaller findings of review 4, and the digest of packages |
| 0.5 | Run the corpus. Gate A, without the review |
| 0.5b | The same measurement as 0.2a for the corpus: each step of each first part is applied, compiled and tested |
| 0.5c | A first round of [the validation](#how-the-whole-is-validated-audit-and-the-agent-together) with the prototype's plans of the three samples, on scratch copies. Nothing of the Agent's side exists for Maven at that time, so each missing part has a stand-in: a record written by hand in the proposed form; the draft card and its row in the list of package managers, installed in the scratch copy as if they were final; a script that computes the digest and the comparison. Without them a fresh agent that follows today's texts stops at once, because a manager without a card is held |
| 0.6 | One independent review pass with projects of its own. Then the owner checkpoint: the measured plans, the decisions below, and whether the search moves |

**Then the slices.** Sizes are counted files, estimated from the pages of #704 and not from a trial diff.

| Slice | Content | Size | Needs | Can run beside |
|---|---|---:|---|---|
| 38a | Copies of a Maven or Gradle project from its inventory; `audit query copy` and `why` | 30 | #712, #723, #728 | Phase 0 |
| 38b | What the plan needs from the resolver: declarations without a version, the edit for them, every reader of a value, the edit that takes a value back | 8 | #706 | Phase 0, 38a |
| 38c | The advisories of any version of a Maven package, through the candidate client; one way to ask OSV; the time of that lookup, measured | 16 | #712 | Phase 0, 38a |
| 38d | The record of a plan in two parts: the fields of a row and a part, IDs with a part, the digest, the report, the queries, on a plan written by hand | 45 | 38a; the record decided in phase 0 | 38c |
| 38e | The search, moved, with the wiring and the saved record | 40 | 38a to 38d; **gate A** | — |
| 38g | The guides | 14 | 38e | — |
| 39a | `audit compare` for two Maven runs, by copy | 20 | 38a | 38d, 38e |
| 39b | The Agent reads a Maven plan: the list of ecosystems, the limits, the two parts | 12 | 38e, 39a | — |
| 39c | The texts of the framework for Java: the Maven card and its row, the rules for a trial, the strategies, the two parts, the hold for Gradle ([what the framework needs](#what-the-remediation-framework-needs-for-java)). The order: drafts; **gate B** on a scratch build that holds the drafts; the owner approves each text; merge | 10 | 39b | — |
| 38h and after | [The four improvements](#the-four-improvements-in-detail), each where its paragraph says: the Java level after 38c; the later steps that hold and the failed target with 38e; the Java level only if the first measurement shows the need; the API difference as a slice of its own, only if step 0.5b shows the need | Not estimated | Step 0.1b; step 0.5b for the API difference | 39a |

- 38a, 38b and 38c were judged ready to build by the fourth review. They do not wait for phase 0.
- 38d fixes the form of the record. It reserves the fields that the improvements and the Agent need, also
  where the improvement is built later: the Java level of a step, the later steps that hold without it, the
  signs of a code change, the targets that were passed over, the alternatives of a row, the advisory IDs and
  the publish time.
- The pages of #704 are the starting text for the specifications of 38a to 38g. Where this proposal and those
  pages differ, this proposal is later.
- Each slice gets its review passes, in series, before the next is built on it
  ([review passes](../standards/pr-process.md#review-passes-run-in-series)).

## What it will not do, and risks

| Limit or risk | How a reader of a plan sees it |
|---|---|
| **No promise that the application compiles or runs** | The claim at the head of every plan. A step that writes or moves something across a major line is marked |
| **A family of packages over several groups** is not seen: a Scala module of Jackson stays behind when `jackson-databind` is raised | The claim. No misfit is counted there, and the plan says that it does not see such a family |
| **An API that moved to another name,** such as `javax` to `jakarta` | The claim; the mark on the step; a companion that gives a lost version back names the package that the new parent no longer manages |
| **Fit is a rule about POMs.** A publisher's own set can be wrong, and a pin against what a library asks can be right | Named misfits on the step; a forced change shown in full with the copy |
| **Gradle** projects get findings and copies from an inventory that the owner's build wrote, and no plan | The reason on the project. A plan would need Gradle's own resolution; what Audit could say without it is the lowest clear release of each package, untried |
| **Private repositories:** a project with a package that Maven Central does not hold is audited from the build's inventory and gets no plan | The reason on the project. A plan would need a registry that the owner names, and a decision on what may be sent to it |
| **Time for large projects.** verademo took 116 s live, on a busy computer, with another client for OSV than the product's | The bounds; the plan says where it stopped and that another run can differ |
| **The search samples releases.** It assumes that a later release leaves no more advisories than an earlier one | A forced change says how many releases were tried and how many were not looked at. Rule 13 looks lower where the newest clears nothing |
| **A plan is of its commit.** After a step is merged, the rest is stale | The Agent holds a step whose `from` text does not match, and runs Audit again |
| **The record grows:** verademo's search held 166 trials and answers for 192 packages | A bound on its size, to set in 38e, with what is dropped named |
| **A fifth kind of flaw** | Gate A's review. The stop rule for fit |

## The five questions

The [design principles](../standards/design-principles.md) ask them before anything is built.

1. **Which pattern is this?** A build whose versions come from a resolution that can be repeated. A change is
   good when the resolution after it is clear of advisories and its libraries still go together.
2. **Which rule finds it, and which three cases show it?** Change one value, resolve again, read off. A
   declared version; a property under a parent; a managed version in the root of several modules. Each equals
   real Maven.
3. **Does it hold in every supported language?** The records, the route order, the digest and the Agent's
   gates are shared, and no place in them asks for Maven. The trial belongs to any build that Audit can resolve
   again; today that is Maven. The part that reads Maven's files answers questions and never judges.
4. **What is the simplest version, and what would be lost?** A managed version for every vulnerable package, as
   `osv-scanner fix` writes. Lost: one raise of a parent that clears twenty copies; packages that share a
   property; and any check that the libraries still go together.
5. **How does it fail, and does somebody see it?** A change that does not resolve, clears nothing, brings an
   affected package or does not fit is no step, and the record says which trial ended how. A version whose
   advisories are not known is never clear. A part that does not hold as a whole has no steps.

What was tried and dropped in this work is on [one page](../learnings/tried-and-dropped.md), and the four
reviews are on #704.

## Decisions for the owner

| # | Question | Recommendation | Evidence |
|---:|---|---|---|
| 1 | Build the planner in Zazzles, behind gate A? | **Yes.** | No tool gives the contract; the resolver and the rows held in every review; the search needs the gate |
| 2 | A plan in two parts, both shown in full, the first part first? | **Yes.** | First part 13 of verademo's 33 by nine steps that a team can make today; second part 25 |
| 3 | The fit rule as revised: a misfit inside one publisher's set is named; one between two values of the project is refused? | **Yes, if the measures of [the fit rule](#the-fit-rule-revised) hold.** If the next review finds one more flaw in fit, fit only names | Review 4: all five Spring Boot projects with `starter-test` lost their migration; the three without it kept it |
| 4 | Forced changes as an option of the run, counted apart? | **Yes.** Never in the two parts by default | Guava under Guice has no other fix. verademo: 31 of 33 with them, at 23 misfits |
| 5 | The target: fewest advisories left, then fewest misfits, then the newest patch of the lowest minor line? | **Yes.** | 2.7.17 against 2.4.11 for the first two; 2.7.18 exists for the third |
| 6 | May a step take back a value that the project wrote over what its parent manages? | **Yes, as part of a raise of that parent only,** named on the row | Without it a later run finds no migration: 0 of 20 on verademo with its first part |
| 7 | The bounds of a search: 400 trials, 300 seconds, 5,000 documents? | **Provisional.** Fix the time after it was measured with the product's way to ask OSV | The most used: 166 trials, 1,713 documents, 116 s |
| 8 | What may the Agent do with the second part? | **What it does today for a Node row that crosses a major version, with no new rule for Java:** choose the version, trial it with the project's build and tests in a separate checkout, and make the code changes as a caller migration, with a design and the draft pull request as the owner's gate. The first part it applies step by step | The framework already separates migrations from compatible work and already implements the code changes of an upgrade. The migration's first step for verademo moves 25 packages across a major line, and the sources import an API that is gone after it: that is work for a trial with a build, which a plan from POM files cannot do |
| 9 | Which limits of a Maven plan hold the Agent's planning? | **Those that say something is missing for this project. Not those that every Maven plan has.** | Today any limit makes the evidence partial |
| 10 | Who decides whether a step is an upgrade alone or needs code changes? | **The plan gives the expected way from what it can read. The Agent's trial decides:** the project's build and tests, for every step | A plan from POM files cannot see code. The framework already tries every change for the other ecosystems |
| 11 | May the Agent give a failed target back to the planner? | **Yes.** The planner leaves it out and gives the next plan; the Agent does not search for versions itself | Without it a failed trial ends the plan's use, or the Agent searches, which the plan exists to prevent. Not built |
| 12 | Build the checks that tell before a build: the Java level of a target, and the API difference against the project's imports? | **Measure first** (step 0.5b). Build a check only if it would have told a failure that was measured | Not measured: nobody knows how often an upgrade alone holds |
| 13 | How does Java enter the framework, and how large is a draft? | **Decided 2026-12-26 for the size: fixes are grouped into fewer pull requests, each under 50 counted files where possible, with one commit for each step; a large piece is a stack of slices.** Still open: Java enters with a Maven card and trial rules of its own, as "supervised trials only" like Python and PHP; Gradle is held | The owner: fewer pull requests help the process. The change of the framework's aim from 70 to 50 files is #754. Nothing of the Java texts is written; each needs the owner's approval |
| 14 | Are Audit's output and the Agent's texts for Java worked and validated together, in rounds on the samples, starting with the prototype's plans before the planner is in the repository? | **Yes.** Drafts of the Java texts are tried on scratch copies and reach `agent/assets/` only with the owner's approval | The measure of a plan is whether the Agent can repair with it. The record's form is fixed in slice 38d; what it must carry is cheapest to learn before |
| 15 | How does the second part relate to the first: two plans from one base, of which one is merged, or one chain in which the migration is the last step? | **Decided 2026-12-26: two plans from one base, each as a stack of pull requests, with the common upgrades below the fork. The owner merges one.** Two options and not more | The owner's rule: two options with different benefits or risks give two pull requests. The Agent's time for two options is accepted, because the size of a rework shows only by doing it. Rule 10 is then needed only for a later run after Option A |
| 16 | A forced change in the Agent's hands: as an override today, without an owner decision, or only by the owner's word? | **Replaced on 2026-12-27:** without an answer it is prepared in a marked draft (the note at the top). Was: **only by the owner's word, until Java has a usage scan.** Stricter than today's rule for the other ecosystems | The trial of an override must exercise the callers of each library it overrules. Without a usage scan nobody can list them |
| 17 | Is the smallest part of the Java runtime in scope: the declared level, the level a step needs, and a row "raise Java first"? | **Yes.** Without it, migrations are held | verademo declares Java 1.8 and BenchmarkJava 8; their migrations go to lines that are said to need 17 or later (**not verified**). No migration can be proven without it |
| 18 | Which result of the first measurement reshapes the work? | **Agree before the run.** Recommended: if fewer than half of the first-part steps of the samples build and pass unchanged, the target rule of the first part is looked at again before the search is changed further | The measurement exists to decide. A threshold that is set after the result decides nothing. The number one half is a proposal, not a finding |

## Sources

- **Measured in this work:** [step 0](../evaluation/audit-java-step-0.md); the descriptions and review comments
  of #706, #712 and #704; the records in `<container>/_test-findings/audit-38-cases/out-two-parts/`; the reports
  of reviews 3 and 4 with their tests and projects in `<container>/_test-findings/audit-38-prototype/reviews/`.
- **The Agent:** [from audit to fixed dependencies](../../docs/dependency-remediation-flow.md),
  [how the framework works](../../docs/agent/how-it-works.md), the
  [card for a plan row](../../agent/assets/remediate/references/dependencies.md#apply-a-plan-row), and
  `agent/internal/intake/recommendations.go`.
- **The engine:** the [planning rules](../../docs/audit/reference/rules/planning.md), and the remediation schema,
  `audit/schema/zazzles.audit.remediation.v1.schema.json`.
- **Not verified for this page,** and marked where they stand: what Renovate, Dependabot, OpenRewrite and
  Maven's plugins do today; that `osv-scanner fix` is experimental and reads deps.dev; how two parts fit the
  record, which the fourth reviewer read from code; the sizes of the slices; the names of the corpus's ten
  projects.
- **The review of this page** (2026-12-26, Opus, read-only) checked the table of the seven projects against
  the saved records, the summary of review 4, the links, the named functions, and the framework's rules that
  this page cites. **It could not check:** whether any step compiles or a sample builds offline; the Java that
  Spring Boot 4 and Spring 7 need; what `jdeps` and `dependency:analyze` cover; the sizes of the slices;
  whether the one chain reaches the same end as the two plans, which needs rule 10.
- **Still general knowledge on this page:** how the compiler treats a class file that is too new, and how
  archives publish their Java level.
