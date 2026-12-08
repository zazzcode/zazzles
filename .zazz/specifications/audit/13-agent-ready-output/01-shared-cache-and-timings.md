# Audit 13.01 — Shared cache, one registry client and run timings

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-01-cache`,
targets `audit-13-00-specs`. **Size:** medium. **Evaluator change:** none.

## 0. Capability

A second audit of the same or a changed lockfile, written to a fresh output directory, reuses
advisory and registry responses fetched earlier, and every run records where its time went.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 3 and 9.
- [AGENTS.md](../../../../AGENTS.md), credentials and verification rules.
- [Audit 02 enrichment](../02-enrichment.md) for the cache it introduced, and
  [08A run record](../08a-run-record-and-totals.md) for `raw/run.json`.
- [Testing standards](../../../standards/testing.md).
- Code to trace: `enrich.NewCache`, `Cache.lookup`, `Cache.Write` and `cacheName` in
  `audit/internal/enrich/cache.go`; the `(*Client).pace` method in `audit/internal/enrich/client.go`;
  `enrichFindings` in `audit/cli/enrich.go`; `loadCache`, `fetch` and `encodeCache` in
  `audit/internal/freshness/registry.go`; `resolveNames` in `audit/internal/freshness/freshness.go`;
  `CandidateClient` and `CandidateCacheFile` in `audit/internal/freshness/candidates.go`;
  `newCandidateEvidence` in `audit/cli/candidate_evidence.go`; `managed`, `destination` and
  `publish` in `audit/cli/output.go`; `RunRecord` in `audit/internal/model/run_record.go`.

**Evidence.** On the saved NodeGoat run, 160 s of 237 s was NVD (207 requests); on vuln-nextjs,
360 s of 450 s (60 requests at the unkeyed pace of 5 per 30 s). All three caches live inside
`--out` and are read only when that directory is reused; the remediation skill requires a fresh
directory for every audit, so no run ever hit a cache. Freshness and candidate capture fetch
packuments through two clients into two files; 28 of 35 freshness packages were fetched twice.
The EPSS cache stores each batched response once per CVE (2.22 MB for 207 numbers). `run.json`
records no timing and not whether an NVD key was present.

## 2. Invariants

- A bundle remains replayable offline from its own bundle directory. The cache is never needed to
  read, replay or re-render a bundle.
- The cache never stores a credential, an authorization header, a URL with user information, or a
  response fetched from a registry that required authentication. The existing `containsKey`
  guard in `audit/internal/enrich` stays.
- A cached response is used only when its source, request identity and registry origin match
  and its age is inside the limit for its source.
- Results are identical to a cold run made at the same instant with the same inputs, apart from
  `fetched_at` values, `timings` and `cache`.
- `--offline` makes no request and reads the shared cache under the same age limits as an online
  run, recording the hits. `--offline --no-cache` is the hermetic form: it reads nothing and its
  output equals today's offline output.
- Prefetch only warms the shared cache. The evaluator's demand-driven calls, its limits and the
  replay inputs it records are exactly what they are without prefetch.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/cachedir/cachedir.go` | New | Resolve, create and lock-free write the shared cache directory |
| `audit/internal/enrich/cache.go` | Modified | Read and write entries in the shared directory; per-source age limits; one EPSS file per CVE; KEV once |
| `audit/internal/enrich/client.go` | Modified | Count requests and cache hits per source; expose whether an NVD key was present |
| `audit/internal/freshness/registry.go`, `freshness.go`, `candidates.go`, `candidate_registries.go` | Modified | One packument client and one packument store used by freshness and candidate capture |
| `audit/cli/enrich.go`, `freshness.go`, `candidate_evidence.go`, `run.go`, `ingest.go` | Modified | New flags; pass the cache; collect timings |
| `audit/cli/output.go`, `audit/cli/manifest.go` | Modified | `advisories/` leaves the `managed` list for new bundles, and `candidate-metadata.json` and `package-metadata.json` stop being added to the published names in `manifest.go` and the freshness writer; all three are still accepted when replacing an old bundle |
| `audit/cli/run_record.go`, `audit/internal/model/run_record.go` | Modified | `timings` and `cache` in the run record |
| `audit/cli/main.go` | Modified | Console notice for unkeyed NVD |
| `docs/audit/README.md`, `docs/audit/how-it-works.md`, `docs/audit/findings-schema.md` | Modified | Cache location, flags, NVD key guidance, new `run.json` fields |

