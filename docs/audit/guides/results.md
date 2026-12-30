# Understand an audit report

[Dependency Audit](../README.md)

Start with `report.html` in the output folder you supplied to `--out`.
The [first audit](../README.md#first-steps) uses `./audit-results`.
For saved results, you can read this file without the original project.
If you want to explore first, [choose a sample report](../README.md#explore-sample-reports).

## Check coverage before counting

**Coverage gap** flags what Audit could not establish. For example, Capital's Python project
has package versions from pinned requirements, but no count of separate installations. Its image
declares `python:3.9.10-slim`. The recommendations are checked for Python 3.9.10 and propose `3.11.x`. Confirm which
version actually runs before testing a change.

**Note** says how Audit read a project. It is not a gap and changes no count. For example,
Capital's Yarn frontend says that Audit, not the lockfile, separated its production and
development packages. See [Yarn scope](../reference/rules/ecosystems.md#yarn-scope).

**Some upgrade options could not be verified** means the search was incomplete for part
of the project. Open **Needs a decision** and read the individual cards. **Needs investigation**
means more evidence is needed to choose a fix. A recorded dependency conflict calls for a
choice about the blocking constraint. A likely refactor describes the work a proposed
change may require. These are separate questions.
[Read the corresponding JSON fields](../agents/README.md#when-a-fix-needs-investigation).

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
or missing source cannot establish a zero count. If the report shows findings but
no proposed upgrades, [request candidate evaluation](recommendations.md#read-candidate-recommendations).

### Choose the right count

For supported npm, pnpm and Yarn lockfiles, the verdict counts affected **copies**.
For Python, Composer, Maven and Gradle, check the affected **package versions** in each project.
In a mixed repository, zero affected copies can coexist with vulnerable Python,
PHP or Java packages. For a Maven or Gradle project, the report gives the paths and a fix target and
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
The opening totals distinguish installations, package versions and advisory IDs. Where the
audit lacks installation evidence, start with the package count. A missing plan leaves
projected coverage unassessed.

The report says what is wrong. What to do, and in which order, stands in the
[remediation plan](#read-the-plan-as-a-page), which **Remediation overview** links.

| Section | What to check |
|---|---|
| Needs a decision | Check why each instance or package would remain affected, its possible next step and the saved evidence. For a project with steps in the plan these are the packages that the plan leaves open. |
| All findings | Switch between instances, packages and advisories. The severity of an instance is its highest recorded band. Open its advisory list for individual severities. |

The plan can have no steps for a project, and its page says why. The report then keeps what Audit
recommends for that project. With steps for some projects it stands under
**Recommendations for the other projects**, else under **Package recommendations**. A report without a
plan page has it for every project, under **Proposed remediation plan**.

| Section, only for these projects | What to check |
|---|---|
| Suggested remediation sequence | Beside a plan page it is missing for single recommendations, which have no order. Follow a numbered phase to its changes. For npm, pnpm and Yarn each change counts the additional instances it would clear in the saved project order. |
| Proposed changes, or Package recommendations | Follow a change to its affected instances or packages. **Refactor likely** counts each flagged group once. The remediation agent still needs to review compatibility and test coverage. |

Use **Expandable rows** (the default) to compare selected records, **Report cards** to read open records
or **Split view** to step through matches. Switching layouts keeps your filters, place and
return links across all five lists. **Return** takes you back to the source record.
**Back to list** focuses the selected item in split view. Clear filters to see the full list.

Printing includes the matching details across pages. Reopening the file restores the
[configured layout](saved-audits.md#replay-or-render-without-a-network). With scripts off,
use section links and expand the native disclosures. The full table of what stays open remains
available for reconciliation with `digest.md`.

### Read a package recommendation

Where installation counts are unavailable, the recommendations are saved package actions. Composer
separates runtime prerequisites, lock refreshes, package upgrades and constraint changes.
A pinned Python requirement may have a published fix even when the parent dependency is unknown.
Review each proposed version against the complete requirements before applying it.

**Needs a decision** explains the unresolved choice. A higher parent release might replace an
override, or a Composer conflict might prevent an upgrade. Read the individual options and
blockers. A likely refactor still needs confirmation from the application's callers and tests.

### Follow one finding

1. Start with the highest-severity findings in each scope. Follow a library row to
   its advisories. Each advisory appears once with its title, description, weakness
   and patch version. IDs can include registry IDs and CVEs. When the advisory database
   states no range and the audit tool gives locked versions of one package different ranges
   for an advisory, the patch version lists each range with the versions it is for.
2. Read **Lowest fix** for the installed version. For example, `4 unresolved` means
   four advisories have no verified fixed version. Patch, minor and major describe
   the size of the proposed change.
3. Compare the fix with the release in the [remediation plan](remediation-plan.md). For a project
   without steps there, the row names it, such as `Plan: 16.4.5`. The report warns
   when the version proposed for an affected copy is still in an affected range.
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

An **affected copy** is one installed instance of a package version affected by
one or more advisories. Copies of unknown status appear in run conditions and
are excluded from affected-copy totals.

### What was found and what is open

The **Verdict** and **Left open** sections of `digest.md` and `summary.md`, and the
**Remediation overview** of `report.html`, say in words what the audit found:

| Text | What it means |
|---|---|
| "127 advisories found in 29 package versions: … This report has no step-by-step plan for PHP. All 127 are still open." | Audit counts no installed copies for this project, as for every Python, Composer, Maven and Gradle project. Each advisory counts once. For Maven and Gradle there are no recommendations yet, and the text says so. The text names the file that holds the recommendations. For pinned Python packages with a set of versions it says that the plan is in `remediation-plan.html`. For a project with steps on that page, `report.html` leaves out this sentence and the name of the file. For any other project it lists the recommendations and says so. |
| "The plan covers all 7 affected copies. Nothing has been changed yet." | Every counted copy has an action. The copies stay affected until you apply the changes and run Audit again. The text says when the count is incomplete. |
| "The plan leaves 6 affected copies open, when every planned pull request is merged and holds.", or a table under **Left open** | The plan leaves these copies affected. For a project with steps in `remediation-plan.html` the report counts what that plan leaves. The sentence has the condition of the plan: its pull requests are merged and hold, and where Audit could not check a part of a set, the package manager accepts the set. |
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

Each project has an ordered table of direct dependencies that reach affected
copies, a `runtime-prerequisite` row when the runtime must move, and sets of
refreshes, parent changes or overrides.
A row has one [action class](../reference/rules/planning.md#action-classes), at most
one target and, when available, a [verified command](#read-action-commands).

| Column | How to read the forecast |
|---|---|
| `Alone` | Copies this row could clear on its own. Two rows can reach the same copy, so avoid summing this column. |
| `Clears` | Copies credited to this row after the earlier rows run. `in #n` means row `n` clears this row's copies. A `?`, as in `2?`, means the count is not confirmed: the row's entry says which package to check after the step. Every version forced with npm has one, and [a check](../reference/rules/planning.md#override-commands) after its commands. |
| `Open` | Copies still affected immediately after this row in the printed order. |
| `Leaves` | Copies attributed to this row that remain after the entire plan. See **Needs a decision** for the remaining instances. |

The verdict's [decision set](../query.md#deps) identifies rows and left-open groups
that need extra review in `dependencies.jsonl`. The digest contains the decision
details for the other rows.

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
| How many could the plan clear? | 115 across ten action rows, if the changes work as proposed. |
| How many would remain? | 74 across all scopes. The line does not say how many are in production. |

The plan could clear more than 52 copies and still leave production findings open.
To answer the team's question, check which copies the actions reach.

1. Check **Run conditions** for missing projects or evidence. Inspect the selected scope.
2. Open a step in the [remediation plan](remediation-plan.md). Compare its release with **Lowest fix** in the report, and check which pull request must come first.
3. Filter **Needs a decision** to production. With a full run folder, use the queries below to inspect the totals and group remaining production copies by owner.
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
before writing one yourself. `action.edits`, shown as "Also edit" in `digest.md`, lists the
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
