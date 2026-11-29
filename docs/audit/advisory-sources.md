# Advisory sources

[Dependency Audit](README.md) · [Audit rules](rules.md#advisory-enrichment)

Audit looks up the advisory identifiers reported by the package manager. OSV supplies aliases
that can connect a GitHub advisory to one or more CVEs. Each source keeps its own evidence in
[the findings file](findings-schema.md#enrichment-and-ordering).

| Source | Lookup | Report evidence |
| --- | --- | --- |
| [OSV](https://osv.dev/) | One public advisory ID, preferring GHSA for npm and pnpm | Aliases, source description, affected package ranges and named functions, CVSS vectors, CWE IDs, and typed references |
| [NIST NVD](https://nvd.nist.gov/) | One CVE in the CVE API 2.0 query | CVSS versions, scores and vectors with scoring provenance, analysis status, dates, CWE IDs, English description, affected routines, and tagged references |
| [CISA KEV](https://www.cisa.gov/known-exploited-vulnerabilities-catalog) | One catalog download matched locally | Known exploitation, date added, remediation due date, ransomware use, and required action |
| [FIRST EPSS](https://www.first.org/epss/) | Up to 100 CVEs per request | Estimated probability of exploitation in the next 30 days, percentile, and score date |

Audit's advisory HTTPS requests go to `api.osv.dev`, `services.nvd.nist.gov`, `www.cisa.gov`, and
`api.first.org`. Only the identifiers in the table are sent. The KEV request carries no identifier.
Reference links and NVD detail links are for readers to open. Package-manager commands keep their
usual registry behavior.

OSV and EPSS use up to four concurrent requests per source. NVD uses at most five requests every
rolling 30 seconds without a key and 50 with one. The [NVD API key setup](README.md#setup-nvd-api-key)
covers local and CI use. The advisory client times out each request after 30 seconds and retries
transient transport failures and HTTP 408, 429, 500, 502, 503 and 504 up to three times. It honors
`Retry-After`. An unsuccessful lookup appears in the source status and, on failure, the limits.

Response evidence is cached under `advisories/` in the output folder. Use
`audit enrich --out <dir>` to refresh the reports from the cache or fetch answers that expired.
The default maximum age is 24 hours. Set `--max-age 0` to fetch fresh answers immediately.
Use `--sources osv,nvd` to select sources or `--offline` to skip advisory requests. For a report
without any network or package-manager calls, redraw saved findings with `audit report` or
replay saved run evidence with `audit ingest --raw`.

## Optional npm package metadata

`--package-freshness` uses a separate HTTPS GET to `registry.npmjs.org` for each eligible npm
package name, deduplicated across versions and projects. It uses the registry's published
release dates and deprecation markers. The request includes the name and ordinary HTTP
metadata. It has no credentials and follows no redirects. Local packages and names with
private or unverified registry provenance are skipped. In a pnpm lockfile, an integrity
hash without a public tarball URL leaves its registry unverified. A pnpm entry with a recorded
publication date can supply the installed release date locally. To retain registry evidence when
generating pnpm lockfiles, enable [`lockfileIncludeTarballUrl`](https://pnpm.io/settings#lockfileincludetarballurl).

The run's `package-metadata.json` caches compact release facts for reuse with `--replace`.
The same `--max-age` setting controls reuse. `--offline` disables the metadata requests.
See [Dependency maintenance rules](rules.md#dependency-maintenance) for the status rules.
