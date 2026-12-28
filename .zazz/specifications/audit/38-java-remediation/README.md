# Audit 38 · Dependency Audit for Java · Recommendations and the way to parity · Implementation plan

[Phase 1 plan](../37-java/README.md) · [Proposal](../../../proposals/audit-java.md) ·
[Capabilities](../../../proposals/audit-java-capabilities.md) · [Results of step 0](../../../evaluation/audit-java-step-0.md) ·
[Research and learnings](../../../learnings/audit-java/README.md)

**Later than this page (2026-12-27).** Of the slices below, 38f is merged (#719), and `Explain` and `Apply` of 38b came
with 37b (#706). The rest is not built. A [draft plan of 2026-12-26](planner-implementation-plan.md)
changes the rest, with [drafts of the Agent's Java texts](agent-java-texts-draft.md) and [open questions](open-questions.md).
Its first section says what the owner decided after it, and which parts went to the initiative for every ecosystem,
`audit-remediation-planner` (on a branch of that name, not merged on 2026-12-27). It generates the plan, and the
search for Java is one input of it. Neither plan is approved. **Do not start from the prompt at the end of this page.**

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
| The property `jackson-bom.version`, under a parent that imports a BOM by it | The three Jackson packages move |
| A managed version for a package that the file declares with a version | Nothing moves |
| A managed version in the root of six modules | Three modules move. Two that are listed and do not inherit stay, and so does one that never held the package |
| A managed version in a module, where the root's entry for the package has an exclusion | The version moves, and the excluded package comes back |

| Today, after phase 1 | After this lane | Who benefits |
|---|---|---|
| verademo: 33 vulnerable packages and 162 advisories, with the version that fixes each. No plan | A plan in rows. Each row is one change of one value in one `pom.xml`: the file, the value, from, to, the copies it clears, what is left. Each row was tried: Audit resolved the changed project and looked | The team that has to fix it |
| `digest.md`: `copies not computed (unsupported: ecosystem)` | The same table, queries and report sections that a Node project has | Readers and agents that already read these files |
| Nobody knows whether a proposed version brings a new vulnerable package, or how much else it moves | The plan as a whole was resolved once more, every package that it moves was checked against every published advisory, and each row says how many other packages move with it | Reviewers of the change |

## Work bundle

**Outcome:** `audit run --remediation-facts` on a Maven project writes copies, recommendations and one ordered
plan, in `remediation.json`, `digest.md`, `dependencies.jsonl`, `report.html`, `summary.md` and `audit query`.
A saved run replays to the same bytes without network. This is phase 2 below. Phases 3 to 7 bring the rest of
[parity](#parity), outlined here and not yet specified.

**What this lane does not deliver: a bundle that the remediation Agent accepts.** The owner's goal is that
`audit run` on the Java samples writes reports and bundles for the Agent. After phase 1 the reports and the
bundle exist. The Agent cannot read the bundle: its signed way needs a committed lockfile, and its supervised way
knows Python and Composer only. [What the remediation Agent needs](#what-the-remediation-agent-needs) says what is
certain, what is not, and names the smallest slice, 38f. It needs phase 1 only and comes first.

| Review question | Where to look |
|---|---|
| What do we know today? | [The cases](#the-cases-real-maven-decides), [results of step 0](../../../evaluation/audit-java-step-0.md#trials), [research](#research-behind-the-plan) |
| Which method, and why? | [The method](#the-method) |
| Where do the responsibilities and data move? | [Shared design and decisions](#shared-design-and-decisions) |
| What will a person see? | [What a reader sees](#what-a-reader-sees) |
| What does the Agent get? | [What the remediation Agent needs](#what-the-remediation-agent-needs) |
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
3. **Take the smallest changes that clear the most, in order, and check them together.** The choice is the route
   order that Audit already has for a copy that an upgrade leaves: a move inside the breaking line before one
   across it, a raise before a pin. The plan is built in that order: the raises are chosen and applied, the pins
   are then searched on the project as the raises leave it, and the whole plan is resolved once more.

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
   advisories could not be read is unknown, never clear. A release that is older than the installed one is never
   tried. A plan that does not hold when its changes are resolved together is not written, and the candidates say
   so. A budget that runs out is a stated limit, and the copies it did not reach are named.

## Phase 2 · Maven recommendations

### Why we need this

It is the part of parity with the most value: the report stops at "this is wrong" without it. Everything in
phases 3 to 7 either reads what this phase saves (comparison, the Agent) or is independent of it (maintenance,
Gradle, archives).

| Slice and specification | Why we need this | Result after merge | Depends on | Proof |
|---|---|---|---|---|
| [38a · Copies from the inventory](38a-maven-copies.md) | The plan, the digest and the queries count affected copies. A Maven project has none: `unsupported: ecosystem` | A Maven project has copies: one for each affected package in each module, with its paths. `audit query copy` and `why` answer | 37d, 37e | `TestMavenCopies` |
| [38b · Trials: where a version is written, and the changed project](38b-maven-trials.md) | Nothing in Audit can say which value of a `pom.xml` sets a version, or what the project resolves to after a change | The resolver package answers both, tested against real Maven on 11 cases with 25 entries; three more cases come from the review. No command uses it yet | 37b | `TestEditsEqualMaven` |
| [38c · Facts about Maven releases](38c-maven-release-facts.md) | Audit cannot say which releases of a Maven package exist, which are eligible, when one was published, or which advisories hold for a version that is not installed | A run with `--remediation-facts` saves these facts for every affected package. `audit query release` answers for a Maven package | 37d | `TestMavenReleaseFacts`, `TestMavenAffectedEqualsOSV` |
| [38d · A plan row can be a change of a manifest value](38d-manifest-change-rows.md) | A plan row today moves a package at a location. A property, a parent POM and an import are not packages, and Maven has no command | The records, the digest and the reports can carry and show "in this file, change this value from A to B", what else the change moves, and one package with changes in several files. Nothing writes such a row yet | 38a | `TestManifestChangeRows`, `TestMemberWithSeveralChanges` |
| [38e · The Maven plan](38e-maven-plan.md) | The four parts above are not connected | `audit run --remediation-facts` writes recommendations and one plan for a Maven project, each change tried, the whole plan resolved once. Replay is byte-equal | 38a to 38d | `TestMavenPlan`, `TestPlanIsResolvedAsAWhole`, `TestMavenPlanReplayIsByteEqual` |

One more slice stands beside this stack and needs phase 1 only:
[38f · The Agent's coverage reads a Maven run](38f-agent-reads-maven.md)
([what the Agent needs](#what-the-remediation-agent-needs)). It takes the smallest way in that is honest, and
records that choice as D-29 for the owner to confirm.

## What a reader sees

| Task and starting state | What the product shows | Recovery | Acceptance check |
|---|---|---|---|
| Run Audit with `--remediation-facts` on a Maven repository | `digest.md` with an action table. A row names the file, the value, from and to, and how many copies it clears. No command is printed: Maven has none | — | 38e criteria 1 to 3 |
| A change moves much else, as a raise of a parent does | The row says how many other packages move, and names those that cross a major version or end at a lower one | Choose another row, or the pin that the record lists | 38d criterion 6, 38e criterion 5 |
| A managed version would take the place of an entry that has a scope or exclusions | The row names them and says to repeat them in the new entry | — | 38b criterion 10, 38d criterion 6 |
| A vulnerable package comes from a parent POM | One row. Raise the parent, when a release inside the breaking line clears the copies. Else add the property that the parent reads, which moves the whole family. Else raise the parent across the line | — | 38e criterion 4 |
| A vulnerable package is brought in by another package | A row for the declaration that brings it in, when a release of that one clears it inside the breaking line. Else a managed version to add, in the override set | — | 38e criterion 4 |
| No release clears a copy | The copy is listed as left, with the reason: no release is clear, the only clear release is too new, or the trial failed | Wait for a release, or replace the package | 38e criterion 7 |
| The only higher release is older than the installed one | It is not proposed. The copy is left, with the reason that no release is clear | — | 38c criterion 1, 38e criterion 5 |
| The time or the number of trials runs out | The plan holds the changes that were accepted, resolved as a whole. The copies that are still open are left with `trial_limit`, and the run says why it stopped | The run names the copies that it did not reach | 38e criterion 6 |
| A proposed version would bring an affected package | That version is not proposed. The record of the value lists the trial and what it brought | — | 38e criterion 5 |
| The project did not resolve completely in phase 1, as with one private package | No plan. The reason says that the inventory is incomplete | Fix what phase 1 names. [For the owner](#scope-and-next-decisions): this is common in companies | 38e criterion 9 |
| Maven Central or OSV cannot be read during the trials | The plan is partial. The reason names what could not be read. Nothing that was not checked counts as clear | Run again | 38e criterion 8 |
| Rebuild a saved run without the checkout and without network | The same bytes, plan included | — | 38e criterion 11 |
| Ask `audit query deps`, `dep`, `copy`, `why`, `residual`, `release` | The answers that a Node project gets, with the change of the file where a command would stand | — | 38a criterion 5, 38c criterion 6, 38d criterion 7 |

## What the remediation Agent needs

The owner's goal: `audit run` on the Java samples writes reports and bundles for the remediation Agent. Phase 1
writes the reports and the bundle. This section says what the Agent does with such a bundle today and what the
smallest change is.

**Certain,** read in `agent/internal/intake` on `stage` at `e75bd2830` and on the tree of 37d, and run on
2026-12-26 with binaries of that tree on a bundle of verademo and on a small repository with an npm and a Maven
project ([38f](38f-agent-reads-maven.md), section 4, has every answer):

| Fact | Where |
|---|---|
| The Agent has two ways in. The signed way lists only npm, pnpm and Yarn projects of a revision. A repository with no such project ends with "no supported locked npm, pnpm or Yarn project" | `inventory.go` |
| The signed way needs, for each project, the SHA-256 of a committed lockfile. A Maven project has none | `expectedProjects` in `intake.go` |
| On the signed way, every project of the bundle that the list does not hold is a reason, "unexpected project", and the whole result is then not qualified. A repository with a Node project and a `pom.xml` meets this as soon as the bundle holds the Maven project | `addScope` in `intake.go` |
| The supervised way, `coverage`, binds committed inputs to the saved run for Python and Composer only. A Maven project of the bundle is in no list of its answer. For verademo the answer has no project and no input, the reason "no recognized committed Python or Composer inputs", and no recommendations: the 33 vulnerable packages are not in it | `ReadCoverage` in `source_diagnostic.go`; run |
| The Agent replays the bundle with the Audit that it is built with, by `query validate` and `ingest --raw`. So only an Agent built from a tree that has phase 1 can open a Maven bundle. With such an Agent the replay of verademo's bundle passes | `replay` in `capture.go`; run |
| A run made on a `git archive` copy records no revision, and `coverage` refuses it as a capture of another revision. A run made on a clone records it | `targetRevision` in `audit/cli/revision.go`; run |
| A pass of a Maven project has the scope `all` and the exit code 1 when advisories were found, also in a run with the scope `prod` | Run |
| The hold of a repository with a Node project beside a Maven project is older than phase 1: an earlier build of Audit records the directory as `jvm`, and `inspect` refuses it as unexpected in the same way | Run |
| Recommendations are read for `npm`, `pnpm`, `yarn`, `php` and `python`. Another ecosystem is `unsupported`. Evidence counts for planning only with the status `available`; any reason or limit makes it `partial` | `recommendations.go` |
| A source is bound by comparing the SHA-256 that the run saved with the committed blob | `bindComposerSource` in `source_composer.go` |

**Not certain:**

- what the Agent's texts say about a package manager without a card. A research agent read them; the designer
  did not;
- which of the two ways the owner means by "bundles for the Agent". This plan takes the supervised one (D-29),
  because the signed one cannot pin a project without a committed lockfile;
- whether a commit with fixed values gives the same revision on every computer, which the fixture of 38f
  needs.

**The smallest slice: 38f · The Agent's coverage reads a Maven run.**

| Part | Content |
|---|---|
| What it does | For each Maven project of the saved run, the `pom.xml` of each module is bound to the committed file of the revision: the inventory of phase 1 holds the path and the SHA-256 of each. A committed `pom.xml` that no project of the run names is listed as an input that is held, so none is left out without a word. The project appears in the answer of `coverage` with its pass and its libraries that have advisories. Two messages say the way out: for a run without a revision, and for `inventory` on a repository with Maven only |
| What it does not do | Recommendations. The evidence of a Maven project stays `unsupported`, so planning is held with that reason, until 38e and phase 4. The signed way is not touched, also not for a repository with a Node project beside a Maven project |
| Files, about 9 counted | `agent/internal/intake/source_maven.go` (new) and its test; `source_diagnostic.go`; `capture.go`; `inventory.go`; a test of the command in `agent/cli`; a test in `audit/cli` that makes the fixture; two guides; a fixture, the probe run made on a commit |
| Needs | 37c and 37d, nothing of 38a to 38e. It is a sibling on `stage` |
| Proof | On the fixture, `coverage` lists `maven:.` as expected, with three inputs bound and one pass, and the ten vulnerable packages; with one `pom.xml` changed, that input is held and the pass is not bound; `--require-recommendations` exits 2; the answers for Node, Python and Composer keep their bytes |

**Where it comes in the order.** First. It is the only part of this plan that the owner's goal needs beside
phase 1, and it is independent of the stack. After it:

| The owner has | After |
|---|---|
| Reports and a bundle for each Java sample | Phase 1 (37d, 37e) |
| An Agent that opens the bundle, binds it to the commit and lists the findings | 38f |
| Copies and a plan in the bundle | 38a to 38e |
| An Agent that reads the plan, and a card that tells the coding agent how to work on a Maven project | Phase 3 for the proof by `audit compare`, then phase 4, with the owner's approval of the text |

[The specification of 38f](38f-agent-reads-maven.md) is written. It takes the supervised way and does not wait
for the owner's word, because the owner asked for work on best judgement toward that goal; D-29 records the
choice, and merging the slice confirms it.

## Shared design and decisions

The decisions continue the numbers of [phase 1](../37-java/README.md#shared-design-and-decisions). **The owner
confirms them by starting the lane.** A specification says which decision it rests on.

| # | Decision | Why | Rejected |
|---|---|---|---|
| D-11 | A recommendation is found by trial: change the files in memory, resolve again, read off what moved. No code says what a change will do | The cases show seven behaviours that a rule would have to get right, and the review of phase 1 found prose rules about Maven wrong more often than measured cases | A range-based search as for Node: Maven has no ranges to choose inside. `osv-scanner fix`: one patch, 286 s, and it writes the file ([step 0](../../../evaluation/audit-java-step-0.md#osv-scanner-fix)) |
| D-12 | Two moves. **Raise:** the value of the project at the nearest version that decides: a declared version, a managed version, the version of a parent or of an import, or a property that one of them reads. **Pin:** a value that the project adds to take the version over: the property that the deciding version text reads, or a managed version | Both follow from one fact, where the version is written. Four sections of a POM can hold a version, and the format is closed. The property rule is one rule, measured in three arrangements | A list of "strategies". A property pin only for entries reached through parents: it missed a BOM that a parent imports by a property (review pass 1). Exclusions, removals and replacements as moves: they change what is installed, not which version |
| D-13 | The target of a value is the lowest release that clears. For a value that is the package's own version, the advisories give it and one trial confirms it. For a value that leads other packages, it is found by halving the list, below the newest release that does no harm | The smallest change that works. Halving needs at most 15 trials for 250 releases | The newest release: larger change than needed. Every release in turn: hundreds of trials. Node's rule, the highest release on the same major line: Maven has no range that already admits the line, and a higher target moves more packages with it. The owner can choose it; the search then needs one trial for a line |
| D-14 | A release **may be proposed** when it is no pre-release by Maven's order; Maven orders it equal to its plain number or it carries the qualifier of the installed version; it was published at or after the installed release; and it is old enough (D-20) | One rule keeps pre-releases out and keeps `-jre` with `-jre`. The list of qualifiers is Maven's own order, not ours. The publish time keeps out an old release that Maven orders above the installed one, such as the 2004 snapshot of `dom4j` | A list of words such as `alpha` and `beta` in Audit. Trusting the order of versions alone |
| D-15 | Which change a copy gets is decided by the route order that Audit has, `facts.StepRank`: a raise inside the breaking line, a pin inside it, a raise across it, a pin across it, then left with a reason. One change serves every copy it clears | One rule for every ecosystem. The digest picks by the same order, so the evaluator and the digest agree | An order of Maven's own. Counting a raise as across the line when it moves another package across a major version: it would answer the poor trade that the review names, a large move for few copies, and it is the owner's to choose once the samples show the numbers. Until then D-27 makes the size of a move visible |
| D-16 | The plan is built in order, each step on top of the ones before it, and resolved as a whole. Every trial is the changes accepted so far and one more. The raises come first; the pins are searched on the project that the raises left. A raise across the line is taken only for the copies that no pin inside the line cleared, and the pins are then searched again on the project with that raise. The whole plan is one more look, with every module; a plan that this look does not confirm is not written | A pin can then never hold a version below what a raise gives, and two changes that are right alone cannot undo each other unseen | Choosing every change on the project as it is and repairing the combination afterwards: the first draft. Reasoning about combinations, as the Node engine must |
| D-17 | A copy is one package in one module. Its location is the module's path and the name: `app:org.yaml:snakeyaml`. The copy outputs are fed from the inventory. No new concept and no new file | Maven installs one version of a package for each module. The existing copy record, with its paths and its member, says everything | A separate "module package" record |
| D-18 | The records stay. A raise is the action `direct-upgrade` of a declared value; a pin is the next step `override` of a copy that no raise clears. Two optional fields are new: `manifest_change`, the file, the section, the name, from, to; and `also_moves` (D-27). A record of the digest lists the changes of a row, so one package can have a change in each of several files. No action value and no status is added | The digest already builds a row from the controller of a recommendation, and the reports read the digest | New action values for parent, import and property: four new words for one thing, "a value was changed". One member for each file: the member is the answer to "what happens to this package" |
| D-19 | A saved run holds what the run observed: the values of each copy, what moved for each set of changes, every release list, publish time and advisory answer that was asked for, and why the search stopped. It holds no registry document and no `pom.xml`. A replay decides again from these and resolves nothing | Small, no secret of a `pom.xml` enters the bundle, and the decision is a pure function that tests can feed by hand. It is D-7 of phase 1 continued | Saving every document and the POM files: megabytes, and a POM can hold addresses and credentials. Saving only the facts of affected packages: a replay would not know the releases of a parent |
| D-20 | The publish time of a release is the registry's `Last-Modified` of its POM. Audit's floor for the age of a release (`--min-release-age`) applies to Maven targets and to what a trial brings in. A release that is too new is skipped, not a reason to give up on its value. Maven has no setting of its own for it | No second service: the document is read with one request and kept for the trial. Step 0 found seven seconds between this time and the one of deps.dev | The deps.dev API: a second host for a time that the first one already gives. It stays the plan for archives (phase 7) |
| D-21 | The advisories of a version that is not installed come from OSV, asked by package name with the lookup that candidates use today, saved in the candidate inputs. A package whose advisories could not be read is unknown | Reuse, and replay without network | A second scanner run for each trial |
| D-22 | No command is printed for a Maven row. The row names the change. `command_reason` is `template_not_implemented`, which says that Audit has no command for this package manager | Maven has no command that edits a dependency. The pnpm rows are the model: an edit and no command | A printed `mvn versions:…` command: a plugin that runs in the build, never confirmed by recorded runs |
| D-23 | Only a project whose inventory is complete (`audited`) gets recommendations | A plan on a graph with a hole could move the hole | A partial plan. The review notes that one private package fails a project, which is common in companies; the way out is the inventory of the owner's build (phase 6), and the owner can move that phase forward |
| D-24 | Which Java a release needs is not checked in this lane. A Maven project whose candidates were evaluated carries one stated limit, among the limits of the project | A POM does not say it. Phase 7 reads it from the class files | A value in the closed list of candidate limits: that list is for limits that a run reached, and the Agent reads each entry as a gap of the plan |
| D-25 | Two bounds for the search of a project, and the first that is reached ends it: 150 seconds and 400 trials. The first look at the project and the look at the whole plan are outside them, so the whole is always resolved. When the search is spent, the changes accepted so far are the plan and every copy that is still open is left with `trial_limit`. The candidates' closed list of limits gets `trial_time` and `trial_count` | Measured on verademo: 0.03 s to 0.16 s for a small change, 1.0 s to 2.6 s for a raise of the parent, nothing for a look that was taken before. The time bounds a project with a large parent: 15 trials on one side of the line are about 40 s at the slowest. The count bounds a project with many small values: 400 of them are 40 s | A reserve of time for the whole: a look that always runs needs none. One of the two bounds alone. The first draft's 200 trials in 120 s, which no measurement backed |
| D-26 | Recommendations come before Gradle and before exact inventories, unlike the order of the phase 1 plan | The owner's priority. Nothing in this phase needs Gradle | — |
| D-27 | A row says what else its change moves: how many other packages, and by name those that cross a major version or end at a lower one. The numbers are read off the trial | Step 0's raise of a parent changed 35 of 78 versions. A row that says "clears 2 copies" and hides that is not a fair offer | Hiding it in `remediation.json` only |
| D-28 | A managed version that takes the place of an entry with a scope or exclusions says so, and the row tells the owner to repeat them. It is read off the limit of phase 1 that names such entries. Audit does not write them into its trial | Maven replaces the whole entry: an excluded package comes back and a `test` package becomes `compile` (measured). Audit's resolver applies neither, so no trial could show a difference | Silence. Writing them in the trial: an untested promise. A new field of the resolver that names the scope and each exclusion: the limit exists already |
| D-29 | The Agent reads a Maven run on its supervised way, with Python and Composer. The smallest slice, 38f, binds the committed `pom.xml` files to the run and comes first in the lane | The signed way needs the digest of a committed lockfile, which a Maven project never has. The owner's goal names bundles for the Agent | Waiting for phase 4 with all of it |

### The cases: real Maven decides

Everything below was run with real Maven 3.9.12 on 2026-12-25 and is in
`<container>/_test-findings/audit-38-cases/`, with a page that says what is where.

- **Nine projects with 21 edits and one plan of three edits together,** written for this plan.
- **Two more projects with three edits,** written during the scratch build of 38b: a managed entry on the way to
  a package, and a property that an import inside a public parent reads.
- **The reviewer's six projects of pass 1,** and two variants: two properties under a public parent, a property
  that the project defines itself, and a managed version that replaces an entry with a scope and an exclusion.
- **What a trial costs,** measured with the scratch resolver on verademo: the numbers of D-25.

Maven's trees are the expected values of [38b](38b-maven-trials.md). A statement in this plan or in a
specification about what Maven does after an edit is one of these cases, or it is marked as not measured.

### Shared contracts and their first slice

| Contract | First slice | Later slices keep |
|---|---|---|
| The location of a Maven copy, and the graph built from the inventory | 38a | 38e names copies by it. Phase 3 compares by it |
| `Explain` and `Apply` of `audit/internal/parse/maven`: the values of a package with `Current`, and the changed files | 38b | 38e calls them and adds no Maven rule of its own |
| The Maven policy of versions: order, range match, change size, may be proposed | 38a (order, match, size), 38c (may be proposed) | No later slice compares or filters Maven versions another way |
| The registry key `maven/<host>/<name>` in the candidate inputs, for the affected packages | 38c | 38e adds `trials` beside it: the record of each search, with every answer it asked for |
| `manifest_change` and `also_moves` in the remediation schema, `manifest_changes` in the dependency schema | 38d | 38e fills them. The Agent reads them in phase 4 |

## Pull requests

One stack in one worktree, the one the owner assigns. 38a, 38b and 38c use nothing of each other. They are stacked
all the same, so that one session can build them without waiting for a merge; a fix in one of them is merged
upward and changes nothing above it. 38f is a sibling: it targets `stage` and needs phase 1 only. This plan and
its specifications are one documentation pull request of their own.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | State of `stage` after merge |
|---|---|---|---:|---|---|---|
| 38a | `audit-38a-maven-copies` | `stage`, with 37e merged | 28 | 37d, 37e | The goldens of the existing ecosystems keep their bytes. Of the Maven goldens, only those that 38a names change | Maven projects have copies and copy queries. No plan |
| 38f | `audit-38f-agent-reads-maven` | `stage`, with 37d merged | 9 | 37c, 37d | The Agent's coverage of the saved probe run binds its three `pom.xml` files. The Agent's results for Node, Python and Composer keep their bytes | The Agent's `coverage` lists a Maven project with its findings. No recommendations for it yet |
| 38b | `audit-38b-maven-trials` | `audit-38a-maven-copies` | 14 | 37b, the cases | Every case and edit equals Maven offline. `Resolve` of 37b keeps its signature and its results | Unchanged for users |
| 38c | `audit-38c-maven-release-facts` | `audit-38b-maven-trials` | 24 | 37d | A saved Maven run with facts replays to the same bytes. Saved runs of other ecosystems keep theirs | `--remediation-facts` saves release facts for Maven. `audit query release` answers |
| 38d | `audit-38d-manifest-change-rows` | `audit-38c-maven-release-facts` | 36 | 38a | A companion written by hand gives the rows of the specification. No file of an existing ecosystem changes | Unchanged for users: nothing writes the fields |
| 38e | `audit-38e-maven-plan` | `audit-38d-manifest-change-rows` | 44 | 38a to 38d | The probe's plan replays to the same bytes. Maven's tree of each sample with the plan applied equals Audit's last trial | Maven projects get recommendations and a plan |

The estimates come from the places that [the research](#research-behind-the-plan) found, not from a trial diff.
The warning and the cap are the settings of [PR slices](../../../standards/pr-slices.md). If 38e passes the
warning, move the guides out into a slice above it; do not move replay out.

**Code that exists outside the repository.** 38b, the registry part of 38c and a start of the search of 38e were
built in a scratch module while this plan was reviewed. A session that takes that code over still follows the
specification of its slice: the first failing test, the gates, the draft and the review passes.

A lower branch that changes after a higher one exists is merged into the higher one. No branch that was pushed is
rebased or force-pushed ([review before stacking](../../../standards/pr-process.md#review-before-stacking)).

## Verification and review

| Example from the opening | Acceptance point |
|---|---|
| The seven rows of "what Maven does" | 38b criteria 1 and 10: each is a case, and Audit's trial equals Maven's tree; the last row is the one stated case |
| Each row was tried | 38e criteria 2 and 5: no row without a saved trial; the evaluator runs on a table of trials written by hand |
| The plan as a whole was resolved | 38e criterion 3, `TestPlanIsResolvedAsAWhole`; live, criterion 17: real Maven on the three samples with the plan applied |
| Each row says how much else moves | 38d criterion 6, 38e criterion 5 |
| The same table, queries and reports as Node | 38a criterion 5, 38d criteria 1 to 7 |
| Rebuilt runs keep their bytes | 38c criteria 7 and 8, 38e criteria 11 and 12 |

- **Each draft gets its review passes** before the next branch is built on it, with a fresh reviewer for each pass
  ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)).
- **The stop rule holds for the evaluator.** If a third review of 38e finds one more form in which a plan is
  wrong, the form is not repaired. The approach changes: the plan keeps only changes whose trial alone and whose
  trial in the whole plan agree, and says so.
- **Cost to watch,** recorded in the pull request of 38e for verademo, WebGoat and BenchmarkJava: the number of
  trials, the documents they read, the time of the trials and the time of the lookups at OSV, which was not
  measured for this plan. They are observations. If one project spends the search time of D-25, that is a
  finding for the owner, with the numbers; the shared cache that phase 1 left out (D-6) is then the first answer
  to weigh.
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
| The Agent | Signed way | Supervised way | Cannot read the bundle | With 38f: `coverage` binds and lists the project. No recommendations for it | Phase 4: the plan, the Maven card and the proof by `audit compare`. The owner approves the text |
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
| 4 · The Agent, the rest | The Agent reads the Maven plan; the Maven card and the other texts | Python, Composer | After 38f the Agent binds a Maven run. Here it reads the plan: `maven` joins the list of ecosystems whose recommendations it reads, the action that it keeps gets `manifest_change` and `also_moves`, and a project without runtime rows gets a rule. The proof of a trial is `audit compare`, so phase 3 comes before | `agent/internal/intake/recommendations.go`. Evidence is ready for planning only with the status `available`: a project with no runtime baseline and no lifecycle rows gets `runtime_evidence_missing`, and any limit of the candidates makes it `partial`. So phase 5's Java lifecycle, or a rule for an ecosystem without runtime rows, comes first or with it. The texts under `agent/assets/` need the owner's approval ([AGENTS.md](../../../../AGENTS.md)). Whether the coding agent may run `mvn` in the target is the owner's decision |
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
- **Cases with real Maven,** see above.
- **Review pass 1** of these pages, by an independent reviewer on Opus, with its own Maven projects; and a
  scratch build of 38b that equals Maven on every edit of the cases. The designer ran the reviewer's projects
  again, read the Agent's intake again for the section above, and measured the cost of a trial.
- **Not determined,** and carried into the specifications as points for the session or as halt conditions:
  - whether `facts.Assess` and the copy queries take a location that holds `:` without a change;
  - whether the digest places a row for a value that is no package with one general change, as 38d assumes;
  - whether the range readers of candidates handle every form of OSV's Maven advisories;
  - the time that OSV takes for the packages of a trial, and so the whole time of a real plan. No plan was
    computed for this plan;
  - the two forms of the property rule that no case shows (38b, criterion 11);
  - the points about the Agent that the section above lists as not certain.

## Scope and next decisions

**Not in this lane:** `audit compare`, `--member`, the Agent's reading of the plan and its texts, lifecycle,
freshness, publishers, support dates, usage, Gradle, exact inventories, archives, a shared cache for registry
documents, exclusions and removals as moves, and a published sample under `docs/samples/`.

**For the owner:**

1. Confirm D-11 to D-29, or change them in this file before the lane starts. The ones with the most weight:
   - **D-29:** the Agent reads a Maven run on its supervised way, and 38f comes first. The slice is specified
     and can be built without waiting; merging it confirms the choice. This lane alone does not give a bundle
     that the Agent's signed workflow accepts, and no slice of this plan does. After 38f the Agent lists a Maven
     project's findings and holds planning, with the reason.
   - **D-15:** a raise before a pin, and a pin before a raise across the breaking line. The review's indicative
     check: raising verademo's parent to 2.7.18 cleared 2 of 20 affected packages. Such a raise is inside the
     line by its number and can be chosen; D-27 makes its size visible in the row. The alternative is in the
     table.
   - **D-13:** the lowest release that clears, where Node takes the highest of the same major line.
   - **D-23:** no plan for a project with one private package. Phase 6, the inventory of the owner's build, is
     the way out and can come earlier.
   - **D-19, D-20, D-25:** what a saved run holds, the publish time from Maven Central without deps.dev, and the
     two bounds of a search.
2. Decide what a managed version is for the Agent: an override, which is the exception there, or an ordinary
   change. This plan records it as the step `override`, because it forces a version that the dependent did not
   ask for. The text of phase 4 can still word it for Maven.
3. Assign the worktree for the lane.
4. After the lane: the decision that phase 1 left open, whether the resolver applies a managed scope and managed
   exclusions. D-28 is the statement that stands in for it until then.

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
- **Stop and ask the owner** as phase 1 says, and also when a decision D-11 to D-29 turns out wrong, or when a
  place of the shared engine needs a branch for Maven that a specification did not name.
- **38f** can be built as soon as 37d has merged. It rests on D-29, which the owner confirms by merging it.
  Its fixture is the one golden outside `audit/testdata/maven/` that this lane adds.

## Prompt for the implementing session

**Out of date. Do not run it:** 38f is merged, and the order of the slices is changed (the note at the top of this page).

```text
You are the lead of the Audit 38 lane in the zazzles repository: Dependency Audit for Java, phase 2 (Maven
recommendations).

Read AGENTS.md and follow its startup. Read .zazz/specifications/audit/37-java/README.md for the decisions D-1 to
D-10 and the rules of the session. Then read .zazz/specifications/audit/38-java-remediation/README.md in full. It
is the plan: the method, the decisions D-11 to D-29, the slices 38a to 38f and the pull request table. Build
38f first, on its own branch from stage: it needs phase 1 only. Then the stack 38a to 38e.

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
write it again. Code for 38b, for the registry part of 38c and for the search of 38e may exist in a scratch
module outside the repository; if you are given it, take it over through the same steps.

Stop and report instead of working around it when a halt condition of a specification is met, a golden file of
an existing ecosystem would change, a slice passes the cap of counted files, a decision of the plan turns out
wrong, or the shared engine would need a branch for Maven that no specification names. Never merge, never
force-push, never run a test with -update unless the specification names the file.

When you stop, for any reason, end with a table: slice, branch, pull request, state of the review passes, what
is left, and the model of every agent you used.
```

## Change log

**Review pass 1, 2026-12-25.** Two boulders, seven rocks and three pebbles; each is settled in the change log of
the specification that it concerns ([38b](38b-maven-trials.md#10-implementation-and-review-change-log),
[38c](38c-maven-release-facts.md#10-implementation-and-review-change-log),
[38d](38d-manifest-change-rows.md#10-implementation-and-review-change-log),
[38e](38e-maven-plan.md#10-implementation-and-review-change-log)). In this plan:

| Point of the review | Outcome |
|---|---|
| Make the plan sequential | Taken. D-16 and [the method](#the-method) say it; 38e's rule 4 is rebuilt around it |
| This lane alone does not deliver a bundle that the Agent accepts | Said in the work bundle. [What the remediation Agent needs](#what-the-remediation-agent-needs) is new, with the slice 38f and D-29 |
| D-15 can be a poor trade: a large move for few copies | Not changed, and made visible: D-27, `also_moves`. The alternative is recorded in D-15 for the owner |
| One private package fails the project, so it gets no plan | Not changed: D-23. Recorded for the owner with the way out |
| Findings 1 to 12 | D-12, D-13, D-14, D-16, D-18, D-19, D-20, D-24 and D-25 are rewritten; D-27 and D-28 are new |

What the designer decided otherwise than the review or the scratch build suggests is listed in
[38e](38e-maven-plan.md#10-implementation-and-review-change-log).
