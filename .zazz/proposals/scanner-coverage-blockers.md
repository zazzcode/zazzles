# Resolving static-analysis coverage blockers (`blocker_unresolvable`)

[Proposal index](proposals.imdex.md) · [Companion proposal: Reducing Review findings](reducing-review-findings.md) ·
[Design principles](../standards/design-principles.md) ·
[When our rules overrule the model](../learnings/detection-generalization/overruled-answers.md)

**Status** Draft · **Decision owner** Michael (owner) · **Origin** Owner review of the 2026-12-31 `vuln-nextjs` (`aeae20a`) E2E evaluation, where 12 records sat in Review as `blocker_unresolvable` without ever reaching the decision model.

## Why decide now?

When Code Scan finds a potentially sensitive operation (`fetch`, `eval`, `db.collection`, `spawn`, file I/O) but hits a hard static-analysis limit before finishing input or control-flow tracing, `scan/internal/judge/resolution.go` (`resolutionGate`) marks the record `blocker_unresolvable`, skips the paid model request, and leaves it in **Review**.

These blockers are **not** solved by Declared Facts tables or report presentation changes: they are gaps in how the scanner scopes entries, deduplicates helper origins, bounds call-graph traversal, and reads common language constructs.

**Desired outcome:** eliminate false/duplicate coverage blockers and expand general static-analysis coverage across supported languages (`langjs`, `langpy`, `langphp`, `langjava`) while keeping offline scan time and memory bounded (recall HEAD `986f079b0` already runs +6.6% to +14.4% slower offline than `676776b3d` on JS/TS).

