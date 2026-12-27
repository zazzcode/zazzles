# Audit 37 · Dependency Audit for Java · Implementation plan

[Proposal](../../../proposals/audit-java.md) · [Capabilities and places in the code](../../../proposals/audit-java-capabilities.md) ·
[Results of step 0](../../../evaluation/audit-java-step-0.md) · [Research and learnings](../../../learnings/audit-java/README.md)

**Drafted 2026-12-25.** A plan alone gives no permission to build. The owner starts the lane.

## Why we need this

A team with a Java service runs `audit run` and gets one line: `jvm`, unsupported. The same team's Node service gets
every advisory with its severity, the fixed version and a report. Step 0 showed that the missing part can be built
from tools that exist: Google's Maven resolver gave the packages, versions and scopes of real Maven on 500 of 500
packages, and OSV-Scanner found the same advisories on an inventory that Audit writes as on the build's own.

| Today | After this lane | Who benefits |
|---|---|---|
| verademo: `jvm`, `unsupported ecosystem: jvm`, no findings | verademo: `maven`, `resolved`, 78 packages, 33 of them vulnerable, each with paths, scope and a fix target, in `report.html`, `summary.md`, `findings.json` and `sbom.cdx.json` | A team that owns a Maven application |
| An ecosystem that the code does not know is treated as npm or Python in 16 places | Each of those places refuses, or says that it did not evaluate | Every later ecosystem, and reviewers of this one |

## Work bundle

