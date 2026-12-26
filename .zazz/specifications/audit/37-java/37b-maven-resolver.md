# Audit 37b — Resolve a `pom.xml` to a graph, as Maven does

[Plan](README.md) · **Branch:** `audit-37b-maven-resolver`, on `audit-37a-ecosystem-table`.
**Size:** about 20 counted files, plus fixtures. **Evaluator change:** none. No command uses the package yet.

## 0. Capability

A new package, `audit/internal/parse/maven`, takes a `pom.xml`, the other `pom.xml` files of its build and a registry,
and returns the packages that Maven would install: name, version, scope, whether the project declares it, and the
edges between them with the version that each edge asked for. It also returns what it could not apply. A second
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
  every call. Only the first leaves a package in the graph as not found.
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
| `audit/internal/parse/maven/testdata/probe/` | New fixtures | The three `pom.xml` files, Maven's two trees, the documents |
| `audit/internal/model/maven_version.go`, test | New | Compare, valid, stable, and the size of a change, on `semver.Maven` |
| `docs/contributing.md` | Modified | One paragraph: how the probe fixtures were made and how to refresh them |

**The pins of D-1:** `deps.dev/util/maven v0.0.0-20260928000106-0e158e8db197`,
`deps.dev/util/resolve v0.0.0-20260727054525-2946ae4a6141`, `deps.dev/util/semver v0.0.0-20260727054525-2946ae4a6141`.

**Fixtures.** From `<container>/_test-findings/audit-java-step-0/`: `probe/pom.xml`, `probe/lib/pom.xml`,
`probe/app/pom.xml`; `out/probe/tree-lib.json` and `tree-app.json`; and the files under `documents/probe/`, without
the paths below `com/example/probe/`, as one deterministic gzip of a JSON object from path to text. The archive is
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
    Modules map[string][]byte // every pom.xml of the build, by target-relative path
}

type Node struct {
    Name, Version, Scope string // Name is groupId:artifactId
    Direct, NotFound     bool
}

type Edge struct{ From, To, Requirement, Scope string } // From and To are Name@Version; the project is ""

