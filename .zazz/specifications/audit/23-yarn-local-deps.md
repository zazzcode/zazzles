# Dependency Audit 23: Yarn local, git and URL dependencies — Deliverable Specification

**Worktree / branch:** `audit-reports-refined`; one branch, `audit-yarn-local-deps`, stacked on
`audit-yarn-commands-agent` (draft PR #433)
**Feature:** Dependency Audit (`audit/`) and the shared `yarn.lock` reader (`internal/yarnlock`)
**Milestone:** [Dependency Audit series](README.md), specification 23; issue #400
**Deliverable:** A Yarn project's `file:`, `portal:` and `link:` packages read from `yarn.lock` and
walked for scope and paths; its git and URL packages listed in the SBOM, with their own
dependencies not read
**Deliverable Owner:** zazzles owner
**Delivery topology:** one branch, one draft PR
**Integration branch:** `stage`
**Merge policy:** PR review required. Agents commit and push feature branches only
**Drafted:** 2026-12-21, from #400 and [06 D-5](06-yarn.md#d-5--entries-edges-and-gaps) (out of
scope there: reading inside local and git dependencies)
**Run log:** `.zazz/ephemeral/audit-yarn-run-log.md` (local, not committed)
**Execution tracking:** local run log and the PR evidence
**Companion skills for implementation:** `spec-driven`, `doc-check`, `pr-builder`
**Evaluator change:** none. `candidate_evaluation_version` stays 11. npm, pnpm, Python and PHP
results and goldens keep their bytes.

---

## 0. Capability

Today a Yarn lockfile entry resolved by `file:`, `portal:`, `link:`, `exec:`, git or a URL that is
not a registry tarball gets no node. Each edge to it is `unsupported_resolution`, and the
registry packages it brings in are reached from no declared root: they keep production scope with
no path, under the limit `N locked packages are reached from no declared root, …`.

After this deliverable:

- A `file:` or `portal:` package in a directory of the project is a node of the copy graph. Its
  dependencies, as `yarn.lock` records them, are edges, so the registry packages it brings in get
  their scope, paths and directness from the member that declares the local package.
- A `link:` package is a node with no dependencies, because Yarn installs none for it.
- A git or URL package is listed in the SBOM by name, version and origin, with no URL, and the
  project names how many there are in a limit of its own. Nothing is fetched, cloned or built.
- `exec:`, a `file:` tarball, a local path Audit does not follow and a patch without its base stay
  a named gap, and the existing limit counts only them.

---

## 1. Required reading

- [06 Yarn](06-yarn.md): D-4 (the reader), D-5 (entries, edges and gaps), D-6 (the cross-check
  and git rows), D-7 (scope and roots), D-8 (saved declarations; replay reads only them and the
  lockfile), D-12 (saved fields).
- [21 CycloneDX](21-cyclonedx.md) contract item 3: no credentials or paths outside the project in
  the SBOM.
- [22 Yarn commands](22-yarn-commands.md) D-7: `opaque_declaration` for `portal:`, `file:`,
  `link:`, `exec:`, git and URL declarations.
