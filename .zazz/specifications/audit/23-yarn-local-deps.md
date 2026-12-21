# Dependency Audit 23: Yarn local, git and URL dependencies — Deliverable Specification

**Worktree / branch:** `audit-reports-refined`; one branch, `audit-yarn-local-deps`, stacked on
`audit-yarn-commands-agent` (draft PR #433)
**Feature:** Dependency Audit (`audit/`) and the shared `yarn.lock` reader (`internal/yarnlock`)
**Milestone:** [Dependency Audit series](README.md), specification 23; issue #400
**Deliverable:** A Yarn project's `file:`, `portal:` and `link:` packages read from `yarn.lock` and
walked for scope and paths; its git and URL packages listed in the SBOM and named as not audited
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
and has no `..` segment, no backslash, colon or control character, does not start with `~`, and
is not `.` itself. In Berry its declarer, from the `locator=` parameter of the resolution, must be
a workspace member or another followed local package; the package's directory is the declarer's
directory joined with the path. In v1 the lockfile does not record the declarer, so the location
uses the path as written, cleaned. Any other local entry is an unread entry (D-8).
**Why.** The rule is lexical, so it holds on replay with no checkout. A path with no `..` from a
directory of the project stays in the project, whoever declares it.
**Rejected alternative.** Admitting a `..` that stays inside the project: in v1 the declarer's
directory is not in the lockfile, so the check could not be made.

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

### D-7 — Git and URL packages: listed, not audited

**Decision.** The reader classes an entry as `git` when its reference uses a git protocol
(`git:`, `git+…`, `ssh:`, `git@`), a hosted shorthand (`github:`, `gitlab:`, `bitbucket:`), an
`http(s)` URL whose path ends in `.git`, or a `#commit=` fragment; and as `url` when it is any
other `http(s)` URL that is not a registry tarball. Such an entry:

- has no node in the copy graph, and each edge to it keeps `unsupported_resolution`; the
  dependencies it records are not walked;
- takes its scope from its declarers through the same walk (production when none reaches it);
- adds the limit `N locked packages come from git or a URL; they are in the SBOM but not audited as registry releases`;
- is one SBOM component: its name and version, no package URL, and the properties
  `zazzles:origin` (`git` or `url`) and, for a git entry with a known commit, `zazzles:commit`.

A vulnerable `GIT` row OSV-Scanner matches by commit is still recorded as 06 D-6 says.
**Why.** #400 asks to list them without fetching; a package URL of type `npm` would claim a
registry release, and the URL can hold a credential, so neither is written. Walking their
dependencies is not asked for, and the gap keeps the assessment `partial` for a source nothing
audited.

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
| AC1 | Both readers class each fixture entry as `local` (with protocol and path), `git` (with commit when known), `url`, `registry`, `workspace`, `patch` or `other` as D-3, D-4, D-7 and D-8 say; a nested Berry `file:` is located under its parent's directory | `TestLocalKinds` in `internal/yarnlock` |
| AC2 | A path that is absolute, has a `..` segment, a backslash, a colon, a control character, a leading `~`, is `.` or names a tarball is not followed; a Berry declarer that is a registry entry or unknown is not followed | `TestLocalPathSafety` in `internal/yarnlock` |
| AC3 | The copy graph of each fixture has a node per followed local package at `<name>@<protocol>:<path>`, not public, with resolved edges from its declarer and to its recorded dependencies, none from a `link:`; git, URL and unread entries have no node and their edges are `unsupported_resolution` | `TestYarnLocalGraph` in `audit/internal/parse/yarn` |
| AC4 | A registry package reached only through a local package has the declarer's scope and a path through it; one reached only through a local development root is `dev`; one reached only through a git package stays unreached | `TestYarnLocalScope` |
| AC5 | The limits: the git and URL count, the unread count of D-8 only, and the unreached count without the packages local packages reach; `berry-protocols` gives 1, 1 and none | `TestYarnLocalScope`, `TestYarnProtocols` |
| AC6 | The SBOM lists each registry copy once with its package URL, each git and URL package once with no package URL, its origin, its commit when known and its scope, and no local package; nothing in it holds a URL or the fixture's hosts | `TestSBOMYarnSources` in `audit/internal/sbom` |
| AC7 | The reader, the Yarn parser and the SBOM writer import no network or process package | `TestYarnSourcesNoNetwork` in `audit/cli` |
| AC8 | An audit run of `v1-local` and `berry-local` is `partial` with `unsupported_resolution`, keeps the limits of AC5, and a record reached through a local package is affected with a member; replay gives the same findings | `TestYarnLocalRun` in `audit/cli` |
| AC9 | A member's root edge to a local package has an empty range, which the digest's existing rule makes opaque (`opaque_declaration`) | `TestYarnLocalGraph`; the `opaque` row in `TestYarnLocalRun` |
| AC10 | No npm, pnpm, Python or PHP golden and no published sample changes; the existing Yarn tests pass with only `berry-protocols/expected.json` changed | The full suite; `git diff --stat` |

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

No contract change after drafting.
