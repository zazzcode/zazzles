# Dependency Audit 02: Advisory enrichment — Deliverable Specification

**Worktree / branch:** `audit-mvp`, branch `audit-02-enrichment`, cut from `stage` after 01 merges (or
stacked on 01's branch with `gh-stack` if 01 is still in review)
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), specification 02 of 6
**Deliverable:** Advisory detail from OSV, NIST's NVD, CISA's KEV catalog and FIRST's EPSS, in the
findings file, the HTML report and the summary
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** single-deliverable branch
**Review artifact:** one draft PR into `stage` or into `audit-01-node` while stacked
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
| NIST NVD (`services.nvd.nist.gov`) | NIST's CVSS scores (version 3.1 and 4.0 where present) with vectors, analysis status, CWE, source description, named routines when provided, dates, a CVE detail link, and tagged references | CVE ID |
| CISA KEV (`www.cisa.gov`) | Whether the flaw is in the Known Exploited Vulnerabilities catalog, with the date added, the remediation due date, known ransomware use and the required action | CVE ID, matched against one downloaded catalog |
| FIRST EPSS (`api.first.org`) | The probability of exploitation in the next 30 days and its percentile | CVE ID |

Each source's answer is stored beside the audit tool's facts, never merged into them. CVSS
severity is the primary measure: the report orders findings by CVSS score, with NIST's score first,
shows every source's severity side by side, and breaks the CVSS vector into plain terms. Advisory
details show the source's explanation of the vulnerability, including the affected operation and
impact when stated, the functions or methods explicitly identified for the package, and a direct NVD
detail link for each known CVE. Advisory details also show, when available, a "Known exploited" flag from KEV and the EPSS likelihood;
these also break ties between equal scores. Results are cached in the run directory, `--offline`
skips advisory lookups, and `audit enrich` refreshes an existing run.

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
only and has no cost. Phase 1 and AC12 make live NVD requests using the owner's configured key.
Unit tests use local stubs for all four sources.

---

## 2. Invariants

### INVARIANT 1 — Four advisory hosts, identifiers only

