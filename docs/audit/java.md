# Dependency Audit for Java

[Dependency Audit](README.md) · [Rules index](rules.md)

This page says how Audit works for a Java project, from the files it reads to what the report shows. Each part links
the page that has the rules in full.

[What Audit reads](#what-audit-reads) · [What a report shows](#what-a-report-shows) ·
[Fix targets](#fix-targets) · [The Java version](#the-java-version) · [What Audit does not do](#what-audit-does-not-do)

## What Audit reads

| Build | How Audit finds the packages | What you run |
|---|---|---|
| Maven | From the `pom.xml` files and the documents of Maven Central. Audit works out the versions as Maven does and never runs Maven | `audit run --target <dir>` |
| Gradle | From an inventory that your build wrote | `audit run --target <dir> --java-inventory <dir>=<file>` |
| Maven, when you want the build's own answer | From an inventory that your build wrote | The same option |

- A Maven project is each `pom.xml` that no other `pom.xml` lists as a module, with its modules. Each module is resolved
  apart. [Maven projects and modules](reference/rules/ecosystems.md#maven-projects-and-modules)
- Maven has no lockfile. Audit saves the packages, their scopes and the edges between them as `inventory.json` in the
  bundle, and a replay reads that file and asks nothing. [How Maven audits work](how-it-works.md#maven-audits)
- OSV-Scanner checks the packages against the advisories, and Audit checks that it examined every one.
- For Gradle, and for a Maven build that Audit cannot resolve, let the build write a CycloneDX file and supply it.
  [Java inventory from the build](guides/running.md#java-inventory-from-the-build)

## What a report shows

For each vulnerable package: its version, its advisories with severity, the paths that bring it in, its scope, and a
fix target where one exists. The report also lists what Audit could not check, as
[limits](reference/rules/ecosystems.md#limits-of-a-maven-or-gradle-project), and writes an SBOM.

## Fix targets

The fix target is the lowest release on Maven Central that may follow the installed version and that the deciding
advisories do not affect. [Maven fix targets](reference/rules/ecosystems.md#maven-fix-targets)

A release that is younger than the minimum release age, 24 hours by default, is not the target. Audit names it
beside the older release that also clears, or says that only a young release clears.
[Age of a fix target](reference/rules/ecosystems.md#age-of-a-fix-target)

## The Java version

Audit says which Java line the files of a project state and whether OpenJDK still maintains it. It does not read yet who
publishes your build, the vendor, and says so in every Java row. [The rules in full](reference/rules/lifecycle.md#the-java-line)

### What Audit reads for the Java line

Audit runs nothing. It reads the files of the project.

| Where | What names the line |
|---|---|
| The build | The compiler level in the `pom.xml` files and their parents; in `build.gradle` or `build.gradle.kts`, the toolchain and the compatibility, when they are plain values at the top level or in `java { }` |
| Version files | `.java-version`, `.sdkmanrc`, `.tool-versions` |
| Pipelines | `actions/setup-java` in a GitHub workflow, also with a matrix; `jdkVersionOption` of a Maven or Gradle task in Azure Pipelines |

**The line is what the build files state in the places that Audit reads.** Something else can set another level: another
script (the `subprojects` block of a root script, a convention plugin), a plugin, a compiler argument, or the command line
(also `.mvn/maven.config`). Audit does not see that. It also passes over a Gradle toolchain that is set with
`convention(...)`. A measured release decides which Java runs.

Where Audit sees that a level is open, that level names no line, and the report shows the place:

- a parent POM could not be read
- an execution of the compiler plugin sets a level
- a Maven profile changes the Java line when it is on, and its condition is about the JDK, the system or a file
- a Gradle file sets a level in another place, such as `subprojects { }` or `options.release`

Audit cannot know whether such a profile is on. So it works out the level without these profiles, and once more with
each of them on. When every answer names the same line, the level is known. A project can leave its level to a parent that sets
it only in profiles for certain Java versions, as the Apache parent does from version 37 on. Audit then names no line,
also when every build gives the same one. A project that sets `release` itself is not affected. A measured release
shows which Java runs. It gets a row of its own, and the level stays open.
[The rule and its limits](reference/rules/lifecycle.md#the-java-line)

When a level is open, the state is unknown. When another level of the project is known, that one gives the state, and the report says
that a level is not known. A `java.version` property counts when the compiler settings use it, as they do under the
Spring Boot parent.

You can also give Audit a measured release, as a [runtime evidence record](how-it-works.md#runtime-lifecycle): the
version number that `java -version` prints, such as `17.0.9`, `1.8.0_402` for Java 8, or `25` and `21+35` for the first
release of a line. Leave out a word such as `-internal` and a distribution's build such as `+9-Ubuntu-122.04`. An alias
such as `latest` is refused.

A version may name its vendor, as `21.0.2-tem` or `temurin-17.0.9` do. Audit takes the line from it only for the vendors
on its list, whose number is Java's version. Any other name gives no line, because its number can be a product's:
`23.1.13.1+1-nik` holds Java 21. The state is then unknown, with the file, and a measured release with such a name is
refused. For a measured release, write the number that `java -version` prints in quotes on its first line, such as
`21.0.13`. Do not only remove the name: `23.1.13.1` would be read as Java 23. [The rule in full](reference/rules/lifecycle.md#the-java-line)

### What the report says

| The project's Java | State |
|---|---|
| A line that OpenJDK has retired, such as 9, 10 or 24 | End of life |
| A line that is not long-term, once the next feature release is out and six months have passed since its own | End of life |
| A line that OpenJDK maintains: the long-term lines 8, 11, 17, 21 and 25, and the newest feature release, now 27 | Supported, with `upstream_only`: OpenJDK maintains the line, and the end depends on your vendor |
| No line could be read | Unknown, with the reason, and the file when one sets a level |

**Java 8 is not retired.** It is not on OpenJDK's list of update releases because it has a project of its own. The page
of that project names a release of November 2026. Whether your Java 8 gets fixes depends on your vendor.

Each Java row links the page of OpenJDK that its state rests on, with the date on which Audit read it. A line can end
later, so check the page, and the roadmap of your vendor, when the date matters.

### Planned, not built: the vendor

| Audit will read | From |
|---|---|
| The Java line of an image | The image of a Dockerfile, a Compose service or a workflow container |
| The vendor, such as Temurin or Corretto | The image name; the `distribution` of the Java setup step; a version file; the `vendor` of a Gradle toolchain; a package that the image installs, such as `openjdk-8-jdk` |
| The vendor, when the files do not name it | The image's own record in its registry, **off by default**. The option `--image-records` of `audit run` turns it on; no file of your project can. Audit then asks only public registries of a fixed list, sends the image name as your Dockerfile states it, and saves the answer in the bundle. An image name without a host is asked for at Docker Hub, also when it is private. `--offline` skips it |

Java differs from Node.js: one upstream project, OpenJDK, and many vendors that build from it. Each vendor ends a line
at its own time.

| The project's Java | State with a vendor |
|---|---|
| A long-term line (8, 11, 17, 21, 25) from a vendor whose roadmap Audit has | That vendor's date decides, also when OpenJDK has retired the line: supported, ending within a year of the date, or end of life after it. Where the vendor says "at least", the line is supported until the date, and the report shows the date; after it the state is unknown until Audit has read the page again |
| Java from a distribution's own package, such as `openjdk-8-jdk` | Supported upstream. The report names the distribution where your files do, and says that the end depends on it |
| A long-term line whose vendor Audit could not find | Supported upstream. The report says that the end depends on the vendor, and where Audit looked for it |

### What follows from it

- A Java that is end of life appears in the runtime rows of the report, as an end-of-life Node.js does.
- The remediation Agent's check of a report requires the raise when a pipeline, a Gradle toolchain, a version file or a
  measured release names a line that is end of life. An image will count too, once Audit reads images for Java,
  and so will a line that its vendor ends within a year.
- A compiler level that is end of life does not say which Java runs, so the Agent measures first. It also measures when
  a line is not known; a measured release does not end that state yet
  ([#830](https://github.com/zazzcode/zazzles/issues/830)). The same will hold after a vendor's "at least" date.
- Planned: the Agent's guide to runtimes names no Java today. With it, the tests are made to work on the Java that the
  project has first, so that they can show what the raise breaks.
- Whether Java is raised, and to which line, is your decision. You can set it once for the project, answer on the pull
  request of the plan, or answer the agent when you work with it.
  [Decisions that need the owner](../agent/owner-decisions.md)
- Audit does not suggest a line yet. When it does, it will not check that your packages run on it; a trial of the build shows that.

### What it will not say

- Whether your installed build has the latest quarterly security patch.
- Anything about a paid support contract. No file of a project states one.

## What Audit does not do

- It does not run Maven or Gradle, and it downloads no package.
- It does not say that the application compiles or runs with a fix target.
- It computes no affected copies, candidates or upgrade plans for Maven or Gradle yet.
- It reads no private repository. A package that only a private repository has is a limit of the run.
