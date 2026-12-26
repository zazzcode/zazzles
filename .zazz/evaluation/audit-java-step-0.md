# Dependency Audit for Java: results of step 0

[Proposal](../proposals/audit-java.md) · [Research and learnings](../learnings/audit-java/README.md) · 2026-12-25 · Dependency Audit

This record holds what step 0 of the proposal measured: the Maven resolver against real Maven, the inventories that
real Maven and Gradle builds write, and the open details of the design. No product code was written.

- **Outcome:** on five Maven modules with 500 packages, the resolver gave the packages, versions, scopes and edges of
  real Maven with no difference. Five things in our own glue code were needed for that. The first run, which called
  the libraries as OSV-Scanner does, differed in four of the five modules.
- **Base:** `stage` at `a779ae61d`. OSV-Scanner 2.7.1, the version Audit tests.
- **The trial code is not merged.** It is a throwaway program of 535 lines. The raw outputs, the scripts and the
  program are in `<container>/_test-findings/audit-java-step-0/`, beside the worktrees and outside Git. The tables
  below are computed from the files in its `out/final/` folder, unless a row says otherwise.
- **An independent review** recomputed the numbers of the first version of this page from the saved files. It found
  wrong counts and results that were not saved. The measurements were run again and this page was corrected.

## What ran

| Part | Detail |
|---|---|
| Real Maven | `maven:3.9.12-eclipse-temurin-25`, digest `sha256:4f82a03a7d6679281952d628131299b1be88d7030a49c6a2b7d2ba2642e44e3e`, 712 MB. Maven 3.9.12 on Java 25 |
| Real Gradle | `gradle:8.5.0-jdk17`, digest `sha256:7704366590930c03de7e514008ba3d7b7031b92591bd5a74fae79c16f3a17726`, 1.12 GB. Gradle 8.5 on Java 17 |
| Not saved | The sizes and digests of the two images above were read in the session and are in no saved file |
| Isolation | Containers with all capabilities dropped, no credentials, on copies of the samples made with `git archive`. The checkouts were not touched |
| Truth for Maven | `maven-dependency-plugin:3.11.0:tree -DoutputType=json`: package, version and scope of every node |
| Inventories | `cyclonedx-maven-plugin:2.9.3` (`makeAggregateBom`, `makeBom`), `cyclonedx-gradle-plugin:3.6.1` through an init script |
| The resolver | `deps.dev/util/maven`, `deps.dev/util/resolve` and `deps.dev/util/semver` at the versions OSV-Scanner 2.7.1 uses, with a Maven Central client of ours |

| Sample | Commit | Build |
|---|---|---|
| verademo | `d2d1a34` | Maven, one module, Spring Boot 2.3.1 parent, WAR |
| WebGoat | `06a8609b` | Maven, one module, Spring Boot parent, 79 declarations |
| BenchmarkJava | `86d670ff` | Maven, one module, WAR |
| probe | written for this step | Maven, two modules. An imported BOM, a managed version, an exclusion, a version range, nearest-wins, an optional dependency, a classifier, a relocated package, a profile that a JDK activates, a profile that a property activates |
| VulnerableApp | `694994d2` | Gradle 8.5, versions from the Spring Boot plugin, no lockfile |

## The resolver against real Maven

The final program, given Java 25, the version real Maven ran on. Packages are compared by group and artifact. Edges
are compared with the inventory that the real build wrote for the same module.

| Module | Packages in Maven | Same package | Same version | Same scope | Edges | Edges that differ from the build's inventory |
|---|---:|---:|---:|---:|---:|---:|
| verademo | 78 | 78 | 78 | 78 | 131 | 0 |
| WebGoat | 243 | 243 | 243 | 243 | 499 | 0 |
| BenchmarkJava | 132 | 132 | 132 | 132 | 479 | 0 |
| probe, `lib` | 17 | 17 | 17 | 17 | 17 | 0 |
| probe, `app` | 30 | 30 | 30 | 30 | 44 | 0 |
| **Total** | **500** | **500** | **500** | **500** | | **0** |

The resolver has no package that Maven lacks. One package of WebGoat, `com.github.jnr:jffi`, has two artifacts in
Maven's tree, a JAR and one with the classifier `native`. The resolver has it once.

### As the first run

The same program with its repairs switched off, which is how the first run called the libraries, and how
OSV-Scanner calls them. One difference remains: our client was given the sibling modules of the build, so the
probe's `app` resolved here, where OSV-Scanner fails.

