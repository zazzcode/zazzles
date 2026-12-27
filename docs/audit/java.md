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

**Comes with pull request [#759](https://github.com/zazzcode/zazzles/pull/759); not built before it is merged.** A
release that is younger than the minimum release age, 24 hours by default, is not the target. Audit names it beside
the older release that also clears, or says that only a young release clears.
[Age of a fix target](reference/rules/ecosystems.md#age-of-a-fix-target)

## The Java version

**Planned, not built.** Audit does not yet say whether the Java of a project still gets security fixes. This section
says what it will do, so that you can plan with it.

### What Audit will read

Audit runs nothing. It reads the files of the project.

| It reads | From |
|---|---|
| The Java line, such as 8, 17 or 21 | The compiler level in the `pom.xml` or the Gradle build; `.java-version`, `.sdkmanrc`, `.tool-versions`; the Java setup step of a workflow; the image of a Dockerfile |
| The vendor, such as Temurin or Corretto | The image name; the `distribution` of the Java setup step; a version file; the `vendor` of a Gradle toolchain; a package that the image installs, such as `openjdk-8-jdk` |
| The vendor, when the files do not name it | The image's own record in its registry, **off by default**. The option `--image-records` of `audit run` turns it on; no file of your project can. Audit then asks only public registries of a fixed list, sends the image name as your Dockerfile states it, and saves the answer in the bundle. An image name without a host is asked for at Docker Hub, also when it is private. `--offline` skips it |

You can also give Audit what `java -version` printed, as a runtime evidence record.

### How the support state is decided

Java differs from Node.js: one upstream project, OpenJDK, and many vendors that build from it. Each vendor ends a line
at its own time.

| The project's Java | State |
|---|---|
| A line that is not long-term, such as 22 or 24 | End of life six months after its release, for every vendor |
| A line that OpenJDK has retired or archived, such as 9 or 10 | End of life |
| A long-term line (8, 11, 17, 21, 25) from a vendor whose roadmap Audit has | That vendor's date decides: supported, ending within a year of the date, or end of life after it. Where the vendor says "at least", the line is supported until the date, and the report shows the date; after it the state is unknown until Audit has read the page again |
| Java from a distribution's own package, such as `openjdk-8-jdk` | Supported upstream. The report names the distribution where your files do, and says that the end depends on it |
| A long-term line whose vendor Audit could not find | Supported upstream. The report says that the end depends on the vendor, and where Audit looked for it |
| No line could be read | Unknown, with the file and the reason |

**Java 8 is not retired.** It is not on OpenJDK's list of update releases because it has a project of its own, and
vendors such as Eclipse Temurin still publish builds of it. Whether your Java 8 gets fixes depends on your vendor.

### What follows from it

- A Java that is end of life appears in the runtime rows of the report, as an end-of-life Node.js does.
- The remediation Agent raises Java first when a pipeline, a Gradle toolchain, a version file, an image or a measured
  release names a line that is end of life, or one that its vendor ends within a year. The tests are made to work on
  the Java that the project has first, so that they can show what the raise breaks.
- A compiler level that is end of life does not say which Java runs, so the Agent measures first. It also measures
  when a line is not known; a measured release does not end that state yet
  ([#830](https://github.com/zazzcode/zazzles/issues/830)). The same holds after a vendor's "at least" date. The
  Agent's guide to runtimes names no Java today.
- Each Java row links the page that states the support of that line: the vendor's roadmap where the vendor is known,
  and OpenJDK's page otherwise, with the date on which Audit read it. A vendor can extend or end a line later, so
  check the page when the date matters.
- Whether Java is raised, and to which line, is your decision. You can set it once for the project, answer on the pull
  request of the plan, or answer the agent when you work with it.
  [Decisions that need the owner](../agent/owner-decisions.md)
- Audit suggests a line. It does not check that your packages run on it; a trial of the build shows that.

### What it will not say

- Whether your installed build has the latest quarterly security patch.
- Anything about a paid support contract. No file of a project states one.

## What Audit does not do

- It does not run Maven or Gradle, and it downloads no package.
- It does not say that the application compiles or runs with a fix target.
- It computes no affected copies, candidates or upgrade plans for Maven or Gradle yet.
- It reads no private repository. A package that only a private repository has is a limit of the run.
