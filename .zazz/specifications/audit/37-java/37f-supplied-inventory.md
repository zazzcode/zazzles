# Audit 37f — Audit a JVM project from an inventory that its own build wrote

[Plan](README.md) · **Branch:** `audit-37f-supplied-inventory`, on `audit-37d-maven-findings`.
**Size:** 49 counted files, plus fixtures. **Evaluator change:** none. No model is called.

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
- What the inventory does not say is not invented: without a mark for development, every package is production, and
  a limit says so. A package that no path reaches is not said to be transitive.
- The memory that a document takes stays bounded, whatever its parts are.
- No file that was not read is named as the source of a package.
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
  | A component with a package URL of type `maven` | A package: `group:name`, version, scope `compile`, or `test` for a development package |
  | A component with a Maven package URL without a usable group, name or version | Left out; counted in the limit `packages_without_version`. It is a gap: a clean result names it |
  | Any other component | Left out; counted in the limit `components_not_maven` |
  | The property `cdx:maven:package:test` of a component | Development, when its value is `true`. Only the exact values `true` and `false` on a Maven package are a mark; more than one value on one component gives production |
  | `dependencies[].ref` and `dependsOn`, matched by `bom-ref` | Edges. An edge from the root makes a package direct |
  | Two components with one name and version (two classifiers) | One package; development when both are |
  | A component inside another component, also inside `metadata.component` | Read like any other |

  Where the package URL and the `group`, `name` and `version` fields disagree, the package URL decides. A
  name of a component or of the project that is a path of the machine keeps only its last part. The group and the
  name are cleaned once more as one text, because the slash between them can make a path of the two. So a component
  that is left out cannot fail the project.

- **One module, `.`.** A multi-module build supplies one inventory per module directory, each its own flag and its
  own project. Why: an aggregate inventory is wrong per module (step 0).
- **Scope.** One rule, which names no build tool. When at least one Maven package has the mark
  `cdx:maven:package:test`, a component with the value `true` is development, and all others are production. The
  limit `scope_from_mark` says that the split comes from the mark of the build. When no component has it, every
  package is production, and the limit `scope_not_split` says: "the supplied inventory has no development mark that Audit can use;
  all packages are reported as production". Why a limit of its own and not silence: the mark is only as right as
  the configuration of the plugin. Step 0 found 39 of 40 build tools marked as no test package when `includeConfigs`
  was missing, so the guide says what to configure and that listed build tools are reported.
- **What is not read, and why.** The `scope` field of a component: Maven's documents have `required` for 77 and
  `optional` for 1 of verademo's 78 packages, with and without the test scope, so it does not tell development. The
  plugin's own `maven.scopes` in the metadata names the scopes of the whole document and not of a package. No
  document that we have uses `excluded`, so we give it no meaning.
- **A package that no path reaches** is still audited. It has no path, `directness_unknown` is set for it, and the
  limit `paths_unknown` names and counts such packages. One rule covers a document without edges or without a root,
  where that is every package, and one with a gap: a path through a component that was left out, or through a
  reference that no component has. Why: an inventory without a graph still finds every vulnerable package, and
  "transitive" would be a guess.
- **A path in a production audit** leads through production packages where there is such a path. Where only a
  development package brings a production package in, the path leads through that one. So a package has its path
  in every scope, or `paths_unknown` says why it has none. Why not a limit for this case: the document has the
  path, and a reader needs it to repair the package.
