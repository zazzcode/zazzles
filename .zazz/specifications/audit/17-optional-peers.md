# Audit 17 — Uninstalled optional npm peers are not graph gaps

**Drafted:** 2026-12-10, from a read-only diagnosis of zazz-board's skipped-edge limits.
**Branch:** `audit-17-optional-peers`, on `audit-16-member-lockfiles`. **Size:** small.
**Evaluator change:** none.

## 0. Capability

npm does not install a peer dependency that the declaring package marks optional in
`peerDependenciesMeta` unless something else requires it. Audit treats that absent peer as
excluded, not as a missing edge. The npm copy graph no longer reports it as a gap, so a
comparison of a complete lock is not marked `graph_partial`. The skipped-edge limit counts
each missing edge once and leaves optional peers out.

## 1. Required reading

- [Projects and workspaces](../../../docs/audit/rules.md#projects-and-workspaces) and the
  comparison rules in [query](../../../docs/audit/query.md).
- Code to trace: `appendCopyEdges` in `audit/internal/parse/npm/copy_graph.go`; `findPaths` in
  `audit/internal/parse/npm/lockfile.go`; `reachFrom` in `audit/internal/facts/graph.go`;
  `ExcludedBy` in `audit/internal/parse/python/lock_edges.go` (the precedent).

**Cause.**

- **Copy graph.** `appendCopyEdges` emits every declared peer. An absent peer gets the reason
  `unresolved_dependency`, and `reachFrom` records it as a gap. `audit compare` then marks the
  graph partial: a removal cannot clear (`after_graph_incomplete`), and an unmatched new install
  is `baseline_incomplete` instead of `new`.
- **Skipped-edge limit.** `findPaths` counts a missing edge on every walk that reaches it,
  because its seen-set restarts for each root dependency, and it counts absent optional peers.

**Evidence.** On the zazz-board baseline the limits read 27 and 96 skipped edges for the root
and 4 and 56 for `client`. They are 48 and 28 distinct edges, every one an optional peer such
as drizzle-orm's database drivers, vite's style processors and vitest's browser runners. The
comparison of the baseline with the remediated state reports `graph_partial` with
`unresolved_dependency` gaps on both sides.

## 2. Invariants

- An absent peer is excluded only when the declaring entry's `peerDependenciesMeta` marks it
  `optional: true`. A required peer that is absent, or any other unresolved dependency, stays a
  gap with `unresolved_dependency`.
- An installed optional peer is an ordinary edge that reaches its node, as before.
- The excluded edge stays in the graph with reason `optional_peer_absent` and
  `excluded_by: npm-optional-peer`, like Python's marker-excluded edges.
- The skipped-edge limit counts distinct `(from, name)` edges and is absent when none remain.
- Every graph consumer treats the excluded edge as an absent peer. A release explanation
  (`audit query release`) keeps an uninstalled optional peer from holding a parent upgrade.
- The excluded edge is listed in `edge_gaps` with `excluded_by: npm-optional-peer`, as excluded
  evidence rather than an unresolved edge.
- pnpm, Python and Composer graphs are unchanged.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/parse/npm/{lockfile,copy_graph}.go` and their tests | Modified | Read `peerDependenciesMeta`, exclude absent optional peers, count distinct missing edges |
| `audit/internal/facts/candidate_routes.go` and its tests | Modified | A release explanation treats an excluded or unresolved peer edge as an absent peer |
| `docs/audit/{rules,findings-schema}.md` | Modified | State the rule; the excluded edge appears in `edge_gaps` with `excluded_by` |
| This spec and the series index | New, modified | Contract and acceptance record |

Out of scope: pnpm, whose graph builds edges only from snapshot dependencies, so an
uninstalled peer never gets an edge; and npm optional dependencies, which lockfile v2 and v3
normally record for every platform. An absent one stays a gap, the safe outcome.

## 4. Decisions

- **Exclude, do not drop.** Keeping the edge with an exclusion reason preserves the evidence and
  reuses the path every graph consumer already honours.
- **Count distinct edges.** The limit describes the lockfile, not the walk.

## 5. Acceptance criteria

1. (`TestCopyGraphOptionalPeers`) An absent optional peer is an excluded edge and no gap; an
   absent required peer and an absent dependency stay `unresolved_dependency` gaps; an installed
   optional peer reaches its node.
2. (`TestNPMSkippedEdges`) The skipped-edge limit counts each missing edge once, leaves absent
   optional peers out, and disappears when only optional peers are absent.
3. (`TestPeerRouteHandling/excluded optional peer edge clears`) A parent upgrade whose target keeps an uninstalled
   optional peer is `candidate-found`, not `changed_dependency_route`.
4. (Owner-target run) On zazz-board the skipped-edge limits disappear and the baseline-to-
   remediated comparison no longer reports `graph_partial`; other owner pairs keep their results.

## 6. Test strategy

Unit tests on hand-written lockfiles in the npm parser; owner-target validation with live
registry audits, enrichment offline, on the exported states used by Audit 15 and 16.

## 7. Implementation and review change log

2026-12-10 — Drafted from the skipped-edge diagnosis.

2026-12-10 — Implemented. Red first: `TestCopyGraphOptionalPeers` (absent optional peer was an
`unresolved_dependency` gap) and `TestNPMSkippedEdges` (counts 2 and 1, want 1 and 0). Goldens
unchanged. `go vet`, `CGO_ENABLED=0 go build`, `go test -race ./audit/...` pass.

2026-12-10 — Review 1 (specification and correctness): one should-fix and four nits, all
resolved. The candidate-route check exempted an optional peer only when the graph had no edge
for it, so `audit query release` held a parent upgrade on the new excluded edge; it now ignores
excluded and unresolved peer edges (AC 3, mutation-checked). The exclusion tests the resolution
(`target == ""`) instead of the node map. Tests now cover a peer also declared as a dependency,
a nested host and a required peer beside an optional one. The `edge_gaps` output and the pnpm
and optional-dependency scope reasons are stated precisely.

2026-12-10 — Review 2 (standards): three should-fix items and nine nits, all resolved. The
release-explanation test is a case of `TestPeerRouteHandling`; `TestCopyGraphOptionalPeers` and
`TestNPMSkippedEdges` are `t.Run` tables that check each edge exists; the rule moved to "Dependency
paths"; `optionalPeer` is `optionalPeerOnly` with the only copy of its explanation; the missing-edge
key is named and its sentinel explained; the repeated block is one closure; the schema names both
identifiers; AC 2 and AC 4 evidence is complete.

### Acceptance record

| AC | Evidence | Result |
| --- | --- | --- |
| 1 | `TestCopyGraphOptionalPeers`: absent optional peer excluded with no gap; absent required peer and absent dependency stay gaps; installed optional peer reaches its node | Pass |
| 2 | `TestNPMSkippedEdges`: one missing edge reached from two roots counts once; a required absent peer beside an optional one counts one; only optional peers absent counts zero | Pass |
| 3 | `TestPeerRouteHandling/excluded optional peer edge clears`; fails with the route predicate change removed | Pass |
| 4 | Owner targets: `audit run --target <state> --out <bundle> --no-input --offline --comparison-context <ctx>` on each exported state (live registry audit, enrichment offline), then `audit compare --before <baseline> --after <state>`; run folders recorded in the ignored run log | Pass |

| Target | Before | After |
| --- | --- | --- |
| zazz-board (3 states) | limits of 27 and 96 skipped edges (root), 4 and 56 (`client`); comparison `graph_partial` | no skipped-edge limits; graph complete, status partial only for the member-lockfile limit |
| vulnerable-node (2 states) | limit of 8 skipped edges; comparison `partial` | no limit; comparison `complete` |
| vuln-nextjs, VCX-nestjs (pnpm) | complete | unchanged |

Clears, remaining copies and totals are unchanged on all four owner pairs; every summary now
reports `complete: true` apart from zazz-board's member-lockfile limit.

### Framework 11 consumer follow-up, 2026-12-11

Qualify patched Composer **2.11.4** for the existing all/production bound capture.
Preserve 2.11.3 capture compatibility and reject unqualified releases before a detector pass.
The red `TestComposerPatchedBoundCapture/2.11.4` reproduced exit 3 on the lower tip. Both
version controls now pass, including rejection of 2.11.5. The positive checks both saved
report bodies and a manifest-bound self-comparison with two remaining affected records.

The real qualification used the official 2.11.4 PHAR (verified SHA-256
`564e8ef1c09f08d3e3244b652e61379ee5153a8ea014debce0490ac9f81ec8de`) and PHP 8.6.0
on macOS arm64. An isolated Composer home selected a file-only metadata repository with
the advisories in `audit/testdata/compare/composer/record/before/all.json`. Packagist was
disabled. The two fixture states had an explicit root version and the same PHP platform.
First capture the actual all and production detector outputs for each lock. Register those
four response digests against the frozen corpus and repeat both captures with
`audit run --offline --no-input --comparison-context`. The repeated pass hashes matched.
`audit compare` bound the two sides, reported complete source and detection coverage,
cleared the production record on `replacement+frozen_source`, retained the dev record,
and reported zero new or inconclusive transitions. The comparison ID was
`x-879f2773a1bbee13272aeaabed3dc97b7640c686373093b1c052e22908290c5f`.
Framework 11's isolated native-update and Symfony qualifications remain separate acceptance cases.

### Historical npm graph limits in saved audits

During explicit re-evaluation, verify enriched historical findings against the detector
outputs and the captured lockfile, including the original per-traversal missing-edge count.
Publish the current distinct required-edge count and retain enrichment-specific limits.
`TestReevaluateLegacyNPMSkippedEdges` covers a genuine historical count, a forged
count with an updated findings digest, and an ordinary replay of the migrated result.
