# Advisory sources

[Dependency Audit](README.md) · [Enrichment rules](reference/rules/advisories.md#advisory-enrichment)

[Network activity](#network-activity) · [Advisory lookups](#advisory-lookups) · [Shared cache](#shared-cache) · [NVD key](#setup-nvd-api-key) · [GitHub token](#setup-github-token) · [npm metadata](#optional-npm-package-metadata)

## Network activity

| Operation | What can leave the machine |
|---|---|
| Live detection | [Native tools](how-it-works.md#what-leaves-the-machine) can send package information to their registries or advisory services, including during `run --offline`. For a Maven project, the names and versions of its packages also go to Maven Central. For a supplied Java inventory, the names of its vulnerable packages go there. |
| Enrichment on `run`, external-file `ingest` or `enrich` | Public advisory identifiers as listed below. `--offline` suppresses advisory requests but can use eligible cache entries. |
| `--publisher-advisories` | [Public package and repository names](reference/rules/advisories.md#publishers-own-advisories) go to `api.deps.dev`, the npm registry, PyPI and `api.github.com`. `--offline` uses saved answers only. The publishers of Maven packages are not asked yet. |
| `--package-freshness` | Eligible public names go to the npm registry. |
| `--remediation-facts` | Lookups of eligible public packages on npm, PyPI and Packagist. For Composer this is [each locked public package](reference/rules/ecosystems.md#abandoned-packages). With OSV selected, [package advisory queries](reference/rules/candidates.md#every-published-advisory) can supplement installed findings. For Python, one more PyPI request [for each recommended release](reference/rules/ecosystems.md#pins-that-have-to-move), at most 100 in a run. |
| `--inspect-artifacts` | With recommendations enabled, [archive inspection](reference/rules/planning.md#archive-inspection) can download published archives. |
| `report`, `ingest --raw`, `query` or `compare` | These use saved evidence without contacting the network. |

## Advisory lookups

Audit looks up the advisory identifiers reported by the package manager. OSV supplies aliases
that can connect a GitHub advisory to one or more CVEs. Each source keeps its own evidence in
[the findings file](findings-schema.md#enrichment-and-ordering).

| Source | Lookup | Report evidence |
| --- | --- | --- |
| [OSV ↗](https://osv.dev/) | One public advisory ID, preferring GHSA for npm and pnpm. When that record names no fixed release for the installed version, also the ID of each alias. With `--remediation-facts`, Audit reads the [advisory lists of the affected packages](reference/rules/candidates.md#every-published-advisory) first and looks up by ID only what no list holds. With `--no-cache` or `--max-age 0` it looks up every ID | Aliases, source description, affected package ranges and named functions, CVSS vectors, CWE IDs, and typed references |
| [NIST NVD ↗](https://nvd.nist.gov/) | One CVE in the CVE API 2.0 query | CVSS versions, scores and vectors with scoring provenance, analysis status, dates, CWE IDs, English description, affected routines, and tagged references |
| [CISA KEV ↗](https://www.cisa.gov/known-exploited-vulnerabilities-catalog) | One catalog download matched locally | Known exploitation, date added, remediation due date, ransomware use, and required action |
| [FIRST EPSS ↗](https://www.first.org/epss/) | Up to 100 CVEs per request | Estimated probability of exploitation in the next 30 days, percentile, and score date |

Audit's advisory HTTPS requests go to `api.osv.dev`, `services.nvd.nist.gov`, `www.cisa.gov`, and
`api.first.org`. Only the identifiers in the table are sent. The KEV request carries no identifier.
Reference links and NVD detail links are for readers to open. Package-manager commands keep their
usual registry behavior.

OSV and EPSS use up to four concurrent requests per source. NVD uses at most five requests every
rolling 30 seconds without a key and 50 with one. The [NVD API key setup](#setup-nvd-api-key)
covers local and CI use. The advisory client times out each request after 30 seconds and retries
transient transport failures and HTTP 408, 429, 500, 502, 503 and 504 up to three times. It honors
`Retry-After`. An unsuccessful lookup appears in the source status and, on failure, the limits.

Normal runs and external-file ingest enrich advisories by default. The scope tables
sort by [severity](reference/rules/advisories.md#cvss-ordering-and-the-ci-gate), critical and high first.
Use `--sources osv,nvd` to select sources. To refresh a saved bundle, use the first
command to reuse eligible responses or the second to request new ones.

```bash
./bin/audit enrich --out ./audit-results
./bin/audit enrich --out ./audit-results --max-age 0
```

## Shared cache

`run`, `ingest` and `enrich` keep advisory and registry responses in a shared cache outside the
run folder, so a second audit in a fresh output directory reuses what an earlier audit fetched.
The cache lives in `ZAZZLES_AUDIT_CACHE` when it is set, otherwise in `zazzles/audit` under the
user cache directory (`~/Library/Caches` on macOS, `$XDG_CACHE_HOME` or `~/.cache` on Linux).
Pass `--cache-dir DIR` to choose another directory. It must be outside `--target` and `--out`.
Pass `--no-cache` to neither read nor write it.

| Source | Default age limit |
| --- | --- |
| OSV, EPSS, KEV, registry documents | 24 hours |
| NVD | 168 hours |
| What a released Python package needs, read from its files on PyPI | None. The answer stands under the SHA-256 of the file, which cannot change |

An explicit `--max-age` applies to every source, and `--max-age 0` fetches everything again.
For these lookups, `--offline` makes no request but still uses cache entries inside their limits. Lookups the cache
answers get the status `cached` and the rest `skipped`. `--offline --no-cache` skips the shared cache.
The cache never holds the NVD key, a credential, or a response from a registry that needs one.
Concurrent audits can share it. Nothing expires it, so delete the directory at any time to
reclaim space. `raw/run.json` records requests and cache hits for each source, without the path.

## Setup: NVD API key

1. [Request a free NVD API key ↗](https://nvd.nist.gov/developers/request-an-api-key).
2. Set `NVD_API_KEY` in the Git-ignored `.env` at the Zazzles checkout.
3. Load the environment into your shell or run the command from the checkout with
   `direnv exec . ./bin/audit run --target "$TARGET" --out ./audit-results`.
4. In CI, set `NVD_API_KEY` from the workflow's secret store.

Audit sends the key in the NVD request header. An empty value enables the keyless rate limit.
Without a key NVD allows 5 requests per 30 seconds, so 60 CVEs take about 6 minutes. When a run
needs more than 10 NVD lookups that the shared cache cannot answer and no key is set, Audit
prints one line with the estimate, `ceil(lookups / 5) * 30` seconds, before it starts. Set the key,
or pass `--sources osv,kev,epss` to skip NVD. NVD entries stay in the shared cache for 168 hours, so
a later audit that week repeats only the lookups for new CVEs. `cache.sources` in
`raw/run.json` records `keyed` for NVD.

## Setup: GitHub token

`--publisher-advisories` asks `api.github.com`, which answers 60 requests an hour without a token and
5,000 with one. The token is optional and needs no permission. Audit reads it only from
`ZAZZLES_AUDIT_GITHUB_TOKEN`. The install guide has the
[full setup](../agent/installing.md#optional-a-github-token-for-publisher-advisories): create it, save
it, check it without printing it, renew it, remove it, and CI.

## Optional npm package metadata

`--package-freshness` uses a separate HTTPS GET to `registry.npmjs.org` for each eligible npm
package name, deduplicated across versions and projects. It uses the registry's published
release dates and deprecation markers. The request includes the name and ordinary HTTP
metadata. It has no credentials and follows no redirects. Local packages and names with
private or unverified registry provenance are skipped. In a pnpm lockfile, an integrity
hash without a public tarball URL leaves its registry unverified. A pnpm entry with a recorded
publication date can supply the installed release date locally. To retain registry evidence when
generating pnpm lockfiles, enable [`lockfileIncludeTarballUrl` ↗](https://pnpm.io/settings#lockfileincludetarballurl).

Freshness and candidate capture share one registry client, so a run requests each
registry document at most once. Offline metadata lookups can use eligible cached
responses. See [dependency maintenance rules](reference/rules/maintenance.md#dependency-maintenance).
