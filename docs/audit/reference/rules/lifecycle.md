# Runtime lifecycle rules

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Check runtime support](../../guides/maintenance.md) · [Runtime baseline](runtime.md)

## Runtime lifecycle

For every recognized npm, pnpm, Yarn, Python, PHP, Maven and Gradle project, Audit reads the runtime declarations
below and states the support status of each line they name, at the assessment instant and on the
schedule snapshot saved in `raw/run.json`. It runs nothing to read them: no package manager,
interpreter, build hook or plugin, and no network request. Each file is a regular file inside
the target, at most 1 MiB, read without following a symlink. A file that fails those checks is
the limit `runtime_declaration_unreadable:<file>`, never a guessed line. Declared text is
cleaned before it is read: nonprinting runes, such as a byte order mark or a zero-width space,
and local paths are removed. Text still longer than 256 bytes is cut, states no line and carries
`declaration_oversized`.

| Runtime | Source | Declaration | Environment |
|---|---|---|---|
| Node | `engines` | `package.json` `engines.node` | `project` |
| Node | `nvmrc`, `node_version_file` | `.nvmrc`, `.node-version` | `local` |
| Python | `requires_python`, `poetry_python` | `pyproject.toml` `project.requires-python`, `tool.poetry.dependencies.python` | `project` |
| Python | `python_version_file` | `.python-version`, each line | `local` |
| Python | `lock_requires_python`, `environment_marker` | `uv.lock`, `poetry.lock`, `pdm.lock`, `pylock.toml`, `Pipfile.lock`; `tool.uv.environments` | `lock` |
| Python | `detector_interpreter` | The interpreter pip-audit ran under | `audit_tool` |
| PHP | `composer_require` | `composer.json` `require.php` | `project` |
| PHP | `composer_platform`, `lock_platform_override` | `config.platform.php`, `composer.lock` `platform-overrides.php` | `platform` |
| PHP | `php_version_file` | `.php-version` | `local` |
| Java | `maven_compiler` | The compiler level of each `pom.xml` of the project: `release`, `target` or `source` of the compiler plugin, and the `maven.compiler.*` properties | `project` |
| Java | `gradle_toolchain`, `gradle_compatibility` | Literals in the project's `build.gradle` or `build.gradle.kts`, in [the places that Audit reads](#the-java-line): the `languageVersion` of the toolchain, `sourceCompatibility`, `targetCompatibility` | `project` |
| Java | `java_version_file`, `sdkmanrc`, `tool_versions` | `.java-version`, `java=` in `.sdkmanrc`, `java` in `.tool-versions` | `local` |
| Java | `azure_task` | `jdkVersionOption` of a Maven or Gradle task in an `azure-pipelines*.yml` file | `ci` |
| All | `setup_node`, `setup_python`, `setup_php`, `setup_java` | GitHub Actions setup step: a literal, a finite `matrix` list or a `*-version-file` input. The case of the action's name does not matter. Several versions, or none, name no line | `ci` |
| All | `container_stage` | An image whose name ends in `node`, `python` or `php`, in a Dockerfile stage, a Compose service without `build` or a workflow container. Only [the official image](runtime.md#the-runtime-of-a-project) names a line | `build`, `runtime`, `ci` |
| All | `runtime_evidence` | A `--runtime-evidence` or `--php-runtime-evidence` record | `observed:<environment>` |

- **Rows.** `findings.runtimes.summary` has one row per project, runtime, environment and
  context, and a `project` row for every recognized project. A context separates deployables:
  `<workflow>#<job>` in CI, the Dockerfile or `<compose file>#<service>` for images. Separate jobs
  or Dockerfiles are separate rows, never a conflict.
- **Status.** Within a row an exact release or line governs, and floors and ranges are listed
  only. Without one, the lowest line each floor or range admits governs. The row shows every
  governing line and the most severe status: `eol`, then `ending`, `unknown`, `supported`.
  `conflict` marks two single-valued declarations that name different lines in one row, such as
  `.nvmrc` 18 and `.node-version` 20, or a `config.platform.php` 8.1.27 and a lock override
  8.2.0. Only exact releases and lines are single-valued: floors, ranges, a CI matrix and several
  lock targets are never a conflict, and no row picks the newest declaration.
- **Bindings.** A file in the project directory binds `direct`; an ancestor's `.nvmrc`,
  `.node-version`, `engines.node`, `.python-version` or `.php-version` binds `inherited`. The
  Node pin walk matches Node binding: a directory whose pins name no exact release, such as
  `lts/*`, `20` or two pins that disagree, is kept and passed, and the nearest exact pin above
  it is read too. That is for this table only. The version of a plan comes from
  [the nearest directory with a version file](runtime.md#the-runtime-of-a-project). A
  repository workflow, an image file above the project or a file reference binds `indirect`. A
  measured release binds `observed`, and the auditor's own interpreter `detector`, which never
  governs a row.
- **The version of the plan.** Several of these declarations can name a version. Which one a plan uses follows from
  [one order for every language](runtime.md#the-runtime-of-a-project).
- **Names that stand for something.** For `FROM base`, where `base` is an earlier stage, `resolves_to` is the image of that stage.
  For a matrix key with one version it is that version.
- **No guessed line.** A floating alias (`lts/*`, `python:3`, `php:8`, `latest`), a disabled
  platform (`config.platform.php: false`), a file reference, an unresolved variable or a
  `matrix.include`-only key states no line, so its row is `unknown`. A matrix list that
  `matrix.include` entries extend keeps its listed lines with `matrix_include_unsupported`,
  because the included values are not read. So does a list beside an `include` that is an expression. `pypy3.10` is
  `unsupported_implementation`. A distribution image such as `ubuntu:24.04` yields no line, and a
  distribution suffix such as `-slim-bookworm` never changes the upstream line's status.
- **Upstream schedules only.** The status is the upstream project's schedule. A distribution or
  vendor that backports fixes to an end-of-life line is not modeled. Java rows say this in
  `vendor`; see [the Java line](#the-java-line).
- **No line to move to.** A row states only the support of the lines that are declared. Which line comes next also
  depends on the locked packages, so only the runtime baseline names [the target](runtime.md#runtime-target).
- **Coverage limits.** `deployment_unobserved` marks a project without a `runtime` or
  `observed:*` row. `runtime_declaration_unreadable:<file>` also names a Dockerfile, a Compose file or a GitHub workflow that is too
  large, is a link or cannot be read in full, for example because of
  [a YAML alias in a workflow or an image whose name is a variable](runtime.md#the-runtime-of-a-project), and a `package.json` whose `engines.node`
  cannot be read. After 100 such names, and for a file whose name cannot be saved, the limit is
  `runtime_discovery_limit`, as when the search for files stopped early. `runtime_declaration_cap` stops at 2,000 declarations, and
  `runtime_project_excluded:<dir>` names a project `--ecosystems` excluded.
- **Setup steps.** Several versions in one step, one on each line, stay apart with a space: `3.9 3.10`. That is no
  single version, so the kind is `unsupported_syntax`. For Node, PHP and Python a step without a version that Audit can read has a
  row too, with an empty text and the field `uses`. Its version is not known.
- **Measured releases.** `--runtime-evidence FILE` (repeatable, at most 100 files of 32 KiB)
  records one measured release:
  ``{"schema": "zazzles.audit.runtime-observation/v1", "project": "services/api", "environment": "production", "runtime": "python", "version": "3.11.9"}``.
  The project must be recognized, of the runtime's ecosystem and not excluded by `--ecosystems`,
  and `version` an exact release. For Java it is the version number that `java -version` prints, also `25` or
  `21+35`, the first release of a line, without a word such as `-internal` and without a distribution's build such as
  `+9-Ubuntu-122.04`.
  A project, runtime and environment may be measured once across `--runtime-evidence` and
  `--php-runtime-evidence`, whose `php` value also yields this row.
- **Replay.** Replay derives the rows again from the saved declarations, snapshot and
  `assessed_at`; a later clock or binary changes nothing. A tampered or swapped object, or an
  image reference the bundle does not hold, is refused. Each container declaration is derived
  again from the saved platform images, and a literal setup step from its text, so a changed
  line, role or binding is refused too. A saved algorithm other than the build's
  is derived again only with `ingest --raw --reevaluate`. `lifecycle_replayed_by` records
  `ingest_raw` or `enrich`.
- **Reporting.** The report's run conditions and `summary.md` end with a lifecycle block of at
  most four lines: the most severe status of each runtime with its row counts; the assessment,
  `fresh` or `replayed` by `ingest_raw` or `enrich` as `lifecycle_replayed_by` records it, never
  inferred from timestamps, with `assessed_at`, the schedule `id`, the SHA-256 of its canonical
  bytes and its age, and beside them the companion's `candidate_assessed_at` and schedule; the
  evidence not available; and a pointer to the full rows. The five availability statements are
  "recommendations not requested" (no `--remediation-facts`), "recommendation provider failed"
  (a registry lookup the recommendations needed failed or timed out: `metadata_unavailable` or
  `metadata_timeout`), "recommendation provider skipped" (a lookup the recommendations needed
  was never made: `metadata_missing` for an offline run or a replay whose saved inputs hold no
  answer, `metadata_limit` for a lookup the run's limits stopped or a re-evaluation answered from
  inputs that lack the package; both statements appear when both apply, and an incomplete
  answer, `metadata_incomplete`, is neither), "package freshness not requested" (no
  `--package-freshness`) and "lifecycle not recorded (older bundle)". Below the block,
  `summary.md` lists up to 10 rows needing attention (`eol`, `ending` or `unknown`) in summary
  order, each with the section's fields in short form (the first declaration source by location,
  the evaluation runtime and first blocker, the missing evidence and the conflict mark), and
  counts the rest; they collapse with the block. The `Runtime lifecycle`
  section shows 30 rows and folds the rest. A view only renders `findings.runtimes`, the
  companion and `raw/run.json`; it computes no status of its own, and `evidence.json` and
  `audit compare` hold no lifecycle field. Runtime maintenance, package deprecation, abandoned
  packages and advisories keep separate labels and `data-category` values in the report.

### The Java line

OpenJDK says which lines it maintains and gives no end date. Every vendor ends its own builds at its own
time. Audit does not read the vendor yet, so a Java row states what OpenJDK does with the line.

| The line | Status | Reason |
|---|---|---|
| OpenJDK lists it as retired or archived, or closed its project: 7, 9, 10, 13 to 16, 18 to 20, 22 to 24 | `eol` | `upstream_retired` |
| It is not long-term, its release is six months ago, and the snapshot has the next feature release | `eol` | `not_long_term` |
| OpenJDK maintains it: 8, 11, 17, 21, 25, and the newest feature release | `supported` | `upstream_only` |
| Older than 7 | `eol` | `older_than_oldest_listed_eol` |
| Newer than the snapshot, or no line could be read | `unknown` | The reason of the declaration or the schedule |

- **Never `ending`.** Without an end date there is no warning before the end. `upstream_only` says that the
  end depends on the vendor. Check the vendor's roadmap.
- **The six months come before OpenJDK's list.** The list of active update releases still has 26 after the
  release of 27. Such a row links the page with the release dates instead.
- **The source.** `sources` has the page that the status rests on and the day on which the snapshot read it.
  `vendor` is `not_read`. A row without a line links the list of update releases.
- **What the build files state, and no more.** The line of a `project` row is what the build files state in the places
  that Audit reads. Another script (the `subprojects` block of a root script, a convention plugin), a plugin, a compiler
  argument or the command line (also `.mvn/maven.config`) can set another level, and Audit does not see that. A measured
  release decides which Java runs.
- **The compiler level is a floor.** It is the oldest Java that the code is built for; a newer one can run it. A
  Gradle toolchain is a line, because Gradle builds and tests with that Java. Each module of a Maven project
  counts, and two levels are no conflict.
- **Where a Gradle level is read.** At the top level of the build file, in `java { }`, in `java { toolchain { } }`, or
  in the dotted form of these, such as `java.toolchain.languageVersion`. The value stands on the same line. In any
  other code, the names `languageVersion`, `sourceCompatibility`, `targetCompatibility`, `jvmToolchain`,
  `options.release` and `setSourceCompatibility` or `setTargetCompatibility` are recorded with their line and
  `unsupported_syntax`, and name no Java line, when a value follows the name: after `=`, in `.set(` or in brackets, or
  after a space. That holds for `subprojects`, a task block or a condition, for example, also when the body of the
  condition stands on the next line. A name that is only read, as in `println sourceCompatibility`, is no setting, and a
  name inside a text or a comment is nothing. In `targetCompatibility = sourceCompatibility` the left name is a setting
  whose value is an expression. Kotlin has a `languageVersion` of its own; the name counts
  for Java only in a toolchain.
- **An open level beside a known one.** As for every runtime, the lines that are known decide the status. The row also
  has the reason `unresolved` and the limit of the open level. Read them: the open level can be an older line. The
  texts that show no reasons, `digest.md` and the first lines of `summary.md` and the report, say "a level that is not
  known" beside the status.
- **What names a line.** `1.8`, `8` and `8.0` are line 8. A vendor may stand before the number or after it, as in
  `temurin-17.0.9` or `21.0.2-tem`, when the name is on Audit's list of names whose number is Java's version. The list
  has SDKMAN's suffixes and the prefixes of asdf-java, also with a packaging word such as `-jre` or `-musl`; it stands in
  [the table of vendors](../../../../.zazz/specifications/audit/37-java/37h-java-runtime-support.md#the-vendor-d-3).
  Beside any other name the number can be a product's: `23.1.13.1+1-nik` holds Java 21. So `nik`, `mandrel`, `graalvm-`
  and every name that is not listed, such as jEnv's `openjdk64-`, name no line and have `unsupported_syntax`. A measured
  release with such a name is refused.
- **What else names no line.** A Gradle expression, a property that no file sets and a list of versions in one
  `java-version` name no line. Neither does `latest`.
- **Which Maven setting decides.** `release`, then `target`, then `source`. For each, the plugin's configuration goes
  before the property, the plugins before the plugin management, and an active profile before the main part. The first
  one that is set gives the line. If it has no known value, the POM names no line. `java.version` counts only when one of
  these settings uses it, as in the Spring Boot parent.
- **Version files.** A `.sdkmanrc` or `.tool-versions` that names no Java does not end the walk up to an ancestor.
- **Parents.** Audit takes a level from a parent of Maven Central when the audit of the packages read that parent.
  When a parent was not read, the level is open, because that parent can set another one. The declaration then keeps
  the level that the POM states, names no line and has `parent_not_read`. No request is added. For a project with a
  supplied inventory, Audit reads the project's own `pom.xml` and its parents in the repository. It reads no documents of
  Maven Central for such a project, so a parent there counts as read only when another project of the run needed it.
- **Parts of Maven that Audit does not follow.** In two cases, in the POM or in a parent, the declaration names no line
  and has `unsupported_syntax`: an `<execution>` of the compiler plugin sets a level, or a compiler plugin that sets a
  level has an `<inherited>` that is not `true`. The declaration then points at that setting.
- **A Maven profile that the files do not decide.** Audit cannot judge a condition about the JDK, the operating system
  or a file. It works out the level with all such profiles off, and then once for each of them, with that profile on.
  When every answer names the same line, that is the level; `1.8` and `8` are the same line. So a profile of a parent
  changes nothing when the project's own setting goes before it. When one answer differs, the declaration names no
  line and has `unsupported_syntax`. It points at the setting of that answer, or at the profile when that answer has no
  level.
- **The limits of that rule.** When a POM and its parents have more than 32 such profiles, the level is open. Audit
  does not see two such profiles that change the level only together. The first answer has every such profile off.
  When a project leaves its level to a parent that sets it only in profiles for certain Java versions, as the Apache
  parent does from version 37 on, that answer has no level. The level is then open, also when every build gives the
  same one. A project that sets `release` itself is not affected. A measured release shows which Java runs. It gets a
  row of its own, and this level stays open.
- **A Gradle convention.** A toolchain that is set with `convention(...)` is passed over.
- **A POM with packaging `pom`** compiles no code, so it states no level. A module that inherits its level names
  the place that writes it.
- **Azure pipelines.** A pipeline is read for Java only. One that is over 1 MiB or cannot be read is
  `runtime_declaration_unreadable:<file>` for a Java project, and changes nothing for a project without Java.
- **Images are not read for Java.** Every Java `project` row says so with `image_java_not_read`, also beside
  `deployment_unobserved` or a measured release.
- **No suggestion.** A Java row names no line to move to.
- **Older bundles.** A bundle whose snapshot has no Java gets no Java row.

**What we recommend.** Upgrade `eol` and `ending` lines first where they run: the `runtime` and `observed` rows. Read a
floor row as the oldest line the project still admits, not the line it runs. Supply a measured
release with `--runtime-evidence` when deployments are not declared in the repository.

**Why.** A dependency audit can be clean on an end-of-life runtime. Keeping each declaration with its
source, environment and binding shows which line a deployment actually uses, instead of one
inferred version. Lifecycle is evidence, not a finding: it changes no count, total, exit code
or `--fail-on`.
