# Audit 37c — A saved run can name an inventory that Audit wrote

[Plan](README.md) · **Branch:** `audit-37c-saved-inventory`, on `audit-37b-maven-resolver`.
**Size:** 30 counted files, plus two schema mirrors and one fixture bundle. The first estimate was 14. **Evaluator change:** none.

## 0. Capability

A project of a saved run can name one **inventory**: a file under `raw/` that lists the packages of each module, the
edges between them and what could not be read. Both readers of a saved run load it, check its digest and its shape,
and write it back when the run is rebuilt. The ecosystem table gets its `maven` row, so a saved run may name a Maven
project. Nothing writes an inventory yet, and no project is discovered as `maven` yet.

**Why we need this.** Copies, the digest, the SBOM and replay read a project's lockfile today, by a fixed file name
in the target. A Maven project has none. Without a declared file, a rebuilt run would have to resolve again, and the
Agent, which copies only declared files, would carry a run that cannot be rebuilt.

## 1. Required reading

- [Plan](README.md): decisions D-7 and D-8, the shared contracts, and the
  [rules](README.md#rules-for-the-implementing-session).
- [What is saved in the run](../../../proposals/audit-java-capabilities.md#what-is-saved-in-the-run). This slice
  takes the first of its two points. The second, the registry documents, is not built (D-7).
- [Saved results](../../../architecture/saved-results.md) and the [manifest reference](../../../../docs/audit/reference/manifest.md).
- Code to trace, as the pattern to follow: `yarn_declarations`. It is a file of one project, declared as a
  `model.Input` on `projectRun`, allowed for one ecosystem, loaded by both readers and named in the schema. Start at
  `YarnDeclarations` in `audit/cli/manifest.go` and follow its uses through `audit/cli/ingest.go`,
  `audit/cli/query_bundle.go` and `CheckBundle` in `audit/internal/schema/bundle.go`.
- The Agent's two copiers. `agent/internal/intake/capture.go` takes every declared file under `raw/`; see
  `TestCopierIgnoresTargetRelativeLocks`. `projectEvidence` in `agent/internal/comparison/snapshot_manifest.go`
  copies a fixed list of a project's files and then runs `audit compare` on the copy; see
  `TestSnapshotCopiesYarnDeclarations`.

## 2. Invariants

- A saved run of npm, pnpm, Yarn, Python or PHP keeps its bytes. The new field is absent there, and a run that
  carries it for one of them is refused.
- A project has a lockfile or an inventory, never both.
- A declared inventory that is missing, larger than its limit, of another digest or of another shape stops the
  reader with the file named. It is never skipped.
- Every `path` and `manifest` of the inventory is relative and inside the target. The reader refuses a limit subject
  or a `missing` with a local absolute path, as `model.HasFilePath` finds one. It does not find a `file:` address, and
  it does not look at the other texts; keeping those free of paths of the machine is the writer's part (37d).
- The shape is closed: an unknown field is refused, in the Go reader and in the schema.

## 3. Scope

| Files | New or modified | Change |
|---|---|---|
| `audit/internal/inventory/inventory.go`, test | New | The document's types, the strict bounded reader, the deterministic writer, its checks |
| `audit/internal/model/ecosystems.go`, test | Modified | The `maven` row: OSV name `Maven`, package URL type `maven`, detector `osv-scanner`, manifest `pom.xml`, no lockfile name, evidence from an inventory, display name `Maven`, the version scheme of `maven_version.go`. `maven` enters no list of the recommendation policy or of the comparison rules |
| `audit/cli/manifest.go` | Modified | `projectRun` gets `inventory`, an optional `model.Input` |
| `audit/cli/ingest.go` | Modified | Validation of the reference; the replay reader loads and republishes the file |
| `audit/cli/query_bundle.go` | Modified | The query reader loads the file |
| `audit/internal/schema/schema.go`, `bundle.go`, tests | Modified | `runShape` and `CheckBundle` know the field and the file |
| `audit/schema/zazzles.audit.run.v1.schema.json` and its mirror in `docs/audit/schema/` | Modified | `$defs/projectRun` gets `inventory` |
| `audit/schema/zazzles.audit.inventory.v1.schema.json`, its mirror, `audit/schema/embed.go` | New | The schema of the document |
| `audit/cli/query_release.go`, `query.go` | Modified | `audit query validate` checks the file; `audit query schema inventory` prints its schema |
| `audit/internal/model/clean.go`, `audit/cli/output.go`, `audit/internal/report/json.go` | Modified | One rule for a path inside the target |
| `audit/cli/tools.go` | Modified | `audit tools` leaves the `maven` row out until 37d |
| `docs/audit/reference/manifest.md`, `query.md`, `findings-schema.md` | Modified | The field, the file and what `validate` checks |
| `agent/internal/comparison/snapshot_manifest.go`, test | Modified | The Agent's own run type gets `inventory`, and `projectEvidence` copies it, with the limit it has for a lockfile |
| `audit/testdata/maven/inventory-bundle/` | New fixture | A saved run written by hand: one Maven project, a root and two modules, one inventory |

**Out of scope:** writing an inventory, reading one into findings, discovery, the registry documents, `gradle.lockfile`,
a supplied inventory, and any other change to the Agent.

## 4. Decisions

**The file** is `raw/projects/<n>/inventory.json`, beside the other files of the project. `<n>` counts from 1.

```json
{
  "schema": "zazzles.audit.inventory/v1",
  "level": "resolved",
  "modules": [
    {
      "path": ".",
      "manifest": "pom.xml",
      "manifest_sha256": "9f2c…",
      "name": "com.example.probe:probe-parent",
      "version": "1.0.0",
      "packages": [
        {"name": "org.slf4j:slf4j-api", "version": "2.0.9", "scope": "compile", "dev": false, "direct": true}
      ],
      "edges": [
        {"from": "", "to": "org.slf4j:slf4j-api@2.0.9", "requirement": "2.0.9", "scope": "compile"}
      ]
    }
  ],
  "limits": [
    {"kind": "repositories_not_contacted", "subjects": ["pom.xml: https://repo.example.test/releases"]}
  ]
}
```

- **Every `pom.xml` of a project is a module, the root too.** The root has the path `.` and comes first; the others
  follow, sorted by path. Why: the root can declare packages of its own, as the probe's root does, and the first
  member of a saved project must be `.` today.
- **A module names the file it was read from and that file's digest.** Why here and not on the project: the inputs
  of a saved project must equal its passes, and a path of the target outside `raw/` is refused there. The inventory
  is the evidence of what was read. Both fields are absent for a level that has no such file.
- **One field, `level`, instead of a source and a level.** Why: the proposal's four sources and four levels map one
  to one (`resolved`, `locked`, `built`, `shipped`), so the second field could only disagree with the first. The
  schema lists the four; this lane writes `resolved` only.
- **Packages and edges are listed per module.** Why: a copy is a package in one module (D-8), and the same package
  can have another scope in the next module. Rejected: one flat list with a module column, which needs a rule for
  every reader to group it again.
- **`scope` is the build tool's own word and `dev` is Audit's reading of it.** Why: the reader of the file then needs
  no rule of Maven or Gradle, and the report can still say `provided`. The writer applies D-4.
- **An optional `missing` on a package** names the document that the registry does not hold: the package itself,
  or a parent or an imported BOM of it.
- **An empty end of an edge is the module itself.** An empty `from` is what the module needs. An empty `to` means
  that a package needs the module's own coordinates, as a package that depends on an older release of the project
  does. Every other end is `name@version` of a package of the same module. Both ends empty is refused.
- **An optional `files`** lists every path of the target that was read, or looked for, to find the packages, and that
  is no module's own manifest: a parent, or a module that only a profile lists and that has no file.
  `"files": [{"path": "parent/base.xml", "state": "read", "sha256": "9f2c…"}, {"path": "it/pom.xml", "state": "absent"}]`

  | State | Meaning | `sha256` |
  |---|---|---|
  | `read` | A file was there and was read, also when it was not used afterwards | Present |
  | `absent` | Nothing was there | Absent |
  | `unreadable` | Something was there that was not read: a link, a directory with the name of the file, a file over a bound | Absent |

  It is sorted by path, each path once, the path relative to the target and to a file. It is absent when there is
  none, never `null` and never empty. A path that is a module's manifest is refused. Why one list: with another file
  at one of these paths the packages can be others, so a reader that binds a run to a commit has to compare each of
  them. It can do so by the state alone, without knowing what the file was for; a path with the state `unreadable`
  cannot be compared, so a run that has one cannot be shown to match a commit. Rejected: a list for each kind of
  file. Three reviews of the Agent slice each found one more kind that no list had. Nothing writes it in this slice.
- **An optional `files_not_named`** counts the paths that `files` cannot hold, because the rule for every path of a
  run refuses a colon and a backslash. It is absent when there is none. Why: a reader then knows that the list is
  not whole. Nothing writes it in this slice.
- **An optional `releases`** holds the versions that Maven Central listed for a package when Audit asked:
  `"releases": [{"name": "org.yaml:snakeyaml", "versions": ["1.33", "2.0"]}]`. It is sorted by name, each name once,
  with the versions in the registry's order, each a text without spaces, at most 20,000 for one name. It is absent
  when nothing was asked, and `null` is refused. Why: a fix target can then be checked against what the registry
  holds, and a replay stays offline. Nothing writes it in this slice.
- **Limits are a kind and its subjects.** The reader checks the form of a kind (lower-case words joined by `_`), not
  a list of kinds. Why: the kinds belong to the slice that writes them; 37d owns the Maven kinds and their texts.
- **Checks of the reader:** the root first, then modules sorted by path, each once; packages sorted by name, then
  version, each once; files sorted by path, each once, none of them a module's manifest, and a `sha256` exactly when the state is
  `read`; every edge end exists; `path` and `manifest` are relative,
  clean and inside the target, by the rule for every other path of a run; no subject of a limit and no `missing`
  holds a local absolute path that `model.HasFilePath` finds, which a `file:` address is not; at most 64 MiB, the limit of a lockfile today. A required field that is absent or `null` is refused, not read as an empty
  text or false. An error quotes at most the start of a value.
- **`audit query validate` applies the same checks**, and the digest, because the Agent runs it before it reads a
  saved run.
- **One addition to the Agent.** Its snapshot copier lists the files of a project by name, so a file it does not
  know is missing from the copy, and `audit compare` on that copy fails. Without the addition, the Agent's
  `discover`, `compare` and `relations` would fail after 37d on a repository with a Node project and a `pom.xml`.
  This is the only change to the Agent in the lane.
- **The `maven` row lands here.** Why: the run record refuses a project whose ecosystem has no row, so the fixture of
  this slice needs it. Discovery still reports a `pom.xml` as `jvm` until 37d. `--ecosystems maven` is accepted from
  here on and selects nothing until then.
- **A valid project with an inventory.** Today the validation of a saved project sends every OSV-Scanner project
  that is not Yarn to the Python rules, and refuses a tool or a pass without a lockfile name. For an ecosystem whose
  row says that its evidence is an inventory, these rules hold instead:

  | Part | Rule |
  |---|---|
  | Tool | `osv-scanner`, or none where a project of another ecosystem may have none today |
  | Lockfile | None on the project, and no `lock_evidence` |
  | Inventory and passes | One of three states, below |
  | Pass | The scope `all`, as the Yarn path records it, without a lockfile name |
  | Inputs | Equal to the passes, as for every project |
  | Members | With an inventory: the project's `workspaces` equal its module paths, in the same order. Without one: `workspaces` is checked as for a Yarn project without declarations |

  | State | Inventory | Passes | When |
  |---|---|---|---|
  | Not read | None | None | The project was excluded, or it failed before an inventory was written |
  | Read, not scanned | Present | None | The scanner is missing or failed |
  | Scanned | Present | One | Every other project |

  A project without a pass has a `status` that is not empty.
  The Yarn path allows the same states: a Yarn project without passes and without declarations is valid today.

- **The fixture** is a project with the outcome `audited`, one pass with a small scanner output, and the inventory.
- **Normalization still refuses.** `audit ingest --raw` on the fixture passes validation and then ends with an
  error that names `maven` and says that Audit has no reader for it. No file is written. The refusal comes before
  the recorded outcome is compared with the normalized one. 37d replaces it.

## 5. Acceptance criteria

1. The fixture passes `CheckBundle` and the validation of the replay reader, and both readers hold the inventory's
   bytes. `TestInventoryReferenceValidation` in `audit/cli`.
2. The same test, one case each, refuses with the file named: no file, another digest, a file over the limit, an
   unknown field, an edge to a package that is not listed, modules out of order, a path that leaves the target, a
   project that has both `lock_evidence` and `inventory`, a pass with a lockfile name, a pass without an inventory,
   and module paths that differ from the project's `workspaces`. Each of the three states of section 4 is accepted.
3. A saved run of each existing ecosystem with an `inventory` field is refused.
   `TestInventoryOnlyForInventoryEcosystems`.
4. `git diff --stat <base> -- audit/testdata` lists only `audit/testdata/maven/`, and the golden, replay and
   saved-bundle tests pass without `-update`.
5. The writer is deterministic and the reader accepts what it wrote: encode, decode, encode gives the same bytes.
   `TestInventoryRoundTrip` in `audit/internal/inventory`.
6. The schema mirrors are equal, the new object is closed and every field has a description: the existing schema
   tests pass with the new file listed.
7. The fixture validates against both schemas. `TestInventoryFixtureMatchesSchema`.
8. Both copiers of the Agent take the inventory. The copying step of `agent/internal/intake`, called on the
   fixture, holds `raw/projects/1/inventory.json` with the same digest and takes no `manifest` path of the inventory
   for a file of the run; no code changes there. The snapshot of `agent/internal/comparison` holds the file too.
   `TestSnapshotCopiesInventory`, after the model of `TestSnapshotCopiesYarnDeclarations` without its last step:
   that one runs `audit compare` on the copy, and Audit has no reader for a Maven project before 37d.
9. `docs/audit/reference/manifest.md` names the field and the file, and the documentation tests pass.
10. `audit ingest --raw` on the fixture ends as section 4 says, and writes no file. `TestInventoryProjectHasNoReaderYet`.

## 6. Test strategy

- The fixture is written by hand and small: a root and two modules, five packages. It is the only new saved run.
- Each refusal of criterion 2 is one row that changes one thing in a copy of the fixture.
- Criterion 8 runs the Agent's own code on the fixture. It proves that the intake copier needs no change and
  that the snapshot copier's one addition is enough. It calls the copying step, not the whole capture, which
  also replays the run.
- Not tested: the content of a real inventory. 37d writes one and compares it with Maven.

## 7. Execution sequence

**First failing test:** `TestInventoryRoundTrip`.

1. The document's package.
2. The `maven` row, with `TestEcosystemTableKeepsValues` extended by one literal row.
3. The field on `projectRun`, the schema of the run, the mirror, `runShape`.
4. Validation, then the two readers, then `CheckBundle`.
5. The fixture and criteria 1 to 3, 7 and 8.
6. The manifest reference.

## 8. Halt conditions

- The Agent needs more than the field and the line that section 3 names.
- A saved run of an existing ecosystem changes its bytes.
- The run schema cannot take an optional field without a new schema version.

## 9. Definition of done

- [ ] Criteria 1 to 10 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

The decisions above already say what the code does. This list says what changed from the first text, and why.

**Implementation**

- `TestLifecycleLegacyBundles` replays every saved run under `audit/testdata`. It expects the refusal of the new
  fixture until 37d adds the reader.
- `audit tools` leaves out a row whose evidence is an inventory. Its check of OSV-Scanner for Maven comes in 37d, and
  without this the command would print a refused line.
- `docs/audit/findings-schema.md` got one row, because its table lists every saved file with its schema.
- For a fault that `raw/run.json` alone shows, the query reader names that file. It gives one text for every fault of
  the manifest. The replay reader names the inventory.
- The refusal "no reader" covers only a project without a recorded status. One that was excluded or failed needs none.

**Review pass 1**

- `audit query validate` checks the digest of an inventory and the rules that its schema cannot hold.
- `Decode` refuses a required field that is absent or `null`, and an optional text that is present and empty.
- One function, `model.SafeRelative`, decides what a path inside a target is, for `audit/cli`, the reports and the
  inventory. Limit subjects and `missing` are checked with `model.HasFilePath`.
- The meaning of an empty `to` is written down. An edge with two empty ends is refused.
- A project without a pass needs a status.
- Errors quote at most 80 bytes of a value.

**From the review of 37d**

- The optional section `releases`.

**Review pass 2**

- The specification and the schema claim only the checks for paths of the machine that the code makes. The rule of
  `model.HasFilePath` stays, because the saved runs of every ecosystem use it.
- `audit query schema` knows the kind `inventory`, and the guide of `audit query validate` names the file.
- A package without a version has a test row, and each refusal row pins its message.

**From the review of the Agent slice**

- The optional section `files`.
- `files` is one list of every path that was read or looked for, with a state, and `files_not_named` counts those
  that it cannot hold. An optional section `passed`, for the places where a parent was looked for and not taken, was
  added and is gone again: a missing module was a third case, and the list has room for every case.
- A BOM is read from the target only as a module. The texts that named an imported BOM among the files were wrong.
- **The identifier stays `zazzles.audit.inventory/v1`** although the shape of `files` changed twice during this lane.
  Nothing of it was merged or released, so no saved run outside this lane has the older shapes. A bundle that an
  earlier build of this lane wrote, with `files` entries without `state` or with a list `passed`, is refused by the
  reader; run Audit again for it.
- **Review pass 4, limited to the change since the ready mark:** no fault in the reader or the format; 3 pebbles in
  text. The schema's description named the removed list `passed` and left out the two rules that the reader checks
  beyond the schema for `files`; it is corrected, with its mirror. The sentence above about the identifier is new.
  The pull request text is written again.
