# Audit 16 — Audit the owner when a workspace member keeps its own lockfile

**Drafted:** 2026-12-10, from the Audit 15 owner-target validation.
**Branch:** `audit-16-member-lockfiles`, on `audit-15-bundle-comparison`. **Size:** small.
**Evaluator change:** none.

## 0. Capability

A workspace root whose claimed member keeps its own Node lockfile is audited from the root
lockfile, as the package manager resolves the workspace, instead of failing as a whole. The
member's own lockfile is reported as not audited, by its path, and the run stays incomplete. A
root without a lockfile of its own still fails, because the member lockfile is then the only
resolution. An npm audit entry that only propagates another package's advisory is accepted even
when npm reports an empty `range` for it.

Together these turn a project that Audit reported as failed, with no libraries at all, into an
audited project with one explicit, bounded limit. Fewer branches fail closed for a reason that
does not affect the root resolution, and the rule is simpler to state.

## 1. Required reading

- [Projects and workspaces](../../../docs/audit/rules.md#projects-and-workspaces) and
  [Audit 01 D-6 and AC5](01-node.md).
- Code to trace: `collect` and `nodeLocks` (formerly `hasNodeLock`) in `audit/internal/run/detect.go`; `readEntry` and
  `readReport` in `audit/internal/parse/npm/npm.go`; discovery limits in `Discovery.Limits`.

**Cause.**

- **Discovery.** `collect` calls `fail` on the owning root when a directory it claims holds any
  Node lockfile. The root's own lockfile is then never audited and the member never becomes a
  project, so every dependency of the workspace disappears from the result.
- **Parser.** `readEntry` rejects an entry whose `range` is empty. npm 12.2.0 writes
  `"range": ""` for entries whose `via` lists only package names, the advisory being carried by
  another entry. One such entry fails the whole project with `invalid npm vulnerability entry`.

**Evidence.** On the zazz-board baseline (`b5ed6ff2`), the root claims `api` as an npm workspace
and both directories keep a `package-lock.json`. Audit fails `.`; there is no `api` project and
none of its dependencies are counted. Removing `api/package-lock.json` exposes the parser failure:
four propagation-only entries (`ajv`, `@fastify/ajv-compiler`, `fast-json-stringify`,
`json-schema-resolver`, each `via: ["fast-uri"]`) with an empty `range`. The two lockfiles also
disagree (73 versions differ, 42 packages missing from the root lock), so the member lockfile
must stay visible as unaudited rather than be presumed covered.

## 2. Invariants

- The root project is audited only from its own lockfile, with the package manager's own
  workspace resolution. Audit never merges, prefers or silently ignores the member lockfile.
- The member lockfile is one line in the run's discovery limits, prefixed with the owner and
  naming the member-relative path. The run is incomplete and exits 3
  under the existing incomplete-coverage rule.
- Ambiguous membership (more than one owner), competing lockfiles in one directory and
  unsupported workspace patterns still fail as today.
- An empty `range` is accepted only when every `via` entry is a package name. An advisory
  object with an empty or missing range still fails the entry.
- No new flag, schema field or evaluator change. Existing goldens keep their bytes.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/run/detect.go` and its tests | Modified | Replace the owner failure with a limit for the member lockfile |
| `audit/internal/parse/npm/npm.go` and its tests | Modified | Accept an empty range on propagation-only entries |
| `docs/audit/rules.md`, `docs/audit/findings-schema.md` | Modified | State the new rule and what `discovery_incomplete` now covers |
| `.zazz/specifications/audit/01-node.md` (D-6 change note), the series index | Modified | Record the change |
| This spec | New | Contract and acceptance record |

Out of scope: auditing a member lockfile as its own project (needs an isolated stage), and
applying the ecosystem filter inside discovery (a filtered run still exits 3 on a member-lockfile
limit).

## 4. Decisions

- **Owner first, member limited.** Auditing the member lockfile as its own project needs an
  isolated stage, because npm and pnpm resolve a claimed member through the root. That is a
  separate, larger change; until then the limit tells a reader exactly what was not audited.
- **No digest in the limit.** The limit names the file; a digest would add text no reader or
  comparison uses, since the file is not audited on either side.
- **Propagation-only range.** The range of a propagation-only entry is not used: advisories and
  their ranges come from the entries that carry advisory objects.

## 5. Acceptance criteria

1. (`TestDetectMemberLockfile`) npm and pnpm workspaces whose claimed member keeps a lockfile audit
   the owner; the owner lists the member as a workspace member; a limit names `<member>/<lockfile>`;
   the run is incomplete.
2. (`TestDetectMemberLockfile`, `TestDetectProjects`) An unclaimed nested project with its own
   lockfile and competing lockfiles in one directory behave as before, and a workspace root without
   a lockfile still fails when a claimed member keeps one.
3. (`TestNPMPropagationOnlyEntry`) A propagation-only npm entry with an empty range parses; an
   advisory object with an empty range still fails.
4. (Owner-target run) The zazz-board baseline audits `.` with members `.` and `api` and `api`
   dependencies such as `fast-uri`, and reports `api/package-lock.json` as not audited. (`ajv` and
   the other propagation-only entries add no record of their own: their copies are affected only
   through `fast-uri`.)

## 6. Test strategy

Unit tests for `Detect` (including the exact limit text) and `readEntry`. Owner-target validation with live registry audits,
enrichment offline, on exported states.

## 7. Implementation and review change log

2026-12-10 — Drafted from the Audit 15 owner-target validation and a read-only diagnosis.

2026-12-10 — Implemented on `audit-16-member-lockfiles`, stacked on Audit 15. Red first:
`TestDetectMemberLockfile` (owners failed) and `TestNPMPropagationOnlyEntry` (entry rejected).
`go vet`, `CGO_ENABLED=0 go build`, `go test -race ./audit/...` pass.

### Acceptance record

| AC | Evidence | Result |
| --- | --- | --- |
| 1 | `TestDetectMemberLockfile`: npm and pnpm owners audited, members kept, exactly one limit per member lockfile with its text, run incomplete | Pass |
| 2 | Same test: unclaimed nested lock is its own project; competing lockfiles fail; a root without a lockfile fails (red with the check disabled); `TestDetectProjects` unchanged | Pass |
| 3 | `TestNPMPropagationOnlyEntry`: propagation-only parses with no advisories; an empty entry range with own or mixed advisories, an advisory with an empty range, an empty parent name and no via all fail | Pass |
| 4 | zazz-board baseline (live npm audit, enrichment offline): `.` audited with members `.`, `api`; 25 records including `fast-uri`; root output carries four empty-range entries; limit names `api/package-lock.json` | Pass |

Owner-target effect, measured with the same exported states as Audit 15:

| Target | Affected copies before → after, old | New | Effect |
| --- | --- | --- | --- |
| zazz-board baseline → remediated | 18 → 0 (`.` failed, only `client`) | 45 → 1 | The remediated state still has esbuild 0.18.20 (GHSA-67mh-4wv8-2f99, moderate) in the root workspace; the old run hid it |
| zazz-board baseline → phase 01 | 18 → 18 | 45 → 34 | Root workspace now counted |
| vuln-nextjs | 12 → 0, 7 clears | Same | No member lockfile |
| vulnerable-node | 6 → 1 | Same | No member lockfile |
| VCX-nestjs | 23 copies | Same findings | No member lockfile; a later live run showed one newly published mongodb advisory, from the feed, not the code |

2026-12-10 — Specification review (PR #109): kept the owner failure when the workspace root has no
lockfile, since the member lockfile is then the only resolution; removed the SHA-256 wording left
from the draft; made the limit assertion exact and added the parser rejection cases; aligned the
rules body. A run filtered to another ecosystem still exits 3 on a member-lockfile limit, as it
already does for incomplete workspace discovery; filtering inside discovery is a separate change.

2026-12-10 — Standards review (PR #109): one home for the rule in `docs/audit/rules.md`, the
`discovery_incomplete` description now covers unaudited inputs, the series index names the draft
PR, the D-6 note states the no-lockfile exception, the member branch of `collect` is its own
helper, the test shares a `writeTree` helper and drops a case `TestDetectProjects` already covers,
and the scope table marks new and modified files with an out-of-scope list.