- **Limits of every such project:** `supplied` ("the inventory `<file>` was supplied by the owner, SHA-256
  `<digest>`; Audit cannot tell whether it belongs to this revision"), one of the two for the scope, plus those above
  where they apply. `<file>` is the base name.
- **The source** that the SBOM names is the supplied file, by its base name and its SHA-256. The note about an
  `osv-scanner.toml` names the build file that exists.
- **Bounds.** 64 MiB, 50,000 components of any kind and 150,000 entries in the dependency lists. They are counted while
  the document is read, because two characters of it can be a component. The saved inventory of a document at these
  bounds, with names of a usual length, stays below 48 MiB. That is asked right after the reading, so a document
  that Audit cannot save is refused before the scanner runs. The other 16 MiB of the saved inventory's own bound are
  for the release lists.
- **Outcome.**

  | Case | Status | Reason |
  |---|---|---|
  | The file is read and holds at least one Maven package | As 37d from the scanner onward | — |
  | The file is missing, over a bound, not JSON, not a CycloneDX document, or of a specification version other than 1.4 to 1.7 | `failed`, no libraries | Says which, without the path of the machine: the file's base name only |
  | The file holds no Maven package with a version | `failed`, no libraries | "the supplied inventory names no Maven package with a version" |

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
   `gradle`, status `audited`, level `built`, the packages of the file, the limits `supplied` and `scope_from_mark`,
   and an SBOM that names the supplied file as the source. `TestSuppliedInventoryRun`. With marked packages,
   `--scope prod` and `--scope dev` split the findings and the SBOM: `TestSuppliedInventoryScopes`. The real
   Gradle document gives 83 production and 27 development packages: `TestGradleBuild` of the reader.
3. The same directory without the flag is reported as `jvm`, unsupported, with the bytes of before.
   `TestJVMWithoutInventoryUnchanged`.
4. A `pom.xml` directory with the flag is a `maven` project of level `built`; the resolver and Maven Central are
   not asked (the test's transport refuses every request). `TestSuppliedInventoryForMaven`.
5. Each row of the outcome table. `TestSuppliedInventoryFailures`, one table. No reason holds a directory of the
   machine.
6. `audit ingest --raw` on the saved run of criterion 2 rebuilds the same bytes without the supplied file.
   `TestSuppliedInventoryReplay`.
7. A flag for a directory without a JVM build file, and two flags for one directory, end before anything runs, with
   a message that names the directory. `app/` and `./app` name the directory `app`. `TestJavaInventoryFlag`.
8. The goldens of the existing ecosystems pass without `-update`; new test data is only under
   `audit/testdata/maven/supplied/`.
9. The guides name the flag and the two commands that write an inventory, and the documentation tests pass.
10. Packages behind a component that was left out, behind an unknown reference and behind a module inside the project:
    `TestSuppliedInventoryWithGaps`.
11. In the reader: a document at the bounds is read and can be saved, `TestBounds`; six documents of tiny parts take at
    most four times their size, `TestMemoryIsBounded`; no name of a left-out component fails the project,
    `TestOddNamesFailNothing`.
12. **Live, once, by the lead:** VulnerableApp with the inventory of step 0 gives 110 packages and 15 vulnerable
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

- [ ] Criteria 1 to 11 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The lead has run criterion 12.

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
- **2026-12-26, review pass 1** (head `de5d9a2ce`: 3 rocks, 5 pebbles, 2 sand). (1) Fixed: the development mark is
  read. (2) Fixed: `paths_unknown` counts every package that the project does not reach, and only for these is direct
  unknown; components inside the project are read. The reader's report, which nobody read, is gone. (3) Fixed: the
  guide names `cyclonedxDirectBom` and its file, one flag for each project, and what was not tested. The saved log of
  step 0 and the class file of plugin 3.6.1 confirm the names of the task and of the directory. (4) Fixed: the bounds
  are asked while the document is read. (5) Fixed: the bounds were lowered from 500,000 edges to 150,000 entries, and
  a document that cannot be saved is refused before the scan. (6) Fixed: the group and the name are cleaned as one
  text. (7) Fixed: the supplied file is the source in the SBOM. (8) Fixed: Maven packages without a usable version have
  a limit of their own; the guide says which names are saved. The scratch path in the saved scanner output stays with
  the slice that owns it. (9) Fixed: `app/=` and `./app=` are accepted. (10) Nothing to do.
- **2026-12-26, merge of 37d.** The run saves the `osv-scanner.toml` that the scanner used, also with a supplied
  inventory. The limit is still written by the run and not read from the saved file as in 37d, because it names the
  build file, which only the target can tell (`build.gradle` or `build.gradle.kts`).
- **2026-12-26, review pass 2** (head `cf8b0d3ff`: 4 pebbles, 2 sand). (1) Fixed: only `true` and `false` on a Maven
  package are a mark, and different values on one component give production: `TestDevelopmentMark`. (2) Fixed: a
  production package that only a development package brings in has its path with `--scope prod`:
  `TestPathThroughDevelopment`, `TestSuppliedInventoryPathThroughTests`. (3) and (4) Fixed: the guide says that
  `-DincludeTestScope=false` can leave test packages in the file, and that packages for compiling only are missing
  from the Gradle file. (5) and (6), sand, stay as they are.
- **2026-12-26, second merge of 37d.** The inventory's `files` is one list of every path that Audit read or looked for.
  A `pom.xml` whose project has a supplied inventory starts no resolved project of its own, and it can still be the
  parent of another project: that project's list then says that it was read. A root without a flag that lists
  such a module still resolves it as its module, so the module is audited in both projects.
- **2026-12-26, review pass 3:** no boulder, no rock, 2 pebbles, 6 sand. (1) The guide and the rules page said that
  the files of a project with a supplied inventory "are not resolved", and were silent about a build of several
  modules: a module with a flag below a root without one is audited in both projects; a root needs a flag too; a
  root without packages of its own, or with a parent that is not on Maven Central, is `failed` and the run is not
  clean. Both pages say so now. Accepting a file without a package as an empty project would be a new decision, and
  is left to the owner. (2) The pull request text is written again. Sand: the Maven part of the guide has its
  "what was tested" line and says that the file does not tell `provided` packages; "no build file is read" is
  exact. Left: the report does not say that a step of a path is a development package; the report gives no warning
  for a file that lists tools of the build; the limit does not count packages without a mark.
- **2026-12-26, bounded pass 4 on that text:** 2 pebbles, both in the text of pass 3. (1) "In each of these cases the
  run is not clean" was false for a module with a flag below a root without one, which is a complete run; and a
  module without a flag is not audited when its root fails. (2) "Give the root a flag too" was wrong for a root
  that only lists modules: its file names no package, so the flag turns a complete run into a failed one. The
  guide now has a table by the kind of root, and the rules page ties "not clean" to the failed and unsupported
  cases.
- **2026-12-26, bounded pass 5 on that text:** 3 pebbles, again in the text about a build of several modules. A
  module without a flag below a root WITH a flag is a project of its own, not lost; "a complete run" was false when a
  module needs a private package; "nothing gives a clean run" was false, because one run for each module is clean.
  This was the third pass that found a wrong sentence there, so the approach changed: the table and the sentences are
  replaced by the three rules that the product follows, each checked by the reviewer against the binary, and the
  advice is derived from them.
