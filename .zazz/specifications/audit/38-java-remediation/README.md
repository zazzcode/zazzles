# Audit 38 · Dependency Audit for Java · Recommendations and the way to parity · Implementation plan

[Phase 1 plan](../37-java/README.md) · [Proposal](../../../proposals/audit-java.md) ·
[Capabilities](../../../proposals/audit-java-capabilities.md) · [Results of step 0](../../../evaluation/audit-java-step-0.md) ·
[Research and learnings](../../../learnings/audit-java/README.md)

**Drafted 2026-12-25, revised 2026-12-26 after two review passes.** A plan alone gives no permission to build.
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
| verademo: 33 vulnerable packages and 162 advisories, with the version that fixes each. No plan | A plan in steps. Each step is one change of one value in one `pom.xml`, with the few changes that it needs to fit: the file, the value, from, to, the copies it clears, what is left. Each step was tried: Audit resolved the changed project and looked | The team that has to fix it |
| `digest.md`: `copies not computed (unsupported: ecosystem)` | The same table, queries and report sections that a Node project has | Readers and agents that already read these files |
| Nobody knows whether a proposed version brings a new vulnerable package, how much else it moves, or whether the libraries still go together | The plan as a whole was resolved once more; every package that it moves was checked against every published advisory; each row says how many other packages move; and no step leaves a library with less than it asks for. What clears and does not fit is shown apart | Reviewers of the change |

## Work bundle

**Outcome:** `audit run --remediation-facts` on a Maven project writes copies, recommendations and one ordered
plan, in `remediation.json`, `digest.md`, `dependencies.jsonl`, `report.html`, `summary.md` and `audit query`.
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

Many tools plan dependency changes. They share four steps, and this plan takes all four:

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
4. **Take the smallest changes that clear the most, in order, and check them together.** The choice is the route
   order that Audit already has: a move inside the breaking line before one across it, a raise before a pin. The
   plan is a chain: each step is tried on top of the ones before it, and the whole is resolved once more.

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

A prototype of the search was run on the three samples on 2026-12-26, on the resolver as built. The saved plans
are in `<container>/_test-findings/audit-37/plans-2026-12-26-new-core/`. All runs had the bounds 200 trials and
300 seconds, and asked OSV by name and version with a client of the prototype, not with the lookup that
[38c](38c-maven-release-facts.md) chooses.

**Without a rule for fit:**

| Sample | Vulnerable packages | Cleared | Changes | Trials | Documents | Seconds |
|---|---:|---:|---:|---:|---:|---:|
| verademo | 33 | 30 | 19 | 84 | 1,486 | 74.6 |
| WebGoat | 3 | 3 | 3 | 4 | 531 | 6.7 |
| BenchmarkJava | 15 | 9 | 3 | 18 | 452 | 14.0 |

**The same plans, replayed with a count of the edges on which a library does not get what it asks for,** by a
small program in a copy of the prototype. It counted two kinds, below and across a major line:

| Sample | Edges | Misfits before the plan | After the plan | What the plan adds |
|---|---:|---:|---:|---|
| verademo | 131 | 4 | 58 | 55. Eight of the 19 changes add none; they clear 11 packages. Nine changes add misfits across a major line; they clear 17. The raise of `keycloak-saml-core` to 26 alone leaves 19 libraries asking for Jakarta packages of another major version |
| WebGoat | 500 | 10 | 10 | None |
| BenchmarkJava | 479 | 46 | 49 | 6, all one patch below: a package held at 1.0.0 where two libraries ask for 1.0.1, and four siblings held behind a pinned one |

