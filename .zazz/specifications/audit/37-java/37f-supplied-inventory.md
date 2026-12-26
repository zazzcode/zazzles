# Audit 37f — Audit a JVM project from an inventory that its own build wrote

[Plan](README.md) · **Branch:** `audit-37f-supplied-inventory`, on `audit-37d-maven-findings`.
**Size:** about 25 counted files, plus fixtures. **Evaluator change:** none. No model is called.

Added to the lane during the build night of 2026-12-25, for the owner's goal that all three Java samples can be
audited. It pulls the first half of the plan's [phase 3](README.md#later-phases) forward.

## 0. Capability

`audit run --java-inventory <dir>=<file>` audits the JVM project in `<dir>` from a CycloneDX inventory that the
owner's own build wrote. Audit reads the packages and the edges from that file, lets OSV-Scanner detect on them, and
reports the project as it reports a Maven project: advisories with fix targets, paths from the project's own
declarations, an SBOM, a saved run that replays. A directory with Gradle files becomes a `gradle` project this way.
A Maven project can be audited this way too, where Audit's own resolution fails or the owner wants the build's exact
answer.

**Why we need this.** Audit runs neither Maven nor Gradle, and nothing outside Gradle resolves a Gradle build.
VulnerableApp, one of the three samples, is a Gradle project: without this slice it is one line, `jvm`, unsupported.
Step 0 found 15 vulnerable packages in the inventory that its build wrote. A company project whose parent POM is not
on Maven Central has the same need.

## 1. Required reading

