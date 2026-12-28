# Runtime and dependency maintenance

[Dependency Audit](../README.md)

## Check runtime support

Audit assesses recognized Node.js, Python, PHP and Java declarations on every run.
Check the worst status and evidence limits in the run conditions, then expand the rows
for the affected environment. `summary.md` shows up to ten rows needing attention.
Lifecycle changes no finding count, exit code or `--fail-on` result.

Use `--runtime-evidence FILE` for a [measured deployment release](../how-it-works.md#runtime-lifecycle).
With `--remediation-facts`, inspect the target, fallback, evaluation runtime and blockers
alongside the schedule-based suggestion.

```bash
./bin/audit query runtime --bundle ./audit-results --runtime node --declarations
```

[Runtime lifecycle](../how-it-works.md#runtime-lifecycle) explains the sources, statuses, saved
capture and what the remediation Agent reads.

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