For advisory enrichment, `audit` makes HTTPS `GET` requests only, to `api.osv.dev`, `services.nvd.nist.gov`, `www.cisa.gov`
and `api.first.org`, and to no other host. A request carries only advisory or CVE identifiers (the
KEV catalog download carries none). It never sends a package name, a version, a path, file contents
or anything else from the target. The User-Agent is `zazzles-audit/<audit_version>`
([01 D-21](01-node.md#d-21--the-audit-version)) with no user details.

The separately opted-in package freshness check (D-12) may issue HTTPS GET requests to
`registry.npmjs.org` for eligible npm package names. It sends only the encoded package name
and standard request metadata. It uses no credentials, follows no redirects, and skips local
sources and packages with private, nondefault, or indeterminate registry provenance.

### INVARIANT 2 — `--offline` skips advisory requests

With `--offline`, `audit` makes no advisory or package metadata requests, and the report and summary say that advisory
detail was not fetched. Package-manager commands used by `audit run` retain their registry
behavior from 01. Use `audit ingest --raw` or `audit report` for zero-network replay.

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
required actions and mechanism excerpts cut to 1,000 characters. Render links as user navigation.
The client never requests reference or detail-page URLs, and redirects must not escape the allowed
origin or forward the NVD key to another host.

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
| `audit/internal/freshness/`, `audit/internal/parse/npm/`, `audit/internal/parse/pnpm/` | New / Modified | Optional package inventory, registry metadata, and Node.js lifecycle rules |
| `audit/internal/model/` | Modified | The `enrichment` object and per-source status (§8 skeleton) |
| `audit/internal/report/` | Modified | Enriched advisory rows, the risk ordering, the summary's known-exploited and EPSS lines |
| `audit/internal/run/config.go` | Modified | Remove the NVD key from child environments and share the pnpm configuration location |
| `audit/cli/` (`enrich.go`, `run.go`, `ingest.go`, tests) | New / Modified | `audit enrich`; `--offline`, `--sources`, `--max-age` on `run`, external-file `ingest` and `enrich` |
| `audit/testdata/enrich/`, `audit/testdata/golden/` | New / Modified | Captured responses, enriched goldens, and offline output goldens |
| `docs/audit/advisory-sources.md` | New | What each source adds, what is sent, rate limits, offline use; links to the NVD key setup in `docs/audit/README.md` |
| `README.md`, `audit/README.md` | Modified | npm and pnpm capability and usage |
| `docs/audit/README.md`, `docs/audit/findings-schema.md`, `docs/audit/how-it-works.md` | Modified | Enrichment, risk ordering, and dependency coverage and maintenance |
| `docs/audit/rules.md` | Modified | Advisory enrichment and package maintenance (D-9 and D-12) |
| `.zazz/specifications/audit/03-python.md`, `.zazz/specifications/audit/04-php.md` | Modified | Guidance on dependency coverage and upgrades in planned ecosystems |
| `.zazz/project/implementation-plan.md`, `.zazz/specifications/spec-index.md`, `.zazz/specifications/audit/README.md` | Modified | State |
| `.zazz/architecture/sca-design.md` | Modified | Record the opt-in npm registry request boundary |
| `.zazz/project/user-agent-skills.md` | Modified | Record the planned consumer workflow for using Audit paths to plan and verify transitive fixes |
| `.zazz/specifications/audit/02-enrichment.md` | Modified | Record the owner's enrichment defaults and live NVD verification requirements |

### Out Of Scope

- Any other source (GitHub's advisory API, vendor feeds, exploit databases beyond NVD's reference
  tags) and any source needing an account other than the free NVD key.
- A combined risk score.
- Reachability, which belongs to Zazzles Agent.
- CWE names: the report shows CWE IDs linked to MITRE's pages, without a local copy of the catalog.

---

## 4. Decisions

### D-1 — OSV and NVD together, not NVD alone

**Decision.** Look up advisories by a supported public identifier in OSV (for npm and pnpm, prefer
the GHSA, then a known CVE). The internal `npm-advisory:` ID is retained as audit evidence. When it is
the sole identifier, record OSV as `not applicable`. Deduplicate CVEs supplied by the tool or found
in OSV aliases before looking them up in NVD.
**Why.** NVD is keyed by CVE, and the audit tools often give none: pnpm gave no CVE for any of
`vuln-nextjs`'s 71 advisories, and two of its six critical Next.js advisories have no CVE at all.
OSV can resolve GHSA aliases to the CVEs NVD needs. NVD then adds CVE-specific scoring, details,
and references.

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
tool's label sets the band (`moderate` is `medium`). Each dependency scope uses one sortable
table, with critical and high first. The report explains the ordering, identifies the score that
placed each row, and shows every source's own score. `findings.json` records each advisory's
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

**Decision.** `run` and external-file `ingest --target` enrich unless `--offline` is given.
`ingest --raw` and `report` remain network-free under
[01 D-17](01-node.md#d-17--ingest-and-report-work-from-saved-evidence-and-never-run-a-tool).
`--sources osv,nvd,kev,epss` (the default is all four) chooses sources on the enriching commands.
`audit enrich --out <dir>` enriches or refreshes an existing run and rewrites `findings.json`,
`report.html` and `summary.md`. Keep a digested snapshot in `raw/enrichment.json` for exact
network-free replay, including failed and skipped source lookups. Refresh the replay snapshot
with the report while preserving the original tool evidence.
**Why.** A normal run produces the richer report automatically. Air-gapped CI can replay
saved evidence.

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
Use the [NVD CVE API 2.0](https://nvd.nist.gov/developers/vulnerabilities) with one validated CVE
per `GET /rest/json/cves/2.0?cveIds=<CVE-ID>`. Read the matching object under
`vulnerabilities[].cve`. A valid empty result or HTTP 404 is `not found`. A mismatched ID,
duplicate match, or malformed required data is `failed`. Optional fields such as `affected` and
non-CVSS metric entries such as `ssvcV203` can coexist with CVSS metrics and do not invalidate an
otherwise valid response.

**Why.** Live responses establish the actual envelope, optional fields, and source metadata that
the reader needs to preserve.

### D-8 — Fill missing fix targets from OSV or NVD

**Decision.** For each advisory in a package record's `fix.unresolved`, prefer the lowest explicit
OSV `fixed` release above the installed version that closes its applicable affected range. Use a
versioned range for the matching ecosystem and package. A Git commit can remain a fix reference.

When OSV supplies no applicable release, use an exact fixed release explicitly attributed to that
package and affected release line in the matching CVE description returned by NVD. Require a
single unambiguous release for the installed package, using explicit attribution such as
`fixed in version X`. Retain the CVE ID, release, and source field such as
`descriptions[lang=en].value` in the NVD detail. A patch link, an upper affected bound, and an
`unaffected` range are supporting evidence only. Missing or conflicting exact NVD statements,
unmatched products and unverified release lines leave the advisory unresolved. The
[NVD affected-product schema](https://csrc.nist.gov/schema/nvd/api/2.0/cve_affected_1.0.json)
defines version status. The [OSV schema](https://ossf.github.io/osv-schema/#affectedrangesevents-fields)
defines the explicit `fixed` event.

Recompute the record's `fix.target` using
[01 D-7](01-node.md#d-7--fix-target-and-change-size-only-when-exact), with the highest applicable
minimum and its change size. A resolved advisory leaves `fix.unresolved`. Indicate which source
set or raised the record target with `fix.source: "tool"`, `"osv"` or `"nvd"`. When sources
supply the same target, keep provenance in order of preference: tool, OSV, NVD. Keep the
per-advisory evidence and the original audit evidence.

**Why.** An explicitly identified release gives the Agent an actionable upgrade target. An NVD
fallback can fill gaps in OSV coverage and lets a reviewer verify the release in the CVE record.

### D-10 — Show the advisory's mechanism, affected functions and NVD link

**Decision.** Keep source evidence distinct and render it in each advisory's expanded report.

- **Vulnerability mechanism.** Keep the source explanation in `enrichment.osv.mechanism` and
  `enrichment.nvd[].mechanism` when available. Use OSV `details` (fall back to `summary`) and the
  matching CVE's English `descriptions[].value`. Store `text` and `source_field` inside each source
  object so the reader can trace the stated affected operation, cause, and consequence to the
  advisory or CVE. Treat the text as the source's description and retain only the detail it gives.
  A missing description leaves the field absent. CWE, CVSS and advisory titles remain separate.
- **Affected functions.** Copy structured symbols for the matching OSV package from
  `affected[].ecosystem_specific` or `affected[].database_specific` into
  `enrichment.osv.affected_symbols`. For NVD, read
  `affected[].affectedData[].programRoutines[].name` into
  `enrichment.nvd[].affected_symbols`. Match the NVD package by explicit package name and ecosystem
  collection identity. Require the affected entry to cover the installed release when its version
  range is known. Omit candidates when identity or applicability cannot be established. Retain
  the exact symbol name and source field. For an NVD entry retain its affected-data provider too.
  Use applicable structured evidence first. Otherwise accept a single literal identifier,
  including a qualified name, with explicit attribution in the description such as
  `the affected function NAME`. Require unambiguous wording and package applicability. Record
  the description's field as provenance. Ambiguous names stay in the description only. Show an
  affected-functions line only when a source identifies at least one applicable name.
- **NVD details page.** For each fetched record, store `enrichment.nvd[].url` as
  `https://nvd.nist.gov/vuln/detail/<CVE-ID>`, built from the validated matching ID. Render one
  direct link per distinct known CVE with its lookup status, including skipped and failed lookups. An advisory without a CVE has no NVD link.

The [NVD affected-product schema](https://csrc.nist.gov/schema/nvd/api/2.0/cve_affected_1.0.json)
defines optional `programRoutines`. A name from a title, module, file, patch, or unrelated product
alone is insufficient. Audit does no source-code inspection or reachability analysis.

**Why.** A reviewer needs the stated faulty operation and affected API to understand which calls
to inspect. Provenance lets the Agent use exact package-scoped names and preserves uncertainty
when an advisory names only a package. A direct CVE link gives the reader the NVD record.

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
| Mechanism, affected functions and NVD links (D-10) | Read the source explanation and named APIs before inspecting dependency use. Open the CVE's NVD record for details. |
| Fix target from OSV or NVD (D-8) | Check `fix.source` and the advisory's exact release evidence before planning an upgrade |
| Offline and cache (D-4, D-5) | Use `--offline` where advisory requests are unavailable; re-run `audit enrich` when the cache is older than a day |
| NVD key (INVARIANT 5, D-6) | Get a free key and set `NVD_API_KEY` in the Git-ignored `.env`; without it NVD lookups are about ten times slower. Links to the setup in `docs/audit/README.md` |

Add "Setup: NVD API key" to `docs/audit/README.md` as the single home for these steps: request the key, set
`NVD_API_KEY` in `.env`, load `.env` into the shell, and use a secret in CI. No other page repeats it.
**Why.** The series rule: every rule that shapes the findings is explained to users with what we
recommend and why. One home for the key setup keeps it from drifting.

---

### D-12 — Opt-in npm package freshness and Node.js support

**Decision.** `run` and external-file `ingest` accept `--package-freshness`. It checks the
distinct locked npm or pnpm package/version pairs for direct dependencies declared by selected
workspace manifests, including packages without advisories. Use the lockfile's recorded
declarations and resolutions. Repeat `--package-freshness-include NAME` to add specifically
named transitive packages present in the selected lockfile scope. The option requires
`--package-freshness` and uses the same registry eligibility checks. Vulnerability auditing continues to include transitive dependencies.
Results show installed release age, publisher deprecation, the latest non-deprecated stable update,
the date a newer release first became available, and whether it fits the declared range.
A stable update is overdue when it was first available at least 365 days before
the recorded evaluation date. Flag a locked release at least 365 days old, including when it
has no stable update. Separately record the latest dated npm release and its version, including
prereleases, and flag a known absence of releases within the same 365-day window. This flag
measures publishing cadence. Report missing publication data as unknown. Deprecation comes from the exact installed version's registry metadata.

Prefer pnpm's saved publication timestamp when present. Use canonical public tarball provenance from the lockfile and verified current registry
configuration for network eligibility. An integrity hash alone leaves the registry
indeterminate. Use one full metadata request per distinct eligible package name, across workspaces and versions, with at most four active
requests and a bounded response and timeout. Persist compact metadata under
`package-metadata.json` and reuse it for `--max-age` on replacement runs. Preserve the evaluated
findings in the digested raw replay snapshot. HTML shows a project-level summary and a sortable
release-age table. Show the locked version's publication date and the most recent package
publication date, and explain why rows with unverified registry provenance skipped npm metadata.
Advisory enrichment, remediation ranking and `--fail-on` remain independent.

Evaluate the project's `engines.node` minimum and literal Node runtime settings in version files,
Dockerfiles, and GitHub Actions using a pinned official Node.js release schedule. Flag a missing
minimum and a known EOL minimum or runtime line with file-level evidence. Build and CI declarations
are identified by their source. Indeterminate versions and missing vendor lifecycle evidence
remain unknown. The package registry has no general end-of-life field. Report EOL for Node.js
from its lifecycle source, and deprecation or overdue updates for npm packages using the
generic registry rule.

`--offline` retains local inventory and runtime checks without contacting npm. Raw ingest and
report stay network-free. A registry lookup failure remains an unknown metadata result and does
not change the advisory gate or project scan status.

**Why.** Release age, explicit deprecation, overdue updates and runtime lifecycle convey
different maintenance facts. Provenance makes the findings actionable without a per-library list.

## 5. Agent Implementation Rules

As [01 §5](01-node.md#5-agent-implementation-rules), with these changes:

- Branch `audit-02-enrichment` in the `audit-mvp` worktree. Scope verification:
  compare the implementation with its recorded base. Review the complete PR diff against the
  actual parent branch (`audit-01-node` while stacked, otherwise `stage`).
- Contributor Agents: after phases 1 and 2, up to four Sonnet agents may each write one source
  reader with its tests (`osv.go`, `nvd.go`, `kev.go`, `epss.go`). The Lead Agent owns `client.go`,
  `cache.go`, `enrich.go`, the model, the report and the CLI.
- Never print, log or write `NVD_API_KEY`. Tests use a fake key value and assert it appears only in
  the stub's received headers.
- Additional halt conditions:
  7. A source's live response differs from its captured fixture in a way the reader rejects.
  8. Any code path could send something other than an identifier, or reach a host outside
     INVARIANT 1.
  9. The NVD service answers 403. Stop and diagnose the authorization or service response without exposing the key.

---

## 6. Acceptance Criteria

- **AC1 — OSV.** From captured responses, the reader records aliases, description, CWE, CVSS vector,
  affected and fixed ranges for the advisory's package, and references by type, including `FIX`
  commits; a record that lists affected functions gives `affected_symbols` with its source field, and
  one that lists none leaves it absent (D-10). The mechanism retains its source field. A 404 is
  `not found`. An internal-only registry ID is never sent. Verified by `TestOSVReader` and
  `TestRequestsCarryOnlyIdentifiers`.
- **AC2 — NVD.** From captured responses, the reader records each CVSS version present with base
  score, severity, vector and source, analysis status, CWE, dates, the English description as
  `mechanism.text`, and
  references with their tags. The reader selects the matching CVE 2.0 object even with optional
  affected metadata and non-CVSS metrics. It saves the canonical detail URL and source-labelled
  mechanism. It keeps applicable structured routine names, accepts explicit affected names in
  prose when structured ones are absent, and excludes other package or version entries and
  ambiguous names. Empty results and 404 are `not found`. A mismatched response is `failed`.
  An advisory with no CVE is `not applicable`. Verified by `TestNVDReader` and
  `TestAffectedSymbolEvidence`.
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
  `TestFixFromAdvisorySources`.
- **AC11 — Report and summary.** Rows are ordered by D-3, and a table test covers its precedence:
  NVD 3.1 over 4.0 over OSV or tool CVSS over the tool's label, the band boundaries (8.9 is
  `high`, 9.0 is `critical`, 6.9 is `medium`, 7.0 is `high`), and the KEV, EPSS and name
  tie-breaks. Each dependency scope has one table with critical and high findings first. The
  `rank` in `findings.json` matches the row order. Expanded advisories and paths span all columns
  beneath their library row and stay with it when sorted. The summary row displays the record's
  recommended upgrade from D-8, or a candidate with the unresolved advisory count. The advisory
  prints its affected range on a separate line and keeps OSV and NVD detail in collapsed panels.
  Each NVD panel identifies the CVE, analysis status, and CWE in its summary. Named affected
  functions appear above the source panels with provenance inside the panels. Each enriched
  advisory shows its
  ordering score with its source, every source's severity, the CVSS vector in plain terms (attack vector, attack complexity, privileges, user
  interaction, scope, and confidentiality, integrity and availability impact), CWE links,
  source-labelled mechanism, named affected functions with provenance when available, one
  canonical NVD link per known CVE with lookup status, and tagged references.
  Include a multi-CVE case, a case without a CVE, and a case with descriptions but no affected
  function names. When available, it also shows a "Known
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
  the report, including source-described mechanisms, available affected symbols, and NVD links.
  The request counts per source are recorded. Verified by the run log's evidence entry.
- **AC13 — Clean and in scope.** As 01 AC13 and AC14.
- **AC14 — Fix fill recomputes the target.** A tool minimum of 1.2.0 and an applicable OSV fix
  of 1.4.0 yield target 1.4.0 with `fix.source: "osv"`. If a second unresolved advisory lacks an
  OSV release and its matching NVD description explicitly fixes the same package's affected line
  at 1.5.0, the target becomes 1.5.0 with `fix.source: "nvd"` and the saved CVE evidence. For the
  same advisory, prefer an applicable OSV release over the NVD fallback. Check that version bounds,
  patch links, ambiguous releases and mismatched products or release lines leave the advisory in
  `unresolved`. Verified by `TestFixFromAdvisorySources`.
- **AC15 — User documentation.** `docs/audit/rules.md` has the D-9 section with the three headings
  for each rule, and the NVD key setup appears only in `docs/audit/README.md`. Verified by the
  enrichment rows of 01's `TestRulesDocumented` and by the verifier reading both pages against D-1
  to D-11.

---

- **AC16 — Package freshness.** Stubbed npm and pnpm cases check inventory coverage, default direct-only registry requests,
  explicit transitive selection and publication and deprecation evidence, stable updates, direct ranges, the 365-day boundaries for old locked
  versions, overdue updates and last package publication, prerelease activity, and unknown values. The public registry receives at most one request per eligible name across projects.
  Offline, raw replay, cached and unverified-registry cases make no registry calls.
- **AC17 — Runtime lifecycle and display.** A pinned Node.js schedule detects missing engines,
  EOL minima, and literal EOL runtime settings. Report shows maintenance findings beside
  advisory results, with JSON and replay preserving the evidence.
- **AC18 — Live smoke checks.** Run the opt-in check on disposable copies of vuln-nextjs,
  vulnerable-node and NodeGoat. Verify both the HTML and JSON and record the results.

## 7. Test Strategy

Reference data, captured in phase 1 and committed under `audit/testdata/enrich/`:

- `osv/`: responses for the `vuln-nextjs` advisories, one record that lists affected functions
  (phase 1 picks one and notes it), plus `GHSA-35jh-r3h4-6jhm` (lodash, two fixed
  ranges across packages) and one 404.
- `nvd/`: responses for the CVEs those advisories carry, one with CVSS 3.1 and 4.0, one awaiting
  analysis, one empty result, and one 404. Include `CVE-2023-26136` for the description and
  optional metric shape and `CVE-2026-39823` for structured routines. Phase 1 records which fields
  each fixture contains. Include an explicit fixed-release statement and a range-only record for
  D-8. Use synthetic records for cross-package, version mismatch, and ambiguous prose cases.
- `kev/catalog.json`: the catalog as downloaded, trimmed to the entries the fixtures need plus a few
  others, with a note of the trim.
- `epss/`: responses for the fixture CVEs, including one batch request.
- Each capture's date and URL in the run log. These downloads are free public requests.

Unit tests use in-process transport stubs or local `httptest.Server` instances. The request-boundary
test records the production URLs before routing them to its local stub. Unit tests make no live
external requests. Tests: `TestOSVReader`, `TestNVDReader`, `TestKEVReader`, `TestEPSSReader`,
`TestRequestsCarryOnlyIdentifiers`, `TestOffline`, `TestNVDPacing`, `TestRetryRule`,
`TestNVDKeyNeverWritten`, `TestEnrichCache`, `TestEnrichmentKeepsToolFacts`, `TestFixFromAdvisorySources`,
`TestEnrichedGolden`, `TestAffectedSymbolEvidence`, `TestSeverityOrder`, and the enrichment rows of 01's `TestRulesDocumented`.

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

**Phase 1: Captures.** Fetch live §7 responses on the owner's machine, including keyed requests to
NVD. Load the ignored `.env` into the capture process environment using the documented local
setup. Record dates, URLs and each source's response shape. Keep the key out of all evidence. Halt on anything §4 did not expect.

**Phase 2: Client and cache.** `client.go` (hosts allow-list, pacing, retries, timeouts, User-Agent,
key header) and `cache.go`, with `TestNVDPacing`, `TestRetryRule`, `TestNVDKeyNeverWritten`,
`TestEnrichCache`.

**Phase 3: Readers**, in parallel: OSV, NVD, KEV, EPSS, each with its test.

**Phase 4: Enrichment step and model.** `enrich.go` fills each advisory; `TestEnrichmentKeepsToolFacts`,
`TestFixFromAdvisorySources`, `TestRequestsCarryOnlyIdentifiers`, `TestOffline`.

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

The source detail types also carry the optional `mechanism: {text, source_field}` and
`affected_symbols: [{name, source_field, provider?}]` from D-10. `NVDDetail` carries `cve` and
`url` per fetched record and optional `fixed_release: {version, source_field}` for its D-8 evidence.
Sort distinct CVEs and symbol evidence deterministically. The remaining
detail types follow §6. JSON tags use lower-case `snake_case`. The golden
file and `docs/audit/findings-schema.md` are the contract once written. The fields are additive, so
the schema stays `zazzles.audit/v1`.

---

## 9. Definition Of Done

As [01 §9](01-node.md#9-definition-of-done), with AC1–AC18 of this specification and the AC12 and AC18 live
check recorded.

---

## 10. Open Questions

- **OQ-1** — Resolved 2026-11-28: include KEV and EPSS as advisory details when available; CVSS
  severity is the primary measure (D-2, D-3).
- **OQ-2** — Resolved 2026-11-29: enrichment is on by default for `audit run` and external-file
  `audit ingest --target`. `--offline` skips advisory calls. Package-manager registry requests
  retain their 01 behavior (D-4 and INVARIANT 2).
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

Apply the recorded OQ resolutions. Advisory requests go only to the four advisory hosts in
INVARIANT 1 and carry only identifiers. The opt-in D-12 check may request eligible package
names from the public npm registry. Never print, log or write NVD_API_KEY. Unit tests never
reach the external network.
Follow §5 halt conditions. Finish with the DoD and a verifier:

"Verify Dependency Audit 02 in audit-mvp. Read 02-enrichment.md, 01-node.md and the run log. Run each
AC's test or command. Read every HTTP call site and confirm INVARIANTs 1, 2 and 5. Read the
enrichment section of docs/audit/rules.md against D-1 to D-11. Check the implementation
and parent-branch scope diffs against §3. Do not modify anything. Return PASS or FAIL per AC with evidence."

Prepare a draft PR into stage, or into audit-01-node while stacked. Do not merge.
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


### 2026-11-29 — Mechanism, affected functions, and direct NVD links

**Source.** Deliverable Owner review and live NVD CVE API 2.0 shape check.

**Changed Sections.** §0, §1.f, §2, D-1, D-4, D-7, D-9, D-10, §5, AC1, AC2, AC11, AC12,
AC15, §§7–8 and §12.

**Rationale.** The Agent and human reviewer need the source's account of the vulnerability, the
affected functions it actually names, and a direct NVD record link. NVD descriptions and optional
structured affected-product data provide different kinds of evidence.

**Summary.** Specify source-attributed mechanism text, package-scoped named functions and canonical
CVE links. Pin the reader to CVE API 2.0. Preserve 01's network-free replay and clarify stacked
scope verification. These specification edits are reviewed with 01. Enrichment implementation
remains in its own layer.

**Verification Impact.** Capture positive and missing-symbol responses and cover the link,
provenance, applicability, and missing-evidence behavior in reader tests and report goldens.


### 2026-11-29 — Exact NVD fix releases as a fallback

**Source.** Deliverable Owner steering.

**Changed Sections.** D-8, D-9, AC10, AC14, §§7–8.

**Summary.** Use an applicable exact OSV fix release first. An explicit and unambiguous NVD
fixed-release statement for the matching affected package and release line can fill an unresolved
target, with separate CVE provenance.

**Verification Impact.** Cover both sources, precedence, provenance, and insufficient NVD
version evidence in the fix-fill test.

### 2026-11-29 — Default enrichment and live NVD verification

**Source.** Deliverable Owner steering.

**Changed Sections.** §0, §1.f, INVARIANT 2, §3, D-4 and §§7–10.

**Rationale.** The owner wants advisory lookups in a normal run and live NVD evidence for testing.
Package managers need their usual registry access to detect vulnerabilities in a fresh run.

**Summary.** Enable enrichment by default. Use `--offline` to skip advisory calls, and use saved
evidence for zero-network replay. Require keyed live NVD requests during capture and acceptance.
The key is configured through the local environment and excluded from package-manager child
processes. Unit tests use stubs.

**Verification Impact.** AC6 covers disabled advisory transport and offline report messaging.
Phase 1 and AC12 require real NVD requests with the configured key and record only request evidence.

### 2026-11-29 — Sortable scope tables and full-width advisory details

**Source.** Deliverable Owner review of the live HTML report.

**Changed Sections.** D-3 and AC11.

**Summary.** Use a single severity-ordered table per scope. Expand each library's advisories and
paths beneath its summary row across the full table width. Keep the expanded content attached to
its library during sorting and support opening it with the keyboard.

**Verification Impact.** Check full-width HTML structure, desktop and narrow browser layout, and
keyboard and sorting behavior. Redraw the saved sample reports.

### 2026-11-29 — Compact advisory details and visible upgrade targets

**Source.** Deliverable Owner review of the live HTML report.

**Changed Sections.** AC11.

**Summary.** Put affected ranges on their own line, show the tool's severity once per advisory,
and collapse OSV evidence by default. Use the existing per-record fix target in the library
row and show unresolved findings beside any partial target.

**Verification Impact.** Exercise the report markup and Chrome interactions, regenerate HTML
goldens, and redraw the saved reports from their findings.

### 2026-11-29 — Collapsible NVD evidence and visible affected functions

**Source.** Deliverable Owner review of the live HTML report.

**Changed Sections.** AC11.

**Summary.** Collapse NVD evidence under a summary with its CVE, analysis status, and CWE.
Show explicitly named affected functions above the source disclosures. Capitalize advisory
severity and omit the repeated upgrade wording from a complete target.

**Verification Impact.** Verify the collapsed source controls and visible metadata in HTML,
including an advisory with structured function evidence. Redraw the saved reports.

### 2026-11-29 — Omit empty affected-function lines

**Source.** Deliverable Owner review of the HTML report.

**Changed Sections.** D-10 and AC11.

**Summary.** Show affected functions only when an advisory source supplies an applicable name.

**Verification Impact.** Verify that the named-symbol example still shows its functions and
that advisories without named symbols omit the line. Regenerate and redraw HTML reports.

### 2026-11-29 — Opt-in package freshness and Node.js lifecycle

**Source.** Deliverable Owner approved extending this slice.

**Changed Sections.** INVARIANTs 1–2, §3, D-12, AC16–AC18 and §9.

**Summary.** Audit the full locked dependency inventory with opt-in npm metadata and offline
Node.js lifecycle evidence. Record stable update age, deprecation, applicable version ranges,
and runtime EOL. The explicit npm lookup has its own host and data boundary.

**Verification Impact.** Add offline and stubbed registry tests, then verify three live sample
reports and the saved JSON before updating the draft.

### 2026-11-29 — Highlight old versions and slow release cadence

**Source.** Deliverable Owner requested a one-year maintenance threshold.

**Changed Sections.** D-12 and AC16.

**Summary.** Flag locked versions and packages with no recent npm release at 365 days.
Report the most recent package publication separately from the locked version's date and
the latest stable upgrade. Explain skipped public registry metadata in HTML.

**Verification Impact.** Cover prerelease activity, the age boundary, and unknown provenance
with stubbed metadata. Inspect the pnpm sample against public npm release dates.

### 2026-11-29 — Focus maintenance on direct dependencies

**Source.** Deliverable Owner requested a report focused on dependencies the project can update.

**Changed Sections.** D-12 and AC16.

**Summary.** Limit new package maintenance rows and npm metadata requests to direct dependencies
in the selected lockfile scope. Keep the selected table layout, with the locked publication date
and release age in their own columns and the latest publication in maintenance evidence.

**Verification Impact.** Verify direct-only requests with stubbed metadata and inspect both
publication dates in the regenerated sample reports. Replay retains previously saved inventories.

### 2026-11-29 — Include selected transitive packages in maintenance results

**Source.** Deliverable Owner requested publication evidence for specific transitive packages.

**Changed Sections.** D-12 and AC16.

**Summary.** Add repeatable `--package-freshness-include NAME` to include a named locked
transitive package in HTML and JSON. Direct dependencies remain the default.

**Verification Impact.** Check scoped selection, exact locked and last-published dates, and
that a name absent from the lockfile makes no request. Inspect the scoped package in the pnpm sample.

### 2026-11-29 — Document dependency coverage and upgrade guidance

**Source.** Deliverable Owner requested user-facing guidance and a review of the Python and PHP
specifications.

**Changed Sections.** §3.

**Summary.** Document direct declarations as the basis for maintenance guidance and resolved
versions as the basis for vulnerability coverage. Publish the current Node.js capability in the
READMEs and carry the distinction into the planned ecosystem guides.

**Verification Impact.** Run documentation and schema checks and verify current and planned
ecosystems are accurately described.

### 2026-11-29 — Hand off transitive remediation to Zazzles Agent

**Source.** Deliverable Owner asked for the transitive upgrade workflow in the Agent plan.

**Changed Sections.** §3 and the Agent planning reference.

**Summary.** Plan transitive fixes from Audit's paths and the matching workspace manifests.
Verify parent upgrades with a new Audit run on the updated lockfile.

**Verification Impact.** Review the Agent plan against the path schema, including capped paths
and multiple direct parents. Implementation and fixtures belong to the Agent deliverable.

### 2026-12-23 — Read `last_affected` as the end of a range

**Source.** Deliverable Owner accepted the change after two remediation runs. PyJWT got no target and its
comparison stayed undecided, although OSV ends the range of CVE-2025-45768 at 2.10.1. The CVE record names no
package; the record of the alias PYSEC-2025-183 does. Branch `audit-last-affected` into `stage`.

**Changed Sections.** OSV lookups, fixes, and the Python predicate of [Audit 15](15-bundle-comparison.md).

**Summary.**

- When the OSV record of an advisory names no fixed release for the installed version, Audit reads the record of
  every alias and adds its entries for the package. Each added entry names its record. If one lookup fails, or an
  alias is withdrawn or has an ID that Audit cannot look up (also a `MAL-` ID that only the tool names), none is
  added and the advisory stays undecided. Bitnami (`BIT-`) records name only Bitnami packages and are not read.
  Other advisories cost no further request.
- An advisory without a fixed release leaves `fix.unresolved` when the target is outside every range of every
  record and above a `last_affected`. `fix.above_last_affected` holds the ID and that version, and the report
  says "above the last affected version 2.10.1". The version rules are those of the ecosystem.
- The advisory stays undecided when no range of the entries holds the installed version that the audit tool reports,
  or when a range of the tool holds the target. Prereleases are ordered within the tool's range, as npm audit does.
  Only pip-audit gives no range; for another tool a missing or unreadable range also leaves the advisory
  undecided. Commits or a list of versions alone are no range.
- The tool's range is what all its records say about the advisory: also a record of an alias, of another installed
  version of the package, one that `findings.json` leaves out or shortens, or one that a Composer project ignores.
  `findings.json` does not hold all of this. So a later `audit enrich` reads the ranges from the raw evidence, and
  without it settles nothing, except for pip-audit.
- `audit compare` uses the same entries when pip-audit names no fixed release above the installed version. For
  OSV-Scanner in a Python project the predicate stays unsupported, because `findings.json` does not hold its range.
  The tools of the other ecosystems already report a range with its end.
- A missing or undecided range, a range without an end, commits alone and a bare list of versions settle nothing.
- The recommendation evaluator does not change; it already read `last_affected` and now gets the entries.

**Verification Impact.** `TestAboveLastAffected` (all ecosystems, prereleases, several ranges and records),
`TestLastAffectedEndsRange` (recorded OSV answers; target, group, report, comparison, and a failed lookup),
`TestReadAliases` (which records are read), `TestSettleLastAffectedEvidence` (evidence that contradicts the tool),
`TestEnrichKeepsToolRange` and `TestEnrichKeepsYarnRange` (OSV-Scanner's range, also missing or unreadable, in a run
and a later enrich), `TestToolRangesOfEveryRecord` (all records of each tool), `TestToolRangesInAnyOrder`,
`TestKeepToolRangesOfEveryCopy`, `TestOSVRangesHold` (lists of versions) and
`TestComparePythonRange` (when the comparison uses the OSV range).