- [Plan](README.md): decisions D-4, D-5, D-10, the [rules](README.md#rules-for-the-implementing-session).
- [37c](37c-saved-inventory.md), section 4: the inventory document, its levels, the three states.
  [37d](37d-maven-findings.md), section 4: members, direct, the outcome and limits tables. This slice reuses
  everything of 37d after the inventory is written.
- [The four inputs](../../../proposals/audit-java.md#the-four-inputs): input C.
  [Inventories from real builds](../../../evaluation/audit-java-step-0.md#inventories-from-real-builds): what the
  Gradle and Maven plugins write, and which settings give the right inventory.
- Code to trace: the Maven path of 37d in `audit/cli/maven.go`, from the point where the inventory exists; how
  `--osv-yarn [dir=]file` is declared and matched to a project (`matchInputs` in `audit/cli/ingest.go`), as the
  model for a flag that names a file for a directory.

## 2. Invariants

- Audit runs neither Maven nor Gradle and no code of the target, and writes nothing into the target.
- The supplied file is data. It is read with a size bound, parsed strictly, and nothing in it is followed: no URL,
  no path, no external reference.
- A package is reported only when the supplied inventory names it as a Maven package. Audit adds none and guesses
  none.
- Audit cannot know whether the supplied inventory belongs to the audited revision. Every such project says so in
  a limit, and names the file's digest.
- What the inventory does not say is not invented: without a split of production and development, every package is
  production, and a limit says so.
- No output of npm, pnpm, Yarn, Python, PHP or of a Maven project audited without the flag changes. A JVM directory
  without the flag is reported as before.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Flag | `cli/run.go`, `cli/main.go` | `--java-inventory <dir>=<file>`, repeatable; `<dir>` is target-relative, `.` for the root; `<file>` is any readable path |
| Reader | `internal/parse/cyclonedx/` (new) | A CycloneDX 1.4 to 1.7 JSON document to an inventory of level `built`: packages, edges, the root, what was left out |
| Table | `internal/model/ecosystems.go` | A `gradle` row: OSV name `Maven`, package URL type `maven`, evidence from an inventory, display `Gradle`, manifest `build.gradle`, tool `osv-scanner`, Maven's version scheme, `ReaderFix` as the `maven` row |
| Discovery | `internal/run/detect.go` | With the flag for its directory, a directory with Gradle files is a `gradle` project and one with a `pom.xml` a `maven` project of level `built`. Without it, nothing changes |
| Run | `cli/maven.go` or a file beside it | For such a project the inventory comes from the reader instead of the resolver; the rest of the Maven path is shared |
| Limits | `internal/model/inventory_limits.go` | The limits of section 4 |
| Guides | `docs/audit/guides/running.md`, `docs/audit/README.md`, `docs/audit/reference/commands.md`, `docs/audit/guides/troubleshooting.md` | The flag, how to write the inventory with Gradle and with Maven (the settings of step 0), what a `built` project can and cannot say |
| Fixtures | `testdata/maven/supplied/` | A small CycloneDX file written by hand, and one reduced from a real Gradle build |

**Out of scope:** `gradle.lockfile`; reading a Gradle build; an archive; printing the commands that write an
inventory for a specific project; recommendations; the Agent.

## 4. Decisions

- **The flag names a directory and a file,** as the flag for supplied Yarn evidence does. Why: one target can hold
  several JVM projects. A directory that the flag names and that holds no JVM build file is an error before anything
  runs. Two flags for one directory are an error.
- **What is read from the document:**

  | From CycloneDX | Into the inventory |
  |---|---|
  | `metadata.component` | The module's `name` and `version`; the root of the edges |
  | A component with a package URL of type `maven` | A package: `group:name`, version, scope `compile` |
  | Any other component | Left out; counted in the limit `components_not_maven` |
  | `dependencies[].ref` and `dependsOn`, matched by `bom-ref` | Edges. An edge from the root makes a package direct |
  | Two components with one name and version (two classifiers) | One package |
  | A component inside another component | Read like any other |

  Where the package URL and the `group`, `name` and `version` fields disagree, the package URL decides. A Maven
  package URL without a usable group, name or version is left out and counted with the components that are no Maven
  package. A name of a component or of the project that is a path of the machine keeps only its last part.

- **One module, `.`.** A multi-module build supplies one inventory per module directory, each its own flag and its
  own project. Why: an aggregate inventory is wrong per module (step 0).
- **Scope.** CycloneDX has no Maven or Gradle scope. Every package is production, and the limit `scope_not_split`
  says: "the supplied inventory does not tell development from production; all packages are reported as
  production". Why not the document's `scope` field: `required` and `optional` there mean something else.
- **No edges, no root, or a root without an outgoing edge:** the packages are still audited. Direct is unknown and reported as not direct, paths are
  absent, and the limit `paths_unknown` says so. Why: an inventory without a graph still finds every vulnerable
  package.
- **Limits of every such project:** `supplied` ("the inventory was supplied by the owner, SHA-256 `<digest>`; Audit
  cannot tell whether it belongs to this revision"), plus those above where they apply.
- **Outcome.**

  | Case | Status | Reason |
  |---|---|---|
  | The file is read and holds at least one Maven package | As 37d from the scanner onward | — |
  | The file is missing, too large (64 MiB, 50,000 packages or 500,000 edges), not JSON, not a CycloneDX document, or of a specification version other than 1.4 to 1.7 | `failed`, no libraries | Says which, without the path of the machine: the file's base name only |
  | The file holds no Maven package | `failed`, no libraries | "the supplied inventory names no Maven package" |

- **A `maven` project with the flag** is not resolved: the supplied inventory decides, at level `built`. Why: the
  owner asked for the build's answer.
- **The level is shown** where 37d shows `resolved`.
- **A project name that the build made up** is not shown as a fact: a Gradle project without a group calls itself
  by its directory, with the version `unspecified`. The module's `version` is left empty then, and the project is
  named by its directory, as every project is.
- **Fix targets** follow 37d: the release lists of the vulnerable packages are read from Maven Central and saved in
  the inventory. That is the only request to Maven Central for such a project.
- **BOMs in the inventory** (a component of type `pom`) are packages like the others. The Gradle sample has two.

## 5. Acceptance criteria

Tests are in `audit/cli` unless a package is named; the scanner is a stand-in, as in 37d.

1. The reader, `TestCycloneDXToInventory` in `internal/parse/cyclonedx`, one table: a document with a root, edges and
   ten Maven components gives ten packages, the edges and the direct flags; a component without a package URL and
   one of type `npm` are left out and counted; two classifiers of one package are one package; a document without
   `dependencies` gives packages and no edges; `bomFormat` other than `CycloneDX`, invalid JSON, a document over the
   bound and an unknown specification version are refused.
2. `audit run --java-inventory .=<file>` on a directory with only `build.gradle` reports one project: ecosystem
   `gradle`, status `audited`, level `built`, the packages of the file, the limits `supplied` and `scope_not_split`.
   `TestSuppliedInventoryRun`.
3. The same directory without the flag is reported as `jvm`, unsupported, with the bytes of before.
   `TestJVMWithoutInventoryUnchanged`.
4. A `pom.xml` directory with the flag is a `maven` project of level `built`; the resolver and Maven Central are
   not asked (the test's transport refuses every request). `TestSuppliedInventoryForMaven`.
5. Each row of the outcome table. `TestSuppliedInventoryFailures`, one table. No reason holds a directory of the
   machine.
6. `audit ingest --raw` on the saved run of criterion 2 rebuilds the same bytes without the supplied file.
   `TestSuppliedInventoryReplay`.
7. A flag for a directory without a JVM build file, and two flags for one directory, end before anything runs, with
   a message that names the directory. `TestJavaInventoryFlag`.
8. The goldens of the existing ecosystems pass without `-update`; new test data is only under
   `audit/testdata/maven/supplied/`.
9. The guides name the flag and the two commands that write an inventory, and the documentation tests pass.
10. **Live, once, by the lead:** VulnerableApp with the inventory of step 0 gives 110 packages and 15 vulnerable
    ones, and the same vulnerable packages as OSV-Scanner on that file run the same day.

## 6. Test strategy

- The reader is a pure function with a table; it is where a wrong reading would look right.
- The run reuses the Maven path, so its tests check only what differs: the source of the inventory, the level, the
  limits, the failures.
- Criterion 3 keeps the unsupported output fixed.

## 7. Execution sequence

**First failing test:** `TestCycloneDXToInventory`.

1. The reader.
2. The `gradle` row and the flag.
3. Discovery with the flag, then the run.
4. Limits, failures, replay.
5. The guides.

## 8. Halt conditions

- The shared Maven path cannot take an inventory from another source without a change to its saved shape.
- A report of an existing ecosystem, or of a JVM directory without the flag, would change.
- OSV-Scanner reports differently on the scanner input than on the supplied file for the same packages.

## 9. Definition of done

- [ ] Criteria 1 to 9 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The lead has run criterion 10.

## 10. Implementation and review change log

- **2026-12-26, before the build.** The pure reader was built first in the scratch module of the lane and moved
  into `audit/internal/parse/cyclonedx/`. From its build: the package URL decides over the fields; a root without
  an outgoing edge counts as no root; an unknown specification version has its own outcome; nested components are
  read; two more bounds; a path of the machine in a name keeps only its last part. Checked on two real documents:
  the Gradle sample's inventory gives 110 packages, 210 edges and 19 direct packages, and OSV-Scanner finds 15
  vulnerable ones; verademo's own Maven inventory gives exactly the resolver's 78 packages, 131 edges and 18 direct
  packages.
- **2026-12-26, the build.** Found while building: (1) the reader now leaves the version `unspecified` empty and
  names a left-out component once for each time it occurs, so that the limit's count is right. (2) `--scope dev`
  states that packages could not be told apart, so that its empty result does not read as clean.
  (3) `paths_unknown` sets `directness_unknown`, as for Python. (4) A `pom.xml` with a supplied inventory has one
  module, so the modules that only it lists become projects of their own; a listed file with another name than
  `pom.xml` cannot be one and is reported as `failed`. (5) A flag whose project `--ecosystems` excludes is an error.
  (6) `audit tools` has one more row, `osv-scanner (gradle)`.