| Module | Difference from real Maven |
|---|---|
| verademo | 5 scopes: `compile` where Maven says `provided` |
| WebGoat | None |
| BenchmarkJava | 4 scopes: `compile` where Maven says `test` |
| probe, `lib` | `slf4j-api` missing. A profile in the parent POM adds it |
| probe, `app` | `slf4j-api`, `com.mysql:mysql-connector-j` and `protobuf-java` missing. The old coordinates `mysql:mysql-connector-java` present, which Maven does not install |

### The five repairs

All are in our glue code, none in Google's libraries.

| Repair | What it does |
|---|---|
| Scope | Maven's rule: a declaration of the project keeps its own scope. Any other package gets the widest scope that its parents hand down |
| Parent profiles | The profiles of each parent POM are activated before the child inherits from it, with a Java version |
| Relocation | A requirement on a relocated package is replaced by one on its new coordinates. A first attempt kept the old package as a node that requires the new one; that left one package in the probe that Maven does not install |
| Unreadable profile condition | A condition that the library cannot read leaves that profile off and is counted. One was met: `[9` in `org.apache.commons:commons-parent`. Before this repair BenchmarkJava failed as a whole when a Java version was given; that output was not saved |
| A package the registry does not hold | It stays in the graph without dependencies and is named. Before, the whole resolution failed. A project with `commons-fileupload` and a private library gives both, and `commons-io` behind the first. Only the answer "not found" counts; a timeout stays an error |

### The Java version

Real Maven ran on Java 25. The resolver was also run with the version each project declares, and with none.

| Java version given | verademo | WebGoat | BenchmarkJava | probe |
|---|---|---|---|---|
| 25 | Equal | Equal | Equal | Equal |
| The declared one: 1.8, 25, 8, 17 | Equal | Equal | Equal | Equal |
| None | Equal | Equal | Equal | `slf4j-api` missing in `lib` and in `app` |

WebGoat declares 25, so its row is the final run. Only the probe has a profile that depends on the Java version, and
it is active for 17 and for 25. So these runs do
not test a project that is built on another version than it declares.

### What it reads

| | verademo | WebGoat | BenchmarkJava |
|---|---:|---:|---:|
| Documents, as the first run, without relocation lookups | 137 (1.5 MB) | 401 (4.1 MB) | 219 (2.8 MB) |
| Time, as the first run | 3.6 s | 11.7 s | 5.9 s |
| Documents, final program | 229 (2.0 MB) | 804 (7.0 MB) | 436 (4.2 MB) |
| Time, final program | 6.2 s | 36.3 s | 11.9 s |
| Real Maven, the tree | 15.2 s | 19.7 s | 10.2 s |
| Real Maven, the inventory | 8.7 s | 21.0 s | 7.4 s |

The final program looks up the POM of every requirement to see whether it is relocated, also of those that lose.
That doubles the documents. Looking up only the packages that win was not tried. Real Maven's times are from its
saved logs. Its local repository grew to 562 MB; that size was seen in the session and is not saved.

The trial binary links 11 Go modules, among them gRPC and protobuf, and is 19 MB. Audit's binary links 2 modules,
none of the 11, and is 26 MB. Both lists are saved.

## OSV-Scanner's command line

`osv-scanner scan source -L pom.xml`, version 2.7.1, with its own resolution.

| Input | Real Maven | OSV-Scanner |
|---|---|---|
| verademo, WebGoat, BenchmarkJava | 78, 243 and 132 packages | The same packages and versions |
| Test scope, WebGoat and BenchmarkJava | 52 and 5 test packages | 11 and 2 are marked |
| Paths | | None, in any output format |
| probe, `lib/pom.xml` | 17 packages | 16. `slf4j-api` is missing |
| probe, `app/pom.xml`, which depends on `lib` | 30 packages | Resolution fails, because `probe-lib` is not on Maven Central. The output holds 6 packages. The exit code was 1, as for a run that found advisories; it was seen in the session and is not saved |
| A `pom.xml` that declares `mysql:mysql-connector-java:8.0.33` | `com.mysql:mysql-connector-j` 8.0.33 and `protobuf-java` | The old coordinates only |
| A `pom.xml` that names a repository of its own | | It asks that host for every package, before Maven Central. Seen in the session with a local test server; not saved |

## Trials

On verademo, after the first resolution, in the same process.