func Resolve(ctx context.Context, registry Registry, module string, opts Options) (Graph, Limits, error)
```

- **One registry interface, two implementations.** Why: the tests and a later replay answer from saved documents with
  the same code path as the network. Rejected: a fake HTTP server, which tests the transport and not the resolver.
- **The glue has six duties,** each from a difference that step 0 measured:
  1. Sibling modules and a parent in the repository are found in `Options.Modules` by their coordinates, before the
     registry is asked.
  2. The profiles of each parent POM are activated before the child inherits from it.
  3. A requirement on a relocated package is replaced by one on its new coordinates. The old coordinates do not
     enter the graph. The relocation is recorded in the limits.
  4. A package that the registry does not hold stays in the graph, without dependencies, marked `NotFound`.
  5. Scope is Maven's: a declaration of the project keeps its scope; any other package gets the widest scope that
     its parents hand down, where a parent hands down its own scope, narrowed to `runtime` when the edge is
     `runtime` and the parent is `compile`. Widest first: `compile`, `runtime`, `provided` and `system`, `test`.
  6. A profile condition that the library cannot read leaves that profile off and is recorded.
- **The Java level (D-3)** is read from the model after its parents are merged and before JDK profiles are applied:
  `maven.compiler.release`, else `maven.compiler.target`, else `java.version`. The level and its source are in the
  limits. With none, the limits name every profile that has a JDK condition.
- **Limits are typed values, not text:** repositories declared and not contacted, profiles that declare
  dependencies and were not active, conditions not read, packages not found, declarations of a type other than `jar`
  that were skipped, relocations, the Java level. Repositories, profiles and conditions are those of the files in
  `Options.Modules`, not of the registry's files. Why typed: 37d turns them into the report's limits, and a test
  compares values.
- **Bounds.** A document is at most 8 MiB. A resolution reads at most 5,000 documents and follows at most 100
  parents. Passing a bound is an error that names it. Why: the time must not grow without a limit
  ([design principles](../../../standards/design-principles.md), section 4).
- **The HTTP registry** retries as the advisory client does: four attempts on 408, 429 and 5xx, honouring
  `Retry-After`. It follows no redirect and uses no proxy. 404 is "not found"; every other end is an error.
- **Stable versions.** A version is not stable when Maven's order gives it one of the qualifiers `alpha`, `beta`,
  `milestone`, `rc` or `snapshot`. Why: these are the qualifiers that Maven itself orders before the release.

## 5. Acceptance criteria

1. For the probe's `lib` and `app`, with the saved documents and no network, the packages, versions and scopes equal
   Maven's trees: 17 and 30 packages. `TestProbeEqualsMaven`.
2. The same test asserts the edges: 17 for `lib` and 44 for `app`, each with the version it asked for.
3. `slf4j-api` is in both modules, from the parent's profile, with the Java level `17` and the source
   `maven.compiler.release` in the limits. With that property removed from the fixture, `slf4j-api` is absent and the
   limits name the profile `jdk17plus`. In both cases the limits name `by-property` as not active.
   `TestParentProfileNeedsJavaLevel`.
4. `app` holds `com.mysql:mysql-connector-j` and `com.google.protobuf:protobuf-java` and does not hold
   `mysql:mysql-connector-java`. The limits record the relocation. `TestRelocationReplacesCoordinates`.
5. `app` resolves `probe-lib` from `Options.Modules`; the registry is never asked for a path below
   `com/example/probe/`. `TestSiblingModuleIsLocal`.
6. When the registry answers "not found" for a declared package, that package is a node with `NotFound`, without
   dependencies, and every other package resolves. When the registry returns an error for the same path, `Resolve`
   returns an error and no graph. `TestNotFoundIsNotAFailure`, both cases in one table.
7. A parent with the JDK condition `[9` leaves its profile off, is recorded, and the resolution completes.
   `TestUnreadableProfileConditionIsCounted`.
8. The scope rule, on graphs written by hand: a package that the project declares `provided` stays `provided` when a
   `compile` path also reaches it, and its children are `provided`; a `runtime` edge below a `compile` parent gives
   `runtime`; a package below a `test` declaration only is `test`. `TestMavenScopeRule`, one table.
9. A `pom.xml` that names two repositories gives the limit "2 repositories not contacted". `TestDeclaredRepositoriesAreCounted`.
10. The HTTP registry returns "not found" for 404, retries 503 and then succeeds, returns an error after four
    failures and for a document over the size limit. `TestHTTPRegistry`, with a `http.RoundTripper`.
11. Maven's version order holds for: `1.0-alpha-1 < 1.0-beta-1 < 1.0-milestone-1 < 1.0-rc-1 < 1.0-SNAPSHOT < 1.0 <
    1.0-sp-1`; `1.0-RC1 < 1.0`; `1 = 1.0 = 1.0.0`; `1.0-ga = 1.0`; `1.9 < 1.10`; `2.9.10 < 2.9.10.8`;
    `32.0-jre < 33.8.0-jre`. Stable: `5.3.9.RELEASE`, `2.0.Final`, `33.8.0-jre`, `20190722`. Not stable: `2.0-M1`,
    `1.0-RC1`, `1.0-SNAPSHOT`. `TestMavenVersionOrder`.
12. `CGO_ENABLED=0 go build ./audit/...` passes, and the pull request states the size of the `audit` binary before
    and after.
13. Two runs of `TestProbeEqualsMaven` give graphs that are equal byte for byte when encoded. Run under `-race`.

## 6. Test strategy

- The probe is the main proof, because it holds every hard form that step 0 found. One test loads it once.
- Each of the six duties has one test that fails when the duty is removed. Duties 1 to 4 use the probe; duty 5 uses
  graphs written by hand, because the probe has no package with two scopes; duty 6 uses a parent written for it.
- The registry is tested apart from the resolver, with injected answers. No test opens a socket.
- Not tested here: verademo, WebGoat and BenchmarkJava. Their documents are megabytes; 37d checks them live once and
  keeps verademo as its own fixture.

## 7. Execution sequence

**First failing test:** `TestProbeEqualsMaven` for `lib`.

1. The modules in `go.mod`, with `go mod tidy`. This step needs the Go module proxy once. Where the tooling sets
   `GOPROXY=off` ([linked-computer toolchain](../../../docs/worktree-setup.md#linked-computer-agent-toolchain)), the
   modules must be in the module cache first. Then `go build ./...` and the size of the binary.
2. `Registry`, the in-memory registry, the fixture loader.
3. `Resolve` as the trial did it, until `lib` equals Maven except `slf4j-api`.
4. Duties 2, 3 and 1, in that order, until `lib` and `app` are equal. Then duties 4 and 6.
5. The scope rule and its table.
6. Limits and bounds.
7. The HTTP registry.
8. `maven_version.go`.

## 8. Halt conditions

- `semver.Maven` disagrees with a row of criterion 11. Stop: the fix target of every Maven finding rests on it.
- The probe cannot be made equal to Maven's trees without code that names a package or a group.
- A library call needs the network or gRPC at run time. The design assumes that only the build links them.
- The fixtures are missing and cannot be made again as the results page says.

## 9. Definition of done

- [ ] Criteria 1 to 13 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request lists the six duties with their tests, the pins, and the binary size.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

No changes recorded.
