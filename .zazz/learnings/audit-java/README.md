# Dependency Audit for Java: research and learnings

[Learnings](../README.md) · [Proposal](../../proposals/audit-java.md) · [Measurements](../../evaluation/audit-java-step-0.md)

This page records the research and measurements of 2026-12-25, before implementation.
For the later review of runtime declarations, shared limits and mixed evidence, see
[Java runtime support and shared decisions](shared-decisions.md).

## Verdict

A Java project has no committed list of resolved versions, so every tool has to get that list from somewhere, and the
tools differ mostly in where. The one finding that decides the design: **Google's Maven resolver, called as a Go
library with a small registry client of ours, gave the packages, versions, scopes and edges of real Maven on 500
of 500 packages,** once five things in our own glue were right. It gives the graph, which no scanner's output does. Three other findings change what we may trust:

- OSV-Scanner's own resolution of a `pom.xml` misses a dependency from a parent's profile, misses a relocated
  package, and fails on a module that depends on a sibling module.
- OSV-Scanner's reading of a built WAR found 21 of the 32 vulnerable packages that are shipped. It gives a made-up
  group to most JARs that have no Maven metadata, and reports nothing about it.
- The inventory that a Gradle build writes by default counts the build's own tools as shipped packages.

| Design | Accepted | Why |
|---|---|---|
| OSV-Scanner as the detector, on an inventory that Audit writes | Yes | The same findings as on the build's own inventory and on the `pom.xml`, on three samples |
| Google's `deps.dev/util` libraries as the Maven resolver inside Audit | Yes | 500 of 500 against real Maven, with the graph, in 6 to 36 s, and a changed project resolves again in 0.1 to 2.4 s |
| OSV-Scanner's command line to resolve the `pom.xml` | No | No graph. Three kinds of misses. A failed resolution has the exit code of a good one |
| OSV-Scanner's archive reader for a JAR or WAR | No | 11 of 32 shipped vulnerable packages lost without a word |
| Audit identifies each JAR itself: its Maven metadata, or else its SHA-1 at deps.dev | Yes, on paper | The lookup by hash named the Spring Core JAR exactly. Tried on one JAR |
| The owner's build writes a CycloneDX inventory, one per module | Yes | Exact, with the graph. The aggregate file of a build is wrong for a single module |
| A Gradle inventory with the classpaths named in the init script | Yes | Equal to Gradle's own runtime and test classpaths. The default is not |
| Audit runs Maven or Gradle | No | Both run code of the repository before any goal. No flag prevents it |
| Trivy, Grype, OWASP Dependency-Check, cdxgen as a second or other detector | No | The same advisory data, or matching by product name, or a build that is run anyway |
| `osv-scanner fix` for recommendations | No | 286 s, 8 failed requests, one patch that clears 45 of 162 advisories, and it rewrites the file |
| Maven recommendations by resolving the changed project again | Yes, on paper | Measured: what a trial costs. Not measured: a recommendation |

## The setting

A lockfile says what is installed. Maven has none; a `pom.xml` says what the project wishes:

```xml
<parent>
  <groupId>org.springframework.boot</groupId>
  <artifactId>spring-boot-starter-parent</artifactId>
  <version>2.3.1.RELEASE</version>
</parent>
<dependencies>
  <dependency>
    <groupId>org.springframework.boot</groupId>
    <artifactId>spring-boot-starter-web</artifactId>
  </dependency>
</dependencies>
```

The dependency has no version: the parent manages it. Lines like these install 78 packages in verademo. Which ones is decided by the parent, by the parents of the parent, by
the tables of managed versions they import, and by Maven's rule that the declaration nearest to the project wins. A
Gradle build decides it in code. So an audit of Java needs a resolver, or the build, or what the build produced.

Audit's own rules narrow the choice. It runs no script of the project. It reads its input itself and checks that
the detector examined all of it. It says what it did not read.

## What was tried, in order

### 1. Let the scanner resolve

**Hypothesis.** OSV-Scanner, which Audit already runs, resolves a `pom.xml` itself. That would need no new code.

**Result.** It resolves verademo to 78 packages and WebGoat to 243 without a JDK. But the output has no paths, in
any format, and marks the test scope of 11 of WebGoat's 52 test packages. A `pom.xml` that names a repository makes
it ask that host for every package, before Maven Central. One dependency that Maven Central does not hold fails the
whole file, and the output then looks like a small, clean project.