- [General detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
  [spec hygiene](../../standards/spec-hygiene.md), [testing](../../standards/testing.md),
  [code structure](../../standards/code-structure.md).

### Code to trace

| Topic | Where |
| --- | --- |
| Entry kinds and classification | `Entry`, `Read` in `internal/yarnlock/yarnlock.go`; `(*v1Entry).entry` in `v1.go`; `berry` in `berry.go` |
| Bound relative ranges | `unbound`, `boundEntry` in `yarnlock.go`; `Resolve` in `declarations.go` |
| Graph, scope and records | `read`, `scopes`, `paths`, `Libraries`, `otherEntry`, `Inventory` in `audit/internal/parse/yarn/yarn.go` |
| Copy graph | `CopyGraph`, `link.edge`, `copyRange` in `audit/internal/parse/yarn/copies.go` |
| SBOM | `Write`, `library`, `inventory` in `audit/internal/sbom/cyclonedx.go` |
| npm's local directories | `CopyGraph` (`locals`) in `audit/internal/parse/npm/copy_graph.go`; `Inventory` (`node_modules/` locations only) in `npm/inventory.go` |
| Opaque declarations | `subjectFor`, `opaqueAt` in `audit/internal/digest/project.go`; `yarnRemove` in `digest/commands_yarn.go` |

---

## 2. Invariants

1. **No request and no file read for a dependency's source.** The reader and the SBOM writer take
   bytes. Nothing opens a local package's directory, and nothing fetches, clones or builds a git
   or URL source.
2. **Replay is unchanged.** `audit ingest --raw` and refresh read only the saved `yarn.lock` and
   `yarn-declarations.json`. No saved field is added and no schema changes.
3. **No URL is kept.** The reader keeps no URL and no path outside the project; the SBOM carries
   none (06 D-4, 21 item 3).
4. **Other ecosystems keep their bytes.** Every npm, pnpm, Python and PHP golden and every
   published sample stays as it is, `capital` included, whose `yarn.lock` holds no such entry.
5. **Invented names.** New fixtures and tests use invented package names (`zz-`) only.

---

## 3. Scope

| File | New or modified | Why |
| --- | --- | --- |
| `internal/yarnlock/yarnlock.go`, `v1.go`, `berry.go`, new `local.go` | Modified, new | The kinds `local`, `git` and `url`; local paths and their safety (D-2 to D-4) |
| `audit/internal/parse/yarn/yarn.go`, `copies.go`, new `sources.go` | Modified, new | Local nodes, the walk, the limits, the git and URL list (D-5 to D-8) |
| `audit/internal/sbom/cyclonedx.go` | Modified | Git and URL components (D-7) |
| Tests beside each, `audit/cli` (no network imports, one end-to-end run) | Modified, new | §5 |
| `audit/testdata/yarn/v1-local/`, `berry-local/` (new); `berry-protocols/expected.json`, `README.md` | New, modified | Fixtures (D-10) |
| `docs/audit/reference/rules/ecosystems.md`, `docs/audit/guides/sbom.md`, `.zazz/specifications/audit/README.md` | Modified | Pages and the series index |

**Out of scope:** reading a local package's `package.json` or any file in its directory; walking
the dependencies a git or URL package records; reading a `file:` tarball; `exec:`; fix commands
for any of these; Bun; a change of `candidate_evaluation_version`.

---

## 4. Decisions

### D-1 — A specification of its own

**Decision.** This is specification 23, not an amendment of 06.
**Why.** #400 is its own deliverable with its own PR; 06 is delivered, and 22 set the precedent of
one specification per Yarn follow-up.

### D-2 — The lockfile is the only source, and nothing in the directory is opened

**Decision.** A local package's name, version and dependencies come from its `yarn.lock` entry,
which Yarn wrote from that directory's `package.json`. Audit opens no file of the directory.
**Why.** Replay and ingest read only the saved lockfile and declarations (06 D-8); reading the
directory would need a new saved field, and the lockfile already holds what Yarn installed. A
symlink in the path cannot lead Audit outside the project, because no path is opened.
**Rejected alternative.** Reading and saving the local `package.json`: a new saved field, and
the issue's proposal reads it only for what the lockfile already records.

### D-3 — Which local paths are followed

**Decision.** A `file:`, `portal:` or `link:` reference is followed only when its path is relative
and has no backslash, colon or control character, does not start with `~`, and is not `.` itself.
Yarn 1 reads a bare range starting with `./` as `file:`, and so does Audit.

- **Berry.** The declarer, from the `locator=` parameter of the resolution, must be a workspace
  entry of the lockfile or another followed local package. The package's directory is the
  declarer's directory joined lexically with the path, which may climb with `..`; a result that is
  `.`, `..`, starts with `../` or is absolute leaves the project and is not followed. Owner
  decision of 2026-12-21 (review r1).
- **Yarn 1.** The lockfile does not record the declarer, so a path with a `..` segment is not
  followed, and the location is the path as written, cleaned.
  *Amended 2026-12-21, replacing the sentence above:* Yarn 1 writes every `file:` and `link:` key
  path relative to the lockfile's folder, whichever manifest declares it, so the key's path is
  the location and a `..` in it leaves the project. A member's declaration is matched after
  Yarn's own rewrite (see the change log, Yarn 1 path rewrite).

Any other local entry is an unread entry (D-8).
**Why.** The rule is lexical, so it holds on replay with no checkout. In Berry the declarer's
directory is known, so a join that stays in the project is in the project; a member that points
at a sibling folder, `link:../../shared`, is common. In Yarn 1 the key's path is already
relative to the lockfile's folder (amended above), so a key path with no `..` stays inside and one
with a `..` leaves.
**Rejected alternative.** Refusing every `..`, the first draft: it left the common shared-folder
form of Berry unread with no safety gain, since the join is checked.

### D-4 — A `file:` tarball stays a gap

**Decision.** A `file:` path that ends in `.tgz`, `.tar.gz` or `.tar` is an unread entry (D-8).
**Why.** An archive is not source in the project; reading it would mean unpacking it, which #400
does not ask for.

### D-5 — How a local package appears

**Decision.** A followed local package is one copy-graph node located `<name>@<protocol>:<path>`
(for example `zz-lib@file:vendor/zz-lib`), never `name@version`, so it cannot be taken for a
registry copy. Its version is the lockfile's, except that a `link:` package, whose manifest
Yarn does not read, and Berry's placeholder `0.0.0-use.local` have no version. It is not public, is in no record's exact map, gets no candidate, and is not in the
inventory: not in the SBOM, package freshness or the driver list. Two entries with one location
are one node.
**Why.** This is how npm treats a local directory today: a node of the copy graph, not public,
outside `Inventory`, which lists `node_modules/` locations only. A local package is the
application's own source, as a workspace member is, and no ecosystem lists members in the SBOM.
**Rejected alternative.** An SBOM component with a `file:` reference: it would list the
application as its own dependency.

### D-6 — Scope through the existing walk

**Decision.** A `file:` or `portal:` package's lockfile dependencies and optional dependencies are
edges of its node, resolved as any entry's are (by key, or in Berry by the key bound to its own
resolution). A `link:` package has no edge. A local package is not a root: its scope is that of
whoever reaches it, by 06 D-7, and so is everything it reaches. A record reached through it has
paths whose chain names it.
**Why.** Yarn installs a `file:` or `portal:` package's dependencies and not a `link:` one's; the
lockfile records exactly those. The package's own `devDependencies` are not installed and not in
the lockfile.

