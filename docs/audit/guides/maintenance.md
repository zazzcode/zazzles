# Runtime and dependency maintenance

[Dependency Audit](../README.md)

## Check runtime support

Audit assesses recognized Node.js, Python, PHP and Java declarations on every run.
Check the worst status and evidence limits in the run conditions, then expand the rows
for the affected environment. `summary.md` shows up to ten rows needing attention.
Lifecycle changes no finding count, exit code or `--fail-on` result.

Use `--runtime-evidence FILE` for a [measured deployment release](../how-it-works.md#runtime-lifecycle).
With `--remediation-facts`, inspect the target, evaluation runtime and blockers.

```bash
./bin/audit query runtime --bundle ./audit-results --runtime node --declarations
```

[Runtime lifecycle](../how-it-works.md#runtime-lifecycle) explains the sources, statuses, saved
capture and what the remediation Agent reads.

### Where Audit looks for the runtime version

A plan depends on the Node, PHP or Python that you use today. Audit looks in these places, from top to bottom. The first one that
names a version wins. `digest.md`, `remediation.json` and the [page of the plan](remediation-plan.md#the-cards) name the file, or say that
the version was measured.

| | Place | Node | PHP | Python |
|---|---|---|---|---|
| 1 | A version that you measured | `--runtime-evidence` | `--runtime-evidence`, `--php-runtime-evidence` | `--runtime-evidence` |
| 2 | A version file or setting | `.node-version`, `.nvmrc` | `config.platform.php` in `composer.json`, `platform-overrides` in `composer.lock`, then `.php-version` | `.python-version`, then a lock that names one version, such as `Pipfile.lock` |
| 3 | The images in your Dockerfiles and Compose files | `node:…` | `php:…` | `python:…` |
| 4 | GitHub Actions | `actions/setup-node`, or the image of a job | `setup-php`, or the image of a job | `actions/setup-python`, or the image of a job |
| 5 | The lowest version that you support | `engines.node` | `require.php` | `requires-python` |

- **A version that you measured comes first,** also when a file names an older one, because it is what really runs. Correct the files
  that name an older version. Else the next build brings it back.
- **Files that name a newer version come before it,** when no version file or image still names the old one. You merged an upgrade then, and
  did not deploy it yet. So Audit does not plan it again. Measure again after the deployment: Audit cannot see that a record is old. When
  one file still names the old version, such as a `Dockerfile` with `node:18` beside a `.nvmrc` with 26, the next build brings it back. Then
  the version that you measured counts, and the plan has the upgrade.
- **Did you measure on several machines?** Of one version line, such as 24.1.0 and 24.4.1, the lowest release counts. Different lines,
  such as Node 22 in production and 24 in staging, say nothing, and Audit goes on to your files.
- **Composer obeys `config.platform.php`, whatever you measured.** When it names an older PHP than the one that runs, raise it first. Else
  Composer can refuse a step of the plan.
- **Your project's directory comes before those above it.** For version files, images and `engines.node`, Audit then looks in the directories
  above it. The nearest directory with a version file decides, also when the file says too little. An image in a directory below the
  project is listed and not used.
- **An exact version is best.** `node:18.5.0` is compared as it is. `node:18` counts as the newest Node 18, because a new build
  gets that one. If your image is old, build it again or name the exact version.
- **Some names say too little:** `latest`, `lts/*`, `php:8`, `python:3`, an image of your own such as `shop/node:18`. Audit goes on to
  the next place. Only the official image counts: `node:18`, also from another registry, as in `registry.example/node:18`.
- **A default can be replaced.** For `ARG V=18` and `FROM node:$V`, Audit takes 18. When a Compose file passes another `V` to a build,
  the image says nothing. Audit does not see a value from `.env` or `--build-arg`.
- **Two files in one place that disagree** say nothing. Audit goes on to the next place. An example is a `Dockerfile` that builds with
  `node:18` beside a `Dockerfile.dev` with `node:24`. Another one is a `.python-version` with 3.11 beside a `Pipfile.lock` with 3.12. When version files
  disagree, the lowest version that you support does not count either: your project uses one of the versions that the files name. When the
  support of each of them has ended or ends soon, the plan has the upgrade, from the oldest one.
- **No upgrade goes below a version that your project names** in a version file, in an image or as the lowest version that you support. With
  Node 18 measured and `node:26` in a `Dockerfile.dev`, the plan goes to 26. CI does not count here. When no supported version is that
  new, the plan goes to the newest one.
- **Of one Dockerfile the last stage counts.** When that is something else, such as nginx, the earlier stages count.
- **A file that Audit cannot read stops the search,** because it can name any version. Examples are a `.nvmrc` that is a link, a
  Dockerfile that is too large, an image that is only a variable, and a setup step without a version. Audit then uses only the lowest version that you support. The run
  names the file. A version that you measured still counts.
- **Another place names another version?** `remediation.json` lists it beside the result. The page of the plan lists it only when it does
  not fit: another version, or a range that does not allow the version of today. Audit never mixes two places.
- **Nothing found?** The version is not known. A range such as `*` or `<8.3` names no lowest version either. Name the version
  in a version file, or measure it on your server and pass it with `--runtime-evidence`.

[The runtime of a project](../reference/rules/runtime.md#the-runtime-of-a-project) has all cases, such as several stages, `ARG` and a
matrix.

### When Audit plans an upgrade of the runtime

EOL, end of life, is the day after which a runtime gets no security fixes. Audit puts an upgrade of Node, PHP or Python into the plan
6 months before that day, and when the day has passed. The target is the smallest supported version line with more than 6
months left. After you upgrade, the next audits do not ask again until that line comes near its own EOL.

The upgrade is in the plan also when no package has a known vulnerability. A fix can need a newer runtime earlier. Then the upgrade is
in the plan for that fix.

When a pinned Python package is vulnerable, the plan has the upgrade only when Audit found
[one set of versions](remediation-plan.md#pinned-python-packages) that fits together. Without such a set there is no ordered plan and so no step:
`digest.md` and `summary.md` name the date and the target, and `report.html` names the date.

To change the 6 months, add this to `.zazzles/settings.yaml` in your project:

```yaml
version: 1
runtime:
  upgrade_months_before_eol: 3
```

Use a whole number from 1 to 24. Update all installed Zazzles tools first: an older one stops at a setting that it does not know.
A saved run keeps its number, so a report that you build again does not change.

The reports warn a year before the EOL, whatever you set here.
[Runtime target](../reference/rules/runtime.md#runtime-target) has all cases.

### Java

For a Maven or Gradle project, a row says whether OpenJDK still maintains the Java line. Audit does
not read the vendor of the build yet, the Java of an image, or the support dates and the age of the
packages. The report says so. Look up the Java of your build and of your servers with their vendor.

## Check package freshness

Pass `--package-freshness` to `audit run` or external-file `audit ingest --target` to check the
locked versions of dependencies declared in the selected npm, pnpm or Yarn workspace manifests.
The report adds a sortable table with locked and latest publication
dates, deprecation and stable update evidence. The report separately flags a locked version
at least 365 days old and a package whose last known release was at least 365 days ago.
Prereleases count toward publishing activity. Upgrade candidates use stable releases.
The same data appears in [the findings JSON](../findings-schema.md#runtime-and-package-maintenance).

```bash
./bin/audit run --target "$TARGET" --out ./audit-freshness --package-freshness
```

Repeat `--package-freshness-include NAME` to include specific transitive dependencies from the
selected lockfile scope in the same table. For example, add
`--package-freshness-include @mongodb-js/saslprep` to the command above.

Package freshness sends eligible dependency names to the public npm registry. It never sends
private-registry names or credentials. `--offline` keeps the local lifecycle and inventory
checks and skips freshness requests. The [native audit](../advisory-sources.md#network-activity) can still contact its registry. Use a saved run with `ingest --raw` to replay the
result, including package freshness, with no network access.

See [maintenance rules](../reference/rules/maintenance.md#dependency-maintenance) for how Audit treats
deprecation, stale packages and Composer abandonment.
