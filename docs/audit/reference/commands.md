# Commands and options

[Dependency Audit](../README.md)

Examples use `audit` on `PATH`. From a source checkout, substitute `./bin/audit`.
Replace `DIR` with the trusted project path and `NEW` with a fresh output
directory. `BUNDLE`, `BASE` and `CHANGED` are existing run folders. The
[agent workflow](../agents/README.md) explains which commands to use when
the original evidence must stay unchanged.

| Task | Command pattern | Effect |
|---|---|---|
| Get help | `audit --help`, `audit run --help` | Lists the commands, or the options of one command. |
| [Check tools](../install-tools.md) | `audit tools` | Checks available executables, versions and flags. Project pins can change the effective version. |
| [Audit a project](../guides/running.md) | `audit run --target DIR --out NEW` | Discovers projects, runs detection and writes a bundle. |
| [Import tool files](../guides/saved-audits.md#import-tool-output) | `audit ingest --target DIR --out NEW` plus input flags | Associates supplied detector JSON with matching inputs. |
| [Replay](../guides/saved-audits.md) | `audit ingest --raw BUNDLE --out NEW` | Rebuilds a folder from saved evidence offline. |
| [Refresh evidence](../advisory-sources.md#advisory-lookups) | `audit enrich --out BUNDLE` | Refreshes an existing bundle using eligible cache entries or lookups. Without `--remediation-facts`, the new [plan record](records.md#remediation-plan) and its [page](../guides/remediation-plan.md) have no ordered plan. |
| [Render](../guides/saved-audits.md#replay-or-render-without-a-network) | `audit report --out BUNDLE` | Regenerates HTML and Markdown from a saved audit offline, and writes the [plan record](records.md#remediation-plan) and its [page](../guides/remediation-plan.md) again. Without `raw/` it leaves both as they are. With a [record of the work](records.md#the-record-of-the-work) in the folder it leaves the plan as it is and draws the page from both, also without `raw/`; when that record does not fit, it leaves both and exits 3. It does the same with [links and states that you wrote into the page](../guides/remediation-plan.md#write-the-states-into-the-page). |
| [Keep the plan](../guides/remediation-plan.md#keep-the-plan-in-your-project) | `audit plan save --bundle BUNDLE --target DIR` | Proves the plan of the run and writes it into the plans folder of the project, `.zazzles/plans/audit` without a setting, with its page and a file for the progress. It carries work that has begun over to the new plan. |
| [Draw the page again](../guides/remediation-plan.md#keep-the-plan-in-your-project) | `audit plan draw --target DIR` | Draws the page in the plans folder from the plan and the progress. Changes no other file. |
| [Query](../query.md#command-line) | `audit query summary --bundle BUNDLE` | Reads a saved run. `query schema <kind>` needs no bundle, and `query plan --target DIR` reads the plan in the project. |
| [Compare](compare.md) | `audit compare --before BASE --after CHANGED` | Prints a comparison without changing the folders. |

## Select inputs and outputs

- `run` — [`--ecosystems`, `--scope` and repeatable `--member`](../guides/running.md), [`--timeout`](rules/execution.md#timeouts-and-cancellation), [`--no-input` and `--fail-on`](../guides/ci.md). Use [`--comparison-context`](compare.md#capture-context) on **both** runs when verifying changes.
- `run` — repeatable [`--java-inventory dir=file`](../guides/running.md#java-inventory-from-the-build) audits the Gradle or Maven project in `dir` from the CycloneDX file that its own build wrote.
- External `ingest` — [Tool files and `--tool-version`](../guides/saved-audits.md#import-tool-output). For a Yarn project, `--osv-yarn [dir=]file` supplies saved output of `osv-scanner scan source --lockfile yarn.lock --format json --no-resolve --all-packages`; the lockfile and manifests are read from `--target`. For a saved bundle use `--raw` instead. See [`--reevaluate`](../guides/saved-audits.md#evaluator-migration) for evaluator changes.
- `run` and `ingest` — [`--out` and `--replace`](rules/evidence.md#run-folders). With `run`, `ingest` and `enrich`, [`--pretty`](../findings-schema.md#schemas-and-encoding) indents findings and remediation JSON. Replay preserves the recorded encoding.
- `report` — [`--source-url`](../guides/saved-audits.md#replay-or-render-without-a-network) credits an upstream project. Use `--report-project DIR` to read that project’s opening layout for a saved HTML report.

## Choose evidence

| Need | Options and limits |
|---|---|
| Advisory lookups | [`--sources`, `--offline`, `--max-age`, `--cache-dir`, `--no-cache`](../advisory-sources.md). Native tools can still contact registries during a live run. |
| Candidates | [`--remediation-facts`, `--min-release-age` and `--evaluation-trace`](../guides/recommendations.md). [`--inspect-artifacts`](rules/planning.md#archive-inspection) requires remediation facts. They add nothing for Maven and Gradle yet, apart from `--min-release-age`, which decides [the age of a fix target](rules/ecosystems.md#age-of-a-fix-target) there without remediation facts. |
| Publisher advisories | `--publisher-advisories` in a live run or external ingest. It adds the advisories that a package's own GitHub repository publishes to the [findings](../findings-schema.md#publisher-advisories). Audit recommends no version that these advisories cover. One case stays: when the audit tool's own fix is an upgrade of a parent package, that version is still shown, as a candidate with the parent's open advisories under `unresolved`. [What the states mean and what leaves the machine](rules/advisories.md#publishers-own-advisories). |
| Usage | [`--usage-scan=off`](../guides/recommendations.md#usage-scan) skips the npm, pnpm and Yarn reference scan. |
| Maintenance | [`--package-freshness` and `--package-freshness-include`](../guides/maintenance.md) for npm, pnpm and Yarn in a live run or external ingest. Not built yet for Maven and Gradle. |
| Observed runtimes | [`--runtime-evidence` and `--php-runtime-evidence`](../how-it-works.md#runtime-lifecycle) for measured releases. |
| Container OS packages | [`run --image-report`](../image-os-evidence.md) for each binding. |

Check [exit codes](../guides/ci.md#exit-codes) before using the output in an automated decision.
