# Audit 37b — Resolve a `pom.xml` to a graph, as Maven does

[Plan](README.md) · **Branch:** `audit-37b-maven-resolver`, on `audit-37a-ecosystem-table`.
**Size:** 22 counted files in two packages, plus fixtures. **Evaluator change:** none.

## 0. Capability

The package `audit/internal/parse/maven` takes one `pom.xml` of a project, the other `pom.xml` files of the
target and a registry. It returns the packages that Maven would install for that file: name, version, scope,
whether the file declares it, and the edges between them. It says what it left out or could not know, each time,
and it fails where no graph can be given. A small leaf package gives Maven's version order to the resolver and
to the rest of Audit. The tests run without network, against results that real Maven wrote.

**Why it is built this way.** Maven has no lockfile, so the graph has to be computed. The first build of this
slice let Google's `deps.dev/util/resolve` choose the versions. A review on 2026-12-25 showed that the library
gives another graph than Maven, without a word, in ordinary arrangements: two artifacts of one package, a hard
version that overrules an earlier choice, a relocated package. Repairing each one would have been a growing list
of cases. The slice now does what Maven's own resolver does, in the same two steps and the same order, and is
compared with Maven on whole trees.

## 1. Required reading

- [Plan](README.md): decisions D-1, D-3, D-4, D-5, D-9, and the [rules](README.md#rules-for-the-implementing-session).
- [Design principles](../../../standards/design-principles.md), above all "nothing fragile" and the stop rule.
- [Results of step 0](../../../evaluation/audit-java-step-0.md): "The Java version", "What this does not show".
- `audit/internal/parse/maven/testdata/oracle/README.md`: how a set of projects is made and compared.
- `deps.dev/util/maven` in the module cache: `Project`, `Dependency`, `Profile`, `MergeParent`, `MergeProfiles`.
  The resolver uses its types and asks it one profile condition at a time. Nothing else of it is called.
- The retry policy to copy: `audit/internal/enrich/client.go`.

## 2. Invariants

- The package reads the registry it is given and the files it is handed, and nothing else: no environment variable,
  no `settings.xml`, no credential.
- It never contacts a repository that a `pom.xml` names. It names them, without what can hold a credential.
- **Nothing disappears.** Every declaration of a POM that is read becomes a requirement or an entry of what was
  left out. Every difference from Maven that the resolver can know of is a limit, a mark on a package or an error.
- A document that the registry does not hold (not found) and a failure to read it (anything else) are told apart
  at every call.
- The result is the same for the same inputs: nodes, edges and limits are sorted, and no map order reaches the
  output.
- No list of package names, groups or frameworks appears in the code. Maven's own table of dependency types
  (`test-jar`, `war` and nine more) is Maven's, and is the only table.
- The work is bounded, and the context ends it.

## 3. Scope

| Files | Change |
|---|---|
| `go.mod`, `go.sum` | `deps.dev/util/maven` at the pin of D-1. `deps.dev/util/semver` only as its indirect requirement. `deps.dev/util/resolve`, gRPC and protobuf are not required |
| `audit/internal/parse/maven/resolve.go` | `Resolve`, the errors, the second resolution, the limits |
| `…/pom.go`, `source.go`, `replace.go`, `profile.go`, `account.go` | The one reader of a POM: parents, profiles, management, properties, what was left out; the strict reading of the project's own files |
| `…/collect.go`, `describe.go`, `artifact.go` | Step 1: collect every path |
| `…/groups.go`, `settle.go`, `javaorder.go` | Step 2: settle versions and scopes |
| `…/graph.go` | `Graph`, `Node`, `Edge`, `Limit`, sorting |
| `…/registry.go`, `links.go` | `Registry`, the HTTP registry, the registry of saved documents, the links of a file |
| `…/*_test.go`, `testdata/` | The tests of section 6 and their fixtures |
| `audit/internal/mavenorder/order.go`, test, `testdata/` | The resolver's version order and its reading of a requirement |
| `audit/internal/model/maven_version.go`, test | Maven's version scheme for Audit; `MavenCompare` is `mavenorder.Compare` |
| `docs/contributing.md` | One paragraph: how the fixtures were made and how to refresh them |

**The pin of D-1:** `deps.dev/util/maven v0.0.0-20260928000106-0e158e8db197`.

**Out of scope:** discovery, the command line, the inventory file, a shared cache (D-6), Gradle, the Java level
from the compiler plugin's configuration, and dropping `deps.dev/util/maven` (see "What remains", section 4).

## 4. Decisions

### The shape

```go
type Registry interface {
    Document(ctx context.Context, path string) (data []byte, found bool, err error)
}

type Options struct {
    Files   map[string][]byte // the POM files of the target, by target-relative path
    Members []string          // the files of this project: its root and the files it lists
    Parsed  *Parsed           // optional: one value for all resolutions of a project, so that each file is parsed once
}

type Graph struct {
    Name, Version string // the file's own coordinates
    Nodes         []Node
    Edges         []Edge
    Files         []string // the files of the target that the resolution read, sorted
    Passed        []Passed // the places of the target where a parent was looked for and not taken
}

type Passed struct{ Path, SHA256, Reason string } // SHA256 is "" when no file is there

type Node struct {
    Name, Version, Scope string // Name is groupId:artifactId
    Direct               bool
    Missing              string // the document that the registry does not hold, or ""
    Invalid              string // why a document of the package cannot be used, or ""
}

type Edge struct{ From, To, Requirement, Scope string } // From and To are Name@Version; the file itself is ""

type Limit struct {
    Kind     string
    Subjects []string
}

func Resolve(ctx context.Context, registry Registry, file string, opts Options) (Graph, []Limit, error)
```

`Files` names the file itself, its parents in the target, the BOMs that it imports from the target, and the same
for every module of the project that was collected. A parent that is reached by a path decides versions as the
file does, also when it is no module and is not named `pom.xml`; 37c writes those that are no module's own file
into the inventory with their digests, so that a reader can tell when one changed. `Passed` names the places
where a file looked for its parent and took none, because no file is there or the file is another project: the
parent then comes from the registry. One rule covers both lists: every place of the target that decided the
graph is named, used or not.

A node is a package. Maven settles a version for an **artifact**: a package with the extension and the classifier
of its file. A package with two artifacts at one version is one node with the widest of their scopes. A package
with the file's own coordinates is the file: edges end at `""`.

### Three rules

**Rule 1. One reader of a POM, and it accounts for every entry.** The same function reads a file of the target
and a document of the registry: it merges the parents, applies the active profiles and the management, replaces
the properties, and returns the requirements and what it left out. A declaration, a management entry, a BOM
import and an exclusion each have exactly one end: a requirement or an applied exclusion; merged, when another
entry with the same key takes its place; management in use; or left out, with a reason.

| Where the entry was left out | Result |
|---|---|
| In a file of the project, or a file it inherits from | Limit `declarations_not_read`. 37d makes the project incomplete |
| In a document of the registry: a declaration that Maven follows, or an exclusion of one | Limit `registry_declarations_not_read` |
| In a document of the registry, any other entry | Nothing. It cannot change the graph |

The reader follows Maven's own order of work, because the result depends on it:

- A POM, its active profiles and its parents are merged **before** properties are replaced, by the key that the
  POMs write. Two declarations that only a property makes equal both stay.
- In one POM, the last of two declarations with one key counts, at the place of the first.
- Two management entries with one key: with a parent that has management, or with an import, the last one stays.
  Otherwise both stay, and each value comes from the first that states it.
- Every import of a POM is read, also two of one BOM at two versions.
- `project.*` and `pom.*` are the model's own values. A bare `version`, `groupId`, `artifactId`, `packaging` or
  `parent.version` is one when no property has the name.
- A parent that is named with a range is the highest listed version in it. A range without an upper end is refused.

**Rule 2. Two classes of failure, by where they come from.**

| Class | When |
|---|---|
| `Unreadable` | The registry returned an error, a bound was passed, or the context ended. It carries the path or the bound |
| `Unresolvable` | Anything else that ends a resolution. It carries the file, the reason, and every document that the registry answered "not found" for |

`Unresolvable` is: a file of the project that Maven refuses; a parent or an imported BOM of a file of the project
that is nowhere; coordinates of the file that cannot be read; two members with the same coordinates; a file that
declares itself; a range that no listed version meets, or on a package that is not held; ranges that no version
satisfies together; a range text that cannot be read.

**Only a file of the project can fail the project for what it holds.** A package of the graph is marked and stays:

| Mark | When | In Maven |
|---|---|---|
| `Missing` | The package's own document, or a parent or imported BOM of it, is not held | The own document: a warning. A parent or a BOM: the build fails. Audit goes on in both, because a private package is ordinary |
| `Invalid` | Maven calls the model of the package invalid, or a document of it cannot be used for another reason: a bound, a circle of relocations | A warning, and the package without any of its dependencies. For a circle of relocations Maven itself does not end |

**One place says what Maven calls invalid** (`validity.go`). It follows Maven's own validation of a model, for the
parts that the resolver reads, and for every entry of the model: a `test` dependency without a version makes the
whole POM invalid, although nobody follows it.

| Rule | A POM of a package | A file of the project |
|---|---|---|
| The document is well formed to its end, with nothing but space, comments and a byte order mark outside the project; no element that the resolver reads holds one of its parts twice | `Invalid` | Refused |
| `modelVersion` is stated | `Invalid` | Refused, also when it is not 4.0.0 |
| The POM's own group and artifact, and those of every declaration and management entry, are ids: letters, digits, `-`, `_`, `.` | `Invalid` | Refused, unless a property is not set in it (named, see below) |
| Every declaration has a type and, after management, a version. An element that is written and empty is not filled | `Invalid` | An empty element: refused. No version at all: named, see below |
| An import has a version | `Invalid` | Named, see below |
| A `system` dependency names a file by an absolute path; no other dependency names a file. `${basedir}` is absolute only in a file of the project | `Invalid` | Refused |
| A parent has the packaging `pom`; a POM that lists modules has it too; `<packaging/>` is not empty | `Invalid` | Refused |
| No property reads itself | `Invalid` | Refused |
| No two profiles with one id; no import with a classifier; `optional` is `true` or `false`; no `\ / : " < > \| ? *` in a version | Not a rule for Maven there | Refused |
| No unknown element, no attribute and no text between the elements, in `project`, `parent`, `profile`, `activation`, the dependency lists, `dependency` and `exclusion`; the XML declaration stands at the start | Not a rule for Maven there, except the declaration | Refused |

**Named and not refused, in a file of the project:** a declaration or an import without a version, and an entry in
which a property is not set. Maven refuses the file; Audit leaves the entry out, says `declarations_not_read`, and
37d makes the project incomplete.

**Refused by Maven and not by the resolver, in a file of the project:** an unknown element, attribute or text
inside `build`, `reporting` and the other elements that the resolver does not read; a prefix on the root element
(`<m:project>`); a packaging that no plugin of the build defines; a build extension that is not held.

A file is read in UTF-8, in UTF-16, and in any encoding that keeps ASCII. A UTF-16 file is read and never changed.

**Rule 3. The project is what Maven builds together.** Unchanged from the first build: the files that the caller
hands in; a parent in the target at its `relativePath`, when group and artifact are the reference's and the version
is, or is inside its range, or holds `${`; the coordinates of a file after its parents are merged and its
properties replaced; a dependency on a member found among `Options.Members` before the registry is asked; limits
that belong to the file that was resolved. A range on a name of the project is answered from the members only: the
registry is never asked for such a name, and `registry_not_asked_for_own_name` says that Maven would also have
looked there. A parent or an import can be named with `LATEST` or `RELEASE`.

### The two steps, and a third

**Step 1. Collect every path** (`collect.go`). Every dependency becomes a node of a tree. As a dependency is read,
in this order:

1. It is dropped when an exclusion of the path names it, or, below the first level, when it is `test`, `provided`
   or optional.
2. The file's management is applied: the version, the scope and the optional mark below the first level, the
   exclusions everywhere. The file's own declarations took version, scope and exclusions when the file was read.
3. The version text is read. A plain version is a wish. A range is hard, and gives one node for each listed
   version in it.
4. The package is read, and its relocations are followed to the end. The requirement is then collected again
   under the new name: exclusions and management are asked once more, for that name.

The same package, stated with the same type, below the same exclusions has its dependencies collected once. A
package that is its own ancestor takes the ancestor's dependencies and is not read again. A `system` declaration
and a `war`, `ear` or `rar` have no dependencies.

**Step 2. Settle** (`groups.go`, `settle.go`). The nodes of one artifact are one group, and a relocated node joins
the groups of its old and new names. Groups are settled from the file outwards, so that a node below a loser never
has a say. In a group:

- The nearest node to the file wins, and of two at the same depth the first.
- A range overrules: every node whose version is outside it is out, also one that was chosen before. No node left
  is `Unresolvable`.
- Of the versions of one range the highest wins.
- The winner takes the scope of the file's declaration, the first one first. Otherwise it takes the widest scope
  that a path to any node of the group hands down: `compile`, `runtime`, `provided`, `test`, and `system` only
  when nothing else is given. A scope that management set does not change with the path.
- The losers go, with everything below them.

Where artifacts need each other in a circle there is no "outwards". Maven then takes the group nearest to the
file, and walks a Java hash set to find it; `javaorder.go` walks in the same order.

**Step 3. Once more, with the settled versions** (`resolve.go`). Maven resolves a project before every step of a
build that needs its dependencies, and from the second time on it asks for each declaration of the file at the
version that the first time settled. The trees that `dependency:tree` prints and the inventories that Maven's
plugins write are of such a later time. So when the version of a declaration was overruled, or the declaration
is a range, both steps run again with the settled versions.

### The other decisions

- **One registry interface, two implementations:** the HTTP registry and the registry of saved documents.
- **Profiles of every parent are activated before the child inherits from it.** A condition is evaluated only when
  the files answer it: the Java level and properties. A property counts as not set.
- **The Java level (D-3)** is the first of `maven.compiler.release`, `maven.compiler.target` and `java.version`
  that gives a number, read with the JDK profiles off. Maven judges by the Java that runs the build; `java_level`
  says which level the resolver used instead.
- **Profiles in the documents of others** are judged the same way. One that the files cannot judge is named, when
  it would change what the document requires: a management entry, a declaration that Maven follows, or a property
  that a text of the model reads.
- **A scope that Maven does not define** is `compile` in the graph. Maven keeps the text and treats the dependency
  as a `compile` one.
- **`LATEST` and `RELEASE`** are the versions that the registry's list names for them.
- **The version order** is that of Maven's resolver, in `audit/internal/mavenorder`, which imports nothing of
  Audit. `1.0` and `1.0.0` are one version, `2.01` is `2.1`, a number of any length is a number. `model.MavenCompare`
  is the same function, so Audit has one order. The other functions of the scheme are unchanged.
- **The HTTP registry** retries as the advisory client does. It follows no redirect and uses no proxy. 404 is "not
  found"; every other end is an error.

### Bounds

| Bound | Value | Passing it |
|---|---|---|
| One document | 8 MiB | `Unreadable` |
| Documents of one resolution | 5,000 | `Unreadable` |
| Parents of one POM | 100 | `Unreadable` |
| One text after its properties are replaced | 1 MiB | In a file of the project `Unreadable`; in a document of the registry the package is `Invalid` |
| All replaced text of one resolution | 32 MiB | `Unreadable` |
| Collected dependencies | 250,000 | `Unreadable` |

Each property is replaced once for a model. The context is checked before every document, for every collected
dependency and for every group that is settled.

### Limits

| Kind | Subject |
|---|---|
| `declarations_not_read` | The file, the entry and the reason |
| `registry_declarations_not_read` | The document, the entry and the reason |
| `registry_documents_not_read` | The package and the reason: a package with `Invalid`, also one that was collected and lost |
| `registry_profiles_not_judged` | The document, the profile and the reason: its condition is about the computer that builds, the project states no Java level, or its property counts as not set |
| `repositories_not_contacted` | The file and the repository's address |
| `profiles_not_active` | The file and the profile, for a profile of the project that holds anything and is off |
| `profile_conditions_not_read` | The file and the profile |
| `java_level`, `java_level_unknown` | The file with the level and its property, or the file and the profile |
| `relocated` | The old and the new coordinates |
| `registry_not_asked_for_own_name` | The module of the project that is required with a range |

`managed_not_applied` is gone: managed scopes and exclusions are applied.

### What remains different from Maven, and says so

| Difference | How it is said |
|---|---|
| In a file of the project, a declaration or an import without a version, or an entry with an unset property: Maven refuses the file; Audit leaves the entry out and resolves the rest | `declarations_not_read` |
| A property that only the build's computer sets, such as `java.specification.version` | `declarations_not_read` or `registry_declarations_not_read` |
| In the POM of a package, a version in which a property is not set: Maven keeps the text as the version and finds no such package; Audit leaves the declaration out | `registry_declarations_not_read` |
| A profile of another document that the files cannot judge, also one with the property `packaging`, which Maven 3.9 answers from the model | `registry_profiles_not_judged` |
| A profile of the project with a property condition counts as not set | `profiles_not_active` |
| A JDK condition: the stated level and not the Java that builds | `java_level` |
| A package whose parent or BOM is not held: Maven fails | `Missing` |
| A range on a module of the project: Maven also takes versions that the registry holds | `registry_not_asked_for_own_name` |
| A package that Audit cannot read and Maven can: a bound was passed | `Invalid`, `registry_documents_not_read` |

**What remains and is not said.**

- The four refusals of a file of the project that the resolver does not make (rule 2).
- A relocation that a parent POM states for its children is not read.
- A Java hash set with nine or more entries in one place of its table is walked in another order by Java. That
  needs nine group numbers that agree in their last six bits below one parent.
- Where a circle of artifacts meets ranges, Maven 3.9.12 can end with a `StackOverflowError`. The resolver gives a
  graph, in which one artifact can stand in several versions. No limit names it: there is no result of Maven to
  differ from, and the resolver cannot tell such a circle from one that Maven survives.
- In a version, digits that are not ASCII and the Turkish dotless i sort differently from Java.
- A scope that Maven does not define makes Maven's offline run fail in the saved cases, because it asks for the
  file; with a registry Maven builds, and the resolver treats the dependency as a `compile` one.

### The cases and the sets

Every expected value is what **real Maven 3.9.12** wrote, offline, in the image of step 0. Where this page's words
and Maven's result differ, Maven's result is the rule.

**The probe and the cases of the first build** stay as they are: packages, versions and scopes from Maven's trees,
edges from Maven's module inventories. All are Equal now, `managed-scope` and `managed-exclusion` too. `no-version`
and `child-no-version` are Stated, and `conflict` is `Unresolvable`.

**The sets** compare the whole tree of every module: the place of each dependency, its version, its extension and
classifier, its scope, and the order. A set is one gzip under `testdata/oracle`.

| Set | Projects | Modules | Equal trees | Maven and Audit both fail | Stated |
|---|---|---|---|---|---|
| `named`: one arrangement each, from the reviews, five real projects, a parent at a path in three states | 144 | 149 | 127 | 14 | 8 |
| `random`: `generate.py`, seeds 1 to 10 | 10 | 1,210 | 1,204 | 6 | 0 |
| `dense`: seeds 1000 to 1009, 14 packages, every feature | 10 | 1,210 | 1,203 | 7 | 0 |
| `inherit`: seeds 2000 to 2007, modules that inherit from two parents | 8 | 976 | 969 | 7 | 0 |
| `pins`: management with a scope and an exclusion; the file of an entry | 10 | 16 | 16 | 0 | 0 |
| `invalid`: POMs of packages, eighteen of which Maven calls invalid | 30 | 30 | 28 | 0 | 2 |
| `files`: files of a project that Maven builds or refuses | 108 | 108 | 63 | 33 | 12 |
| `shapes`: projects of several modules | 20 | 40 | 39 | 0 | 1 |

For an equal tree the graph that callers get is checked too: the same packages with the widest scope of their
artifacts, a path from the file to every package, no edge to a package that is not there.

The random projects hold hard versions and ranges, relocations, classifiers and types, exclusions, optional
dependencies, management with versions, scopes, exclusions and optional marks, imports, packages that need each
other in a circle, and packages that need a module of the project. During the build 14,545 random modules were
compared: 14,473 equal trees with 114,110 dependencies, 72 where both fail, none different. A second reviewer's
generator of another design gave 22,421 modules: 22,306 equal trees, 102 where both fail, 13 that differ and say
so with `java_level` or `registry_profiles_not_judged`, none different without a word. The three sample
applications give Maven's trees: verademo 78 packages, WebGoat 243, BenchmarkJava 132.

## 5. Acceptance criteria

"Offline" means: the saved documents as the registry, and no socket.

1. Offline, the probe's root, `lib` and `app` give Maven's packages, versions, scopes and edges: 1, 17 and 30
   packages, 17 and 44 edges. Two runs give equal bytes. `TestProbeEqualsMaven`, `TestProbeRequirements`.
2. The Java level, the relocation and the member of the probe: `TestParentProfileNeedsJavaLevel`,
   `TestRelocationReplacesCoordinates`, `TestMemberIsLocal`.
3. Every case of the first build gives Maven's result or the stated one. `TestCases`.
4. Every module of every saved set gives Maven's whole tree, or fails where Maven fails, or differs and says so
   with exactly the kinds that the set records. The sets hold at least 1,000 modules. `TestMavenAgrees`.
5. The accounting holds for every POM that the probe and the cases read. `TestNothingDisappears`,
   `TestLeftOutIsNamed`, `TestWhichEntryCounts`.
6. The failure classes and the marks, with small registries written in the test: `TestFailureClasses`,
   `TestRelocation`, `TestBounds`.
7. Hostile files end within five seconds and 300 MiB, and the context ends a resolution: `TestHostileFilesEndSoon`,
   `TestHostileDocumentMarksItsPackage`, `TestContextEndsAResolution`.
8. The address of a repository loses what can hold a credential. `TestRepositoryAddressLosesItsCredential`. A
   graph names the files of the target that it read, and no member that it does not need.
   `TestGraphNamesTheFilesItRead`. It names the place of a parent that is absent or another project, against
   Maven's trees for the three states. `TestGraphNamesThePlacesItPassed`.
9a. A file of the project that Maven calls invalid is refused with the rule that it breaks, fourteen forms.
   `TestInvalidFileOfTheProjectIsRefused`. A byte order mark is passed over and kept, UTF-16 is read and not
   changed, and a file that is not one project says what was found. `TestMarksAndUTF16`.
9. The version order equals the resolver's own classes on every pair of 163 versions, and the reading of 40
   requirement texts equals theirs. `TestVersionOrderIsTheResolvers`, `TestConstraintsAreTheResolvers`.
10. A hash set is walked as Java 25 walks it, on 60 sets. `TestHashSetWalksAsJavas`.
11. The HTTP registry: `TestHTTPRegistry`. The scheme for Audit: `TestMavenVersionScheme`.
12. `CGO_ENABLED=0 go build ./audit/...` passes, and the pull request states the size of the `audit` binary before
    and after. `go.mod` requires nothing of gRPC or protobuf.

## 6. Test strategy

- **Expected values come from Maven's files,** never from the resolver's own output.
- **A form that a review finds is a project in a set,** with Maven's tree, and not a rule. `TestMavenFolder` with
  `-oracle`, `-repository` and `-save` compares a folder in which Maven has just run and saves it; it saves
  nothing when a module differs.
- **A difference is never silent.** A module whose tree differs passes only when the resolver's limits are exactly
  the kinds that the set records for it.
- The classes of Maven that the port follows are tested apart: the version order and the hash order, each against
  answers that the class itself printed.
- The registry is tested apart from the resolver, with injected answers. No test opens a socket.

## 7. Execution sequence

Built. To change it: write the project that shows the form, let Maven print its tree (`run-maven.sh`), compare
(`TestMavenFolder`), change the step that Maven's own resolver would change, and compare all sets again.

## 8. Halt conditions

- A set cannot be made equal without code that names a package or a group, or without leaving Maven's two steps.
- A third review finds one more form of the same difference in one step. Then that step is not Maven's, and its
  shape is the question, not the form.
- A change makes a difference from Maven that no limit, mark or error names.
- The image of step 0 or its local repository is missing, so that Maven cannot be asked.

## 9. Definition of done

- [ ] Criteria 1 to 12 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session), also
      under `-race`.
