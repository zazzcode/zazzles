# Audit 37h — The support state of a project's Java

[Plan](README.md) · **Branch:** `audit-java-runtime-support`, on `stage`; slice 1 on `audit-37h-java-line`, on top of it.
**Size:** estimated for each slice in section 5. **Evaluator change:** none. No
model is called. The owner's directions of 2026-12-26 and 2026-12-27 are recorded in section 4.

## Contents

- [0. Capability](#0-capability)
- [1. Required reading](#1-required-reading)
- [2. What the sources say](#2-what-the-sources-say)
- [3. The five questions](#3-the-five-questions)
- [4. Decisions](#4-decisions)
  - [Java in the shared lifecycle (D-1)](#java-in-the-shared-lifecycle-d-1)
  - [Where the line is read (D-2)](#where-the-line-is-read-d-2)
  - [The vendor (D-3)](#the-vendor-d-3)
  - [The status rule (D-4)](#the-status-rule-d-4)
  - [The sources of the schedule (D-5)](#the-sources-of-the-schedule-d-5)
  - [The target (D-6)](#the-target-d-6)
  - [What is saved (D-7)](#what-is-saved-d-7)
  - [The link in every row (D-8)](#the-link-in-every-row-d-8)
  - [Who decides the raise (D-9)](#who-decides-the-raise-d-9)
  - [A vendor that is not known (D-10)](#a-vendor-that-is-not-known-d-10)
- [5. Scope](#5-scope)
- [6. Acceptance criteria](#6-acceptance-criteria)
- [7. Halt conditions](#7-halt-conditions)
- [8. Where shared code branches on Java](#8-where-shared-code-branches-on-java)

## 0. Capability

For a Maven or Gradle project, Audit says which Java the project uses, from which publisher (the vendor) where that can
be found, and whether that Java still gets security fixes. A Java that is end of life appears in the runtime rows of the
report, as an end-of-life Node.js, Python or PHP does today.

**What the remediation Agent does with it today.** The rows give the Agent what it needs to decide. This specification
changes nothing in the Agent.

| What the rows say | What the Agent does |
|---|---|
| A pipeline, a Gradle toolchain, a version file or a measured release names a line that is end of life. From slice 2 on, also an image, and also a line that ends within a year (`ending`) | Its intake requires the upgrade: Java goes first |
| Only a compiler level is end of life | It measures first. The level is a floor and does not say which Java runs |
| A line is `unknown` | It measures first (`unverified`). A measured release does not end that state yet ([#830](https://github.com/zazzcode/zazzles/issues/830)). From slice 2 on, this is also a line whose vendor's "at least" date has passed; a measurement does not end that either |

The Agent's runtime card names Node.js, Python and PHP, and no Java. Its text is a change of its own, with the owner's
approval, and not part of this specification.

**Why we need this.** Audit has support schedules for Node.js, Python and PHP and none for Java. A Java report on `stage`
says nothing about a project that builds for Java 8 on a build that no longer gets fixes. The Java upgrade planner also
needs the project's Java, because a migration can need a newer one (decision 17 of the
[Java planner proposal](../../../proposals/audit-java-remediation-plan.md)).

**What differs from Node.js.** Node.js has one publisher and one end date for each line. Java has one upstream project,
OpenJDK, and many vendors that build from it, each with its own end date for a line. Section 2 has what the sources say.

## 1. Required reading

- [Design principles](../../../standards/design-principles.md).
- [Runtime lifecycle](../../../../docs/audit/reference/rules/lifecycle.md#runtime-lifecycle): the rows, the sources of
  a declaration, the environments, "no guessed line" and "upstream schedules only". This specification adds Java to
  those rules and changes none of them for the other runtimes.
- [Runtime schedule boundary and provenance](../../../../docs/audit/reference/rules/runtime.md#runtime-schedule-boundary).
- `audit/internal/freshness/runtime_snapshot.go` and `runtime-schedules.json`: the schedule document and its sources.
- `audit/internal/lifecycle/`: `sources.go`, `containers.go`, `normalize.go`; `audit/internal/platform/discover*.go`: the
  walk that already reads Dockerfiles, Compose files and workflows.
- The remediation framework's [runtime card](../../../../agent/assets/remediate/references/runtimes.md). It is not
  changed here.

## 2. What the sources say

Read on 2026-12-26. Each is a public page of the publisher.

| Source | What it states | What it does not state |
|---|---|---|
| OpenJDK, JDK Updates project (`openjdk.org/projects/jdk-updates/`) | Active update releases: 27, 26, 25, 21, 17, 11. Retired: 24, 23, 22, 20, 19, 18, 16, 15, 14, 13. Its archive page: 10, 9 | No end date. Line 8 is not on it |
| OpenJDK, JDK 8 Updates project (`openjdk.org/projects/jdk8u/`) | The project that develops updates to JDK 8 exists | No statement that it is active, and no end date, on the page itself |
| Eclipse Adoptium, support page (`adoptium.net/support/`) | For each line of Temurin: first release, latest release, next release due, and "End of Availability". 25: at least September 2033. 21: at least September 2031. 17: at least January 2029. 11: at least January 2032. 8: at least December 2032, latest release November 2026, next due January 2027. 26: ended September 2026. Its rule: Temurin builds a long-term line as long as the upstream source is actively maintained | Other vendors |
| Adoptium API (`api.adoptium.net/v3/info/available_releases`) | The long-term lines: 8, 11, 17, 21, 25 | Dates |
| `endoflife.date` (Temurin, Corretto, Oracle JDK) | An end date for each line and vendor, as data | It is a third party. It is for comparison, never the source that a report cites |

**Findings.**

1. **The upstream list of active lines lags.** The OpenJDK page lists 26 as active. Temurin ended 26 in September 2026,
   and the next feature release, 27, is out. So "listed as active upstream" is not "still gets fixes" for a line that is
   not long-term.
2. **Upstream gives no dates.** `ending`, the warning within a year of the end, cannot come from OpenJDK's pages.
3. **Vendor dates are "at least".** Adoptium states the earliest end and can extend it.
4. **Line 8 is not retired.** It is missing from the JDK Updates page because it has a project of its own. Temurin released
   a build of it in November 2026 and plans it to at least December 2032. A reader who sees 9 and 10 archived can take
   8 for archived too; the report must say plainly that 8 is maintained.
5. **A vendor that no table has is ordinary.** The sample verademo installs `openjdk-8-jdk-headless` with the package
   manager of its image.

## 3. The five questions

1. **Which pattern is this?** A project runs on a platform that has releases with an end of support. The pattern is
   the one of the runtime lifecycle; Java is one more runtime.
2. **Which rule finds it, and which three cases show that?** The line comes from a declaration; the status comes from
   a saved schedule at the assessment time. Cases: a project that declares Java 8 in its `pom.xml` and nothing else; a
   project whose Dockerfile names `eclipse-temurin:21-jre` while CI sets up Java 17 from another vendor; a Gradle
   project with a toolchain block and a supplied inventory.
3. **Does it hold for every language?** Yes: rows, statuses, environments, limits and the Agent's rule are the shared
   ones. Java needs its own reader for three things, and nothing else: where a Java line is declared (section 4, D-2);
   the vendor of a build (D-3), which the other runtimes do not have; and a status rule over two schedules (D-4).
4. **What is the simplest version, and what would be lost with it?** Upstream OpenJDK alone, with no vendor. Lost: a
   long-term line that the project's vendor has ended while upstream goes on, and every end date, so no `ending`.
   Slice 1 (section 5) is that simplest version made honest: it reports the vendor as "not read".
5. **How does it fail, and does somebody see it?** A line or a vendor that cannot be read is `unknown` with a limit
   that names the file. A schedule older than 90 days has the existing limit `schedule_stale:java`. A registry that
   does not answer leaves the vendor "not found", with where Audit looked. None of these is silent, and none passes for
   "supported".

## 4. Decisions

### Java in the shared lifecycle (D-1)

**D-1. Java is a runtime in the shared lifecycle.** The runtime name is `java`. It gets rows in
`findings.runtimes.summary` for every recognized Maven and Gradle project, with the existing statuses `supported`,
`ending`, `eol` and `unknown`. *Why:* one rule for every language. The Agent's intake
reads these rows as it reads those of the other runtimes (section 0).

### Where the line is read (D-2)

**D-2. Where the Java line is read.** Audit runs nothing to read it.

| Source | Declaration | Environment |
|---|---|---|
| The build | `pom.xml`: `maven.compiler.release`, `maven.compiler.source` and `target`, the compiler plugin's configuration, `java.version` under a Spring Boot parent, as the resolver already reads the level. Gradle: `java.toolchain.languageVersion`, `sourceCompatibility`, `targetCompatibility`, when they are literals | `project` |
| Version files | `.java-version`, `.sdkmanrc` (`java=`), `.tool-versions` (`java`), `.mvn/jvm.config` is not a version | `local` |
| CI | A GitHub Actions `actions/setup-java` step: `java-version`, a finite matrix list, or `java-version-file`. An Azure Pipelines Maven or Gradle task: `jdkVersionOption` | `ci` |
| An image | A Dockerfile stage, Compose service or workflow container whose image is a Java image (D-3) | `build`, `runtime`, `ci` |
| A measured release | A `--runtime-evidence` record with what `java -version` printed | `observed:<environment>` |

The compiler level is the level that the code is built for, not the Java that runs it. It governs a row only when the row
has no exact release, as a floor does for Node.js. `1.8` is line 8. A value that is a property Audit cannot resolve, or a
Gradle expression, states no line. A version text with a vendor's name in it names a line only by the rule of D-3, step 3.

### The vendor (D-3)

**D-3. The vendor is read where the project names it, and asked for where it does not.** *Owner, 2026-12-26: Audit
determines the vendor however it can, in Go, and may call internet sources.* A vendor belongs to the declaration that
names it and to the row of that declaration. It is never carried to another row. The row records which step named it:

| Row | Where its vendor comes from |
|---|---|
| `project` | A compiler level names no vendor. The row says so and keeps the upstream state. A Gradle toolchain has a vendor when `vendor` stands beside `languageVersion` as a `JvmVendorSpec` constant, by the table in step 3. Any other form, such as `matching(...)`, is not read, and the row says so |
| `ci`, from a setup step | Step 2. An Azure Pipelines task names no vendor |
| `local` | Step 3 |
| An image (`build`, `runtime`, `ci`) | Steps 1, 4 and 5, in this order. The first that answers decides |
| `observed:<environment>` | It has none. The record holds a version only |

*Why never carried:* a project that is compiled for 11 can run on Temurin 21. The end date of the one says nothing about
the other. When two declarations of one row name two vendors, such as the container of a job and its setup step, each
declaration has the status of its own vendor, also when both name the same line. The row shows the most severe one, and
names every vendor with its line in an optional list.

*Stages.* A stage that begins from an earlier stage of the same Dockerfile has the image and the packages of that stage.

1. **The image name.** A table from repository to vendor and to where the line stands. It is data with a source for each
   row, and closed: a repository whose publisher's page does not show the form is left out. `openjdk` is the one
   exception: it is kept though its publisher removed the released lines, because old Dockerfiles still name it. The
   row says that the image is deprecated. The sources were read on 2026-12-27.

   | Repository | Vendor | Where the line stands | Source |
   |---|---|---|---|
   | `eclipse-temurin` | Temurin | The number at the start of the tag | Its tags on Docker Hub |
   | `amazoncorretto`, also as `public.ecr.aws/amazoncorretto/amazoncorretto` | Corretto | The same | Its tags on Docker Hub; Amazon's Corretto guide, "Docker" |
   | `azul/zulu-openjdk` | Zulu | The same | Its page on Docker Hub, which lists the tags and calls the image deprecated |
   | `mcr.microsoft.com/openjdk/jdk` | Microsoft | The same | The registry's list of tags; Microsoft's page on container images |
   | `sapmachine` | SapMachine | The same | Its tags on Docker Hub |
   | `ibm-semeru-runtimes` | Semeru | The number after `open-` in the tag | Its page on Docker Hub |
   | `registry.access.redhat.com/ubi<release>/openjdk-<n>`, also with `-runtime` | Red Hat | The number after `openjdk-` in the name of the repository | Red Hat's container catalog |
   | `openjdk` | Not found: the name says only OpenJDK | The number at the start of the tag | The deprecation notice on its page on Docker Hub |

   A tag without the number, such as `latest`, gives a row with no line. An image whose repository is not in the table,
   such as `maven:3.9-eclipse-temurin-21`, `tomcat:10-jdk21` or `postgres:16`, gives no Java row by its name, as such an
   image gives none for Node.js. When it is the base of the final stage of a Dockerfile of the project, and step 4 finds
   no package either, the `project` row has a limit that names the file and the image.
2. **CI.** The `distribution` input of `actions/setup-java`, by the table in step 3. `jdkfile` and an expression name no
   vendor. A matrix of distributions, as a finite list, is reported as several vendors.
3. **A version file.** The vendor suffix of an SDKMAN identifier, such as `21.0.2-tem`. The prefix of `.tool-versions` and
   `.java-version`, such as `temurin-21.0.2+13`, counts as the suffix of SDKMAN does. The longest listed prefix counts.
   Between it and the number only these words may stand, and they change nothing: `jre`, `musl`, `openj9`,
   `large_heap`, `certified`, `javafx`, `crac`, `lite`, `fiber`. One closed table has the names for the setup step, the
   version files and the Gradle toolchain:

   | Vendor | `distribution` | SDKMAN suffix | Prefix | `JvmVendorSpec` | Number in the text |
   |---|---|---|---|---|---|
   | Temurin | `temurin` | `tem` | `temurin` | `ADOPTIUM` | Java's |
   | AdoptOpenJDK, the project before Temurin | `adopt`, `adopt-hotspot`, `adopt-openj9` | — | `adoptopenjdk` | `ADOPTOPENJDK` | Java's |
   | Corretto | `corretto` | `amzn` | `corretto` | `AMAZON` | Java's |
   | Zulu | `zulu` | `zulu` | `zulu` | `AZUL` | Java's |
   | Microsoft | `microsoft` | `ms` | `microsoft` | `MICROSOFT` | Java's |
   | SapMachine | `sapmachine` | `sapmchn` | `sapmachine` | `SAP` | Java's |
   | Semeru | `semeru` | `sem` | `semeru` | — | Java's |
   | Liberica | `liberica` | `librca` | `liberica` | — | Java's |
   | Liberica Native Image Kit | `liberica-nik` | `nik` | — | — | **The product's** |
   | Dragonwell | `dragonwell` | `dragonwell`, `albba` | `dragonwell` | — | Java's |
   | Kona | `kona` | `kona` | `kona` | `TENCENT` | Java's |
   | JetBrains Runtime | `jetbrains` | `jbr` | `jetbrains` | `JETBRAINS` | Java's |
   | Red Hat | `redhat` | — | — | — | — |
   | Oracle JDK | `oracle` | `oracle` | `oracle` | — | Java's |
   | Oracle's OpenJDK builds | `oracle-openjdk` | `open` | `openjdk` | — | Java's |
   | Oracle GraalVM | `graalvm` | `graal` | `oracle-graalvm` | — | Java's |
   | GraalVM Community | `graalvm-community` | `graalce` | `graalvm-community` | — | Java's |
   | Mandrel | — | `mandrel` | `mandrel` | — | **The product's** |
   | GraalVM before its releases took the number of the JDK | — | — | `graalvm` | — | **The product's** |

   The source of each name is that of its column, read on 2026-12-27:

   - **`distribution`:** the README of `actions/setup-java`. The three `adopt` names are in the README of its version 5;
     version 6 removed them.
   - **SDKMAN suffix:** SDKMAN's list of Java versions. `dragonwell` and `albba` are not in that list today; they come from
     the guide "Advanced usage" of `setup-java`, which lists the suffixes that the action reads.
   - **Prefix:** the release list of the asdf plugin for Java (`halcyon/asdf-java`).
   - **`JvmVendorSpec`:** Gradle's API page of that class. `ORACLE`, `IBM`, `BELLSOFT`, `GRAAL_VM`, `APPLE` and
     `HEWLETT_PACKARD` name a company or a product with more than one build. The row names them as they stand.

   - **Number in the text:** "Java's" says that the first number beside the suffix or the prefix is the Java line. The
     numbers after it can be the vendor's own, as in `zulu-17.62.17` or `25.6.5.1-graalce`. Sources: the names of the
     files in the data of `asdf-java`, SDKMAN's list, and the releases of GraalVM Community, whose latest one is
     "graal 25.6.5.1, jdk 25.0.5.1". "The product's" says that the number does not name the Java line: BellSoft's release
     list says that NIK 23.1.13+1 holds Java 21.0.13. The `java-version` of a setup step is Java's version for every
     `distribution`, also for `liberica-nik`, by the guide "Advanced usage" of `setup-java`.

   **When a version text names a line** (built in slice 1). A version text names a Java line only when it has no vendor's
   name, or a name of the table whose number is Java's. Any other name, also one that the table does not have, gives no
   line: the declaration is `unsupported_syntax`, with its place and its text as it stands, and its row is `unknown`
   when nothing else names a line. A measured release with such a name is refused. A word of the version or of its
   packaging is no name: `ea`, `LTS`, a build of digits such as `b10`, `fx` and `crac` after the number. Every other
   word is treated as a name, also one that is joined to the digits of a build. *Why the rule and not a longer list:*
   products are added, and a number that is read wrongly makes a supported Java `eol` and the raise `required`. A name
   that is missing here can only make a row `unknown`. From slice 2 on a listed name also gives the vendor, also when its
   number is the product's.

   A `distribution` or a `JvmVendorSpec` constant that is not in the table is named as it stands, with "no schedule
   known". Its line comes from an input of its own, so it is read.
4. **A package that the image installs,** in a Dockerfile `RUN` line of `apt-get`, `apk`, `dnf`, `yum` or `microdnf`.
   The package name gives the vendor, never the manager. The list is closed:

   | Package name | Vendor | Line | Source, read on 2026-12-27 |
   |---|---|---|---|
   | `openjdk-<n>-jdk`, `openjdk-<n>-jre`, also with `-headless` | The distribution | `<n>` | Debian's package tracker, `openjdk-17`; Ubuntu's page of `openjdk-17-jre` for 22.04 |
   | `openjdk<n>`, `openjdk<n>-jdk`, `openjdk<n>-jre`, `openjdk<n>-jre-headless`; `openjdk8-jre-base` | The distribution | `<n>`; 8 | Alpine's package list for 3.22 |
   | `java-<n>-openjdk`, also with `-devel` or `-headless`; `java-1.8.0-openjdk` in the same forms | The distribution | `<n>`; 8 | The package sources of CentOS Stream 9. Red Hat's own guide could not be read |
   | `default-jdk`, `default-jre`, also with `-headless` | The distribution | None: the name has no number | Debian's package tracker, `java-common` |
   | `temurin-<n>-jdk`, `temurin-<n>-jre` | Temurin | `<n>` | Adoptium's page on Linux packages |
   | `java-<n>-amazon-corretto`, also with `-jdk`, `-devel` or `-headless`; `java-1.8.0-amazon-corretto`, also with `-jdk` or `-devel` | Corretto | `<n>`; 8 | Amazon's Corretto guides for 21 and 8, "Linux" and "Amazon Linux" |

   A version after the name, such as `=17.0.9`, is not read. Two lines in one stage give no line, with a limit. Two
   vendors in one stage give no vendor. Every other form is unknown and is not extended in review.
5. **The image's own record, from its registry. Off by default.** *Owner, 2026-12-27.* The option `--image-records` of
   `audit run` turns it on (specified, not built). Nothing in the audited repository turns it on, also no entry of
   `.zazzles/settings.yaml`: the project that is audited must not decide that Audit calls a host. The saved run records
   the option, as it does for the other optional requests. This is the one new network request. With the option:

   - **Which image.** Only the base image of the final stage of a Dockerfile that belongs to a Java project, when steps
     1 and 4 know neither the image nor a package. No Compose service and no workflow container is asked for.
   - **Which hosts.** Only the public registries of a closed list, saved as data: for each one its host, its token
     address, the addresses it redirects to, and the page that documents them. Docker Hub is the first entry. No other
     host is asked, and the limit on the `project` row says so. A redirect or a token address outside the list of that
     registry is not followed.
   - **What is sent.** The image reference as the file states it, and the token scope for it. Audit uses no account and
     reads no saved login. A name without a host is a Docker Hub name, so a private image that is written without its
     host is asked for there too. The help of the option and the user page say this.
   - **How much.** One run asks for at most 20 different images. The rest are named in a limit.
   - **What is read.** The image's configuration: the declared environment (`JAVA_VERSION`, `JAVA_HOME`) and a vendor
     label. For an image with several platforms it is the platform of the `FROM` line, and `linux/amd64` without one.
     The saved answer names the platform. A record that names Java gives the image a row of its own.
   - **When the registry refuses.** An answer 401 that names the token address of the list is followed once, for an
     anonymous token. A refusal after that means "needs credentials", and Audit stops there.
   - **When it fails in another way.** Any other answer, such as 404 or 429, a timeout, an answer that cannot be read and
     one over 4 MiB give no row and a limit with the reason. Nothing is repeated for a 429.

   `--offline` skips the request. The answer is saved in the bundle. *Why off by default:* it is the only place where
   Audit calls a host because of a name in the audited repository. A default run sends no image name anywhere.
6. **Nothing answered:** the vendor is "not found", and the row lists where Audit looked.

**A distribution's own OpenJDK package** (step 4). The vendor is the distribution, by name, and the line is `<n>`. The
name comes from a `FROM` line with the distribution's own image. That list is closed too: on Docker Hub `debian`, `ubuntu`,
`alpine`, `fedora`, `rockylinux`, `almalinux`, `oraclelinux`, `amazonlinux`, `centos` and `redhat/ubi<release>`; under
`registry.access.redhat.com`, `ubi<release>`, also with `-minimal`, `-init` or `-micro`, and `ubi<release>/ubi`, also with
`-minimal`. The source is the page of each on Docker Hub and Red Hat's container catalog. The `ubi` names mean Red Hat.
On any other image the row says "a distribution's package" and that the files do not name the distribution.
Its end is not worked out: the row has the
status of a vendor without a schedule (D-4, `upstream_only`) and says that the end depends on the distribution. Where
the image section knows the release, the row links that entry. This holds also when the snapshot has a schedule for a
vendor of that name, such as Red Hat; the row then links that vendor's page and takes no date from it.
Example: verademo installs `openjdk-8-jdk-headless` on
`mariadb:10.6.2`. The row has line 8, "a distribution's package", and is `supported` with `upstream_only`. A comment in
that Dockerfile says "Ubuntu 20.04"; a comment is no evidence. *Why no date:* the end of the release is not the end of
its Java. Red Hat ends a Java line on a date of its own, and Alpine keeps some Java packages in a part that ends before
the release. A row would say `supported` for a Java that its publisher has ended. PHP or Python from a distribution's
package gives no row today, so a date for such packages is one change for every runtime, later.

A vendor that is named and has no schedule in the snapshot is reported by name with "no schedule known". No list has
to be complete for the result to be right. *Why this order:* the files of the project are evidence that a replay has;
a request is evidence only once it is saved.

### The status rule (D-4)

**D-4. The status rule.** The schedule snapshot gets Java in two parts: the upstream state of each line, and for each
vendor that has a published roadmap, the end date of each line. The first row that fits decides.

| What is known | Status |
|---|---|
| The line is not long-term, and the snapshot has the release date of the next feature release | `eol` from six months after its own release, for every vendor. This is OpenJDK's release model, and it does not depend on the lagging list (finding 1) |
| Such a line before that date | `supported`, with the reason `upstream_only` |
| A long-term line, the vendor is known and states when the line ends | The vendor's date decides: `supported`, `ending` within a year of it, `eol` after it. The row says that the date is the vendor's |
| A long-term line, the vendor is known and gives its date as "at least" | `supported` until the date, never `ending` (owner, 2026-12-27): the vendor promised no end. After it `unknown`, with the reason `vendor_minimum_passed`, until the page is read again: "at least" does not say that fixes stop then. The row has the date and says "at least" |
| Upstream has retired or archived the line, and no vendor's date decides | `eol` |
| A long-term line that upstream maintains, the vendor not found, without a schedule or a distribution, or a row that has no vendor | `supported`, with the reason `upstream_only`: OpenJDK maintains the line, and the end depends on the vendor. Never `ending` |
| Line 8 | As any long-term line. Its upstream state comes from the JDK 8 Updates project, read from a source that states activity (halt condition 2) |
| No line could be read | `unknown`, with the existing reasons |

A line before 9 counts as long-term here, because OpenJDK's six-month releases began after it.

*Why upstream is the base:* the lifecycle rule "upstream schedules only" holds for every runtime, and it gives one fact
for every vendor. *Why a vendor's date may override it:* for Java the vendor is the publisher of the build that runs,
and upstream publishes no dates. This is the one place where Java departs from "upstream only"; the lifecycle page
says so in its Java section.

### The sources of the schedule (D-5)

**D-5. The schedule's sources.** OpenJDK's two pages, the Adoptium support page, and the roadmap pages of the vendors in
the image table, each committed as a transcription with its digest and retrieval date, as PHP's pages are. The
generator (`runtime_snapshot_generate.go`) gets a Java case. A date that only `endoflife.date` has is not entered.
The dates in section 2 are what was read on one day; the snapshot is built from the pages, not from this table.

### The target (D-6)

**D-6. The target.** The suggested line is the newest long-term line that the vendor of the row supports, or that
upstream maintains when the vendor is not found or has no schedule; the fallback is the earliest such line with at least
twelve months of support where a date is known, and there is none without a date. A row whose line is not known has no
target. For a distribution's own package the target is a line of upstream only. The row says that the distribution
release may have no package for it, and that the base image may have to be raised first; Audit checks neither.
Audit does not check whether the project's packages run on it: that is the planner's
part (the Java level of a step) and the Agent's trial. The row says so. *Why:* the existing target rule, without a
claim that nothing here can support.

### What is saved (D-7)

**D-7. What is saved.** The declarations, the vendor with its source, the option `--image-records`, any registry answer,
and the schedule snapshot go into the bundle as the other runtimes' do. A replay asks nothing.

### The link in every row (D-8)

**D-8. Every Java row links its source.** *Owner, 2026-12-26.* The row in `report.html`, `digest.md` and `findings.json`
names the page that states the support of that line, and the date on which the snapshot read it: the vendor's roadmap
where the vendor's date decides, and otherwise the page of OpenJDK that the state rests on: the list of update releases
or its archive, the page of the line's own project (7 and 8), or the page with the release dates when the six-month rule
ends the line. A row whose vendor was not found links OpenJDK's page and says that no vendor's page was read. *Why:* a
vendor can extend or end a line after the snapshot, and the reader must be able to check the state today with one
click.

### Who decides the raise (D-9)

**D-9. Who decides the raise.** Audit states the line, the vendor, the status and a suggested line. Whether the runtime
is raised, and to which line, is the owner's decision, answered as
[How the owner answers a decision](../../agent/owner-decisions.md) says: a standing default in the project's
preferences, the pull request of the plan, or the conversation. It is the same entry, "Runtime raise", for every
runtime. *Why:* one rule for every language, and a record of who allowed the raise.

### A vendor that is not known (D-10)

**D-10. A row whose vendor is not known says so in the digest.** *Owner, 2026-12-27.* The run conditions of
`digest.md` say for a Java row that the vendor is not known. In slice 1 that is "vendor not read" in the Java condition
of every Java project, because Audit does not look for the vendor yet. From slice 2 on it is "the vendor was not found"
where Audit looked and found none. *Why:* a reader should know that nobody checked the build that runs.

## 5. Scope

Three slices, each a pull request of its own, in this order. Each leaves Audit correct without the next.

| Slice | What it adds | What it leaves |
|---|---|---|
| **1. The line and the upstream state** | `java` in the schedule snapshot from OpenJDK's pages and the release dates; D-2's `project`, `local` and `ci` sources; D-4 without vendors; the rows in the reports; `audit query runtime` | The vendor is "not read" in every row. No `ending` |
| **2. The vendor from the project's files, and vendor schedules** | The images of D-2; D-3, steps 1 to 4, with their closed tables; the vendors' schedules in the snapshot; D-4 in full; the target of D-6 | No request to a registry |
| **3. The image's record from its registry** | D-3, step 5: the option `--image-records`, the closed list of registries, the saved answer, `--offline`, and the limits for a host that is not listed and for a registry that needs credentials | — |

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| 1 | `audit-37h-java-line` | `audit-java-runtime-support` until it merges, then `stage` | 56, measured on draft [#803](https://github.com/zazzcode/zazzles/pull/803) | This specification | Criteria 1 to 7, 18 and 31; a bundle without Java replays unchanged |
| 2 | `audit-37h-java-vendor` | `audit-37h-java-line` until it merges, then `stage` | 45 | The Java rows and the snapshot of slice 1 | Criteria 8 to 12 and 18 to 26; a bundle of slice 1 replays unchanged |
| 3 | `audit-37h-java-registry` | `audit-37h-java-vendor` until it merges, then `stage` | 30 | The image rows of slice 2 | Criteria 13, 14 and 27 to 30; a run without the option makes no new request |

Criteria 15 to 17 hold for each slice. Slice 1 owns the fields of a Java row in the schemas; slices 2 and 3 add values
and optional fields, and older bundles stay valid. The estimates are plans. A slice that reaches `warn_files_per_pr` of
[the size limits](../../../standards/pr-slices.md) plans its split.

**Files that slices 2 and 3 plan to change.** The diff may touch `audit/`, `docs/`, the tests in `agent/cli/`, the root
`README.md` and `.zazz/specifications/`, and nothing else.

| Path | Slice | Change | Reason |
|---|---:|---|---|
| `audit/internal/freshness/runtime-schedules.json`, `runtime_snapshot.go`, `runtime_snapshot_generate.go`, `runtime_schedule.go` | 2 | Modified | The vendors' schedules, the status rule of D-4, and the vendor of each name in the list of slice 1 (D-3, step 3) |
| `audit/internal/lifecycle/java-images.json` | 2 | New | The tables of images, `distribution` names and packages (D-3, steps 1, 2 and 4) |
| `audit/internal/lifecycle/containers.go`, `java.go`, `derive.go`, `validate.go` | 2, 3 | Modified | The vendor of each row, the image rows and the target |
| `audit/internal/platform/discover_docker.go` | 2 | Modified | The package names in a `RUN` line |
| `audit/internal/platform/discover_yaml.go` | 2 | Modified | The `distribution` of a setup step |
| `audit/internal/imagerecord/` | 3 | New | The registry request and its closed list of registries |
| `audit/cli/run.go`, `runtimes.go`, `audit/internal/model/run_record.go` | 3 | Modified | The option and its record |
| `audit/internal/model/runtimes.go`, `audit/internal/digest/`, `audit/internal/report/`, `audit/schema/` and its mirrors | 2, 3 | Modified | The new facts in the rows and the reports |
| `docs/audit/java.md`, `reference/rules/lifecycle.md`, `reference/commands.md`, `advisory-sources.md`, `findings-schema.md` | 2, 3 | Modified | What the reader sees, and what leaves the machine |
| Tests beside each package, and `agent/cli/` | 2, 3 | New and modified | The criteria |

**Branches on Java that slices 2 and 3 plan to add to shared code.** The pull request of each slice corrects this list.

| Branch | Slice | Why the shared code makes the choice | What stays the same | Ends with |
|---|---:|---|---|---|
| The image tables name Java for a repository | 2 | A Java image is named after its vendor and not after the runtime, as `node` is, and one table must hold the vendor too | The stages, environments and contexts of an image row | — |
| Package names in a `RUN` line are read for Java only | 2 | A Java from a distribution is ordinary, and the other runtimes give no row for one today. The owner allows this as a deferral (2026-12-27): a Node.js, Python or PHP from a package stays without a row until then, as today | How a Dockerfile is walked | One shared reader of installed packages for every runtime |
| A vendor's date goes before the upstream state | 2 | Upstream gives no dates. The branch asks whether the row has a vendor with a schedule, not for the runtime | The statuses, and the rule for a line without a vendor | — |
| A target without a vendor's schedule comes from the upstream state | 2 | The shared target needs end dates, and upstream gives none for Java | The choice of the newest line, and the twelve months of the fallback | — |
| Only a Dockerfile of a Java project leads to a registry request | 3 | Only for Java does the publisher of a build change the end date | No other runtime makes the request | — |

**In scope for all:** the user documentation in `docs/audit/` (the lifecycle and runtime rule pages, `java.md`, the
findings schema page), the schemas and their mirrors, and the fixtures that the tests need.

**Out of scope:** whether the installed build has the latest quarterly patch (it needs OpenJDK's advisories page and is
a specification of its own); the Java that a package needs, and the row "raise Java first" of a plan (the planner);
Kotlin, Scala and Android levels; an application server's Java; a paid support contract, which no file states; any
text under `agent/assets/`.

## 6. Acceptance criteria

Each names the slice. Tests set the assessment time and the registry's answers; none reads the clock or the network.

| # | Slice | Criterion | Evidence |
|---:|---:|---|---|
| 1 | 1 | A Maven project that states only `maven.compiler.release` 8 has one `java` row, environment `project`, line 8, status `supported`, reason `upstream_only`, vendor "not read" | A test on a project of its own, and the row in `findings.json` |
| 2 | 1 | A line that is not long-term is `eol` from six months after its own release, once the next feature release is out, though the upstream page lists it as active; the day before it is `supported` | A test with line 26 on both sides of the date, and with line 27 before its date |
| 3 | 1 | A line that upstream retired is `eol`; a line that the snapshot does not have is `unknown` | Two tests |
| 4 | 1 | `1.8`, `8` and `8.0` give line 8; a property that cannot be resolved, a Gradle expression and `latest` state no line, each with its reason | A table test with other names than the samples use |
| 5 | 1 | A workflow with `actions/setup-java` and a matrix of 17 and 21 gives a `ci` row with both lines, never a conflict | A test |
| 6 | 1 | A replay of the bundle without a network gives the same runtime rows with a later clock, and equal bytes at the clock of the run. A report states the time at which it was written, so its bytes differ at another clock | A replay test |
| 7 | 1 | The runtime rows and reports of an npm, Python and PHP project do not change | The existing golden files, unchanged |
| 8 | 2 | `eclipse-temurin:21-jre` gives vendor Temurin, line 21, from the image name; the same line from `amazoncorretto:21` gives another vendor and that vendor's date | A test for each, and one with a repository that the table does not have |
| 9 | 2 | A Dockerfile that installs `openjdk-8-jdk` on `debian:12` gives line 8, the vendor Debian, `supported` with `upstream_only`, and says that the end depends on the distribution. On `mariadb:10.6.2` the row says "a distribution's package" and names no distribution, also when a comment does. `java-17-openjdk` on `registry.access.redhat.com/ubi9` names Red Hat, links Red Hat's page when the snapshot has a schedule for it, and has no date from it | A test for each, also with `apk add openjdk17` on `alpine:3.22` and `openjdk-17-jre` on `ubuntu:22.04` |
| 10 | 2 | A long-term line whose end the row's vendor states is `eol` after it though upstream maintains the line; within a year of the vendor's date it is `ending`; the row names the vendor's page as the source. A long-term line that upstream has retired is `supported` while its vendor states a later end | A test with times before, near and after one date, and one with a retired line |
| 11 | 2 | Two environments with two vendors give two rows, each with its own status. A job whose container and setup step name two vendors gives one row with the most severe status and both vendors, each with its line, also when both name the same line | Three tests; the last with `eclipse-temurin:17` as the container and `zulu` 17 in the setup step |
| 12 | 2 | A vendor that is named and has no schedule is reported by name, status as for "vendor not found" | A test |
| 13 | 3 | With `--image-records`, an image whose name is in no table gets its row, vendor and line from the saved registry answer, also when the registry first answers 401 with its token address, and for an image with several platforms. With `--offline`, and for a registry that refuses after the token, there is no such row, and the `project` row has a limit with the reason. The same holds for 404, 429, a timeout, an answer that cannot be read and one over the size limit; a 429 is not repeated. Of 21 different images, one is not asked for and is named in a limit | Tests against a local registry stub; a table test for the failures |
| 14 | 3 | The requests hold the image reference as the file states it, the token scope for it, and nothing else of the project | A test that records the requests of the stub |
| 15 | all | Every `java` row has the URL of the page that its status rests on and the date it was read; a row with a vendor's date links that vendor's page, and no row links a third party | A test over the rows of criteria 1, 8 and 10, and the link in `report.html` |
| 16 | all | Each rule's test fails when the rule is taken out | The pull request shows it for every reading and status rule of the slice |
| 17 | all | The verademo sample (`pom.xml` without a stated level under a Spring Boot 2.3 parent, a Dockerfile that installs `openjdk-8-jdk`, a pipeline with JDK 1.8) gives rows that a person can check against its files | The rows, saved under `<container>/_test-findings/` and quoted in the pull request |
| 18 | 1, 2 | `remediate coverage` gives this `runtime_layer.state` for a Java project whose other rows are `supported`: `required` for an `eol` pipeline line, toolchain, version file or measured release, and from slice 2 on for an `eol` image row and for an `ending` toolchain, version file, pipeline line or image row; `unverified` for an `eol` compiler level alone; `unverified` for an `unknown` row, also one with `vendor_minimum_passed`; `none` when every row is `supported`. Today an `unknown` row gives `unverified` also beside a measured release that is `supported`; issue #830 decides whether that stays, and this criterion follows the decision | Slice 1: the runs recorded in pull request #803 and in issue #830, for all rows `supported`, a compiler level alone, a pipeline line and an `unknown` row. The other cases come with the table test of slice 2, in `agent/cli/` over saved bundles |
| 19 | 2 | A compiler level 11 beside an `eclipse-temurin:21-jre` image: the `project` row names no vendor, has no vendor's date and says that a compiler level names none; the image row has Temurin's date. A Gradle toolchain with `languageVersion` 17 and `vendor = JvmVendorSpec.ADOPTIUM` gives the `project` row Temurin and its date; with `JvmVendorSpec.matching("x")` the row names no vendor and says that the form is not read | A test for each |
| 20 | 2 | A Java image gives a `build` row as an earlier stage, a `runtime` row as the final stage and as a Compose service, and a `ci` row as a workflow container. `maven:3.9-eclipse-temurin-21` as the final stage gives no image row and a limit that names the file; `postgres:16` in Compose gives neither | A table test |
| 21 | 2 | Every form in the two tables of D-3 gives its vendor and its line. `temurin-21-jdk` gives Temurin under each manager. `default-jdk` and two packages with two lines give no line. A name that is not listed gives nothing. A final stage `FROM base` has the image and the packages of the earlier stage `base` | A table test over the data, one with names that are not listed, and one with a package installed in the earlier stage |
| 22 | 2 | The `distribution` input of `actions/setup-java` gives the vendor of that `ci` row and of no other row, for every name in the table of D-3. `jdkfile` and an expression give none. A matrix of two distributions gives both | A test with two jobs and two distributions, and a table test over the data |
| 23 | 2 | An SDKMAN suffix, and a prefix in `.tool-versions` or `.java-version`, gives the vendor of the `local` row, for every name in the table of D-3, also for one whose number is the product's; that one still names no line. A name that the table does not have gives no vendor and no line, and the row shows the text as it stands | A table test over the data, and one for a name that is not listed |
| 24 | 2 | Before a date that the vendor gives as "at least", also in the last year, the row is `supported` and never `ending`. After it the row is `unknown` with `vendor_minimum_passed`, never `eol` | A test a day after the date, a day before it and half a year before it |
| 25 | 2 | The target is the newest long-term line that the row's vendor supports, and the one that upstream maintains without a vendor's schedule. The fallback has at least twelve months, and there is none without a date. A row without a line has no target. A distribution's row says that the base image may have to be raised first | A table test |
| 26 | 2 | A replay of a bundle with vendors gives the same rows with a later clock and no network | A replay test |
| 27 | 3 | A run without `--image-records` makes no registry request, also when `.zazzles/settings.yaml` of the project has an entry of that name. The saved run records whether the option was given | A test that counts the requests of the stub |
| 28 | 3 | With the option, an image on an IP address, on `localhost`, on a host with a port and on a host that is not listed gives no request, and the limit says so. A redirect and a token address outside the list are not followed | A table test that counts the requests |
| 29 | 3 | With the option, only the base image of the final stage of a Dockerfile of a Java project is asked for: not an earlier stage, a Compose service, a workflow container or a Dockerfile of a Node.js project | A test that records the requests |
| 30 | 3 | A replay of a bundle with a saved registry answer gives the same rows and asks nothing | A replay test |
| 31 | 1 | A version text with a listed name whose number is Java's gives its line: `21.0.13.1+2-tem`, `corretto-17.0.9.8.1`. A listed name whose number is the product's gives none: `23.1.13.1+1-nik`, `24.2.0.0-mandrel`, `graalvm-19.0.0`. A name that is not listed gives none. In a version file each of these is `unsupported_syntax` with its file and line, the row is `unknown` and never `eol`, and a measured release with such a name is refused | A table test over every listed name, a test of the row from a version file, and one of the measured release |

## 7. Halt conditions

Stop and ask the owner when one of these is true.

1. A third special case is needed to read a line or a vendor from one more ordinary form. Then accept only the forms
   that are read, and report the rest as `unknown`.
2. No page of OpenJDK states whether line 8 is maintained. Then line 8's upstream state is `unknown` in the snapshot,
   and the row depends on the vendor alone.
3. A vendor's roadmap cannot be transcribed to dates without a judgment, such as "paid support only" or two dates for
   two kinds of customers. Then that vendor has no schedule in the snapshot, and the row names it.
4. The registry request of slice 3 needs an account, a token scope for more than reading the one image, or more than one
   anonymous token and three reads (index, manifest, configuration) for one image. A first try that is refused, and a
   redirect inside the list, count with the read that they belong to.
5. The existing golden files of another ecosystem change.

## 8. Where shared code branches on Java

Slice 1 adds these branches to code that every runtime shares. Each row says why the shared code makes the choice and
what stays the same. A row with an end is temporary. Lists that only register Java (the runtime of an ecosystem, the
names of `--runtime`, the setup actions, the runtimes of a snapshot, the label "Java") are not branches and are not
listed.

| Kind | Place | What it does for Java | Why here, and what stays the same | Ends with |
|---|---|---|---|---|
| Routes to a reader | `lifecycle.Discover` | Calls the Java reader for a Maven or Gradle project | Each runtime has its reader; the records it fills are the shared ones | — |
| Routes to a reader | `lifecycle.versionText`, `freshness.LineKey`, `lifecycle.normalizeText` | Ask `freshness.JavaLine` how a text names a line. `normalizeText` picks the Java reader by the source of a saved declaration, such as `maven_compiler` | Java writes versions in its own way (`1.8`, `8u292`, a vendor before or after). One function owns the mapping, with the one list of names whose number is Java's (D-3, step 3); beside any other name it gives no line. Both callers use it | — |
| Routes to a reader | `cli.exactRelease` | Checks a measured Java release with `JavaLine`, not as a semantic version. A release with a name that is not in the list is refused | What `java -version` prints is no semantic version. The record and the row are the shared ones | — |
| Reads one form, ended | `platform.readSetupSteps` | Kept several versions of one `java-version` apart | `setup-java` takes several lines. The same loss of line breaks existed for `node-version` and `python-version`. The rows of Java are the same as before | Done on 2026-12-29: [03f-1](../../initiatives/audit-remediation-planner/03f-runtime-sources.md#repaired-after-the-first-review) keeps them apart for every runtime, and the branch is gone |
| Checks data | `Snapshot.Validate` and its helpers | A snapshot without Java is valid; a Java line is a whole number, has an upstream state and a page, and may lack an end date; lines have no gap from the oldest | The schedule of Java has another shape than the others: OpenJDK states a state and no date. Older bundles hold no Java. The checks of the other runtimes are unchanged | — |
| Decides, by data | `freshness.lineStatus` | A line with an upstream state gets its status from that state and is never `ending`: `supported` with `upstream_only` while OpenJDK maintains it and no end date of the six-month rule has passed; `eol` with `not_long_term` after that date; `eol` with `upstream_retired` when it is retired, whatever its date; `unknown` with `upstream_unknown` when no page of OpenJDK states its state and no end date has passed | The branch asks for the field, not for the runtime. Only Java's schedule has the field. A line without the field follows the shared rule | Vendor dates (slice 2) add `ending` |
| Adds a fact | `lifecycle.derive` | Every Java `project` row has the limit `image_java_not_read` beside the shared limits | Images are not read for Java yet; the row must say so. No shared limit is replaced | Slice 2 |
| Adds a fact, defers a capability | `lifecycle.deriveRow` | A Java row gets `vendor` and `sources`, and no suggested line | The suggested line depends on the vendor (D-6). The status rule is the shared one | Slice 2 |
| Owner's exception in presentation | `RuntimeRow.OpenLevel`, used by the digest and the summary | Says for a Java row that a level is not known beside a known one | Owner, 2026-12-27: for Java alone for now. The status is the shared one for every runtime | The decision on mixed evidence for every runtime |
| Decides a limit | `platform.DiscoverRuntimes` with `lifecycle.Discover` | An Azure pipeline has a byte budget of its own. One that is too large or cannot be read gives no platform limit and, for a Java project only, `runtime_declaration_unreadable:<file>` | The pipeline is read for Java only, so a project without Java must not change (criterion 7). The limit's name and meaning are the shared ones | A shared reader of pipelines for every runtime |
| Reads one form | `lifecycle.versionFile` | A `.sdkmanrc` or `.tool-versions` that names no Java does not end the walk up | These files list several tools and are read for Java only | A shared reader that takes the tool's name |
| Checks saved data | `lifecycle.openLevel` | A saved `maven_compiler` declaration may name no line though its text is a plain level | The text alone does not say that a parent was not read or that a part of Maven that is not followed can decide; the kind and the limit say it. Every other source is checked as before | — |
| Routes to a reader | `cli.captureRuntimes` | Reads the Maven levels before `lifecycle.Discover` | The Maven reader needs the files and parents of the resolution, which the command holds | — |
| Adds text | `digest.javaCondition`, `report.RuntimeAvailability`, `report.attentionRow`, `report.newRuntimeSection` and `report.html` | The lines, the vendor and the pages of a Java row; another sentence on what is not built when the bundle has Java rows | D-8: every Java row links its source. The texts of the other runtimes do not change | The vendor slices change the sentence |
| Reads older bundles | `lifecycle.RuntimeOf`, used by `lifecycle.Discover`, `cli.captureRuntimes` and `cli.lifecycleProjects` | A project whose runtime the snapshot does not list gets no lifecycle rows | The branch asks for the schedule, not for the runtime. Only Java can be missing from a valid snapshot. The other runtimes are always listed, so nothing changes for them | — |
| Names the source | `lifecycle.setupSteps` | A step with `AzureTask` is recorded as `azure_task` with `inputs.<name>`, not as `setup_java` with `with.<name>` | Only the Java reader of Azure pipelines sets the flag. The environment, the binding and the reading of the value are the shared ones | A shared reader of pipelines for every runtime |
| Builds the data | `freshness.GenerateSnapshot` with `javaLines` | Gives a line that is not long-term an end date six months after its release, once the next line is out, and chooses the page of the line | OpenJDK publishes a release model and no end dates, so the date is worked out from the model (D-4, D-5). It runs when the snapshot is built, never in an audit | — |
| Reads older bundles | `report.runtimeRecorded` | A Java project counts for the lifecycle views only when its bundle has Java rows | Lifecycle capture began before Java was on the schedule. Other runtimes are unchanged | — |