**Hard constraints:**
- **No loosening of safety gates.** Never send an incomplete, unresolvable record to the model to "guess" a missing input path.
- **No unbounded walks.** Per [design principles](../standards/design-principles.md#4-nothing-fragile), time must not grow exponentially with paths or callers; every traversal keeps an explicit bound and reports when it hits it.
- **General before specific & one rule for every language.**

## Evidence: The 12 `blocker_unresolvable` records in `vuln-nextjs` (`aeae20a`)

All 12 carry `function_origin_unread` in `use.gaps` (`scan/internal/langjs/function_roots.go`) and fall into five general root causes:

| Root cause | Count in `vuln-nextjs` | Concrete examples | Go code path | General fix |
|---|---:|---|---|---|
| **1. Browser-side `fetch()` misclassified as server SSRF** | **6** | `components/ApiConsole.js:9`, `pages/mongo/[scenario].js:12,:13`, `pages/workshop/[scenario].js:15,:16`, `pages/sql/[operation].js:19` | `langjs` SSRF emission + `function_roots.go:242` | Gate server-side `ssrf_candidate` emission on server/HTTP entry contexts; do not emit server SSRF for browser-only UI components. |
| **2. Duplicate `functionRoots` record on an already-covered sink** | **1** | `pages/vulnerable/eval-injection.js:8` *(already `confirmed_vulnerability` under its `browser` entry)* | `langjs/function_roots.go` + `flow.go:244-250` | Deduplicate `functionRoots` fallback records when the exact same sink span & kind is already covered by a discovered entry. |
| **3. `.bind()` / call-adapter shadows on already-analyzed routes** | **2** | `pages/api/workshop/desk/enter.js:17`, `unlock.js:17` (`target.findOne.bind(target)`) | `langjs/function_roots.go:258` | Model `.bind()` receiver/argument forwarding (or suppress duplicate helper shadows when the route's own call is already recorded). |
| **4. Shared-helper caller fanout / depth cap (`work_limit`)** | **2** | `lib/mongo.cjs:53` (64 callers > 32 cap), `lib/mongo.cjs:6` (call depth > 8) | `langjs/function_root_search.go:130`, `function_roots.go:63` | When all route callers are already analyzed forward from their entries, do not emit a standalone `work_limit` helper claim; optionally replace fixed backward caps with bounded forward-summary propagation. |
| **5. Unmodeled general language forms** | **1** *(plus secondary blockers on 3 above)* | `scripts/check-audit.mjs:24` (`command_argv_unresolved`: non-literal `args` array); `for_in_statement` (`unsupported_control_flow`), property writes (`unsupported_write`), destructuring (`unsupported_binding`) | `langjs/command_node.go:293`, `flow.go:244-250` | Support local array-variable bindings for `argv`, common loop/destructuring bindings (`for..in`, object/array destructuring), and distinguish non-web CLI/build scripts from server entries. |

## Options compared

| Approach | Blocker reduction (`vuln-nextjs`) | Cross-language generality | Offline speed & memory risk | Engineering scope |
|---|---|---|---|---|
| **Option A: Keep current behavior** | 0 of 12 removed; browser `fetch()` and duplicate `eval` stay noisy. | N/A | Zero. | Zero. |
| **Option B: Simply raise `work_limit` caps (e.g. 32 -> 256 callers, depth 8 -> 20)** | At most 2 of 12 (`lib/mongo.cjs`), misses browser `fetch()`, duplicates, `.bind()`, and unmodeled forms. | Low — hides symptoms and risks blowup on large repos. | **High** — worsens the +6.6%–14.4% offline regression. | Small, but fragile. |
| **Option C: Phased general reader & scoping upgrades (Recommended)** | **Phase 1 (scoping + dedup):** removes **7–9 of 12** immediately. **Phase 2 (forward-summary & language forms):** addresses remaining `work_limit`, `.bind()`, `for..in`, destructuring, and local `argv` arrays across all languages. | **High** — entry-kind scoping, fallback deduplication, and bounded forward summaries apply identically to JS/TS, Python, PHP, and Java. | **Low / Positive** — Phase 1 actually *reduces* wasted backward `functionRoots` searches on browser files and duplicates. | Medium (2 clean phases). |

## Design principles check (five questions)

1. **General pattern:** (a) Distinguishing client-side browser code from server-side outbound requests; (b) suppressing redundant unlinked helper fallback records when entries already cover the sink; (c) bounded forward-summary flow and common syntax forms (`for..in`, destructuring, `.bind()`, local `argv` arrays).
2. **Which rule finds it:** (a) Entry-kind gating on SSRF; (b) sink-span/kind deduplication before emitting `functionRoots` fallbacks; (c) general AST-to-flow handlers with explicit work bounds.
3. **Does it hold in every supported language?** Yes for (a) and (b) in the shared pipeline/core contract (`scan/internal/parse` / `scan/internal/analysis`), and yes in principle for (c) implemented per language reader where the syntax differs.
4. **Simplest version, and what would be lost:** Phase 1 alone (browser-vs-server SSRF gating + `functionRoots` deduplication) is small, fast, and removes 7+ of 12 blockers in `vuln-nextjs` while leaving deep helper chains and unmodeled syntax forms for Phase 2.
5. **How does it fail, and does somebody see it?** Over-broad deduplication could hide an unreached caller of a shared helper — mitigated by deduplicating only when the same `(sink span, kind)` already has a complete entry-backed record, and keeping coverage gaps visible in `Coverage & limitations`.

## Recommendation

Adopt **Option C** as a **separate initiative** from [reducing-review-findings.md](reducing-review-findings.md) / `scan-declared-facts`:
1. **Phase 1 (Fast win, net speed improvement):** Gate server `ssrf_candidate` out of browser-only components and deduplicate `functionRoots` fallback records against already-covered entries.
2. **Phase 2 (Core dataflow upgrades, benchmarked offline):** Replace brittle backward `work_limit` fallbacks on high-fanout helpers with bounded forward summaries, and add general support for `.bind()`, `for..in`, destructuring bindings, and local `argv` array variables across language readers — gated by paired offline wall-time and peak-RSS benchmarks.

**Strongest objection:** Expanding dataflow to `for..in`, property writes, and `.bind()` adds complexity to language readers and can slow offline scans on large repos like Juice Shop (`18.7s` today) if not kept strictly bounded.

**What evidence would change this recommendation:** Running a cross-language blocker inventory on all 13 published samples (PHP, Python, JS/TS) could reorder Phase 2 priorities (e.g., if `unsupported_control_flow` or `work_limit` dominates Python/PHP more than `.bind()`).

## Owner decision

**Open (Draft).** Decisions needed from the owner:
1. Approve running a quick offline cross-language `blocker_unresolvable` inventory across all published JS/TS, PHP, and Python samples to rank Phase 2?
2. Approve starting **Phase 1** (browser-vs-server SSRF gating + `functionRoots` deduplication) as the first scoped slice?

## What follows?

- **Relationship to initiatives:** Keep this as its **own separate initiative** (e.g. `scan-coverage-blockers`), distinct from the existing `scan-declared-facts` initiative (which owns the Declared Facts tightening rows in [reducing-review-findings.md](reducing-review-findings.md)).
- **Next step on approval:** Run the offline blocker inventory across all samples, then write a standalone specification for Phase 1.