- [ ] The pull request lists the three rules with their tests, the sets with their numbers, the stated
      differences, the fixture size and the binary size.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**2026-12-25, the core replaced.** The review of the first build found that the library's version selection
differs from Maven without saying so. The outcome of each finding:

| Finding | Outcome |
|---|---|
| Two artifacts of one package become one node, and the second one's dependencies are lost | Fixed. Cases `real-netty`, `two-artifacts`, `two-artifacts-testjar`, `war-and-jar`, `pom-then-jar-excl`, `cls-trans` |
| A hard version that overrules an earlier choice keeps the requirements of the failed attempt | Fixed. `stale-soft`, `stale-hard`, `hard-exclusion` |
| A dependency on another version of the project itself fails | Fixed. `real-self-slf4j`, `self-old`, `self-same` |
| Relocations are joined too late, and an exclusion is compared with the wrong name | Fixed. `ra-alias`, `ra-excl-old-keeps-new`, `ra-direct-both`, `reloc-loser` |
| Profiles in documents of the registry are skipped without a limit | Stated: `registry_profiles_not_judged`. `reg-jdkprofile-nolevel`, `regparent-jdk-nolevel`, `reg-osprofile`, `reg-sysprop-profile` |
| One bad document of the registry ends the project | Fixed: `Invalid` and `registry_documents_not_read`. `reg-broken`, `reg-empty`, `reg-parentcycle`. `reg-badopt` is Stated |
| A small file exhausts memory, and the context is not honoured | Fixed: the bounds of section 4. `TestHostileFilesEndSoon`, `TestContextEndsAResolution` |
| The tests do not cover what the library decides | Fixed: the sets |
| Two imports of one BOM; `test-jar` and other JAR types; a parent with a range; `${artifactId}`; one declaration twice through a property; a number with a leading zero | Fixed. `bom-twice-b`, `testjar-classifier`, `managed-testjar`, `mavenplugin-type`, `parent-range`, `unprefixed`, `dup-after-props`, `TestVersionOrderIsTheResolvers` |
| A broken file of the project is accepted; `</project>` too early; one end tag too many; a misspelt element | Fixed. `own-unclosed`, `own-truncated`, `own-b_early`, `own-b_extra`, `own-misspelt` and seven more |
| The address of a repository can leak part of a password | Fixed. `TestRepositoryAddressLosesItsCredential` |
| A few scopes differ in projects with circles | Fixed: the order of work is Maven's. The sets `random`, `dense`, `inherit` |

