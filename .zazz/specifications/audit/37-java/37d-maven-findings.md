# Audit 37d — `audit run` audits a Maven project

[Plan](README.md) · **Branch:** `audit-37d-maven-findings`, on `audit-37c-saved-inventory`.
**Size:** about 50 counted files, plus fixtures. **Evaluator change:** none. No model is called.

## 0. Capability

`audit run` on a repository with a `pom.xml` reports a `maven` project: every package that Maven would install, its
advisories with severity and the version that fixes each, the paths from the project's own declarations to each
package, production or development, and what Audit could not read. The run is saved, and `audit ingest --raw` and
`audit report` rebuild the same files without the checkout and without the network. `sbom.cdx.json` lists the
packages with Maven package URLs.

**Why we need this.** verademo, WebGoat and BenchmarkJava get one line today: `jvm`, unsupported. Step 0 found 33,
3 and 15 vulnerable packages in them.

## 1. Required reading

- [Plan](README.md): decisions D-2 to D-5 and D-8 to D-10, the shared contracts, and the
  [rules](README.md#rules-for-the-implementing-session).
- [37b](37b-maven-resolver.md), section 4, and [37c](37c-saved-inventory.md), section 4: the two shapes this slice
  joins.
- [The design](../../../proposals/audit-java.md#the-design): the inventory, names, scope.
  [How the Go code calls the tools](../../../proposals/audit-java-capabilities.md#how-the-go-code-calls-the-tools):
  the scanner's command, and [what a failed resolution looks like](../../../proposals/audit-java-capabilities.md#what-a-failed-resolution-looks-like).
- [Results of step 0](../../../evaluation/audit-java-step-0.md#detection): the numbers of the samples.
- The Yarn path, as the model for a project that OSV-Scanner detects and Audit walks: `audit/cli/yarn.go`,
  `audit/internal/run/yarn.go`, `audit/internal/parse/yarn/yarn.go` (reach, scope, paths, the coverage check) and
  `audit/cli/yarn_test.go`, `yarn_replay_test.go`.
- [Saved results](../../../architecture/saved-results.md), and the standards that
  [`index.yaml`](../../../standards/index.yaml) matches for `audit/` and `docs/audit/`.

## 2. Invariants

- Audit runs neither Maven nor Gradle, and no code of the target.
- Audit reads the target's `pom.xml` files from a private copy in its scratch directory. It writes nothing into the
  target.
- The only hosts of a run are Maven Central (D-5), and those that a run contacts today.
- A package is reported only when the resolver named it. An advisory is reported only when OSV-Scanner returned it
  for a package of the inventory. Audit adds no finding of its own.
- A project is `audited` only when every module resolved, every package was found, and the scanner reported on every
  package of the inventory.
- A fix target is a release that Maven Central holds, and only an advisory that names a fixed version for the
  installed version can move it. Where there is none, the library has no target, and the report says why.
- A rebuilt run equals the first one byte for byte.
- No output of npm, pnpm, Yarn, Python or PHP changes.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Discovery | `internal/run/detect.go`, test | A `pom.xml` that no other `pom.xml` of the target lists under `<modules>` is a `maven` project; the listed ones are its members. Gradle files alone stay `jvm`. The cases are in section 4 |
| Tool check | `internal/run/maven.go` (new), `internal/run/tools.go`, `cli/tools.go` | OSV-Scanner 2.7.1 with `--all-packages`, as the Yarn check asks for it |
| Run | `cli/maven.go` (new), `cli/run.go` | Copy the `pom.xml` files, resolve each module, write the inventory, write the scanner's input, run the scanner, record the passes |
| Inventory | `internal/parse/mavenproject/` (new), `internal/parse/maveninv/` (new) | Map the graph and limits of 37b to the document of 37c; write the CycloneDX input of the scanner |
| Scanner reader | `internal/parse/osvscanner/osvscanner.go`, `maven.go` (new) | Accept the source type `sbom` for a Maven project; read `ECOSYSTEM` ranges in Maven's order |
| Normalizer | `internal/parse/maveninv/` (new) | Join inventory and scanner output into libraries with direct, scope and paths |
| Record | `cli/manifest.go`, `cli/ingest.go` | The Maven branch before the tool branch; replay from inventory and scanner output |
| Limits | `internal/model/coverage_limits.go` | The Maven limits as texts |
| Readers of versions | `internal/report/patch.go`; tests in `internal/enrich`, `internal/report`, `internal/model` | The readers that 37a made ask the table read Maven's ranges through the row of 37c. Maven's range matcher of 37b is passed to `NodeFix` and chosen in `affectedRange.contains`. This slice adds the tests for Maven |
| Advisory detail | `internal/enrich/fix.go` | The fix of a Maven library is not filled in from advisory detail |
| Supplied evidence | `cli/ingest.go` | A Maven project in `audit ingest` without `--raw` |
| Findings file | `internal/report/json.go` | A failed Maven project keeps its libraries; no lockfile is named |
| SBOM | `internal/sbom/cyclonedx.go`, `cli/sbom.go` | Maven components with `pkg:maven/<group>/<artifact>@<version>` |
| Guides | `docs/audit/README.md`, `guides/running.md`, `guides/results.md`, `guides/saved-audits.md`, `guides/sbom.md`, `guides/troubleshooting.md`, `install-tools.md`, `how-it-works.md`, `reference/records.md`, `reference/terms.md`, `docs/contributing.md` | What a Maven run reads, shows and cannot do |
| Fixtures | `testdata/maven/probe/`, `testdata/maven/inventory-bundle/` | The probe project, the scanner's saved output for it, one saved run |

**Out of scope:** copies, `remediation.json`, candidates and recommendations, `audit compare`, `--member` for a
module, usage evidence, support dates, publisher advisories, runtime lifecycle, Gradle, a supplied inventory, the
wording of the digest and the report where a plan would stand ([37e](37e-maven-presentation.md)), and the Agent.
Each of these says "not evaluated for this ecosystem" after 37a; this slice does not open them.

## 4. Decisions

- **The scanner's input** is one CycloneDX 1.7 file in the scratch directory with every package of every module
  once: name, version and package URL. The command is the one that step 0 measured:
  `osv-scanner scan source --lockfile <scratch>/bom.cdx.json --format json --all-packages --no-resolve`. Why one
  file: the saved run has one detector output for each scope of a project (D-8). The module of a package comes from
  the inventory, not from the scanner.
- **Passes** are recorded as the Yarn path records them. The scanner runs once.
- **Discovery.** Only a file named `pom.xml` starts a project. A `<modules>` element counts in the file's main
  part and in its profiles.

  | Case | Result |
  |---|---|
  | A `pom.xml` that no other lists | A project. Its root is the member `.` |
  | A file that another lists, as a directory or as a file of any name | A member of that project, named by its directory. It is among the files that the resolver gets |
  | A file that two roots list | A member of each |
  | A listed module in a directory that discovery skips otherwise | Read: the listing decides |
  | A listed module that has no file | The project is `failed`; the reason names the module. Maven fails such a build |
  | A listed module outside the root's directory, such as `../app`, or two listed files in one directory | The project is `failed`; the reason names the module and says that Audit does not read this layout yet |
  | Files that list each other, so that none is a root | Each is a `failed` project of its own; the reason says that its modules list each other |
  | A `pom.xml` below a directory named `target` that no file lists | Ignored: it is a copy that a build wrote |
  | A file that is a parent of others and lists no module | A project of its own, by the first rule |
  | A directory with a `pom.xml` and Gradle files | A `maven` project. No `jvm` project is reported for that directory |

- **The resolver is called** once for each member, with the POM files of the target as its files (every
  `pom.xml`, and every file that one of them names as a module or as a parent's path) and the project's members
  as its members (37b, rule 3).
- **Members.** Every `pom.xml` of a project is a member, the root as `.`. A path starts at the member that declares
  its first step. A sibling module on a path is a step like any other package.
- **Direct** means that a member of the project declares the package. **Development** is `dev` of the inventory
  (D-4): a package that is `test` in every member that holds it. A package that is production in one member is
  production.
- **`provided` and `system`** are production. The scope word stays in the inventory, and a limit of the project
  counts them. Why a limit and not a new field of a library: the findings schema stays as it is.
- **Fix target of one advisory.** Take every `affected` entry of the advisory for this package and every range of
  type `ECOSYSTEM` in it. The range that holds the installed version, in Maven's order, gives its `fixed` event.
  Several entries that hold it give the highest. `last_affected` gives no target. No range that holds it gives no
  target, and the advisory is recorded as one without a fixed version is recorded today. Rejected: the lowest
  `fixed` above the installed version over all ranges, which names a fix of another release line. The advisory
  detail of the existing ecosystems takes the lowest fix across entries; that stays for them.
- **Fix target of a library** is a release that Maven Central holds:
  1. Eligible releases are the listed ones above the installed version, in Maven's order, that
     `model.MavenEligible` accepts: no pre-release, of the installed version's flavour, and numbered by date only
     when the installed version is. A version is numbered by date when its first number has six or more digits.
  2. An advisory decides when at least one of its ranges holds the installed version and ends in `fixed`, and at
     least one eligible release is outside all its ranges. One that no eligible release leaves is set aside.
  3. The target is the lowest eligible release outside every range of the deciding advisories. Without a
     deciding advisory, or such a release, there is no target.

  Every other advisory is unresolved. So is one where a second range holds the installed version and ends in
  `last_affected` or is open, although it decides: `settleLastAffected` can settle it, and names the last
  affected version. The reader's own fix (`Patched`) keeps its meaning. Why the two parts of rule 2: a
  `last_affected` says nothing about a fix, and `model.NodeFix` lets only a fix move the target too. The target
  that clears everything known, with what else it moves, is the work of the recommendations. Each target is for
  one library alone; the targets of a project need not fit together.
- **A library without a target** is counted by `fixes_not_provided` when an advisory names a fixed version for the
  installed one, and by `fixes_not_named` when none does. `targets_not_audited` counts the libraries with a
  target. The three together are all vulnerable libraries.
- **The release lists** come from the run's one registry, only for packages with an advisory, and are saved in the
  inventory's `releases`. A list that cannot be read makes the project `failed`, as any other `Unreadable`. A
  saved run without a list that it needs is refused, and the message names the packages.
- **Advisory detail does not set the fix of a Maven library.** The step that fills fixes from advisory detail takes
  the lowest `fixed` of any entry, sets it as the library's target and takes the advisory off the unresolved list.
  That can name a version inside another affected range, and it would undo the two rules above. The scanner's
  output already holds the ranges that this step reads, so for Maven the reader's result stands. The step does
  this for Yarn today; that is recorded in the pull request for the owner and not changed here.
- **`audit ingest` with supplied evidence.** No flag supplies evidence for a Maven project in this lane. In an
  `audit ingest` without `--raw`, a Maven project is `failed`, with the reason that a Maven project is audited by
  `audit run`, as the Yarn path marks a project without supplied evidence. The other projects are read.
- **Outcome.** The classes are those of 37b, rule 2. When members of one project end in different classes, the
  project takes the first of this order: `Unreadable`, `Unresolvable`, libraries kept. The reason names the
  members in the order of their paths.

  | Case | Status | Libraries | Reason |
  |---|---|---|---|
  | Every member resolved, nothing was left out in the project's files, every package is held, the scanner reported on each | `audited` | All | — |
  | A package has `Missing`, or a member has the limit `declarations_not_read` | `failed` | Kept | Names up to five of them, with the document that Maven Central does not hold or the reason the declaration was left out, and the count |
  | The registry holds a package's document and Maven cannot use it | `audited` | All | —. The limit `registry_documents_not_read` names the package |
  | `Unresolvable` | `failed` | None | "Audit cannot resolve `<file>`:" and the text. Then, when the list is not empty: "Not on Maven Central, and Audit reads no other repository:" and the documents |
  | `Unreadable` | `failed` | None | "Maven Central could not be read:" and the path with its cause, or the bound |
  | The scanner fails | `failed` | None | As the Yarn path words it |
  | The scanner leaves out a package of the inventory | `failed` | Kept | As the Yarn path words its cross-check |
  | The inventory has no package | `audited` | None | —. The scanner's answer for an empty input is taken as clean, as the Yarn path takes it |

- **`osv-scanner.toml`** beside the root `pom.xml` is copied beside the scanner's input, and the project gets the
  limit that a Yarn project gets for it, with `pom.xml` where that text names `yarn.lock`. The run saves the file as
  a run of a Python lockfile does: `sources` of the project holds one entry with the `source` `osv-scanner.toml` and
  its copy `raw`. The limit is read from there. Without the file there is neither. Why: the file can hide advisories,
  so the Agent has to compare it with the commit. A project that ended before the scan has no `sources`.
- **Limits.** The limits of a project are those of its members, joined by kind. A subject that several members
  give is counted once. The text of a limit is its count and the words below; the subjects are in the inventory.

  | Kind in the inventory | Text of the limit |
  |---|---|
  | `registry_declarations_not_read` | `<n>` declarations in packages of Maven Central could not be read; what they bring in is not in the inventory |
  | `repositories_not_contacted` | `<n>` repositories that `pom.xml` names were not contacted; only Maven Central was read |
  | `profiles_not_active` | `<n>` profiles of the project's `pom.xml` files were not active; a build that activates one can install other packages |
  | `profile_conditions_not_read` | `<n>` profile conditions could not be read; those profiles were left off |
  | `registry_documents_not_read` | `<n>` packages have a POM that Maven cannot use; Maven installs such a package without its dependencies |
  | `registry_not_asked_for_own_name` | `<n>` modules of the project are required with a range, and only the project's own versions were looked at |
  | `registry_profiles_not_judged` | `<n>` profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages |
  | `files_not_read` | `<n>` parents or modules that `pom.xml` files name could not be read, for example because of a link; a parent was then looked for among the project's modules and on Maven Central, and a module was left out |
  | `java_level_unknown` | `<n>` profiles that a JDK activates were left off; `pom.xml` states no Java level in `maven.compiler.release`, `maven.compiler.target` or `java.version` |
  | `java_level` | profiles that a JDK activates were evaluated for Java `<levels>` |
  | `relocated` | `<n>` packages were moved by their publisher; the inventory names the new coordinates |
  | `provided` | `<n>` packages have the scope `provided` or `system`: the build expects the server to supply them. They are reported as production |

  `registry_documents_not_read` is a note and no gap: the inventory holds what Maven installs. It also counts a
  package that was read and then lost to another version. `registry_not_asked_for_own_name` is a gap: Maven can
  take a higher version of the module from the registry.
  `registry_profiles_not_judged` is a gap, as `java_level_unknown` is: packages can be missing. 37e words the gaps
  in `NotChecked`.

  `declarations_not_read` is not in this table: it fails the project and is its reason. `provided` is counted by
  this slice from the scopes; the other kinds come from the resolver.

- **Inputs of the project** are those of its passes, as for Yarn. The `pom.xml` files and their digests are in the
  inventory's modules (37c), not on the project. Every other path of the target that Audit read or looked for
  because of the project's files is in the inventory's `files`, with what was found there. This is written where
  Audit reads, by `Discover` and the run, and not by the resolver:

  | What a file names | Path in `files` | State |
  |---|---|---|
  | A parent or a module with a file there, also a parent that the resolution did not take | That file. A member's own file is not repeated | `read` |
  | One with nothing there, also a module that only a profile lists | The path itself when it ends in `.xml`, and else its `pom.xml` | `absent` |
  | One that is a link or lies behind one, a directory with the name of a file, a file that cannot be read or has more than 64 MiB | The path where that is | `unreadable` |

  A parent's own parent counts too. The modules of a parent that is no member do not: they decide nothing for this
  project. A place outside the target is not looked at. A path that no inventory can hold, such as one with a colon, is
  counted in `files_not_named`.
- **A link is not followed, and Audit says so.** A module that is a link fails the project as one without a file does,
  unless only a profile lists it. For that module and for a parent there is the limit `files_not_read`. When the
  project cannot be resolved, the reason names it.
- **`--offline`** keeps its meaning: it concerns advisory detail. A Maven run still needs Maven Central, and says so
  when it cannot reach it.
- **The transport** of the registry client is the one that the run's environment hands to its other registry
  clients, so a test can replace it.
- **The offline fixture is the probe**, not a sample. Why: its three `pom.xml` files are ours, its documents are
  already the fixture of 37b, and it holds every hard form. The samples are checked live, once.

## 5. Acceptance criteria

Tests are in `audit/cli` unless a package is named. "The probe run" is `audit run` on the probe with the saved
documents as the registry and the saved scanner output behind a stand-in tool, as `TestYarnRun` does it.

1. The probe run reports one project: ecosystem `maven`, tool `osv-scanner` 2.7.1, status `audited`, three members
   `.`, `app` and `lib`, and no lockfile. `TestMavenRun`.
2. Its inventory equals the trees of real Maven: 1 package in the root, 30 in `app`, 17 in `lib`, with scopes, and
   each module names its `pom.xml` and that file's digest. Its libraries are the union. `TestMavenRun`.
3. Its findings are those of the scanner fixture: 32 packages in the project, 10 of them vulnerable; 9 of the 10
   are in `app` and 5 in `lib`. Every vulnerable library has at least one path, and each path starts at a
   declaration of a member and ends at the library. `TestMavenRunFindings`.
4. Its limits are of exactly five kinds: `java_level`, with `17` from `maven.compiler.release`; `relocated`, one
   pair; `profiles_not_active`, one profile, `by-property`; `provided`, one package;
   `registry_profiles_not_judged`, three profiles of Netty's parent. A subject that three members
   share is counted once. `TestMavenRunLimits`.
5. Fix targets, on advisories written by hand in `internal/parse/osvscanner`: the range that holds the installed
   version gives its fix; `2.9.10.8` is read as above `2.9.10`; two entries for one package give the highest; a range
   of another release line gives nothing; `last_affected` gives nothing. For a library with two advisories, where
   the target of the first lies inside the range of the second, the library's target is the fix of the second; an
   advisory without a target is listed as unresolved. An entry with `fixed` and one with `last_affected` that both
   hold the version give no target. `TestMavenFixTarget`, one table. The target among the releases of Maven Central,
   with the libraries of the samples as rows, and the reason where there is none: `TestPublishedFix`. The three
   limits together count every vulnerable package: `TestMavenRunLimits`, `TestMavenTargetsArePublished`. On a whole
   run with advisory detail, the target and the unresolved list of such a library are those of the reader. `TestMavenDetailKeepsTheFix`. The same
   rows, given to the range statement of `internal/report` and to the range coverage of `internal/enrich`, give the
   same answers. `TestMavenRangeReadersAgree`.
6. With one declared package answered "not found": status `failed`, the reason names it, and the other libraries and
   their advisories are in `findings.json`. `TestMavenRunNotFound`.
7. Each other row of the outcome table gives its status, its libraries and its reason, and the saved run of each
   replays to the same bytes. `TestMavenRunFailures`, one table: a declaration that was left out, a parent that is nowhere, the registry failing, the scanner failing, the
   scanner leaving out one package, a project without packages, a `pom.xml` that cannot be read as a project (the project ends too
   early; a closing tag too many). The digest of a parent that is no module is saved and kept by a replay:
   `TestMavenRunSavesOtherFiles`.
8. Each row of the discovery table gives its result. A target with a `pom.xml` and a `package-lock.json` in two
   directories reports both projects, each by its own rules. A target with only `build.gradle` reports `jvm`,
   unsupported, as today. `TestMavenDiscovery` in `internal/run`.
9. `audit ingest --raw` on the saved probe run, in an empty directory and with a transport that refuses every
   request, writes files equal byte for byte to the first run. `TestMavenReplayIsByteEqual`.
10. `sbom.cdx.json` of the probe run lists each package once with a package URL of type `maven`, and validates as the
    other SBOMs do. `TestMavenSBOM`.
11. A module directory named `raw` does not make the Agent's copier or `CheckBundle` take a `pom.xml` for a file of
    the run. `TestMavenModuleNamedRaw`. An `osv-scanner.toml` beside the root gives its limit.
    `TestMavenScannerConfigIsSaved`.
12. `audit ingest` without `--raw` on a target with a `pom.xml` and a Yarn project, with evidence supplied for
    Yarn, reads the Yarn project and marks the Maven project `failed` with its reason. `TestMavenInIngest`. `audit
    tools` names OSV-Scanner as the tool of Maven, and a missing or older scanner gives the Yarn path's
    message. `TestMavenTools`.
13. The goldens of the existing ecosystems pass without `-update`. The new goldens are only under
    `audit/testdata/maven/`.
14. The guides name Maven in each place where they list the ecosystems, with what is not there yet, and the
    documentation tests pass.
15. **Live, once, recorded in the pull request:** `audit run` on copies of verademo, WebGoat and BenchmarkJava gives
    78, 243 and 132 packages, with versions and scopes equal to the trees of step 0. For each, OSV-Scanner on the
    build's own inventory of step 0, run the same day, gives the same vulnerable packages and advisories as the run.
    The time and the number of registry documents of each resolution are recorded.

## 6. Test strategy

- The probe run is one fixture read by criteria 1 to 4, 9 and 10. The scanner's output for it is made once, with
  the real scanner on the inventory that this slice writes, and saved without paths of the machine.
- Failure cases change the registry's answers or the scanner's output, not the fixture files.
- The fix target is a pure function with a table. It is the part where a wrong answer would look right.
- Criterion 15 is a check, not a test: it needs the network and the samples. Its outputs go to
  `<container>/_test-findings/audit-37/` and its numbers into the pull request.
- Each limit that the probe does not show gets one case here with a `pom.xml` written for it, at the level of
  the limit's text.

## 7. Execution sequence

**First failing test:** `TestMavenDiscovery`: a `pom.xml` gives a `maven` project with its members.

1. Discovery and the tool check.
2. The inventory writer, from the graph of 37b. Criterion 2 at the level of the inventory.
3. The scanner's input and the run, with the stand-in tool. Make the scanner fixture.
4. The scanner reader for `sbom` and the fix target.
5. The normalizer: direct, scope, paths, the coverage check. Criteria 1 to 4.
6. Outcomes and limits. Criteria 6 and 7.
7. Record and replay. Criterion 9.
8. Findings file, SBOM, advisory detail.
9. The guides.
10. The live check.

## 8. Halt conditions

- Criterion 15 differs from step 0 in packages, versions or scopes for any sample.
- The scanner, given the inventory of two modules in one file, reports a package twice or drops one.
- The saved run cannot hold a Maven project in one of the three states of 37c without a change that 37c did not make.
- A guide or a golden of an existing ecosystem would change.
- The slice passes the warning of counted files: move discovery below it as the [plan](README.md#pull-requests)
  says, and say so in the run log.

## 9. Definition of done

- [ ] Criteria 1 to 15 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request shows the report of the probe run and the table of criterion 15.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

Decisions of the lead, 2026-12-25:

- A module without a file that only a profile lists does not fail the project. The limit `modules_not_read`
  counts it.
- The fixes of an advisory that projects of two ecosystems share are compared apart for each version scheme.
- The ecosystem table says that advisory detail leaves the fixes of Maven (`ReaderFix`), so no code tests the name.

Changes while building:

- The scanner is checked before the resolution, so that a missing scanner costs no request.
- A module whose path a saved run cannot hold, such as one with a colon, fails the project. A backslash in a path to
  a module or a parent is a slash, as for Maven.
- A network error in a reason holds no address of the machine.

Review pass 1:

- What the inventory lacks is asked after every way through the scanner's output, so a project whose only
  dependency could not be read is `failed` and not clean.
- A fix target must be a release that Maven Central holds (lead's decision; section 4). Why: 5 of the 40
  targets of the samples were not published.
- The comparison of the sources and the last affected versions use Maven's order (`rangePolicy`). Candidates and
  recommendations ask `versionPolicy`, which has no Maven row.
- The limit `targets_not_audited` says that a target can have advisories of its own. The limits have singular forms.
- A `repositories_not_contacted` subject keeps only the scheme of an address that is not `http` or `https`.

Review pass 2 (lead's decision; section 4):

- The fix target rule was, after pass 1: the lowest release at or above the reader's own target, outside the
  ranges of every advisory that some release leaves. It let `last_affected` move a target across major lines
  (`spring-core` 5.2.7.RELEASE to 6.0.0, with a new high advisory), and a fixed version that was never published
  (`htmlunit` 3.0.0) blocked the fix of another advisory.
- Now only an advisory with a fixed version moves the target, one that no release leaves is set aside, and the
  reader's own target is no floor.
- A release numbered by date does not follow one that is not, nor the reverse (`dom4j` 20040902.021138 after 1.6.1).
- `targets_not_published` said that a fix "is not published" when Maven Central holds it in another flavour
  (`guava` 20.0). `fixes_not_provided` and `fixes_not_named` replace it.
- A run without its release lists is refused with the names of the packages.
- The guide says that build plugins are not audited.

The resolver's new core (37b, through 37c):

- `managed_not_applied` is gone, because managed scopes and exclusions are applied. `registry_documents_not_read`
  and `registry_profiles_not_judged` are new.
- `Inventory.Files` holds the files of the target that were read and are no module's manifest.
- A `pom.xml` that Maven refuses makes the project `failed`. It was read leniently and reported as clean
  (review pass 2, finding 4).
- Of the probe run's expected values, only the limits changed: the new kind, with three profiles.

Review pass 3, and the resolver's third review (37b, through 37c):

- The resolver reads a `pom.xml` that starts with a byte order mark. Runs with the mark on the root and on a module
  give the findings of the run without it.
- `Inventory.Passed` held the places where a parent was looked for and not taken; it is gone again, see below. All
  members of a project share
  one parse of the documents (`maven.Options.Parsed`).
- `registry_not_asked_for_own_name` is new. The text of `registry_documents_not_read` is true for a package that was
  lost too.
- An installed pre-release loses the date-qualified releases of its own line and gets a `major` target:
  `jetty-server` 9.4.0.RC1 does not get a 9.4 release such as 9.4.51.v20230217. The rule stands: such a qualifier is
  another flavour than `RC1`.

From the review of the Agent slice (38f, pass 2):

- The run saves the `osv-scanner.toml` that the scanner used, in `sources` of the project. Before, it saved the limit
  only, so an uncommitted file could hide an advisory and nothing showed it. The Agent's copy of a saved run
  (`agent/internal/comparison/snapshot_manifest.go`) takes the file along, or `audit compare` on the copy fails.

From the review of the Agent slice (38f, pass 3):

- `Inventory.Files` is one list of every path that was read or looked for, written where Audit reads. It replaces the
  files that the resolver named as used and the list `passed`, which had no place for a module without a file. The
  resolver's `Graph.Passed` is no longer used.
- A parent or a module that is a link is no longer treated as absent: `files_not_read`.

From the resolver's third and fourth review (37b):

- **Audit does not check whether Maven would build a file.** The resolver refuses a file of the project only when it
  cannot be read as a project: it is no XML that can be parsed to its end, its root is not `project`, or something
  stands outside the root. Before, it refused more, and among it files that Maven builds, such as real POMs with
  `child.*` attributes on `<scm>`. A file that Maven refuses for another reason is read on.
- A backslash in a path to a parent or a module is a slash, as for Maven. Such a place is named in `files` like any
  other.
- An edge of the resolver's graph says what was asked for before management. The inventory does not save it yet; no
  reader of the inventory uses it.
- **After the resolver's fourth review:** a declaration of a project's file that the reader did not read, such as
  a dependency in a misspelt list, is named in `declarations_not_read`, so the project is `failed` with the packages
  that could be read, and no longer reads as clean. The guide says what Maven Central is asked about a project's own
  names: one POM, when a file names another version of a module, a parent or an imported BOM.

From the fourth review of #719:

- `files_not_read` says that the parent or module could not be read, and gives a link as an example. Before, it named two
  causes, and a file without read permission, a file over 64 MiB and a name that is too long are neither.
- **Review pass 4:** no boulder, no rock, 5 pebbles. No wrong package, version, scope, edge, status or fix target was
  found. (1) The guide said that Maven Central is asked nothing about a project's own names. That was false for a
  BOM of the target that is no module, for another project of the target, and for the release list of
  a module whose coordinates have a public advisory. The guide now says what is asked, and points to what the
  scanner sends to OSV, a project's own modules among it. (2) `files_not_read` said that a parent was then looked
  for on Maven Central; it is looked for among the project's modules first. (3) The guide named 64 MiB as the
  bound; a file over 8 MiB that is read fails the project. (4) `TestPublishedFix` has a row with an older release
  outside the range, so that a target below the installed version fails a test. (5) Three names in this page
  were stale. Sand stays: two modules that name one link are counted once; a malformed scanner configuration
  gives the scanner's exit code as the reason; a target that is a module of a larger project; letter case on a
  disk that ignores it.
- **Bounded pass 5 on that change:** nothing broke; 1 rock and 3 pebbles in text. (1) "A module that your files refer
  to at its own version is not asked for" is false in one layout: a module that writes its own version with a
  property, whose parent is a module of the project that does not lie at its `relativePath`. The cause is in the
  resolver, which asks the registry before it knows the members; it is recorded for the resolver's next change. The
  guide names the exception until then. (2) The guide now names the request for a list of versions, and a parent
  whose coordinates differ. (3) The pull request text no longer says that packages are reported for a project
  without an inventory. (4) The change-log row above said "BOM or parent"; a parent at its `relativePath` is read
  from the target.
