# Audit 37b — Resolve a `pom.xml` to a graph, as Maven does

[Plan](README.md) · **Branch:** `audit-37b-maven-resolver`, on `audit-37a-ecosystem-table`.
**Size:** about 20 counted files, plus fixtures. **Evaluator change:** none. No command uses the package yet.

## 0. Capability

A new package, `audit/internal/parse/maven`, takes a `pom.xml`, the other `pom.xml` files of the target and a
registry, and returns the packages that Maven would install: name, version, scope, whether the project declares it,
and the edges between them with the version that each edge asked for. It also returns what it could not apply, and
it fails where Maven would fail. A second
small file gives Maven's version order to the rest of Audit. The tests run without network, against the trees that
real Maven wrote for the probe project of step 0.

**Why we need this.** Maven has no lockfile. Step 0 showed that Google's libraries give Maven's answer, but only
when they are called with five things that OSV-Scanner's own glue leaves out. This slice is that glue, with a test
for each.

## 1. Required reading

- [Plan](README.md): decisions D-1, D-3, D-4, D-5, D-9, and the [rules](README.md#rules-for-the-implementing-session).
- [Results of step 0](../../../evaluation/audit-java-step-0.md): "As the first run", "The five repairs", "The Java
  version", "What this does not show".
- [Google's libraries](../../../proposals/audit-java-capabilities.md#googles-libraries): the six duties of the glue.
- The libraries' own documentation: `deps.dev/util/maven` (`Project`, `MergeParent`, `MergeProfiles`, `Interpolate`,
  `ProcessDependencies`, `Relocation`), `deps.dev/util/resolve` (`Client`, `Graph`, `VersionKey`, `MavenDepType`),
  `deps.dev/util/resolve/maven` (`NewResolver`), `deps.dev/util/semver` (`Maven`).
- The retry policy to copy: `audit/internal/enrich/client.go`. The transport settings to copy:
  `audit/internal/freshness/registry.go`.
- The trial program of step 0, when the folder exists: `<container>/_test-findings/audit-java-step-0/spike/main.go`.
  It is a reference for the order of calls, not code to copy: it has no limits, no context and no typed errors.

## 2. Invariants

- The package reads the registry it is given and nothing else: no file outside the `pom.xml` files it is handed, no
  environment variable, no `settings.xml`, no credential.
- It never contacts a repository that a `pom.xml` names. It counts them.
- A document that the registry does not hold (not found) and a failure to read (anything else) are told apart at
  every call. Only the first can leave a package in the graph with its missing document named.
- A graph is returned only when it is complete as far as it says: an error that the library records on a node or
  on the graph is never dropped.
- The result is the same for the same inputs: nodes and edges are sorted, and no map order reaches the output.
- Scope and version decisions use the libraries and the rule of section 4. No list of package names, groups or
  frameworks appears in the code.

## 3. Scope

| Files | New or modified | Change |
|---|---|---|
| `go.mod`, `go.sum` | Modified | The three `deps.dev/util` modules at the versions of D-1; the rest as `go mod tidy` selects |
| `audit/internal/parse/maven/resolve.go` | New | `Resolve`, the `resolve.Client` over a `Registry`, the merge of parents |
| `audit/internal/parse/maven/graph.go` | New | `Graph`, `Node`, `Edge`, sorting, Maven's scope rule |
| `audit/internal/parse/maven/limits.go` | New | The typed limits of a resolution |
| `audit/internal/parse/maven/registry.go` | New | `Registry`, the HTTP registry with retry and size limit, the in-memory registry of saved documents |
| `audit/internal/parse/maven/*_test.go` | New | The tests of section 6 |
| `audit/internal/parse/maven/testdata/probe/` | New fixtures | The three `pom.xml` files, Maven's three trees and two module inventories, the documents |
| `audit/internal/model/maven_version.go`, test | New | Compare, valid, stable, and the size of a change, on `semver.Maven` |
| `docs/contributing.md` | Modified | One paragraph: how the probe fixtures were made and how to refresh them |

**The pins of D-1:** `deps.dev/util/maven v0.0.0-20260928000106-0e158e8db197`,
`deps.dev/util/resolve v0.0.0-20260727054525-2946ae4a6141`, `deps.dev/util/semver v0.0.0-20260727054525-2946ae4a6141`.

**Fixtures.** From `<container>/_test-findings/audit-java-step-0/`: `probe/pom.xml`, `probe/lib/pom.xml`,
`probe/app/pom.xml`; Maven's trees `probe/tree.json` (the root), `out/probe/tree-lib.json` and `tree-app.json`, for
packages, versions and scopes; Maven's module inventories `out/probe/bom-module-lib.json` and
`bom-module-app.json`, for the edges; and the files under `documents/probe/`, without the paths below
`com/example/probe/`, as one deterministic gzip of a JSON object from path to text. The archive is
about 300 KB. If it is larger than 1 MiB, the pull request says why
([run artifacts](../../../standards/run-artifacts.md#what-git-takes)).

**Out of scope:** discovery, the command line, the inventory file for OSV-Scanner, saving anything in a run, a
shared cache (D-6), Gradle, and trials of a changed project.

## 4. Decisions

**The shape.**

```go
// Registry answers for one document below the registry root, for example
// "org/yaml/snakeyaml/1.33/snakeyaml-1.33.pom" or "org/yaml/snakeyaml/maven-metadata.xml".
type Registry interface {
    Document(ctx context.Context, path string) (data []byte, found bool, err error)
}

type Options struct {
    Files map[string][]byte // every pom.xml of the target, by target-relative path
}

type Graph struct {
    Name, Version string // the module's own coordinates, after its parents are merged
    Nodes         []Node
    Edges         []Edge
}

type Node struct {
    Name, Version, Scope string // Name is groupId:artifactId
    Direct               bool
    Missing              string // empty, or group:artifact:version of the document the registry does not hold
}

type Edge struct{ From, To, Requirement, Scope string } // From and To are Name@Version; the module itself is ""

func Resolve(ctx context.Context, registry Registry, file string, opts Options) (Graph, Limits, error)
```

- **One registry interface, two implementations.** Why: the tests and a later replay answer from saved documents with
  the same code path as the network. Rejected: a fake HTTP server, which tests the transport and not the resolver.
- **The glue has six duties,** each from a difference that step 0 measured:
  1. A sibling module and a parent in the target are found in `Options.Files` by their coordinates, before the
     registry is asked. Whether a `<modules>` element lists the file does not matter here.
  2. The profiles of each parent POM are activated before the child inherits from it.
  3. A requirement on a relocated package is replaced by one on its new coordinates. The old coordinates do not
     enter the graph. The relocation is recorded in the limits.
  4. A package that the registry does not hold stays in the graph, without dependencies, with `Missing` set.
  5. Scope is Maven's: a declaration of the project keeps its scope; any other package gets the widest scope that
     its parents hand down, where a parent hands down its own scope, narrowed to `runtime` when the edge is
     `runtime` and the parent is `compile`. Widest first: `compile`, `runtime`, `provided` and `system`, `test`.
  6. A profile condition that the library cannot read leaves that profile off and is recorded.
- **Where Maven fails, `Resolve` fails,** with a typed error that names the coordinates:

  | Case | Result |
  |---|---|
  | The parent of the file, or a BOM that the file or its parents import, is neither in `Options.Files` nor in the registry | Error `ParentNotFound` or `ImportNotFound`. Without it neither the managed versions nor the declarations are known |
  | The parent or an imported BOM of a package of the registry is not held | That package stays in the graph with `Missing` naming the document. Its own dependencies are unknown |
  | The library records an error on a node or on the graph, for example no version that meets two ranges | Error `Unresolvable`, with the library's texts. An error that only says "not found" for a package is the case of duty 4 |
  | A document cannot be read, or a bound is passed | Error |

- **Managed scope and managed exclusions are not applied.** Maven lets a `dependencyManagement` entry set the scope
  and the exclusions of a package that another package brings in. The library applies only the managed version. The
  limits name each managed entry of the file's merged model that states a scope other than `import`, or exclusions,
  for a package that the file does not declare itself and that is in the graph. Why a limit and not a repair: step 0
  did not measure these two forms against Maven, and a repair of exclusions would have to remove packages after
  the versions were chosen. Measuring both with real Maven is a follow-up of the [plan](README.md#scope-and-next-decisions).
- **The Java level (D-3)** is read from the model after its parents are merged and before profiles are applied. The
  first of these that gives a number wins: `release`, then `target`, in the configuration of
  `maven-compiler-plugin` under `build`; then the properties `maven.compiler.release`, `maven.compiler.target`,
  `java.version`. Properties in the value are replaced first; a value that still holds `${` gives nothing. The level
  and its source are in the limits.
- **A level below 9 is given to the library in the old form:** `8` and `1.8` both become `1.8`. Why: the conditions
  `1.8`, `(,1.8]` and `[1.5,1.9)` are active for `1.8` and not for `8`.
- **With no level,** only profiles with a JDK condition stay off, and the limits name them. A profile with another
  condition, such as a property that must be absent, is evaluated as with a level.
- **Limits are typed values, not text:** repositories declared and not contacted, profiles that declare
  dependencies and were not active, conditions not read, managed scopes and exclusions not applied, declarations of
  a type other than `jar` that were skipped, relocations, the Java level. Repositories, profiles and conditions are
  those of the files in `Options.Files`, not of the registry's files. Why typed: 37d turns them into the report's limits, and a test
  compares values.
- **Bounds.** A document is at most 8 MiB. A resolution reads at most 5,000 documents and follows at most 100
  parents. Passing a bound is an error that names it. Why: the time must not grow without a limit
  ([design principles](../../../standards/design-principles.md), section 4).
- **The HTTP registry** retries as the advisory client does: four attempts on 408, 429 and 5xx, honouring
  `Retry-After`. It follows no redirect and uses no proxy. 404 is "not found"; every other end is an error.
- **Stable versions.** A version is not stable when Maven's order gives it one of the qualifiers `alpha`, `beta`,
  `milestone`, `rc` or `snapshot`. Why: these are the qualifiers that Maven itself orders before the release.

## 5. Acceptance criteria

"Offline" means: the saved documents as the registry, and no socket. Criteria 6 to 10 use small registries written
in the test, with packages of the made-up group `t`.

1. Offline, the probe's root, `lib` and `app` give the packages, versions and scopes of Maven's trees: 1, 17 and 30
   packages. Each `Graph` names its module's coordinates. `TestProbeEqualsMaven`.
2. The same test asserts the edges as pairs of ends against Maven's module inventories: 17 for `lib` and 44 for
   `app`. The requirement of an edge is asserted where a file states it: for every declaration of the three
   `pom.xml` files, the version text that the file or its management gives, written out in the test; and for three
   edges between packages of the registry, the text of the registry document, which the test names.
3. `slf4j-api` is in all three modules, from the parent's profile, with the Java level `17` and the source
   `maven.compiler.release` in the limits. With that property removed from the fixture, `slf4j-api` is absent and the
   limits name the profile `jdk17plus`. In both cases the limits name `by-property` as not active.
   `TestParentProfileNeedsJavaLevel`.
4. `app` holds `com.mysql:mysql-connector-j` and `com.google.protobuf:protobuf-java` and does not hold
   `mysql:mysql-connector-java`. The limits record the relocation. `TestRelocationReplacesCoordinates`.
5. `app` resolves `probe-lib` from `Options.Files`; the registry is never asked for a path below
   `com/example/probe/`. `TestSiblingModuleIsLocal`.
6. Missing documents, one table, `TestMissingDocuments`:
   - a declared package that the registry does not hold is a node with `Missing`, without dependencies, and every
     other package resolves;
   - a package whose parent the registry does not hold is a node with `Missing` naming the parent;
   - the file's own parent that is nowhere gives `ParentNotFound` and no graph; an imported BOM likewise gives
     `ImportNotFound`;
   - a parent that is in `Options.Files` and that no `<modules>` element lists is used;
   - the registry returning an error for any of these paths gives an error and no graph.
7. Two declarations that need one package in ranges that do not meet give `Unresolvable` and no graph.
   `TestConflictIsAnError`.
8. A managed entry with the scope `test`, and one with an exclusion, each for a package that another package brings
   in, are named in the limits. A managed entry with a version only is not. `TestManagedScopeIsALimit`.
9. The Java level, one table, `TestJavaLevel`: `release` in the compiler plugin's configuration with a property in
   its value; `maven.compiler.target`; `java.version` of `1.8`; a level `8` activates profiles with the conditions
   `1.8`, `(,1.8]` and `[1.5,1.9)`; an unreadable condition `[9` leaves its profile off, is recorded, and the
   resolution completes; with no level, a profile whose condition is that the property `skip` is absent is active.
10. The scope rule, on graphs written by hand: a package that the file declares `provided` stays `provided` when a
    `compile` path also reaches it, and its children are `provided`; a `runtime` edge below a `compile` parent gives
    `runtime`; a package below a `test` declaration only is `test`. `TestMavenScopeRule`, one table.
11. A `pom.xml` that names two repositories gives the limit "2 repositories not contacted".
    `TestDeclaredRepositoriesAreCounted`.
12. The HTTP registry returns "not found" for 404, retries 503 and then succeeds, returns an error after four
    failures and for a document over the size limit. `TestHTTPRegistry`, with a `http.RoundTripper`.
13. Maven's version order holds for: `1.0-alpha-1 < 1.0-beta-1 < 1.0-milestone-1 < 1.0-rc-1 < 1.0-SNAPSHOT < 1.0 <
    1.0-sp-1`; `1.0-RC1 < 1.0`; `1 = 1.0 = 1.0.0`; `1.0-ga = 1.0`; `1.9 < 1.10`; `2.9.10 < 2.9.10.8`;
    `32.0-jre < 33.8.0-jre`. Stable: `5.3.9.RELEASE`, `2.0.Final`, `33.8.0-jre`, `20190722`. Not stable: `2.0-M1`,
    `1.0-RC1`, `1.0-SNAPSHOT`. `TestMavenVersionOrder`.
14. `CGO_ENABLED=0 go build ./audit/...` passes, and the pull request states the size of the `audit` binary before
    and after.
15. Two runs of `TestProbeEqualsMaven` give graphs that are equal byte for byte when encoded. Run under `-race`.

## 6. Test strategy

- The probe is the main proof, because it holds every hard form that step 0 found. One test loads it once.
- Each of the six duties has one test that fails when the duty is removed. Duties 1 to 3 use the probe; the
  others use small registries or graphs written in the test, because the probe has no missing document, no
  conflict and no package with two scopes.
- The expected edges come from Maven's files, never from the resolver's own output.
- The registry is tested apart from the resolver, with injected answers. No test opens a socket.
- Not tested here: verademo, WebGoat and BenchmarkJava. Their documents are megabytes; 37d checks them live once and
  keeps verademo as its own fixture.

## 7. Execution sequence

**First failing test:** `TestProbeEqualsMaven` for `lib`, packages only.

1. The modules in `go.mod`, with `go mod tidy`. This step needs the Go module proxy once. Where the tooling sets
   `GOPROXY=off` ([linked-computer toolchain](../../../docs/worktree-setup.md#linked-computer-agent-toolchain)), the
   modules must be in the module cache first. Then `go build ./...` and the size of the binary.
2. `Registry`, the in-memory registry, the fixture loader.
3. `Resolve` as the trial did it, until `lib` equals Maven except `slf4j-api`.
4. Duties 2, 3 and 1, in that order, until the three modules are equal, with their edges.
5. Missing documents, conflicts and the Java level, each from its table.
6. The scope rule and its table.
7. Limits, with the managed entries, and bounds.
8. The HTTP registry.
9. `maven_version.go`.

## 8. Halt conditions

- `semver.Maven` disagrees with a row of criterion 13. Stop: the fix target of every Maven finding rests on it.
- The probe cannot be made equal to Maven's trees without code that names a package or a group.
- A library call needs the network or gRPC at run time. The design assumes that only the build links them.
- The fixtures are missing and cannot be made again as the results page says.

## 9. Definition of done

- [ ] Criteria 1 to 15 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request lists the six duties with their tests, the pins, and the binary size.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

No changes recorded.