What the work found beyond the review:

- **Maven's printed trees are of a second resolution** (step 3). Without it `stale-soft`, `stale-hard` and
  `range-soft-near` give the right packages at another place of the tree.
- **Maven keeps the dependencies of a package apart by the type that a declaration states,** also where two types
  stand for the same file. Three of 3,025 dense modules differed until the port did the same.
- **Management for the file's own declarations:** each value comes from the first entry that states it, and of two
  declarations that a property makes equal only the last is filled.
- **Managed scopes and exclusions are applied,** so `managed-scope` and `managed-exclusion` are Equal and
  `managed_not_applied` is gone. 38b's pins carry what the entry that they replace sets (`Value.Keep`).
- **A range reads the POM of every listed version in it,** as Maven does: the probe reads 83 documents, not 64.
- **A graph names the places that it passed** (`Graph.Passed`), after the second review of the Agent slice.
- **A graph names the files of the target that it read** (`Graph.Files`), after the review of the Agent slice: a
  parent outside the modules changed a managed version, and nothing named the file.
- The fixtures of the package are 1.4 MiB, above the 1 MiB of the first build: the sets are 0.4 MiB of it.

**2026-12-26, the third review.** A reviewer with a generator of its own confirmed the core on 22,421 modules and
found three rocks and nine pebbles around it; the Agent's review added one. The outcome of each:

