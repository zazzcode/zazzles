# Save, replay and import audits

[Dependency Audit](../README.md)

Keep the [whole run folder](../how-it-works.md#files-in-a-run) in restricted storage.
Use `report` to render the saved results, `ingest --raw` to rebuild a run in a new
folder, or `enrich` to refresh evidence in an existing folder. Copy the original
before refreshing it if you need to retain the earlier state. For a run that the
[remediation agent](../../agent/how-it-works.md#diagnose-maven-coverage) shall read, set `--target` to the root of
a checkout or a clone whose Git directory Audit can read. Otherwise the run records no revision: a
subdirectory of a clone, a clone in the reftable format and a copy made with `git archive` have none.

## Which run is it?

Each `run`, and each `ingest` of tool files, gets an ID. The header of `report.html` and of `remediation-plan.html` shows it with
the time of the run and the state of the checkout:

> Audit run `01a2c2f7-3ff7-7ad9-b07d-aa068df14c7a` · made 2026-12-29 18:01 UTC · no uncommitted changes

- **Two files with the same ID are from the same run.** IDs sort by time, so the last one is the newest run.
- **"Data hash" says whether the data is the same.** It stands under "Run provenance" in the report and in "Where the plan came from" on the
  plan's page. A replay and `report` keep the ID and the hash. `enrich` keeps the ID and gives another hash. See
  [what the hash covers](../reference/records.md#the-hash-of-the-audit-data).
- **To check a folder,** run [`audit query validate`](../query.md#remediation-plan-record). It says when the plan is from another
  run or from changed data.
- **No such line?** The run was made by an earlier build, which saved no ID. No command adds one: run the audit again.

An earlier build cannot read a folder with an ID. It exits 3 with "invalid or unsupported". Its `run --replace` onto such a folder
exits 2 with "output does not contain recognized audit findings". Give it a new folder.

### The state of the checkout

The revision names a commit. `run.worktree` in `findings.json` says whether that commit is all that was audited. It changes no
finding and no exit code.

| `worktree` | On the pages | When |
|---|---|---|
| `clean` | "no uncommitted changes" | Git reports no change, and Git tracks every lockfile and requirements file that the run read |
| `dirty` | "with uncommitted changes, so the revision is not all that was audited" | A file is changed, staged, deleted or new, or Git does not track such a lockfile, for example because `.gitignore` names it |
| `no_git` | "the folder has no Git" | Neither the target nor a folder above it has a `.git` |
| `unknown` | "not known whether there were uncommitted changes" | All else, such as no `git` on `PATH`, no commit yet, a folder inside a repository, submodules, a sparse checkout, a file marked with `git update-index --assume-unchanged` or `--skip-worktree`, or a question that took over 30 seconds |

Audit asks `git` for this, only to read. It uses no setting of the target, starts no program that the target names, and writes nothing into it. It
also leaves out your own Git settings:

- A file that only your personal ignore list hides makes the checkout `dirty`.
- A lockfile inside a submodule makes it `dirty`, because the outer repository does not track that file.
- A change of only the executable bit or of the line ends reads as `clean`.
- Audit does not see an ignored file that is no lockfile or requirements file.
- A touched file of Git LFS can read as `dirty`.

## Replay or render without a network

To regenerate a report in place, use `./bin/audit report --out ./audit-results`.
To rebuild in a new folder, use the replay example below. Neither operation
requires the original target. Choose a fresh `--out` directory for `ingest` or
review [what `--replace` manages](../reference/rules/evidence.md#run-folders) first.

Without a project preference, new reports, detached exports and raw replays open in **Expandable rows**. To use an
application's layout for a saved export, run
`./bin/audit report --out ./audit-results --report-project /path/to/application`.
Audit reads only that directory's `.zazzles/settings.yaml` for layout selection. The plan keeps the months that
the run saved.
Live runs and imports with a target use the target's settings. An invalid file or
explicit project path stops publication. A missing file or layout selects `rows`.

In version 1 settings, `reports.default_view` accepts `cards`, `rows` or `split`.
The other section, `runtime`, says [when the plan has an upgrade of the runtime](maintenance.md#when-audit-plans-an-upgrade-of-the-runtime).
Audit never writes this file. Check that all installed tools accept the `reports` and `runtime`
sections before adding one. Older remediation agents may reject unfamiliar settings.
Changing the view in the browser lasts until reload and leaves saved evidence untouched.

When a run includes enrichment, the raw manifest records the digest of `findings.json` for the
network-free replay. `--raw` takes the run folder or its `raw/` child; a `raw/` folder copied
alone lacks `findings.json` and `remediation.json` and replays only when the run needed neither.

```bash
./bin/audit ingest --raw ./audit-results --out ./audit-replay
./bin/audit report --out ./audit-replay
```

`findings.json` and `remediation.json` are compact JSON; add `--pretty` to `run`, `ingest` or
`enrich` to indent them, and a replay keeps the recorded choice. See [schemas and encoding](../findings-schema.md#schemas-and-encoding)
and check [compatibility](#compatibility) before replaying an older run.

To credit an upstream project in exported HTML, add
`--source-url https://github.com/OWNER/REPO` to `audit report`.

## Compatibility

| Task | Older bundles |
|---|---|
| [Validate](../query.md#validate) | Legacy validation tolerates additional properties. Check each file’s result and notices. |
| [Read saved records](../query.md#older-run-folders) | Missing records can be rebuilt in memory. Without the saved graph, paths and copy IDs can be less precise. |
| Query, compare or report a run with fields that this build does not have | They exit 3, and `audit report` leaves the plan unchecked. The message says that another build made the run. Run the audit again, or [reevaluate it](#evaluator-migration). |
| [Explain a release](../query.md#release-name-version) | An evaluator mismatch exits 3. Migrate the bundle first. |
| Replay | A different candidate evaluator requires `--reevaluate`. Keep the original and compare provenance. If Audit says that another build made the bundle, run the audit again. For a comparison, make both audits, before and after, with the same build. |
| Render recommendations | Retain the [raw evidence](../reference/candidate-data.md#replay-and-registry-provenance) for validation. |
| [Compare](../reference/compare.md#output) | Inspect binding and legacy downgrades before claiming clearance. |

### Evaluator migration

To reevaluate saved inputs with the current evaluator, write to a new folder.

```bash
./bin/audit ingest --raw ./audit-results/raw --reevaluate --out ./audit-results-migrated
```

The new folder holds the reevaluated companion and records `reevaluated_from`; the original
folder is not changed. Reevaluation reads only the saved inputs and needs no network.

## Import tool output

This is not available for a Maven or Gradle project: `audit run` makes its packages, so an import marks the
project `failed`. The other projects are read.

Set `TARGET` to the checkout that produced the reports. Audit records the revision
of that checkout at import time. Use a fresh output directory and replace the
example filenames and tool versions with the ones from your capture. Supply
`--tool-version` only for versions you know.

External-file ingest has no usage scan. It can contact [advisory services](../advisory-sources.md#network-activity).
The examples use `--offline` to skip advisory requests. Eligible cached answers can still contribute.

### npm and pnpm

Use the original project and lockfile. For the default scope or `--scope dev`,
supply [both passes](../reference/rules/discovery.md#production-and-development).
For `--scope prod`, supply just the production report.

```bash
./bin/audit ingest --target "$TARGET" --out ./audit-saved-npm --offline \
  --npm-all npm-all.json --npm-prod npm-prod.json --tool-version npm=12.2.0
```

For pnpm, use `--pnpm-all` and `--pnpm-prod` with pnpm's reports and version.
For a nested project, prefix each filename with its target-relative directory
and `=`, for example `--pnpm-prod 'apps/web=web-prod.json'`.

### Python

To ingest saved Python JSON, select each file with `project::input=output.json`. Paths in
`input` are relative to the project, and `.` selects the target root.

```bash
./bin/audit ingest --target "$TARGET" --out ./audit-saved --offline \
  --osv-python 'services/api::uv.lock=uv.json' \
  --osv-python 'services/api::poetry.lock=poetry.json' \
  --pip-prod 'workers::requirements.txt=worker.json'
```

Use `--pip-all` for a saved requirements report from either scope and `--pip-prod` for a
production input. The `[dir=]file` shorthand works when only one matching input exists.
Raw replay reconstructs the same coverage without running either tool.

### Composer

Keep the matching `composer.json` and `composer.lock` under `--target`.
For the default scope or `--scope dev`, supply both `--composer-all [dir=]file`
and `--composer-prod [dir=]file`. Audit compares the all-packages report with
the production report to [check development coverage](../how-it-works.md#php-audits).
For a production-only import, use just the production pass with `--scope prod`.

```bash
./bin/audit ingest --target "$TARGET" --out ./audit-saved-php --offline \
  --scope prod --composer-prod composer-prod.json --tool-version composer=2.11.4
```

After any import, [check coverage](results.md#check-coverage-before-counting)
and confirm the recorded project, scope and [tool versions](../findings-schema.md#run-provenance)
match the captured reports.