### Flags and environment

| Name | Commands | Default | Meaning |
| --- | --- | --- | --- |
| `--cache-dir <dir>` | `run`, `ingest`, `enrich` | `ZAZZLES_AUDIT_CACHE` when set, else `<os.UserCacheDir()>/zazzles/audit` | Shared cache root. Must not be inside `--target` or `--out`; a path inside either is a usage error (exit 2) |
| `--no-cache` | `run`, `ingest`, `enrich` | off | Neither read nor write the shared cache |
| `--max-age <duration>` | unchanged | 24 h | When set explicitly, the limit for every source. When not set, the per-source defaults below apply |

Per-source default age limits: OSV 24 h; NVD 168 h; EPSS 24 h; KEV 24 h; registry packuments
24 h; runtime schedules 24 h. The NVD default is an owner decision with default 168 h
([README section 14](README.md#14-critique-and-open-questions)).

### Cache layout

```text
<cache-dir>/v1/
  advisories/osv/<sha256 of id>.json
  advisories/nvd/<sha256 of id>.json
  advisories/epss/<sha256 of id>.json                   one small file per CVE: score, percentile, date
  advisories/kev.json
  packuments/<sha256 of registry origin + "\n" + package name>.json
  schedules/<sha256 of url>.json
```

Each file is `{"source", "request", "origin", "fetched_at", "status", "body"}`. `request` is the
identity the reader checks (advisory ID or package name). EPSS is requested in batches, but each
CVE's score is stored under its own key holding only that CVE's values, so a changed lockfile
requests only the CVEs it has not seen. Files are written to a
temporary name in the same directory and renamed, so concurrent audits never read a partial file.
No index file exists. A file that fails to parse, or whose `request` or `origin` does not match,
is ignored and overwritten.

A packument is cached only when the existing registry-configuration check finds the public
registry and no credential applies to the request. The candidate client keeps writing the
evaluator's trimmed view into the bundle's replay file; the cache holds the registry response
the view is built from, limited by the existing per-object and per-run byte limits.

### `run.json` additions (`zazzles.audit.run/v1`, additive)

```json
"timings": {
  "total_ms": 41200,
  "phases": [
    {"name": "discover", "ms": 310},
    {"name": "native_audit", "ms": 4800},
    {"name": "copy_graph", "ms": 220},
    {"name": "advisories", "ms": 2100},
    {"name": "freshness", "ms": 900},
    {"name": "candidate_capture", "ms": 21000},
    {"name": "candidate_evaluation", "ms": 9400},
    {"name": "render", "ms": 1300},
    {"name": "publish", "ms": 1170}
  ]
},
"cache": {
  "dir": "user-cache",
  "enabled": true,
  "sources": [
    {"name": "nvd", "requests": 0, "hits": 207, "oldest_hit_age_s": 5400, "limit_s": 604800, "keyed": true},
    {"name": "osv", "requests": 0, "hits": 221, "limit_s": 86400},
    {"name": "epss", "requests": 0, "hits": 207, "limit_s": 86400},
    {"name": "kev", "requests": 0, "hits": 1, "limit_s": 86400},
    {"name": "registry", "requests": 4, "hits": 255, "limit_s": 86400}
  ]
}
```

`cache.dir` is `user-cache` (the default), `env` (`ZAZZLES_AUDIT_CACHE`) or `flag`
(`--cache-dir`); the path itself is not recorded because it names a user's home directory.
`cache.enabled` is false when the cache was not used, and `cache.disabled_reason` then says why:
`flag` (`--no-cache`) or `unwritable` (the directory cannot be created or written). Source names
are the closed list `osv`, `nvd`, `epss`, `kev`, `registry` and `schedules`. Every source entry
carries `limit_s`, the age limit applied to it in this run, because the recorded `max_age` option
alone does not show per-source limits. `keyed` appears only for `nvd`.

Phase names are a closed list: `discover`, `native_audit`, `copy_graph`, `advisories`,
`freshness`, `candidate_capture`, `candidate_evaluation`, `usage_scan` (added by
[04](04-usage-evidence-and-remove.md)), `digest` ([03](03-per-dependency-digest.md)),
`projection` ([06](06-changed-tree-projection.md)), `render` and `publish`. A phase is listed only
when it ran. `candidate_capture` is the time spent inside registry fetches, prefetch and
demand-driven alike; `candidate_evaluation` is the rest of evaluation.
`timings` and `cache` are excluded from the bytes a raw replay must reproduce: replay writes its
own values.

### NVD pacing notice

When `nvd` is a selected source, no key is present and more than 10 uncached CVE lookups are
needed, `audit` prints one line to standard error before the lookups start:

```text
NVD: 207 lookups without NVD_API_KEY take about 20 minutes (5 per 30 s). Set NVD_API_KEY or pass --sources osv,kev,epss.
```

The estimate is `ceil(lookups / 5) * 30` seconds. `docs/audit/README.md` already has "Setup: NVD
API key"; this specification adds the pace, the estimate and the cache behaviour to it.

### Concurrency

OSV advisory lookups and packument fetches for freshness use at most 4 concurrent requests.
Candidate capture stays demand-driven and sequential; before evaluation starts, the client
prefetches packuments for every affected copy's package and each package on its paths, with at
most 4 concurrent requests, into the same store the evaluator then reads. Evaluation order and
results do not depend on fetch order. Raising OSV and registry fetches from sequential to 4
concurrent requests is the one pacing change this specification permits; NVD pacing is untouched.

Prefetch only warms the shared cache with raw registry responses. A prefetched packument is
outside the candidate client's `used` set and is not charged to its lookup count, so the
evaluator's demand-driven calls, the `metadata_limit` outcomes and `raw/remediation-inputs` are
exactly what a run without prefetch records. Byte limits are charged on the stored response size,
whether the response is fetched or read from the cache.

### Offline runs

`--offline` makes no request and reads the shared cache under the same age limits as an online
run. Each advisory the cache covers gets the per-advisory lookup status `cached`; each it does not
cover gets `skipped`. When both occur in one run, `advisory_details` is `partial` (today's values
are `enabled` and `offline`; `cached` and `partial` are new). `--offline --no-cache` is the
hermetic form: it reads nothing and its output equals today's offline output. Tests that use the
cache set `ZAZZLES_AUDIT_CACHE` to a temporary directory; the existing offline goldens run with
`--no-cache` or an empty cache directory, so they keep their bytes.

## 4. Out of scope

- Any change to what is fetched, to source selection, or to the evaluator.
- A flag that reuses another bundle's advisories. The shared cache replaces it.
- Removing the duplicate files under `raw/` (specification 02).
- Cache eviction. The directory grows; documentation tells users it is safe to delete.

## 5. Decisions

1. **Default to the user cache directory.** The framework always writes to a fresh output
   directory, so a cache inside the bundle never applies.
2. **File per entry, atomic rename, no index.** Concurrent gate audits must not corrupt or block
   each other, and the standard library has no portable file lock.
3. **NVD limit of 168 h.** NVD records for old CVEs change rarely and NVD is 68 to 80% of wall
   time. Rejected alternative: no expiry for CVEs older than a year; it lost because a rescored
   CVE would never refresh.
4. **Timings are not part of the replayed bytes.** They describe a run, not its evidence.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Two `audit run` invocations with different empty `--out` directories and one `--cache-dir`, against stub advisory and registry servers, make zero requests of any source on the second run and produce `findings.json` and `remediation.json` that differ from the first only in `generated_at` and `fetched_at` values. | `TestSharedCacheSecondRunMakesNoRequests` in `audit/cli/cache_test.go` (stub transports count requests) |
| AC2 | An entry older than its source's limit is fetched again; an explicit `--max-age` applies to every source; `--max-age 0` fetches everything; `--no-cache` reads and writes nothing under the cache directory. | `TestSharedCacheAgeLimits` (table: source, age, flag, expected request count) |
| AC3 | A cache file with a mismatched `request` or `origin`, invalid JSON or a truncated body is ignored and replaced; two concurrent writers of one key leave one valid file. | `TestSharedCacheRejectsForeignEntries`, `TestSharedCacheConcurrentWrite` in `audit/internal/enrich/cache_test.go` |
| AC4 | No file under the cache directory contains the NVD key, an `Authorization` value, or a URL with user information; a packument requested with a credential is not cached. | `TestSharedCacheStoresNoCredentials` |
| AC5 | Freshness and candidate capture together request each packument at most once per run. | `TestSingleRegistryClient` in `audit/internal/freshness` (stub counts per package name) |
| AC6 | EPSS writes one cache file per CVE holding only that CVE's values, and KEV one file; a second run whose lockfile adds one CVE requests EPSS for that CVE only; the bundle contains no `advisories/` directory, `candidate-metadata.json` or `package-metadata.json`. | `TestBundleHasNoCacheFiles` in `audit/cli/bundle_test.go` |
| AC7 | `raw/run.json` carries `timings` with every phase that ran and `cache` with requests, hits, `limit_s` and `keyed`; `audit ingest --raw` of the bundle succeeds and reproduces `findings.json` and `remediation.json` byte for byte. | `TestRunRecordTimingsAndCache` (injected clock: `candidate_capture` holds only fetch time, `candidate_evaluation` the rest, and only phases that ran are listed), existing raw replay tests |
| AC8 | The unkeyed NVD notice is printed once when more than 10 uncached lookups are needed without a key, and not when a key is present, the cache covers them, or `nvd` is not selected; the printed estimate equals `ceil(lookups / 5) * 30` seconds. | `TestNVDPacingNotice` (table) in `audit/cli/cache_test.go` |
| AC9 | `--cache-dir` inside `--target` or `--out` exits 2 with a message naming the flag. | `TestCacheDirOutsideTargetAndOut` |
| AC10 | An existing bundle that contains `advisories/` is still accepted by `audit report`, `audit enrich` and `audit run --replace`. | `TestOldBundleLayoutStillManaged` |
| AC11 | With 4 concurrent fetches and with 1, the same stubbed inputs give byte-identical `findings.json`, `remediation.json` and replay inputs; the stub never sees more than 4 requests in flight; the package passes under the race detector. | `TestConcurrentFetchEqualsSequential`; `go test -race -count=1 ./audit/...` |
| AC12 | `--offline` with a warm shared cache makes no request, uses entries inside their limits and records the hits; with a cache that covers some advisories and not others, covered advisories have status `cached`, the rest `skipped`, and `advisory_details` is `partial`; with `--no-cache` it reads none and its output equals the existing offline golden. | `TestOfflineReadsSharedCache` in `audit/cli/cache_test.go` (`ZAZZLES_AUDIT_CACHE` set to a temporary directory) |
| AC13 | With and without prefetch, the same stubbed inputs give byte-identical `raw/remediation-inputs` and the same `metadata_limit` outcomes, including a case where the lookup limit is reached. | `TestPrefetchDoesNotChangeInputs` in `audit/internal/freshness` |
| AC14 | A cache directory that cannot be created or written leaves the run complete with no cache writes and `cache.enabled: false`, `cache.disabled_reason: "unwritable"`; `--no-cache` records `disabled_reason: "flag"`; `cache.dir` is `user-cache`, `env` or `flag` according to how the directory was chosen, and the directory path does not appear in `run.json`. | `TestCacheUnwritableDirectory`, `TestCacheDirKindRecorded` in `audit/cli/cache_test.go` |

No test asserts wall time; request counts are the measure, as the testing standard requires. No
test in this specification is skipped by default. Offline size and time targets on saved inputs:
none can be replayed, because a warm-cache run needs two networked runs.
The owner may record wall time for a warm second audit of NodeGoat during the next iteration
loop; the expectation computed from the saved run is under 80 s (237 s minus 160 s of NVD and
14 s of OSV).

## 7. Verification scenarios

1. Start audit, then a gate audit of a changed lockfile in a fresh directory: only advisories
   and packuments for packages new to the lockfile are requested.
2. Two audits start at the same time with one cache directory: both finish; the cache holds one
   valid file per key.
3. A machine without `NVD_API_KEY` audits a 60-CVE project: the notice appears with a 6 minute
   estimate; the second audit that day makes no NVD request.
4. `ZAZZLES_AUDIT_CACHE` points at a read-only directory: the run completes without cache
   writes and records `cache.enabled: false` with `cache.disabled_reason: "unwritable"`.

Every scenario runs against local HTTP stubs. No test contacts a real registry or advisory
source, and no test reads `NVD_API_KEY` from the developer's environment.

Networked audit runs made while implementing or validating this initiative use an NVD API key
(owner direction, 2026-12-08). The key reaches the audit process through the `NVD_API_KEY`
environment variable only and is never printed or passed as an argument. Before starting, the
agent checks that `NVD_API_KEY` is non-empty without printing it (`[ -n "$NVD_API_KEY" ]`); a run
that would be unkeyed is not started. After the run, the agent confirms `keyed: true` on the
`nvd` entry of `cache.sources` in `raw/run.json`.

## 8. Backward compatibility and migration

- `zazzles.audit/v1` consumers: no field changes. `zazzles.audit.run/v1`: two added objects.
- New bundles have no `advisories/`, `candidate-metadata.json` or `package-metadata.json`.
  `audit enrich --out <bundle>` refreshes from the shared cache or the network.
- Installed skills: `playbooks/audit-evidence.md` tells agents to use a fresh directory and to
  keep the run folder together; both stay correct. Its evidence-preservation list is updated in
  the framework restructure, not here. No skill reads the three removed files.
- CI users who cached `--out` between jobs cache `--cache-dir` instead; the CI section of
  `docs/audit/README.md` says so.

## 9. What the implementer must not change

`recommendationEvaluator`; the content of `findings.json` and `remediation.json` for the same
inputs; source selection and NVD pacing constants (the OSV and registry concurrency of section 3 is the
only permitted pacing change); the config gate; anything under `agent/` or
`scan/`; the `raw/` files other than `run.json`.

## 10. Implementation rules, sequence and definition of done

Start with AC1 as a failing test against stubs. Then the cache package, the enrich cache, the
single registry client, timings, the notice and documentation. Run
`go test -count=1 ./audit/...`, `go test -race -count=1 ./audit/...`, `go vet ./audit/...`, `CGO_ENABLED=0 go build ./audit/...` and
`go run ./tools/mdlint -base "$(git merge-base stage HEAD)"`. Format only changed Go files.

- [ ] AC1 to AC14 pass, and the `-race` result is in the pull request.
- [ ] Existing offline goldens pass unchanged with `--no-cache` or an empty cache directory.
- [ ] `docs/audit/` pages listed in scope are updated in the same pull request.
- [ ] The run log under `.zazz/ephemeral/` records commands, results and any measured wall time.

## 11. Open questions

None that block implementation. The NVD age limit default is recorded in the initiative plan.

## 12. Implementation prompt

Implement the shared cache, single registry client, NVD notice and run timings from this
specification in the assigned worktree. Use local HTTP stubs for every request. Do not change
evaluator behaviour or the companion's content. Report the request counts from AC1 and AC5.

## 13. Implementation and review change log

- 2026-12-08, second review of the 2026-12-08 additions: R23 applied (the NVD key is checked as
  non-empty before a networked run and confirmed keyed in `raw/run.json` after it).
- 2026-12-08, third review (independent read and bundle sampling): S14 applied — prefetch only
  warms the cache, outside the `used` set and lookup count, byte limits on stored size, AC13
  `TestPrefetchDoesNotChangeInputs`; S15 applied — `--offline` reads the cache, `cached`/`skipped`
  statuses and `advisory_details: partial`, `--offline --no-cache` is hermetic, AC12 extended;
  S16 applied — one EPSS file per CVE in scope, example `epss` hits 207, `limit_s` on every
  source, closed source-name list; S17 applied — `cache.disabled_reason` (`flag`, `unwritable`),
  AC14, AC11 in-flight bound, AC8 estimate formula, closed phase-name list measured with an
  injected clock; S19 applied — replayable from the bundle directory; L1 applied — header targets
  `audit-13-00-specs`.

- 2026-12-08, implementation. Choices where this specification was silent:
  - `timings` and `cache` are top-level members of `raw/run.json`, beside `run`, because the `run`
    record is copied into `findings.json` and compared on replay. A raw replay writes its own
    `timings` and no `cache` object: it consults no source.
  - Package-level OSV queries made during candidate capture are cached under `advisories/osv/`
    with the request payload as identity and counted as `osv`; without this AC1 cannot reach
    zero requests with `--remediation-facts`. Tarballs are counted as `registry` requests and
    not cached. Only HTTP 200 registry responses are cached; advisory sources also cache 404.
  - The directory check of AC9 applies to `--cache-dir` and `ZAZZLES_AUDIT_CACHE`, not to the
    default user cache directory, so that auditing a home directory still works.
  - `cached` and `partial` count as enriched wherever `enabled` does (totals, gate, summary),
    through one predicate, `model.EnrichedDetails`. In a `partial` run an advisory the cache did
    not answer has no `ordering` and keeps its tool band
    (`TestOfflineCachedMatchesOnlineBands`).
  - Offline reads from the cache cover advisories, freshness, npm packuments and Packagist. PyPI
    release documents and package advisory queries stay offline as before.
  - The notice prints the exact estimate (21 minutes for 207 lookups; the example line above
    rounds to 20).
  - Caches found inside an older bundle (`advisories/`, `candidate-metadata.json`,
    `package-metadata.json`) are no longer read and are removed on `run --replace` and `enrich`.
  - Outside the scope table, minimally: `audit/cli/copy_evidence.go` (prefetch and the
    `copy_graph` and `candidate_evaluation` split), `audit/cli/replay.go`, `audit/internal/model`
    and `audit/internal/report/summary.go` (the enriched predicate),
    `docs/audit/advisory-sources.md` and `docs/audit/rules.md`.
- 2026-12-08, independent review of the pull request (2 rocks, 4 pebbles), all fixed:
  - A cache entry stamped after the run's own fetch instant is a miss and is fetched again, so a
    bundle always replays when two audits share a cache (`TestCacheEntryNewerThanRunIsRefetched`
    in `audit/cli/cache_entry_test.go`).
  - The run-wide registry memo keeps no response body: npm packuments are reduced to the two
    trimmed views their readers need, and other documents are handed to their single reader
    (`TestRegistryMemoIsBounded` in `audit/internal/freshness`). One request per packument still
    holds with and without the disk cache.
  - In a `partial` offline run ranks are computed after uncovered advisories lose their
    ordering, so rank and displayed band agree.
  - Registry responses are cached only for the public origins `registry.npmjs.org`, `pypi.org`
    and `repo.packagist.org`; the unused credential branch and the prior-snapshot plumbing of the
    candidate client are removed.

