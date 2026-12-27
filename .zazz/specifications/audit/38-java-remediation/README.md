# Audit 38 · Dependency Audit for Java · Recommendations and the way to parity · Implementation plan

[Phase 1 plan](../37-java/README.md) · [Proposal](../../../proposals/audit-java.md) ·
[Capabilities](../../../proposals/audit-java-capabilities.md) · [Results of step 0](../../../evaluation/audit-java-step-0.md) ·
[Research and learnings](../../../learnings/audit-java/README.md)

**Drafted 2026-12-25, revised 2026-12-26 after three review passes, and brought up to the search as it was
built and measured that day: a plan in two parts.** A plan alone gives no permission to build.
This plan takes the place of the outline "Later phases" of the [phase 1 plan](../37-java/README.md#later-phases),
in another order ([D-26](#shared-design-and-decisions)). Phase 1 exists as code in open pull requests, and one
slice of this plan is built; [how to build from here](#how-to-build-from-here) says what stands where.

## Why we need this

After phase 1 a team with a Maven application sees its vulnerable packages, and no way out. The report says which
of 78 packages are affected. It does not say which line of which `pom.xml` to change, what else that change moves,
or in which order to work. A Node team gets all of that today.

The answer is not obvious from the file. Real Maven, on small projects
([the cases](#the-cases-real-maven-decides)):

| The owner writes | What Maven does |
|---|---|
| A managed version for `tomcat-embed-core` | That package moves. `tomcat-embed-websocket` stays behind |
| The property `tomcat.version`, under a parent that manages Tomcat with it | Both packages move |
| The same property, where the same entries come through an import | Nothing moves |
| The property `jackson-bom.version`, under a parent that imports a BOM by it | The three Jackson packages move |
| A managed version for a package that the file declares with a version | Nothing moves |
| A managed version in the root of six modules | Three modules move. Two that are listed and do not inherit stay, and so does one that never held the package |
| A managed version in a module, where the root's entry for the package has an exclusion | The version moves, and the excluded package comes back. Written with the exclusion, only the version moves |

And a change that clears an advisory can leave libraries that do not go together. The first plan that was
computed for verademo cleared 30 of 33 packages, with `spring-boot` at 3.0.0 beside `spring-boot-autoconfigure`
at 4.0.7 ([measured plans](#measured-plans)).

| Today, after phase 1 | After this lane | Who benefits |
|---|---|---|
| verademo: 33 vulnerable packages and 162 advisories, with the version that fixes each. No plan | A plan in two parts: what can be done inside the major line, and what needs a step across it. Each step is one change of one value in one `pom.xml`, with the few changes that it needs to fit: the file, the value, from, to, the copies it clears, what is left. Each step was tried: Audit resolved the changed project and looked | The team that has to fix it |
| `digest.md`: `copies not computed (unsupported: ecosystem)` | The same table, queries and report sections that a Node project has | Readers and agents that already read these files |
| Nobody knows whether a proposed version brings a new vulnerable package, how much else it moves, or whether the libraries still go together | The plan as a whole was resolved once more; every package that it moves was checked against every published advisory; each row says how many other packages move; and no step leaves a library with less than it asks for. What clears and does not fit is shown apart | Reviewers of the change |

## Work bundle

**Outcome:** `audit run --remediation-facts` on a Maven project writes copies, recommendations and a plan in
two parts, in `remediation.json`, `digest.md`, `dependencies.jsonl`, `report.html`, `summary.md` and `audit query`.
A saved run replays to the same bytes without network. This is phase 2 below. Phases 3 to 7 bring the rest of
[parity](#parity), outlined here and not yet specified.

**What this lane does not deliver: a plan that the remediation Agent reads.** The Agent's `coverage` reads a
Maven run since [38f](38f-agent-reads-maven.md), which is built: it binds the bundle to the commit and lists the
findings. It reads no recommendations for Maven. That is phase 4.

| Review question | Where to look |
|---|---|
| What do we know today? | [Measured plans](#measured-plans), [the cases](#the-cases-real-maven-decides), [research](#research-behind-the-plan) |
| Which method, and why? | [The method](#the-method) |
| Where do the responsibilities and data move? | [Shared design and decisions](#shared-design-and-decisions) |
| What will a person see? | [What a reader sees](#what-a-reader-sees) |
| How do we know the whole change works? | [Verification](#verification-and-review) |
| What is built, and what is next? | [How to build from here](#how-to-build-from-here) |

## The method

Many tools plan dependency changes. They share five steps, and this plan takes all five:

1. **Propose few changes, from where the version comes from.** Dependabot, Renovate and OpenRewrite change the
   value that sets a version: the declaration, the property it reads, the parent. OSV-Scanner's `fix` adds managed
   versions. Audit proposes both kinds, and only these two: **raise** the value of the project that sets the
   version, or **pin** the version with a value of the project's own.
2. **Do not predict. Try.** Audit applies each proposed change to a copy of the `pom.xml` files in memory,
   resolves, and reads off what moved. Tools that have the package manager at hand do the same: they run it on
   the changed files. Audit's engine for Node cannot: it reasons about ranges and a lockfile, and its
   [planning rules](../../../../docs/audit/reference/rules/planning.md) are many because of that.
3. **Check that the result fits, by the build tool's own measure.** Maven's Enforcer has a rule for it,
   `requireUpperBoundDeps`: no package in use may be below what a library of the tree asks for. Audit reads the
   same fact off every trial, compares it with the project before the change, and takes no step that makes it
   worse ([D-30](#shared-design-and-decisions)).
4. **Take the changes that leave the least, in order, and check them together.** The choice is the route order
   that Audit already has: a move inside the breaking line before one across it, a raise before a pin. A plan is
   a chain: each step is tried on top of the ones before it, and the whole is resolved once more.
5. **Keep what can be done today apart from what is a migration.** Renovate keeps major updates apart from
   minor and patch ones by default. Audit gives two plans in the same way: one
   that stays inside the major line of everything it writes, and one that crosses a line, each whole and each
   for the project as it is ([D-37](#shared-design-and-decisions)).

What Audit does **not** take from that practice: a solver of its own, a search over all version combinations, and
any rule that says what Maven will do. Where this plan needs to know what Maven does, a small case project says
it, and real Maven's result is the expected value of a test.

### The five questions

1. **Which pattern is this?** A build whose versions come from a resolution, and that can be resolved again. A
   change is good when the resolution after it is clear and its libraries get what they ask for.
2. **Which rule finds it?** Raise the nearest value that the project writes on the way to where the version is
   written, or write the version yourself; resolve; look at the advisories and at the edges. Three cases: a
   declared version (`declared-beats-managed`), a property under a parent (`parent-property`), a managed version
   in the root of modules (`modules`).
3. **Does it hold in every supported language?** The records, the route order, the digest and the reports are
   shared, and no place in them asks for Maven. The trial belongs to any build that Audit can resolve again;
   today that is Maven. The rule for fit is npm's rule in another form: there a declared range says what a
   dependent admits, here the version that it asks for and its major line do. The part that reads Maven's files
   is a Language Adapter in the sense of the [design principles](../../../standards/design-principles.md):
   `audit/internal/parse/maven` answers "where is this version written", "what does each library ask for" and
   "resolve these files". It reads and never judges.
4. **What is the simplest version, and what would be lost?** A managed version for every vulnerable package, as
   `osv-scanner fix` writes. Lost: packages that share one property split, a declared version is not moved at
   all, one raise of a parent that clears many copies is never found, and libraries are forced beside others
   that ask for another major version of them. The first plan of verademo shows the last one.
5. **How does it fail, and does somebody see it?** A change that does not resolve, clears nothing, brings an
   affected package or does not fit is not a step, and the record of the value says which trial ended how. A
   package whose advisories could not be read is unknown, never clear. A release that is older than the
   installed one is never tried. A plan that does not hold when its changes are resolved together is not
   written. A bound that ends the search is a stated limit, and the copies that it did not reach are named.

## Measured plans

The search is built as a prototype outside the repository, on the resolver as built. It was run **live** on
2026-12-26 on the three samples and on four small projects of the third review: `boot27`, an ordinary Spring
Boot 2.7.18 project with web, security and JPA; `scala`; `guice`; `netty2`. The records are in
`<container>/_test-findings/audit-38-cases/out-two-parts/`, with a page that says what is where.

- Bounds of every run: 600 trials, 600 seconds, 20,000 documents. No search reached one.
- OSV was asked by name and version with a client of the prototype, not with the lookup that
  [38c](38c-maven-release-facts.md) chooses. Only public package names were sent.
- The seven projects ran one after the other with one cache that was empty at the start. The computer was
  busy, so the seconds are high.

**The seven projects:**

| Project | Vulnerable packages | First part: cleared (steps, changes) | Second part: cleared in all; only there (steps, changes) | Forced routes | No route | Trials | Seconds, live |
|---|---:|---|---|---:|---:|---:|---:|
| verademo | 33 | 13 (9, 11) | 25; 12 (5, 9) | 6 | 2 | 166 | 116 |
| WebGoat | 3 | 3 (3, 3) | none | 0 | 0 | 7 | 12 |
| BenchmarkJava | 15 | 3 (2, 9) | 11; 8 (4, 12) | 0 | 4 | 42 | 27 |
| `boot27` | 20 | 5 (3, 3) | 20; 15 (1, 1) | 0 | 0 | 41 | 27 |
| `scala` | 2 | 2 (1, 3) | none | 0 | 0 | 8 | 3 |
| `guice` | 1 | 0 | none | 1 | 0 | 3 | 3 |
| `netty2` | 10 | 9 (3, 9) | none | 1 | 0 | 44 | 15 |

With the answers saved, the same searches take 15, 1.3, 6.3, 2.3, 0.1, 0.03 and 0.9 seconds. Documents read
from Maven Central: 1,713, 538, 386, 1,158, 33, 42 and 292. No step of a first part moves any package to
another major line in these seven projects.

**verademo.** The first part, nine steps that a team can make today, clears 13:

| # | Step | Clears | In the second part |
|---:|---|---:|---|
| 1 | Parent `spring-boot-starter-parent` 2.3.1.RELEASE to 2.7.17, with `springboot.version` to 2.7.17 | 3 | Step 1 writes 4.2.1 |
| 2 | `commons-io` 2.4 to 2.14.0 | 1 | The same |
| 3 | `commons-collections4` 4.0 to 4.1 | 1 | The same |
| 4 | `jbcrypt` 0.3m to 0.4 | 1 | The same |
| 5 | `slf4j-log4j12` 1.7.7 to 1.7.36 | 1 | Step 1 writes 2.0.20 |
| 6 | `fileupload.version` 1.3.2 to 1.6.0, with `commons-io` to 2.19.0 | 1 | The same |
| 7 | New property `logback.version` 1.2.13 | 1 | Not needed |
| 8 | New property `jackson-bom.version` 2.18.11 | 2 | Not needed |
| 9 | New property `tomcat.version` 9.0.124 | 2 | Not needed |

The second part, five steps, clears 25. Its first step is the parent from 2.3.1.RELEASE to 4.2.1, with
`javax.servlet:jstl` 1.2 written, `slf4j-log4j12` to 2.0.20 and `springboot.version` to 4.2.1. That step clears
21 and moves 25 packages to another major line, Tomcat 9 to 11 and Spring 5 to 7 among them. Then come the four
steps that are the same in both parts.

- **What a person can apply today:** the first part. Nothing in it leaves a major line.
- **What the migration adds:** 12 packages, all by its first step. The sources import `javax.servlet`, and
  after that step nothing provides that API. The plan does not see that. Its head says so, and the row lists
  what crosses a major line.
- **What the migration makes unnecessary:** steps 7, 8 and 9, the three new properties. The new parent sets
  those versions itself, and a property left in the file would hold Tomcat, Jackson and Logback below it.
- **Left by both, 8:** two without a higher clear release, and six with a forced route: a pin of a package that
  a library asks for in an older major line. Each route says how far the search looked.
- **With `Policy.Forced`:** 4 more after the first part, with the misfits going from 5 to 8; 6 more after the
  second, 31 of 33, with the misfits going from 5 to 23.

**The other projects.**

- **BenchmarkJava.** First part: a declared LDAP library to 2.1.9, and a managed version with seven companions
  that brings its family to 2.1.9. Second part: the Spring property from 5.3.39 to 7.0.9 and the Hibernate
  property from 3.6.10.Final to 5.3.38.Final, then the two steps of the first part. The project's own `pom.xml`
  warns beside the Hibernate value that a newer line breaks its code. The plan does not read that.
- **`boot27`.** First part: three new properties, 5 cleared. Second part: the parent to 4.1.4 alone, 20 of 20
  cleared, no misfit, and all three steps of the first part are not needed.
- **`scala`.** `jackson-databind` to 2.18.11 with two companions, 2 of 2 cleared, no misfit counted. A Scala
  module of another group stays at 2.9.8. The rule does not see it, and the head of the plan says that it
  does not.
- **`guice`.** Nothing cleared. The copy names its route in full: a managed `guava` 33.7.2-jre, which adds one
  misfit, because Guice 4.2.3 asks for 27.1-jre.
- **`netty2`.** 9 of 10 cleared by three steps; the Netty step has six companions.

**Why the second part starts from the project as it is.** A new search on the project that has the first part
was measured too:

| Project | A new search on the project with the first part | The second part, on the project as it is |
|---|---|---|
| verademo | Clears 0 of the 20 that are left; 18 forced routes | 25 of 33 |
| `boot27` | 0 of 15; 15 forced routes | 20 of 20 |
| BenchmarkJava | 8 of 12 | 11 of 15 |

The properties that the first part writes hold packages where the raise of the parent needs them higher. This
is also what a later run meets once the first part is merged ([D-39](#shared-design-and-decisions)).

**The target of a value, under two rules** ([D-13](#shared-design-and-decisions)). The rule of the plan: of the
releases that clear and fit, the one that leaves the fewest advisories, then the fewest misfits, then the
lowest. The rule of before: the lowest release that clears.

| Project | Value | The lowest that clears | The rule of the plan |
|---|---|---|---|
| verademo | `spring-boot-starter-parent` | 2.4.11 | 2.7.17 |
| WebGoat | `commons-lang3.version` | 3.18.0 | 3.21.0: two libraries that ask for 3.20.0 and 3.21.0 get it |
| BenchmarkJava | The LDAP family | 2.1.8, beside a member at 2.1.9 | 2.1.9: one family at one version |
| `netty2` | `netty-buffer` and its companions | 4.1.136.Final, clears 5 | 4.2.17.Final, clears 7 |

Over the seven projects the rule of the plan costs 311 trials and the other 337. Of releases that leave the
same it takes the lowest: verademo's parent is 2.7.17 where 2.7.18 exists.

**The plans hold against real Maven.**

| Check | Result |
|---|---|
| Each part of each plan made from its saved rows alone in a copy of the project, resolved, and compared with the part's look | Equal for all 20 parts, the forced ones included |
| Real Maven 3.9.12, in the container without network, on each changed project, with the POMs that the search had read mirrored into the offline repository | All 15 different changed projects build. Maven's trees hold 1,164 packages, and each has the version of the part's look: 0 differ |
| Replay of the 24 saved plans from their records, twice each | Equal bytes, and equal to the files |

**Earlier states of the search,** each measured and replaced: without a rule for fit, verademo "cleared 30 of
33" with libraries that contradict each other; with the rule and one plan, it cleared 25 by a plan whose first
step was the migration, and threw away the plan of small steps. Their records are in
`<container>/_test-findings/audit-38-cases/out-fit-built/` and `out-fit/`.

## Phase 2 · Maven recommendations

### Why we need this

It is the part of parity with the most value: the report stops at "this is wrong" without it.

| Slice and specification | State | Why we need this | Result after merge | Proof |
|---|---|---|---|---|
| [38f · The Agent's coverage reads a Maven run](38f-agent-reads-maven.md) | **Built,** pull request #719 | The Agent listed nothing for a Maven bundle | `remediate coverage` binds a Maven run to the commit and lists its findings. No recommendations | Its own page |
| [38a · Copies from the inventory](38a-maven-copies.md) | To build, on 37e | The plan, the digest and the queries count affected copies. A Maven project has none | A Maven or Gradle project with an inventory has copies. `audit query copy` and `why` answer | `TestMavenCopies`, `TestTwoVersionsInOneModule` |
| [38b · What the plan still needs from the resolver](38b-maven-trials.md) | **Built but for three additions,** which are in the prototype with their tests. About 5 files | The resolver says where a version is written, resolves a changed project, and says what each library asks for. It does not yet say which declaration lost its version, or write one | `Graph.Unversioned`, the edit that writes a version, every reader of a value | `TestLostVersions`, `TestReadersOfAValue` |
| [38c · The advisories of any version](38c-maven-release-facts.md) | **Partly built** in phase 1: release lists, publish times, the rule "may follow". About 16 files are left | A fix target is checked against the advisories of the installed version only | The advisories of every affected package, saved; one way to ask OSV; `audit query release` for Maven | `TestMavenAffectedEqualsOSV`, `TestOneWayToAskOSV` |
| [38d · A plan row can be a change of a manifest value](38d-manifest-change-rows.md) | To build | A plan row moves a package at a location. A property, a parent and an import are not packages, Maven has no command, and a plan has one part | The records, the digest and the reports carry and show a step with its changes, what else it moves, what does not fit, a plan in two parts with its claim and its counts apart, and the order of a chain | `TestManifestChangeRows`, `TestRowTextIsComplete`, `TestCountsOfTwoParts` |
| [38e · The Maven plan](38e-maven-plan.md) | **Built as a prototype** outside the repository and measured live on seven projects; [the record](PROTOTYPE-CHANGES.md) says what it has. To move, with the records and one way to ask OSV | Nothing decides | Recommendations and a plan in two parts for a Maven project that Audit resolved: steps that fit inside the major line, a second plan that crosses it, forced routes apart, each part resolved once as a whole | `TestTwoParts`, `TestRules`, `TestPlanIsResolvedAsAWhole`, `TestRowAloneRebuildsTheTrial` |
| [38g · The guides](38g-maven-plan-guides.md) | To build | 38e makes plans that no guide describes | The guides say how a Maven plan is made and read | `TestEveryMavenReasonIsDocumented` |

## What a reader sees

| Task and starting state | What the product shows | Recovery | Acceptance check |
|---|---|---|---|
| Run Audit with `--remediation-facts` on a Maven repository | `digest.md` with a plan in two parts. The head says what the plan claims, and the counts: "13 cleared inside the major line by 9 steps, 12 more only by steps that cross a major line and can need code changes". A row names the file, the value, from and to, and how many copies it clears. No command is printed: Maven has none | — | 38e criteria 1 to 3, 38d criteria 1, 2 and 8 |
| A vulnerable package comes from a parent POM | One step. Raise the parent, when a release inside the breaking line clears the copies. Else add the property that the parent reads, which moves the whole family. Else raise the parent across the line | — | 38e criterion 5 |
| A vulnerable package is brought in by another package | A step for the declaration that brings it in, when a release of that one clears it. Else a managed version to add, with the packages that must move with it | — | 38e criterion 5 |
| A change needs a second one to fit | One row with both: "and set `commons-io` to `2.19.0`, which `commons-fileupload` now asks for" | — | 38e criterion 6, 38d criterion 8 |
| The team wants what it can do today | **The first part, in its order. Stop after any step.** No value that it writes leaves its major line, and each step clears something | — | 38e criteria 18 and 21 |
| The team plans the migration | **The second part, as a whole, on the project as it is.** Its first steps cross a major line; the row names each value that does, and the packages that move with it. Each row of the first part says whether the second has it too, writes another text there, or does not need it | On a project that has the first part already: take back the rows that are not needed, then make the rows of the second part | 38e criterion 18, 38d criterion 8 |
| A step would leave a library further from what it asks for than it already was | The library follows in the same row, as a companion. In the first part it may not leave its major line; where it would have to, the step is in the second part, and names it among the values that cross a major line. Where nothing can follow, the step is in neither part and is the copy's forced route | — | 38e criteria 18 and 19 |
| A release clears a copy and does not fit | The copy is left. Its row names the change that would force it, what it would clear, what it would hold below what, and how far the search looked. It is not counted as cleared. A team that overrides such a version knowingly, as many do for Guava under Guice, applies that route | Raise what leads it, when the row of that value says how; or migrate; or take the route knowingly | 38e criteria 6 and 24, 38d criteria 2 and 8 |
| A raise of the parent takes a managed version away | One row with both: the parent, and the declaration given the version it had. Where that cannot be written, the attempt is refused and names the declaration | Give the declaration a version | 38e criterion 6 |
| A change moves much else | The row says how many other packages move, names those that cross a major version or end lower, and names the open copies that get advisories they did not have | Choose another row, or the alternative that the row lists | 38d criterion 8, 38e criterion 6 |
| A managed version would take the place of an entry that has a scope or exclusions | The row names them as part of the entry to write | — | 38e criterion 4, 38d criterion 6 |
| No release clears a copy | The copy is listed as left, with the reason | Wait for a release, or replace the package | 38e criterion 8 |
| The clearing release is too new | The copy is left, with the publish time and when the wait ends | Run again after that time | 38d criterion 8 |
| The time, the number of trials or the number of documents runs out | In the first part: the steps so far, resolved as a whole; the copies that are still open are left with `trial_limit`. In the second part: the whole first part and no second. The run says in which step it stopped, and that another run can differ | The run names the copies that it did not reach | 38e criterion 7 |
| The project did not resolve completely, or its inventory came from the owner's build, or it is a Gradle project | Copies, and no plan. The reason says why | For a failed project: fix what phase 1 names | 38e criterion 10 |
| Maven Central or OSV cannot be read during the trials | The plan is partial. Nothing that was not checked counts as clear | Run again | 38e criterion 9 |
| Rebuild a saved run without the checkout and without network | The same bytes, plan included | — | 38e criterion 13 |
| Ask `audit query deps`, `dep`, `copy`, `why`, `residual`, `release` | The answers that a Node project gets, with the changes where a command would stand | — | 38a criterion 5, 38c criterion 6, 38d criterion 9 |

## What the remediation Agent needs

[38f](38f-agent-reads-maven.md) is built (pull request #719). It took the supervised way
([D-29](#shared-design-and-decisions)): `remediate coverage` replays a Maven run, binds each Maven file that the
run read to the commit, lists the findings, and holds planning with a true reason. Its page has what each
command of the Agent does before and after, as it was run.

| The owner has | After |
|---|---|
| Reports and a bundle for each Java sample | Phase 1 |
| An Agent that opens the bundle, binds it to the commit and lists the findings | 38f |
| Copies and a plan in the bundle | 38a to 38e |
| An Agent that reads the plan, and a card that tells the coding agent how to work on a Maven project | Phase 3 for the proof by `audit compare`, then phase 4, with the owner's approval of the text |

What stays open for the Agent, for phase 4: `maven` is not in the list of ecosystems whose recommendations it
reads; the action that it keeps has no field for a change of a file; a project without runtime rows gets
`runtime_evidence_missing`; the signed way cannot pin a project without a committed lockfile; and a repository
with a Node project beside a Maven project is not qualified as a whole on the signed way, which is older than
phase 1. And two things that the plan in two parts brings: which part the Agent applies, where the first part
is the one that it can make step by step and the second can need changes of the code; and what it does on a
project that has the first part already ([D-39](#shared-design-and-decisions)).

## Shared design and decisions

The decisions continue the numbers of [phase 1](../37-java/README.md#shared-design-and-decisions). A
specification says which decision it rests on. **Owner** marks a decision that the owner has to take or confirm;
[the questions](#scope-and-next-decisions) put each as one question with a recommendation.

| # | Decision | Why | Rejected |
|---|---|---|---|
| D-11 | A recommendation is found by trial: change the files in memory, resolve again, read off what moved. No code says what a change will do | The cases show seven behaviours that a rule would have to get right, and the review of phase 1 found prose rules about Maven wrong more often than measured cases | A range-based search as for Node. `osv-scanner fix`: one patch, 286 s, and it writes the file ([step 0](../../../evaluation/audit-java-step-0.md#osv-scanner-fix)) |
| D-12 | Two moves. **Raise:** the value of the project at the nearest version that decides: a declared version, a managed version, the version of a parent or of an import, or a property that one of them reads. **Pin:** a value that the project adds: the property that the deciding version text reads, or a managed version, with its type and classifier. A companion (D-32) is one of these two moves, or a version written into a declaration that lost its own | Both follow from one fact, where the version is written. Four sections of a POM can hold a version, and the format is closed | A list of "strategies". Exclusions, removals and replacements as moves: they change what is installed, not which version |
| D-13 **Owner** | The target of a value is, of the releases that clear an aim, do no harm and fit, the one that leaves the fewest advisories on the aims of the project, then the fewest misfits, then the lowest. Not every release is tried: the newest, the lowest, halving between them or doubling steps down from the newest, and six refusals end it. The releases of a value are those that every package that reads it has. A raise across the line is tried only for a value that leads to a package that the first part left, and is judged by all that the value leads to | Measured against "the lowest release that clears", which was the rule before: verademo's parent 2.7.17 where the lowest gives 2.4.11 and a further step with 12 companions; `commons-lang3` 3.21.0 where two libraries ask for 3.20.0 and 3.21.0; the LDAP family at one version; 311 trials against 337 over seven projects. The other way: of releases that leave the same, the rule takes the lowest, so verademo's parent is 2.7.17 where 2.7.18 exists | The newest release. Every release in turn. "The lowest that clears": it left a family at two versions and misfits that a higher release ends. "Two refusals for the same edges end the search": one release more or less changed the plan |
| D-14 | A release **may follow** an installed version as the built rule says ([38c](38c-maven-release-facts.md)): no pre-release by Maven's order, the same flavour, and numbered by date only if the installed one is. In a search it must also have been published at or after the version in use, and be old enough (D-20) | The built rule keeps `-jre` with `-jre`, lets a build date change, and keeps a 2004 snapshot away from `1.6.1`. The publish time keeps out a higher number that is older | A list of words such as `alpha` and `beta`. The narrower rule of this plan's first version, which refused Jetty's releases |
| D-15 **Owner** | Which change an aim gets is decided by the route order that Audit has, `facts.StepRank`: a raise inside the breaking line, a pin inside it, a raise across it, a pin across it. **A change that clears and does not fit is forced, and forced changes are kept apart.** By default "apart" means: listed with the copy as its forced route, in full, not applied, not counted as cleared. One switch, `Policy.Forced`, makes it mean: forced changes after the steps of each part, counted on their own, each row with what it holds below what | One rule for every ecosystem, and one rule for both answers. Measured on verademo: with the switch the plan reaches 31 of 33, and the misfits go from 5 to 23. **The limit of the rule, measured too:** Guice 4.2.3 brings a vulnerable Guava and asks for 27.1-jre; the only clear Guava is 33.7.2-jre. The plan clears nothing, and the forced route is what such a team applies. So the price of keeping forced changes out is not always small | Counting such a pin as cleared, as the first plan did. Refusing it without a word: the reader would not see that a release exists |
| D-16 | A plan is a chain. Every trial is the steps of its part accepted so far and one more. The raises come first; the pins are searched on the project that the raises left. Each part of a plan is a chain (D-37). In the first part the raises come first and the pins are searched on the project that the raises left. Each part is one more look, with every module; a part that this look does not confirm has no steps | A pin can then never hold a version below what a raise gives, and two changes that are right alone cannot undo each other unseen | Choosing every change on the project as it is and repairing the combination afterwards |
| D-17 | A copy is one package in one module. Its location is the module's path and the name: `app:org.yaml:snakeyaml`. A module that holds two versions of one package, for two of its artifacts, has two copies, and only these have the version in their location. A plan treats the package in the module as one aim | Maven settles a version for each artifact; almost always that is one for a package. The copy record has one version | A separate "module package" record. The version in every location: no copy could then be followed through a change |
| D-18 | The records stay. A step that raises is the action `direct-upgrade` of a declared value; a step that pins is the next step `override`; a forced route is the next step `upgrade-blocked` with what does not fit. New optional fields: on an action and a step `manifest_changes`, a list, because a step can hold companions, `also_moves`, `misfits`, `crosses_major_line`, `in_second_part` and `look`; on a plan `chain`, `claim`, `counts`, `inside_line` and `across_line`. The lists that a plan has today are those of the first part. Alternatives of the kinds `within_line` and `full_coverage` come from the other part. The digest's hint that code can change comes from the step: likely where it writes or moves something across a major line. No action value and no status is added | The digest already builds a row from the controller of a recommendation, and the route order already ranks `upgrade-blocked` last. A reader that knows nothing of parts sees the plan that can be applied today | New action values for parent, import and property. A `minimum` alternative: the target is the minimum. A hint for one package: a parent and a property are none |
| D-19 | A saved run holds what the run observed: every look of the search with what moved and what did not fit, the values of the aims, every release list, publish time and advisory answer that was asked for, and why the search stopped. It holds no registry document and no `pom.xml`. A replay decides again from these and resolves nothing | Small, no secret of a `pom.xml` enters the bundle, and the decision is a pure function that tests can feed by hand | Saving every document and the POM files |
| D-20 | The publish time of a release is the registry's `Last-Modified` of its POM. Audit's floor for the age of a release (`--min-release-age`) applies to Maven targets and to what a trial brings in. A release that is too new is passed over, and where it is the reason that a copy is left, the row carries its publish time and when the wait ends, as a Node row does | No second service: the document is read with one request and kept for the trial | The deps.dev API |
| D-21 **Owner** | One way to ask OSV: by package name, with the lookup that candidates use today; Audit matches the ranges itself. The prototype's second client, which asks by name and version, is not moved into Audit; it records the expected values of one test. A package that is asked for after the lookup bound is spent is unknown | One client, one saved form, one set of bounds. A request for a package serves every version that a search looks at | Two clients. The time of the chosen lookup for a whole search is not measured yet; 38c measures it on verademo and WebGoat before D-25's time is fixed |
| D-22 | No command is printed for a Maven row. The row names the change. `command_reason` is `template_not_implemented` | Maven has no command that edits a dependency. The pnpm rows are the model | A printed `mvn versions:…` command |
| D-23 **Owner** | A plan is made only for a Maven project that Audit resolved itself and completely: level `resolved`, `audited`. A project that failed with its libraries kept gets copies and no plan. A project of the level `built`, a Maven project with an inventory from the owner's build or any Gradle project, gets copies and no plan | A plan on a graph with a hole could move the hole. For `built`: Audit did not resolve the files, so it cannot say where a version is written or try a change against what the build installs; Gradle has no `pom.xml` and no resolver outside Gradle. It is also what keeps the names of private packages away from OSV during a search | A partial plan. The review notes that one private package is common in companies: such a project is audited through `--java-inventory` since 37f, and gets findings and copies |
| D-24 **Owner** | Which Java a release needs is not checked in this lane. A Maven project whose candidates were evaluated carries one stated limit, among the limits of the project. This departs from the proposal, which wanted `release_requirement_unknown` on each recommendation | A POM does not say it. One statement for the project says the same as the same word on thirty rows, and the Agent reads a reason on a recommendation as a gap of that recommendation | The proposal's form |
| D-25 **Owner** | Three bounds for the search of a project, and the first that is reached ends it: 400 trials, 300 seconds, 5,000 documents. The first look and the look at the whole of each part are outside them; one trial is kept for each part's look. A search that ends in the first part gives the steps so far, with `trial_limit` on what is left. A search that ends in the second part gives the whole first part and no second. The candidates' closed list of limits gets `trial_time`, `trial_count` and `trial_documents` | Measured live on seven projects with wider bounds, so that no bound would shape a plan: the most was verademo with 166 trials, 1,713 documents and 116 s, on a busy computer and with the prototype's own client for OSV. **The time bound is not final:** it needs a measurement on the product, which asks OSV by package | The first draft's 200 trials in 120 s. A second part that the budget cut short: it would say "not needed" of steps that it never reached |
| D-26 | Recommendations come before the rest of Gradle and before the Agent's reading of a plan | The owner's priority | — |
| D-27 | A row says what else its step moves: how many other packages, and by name those that cross a major version, end lower or change scope | A raise of the parent moved 32 other packages in the plan of verademo | Hiding it in `remediation.json` only |
| D-28 | **The row of a pin is the whole entry to write.** A managed version that is added takes the place of the entry in force. Where that entry sets a scope or exclusions, the change carries them by name, from `Value.Keep` of the resolver, in `manifest_changes`, in both schemas and in the text of the row. A test builds each edit from the saved row alone and gets the tree of the trial | Maven replaces the whole entry (measured: an excluded package comes back, `test` becomes `compile`; written with both, only the version moves). `Apply` writes them, so the trial had them; a row without them would be another edit than the one that was tried | The first version of this decision, which read the fact off a limit that the resolver no longer has |
| D-29 | The Agent reads a Maven run on its supervised way. Built as 38f | The signed way needs the digest of a committed lockfile | — |
| D-30 **Owner** | **Fit.** An edge fits when the library gets the version that it asks for in its own POM, before the project's management, or a higher one inside the same major line. It does not fit when it gets a lower one (`below`), a higher one of another major line (`across`), or, where a library asks for a package of its own group at its own version, another one (`apart`). A look adds a misfit when it has one that the look before it did not have, or had smaller | It is Maven's own check, `requireUpperBoundDeps`, made relative: the samples start with 5, 10 and 64 misfits, so zero cannot be demanded. `across`: the first plan put Spring 7 under libraries that ask for Spring 5, and nothing is below there. `apart`: a trial with the first two kinds accepted `logback-core` 1.5 beside the `logback-classic` 1.2 that asks for it at its own version. No name of a package is in the rule. `apart` is the one kind that reads a convention: measured, it also holds back two pins of packages that share a group and a version by chance. Built, with `Edge.Asked` of the resolver | A list of families. The exact version: every pin would fail it. `below` alone |
| D-31 | **A step adds no misfit,** whether it raises or pins, in either part, and neither does a part as a whole. A candidate that clears an aim and still does not fit after its companions is refused, and is a forced route of the aim (D-15). **What "fits" claims stands at the head of every plan:** what POMs state, and not that the project compiles or runs; not a family over several groups; not an API that moved to another name | A reader applies a plan. A plan that probably does not start is worse than a copy that is left with its reason. The third review found three ways in which a step fits and is still broken, all of them raises; a plan that says what it read is honest about them, and a new kind of misfit for each would not end | Naming the misfit on a row of the plan and counting the copy as cleared. "Raises only, every pin is forced", the old remedy of the stop rule: it repairs none of the three |
| D-32 **Owner** | **A step is a change with the companions that make it fit.** A declaration that lost its version gets the version it had. A package held below what a library now asks for, by a patch or a minor step, is set to what is asked. Of two packages that go together, the one at the lower version follows. At most three rounds; at most sixteen companions, counted as the step is written, after every row that changes nothing is dropped. **In the first part no companion leaves its major line. In the second part a companion `apart` can,** because it follows its own family, and the step names it among the values that cross a major line. A candidate over the bound is refused with `needs_many_companions`, and the copy's route lists them all | It is what a person does, and each companion is read off the trial. Measured: no fourth kind was needed for seven projects. The bound of eight sat exactly at real families, BenchmarkJava's LDAP packages and Netty; with sixteen the plans are the same, and a round of companions costs one trial however many it has | Refusing without completing. A joint search over two values, as Node has. Eight companions |
| D-33 **Owner** | New advisories on an aim that stays open are named, not refused. They are compared with what the aim had at the start of the plan, and named on the step and on the left copy. The target of a value is the release that leaves the fewest advisories (D-13), so such a step is taken only where no release of the value does better | A raise of a parent moves open copies to other versions that are affected by other advisories. A strict rule would refuse most parent raises | Refusing. Saying nothing |
| D-34 | Where the scanner and the facts disagree: a copy that the scanner marks and for whose version the facts name no advisory is no aim and is left with `sources_disagree`. A copy that the facts call affected and the scanner did not mark is no aim; harm is still judged for it, in every scope | Every affected copy has one of three ends. A change must not bring a vulnerable test package into a run for production | Leaving both undefined |
| D-35 | **Privacy, as rules with tests, for both hosts.** **Maven Central** gets from a search what the audit of phase 1 sends, for more versions: the POMs that the trials read, the lists of releases of the packages that are tried and of the vulnerable ones, and the POM of a release for its time. Each path holds a group, an artifact and a version. A module of the project at the version that the project holds is not asked for. As the guide of phase 1 states, these are: another version of one of the project's modules, of its parent or of an imported BOM; a BOM that lies in the target and is no module of the project; a package that is another project of the same target. **OSV** gets the names of packages that Maven Central holds, and nothing else; the prototype's client also sends their versions. A module of the project is never asked about there. A project with a package that Maven Central does not hold gets no search (D-23). A search reads at most 5,000 documents | The prototype keeps both rules; the pages had a rule for OSV only, and the guide of 38g needs the sentence for Maven Central | — |
| D-36 | A reader gets the steps of a part in the order in which they were accepted. A part is a chain, says so, and the digest keeps its order. The first part can be stopped after any step. The second part is made as a whole | Each step was tried on the ones before it, and each clears something. A row that is moved up would be made on a project that it was not tried on | The digest's order by class and by copies cleared, for such a plan |
| D-37 **Owner** | **A plan has two parts, and neither takes anything from the other.** The first part stays inside the major line of every value that it writes. The second part is searched when the first leaves a vulnerable package: a whole plan for the project as it is, which begins with the raises across a major line and holds every step inside the line that is still needed. Both are saved and shown in full, the first part first. Each row of the first part says what the second does with it. The counts are apart. The second part never replaces the first | The third review: a plan whose first step is Spring Boot 2.3 to 4.2 cannot be begun by a team that does not migrate this month, and the nine small steps were found and thrown away. Measured: the first part clears 13 of verademo's 33 and the second 25; a second part on top of the first clears 0 of the 20 that are left, because the first part's properties hold packages where the parent's raise needs them higher | One plan that begins with the migration, which this decision replaces: the order rule, its list of orders, "the best plan is kept". A second part on top of the first |
| D-38 **Owner**, to confirm | **A step may not leave a library further from what it asks for than it already was.** A misfit has a size: how far what the edge gets is from what it asks for. `below` and `apart` have it as patch, minor or major; `across` is always the largest. A misfit of any kind that a step makes larger is one that the step adds: the step is completed with a companion, or refused. Decided in the build, as the designer recommended | A first build gave `apart` one size, and a step that widened such an edge was only named on its row; that is the answer that D-31 rejected for a new misfit. Measured: in verademo's second part `slf4j-log4j12` follows `slf4j-api` to 2.0.20 in the step of the parent. The third review checked the misfits at the end of each plan: none new, none larger | Naming only (`widens`), which was built first and is gone |
| D-39 **Owner** | **A project that has the first part already.** The second part is a plan for the project as it was. With the saved plan, a person takes back the rows that the second part does not need and makes the rows of the second; the plan says so in its head and on each such row. A new run on the changed project reads those rows as the project's own text: it finds no migration, and leaves the copies with the raise of the parent as their forced route. **Recommended, not built:** (1) a misfit `below` names the value of the project that holds the package; (2) a fourth companion, "take back": when a raise of a parent or an import leaves a package held below across a major line by a value that the project wrote over the management of that same parent or import, the companion removes the value | Measured: a new search on verademo with its first part clears 0 of 20 and has 18 forced routes; on `boot27` 0 of 15. A team that merges the first part and comes back later must not lose the way to the second. (1) costs nothing and changes no plan. (2) is the reverse of a pin, is read off the look and tried like the other companions, and would let a later run find the migration; it removes a line that a person wrote, which changes what the Agent may do | Leaving it to the saved plan alone: the plan is of an older commit, and the Agent's bundle no longer binds to the changed files |

### The cases: real Maven decides

Everything below was run with real Maven 3.9.12 and is in `<container>/_test-findings/audit-38-cases/`, with a
page that says what is where.

- **Eleven projects with 25 edits,** among them one plan of three edits together. They are fixtures of the
  resolver as built, and each edit equals Maven there.
- **The reviewer's projects of pass 1,** and three variants: two properties under a public parent, a property
  that the project defines itself, a managed version that replaces an entry with a scope and an exclusion, and
  the same managed version written with both.
- **What a trial costs,** on verademo: 0.03 s to 0.16 s for a change that reads few new documents, 1.0 s to 2.6 s
  for a raise of the parent.

Not run, and named as cases to add in [38b](38b-maven-trials.md): a declaration that loses its version, a package
that is there only with a classifier, what Maven's verbose tree says was asked, a profile that is not active, and
two forms of the property rule.

### Shared contracts and their first slice

| Contract | First slice | Later slices keep |
|---|---|---|
| The location of a copy, and the graph built from the inventory | 38a | 38e names copies by it. Phase 3 compares by it |
| `Explain`, `Apply`, `Value` with type and classifier, `Origin`, `Graph.Files` and `Edge.Asked` of the resolver | Phase 1, built | 38b adds `Graph.Unversioned`, the edit for it, and `Value.Readers`. 38e adds no Maven rule of its own |
| The Maven policy of versions: order, range match, change size, pre-release, may follow | Phase 1, built | No later slice compares or filters Maven versions another way |
| The registry key `maven/<host>/<name>` in the candidate inputs, for the affected packages | 38c | 38e adds `trials` beside it |
| `manifest_changes`, `also_moves`, `misfits`, `crosses_major_line`, `in_second_part`, `chain`, `claim`, `counts`, `inside_line` and `across_line` in the remediation and the dependency schema | 38d | 38e fills them. The Agent reads them in phase 4 |
| The rule for fit, the claim, the two parts, and the record of a search | 38e | Phase 3 can compare two runs by it. `ApplyEdits`, in the search's package, makes the rows of a part in files for whoever needs it |

## Pull requests

The slices of phase 1 are open pull requests in one stack: #701 (37a), #706 (37b), #707 (37c), #712 (37d),
#723 (37f) on 37d, and #728 (37e) on 37f. #719 (38f) is a sibling on 37d. This lane goes on top of 37e. The
slices are built in the order of the table.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | State after merge |
|---|---|---|---:|---|---|---|
| 38f | `audit-38f-agent-reads-maven` | `audit-37d-maven-findings` | built | — | Its own page | The Agent lists a Maven project's findings |
| 38a | `audit-38a-maven-copies` | `audit-37e-maven-presentation` | 30 | 37d, 37e, 37f | The goldens of the existing ecosystems keep their bytes | Maven and Gradle projects have copies. No plan |
| 38b | `audit-38b-resolver-for-plans`. While #706 is open its three additions can go there instead, and the slice is then empty | `audit-38a-maven-copies` | 5 | The resolver as built, the prototype | Every case and edit equals Maven offline; the results that exist stay | Unchanged for users |
| 38c | `audit-38c-maven-release-facts` | 38b | 16 | 37d | A saved Maven run with facts replays to the same bytes | `--remediation-facts` saves the advisories of affected Maven packages. `audit query release` answers |
| 38d | `audit-38d-manifest-change-rows` | 38c | 40 | 38a | A plan in two parts written by hand gives the rows of the page. No file of an existing ecosystem changes | Unchanged for users |
| 38e | `audit-38e-maven-plan` | 38d | 37 | 38a to 38d, the prototype | The probe's plan replays to the same bytes. Maven's tree of each project with a part applied from its rows equals the look of that part | Maven projects get recommendations and a plan in two parts |
| 38g | `audit-38g-maven-plan-guides` | 38e | 14 | 38e | The documentation tests | The guides describe the plan |

The estimates come from the places that [the research](#research-behind-the-plan) found and from the prototype's
size, not from a trial diff. The warning and the cap are the settings of
[PR slices](../../../standards/pr-slices.md). A lower branch that changes after a higher one exists is merged into
the higher one. No branch that was pushed is rebased or force-pushed.

## Verification and review

| Example from the opening | Acceptance point |
|---|---|
| The seven rows of "what Maven does" | The resolver's `TestEditsEqualMaven` and `TestPinKeepsWhatManagementSets`, built: each is a case, and Audit's trial equals Maven's tree |
| Each step was tried | 38e criterion 2 |
| Each part was resolved as a whole, and adds no misfit | 38e criterion 3; live, criterion 27: real Maven on the projects with each part applied from its rows. The prototype passed it: 15 changed projects, 1,164 packages, none differs |
| The contradiction of verademo's first plan | 38e criterion 6, its first row: the two pins are not both in a plan |
| A team gets the plan that it can apply today | 38e criteria 18 and 21: the first part is whole, crosses no major line, and can be stopped after any step |
| A row is the whole edit | 38e criterion 4, 38d criterion 6 |
| Each row says how much else moves | 38d criterion 8, 38e criterion 6 |
| The same table, queries and reports as Node | 38a criterion 5, 38d criteria 1 to 9 |
| Rebuilt runs keep their bytes | 38c criterion 7, 38e criteria 13 and 14 |

- **Each draft gets its review passes** before the next branch is built on it, with a fresh reviewer for each pass
  ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)).
- **The stop rule, and what it led to.** Two reviews found that a plan can be wrong in what it puts together:
  first a pin below a raise, then libraries that contradict each other. The answer was one rule that reads the
  edges. The third review found three more ways in which a step fits by that rule and is still broken: a
  family over several groups, an API that moved to another name, and a project whose own file warns against the
  version. All three are raises, so the remedy that this plan had named, "raises only, every pin is forced",
  would repair none. **The remedy now is the claim:** no kind of misfit is added and no family is named; the
  plan says at its head what "fits" means and what it does not, names the limits with their cases, and counts
  what is cleared inside the major line apart from what needs a step across it.
- **What "fits" does not say,** as the plan itself says it: that the project compiles or runs. The third review
  read the sources: verademo imports `javax.servlet`, and after the first step of its second part nothing
  provides that API.
- **Cost to watch,** recorded in the pull requests of 38c and 38e for the three samples: the trials, the
  documents, the time of the trials and the time of the lookups at OSV.
- **Real projects.** The prototype was run on the three samples and four small projects, each part was applied
  from its saved rows, and real Maven built the changed projects in the container
  ([measured plans](#measured-plans)). 38e repeats that once with the product. The outputs go to
  `<container>/_test-findings/audit-38/`.
- **Not verified by anything in this plan:** that an application starts with a plan applied. No sample is built.

## Parity

What Audit does for Node and Python today, from the code on `stage` at `e75bd2830` and the guides, and where Maven
stands. **Phase 1** is lane 37 with 37f. **Phase 2** is this lane.

| Capability | Node | Python | Maven after phase 1 | Maven after phase 2 | Later, or missing and why |
|---|---|---|---|---|---|
| Findings, severity, paths, scope, fix target, SBOM, replay | Yes | Yes | Yes | Yes | — |
| Copies, `query copy` and `why` | Yes | No: records only | No | Yes: a package in a module | — |
| Release list, publish time, `query release` | Yes | Facts yes, the query no | Release lists and fix targets | Yes | — |
| Every published advisory checked for a target | Yes | Yes | No: the installed version's only, stated as a limit | Yes | — |
| Recommendations for each declared value | Yes | For locks with roots | No | Yes, each by trial | — |
| One ordered plan | Yes | Only with a runtime projection | No | Yes, in two parts: inside the major line, and across it. Each is a chain, resolved as a whole | — |
| The plan's libraries go together | By the ranges of every selector | By the lock tool's own check | — | Yes, by what each library asks for (D-30), and the plan says what that does not see | Not checked: that the application compiles or starts |
| Digest rows, `dependencies.jsonl`, `query deps`, `dep`, `residual` | Yes | No | No | Yes | — |
| Plan in `report.html` and `summary.md` | Yes | Cards only | No | Yes, as Node | — |
| Alternatives on a row | Within the line, the minimum, full coverage | Projected ones | No | Within the line and full coverage, from the other part of the plan. No minimum | — |
| The hint that code can change | Likely, unlikely or unknown, with the lines crossed and pointers to release notes | Unknown: versions are not semantic | No | Yes, from the step: likely where it writes or moves something across a major line, with the values, packages and versions. No pointers | Pointers: phase 5 |
| Forced versions | Overrides, resolutions | None | No | Managed versions and properties that fit are steps. Those that do not fit are shown apart | The owner's switch, D-15 |
| Controllers moved together | Yes, by a joint search | Dropped | No | Yes, as companions of a step | — |
| Commands | npm 12, Yarn 1 and 4. pnpm: none | None | None | None: the row names the change | Stays. Maven has no command that edits a dependency |
| Release age floor | Yes, with the manager's own setting | No | No | Yes, the floor, with the wait's end on the row | Maven has no setting of its own |
| New dependencies that are too young | Yes | No | No | Yes, from what the trial brings | — |
| A deprecated release is never named | Yes | — | — | No | Maven Central has no such mark. Relocation is phase 5 |
| An affected version that comes back or stays | A check after the plan | — | — | The look at the whole | — |
| What else a change moves | Projected tree | Projected for a runtime | No | Observed in the trial | — |
| Evaluation trace file | Yes | Yes | No | No | Not planned. The saved record of a search holds every candidate and why it ended |
| `audit compare` | By copy | By record | Decides nothing by version | The same | Phase 3 |
| `--member` | Yes | No | No | No | Phase 3 |
| `evidence.json` at copy precision | Yes | By record | By record | By record | Phase 3 |
| The Agent | Signed way | Supervised way | Cannot read the bundle | 38f, built: `coverage` binds and lists. No recommendations | Phase 4 |
| Runtime lifecycle | Yes | Yes | No | No | Phase 5: Java |
| Publishers' own advisories | Yes | Yes | No | No | Phase 5 |
| Support dates | Yes | Yes | No | No | Phase 5: data |
| Package freshness | Yes | No | No | No | Phase 5 |
| Abandoned or moved packages | No | No (PHP: yes) | A limit names relocations | The same | Phase 5 |
| Which runtime a release needs | `engines` | `requires-python` | No | A stated limit (D-24) | Phase 7: from the class files |
| Database and image declarations, OS findings | Yes | Yes | Yes | Yes | The MongoDB driver table has no Java row: phase 5 |
| Usage scan, remove unused | Yes | No | No | No | Phase 7 |
| Vendored copies, `--inspect-artifacts` | npm | No | No | No | Phase 7: shaded and fat JARs |
| The inventory of the owner's build, for Maven and Gradle | — | — | Yes, 37f: findings, paths, fix targets | Copies. No plan (D-23) | Phase 6: a plan beside a supplied inventory |
| Gradle | — | — | Through a supplied inventory only | Copies. No plan | Phase 6: `gradle.lockfile`; targets without trials |
| Archives: JAR, WAR, EAR | — | — | No | No | Phase 7 |
| Pins that must move, runtime projection | — | Yes | Not applicable | Not applicable | Python's lock model |
| Lockfile prompt, lock drift | Yes | — | Not applicable | Not applicable | Maven has no lockfile |

After phase 2 Maven has every part of the recommendation path that Node has, except commands and a mark for
deprecated releases, which Maven does not have, and the evaluation trace, which the saved record replaces. It
has more than Python has. After phase 5 it has every part that Python has.

## Later phases

Outlines, in the order of their value. Each becomes a specification when the phase before it has merged.

| Phase | Slices | Parity with | The simplest design | Known places and risks |
|---|---|---|---|---|
| 3 · Compare, members, evidence | `audit compare` for two Maven runs; `--member` for a module; copy locations in `evidence.json` | Node, Python (compare) | The unit is the copy of 38a, the version rule is Maven's policy, and "is the new version outside the affected range" is Maven's range matcher. `--member` names a module's path and narrows after the resolution | `cli/compare.go`, `compare_capture.go`, `internal/compare/decide.go`, `cli/member_selection.go`. Selection reads a graph before the audit today |
| 4 · The Agent, the rest | The Agent reads the Maven plan; the Maven card and the other texts | Python, Composer | `maven` joins the list of ecosystems whose recommendations it reads; the action that it keeps gets `manifest_changes`, `also_moves`, `misfits` and `crosses_major_line`; it reads the two parts and applies the first, step by step; a project without runtime rows gets a rule; the steps keep their order. The proof of a trial is `audit compare`, so phase 3 comes before | `agent/internal/intake/recommendations.go`. Evidence is ready for planning only with the status `available`. The texts under `agent/assets/` need the owner's approval. Whether the coding agent may run `mvn` in the target is the owner's decision |
| 5 · Maintenance | Java lifecycle; publishers' advisories; support dates; package freshness and relocation; the MongoDB driver row | Node, Python | Each is a shared part with one reader for Maven | Adding a runtime to the schedule changes its validation, which also runs on saved bundles. Java's end dates differ by vendor |
| 6 · Gradle, and a plan beside the build's inventory | `gradle.lockfile` as an inventory; for a Gradle project the lowest clear release of each affected package, without a trial; for a Maven project with a supplied inventory, a plan from Audit's own resolution where the two agree | Neither: Java only | The supplied inventory itself is built (37f). What is left is what to recommend where Audit cannot try | Where the build and Audit's resolution disagree about a package, the recommendation for it is held |
| 7 · Archives, usage, and the Java a release needs | JAR, WAR and EAR by flag; shaded and fat JARs; the usage scan; the class file level of a target | Node (usage, vendored) | As [the proposal](../../../proposals/audit-java.md#every-input-becomes-one-inventory) says | deps.dev is asked here, which needs the owner's word |

**Not planned:** a solver of our own, a second scanner, running Maven or Gradle inside Audit, and writing a
`pom.xml`. Audit names the change; the owner or the Agent makes it.

## Research behind the plan

- **Four read-only reviews of the code on `stage`,** each by an agent on Opus, before the first draft.
- **Cases with real Maven,** see above.
- **Two review passes of these pages,** each by an independent reviewer on Opus with its own Maven projects and,
  in the second, three demonstrations on a copy of the prototype.
- **A prototype of the search,** outside the repository. It holds the plan in two parts, the rule for fit,
  companions, forced routes and the target rule, with their tests. It was measured live on seven projects with
  real Maven as the check ([measured plans](#measured-plans)).
- **Three review passes of these pages.** The third read the sources of the samples and made four small
  projects; they are among the seven.
- **Earlier states of the search,** each measured: without a rule for fit; with the rule and one plan. Their
  outputs are in `<container>/_test-findings/audit-38-cases/out-fit/` and `out-fit-built/`.
- **Not determined,** and carried into the specifications as points for the session or as halt conditions:
  - the time of a search on the product, with the lookup by package at OSV;
  - whether a companion "take back" lets a later run find the migration on a project that has the first part
    (D-39): it is designed and not built;
  - whether the digest places a row for a value that is no package with one general change, keeps the order
    of a chain with one field, and can hold a second plan beside the lists of the first;
  - whether a location that holds `:` or `@` passes every place that reads a copy;
  - whether an application compiles or starts with a part applied. Maven builds the dependency tree of the
    changed projects; none was compiled or started, and the plan says so itself.

## Scope and next decisions

**Not in this lane:** `audit compare`, `--member`, the Agent's reading of the plan and its texts, lifecycle,
freshness, publishers, support dates, usage, `gradle.lockfile`, a plan for a project of the level `built`,
archives, a shared cache for registry documents, exclusions and removals as moves, and a published sample under
`docs/samples/`.

**For the owner,** each as one question with the designer's recommendation:

| # | Question | Recommendation |
|---|---|---|
| D-37 | A plan in two parts, both shown in full, the first part first: what can be done inside the major line, and a second plan that crosses it? | **Yes.** It is built and measured. The first part is what a team applies today; the second is honest about being a migration; neither hides the other |
| D-39 | After the first part is merged, a new run finds no migration, because the first part's properties hold packages where the parent's raise needs them. May a step take back a value that the project wrote over what its parent manages, as a companion of the raise of that parent? | **Yes, and build it before the Agent reads plans (phase 4).** Until then: the saved plan says which rows to take back, and the small addition, a misfit that names the value that holds the package, should go in with 38e. The companion removes a line that a person wrote, so it is yours to allow |
| D-13 | The target of a value: the release that leaves the fewest advisories, then the fewest misfits, then the lowest? | **Yes, with one change that is not built:** of releases that leave the same, the lowest minor line and in it the newest patch. Evidence for the rule: verademo's parent 2.7.17 against 2.4.11, one LDAP family at one version, fewer trials. Evidence for the change: the rule stops at 2.7.17 where 2.7.18 exists, and every developer will ask why |
| D-15 | May a plan hold changes that clear an advisory and leave a library with another version than it asks for? | **Not in the two parts. Offer the forced changes as an option of the run,** counted apart, each with what it holds below what. The price of keeping them out is not always small: verademo reaches 31 of 33 with them, at 23 misfits; and for Guava under Guice the forced route is the only fix, and it is what most teams apply |
| D-38 | To confirm: a step may not leave a library further from what it asks for than it already was; it is completed or refused. | **Confirm.** Built, measured, and checked by the third review: no plan ends with a misfit that is new or larger |
| D-30 | Is `apart` part of the rule, and does it stay with "of its own group"? | **Yes to both.** It catches one module of a release moved alone. Without "its own group" it would catch Jackson's modules of other groups and also pairs by chance; the plan says instead that it does not see such a family |
| D-32 | May one step hold further changes that it needs to fit, up to sixteen, and may one of them cross a major line in the second part? | **Yes.** Measured: BenchmarkJava's step has seven, verademo's first step of the second part has three, one of them across a major line and marked |
| D-25 | The bounds 400 trials, 300 seconds and 5,000 documents? | **Provisional.** The most that a project used was 166 trials, 1,713 documents and 116 s on a busy computer. Fix the time after it was measured on the product |
| D-33 | May a step add advisories to a copy that stays open, if the row names them? | **Yes, named.** The target rule already prefers the release that leaves fewer |
| D-23 | Is "copies and no plan" right for a project with a private package and for every project of the level `built`? | **Yes for now.** Phase 6 can plan beside a supplied inventory |
| D-21 | One way to ask OSV, by package, although the prototype measured with another? | **Yes.** Fix the time bound after 38c measured it |
| D-24 | The Java level as one limit of the project, not as a word on each recommendation as the proposal had it? | **Yes** |
| Phase 4 | Is a managed version an override for the Agent, the exception there, or an ordinary change? | An override: it forces a version that the dependent did not ask for. The text can word it for Maven |

## How to build from here

The work goes on in the same session that built phase 1. This section replaces a prompt.

**What stands where, on 2026-12-26:**

| Thing | Where | State |
|---|---|---|
| 37a to 37d | Pull requests #701, #706, #707, #712, one stack | Open, in review |
| 37f, the supplied inventory | #723, on 37d | Open |
| 37e, report texts and guides for Maven | #728, on 37f | Open |
| 38f, the Agent's coverage | #719, on 37d | Open |
| This plan | #704 | In review |
| The resolver: trials, releases, publish times, the rule "may follow", `Edge.Asked`, type and classifier, `Graph.Files` | In #706 and #712 | Built |
| The resolver: `Graph.Unversioned`, the edit for it, `Value.Readers` | The prototype, with tests and Maven's case | Ready to move, 38b |
| The search in two parts: fit, companions, forced routes, the target rule, the record, the rows, `ApplyEdits` | The prototype, with tests, seven measured projects and Maven's check | Ready to move, 38e; the row types, 38d |
| One way to ask OSV | — | Not built, 38c |
| The designer's three additions: the newest patch of a line, the value that holds a package, the companion "take back" | — | Not built; D-13 and D-39 |

**Which page rules.** The builder keeps a list of what there is to move. Where it and a page of this lane
differ on where a package goes or which slice takes what, the page of the slice is right. The search and the
function that makes rows in files are one package, `audit/internal/mavenplan`, in 38e. The types of a row in
`remediation.json` are 38d's.

**In the order of the table of pull requests:**

1. **The owner's word on D-37, D-39, D-13 and D-15,** with the measured plans.
2. **38a,** copies, on top of 37e.
3. **38b:** the three additions of the resolver. While #706 is open they can go there.
4. **38c,** the advisories, and the measurement of the lookup and of the search's time on the product.
5. **38d,** the rows and the two parts, with the fixture by hand.
6. **38e:** the move of the search into the repository, and the records.
7. **38g,** the guides.

### Rules for the implementing session

The rules are those of [phase 1](../37-java/README.md#rules-for-the-implementing-session), with these changes:

- **Run log:** `.zazz/ephemeral/audit-38-run-log.md`.
- **Golden files.** A slice of this lane changes golden files only under `audit/testdata/maven/`, and only those
  that its specification names.
- **Network.** 38b records the registry documents of its new cases once and runs Maven on them in the container.
  38c records the answers of OSV for its fixture once. The live checks of 38c and 38e read Maven Central and OSV.
  No paid model call is part of this lane. Every test runs without network.
- **Stop and ask the owner** as phase 1 says, and also when a decision marked **Owner** has to be taken to go
  on, when a decision turns out wrong, or when a place of the shared engine needs a branch for Maven that a
  specification did not name.

## Change log

**Review pass 1, 2026-12-25.** The plan became sequential; the Agent's needs got their section and the slice
38f; D-27 and D-28 were added. The outcomes are in the history of the pages.

**Review pass 2, 2026-12-26.** Two boulders, nine rocks, seven pebbles, three sand. Each has its outcome in the
change log of the page that it concerns. In this plan:

| Finding | Outcome |
|---|---|
| 1, boulder: a plan can put libraries together that contradict each other | D-30, D-31 and D-32 are new; D-15 has the switch and the evidence; [measured plans](#measured-plans) has the first plans, the count of misfits, the trial of the rule and what the three plans become. 38e, "Fit" and "What a misfit does" |
| 2, boulder: `managed_not_applied` is gone | D-28 has new content: the row is the whole entry. Owner point 4 of the first plan is gone: the resolver applies managed scope and exclusions |
| 3, rock: most of 38b and part of 38c is built | The slice table has a column for the state. 38b and 38c say what is built and are cut to what is left. The names are the built ones |
| 4, rock: type and classifier | D-12, D-18; 38b, 38d, 38e |
| 5, rock: two versions of one package in a module | D-17; 38a |
| 6, rock: a change may make an open copy worse | D-33, decided on purpose: named |
| 7, rock: a shared property | D-13; 38b `Value.Readers`; 38e |
| 8, rock: a spent budget can throw pins away | D-25: the best plan is kept, and what best means |
| 9, rock: two ways to ask OSV | D-21: one, and a measurement before the time is fixed |
| 10, rock: the scanner and the facts disagree | D-34 |
| 11, rock: start conditions, and the level `built` | [How to build from here](#how-to-build-from-here) names the open pull requests and what stands in for 37e. D-23, the parity table and phase 6 say what a `built` project gets |
| 12, pebble: the measured plans | In this page, with their bounds |
| 13, pebble: a release that is too new | D-20; 38d, 38e |
| 14, pebble: alternatives | D-18: two kinds, from the candidates tried; no minimum, with the reason |
| 15, pebble: the order for a person | D-36 |
| 16, pebble: a parent raise that leaves a declaration without a version; a profile that was not active | D-32 and the reason `declaration_loses_version`; 38b states the profile |
| 17, pebble: privacy | D-35, with criteria in 38c and 38e |
| 18, pebble: two functions name the files read | `Graph.Files` is the one; 38b |
| 19, sand: stale names | Out of 38b and 38c |
| 20, sand: the index rows | The new text of both rows is written and goes in with this revision: seven specifications, and what is built |
| 21, sand: the guides | 38g |
| D-24 departs from the proposal | Said in D-24, and put to the owner |
| Test scope | 38e: only an aim in the scope that was asked for is searched for. The prototype has to change |

**Built and measured, 2026-12-26.** The search was built as a prototype with the rule for fit, companions and
forced routes, and with one rule that the designer had not designed: another order. It was measured on the
three samples, and real Maven confirmed the changed projects. The pages were brought up to it. The designer's
one recommendation against that build, on a misfit that a step widens, was then built and measured too, and the
pages describe it as the rule.

| Point | Outcome |
|---|---|
| The three states of the search, the bounds, the check with Maven | [Measured plans](#measured-plans) is new |
| 1, 2: the order rule and the orders that were tried | D-37 is new; D-16 says that it holds inside one order; 38e "The order of the plan"; 38d `orders` |
| 3: a misfit that a step widens | D-38 is new: a step may not make a misfit larger. First built as a name on the row, then as the rule; 38e "Fit" and "What a misfit does"; 38d has no `widens` |
| 4: the budget | D-25: 400 trials, 300 seconds, 5,000 documents; the time waits for a measurement on the product; 38e "The budget" |
| 5, 6: which of two follows; a companion round that reads less | D-32; 38e "What a misfit does" |
| 7, 12: the order of a left copy's reasons | 38e "What a misfit does" and "The records" |
| 8: the text that stands in the file | 38d `from`; 38e "The records" |
| 9: what a relocated package asked | 38b "What is built" |
| 10: the misfits at the start | 5, 10 and 64: D-30 and 38e |
| 11: the aims | `Policy.Aims`: 38e |
| 13: the values of a look | 38e "The shape", "Live and saved" |
| What is built in the resolver | The slice table, the contracts, [how to build from here](#how-to-build-from-here); 38b is cut to three additions |
| D-15 | Restated with the measured numbers. The recommendation stays |
| The record of the prototype | [PROTOTYPE-CHANGES.md](PROTOTYPE-CHANGES.md) says for each change that it is built and which test shows it, and what is not built |

**Review pass 3, 2026-12-26, and the plan in two parts.** 1 boulder, 4 rocks, 7 pebbles. The search was
revised, built and measured live on seven projects, and the pages were brought up to it. Where a page says
"not built", it is the designer's recommendation and not what the prototype does.

The rows of earlier passes describe the revision of their day. Where one of them names the order rule, a list
of orders, `widens`, "the best plan" or a criterion by its number, this entry replaces it.

| Finding or point | Outcome |
|---|---|
| 1, boulder: the reader got only the plan that starts with a migration | D-37 is replaced: a plan has two parts, both shown in full. D-16 and D-36 are per part. [What a reader sees](#what-a-reader-sees) has "the first part, in its order, stop after any step" and "the second part, as a whole, on the project as it is". The order rule is gone. 38e "The two parts"; 38d |
| Why the second part does not stand on the first | [Measured plans](#measured-plans) and 38e "The two parts": 0 of 20, 0 of 15, 8 of 12 against 25, 20 and 11 |
| The open question: a project that has the first part | D-39 is new: what is built, and two additions that are not. A question for the owner |
| 2, 4, rocks: the target | D-13: the target rule, both rules side by side, and the release that it stops one short of; 38e "Which releases are tried" |
| 3, rock: "two refusals" | Gone. 38e describes the search as built and "how far the search looked" |
| 5, rock: a step fits and is still broken | D-31: the claim. [Verification](#verification-and-review): the stop rule's old remedy is replaced by it, with the three cases as the reason |
| 6, pebble: `across` refuses good fixes | D-15, with the case of Guice and Guava; 38e, the table of limits |
| 7, pebble: the bound on companions | D-32: sixteen, counted as written, with reasons of their own |
| 9, pebble: contradictions and stale facts | D-32 no longer says that no companion crosses a major line: none does in the first part, one can in the second. 37e is pull request #728, so 38a stands on it and the question "Phase 1" is gone. D-15 no longer names a number of steps. The table of pull requests and "in this order" agree |
| 10, pebble: the move described in three ways | [How to build from here](#how-to-build-from-here): which page rules; one package for the search and for `ApplyEdits` |
| 11, pebble: the code-change hint | D-18 and a row of the [parity](#parity) table; 38e "The records"; 38d |
| 12, pebble: privacy for Maven Central | D-35 covers both hosts, with the exception that the guide of phase 1 states; 38e criterion 11; 38c |
| The numbers | [Measured plans](#measured-plans): seven projects, the check with Maven, the two rules for the target. D-25 |

