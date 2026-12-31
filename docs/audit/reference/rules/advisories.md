# Advisory enrichment rules

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

## Advisory enrichment

[Four public advisory sources](#four-public-advisory-sources) · [Publishers' own advisories](#publishers-own-advisories) · [Source provenance](#source-provenance) · [CVSS ordering and the CI gate](#cvss-ordering-and-the-ci-gate) · [Known exploitation and EPSS](#known-exploitation-and-epss) · [Missing advisory evidence](#missing-advisory-evidence) · [Mechanisms, functions, and NVD links](#mechanisms-functions-and-nvd-links) · [Exact fixed releases](#exact-fixed-releases) · [Offline and cached results](#offline-and-cached-results) · [NVD access and retries](#nvd-access-and-retries)

### Four public advisory sources

OSV resolves public advisory IDs and supplies aliases. NVD, KEV, and EPSS use the CVEs. For these enrichment requests, only
the identifiers leave Audit, and KEV is matched locally. Internal registry IDs stay in the
tool evidence. See [Advisory sources](../../advisory-sources.md) and the
[findings schema](../../findings-schema.md#enrichment-and-ordering).

**What we recommend.** Leave enrichment enabled for normal runs.

**Why.** The tools often provide a GitHub advisory without a CVE. OSV can connect it to the other sources
without sending target files, package names, or versions. A project in which the detection
tool found no advisory sends no identifier, so the run conditions state each source as `none to
look up: no advisories found`, which does not limit trust; `no captured advisory lookups` remains
for a project that was not audited or whose lookups were not recorded.

### Publishers' own advisories

The people who publish a package often announce a security problem in their own GitHub repository
first. The public databases can list it days later, or never. An audit in between says that the
package has no known advisory.

With `--publisher-advisories`, Audit asks the repository behind every installed public package,
direct and transitive, for its published advisories. It covers npm, pnpm, Yarn, Python and PHP.

**Example.** A project has `urllib3` 2.8.0. The audit tool reports nothing. The `urllib3` repository
lists a high advisory for 2.8.0 that 2.8.1 fixes. Audit adds the finding, marks it `publisher only`
with a link to the publisher's page, and names 2.8.1 as the fix. It counts for `--fail-on` like any
other finding.

The report marks each such advisory. The digest and the summary mark the ones they list, and count the rest:

| Mark | Meaning |
|---|---|
| `publisher only` | OSV does not have this advisory |
| `from the publisher` | OSV has it too, but the audit tool did not report it for this version |
| `from the publisher, not compared with OSV` | OSV was not asked or did not answer |

The verdict and the run conditions say how far the check came:

| State | Meaning |
|---|---|
| Complete | Every installed package was checked and every advisory could be decided |
| Not complete | Some were checked. The rest is listed with a reason |
| Stopped by GitHub's rate limit, or by the npm registry's | A later run goes on from the shared cache |
| Failed | The network was allowed, but no package could be checked |
| Offline | `--offline`, and at least one package had no saved answer |
| Nobody to ask | No installed package is proven to come from a public registry. This is no failure |
| Not checked | The flag was not used, or the results are from before the check existed |

**When a server limits the requests.** The report names the server: the npm registry, GitHub or both.
Audit then asks that server no more, but first finishes every package that it can still check. If every
such server said how long to wait (HTTP 429 with `Retry-After`) and the longest wait ends within the
three minutes that the check can take, Audit waits once and asks for the packages that are still open.
Otherwise, the line at the end of the check names the wait in minutes when a server stated one. Run
Audit again after it.

**When GitHub refuses the token.** An expired or wrong `ZAZZLES_AUDIT_GITHUB_TOKEN` gets HTTP 401,
also for a public repository. That is worse than no token, because GitHub then answers no request; only
saved answers count. Audit
says that GitHub refused the token, at the end of the run and in the digest, the summary and the HTML
report, and asks GitHub no more. Renew the token or unset the variable, then run Audit again. HTTP 403
or 451 for one repository is a different case: GitHub gave no access to that repository.

**Comparing counts.** The verdict says "This check stopped early" when a package was left open by the
rate limit, a failed lookup, a refused token or a missing saved answer. A failure that every run
repeats, such as an answer that Audit cannot read, does not count. Another run can get further, so
do not compare the counts of this audit with the counts of another audit. Packages that are left open
for a lasting reason, such as a repository that is not on GitHub, are the same in every run and do not
bring this sentence.

**"Not checked" is not "none".** A package without a check can have an advisory that nobody showed you.
*Coverage and limits* in `report.html` names every such package with its reason, and what a complete
check can still miss. A package that an upgrade newly brings in was not checked either, so run Audit again
after the upgrade. *Undecided* means that the publisher's text does not settle whether your
version is affected.

Audit does not recommend a release that a publisher's advisory covers. One case stays: when the audit
tool's own fix is an upgrade of a parent package, that version is shown with the advisories it
leaves open.

**What leaves the machine.** Public package names go to `pypi.org`, or to `api.deps.dev` and
`registry.npmjs.org`, to find the repository. For npm packages, Audit asks
[deps.dev ↗](https://docs.deps.dev/api/v3/), a free service of Google that needs no key, because npm limits
the requests of a large project. It uses the source link of the newest version, as an old version can
name a project that the package has left. Audit asks npm when deps.dev has no link to GitHub or does not
answer, and for whatever is open after the first minute. With `--remediation-facts` or `--package-freshness`, Audit reads the full npm documents that
those need first and takes the repository from them, so npm is asked once for each of these packages.
Public repository names, and for some packages the public package name, go to
`api.github.com`. This check sends no installed versions, no private names, none of your code and not your
project's name. A package that is not proven public is never asked about.
When one requirements file of a Python project names another index, none of that project's packages are.
With `--scope prod`, Audit does not read development requirements files. If only such a file names your
private index, use the default scope, or run without the flag.

**What we recommend.** Use the flag when you plan updates, and again after them. Read the undecided
advisories yourself. For more than about 60 repositories,
[set up `ZAZZLES_AUDIT_GITHUB_TOKEN`](../../../agent/installing.md#optional-a-github-token-for-publisher-advisories),
a GitHub token without any permission: GitHub answers 60 requests an hour without a token and 5,000 with one.

**Why.** The publisher knows first. Naming what was not checked keeps a short list from looking like a
clean one.

### Source provenance

Audit keeps advisory-source evidence beside the audit tool's fields. Each source's severity, vector,
and references appear with their provenance. The ordering score comes from one source.

**What we recommend.** When labels disagree, use the ordering source to understand the row's position and open the
source details to compare their evidence.

**Why.** Different sources may score the same issue differently. Keeping each answer visible preserves
the evidence behind each point of view.

### CVSS ordering and the CI gate

Audit uses NVD CVSS 3.1, then NVD 4.0, then an available OSV or tool score, then the tool's severity
label. Each scope table lists critical and high findings first. Within a band, higher scores
come first. KEV membership, higher EPSS, and package name break ties. A library takes its highest
advisory and receives a `rank`. With a score, `--fail-on` compares the CVSS band, mapping medium
to the flag's `moderate` value. An [offline run](#offline-and-cached-results) can still use
[cached scores](../../findings-schema.md#enrichment-and-ordering). When an advisory
has no usable score, Audit falls back to its tool label. Unknown severity meets every threshold.

**What we recommend.** Work critical then high findings in report order. Use the saved `rank` when scheduling fixes
with Remediation Skills.

**Why.** The report and CI use the same severity evidence. The ordering makes ties predictable without
combining different kinds of scores.

### Known exploitation and EPSS

Audit shows CISA's KEV date added, due date, known ransomware use, and required action for listed CVEs.
EPSS provides the estimated 30-day exploitation probability, percentile, and score date.

**What we recommend.** Among equal scores, address KEV-listed vulnerabilities first. Meet CISA's due date where your
policy follows it.

**Why.** Observed exploitation helps prioritize issues with similar severity. EPSS adds a separate
probability estimate.

### Missing advisory evidence

Audit records fetched, inapplicable, skipped, missing, or failed answers by source. Failures appear
in limits and the summary. The bulk KEV lookup can establish that a CVE is unlisted.

**What we recommend.** Treat failed or missing answers as unknown. Use `audit enrich` after recovering service access.

**Why.** An unsuccessful lookup leaves the tool's vulnerability evidence in place and cannot establish
whether a detail would have been present at the source.

### Mechanisms, functions, and NVD links

Audit shows the source description, the names explicitly tied to an affected package and release
where available, and one NVD page link per known CVE. Each mechanism and symbol includes where
the source named it.

**What we recommend.** Read those descriptions and named functions before inspecting dependency use. Open the CVE's NVD
record to check its details and references.

**Why.** The description explains the vulnerability in the source's terms. Named APIs give you specific
calls to inspect in the application.

### Exact fixed releases

Audit fills an unresolved fix from a matching OSV range with an explicit fixed release. A matching NVD
record can supply a single exact fixed release for the affected line if OSV has none. Audit then
recomputes the library target from the highest minimum and saves its provenance.

**What we recommend.** Check `fix.source` and the advisory's version evidence before planning an upgrade.

**Why.** A patch or affected-version bound can help explain an issue, while an exact applicable release
is required for an actionable upgrade target.

### Last affected version

Some advisories name no fixed release, only the last version that is affected. Audit then reads the OSV
record of the advisory and of every alias. A release above that last version is outside the advisory. The same
rule holds for every ecosystem and for `audit compare`.

Example: PyJWT 2.1.0 has CVE-2025-45768. No record names a fix, but the record of its alias ends the
range at 2.10.1. The target 2.15.0 settles it, and the report says: "2.15.0 is above the last affected
version 2.10.1".

The advisory stays unresolved when a range has no end, when an alias cannot be read or is withdrawn, when a
range leaves out the installed version, or when the audit tool itself reports the target as affected. An audit
tool other than pip-audit must also give a range that Audit can read, in all its records of the advisory. A
later `audit enrich` reads these records under `raw/`. Without them it settles no advisory of such a tool.
`audit compare` does not decide such an advisory when OSV-Scanner audited a Python project.

**What we recommend.** Read what the advisory is about. When the weakness lies in how the application uses the package, such as
a key that is too short, a newer version alone does not remove it. Check the application's own setting too.

**Why.** Without this rule such an advisory stays open after a complete upgrade. With a looser rule, a missing
record could hide a version that is still affected.

### Offline and cached results

Audit reuses responses from the [shared cache](../../advisory-sources.md#shared-cache) outside the output directory:
24 hours for OSV, EPSS, KEV and registry documents and 168 hours for NVD, or an explicit
`--max-age` for every source. With `--offline`, Audit makes no advisory requests.
Individual lookups are `cached` when the cache answers and `skipped` otherwise.

Check [`advisory_details`](../../findings-schema.md#enrichment-and-ordering) for
the run as a whole. Audit records `cached` when the cache answers all lookups,
`partial` when it answers some and `offline` when it answers none. `--offline --no-cache` skips shared responses.

`audit report` redraws findings, and `audit ingest --raw`
replays tool evidence without a network or the cache. A fresh package-manager audit has its
usual registry behavior.

**What we recommend.** Use `--offline` when advisory network access is unavailable. Run `audit enrich` when saved
answers exceed their source’s age limit or use `--max-age 0` to fetch immediately. Delete the cache
directory at any time to reclaim space.

**Why.** A shared cache lets runs in different output directories reuse responses.
The run folder keeps the evidence it used, so it never needs the cache to be replayed.

### NVD access and retries

Audit paces NVD to five requests per 30 seconds without a key and 50 with one. The advisory client
retries only transient failures and respects the service's retry delay.

**What we recommend.** Follow the [NVD API key setup](../../advisory-sources.md#setup-nvd-api-key) to use the higher quota for routine runs.

**Why.** Keyless runs take longer when many advisories need NVD lookups. Pacing protects both quotas.
