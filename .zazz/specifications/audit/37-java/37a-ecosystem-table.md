# Audit 37a — One ecosystem table, and honest answers for an unknown ecosystem

[Plan](README.md) · **Branch:** `audit-37a-ecosystem-table`, on `stage`. **Size:** about 42 counted files.
**Evaluator change:** none.

## 0. Capability

Every fact that Audit needs about an ecosystem stands in one table: its OSV name, its package URL type, its lockfile
name, its detector, its default manifest. A place that meets an ecosystem without a row no longer answers as if it
were npm or Python. It refuses, or says that it did not evaluate. No output of npm, pnpm, Yarn, Python or PHP changes.

**Why we need this.** A review ran three of these places with the value `maven`. The comparison read
`5.3.9.RELEASE`, `32.0-jre` and `2.0.Final` as unreadable and `2.0-M1` as a stable release. A fix in `2.9.10.8` was
lost without a word. The SBOM inventory was empty with no gap and no error. Without this slice, Maven would get
answers that look right.

## 1. Required reading

- [Plan](README.md), the [rules for the implementing session](README.md#rules-for-the-implementing-session).
- [Wrong defaults to remove first](../../../proposals/audit-java-capabilities.md#wrong-defaults-to-remove-first).
- [Design principles](../../../standards/design-principles.md), section 4: a change in one place that breaks another
  without a failing test.
- Code to trace: the helpers in `audit/internal/model/ecosystems.go` (`NodeEcosystem`, `ComposerEcosystem`,
  `OSVEcosystem`, `PackageURLType`, `NodeLockName`), `AuditEcosystemKnown` in `audit/internal/model/run_record.go`,
  and `PythonTool` in `audit/internal/run/python.go`.

## 2. Invariants

- No file under `audit/testdata/`, `agent/` test data or `docs/samples/` changes. No test is run with `-update`.
- Every function keeps its result for `npm`, `pnpm`, `yarn`, `python`, `php` and `composer`, and for the empty
  ecosystem where it means npm today.
- A known, unsupported ecosystem (`jvm`, `go`, `rust`, `ruby`, `dotnet`) keeps its output: no section, reason or
  notice is added for it.
- No Java name enters the code. `jvm` keeps its row as it is: known, unsupported. `maven` gets its row in 37c.
- An unknown ecosystem never yields a version order, a range match, an advisory name, a registry address or the word
  "covered". It yields the state that the place already has for "not evaluated", or an error.

## 3. Scope

All paths are under `audit/`. The table lists the function to change; its tests sit beside it.

**The table.** `internal/model/ecosystems.go` gets one row for each known ecosystem and one lookup. The existing
helpers read it.

| Column | Read today by |
|---|---|
| Name | `AuditEcosystemKnown` |
| OSV name, package URL type | `OSVEcosystem`, `PackageURLType` |
| Lockfile names | `run.LockName`, `NodeLockName`, `safeProject` in `internal/report/json.go` (it takes the name from the ecosystem, and only for a tool of that ecosystem), `internal/evidence/members.go` |
| Detector tool | `project` in `internal/run/detect.go`, the tool list of `cli/tools.go`, the check of saved tools in `internal/model/run_record.go` |
| Default manifest | `manifestName` in `internal/digest/header.go`, `ManifestPath` in `internal/digest/ids.go` |
| Advisory feed, registry label, display name | `feedName` in `internal/publisher/match.go`, `cli/recommendation_report.go` |
| Failed projects keep their libraries | `internal/report/json.go` |
| Version scheme | `osvRangeCoverage`, the fix reader and the NVD range reader in `internal/enrich/`, `affectedRange.contains`, `model.NodeFix`, `internal/evidence/disagreements.go` |

- The table holds names and functions of `internal/model` only. `internal/parse/npm` and `internal/facts` import
  `model`, so the recommendation policy and the comparison rules cannot be cells. They stay explicit lists in their
  own files (rows 1 and 2 below), each with a default that refuses.
- **The version scheme** is one value with four functions: compare two versions, is this text a version, the
  minimum that a range text names, and the size of a change. For all six existing names it holds today's functions
  of `internal/model`: `CompareVersions`, `IsVersion`, `ExactMinimum` and `VersionChange`. Those are what the
  readers above use today for Python and PHP too, because they take no ecosystem; the one that does,
  `namesFixedRelease`, keeps its own branches. This slice keeps those results and only makes each reader ask the
  table. The readers of `internal/enrich` get the OSV name (`npm`, `PyPI`, `Packagist`), so the table is also
  looked up by that name. `NodeFix` gets the scheme as an argument, beside the range matcher that its caller passes
  today; its existing tests change in the call and keep their expected values. **The range matcher** (is this
  version inside this range text) is not a cell: npm's lives in `internal/parse/npm`, which imports `model`. Its
  two users, the caller of `NodeFix` and `affectedRange.contains`, choose it by ecosystem and refuse an ecosystem
  they do not know. That the scheme of Python and PHP is npm's is recorded in the
  pull request as an observation; changing it is not in this lane.
- **The `go` row has the version scheme too**, and no other cell for reading. The readers of OSV and NVD records are
  tested with captured Go advisories, which they read in this order today. No Go project is audited.
- A cell that is empty means that the capability is not there for the ecosystem.

**Wrong defaults.** Each gets an explicit list of the ecosystems it serves and a default that refuses.

| # | Function | Answer for an unknown ecosystem today | After |
|---|---|---|---|
| 1 | `versionPolicy`, `cli/recommendation_inputs.go` | npm's policy | No policy. Every caller checks for it before it calls one of its functions; the candidates are reported as unsupported |
| 2 | `prerelease`, `matcherFor` and the version comparison in `internal/compare/decide.go` | Python's rules | Undecided, as for a version that cannot be read today. No new reason value |
| 3 | `osvEcosystem`, `internal/freshness/candidate_advisories.go` | Asks OSV for npm advisories | Not checked |
| 4 | The OSV name in `internal/facts/candidate_advisories.go` | npm | `model.OSVEcosystem`; no entries for an empty name |
| 5 | `RegistryCandidateKey`, `internal/freshness/candidate_registries.go`, and its callers in `cli/candidate_evidence.go` | The npm registry | `registry_ineligible`. An empty key already means "an npm package", so every reader of a registry first asks `freshness.CandidateEcosystem` |
| 6 | `foreignRelease`, `cli/candidate_evidence.go` | Packagist | Explicit for Composer |
| 7 | `feedName`, `osvName` in `internal/publisher/match.go`; `orderOf` in `internal/publisher/order.go` | npm's feed, names and order | Undecided |
| 8 | `coversLock`, `cli/publisher_advisories.go` | Reported as covered | Not covered |
| 9 | `Inventory`, `internal/sbom/cyclonedx.go` | Empty, without a gap or an error | An error, shown as unavailable |
| 10 | `osvRangeCoverage` in `internal/enrich/osv.go`; `internal/enrich/fix.go`; the default of `namesFixedRelease` in `aliases.go` | npm's order; a bound that is not three numbers loses the fix | The scheme of the table's cell; with an empty cell, the state that a range which cannot be read gets today. `namesFixedRelease` keeps its branches for PyPI and Packagist, which use Python's and Composer's order |
| 11 | `describeEcosystemEdges`, `internal/facts/copies.go` | npm's pins and aliases | Explicit for npm |
| 12 | `manifestName` in `internal/digest/header.go` | `package.json` | Empty. `ManifestPath` in `ids.go` takes the ecosystem and uses its default manifest for an empty name; without a default, the path is the directory |
| 13 | `PackageURLType` used to compare or to group, in `internal/evidence/sources.go`, `cli/publisher_findings.go`, `internal/digest/publisher.go` | Two unknown ecosystems are equal | Where two are compared: `model.SameRegistry`, false when either is unknown. Where the type is a map key: `toolIDs` leaves out an entry with an empty type; `publisherOpen` counts every package that was not checked, under the name of the ecosystem when it has no type |
| 14 | `affectedRange.contains`, `internal/report/patch.go` | npm's comparison | The ecosystem is passed in; with an empty cell, "not known", which the function can already return |
| 15 | `NodeFix` and `intervalEnd` in `internal/model/ecosystems.go`; the covered check in `internal/enrich/nvd.go`; the comparison of fixes in `internal/evidence/disagreements.go` | npm's comparison, npm's test for a version, npm's reading of a minimum and of the size of a change | The scheme of the table; with an empty cell, the advisory is unresolved and the fixes are not compared |
| 16 | `newProjectBuilder`, `internal/digest/project.go` | Fills an empty policy with npm's comparison, change size and version test | Leaves it empty and compares no version. No project of this lane reaches it: a project without copies gets no builder |

**Not changed: places that say nothing.** Six places give no answer for an ecosystem they do not know, or word
the absence with a reason of another case: `cli/freshness.go`, `cli/compare_capture.go`, `readGraph` in
`cli/compare.go`, `internal/publisher/origins.go` and `fetch.go`, `cli/support.go`. Saying the reason `ecosystem`
there would need a value that the closed lists of reasons do not have, and would add output to every unsupported
project. They stay as they are. [37e](37e-maven-presentation.md) makes sure that a Maven project never reaches a
place that words the wrong reason.

**Routing.** Where `PythonTool` decides the path, the ecosystem decides first: `cli/manifest.go`, `cli/ingest.go`,
`internal/run/tools.go`, `internal/run/python_tool.go`. A project that uses OSV-Scanner and is neither Yarn nor
Python is refused there, with the existing reason `unsupported tool evidence`. `run.CheckPythonTool` checks pip-audit
and OSV-Scanner for a Python project, beside `CheckYarnTool`; `CheckTool` refuses both tools.

**Other closed lists** read the table: `internal/publisher/saved.go`, `internal/evidence/comparison_lookup.go`.

**Out of scope:** any Java behavior, the schemas, the Agent's own lists, the Node-only gates for copies (phase 2),
and `VersionPolicy.NPM` itself.

## 4. Decisions

- **One table, not a registry of plug-ins.** Why: a reader finds every fact about an ecosystem on one screen, and a
  missing cell is a compile-time zero value that the callers already treat as unknown. Rejected: an interface per
  ecosystem, which this slice does not need.
- **The empty ecosystem keeps meaning npm where it does today.** Why: saved bundles of the first Audit versions carry
  it, and their bytes must not change. The table states it in one place, `ProjectEcosystem`. npm's answer stays in rows 1, 3 to
  5, 7, 10 to 12 and 14 to 16. The empty name is refused where it did not mean npm before: the comparison (row 2),
  `foreignRelease` (row 6), `coversLock` (row 8), `Inventory` (row 9), and the package URL type (row 13).
- **Refusal uses states that exist.** Why: a new status would change schemas and reports. Each row of the table above
  names the state.
- **No behavior for `jvm` changes.** Why: this slice has no user-visible effect by design; 37c adds the `maven` row and 37d its discovery.

## 5. Acceptance criteria

1. For a made-up ecosystem name, each of the 16 rows gives the "After" state of the table.
   `TestUnknownEcosystemIsRefused`, one table-driven case per row, in the package of each function.
2. A target with only a `pom.xml`, and one with only a `go.mod`, give the same run record, findings file and
   reports as before this slice. `TestUnsupportedProjectsUnchanged` in `audit/cli`, with the expected status and
   reason written out.
3. A project with tool `osv-scanner` and an ecosystem that is neither `yarn` nor `python` is refused by ingest and by
   normalization, not read as Python. `TestOSVScannerProjectIsNotPython` in `audit/cli`.
4. Every helper of `ecosystems.go` returns for the six existing names what it returned before.
   `TestEcosystemTableKeepsValues`, with the expected values written out, not computed from the table.
5. `git diff --stat <base> -- audit/testdata agent docs/samples` is empty, and
   `go test ./audit/... ./agent/... -count=1` passes without `-update`.
6. No function outside `internal/model/ecosystems.go` holds a `switch` or a list of ecosystem names that the table
   could answer. Checked by review against the list of section 3. The recommendation policy, the comparison rules
   and any other place that must keep its own list say why in one comment line.
7. The range readers give, for a Python and a PHP advisory with a range, the coverage and the statement that they
   gave before, and `NodeFix` gives the fix of every existing fixture. `TestRangeReadersKeepResults` in
   `internal/enrich` and `internal/report`, with literal expected values taken from a run of the tests before the
   change; the existing tests of `NodeFix`, changed only in the call.

## 6. Test strategy

- One table-driven test per package, with the made-up name `zz-unknown`, asserting the refusal and that `npm` still
  gets its value. The empty name is tested for the answer that section 4 gives it. A row is one function, so a new default later adds a row.
- `TestEcosystemTableKeepsValues` pins the existing rows by literal values.
- The existing golden, replay and saved-bundle tests are the proof that nothing changed. They are not edited.
- Not tested separately: each caller of a helper. The helper's test and the unchanged goldens cover them.

## 7. Execution sequence

**First failing test:** `TestUnknownEcosystemIsRefused` in `audit/cli` for `versionPolicy`: `zz-unknown` must not get
npm's policy.

1. The table and `TestEcosystemTableKeepsValues`. Helpers read the table. Run the whole Audit suite.
2. The 16 defaults, one commit for each group of rows 1 to 6, 7 to 9, 10 to 16. Suite after each.
3. Routing by ecosystem before tool, with `TestOSVScannerProjectIsNotPython`.
4. The remaining closed lists.

## 8. Halt conditions

- A golden file, a saved bundle or a sample of an existing ecosystem would change. Stop: the default is reachable
  today, and the owner decides whether the old answer was a defect.
- A default cannot refuse without a new status, a new schema field or a new reason value. Stop and name the place.
- The slice passes the cap of counted files.

## 9. Definition of done

- [ ] Criteria 1 to 7 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request lists each of the 16 rows with its test.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

The rows and decisions above already say what the code does. This list says what changed from the first text, and why.

**Implementation**

- The `go` row got the version scheme (section 3). With an empty cell, existing tests of captured Go records would fail.
- `ManifestPath` takes the ecosystem (row 12). One change in the function covers every caller.
- `freshness.CandidateEcosystem` is new (row 5). A later reader of a registry adds its ecosystem there and asks it first.
- `safeProject` matches the lockfile name to the ecosystem and its tools. A tool of another ecosystem is refused.
- `run.CheckPythonTool` is new (routing), so that a check of these tools always names its ecosystem.
- The empty ecosystem keeps npm's answer or is refused as section 4 lists. The first test strategy asked for a refusal
  in every row, which the invariant on existing results does not allow.
- The slice has 71 counted files, not 42: the callers of a scheme and the tests of each package were not in the estimate.

**Review pass 1**

- Row 13: `publisherOpen` left out a package of an unknown registry, so the sentence about an incomplete check could end
  without a reason. It now counts every such package and does not merge two unknown ecosystems.
- `TestUnsupportedProjectsUnchanged` also compares the three reports with text from the build before this slice.
- An advisory block takes its version scheme from the first project that has the advisory. That is harmless while every
  scheme is the same. [37d](37d-maven-findings.md) compares the fixes per ecosystem.
- `targetStatement` in `internal/report/patch.go` says nothing about a target of an ecosystem without a scheme, so the
  line reads like a plain confirmation. It is left as it is: no project reaches it before phase 2.
