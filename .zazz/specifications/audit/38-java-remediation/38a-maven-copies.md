# Audit 38a — A Maven project has copies, from its inventory

[Plan](README.md) · **Branch:** `audit-38a-maven-copies`, on `audit-37e-maven-presentation`, the top of the open
stack of phase 1 ([how to build from here](README.md#how-to-build-from-here)).
**Size:** about 28 counted files, plus fixtures. **Evaluator change:** none. No model is called.

## 0. Capability

`remediation.json` of a Maven run lists the project's **copies**: one for each affected package in each module,
with its version, its scope, its advisories, and the paths from the module's own declarations to it. `findings.json`
counts them for each library. `digest.md`, `report.html` and `summary.md` show the affected copies as they do for a
Node project that was run without `--remediation-facts`. `audit query copy`, `why`, `residual` and `summary` answer.

**Why we need this.** After phase 1 the digest of a Maven project says `copies not computed (unsupported:
ecosystem)`. Every later part counts copies: the plan says how many a change clears, the comparison says which are
gone, the Agent links advisories to them. The inventory of phase 1 already holds what a copy needs.

**Is the Node concept needed at all?** Only its name. npm can install one package many times in one project, so a
copy is a place in `node_modules`. Maven installs a package once for each module, almost always at one version.
So a copy is a package in a module, and the copy record, with its location, its paths and its member, says that
without a new field ([D-17](README.md#shared-design-and-decisions)). The exception, two artifacts of one package
at two versions, is in section 4.

## 1. Required reading

- [Plan](README.md): D-17, D-23, the shared contracts, and [how to build from here](README.md#how-to-build-from-here).
- [37c](../37-java/37c-saved-inventory.md), section 4: the inventory. [37d](../37-java/37d-maven-findings.md),
  section 4: members, direct, development. [37b](../37-java/37b-maven-resolver.md), section 4: Maven's scope rule
  and the case `scope-rows`.
- Code to trace on `stage`: `deriveCopies` and `assessProjectCopies` in `audit/cli/copy_evidence.go`;
  `Assess`, `assessCopy` and `assignCopyIDs` in `audit/internal/facts/copies.go`; `Graph`, `Node`, `Edge` and
  `traversable` in `audit/internal/facts/graph.go`; `memberReach` in `audit/internal/facts/member_reach.go`;
  `projectState` in `audit/internal/digest/build.go`; `versionPolicy` in `audit/cli/recommendation_inputs.go`.
- The pattern to follow for a graph that is not read from a lockfile of npm: `yarn.CopyGraph` and its caller
  `readNodeGraph`.
- [Reading results](../../../../docs/audit/guides/results.md) and [queries](../../../../docs/audit/query.md).

## 2. Invariants

- No output of npm, pnpm, Yarn, Python or PHP changes. A Python or PHP project keeps `unsupported: ecosystem`.
- A copy exists only for a package that the inventory lists in that module and that the scanner's output marks.
  Audit adds no copy of its own.
- The scope of a copy is the inventory's. Where the graph and the inventory disagree, the copy is unknown and the
  project is partial. It is never silently one of the two.
- The location of a copy holds no path of the machine, and no version unless the module holds two versions of
  the package.
- Two nodes of the graph never have one location.
- Whether a project gets copies from an inventory is decided by the ecosystem table, whose row says that the
  ecosystem's evidence is an inventory ([37c](../37-java/37c-saved-inventory.md)), and not by the name `maven`.
- No candidate, recommendation or plan is written. `--remediation-facts` reports the candidates of a Maven project
  as not evaluated until [38e](38e-maven-plan.md).

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Graph | `internal/parse/maveninv/graph.go` (new), test | `CopyGraph`: the inventory as a `facts.Graph` |
| Copies | `cli/copy_evidence.go`, `internal/digest/build.go` | `assessProjectCopies`: a project whose ecosystem has inventories is assessed from its inventory, before the test for a Node ecosystem. `deriveCopies`: such a project does not enter the Node branch of the candidate switch. `projectState`: the reason `inventory_unavailable` |
| Policy | `cli/recommendation_inputs.go` | `versionPolicy` gets Maven's: order, range match and change size of [37b](../37-java/37b-maven-resolver.md), with `NPM` false. `Stable` is "no pre-release", which is built (`MavenPreRelease`) |
| Digest and queries | `cli/digest_output.go`, `cli/query_bundle.go`, `cli/query_copies.go` | The graph of a project with an inventory, where the lock graph of a Node project is read |
| Digest words | `internal/digest/project.go` | The section of a Maven declaration is `dependencies`, for both scopes |
| Findings | `internal/report/` (the sentence for a project whose copies cannot be counted) | Not shown for a project with copies; no new text |
| Guides | `docs/audit/guides/results.md`, `guides/recommendations.md`, `query.md`, `how-it-works.md`, `findings-schema.md`, `reference/records.md`, `reference/terms.md`, `reference/rules/ecosystems.md` | What a copy is for Maven, in one sentence or one row each |
| Tests | `cli/maven_copies_test.go` (new), `internal/parse/maveninv/graph_test.go` (new), `internal/digest` | Section 5 |
| Goldens | `testdata/maven/` | `remediation.json`, `digest.md`, `summary.md` and `report.html` of the probe run change: the copies appear. New: the query outputs of criterion 5 |

**Out of scope:** candidates and recommendations, `audit compare`, `--member`, copy locations in `evidence.json`
(it stays at the precision of a record, as for Python), usage evidence, and the Agent.

## 4. Decisions

- **The location** is `<module path>:<groupId>:<artifactId>`, with `.` for the root: `.:org.slf4j:slf4j-api`,
  `app:org.yaml:snakeyaml`. Why no version: the location then stays the same when the version moves, and a
  comparison can say "this copy moved". Why the module: the same package can have another version and another
  scope in the next module.
- **A module that holds two versions of one package.** Maven settles a version for each artifact, and a package
  can have two: its JAR and its test JAR, or two classifiers. The inventory of phase 1 then lists the name twice,
  sorted by version. Each is a node and a copy of its own, and only these get the version in their location:
  `app:org.example:lib@1.0` and `app:org.example:lib@0.9`. Why not one copy with two versions: the copy record
  has one version, and the advisories of the two differ. Why not always the version: almost no copy needs it, and
  it would end the stable location. Lost: such a copy gets a new location when its version moves. A plan treats
  the two as one aim, the package in the module ([38e](38e-maven-plan.md)).
- **The graph, from the inventory** ([37c](../37-java/37c-saved-inventory.md)):

  | Inventory | Graph |
  |---|---|
  | A module | A workspace member, by its path. Its manifest is the module's `manifest` |
  | A package of a module | A node at the location above: name, version, scope `prod` or `dev` from `dev`, the ecosystem, public unless it is another module of the project or has `missing` |
  | A package that is another module of the project | The same, with the origin "source" and the member it is |
  | An edge from the module itself | A root edge of the module's manifest: the name, the requirement as the range, the kind `dev` when the edge's scope is `test`, else `prod` |
  | Any other edge | An edge between two locations of the module, kind `prod`, the requirement as the range. **Left out when it ends at a package that the module itself declares** |
  | An edge that ends at the module itself | Left out. The inventory can hold one, for a package that needs the module's own coordinates, and a walk of paths must not go round |

  The manifest of a root edge is relative to the project: the module's `path` and the file name of its
  `manifest`. The inventory's `manifest` is relative to the target.

- **Why that edge is left out.** `Assess` takes the scope of a copy from the walk of the graph: production when a
  production root reaches it. Maven fixes the scope of a package that the file declares, whatever else reaches it
  ([37b](../37-java/37b-maven-resolver.md), the scope rule, step 1; the module `s1` of the case `scope-rows`). With
  the edge kept, a package declared as `test` that a `compile` path also reaches would be production in the walk
  and `test` in the inventory. Maven's own tree shows such a package once, at its declaration. Lost: the copy's
  list of dependents does not name the other package that needs it. The inventory still holds the edge.
- **The inventory's scope is also set on the node.** `assessCopy` then reports `scope_conflict` for a node that
  the walk finds in production and the inventory marks `dev`. Why: the rule above is ours, and this makes a case
  in which it is wrong visible, as an unknown copy and a partial project.
- **Positive evidence.** For each library with advisories, the locations of that name and version in every module
  get the advisory IDs, as `exact`. Why: the scanner reported on the package at that version, and the inventory
  says which modules hold it. No range is matched to find an affected copy.
- **The range matcher** that `Assess` gets is Maven's of [37b](../37-java/37b-maven-resolver.md).
- **No pin is written on an edge.** A Maven version text is a wish, not an exact pin
  ([37a](../37-java/37a-ecosystem-table.md), row 11, keeps the npm reading for npm).
- **By the table.** `assessProjectCopies` asks the ecosystem table whether the project's evidence is an inventory.
  That admits three kinds of project, and each gets copies:

  | The project | Its inventory | Copies |
  |---|---|---|
  | `maven`, resolved by Audit | Level `resolved`, with edges | Yes |
  | `maven`, from an inventory that the owner's build wrote (`--java-inventory`, 37f) | Level `built`, with the edges that the document has | Yes. Where the document has no edge that leaves the project, the limit `paths_unknown` of 37f holds: the copies have no path, and the project's copies are `partial` with that reason |
  | `gradle`, always from such an inventory | The same | The same |

  None of the three gets a plan from this slice, and the two `built` ones get none from 38e either
  ([D-23](README.md#shared-design-and-decisions)). A project of such an
  ecosystem whose saved run holds no inventory, because it failed before one was written, gets no copies, with
  the status `partial` and the reason `inventory_unavailable`. The reasons of a project's copies are an open list
  in the schema; the digest gets one case for the new one, beside `lockfile_unavailable`. Why a new word: the
  existing one names a lockfile, which a Maven project never has.
- **A failed project that kept its libraries** gets its copies with the status `partial` and the reason that
  `Assess` gives for a project that is not `audited`.
- **Candidates are not evaluated.** With `--remediation-facts`, `findings.json` reports the candidates of the
  Maven project as `unsupported`, as it does today for a project whose ecosystem has no evaluator. Why not leave
  the field to the copy status: a project with computed copies and no candidates would read as evaluated.
- **The digest** of a Maven project is in the state "copies, no candidates", which exists. No new state.

**Points for the session, not verified for this page:**

- whether a location that holds `:` passes `assignCopyIDs`, the locator of `audit query copy` and every place
  that splits a location. `nameAt` in `internal/digest/project.go` falls back to cutting at `node_modules/`; it
  must not be reached for a Maven copy;
- which fields of `Node` and `Edge` the member walk needs beyond the ones named here;
- where the reports choose the sentence for a project without counted copies.

## 5. Acceptance criteria

Tests are in `audit/cli` unless a package is named. "The probe run" is the one of
[37d](../37-java/37d-maven-findings.md), section 5.

1. The probe run's `remediation.json` holds the Maven project with the status `computed` and complete. It has one
   copy for each pair of a module and a package of it that the scanner fixture marks, and no other. Each copy has
   the location of section 4, the inventory's version, the status `affected`, the advisory IDs of the fixture for
   that name and version, and at least one path that starts at a declaration of that module's `pom.xml`.
   `TestMavenCopies`.
2. The member closures are `.`, `app` and `lib`, and the closure of `app` holds `lib`. Each copy names its module
   as its only member. `TestMavenCopies`.
3. The scope of every copy equals the inventory's `dev`: for the probe, and for the nine modules of the case
   `scope-rows`, whose inventories the test writes with the resolver of 37b from its fixtures. In `s1`, `p` and
   `commons-io` are development. No copy is `scope_conflict`. `TestMavenCopyScopeIsTheInventorys` in
   `internal/parse/maveninv`.
4. A graph written by hand in which a production path reaches a package that the inventory marks `dev`, with the
   edge kept, gives that copy `unknown` with `scope_conflict` and the project `partial`. `TestMavenScopeConflictIsSeen`.
5. `audit query summary`, `copy` by ID and by location, `why` by name and `residual` on the saved probe run give
   the outputs of the new golden files. `audit query deps` gives no row. `TestMavenCopyQueries`.
6. Two inventories that differ only in the version of one package give that copy the same ID.
   `TestMavenCopyIDIgnoresVersion` in `internal/parse/maveninv`.
7. **Two versions in one module.** An inventory made from the case `two-artifacts` of the resolver's saved set
   `named`, in which a module holds one package at two versions, gives two nodes and two copies with two
   locations, each with its own version and advisories. No two nodes of any graph that the tests build have one
   location. `TestTwoVersionsInOneModule` in `internal/parse/maveninv`.
8. **A project of the level `built`.** A saved run of a `gradle` project and one of a `maven` project with a
   supplied inventory, from the fixtures of 37f, each have copies; one whose inventory has the limit
   `paths_unknown` has copies without paths and the status `partial`. `TestCopiesOfABuiltInventory`.
9. `findings.json` holds, for each library with advisories, the number of affected copies, and the remediation
   status of the project: copies `computed`; with `--remediation-facts`, candidates `unsupported`.
   `TestMavenCopies`.
10. A Maven project that failed with its libraries kept ([37d](../37-java/37d-maven-findings.md), criterion 6) has
   copies with the status `partial`. One that failed without libraries has none, with the reason
   `inventory_unavailable`, and its digest says so where a Node project says `lockfile_unavailable`.
   `TestMavenCopiesOfFailedProjects`.
11. `digest.md`, `summary.md` and `report.html` of the probe run show the affected copies and no plan, and none
   says that copies cannot be counted. The named golden files of section 3 change, and no other.
12. A Python and a PHP project keep `unsupported` with the reason `ecosystem`, and the goldens of the existing
    ecosystems pass without `-update`.
13. Each guide of section 3 says what a copy is for Maven, and the documentation tests pass.

## 6. Test strategy

- The probe run is the fixture of criteria 1, 2, 5, 9 and 11. Criteria 7 and 8 use fixtures that exist: the
  resolver's case with two artifacts, and the saved runs of 37f.
- Criterion 3 is the proof of the one rule of this slice that concerns Maven. Its expected values are the
  inventories, which 37b proved against Maven's trees.
- Criterion 4 shows that the check is alive. It needs no Maven.
- Not tested here: the number of copies of the three samples. [38e](38e-maven-plan.md) records them in its live
  check.

## 7. Execution sequence

**First failing test:** `TestMavenCopyScopeIsTheInventorys`, for the probe's `app`.

1. `CopyGraph`, with criteria 3, 4, 6 and 7.
2. Maven's policy in `versionPolicy`.
3. `assessProjectCopies` and the candidate switch. Criteria 1, 2, 8, 9 and 10.
4. The graph for the digest and the queries. Criteria 5 and 11, with the goldens.
5. The guides.

## 8. Halt conditions

- Criterion 3 cannot be met by the graph that `CopyGraph` writes, without a change to `Assess`.
- A location with `:` needs a change in more than the places that read a Maven copy.
- A golden file of an existing ecosystem would change.
- The digest needs a new state for a project with copies and no candidates, or a new reason value other than
  `inventory_unavailable`.

## 9. Definition of done

- [ ] Criteria 1 to 13 pass, and the gates of the [plan](README.md#how-to-build-from-here).
- [ ] The pull request shows `digest.md` of the probe run and lists the golden files that changed.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Review pass 1, 2026-12-25.** No finding names this page. Two facts from the build of phase 1 were added to the
table of the graph: an edge of the inventory can end at the module itself, and a module's `path` is relative to
the project while its `manifest` is relative to the target.

**Review pass 2, 2026-12-26.**

| Finding | Outcome |
|---|---|
| 5, rock: "a module holds one version of a package" is false | Fixed. Section 4 says what a copy is when a module holds two versions: two nodes, two copies, and only these have the version in their location. The invariant "two nodes never have one location" and criterion 7, on the resolver's case `two-artifacts` |
| 11, rock: a project of the level `built` | Fixed. The table "by the table" has a row for a Maven project with a supplied inventory and one for `gradle`: copies yes, also without paths. Criterion 8. The base branch is the top of the open stack of phase 1 |
| 3, sand: stale names | `Stable` is the built rule, not a placeholder |

**Review pass 3, 2026-12-26.**

| Finding | Outcome |
|---|---|
| 9, pebble: 37e was called "not built" | It is pull request #728, on 37f. This slice stands on it, so its goldens and guides start from the texts of 37e |