| Trial | Time | New requests | Result |
|---|---:|---:|---|
| The same project again | 0.07 s | 0 | The same 78 packages |
| `tomcat-embed-core` managed at 9.0.124 | 0.11 s | 2 | That package moves. Its three sibling packages stay at 9.0.36 |
| Parent raised from 2.3.1.RELEASE to 2.7.18 | 2.4 s | 100 | 35 of 78 versions change. No package is added or removed |

## `osv-scanner fix`

`osv-scanner fix --strategy override -M pom.xml --format json` on a copy of verademo's `pom.xml`. The files of this
run are in `out/osv-fix/` of the raw outputs.

| Question | Result |
|---|---|
| How long does it take? | 286 s |
| What does it propose? | One patch. It changes one thing in the file: `tomcat-embed-core` managed at 9.0.124, which clears 45 of the 162 advisories. The JSON also lists two packages at the versions the file already declares. 11 advisories are marked as not actionable |
| Is the run complete? | No. stderr holds 8 errors, each a failed request to OSV: a reset connection, a closed connection or a timeout |
| Does it leave the file alone? | No. It wrote a `dependencyManagement` block into the `pom.xml` |

## Detection

OSV-Scanner on three inputs for the same project: the inventory that the trial program wrote (CycloneDX 1.7, name,
version and package URL only), the inventory that the real build wrote, and the `pom.xml` itself.

| Sample | Packages | Vulnerable packages | Advisories | All three inputs equal |
|---|---:|---:|---:|---|
| verademo | 78 | 33 | 162 | Yes |
| WebGoat | 243 | 3 | 38 | Yes |
| BenchmarkJava | 132 | 15 | 48 | Yes |
| VulnerableApp, runtime and test classpaths | 110 | 15 | 43 | One input. All 15 are in the runtime classpath |

## Inventories from real builds

| Question | Result |
|---|---|
| Does the Maven inventory carry Maven scope? | No. A component has `required` or `optional` only, and no property. `provided` cannot be told from `compile` |
| Can test packages be found from two inventories, one with test scope and one without? | Not reliably. WebGoat: the 52 between them are exactly Maven's 52 test packages. BenchmarkJava: 1 between them, where Maven has 5. The project declares `junit-jupiter-api` as `test`, and a `compile` path through `apacheds-server-jndi` also reaches it. The file without test scope keeps it and its three dependencies |
| Does the Maven inventory hold the graph? | Yes, the same edges as the resolver in all five modules |
| Is the aggregate inventory right for each module? | No. The probe's aggregate holds `commons-collections4` 4.4 and 4.1. Read from the `app` module, both are reachable, but `app` resolves 4.1 only |
| Is `makeBom`, one inventory per module, right? | Yes. `lib` 17 components with 4.4, `app` 30 with 4.1, as Maven's trees |
| Does it follow a relocation? | Yes. It holds `com.mysql:mysql-connector-j` only |
| Does the Gradle init script work without a change to the build? | Yes. `cyclonedxBom` wrote the inventory in 32 s on the first run, 9 s on the second. The Gradle home grew to 275 MB, a size seen in the session and not saved |
| Does the Gradle inventory mark test packages? | Yes. Every component has the property `cdx:maven:package:test` |
| Is the default Gradle inventory right? | No. It holds every configuration: 150 entries of 147 packages. 40 of them are in neither the runtime nor the test classpath, such as Checkstyle and JaCoCo, and 39 of the 40 are marked as not test. They bring 6 more vulnerable packages that the application does not ship |
| Is it right when the init script names the classpaths? | Yes. With `includeConfigs` set to `runtimeClasspath` and `testRuntimeClasspath`: 110 entries, 27 with the test mark. The 83 without it are exactly Gradle's `runtimeClasspath`, and all 110 its `testRuntimeClasspath` |
| Can a lockfile be written without a change to the build? | Yes. An init script with `dependencyLocking { lockAllConfigurations() }` and `--write-locks` wrote `gradle.lockfile` with 150 entries and the configurations of each. Its `runtimeClasspath` equals Gradle's own. It writes into the checkout |
| Does a Gradle inventory name the project? | No. The root is `unspecified:work:unspecified`, because the build sets no group and no version |

## The built archive

`mvn package` built `verademo.war`, 28 MB. The 11 s it took were seen in the session and are not saved. The WAR is
kept with the raw outputs, so the counts below can be computed again. OSV-Scanner read it with
`--x-plugins java/archive`.

