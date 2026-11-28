# Dependency Audit 02: Advisory enrichment — Deliverable Specification

**Worktree / branch:** `audit-mvp`, branch `audit-02-enrichment`, cut from `stage` after 01 merges (or
stacked on 01's branch with `gh-stack` if 01 is still in review)
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), specification 02 of 5
**Deliverable:** Advisory detail from OSV, NIST's NVD, CISA's KEV catalog and FIRST's EPSS, in the
findings file, the HTML report and the summary
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** single-deliverable branch
**Review artifact:** one draft PR into `stage`
**Approved review shape:** one PR
**Decomposition rationale:** This is the module's main value over running the audit tools alone,
so it comes straight after 01 and before more ecosystems. It is its own PR because it adds the only
network access `audit` makes itself.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-11-28
**Shared run log:** `.zazz/ephemeral/dependency-audit-run-log.md` (section `02 Advisory enrichment`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent, with Sonnet Contributor Agents allowed for the four
source clients
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

The audit tools name an advisory but say little about it. On `vuln-nextjs`, `pnpm audit` gave
titles, ranges and patched versions for 71 advisories and filled no CVE field for any of them. After
the audit, `audit` now looks up every advisory in four public sources and adds what each knows:

| Source | What it adds | Looked up by |
| --- | --- | --- |
| OSV (`api.osv.dev`) | CVE and other aliases, description, CWE, CVSS vector, affected and fixed versions for every package the advisory covers, and typed references including the fixing commit | Advisory ID (GHSA, PYSEC and others) |
| NIST NVD (`services.nvd.nist.gov`) | NIST's CVSS scores (version 3.1 and 4.0 where present) with vectors, analysis status, CWE, description, publication dates, and references tagged as patch, exploit or advisory | CVE ID |
| CISA KEV (`www.cisa.gov`) | Whether the flaw is in the Known Exploited Vulnerabilities catalog, with the date added, the remediation due date, known ransomware use and the required action | CVE ID, matched against one downloaded catalog |
| FIRST EPSS (`api.first.org`) | The probability of exploitation in the next 30 days and its percentile | CVE ID |

Each source's answer is stored beside the audit tool's facts, never merged into them. CVSS
severity is the primary measure: the report orders findings by CVSS score, with NIST's score first,
shows every source's severity side by side, and breaks the CVSS vector into plain terms. Each
advisory's details add, when available, a "Known exploited" flag from KEV and the EPSS likelihood;
these also break ties between equal scores. Results are cached in the run directory, `--offline`
makes no request at all, and `audit enrich` refreshes an existing run.

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [Series index](README.md) — the shared rules, and [where OSV is used](README.md#where-osv-is-used)
  for every ecosystem and "Running locally and in CI".
- [SCA design](../../architecture/sca-design.md) — §Findings and graph correlation: advisory data
  establishes the match; nothing is invented.

### 1.c Prior Specifications In This Delivery Effort

- [01 npm and pnpm](01-node.md) — the findings model, report, summary, exit codes, `--out` rule and
  invariants 2 to 7, all reused.

### 1.d Standards

The same as [01 §1.d](01-node.md#1d-standards). [testing.md](../../standards/testing.md)'s "no
network in unit tests" applies: every client test uses a local HTTP stub.

### 1.e Existing Code References

- `scan/internal/judge` transport — the retry rule for transient failures that [AGENTS.md](../../../AGENTS.md#credentials-and-live-model-calls)
  describes. Mirror the rule, not the code (no import across modules).
- `audit/internal/model`, `audit/internal/report` (from 01).

### 1.f Project Orientation

As [01 §1.f](01-node.md#1f-project-orientation). The live check in AC12 calls free public services
only; it needs no key and has no cost.

---

## 2. Invariants

### INVARIANT 1 — Four hosts, identifiers only

`audit` makes HTTPS `GET` requests only, to `api.osv.dev`, `services.nvd.nist.gov`, `www.cisa.gov`
and `api.first.org`, and to no other host. A request carries only advisory or CVE identifiers (the
KEV catalog download carries none). It never sends a package name, a version, a path, file contents
or anything else from the target. The User-Agent is `zazzles-audit/<audit_version>`
([01 D-21](01-node.md#d-21--the-audit-version)) with no user details.

### INVARIANT 2 — `--offline` means no network

With `--offline`, `audit` makes no network request of any kind, and the report and summary say that
advisory detail was not fetched.

### INVARIANT 3 — Sources stay separate

Enrichment adds an `enrichment` object to each advisory and changes no field the audit tool supplied.
When sources disagree (a GitHub severity of `high` and an NVD score of 9.8, say), the file and the
report show both, each labelled with its source. No combined score is computed.

### INVARIANT 4 — A missing answer is shown, not hidden

Every advisory records, per source, `fetched`, `not applicable` (no CVE for NVD, KEV or EPSS),
`not found`, or `failed` with the reason. A failed lookup adds a `limits` entry and a line in the
summary; it does not change a project's status or the exit code.

### INVARIANT 5 — The NVD key is a secret

An NVD API key is read only from the `NVD_API_KEY` environment variable, sent only in the request's
`apiKey` header, and never printed, logged, cached or written to any output file. There is no flag
for it, and `audit` does not open `.env` itself. Locally the key lives in the Git-ignored `.env`,
which the user loads into the shell as for Code Scan; the tracked `.env.sample` lists `NVD_API_KEY=`
with an empty value, and an empty value means no key. In CI it comes from a secret.

### INVARIANT 6 — Third-party text is data

As [01 INVARIANT 6](01-node.md#invariant-6--third-party-text-is-data), with descriptions and KEV
required actions cut to 1,000 characters.

---

## 3. Scope

### Approved Review Shape

One PR. Stop for Deliverable Owner sign-off if a different shape is needed.

### Strict Scope Constraint

Code changes live under `audit/`. Documentation changes are limited to the files below.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `audit/internal/enrich/` (`client.go`, `osv.go`, `nvd.go`, `kev.go`, `epss.go`, `cache.go`, `enrich.go`, tests) | New | The HTTP client with pacing and retries, one reader per source, the cache, and the step that fills each advisory |
| `audit/internal/model/` | Modified | The `enrichment` object and per-source status (§8 skeleton) |
| `audit/internal/report/` | Modified | Enriched advisory rows, the risk ordering, the summary's known-exploited and EPSS lines |
| `audit/cli/` (`enrich.go`, `run.go`, `ingest.go`, tests) | New / Modified | `audit enrich`; `--offline`, `--sources`, `--max-age` on `run`, `ingest` and `enrich` |
| `audit/testdata/enrich/` | New | Captured responses from each source and golden files |
| `docs/audit/advisory-sources.md` | New | What each source adds, what is sent, rate limits, offline use; links to the NVD key setup in `docs/audit/README.md` |
| `docs/audit/README.md`, `docs/audit/findings-schema.md` | Modified | The enrichment fields and the risk ordering |
| `docs/audit/rules.md` | Modified | The advisory enrichment section (D-9) |
| `.zazz/project/implementation-plan.md`, `.zazz/specifications/spec-index.md`, `.zazz/specifications/audit/README.md` | Modified | State |

### Out Of Scope

- Any other source (GitHub's advisory API, vendor feeds, exploit databases beyond NVD's reference
  tags) and any source needing an account other than the free NVD key.
- A combined risk score.
- Reachability, which belongs to Zazzles Agent.
- CWE names: the report shows CWE IDs linked to MITRE's pages, without a local copy of the catalog.

---

## 4. Decisions

### D-1 — OSV and NVD together, not NVD alone

**Decision.** Look every advisory up in OSV by its own ID, then look every CVE (from the tool or
from OSV's aliases) up in NVD.
**Why.** NVD is keyed by CVE, and the audit tools often give none: pnpm gave no CVE for any of
`vuln-nextjs`'s 71 advisories, and two of its six critical Next.js advisories have no CVE at all.
OSV, keyed by the GHSA ID the tool does give, covers every advisory and supplies the CVE NVD needs.
NVD then adds NIST's own scoring and exploit-tagged references.

### D-2 — KEV and EPSS as advisory details, when available

**Decision.** Add CISA's KEV catalog and FIRST's EPSS scores, both free and keyless, and show them
in each advisory's details when the source has an answer for its CVE. An advisory with no CVE, or
one neither source lists, simply shows none.
**Why.** CVSS says how bad a flaw could be; KEV says attackers are using it now, and EPSS estimates
how likely that is soon. They help a reader and the Agent choose among flaws of the same severity,
and CISA's due dates are what many teams' policies follow. The KEV catalog is one download matched
locally, so it reveals nothing about the project. The owner chose them as details, with CVSS as the
primary measure (§13).

### D-3 — Order by CVSS severity; show each source; no combined score

**Decision.** Each advisory has one ordering score, taken in this order of precedence: NVD's CVSS
3.1 base score; else NVD's CVSS 4.0 base score; else the CVSS score from OSV or the audit tool; else
none, using the tool's severity label (`critical` to `low`) in its place. Rows are ordered by that
score, highest first; equal scores are then ordered KEV-listed first, then by EPSS score, highest
first, then by name. A library row takes its highest advisory. The score gives a band by the standard CVSS ranges:
`critical` 9.0 to 10.0, `high` 7.0 to 8.9, `medium` 4.0 to 6.9, `low` 0.1 to 3.9; with no score, the
tool's label sets the band (`moderate` is `medium`). The report groups rows by band, critical and
high first and open, and states the rule, showing which source each ordering score came from; every
source's own score is still shown beside it. `findings.json` records each advisory's
`ordering: {score, source, band}` and each library's `rank` (1 for the first row), so Zazzles Agent
orders its pull requests the same way, critical and high first.
**Why.** The owner set CVSS severity as the most important measure, with critical and high first in
both the report and the order of remediation pull requests. NIST's score comes first because
it is the reference most policies cite, and 3.1 before 4.0 because more CVEs carry a 3.1 score, so
rows compare like with like. A stated precedence is easy to check; a combined number would hide
where it came from.

### D-11 — `--fail-on` uses the CVSS band

**Decision.** Once an advisory has a D-3 ordering score, [01 D-10](01-node.md#d-10--exit-codes)'s
`--fail-on` compares its CVSS band (`critical`, `high`, `medium` as `moderate`, `low`) instead of
the tool's label. An advisory with no score keeps the tool's label, and `unknown` still meets every
threshold. With `--offline`, the tool's label is used.
**Why.** The report orders and groups by the CVSS band, so the CI gate must use the same severity
the reader sees.

### D-4 — On by default, with `--offline` and `--sources`

**Decision.** `run` and `ingest` enrich unless `--offline` is given. `--sources osv,nvd,kev,epss`
(the default is all four) chooses sources. `audit enrich --out <dir>` enriches or refreshes an
existing run and rewrites `findings.json`, `report.html` and `summary.md`.
**Why.** The richer report is the point of the command, so it should not need a flag; offline use and
air-gapped CI still work.

### D-5 — Cache in the run directory

**Decision.** Store each response under `<out>/advisories/` (`osv/<id>.json`, `nvd/<cve>.json`,
`epss/<cve>.json`, `kev.json`) with its fetch time and source URL. A cached answer younger than
`--max-age` (default 24 hours) is reused; `--max-age 0` refetches.
**Why.** A report can be rebuilt offline, a re-run is fast, and the evidence for every enriched
field is on disk.

### D-6 — Pace NVD and retry only transient failures

**Decision.** NVD requests are paced to 5 per rolling 30 seconds without a key and 50 with one.
Requests to OSV and EPSS run up to 4 at a time; EPSS takes up to 100 CVEs per request. Every source
retries only HTTP 408, 429, 500, 502, 503 and 504, timeouts and dropped connections, up to 3 times,
honoring `Retry-After`. Each request has a 30-second timeout.
**Why.** NVD's published limits are strict and a blocked key hurts every later run. The retry rule
matches the one [AGENTS.md](../../../AGENTS.md#credentials-and-live-model-calls) sets for the judge
transport. The owner uses a free NVD key locally and in CI: with it, about 70 CVEs take about 45
seconds; without one, about 7 minutes. `audit` still works without a key, more slowly.

### D-7 — Readers pinned to captured responses

**Decision.** Each source reader is written against responses captured in phase 1 and rejects a
shape it does not recognize as `failed: unrecognized response` for that advisory.
**Why.** A quick NVD lookup on 2026-11-28 returned `metrics` entries in a different shape from older
documentation, so each reader must be built from real responses, not from memory.

### D-8 — Fill a missing fix target from OSV

**Decision.** For each advisory in a record's `fix.unresolved` (the tool gave no exact fix; Composer
never does), the lowest OSV `fixed` event above the installed version for that package is its
minimum, and the advisory leaves `unresolved`. The record's `fix.target` is then recomputed by
[01 D-7](01-node.md#d-7--fix-target-and-change-size-only-when-exact): the highest minimum across
the tool's and OSV's, with the change size by the same rule. When OSV supplied any minimum that
raised or set the target, `fix.source` (from 01, always `"tool"` there) becomes `"osv"`. An advisory OSV gives no
`fixed` event for stays in `unresolved`. The tool's own fields are untouched (INVARIANT 3).
**Why.** Zazzles Agent needs a target to plan an upgrade, and OSV states it exactly. Recomputing by
01's rule keeps one meaning for the target: the lowest version that clears every advisory with a
known fix.

### D-10 — Record the vulnerable functions an advisory names

**Decision.** When an OSV record lists the affected functions or symbols for the advisory's package
(in `affected[].ecosystem_specific` or `affected[].database_specific`, in the shape phase 1 finds),
copy them as written into `enrichment.osv.affected_symbols`, with the field they came from. When
the record lists none, the field is absent, never empty-as-safe. `audit` does no analysis of the
target's code.
**Why.** It is advisory data, cheap to keep, and it lets Code Scan's later dependency-usage output
and Zazzles Agent ask whether the app calls the vulnerable function, not only whether it uses the
package ([design: findings and graph correlation](../../architecture/sca-design.md#findings-and-graph-correlation)).

### D-9 — Enrichment rules and setup in the user guides

**Decision.** Add an advisory enrichment section to `docs/audit/rules.md` in the
[01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why) form,
"What audit does", "What we recommend" and "Why" for each rule, linking to
`docs/audit/advisory-sources.md` for the source details:

| Rule | Recommendation it gives |
| --- | --- |
| Four sources, identifiers only (INVARIANT 1) | Leave enrichment on; only advisory and CVE IDs leave the machine |
| Sources stay separate (INVARIANT 3) | Read each source's severity; when they disagree, the ordering score says which one ordered the row |
| Order by CVSS severity (D-3) | Work critical then high first, in report order; Zazzles Agent follows the same `rank` |
| Known exploited and EPSS (D-2) | Among equal scores, fix KEV-listed flaws first and meet CISA's due date where your policy follows it |
| A missing answer is shown (INVARIANT 4) | Treat `failed` or `not found` as unknown, not as safe; re-run with `audit enrich` |
| Fix target from OSV (D-8) | Check `fix.source`; an OSV target comes from the advisory, not from the audit tool |
| Offline and cache (D-4, D-5) | Use `--offline` only where the network is not allowed; re-run `audit enrich` when the cache is older than a day |
| NVD key (INVARIANT 5, D-6) | Get a free key and set `NVD_API_KEY` in the Git-ignored `.env`; without it NVD lookups are about ten times slower. Links to the setup in `docs/audit/README.md` |

The NVD key setup lives only in `docs/audit/README.md` ("Setup: NVD API key"): request the key, set
`NVD_API_KEY` in `.env`, load `.env` into the shell, and use a secret in CI. No other page repeats it.
**Why.** The series rule: every rule that shapes the findings is explained to users with what we
recommend and why. One home for the key setup keeps it from drifting.

---

## 5. Agent Implementation Rules

As [01 §5](01-node.md#5-agent-implementation-rules), with these changes:

- Branch `audit-02-enrichment` in the `audit-mvp` worktree. Scope verification:
  `git diff stage --stat` lists exactly the files in §3.
- Contributor Agents: after phases 1 and 2, up to four Sonnet agents may each write one source
  reader with its tests (`osv.go`, `nvd.go`, `kev.go`, `epss.go`). The Lead Agent owns `client.go`,
  `cache.go`, `enrich.go`, the model, the report and the CLI.
- Never print, log or write `NVD_API_KEY`. Tests use a fake key value and assert it appears only in
  the stub's received headers.
- Additional halt conditions:
  7. A source's live response differs from its captured fixture in a way the reader rejects.
  8. Any code path could send something other than an identifier, or reach a host outside
     INVARIANT 1.
  9. The NVD service answers 403, which means the key or the pacing is wrong.

---

## 6. Acceptance Criteria

- **AC1 — OSV.** From captured responses, the reader records aliases, description, CWE, CVSS vector,
  affected and fixed ranges for the advisory's package, and references by type, including `FIX`
  commits; a record that lists affected functions gives `affected_symbols` with its source field, and
  one that lists none leaves it absent (D-10). A 404 is `not found`. Verified by `TestOSVReader`.
- **AC2 — NVD.** From captured responses, the reader records each CVSS version present with base
  score, severity, vector and source, analysis status, CWE, English description, dates, and
  references with their tags. A CVE NVD does not list is `not found`; an advisory with no CVE is
  `not applicable`. Verified by `TestNVDReader`.
- **AC3 — KEV.** From a captured catalog, a listed CVE records date added, due date, known ransomware
  use and required action; an unlisted CVE records `listed: false`; the catalog version is recorded.
  Verified by `TestKEVReader`.
- **AC4 — EPSS.** From captured responses, each CVE records score, percentile and score date; a
  batch of more than 100 CVEs is split. Verified by `TestEPSSReader`.
- **AC5 — Only identifiers leave.** Against a local stub, every request is a `GET` to one of the four
  hosts' paths, and its URL and headers hold no package name, version or path from the fixture
  project. Verified by `TestRequestsCarryOnlyIdentifiers`.
- **AC6 — Offline.** With `--offline`, a transport that fails the test on any request is never
  called, and the report and summary say detail was not fetched. Verified by `TestOffline`.
- **AC7 — Pacing and retries.** With a fake clock, 12 NVD requests without a key take three
  30-second windows, and with a key one window; 429 with `Retry-After` waits that long; 404 and 400
  are not retried; a fourth transient failure gives `failed`. Verified by `TestNVDPacing` and
  `TestRetryRule`.
- **AC8 — Key handling.** With `NVD_API_KEY` set, the key reaches the stub only in the `apiKey`
  header and appears in no output file, cache file, log line or error; with it set to an empty
  string, no `apiKey` header is sent and the no-key pacing applies. Verified by `TestNVDKeyNeverWritten`.
- **AC9 — Cache.** A second run within `--max-age` makes no request; `--max-age 0` refetches;
  `audit enrich` on an existing run rewrites the three output files from the cache with no request
  when the cache is fresh. Verified by `TestEnrichCache`.
- **AC10 — Separate sources and fix fill.** No audit-tool field changes after enrichment; a fixture
  where GitHub says `high` and NVD scores 9.8 shows both; a Composer-style library with no fix gets
  `fix.target` from OSV with `fix.source: "osv"`. Verified by `TestEnrichmentKeepsToolFacts` and
  `TestFixFromOSV`.
- **AC11 — Report and summary.** Rows are ordered by D-3, and a table test covers its precedence:
  NVD 3.1 over 4.0 over OSV or tool CVSS over the tool's label, the band boundaries (8.9 is
  `high`, 9.0 is `critical`, 6.9 is `medium`, 7.0 is `high`), and the KEV, EPSS and name
  tie-breaks; the report's first groups are critical then high, and `rank` in `findings.json`
  matches the row order. Each enriched advisory shows its ordering score with its source, every source's
  severity, the CVSS vector in plain terms (attack vector, attack complexity, privileges, user
  interaction, scope, and confidentiality, integrity and availability impact), CWE links,
  description, and fix, advisory and exploit references. When available, it also shows a "Known
  exploited" badge with KEV's date added, due date and ransomware use, and the EPSS score and
  percentile; when not, those fields are absent rather than shown as zero. `summary.md` lists counts
  by CVSS severity, the critical and high advisories with their scores and fix versions, and every
  KEV entry. Golden files for `vuln-nextjs` with captured responses:
  `vuln-nextjs.enriched.findings.json`, `.report.html`, `.summary.md`. Verified by
  `TestEnrichedGolden` and `TestSeverityOrder`. `--fail-on high` exits 1 for an advisory the tool
  labels `moderate` and NVD scores 7.5 (D-11), verified by `TestFailOnBand`.
- **AC12 — Live check on a sample copy.** With `NVD_API_KEY` set in the owner's environment,
  `./bin/audit run` on a copy of `vuln-nextjs` with all four sources: every advisory has an OSV status, every advisory with a CVE has NVD, KEV and EPSS
  statuses, GHSA-f82v-jwr5-mffw shows CVE-2025-29927 with an NVD CVSS score, and the owner reviews
  the report. The request counts per source are recorded. Verified by the run log's evidence entry.
- **AC13 — Clean and in scope.** As 01 AC13 and AC14.
- **AC14 — Fix fill recomputes the target.** A record with one tool-fixed advisory (`>=1.2.0`) and one
  unresolved advisory that OSV fixes at 1.4.0 gets target 1.4.0, `fix.source: "osv"`, and an empty
  `unresolved`; an advisory OSV has no `fixed` event for stays in `unresolved`. Verified by
  `TestFixFromOSV`.
- **AC15 — User documentation.** `docs/audit/rules.md` has the D-9 section with the three headings
  for each rule, and the NVD key setup appears only in `docs/audit/README.md`. Verified by the
  enrichment rows of 01's `TestRulesDocumented` and by the verifier reading both pages against D-1
  to D-9.

---

## 7. Test Strategy

Reference data, captured in phase 1 and committed under `audit/testdata/enrich/`:

- `osv/`: responses for the `vuln-nextjs` advisories, one record that lists affected functions
  (phase 1 picks one and notes it), plus `GHSA-35jh-r3h4-6jhm` (lodash, two fixed
  ranges across packages) and one 404.
- `nvd/`: responses for the CVEs those advisories carry, one with CVSS 3.1 and 4.0, one awaiting
  analysis, and one 404.
- `kev/catalog.json`: the catalog as downloaded, trimmed to the entries the fixtures need plus a few
  others, with a note of the trim.
- `epss/`: responses for the fixture CVEs, including one batch request.
- Each capture's date and URL in the run log. These downloads are free public requests.

Every client test runs against `httptest.Server` with the base URLs injected; no unit test reaches
the network. Tests: `TestOSVReader`, `TestNVDReader`, `TestKEVReader`, `TestEPSSReader`,
`TestRequestsCarryOnlyIdentifiers`, `TestOffline`, `TestNVDPacing`, `TestRetryRule`,
`TestNVDKeyNeverWritten`, `TestEnrichCache`, `TestEnrichmentKeepsToolFacts`, `TestFixFromOSV`,
`TestEnrichedGolden`, `TestSeverityOrder`, and the enrichment rows of 01's `TestRulesDocumented`.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestRequestsCarryOnlyIdentifiers(t *testing.T) {
	// Enrichment must reveal nothing about the project except advisory and CVE identifiers.
	seen := recordRequests(t) // stub server for all four sources
	enrichFixture(t, "pnpm/vuln-nextjs", seen.URLs())
	for _, r := range seen.Requests() {
		if r.Method != http.MethodGet || containsProjectData(r) {
			t.Fatalf("request leaks project data: %s %s", r.Method, r.URL)
		}
	}
}
```

### Prescriptive Execution Sequence

**Phase 1: Captures.** Fetch the §7 responses on the owner's machine, record dates and URLs, and
write down each source's response shape. Halt on anything §4 did not expect.

**Phase 2: Client and cache.** `client.go` (hosts allow-list, pacing, retries, timeouts, User-Agent,
key header) and `cache.go`, with `TestNVDPacing`, `TestRetryRule`, `TestNVDKeyNeverWritten`,
`TestEnrichCache`.

**Phase 3: Readers**, in parallel: OSV, NVD, KEV, EPSS, each with its test.

**Phase 4: Enrichment step and model.** `enrich.go` fills each advisory; `TestEnrichmentKeepsToolFacts`,
`TestFixFromOSV`, `TestRequestsCarryOnlyIdentifiers`, `TestOffline`.

**Phase 5: Report, summary and CLI.** Risk order, enriched rows, summary lines, `audit enrich` and
the flags; golden files.

**Phase 6: Docs**, including the D-9 section of `rules.md`, then AC12.

### Skeleton: `audit/internal/model/enrichment.go`

```go
// Enrichment holds what each advisory source said about one advisory. Tool facts are untouched.
type Enrichment struct {
	Aliases []string      `json:"aliases"`
	OSV     *OSVDetail    `json:"osv,omitempty"`
	NVD     []NVDDetail   `json:"nvd,omitempty"` // one per CVE alias
	KEV     []KEVEntry    `json:"kev,omitempty"`
	EPSS    []EPSSScore   `json:"epss,omitempty"`
	Status  SourceStatus  `json:"status"`
}

// SourceStatus is fetched | not_applicable | not_found | failed per source, with a reason.
type SourceStatus struct {
	OSV, NVD, KEV, EPSS string
	Reasons             map[string]string `json:"reasons,omitempty"`
}

type CVSSScore struct {
	Version   string  `json:"version"` // "3.1", "4.0"
	BaseScore float64 `json:"base_score"`
	Severity  string  `json:"severity"`
	Vector    string  `json:"vector"`
	Source    string  `json:"source"` // who scored it, as NVD reports
}
```

The other detail types follow the fields in §6; JSON tags use lower-case `snake_case`. The golden
file and `docs/audit/findings-schema.md` are the contract once written. The fields are additive, so
the schema stays `zazzles.audit/v1`.

---

## 9. Definition Of Done

As [01 §9](01-node.md#9-definition-of-done), with AC1–AC15 of this specification and the AC12 live
check recorded.

---

## 10. Open Questions

- **OQ-1** — Resolved 2026-11-28: include KEV and EPSS as advisory details when available; CVSS
  severity is the primary measure (D-2, D-3).
- **OQ-2** — Enrichment on by default (D-4)? Recommended: yes, with `--offline` for air-gapped use.
- **OQ-3** — Resolved 2026-11-28: the owner requests a free key at
  `https://nvd.nist.gov/developers/request-an-api-key` and sets `NVD_API_KEY` in the Git-ignored
  `.env` (listed empty in `.env.sample`) and as a CI secret. The setup steps are in
  `docs/audit/README.md`. An agent never requests the key, handles its value, or prints `.env`
  (INVARIANT 5).

---

## 11. Run Log Protocol

As [01 §11](01-node.md#11-run-log-protocol), section `02 Advisory enrichment`.

---

## 12. Agent Implementation Prompt

```text
You are starting in the zazzles worktree `audit-mvp`. Verify pwd, branch and status per AGENTS.md.
Create branch audit-02-enrichment from stage (01 merged) or stack it on 01's branch with gh-stack.
Implement Dependency Audit 02: advisory enrichment from OSV, NVD, KEV and EPSS.

Specification: .zazz/specifications/audit/02-enrichment.md (read 01-node.md first)
Run log: .zazz/ephemeral/dependency-audit-run-log.md, section "02 Advisory enrichment"
Coordination: Lead Agent; up to four Sonnet Contributor Agents may each write one source reader
after phases 1 and 2. Companion skills: spec-driven, doc-check.

Resolve OQ-2 with the owner first (OQ-1 and OQ-3 are resolved). Requests go only to the four hosts in INVARIANT 1 and
carry only identifiers. Never print, log or write NVD_API_KEY. Unit tests never reach the network.
Follow §5 halt conditions. Finish with the DoD and a verifier:

"Verify Dependency Audit 02 in audit-mvp. Read 02-enrichment.md, 01-node.md and the run log. Run each
AC's test or command. Read every HTTP call site and confirm INVARIANTs 1, 2 and 5. Read the
enrichment section of docs/audit/rules.md against D-1 to D-9. Check git diff
stage --stat against §3. Do not modify anything. Return PASS or FAIL per AC with evidence."

Prepare a draft PR into stage. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-11-28 — CVSS first; KEV and EPSS as details; NVD key

**Source.** Deliverable Owner steering during drafting.

**Changed Sections.** §0, D-2, D-3, D-6, §3 Out Of Scope, AC11, AC12, §10, §12.

**Rationale.** The owner set CVSS severity as the most important measure, asked for KEV and EPSS in
the advisory details when available, and will set up an NVD key.

**Summary.** Ordering is by CVSS score (NVD 3.1, then 4.0, then OSV or tool), with KEV, EPSS and name
as tie-breaks, replacing a KEV-first order. Findings are grouped in CVSS bands with critical and
high first, and `findings.json` carries each library's band and rank for the Agent's pull-request
order. KEV and EPSS fields are shown only when a source has an
answer. OQ-1 and OQ-3 are resolved.

**Verification Impact.** `TestRiskOrder` becomes `TestSeverityOrder` with the D-3 precedence table;
AC12 runs with `NVD_API_KEY` set.

### 2026-11-28 — Rules in the user guide; fix fill uses 01's target rule

**Source.** Deliverable Owner review of 01.

**Changed Sections.** §3 In Scope, D-8, D-9 (new), AC14 and AC15 (new), §7, §8 phase 6, §9, §12.

**Rationale.** 01 now explains every rule to users as what is recommended and why, and sets one fix
target per record with `fix.unresolved`.

**Summary.** An enrichment section in `docs/audit/rules.md`; the NVD key setup stays only in
`docs/audit/README.md`, using `.env`. OSV fixes move advisories out of `unresolved`, and the target is
recomputed by 01 D-7.

**Verification Impact.** New AC14 and AC15; the verifier reads both pages.

### 2026-11-28 — Affected functions from OSV

**Source.** Deliverable Owner review.

**Changed Sections.** D-10 (new), AC1, §7.

**Rationale.** The owner wants to know, for a vulnerable library, which of its functions the app
uses, so Zazzles Agent can choose between upgrading and replacing it. Usage analysis belongs to Code
Scan and the Agent; the advisory's own list of vulnerable functions is data enrichment can keep now.

**Summary.** `enrichment.osv.affected_symbols` records the functions an OSV record names, when it
names any.

### 2026-11-28 — `--fail-on` uses the CVSS band

**Source.** Deliverable Owner review of 01.

**Changed Sections.** D-11 (new).

**Summary.** The CI gate compares the CVSS band where an advisory has an ordering score, else the
tool's label; `unknown` still meets every threshold. AC11's severity-order test adds a `--fail-on`
case where the tool says `moderate` and NVD scores 7.5, which meets `high`.
