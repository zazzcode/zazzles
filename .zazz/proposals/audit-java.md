# Dependency Audit for Java: Maven and Gradle

**Draft for the owner · 2026-12-25 · Dependency Audit.** Nothing here is approved or built. Step 0, the
measurement, is done: [results](../evaluation/audit-java-step-0.md), [research and learnings](../learnings/audit-java/README.md).

[Decision](#decision-requested) · [Measured](#what-was-measured) · [Learnings](#research-and-learnings) · [Tools](#the-tools) · [Design](#the-design) ·
[Recommendations](#upgrade-recommendations) · [Every capability and the Go integration](audit-java-capabilities.md) ·
[Samples](#what-the-three-samples-get) · [Gaps and risks](#gaps-and-risks) ·
[Order](#the-order) · [Open questions](#open-questions-for-the-owner) · [Sources](#sources)

## Decision requested

1. **The goal is everything Audit does for npm, pnpm and Yarn, for Java,** in the same report. Python and PHP have
   less than the Node ecosystems today: no copies, no digest rows, no overrides, no release age. Java aims at the
   fuller set. [Every capability](audit-java-capabilities.md) says where each one comes from.
2. **Tools do two things: resolve and detect.** OSV-Scanner, which Audit already runs, detects. Google's Go libraries
   for Maven, which OSV-Scanner is built on, resolve a `pom.xml` inside Audit. No tool recommends upgrades. That stays
   Audit's own engine, as for every ecosystem.
3. **Audit calls Google's Maven resolver as a library, not through OSV-Scanner's command line.** Measured against
   real Maven on five modules: 500 of 500 packages with the same version and scope, and the graph with them. The
   command line gives no graph and missed packages on a hard project. [Measured](#what-was-measured).
4. **OSV-Scanner always gets an inventory that Audit wrote,** also for a built JAR or WAR. Its own reading of a WAR
   found 21 of the 32 vulnerable packages that are shipped, and gave no sign of the other 11.
5. **Audit does not run Maven or Gradle.** Either one runs code from the repository. For exact versions, Audit prints
   the command and reads the inventory that the owner's build writes. [Who runs the build](#who-runs-the-build).
6. **Gradle gets less than Maven, and the report says so.** No resolver for Gradle exists outside Gradle. A Gradle
   project gets findings, paths and fix targets, and recommendations whose effect Audit cannot try in advance.
7. **Build in [ten steps](#the-order).** Steps 1 to 4 give reports and bundles for all three samples. Steps 5 to 10
   complete the capabilities.

## The problem in one paragraph

npm, Composer and the Python lock tools write a lockfile: the exact versions, in the repository. Maven has none.
Gradle has one, but only when a project turns it on. None of our three samples has a lockfile. The exact versions
exist in three places only: in the build tool while it runs, in the archive it builds, and in a resolver that
repeats what the build tool does. Every Java scanner picks one of these. The design below names which one each
result came from.

## What was measured

Step 0 ran real Maven and real Gradle in containers, on copies of the samples, and compared them with the tools.
The [results page](../evaluation/audit-java-step-0.md) has every table, the versions and the way to repeat it. The
numbers that the design rests on:

| Question | Result |
|---|---|
| Does Google's resolver, called from Go, equal real Maven? | Yes, after five repairs in our own glue code: 500 of 500 packages, versions and scopes, on verademo, WebGoat, BenchmarkJava and a two-module project written to be hard. Called as OSV-Scanner calls it, it differed in four of the five modules |
| Does it give the graph? | Yes. Each edge has the version that was asked for and the Maven scope. In all five modules the edges equal those of the build's own inventory |
| Can a change be tried? | Yes. The same project again, from memory: 0.07 s. One managed version raised: 0.11 s. The parent raised by four minor lines: 2.4 s, 100 new requests, 35 of 78 versions change |
| Does OSV-Scanner's command line equal real Maven? | On the three samples, yes. On the hard project, no: it missed a dependency from a parent's profile and a relocated package, and failed on the module that depends on its sibling module. It gives no path in any format, and marks 11 of WebGoat's 52 test packages |
| Does OSV-Scanner read an inventory that Audit writes? | Yes. On three samples the findings equal those from the build's own inventory |
| Does OSV-Scanner read a built WAR correctly? | No. 30 of verademo's 77 JARs have no Maven metadata. It gives 24 of them a made-up group, and 11 of the 32 shipped vulnerable packages are lost |
| Can such a JAR be named? | Yes. The deps.dev API finds the package by the SHA-1 of the file. Tried on one JAR |
| Does a Maven build write a usable inventory? | Yes, one per module with `makeBom`. The aggregate file is wrong for a single module, and no file carries Maven scope |
| Does a Gradle build write one without a change to the build? | Yes, through an init script. It must name the classpaths: the default adds 40 entries of the build's own tools, 39 of them as if they were shipped |
| Are `provided` libraries shipped? | In verademo's WAR, all 9 |
| Can `osv-scanner fix` supply the upgrade plan? | No. 286 s, 8 failed requests, one patch that clears 45 of 162 advisories, and it rewrote the file |

**The five repairs,** all in our code and none in Google's libraries: scope by Maven's own rule; the profiles of
each parent POM, activated with a Java version; a requirement on a relocated package is replaced by one on its new
coordinates; a profile condition that cannot be read is counted and does not stop the run; a package that Maven
Central does not hold stays in the graph, so that the rest resolves.

**What step 0 does not show.** The samples are alike: public parents, Maven Central only, one Gradle project. No
company repository, no Maven extensions, no build with many modules. No sample is left that the final glue has not
seen, and no project is built on another Java version than it declares. No recommendation was computed. [The full list](../evaluation/audit-java-step-0.md#what-this-does-not-show).

## Research and learnings

The [learnings page](../learnings/audit-java/README.md) has the attempts in order, the tools that were weighed and
the threats to validity. What a specification should carry from it:

1. **Compare with the build's own answer, not with another tool.** The resolver and OSV-Scanner agreed from the
   first run, because they share one library. Both were wrong on the hard project.
2. **Write a small hard project first.** The three samples agreed with every tool. The probe found all three misses.
3. **A long, plausible list proves nothing.** The WAR scan returned 78 rows for 78 expected. Eleven vulnerable
   packages stood under names that do not exist.
4. **The value is in the glue.** Google's libraries are right. How they are called decides the result, and the way
   OSV-Scanner calls them has the three misses.
5. **An inventory from a build needs its question stated.** Per module for Maven, per classpath for Gradle. The
   default file of either answers another question.
6. **`provided` is shipped** when Spring Boot builds the WAR.
7. **A number needs a file behind it.** A review recomputed the first results from the saved outputs and found
   wrong counts and runs that were not saved. The tests of each step keep the inputs and the expected result.

## The tools

All are free and Apache-2.0. Facts are from each project's own pages, read on 2026-12-25 ([sources](#sources)).

| Tool | What it gives for Java | Needs a JVM | Verdict |
|---|---|---|---|
| **OSV-Scanner** (Google) | Matches a list of packages against OSV, which holds the GitHub Advisory Database for Maven | No | **The detector,** on an inventory that Audit writes. Its own resolution and its archive reader are not used |
| **`deps.dev/util` Go libraries** (Google): `maven`, `resolve`, `semver` | The Maven model (parents, properties, imported management), a Maven resolver, and Maven's version order | No | **The resolver and the version rules,** inside Audit |
| **CycloneDX Maven and Gradle plugins** (OWASP) | The exact inventory with its graph, written by the project's own build | Yes, they run in the build | **The exact inventory,** run by the owner |
| **deps.dev API** (Google) | The releases of a package with their dates, and the package that a JAR file is, by its SHA-1 | No | **Release dates and the names of JARs** |
| Trivy (Aqua) | Resolves a `pom.xml` itself, skips `provided` and `test`. JAR and WAR only with `trivy rootfs` | No | Not used. Same advisory data, no graph for recommendations, a second parser. Its releases were compromised in March 2026 |
| Grype and Syft (Anchore) | A `pom.xml` gives direct declarations only by default. Reads archives | No | Not used. A possible second opinion on archives later |
| OWASP Dependency-Check | Matches files to NVD product names | Java 11 | Not used. Wrong and missed matches, no fixed version, and NIST reduced NVD enrichment in April 2026 |
| cdxgen (OWASP) | Runs Maven or Gradle and writes an inventory | Yes, and Node.js | Not used. It runs the project's wrapper by default |
| `osv-scanner fix` | A Maven patch that adds managed versions | No | Not used. [Measured](#what-was-measured) |

Three statements that are easy to find about these tools are wrong: `trivy fs app.war` does not scan the WAR, Trivy
and OSV-Scanner do not read `build.gradle`, and Grype does not resolve a `pom.xml` unless it is configured to.

**Why not two scanners.** For Maven packages Trivy, Grype and OSV-Scanner all read the GitHub Advisory Database. A
second scanner adds a second parser and a second set of disagreements, and no new advisories.

## The design

### Every input becomes one inventory

Audit turns each Java input into one **inventory**: the packages with their versions and, where the input has it,
the graph between them. It is the graph type that every ecosystem fills today (`facts.Graph`). From there on, the
code does not know which input it was.

```text
pom.xml            --(Google's resolver, in Audit)--+
gradle.lockfile    --(Audit reads it)---------------+--> inventory --> OSV-Scanner --> advisories
CycloneDX file     --(Audit reads it)---------------+       |
JAR, WAR, EAR      --(Audit names each JAR)---------+       +--> copies, paths, recommendations, SBOM
```

OSV-Scanner always gets the same thing, a CycloneDX file that Audit wrote, and is always called the same way. Audit
then checks that OSV-Scanner examined every package of the inventory, as it does for Yarn. This file is not the
`sbom.cdx.json` of the run, which holds no graph. It has its own small writer.

**A copy's location** is the module's directory and the coordinate, for example `app:org.yaml:snakeyaml`. Maven and
Gradle install one version of a package per module, so this names a copy exactly.

| Input | Where it comes from | Versions | Graph and paths | Changes can be tried | The report calls it |
|---|---|---|---|---|---|
| **A. `pom.xml`** | The repository | Resolved in Audit from Maven Central. Equal to real Maven on 500 of 500 measured | Yes | Yes | `resolved` |
| **B. `gradle.lockfile`** | The repository, when locking is on | Exact, as Gradle wrote them | No | No | `locked` |
| **C. CycloneDX inventory** | The project's build, run by the owner, handed over with a flag | Exact | Yes | Maven: yes, on the `pom.xml`. Gradle: no | `built` |
| **D. Archive** (JAR, WAR, EAR) | A build output, handed over with a flag | Exact for what ships | The file inside the archive | No | `shipped` |

When a project has more than one input, the more exact one is audited: C, then B, then A. For a Maven project with
input C, Audit still resolves the `pom.xml`, because scope and trials come from it. Where the two disagree about a
package, the report shows the built version and holds the recommendation for that package.

**An archive** is audited only when a flag names it. Two of the three samples keep a wrapper JAR in the repository,
and built archives lie in `build/`, which discovery skips today, and in `target/`, which it will skip. Audit names each JAR in it: by its
`pom.properties`, or else by the SHA-1 of the file at deps.dev. A JAR that neither names is listed as not
identified and is never counted as clean.

A Gradle project with no lockfile and no inventory is `no_lockfile`. The reason names both ways out.

### Three ways to resolve a pom.xml

| Way | Graph | Against real Maven | Fails how | Hosts contacted | Replay without network |
|---|---|---|---|---|---|
| 1. OSV-Scanner's command line resolves | No | Equal on three samples. Three kinds of misses on the hard project | The whole file, visible in stderr only | Maven Central, deps.dev, and every repository the file names | No |
| **2. Google's libraries in Audit** | **Yes** | **500 of 500, with our glue** | **Per package: our client keeps a package it cannot find in the graph and names it** | **Maven Central only** | **Yes: the documents are saved in the run** |
| 3. Only the owner's build | Yes | It is the truth | The build fails | Whatever the build contacts | Yes |

**Recommended: way 2,** with way 3 as the more exact input when the owner supplies it. Way 2 is the only one that
supports recommendations without running a build. It links 11 more Go modules into the build, and about 700 lines of
ours for the registry client and the glue.

### Who runs the build

Audit prints the command that writes the inventory, as it prints the command for a missing npm lockfile today:

```text
mvn org.cyclonedx:cyclonedx-maven-plugin:2.9.3:makeBom -DoutputFormat=json -DoutputName=bom -DincludeTestScope=true
gradle cyclonedxBom --init-script <output>/gradle-cyclonedx.init.gradle
audit run --target . --java-inventory .=target/bom.json
```

The Gradle command ran on VulnerableApp in step 0. `makeBom` ran on the two-module probe; the three Maven samples,
which have one module each, were run with the aggregate goal. `makeBom` writes one file for each module; the aggregate goal is wrong
for a single module. Audit writes the Gradle init script into the output folder, never into the target. The script
applies the plugin without a change to `build.gradle` and names the classpaths: `runtimeClasspath` and
`testRuntimeClasspath`. It needs Gradle 8.4 or later; VulnerableApp uses 8.5.

| Option | What it means | Recommended |
|---|---|---|
| **1. The owner runs it** | Audit prints the command and reads the file it is given | **Yes** |
| 2. Audit runs it after a prompt | As the npm lockfile prompt today: `y` is required, never in CI | Later, as its own decision |
| 3. Audit runs it in a container | Docker becomes a requirement, and the first run downloads several hundred megabytes | No |

**Why not option 2 now.** Maven loads `.mvn/extensions.xml`, `.mvn/jvm.config` and build extensions before any goal.
Gradle runs `settings.gradle`, the build scripts and `buildSrc`. `mvnw` and `gradlew` download and run what a file in
the repository names. No flag turns this off. Audit's rule today is that it runs no script of the project.

### Names

- **Ecosystems:** `maven` and `gradle`, as npm, pnpm and Yarn are three ecosystems for Node. An archive has
  `java-archive`. Today's `jvm` stays readable, so a saved run that names it still replays.
- **Language:** `Java`. A Kotlin or Scala project built by Maven or Gradle is audited the same way.
- **Package name:** `groupId:artifactId`, as OSV writes it. Package URL type `maven`. OSV ecosystem `Maven`.
- **A Maven project** is a `pom.xml` that no other `pom.xml` lists under `<modules>`. Its modules are its members,
  as workspace members are today. Each module is resolved on its own, and all go to OSV-Scanner in one inventory.

### Scope

Audit has two labels, production and development. The rule is the Yarn rule: **a package is development only when
the input proves it.**

| Input | Development when | Measured |
|---|---|---|
| A. `pom.xml` | Maven's scope of the package is `test`. A declaration of the project keeps its scope; any other package gets the widest scope its parents hand down | 500 of 500 scopes equal to real Maven |
| B. `gradle.lockfile` | No configuration that holds the package is a runtime or compile classpath of the main code. The file `buildscript-gradle.lockfile` is development as a whole | `runtimeClasspath` in the lockfile equals Gradle's own, 83 of 83 |
| C. Inventory, Maven | As input A. The file has no Maven scope, so scope comes from Audit's own resolution of the `pom.xml` | Two files, with and without test scope, are no substitute: they gave Maven's test packages in WebGoat, but 1 of 5 in BenchmarkJava |
| C. Inventory, Gradle | The component has the property `cdx:maven:package:test` | The 83 entries without the mark equal Gradle's runtime classpath |
| D. Archive | Never | |

`provided` is production, with a note. The server supplies such a library, so the declared version may not be the one
that runs. But Spring Boot packs `provided` libraries into the WAR: verademo's holds all 9. Calling them development
would hide them from `--scope prod` on no evidence.

## Upgrade recommendations

Audit's engine asks one question for every ecosystem: **which change of a declaration clears this copy, and what
else does it change?** For Node it answers from ranges and the lockfile. Neither exists in Maven. A Maven version is
a wish, the declaration nearest to the project wins, and a table of managed versions overrules both.

### Maven: try the change, then look

For Maven, Audit answers by resolving the changed project again. A trial took 0.1 to 2.4 s in step 0.

| Move | In the `pom.xml` | Audit's name for it today |
|---|---|---|
| Raise the parent or an imported BOM | `<parent><version>`, or the version of an import in `dependencyManagement` | Parent move |
| Raise a declared version | `<version>` of a dependency, or the property it names | Direct upgrade |
| Raise a managed version | A property the parent defines, or an entry in `dependencyManagement` | Override |
| Replace or remove | Another package, or an exclusion | Replacement |

The order of preference is the one Audit has: a move inside the current release line before one across it, a parent
move before an override, a replacement last. For each trial, Audit reads off the new graph which copies are gone,
which are still affected, and which new versions it brings. It checks the new versions against every published
advisory, as the engine does today.

The verademo trial above shows why trying matters. Managing `tomcat-embed-core` alone leaves its three sibling
packages far behind it. The Spring Boot parent defines one property, `tomcat.version`, that moves all four. Audit can
find that in the parent's POM, which it has saved: the managed entries of the four packages name the same property.
This is plain Maven, not a rule about Spring.

### What changes in the shared engine

The reader's view stays: the report, the plan, the digest and the queries show a Java recommendation where they show
a Node one. Underneath, the engine changes in the ways below.

**Maven gets its own evaluator.** Today's evaluator decides by ranges: every step of planning, reconciling and
projecting tests the range of an edge. One switch, `VersionPolicy.NPM`, also turns on at least ten npm behaviours,
among them several versions of one package, `node_modules` scoping, aliases, deprecation, and the young-dependency
check. Splitting that switch does not make a range-based search work for a manager without ranges. So Maven's
evaluator sits behind the same entry point, `EvaluateRecommendations`, and decides by trial. It returns the same
record types.

**The record gets an edit target.** A recommendation today names one controller: a declared dependency that is a
node of the graph. A parent POM, an imported BOM and a property are not nodes. The record gets a new, general field
for what to edit: the file, the element or property, the old and the new value, and the packages it moves. The
digest gets a rule that places such a row. Fields that describe ranges and npm stay empty for Maven and are listed in
the specification: `selectors`, `remaining_selectors`, `resolves_to`, `requires_resolution`, `peers`, `unmet_peers`,
`engines`, `becomes`.

**Release age and the young-dependency check are opened.** Both are admitted for Node projects only, in six places.
The young check is also off for any project with a root override, which would switch it off for most Spring
projects if managed versions counted as overrides. For Maven it is judged on the packages that are new in the trial
graph.

**Which Java a release needs** is not stated in a POM. The engine treats an unknown requirement as "not a
target", and a missing one as "eligible". Neither is right here. Until the archives are read, a Maven recommendation
carries the existing reason `release_requirement_unknown`: recommended, with the Java level to be checked.

**Limits.** A trial of one managed version made 2 new requests. A parent move by four minor lines made 100 and
took 2.4 s. The specification sets a limit on trials and documents per project, as candidate capture has one of
2,000 lookups today.

### Gradle: targets without trials

Gradle takes the highest version that anything asks for, and a build script can change that in code. No resolver
for it exists outside Gradle. So for a Gradle project Audit gives:

- **the target version** of each affected package: published, stable, old enough, and clear of every captured
  advisory;
- **the kind of move** from the graph of input C: raise the declaration for a direct package, add a dependency
  constraint for a transitive one;
- **partial coverage,** with the reason that the tree after the change is not known. The check is the owner's:
  write the inventory again and run `audit compare`.

This is the level that flat Python requirements have today.

### Data for candidates

| Need | Source | Our code |
|---|---|---|
| The releases of a package | `maven-metadata.xml` on Maven Central | The registry client of the resolver |
| What a release depends on | Its POM with parents, through `deps.dev/util/maven` | The same client |
| When a release was published | The deps.dev API: one request returns every release of a package with its date. It agreed with the date of the POM file on Maven Central | A small reader |
| Which releases are stable | Maven's qualifiers: `alpha`, `beta`, `milestone`, `rc`, `snapshot` are not | A rule on top of `deps.dev/util/semver`. A candidate also keeps the installed flavour, such as `-jre` or `-android` |
| The advisories of every release | OSV, by package, as for the other ecosystems | The ecosystem name only |
| A package that moved | The `relocation` element of a POM, for example `mysql:mysql-connector-java` to `com.mysql:mysql-connector-j` | Shown where Composer's abandoned packages are shown |

### Commands

Maven has no command that edits a dependency, apart from a plugin that runs inside Maven. A row therefore names the
edit: the file, the element or property, the old and the new value. It adds the command that shows the result,
`mvn dependency:tree -Dincludes=<package>`. Audit follows its Yarn rule: a command is printed only after recorded
runs of the real tool confirmed it.

## Every capability, and the Go integration

The [companion page](audit-java-capabilities.md) has a row for each of Audit's 32 capabilities. It says whether a
tool, shared Audit code or new Go code of ours supplies it for Maven and for Gradle, how large our part is, and in
which step it comes. It also has the commands, the packages that change, what is saved in a run, and the wrong
defaults to remove first.

- **In total about 8,600 lines of our own Go, without tests.** The recommendations are the largest part, about 3,600
  lines. The recommendation code of the existing ecosystems is more than 10,000 lines, and it is not replaced.
- **What we do not write:** a Maven model, a Maven resolver, a version order, an advisory matcher, an inventory
  writer for builds.
- **Not applicable to Java:** the lockfile generation prompt, the Python projection and pins that must move.

## What the three samples get

The numbers are from step 0, where the throwaway resolver and OSV-Scanner produced them.

| Sample | Build | After step 3 | After step 4, with an inventory from its build | After step 7 |
|---|---|---|---|---|
| verademo | Maven, Spring Boot 2.3.1 parent, WAR | Report and bundle, `resolved`, with paths: 78 packages, 33 vulnerable, 162 advisories | `built`: the same 78 packages | Recommendations with trials |
| WebGoat | Maven, Spring Boot parent, 79 declarations | Report and bundle, `resolved`, with paths: 243 packages, 3 vulnerable, 38 advisories | `built`: the same 243 packages | Recommendations with trials |
| VulnerableApp | Gradle, versions from the Spring Boot plugin, no lockfile | `no_lockfile`, with the reason | `built`, with paths: 110 packages, 15 vulnerable, 43 advisories | Targets and move kinds |

BenchmarkJava, a fourth Maven checkout that the trial code was not written for, gives 132 packages, 15 vulnerable
and 48 advisories.

## Gaps and risks

| Gap or risk | What it means | What we do |
|---|---|---|
| **The resolver was measured on five modules that are alike** | Public parents, Maven Central only, one Java version. A company repository, Maven extensions and large builds are not measured | The comparison of step 0 becomes a test that any new sample can join. Input C stays the more exact one |
| **Profiles** | A profile that a JDK activates is applied with the Java version the project declares, which may not be the one that builds it. Conditions on files, properties and the operating system are not applied | A limit names the profiles of the project that were not applied, and the Java version that was used |
| **The repairs are in our glue** | The five repairs of step 0 are ours to keep right. OSV-Scanner has the same misses on the probe | Each repair gets a test: from the probe, or from a small case of its own. The misses are worth reporting to OSV-Scanner |
| **Relocation lookups double the documents** | The trial program reads the POM of every requirement, also of those that lose: 804 documents and 36 s for WebGoat | The specification looks up only the packages that win, and measures it against the probe |
| **The Java version for profiles** | Not tested with a difference: every sample gave the same result with its declared version | A limit names the version that was used. A sample that is built on another version is needed |
| **Private packages** | Audit reads Maven Central only. A company's own library is kept in the graph, but its own dependencies are not known | The project is `failed` with records kept, and the reason names the packages. Input C is the way out. A flag for a mirror is a later decision; credentials are never read |
| **gRPC in the build** | `deps.dev/util/resolve` imports Google's API client, so the trial binary links 11 more modules than `audit` does today | Accept and pin. The other choice is to copy the resolver's three files, which we would then maintain |
| **The libraries have no release numbers** | They are versioned by date | Pin the versions OSV-Scanner 2.7.1 uses. An update is its own change, with the goldens |
| **Gradle trials** | Audit cannot say what a Gradle change does to the tree | Stated in every Gradle recommendation |
| **The recommendation code is npm-shaped** | Records, placement and gates assume ranges and a lockfile | A separate evaluator, a general edit target, and gates listed per step. This is the largest uncertainty in the estimate |
| **A release that needs a newer Java** | A POM does not say which Java a release needs | Recommended with the reason `release_requirement_unknown` until step 9 reads the class files. Never silently eligible |
| **Trial cost** | Measured: a parent move by four minor lines made 100 new requests in 2.4 s. A plan tries several | A limit on trials and documents, with its reason in the record |
| **A newer resolver changes an old result** | A replay with updated libraries can resolve the saved documents differently | The run records the library versions. A replay with others says so, as an untested tool version does today |
| **Versions that come from one property** | A managed version raised alone can split a family of packages | The trial shows the split. The plan prefers the property that moves the family |
| **Flavours and odd versions** | `33.8.0-jre` and `33.8.0-android`, `2.3.1.RELEASE`, `20190722` | A candidate keeps the installed flavour. Tested on the versions of the samples |
| **The Maven inventory carries no Maven scope** | Measured: `required` or `optional` only | Scope comes from Audit's own resolution of the `pom.xml` |
| **The aggregate inventory of a multi-module build** | Measured: read from one module, a version that this module does not resolve is reachable | Audit asks for one inventory per module, with `makeBom` |
| **The default Gradle inventory** | Measured: it counts the build's own tools as shipped, 39 entries and 6 vulnerable packages in VulnerableApp | The init script names the classpaths. A project whose classpaths have other names, such as an Android build, needs its own names |
| **A Gradle inventory does not name the project** | Its root is `unspecified`, and `build.gradle` is not read | Saved with its SHA-256 only. The report says that the file is the owner's word |
| **The inventory is the owner's word** | Audit cannot prove that a supplied file belongs to this commit | Saved with its SHA-256. For Maven, its root must match the project's coordinates, and every direct declaration must be in it |
| **JARs without Maven metadata** | Measured: 30 of 77 in verademo's WAR, among them the Spring JARs | Audit names them by SHA-1 at deps.dev. Tried on one JAR; a shaded or hand-built JAR has no match and is shown as not identified, never as clean |
| **A JAR with several `pom.properties`** | A shaded JAR can hold the metadata of the packages it swallowed. Which one names the file is not decided | The specification of step 9 decides it: each one is a package inside the JAR, and the JAR itself is named by its hash |
| **A second Google service** | deps.dev gets package names for release dates, and file hashes for archives | Listed in the network guide. Both answers are saved with the run |
| **Advisories that only NVD holds** | OSV for Maven is the GitHub Advisory Database | Stated in the advisory sources guide. Trivy and Grype have the same limit |
| **Network** | Input A reads 229 to 804 small documents from Maven Central in the samples, then sends names and versions to OSV | Listed in the network guide. Step 0 saw no rate limit |
| **OSV-Scanner 2.8.1 is three days old** | Audit tests 2.7.1 | Stay on 2.7.1. The move to 2.8 is its own change |
| **Size** | About 8,600 lines of ours, in ten steps | Each step is one specification and one reviewed pull request, and ends with something a user can run |

## The five questions

1. **Which pattern is this?** An ecosystem with no committed list of resolved versions, and no ranges to choose
   inside. The list comes from a resolver, from the build, or from what was built.
2. **Which rule covers it?** Turn every input into one inventory, say where it came from, let one detector match it,
   and answer "what does this change do" by resolving again. Three cases: a `pom.xml` with a parent, a Gradle project
   with no lockfile, a WAR with nested JARs.
3. **Does it hold for every ecosystem?** The inventory is the graph every ecosystem fills. The evidence level could
   serve unpinned Python requirements later. Resolving again is new, and fits any manager without a lockfile.
4. **What is the simplest version, and what would be lost?** OSV-Scanner's command line on the `pom.xml`. It loses
   paths, every recommendation, every Gradle project, every project with a private dependency, and every module that
   depends on a sibling module.
5. **How does it fail, and does somebody see it?** A package that cannot be resolved fails the project by name. A
   package the detector skipped fails the cross-check. An unidentified JAR is counted. A trial that cannot be run
   leaves the recommendation unknown with its reason.

## The order

Each step is one specification and one draft pull request into `stage`, written and reviewed in separate sessions.

| Step | Content | Done when |
|---|---|---|
| **0. Measure** | Done on 2026-12-25. Real Maven and Gradle in containers on four samples and a hard two-module project, compared with the resolver by package, version and scope | [Results](../evaluation/audit-java-step-0.md): 500 of 500. The owner confirms the design |
| **1. Make room** | The wrong defaults fail instead. The closed lists take a new ecosystem. The inventory reference joins the run schema | No golden file of an existing ecosystem changes |
| **2. Maven findings** | Discovery, the registry client, the glue with its six duties, the inventory, the OSV-Scanner pass, version order, fix targets, advisory detail, SBOM, replay, guides | verademo and WebGoat give a report and `findings.json` that validate. The probe of step 0 is a test, with Maven's trees as the expected result. Tests run without network on saved documents |
| **3. Copies and paths** | The gates for copies, `remediation.json`, `evidence.json`, the copy queries, `--member`, `audit compare` | Both samples show for each affected copy which declaration brings it in |
| **4. Exact inventories** | `gradle.lockfile`, the CycloneDX reader, the printed commands, the init script | VulnerableApp is audited from an inventory |
| **5. Maven candidates and trials** | The candidate source, the managed table, the four moves, the trial evaluator, the limits | For each affected copy of verademo, the record names the moves tried and what each one clears |
| **6. Maven plan and digest** | The edit target, the consolidated plan, digest rows, release age, the young check | verademo's plan clears its copies in trials, and a real build of the edited copy confirms a sample of them |
| **7. Gradle recommendations** | Targets and move kinds | VulnerableApp has a target for each affected package |
| **8. Maintenance and runtime** | Freshness, relocation, support dates, publisher advisories, Java lifecycle, the MongoDB driver table | Each has a row in a sample report |
| **9. Archives and usage** | JAR, WAR and EAR by flag, each JAR named by its metadata or its hash, shaded and fat JARs, which Java a release needs, the usage scan | verademo's WAR gives the 32 vulnerable packages that it ships, where OSV-Scanner's own reading gave 21 |
| **10. The Agent** | Intake of Java projects, and the text of a Maven and a Gradle remediation, which the owner approves | A Java bundle passes the Agent's intake |

Steps 0 to 4 are the MVP: reports and bundles for all three samples. Steps 5 to 7 are the recommendations.

## Open questions for the owner

1. **Is the Node set the right target,** or the smaller set that Python and PHP have today?
2. **May Audit depend on Google's `deps.dev/util` libraries,** with gRPC in the build? The other choice is a copy of
   the resolver's three files.
3. **Is `resolved` acceptable as the default result for a Maven project?** Step 0 found no difference from the build
   on 500 packages, on samples that are alike. The other choice is `no_lockfile` until an inventory is supplied.
4. **May Audit ask deps.dev,** for release dates by package name and for the name of a JAR by its hash?
5. **Which Java version activates profiles when the project declares none?** A choice: none, with a limit that
   names the profiles.
6. **Which Java schedule does the lifecycle use?** The distributions end support on different dates. A choice: the
   distribution an image names, and Eclipse Temurin where nothing names one.
7. **`provided` as production with a note,** or a third scope label across the report?

## Sources

Read on 2026-12-25. What was measured is on the [results page](../evaluation/audit-java-step-0.md), not on these
pages. The [learnings page](../learnings/audit-java/README.md) says what each tool was found to do.

- OSV-Scanner: [supported files](https://google.github.io/osv-scanner/supported-languages-and-lockfiles/),
  [plugin selection](https://google.github.io/osv-scanner/experimental/manual-plugin-selection/),
  [guided remediation](https://google.github.io/osv-scanner/experimental/guided-remediation/),
  [releases](https://github.com/google/osv-scanner/releases),
  [request for dependency paths](https://github.com/google/osv-scanner/issues/1208),
  [profiles and resolution](https://github.com/google/osv-scalibr/issues/2553)
- Google's libraries: [`deps.dev/util/maven`](https://pkg.go.dev/deps.dev/util/maven),
  [`deps.dev/util/resolve`](https://pkg.go.dev/deps.dev/util/resolve),
  [`deps.dev/util/semver`](https://pkg.go.dev/deps.dev/util/semver), [deps.dev API](https://docs.deps.dev/api/v3/).
  `GetDependencies` of that API stops on 2027-05-20; nothing here uses it
- CycloneDX: [Maven plugin](https://github.com/CycloneDX/cyclonedx-maven-plugin),
  [Gradle plugin](https://github.com/CycloneDX/cyclonedx-gradle-plugin), [cdxgen](https://github.com/CycloneDX/cdxgen)
- Maven: [security model](https://maven.apache.org/security.html),
  [core extensions](https://maven.apache.org/guides/mini/guide-using-extensions.html),
  [`dependency:tree`](https://maven.apache.org/plugins/maven-dependency-plugin/tree-mojo.html)
- Gradle: [dependency locking](https://docs.gradle.org/current/userguide/dependency_locking.html),
  [running untrusted builds](https://docs.gradle.org/current/userguide/best_practices_security.html)
- Trivy: [Java coverage](https://trivy.dev/docs/dev/guide/coverage/language/java/),
  [March 2026 advisory](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23)
- Grype and Syft: [Java capabilities](https://oss.anchore.com/docs/capabilities/java/)
- OWASP Dependency-Check: [how it identifies a file](https://dependency-check.github.io/DependencyCheck/general/internals.html)
- NIST: [NVD operations, April 2026](https://www.nist.gov/news-events/news/2026/04/nist-updates-nvd-operations-address-record-cve-growth)
- Lifecycle data: [endoflife.date](https://endoflife.date/)