| Question | Result |
|---|---|
| What is inside? | 77 JARs: 68 in `WEB-INF/lib` and 9 in `WEB-INF/lib-provided`. They are 77 of the 78 packages of the inventory. `spring-boot-devtools`, an optional package, is not packed |
| Are `provided` libraries shipped? | Yes, all 9, among them Tomcat |
| How many JARs have no `pom.properties`? | 30 of 77, among them the Spring JARs |
| What does OSV-Scanner do with those? | Its output has 78 rows: the 77 JARs and the application itself. It names 6 of the 30 rightly and 24 wrongly, with a made-up group: `spring-core:spring-core`, `org.apache.tomcat-embed-core:tomcat-embed-core`, `com.mysql.jdbc:mysql-connector-java`. No advisory matches such a name |
| What is lost? | 32 vulnerable packages are shipped. OSV-Scanner finds 21. The other 11 are under wrong names: 4 of Spring Framework, 3 of Spring Boot, 2 of Tomcat, the MySQL driver and `commons-httpclient`. Nothing in the output says so |
| Can such a JAR be identified? | Yes, in the one case tried. The deps.dev API finds a package by the SHA-1 of the file: the Spring Core JAR gave `org.springframework:spring-core` 5.2.7.RELEASE. From the session, not saved |

## Release dates

From the session, not saved.

| Source | Result for `org.springframework:spring-core` |
|---|---|
| deps.dev, one request for the package | 347 versions, each with `publishedAt`. 5.2.7.RELEASE: 2020-06-09T07:26:12Z |
| Maven Central, `Last-Modified` of the POM | 2020-06-09 07:26:19, seven seconds later. One request for each version |
| Maven Central, `maven-metadata.xml` | The versions and one date for the whole package |

The deps.dev record of a version also names the source repository, the licences and a deprecation mark.

## What this does not show

- **The samples are alike.** Two of the five Maven modules inherit from a public parent, both Spring Boot. All read
  Maven Central only. Not measured: a company repository or a mirror, a build with Maven extensions, a `settings.xml` with
  profiles, `system` scope, and a project with tens of modules.
- **The probe was written in the same session as the glue.** It holds the hard forms that we thought of. Two
  repairs were found by the samples, not by the probe: the scopes and the unreadable profile condition.
- **BenchmarkJava was not read while the glue was written,** but it then took part: it found the unreadable profile
  condition and four of the nine scope differences. No sample is left that the final program has not seen.
- **The Java version.** See [the table](#the-java-version). A project that is built on another version than it
  declares can activate other profiles.
- **Profile conditions on files, properties and the operating system** are not applied by the library. The probe's
  property profile was off in both, so this was not tested with a difference.
- **Dependencies of the project that are not of type `jar`** are skipped by the trial program, as by OSV-Scanner.
  No sample has one.
- **Packages are compared by group and artifact.** A second artifact of the same package, with a classifier, is not
  counted. One case exists, in WebGoat.
- **Gradle was measured on one project** with one module and the Java plugin's standard configurations.
- **No recommendation was computed.** The trials show what a change does to the graph and what it costs.
- **Identification by hash** was tried on one JAR.
- **Three samples for detection** do not prove that OSV-Scanner reads every inventory that Audit will write.

## To repeat it

The scripts are short and are kept with the raw outputs. In outline:

```text
git archive HEAD | tar -x -C <copy>                       # never the checkout
docker run --rm --cap-drop ALL -v <copy>:/work -v <out>:/out -v <repo>:/m2 -w /work maven:3.9.12-eclipse-temurin-25 \
  mvn -B -ntp -Dmaven.repo.local=/m2 org.apache.maven.plugins:maven-dependency-plugin:3.11.0:tree \
  -DoutputType=json -DoutputFile=/out/tree.json
docker run --rm --cap-drop ALL -v <copy>:/work -v <out>:/out -v <home>:/gh -v <init>:/init.gradle:ro -w /work \
  gradle:8.5.0-jdk17 gradle --no-daemon -g /gh --init-script /init.gradle cyclonedxBom
```

The init script that gave the right Gradle inventory:

```groovy
initscript {
    repositories { gradlePluginPortal(); mavenCentral() }
    dependencies { classpath "org.cyclonedx.bom:org.cyclonedx.bom.gradle.plugin:3.6.1" }
}
rootProject { apply plugin: org.cyclonedx.gradle.CyclonedxPlugin }
allprojects {
    tasks.withType(org.cyclonedx.gradle.CyclonedxDirectTask).configureEach {
        includeConfigs = ["runtimeClasspath", "testRuntimeClasspath"]
    }
}
```
