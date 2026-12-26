# Audit 37b — Resolve a `pom.xml` to a graph, as Maven does

[Plan](README.md) · **Branch:** `audit-37b-maven-resolver`, on `audit-37a-ecosystem-table`.
**Size:** about 20 counted files, plus fixtures. **Evaluator change:** none. No command uses the package yet.

## 0. Capability

A new package, `audit/internal/parse/maven`, takes one `pom.xml` of a project, the other `pom.xml` files of the
target and a registry. It returns the packages that Maven would install for that file: name, version, scope,
whether the file declares it, and the edges between them. It says what it left out, each time, and it fails where
no graph can be given. A second small file gives Maven's version rules to the rest of Audit. The tests run without
network, against results that real Maven wrote.

**Why we need this.** Maven has no lockfile. Step 0 showed that Google's libraries give Maven's answer on 500 of
500 packages, when they are called with things that OSV-Scanner's own glue leaves out. Two reviews of this page then
found eight more forms in which the library differs from Maven without saying so. This slice is the glue, built so
that such a difference is seen.

## 1. Required reading

- [Plan](README.md): decisions D-1, D-3, D-4, D-5, D-9, and the [rules](README.md#rules-for-the-implementing-session).
- [Results of step 0](../../../evaluation/audit-java-step-0.md): "As the first run", "The five repairs", "The Java
  version", "What this does not show".
- [Google's libraries](../../../proposals/audit-java-capabilities.md#googles-libraries): the six duties of the glue.
- The libraries' source, in the module cache at the pins below: `deps.dev/util/maven` (`Project`, `MergeParent`,
  `MergeProfiles`, `Interpolate`, `ProcessDependencies`, `Relocation`), `deps.dev/util/resolve` (`Client`, `Graph`,
  `VersionKey`, `MavenDepType`), `deps.dev/util/resolve/maven` (`NewResolver`), `deps.dev/util/semver` (`Maven`).
  Read `Interpolate` and the resolver's `AddError` calls before writing the reader of section 4.
- The retry policy to copy: `audit/internal/enrich/client.go`. The transport settings to copy:
  `audit/internal/freshness/registry.go`.
- The trial program of step 0, when the folder exists: `<container>/_test-findings/audit-java-step-0/spike/main.go`.
  It is a reference for the order of library calls only. It does not follow the three rules of section 4.

## 2. Invariants

- The package reads the registry it is given and the files it is handed, and nothing else: no environment variable,
  no `settings.xml`, no credential.
- It never contacts a repository that a `pom.xml` names. It names them.
- **Nothing disappears.** Every declaration of a POM that is read becomes a requirement or an entry of what was
  left out. Every error that the library returns or records ends the resolution or marks a package.
- A document that the registry does not hold (not found) and a failure to read it (anything else) are told apart
  at every call.
- The result is the same for the same inputs: nodes, edges and limits are sorted, and no map order reaches the
  output.
- No list of package names, groups or frameworks appears in the code.

## 3. Scope

| Files | New or modified | Change |
|---|---|---|
| `go.mod`, `go.sum` | Modified | The three `deps.dev/util` modules at the versions of D-1; the rest as `go mod tidy` selects |
| `audit/internal/parse/maven/resolve.go` | New | `Resolve` and the errors |
| `audit/internal/parse/maven/pom.go` | New | The one reader of a POM: parents, profiles, management, properties, what was left out |
| `audit/internal/parse/maven/client.go` | New | The `resolve.Client` over a `Registry` and the project's files |
| `audit/internal/parse/maven/graph.go` | New | `Graph`, `Node`, `Edge`, `Limit`, sorting, Maven's scope rule |
| `audit/internal/parse/maven/registry.go` | New | `Registry`, the HTTP registry with retry and size limit, the in-memory registry of saved documents |
| `audit/internal/parse/maven/*_test.go` | New | The tests of section 6 |
| `audit/internal/parse/maven/testdata/probe/`, `testdata/cases/` | New fixtures | The probe and the cases, each with Maven's result and the registry documents |
| `audit/internal/model/maven_version.go`, test | New | Maven's version scheme, on `semver.Maven` |
| `docs/contributing.md` | Modified | One paragraph: how the fixtures were made and how to refresh them |

**The pins of D-1:** `deps.dev/util/maven v0.0.0-20260928000106-0e158e8db197`,
`deps.dev/util/resolve v0.0.0-20260727054525-2946ae4a6141`, `deps.dev/util/semver v0.0.0-20260727054525-2946ae4a6141`.

**Out of scope:** discovery, the command line, the inventory file, saving anything in a run, a shared cache (D-6),
Gradle, trials of a changed project, and the Java level from the compiler plugin's configuration (section 4).

## 4. Decisions

### The shape

```go
// Registry answers for one document below the registry root, for example
// "org/yaml/snakeyaml/1.33/snakeyaml-1.33.pom" or "org/yaml/snakeyaml/maven-metadata.xml".
type Registry interface {
    Document(ctx context.Context, path string) (data []byte, found bool, err error)
}

type Options struct {
    Files   map[string][]byte // the POM files of the target, by target-relative path
    Members []string          // the files of this project: its root and the files it lists
}

type Graph struct {
    Name, Version string // the file's own coordinates
    Nodes         []Node
    Edges         []Edge
}

type Node struct {
    Name, Version, Scope string // Name is groupId:artifactId
    Direct               bool
    Missing              string // empty, or group:artifact:version of the document the registry does not hold
}

type Edge struct{ From, To, Requirement, Scope string } // From and To are Name@Version; the file itself is ""

type Limit struct {
    Kind     string
    Subjects []string
}

func Resolve(ctx context.Context, registry Registry, file string, opts Options) (Graph, []Limit, error)
```

### Three rules instead of a list of cases

**Rule 1. One reader of a POM, and it accounts for every entry.** The same function reads a file of the target
and a document of the registry: it merges the parents, applies the active profiles and the management, replaces
the properties, and returns the requirements and **what it left out**. Four kinds of entry are counted: a
dependency declaration, a management entry, a BOM import, and an exclusion of a declaration. Each entry has exactly
one end:

| End | When |
|---|---|
| A requirement, or an exclusion that is applied | It was read |
| Merged | Another entry has the same key, as when a child repeats a declaration of its parent. Maven keeps one, and so does the reader |
| Management in use | A management entry, or the entries of an import, that the reader holds for later declarations |
| Left out, with a reason | The group, the artifact or the version still holds `${`; a declaration has no version after management |

Why: the library drops such a declaration, management entry or import without an error, skips an import whose
reading failed, and never replaces properties in exclusions. The reader replaces them itself.

A classifier that still holds `${` leaves nothing out, and neither does a type: the package and its version are known. Maven keeps
such a declaration and follows its dependencies (the case `placeholder`), and so does the reader, although the
library would drop it.

| Where the entry was left out | Result |
|---|---|
| In a file of the project, or a file it inherits from, any kind | Limit `declarations_not_read`. 37d makes the project `failed` with its libraries kept |
| In a document of the registry: a declaration that would be followed (scope `compile`, `runtime` or `system`, not optional), or an exclusion of one | Limit `registry_declarations_not_read`, with the package it belongs to |
| In a document of the registry, any other entry | Nothing. It cannot change the graph, or it shows as one of the two above |

**Rule 2. Two classes of failure, by where they come from.**

| Class | When | Carries |
|---|---|---|
| `Unreadable` | The registry returned an error, or a bound was passed | The path, or the bound |
| `Unresolvable` | Anything else that ends a resolution: the library returns an error or records one on the graph or on a node; a parent or an imported BOM of a file of the project is nowhere; the file's own coordinates cannot be read; two members have the same coordinates | The file, the library's or the reader's text, and every document that the registry answered "not found" for in this resolution |

One case continues: a **package at a known version** whose own document, or a parent or imported BOM of it, the
registry does not hold. It stays in the graph without dependencies, with `Missing` naming the document. A range on
a package that the registry does not hold can name no version; it is `Unresolvable`, and its list names the
document.

Why two classes: a reader of the reason needs to know whether to run again or to change something. A row for each
library error would be a list that the next library version breaks.

**Rule 3. The project is what Maven builds together.**

- **The files** that the caller hands in are every `pom.xml` of the target and every file that one of them names
  as a module or as a parent's path, whatever its name.
- **A parent in the target** is the file at the reference's `relativePath`, by default `../pom.xml`; a path that
  names a directory means the `pom.xml` in it. It is the parent when its
  `groupId` and `artifactId` equal the reference's. Its version is compared too, unless the reference's version
  holds `${`. Otherwise the parent is asked of the registry. Whether a `<modules>` element lists the file does not
  matter.
- **The coordinates of a file** are those of its model after the parents are merged and the properties replaced. A
  version from the parent, and `${revision}` from a property, are so read. Coordinates that still hold `${` are
  `Unresolvable`.
- **A dependency on a member** of the same project is found by those coordinates among `Options.Members`, before
  the registry is asked. A file of the target that is not a member is not found this way.
- **Limits belong to the file** that was resolved and the files of the target it inherits from. A subject starts
  with the file's path, except for the two kinds whose subject the table below gives as a package.

### The other decisions

- **One registry interface, two implementations.** Why: the tests answer from saved documents with the same code
  path as the network. Rejected: a fake HTTP server, which tests the transport and not the resolver.
- **Profiles of every parent are activated before the child inherits from it.**
- **A profile condition is evaluated only when the files answer it:** the Java level below, and properties. A
  profile with a condition on the operating system or on a file, and one whose condition the library cannot read,
  stays off and is named in `profile_conditions_not_read`, whatever its other conditions say. The library is given
  no operating system. Why: the computer that builds the project is not the one that audits it.
- **Relocation.** No package of the returned graph is one that its own document relocates. A requirement on it is
  replaced by one on the new coordinates, for the version that was selected, also when management or a range
  selected it. The resolution is repeated until none is left, at most ten times; an eleventh is `Unresolvable`.
  Only packages of the graph are
  looked up, which answers [the proposal's question](../../../proposals/audit-java.md#gaps-and-risks) about the
  doubled documents.
- **Scope is Maven's, and Maven's results decide it.** Maven settles scope for an **artifact**: a package with
  its classifier and its type. A library's normal JAR and its test JAR are two artifacts of one package. The edges
  of the library's graph carry both values.

  1. A declaration of the file fixes the scope of the artifact that it names, whatever other edges reach it.
  2. Any other artifact gets a scope from each edge that reaches it, by this table.

     | The edge's own scope | The scope of the parent package | The edge gives |
     |---|---|---|
     | `system` or `test` | Any | The edge's own scope |
     | Any other | `compile` | The edge's own scope |
     | Any other | `runtime` or `test` | The parent's scope |
     | Any other | `provided` | `provided` |

  3. An artifact takes the widest of what its edges give: `compile`, then `runtime`, then `provided`, then `test`.
     `system` counts only when no edge gives another scope.
  4. A package, which is one node of the graph, takes the widest scope of its artifacts. That is "the scope of the
     parent package" for its own edges.

  The result is what remains when steps 2 to 4 are applied, starting from the declarations, until nothing changes.
  A scope only ever gets wider, so this ends, and it needs no order of the packages; the library's graph can hold
  a cycle. A `system` package has no dependencies, so the table has no row for it as a parent.

  Every row that a saved tree of Maven shows was checked against it: the cases `scope-rows`, `two-scopes` and
  `system-scope`, and the probe. One difference from Maven is known and stated: when a `system` edge is the nearest
  of several, Maven says `system` where step 3 says the other scope. Both are production.
- **A `system` declaration,** in a file of the project or in a document of the registry, is a node without
  dependencies. The registry is not asked for it. Why: Maven takes the file that the declaration names.
- **Managed scope and managed exclusions are not applied.** Maven lets a management entry set the scope and the
  exclusions of a package that another package brings in. The library applies only the managed version. The limit
  `managed_not_applied` names each such entry for a package of the graph that the file does not declare. Why a
  limit and not a repair: a repair of exclusions would remove packages after the versions were chosen. The cases
  record what Maven does, for the decision after the lane.
- **The Java level (D-3)** is the first of the properties `maven.compiler.release`, `maven.compiler.target` and
  `java.version` that gives a number. It is read from the model merged with the JDK profiles off; the profiles are
  applied with it afterwards. A level below 9 is given to the library in the old form:
  `8` and `1.8` both become `1.8`. Not read: the configuration of the compiler plugin. Why: the library's model has
  no plugins, and a second reader of the file for one value is not worth it. Lost: a project that states its level
  only there gets the limit below.
- **With no level,** profiles with a JDK condition stay off and `java_level_unknown` names them. A profile with
  a property condition only is evaluated as with a level. With a level, `java_level` says which, when a JDK condition was
  evaluated with it.
- **Limits** are a sorted list of kinds with their subjects. The kinds of this slice:

  | Kind | Subject |
  |---|---|
  | `declarations_not_read` | The file, the entry and the reason |
  | `registry_declarations_not_read` | The package, the entry and the reason |
  | `repositories_not_contacted` | The file and the repository's address |
  | `profiles_not_active` | The file and the profile, for a profile that has no condition, or whose conditions were evaluated and not met, and whose model holds anything: properties, management, dependencies or repositories. A profile that another kind names is not named here |
  | `profile_conditions_not_read` | The file and the profile |
  | `java_level`, `java_level_unknown` | The file with the level and its property, or the file and the profile |
  | `managed_not_applied` | The file, the package, and `scope` or `exclusions` |
  | `relocated` | The old and the new coordinates |

- **Bounds.** A document is at most 8 MiB. A resolution reads at most 5,000 documents and follows at most 100
  parents. Passing a bound is `Unreadable`.
- **The HTTP registry** retries as the advisory client does: four attempts on 408, 429 and 5xx, honouring
  `Retry-After`. It follows no redirect and uses no proxy. 404 is "not found"; every other end is an error.
- **Maven's version scheme** is the value that 37a's table holds for an ecosystem: compare, is it a version, the
  minimum of a range text, and the size of a change. Only **compare** is the library's, `semver.Maven`. The other
  three are small functions of this slice, because the library accepts any text as a version and gives no size for
  a fourth number. A text is a version when it is not empty and holds no space, no `${` and none of `[`, `]`, `(`,
  `)` and `,`. `maven_version.go` also holds **Maven's range matcher**: is this version inside this range text, for
  the `>=a <b || …` text that Audit's readers write, built on compare. Whether a version is stable is not part of
  the scheme: its first reader is the recommendations of a later phase. The size of a change is the first
  number, counted from the left, in which two versions differ: the first is major, the second minor, any later one
  or a qualifier alone is patch. A version that does not start with a number gives `unknown`.

### The cases

Each case is a small project with made-up coordinates of its own and few real dependencies. Its expected result is
what **real Maven** wrote for it on 2026-12-25 (Maven 3.9.12), not what this page says. "Equal" cases must give
Maven's packages, versions, scopes and edges. "Stated" cases differ from Maven in the way the column says; the test
asserts the stated result, and the fixture keeps Maven's beside it.

**Where this page's words and Maven's saved result for an "Equal" case differ, Maven's result is the rule.** The
session follows it and records the difference in the change log and in the pull request.

| Case | The project | What Maven gave | Expectation |
|---|---|---|---|
| `revision` | A root, `lib` and `app`, all with the version `${revision}` from a property of the root; `app` needs `lib` | Builds; every module is 1.2.3 and `app` holds `lib` | Equal |
| `relative-parent` | Two files whose parent is listed by no file: one names it as `../parent/pom.xml`, one as `../parent` | Builds, both; the parent is used | Equal |
| `managed-relocation` | A declaration without a version; the management selects a version that its publisher relocated | Builds; the new coordinates only | Equal |
| `system-scope` | A member with a `system` declaration and a path, and a second member that needs the first | Builds; `system` in both members, and the module inventory holds the edge | Equal |
| `two-scopes` | A package that the file declares `provided` and that a `compile` path also reaches | Builds; the package and its three dependencies are `provided` | Equal |
| `scope-rows` | Nine modules, each with one arrangement of scopes over members of the same project; the table below | Builds, each | Equal |
| `range` | A declaration with a range | Builds; the highest version of the range | Equal |
| `optional-exclusion` | A dependency with optional dependencies of its own, and a declaration with an exclusion | Builds; neither the optional nor the excluded package is there | Equal |
| `placeholder` | A declaration whose classifier is a property that nothing sets | Builds; the package stays and its six dependencies are followed | Equal |
| `conflict` | Two members with ranges for one package that do not meet, and a third that needs both | Fails: a version conflict | `Unresolvable` |
| `no-version` | A declaration without a version and without management | Fails: the version is missing | Stated: the declaration is left out and named, the rest resolves |
| `managed-scope` | The management sets the scope `test` for a package that another brings in | Builds; that package is `test` | Stated: the limit names it; the package has the scope of the scope rule, `compile` |
| `managed-exclusion` | The management sets an exclusion for a package that another brings in | Builds; the excluded package is absent | Stated: the limit names it; the excluded package is in the graph |

The modules of `scope-rows`, over the members `p` (needs `commons-io`), `a` (needs `p`), `r` (needs `commons-io`
as `runtime`), `x` and `y` (each needs `slf4j-api`) and `q` (needs `slf4j-api` as `runtime`):

| Module | It declares | What Maven gave |
|---|---|---|
| `s1` | `p` as `test`, and `a` | `commons-io` is `test`: the declared scope of `p` is handed down, although `a` reaches `p` too |
| `s2` | `a`, and `p` as `provided` | `commons-io` is `provided` |
| `s3` | `p` as `runtime`, and `a` | `commons-io` is `runtime` |
| `s4` | `r` | `commons-io` is `runtime`: a `runtime` edge below a `compile` parent |
| `s5` | `x` as `test`, and `y` | `slf4j-api` is `compile`: a `test` path and a `compile` path |
| `s6` | `q`, and `x` as `test` | `slf4j-api` is `runtime`: a `runtime` path and a `test` path |
| `s7` | `x` as `test` | `slf4j-api` is `test` |
| `s8` | The test artifact of `p` (classifier `tests`) as `test`, and `a` | The test artifact is `test`, the normal artifact of `p` is `compile`, and `commons-io` is `compile` |
| `s9` | `p`, and the test artifact of `p` as `test` | The normal artifact is `compile`, the test artifact is `test`, and `commons-io` is `compile` |

**Fixtures.**

- **The probe,** from `<container>/_test-findings/audit-java-step-0/`: `probe/pom.xml`, `probe/lib/pom.xml`,
  `probe/app/pom.xml`; Maven's trees `probe/tree.json` (the root), `out/probe/tree-lib.json` and `tree-app.json`,
  for packages, versions and scopes; Maven's module inventories `out/probe/bom-module-lib.json` and
  `bom-module-app.json`, for the edges; and the files under `documents/probe/`, without the paths below
  `com/example/probe/`.
- **The cases,** from `<container>/_test-findings/audit-37-cases/`: the project files under `cases/`, Maven's
  result for each under `out/`, the scripts, and a page that says what is where. For a case that Maven builds,
  that is two files for each module that was built: the tree, for packages, versions and scopes, from `org.apache.maven.plugins:maven-dependency-plugin:3.11.0:tree -DoutputType=json`; and the module
  inventory, for the edges, from `org.cyclonedx:cyclonedx-maven-plugin:2.9.3:makeBom -DoutputFormat=json
  -DincludeTestScope=true`. A tree lists each package once, so it cannot prove edges. For a case that Maven does
  not build, it is the failure's text. The folder was written on 2026-12-25. Where it is missing, the session
  writes the files from the table and runs Maven on them in a container, with the image of
  [step 0](../../../evaluation/audit-java-step-0.md#to-repeat-it). That is the one place where this lane runs Maven.
- **The registry documents** of a case are recorded once, by the resolver of this slice against Maven Central, and
  saved. From then on every test is offline.
- Documents are one deterministic gzip of a JSON object from path to text for each fixture. The probe's is about
  300 KB. If the fixtures of this slice pass 1 MiB together, the pull request says why
  ([run artifacts](../../../standards/run-artifacts.md#what-git-takes)).

## 5. Acceptance criteria

"Offline" means: the saved documents as the registry, and no socket.

1. Offline, the probe's root, `lib` and `app` give the packages, versions and scopes of Maven's trees: 1, 17 and 30
   packages. Each `Graph` names its file's coordinates. `TestProbeEqualsMaven`.
2. The same test asserts the edges as pairs of ends against Maven's module inventories: 17 for `lib` and 44 for
   `app`. The requirement of an edge is asserted where a file states it: for every declaration of the three
   `pom.xml` files, the version text that the file or its management gives, written out in the test.
3. `slf4j-api` is in all three files, from the parent's profile, with `java_level` naming `17` and
   `maven.compiler.release`. With that property removed, `slf4j-api` is absent and `java_level_unknown` names
   `jdk17plus`. In both cases `profiles_not_active` names `by-property`. `TestParentProfileNeedsJavaLevel`.
4. `app` holds `com.mysql:mysql-connector-j` and `com.google.protobuf:protobuf-java` and does not hold
   `mysql:mysql-connector-java`. `relocated` names the pair. `TestRelocationReplacesCoordinates`.
5. `app` resolves `probe-lib` from the members; the registry is never asked for a path below `com/example/probe/`.
   `TestMemberIsLocal`.
6. Offline, every "Equal" case gives Maven's result, and every "Stated" case gives the stated one. `TestCases`,
   one row for each case of the table, named as there.
7. The accounting holds: for every POM that the probe and the cases read, every entry has exactly one end. The
   test hooks the reader, not the result. For `netty-common` 4.1.100.Final in the probe: 24 declarations, 17
   requirements, 7 merged. `TestNothingDisappears`. With small files written in the test, each of these is left
   out and named, and the rest resolves: a management entry with an unset property, a BOM import with an unset
   property, and an exclusion written with a property that nothing sets. An exclusion written as
   `${project.groupId}` is applied.
8. Failures, with small registries written in the test, `TestFailureClasses`:
   - the registry returns an error for a document: `Unreadable`, no graph;
   - the file's parent is nowhere: `Unresolvable`, and its list names the parent's document;
   - a package's own document is not held: a node with `Missing`, and every other package resolves;
   - a package's parent is not held: a node with `Missing` naming the parent;
   - a range on a package that is not held: `Unresolvable`, and its list names the package's `maven-metadata.xml`;
   - a range that no version meets: `Unresolvable`;
   - two members with the same coordinates: `Unresolvable`;
   - a bound is passed: `Unreadable`;
   - relocations that do not end after ten rounds: `Unresolvable`;
   - a parent whose `relativePath` names a directory, and a parent in a file that is not named `pom.xml`: used.
9. Two projects in one target: the limits of a file of the first name no file of the second, and a dependency of
   the first on the coordinates of a file of the second is asked of the registry. `TestLimitsBelongToTheProject`.
10. The Java level, one table, `TestJavaLevel`: `maven.compiler.target`; `java.version` of `1.8`; a level `8`
    activates profiles with the conditions `1.8`, `(,1.8]` and `[1.5,1.9)`; an unreadable condition `[9` leaves its
    profile off, is named, and the resolution completes; with no level, a profile whose condition is that the
    property `skip` is absent is active; a profile with a JDK condition that is met and a file condition stays off
    and is named; a profile with a condition on the operating system stays off and is named.
11. The scope rule, `TestMavenScopeRule`: each of the nine modules `s1` to `s9` of the case `scope-rows` gives the
    scopes of Maven's tree for it; for `s8` and `s9` the package `p` is `compile`. Two more rows are written by
    hand: a package that a `system` edge and a `compile` edge reach is `compile`, the stated difference; and a
    graph with a cycle, `x` needs `c2`, `c2` needs `c1`, `c1` needs `c2`, gives `c1` and `c2` the scope of `x`.
12. The HTTP registry returns "not found" for 404, retries 503 and then succeeds, returns an error after four
    failures and for a document over the size limit. `TestHTTPRegistry`, with a `http.RoundTripper`.
13. Maven's version scheme, `TestMavenVersionScheme`:
    - order: `1.0-alpha-1 < 1.0-beta-1 < 1.0-milestone-1 < 1.0-rc-1 < 1.0-SNAPSHOT < 1.0 < 1.0-sp-1`;
      `1.0-RC1 < 1.0`; `1 = 1.0 = 1.0.0`; `1.0-ga = 1.0`; `1.9 < 1.10`; `2.9.10 < 2.9.10.8`; `32.0-jre < 33.8.0-jre`;
    - versions: each of the above is one, and so are `5.3.9.RELEASE`, `2.0.Final` and `20190722`; an empty text,
      `[1.0,2.0)` and `${revision}` are not;
    - matcher: `2.9.10.7` is inside `>=2.9.0 <2.9.10.8`, and `2.9.10.8` and `2.10.0` are not; `1.0` is inside
      `<1.5.0 || >=2.0 <2.3`, and `1.7` is not;
    - minimum: the text `>=2.9.10.8` names `2.9.10.8`, and `>=5.3.9.RELEASE` names `5.3.9.RELEASE`;
    - change: `1.0` to `2.0` is major, `31.0-jre` to `31.1-jre` is minor, `2.9.10` to `2.9.10.8` is patch.
14. `CGO_ENABLED=0 go build ./audit/...` passes, and the pull request states the size of the `audit` binary before
    and after.
15. Two runs of `TestProbeEqualsMaven` give graphs and limits that are equal byte for byte when encoded. Run under
    `-race`.

## 6. Test strategy

- **Expected values come from Maven's files,** never from the resolver's own output. That holds for the probe and
  for every "Equal" case.
- The probe proves the forms that step 0 found. The cases prove the forms that the reviews found. A form that a
  later review finds is a new case, not a new rule, unless it breaks one of the three rules.
- The scope rule has no expected value written by a person, except the one stated difference.
- `TestNothingDisappears` is the test of rule 1. It fails for a new way of dropping a declaration without anybody
  writing a case for it.
- The registry is tested apart from the resolver, with injected answers. No test opens a socket.
- Not tested here: verademo, WebGoat and BenchmarkJava. Their documents are megabytes; 37d checks them live, once.

## 7. Execution sequence

**First failing test:** `TestProbeEqualsMaven` for `lib`, packages only.

1. The modules in `go.mod`, with `go mod tidy`. This step needs the Go module proxy once. Where the tooling sets
   `GOPROXY=off` ([linked-computer toolchain](../../../docs/worktree-setup.md#linked-computer-agent-toolchain)), the
   modules must be in the module cache first. Then `go build ./...` and the size of the binary.
2. `Registry`, the in-memory registry, the fixture loader.
3. The reader of a POM with its accounting, and `TestNothingDisappears` on the probe.
4. The client, `Resolve` and the scope rule, until the three files of the probe equal Maven, with their edges.
5. The failure classes.
6. The cases: Maven's results first, then the documents, then `TestCases`.
7. The Java level, the limits, the bounds.
8. The HTTP registry.
9. `maven_version.go`.

## 8. Halt conditions

- Following Maven's saved result for an "Equal" case needs code that names a package or a group, or contradicts
  one of the three rules. A difference between this page's words and Maven's result is not a halt: Maven's result
  is the rule (section 4, the cases).
- `semver.Maven` disagrees with an order row of criterion 13. The other rows test this slice's own functions.
- The probe or a case cannot be made equal without code that names a package or a group.
- A library call needs the network or gRPC at run time. The design assumes that only the build links them.
- The fixtures of step 0 are missing. Or those of the cases are missing, and Maven cannot be run in a container
  to write them again.

## 9. Definition of done

- [ ] Criteria 1 to 15 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request lists the three rules with their tests, the cases with Maven's result for each, the pins,
      and the binary size.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

No changes recorded.