**Counterexample from the probe.** A two-module build written to be hard gave three misses: a dependency that the
parent's profile adds, a relocated package with its own dependency, and the whole module that depends on its
sibling module.

### 2. Call the resolver ourselves

**Hypothesis.** OSV-Scanner's resolver is Google's `deps.dev/util` libraries. Called from Go, they return the graph,
and a client of our own decides which hosts are read.

**Result.** The first run equalled OSV-Scanner exactly on verademo and WebGoat, with the graph. Against real Maven
it then showed two of the three misses of attempt 1 on the probe, because our client already knew the sibling
module, and a wrong scope for 9 packages of two samples. Five
repairs in our own code, none in the library, brought it to 500 of 500:

1. Scope by Maven's rule: a declaration of the project keeps its scope; any other package gets the widest scope its
   parents hand down.
2. The profiles of each parent POM are activated before the child inherits, with a Java version.
3. A requirement on a relocated package is replaced by one on its new coordinates. Keeping the old package as a
   node left one package that Maven does not install.
4. A profile condition that the library cannot read leaves that profile off and is counted.
5. A package that Maven Central does not hold stays in the graph, without dependencies, so that the rest resolves.
   Only the answer "not found" counts; a timeout stays an error.

**What it costs.** Eleven more Go modules in the build, gRPC among them, because the resolver's package also holds a
client for Google's API. 229 to 804 small documents for one project, 2 to 7 MB, which a run can save. Half of them
are lookups for relocation, also of requirements that lose; looking up only the winners was not tried.

### 3. Ask the build

**Hypothesis.** The CycloneDX plugins write the exact inventory, in one format for Maven and Gradle.

**Result.** They do, and both files hold the graph. Four details matter:

- The Maven file has no Maven scope, and `provided` cannot be told from `compile`. The difference between a file
  with test scope and one without gave the test packages in WebGoat, 52 of 52, but 1 of 5 in BenchmarkJava. A
  package that is declared `test` and also reached by a `compile` path stays in the file without test scope.
- The aggregate file of a multi-module build holds the packages of all modules under shared nodes. Read from one
  module, a version that this module does not resolve is reachable. `makeBom` writes one right file per module.
- The Gradle file holds every configuration unless told otherwise. In VulnerableApp that adds 40 entries, such as
  those of Checkstyle and JaCoCo, 39 of them marked as not test, with 6 vulnerable packages that are not shipped.
- A Gradle init script applies the plugin, names the classpaths and needs no change to the build. A second init
  script writes a lockfile, into the checkout.

**Why Audit does not run it.** Maven loads `.mvn/extensions.xml`, `.mvn/jvm.config` and build extensions before any
goal. Gradle runs the settings, the build scripts and `buildSrc`. The wrappers download and run what a file in the
repository names. We ran the builds in containers without credentials, on copies.

### 4. Read what was built

**Hypothesis.** A WAR holds what ships, and OSV-Scanner reads nested JARs.

**Result.** verademo's WAR holds 77 JARs. Spring Boot packs the 9 `provided` ones too, so a `provided` library is
shipped. 30 of the 77 have no `pom.properties`, among them the Spring JARs. OSV-Scanner names such a JAR from its
manifest and file name. For 24 of the 30 the name is wrong, for example `spring-core:spring-core`, and no advisory
matches. Of the 32 vulnerable packages in the WAR it found 21 and gave no sign of the other 11.

**What works instead.** The deps.dev API returns the package for the SHA-1 of a JAR file. So an archive can be
turned into an inventory by Audit, and then goes to OSV-Scanner like every other input.

### 5. Try a change

**Hypothesis.** A recommendation for Maven can be found by changing the project and resolving again.

**Result.** From memory, a second resolution takes 0.07 s. One managed version raised: 0.11 s and two new requests.
The parent raised by four minor lines: 2.4 s, 100 new requests, and 35 of 78 versions change. The first trial also
showed a hazard: `tomcat-embed-core` moved alone and left its three sibling packages behind. The parent sets all
four through one property.

## The other tools

Read from each project's own pages on 2026-12-25. Trivy, Grype and Syft, OWASP Dependency-Check, cdxgen and
`maven-lockfile` were read about, not run.

