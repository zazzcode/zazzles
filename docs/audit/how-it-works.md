# How audit works

[Dependency Audit](README.md)

[Discovery](#repository-discovery) · [Detection](#tools-and-advisory-data) · [Network](#what-leaves-the-machine) · [Outputs](#files-in-a-run) · [Recommendations](#rule-layers) · [Remediation plan](#the-dependency-remediation-plan) · [Runtime](#runtime-lifecycle) · [Images](#container-os-packages)

## Capability

Audit checks exact dependency versions from supported lockfiles or pinned requirements, and the
versions that a Maven project resolves to. It labels
scope, reports coverage and records possible fix targets. Optional npm, pnpm and Yarn maintenance uses
direct declarations and resolved versions to report publication dates and upgrade evidence. [Audit limits](reference/rules/evidence.md#limits)

## Pipeline

The command discovers projects, checks their package managers, captures the requested audit
passes and lockfiles, normalizes the advisory evidence, and renders a report and CI summary.
Once a run has been saved, normalization and rendering can be repeated independently.
[Run folder rules](reference/rules/evidence.md#run-folders)

## Repository discovery

A single application, a workspace and a monorepo use the same inventory. A workspace shares
one lockfile, and its members appear in paths and in the project section. A monorepo can
contain both audited and unsupported projects. [Repository layout](reference/rules/discovery.md#repository-layout)

Audit follows the lockfile graph separately from each workspace importer's root edges.
This gives each copy a scope for each member and gives each member a closure of linked
workspaces. The digest counts affected copies by severity and scope for each member. When
`audit run --member` selects a member, it places the whole plan first, then reports the
selected copies and any actions needed to clear them. Saved queries and report rendering
use the selection recorded in `raw/run.json`.

## Tools and advisory data

Audit supports npm, pnpm, Yarn, Python, Composer-based PHP, Maven and Gradle projects. A Bun project is listed
as `unsupported` with no findings until Bun support lands
([issue 398](https://github.com/zazzcode/zazzles/issues/398)); see [Bun projects](reference/rules/discovery.md#bun-projects).

See [detection tools by input](reference/rules/discovery.md#where-findings-come-from) for the tool,
advisory source and role of OSV in each ecosystem.

Advisory enrichment uses OSV and NVD for descriptions, scoring and fix evidence where available.
KEV adds known-exploited status and EPSS adds exploitation probability. The report shows affected
functions when an applicable source supplies them and links known CVEs to NVD.
[Advisory sources](advisory-sources.md)

## Python audits

Audit discovers Python project directories and selects the tool from the files present.

- **Lockfiles.** Audit passes each supported lockfile to OSV-Scanner with resolution disabled.
  Supported inputs are `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, and `pylock.toml`.
  Lockfiles cover resolved transitive dependencies. Audit labels packages found only in the
  Pipfile `develop` group as development. For TOML lockfiles, it reports all packages as
  production and records that it could not distinguish development packages.
- **Pinned requirements.** In a directory without a supported lockfile, Audit validates exact pins
  and local includes, then passes a snapshot to pip-audit with `--no-deps` and `--disable-pip`.
  Coverage extends to listed packages active in the recorded Python marker environment. Audit
  labels scope using file names and includes. Requirements alongside a supported lockfile
  are listed as skipped.

Both tools read validated inputs with dependency resolution disabled. In a requirements
file, Audit checks every exact pin and lists each other line, with its file and line number, as not
audited. Such a line, or an unsafe input, leaves coverage incomplete. A project with only Python metadata appears as
`no_lockfile`. Audit keeps findings from completed inputs when another input fails.
[Python setup](install-tools.md#python) · [Python rules](reference/rules/ecosystems.md#python)

## Yarn audits

Audit discovers each directory with `yarn.lock` as a Yarn project, Yarn 1 or Yarn 2 and later.
It never runs Yarn. It reads the lockfile and every member's `package.json` itself, and passes a
private copy of the lockfile to OSV-Scanner with resolution off and `--all-packages`, one pass
whatever the scope. Scope comes from the members' declarations and the lockfile graph. Audit
checks that OSV-Scanner examined every registry package the lockfile holds; a skipped one fails
the project. The run saves the lockfile, the output and the declarations it needs, with ranges
that could hold a URL or path saved as digests, so a replay reads no checkout file. Drift between
the manifests and the lockfile is reported. Affected copies are computed from the lockfile, one
per locked resolution. Candidates, runtime lifecycle, database drivers and package freshness work
as for npm, and the root `resolutions` act as overrides. Actions carry the Yarn commands that
recorded runs of Yarn 1 and Yarn 4 confirmed. An action without one, and each action of a project on
another line, names the change and gives no command.
[Yarn setup](install-tools.md#yarn) · [Yarn rules](reference/rules/ecosystems.md#yarn) ·
[Yarn commands](reference/rules/planning.md#yarn-commands)

## Maven audits

Audit discovers each `pom.xml` that no other `pom.xml` lists as a module, with its modules, as one
Maven project. It never runs Maven. It works out the versions as Maven does, from the `pom.xml` files
and the documents of Maven Central, for each module apart. It saves the packages, their scopes and the
edges between them as `inventory.json`, writes them to one file for OSV-Scanner, and checks that
OSV-Scanner examined every one. A replay reads the inventory and the scanner's output only. Audit
reports the vulnerable packages, their paths and a fix target. Affected copies, candidates and
upgrade plans are not computed for Maven yet.

With `--java-inventory`, Audit reads the packages from the CycloneDX file that the build of a Gradle or
Maven project wrote, and does not work them out. The rest is the same.
[Audit for Java](java.md) · [Maven setup](install-tools.md#maven) · [Supply an inventory](guides/running.md#java-inventory-from-the-build) · [Maven rules](reference/rules/ecosystems.md#maven)

## PHP audits

Audit discovers each directory with `composer.json` or `composer.lock` and skips `vendor/`
and `.git/`. A manifest without a lockfile has `no_lockfile` coverage. A locked audit
requires both files and validates them before passing exact copies to Composer. The snapshot
contains just those two files. Composer runs with isolated home, cache and temporary
directories, with plugins and scripts disabled. It audits locked packages without installing
them or resolving versions.

The lockfile supplies the exact versions and labels `packages` production and `packages-dev`
development. Audit compares an all-packages pass and a `--no-dev` pass for all or development
scope. A production-only run uses `--no-dev`. If a pass is missing, a source is unreachable,
or evidence disagrees with the lockfile or the other pass, coverage is incomplete and the
report retains supported findings. Composer skips unversioned branches in advisory
checks, which also leaves coverage incomplete. Repository and audit policy overrides
are outside verified public Packagist coverage.

The report lists Composer's abandoned packages separately, with the named replacement when
available. Advisory enrichment queries the OSV API using public advisory IDs. A matching
Packagist range with an explicit fixed event can supply a fix for the affected release.
[PHP setup](install-tools.md#php-and-composer) · [PHP rules](reference/rules/ecosystems.md#php)

## What leaves the machine

During a live audit, npm and pnpm can send dependency information to their configured registry.
pip-audit queries PyPI and OSV-Scanner queries OSV using package names and versions, for Python
lockfiles, Yarn, Maven and Gradle projects. For a Maven project, Audit also asks Maven Central for the
documents of each package, by its name and version, for the list of versions of a package that a file names with a range, for the releases of each vulnerable package, and for when a release was published if their list changed within the [minimum release age](reference/rules/ecosystems.md#age-of-a-fix-target) or has no time; no other repository is contacted. A module of the project that another module needs is among the packages that OSV-Scanner sends. With a supplied inventory, it asks only for the releases and their times. Advisory enrichment sends validated identifiers to public advisory sources.
Composer sends package names to public Packagist’s advisory endpoint and matches returned ranges
against locked versions locally. When package freshness is enabled, Audit looks up eligible public package names at the npm registry.
With `--publisher-advisories`, public package names go to deps.dev, the npm registry and PyPI, and public
repository names, for some packages with the public package name, go to `api.github.com`
([details](reference/rules/advisories.md#publishers-own-advisories)).
With `--remediation-facts`, Audit also asks PyPI once for each recommended release of a public Python
pin, with the package name and that version ([details](reference/rules/ecosystems.md#pins-that-have-to-move)).
A manually approved Node lockfile operation can also resolve dependencies using the configured
registries. Saved evidence can contain private registry names, paths or other sensitive data. Review it before sharing. [Tool boundaries](reference/rules/evidence.md#what-audit-never-does)

See [network activity by operation](advisory-sources.md#network-activity) for
recommendations, optional downloads, cache use and network-free commands.

## Files in a run

Keep the full folder for replay. Start with the file that answers your question.

| File | What it tells you |
|---|---|
| [`sbom.cdx.json`](guides/sbom.md) | CycloneDX 1.7 package inventory, input scope and coverage limits. |
| [`report.html`](guides/results.md) | What is wrong, with a link to the plan. Standalone, and works with scripts off. |
| [`summary.md`](guides/ci.md#reading-the-job-summary) | Bounded Markdown view for CI. Rows may be omitted. |
| [`digest.md` and `dependencies.jsonl`](reference/records.md#digest-and-dependency-records) | What was found, under which conditions, and what stays open, in short, with one record for each dependency. For a project without steps on the plan's page, `digest.md` also has an ordered table. Check [publication limits](reference/manifest.md#digest-availability) if absent. |
| [`remediation-plan.html`](guides/remediation-plan.md) | The remediation plan in pull requests, for you to read. Drawn from the record beside it. |
| [`remediation-plan.json`](reference/records.md#remediation-plan) | The remediation plan in one file, for programs. |
| [`findings.json`](findings-schema.md) | Project status, scope, advisories, fixes, totals, options and tool provenance. |
| [`remediation.json`](findings-schema.md#installed-copy-evidence) | Companion with version-independent copy IDs when copies were assessed, plus optional candidates. |
| [`evidence.json`](reference/records.md#run-evidence) | Counts by unit, scope and project, source states, disagreements, lock consistency and excluded member locks. Rebuilt from the folder. [Size limits](reference/records.md#run-evidence) can prevent publication. |
| [`raw/run.json` and `raw/`](reference/manifest.md#run-manifest-schema) | Replay manifest, file paths and digests, tool output, captured inputs and optional compressed candidate inputs. |

The summary uses the same decision records as the digest. The report shows only what was found.
When rebuilt copy placement disagrees with the records, use the records’ own lists and
`audit query dep <id> --bundle <dir>`. The report and summary also show run evidence.

Audit keeps reusable advisory and registry responses in a shared cache
outside it, so audits in fresh output directories reuse each other's responses within each
source's age limit. Freshness and candidate capture share one registry client, so a run
requests each registry document at most once. OSV lookups and registry fetches run up to 4 at a
time; NVD keeps its own pacing. A run folder never needs the cache: `ingest --raw` and `report`
work from the folder alone. [Shared cache](advisory-sources.md#shared-cache)

## Rule layers

Upgrade targets come from rules in three layers. Audit implements the first two in Go:
package-manager behavior, such as root-only npm and pnpm overrides or Composer conflicts, and
framework, plugin and runtime conventions, such as Symfony Flex's `extra.symfony.require`, applied
only when the lockfile or manifest shows the tool. The third layer, how to carry out and verify a
named change, lives in the Remediation Framework skill. Audit names every version, so a planner
never researches one.

## How a route is chosen

For each affected copy Audit names the first route that works, in this order: a refresh of the
package inside the ranges its dependents already declare, a move of a parent inside its current
major line, an override inside that line, a parent move across a major line, an override across
it, and last a replacement when no release clears the copy. A move of a dependency you declare to a
release its declared range already admits is a refresh (`npm update`), not a bump that rewrites
the range. When the first plan Audit finds is a breaking
upgrade but an in-range refresh could clear the same copies, Audit checks that refresh too: it
reads the registry documents and advisories of the dependencies the refreshed package brings
that the lockfile does not hold, works out what the package manager would install for them, and
accepts the refresh only if none of it is affected. A refresh that passes is the recommendation,
shown as a `child-refresh` in the refresh set with the release the package manager is expected
to select, and the breaking upgrade stays listed as the full-coverage alternative. A live run
saves the documents it read, so a replay gives the same answer; a saved run without them keeps
the breaking upgrade and records the refresh as held for want of that check. [Route preference](reference/rules/candidates.md#evidenced-routes-first)

## Overrides and kept versions

A plain override in the root manifest (`name: range` in npm or pnpm) replaces the ranges the
dependents of that package declare, so Audit treats it as the one selector for the package: a
release the override admits is a refresh away, and the release `resolves_to` forecasts is the
highest one the override admits. A package manager also keeps a locked version that still
satisfies every selector, so moving a parent to a release whose range still admits the locked
child clears nothing on its own; Audit does not name such a move as a step, and a plan that
needs the child to move lists the refresh of the child. A pnpm key that names a parent
(`parent>child`) or a version range (`name@range`) is not modelled: Audit holds the package it
pins as an unverified override, names no route for its copies and assesses the rest of the
project. Any other shape, or a file it cannot read, holds the whole project. [Overrides](reference/rules/candidates.md#overrides)

## Which row gets the credit

Counts are credited to the row whose change makes the move possible. A child that is admissible
only after a parent moves is counted on the parent's row, not in the refresh set at the top of
the table, because the refresh could not run before the parent's change. A copy that turns into
another copy already in the lockfile once its parent moves is counted on the row that clears
that other copy. A copy that one upgrade drops and this or another planned upgrade installs again
is counted on no row and stays open; where Audit cannot tell, the count
has a `?` and the row says what to check. A refresh the current ranges already admit stays in the refresh set. Each
row's `Clears` and `Open` hold in the order the table prints. [Digest rows](reference/rules/planning.md#digest-rows)

## The dependency remediation plan

Audit turns its recommendations into a plan of pull requests, and draws the plan as a page. Go code does all of it:
no model is asked, no account is needed, and the same saved run gives the same plan.

```mermaid
flowchart LR
  A[Saved audit evidence] --> B[Steps in Audit's order]
  B --> C[Planned pull requests]
  C --> D[remediation-plan.json]
  D --> E[remediation-plan.html]
  D --> F[Somebody makes the pull requests]
  F --> G[remediation-work.json]
  G --> E
```

**See each file of one small example,** `vuln-yarn-classic` with four planned pull requests:

| File | What it says | Example | Form |
|---|---|---|---|
| `remediation-plan.json` | What to do. Audit writes it, and `audit report` leaves it as it is [once the work began](guides/remediation-plan.md#when-the-plan-file-stays) | [Plan](../samples/dependency-audit/vuln-yarn-classic/remediation-plan.json) | [Schema](schema/zazzles.audit.remediation-plan.v1.schema.json) · [Fields](reference/records.md#remediation-plan) |
| `remediation-work.json` | What became of each planned pull request: its state, address, tests and a note | [Work](../samples/dependency-audit/vuln-yarn-classic/after-the-work/remediation-work.json) | [Schema](schema/zazzles.remediation.plan-work.v3.schema.json) · [Fields](reference/records.md#the-record-of-the-work) |
| `remediation-plan.html` | Both, for you to read | [Before the work](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/remediation-plan.html) · [after it](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/after-the-work/remediation-plan.html) | [How to read it](guides/remediation-plan.md) |

The pull requests in the example of the work are made up. The one of [juice-shop](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/remediation-plan.html)
shows a large plan in two phases.

**1. Steps.** For npm, pnpm and Yarn the steps are the rows of the plan; for Composer they are its actions.
For pinned Python packages Audit looks for [one set of versions](guides/remediation-plan.md#pinned-python-packages) that takes the fixes and fits
together. The set is one planned pull request. Only a project without such a set gets a list and no ordered plan.

**2. Planned pull requests.** The planner groups the steps and puts them in this order:

| Order | Pull request | Why there |
|---:|---|---|
| 1 | Working tests | Later pull requests need tests that can fail |
| 2 | Removals of unused packages | What is gone needs no upgrade |
| 3 | Updates that stay in their major version, together | Least rework, and all others are tested on them |
| 4 | A new runtime version, when the plan has one | Problems with it show first, before other changes hide them |
| 5 | Major upgrades, one each. Last those that need the new runtime | They can need code changes, and you can refuse one and take the others |
| 6 | Forced versions, one each | You can take or leave each one |

This is the order in each phase, and the runtime then stands in Phase 2. It stands in Phase 1 when an update there needs it. That update then
comes after it.

**Major upgrades that are linked share one pull request,** because one of them cannot be installed without the other. Audit joins them only
when its saved data shows it: they are one recommendation, they write the same value, or a release accepts the other package only in one of the two versions.

**A forced version stands on the upgrade of the same package,** when the plan has one. A project cannot ask for one version and force
another one on it, and npm refuses to install that. When no upgrade of it is in the plan, the pull request of the forced version also raises
the project's own declaration. It then begins at the version that the project has. When the project shares the old copy with the library, its own dependency moves to the forced
version too, and the decision on the page says so.

**Why some pull requests are stacked.** In the plan a later pull request can stand on another one: its branch is meant to
start from the branch of the one below it. The page says for each one which reason holds:

- **It needs what is below it.** A release that runs only on a new Node version stands on the pull request that raises Node.
  Without it, the application may not install or start.
- **The plan chooses it.** The tests and the updates come first, and each other pull request is tested together with them.
- **Audit does not know whether it needs the other one.** The saved data does not say it. It is then stacked as a precaution.

Merge a stack from the bottom. When you close one, those that stand on it cannot be merged as they are. So major upgrades, forced
versions and the new runtime stand beside each other and not in one line, unless one needs another: you can close one and keep the
rest. All of them change the same lockfile, so after each merge the next one is brought up to date and its tests run again.

**3. One plan or two options.** The normal result is one plan. When it has major upgrades and also smaller steps, it has two
phases, and you can stop after Phase 1. Only when two plans write the same value in different versions does the page
show Option A and Option B, and you merge one of them. Audit's own runs do not produce two options yet.

**4. The page.** Audit draws it from `remediation-plan.json`. Each planned pull request has one box, and [a shared runtime upgrade](guides/remediation-plan.md#several-directories-or-no-plan)
one in each directory that it is for. Every number is
from the saved run: the share of a phase or a step, such as "4 of the plan's 51 fixes", is shown only when all shares add
up to the plan's total. What Audit does not know, the page says in words.

**5. Your decision.** Each pull request is meant to be prepared and tested before you decide. You then merge it or close it
without merging. "Decision required" marks forced versions and new runtime versions, and says what follows from each answer. "Recommended" marks a new runtime version when the support of today's ended or ends soon.

**6. After the work.** [Two JSON files stand behind the page](guides/remediation-plan.md#two-files-behind-the-page). `remediation-plan.json`
says what to do. `audit report` leaves it as it is once the work began; `enrich` and a new audit make a new plan. `remediation-work.json` says what became of each planned pull request: its state, its address and
whether its tests passed. [`audit plan save`](guides/remediation-plan.md#keep-the-plan-in-your-project) puts both files into your project, and
`audit plan draw` draws the page from them, as `audit report` does in a run folder. For a quick link or state you can also
[write it into the page](guides/remediation-plan.md#write-the-states-into-the-page), whose list has the same form. With two options and the
second file you can choose one on the page: it lists what to merge, in order, and what to close. The page
asks no server, so it is as old as the time that it names.

The two files are tied by a fingerprint. `remediation-work.json` has the SHA-256 of the plan that it follows, and names each pull request
by its `unit`, the ID that it has in the plan:

```json
{
  "unit": "common",
  "state": "ready",
  "url": "https://git.example/vuln-yarn-classic/pull/103",
  "tests": "passed",
  "note": "The tests of all three packages pass."
}
```

After a new audit, `audit plan save` [carries the entries over](guides/remediation-plan.md#when-work-on-an-earlier-plan-has-begun) to the new plan. One that
the new plan does not have stays in the file and on the page, as a pull request of an earlier plan.

A state is `planned`, `open`, `ready`, `merged`, `closed` or `not_made`. Audit refuses work of another plan, a pull request that the plan does not
have, and a state that does not fit its tests or address. It then says why and leaves the page as it was.

**Limits today.** The entries of `remediation-work.json` are only as good as who writes them. The remediation Agent writes them while it works, from the
same plan and in its order. Audit does not ask the host whether they are true. No page shows what is really fixed: run
Audit again for that.

[Read the remediation plan](guides/remediation-plan.md) explains the page, and the
reference describes the [plan's record](reference/records.md#remediation-plan) and the
[record of the work](reference/records.md#the-record-of-the-work).

## The runtime line

The run conditions name the runtime the plan assumes, and the file that states it. Audit looks in a fixed order: a measured
release, version files and platform settings, the images in Dockerfiles and Compose files, CI, and last the lowest version
that the project supports. The first place that names one version wins. A file that names a newer version than the measured one comes
before it, because that version is merged and not deployed yet. The images of the project are shown beside it, for
example a pinned 20 next to an image on 22, so a reader sees both.
[Where Audit looks for the runtime version](guides/maintenance.md#where-audit-looks-for-the-runtime-version) ·
[all cases](reference/rules/runtime.md#the-runtime-of-a-project)

## Advisory sources on a clean result

Detection comes from the ecosystem tool. Advisory enrichment sends the identifiers it found.
A project with no advisory sends no identifier for enrichment, so each
source reads `none to look up: no advisories found`, which does not limit trust. A source that
failed or was skipped is reported as such. Native detection and optional registry requests have
their own [network behavior](advisory-sources.md#network-activity). [Advisory sources](reference/rules/advisories.md#four-public-advisory-sources)

## How usage is attributed

Audit scans a project's files once, from the project root, and reports for each declared
dependency whether the files reference it. A dependency one workspace member declares is matched
in every member's files, so the counts and the status are for the whole project. Which sample
locations a row shows follows its declaration: a dependency declared in a manifest below the
root lists the locations under that manifest's directory first, and a root declaration that a
nested manifest also declares lists the locations outside the nested directories first, so two
declarations of one package no longer show the same samples. The scan skips install directories, version control, caches, and the agent tool folders at the
repository root (`.agents`, `.claude`, `.codex`, `.cursor`) and Audit's own `.zazzles` folder, which hold
installed skills and rules rather than application code. The scan is lexical. It says
whether something refers to the package, not whether that code runs. [Usage evidence](reference/rules/maintenance.md#usage-evidence)

## Database and container declarations

The audit reads Dockerfile stages, Compose services, and supported CI and package-script image
declarations as text. It records each reference with its environment and source location.
MongoDB driver reporting reads locked packages across Node.js, Python and PHP, including
Symfony's Doctrine MongoDB integrations. The server version comes from a database declaration.
The locked driver version and any version the audit proposes are evaluated separately against
vendor compatibility evidence.

Use `--php-runtime-evidence` with a JSON file containing the project directory relative to the
audit target, an environment, and an exact `php` or `ext_mongodb` version observed for that
environment. A Composer platform override is a declared input to dependency resolution.
The audit retains that declaration separately from native extension evidence.
[Database and image declaration fields](findings-schema.md#database-and-image-declarations)

## Runtime lifecycle

Under **Runtime lifecycle**, read **Runtime status** to see each project's saved baseline and
its source. The line to move to is in the [remediation plan](guides/remediation-plan.md), and for a project
without steps there in `remediation.json`. A declared minimum can be near its support deadline while
production already uses a newer line. Check the measured versions in development, CI and
production before using the plan. **Verification required** means the evidence cannot
establish support. Review the declaration separately if the deployed version meets the target.

Every run also reads each recognized project's Node, Python, PHP and Java declarations, without
executing anything: `engines.node`, `.nvmrc`, `.node-version`, `requires-python`, Python
lockfile metadata, `.python-version`, `require.php`, `config.platform.php`, `.php-version`,
GitHub Actions setup steps and the `node`, `python` and `php` images the platform inventory
finds. `findings.runtimes` states the support status of every line in use, one row per
project, environment and deployable, on the schedule snapshot saved in the bundle. A floating
alias or an unresolved variable stays `unknown`. For Java, Audit reads the compiler level, version
files and pipelines, and states [what OpenJDK does with the line](reference/rules/lifecycle.md#the-java-line).
Lifecycle evidence changes no count, exit code
or `--fail-on`.

A row says how long a line has support and names no line to move to, because that depends on the locked packages too.
With recommendations, the companion has one target for each project, after a check of the locked
Node.js or PHP constraints or the bounded Python projection: the smallest supported
line with [enough support](reference/rules/runtime.md#runtime-target).

Use `--runtime-evidence` with a `zazzles.audit.runtime-observation/v1` record to add a release
measured in an environment, such as `{"schema": "zazzles.audit.runtime-observation/v1",
"project": "services/api", "environment": "production", "runtime": "python", "version":
"3.11.9"}`. It gets an `observed:production` row of its own and never governs a declared row. The plan
uses it [before your files](guides/maintenance.md#where-audit-looks-for-the-runtime-version).
`--php-runtime-evidence` accepts the same record for `"runtime": "php"`. It also accepts its own
form with `php` and `ext_mongodb`, described above. Both give the same row. A measured-release record is bound to the run by
its `record_sha256`. The flag accepts release lines with up to four digits per component.
[Runtime lifecycle rules](reference/rules/lifecycle.md#runtime-lifecycle) and
[fields](findings-schema.md#runtime-lifecycle)

### Sources, environments and statuses

A declaration's `source` names where it was read, for example `engines`, `nvmrc`,
`requires_python`, `python_version_file`, `composer_require`, `composer_platform`,
`lock_platform_override`, `setup_node`, `container_stage` or `runtime_evidence`. Its
`environment` is `project`, `lock`, `platform`, `local`, `ci`, `build`, `runtime`,
`audit_tool` or `observed:<name>`, and the `context` separates deployables: `<workflow>#<job>` in CI, the
Dockerfile or `<compose file>#<service>` for images. A summary row
holds the most severe status of the lines it admits: `eol`, then `ending` (support ends within a
year of the assessment), `unknown`, `supported`. A row whose pins disagree is marked `conflict`;
every declaration stays listed. The companion's runtime baseline of every runtime names the
kind of its bound value in `current_basis`: one release is `exact`, a major or
minor line is `line`, a declared lower bound is a `floor` (never the running release), and
nothing bound is `unbound`. [One order for every language](reference/rules/runtime.md#the-runtime-of-a-project)
decides which declaration states the value. A disabled Composer platform check remains visible without a PHP manifest
requirement or pin.
[Statuses and sources](reference/rules/lifecycle.md#runtime-lifecycle) and
[baseline fields](reference/candidate-data.md#candidate-evidence)

### Where it is shown

The report's run conditions end with a runtime lifecycle block of at most four lines after the
run evidence block, and `summary.md` holds the same block after its evidence block:

- the worst status of each runtime, with the count of rows in each status;
- the assessment: `fresh`, or `replayed` by `ingest_raw` or `enrich` when `raw/run.json`
  records `lifecycle_replayed_by`, with `assessed_at`, the schedule identity and its age; when a
  companion exists, its `candidate_assessed_at` and schedule are shown beside them;
- the evidence not available, from five statements: "recommendations not requested",
  "recommendation provider failed", "recommendation provider skipped", "package freshness not
  requested" and "lifecycle not recorded (older bundle)";
- a pointer to the `Runtime lifecycle` section and `audit query runtime`.

Below the block, `summary.md` lists the rows needing attention (`eol`, `ending` or `unknown`) in
summary order, at most 10: affected root, runtime, environment and context, status with its
reasons and `conflict` when the row's declarations disagree, end dates with their precision, the
first declaration source by file, line and field (its text stays in the
report section and the query), the evaluation runtime with the first blocker or "no blockers"
when a runtime baseline exists, else "not evaluated", and the missing evidence (the row's
limits); a last line counts the rest and points to `audit query runtime`. When `summary.md` would exceed 60,000 bytes, the block and the
rows collapse to one line after the run evidence block does. The `Runtime lifecycle` section of the report lists one row per project,
runtime, environment and context: affected root, environment, declaration source, status, end
date with its precision, current release with the locked packages that do not accept it, and missing evidence. A row
lists its first declaration and folds the rest; 30 rows are shown and the rest fold below them.
Runtime maintenance, package deprecation, abandoned packages and advisories keep separate
labels. The digest's run conditions state every project's runtime baseline, in the companion's
terms, including the current release, the evaluation runtime when it moved and the target, or the line for later when no upgrade is planned.
For a project without a runtime baseline, the digest reports the worst lifecycle
status and no target.

The schedule identity is the snapshot `id` and the SHA-256 of its canonical bytes; its age is
counted from the snapshot's retrieval date. An assessment more than 90 days after it has the
limit `schedule_stale:<runtime>`, and the block says the schedule is stale.

`audit query runtime` prints the same rows as JSON lines in summary order. Filter with
`--project`, `--runtime node|python|php|java` and `--environment`; add `--declarations` to expand
each row's declarations. [Query a saved audit](query.md#runtime)

### Saved capture

`raw/run.json` holds the lifecycle capture inline: `runtime_schedules` with the schedule snapshot
and the SHA-256 of its canonical bytes, and `runtime_lifecycle` with the declarations read.
`ingest --raw`, `enrich`, `audit query validate` and `audit query runtime` derive
`findings.runtimes` from those objects. They check saved lifecycle rows when the bundle carries
them as evidence, and reject a mismatch. Plain ingest preserves the historical target derivation
of an older bundle. Enrichment publishes adaptive rows on the original lifecycle assessment
time and snapshot. The new candidate assessment records its own time separately. A later plain
ingest reproduces the enriched rows even when advisory enrichment produced no saved evidence.
`audit report` checks the two objects against the bundle's projects and schedule and renders
`findings.runtimes` as saved. No raw file
is added for lifecycle, because the Agent copies only the bundle files it recognizes, and a new
bound file would be dropped from a copied bundle.

### Evaluator migration

See [which commands need migration](guides/saved-audits.md#compatibility) and
[how to reevaluate an older bundle](guides/saved-audits.md#evaluator-migration).

### What the Agent consumes

The remediation Agent takes its pull requests from the plan, through [`audit query plan`](query.md#plan). It
also reads `findings.runtimes` and the companion's runtime baseline and actions
(`basis`, `prerequisite`, `observed[]` and `current_basis`), and copies only the bound files it
recognizes. The inline lifecycle and schedule fields contain no `{path, sha256}` pairs.
A project's `lockfile` and the manifest's `excluded_locks` carry target-relative paths, even
when those paths start with `raw/`. [Agent workflow](agents/README.md)

## Container OS packages

Supply a Trivy v2 image report for a discovered image with `audit run --image-report`. Audit
checks the report hash, concrete manifest digest and OCI platform. For a multi-platform image,
the original index bytes establish which child descriptor was scanned. A tag without a binding
has unknown observed OS coverage. [Binding format](image-os-evidence.md)

For Debian and Alpine, Audit reports lifecycle and coverage separately from OS package findings.
It preserves Trivy's installed and fixed distribution revisions and retains validated findings
from an incomplete scan. The saved run contains normalized image evidence for offline replay.

## Commands

Use the [command reference](reference/commands.md) to choose a command and options.

<a id="local-use-ci-and-zazzles-agent"></a>

## Local use, CI and Remediation Skills

Start with [coverage and scope](guides/results.md) locally. For automated use,
see [CI gates and output handling](guides/ci.md) or [reading saved results as an agent](agents/README.md).