### D-7 — Git and URL packages: listed, their dependencies not read

**Decision.** The reader classes an entry as `git` when its reference uses a git protocol
(`git:`, `git+…`, `ssh:`, `git@`), a hosted shorthand (`github:`, `gitlab:`, `bitbucket:`), an
`http(s)` URL whose path ends in `.git`, a `#commit=` fragment, a repository page of GitHub,
GitLab or Bitbucket (`https://github.com/<owner>/<repo>`), or the codeload tarball Yarn 1 resolves
a GitHub shorthand to (`https://codeload.github.com/<owner>/<repo>/tar.gz/<commit>`). Its commit
is the 40-hex fragment or the codeload path's last segment. Any other `http(s)` URL that is not a
registry tarball is `url`; it keeps a 40-hex fragment, which Yarn 1 writes as the tarball's SHA-1,
only to match a `GIT` row by it. Such an entry:

- has no node in the copy graph, and each edge to it keeps `unsupported_resolution`; the
  dependencies it records are not walked;
- takes its scope from its declarers through the same walk (production when none reaches it);
- adds the limit `N locked packages come from git or a URL; their own dependencies are not followed`;
- is one SBOM component: its name and version, no package URL, and the properties
  `zazzles:origin` (`git` or `url`) and, for a git entry with a known commit, `zazzles:commit`.
  Its reference includes a digest of the entry's first lockfile key, so two entries of one name
  and version are two components; the key's URL is not written.