| Tool | What we learned | Why it is not used |
|---|---|---|
| Trivy | Resolves a `pom.xml` itself and skips `provided` and `test`. Reads a JAR or WAR only with `trivy rootfs`, not `trivy fs`. Identifies a JAR by its metadata, then by SHA-1 in its own database. In March 2026 its releases and its GitHub Action tags were replaced by malicious ones | The same advisory data as OSV-Scanner, no graph for recommendations, a second parser |
| Grype and Syft | A `pom.xml` gives direct declarations unless transitive resolution is turned on. The lookup by SHA-1 is off by default | A second opinion on archives at most |
| OWASP Dependency-Check | Matches files to NVD product names by evidence from manifests and package names. Needs Java 11 and, in practice, an NVD key. Gives no fixed version | Wrong and missed matches by design. NIST reduced the enrichment of NVD records in April 2026 |
| `osv-scanner fix` | Run once on verademo, see the [results](../../evaluation/audit-java-step-0.md#osv-scanner-fix). It adds managed versions to the `pom.xml` and has no mode that only reports | One patch for 45 of 162 advisories in 286 s, with 8 failed requests. It writes the file |
| cdxgen | Runs Maven or Gradle, by the project's wrapper unless told otherwise | It does not remove the risk of running a build |
| `mvn dependency:tree -DoutputType=json` | Exact, with scope and graph, and needs POMs only, no JARs. Used here as the truth | Maven only. It stays the way to check our resolver |
| Maven lockfiles | No official one. `maven-lockfile` is a small community project | Not something projects have |

## Where it stands

- The proposal builds on attempts 2, 3 and 4, and on attempt 5 for Maven recommendations.
- **Result on code nobody had read:** BenchmarkJava was not read while the resolver's glue was first written. Its
  packages and versions matched from the first run, 132 of 132. Four scopes were wrong until repair 1, and it met
  the condition of repair 4. So no sample is left that the final glue has not seen.
- **Gradle** has no resolver outside Gradle. A Gradle project is audited from a lockfile or an inventory, and a
  change cannot be tried in advance.

## Threats to validity

- **Five modules that are alike:** two inherit from a public parent, both Spring Boot, and all read Maven Central
  only, on one Java version. See
  [what the measurements do not show](../../evaluation/audit-java-step-0.md#what-this-does-not-show).
- **The probe was written by the same session** that wrote the glue. It was written before the comparison and found
  three misses, but it holds only the hard forms that we thought of.
- **The Java version was not tested with a difference.** Every project gave the same result with the version it
  declares and with the one real Maven ran on.
- **Equal counts on three samples** for detection do not prove that OSV-Scanner reads every inventory we will write.
- **One Gradle project.** The init script's class names belong to version 3.6.1 of the plugin.

## What we would do again, and what not

- **Again:** build a small hard project before believing a comparison on real samples. On packages and versions
  the three samples agreed from the first run; the probe did not.
- **Again:** compare with the build's own answer, package by package. Agreement between two tools that share one
  library showed nothing.
- **Not again:** trust a list of packages because it is long and plausible. The WAR scan returned 78 rows for 78
  expected, and 11 vulnerable packages were under names that do not exist.
- **Not again:** report a number from the screen. A review recomputed the first results page from the saved files
  and found wrong counts and runs that were not saved. Every table now has a file behind it, or says that it has
  none.

## Questions for a later reader

1. Does the resolver hold on a build with a company repository, a mirror and credentials?
2. Which Java version activates profiles when the project declares none?
3. Can the resolver be used without gRPC in the build, by a change upstream?
4. How often does the lookup by SHA-1 fail on real archives, for example on shaded JARs?
5. Does a Gradle project with several modules, or an Android project, give a right inventory with the same init
   script?

## Record

| Date | What |
|---|---|
| 2026-12-25 | Research of the tools from their own pages, by three agents. First runs of OSV-Scanner 2.7.1 on the samples |
| 2026-12-25 | Proposal written. Two independent reviews against the Audit code; their findings are in the proposal |
| 2026-12-25 | Step 0: real Maven and Gradle in containers, the probe, the comparison. [Results](../../evaluation/audit-java-step-0.md) |
| 2026-12-25 | A third independent review recomputed the results from the saved files. The runs were repeated with the final program and the pages corrected |
| 2026-12-25 | Review passes on [pull request 682](https://github.com/zazzcode/zazzles/pull/682), where their findings and outcomes are posted |
