# Run a dependency audit

[Dependency Audit](../README.md)

For a default run, follow the [first steps](../README.md#first-steps). The examples
below use the same `TARGET` and a fresh output folder for each variation.

## Choose an input

| Project | Detection input | Tool | Coverage to check |
|---|---|---|---|
| npm | `package.json` and `package-lock.json` | npm | [Package manager pin](../install-tools.md#package-manager-pins) and workspaces |
| pnpm | `package.json` and `pnpm-lock.yaml` | pnpm | Package manager pin and workspace membership |
| Yarn | `package.json` and `yarn.lock` (Yarn 1, or Yarn 2 and later) | OSV-Scanner | Every registry package examined, scope from the manifests, and the stated limits |
| Python with locks | `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock` or `pylock.toml` | OSV-Scanner | Each supported lock runs separately. TOML locks count packages as production. |
| Python without a supported lock | Pinned requirements | pip-audit | Only listed pins active in the captured marker environment |
| Maven | `pom.xml` | OSV-Scanner | Every package read from Maven Central, and the stated limits |
| Gradle | An inventory that the build wrote, supplied with [`--java-inventory`](#java-inventory-from-the-build) | OSV-Scanner | Whether the inventory belongs to this revision, and the stated limits |
| Composer-based PHP | `composer.json` and `composer.lock` | Composer | Public Packagist coverage, both passes where required and abandonment evidence |

For Node.js, keep one manager's lockfile at each project root. Competing lockfiles
fail discovery. If the lockfile is missing, [create and review one](../install-tools.md#create-a-lockfile)
before a noninteractive run. For Python, a supported lockfile takes precedence over
requirements in the same directory.

A Maven project needs only [OSV-Scanner](../install-tools.md#osv-scanner) and a connection to Maven
Central. Audit runs neither Maven nor code of the project; see [Maven](../reference/rules/ecosystems.md#maven).
A Gradle project needs an [inventory from its build](#java-inventory-from-the-build).

A Yarn project needs only [OSV-Scanner](../install-tools.md#osv-scanner) and a committed
`yarn.lock`; Audit does not run Yarn. A Bun project is listed as `unsupported` and not audited
([issue 398](https://github.com/zazzcode/zazzles/issues/398)); see
[Bun projects](../reference/rules/discovery.md#bun-projects). Audit can discover unsupported or
excluded projects.
[Recommendation inputs](../reference/rules/candidates.md#candidate-recommendations) have additional format and evidence requirements.

## Select projects and scope

This example checks only production dependencies of npm and pnpm projects in a mixed repository.

```bash
./bin/audit run --target "$TARGET" --out ./audit-prod --ecosystems npm,pnpm --scope prod --no-input
```

The default `--scope all` includes production and development. Use `--scope prod` for production
or `--scope dev` for development and test. An advisory in both scopes counts once
in each and once in the project total. `--ecosystems npm,pnpm` marks other projects
as excluded. Review [scope rules](../reference/rules/discovery.md#production-and-development) before comparing totals.

`--out` names the exact folder for the reports. `ingest` always needs it, and `run` needs it unless
your project has a [default folder](#set-a-default-folder-for-reports). Choose a new or empty directory, or use
`--replace` to replace [managed files](../reference/rules/evidence.md#run-folders) in a previous output folder.
To include OS package evidence, supply a [digest-bound Trivy report](../image-os-evidence.md)
with `--image-report`.

## Set a default folder for reports

To leave out `--out`, name a root folder in `.zazzles/settings.yaml` in your project:

```yaml
version: 1
reports:
  audit_folder: ~/audits
```

Audit creates a folder with the name of the project there, and in it a new folder for each run, with the time in UTC:

```text
~/audits/juice-shop/audit-20261230-185552/report.html
~/audits/juice-shop/audit-20261230-185552/remediation-plan.html
```

- **The name** is the name of the folder that you audit, as in the title of the report.
- **The root** is a full path, a path after `~/` for your home directory, or a path from the project. Inside the project it
  must be below `.zazzles`, such as `.zazzles/runs`. Audit skips `.zazzles` when it looks for packages, so the next run does
  not read old reports. Add that folder to `.gitignore` if Git does not ignore it yet.
- **`--out` wins** over the setting. It names the exact folder, and Audit adds no project name to it.
- **A remediation Agent install** sets the root to `.zazzles/runs/audit` in a new settings file. `scan_folder` beside it is
  kept for Code Scan, which does not read it yet.
- **Older tools** stop at a setting that they do not know. Update all installed Zazzles tools first.

`audit run` prints the path of the report at the end. The plan that you work from has
[a folder of its own](remediation-plan.md#keep-the-plan-in-your-project), which `audit run` does not change.

## Workspace members

For a workspace served by one lockfile, run Audit at the workspace root. Use repeatable
`--member <dir>` flags to focus the decision outputs on target-relative member directories.

```bash
./bin/audit run --target "$TARGET" --out ./audit-accounts --member apps/accounts --no-input
```

The selected report lists the affected copies the member reaches, their scopes and which
copies other workspace members reach too. The whole-lockfile findings, native audit and
`--fail-on` still cover the project. A directory with no member attribution fails selection
before the package manager runs.

## Java inventory from the build

Audit runs neither Gradle nor Maven. For a **Gradle** project, let the build write a CycloneDX file and
give it to Audit. For a **Maven** project this is optional: use it when the build has a private repository
or a profile that Audit cannot read. **These commands run the code of the build and download a plugin,
so run them only in a checkout that you trust**, and at the revision that you audit.

### Gradle

The build files need no change. Save this as `cyclonedx.init.gradle` outside the project. The plugin needs
Gradle 8.4 or later.

```groovy
initscript {
    repositories {
        gradlePluginPortal()
        mavenCentral()
    }
    dependencies {
        classpath "org.cyclonedx.bom:org.cyclonedx.bom.gradle.plugin:3.6.1"
    }
}
rootProject {
    apply plugin: org.cyclonedx.gradle.CyclonedxPlugin
}
allprojects {
    tasks.withType(org.cyclonedx.gradle.CyclonedxDirectTask).configureEach {
        includeConfigs = ["runtimeClasspath", "testRuntimeClasspath"]
    }
}
```

Run it in the root directory of the build, with `./gradlew` if the project has one, and audit with the file
that it wrote:

```bash
gradle cyclonedxDirectBom --init-script /path/to/cyclonedx.init.gradle
./bin/audit run --target "$TARGET" --out ./audit-java \
  --java-inventory .=/path/to/build/reports/cyclonedx-direct/bom.json --no-input
```

- **Which file.** `cyclonedxDirectBom` writes one file for each project of the build,
  `build/reports/cyclonedx-direct/bom.json` in the directory of that project. Take these. Do not take
  `build/reports/cyclonedx/bom.json`, which the task `cyclonedxBom` writes: it joins all projects of the
  build, and a version that one of them uses then counts for the others too.
- **Several projects.** Repeat the flag for each one, such as
  `--java-inventory api=/path/to/api/build/reports/cyclonedx-direct/bom.json`. When the root has only a
  `settings.gradle` and no build file, it is no project for Audit: give one flag for each subproject
  directory and none for `.`. When the root has a build file, it is a project too. Without a flag it is reported
  as `unsupported`, and with a file that names no package it is `failed`; either way the run is not clean, and
  the subprojects are audited.
- **Keep the line with `includeConfigs`.** Audit reports a package as development when the plugin marked it as
  a test package. With these two classpaths, the packages without the mark were exactly those of
  `runtimeClasspath`. Without the line the file also holds the tools of the build, such as Checkstyle. Most of
  them are marked as no test package, so they are reported as production packages of the application.
- **Packages for compiling only are not in the file.** With these two classpaths, a package that is only on a
  compile classpath, such as one declared with `compileOnly`, is missing from the file, so it is not audited.
- **What was tested.** Gradle 8.5 with plugin 3.6.1 on a build with one project, where the task `cyclonedxBom` ran
  `cyclonedxDirectBom` first and both files had the same packages and dependencies. **Not tested:**
  `cyclonedxDirectBom` run by itself, a build with several projects, a Kotlin build script and other Gradle
  versions.

### Maven

```bash
mvn org.cyclonedx:cyclonedx-maven-plugin:2.9.3:makeBom -DoutputFormat=json -DoutputName=bom -DincludeTestScope=true
./bin/audit run --target "$TARGET" --out ./audit-java --java-inventory .=/path/to/target/bom.json --no-input
```

`makeBom` writes one file for each module, in its `target` directory. Repeat the flag for each module that
you want to audit this way, such as `--java-inventory api=/path/to/api/target/bom.json`. Do not use the
file of `makeAggregateBom`: it mixes the versions of all modules.

- **Three rules for a build of several modules.**
  1. A directory with a flag is audited from its file. A file that names no package makes it `failed`.
  2. A root without a flag is resolved from its `pom.xml` with all its modules, also those that have a flag.
     Such a module is then reported twice: from its file, and as a module of the root. When Audit cannot
     read one parent or one dependency of the root or of a module, the whole root is `failed` and the run
     is not clean. With a missing parent no package of the root is reported, so a module without a flag is
     not audited. With a missing dependency the packages that Audit could read are still reported.
  3. Below a root with a flag, each module without a flag is a project of its own. Audit resolves it from
     its own `pom.xml`.

- **What follows for the root.**
  - The root has packages of its own: give it a flag too.
  - The root only lists modules, and Audit can resolve it with all its modules: give it no flag. The run is
    complete.
  - The root only lists modules, and Audit cannot resolve it, for example because a parent or a dependency
    is in a private repository: no run of the whole root is clean. Run Audit once for each module, with the
    module's directory as the target: `--target /path/to/root/api --java-inventory .=/path/to/api/target/bom.json`.
- **What the file does not say.** It does not say which packages have the scope `provided`. Audit's own
  resolution names them in a limit; a run from the file cannot.
- **What was tested.** Plugin 2.9.3 with `makeBom` on a small project of three modules. The files of the three
  sample applications were written with `makeAggregateBom`. **Not tested:** a private repository, and a build
  that needs a profile. Activate the profile in the command if the build needs one.

This file does not mark the packages of the tests, so all are reported as production. With
`-DincludeTestScope=false` the plugin leaves most test packages out, but not always all: the file can still
hold some, for example one that a production package also names, and Audit reports them as production too.

### The flag and its limits

The directory before `=` is relative to the target; `.` is the target. The report says that the inventory was
supplied, with the name of the file and its SHA-256. The file can have at most 64 MiB, 50,000 components and 150,000 entries in its
dependency lists (each `ref` and each name in a `dependsOn`). What Audit saves of it can have at most 48 MiB,
which a file within these bounds reaches only with names much longer than usual. A larger file is refused before
the scanner runs, and the reason names the bound. See [what Audit reads and reports](../reference/rules/ecosystems.md#inventory-that-the-build-wrote).

## Python and PHP

To limit a mixed repository to one ecosystem, choose the matching command.

```bash
./bin/audit run --target "$TARGET" --ecosystems python --no-input --out ./audit-py
./bin/audit run --target "$TARGET" --ecosystems php --no-input --out ./audit-php
```

- **Python** — Check each input’s status. A failed input can coexist with findings
  from completed inputs. [Setup](../install-tools.md#python) · [Python coverage](../how-it-works.md#python-audits)
- **PHP** — Use PHP CLI and a [supported Composer version](../install-tools.md#php-and-composer).
  Audit checks public Packagist dependencies with plugins and scripts disabled.
  [Composer abandonment](../how-it-works.md#php-audits) and [runtime support](maintenance.md)
  are separate from vulnerability findings. Components outside Composer and source
  reachability are outside this check.

If you already have tool reports, [import their JSON](saved-audits.md#import-tool-output).

## Review coverage

Open [the report](results.md) and check excluded or incomplete projects.
If an input failed or a tool was unavailable, [diagnose the run](troubleshooting.md)
before interpreting the counts.
