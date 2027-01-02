# Troubleshoot an audit

[Dependency Audit](../README.md)

First identify the command and its [exit status](ci.md#exit-codes).
Use the current run’s stderr and output folder. A previous report may describe different inputs.

## Live runs

| Symptom | What to check next |
|---|---|
| `./bin/audit` cannot be found | Run from the Zazzles checkout after [building Audit](../install-tools.md#every-user), or use `audit` if installed on your `PATH`. |
| The output folder already contains a run | Choose a new `--out` path. Only use [`--replace`](../reference/rules/evidence.md#run-folders) when you intend to replace managed files. |
| Missing or untested tool | Run `audit tools` in the same shell. Check [trusted paths and pins](../install-tools.md#package-manager-pins), [Python setup](../install-tools.md#troubleshoot-a-run) or [Composer versions](../install-tools.md#php-and-composer). |
| `no_lockfile` or skipped inputs | Check [supported inputs](running.md#choose-an-input). Create and review the appropriate lockfile in a trusted checkout. Python locks take precedence over requirements. |
| A Maven project is `failed` | Read the reason. When Maven Central does not hold a package or a parent, first check its name and its version. It can also come from a private repository, which Audit does not read. Then let the build [write an inventory](running.md#java-inventory-from-the-build) and supply it with `--java-inventory <dir>=<file>`; the report names the directory. When the reason names a declaration, such as "it has no version" or a misspelt element, correct the file at that place: Maven refuses it too. Only a value that the build sets on its command line, in `settings.xml` or in `.mvn/maven.config` needs an inventory instead. "Maven Central could not be read" is a network problem: run again. See the [Maven rules](../reference/rules/ecosystems.md#maven). |
| A Gradle project is `unsupported` (`jvm`): "Audit does not read Gradle build files" | Let its build [write an inventory](running.md#java-inventory-from-the-build) and supply it with `--java-inventory`. |
| "the supplied inventory … could not be read" | The file is missing, over a [bound](running.md#the-flag-and-its-limits), or no CycloneDX JSON of version 1.4 to 1.7. Write it as JSON, not XML. |
| "the supplied inventory names no Maven package with a version" | The file holds no component with a `pkg:maven/` package URL that names a version. Check the configurations or scopes that the build plugin included. |
| Workspace selection fails | Run at the shared lockfile root. Check target-relative member paths, ownership and [excluded member locks](../reference/rules/discovery.md#projects-and-workspaces). |
| Exit 0 with findings | Check whether you configured [`--fail-on`](ci.md#exit-codes) and which scope it covered. The first audit has no gate. |
| Exit 3 with findings | Check failed projects and incomplete inputs. Coverage failure takes precedence over a gate hit. Preserve supported findings and name the missing evidence. |
| Exit 3 without a report | Inspect stderr for an operation failure, [timeout](../reference/rules/execution.md#timeouts-and-cancellation), invalid tool configuration or unusable output folder. Use a fresh directory for a retry. |
| Empty results or differing counts | Check project status, exclusions, scope, [counting units](../reference/terms.md) and [source status](../query.md#evidence). |
| Slow advisory enrichment | Check [NVD rate limits and key setup](../advisory-sources.md#setup-nvd-api-key) and the shared cache. |
| No recommended upgrade | Check whether [candidate evaluation](recommendations.md) was requested, the release-age policy, evidence gaps and runtime constraints. |

## Saved runs

| Symptom | What to check next |
|---|---|
| Missing or stale `evidence.json` | Use [`audit query evidence`](../query.md#evidence) to rebuild the answer offline. Exit 3 with `evidence_limit` means required sections could not fit. |
| `remediation-plan.json` is missing, stale, from another build or refused | Run [`audit query validate`](../query.md#remediation-plan-record) in the default format. It prints nothing for a missing file. `audit report --out <run folder>` writes the file again from a folder that has `raw/`; copy the folder first to keep the original. If a saved file that it needs is changed or missing, `report` leaves an old record in place and prints `was not checked against the evidence` with the reason: use an intact copy of the folder. After `plan: not written`, read the reason on that line. `digest.md` shows its plan as before, and `report.html` has no link to a plan. |
| `remediation-plan.html` is missing or looks old | It is drawn from `remediation-plan.json`. Run `audit report --out <run folder>` on a folder with `raw/`; copy the folder first to keep the original. Without `raw/`, `report` draws none. If a saved file that the record is made from is changed or missing, `report` leaves record and page as they are and prints `plan: remediation-plan.json was not checked against the evidence: <reason>`: use an intact copy of the folder. After `plan page: not written`, the record and the other files are there, the exit code is 3, and the reason is on that line. After `list: the pull requests in remediation-plan.html were not carried over`, somebody [wrote into the page](remediation-plan.md#write-the-states-into-the-page), and its list is about another plan, has a mistake or is not found because another tool wrote the page again: correct the list, write the states into `remediation-work.json`, or move the page away to get a new one. `validate` does not check the page. |
| `audit plan save` says `Put that plan back first` | Work on the plan [in your project](remediation-plan.md#when-work-on-an-earlier-plan-has-begun) has begun, and that plan is missing or was changed, so Audit cannot carry the work over. Take `remediation-plan.json` from Git, or save the run that it came from again. If somebody changed `plan_sha256` in `remediation-work.json`, put the SHA-256 of that plan back before. Then save the new run. |
| `plan_not_usable`, or `audit plan draw` stops | The message names the file. `it is about plan …` means that `remediation-plan.json` is not the one that the work file follows: take the plan from Git, or save the same run again. `was made by algorithm …` means that another version of Zazzles saved it: run Audit again and save the new plan, which keeps the progress, or use that version. |
| Missing digest or dependency records | Check [publication limits](../reference/manifest.md#digest-availability). Older folders may support [in-memory reconstruction](../query.md#older-run-folders). |
| Replay or validation fails | Keep the original unchanged. Confirm you retained the full folder, review [validation errors](../query.md#validate) and check for [evaluator mismatch](saved-audits.md#compatibility). |
| Query returns no rows | Check combined filters and the saved member selection. Exit 2 can indicate an ambiguous or unknown ID. [Query errors](../query.md#reading-limits-and-errors) |
| Comparison exits 0 but cannot establish a fix | Check [binding, coverage and precision](../reference/compare.md#consumer-checks). If context is missing and both states are available, [recapture them](../reference/compare.md#capture-context) with the original lineage and baseline revision. For frozen fixtures, use each run’s own receipts. |
