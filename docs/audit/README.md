# Dependency Audit user documentation

[Zazzles documentation](../README.md) · [Dependency Audit module](../../audit/README.md)

Dependency Audit finds known vulnerabilities in npm, pnpm, Python, and Composer-based PHP projects. Point it at a repository
to see projects, dependency scopes, affected versions, advisory evidence, and available fix targets.

See [Dependency Audit sample reports](../samples/dependency-audit/README.md) for rendered HTML and
saved findings from OWASP Juice Shop, ThreatByte and VulnerableSymfony, each paired with its Code
Scan report, plus vuln-nextjs, Capital and the Python lockfile fixtures.

## First steps

[Build audit and install the project tools](install-tools.md). From the Zazzles checkout, set
`TARGET` to a trusted project and choose a new or empty output directory.

```bash
./bin/audit tools
./bin/audit run --target "$TARGET" --out ./audit-results
```

To include OS package evidence for an inventoried container, supply a
[digest-bound Trivy report](image-os-evidence.md) with `--image-report`.

Open `audit-results/report.html`. The first screen is the decision, in the same rows and
numbers as `digest.md`:

| First-screen section | What it shows |
|---|---|
| Verdict | The affected-copy total by scope, what the plan clears and leaves, the rows likely to need code changes, the decision set and a scope-by-band table |
| Run conditions | The digest's conditions and the release-age policy. A condition that limits trust, such as a skipped source, an unscanned usage or uninspected vendored contents, is marked. A run evidence block of at most 8 lines follows: affected copies by scope with the projects covered, excluded member locks, sources that are not final, open disagreements and inconsistent lock edges |
| Actions | One table per project in canonical order. A row's **Detail** holds its command, usage, release-note links, alternatives and the copies it clears; its subject links to the per-dependency detail below |
| Left open | Every copy that stays open, once, grouped by residual line with its kind: dependency residual, shared package, vendored owner or unattributed |

Filter the action table by scope, action or text; with scripts off the filter is hidden and the
whole table shows. A list longer than 30 rows shows 30 and a collapsed remainder.