OSV-Scanner matches a URL tarball by name and version and a git entry by commit when it can. A
vulnerable row it reports for a git, URL or followed local package is recorded as 06 D-6 says,
with the scope, directness and paths the walk gives the package's node; one no declared root
reaches stays production with unknown paths and the limit 06 D-6 names.
**Why.** #400 asks to list them without fetching; a package URL of type `npm` would claim a
registry release, and the URL can hold a credential, so neither is written. Walking their
dependencies is not asked for, and the gap keeps the assessment `partial`. GitHub Packages and
GitLab registry tarballs are `url` for now: their layouts are not recognized as registry
releases (a known limit, filed as a Feature issue by the lead).

### D-8 — What stays unread, and the limit's new text

**Decision.** `exec:`, a `file:` tarball, a local path D-3 refuses, any other protocol and a patch
whose base entry is absent stay without a node; each edge to one is `unsupported_resolution`; the
limit now reads
`N locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory`.
**Why.** The old text named git, file and link entries, which this deliverable reads or lists.
The reason name `unsupported_resolution` still applies and is kept.

### D-9 — Commands and recommendations

**Decision.** No change. A member's edge to a local package has no range (`CopySelector` drops
`file:`, `portal:` and `link:`), so the digest's subject is opaque and the install and remove
templates give `opaque_declaration`. A git or URL package has no node, so no row is its own.
**Why.** 22 D-7 already names these declarations; a local package is not a registry release a
command could pin.

### D-10 — Fixtures

**Decision.** Two hand-written fixtures, `v1-local` and `berry-local`, with invented names cover a
`file:` directory with a nested `file:` (Berry), `portal:` (Berry), `link:`, a `file:` tarball, a
`..` path, an absolute path (Berry), git, URL and `exec:` (Berry), with a registry package reached
only through each followed local package and a development root that is local. Their `all.json`
is written by hand in the trimmed OSV-Scanner form, one row per registry copy. The real-Yarn
fixture `berry-protocols` keeps its lockfile; its `expected.json` changes as D-5 to D-8 require.
**Why.** Yarn and OSV-Scanner are not run for this deliverable (no network); the existing
fixtures were written by real Yarn and keep their files.

### D-11 — Downstream effects

**Decision.** Only a Yarn project with a local, git or URL entry changes: more copies are reached
(fewer unreached), paths through local packages appear, the two limits change, and the SBOM gains
the git and URL components. The digest, HTML report, remediation facts and the Agent read these
through the existing fields. No Agent fixture and no published sample has such an entry.

---

