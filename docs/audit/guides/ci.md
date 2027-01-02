# Run Audit in CI

[Dependency Audit](../README.md)

Run with `--no-input` and a threshold such as `--fail-on high` if a job should fail on high or
critical advisories. Add `--scope prod` when the gate applies only to production.

An unknown severity meets every configured threshold. A member selection changes the
decision view while the gate still covers the selected scope of the whole project.
See [scoring and severity](../reference/rules/advisories.md#cvss-ordering-and-the-ci-gate).

## GitHub Actions

For a source build with Node.js, set `TARGET` to the trusted application checkout and
run these shell steps from the Zazzles checkout. For other ecosystems, first follow
[Python](../install-tools.md#python) or [PHP setup](../install-tools.md#php-and-composer).
A Maven project needs [OSV-Scanner](../install-tools.md#maven), and no Java or Maven. For a Gradle
project, let an earlier step of the same job
[write the inventory](running.md#java-inventory-from-the-build), then pass it with `--java-inventory`.

Install the repository's Go version and the project's Node.js version. Provision the
[tested package manager or local pin](../install-tools.md#package-manager-pins).
Keep reviewed lockfiles in version control so jobs can reproduce the audit.
For a pnpm job using Corepack, enable its shim and fetch the pin after checkout.

```bash
corepack enable pnpm
(cd "$TARGET" && corepack install)
```

Build and run Audit after setup. The tool check can list managers for ecosystems
the job does not use. The audit needs only the tools for included projects.
This example keeps Audit output in the runner's temporary directory so findings
stay out of public job logs.

```bash
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
./bin/audit tools
./bin/audit run --target "$TARGET" --out "$RUNNER_TEMP/audit" --no-input --fail-on high \
  >"$RUNNER_TEMP/audit.stdout" 2>"$RUNNER_TEMP/audit.stderr"
```

Capture the audit step’s status even if a later step saves results. A job may have a
useful report after a gate failure or incomplete coverage. Check that the files exist
and preserve the original exit code.

## Exit codes

For `audit run`, use this table.

| Code | Meaning |
|---:|---|
| 0 | An audit completed and no configured threshold was met |
| 1 | An advisory met the configured threshold |
| 2 | Invalid command or arguments |
| 3 | Coverage was incomplete or an operation failed |

Exit 3 also covers a run that published everything except
[`remediation-plan.json`](../reference/records.md#remediation-plan) and its page
[`remediation-plan.html`](remediation-plan.md). Standard error then has
`plan: not written: <reason>`. When only the page could not be drawn, the line is
`plan page: not written: <reason>`. In both cases `report.html` says that it has no link to a plan. The recommendations are in `remediation.json`.

Exit 3 takes precedence over a threshold hit. To distinguish incomplete coverage from
a failed operation, check stderr and whether the current run produced a report.
If it did, inspect the project statuses and limits. [Failure rules](../reference/rules/execution.md#failures-and-exit-codes) · [Troubleshooting](troubleshooting.md)

| Command | Meaning of success | Errors |
|---|---|---|
| [Query](../query.md#reading-limits-and-errors) | 0 includes an empty answer | 2 for usage or lookup errors, 3 for unreadable or invalid evidence |
| [Compare](../reference/compare.md#limits-and-errors) | 0 includes `partial` and `incomparable` | 2 for usage or objective errors, 3 for invalid or unsupported evidence |
| [Report and raw replay](../reference/rules/evidence.md#run-folders) | The saved outcome still applies | Check for a replay or rendering failure before interpreting a saved gate |

## Sharing results

- **Public repository** — Keep the run folder, `summary.md` and both output streams out of logs, artifacts, job summaries and comments. They can reveal vulnerable packages.
- **Private repository** — Review paths, registry data and package names before sharing. With appropriate access controls, retain the full folder even after a threshold hit or incomplete run. Use `summary.md` for a job summary or pull request comment.
- **Cache** — To reuse responses across jobs, cache [the shared cache directory](../advisory-sources.md#shared-cache) selected by `--cache-dir` or `ZAZZLES_AUDIT_CACHE`. Keep it separate from evidence and outputs.

## Reading the job summary

`summary.md` presents the verdict, run conditions and **Left open**. The verdict names the [page of the plan](remediation-plan.md), which the folder has beside
it. A project [without steps on the page](results.md#a-project-without-steps-on-the-page) has its table of actions here.
[What was found and what is open](results.md#what-was-found-and-what-is-open) explains the sentences.
It also shows the `--fail-on` result with affected copies at or above the threshold
by scope, incomplete or unaudited projects, run evidence, [support dates](../reference/rules/maintenance.md#support-dates)
and runtime rows needing attention. One line says what the
[publishers' own advisories](../reference/rules/advisories.md#publishers-own-advisories)
add, or that they were not checked. Names, versions, paths and commands appear in code spans. Review any
command before using it.

The summary stays within 60,000 bytes, below the 65,536-character pull request
comment limit. Development rows collapse first, and the list of publisher advisories
shrinks to its counts. The run evidence, support date and runtime
blocks then shrink to one line each. Audit cuts rows from the end of the action
order, keeping production rows longest. Member rows may also be omitted.
The closing line gives omitted counts by kind. Read `digest.md` for omitted rows and lines, or `remediation-plan.html`
and `remediation.json` if [the digest is absent](../reference/manifest.md#digest-availability).

If a job previously searched the summary for advisories, EPSS, known exploitation
or controller details, switch to `findings.json`, [`audit query advisories`](../query.md#advisories)
or [`audit query dep`](../query.md#dep-id-or-name).