| Finding | Outcome |
|---|---|
| 1. A POM of a package that Maven calls invalid keeps its dependencies | Fixed in one place, `validity.go` (rule 2). The set `invalid`: 28 of 30 equal, 2 stated. `<optional>yes</optional>` is read as Maven reads it. A package that was collected and lost is named too |
| 2. A byte order mark is refused; UTF-16 is refused | Fixed. Both are read; the mark stays when a value is changed; a UTF-16 file is read and not changed. The reason for a file that is not one project says what was found. `TestMarksAndUTF16`, the set `files` |
| 3. A pin changes nothing for a package with a classifier or a type | Fixed: a value names the file of its entry (`Value.Type`, `Value.Classifier`); an entry without a version takes it; no value is offered that `Apply` would refuse. `TestValueNamesTheFileOfItsEntry`, against Maven's trees |
| 4. A package in the graph with no edge to it | Fixed: a dependency that is still in the tree is the end of its own edge. Every equal tree of every set is checked for a path to every package |
| 5. The version order for `0-` and a word | Fixed, and 17 such versions are in the saved answers: the old rule fails 123 pairs of them |
| 6. A range on a module of the project | Stated: `registry_not_asked_for_own_name`. The registry is still never asked for a name of the project |
| 7. Files of the project that Maven refuses are accepted | Fixed for the rules of the table in rule 2, which also lists the four refusals that are not made |
| 8. `LATEST` and `RELEASE` for a parent or an import | Fixed. `par-latest`, `imp-latest` in the set `files` |
| 9. `Explanation.Reads` and `Graph.Files` disagree | Fixed: `Reads` is `Files` |
| 10. 100,000 exclusions are quadratic | Fixed: the names are sorted once |
| 11. Every `Resolve` parses every member | Fixed: `Options.Parsed`, which `mavenproject` and `mavenplan` use |
| 12. A circle with ranges; non-ASCII digits; the property `packaging` | Stated in section 4, "What remains" |
| 13. A parent at a path that was looked at and not used | Fixed: `Graph.Passed`. Three states against Maven's trees. The inventory needs a place for them (37c) |