## 5. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC1 | Both readers class each fixture entry as `local` (with protocol and path), `git` (with commit when known), `url`, `registry`, `workspace`, `patch` or `other` as D-3, D-4, D-7 and D-8 say; a nested Berry `file:` is located under its parent's directory; Yarn 1's GitHub forms are `git` with their commit and a bare `./` range is `file:` | `TestLocalKinds`, `TestV1HostedAndBarePaths` in `internal/yarnlock` |
| AC2 | A path that is absolute, has a backslash, a colon, a control character, a leading `~`, is `.` or names a tarball is not followed; in Yarn 1 neither is a lockfile key path with a `..` segment after Yarn's rewrite (a member's `file:../shared` is followed as `file:packages/shared`); in Berry a `..` is followed when the join with the declarer's directory stays in the project, also through a nested local package, and not when it leaves; a Berry declarer that is a registry entry or no entry of the lockfile is not followed | `TestLocalPathSafety`, `TestBerryLocalDeclarers` in `internal/yarnlock`; `TestYarnTwoParentsGraph`, `TestYarnTwoParents`; `TestYarnV1ParentPath` |
| AC3 | The copy graph of each fixture has a node per followed local package at `<name>@<protocol>:<path>`, not public, with resolved edges from its declarer and to its recorded dependencies, none from a `link:`; git, URL and unread entries have no node and their edges are `unsupported_resolution` | `TestYarnLocalGraph` in `audit/internal/parse/yarn` |
| AC4 | A registry package reached only through a local package has the declarer's scope and a path through it; one reached only through a local development root is `dev`; one reached only through a git package stays unreached | `TestYarnLocalScope` |
| AC5 | The limits: the git and URL count, the unread count of D-8 only, and the unreached count without the packages local packages reach; `berry-protocols` gives 1, 1 and none | `TestYarnLocalScope`, `TestYarnProtocols` |
| AC6 | The SBOM lists each registry copy once with its package URL, each git and URL package once with no package URL, its origin, a git package's commit when known and its scope, and no local package; two git entries of one name and version are two components; a project with only git or URL packages is `captured`; nothing in it holds a URL or the fixture's hosts | `TestSBOMYarnSources`, `TestSBOMYarnSourcesOnly` in `audit/internal/sbom` |
| AC7 | The reader, the Yarn parser and the SBOM writer import no network or process package; the reader and the parser import no file package (`os`, `io/fs`, `path/filepath`) | `TestYarnSourcesNoNetwork` in `audit/cli` |
| AC8 | An audit run of `v1-local` and `berry-local` is `partial` with `unsupported_resolution`, keeps the limits of AC5, and a record reached through a local package is affected with a member; replay gives the same findings; a vulnerable `GIT` row for a Yarn 1 GitHub https entry matches it by commit and is placed by the walk | `TestYarnLocalRun`, `TestYarnGitHubCommitRun` in `audit/cli`; `TestYarnOtherVulnerable` |
| AC9 | A member's root edge to a local package has an empty range, which the digest's existing rule makes opaque (`opaque_declaration`) | `TestYarnLocalGraph`; the `opaque` row in `TestYarnLocalRun` |
| AC10 | No npm, pnpm, Python or PHP golden and no published sample changes; the existing Yarn tests pass with only `berry-protocols/expected.json` changed, and, after review r1, the `berry-two-parents` expectations (one `shared@link:shared` node, assessment `computed`) | The full suite; `git diff --stat` |

---

## 6. Test strategy

Table tests in the reader for kinds and path safety, one per rule row. One graph test and one
scope test per fixture pair, the expected values written in the test. The SBOM test reads the two
new fixtures. One CLI test runs both fixtures through the stub scanner, the way the existing Yarn
copy tests do, and checks replay. The no-network rule is checked on the import graph, as
`TestNoForbiddenImports` does. The other Yarn fixtures are covered by the existing tests, which
must still pass.

---

## 7. Halt conditions

1. A new saved field or schema change turns out to be needed.
2. A non-Yarn golden or a published sample changes.
3. A policy choice with two or three valid answers that #400, 06 and this specification do not
   settle.

---

## 8. Definition of done

Every AC has its test passing; the gates of the brief pass (`gofmt`, `go vet`, both builds, the
Audit, Agent, internal and tools tests, `mdlint`, `prsize` under 50 counted files); the pages
state the new behavior; the run log records the evidence.

---

## 9. Implementation and review change log

### Review r1 (2026-12-21)

1. A Yarn 1 GitHub https entry (`https://github.com/<o>/<r>#<commit>`) is `git` with its commit,
   so a vulnerable `GIT` row matches; a URL tarball keeps its 40-hex fragment for matching only,
   and `zazzles:commit` is written for git only (D-7; `TestV1HostedAndBarePaths`,
   `TestYarnGitHubCommitRun`, `TestSBOMYarnSourcesOnly`).
2. Yarn 1's codeload tarball for a GitHub shorthand (`owner/repo`, `github:owner/repo`) is `git`
   with the commit from its last segment (D-7; `TestV1HostedAndBarePaths`).
