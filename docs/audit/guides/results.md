# Understand an audit report

[Dependency Audit](../README.md)

Start with `report.html` in the output folder you supplied to `--out`.
The [first audit](../README.md#first-steps) uses `./audit-results`.
For saved results, you can read this file without the original project.
If you want to explore first, [choose a sample report](../README.md#explore-sample-reports).

## Check coverage before counting

**Coverage gap** flags what Audit could not establish. For example, Capital's Python project
has package versions from pinned requirements, but no count of separate installations. Its image
declares `python:3.9.10-slim`. Confirm which version actually runs.

**Note** says how Audit read a project. It is not a gap and changes no count. For example,
Capital's Yarn frontend says that Audit, not the lockfile, separated its production and
development packages. See [Yarn scope](../reference/rules/ecosystems.md#yarn-scope).

Compare the project list and scope with what you meant to audit. Check **Run conditions**
and the coverage and limits section for missing inputs. Use the [project status](../findings-schema.md#projects)
to decide what the result supports.

| Status | What to do |
|---|---|
| `audited` | Review scope, limits and any incomplete inputs before interpreting the findings. |
| `excluded` | Confirm the project was intentionally outside the ecosystem filter. |
| `unsupported` | Record the gap. Audit cannot establish a result for that project. |
| `no_lockfile` | [Prepare a supported input](running.md#choose-an-input) and run again. |
| `failed` | Read the reason and [troubleshoot](troubleshooting.md). Keep any findings from completed inputs. |

If the audit found nothing, report which projects and scopes were checked. A failed
or missing source cannot establish a zero count. If there are findings and
no remediation plan, [request candidate evaluation](recommendations.md#read-candidate-recommendations).

### Choose the right count

For supported npm, pnpm and Yarn lockfiles, the verdict counts affected **copies**.
For Python, Composer, Maven and Gradle, check the affected **package versions** in each project.
In a mixed repository, zero affected copies can coexist with vulnerable Python,
PHP or Java packages. For a Maven or Gradle project, the report gives the paths and a fix target, and there is
[no upgrade plan yet](../reference/rules/ecosystems.md#maven-fix-targets).

Open the project's library list and check the installed version, scope and
advisories. A Composer package can appear solely because its publisher marked
it abandoned. [Check its advisory list](../findings-schema.md#libraries-and-paths)
before counting it as vulnerable.

With a saved run folder, check [exposure by unit](../reference/records.md#run-evidence).

```bash
./bin/audit query evidence --bundle ./audit-results --section exposure
```

For the scope you audited, compare `projects_covered` with `projects_total` for each
unit. Report `affected_records` and `affected_copies` separately. A `null` count
means the figure is unavailable. Read its `reason` before drawing a conclusion.

## Read the first screen

Check **Coverage & limitations** and follow **Run settings** for the saved scope and options.
The opening totals are the installations and the advisory IDs. Where the audit counts no installations, as for
Python and PHP, the package count stands there or in the sentence below the totals.

The report says what is wrong and never what to do. **Overview** says what was found, and one
sentence there links the [remediation plan](#read-the-plan-as-a-page) or says why there is no link.

| Section | What to check |
|---|---|
| Overview | How many instances, or packages where Audit counts no installations, and how many advisories are affected, by severity, and what could not be audited. |
| Coverage & limitations | The inputs, sources and limits of the run. |
| Direct dependencies that bring in an affected package, under **Saved dependency records** | What your manifest declares, what is installed, and places in the code that use it. A place is a hint. |
| All findings | Switch between instances, packages and advisories. The severity of an instance is its highest recorded band. Open its advisory list for individual severities. The details of a package have its **Required ranges**: which packages require it, and in which versions. For npm, pnpm and Yarn they also have its **Dependency paths**. That list can lack a package, and the page says so: for Composer and Python, Audit does not count installed copies, and for Yarn the list has no peers. |
| No single fix recorded | The packages for which Audit recorded no single release as the fix. Each row says how many of its advisories name a fixed release, or gives the reason. |

What Audit recommends is on the [plan's page](remediation-plan.md) and in `remediation.json`. For a project without steps on the page, look in [`digest.md`](#read-the-digest).
The report says the same with and without a plan page.

Use **Expandable rows** (the default) to compare selected records, **Report cards** to read open records
or **Split view** to step through matches. Switching layouts keeps your filters, place and
return links across all three lists. **Return** takes you back to the source record.
**Back to list** focuses the selected item in split view. Clear filters to see the full list.

Printing includes the matching details across pages. Reopening the file restores the
[configured layout](saved-audits.md#replay-or-render-without-a-network). With scripts off,
use section links and expand the native disclosures.

### Follow one finding

1. Start with the highest-severity findings in each scope. Follow a library row to
   its advisories. Each advisory appears once with its title, description, weakness
   and its affected and fixed versions. IDs can include registry IDs and CVEs. When the advisory database
   states no range and the audit tool gives locked versions of one package different ranges
   for an advisory, **Affected and fixed versions** lists each range with the versions it is for.
2. Read **Lowest fix** for the installed version. For example, `4 unresolved` means
   four advisories have no verified fixed version. Patch, minor and major describe
   the size of the change to that version. **No single fix recorded** does not mean that no fix exists:
   read the fixed versions of each advisory.
3. Compare the fix with the release in the [remediation plan](remediation-plan.md).
   Review the [proposed change](recommendations.md#read-the-proposed-change) before acting.

Use the section index for maintenance, runtime lifecycle, services, images, coverage,
other [counting units](../reference/terms.md), [run evidence](../reference/rules/evidence.md#run-evidence)
and provenance. For an advisory summary, use [`audit query advisories`](../query.md#advisories)
with `--bundle ./audit-results --id <ID>`. Full references and source evidence are in `findings.json`.

## Read the plan as a page

`remediation-plan.html` beside the report shows the plan in pull requests, with what to decide
and, when the plan has two phases, where you can stop. [Read the remediation plan](remediation-plan.md).

## Read the digest

By default `run`, `ingest` and `enrich` write `digest.md` and `dependencies.jsonl` beside
`report.html`; `report` re-renders `digest.md` from the stored records. The console prints a
[verdict line](#worked-example) after the report path.

`digest.md` has the facts of the report in short, the conditions of the run and what stays open. Its
**Verdict** names the page that says what to do, and the command that prints the same steps for a program:

```text
What to do, and in which order: `remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`.
```

When only some projects have steps on the page, the sentence names them. Of the others, an npm, pnpm or Yarn project
whose copies Audit counted has [a table in the digest](#a-project-without-steps-on-the-page), and a project with advisories and no
counted copies has a sentence that says there is no plan. A project with no known advisory can have neither.

The page does not have two warnings, so the two files have them after the verdict, under **Check before you follow the
page**: a package that a step removes can have an install script, and a step installs a package of unknown age. The
section names five rows at most and counts the rest. It is there only when a row has such a warning.

An **affected copy** is one installed instance of a package version affected by
one or more advisories. Copies of unknown status appear in run conditions and
are excluded from affected-copy totals.

### What was found and what is open

The **Verdict** and **Left open** sections of `digest.md` and `summary.md` say in words what the audit found.
The **Overview** of `report.html` has the same words without those about the plan. For Python and PHP it adds that Audit counted no installed copies:

| Text | What it means |
|---|---|
| "127 advisories found in 29 package versions: … All 127 are still open. `remediation-plan.html` says what the plan leaves open." | Audit counts no installed copies for this project, as for every Python, Composer, Maven and Gradle project. Each advisory counts once. For Maven and Gradle there are no recommendations yet, and the text says so. When the project has no steps on the page, the text says "This report has no step-by-step plan for PHP." and names the file that holds the recommendations. `report.html` has the counts and leaves out what the text says about a plan and recommendations. |
| "The plan covers all 7 affected copies. Nothing has been changed yet." | Every counted copy has an action. The copies stay affected until you apply the changes and run Audit again. The text says when the count is incomplete. |
| "The plan leaves 6 affected copies open, when every planned pull request is merged and holds.", or a table under **Left open** | The plan leaves these copies affected. The sentence has the condition of the plan: its pull requests are merged and hold, and where Audit could not check a part of a set, the package manager accepts the set. |
| "Not audited: …" or "Not fully audited: …", then "This is not a clean result." | Audit stopped before the project was complete. The text gives the recorded reason. |
| "No known advisories found." | Every requested project was audited and none has a known advisory. The text says when one of these applies: a scope that was not requested, excluded projects, packages that Audit could not check, advisories in pnpm's own packages, or findings of an [image report](../image-os-evidence.md). |
| "The packages' own publishers were not asked." or "The check with the packages' own publishers is not complete." | An advisory that only a [publisher](../reference/rules/advisories.md#publishers-own-advisories) lists can be missing. The text stands behind "No known advisories found.", or else behind "The plan covers all …" or "No affected copy is in the selection …". |

Counts of copies and their table appear only when Audit found affected copies, and only for the
scope you requested. `report.html` names the projects that its counts of instances do not include.

"No known advisories found." covers the packages that Audit checked. It does not cover
[GitHub Actions or container images](../README.md#known-limitations), apart from the findings of an
image report. When a recorded limit leaves some packages unchecked, the text names it: "Not checked:
the packages that the listed ones bring in, if the requirements files do not list them." With several,
it names the most important one and how many more **Limits** in the run conditions gives.
[Limits](../reference/rules/evidence.md#limits)

### A project without steps on the page

An npm, pnpm or Yarn project has no steps on the page when it has nothing affected, when the run was made without
`--remediation-facts`, when Audit could not place the steps, or when there is no page. The page, where there is one,
says why. Only then `digest.md` and `summary.md` have an ordered table of its direct dependencies that reach affected
copies, with a `runtime-prerequisite` row when the runtime must move. With nothing affected, the table is empty. `digest.md` also has the commands and the sets of
refreshes, parent changes or overrides.
A row has one [action class](../reference/rules/planning.md#action-classes), at most
one target and, when available, a [verified command](#read-action-commands).

| Column | How to read the forecast |
|---|---|
| `Alone` | Copies this row could clear on its own. Two rows can reach the same copy, so avoid summing this column. |
| `Clears` | Copies credited to this row after the earlier rows run. `in #n` means row `n` clears this row's copies. A `?`, as in `2?`, means the count is not confirmed: the row's entry says which package to check after the step. Every version forced with npm has one, and [a check](../reference/rules/planning.md#override-commands) after its commands. |
| `Open` | Copies still affected immediately after this row in the printed order. |
| `Leaves` | Copies attributed to this row that remain after the entire plan. **Left open** lists the copies that no row clears. |

The verdict's [decision set](../query.md#deps) identifies rows and left-open groups of such a project
that need extra review in `dependencies.jsonl`. The digest contains the decision
details for the other rows. For every project, `audit query deps --decision` prints these records. It prints nothing when no row needs a look, and for PHP, which has no rows.

### When the files are absent

If the rows cannot be reconciled or a record exceeds its budget, Audit can omit
both files without changing the exit code. Check for [digest limits](../reference/manifest.md#digest-availability)
and review `findings.json` and the available evidence.

## Worked example

Suppose a team auditing an npm project wants to know whether the proposed
upgrades will clear every affected production copy. The console shows this illustrative verdict.

```text
189 affected copies (52 prod): 115 planned in 10 rows, 74 left. See audit-results/digest.md
```

| Question | What the verdict tells you |
|---|---|
| How many copies are affected now? | 189 in total, including 52 in production. |
| How many could the plan clear? | 115 across ten records of `dependencies.jsonl`, if the changes work as proposed. |
| How many would remain? | 74 across all scopes. The line does not say how many are in production. |

The plan could clear more than 52 copies and still leave production findings open.
To answer the team's question, check which copies the actions reach.

1. Check **Run conditions** for missing projects or evidence. Inspect the selected scope.
2. Open a step in the [remediation plan](remediation-plan.md). Compare its release with **Lowest fix** in the report, and check which pull request must come first.
3. Read what the plan leaves open. With a full run folder, use the queries below to inspect the totals and group remaining production copies by owner.
4. [Capture a baseline](../reference/compare.md#capture-context) before changing the lockfile.
   After the change, verify the result. The 115 are a forecast.

```bash
./bin/audit query summary --bundle ./audit-results --units
./bin/audit query residual --bundle ./audit-results --scope prod --by owner
```

For a real example, open OWASP Juice Shop in the [shared gallery](../README.md#explore-sample-reports).
Its root and Angular frontend have separate lockfiles. Check both projects before
drawing a conclusion about the whole application. Use the saved HTML for this
exercise. The commands above expect a run folder from your own audit.

## Read action commands

Audit prints commands only for templates confirmed by a manual integration check.

| Tool | Verified templates |
|---|---|
| npm 12 | `npm install`, `npm update`, `npm uninstall` and version-scoped `npm pkg set 'overrides[<name>@<from>]=<to>'` |
| Yarn 1 and Yarn 4 | Install, remove, override and, for Yarn 4, refresh: the [table of the Yarn commands](../reference/rules/planning.md#yarn-commands) |
| pnpm | none |

A pnpm row has no command on any version. `pnpm add` and `pnpm remove` also bring the whole
project in line with its files and resolve peers again, so Audit cannot show that a command
changes only what its row names; the [planning rules](../reference/rules/planning.md#pnpm-commands)
say what was tried. Edit each manifest the row names and follow the steps of the pnpm card.

Until 2026-12-23 pnpm 12 rows had commands, and they were wrong in many of the same cases. A
bundle saved before that still holds them, and `audit report` shows a saved bundle as it is. Do
not run a pnpm command from such a bundle: make its plan again with `audit ingest --raw`.

If an action has no command, check `action.command_reason` in the
[dependency record](../reference/records.md#digest-and-dependency-records)
before writing one yourself. `action.edits`, shown as "Also edit" in a table of `digest.md`, lists the
other declarations the same action changes; edit each of them too. It holds up to 20 of them, and
`action.edits_more` counts the rest. Find those among the project's other dependency records with
the same `name` and `installed` version. Two kinds are not found that way, so check the lockfile
afterwards: a declaration under another name (an alias), and a declaration of another package.
Declarations of other packages come first in the list, so one is missing only when they alone do
not fit.

| Reason | What to do |
|---|---|
| `command_conflicts_earlier_row` | [Review the earlier action](../reference/rules/planning.md#override-commands). Resolve the conflicting targets before applying either change. |
| `declaration_covers_override` | [Change your own declaration first](../reference/rules/planning.md#override-commands), so that it no longer covers the copies that are forced. |
| `opaque_declaration` | Inspect the original dependency declaration to understand what it resolves to. |
| `no_command_for_class` | Review the action class to determine whether a package-manager command applies. |
| `template_not_implemented` or `template_unverified` | Consult the documentation for your package manager and version before choosing a command. |

[Route preference](../reference/rules/planning.md#route-preference-for-a-left-copy) · [Action classes](../reference/rules/planning.md#action-classes) ·
[Record fields](../reference/records.md#digest-and-dependency-records)

## Investigate a row

To ask a saved run folder one question without loading its JSON files, use `audit query`, which
reads only that folder and never the network. Substitute a package and version from your run for `request@2.88.0`.
`why` knows the installed copies of npm, pnpm and Yarn projects. For Python and PHP it answers `unknown_id`: read `remediation.json` there.

```bash
./bin/audit query deps --bundle ./audit-results --decision
./bin/audit query why request@2.88.0 --bundle ./audit-results
```

[Query a saved audit](../query.md) lists every subcommand. `audit query evidence` prints the run
evidence that `evidence.json` holds, and `audit query runtime` the runtime lifecycle rows.

## Verify the change

If you followed the first audit without `--comparison-context`, save that run and
capture a new baseline while the original inputs are still available. Keep the
[project lineage and baseline revision](../reference/compare.md#capture-context)
the same for both runs. For a frozen fixture, supply receipts matching each run's responses.
If the original state is unavailable, disclose the missing context.

[Follow the comparison example](../reference/compare.md#compare-two-saved-audits)
to audit the changed state and compare the two folders offline. A disappeared advisory
alone does not prove that the dependency was fixed.

Inspect [comparison status and evidence](../reference/compare.md#consumer-checks).
A lifecycle schedule change alone clears no findings. For available formats,
filters and chains see [comparison options](../reference/compare.md#compare-two-saved-audits).