**Outcome:** a Maven project is audited, analysed and reported like a Node project, without copies and
recommendations. This is steps 1 and 2 of [the proposal's order](../../../proposals/audit-java.md#the-order).
Gradle, exact inventories, copies and recommendations are [later phases](#later-phases), outlined here and not yet
specified.

| Review question | Where to look |
|---|---|
| What do we know today? | [Results of step 0](../../../evaluation/audit-java-step-0.md), [what it does not show](../../../evaluation/audit-java-step-0.md#what-this-does-not-show) |
| Where do the responsibilities and data move? | [The design](../../../proposals/audit-java.md#the-design), [shared design](#shared-design-and-decisions) below |
| What will a person see? | [What a reader sees](#what-a-reader-sees) |
| How do we know the whole change works? | [Verification](#verification-and-review) |

## Phase 1 · Maven findings

### Why we need this

Maven is the larger group of the two build tools, two of the three samples use it, and it is the one that Audit can
resolve without the owner's help. Everything later reads what this phase saves.

| Slice and specification | Why we need this | Result after merge | Depends on | Proof |
|---|---|---|---|---|
| [37a · Ecosystem table and honest defaults](37a-ecosystem-table.md) | A new ecosystem gets npm's version rules, npm's advisory names and "covered" in 16 places. Compare read `5.3.9.RELEASE` as unreadable and `2.0-M1` as stable | An ecosystem that a place does not know is refused or reported as not evaluated. No output of an existing ecosystem changes | — | `TestUnknownEcosystemIsRefused`, and every golden file unchanged |
| [37b · Maven resolver](37b-maven-resolver.md) | No code in Audit can say which versions a `pom.xml` installs | A package that resolves a `pom.xml` and its modules to a graph with scope, tested offline against real Maven's trees. No command uses it yet | — | `TestProbeEqualsMaven` |
| [37c · Saved inventory](37c-saved-inventory.md) | A saved run can only name a lockfile of the target. A Maven project has none | `raw/run.json` can declare an inventory that Audit wrote, and both readers load and check it. Nothing writes one yet | 37a, 37b | `TestInventoryReferenceValidation` |
| [37d · Maven findings](37d-maven-findings.md) | The three parts above are not connected to a run | `audit run` audits a Maven project: findings, paths, scope, fix targets, SBOM, replay | 37a, 37b, 37c | `TestMavenRun`, `TestMavenReplayIsByteEqual` |
| [37e · Maven in the reports and guides](37e-maven-presentation.md) | The header has no word for a project without a lockfile, the "not checked" list does not know the Maven limits, and no guide names Maven | Reports say how the packages were found, what was not checked and why a package has no fix target. The guides name Maven and Gradle | 37d, 37f | `TestMavenReportsNameTheSource`, the documentation tests |

**Added after the lane:** [37g · The age of a Java fix target](37g-maven-fix-target-age.md), one pull request of its own on
`stage`. A fix target that is younger than 24 hours is no longer named without a word.

**Specified after the lane, slice 1 of 3 built:** [37h · The support state of a project's Java](37h-java-runtime-support.md): the
Java line and its vendor from the project's files, the upstream state from OpenJDK, a vendor's end date where the vendor is
known, and a link to the source in every row. Three slices, each a pull request of its own.

## What a reader sees

| Task and starting state | What the product shows | Recovery | Acceptance check |
|---|---|---|---|
| Run Audit on a Maven repository | The project as `maven`, tool `osv-scanner`, evidence `resolved`, with the limits that apply: repositories that were not contacted, profiles that were not applied, the Java version that was used | — | 37d, criteria 1 to 4 |
| A dependency is not on Maven Central | The project is `failed` with its records kept. The reason names the packages that were not found | Supply an inventory, when [phase 3](#later-phases) exists | 37d, criterion 6 |
| Maven Central cannot be reached | The project is `failed`: `Maven Central could not be read`. No finding is reported as complete | Run again | 37d, criterion 7 |
| Open the report of a Maven project | Packages, advisories, paths and fix targets as for Node. The header says `resolved by Audit from pom.xml`. Copies and a plan are absent, and the report says that they are not built yet | — | 37e, criteria 1 and 3 |
| The parent `pom.xml` is in a company's repository | The project is `failed`, without libraries. The reason names the parent and says that Audit reads no other repository | Supply an inventory, when [phase 3](#later-phases) exists | 37d, criterion 7 |
| Rebuild a saved run without the checkout | The same bytes | — | 37d, criterion 9 |

## Shared design and decisions

The design is the proposal's. These decisions are fixed for this lane. Each names the proposal's open question that
it answers. **The owner confirms them by starting the lane.** A specification says which decision it rests on.

| # | Decision | Why | Answers |
|---|---|---|---|
| D-1 | Audit resolves a Maven project with its own port of Maven's two steps, collect and settle, in `audit/internal/parse/maven`. It depends on `deps.dev/util/maven`, pinned to the version that OSV-Scanner 2.7.1 uses, for the POM types only. **Changed during the build; the owner confirmed it on 2026-12-26.** This plan first named `deps.dev/util/resolve` and `deps.dev/util/semver` as well. The first review of the resolver found that library's version selection wrong in ordinary arrangements: managed scopes and exclusions, and the nearest of several paths | The resolver gives the graph without a build, and its trees equal real Maven's on about 57,000 test modules from four generators, with no difference that is not named. gRPC and protobuf are not in the build | Question 2 |
| D-2 | `resolved` is the result of a Maven project by default | 500 of 500 in step 0. The limits say what was not applied | Question 3 |
| D-3 | Profiles that a JDK activates use the Java level that the merged `pom.xml` declares in `maven.compiler.release`, else `maven.compiler.target`, else `java.version`. With none, such profiles stay off and a limit names them | The build's own Java version is not in the repository. A wrong guess adds or drops packages without a word | Question 5 |
| D-4 | Scope `test` is development. `compile`, `runtime`, `provided` and `system` are production, and `provided` gets a note | Spring Boot ships `provided` libraries in the WAR | Question 7 |
| D-5 | The registry client reads `https://repo.maven.apache.org/maven2/` only. Repositories that a `pom.xml` names are counted in a limit and never contacted. No credential and no `settings.xml` is read | The file must not choose the hosts | [Gaps and risks](../../../proposals/audit-java.md#gaps-and-risks) |
| D-6 | No shared cache for registry documents in this lane. A run reads each document once and keeps it in memory | The simplest version. Lost: a second run in a fresh folder reads again, 6 to 36 s in step 0. The cache needs a new closed source in three places; it comes when a user needs it | Design principle 3 |
| D-7 | The saved run holds the inventory, not the registry documents. A replay reads the inventory and the scanner's output | A replay needs no second resolution. The documents are needed for trials, which come with recommendations | Design principle 3 |
| D-8 | One project for each `pom.xml` that no other lists under `<modules>`. The root and every listed file are its members. Each is resolved alone. A dependency on another member is found among the members; a parent is found at its `relativePath`. OSV-Scanner gets one inventory for the project | One detector output per project is what the saved run allows | [Names](../../../proposals/audit-java.md#names) |
| D-9 | Only the answer "not found" (HTTP 404) marks a document as not held. A package at a known version that is not held stays in the graph, and the project is `failed` with its libraries kept. What ends a resolution has two classes: the registry could not be read, or the project cannot be resolved as it is. Both fail the project without libraries | A timeout must not look like a private package, and a graph that Maven would not build must not look complete | Results of step 0, the five repairs |
| D-10 | From 37d on, a `pom.xml` directory is `maven`. A directory with only Gradle files stays `jvm` and unsupported until Gradle lands | No half result for Gradle | — |

**Shared contracts and their first slice**

| Contract | First slice | Later slices keep |
|---|---|---|
| The ecosystem table in `audit/internal/model/ecosystems.go` | 37a | 37c adds the `maven` row. No slice adds an ecosystem switch elsewhere |
| The resolver's graph and limits | 37b | 37d maps them to the inventory and adds no field |
| `zazzles.audit.inventory/v1` and the `inventory` reference of a saved project | 37c | 37d writes it. A change of the shape after 37c is a change of that specification first |
| Maven's version scheme | 37b | 37c puts it on the `maven` row. No later slice compares Maven versions another way |

## Pull requests

The five slices are one stack in one worktree, because each needs the one below it. The worktree is the one the
owner assigns. This plan and its specifications are one documentation pull request of their own.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | State of `stage` after merge |
|---|---|---|---:|---|---|---|
| 37a | `audit-37a-ecosystem-table` | `stage` | 42 | none | No file under `audit/testdata/` changes. `go test ./audit/... ./agent/...` passes | Unchanged for users |
| 37b | `audit-37b-maven-resolver` | `audit-37a-ecosystem-table` | 20 | D-1, Maven's results for the cases | The probe and the cases equal Maven's results offline. `CGO_ENABLED=0 go build ./audit/...` passes | Unchanged for users. The binary is larger |
| 37c | `audit-37c-saved-inventory` | `audit-37b-maven-resolver` | 14 | The table of 37a, the version scheme of 37b | Saved bundles of existing ecosystems keep their bytes | Unchanged for users |
| 37d | `audit-37d-maven-findings` | `audit-37c-saved-inventory` | 50 | 37a, 37b, 37c | The probe's saved run validates and replays to the same bytes | Maven projects are audited |
| 37e | `audit-37e-maven-presentation` | `audit-37f-supplied-inventory` | 58 | 37d, 37f | The documentation tests pass | Reports and guides name Maven |

The estimates come from the places that [the research](#research-behind-the-estimates) found, not from a trial
diff. The warning and the cap are the settings of [PR slices](../../../standards/pr-slices.md). If 37d passes the
warning, move the discovery of modules out below it, with the project still `unsupported`. Do not move replay or the
guides of new behavior out.

A lower branch that changes after a higher one exists is merged into the higher one. No branch that was pushed is
rebased or force-pushed ([review before stacking](../../../standards/pr-process.md#review-before-stacking)).

## Verification and review

| Example from the opening | Acceptance point |
|---|---|
| verademo becomes `maven` with 78 packages and 33 vulnerable ones | 37d criterion 15, against the numbers of [detection in step 0](../../../evaluation/audit-java-step-0.md#detection) |
| The resolver equals real Maven | 37b criteria 1, 2 and 6, on the probe and the cases, offline |
| An unknown ecosystem is not npm | 37a criteria 1, 3 and 7 |
| Rebuilt reports keep their bytes | 37c criterion 4 for existing bundles, 37d criterion 9 for Maven |

- **Each draft gets its review passes** before the next branch is built on it, with a fresh reviewer for each pass
  ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)).
- **Cost to watch:** the size of the `audit` binary before and after 37b, and the time and the number of documents
  of a resolution in 37d. Both are recorded in the pull request. They are observations, not limits.
- **Real samples.** 37d runs verademo, WebGoat and BenchmarkJava live once and compares packages, versions and scopes
  with the trees of step 0. The outputs go to `<container>/_test-findings/audit-37/`
  ([run artifacts](../../../standards/run-artifacts.md)).

## Research behind the estimates

Three read-only reviews of the code on 2026-12-25 gave the places that the specifications name. What they could not
determine is carried into the specifications as halt conditions:

- whether each wrong default can be reached today with a real project;
- whether `semver.Maven` orders every version of the samples as Maven does (the order rows of 37b criterion 13
  were checked against the pinned version on 2026-12-25 and hold);
- the exact number of counted files of each slice.

One question of the reviews is settled: Maven applies a managed scope and managed exclusions to a package that
another package brings in (the cases `managed-scope` and `managed-exclusion`). The resolver reports both as a limit
in this lane.

## Later phases

Outlines. Each becomes a specification when the phase before it has merged, because it reads shapes that phase 1
fixes.

| Phase | Slices | Needs | Known places and risks |
|---|---|---|---|
| 2 · Copies and comparison | Copies with `remediation.json`, `evidence.json` and the copy queries; then `audit compare` and `--member` | 37d | The gates in `audit/cli/copy_evidence.go`, `digest_output.go`, `query_copies.go`, `member_selection.go`. Three places would give wrong Maven results if a gate were only opened: the pin rule in `facts/copies.go`, the range check in `evidence/consistency.go`, and the candidate branch in `deriveCopies`. `--member` runs before any graph exists |
| 3 · Gradle and exact inventories | `gradle.lockfile`; then a supplied CycloneDX inventory with `--java-inventory`, the printed commands and the init script | 37d for the lockfile, phase 2 for paths from an inventory | The output folder has no helper file today. A Gradle inventory does not name its project |
| 4 · Recommendations | Steps 5 to 7 of the proposal | Phases 2 and 3 | The engine is npm-shaped. The registry documents are saved from here on |
| 5 · The rest | Steps 8 to 10 of the proposal | Phase 4 | — |

**The Agent.** A repository with a `pom.xml` beside a Node project passes the Agent's inventory today without a
word about the Java project. Naming Java build files there, as Composer and Python files are named, would stop such
repositories. That is the owner's decision and is not in this lane.

## Scope and next decisions

**Not in this lane:** Gradle, archives, copies, candidates and recommendations, `audit compare` for Maven, runtime
lifecycle, a shared cache for registry documents, a published sample under `docs/samples/`, and any change to the
Agent other than the one file that its snapshot copier must know (37c).

**For the owner:**

1. Confirm D-1 to D-4, or change them in this file before the lane starts.
   Maven's results for the cases of 37b were written on 2026-12-25 and are in
   `<container>/_test-findings/audit-37-cases/`.
2. Assign the worktree for the lane.
3. Decide on the Agent's handling of Java build files.
4. After the lane: decide whether the resolver applies a managed scope and managed exclusions, as Maven does,
   or keeps the limit. Maven's results for both are saved with the cases.

## Rules for the implementing session

Every specification of this bundle links here and does not repeat these.

- **Startup.** Read [AGENTS.md](../../../../AGENTS.md), the [design principles](../../../standards/design-principles.md),
  this plan, then the specification of the slice. Load the standards that
  [`index.yaml`](../../../standards/index.yaml) matches for the files of the slice.
- **One slice at a time, in order.** Write the failing test that the specification names first. Build the slice.
  Run the gates. Open a draft pull request with `pr-builder`. Run `pr-review-fix-loop` on it. Only then start the
  next branch on top.
- **Gates for every slice:** `gofmt -l` on the changed Go files prints nothing; `go vet ./...`; `go build ./...`;
  `CGO_ENABLED=0 go build ./audit/...`; `go test ./audit/... ./agent/... -count=1`; `go test -race` on the packages
  the slice changed; `go test ./tools/docguard`; `go run ./tools/mdlint` and `go run ./tools/prsize` against the
  slice's base ([contributing](../../../../docs/contributing.md)).
- **Golden files.** Never run a test with `-update` and never set `ZAZZLES_UPDATE_SBOMS`, unless the specification
  of the slice names the golden file that it adds.
- **Models.** As [models for each role](../../../standards/project-preferences.md#models-for-each-role) says. Every
  agent gets an explicit model, shown at the start of its description.
- **Network.** 37b reads the Go module proxy once and records the registry documents of its cases from Maven
  Central once. If Maven's results for the cases are not there, 37b also pulls the Maven image and lets Maven, in
  the container, download what the cases need. 37d's live check of the three samples reads Maven Central and OSV. No paid model call is part
  of this lane. Every test runs without network.
- **Stop and ask the owner** when a halt condition of a specification is met, when a golden file of an existing
  ecosystem would change, when a slice passes the cap of counted files, or when a decision D-1 to D-10 turns out
  wrong. Write what was found into the run log `.zazz/ephemeral/audit-37-run-log.md` and end the turn.
- **Samples** are read-only. Work on copies made with `git archive`, outside the repository.
- **Never:** merge a pull request, force-push, write into a sample checkout, or run Maven or Gradle outside a
  container.

## Prompt for the implementing session

```text
You are the lead of the Audit 37 lane in the zazzles repository: Dependency Audit for Java, phase 1 (Maven findings).

Read AGENTS.md and follow its startup. Then read .zazz/specifications/audit/37-java/README.md in full. It is the
plan: the decisions D-1 to D-10, the five slices 37a to 37e, the pull request table and the rules for this session.

Verify the worktree first (pwd, branch, status, worktree list). Work only in the assigned worktree. Build the
slices in order, 37a first, each on its own branch as the pull request table names it, each from its own
specification in that folder. For each slice: write the first failing test that the specification names, build
the slice, run the gates of the plan, open a draft pull request into its base with the pr-builder skill, and take
it through the pr-review-fix-loop skill with a fresh reviewer for every pass. Start the next branch only when the
passes of the one below have ended.

Keep a run log at .zazz/ephemeral/audit-37-run-log.md: for each slice the commits, the gate results, the review
passes and every deviation from the specification with its reason.

The fixtures for 37b and 37d come from <container>/_test-findings/audit-java-step-0/ (probe/, out/probe/,
documents/, out/verademo/) and <container>/_test-findings/audit-37-cases/. If the first folder is missing, stop
and say so. If the second is missing, 37b says how to write it.

Stop and report instead of working around it when a halt condition of a specification is met, a golden file of an
existing ecosystem would change, a slice passes the cap of counted files, or a decision of the plan turns out
wrong. Never merge, never force-push, never run a test with -update unless the specification names the file.

When you stop, for any reason, end with a table: slice, branch, pull request, state of the review passes, what
is left, and the model of every agent you used.
```
