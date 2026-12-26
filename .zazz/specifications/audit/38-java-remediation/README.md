# Audit 38 · Dependency Audit for Java · Recommendations and the way to parity · Implementation plan

[Phase 1 plan](../37-java/README.md) · [Proposal](../../../proposals/audit-java.md) ·
[Capabilities](../../../proposals/audit-java-capabilities.md) · [Results of step 0](../../../evaluation/audit-java-step-0.md) ·
[Research and learnings](../../../learnings/audit-java/README.md)

**Drafted 2026-12-25.** A plan alone gives no permission to build. The owner starts the lane. This plan takes the
place of the outline "Later phases" of the [phase 1 plan](../37-java/README.md#later-phases), in another order
([D-26](#shared-design-and-decisions)). It needs [phase 1](../37-java/README.md) (slices 37a to 37e) merged. Where
the merged code differs from the specifications of phase 1, the merged code is the base, and the session records
the difference before it starts.

## Why we need this

After phase 1 a team with a Maven application sees its vulnerable packages, and no way out. The report says which
of 78 packages are affected. It does not say which line of which `pom.xml` to change, what else that change moves,
or in which order to work. A Node team gets all of that today.

Step 0 and the cases of this plan show that the answer is not obvious from the file. Real Maven, on small
projects ([the cases](#the-cases-real-maven-decides)):

| The owner writes | What Maven does |
|---|---|
| A managed version for `tomcat-embed-core` | That package moves. `tomcat-embed-websocket` stays behind |
| The property `tomcat.version`, under a parent that manages Tomcat with it | Both packages move |
| The same property, where the same entries come through an import | Nothing moves |
| A managed version for a package that the file declares with a version | Nothing moves |
| A managed version in the root of six modules | Three modules move. Two that are listed and do not inherit stay, and so does one that never held the package |

| Today, after phase 1 | After this lane | Who benefits |
|---|---|---|
| verademo: 33 vulnerable packages and 162 advisories, with the version that fixes each. No plan | A plan in rows. Each row is one change of one value in one `pom.xml`: the file, the value, from, to, the copies it clears, what is left. Each row was tried: Audit resolved the changed project and looked | The team that has to fix it |
| `digest.md`: `copies not computed (unsupported: ecosystem)` | The same table, queries and report sections that a Node project has | Readers and agents that already read these files |
| Nobody knows whether a proposed version brings a new vulnerable package | The plan as a whole was resolved once more, and every package that it moves was checked against every published advisory | Reviewers of the change |

## Work bundle

**Outcome:** `audit run --remediation-facts` on a Maven project writes copies, recommendations and one ordered
plan, in `remediation.json`, `digest.md`, `dependencies.jsonl`, `report.html`, `summary.md` and `audit query`.
A saved run replays to the same bytes without network. This is phase 2 below. Phases 3 to 7 bring the rest of
[parity](#parity), outlined here and not yet specified.

| Review question | Where to look |
|---|---|
| What do we know today? | [The cases](#the-cases-real-maven-decides), [results of step 0](../../../evaluation/audit-java-step-0.md#trials), [research](#research-behind-the-plan) |
| Which method, and why? | [The method](#the-method) |
| Where do the responsibilities and data move? | [Shared design and decisions](#shared-design-and-decisions) |
| What will a person see? | [What a reader sees](#what-a-reader-sees) |
| How do we know the whole change works? | [Verification](#verification-and-review) |

## The method

Many tools plan dependency changes. They share three steps, and this plan takes all three:

1. **Propose few changes, from where the version comes from.** Dependabot, Renovate and OpenRewrite change the
   value that sets a version: the declaration, the property it reads, the parent. OSV-Scanner's `fix` adds managed
   versions. Audit proposes both kinds, and only these two: **raise** the value of the project that sets the
   version, or **pin** the version with a value of the project's own.
2. **Do not predict. Try.** A resolver exists, and a second resolution of a changed project took 0.07 s to 2.4 s
   in [step 0](../../../evaluation/audit-java-step-0.md#trials). So Audit applies each proposed change to a copy of
   the `pom.xml` files in memory, resolves, and reads off what moved. Tools that have the package manager at hand
   do the same: they run it on the changed files.
   Audit's engine for Node cannot: it reasons about ranges and a lockfile, and its
   [planning rules](../../../../docs/audit/reference/rules/planning.md) are many because of that.
3. **Take the smallest changes that clear the most, and check them together.** The choice is the route order that
   Audit already has for a copy that an upgrade leaves: a move inside the breaking line before one across it, a
   raise before a pin. Then the whole plan is resolved once more.

What Audit does **not** take from that practice: a solver of its own, a search over all version combinations, and
any rule that says what Maven will do. Where this plan needs to know what Maven does, a small case project says
it, and real Maven's result is the expected value of a test.

### The five questions

1. **Which pattern is this?** A build whose versions come from a resolution, and that can be resolved again. A
   change is good when the resolution after it is clear.
2. **Which rule finds it?** Raise the nearest value that the project writes on the way to where the version is
   written, or write the version yourself; resolve; look. Three cases: a declared version
   (`declared-beats-managed`), a property under a parent (`parent-property`), a managed version in the root of
   modules (`modules`).
3. **Does it hold in every supported language?** The records, the route order, the digest and the reports are
   shared, and no place in them asks for Maven. The trial is new and belongs to any build that Audit can resolve
   again; today that is Maven. The part that reads Maven's files is a Language Adapter in the sense of the
   [design principles](../../../standards/design-principles.md): `audit/internal/parse/maven` answers "where is
   this version written" and "resolve these files". It reads and never judges.
4. **What is the simplest version, and what would be lost?** A managed version for every vulnerable package, as
   `osv-scanner fix` writes. Lost: packages that share one property split (the first row of the table above), a
   declared version is not moved at all (the fourth row), and one raise of a parent that clears many copies is
   never found.
5. **How does it fail, and does somebody see it?** A change that does not resolve, clears nothing, or brings an
   affected package is not proposed, and the record of the value says which trial ended how. A package whose
   advisories could not be read is unknown, never clear. A plan that does not hold when its changes are resolved
   together loses the change that broke it, and the copy is listed as left with that reason. A budget that runs
   out is a stated limit.

## Phase 2 · Maven recommendations

### Why we need this

It is the part of parity with the most value: the report stops at "this is wrong" without it. Everything in
phases 3 to 7 either reads what this phase saves (comparison, the Agent) or is independent of it (maintenance,
Gradle, archives).

| Slice and specification | Why we need this | Result after merge | Depends on | Proof |
|---|---|---|---|---|
| [38a · Copies from the inventory](38a-maven-copies.md) | The plan, the digest and the queries count affected copies. A Maven project has none: `unsupported: ecosystem` | A Maven project has copies: one for each affected package in each module, with its paths. `audit query copy` and `why` answer | 37d, 37e | `TestMavenCopies` |
| [38b · Trials: where a version is written, and the changed project](38b-maven-trials.md) | Nothing in Audit can say which value of a `pom.xml` sets a version, or what the project resolves to after a change | The resolver package answers both, tested against real Maven on nine cases with 21 edits and one plan of three. No command uses it yet | 37b | `TestEditsEqualMaven` |
| [38c · Facts about Maven releases](38c-maven-release-facts.md) | Audit cannot say which releases of a Maven package exist, which are eligible, when one was published, or which advisories hold for a version that is not installed | A run with `--remediation-facts` saves these facts for every affected package. `audit query release` answers for a Maven package | 37d | `TestMavenReleaseFacts` |
| [38d · A plan row can be a change of a manifest value](38d-manifest-change-rows.md) | A plan row today moves a package at a location. A property, a parent POM and an import are not packages, and Maven has no command | The records, the digest and the reports can carry and show "in this file, change this value from A to B". Nothing writes such a row yet | 38a | `TestManifestChangeRows` |
| [38e · The Maven plan](38e-maven-plan.md) | The four parts above are not connected | `audit run --remediation-facts` writes recommendations and one plan for a Maven project, each change tried, the whole plan resolved once. Replay is byte-equal | 38a to 38d | `TestMavenPlan`, `TestPlanIsResolvedAsAWhole`, `TestMavenPlanReplayIsByteEqual` |

## What a reader sees

| Task and starting state | What the product shows | Recovery | Acceptance check |
|---|---|---|---|
| Run Audit with `--remediation-facts` on a Maven repository | `digest.md` with an action table. A row names the file, the value, from and to, and how many copies it clears. No command is printed: Maven has none | — | 38e criteria 1 to 3 |
| A vulnerable package comes from a parent POM | One row. Raise the parent, when a release inside the breaking line clears the copies. Else add the property that the parent reads, which moves the whole family. Else raise the parent across the line | — | 38e criterion 4 |
| A vulnerable package is brought in by another package | A row for the declaration that brings it in, when a release of that one clears it inside the breaking line. Else a managed version to add, in the override set | — | 38e criterion 4 |
| No release clears a copy | The copy is listed as left, with the reason: no release is clear, the only clear release is too new, or the trial failed | Wait for a release, or replace the package | 38e criterion 6 |
| A proposed version would bring an affected package | That version is not proposed. The record of the value lists the trial and what it brought | — | 38e criterion 5 |
| The project did not resolve completely in phase 1 | No plan. The reason says that the inventory is incomplete | Fix what phase 1 names | 38e criterion 8 |
| Maven Central or OSV cannot be read during the trials | The plan is partial. The reason names what could not be read. Nothing that was not checked counts as clear | Run again | 38e criterion 7 |
| Rebuild a saved run without the checkout and without network | The same bytes, plan included | — | 38e criterion 10 |
| Ask `audit query deps`, `dep`, `copy`, `why`, `residual`, `release` | The answers that a Node project gets, with the change of the file where a command would stand | — | 38a criterion 5, 38c criterion 6, 38d criterion 6 |

## Shared design and decisions

The decisions continue the numbers of [phase 1](../37-java/README.md#shared-design-and-decisions). **The owner
confirms them by starting the lane.** A specification says which decision it rests on.

| # | Decision | Why | Rejected |
|---|---|---|---|
| D-11 | A recommendation is found by trial: change the files in memory, resolve again, read off what moved. No code says what a change will do | The cases show five behaviours that a rule would have to get right, and the review of phase 1 found prose rules about Maven wrong more often than measured cases | A range-based search as for Node: Maven has no ranges to choose inside. `osv-scanner fix`: one patch, 286 s, and it writes the file ([step 0](../../../evaluation/audit-java-step-0.md#osv-scanner-fix)) |
| D-12 | Two moves. **Raise:** the nearest value that a file of the project writes on the way to where the version is written: a declared version, a managed version, the version of a parent or of an import, or a property that one of them reads. **Pin:** a value that the project adds to take the version over: a managed version, or a property where the inherited entry reads one | Both follow from one fact, where the version is written. Four sections of a POM can hold a version, and the format is closed | A list of "strategies". Exclusions, removals and replacements as moves: they change what is installed, not which version, and no trial was run for them |
| D-13 | The target of a value is a release that clears, whose eligible predecessor does not. For a value that is the package's own version, the releases that the advisories affect are skipped first. For a value that leads other packages, the release is found by halving the list, one trial for each step | The smallest change that works. Halving needs about nine trials for 250 releases | The newest release: larger change than needed. Every release in turn: hundreds of trials |
| D-14 | A release is **eligible** when it is no pre-release by Maven's order, and Maven orders it equal to its plain number or it carries the qualifier of the installed version; and when it is old enough (D-20) | One rule keeps pre-releases out and keeps `-jre` with `-jre`. The list of qualifiers is Maven's own order, not ours | A list of words such as `alpha` and `beta` in Audit |
| D-15 | Which change a copy gets is decided by the route order that Audit has: `facts.StepRank`. A raise inside the breaking line, a pin inside it, a raise across it, a pin across it, then left with a reason. One change serves every copy it clears | One rule for every ecosystem. The digest picks by the same order, so the evaluator and the digest agree | An order of Maven's own |
| D-16 | The plan is resolved as a whole before it is saved. A copy counts as cleared only when it is clear in that resolution | Two changes that are right alone can undo each other | Reasoning about combinations, as the Node engine must |
| D-17 | A copy is one package in one module. Its location is the module's path and the name: `app:org.yaml:snakeyaml`. The copy outputs are fed from the inventory. No new concept and no new file | Maven installs one version of a package for each module. The existing copy record, with its paths and its member, says everything | A separate "module package" record |
| D-18 | The records stay. A raise is the action `direct-upgrade` of a declared value; a pin is the next step `override` of a copy that no raise clears. One optional field is new, `manifest_change`: the file, the section, the name, from, to. No action value and no status is added | The digest already builds a row from the controller of a recommendation, and the reports read the digest | New action values for parent, import and property: four new words for one thing, "a value was changed" |
| D-19 | A saved run holds what the trials observed: the values of each copy and, for each set of changes, what moved. It holds no registry document and no `pom.xml`. A replay decides again from these observations and resolves nothing | Small, no secret of a `pom.xml` enters the bundle, and the decision is a pure function that tests can feed by hand. It is D-7 of phase 1 continued | Saving every document and the POM files: megabytes, and a POM can hold addresses and credentials |
| D-20 | The publish time of a release is the registry's `Last-Modified` of its POM, kept for every POM that the run read. Audit's floor for the age of a release (`--min-release-age`) applies to Maven targets and to what a trial brings in. Maven has no setting of its own for it | No second service and no extra request: the trial reads that POM anyway. Step 0 found seven seconds between this time and the one of deps.dev | The deps.dev API: a second host for a time that the first one already gives. It stays the plan for archives (phase 7) |
| D-21 | The advisories of a version that is not installed come from OSV, asked by package name with the lookup that candidates use today, saved in the candidate inputs. A package whose advisories could not be read is unknown | Reuse, and replay without network | A second scanner run for each trial |
| D-22 | No command is printed for a Maven row. The row names the change. `command_reason` is `template_not_implemented`, which says that Audit has no command for this package manager | Maven has no command that edits a dependency. The pnpm rows are the model: an edit and no command | A printed `mvn versions:…` command: a plugin that runs in the build, never confirmed by recorded runs |
| D-23 | Only a project whose inventory is complete (`audited`) gets recommendations | A plan on a graph with a hole could move the hole | A partial plan |
| D-24 | Which Java a release needs is not checked in this lane. The project carries one stated limit | A POM does not say it. Phase 7 reads it from the class files | Marking every target as unknown: the same statement 30 times |
| D-25 | A trial budget for each project: 200 trials and 120 seconds, and the bounds of one resolution from phase 1. Over it, the copies that were not tried are left with the reason `trial_limit` | A stop that is seen. The time is that of the projection budget of today; the number of trials is new and is measured in 38e | No bound |
| D-26 | Recommendations come before Gradle and before exact inventories, unlike the order of the phase 1 plan | The owner's priority. Nothing in this phase needs Gradle | — |

### The cases: real Maven decides

Nine small projects with 21 edits, and one plan of three edits together, were written for this plan and run with
real Maven 3.9.12 on 2026-12-25. Maven's
dependency trees before and after each edit are in `<container>/_test-findings/audit-38-cases/`, with a page that
says what is where. They are the expected values of [38b](38b-maven-trials.md). A statement in this plan or in a
specification about what Maven does after an edit is one of these cases, or it is marked as not measured.

### Shared contracts and their first slice

| Contract | First slice | Later slices keep |
|---|---|---|
| The location of a Maven copy, and the graph built from the inventory | 38a | 38e names copies by it. Phase 3 compares by it |
| `Explain` and `Apply` of `audit/internal/parse/maven`: the values of a package, and the changed files | 38b | 38e calls them and adds no Maven rule of its own |
| The Maven policy of versions: order, range match, change size, eligible | 38a (order, match, size), 38c (eligible) | No later slice compares or filters Maven versions another way |
| The registry key `maven/<host>/<name>` in the candidate inputs | 38c | 38e adds `trials` beside it |
| `manifest_change` in the remediation and the dependency schema | 38d | 38e fills it. The Agent reads it in phase 4 |

## Pull requests

One stack in one worktree, the one the owner assigns. 38a, 38b and 38c use nothing of each other. They are stacked
all the same, so that one session can build them without waiting for a merge; a fix in one of them is merged
upward and changes nothing above it. This plan and its specifications are one documentation pull request of their
own.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | State of `stage` after merge |
|---|---|---|---:|---|---|---|
| 38a | `audit-38a-maven-copies` | `stage`, with 37e merged | 28 | 37d, 37e | The goldens of the existing ecosystems keep their bytes. Of the Maven goldens, only those that 38a names change | Maven projects have copies and copy queries. No plan |
| 38b | `audit-38b-maven-trials` | `audit-38a-maven-copies` | 14 | 37b, the cases | Every case and edit equals Maven offline. `Resolve` of 37b keeps its signature and its results | Unchanged for users |
| 38c | `audit-38c-maven-release-facts` | `audit-38b-maven-trials` | 24 | 37d | A saved Maven run with facts replays to the same bytes. Saved runs of other ecosystems keep theirs | `--remediation-facts` saves release facts for Maven. `audit query release` answers |
| 38d | `audit-38d-manifest-change-rows` | `audit-38c-maven-release-facts` | 34 | 38a | A companion written by hand gives the rows of the specification. No file of an existing ecosystem changes | Unchanged for users: nothing writes the field |
| 38e | `audit-38e-maven-plan` | `audit-38d-manifest-change-rows` | 42 | 38a to 38d | The probe's plan replays to the same bytes. Maven's tree of verademo with the plan applied equals Audit's last trial | Maven projects get recommendations and a plan |

The estimates come from the places that [the research](#research-behind-the-plan) found, not from a trial diff.
The warning and the cap are the settings of [PR slices](../../../standards/pr-slices.md). If 38e passes the
warning, move the guides out into a slice above it; do not move replay out.

A lower branch that changes after a higher one exists is merged into the higher one. No branch that was pushed is
rebased or force-pushed ([review before stacking](../../../standards/pr-process.md#review-before-stacking)).

## Verification and review

| Example from the opening | Acceptance point |
|---|---|
| The five rows of "what Maven does" | 38b criterion 1: each is a case, and Audit's trial equals Maven's tree |
| Each row was tried | 38e criteria 2 and 5: no row without a recorded trial; the evaluator runs on a table of trials written by hand |
| The plan as a whole was resolved | 38e criterion 3, `TestPlanIsResolvedAsAWhole`; live, criterion 15: real Maven on the three samples with the plan applied |
| The same table, queries and reports as Node | 38a criterion 5, 38d criteria 1 to 6 |
| Rebuilt runs keep their bytes | 38c criterion 7, 38e criterion 10 |

- **Each draft gets its review passes** before the next branch is built on it, with a fresh reviewer for each pass
  ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)).
- **The stop rule holds for the evaluator.** If a third review of 38e finds one more form in which a plan is
  wrong, the form is not repaired. The approach changes: the plan keeps only changes whose trial alone and whose
  trial in the whole plan agree, and says so.
- **Cost to watch,** recorded in the pull request of 38e for verademo, WebGoat and BenchmarkJava: the number of
  trials, the documents they read, and the time. They are observations. If one project passes the budget of D-25,
  that is a finding for the owner, with the numbers; the shared cache that phase 1 left out (D-6) is then the
  first answer to weigh.
- **Real samples.** 38e runs the three samples live once, applies each plan to a copy, and lets real Maven, in the
  container, resolve the copy. The outputs go to `<container>/_test-findings/audit-38/`
  ([run artifacts](../../../standards/run-artifacts.md)).

## Parity

What Audit does for Node and Python today, from the code on `stage` at `e75bd2830` and the guides, and where Maven
stands. **Phase 1** is lane 37. **Phase 2** is this lane.

| Capability | Node | Python | Maven after phase 1 | Maven after phase 2 | Later, or missing and why |
|---|---|---|---|---|---|
| Findings, severity, paths, scope, fix target, SBOM, replay | Yes | Yes | Yes | Yes | — |
| Copies, `query copy` and `why` | Yes | No: records only | No | Yes: a package in a module | — |
| Release facts, `query release` | Yes | Facts yes, the query no | No | Yes | — |
| Every published advisory checked for a target | Yes | Yes | No | Yes | — |
| Recommendations for each declared value | Yes | For locks with roots | No | Yes, each by trial | — |
| One ordered plan | Yes | Only with a runtime projection | No | Yes, resolved as a whole | — |
| Digest rows, `dependencies.jsonl`, `query deps`, `dep`, `residual` | Yes | No | No | Yes | — |
| Plan in `report.html` and `summary.md` | Yes | Cards only; one sentence in the summary | No | Yes, as Node | — |
| Forced versions | Overrides, resolutions | None | No | Managed versions and properties | — |
| Commands | npm 12, Yarn 1 and 4. pnpm: none | None | None | None: the row names the change | Stays. Maven has no command that edits a dependency |
| Release age floor | Yes, with the manager's own setting | No | No | Yes, the floor | Maven has no setting of its own |
| New dependencies that are too young | Yes | No | No | Yes, from what the trial brings | — |
| Controllers moved together | Yes, by a joint search | Dropped | No | Not needed: the whole plan is resolved | — |
| What else a change moves | Projected tree | Projected for a runtime | No | Observed in the trial | — |
| `audit compare` | By copy | By record | Decides nothing by version | The same | Phase 3 |
| `--member` | Yes | No | No | No | Phase 3 |
| `evidence.json` at copy precision | Yes | By record | By record | By record | Phase 3 |
| The Agent | Signed route | Supervised trials | On hold | On hold | Phase 4: supervised trials. The owner approves the text |
| Runtime lifecycle | Yes | Yes | No | No | Phase 5: Java. The schedule has no Java data today |
| Publishers' own advisories | Yes | Yes | No | No | Phase 5 |
| Support dates | Yes | Yes | No | No | Phase 5: data. The snapshot holds no Maven package |
| Package freshness | Yes | No | No | No | Phase 5: more than Python has |
| Abandoned or moved packages | No | No (PHP: yes) | A limit names relocations | The same | Phase 5: shown as PHP's abandoned packages are |
| Which runtime a release needs | `engines` | `requires-python`, with a projection | No | A stated limit (D-24) | Phase 7: from the class files |
| Database and image declarations, OS findings | Yes | Yes | Yes | Yes | The MongoDB driver table has no Java row: phase 5, data |
| Usage scan, remove unused | Yes | No | No | No | Phase 7: more than Python has |
| Vendored copies, `--inspect-artifacts` | npm | No | No | No | Phase 7: shaded and fat JARs |
| Gradle | — | — | `jvm`, unsupported | The same | Phase 6. Recommendations without trials: no resolver exists outside Gradle |
| The inventory of the owner's build | — | — | No | No | Phase 6 |
| Archives: JAR, WAR, EAR | — | — | No | No | Phase 7 |
| Pins that must move, runtime projection | — | Yes | Not applicable | Not applicable | Python's lock model |
| Lockfile prompt, lock drift | Yes | — | Not applicable | Not applicable | Maven has no lockfile |

After phase 2 Maven has every part of the recommendation path that Node has, and more than Python has. After
phase 5 it has every part that Python has. Phases 6 and 7 add what only Java needs.

## Later phases

Outlines, in the order of their value. Each becomes a specification when the phase before it has merged.

| Phase | Slices | Parity with | The simplest design | Known places and risks |
|---|---|---|---|---|
| 3 · Compare, members, evidence | `audit compare` for two Maven runs; `--member` for a module; copy locations in `evidence.json` | Node, Python (compare) | The unit is the copy of 38a, the version rule is Maven's policy, and "is the new version outside the affected range" is Maven's range matcher. `--member` names a module's path and narrows after the resolution: each module is resolved alone, so a member is its inventory module | `cli/compare.go`, `compare_capture.go`, `internal/compare/decide.go`, `cli/member_selection.go`. Selection reads a graph before the audit today; for Maven the graph exists only after the resolution. The Agent's snapshot copier already takes the inventory (37c) |
| 4 · The Agent | Intake of a Maven run on the supervised route; the Maven card and the other texts | Python, Composer | Maven joins the route that Python and Composer have: committed inputs are bound to the run, the coding agent makes the changes, and `audit compare` is the proof. Audit saves the digest of each `pom.xml` (it does, in the inventory). The action that intake keeps gets `manifest_change` | `agent/internal/intake/source_diagnostic.go`, a new `source_maven.go`, `recommendations.go`. Intake adds `runtime_evidence_missing` when a project has no lifecycle rows, and any limit of the candidates makes its row partial; the limit of D-24 is on every Maven plan. So phase 5's Java lifecycle and a rule for stated limits come first, or with it. The texts under `agent/assets/` need the owner's approval ([AGENTS.md](../../../../AGENTS.md)). Whether the coding agent may run `mvn` in the target is the owner's decision |
| 5 · Maintenance | Java lifecycle; publishers' advisories; support dates; package freshness and relocation; the MongoDB driver row | Node, Python | Each is a shared part with one reader for Maven. Lifecycle: the Java level is the one of D-3, a floor and not the running JDK; one schedule. Publishers: the address from the POM's `scm`. Freshness: the release list and the dates of 38c. Relocation: the limit of phase 1, shown where PHP's abandoned packages are | Adding a runtime to the schedule changes its validation, which also runs on saved bundles. The publisher code asks GitHub for three ecosystems by a closed list. Java's end dates differ by vendor: [the proposal's open question 6](../../../proposals/audit-java.md#open-questions-for-the-owner) |
| 6 · Gradle and exact inventories | `gradle.lockfile` as an inventory; an inventory from the owner's build with `--java-inventory`; the printed commands and the init script | Neither: Java only | Both become the inventory of 37c with the level `locked` or `built`. A Gradle project gets findings, copies where the input has a graph, and for each affected package the lowest eligible clear release and the kind of move, without a trial, as flat Python pins have today. A Maven project with a built inventory keeps its trials; where the build and the resolution disagree about a package, the recommendation for it is held | [The proposal](../../../proposals/audit-java.md#gradle-targets-without-trials). A Gradle inventory does not name its project |
| 7 · Archives, usage, and the Java a release needs | JAR, WAR and EAR by flag; shaded and fat JARs; the usage scan; the class file level of a target | Node (usage, vendored) | As [the proposal](../../../proposals/audit-java.md#every-input-becomes-one-inventory) says: Audit names each JAR itself, by its metadata or its hash | A Maven name does not say which Java packages it holds; the JAR does. deps.dev is asked here, which needs the owner's word |

**Not planned:** a solver of our own, a second scanner, running Maven or Gradle inside Audit, and writing a
`pom.xml`. Audit names the change; the owner or the Agent makes it.

## Research behind the plan

- **Four read-only reviews of the code on `stage` at `e75bd2830`,** on 2026-12-25, each by an agent on Opus: the
  recommendation engine, the outputs and their readers, the Agent, and the maintenance parts. The designer read
  the places that the specifications build on again: `deriveCopies`, `assessProjectCopies`, `facts.Assess`,
  `facts.Graph`, `versionPolicy`, the advisory lookup of candidates, `digest.Build`, the digest's placement and
  its route order `facts.StepRank`, and the schemas.
- **Nine cases with real Maven,** see above.
- **Not determined,** and carried into the specifications as points for the session or as halt conditions:
  - whether `facts.Assess` and the copy queries take a location that holds `:` without a change;
  - whether the digest places a row for a value that is no package with one general change, as 38d assumes;
  - whether the range readers of candidates handle every form of OSV's Maven advisories;
  - the number of trials and documents of a real plan. No plan was computed for this draft;
  - the resolver of phase 1 on the nine cases. It is not built yet. If it differs from Maven on a case before any
    edit, that is a finding against 37b, and 38b stops.

## Scope and next decisions

**Not in this lane:** `audit compare`, `--member`, the Agent, lifecycle, freshness, publishers, support dates,
usage, Gradle, exact inventories, archives, a shared cache for registry documents, exclusions and removals as
moves, and a published sample under `docs/samples/`.

**For the owner:**

1. Confirm D-11 to D-26, or change them in this file before the lane starts. The ones with the most weight:
   D-15 (a raise before a pin, and a pin before a breaking raise), D-19 (what a saved run holds), D-20 (the
   publish time from Maven Central, without deps.dev) and D-26 (recommendations before Gradle).
2. Decide what a managed version is for the Agent: an override, which is the exception there, or an ordinary
   change. This plan records it as the step `override`, because it forces a version that the dependent did not
   ask for. The text of phase 4 can still word it for Maven.
3. Assign the worktree for the lane.
4. After the lane: the decision that phase 1 left open, whether the resolver applies a managed scope and managed
   exclusions. Until then a copy that such an entry concerns keeps the limit on its recommendation (38e).

## Rules for the implementing session

The [rules of phase 1](../37-java/README.md#rules-for-the-implementing-session) hold, with these changes. Every
specification of this bundle links here and does not repeat them.

- **Startup.** After the plan of phase 1, read this plan, then the specification of the slice. Read the merged
  code of phase 1 that the slice builds on before the specification's shapes are taken as given.
- **Run log:** `.zazz/ephemeral/audit-38-run-log.md`.
- **Golden files.** A slice of this lane changes golden files only under `audit/testdata/maven/`, and only those
  that its specification names.
- **Network.** 38b records the registry documents of its cases from Maven Central once. 38c records the answers of
  OSV and Maven Central for its fixture once. 38e's live check reads Maven Central and OSV and runs Maven in the
  container of [step 0](../../../evaluation/audit-java-step-0.md#to-repeat-it), on copies. No paid model call is
  part of this lane. Every test runs without network.
- **Stop and ask the owner** as phase 1 says, and also when a decision D-11 to D-26 turns out wrong, or when a
  place of the shared engine needs a branch for Maven that a specification did not name.

## Prompt for the implementing session

```text
You are the lead of the Audit 38 lane in the zazzles repository: Dependency Audit for Java, phase 2 (Maven
recommendations).

Read AGENTS.md and follow its startup. Read .zazz/specifications/audit/37-java/README.md for the decisions D-1 to
D-10 and the rules of the session. Then read .zazz/specifications/audit/38-java-remediation/README.md in full. It
is the plan: the method, the decisions D-11 to D-26, the five slices 38a to 38e and the pull request table.

Verify the worktree first (pwd, branch, status, worktree list). Check that the slices 37a to 37e are merged into
stage; if one is not, stop and say so. Work only in the assigned worktree. Build the slices in order, 38a first,
each on its own branch as the pull request table names it, each from its own specification in that folder. For
each slice: read the merged code that it builds on, write the first failing test that the specification names,
build the slice, run the gates, open a draft pull request into its base with the pr-builder skill, and take it
through the pr-review-fix-loop skill with a fresh reviewer for every pass. Start the next branch only when the
passes of the one below have ended.

Keep a run log at .zazz/ephemeral/audit-38-run-log.md: for each slice the commits, the gate results, the review
passes and every deviation from the specification with its reason.

The cases of 38b are in <container>/_test-findings/audit-38-cases/. If the folder is missing, 38b says how to
write it again.

Stop and report instead of working around it when a halt condition of a specification is met, a golden file of
an existing ecosystem would change, a slice passes the cap of counted files, a decision of the plan turns out
wrong, or the shared engine would need a branch for Maven that no specification names. Never merge, never
force-push, never run a test with -update unless the specification names the file.

When you stop, for any reason, end with a table: slice, branch, pull request, state of the review passes, what
is left, and the model of every agent you used.
```