Below the first screen a section index leads to the per-dependency detail, advisories,
maintenance and runtime lifecycle, services and images, coverage and limits, the other counting
units, the [run evidence](rules.md#run-evidence) and run provenance. Each advisory appears once, with its title, a short description, its
weakness, the version that patches it and, for each affected copy, the version the plan installs
there, which is a warning when it is still inside an affected range. A library row links to its
advisories.
The full references and per-source evidence stay in `findings.json`; `audit query advisories
--id <ID>` prints an advisory's summary fields.

The Lowest fix column shows the lowest release that fixes each installed library version, and
flags unresolved advisories. When the project's remediation plan moves the library to another
release, the column also shows that plan target, such as `Plan: 16.4.5`. For example, `4 unresolved` means four advisories lack a verified fixed
version. Advisory IDs can include CVEs and registry advisories. A patch, minor, or major label
describes the size of the proposed version change. Each scope starts with its highest-severity
findings. The default
`--scope all` includes both scopes. An advisory affecting both counts once in each scope and
once in the project total. Use `--scope prod` for production only or `--scope dev` for
development and test only. In a mixed-language repository, `--ecosystems npm,pnpm` marks
other projects as excluded.

`--out` is required for runs and ingest. Use `--replace` to replace the managed files in a
previous run folder. Keep the full run folder to replay an audit without the original target.
When a run includes enrichment, the raw manifest records the digest of `findings.json` for the
network-free replay. `--raw` takes the run folder or its `raw/` child; a `raw/` folder copied
alone lacks `findings.json` and `remediation.json` and replays only when the run needed neither.

```bash
./bin/audit ingest --raw ./audit-results --out ./audit-replay
./bin/audit report --out ./audit-replay
```

`findings.json` and `remediation.json` are compact JSON; add `--pretty` to `run`, `ingest` or
`enrich` to indent them, and a replay keeps the recorded choice. Every JSON file in a run folder
has a published [JSON Schema](findings-schema.md#schemas-and-encoding). A run folder written by
another candidate evaluator replays only with `ingest --raw <folder> --reevaluate --out <new>`,
which evaluates its saved inputs again without the network into the new folder and leaves the
original unchanged. [Evaluator migration](how-it-works.md#evaluator-migration)

To credit an upstream project in exported HTML, add
`--source-url https://github.com/OWNER/REPO` to `audit report`.

For a workspace served by one lockfile, run Audit at the workspace root. Use repeatable
`--member <dir>` flags to focus the decision outputs on target-relative member directories.

```bash
./bin/audit run --target "$TARGET" --out ./audit-accounts --member apps/accounts
```

The selected report lists the affected copies the member reaches, their scopes and which
copies other workspace members reach too. The whole-lockfile findings, native audit and
`--fail-on` still cover the project. A directory with no member attribution fails selection
before the package manager runs.

For JSON captured independently, supply the project and its lockfile through `--target` and pass
the files with `--npm-all`, `--npm-prod`, `--pnpm-all` or `--pnpm-prod`. Prefix a file with
`dir=` for a nested project. Supply known historical versions with `--tool-version npm=12.2.0`.

For Python, run with `--ecosystems python` to select just that ecosystem. Use the
[Python setup guide](install-tools.md#python) to install pip-audit for pinned requirements or
OSV-Scanner for lockfiles. [How Python audits work](how-it-works.md#python-audits) explains
tool selection, scope, and incomplete coverage.
Each Python input records coverage, raw evidence, and scope. Reports retain findings from
completed inputs even when another input fails.

To ingest saved Python JSON, select each file with `project::input=output.json`. Paths in
`input` are relative to the project, and `.` selects the target root. For example:

```bash
./bin/audit ingest --target "$TARGET" --out ./audit-saved --offline \
  --osv-python 'services/api::uv.lock=uv.json' \
  --osv-python 'services/api::poetry.lock=poetry.json' \
  --pip-prod 'workers::requirements.txt=worker.json'
```

Use `--pip-all` for a saved requirements report from either scope and `--pip-prod` for a
production input. The `[dir=]file` shorthand works when only one matching input exists.
Raw replay reconstructs the same coverage without running either tool.

For a new PHP audit, provision PHP CLI and **Composer 2.11.4**, then select `--ecosystems php`. The [PHP setup](install-tools.md#php-and-composer) guide
covers Composer and the [PHP audit workflow](how-it-works.md#php-audits) explains coverage and
abandonment. To ingest saved Composer JSON, supply the matching `composer.json` and `composer.lock`
under `--target`. Use `--composer-all [dir=]file` and `--composer-prod [dir=]file`, with
the actual detector version, such as `--tool-version composer=2.11.4`. A production-only ingest
takes just `--composer-prod` and `--scope prod`.

Composer audits cover public Packagist dependencies with plugins and scripts disabled. PHP runtime
support, components installed outside Composer, and source reachability are outside this audit.
Compare PHP, Python and Node.js coverage for applications in the Code Scan sample gallery.
[Paired sample reports](../samples/dependency-audit/README.md#apps-with-matching-code-scan-reports)

## Vulnerability coverage and upgrade guidance

| What you want to know | What Audit uses |
|---|---|
| Which versions have known vulnerabilities? | The audit tool reads the npm, pnpm, Python, or Composer lockfile. For pinned requirements, it checks the packages present in the active marker environment. |
| Which dependencies can I upgrade directly? | The `package.json` declarations recorded in the lockfile identify direct dependencies and their allowed ranges. The exact locked versions are the baseline for comparing available releases. |
| How do I fix a vulnerable transitive dependency? | Follow the dependency path to the direct package that brings it in. Review a candidate parent upgrade and verify that it resolves to a fixed version. |

Python lockfiles cover transitive packages. Pinned requirements cover the packages they list.
Use the maintained requirements input or declared dependency groups to identify direct upgrades.
PHP audits use `composer.lock`, including resolved transitive packages and Composer's
abandonment evidence. Review `require` and `require-dev` in `composer.json` for direct
upgrade constraints.
[How audit works](how-it-works.md)

## Read candidate recommendations

Add `--remediation-facts` to a run or to an external-file ingest. Audit checks eligible
public releases on npm, PyPI and Packagist using the manifests, lockfiles and advisory
evidence it captured.

```bash
./bin/audit run --target "$TARGET" --scope all --no-input \
  --remediation-facts --out ./audit-candidates
```

Audit never recommends an npm or pnpm release published less than a day before the run. New
releases are where compromised packages appear, and most are caught and removed within hours.
A project's own longer minimum, such as pnpm 11's default or `minimumReleaseAge`, also applies.
A fix that is still too new is shown as blocked with its publish time. Use
`--min-release-age 72h` to wait longer or `--min-release-age 0` to turn the floor off.
[Release-age rule](rules.md#how-targets-are-chosen-on-real-graphs)

Open an action row's subject in `report.html` to reach its per-dependency detail: the
controller blocks, collapsed, with the changes that could clear known affected locations. The
consolidated plan and its residual list are printed once at the top of that section. The
per-library **Lowest fix** column shows the advisory fix for that record and, when they differ,
the plan target.

| Report evidence | How to read it |
|---|---|
| Controller and actions | The dependency declaration you can change. Audit checks refreshes within current declarations first, then looks for an eligible parent upgrade. |
| Child and intermediate targets | Exact versions and selecting constraints to check in a package-manager preview. A declared range can still admit an affected release. |
| Covered, conditional and remaining copies | Counts refer to locked locations. A conditional copy requires a named resolution. Remaining rows name the affected location and its reason. |
| Coverage and minimum | Complete coverage refers to the known graph under the listed actions. An earlier inconclusive release can leave the minimum unknown. |
| Edge gaps and sources | A missing selector, unresolved dependency, ambiguous provider or unbound runtime can hold coverage. The report identifies the missing evidence and the available advisory and registry sources. |

Pinned Python requirements can show a published fix while the parent's identity and
the package's directness remain unknown. Open a controller to check exact locations and
constraints. The expandable lock-edge details help trace a gap that affects your
change. The lock formats and source requirements are
listed in the [candidate rules](rules.md#candidate-recommendations).

Copies vendored inside another package (npm bundled dependencies) are routed at the declared
dependency that brings their owner. Without archive inspection an owner upgrade or an owner
override stays a step marked `verify: "inspect-artifacts"`. Add `--inspect-artifacts`, which
requires `--remediation-facts`, to settle such steps: Audit downloads the published archives of
the owners at the considered releases (at most 50, 16 MiB each and 128 MiB in total,
compressed), verifies each against the registry's integrity digest before reading it, reads
only the packaged manifests and executes nothing. It is off by default.

```bash
./bin/audit run --target "$TARGET" --scope all --no-input \
  --remediation-facts --inspect-artifacts --out ./audit-candidates
```

[Vendored copy routes](rules.md#how-targets-are-chosen-on-real-graphs)

Keep `findings.json`, the digest-linked `remediation.json` and the `raw/` folder
together. They support evidence validation, network-free replay, and report
regeneration. To see why a release was not chosen, add `--evaluation-trace`: it writes each
release outcome to `raw/evaluation-trace.jsonl.gz`, readable with `gunzip -c`. Use `audit enrich --out ./audit-candidates --remediation-facts` to
refresh candidate evidence with the inputs already saved in a bundle. When the
old bundle lacks a required manifest or binding, run Audit against the same pinned
target to capture it. Audit leaves the target tree unchanged. Verify installed
clearance in a package-manager preview, then audit the resulting lockfile.

## Read the digest

Every `run`, `ingest` and `enrich` writes `digest.md` and `dependencies.jsonl` beside
`report.html`; `report` re-renders `digest.md` from the stored records. The console prints a
verdict line after the report path:

```text
189 affected copies (52 prod): 115 planned in 10 rows, 74 left. See audit-out/digest.md
```

`digest.md` is one ordered action table per project: a row per declared direct dependency
that reaches an affected copy, a runtime row when the runtime must move, and the refresh,
parent and override sets. Every number counts **affected copies**, one installed instance of
a package version that an advisory affects; copies of unknown status are a run condition and
are counted nowhere. Each row has one class (`runtime-prerequisite`, `remove-unused`,
`refresh-in-range`, `bump`, `major`, `parent-led`, `override`, `replace` or `none`), at most one
target and, when the package-manager template is confirmed for the tool's major version, the
exact command. `Clears` and `Open` hold only in the printed order; `Alone` holds in any order;
`Leaves` is what stays open after every row, listed under `## Left open`. The verdict names the
decision set, the rows and left-open groups whose `dependencies.jsonl` record carries what a
route or refactor decision needs; every other row is complete in the digest.

Commands are emitted only from templates a hand-run integration check confirmed: npm 12 for
`npm install`, `npm update` and the version-scoped `npm pkg set 'overrides[<name>@<from>]=<to>'`,
and pnpm 12 for `pnpm add`; `npm uninstall` and `pnpm remove` for a removal on both npm 12
and pnpm 12.
Other rows name `template_unverified` and leave the command to your package-manager guide.
[Classes and route preference](rules.md#how-targets-are-chosen-on-real-graphs) ·
[Record fields](findings-schema.md#digest-and-dependency-records)

To ask a saved run folder one question without loading its JSON files, use `audit query`, which
reads only that folder and never the network:

```bash
./bin/audit query deps --bundle ./audit-results --decision
./bin/audit query why request@2.88.0 --bundle ./audit-results
```

[Query a saved audit](query.md) lists every subcommand. `audit query evidence` prints the run
evidence that `evidence.json` holds, and `audit query runtime` the runtime lifecycle rows.

To check what a dependency change actually fixed, audit the baseline and the changed state with
the same `--comparison-context <file>` declaration and compare the two run folders. The
comparison is offline and deterministic, never treats an advisory that merely vanished from the
feed as fixed, and reports each clear with its precision and evidence:

```bash
./bin/audit compare --before ./audit-before --after ./audit-after
```

`--format evidence` prints the comparison evidence as one JSON object and `--format html`
renders it as a page. With `--format evidence` or `html`, `--parent <dir>` adds the
intermediate run folder of a chain, and `--advisory ID` or `--library NAME[@ECOSYSTEM]` prints
how one advisory or library was tracked; without one of those formats these flags are a usage
error. Runtime lifecycle is not a finding: two run folders of one lockfile whose lifecycle was
assessed on different schedules compare with nothing cleared and no transition.
[Compare two saved audits](query.md#compare-two-saved-audits) explains binding, objectives,
output fields and exit codes.

### Usage scan

`run` also reads the files of each npm and pnpm project with affected copies and reports, per
declared dependency, whether project files reference it: `referenced` (with the surface, such
as `code` or `script`, in the `Used` column), `not-found` (`no`) or `inconclusive` (`?`, with
the guards that held it in the record). It is a hint about references, labelled `confidence:
hint`, and says nothing about whether vulnerable code is reached. A `not-found` dependency
becomes a `remove-unused` row whose removal clears the copies only it reaches; the record keeps
the route it would otherwise have had as `fallback`. Check a removal with your own search, then
with the project's build and tests after the uninstall.

The scan reads only regular files inside the target and skips install directories, version
control, the agent tool folders at the repository root (`.agents`, `.claude`, `.codex`, `.cursor`), `--out`, virtual environments and tool caches, but walks directories such as `build`,
`dist` and `vendor`. It follows no symlink, runs nothing and contacts nothing. It stops at
20,000 files, 2 MiB a file and 256 MiB in all; an incomplete scan, including one that meets a
symlink it cannot account for, reports no `not-found` row.
Counts are project-wide; the sample locations of a dependency declared in a nested manifest
list that manifest's directory first. Pass `--usage-scan=off` to skip it. `ingest` of supplied tool files has no scan, and
`ingest --raw` replays the saved one. [Usage evidence](rules.md#usage-evidence) ·
[Fields](findings-schema.md#usage-evidence)

## Advisory enrichment

Normal runs and external-file ingest look up advisories from OSV, NVD, KEV, and EPSS. Each
dependency scope has one sortable table, ordered by CVSS severity with critical and high findings
first. See [Advisory sources](advisory-sources.md) for what is sent and how saved responses are
reused.

```bash
./bin/audit enrich --out ./audit-results
./bin/audit enrich --out ./audit-results --max-age 0
```

Use `--offline` on a run to skip advisory lookups. The package manager can still contact its
registry. For a zero-network workflow, use saved evidence with `ingest --raw` or `report`.

### Shared cache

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

An explicit `--max-age` applies to every source, and `--max-age 0` fetches everything again.
`--offline` makes no request but still uses cache entries inside their limits. Lookups the cache
answers get the status `cached` and the rest `skipped`. `--offline --no-cache` reads nothing.
The cache never holds the NVD key, a credential, or a response from a registry that needs one.
Concurrent audits can share it. Nothing expires it, so delete the directory at any time to
reclaim space. `raw/run.json` records requests and cache hits for each source, without the path.

### Setup: NVD API key

1. [Request a free NVD API key](https://nvd.nist.gov/developers/request-an-api-key).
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

## Runtime and dependency maintenance

Pass `--package-freshness` to `audit run` or external-file `audit ingest --target` to check the
locked versions of dependencies declared in the selected npm or pnpm workspace manifests.
The report adds Node.js lifecycle findings and a sortable table with locked and latest publication
dates, deprecation and stable update evidence. The report separately flags a locked version
at least 365 days old and a package whose last known release was at least 365 days ago.
Prereleases count toward publishing activity. Upgrade candidates use stable releases.
The same data appears in [the findings JSON](findings-schema.md#runtime-and-package-maintenance).

```bash
./bin/audit run --target "$TARGET" --out ./audit-freshness --package-freshness
```

Repeat `--package-freshness-include NAME` to include specific transitive dependencies from the
selected lockfile scope in the same table. For example, add
`--package-freshness-include @mongodb-js/saslprep` to the command above.

Package freshness sends eligible dependency names to the public npm registry. It never sends
private-registry names or credentials. `--offline` keeps the local lifecycle and inventory
checks and skips the registry requests. Use a saved run with `ingest --raw` to replay the
result, including package freshness, with no network access.

Every run also states the runtime lifecycle of each recognized Node.js, Python and PHP project,
from the declarations in the repository and with no flag: `engines.node`, `requires-python`,
`require.php`, version files, CI setup steps and container images. The report's run conditions
and `summary.md` end with a block of at most four lines: the most severe status of each runtime
with its row counts, whether the assessment is `fresh` or `replayed`, its schedule and that
schedule's age, and the evidence not available (recommendations or package freshness not
requested, a failed or skipped recommendation provider, or an older run folder without
lifecycle). Below
it, `summary.md` lists up to 10 rows needing attention (`eol`, `ending` or `unknown`) with their
root, environment, status, conflict mark, end date, suggested target and reason, fallback,
first declaration source, evaluation runtime and first blocker, and missing evidence. Use
`audit query runtime` to read the full set. With `--remediation-facts`, the report includes the
project's lock-aware target and fallback, the evaluation runtime and blockers. Audit starts with
the newest maintained Node.js LTS, Python stable line or PHP supported branch and explains any
step-down. The fallback has at least twelve months of security support and its own impact.
Lifecycle never changes a count, an exit code or `--fail-on`. Add a release measured in a
deployment with `--runtime-evidence FILE`.

```bash
./bin/audit query runtime --bundle ./audit-results --runtime node --declarations
```

[Runtime lifecycle](how-it-works.md#runtime-lifecycle) explains the sources, statuses, saved
capture and what the remediation Agent reads.

## CI and exit codes

Run with `--no-input` and a threshold such as `--fail-on high` if a job should fail on high or
critical advisories. Add `--scope prod` when the gate applies only to production. In a private
repository, upload the run folder and use `summary.md` in the job summary or as a pull-request
comment. In a public repository, keep the run folder, `summary.md` and Audit's stderr out of
artifacts, job summaries and comments, because they name the vulnerable packages. To reuse
responses between jobs, cache the directory named by `--cache-dir` or `ZAZZLES_AUDIT_CACHE`, not
the output directory.
[Run in CI or on a schedule](../automation.md) has complete examples.

`summary.md` is the report's first screen in Markdown: the digest's verdict, run conditions,
action tables and Left open table, the `--fail-on` result with the affected copies at or above
the threshold by scope, the projects that were not audited or are incomplete, the run
evidence block and the runtime lifecycle block with its rows needing attention. Every name,
version, path and command is in a code span, so it can be copied into a shell unchanged. It
never exceeds 60,000 bytes, below the 65,536-character limit of a pull-request comment: when it
would, development rows collapse first, then the run evidence and runtime lifecycle blocks
collapse to one line each, then
rows are cut from the end of the action order,
production rows last, and the closing line states how many rows of which kind were omitted;
every omitted row is in `digest.md`. It no longer lists advisories, EPSS or known-exploited entries, or per-controller
detail; a job that searched the summary for those lines should read `findings.json` or use
`audit query advisories`. Member rows can be omitted to fit this limit. The complete tables remain in
`digest.md` and `report.html`.

| Code | Meaning |
|---:|---|
| 0 | An audit completed and no configured threshold was met |
| 1 | An advisory met the configured threshold |
| 2 | Invalid command or arguments |
| 3 | Coverage was incomplete or an operation failed |

Code 3 takes precedence over a threshold hit. [Audit rules](rules.md#failures-and-exit-codes)
explain how to tell a completed report with incomplete coverage from a failed operation.

## Guides

| Page | What it covers |
|---|---|
| [How audit works](how-it-works.md) | Discovery, tool evidence, report generation and replay |
| [Install the audit tools](install-tools.md) | Building, supported tools, pins, lockfiles and CI setup |
| [Advisory sources](advisory-sources.md) | Source evidence, request limits, cache and offline use |
| [Container OS package evidence](image-os-evidence.md) | Trivy report binding, OCI platform proof and coverage |
| [Audit rules](rules.md) | How to interpret results, limits, paths and fixes |
| [Findings schema](findings-schema.md) | Fields and provenance for CI and Remediation Skills consumers |
| [Query a saved audit](query.md) | `audit query` subcommands, filters, outputs and exit codes; `audit compare` |