3. Owner decision: in Berry a `..` that stays in the project is followed; Yarn 1 stays strict
   (D-3, AC2; `TestLocalPathSafety`, `TestBerryLocalDeclarers`). `berry-two-parents` now has one `shared@link:shared` node
   and a `computed` assessment (`TestYarnTwoParentsGraph`, `TestYarnTwoParents`).
4. The git and URL limit and the pages say what happens instead of "not audited": the limit is
   `N locked packages come from git or a URL; their own dependencies are not followed` (D-7).
5. A Berry declarer must be a workspace entry or a followed local package of the lockfile; a
   `workspace:` locator with no entry is not followed (D-3; `TestBerryLocalDeclarers`).
6. A git or URL component's reference includes a digest of the entry's first key, so two entries
   of one name and version stay two components (D-7; `TestSBOMYarnSourcesOnly`, `TestYarnSources`).
7. A project with only git or URL packages is `captured` in the SBOM, not `no recognized
   versions` (`TestSBOMYarnSourcesOnly`).
8. GitHub Packages and GitLab registry tarballs are `url`: a known limit in the rules page; the
   lead files the Feature issue.
9. A Yarn 1 bare `./` range is `file:` under D-3's rules (`TestV1HostedAndBarePaths`).
10. A vulnerable row of a git, URL or followed local package takes its node's scope, directness and
    paths when a declared root reaches it (D-7; `TestYarnOtherVulnerable`).
11. `TestYarnSourcesNoNetwork` also refuses `os`, `io/fs` and `path/filepath` among the direct
    imports of the reader and the Yarn parser (AC7).
12. The fixture README's table is one table again.
13. Fixtures match Yarn's output: `uid ""` on the v1 `link:` entry and `::hash=…&locator=` on the
    Berry `file:` tarball.
14. The rules page names every D-3 refusal, the control character and `.` included.

### Amendment (2026-12-21): a followed local package is no project of its own