**With the rule tried in that copy.** A change whose trial adds a misfit is refused. No companion was built,
so each change stands alone. The first run had the kinds `below` and `across`; the second also had `apart`, which
is the rule of this plan ([D-30](#shared-design-and-decisions)).

| Sample | Kinds | Cleared | Changes | Left | Trials | Documents | Seconds |
|---|---|---:|---:|---:|---:|---:|---:|
| verademo | `below`, `across` | 13 | 10 | 20 | 159 | 1,588 | 81.8 |
| verademo | all three | 9 | 7 | 24 | 180 | 1,561 | 94.0 |
| WebGoat | both runs | 3 | 3 | 0 | 4 | 531 | 7.7 and 6.9 |
| BenchmarkJava | both runs | 8 | 2 | 7 | 20 | 460 | 18.4 and 14.3 |

**What the three plans become under the rule of this plan.** Measured means: the search was run with the three
kinds and without companions. Everything about companions is reasoning from the refusals of that run and was
not run.

| Sample | Cleared by steps that fit | A release clears and does not fit: shown apart, not counted | Left without a route |
|---|---|---|---|
| WebGoat | **3 of 3,** measured | 0 | 0 |
| BenchmarkJava | **8,** measured: a raise of a declared library clears 2, and the project's own Spring property from 5.3.39 to 7.0.10, across the line, clears 6. **Up to 10** with companions: a managed version with its four siblings set with it (1), and `hibernate-core` at 5.3.38.Final once the releases of every reader are used (1) | 1 until companions are built: `api-ldap-client-api` | 5: no higher release is clear, or the only higher one is older than the installed one. And `hibernate-core`, until the releases of every reader are used |
| verademo | **9,** measured, by 7 changes: three raises of declared versions and four added properties. **Up to 12** with companions inside the line: `log4j`, `commons-fileupload` and `logback-classic` each need one more package set to what is asked | **21** in the measured run, 18 if the three above are completed: `keycloak-saml-core` and `xmlsec`; four packages of Spring Boot; six of Spring Framework; `snakeyaml`; `logback-core`; `log4j-api`; `plexus-utils`; two Sling packages | 3: `commons-httpclient`, `mysql-connector-java`, `plexus-archiver` |

What the measured run of verademo shows beside the numbers:

- **The raise of the parent from 2.3.1 to 2.5.5 does not fit alone.** The project sets `spring-boot-devtools` and
  `spring-boot-starter-web` with its own property, and they stay at 2.3.1 beside a `spring-boot` of 2.5.5. The
  companion is that property. The search cleared the two packages of that step with two added properties
  instead.
- **For eleven of the 21, the route that fits is one step:** the parent across the line, from Spring Boot 2 to 3.
  The search tried it six times, and each trial ended because `javax.servlet:jstl` then has no version. With
  companions that step gives `jstl` the version it had and lets the project's own property follow. Whether it
  then fits and what it clears was not run and cannot be said. If it does not, the reader sees the route, why it
  stopped and what is missing.
- **The third kind costs two pins that were probably fine.** Two Sling packages have one group and, by chance,
  one version; a pin of one is read as taking them apart. It is shown apart and not counted.
- **A value that never fits is tried six times.** 156 of the 179 candidates were refused for fit, 88 of them as
  the third or a later refusal in a row of one value on the same edges. The search gives a value up after two
  such refusals ([38e](38e-maven-plan.md)).

## Phase 2 · Maven recommendations

### Why we need this

It is the part of parity with the most value: the report stops at "this is wrong" without it.

| Slice and specification | State | Why we need this | Result after merge | Proof |
|---|---|---|---|---|
| [38f · The Agent's coverage reads a Maven run](38f-agent-reads-maven.md) | **Built,** pull request #719 | The Agent listed nothing for a Maven bundle | `remediate coverage` binds a Maven run to the commit and lists its findings. No recommendations | Its own page |
| [38a · Copies from the inventory](38a-maven-copies.md) | To build | The plan, the digest and the queries count affected copies. A Maven project has none | A Maven or Gradle project with an inventory has copies. `audit query copy` and `why` answer | `TestMavenCopies`, `TestTwoVersionsInOneModule` |
| [38b · What the plan still needs from the resolver](38b-maven-trials.md) | **Mostly built** in phase 1. About 8 files are left | The resolver says where a version is written and resolves a changed project. It does not yet say what a library asks for before management, or which declaration lost its version | `Edge.Asked`, the declarations without a version as values, every reader of a value, type and classifier | `TestEdgesSayWhatWasAsked`, `TestLostVersions` |
| [38c · The advisories of any version](38c-maven-release-facts.md) | **Partly built** in phase 1: release lists, publish times, the rule "may follow". About 16 files are left | A fix target is checked against the advisories of the installed version only | The advisories of every affected package, saved; one way to ask OSV; `audit query release` for Maven | `TestMavenAffectedEqualsOSV`, `TestOneWayToAskOSV` |
| [38d · A plan row can be a change of a manifest value](38d-manifest-change-rows.md) | To build | A plan row moves a package at a location. A property, a parent and an import are not packages, and Maven has no command | The records, the digest and the reports carry and show a step with its changes, what else it moves, what does not fit, and the order of a chain | `TestManifestChangeRows`, `TestRowTextIsComplete`, `TestRowsKeepThePlansOrder` |
| [38e · The Maven plan](38e-maven-plan.md) | A prototype exists outside the repository; [its changes](PROTOTYPE-CHANGES.md) are listed | Nothing decides | Recommendations and one plan for a Maven project that Audit resolved: steps that fit, forced routes apart, the whole resolved once | `TestRules`, `TestPlanIsResolvedAsAWhole`, `TestRowAloneRebuildsTheTrial` |
| [38g · The guides](38g-maven-plan-guides.md) | To build | 38e makes plans that no guide describes | The guides say how a Maven plan is made and read | `TestEveryMavenReasonIsDocumented` |

## What a reader sees

| Task and starting state | What the product shows | Recovery | Acceptance check |
|---|---|---|---|
| Run Audit with `--remediation-facts` on a Maven repository | `digest.md` with an action table, in the order in which to make the changes. A row names the file, the value, from and to, and how many copies it clears. No command is printed: Maven has none | — | 38e criteria 1 to 3, 38d criterion 5 |
| A vulnerable package comes from a parent POM | One step. Raise the parent, when a release inside the breaking line clears the copies. Else add the property that the parent reads, which moves the whole family. Else raise the parent across the line | — | 38e criterion 5 |
| A vulnerable package is brought in by another package | A step for the declaration that brings it in, when a release of that one clears it. Else a managed version to add, with the packages that must move with it | — | 38e criterion 5 |
| A change needs a second one to fit | One row with both: "and set `commons-io` to `2.19.0`, which `commons-fileupload` now asks for" | — | 38e criterion 6, 38d criterion 8 |
| A release clears a copy and does not fit | The copy is left. Its row names the release, the change that would force it, and what it would hold below what. It is not counted as cleared | Raise what leads it, when the row of that value says how; or migrate | 38e criterion 6, 38d criteria 2 and 8 |
| A raise of the parent takes a managed version away | One row with both: the parent, and the declaration given the version it had. Where that cannot be written, the copy is left and the row names the declaration | Give the declaration a version | 38e criterion 6 |
| A change moves much else | The row says how many other packages move, names those that cross a major version or end lower, and names the open copies that get advisories they did not have | Choose another row, or the alternative that the row lists | 38d criterion 8, 38e criterion 6 |
| A managed version would take the place of an entry that has a scope or exclusions | The row names them as part of the entry to write | — | 38e criterion 4, 38d criterion 6 |
| No release clears a copy | The copy is listed as left, with the reason | Wait for a release, or replace the package | 38e criterion 8 |
| The clearing release is too new | The copy is left, with the publish time and when the wait ends | Run again after that time | 38d criterion 8 |
| The time, the number of trials or the number of documents runs out | The plan is the best one that was reached, resolved as a whole. The copies that are still open are left with `trial_limit`, and the run says why it stopped | The run names the copies that it did not reach | 38e criterion 7 |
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
phase 1.

## Shared design and decisions

The decisions continue the numbers of [phase 1](../37-java/README.md#shared-design-and-decisions). A
specification says which decision it rests on. **Owner** marks a decision that the owner has to take or confirm;
[the questions](#scope-and-next-decisions) put each as one question with a recommendation.

| # | Decision | Why | Rejected |
|---|---|---|---|
| D-11 | A recommendation is found by trial: change the files in memory, resolve again, read off what moved. No code says what a change will do | The cases show seven behaviours that a rule would have to get right, and the review of phase 1 found prose rules about Maven wrong more often than measured cases | A range-based search as for Node. `osv-scanner fix`: one patch, 286 s, and it writes the file ([step 0](../../../evaluation/audit-java-step-0.md#osv-scanner-fix)) |
| D-12 | Two moves. **Raise:** the value of the project at the nearest version that decides: a declared version, a managed version, the version of a parent or of an import, or a property that one of them reads. **Pin:** a value that the project adds: the property that the deciding version text reads, or a managed version, with its type and classifier. A companion (D-32) is one of these two moves, or a version written into a declaration that lost its own | Both follow from one fact, where the version is written. Four sections of a POM can hold a version, and the format is closed | A list of "strategies". Exclusions, removals and replacements as moves: they change what is installed, not which version |
| D-13 **Owner** | The target of a value is the lowest release that clears. For a value that is the package's own version, the advisories give it and one trial confirms it. For a value that leads other packages, it is found by halving the list, below the newest release that does no harm. The releases of a value are those that every package that reads it has | The smallest change that works. Halving needs at most 15 trials for 250 releases. A property that two packages read must not be searched with the releases of one | The newest release. Every release in turn. Node's rule, the highest release on the same major line: Maven has no range that already admits the line, and a higher target moves more packages with it |
| D-14 | A release **may follow** an installed version as the built rule says ([38c](38c-maven-release-facts.md)): no pre-release by Maven's order, the same flavour, and numbered by date only if the installed one is. In a search it must also have been published at or after the version in use, and be old enough (D-20) | The built rule keeps `-jre` with `-jre`, lets a build date change, and keeps a 2004 snapshot away from `1.6.1`. The publish time keeps out a higher number that is older | A list of words such as `alpha` and `beta`. The narrower rule of this plan's first version, which refused Jetty's releases |
| D-15 **Owner** | Which change an aim gets is decided by the route order that Audit has, `facts.StepRank`: a raise inside the breaking line, a pin inside it, a raise across it, a pin across it. **A change that clears and does not fit is forced, and forced changes are kept apart.** By default "apart" means: listed with the copy as its forced route, not applied, not counted as cleared. One switch, `Policy.Forced`, makes it mean: a second part of the plan, applied after the first, counted on its own, each row with what it holds below what | One rule for every ecosystem, and one rule for both answers. The evidence is verademo: 17 of the 30 packages that the first plan cleared came from nine changes that add misfits across a major line, and the result has Spring Boot 3 beside Spring Boot 4 beside Spring Boot 2.5. With the rule, 9 are cleared by steps that fit and 21 are shown apart | Counting such a pin as cleared, as the first plan did. Refusing it without a word: the reader would not see that a release exists |
| D-16 | The plan is a chain. Every trial is the steps accepted so far and one more. The raises come first; the pins are searched on the project that the raises left. A raise across the line is taken only for the aims that no pin inside the line cleared, and the pins are then searched again. The whole plan is one more look, with every module; a plan that this look does not confirm is not written | A pin can then never hold a version below what a raise gives, and two changes that are right alone cannot undo each other unseen | Choosing every change on the project as it is and repairing the combination afterwards |
| D-17 | A copy is one package in one module. Its location is the module's path and the name: `app:org.yaml:snakeyaml`. A module that holds two versions of one package, for two of its artifacts, has two copies, and only these have the version in their location. A plan treats the package in the module as one aim | Maven settles a version for each artifact; almost always that is one for a package. The copy record has one version | A separate "module package" record. The version in every location: no copy could then be followed through a change |
| D-18 | The records stay. A step that raises is the action `direct-upgrade` of a declared value; a step that pins is the next step `override`; a forced route is the next step `upgrade-blocked` with what does not fit. New optional fields: `manifest_changes`, a list, because a step can hold companions; `also_moves`; `misfits`; and the mark `chain` on a plan. Alternatives of the kinds `within_line` and `full_coverage` come from the candidates that were tried. No action value and no status is added | The digest already builds a row from the controller of a recommendation, and the route order already ranks `upgrade-blocked` last | New action values for parent, import and property. A `minimum` alternative: the target is the minimum |
| D-19 | A saved run holds what the run observed: every look of the search with what moved and what did not fit, the values of the aims, every release list, publish time and advisory answer that was asked for, and why the search stopped. It holds no registry document and no `pom.xml`. A replay decides again from these and resolves nothing | Small, no secret of a `pom.xml` enters the bundle, and the decision is a pure function that tests can feed by hand | Saving every document and the POM files |
| D-20 | The publish time of a release is the registry's `Last-Modified` of its POM. Audit's floor for the age of a release (`--min-release-age`) applies to Maven targets and to what a trial brings in. A release that is too new is passed over, and where it is the reason that a copy is left, the row carries its publish time and when the wait ends, as a Node row does | No second service: the document is read with one request and kept for the trial | The deps.dev API |
| D-21 **Owner** | One way to ask OSV: by package name, with the lookup that candidates use today; Audit matches the ranges itself. The prototype's second client, which asks by name and version, is not moved into Audit; it records the expected values of one test. A package that is asked for after the lookup bound is spent is unknown | One client, one saved form, one set of bounds. A request for a package serves every version that a search looks at | Two clients. The time of the chosen lookup for a whole search is not measured yet; 38c measures it on verademo and WebGoat before D-25's time is fixed |
| D-22 | No command is printed for a Maven row. The row names the change. `command_reason` is `template_not_implemented` | Maven has no command that edits a dependency. The pnpm rows are the model | A printed `mvn versions:…` command |
| D-23 **Owner** | A plan is made only for a Maven project that Audit resolved itself and completely: level `resolved`, `audited`. A project that failed with its libraries kept gets copies and no plan. A project of the level `built`, a Maven project with an inventory from the owner's build or any Gradle project, gets copies and no plan | A plan on a graph with a hole could move the hole. For `built`: Audit did not resolve the files, so it cannot say where a version is written or try a change against what the build installs; Gradle has no `pom.xml` and no resolver outside Gradle. It is also what keeps the names of private packages away from OSV during a search | A partial plan. The review notes that one private package is common in companies: such a project is audited through `--java-inventory` since 37f, and gets findings and copies |
| D-24 **Owner** | Which Java a release needs is not checked in this lane. A Maven project whose candidates were evaluated carries one stated limit, among the limits of the project. This departs from the proposal, which wanted `release_requirement_unknown` on each recommendation | A POM does not say it. One statement for the project says the same as the same word on thirty rows, and the Agent reads a reason on a recommendation as a gap of that recommendation | The proposal's form |
| D-25 **Owner** | Three bounds for the search of a project, and the first that is reached ends it: 300 seconds, 400 trials, 5,000 documents. The first look and the look at the whole are outside them. **The best plan that was reached is kept:** fewer open aims; then fewer advisories that open aims did not have at the start; then the later one. Its open aims are left with `trial_limit`. The candidates' closed list of limits gets `trial_time`, `trial_count` and `trial_documents` | Measured: verademo needed 180 trials, 1,561 documents and 94 s with the rule for fit, under bounds of 200 and 300 s. Companions add trials. The time is not final: it was measured with another OSV client | The first draft's 200 trials in 120 s. A reserve of time for the whole: a look that always runs needs none. Throwing found pins away when the time ends between two steps |
| D-26 | Recommendations come before the rest of Gradle and before the Agent's reading of a plan | The owner's priority | — |
| D-27 | A row says what else its step moves: how many other packages, and by name those that cross a major version, end lower or change scope | A raise of the parent moved 32 other packages in the plan of verademo | Hiding it in `remediation.json` only |
| D-28 | **The row of a pin is the whole entry to write.** A managed version that is added takes the place of the entry in force. Where that entry sets a scope or exclusions, the change carries them by name, from `Value.Keep` of the resolver, in `manifest_changes`, in both schemas and in the text of the row. A test builds each edit from the saved row alone and gets the tree of the trial | Maven replaces the whole entry (measured: an excluded package comes back, `test` becomes `compile`; written with both, only the version moves). `Apply` writes them, so the trial had them; a row without them would be another edit than the one that was tried | The first version of this decision, which read the fact off a limit that the resolver no longer has |
| D-29 | The Agent reads a Maven run on its supervised way. Built as 38f | The signed way needs the digest of a committed lockfile | — |
| D-30 **Owner** | **Fit.** An edge fits when the library gets the version that it asks for in its own POM, before the project's management, or a higher one inside the same major line. It does not fit when it gets a lower one (`below`), a higher one of another major line (`across`), or, where a library asks for a package of its own group at its own version, another one (`apart`). A look adds a misfit when it has one that the look before it did not have, or had smaller | It is Maven's own check, `requireUpperBoundDeps`, made relative: the samples start with 4, 10 and 46 misfits, so zero cannot be demanded. `across`: the first plan put Spring 7 under libraries that ask for Spring 5, and nothing is below there. `apart`: a trial with the first two kinds accepted `logback-core` 1.5 beside the `logback-classic` 1.2 that asks for it at its own version. No name of a package is in the rule. `apart` is the one kind that reads a convention: measured, it also holds back two pins of packages that share a group and a version by chance | A list of families. The exact version: every pin would fail it. `below` alone |
| D-31 | **A step adds no misfit,** whether it raises or pins, inside the line or across it, and neither does the whole plan. A candidate that clears an aim and still does not fit after its companions is refused, and is the aim's forced route (D-15) | A reader applies a plan. A plan that probably does not start is worse than a copy that is left with its reason | Naming the misfit on a row of the plan and counting the copy as cleared |
| D-32 **Owner** | **A step is a change with the companions that make it fit.** A declaration that lost its version gets the version it had. A package held below what a library now asks for, inside the major line, is set to what is asked. Of two packages that go together, the one that stayed behind follows. At most three rounds and eight companions; one row, accepted or refused as one. No companion crosses a major line | It is what a person does, and each companion is read off the trial. Without it the rule refused BenchmarkJava's raise of Spring for one package held one patch below, and the raise of verademo's parent across the line stops at `javax.servlet:jstl` | Refusing without completing. A joint search over two values, as Node has: the trial names the companion, so nothing is searched |
| D-33 **Owner** | New advisories on an aim that stays open are named, not refused. They are compared with what the aim had at the start of the plan, named on the step and on the left copy, and the best plan prefers fewer | A raise of a parent moves open copies to other versions that are affected by other advisories, and later steps clear them: 11 advisories on three copies in verademo's first step. A strict rule would refuse most parent raises | Refusing. Saying nothing |
| D-34 | Where the scanner and the facts disagree: a copy that the scanner marks and for whose version the facts name no advisory is no aim and is left with `sources_disagree`. A copy that the facts call affected and the scanner did not mark is no aim; harm is still judged for it, in every scope | Every affected copy has one of three ends. A change must not bring a vulnerable test package into a run for production | Leaving both undefined |
| D-35 | **Privacy, as rules with tests.** OSV gets the names of packages that Maven Central holds, and nothing else. A module of the project is never asked about. A project with a package that Maven Central does not hold gets no search (D-23). A search reads at most 5,000 documents | The prototype does the first two; no page said so. Its command plans for a project with missing packages, which must not be carried over | — |
| D-36 | A reader gets the steps in the order in which they were accepted. A plan that is a chain says so, and the digest keeps its order | Each step was tried on the ones before it. A row that is moved up would be made on a project that it was not tried on | The digest's order by class and by copies cleared, for such a plan |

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
| `Explain`, `Apply`, `Value`, `Origin` and `Graph.Files` of the resolver | Phase 1, built | 38b adds `Edge.Asked`, `Value.Readers`, `Value.Type`, `Value.Classifier` and the declarations without a version. 38e adds no Maven rule of its own |
| The Maven policy of versions: order, range match, change size, pre-release, may follow | Phase 1, built | No later slice compares or filters Maven versions another way |
| The registry key `maven/<host>/<name>` in the candidate inputs, for the affected packages | 38c | 38e adds `trials` beside it |
| `manifest_changes`, `also_moves`, `misfits` and `chain` in the remediation and the dependency schema | 38d | 38e fills them. The Agent reads them in phase 4 |
| The rule for fit, and the record of a search | 38e | Phase 3 can compare two runs by it |

## Pull requests

The slices of phase 1 are open pull requests in one stack: #701 (37a), #706 (37b), #707 (37c), #712 (37d), and on
37d the two siblings #723 (37f) and #719 (38f). 37e is not built. This lane goes on top of 37f.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | State after merge |
|---|---|---|---:|---|---|---|
| 38f | `audit-38f-agent-reads-maven` | `audit-37d-maven-findings` | built | — | Its own page | The Agent lists a Maven project's findings |
| 38a | `audit-38a-maven-copies` | `audit-37f-supplied-inventory` | 30 | 37d, 37f | The goldens of the existing ecosystems keep their bytes | Maven and Gradle projects have copies. No plan |
| 38b | `audit-38b-resolver-for-plans`, or commits on #706 while it is open | `audit-38a-maven-copies` | 8 | The resolver as built | Every case and edit equals Maven offline; the results that exist stay | Unchanged for users |
| 38c | `audit-38c-maven-release-facts` | 38b | 16 | 37d | A saved Maven run with facts replays to the same bytes | `--remediation-facts` saves the advisories of affected Maven packages. `audit query release` answers |
| 38d | `audit-38d-manifest-change-rows` | 38c | 38 | 38a | A companion written by hand gives the rows of the page. No file of an existing ecosystem changes | Unchanged for users |
| 38e | `audit-38e-maven-plan` | 38d | 34 | 38a to 38d, the prototype with its changes | The probe's plan replays to the same bytes. Maven's tree of each sample with the plan applied from its rows equals the look at the whole | Maven projects get recommendations and a plan |
| 38g | `audit-38g-maven-plan-guides` | 38e | 14 | 38e | The documentation tests | The guides describe the plan |

The estimates come from the places that [the research](#research-behind-the-plan) found and from the prototype's
size, not from a trial diff. The warning and the cap are the settings of
[PR slices](../../../standards/pr-slices.md). A lower branch that changes after a higher one exists is merged into
the higher one. No branch that was pushed is rebased or force-pushed.

## Verification and review

| Example from the opening | Acceptance point |
|---|---|
| The seven rows of "what Maven does" | The resolver's `TestEditsEqualMaven`, and 38b criteria 1 and 6: each is a case, and Audit's trial equals Maven's tree |
| Each step was tried | 38e criterion 2 |
| The plan as a whole was resolved, and adds no misfit | 38e criterion 3; live, criterion 18: real Maven on the three samples with the plan applied from its rows |
| The contradiction of verademo's first plan | 38e criterion 6, its first row: the two pins are not both in the plan |
| A row is the whole edit | 38e criterion 4, 38d criterion 6 |
| Each row says how much else moves | 38d criterion 8, 38e criterion 6 |
| The same table, queries and reports as Node | 38a criterion 5, 38d criteria 1 to 9 |
| Rebuilt runs keep their bytes | 38c criterion 7, 38e criteria 13 and 14 |

- **Each draft gets its review passes** before the next branch is built on it, with a fresh reviewer for each pass
  ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)).
- **The stop rule holds for fit.** Two reviews found that a plan can be wrong in what it puts together: first a
  pin below a raise, then libraries that contradict each other. The answer of this revision is one rule that
  reads the edges. If a third review finds one more form in which a plan does not fit, no fourth kind of misfit
  is added. The approach changes: the plan keeps raises only, and every pin is a forced route.
- **Cost to watch,** recorded in the pull requests of 38c and 38e for the three samples: the trials, the
  documents, the time of the trials and the time of the lookups at OSV.
- **Real samples.** 38e runs the three samples live once, applies each plan to a clone from its saved rows, and
  lets real Maven, in the container, resolve the clone. The outputs go to `<container>/_test-findings/audit-38/`.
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
| One ordered plan | Yes | Only with a runtime projection | No | Yes, a chain, resolved as a whole | — |
| The plan's libraries go together | By the ranges of every selector | By the lock tool's own check | — | Yes, by what each library asks for (D-30) | Not checked: that the application starts |
| Digest rows, `dependencies.jsonl`, `query deps`, `dep`, `residual` | Yes | No | No | Yes | — |
| Plan in `report.html` and `summary.md` | Yes | Cards only | No | Yes, as Node | — |
| Alternatives on a row | Within the line, the minimum, full coverage | Projected ones | No | Within the line and full coverage, from the candidates tried. No minimum: the target is it | — |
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
| 4 · The Agent, the rest | The Agent reads the Maven plan; the Maven card and the other texts | Python, Composer | `maven` joins the list of ecosystems whose recommendations it reads; the action that it keeps gets `manifest_changes`, `also_moves` and `misfits`; a project without runtime rows gets a rule; the steps keep their order. The proof of a trial is `audit compare`, so phase 3 comes before | `agent/internal/intake/recommendations.go`. Evidence is ready for planning only with the status `available`. The texts under `agent/assets/` need the owner's approval. Whether the coding agent may run `mvn` in the target is the owner's decision |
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
- **A prototype of the search,** outside the repository, with saved plans of the three samples.
- **An experiment for this revision,** in a copy of the prototype: an edge got the version that the library
  itself asks for; the saved plans were replayed with a count of the edges that do not fit; and the search was
  run on the three samples three times, with a refusal of new misfits of growing strictness. No companion was
  built. The numbers are in
  [measured plans](#measured-plans); the program and the outputs are in
  `<container>/_test-findings/audit-38-cases/out-fit/`.
- **Not determined,** and carried into the specifications as points for the session or as halt conditions:
  - the plans of the three samples with companions;
  - whether the parent of verademo fits across the line with its companions;
  - the time of the lookup by package at OSV for a whole search;
  - whether the digest places a row for a value that is no package with one general change, and keeps the order
    of a chain with one field;
  - whether a location that holds `:` or `@` passes every place that reads a copy;
  - whether an application starts with a plan applied.

## Scope and next decisions

**Not in this lane:** `audit compare`, `--member`, the Agent's reading of the plan and its texts, lifecycle,
freshness, publishers, support dates, usage, `gradle.lockfile`, a plan for a project of the level `built`,
archives, a shared cache for registry documents, exclusions and removals as moves, and a published sample under
`docs/samples/`.

**For the owner,** each as one question with the designer's recommendation:

| # | Question | Recommendation |
|---|---|---|
| D-15 | May a plan hold changes that clear an advisory and leave a library with another version than it asks for, in the ways of D-30? | **No.** Show them apart, with what they would hold below what, and do not count them. Keep the switch out of the product until somebody needs it. The price is plain: verademo's plan clears 9 of 33 and not 30, and shows 21 apart. The first plan would probably not start |
| D-30 | Is `apart` part of the rule: a library that asks for a package of its own group at its own version must get that version? | **Yes.** It catches the commonest break of a pin, one module of a release moved alone. Its price is measured: two pins that were probably fine are shown apart |
| D-32 | May one step hold further changes that it needs to fit, up to eight? | **Yes.** It is what a person does, and each is read off the trial. Without it the strict rule leaves copies that one more line would clear |
| D-13 | Is the target the lowest release that clears, where Node takes the highest of the same major line? | **The lowest.** A higher target moves more, and Maven has no range that already admits the line |
| D-33 | May a step add advisories to a copy that stays open, if the row names them? | **Yes, named.** A strict rule would refuse most raises of a parent |
| D-23 | Is "copies and no plan" right for a project with a private package and for every project of the level `built`? | **Yes for now.** Phase 6 can plan beside a supplied inventory |
| D-21 | One way to ask OSV, by package, although the prototype measured with another? | **Yes.** Fix the time bound after 38c measured it |
| D-25 | The bounds 300 seconds, 400 trials and 5,000 documents? | **Provisional.** Confirm after the measurement of 38c and the live check of 38e |
| D-24 | The Java level as one limit of the project, not as a word on each recommendation as the proposal had it? | **Yes** |
| Phase 4 | Is a managed version an override for the Agent, the exception there, or an ordinary change? | An override: it forces a version that the dependent did not ask for. The text can word it for Maven |
| Phase 1 | 37e, the report texts for Maven, is not built. Build it before 38a, or let 38a's goldens stand on the tree as it is? | Build 38a on the tree as it is, and let 37e change its goldens when it comes |

## How to build from here

The work goes on in the same session that built phase 1. This section replaces a prompt.

**What stands where, on 2026-12-26:**

| Thing | Where | State |
|---|---|---|
| 37a to 37d | Pull requests #701, #706, #707, #712, one stack | Open, in review |
| 37f, the supplied inventory | #723, on 37d | Open |
| 37e, report texts for Maven | — | Not built. 37d documents Maven and words its limits itself |
| 38f, the Agent's coverage | #719, on 37d | Open |
| This plan | #704 | In review |
| The resolver's trials, releases, publish times, the rule "may follow" | In #706 and #712 | Built |
| The search | A prototype outside the repository, with saved plans | To change, then to move |

**In this order.** The part of the design that is still at risk comes first, and it is built where it is cheap
to change:

1. **In the scratch module:** the resolver's facts of 38b, `Edge.Asked` first, and then the prototype's changes
   1 to 6 of [PROTOTYPE-CHANGES.md](PROTOTYPE-CHANGES.md). The three samples are run after it. The result goes
   to the owner with D-15, D-30 and D-32 before the search is moved.
2. **38a,** copies, on top of 37f.
3. **38b** in the repository: the resolver's facts, as commits on #706 while it is open, else as the slice's own
   branch.
4. **38c,** the advisories, and the measurement of the lookup.
5. **38d,** the rows, with the fixture by hand.
6. **38e:** the rest of the prototype's changes, the move into the repository and the records.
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
