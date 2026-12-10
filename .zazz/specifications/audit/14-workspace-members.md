# Audit 14 — Workspaces with several services: read them, attribute copies to members, select a member

**Drafted:** 2026-12-10; revised the same day after an independent review (see Record).
**Branch:** `audit-14-workspace-members`, on `stage`. **Size:** large, in three ordered steps.
**Evaluator change:** none. Candidate selection is unchanged. `findings.json` and
`remediation.json` gain additive fields only; no existing field changes meaning.

## 0. Capability

Audit reads a current pnpm workspace that holds several services behind one lockfile, says for
every affected copy which workspace members reach it, and can report on a chosen member: its
copies, which of them it shares with other members, and the remediation rows that touch them.
One run and one bundle per lockfile stay the unit of audit.

## 1. Required reading

- [Projects and workspaces](../../../docs/audit/rules.md#projects-and-workspaces) and the
  [project fields](../../../docs/audit/findings-schema.md#projects).
- [Audit 12](12-npm-release-age-settings.md) (the config gate and the release-age reader) and
  [13.05](13-agent-ready-output/05-audit-query.md) (query filters).
- [The Dependency Audit design](../../architecture/sca-design.md),
  [testing standards](../../standards/testing.md) and [AGENTS.md](../../../AGENTS.md).
- Code to trace is listed per step in [Files](#4-files).

## 2. Why

Measured on `zazzcode/VCX-nestjs` at `f661719c` (pnpm 12.23.0; one `pnpm-lock.yaml` with eleven
importers: the root, four services and six libraries) with Audit at `efe4e7ea`: the root project
failed before any registry call and the ten member directories were listed as separate npm
projects, excluded. Three causes, each a pattern any current pnpm workspace can show:

1. **A lockfile with two YAML documents.** This pnpm release writes `pnpm-lock.yaml` as two
   documents separated by `---`. The first holds the package manager's own dependencies (its
   root importer has only `configDependencies` and `packageManagerDependencies`); the second is
   the project's lockfile with every importer. `pnpmImporters` reads the first `importers:`
   mapping only, finds the root alone and reports a workspace with no members. Each member
   directory then becomes its own project with no lockfile. Other readers already choose "the
   last document with importers", and the override reader merges every document, so the
   readers disagree.
2. **An ordinary workspace setting.** `workspaceSettings` rejects any top-level key it does not
   list. `autoInstallPeers: false` is not listed.
3. **Version-pinned release-age exclusions.** The gate accepts only bare package names in
   `minimumReleaseAgeExclude`. The reader and the evaluator already accept and apply
   `name@version`; only the gate refuses it.

The independent review looked for a fourth cause in that target's lockfile, workspace file and
manifests and found none.

Beyond reading: nothing says which members reach a copy, and no count, digest table,
remediation row or query can be limited to a service. A team that owns one service cannot see
what is theirs and what they share.

Pointing Audit at a member directory cannot work in a shared-lockfile workspace: the member has
no lockfile, the versions are decided at the root, and an override or lockfile refresh changes
every member. Today that target yields a project with `no_lockfile`, and in a terminal Audit may
offer to generate a lockfile inside the member.

## 3. Scope

In scope, in this order. Each step is one or more commits, leaves the tests passing and can
merge alone.

### Step 1: read the workspace

1. **One document selector.** One function decides which document of `pnpm-lock.yaml` is the
   project's, and every reader uses it: membership (`pnpmImporters`), the copy graph, the
   inventory, the engines reader and the override reader.
   - One document: it is the project's, as today.
   - Two documents where exactly one is a package-manager document: the other is the
     project's. A package-manager document has the single importer `.`, whose only keys are
     `configDependencies` and `packageManagerDependencies`, and `configDependencies` is empty.
   - Any other shape fails the project with a reason that names it and contains
     `lockfile documents`: a non-empty `configDependencies` (configuration dependencies are
     code the package manager loads), two project documents, no project document, more than
     two documents.
   - The lockfile hash stays the SHA-256 of the whole file. The run conditions state that a
     package-manager document was present and that its packages are not audited.
   - When the package manager's own audit reports a package that exists only in the
     package-manager document, it is counted in a run-conditions line ("package manager's own
     packages: N advisories, not attributed to the project") and does not become a copy or
     make the project incomplete.
   - The implementer confirms the format against pnpm's own documentation or source for the
     releases that write it and cites it in the Record.
2. **`autoInstallPeers`.** The gate admits the top-level key with the value `true` or `false`.
   Audit runs no resolving pnpm command for a candidate, so nothing else changes.
3. **Versioned exclusions, one grammar.** A `minimumReleaseAgeExclude` item is valid when,
   after removing all whitespace, it is a package name or name pattern optionally followed by
   `@` and one or more versions joined by `||`. Gate and reader share this one definition. The
   gate fails the project on any other item, and the reader no longer drops an item silently:
   an item it cannot read is a gate failure, never a skipped line.
4. **A member directory as the target.** When `--target` is a directory with a `package.json`,
   no lockfile of its own, and an ancestor inside the same Git repository holds a workspace
   lockfile that lists it, the run stops before any package-manager call with a message naming
   that root (and, once step 3 exists, the `--member` value to use). Audit never offers to
   generate a lockfile there.

The gate's existing reach is unchanged and is stated in the rules page: it reads the workspace
root's files, not a member's own `package.json` settings or `.npmrc`.

### Step 2: attribute copies to members

1. **Members.** Every importer of the project document is a member, the root included as `.`.
   Libraries are members like services: they have table rows and can be selected.
2. **Reach.** A member reaches a copy when a full traversal of the copy graph finds it,
   starting from the member's own root edges (production, optional and development), and
   passing through workspace link nodes into linked libraries, where only the library's
   non-development edges are followed (as the graph already does for a linked importer). Reach
   is computed on the graph in the manner of `reachability`; it is never derived from a copy's
   displayed `paths`, which are capped. A link cycle terminates on the visited set.
3. **Closure.** A member's closure is the member plus every library whose importer node that
   traversal visits.
4. **Scope per member** is `prod` or `dev`: `prod` when any traversal path to the copy starts
   with a production or optional edge of the member, else `dev`. Optional counts as `prod`, as
   in the existing graph.
5. **On each copy** (`remediation.json`): `members`, a list of `{dir, scope}` sorted by `dir`.
6. **On each dependency record** (`dependencies.jsonl`): the member directories reached by the
   copies the record clears and by those it leaves, as two lists, computed from the full copy
   sets, not the capped references.
7. **Exclusive and shared.** For a member M, a copy is `exclusive` when no member outside M's
   closure reaches it, not counting the root `.`; otherwise it is `shared`. The root is left
   out of that test (unless M is the root) because a workspace root commonly links every
   library for tooling, which would make nothing exclusive. The copy's `members` still lists
   the root.
8. **Per-member table** in `digest.md`, `summary.md` and the HTML report, for a project with
   more than one member: one row per member with its affected copies by severity, split `prod`
   and `dev`, and how many are `exclusive`.
9. **`audit query --member <dir>`**:
   - `summary`: counts over the copies the member reaches.
   - `deps`, `dep`, `residual`: records whose cleared or left copies the member reaches.
   - `advisories`: advisories of copies the member reaches.
   - `why`: paths that start in the member's closure.
   - `copy <id>` is unchanged and shows `members`. `schema`, `validate` and `release` refuse
     the flag.
10. **When attribution cannot be computed** for a project, `members` is absent, the run
    conditions say why, the table is omitted and `--member` is refused for it. Known cases: a
    lockfile written with `excludeLinksFromLockfile: true`, and a manager whose graph does not
    name the member of a root edge. npm workspaces are included when a fixture shows their
    graph names the member; otherwise this is their recorded limit.

Project scope (`--scope`, library scope, the Verdict table) is unchanged: it stays the union
over the lockfile.

### Step 3: select a member

1. **`audit run --member <dir>`**, repeatable. `<dir>` is target-relative and must be a member
   of exactly one discovered workspace project; otherwise the run stops before any
   package-manager call and lists the members it found.
2. **A selection is a view of the decision outputs, not of the facts.**
   - Unchanged, whole and identical to an unselected run: the package manager's audit, the
     count check against the tool's metadata, `findings.json` (including `totals` and
     `libraries`), `remediation.json`, `--fail-on` and the exit code, and every other project
     of a monorepo target.
   - Limited to the selection's closure: `dependencies.jsonl` records, `digest.md`,
     `summary.md` and the HTML report for the selected project.
   - The run record and the digest header carry a `selection` block: the members given, the
     closure, the selection's own counts by severity and scope, and the number of affected
     copies of the project outside the selection. The header's existing project totals stay
     whole. The Verdict shows the selection's counts first and the project totals beside them,
     so a selected bundle is never read as whole-repository coverage.
   - Each copy shown is labelled `exclusive` or `shared` for the selection, with the other
     members that reach it.
   - `audit report` and `audit query` on a selected bundle reproduce the selection from the
     run record.
3. **Rows under a selection.** Plan order and row numbers are those of the unselected run.
   - A row is kept when it clears at least one selected copy, when it is an order prerequisite
     of a kept row, or when it belongs to a joint group with a kept row; joint groups stay
     whole.
   - `Clears`, `Open`, `Leaves` and `Alone` are recomputed over the selected copies, in the
     same plan order. A kept prerequisite or group member that clears no selected copy shows 0.
   - Each kept row names the members outside the selection its change also reaches.

### Out of scope

- A separate bundle or report file per member.
- Auditing the package manager's own document.
- The remediation framework's handling of a member-bounded objective (a later framework
  specification); no file under `agent/` changes.
- Python and Composer workspaces; Yarn and Bun.
- Any `pnpm-workspace.yaml` key beyond `autoInstallPeers`. The gate stays fail-closed.

## 4. Files

| Step | Path | Change | Why |
| --- | --- | --- | --- |
| 1 | `audit/internal/parse/pnpm/` (new file for the selector) | new | One document selector |
| 1 | `audit/internal/run/workspace.go` | modified | `pnpmImporters` uses the selector |
| 1 | `audit/internal/parse/pnpm/` readers, `audit/cli/inventory.go`, `audit/cli/lock_engines.go`, `audit/cli/recommendation_node_overrides.go` | modified | Every reader uses the selector |
| 1 | `audit/internal/run/config.go`, `audit/cli/recommendation_release_age.go` | modified | `autoInstallPeers`; one exclusion grammar shared by gate and reader |
| 1 | `audit/internal/run/detect.go`, `audit/cli/run.go` | modified | Member directory as target; no lockfile generation there |
| 1 | `audit/internal/digest/header.go`, `markdown.go`, `audit/internal/report/` | modified | Run-conditions lines |
| 2 | `audit/internal/facts/` (`graph.go`, `copies.go`, new file for member reach) | new and modified | Reach, closure, per-member scope, `members` |
| 2 | `audit/internal/digest/` (`records.go`, `markdown.go`, `types.go`), `audit/internal/report/summary.go`, `report.html` | modified | Record member lists; per-member table |
| 2 | `audit/cli/query.go`, `query_bundle.go`, `query_copies.go` | modified | `--member` filter |
| 3 | `audit/cli/main.go`, `run.go`, `manifest.go`, `digest_output.go` | modified | `--member` on `run`; the `selection` block |
| 3 | `audit/internal/digest/` (`place.go`, `joint.go`, `records.go`, `residual.go`, `markdown.go`) | modified | Rows under a selection |
| all | `audit/schema/*.json` and `docs/audit/schema/` | modified | Additive fields |
| all | `audit/testdata/pnpm/workspace-services/` and goldens | new | The fixture of [Tests](#6-tests) |
| all | `docs/audit/rules.md`, `findings-schema.md`, `query.md`, `README.md`, `how-it-works.md`, `.zazz/architecture/sca-design.md`, this series' `README.md` | modified | Rules, fields, flags and design |

## 5. Acceptance

Offline, from fixtures, unless marked. Each item names the test that carries it; all run under
`go test ./audit/...`.

1. `TestWorkspaceServicesDetect`: the fixture (two-document lockfile, root, two applications,
   one library) is one project with layout `workspace` and `workspaces` `.`, both applications
   and the library; no member is a separate project.
2. `TestWorkspaceServicesGolden`: the fixture's run conditions name the package-manager
   document, and its lockfile hash equals the SHA-256 of the whole file.
3. `TestLockDocuments`: two project documents, no project document, three documents, and a
   package-manager document with a non-empty `configDependencies` each fail the project with a
   reason containing `lockfile documents`. A single-document lockfile selects that document.
   Membership, inventory, engines and overrides all read the project document of the fixture.
4. `TestLockDocuments`: an advisory for a package present only in the package-manager document
   yields the run-conditions line with its count, no copy, and a complete project.
5. `TestWorkspaceSettingsGate`: `autoInstallPeers: false` passes; items `left-pad@1.3.0` and
   `'@scope/pkg@1.0.0 || 1.0.1'` pass; `shamefullyHoist: true` and `left-pad@file:../x` fail
   with the existing unsupported-configuration reason.
6. `TestReleaseAgeExcludeGrammar`: gate and reader accept and reject the same items from one
   table; the versioned item reaches the run record's release-age policy unchanged, and a
   candidate at that version is exempt down to Audit's floor.
7. `TestMemberTarget`: `--target <member dir>` exits non-zero before any package-manager call,
   names the workspace root, and writes no lockfile, with and without a terminal.
8. `TestMemberReach`: a copy reached only from application A has `members` `[A]` (plus `.`
   when the root reaches it); a copy declared by the library and reached by A and B through
   workspace links lists the library, A and B; the library's development dependency is reached
   by the library only; a development link gives the member scope `dev`; a link cycle between
   two libraries terminates; a copy with more routes than the display cap still lists every
   member.
9. `TestMemberTable`: the digest's per-member rows (affected copies by severity and scope, and
   the `exclusive` count) equal a count over `remediation.json`; a copy reached by A and by the
   root only is `exclusive` to A.
10. `TestQueryMember`: `audit query deps --member <A>` returns exactly the records whose
    cleared or left copies A reaches; `summary --member <A>` equals A's table row;
    `validate --member <A>` is refused.
11. `TestMemberAttributionUnavailable`: a lockfile with `excludeLinksFromLockfile: true` has no
    `members`, a run-conditions line saying why, no table, and `--member` refused.
12. `TestMemberSelection`: with `--member <A>`, `findings.json` and `remediation.json` are
    byte-identical to the unselected run's; the exit code under `--fail-on high` is the same;
    the `selection` block's counts equal A's table row of the unselected run and state the
    number of affected copies outside the selection; every copy in the digest is labelled
    `exclusive` or `shared`; `audit query validate` passes; `audit report` on the bundle
    reproduces the same digest.
13. `TestMemberSelectionRows`: kept rows keep their unselected row numbers and order; a joint
    group with one selected member is kept whole; a prerequisite row that clears no selected
    copy is kept and shows 0; `Clears`, `Open` and `Leaves` summed over kept rows equal the
    selection's counts.
14. `TestMemberSelection`: `--member` with a directory that is not a member exits non-zero
    before any package-manager call and prints the member list; in a monorepo fixture the
    other project's outputs are identical to the unselected run's.
15. Every existing golden and schema test passes. Each difference in an existing golden
    (single-member and multi-member, including `audit/testdata/golden/monorepo.*` and
    `vuln-nextjs`) is an added `members` field or table and is listed in the Record.
16. `TestSchemaDocumented`, `TestRulesDocumented`, `TestFlagsDocumented` and
    `TestPublishedSchemasMatchEmbedded` pass with the rules, fields and flags of this
    specification documented.
17. **Live, on the owner's word only:** one keyed run on a fresh clone of `zazzcode/VCX-nestjs`
    at `f661719c` audits the root with its eleven importers, and a second run with
    `--member apps/accounts` reports that service. The Record states the counts beside the
    figures of the owner's readiness check of 2026-12-10, which used pnpm's own audit and a
    lockfile traversal (23 distinct affected snapshots; `apps/accounts` 5, of which 1 shared),
    and explains any difference.

## 6. Tests

One new fixture, `audit/testdata/pnpm/workspace-services/`: a two-document lockfile, the root,
two applications and one library; one affected copy exclusive to an application, one shared
through the library, one in the library's development dependencies, one development link, and
one joint row that spans a selected and an unselected member. Golden bundles for the unselected
and the selected run carry items 1, 2, 8, 9, 12 and 13. Gate, document and grammar cases are
table tests beside the existing ones. No test calls a registry or an advisory source.

## 7. Decisions

1. **One bundle per lockfile; members are a view and a selection.** Owner decision,
   2026-12-10. Because the lockfile decides every member's versions and a fix changes all of
   them. Rejected: an audit per member directory, which has no lockfile to read, lists a shared
   copy once per service and lets each plan fix it separately.
2. **A selection filters the decision outputs and leaves the facts whole.** Because the
   package manager audits the workspace as a whole, the evaluator's projections need the whole
   graph, and `findings.json` totals are documented as repository counts: filtering them would
   change a field's meaning and force a schema version bump. Rejected: a filtered
   `findings.json`.
3. **Shared copies stay in a selection, labelled.** Because the service is affected by them and
   the plan must decide knowingly whether to fix or defer a copy whose change reaches other
   services.
4. **Closure follows the member's own links, development links included.** Because the
   service's tests run against the helpers it links, and one traversal then defines both reach
   and closure.
5. **The root does not count against exclusivity.** Because a root that links libraries for
   tooling would mark every library copy shared. It is still listed on the copy.
6. **The gate stays an allow-list.** Because an unknown setting can change what a command
   resolves or runs. Each key is admitted with a stated reason, and a non-empty
   `configDependencies` fails for the same reason.
7. **The package manager's own document is not audited.** Because it is tool distribution, not
   a project dependency. It is reported as present so the gap is visible.

## 8. Record

**Step 1 source.** pnpm's [lockfile guide](https://github.com/pnpm/pnpm/blob/main/pnpm/docs/lockfile.md)
documents the leading boot document for config dependencies or a recorded pnpm pin and the
trailing project document. Its example shows the empty `configDependencies` map and
`packageManagerDependencies` under the boot document's sole importer, `.`.

**Review, 2026-12-10.** An independent reviewer returned `revise` with eight material findings,
all taken: reach is a graph traversal, not a reading of displayed paths; the root and library
members, closure and exclusivity are defined; one document selector for every reader, with
`configDependencies` required empty and the package manager's own advisories given a place; one
exclusion grammar with its whitespace rule and no silent drop; the query subcommands that take
`--member`; a selection that leaves `findings.json` whole, so no schema meaning changes; rows
under a selection keep order, numbers and joint groups; a files table and a named test per
acceptance item. The member-directory target moved to step 1, which can ship alone.

**Step 2 golden review.** The pnpm workspace and two-controller query goldens add
`members` to copy output and to cleared, remaining or grouped copy records. The
recommendations bundle adds copy members, member closures and cleared-copy member lists.
The `vuln-nextjs` summary and HTML goldens, including the enriched versions, add the
workspace table. The associated findings, including `monorepo.findings.json` and
`mixed.findings.json`, and run manifests change the hashes of companion or derived
artifacts. The monorepo fixture has no multi-member project, so its summary has no new
table. The frozen legacy bundle has no tracked changes. Its replay can verify a saved
companion from before this change and publish member evidence from the saved lockfile.

**Step 3.** A repeatable flag resolves target-relative paths before native execution. The
run manifest stores one selection entry per selected project. The requested members determine
which copies enter the view and their scope. The link closure determines exclusivity. A
residual with a controller whose action did not enter the view is grouped by package in the
selected digest. The pnpm workspace golden covers the CLI selection and the selected facts
and counts. The additional whole and selected plan goldens exercise joint members and a
runtime prerequisite through the digest builder, including retained zero-clear rows and a
remaining copy.

**Live check, 2026-12-10.** The full and accounts runs at VCX-nestjs
`f661719c0a844ed4e36de7d8ba8811e38eadefa7` exited 0. Both audited one pnpm project with 11
importers and a complete copy assessment of 23 affected copies (11 production, 12 development).
The native registry audit reported 79 distinct advisory IDs in the all pass and 27 in the
production pass. Both native reports agreed between runs after sorting findings and paths.
Overall severity also matched the readiness baseline (5 critical, 11 high, 6 moderate and
1 low). The accounts selection showed 5 production copies (4 exclusive, 1 shared)
and 18 copies outside the selection, matching the readiness counts. It retained three rows
clearing three copies and left two open. Both bundles passed `audit query validate`. Re-rendering the accounts bundle reproduced its
digest, summary and HTML byte for byte. The audit
captured registry releases and candidate evidence. Candidate coverage was partial on both runs.
The NVD key was supplied only in the environment, with NVD as the selected enrichment source.
Native pnpm returned no CVE IDs, so NVD was recorded as not applicable and no NVD requests were
made. NVD connectivity and key validity were therefore unverified by this run.

**PR 107 review.** Selected removal rows retain the earlier declarations required to clear a
shared copy. The selected HTML uses the findings record key for aliases, preserves member
scope from already-filtered facts and uses the selected decision tables for candidate actions.
The summary keeps whole-project threshold counts and trims workspace rows when it reaches
the summary cap. Dependency records preserve the original 4,096-byte base budget and allow
up to 64 KiB when carrying complete member lists. Run and query share member path normalization.
Offline checks cover a large workspace, shared removals, joint and runtime prerequisites,
HTML and threshold scope, and a saved versioned exclusion that still obeys the Audit floor.