Found by the Yarn sample capture (#407): a Yarn 1 root's `file:./tools/<dir>` development
dependency was followed by the lockfile (D-3, D-6) but discovery also listed `tools/<dir>` as an
npm project with no lockfile, so the run was incomplete and the SBOM gained an unavailable input.
Discovery now treats a local package whose dependencies the owner's lockfile records as part of
the owner's project, as it treats a workspace member: a followed Yarn `file:` or `portal:` entry
at the path the lockfile records from its own directory (Berry by its joined path; Yarn 1 writes
every manifest's relative path from the lockfile's directory before it forms the key, see the D-3
amendment) and a directory an npm v2 or v3 lockfile links to and records. A `link:` package, a
directory the lockfile does not record, one that keeps its own lockfile and the local packages
of an owner that is not audited stay projects of their own. A joined local directory that is
itself a workspace root does not claim its own members: they stay separate projects, which
keeps them audited (recall first). The scan root is visited before the other directories, so it
claims a member or local package whose name sorts before `.`. A lockfile from a Yarn release
before 1.0, which may record a member's path as declared, is read the same way.
No saved field changes (`TestDetectLocalPackages`, `TestDetectRootClaimsFirst` in
`audit/internal/run`; `docs/audit/reference/rules/discovery.md`).
The Remediation Agent's inventory claims the same directories since the amendment below.

### Amendment (2026-12-22): the Agent's inventory shares the local package rule

**Bug.** The Remediation Agent's `inventory` refused a real capture that Audit had completed: the
Yarn 1 sample `vuln-yarn-classic` declares `file:./tools/<dir>`, Audit claimed `tools/<dir>` for
the root project (amendment above), and the Agent listed it as a project with no lockfile and
stopped with `project "tools/<dir>" requires one supported lockfile; found []`. The two tools
disagreed on a repository's projects, so the run could not be bound.

**Shared rule and its boundary.** The rule moves from Audit's `run` and `parse/npm` packages into
`internal/nodelocal`. `Directories(manager, lock)` lists the directories, relative to the
lockfile's directory, of a Yarn lockfile's followed `file:` and `portal:` entries and an npm v2 or
v3 lockfile's link targets with a package entry of their own; pnpm, another manager and an
undecodable lockfile list none. The package also owns the npm lockfile location rules, `Inside`
and `Installation`, which Audit's npm parser calls for its linked and copied locations, so one
definition decides both. `nodelocal` imports only the standard library and `internal/yarnlock`,
never either tool; Audit's `TestNoForbiddenImports` allows it. The npm reader decodes only the
version, packages, `link` and `resolved` fields, so a v2 or v3 lockfile with a wrong-typed field
elsewhere still lists its link targets where the npm parser refuses the file (`TestNPM`).

**The Agent's claim.** `nodeProjects` in `agent/internal/intake/inventory.go` claims a listed
directory for the owner when it is no workspace member of any project, holds committed inputs,
and keeps no Node lockfile of its own, as Audit's `collect` does. A claimed directory is skipped;
it adds no member and no binding input. A workspace member that is also a link target stays a
member.

**Root first.** The Agent visits `.` before the other directories, as Audit does, so the root
claims a member or local package whose name sorts before `.` bytewise, such as `-m` or
`(group)`. Projects are sorted by directory afterwards, so their order is unchanged.

**Visit order (review of 2026-12-22).** Both tools claim in one sorted pass, so a review asked
whether a local package that sorts before its owner, such as `a/` for an owner `b/` declaring
`file:../a`, is visited while the owner's claim is still empty. No manager's lockfile can produce
one. `Directories` lists only paths inside the lockfile's directory: a Yarn 1 key is relative to
the lockfile and one with a `..` segment is not followed; Berry joins the path to its declarer's
directory and drops a join that leaves the lockfile's directory; an npm link target must pass
`Inside`. `Directories` checks `Inside` on Yarn's paths too, so the guarantee is stated where the
claim depends on it. A listed directory is therefore a descendant of its owner, and a non-root
owner sorts before its descendants. Only the root needs moving to the front, for a descendant
such as `-zz-sib` that sorts before `.`. A second pass would change no result, so none is added.
For an owner `b/` declaring `file:../a`, both tools leave `a/` a project of its own: Audit lists
it without a lockfile and the Agent refuses it, as for any directory the lockfile does not
follow.

**Acceptance.** No saved field and no request byte changes.

- `TestNPM` and `TestYarn` (`internal/nodelocal`): v2, v3, a link to another link, a link out of
  the project or into `node_modules`, v1, wrong-typed fields; Berry `file:`, `portal:` and
  `link:`, Yarn 1 and a climbing path.
- `TestLocations` (`internal/nodelocal`): the location rules Audit's npm parser shares.
- `TestInventoryLocalPackages` (`agent/internal/intake`): Yarn 1 at the root and in a nested
  owner, Berry `file:` and `portal:`, npm v2 and v3 link targets and a member that is also a link
  target are claimed; a local package with its own lockfile stays a project; Berry `link:`, pnpm
  `file:`, an unrecorded directory, npm v1 and a local package holding only `npm-shrinkwrap.json`
  are refused.
- `TestInventoryRootClaimsFirst` (`agent/internal/intake`).
- `TestInventoryLocalPackageOrder` (`agent/internal/intake`) and `TestDetectLocalPackageOrder`
  (`audit/internal/run`): an owner `b/` declaring `file:../a` in Yarn 1, Berry and npm leaves `a/`
  its own project in both tools; a Berry member's sibling `-zz-sib` is claimed from a nested owner
  `app/` and from the root. Without the root-first visit or the claim these cases fail.
- `TestYarn` (`internal/nodelocal`) adds a Berry path that climbs out of the lockfile's
  directory, which is not listed, and a member's sibling, which is.
- `TestLocalPackageInputs` (`agent/internal/intake`): for an npm v3 link target and a Berry
  `portal:`, `committedInputs` pins the owner's roles only, `verifySelectors` reconciles the
  root's local selector, and `Bind` accepts the capture.
- `TestDetectLocalPackages` (`audit/internal/run`) gains the `npm-shrinkwrap.json` case on
  Audit's side.
- The real Yarn 1 capture of `vuln-yarn-classic` inventories with exit 0.

**Known limits.**

1. The Agent counts `npm-shrinkwrap.json` as a Node lockfile and Audit's discovery does not, so a
   local package that holds only that file is claimed by Audit and refused by the Agent. The
   Agent fails closed. Aligning them changes how both tools treat a shrinkwrap everywhere, which
   needs its own decision.
2. A claimed local package's own `package.json` is neither a pinned binding input nor
   reconciled by `verifySelectors`; only the owner's manifests and lockfile are. Audit's capture
   does not record it either.

The Agent's guide ([how it works](../../../docs/agent/how-it-works.md#coverage-limits)) states
both limits; the Agent intake specification
([03](../agent/framework-rebuild/03-audit-intake.md)) points here.

### Yarn 1 path rewrite (2026-12-21)

1. Yarn 1 rewrites each `file:` and `link:` range of every manifest it reads before it forms the
   key (`src/util/normalize-manifest/resolve-relative.js`): the path is joined to the manifest's
   directory and made relative to the lockfile's folder, `.` for the folder itself, with a
   leading `./` only when the range had one and the result does not climb. A bare `./` range is
   not rewritten; an absolute path becomes a path relative to where the project lies, which the
   lockfile alone does not tell, so it stays a gap. Yarn 1.22.22, run offline on invented manifests,
   wrote `file:./packages/a/libs/x` for `file:./libs/x` in `packages/a`, `file:packages/shared`
   for `file:../shared`, `link:shared-link` for `link:../../shared-link` and `file:./tools/x` for
   `file:./tools/x/` at the root.
2. A member's declaration, saved as the digest of its text, is matched to the key it forms from
   the member's directory: the digest is compared with the shortest relative spellings of each
   key's path, with or without `./` and a trailing slash. A key another manifest formed from the
   same text is not matched. A path spelled another way, such as `./a/../b`, stays a gap
   (`TestV1PathKey`, `TestV1ResolveFromDeclarer`).
3. Yarn 1 records a local package's own `file:` and `link:` dependencies relative to its cache
   copy, not to the project (Yarn 1.22.22 wrote
   `file:../cache/v6/npm-zz-tools-…/node_modules/zz-tools/nested` for `file:./nested` in
   `tools/x`, keyed `file:./tools/x/nested`). Such a dependency that names no key resolves to the
   one entry of that name whose keys all name a local path; with several it stays a gap (D-6;
   `TestV1ResolveFromDeclarer`).
4. The registry packages a member's local package brings in take the member, its scope and a
   path through the local package, `dev` when the member declares it in `devDependencies`
   (`TestYarnV1MemberLocals`). Saved declarations keep the digest of the manifest's text; no
   saved field changes.
5. Review r1: the rewrite starts from the member's own directory, also for a member whose package
   name was not kept and so has no locator; an entry's ranges start from the lockfile's folder. A
   backslash in the path is read as a slash. A member's `file:` tarball is keyed as any path and
   stays an unread entry. A `file:` or `link:` range that names no key is not resolved to the
   workspace member of its name, since Yarn 1 tries the exotic resolvers first
   (`package-request.js`); a saved digest does not show its protocol, so this holds for ranges
   read as written, as the Agent's selector check reads them (`TestV1PathRangeNotMember`,
   `TestYarnDriftV1Local`, `TestYarnV1LocalSelectors`).
6. #436 (2026-12-22): a member's `file:../shared` needs no declarer lookup in the lockfile
   reader, because the rewrite above already keys it from the lockfile's folder. Two members that
   declare it reach one local package, its own `file:../util` is followed through the cache path,
   and its registry packages take both members; a key path that climbs out stays a gap, as does
   a cache path when two local entries share the name. Fixture `v1-parent-path`, from Yarn 1.22.22
   offline (`TestYarnV1ParentPath`; `TestYarnV1ParentPathRun` replays byte for byte).
