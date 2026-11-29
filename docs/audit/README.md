# Dependency Audit user documentation

[Zazzles documentation](../README.md) · [Dependency Audit module](../../audit/README.md)

Dependency Audit finds known vulnerabilities in npm and pnpm projects. Point it at a repository
to see projects, dependency scopes, affected versions, advisory evidence, and available fix targets.

## First steps

[Build audit and install the project tools](install-tools.md). From the Zazzles checkout, set
`TARGET` to a trusted Node project and choose a new or empty output directory.

```bash
./bin/audit tools
./bin/audit run --target "$TARGET" --out ./audit-results
```

Open `audit-results/report.html`. Start with the repository overview, then click a finding row
or activate its advisory summary with the keyboard to expand its details. Each production or
development and test table starts with its highest-severity findings. The default `--scope all`
includes both sections. An advisory affecting both scopes counts once in each scope and once in
the project total. Use `--scope prod` for production only or `--scope dev` for development
only. In a mixed-language repository, `--ecosystems npm,pnpm` marks other projects as excluded.

`--out` is required for runs and ingest. Use `--replace` to replace the managed files in a
previous run folder. Keep the full run folder to replay an audit without the original target.

```bash
./bin/audit ingest --raw ./audit-results/raw --out ./audit-replay
./bin/audit report --out ./audit-replay
```

For JSON captured independently, supply the project and its lockfile through `--target` and pass
the files with `--npm-all`, `--npm-prod`, `--pnpm-all` or `--pnpm-prod`. Prefix a file with
`dir=` for a nested project. Supply known historical versions with `--tool-version npm=12.2.0`.

## CI and exit codes

Run with `--no-input` and a threshold such as `--fail-on high` if a job should fail on high or
critical advisories. Add `--scope prod` when the gate applies only to production. Upload the run
folder and use `summary.md` in the job summary.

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
| [Audit rules](rules.md) | How to interpret results, limits, paths and fixes |
| [Findings schema](findings-schema.md) | Fields and provenance for CI and Agent consumers |
