# Verify dependency changes

[Dependency Audit](../README.md) · [Query one run](../query.md)

[Capture context](#capture-context) · [Objectives](#objective) · [Output](#output) · [Consumer checks](#consumer-checks) · [Evidence](#comparison-evidence) · [Errors](#limits-and-errors)

**Exit 0 means the comparison ran.** Check `status`, `binding` and `coverage` before
crediting a fix. A descriptive comparison has no objective verdict.

## Compare two saved audits

`audit compare` checks two saved folders, a baseline and a changed state.
It reports findings that cleared, remain, appeared or cannot be decided.
It can also read a parent folder and an objective. The comparison runs offline,
without running package managers, reading either checkout or modifying a bundle.
The same inputs and options produce the same output wherever the folders are copied.

**Already have both folders?** Skip to [compare the results](#compare-the-results).
If either run lacks comparison context, the pair is unbound. You can still inspect
differences, but an absent copy alone cannot establish a fix.

### Capture the baseline

Set [`TARGET`](../README.md#first-steps) to your trusted project and save a
[context declaration](#capture-context) as `./context.json`. Use new output
folders outside the target. These two `run` commands are live audits and can
[contact external services](../advisory-sources.md#network-activity).

```bash
./bin/audit run --target "$TARGET" --no-input --out ./before --comparison-context ./context.json
```

Check [coverage](../guides/results.md#check-coverage-before-counting) before editing.
Keep `./before` unchanged. Apply and test the intended dependency change separately.

### Capture the changed state

Keep the same `lineage`, `baseline_revision`, detector versions, project selection
and scope. The public registry example reuses `./context.json`. For a frozen
fixture, supply [receipts for the changed state](#capture-context) and point
`--comparison-context` at that declaration.

```bash
./bin/audit run --target "$TARGET" --no-input --out ./after --comparison-context ./context.json
```

### Compare the results

Substitute your saved folders if they have different names. Read the first command's
[summary](#output) before using the second to inspect individual rows.

```bash
./bin/audit compare --before ./before --after ./after
./bin/audit compare --before ./before --after ./after --format jsonl
```

To inspect one row, set `ROW_ID` to the full `r-` ID from a detail line. This ID
is different from the dependency record IDs used by `query dep`.

```bash
./bin/audit compare --before ./before --after ./after --row "$ROW_ID"
```

For a standalone page, choose a new output filename. For advisory tracking,
substitute an ID from your results for `CVE-2026-10001`.

```bash
./bin/audit compare --before ./before --after ./after --format html > comparison.html
./bin/audit compare --before ./before --after ./after --format evidence --advisory CVE-2026-10001
```

### Command line

```text
audit compare --before DIR --after DIR [--parent DIR] [--objective FILE]
              [--format summary|jsonl|evidence|html] [--row ID]
              [--advisory ID | --library NAME[@ECOSYSTEM]]
```

| Flag | Meaning |
| --- | --- |
| `--before <dir>` | The baseline run folder. Required |
| `--after <dir>` | The run folder of the changed state. Required |
| `--objective <file>` | A comparison objective (below). Without one the comparison is descriptive |
| `--format summary\|jsonl\|evidence\|html` | One summary line, the default; the summary followed by every detail row; the [comparison evidence](#comparison-evidence) object; or that object as a standalone page |
| `--row <id>` | Print one detail row by its `r-` ID; takes no `--format` |
| `--parent <dir>` | The run folder between `--before` and `--after`: a chain of three comparisons. Needs `--format evidence` or `html` |
| `--advisory <id>` | Print the remediation tracking of one tool ID or CVE alias. Needs `--format evidence` or `html` |
| `--library <name[@ecosystem]>` | Print the remediation tracking of one library. Needs `--format evidence` or `html`; excludes `--advisory` |

### Capture context

Save this declaration as `context.json` before [capturing the baseline](#capture-the-baseline).
The example describes one npm project at the target root.
Set the lineage, immutable baseline revision, roots, resolver, runtime, platform and origin
to match your project. Keep the original baseline revision in the second declaration.
Use the baseline's full commit ID as `baseline_revision`, not a tag or a short ID: the
Remediation Agent rejects any other value, and it requires `project_roots` to equal the
project directories of its inventory.
See the [context schema](../schema/zazzles.audit.comparison-context.v1.schema.json).

```json
{
  "schema": "zazzles.audit.comparison-context/v1",
  "kind": "declaration",
  "lineage": "accounts-service",
  "baseline_revision": "3f9a1c0e8b7d6a5f4e3d2c1b0a9f8e7d6c5b4a39",
  "project_roots": ["."],
  "resolver": {"executable": "npm", "version": "12.2.0"},
  "runtime": [{"runtime": "node 24", "platform": "linux/amd64"}],
  "evidence_origin": {"class": "public_registry"}
}
```

The optional `--comparison-context <file>` declaration identifies your project
lineage and baseline. Use a resolver executable with its version or image digest.
Set `evidence_origin.class` to `public_registry`, `private_registry`,
`frozen_fixture` or `saved_outputs`. Leave counts, matches, aliases and coverage
to Audit.

For `frozen_fixture`, use the same fixture and `feed_fixture_sha256` for both runs.
Audit resolves `feed_fixture_file` as an absolute path or relative to the declaration,
hashes it and rejects a digest mismatch with exit 2. The capture keeps the observed
digest and omits the path.

Supply the fixture service's `receipts` for each run. For [frozen-source evidence](#how-to-interpret-a-clear),
each successful detector pass needs a receipt with its `request_sha256`, the
`response_sha256` of that pass's saved output and the shared `fixture_sha256`.
If a request or response changes, use a separate declaration with the matching
receipts for the changed run. Keep the baseline declaration intact.

The run saves the declaration with its observations (tool versions, pass results, scope,
threshold, release-age settings, discovery) and a path/role/size/SHA-256 inventory of the
regular input files, hashed before and after the audit, in `raw/comparison-context.json`, bound
by digest from `raw/run.json`. Only each input's path, size and SHA-256 are kept, never its
content, so a registry token in `.npmrc` does not enter the folder; Composer's `auth.json` is not
an input. A run without the flag has no comparison capture.

Input paths are relative to the audit target. For example, the Python project in
`services/api` records its `pins` input as `services/api/requirements.txt`, even when
the target root has another `requirements.txt`. The inventory also covers local includes
and constraints read through selected requirements files. For example, a production
file that includes `requirements-dev.txt` with `-r` brings that input into the inventory
even under `--scope prod`. Each path keeps its initial size and SHA-256. If a file changes
between hash passes, `observed.inputs_stable` is false.

Two folders are **bound** when both captures name the same lineage and baseline revision, the
same project roots were observed and the inputs did not change during either audit. With the
same lineage but a differing baseline revision, inputs that changed during a capture or a declared
root that was not observed, the pair is `bound_with_reasons` and the verdict cannot be met. A
missing capture leaves the pair `unbound` (`capture_absent_before` or `capture_absent_after`); a
different lineage is a `conflict`, the result is `incomparable` and no row counts as cleared.
Without a bound pair, lineage is unproven: a copy that is merely absent afterwards earns no clear,
and a clear on a matched copy carries the `binding_unbound` reason.

### How to interpret a clear

For an upgrade, Audit checks whether the new version is outside the affected
range. Evidence can come from a frozen feed, both sides of the comparison or
only the baseline.

| Basis | Evidence |
|---|---|
| `+frozen_source` | Both captures identify the same feed fixture, Audit observed its digest on each side and each successful detector pass has a receipt. Audit checks that the declared receipts match the saved responses and observed fixture. |
| `+common_predicate` | Both runs provide the affected range, for example because a second unit still reports the advisory after the change. |
| `+before_predicate` | The baseline provides the range. A live feed may stop reporting an advisory once the last affected version is upgraded. |

The Python audit tools report no range. When they name no fixed release above the installed version, Audit takes the
range from the OSV records of the advisory and all its aliases, such as `<=2.10.1`, when it
has an end.

For `+before_predicate`, the version must have changed to a non-prerelease outside
the baseline range. Detection must be complete and comparable on both sides with
the same detector version. The changed state must omit the advisory or report
a range that also excludes the new version. A simultaneous feed omission and
range expansion could invalidate this conclusion.

The row records `successor_outside_before_predicate`. A met objective relying on
such a clear carries `before_predicate_clears`. When the evidence is insufficient,
check for `inconclusive` reasons such as `detector_version_changed`,
`prerelease_successor` or `predicate_changed`. An upgrade to a Composer version
with a suffix such as `-beta1` or `-p3`, or to a branch, is `predicate_unsupported`.
An upgrade from such a version to a plain release can still clear.

### Objective

[Objective schema](../schema/zazzles.audit.comparison-objective.v1.schema.json)

Without `--objective` every observed project is compared at whole scope, rows are `descriptive`
and there is no verdict. An objective file (`comparison-objective`, at most 1 MiB) names the
baseline `before_id`, the `projects` and requested workspace `members`, a `scope` (`all` or
`prod`) and a `kind`:

| Kind | Met when |
| --- | --- |
| `all` | No selected affected unit remains and the needed coverage is complete |
| `threshold` | No selected unit at or above `severity_floor` is affected in the changed state, new rows included; an affected unit of unknown severity makes the result `inconclusive` (`severity_unknown`) |
| `bounded` | Every listed `targets` entry (a baseline `copy` or `record` ID plus an advisory ID or the row's qualified advisory key) is cleared at the promised precision |

First run a descriptive comparison. Copy `before_id` from its summary, including
the `s-` prefix and all 64 hexadecimal digits. For a bounded objective, choose the
project and unit from the baseline. Use a copy ID for `copy` or `name@version`
for `record` and an advisory reported for that unit.

The following example uses illustrative IDs for a **pnpm workspace**. Replace the
IDs, advisory, project and members with your own baseline values and save the
file as `objective.json`. An objective for another project will not resolve.

```json
{
  "schema": "zazzles.audit.comparison-objective/v1",
  "kind": "bounded",
  "before_id": "s-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
  "projects": [{"dir": ".", "ecosystem": "pnpm", "members": ["apps/a"]}],
  "scope": "all",
  "targets": [{
    "dir": ".", "ecosystem": "pnpm", "unit": "copy",
    "id": "c-58d3116a0a", "advisory": "GHSA-2345-6789-cfgh@pnpm/zz-dup"
  }]
}
```

```bash
./bin/audit compare --before ./before --after ./after --objective ./objective.json
```

A result that would be met is `inconclusive` instead when the pair is not bound or a coverage
dimension it relies on is incomplete. Keys resolve once against the validated baseline. An unknown key, the wrong `before_id`, an
unknown project or a member the project does not own exits 2; an objective written for another
schema major exits 3 (`objective_schema_unsupported`). `objective_result.result` is
`met_in_compared_state`, `open` or `inconclusive`, with each target's outcome and row ID and
separate `regressions` and `collateral` counts. It states only what the compared folders show; it
does not approve any changed file. Whole-scope totals are the same with or without an objective.

### Output

The summary is one JSON object (`kind` `summary`) of at most 16 KiB:

- `before_id` and `after_id` (`s-`) identify each folder by its run manifest and the evidence read;
  `objective_id` (`o-`, null when descriptive) and `comparison_id` (`x-`) identify the question
  and the answer. Each is a domain-tagged SHA-256.
- `status` is `complete`, `partial` or `incomparable`, with `status_reasons`. `partial` means a
  detection, graph or member-reach limitation, legacy evidence, an unbound pair or an inconclusive
  row.
- `binding` holds the binding status and reasons, each side's provenance (`manifest`, or the weaker
  `files` for a folder without `raw/run.json`) and downgrades such as `legacy_layout`,
  `legacy_evaluator_<n>` or `findings_only`.
- `counts` reconciles both sides to distinct units: `copy` totals for npm, pnpm and Yarn graphs, `record`
  totals (package name and version) for Python and Composer, each `whole` and `selected`, never
  added together. A null total comes with its reason. `advisory_transitions` counts each
  advisory on each unit separately, so one advisory on two copies is two transitions.
- `coverage` lists `detection`, `graph`, `member_reach`, `release_evidence`, `enrichment`,
  `candidate_evaluation` and `source`, each `complete`, `partial`, `changed` or `unavailable`.
- `movement_counts`, up to eight `example_row_ids` per category, one line per project (omitted
  first when the summary would pass its cap, counted in `projects_omitted`), and `detail_count`
  with `detail_sha256`, the SHA-256 of the detail lines.

Each detail row has `kind` `advisory`, `movement`, `scope`, `policy`, `source` or `coverage`, a
stable `id`, the `project`, `precision` (`copy`, `record` or `inconclusive`), `association`
(`objective`, `collateral`, `unknown`, `unattributed` or `descriptive`), `before` and `after`
unit sets, `reasons` and `refs` (side, validated file, its digest and a logical key). Advisory rows
add `outcome` and `match_basis`:

| Outcome | Meaning |
| --- | --- |
| `cleared` | The same copy or record was proved no longer affected: an upgrade outside the affected range on a predicate both sides evidence, a frozen source or, on a live feed, the baseline's range alone (`+common_predicate`, `+frozen_source`, `+before_predicate`), or a removal from a complete graph of a bound pair (`route_removed`, `record_removed`) |
| `remaining` | Still affected in the changed state |
| `new` | Affected only in the changed state; `remediation_regression` when a version change caused it |
| `inconclusive` | Not decidable; for example `feed_omission_same_version` when an advisory disappeared while the version did not change, `ambiguous_lineage`, `ambiguous_replacement` when a removed copy's package reappears under another parent, `environment_unobserved` for records with no captured environment, or `binding_unbound` |

For the difference between a baseline-only clear and a frozen feed with receipts,
see [how to interpret a clear](#how-to-interpret-a-clear). An advisory that disappears
without a version change remains `feed_omission_same_version`.

An advisory that only a package's publisher reported has the reason `publisher_check_incomplete` when
the package is installed on both sides and the side without it did not check that publisher with
`--publisher-advisories`, or its check does not show the installed version clear. A copy or record
without a counterpart is held against every version of the package that the other side has installed.

Copies are matched by their anchor and peer context, then by a unique reciprocal declaring-edge
lineage; nearest-version guesses and subtracted counts are never used. A copy affected by two
advisories with one fixed is still affected. A Yarn copy is one locked resolution, located as
`name@version`, so a version change gives it a new location and it is matched through the
declaration that reaches it. A Yarn copy no declared root reaches has the fallback anchor
`unattributed>name@version` and is never matched by anchor: it pairs with a copy of the other
side only through a locked package that depends on both, and is otherwise reported as removed
or newly installed.

### Consumer checks

1. Read `status`, `status_reasons`, `binding.status` and `coverage`. For `incomparable`,
   report the conflict. For `partial`, identify which conclusions the limits affect.
2. Keep `copy` and `record` totals separate. Inspect `precision` on every row
   and `outcome` and `match_basis` on advisory rows before crediting a clear.
3. If you supplied an objective, check `objective_result.result`, regressions and
   collateral changes. A descriptive comparison has no objective verdict.
   The [`audit run --fail-on` gate](../guides/ci.md#exit-codes) remains separate.

Use `--row` or `--format jsonl` to trace a count to its evidence. The first JSON
line is byte-identical to the default summary. Each detail line is byte-identical
to its `--row` answer.

### Comparison evidence

`--format evidence` prints one JSON object, `zazzles.audit.comparison-evidence/v1`
([fields](records.md#comparison-evidence)), built from the computed comparison, the
two saved lock inventories and each folder's [run evidence](../query.md#evidence). It decides nothing:
every outcome is the comparator's, and every count names its `basis` (`comparator_tally`,
`comparator_rows`, `lineage`, `placement` or `row_units`). It shows, per comparison:

- each side's commit, lock digests and one receipt per project and pass scope
- the graph delta in two tables: `advisory_units` (the comparator's units, lineage evidence) and
  `whole_lock` (every locked package by placement, movement only)
- the advisory transitions, clears by basis and one result per baseline-affected unit
  (`fully_cleared`, `partially_cleared`, `removed`, `unchanged_affected` or `inconclusive`),
  with the runtime floor a remaining fix would raise when remediation facts name one
- inconclusive rows grouped by reason, each with the evidence that would resolve it
- claims that differ between the sides over identical locks, and how to settle them
- the clearance claim: `complete_for_scope` only when both folders were audited against one
  frozen feed and nothing remains, is new or is inconclusive; otherwise `partial` with its
  reasons, `none`, or `no_baseline_association`
- remediation tracking for each advisory key and each library

`--format html` renders the same object as a standalone page on standard output: the clearance
claim, exposure, open qualifications and unresolved transitions first, then the advisory and
library tracking tables, then the detail. Lists show 30 rows and collapse the rest; a page over
1.2 MB states the remaining counts and this command instead.

**Tracking.** Each advisory key of each project has a status, decided by the first rule that
applies:

| Status | When |
| --- | --- |
| `new` | No unit had the advisory before, and a row is `new` |
| `partially_remediated` | At least one row cleared, and at least one remains or is new |
| `open` | A row remains or is new, and none cleared |
| `unverified` | A row is inconclusive, the project exists on one side only, a unit of the package has an unknown status, or no comparator row decided the key |
| `remediated` | Every row cleared |

`strength` is the weakest clear, strongest first: `frozen_source`, `two_sided_predicate`,
`removal` (a removal on a live feed), `live_feed_range` (`+before_predicate`). A `remediated`
advisory with `live_feed_range` is remediated on the baseline's range alone; a frozen-feed
replay makes it stronger. A clear on a pair that is not bound adds `binding_not_bound`. A
library is `new`, `partially_remediated`, `open`, `unverified` or `remediated` from its
advisories in the same way. Unit counts are distinct comparator units and are never added
across advisories or libraries.

**Lookup.** `--advisory ID` matches an entry by one of its tool IDs or, case-insensitively, by
an enrichment alias such as a CVE (`matched_by: "alias"`); one CVE can match several entries,
and each is listed. npm and pnpm report GHSA IDs, so a CVE matches them only through the
aliases that enrichment saved; when a folder lacks enriched details, `alias_coverage` is
`incomplete`. `--library NAME[@ECOSYSTEM]` splits
at the last `@` when the rest is an ecosystem, so `@scope/pkg@npm` works; `npm` and `pnpm` are
distinct. The lookup is computed before any size cut and prints `kind` `tracking` with each
comparison's status, binding, claim, matching entries and their units.

**Chains.** `--parent DIR` runs the comparator three times, each on its own:
`parent_step` (before to parent), `immediate` (parent to after) and `full_stack` (before to
after). An objective applies to `full_stack` only. Never add counts across roles: a copy cleared
in the parent step and reintroduced afterwards is cleared in one step and remaining in the full
stack. A step from a clean parent reads `no_baseline_association`. Two candidates from one
parent are two invocations, and their counts must not be added either. A lookup lists every
role.

**Different Python versions.** The audit tool can run on another Python than the application, and either can change
between the two states. The [measured Python](rules/ecosystems.md#python-version-for-markers) says what the
application runs on. An advisory of a Python package is then cleared only when the saved pins prove it for every
Python involved. Audit must be able to place each pin of the package in both states, and its marker must give the
same result on each Python. For a package that is gone, only the pins that the changed state still lists count. So
`requests==2.32.3` replaced by `requests==2.32.4` is cleared, also with pip-audit on 3.11 and the application on 3.13.
Otherwise the advisory stays undecided, and the reason names the way out:

| Reason | Meaning | Next step |
|---|---|---|
| `pin_dropped_by_marker` | The package is still listed, and only its marker leaves it out on the changed Python. Also without a measured Python | Remove the pin. A parent does not settle it |
| `audit_python_differs` | The pins hold for one Python and not for the other, so the audit tool did not check what the application installs. An advisory that is only in the changed state is then not called new | Run pip-audit on the application's Python in both states |
| `environment_changed` | The Python and the version of the package both changed | Audit right after the runtime change and pass that folder as `--parent` |
| `after_graph_incomplete` | Beside the compared version stands a pin of the package that Audit cannot place: with extras, with spaces around `==`, or with a marker that it cannot read. Also without a measured Python | Write one plain `name==version` pin |

With a measured Python, packages with extras or with one version per Python are undecided more often.

One rule uses the steps for `full_stack`. In a Python or Composer project, `environment_changed`
leaves an advisory undecided when the runtime and the package version both changed. With a parent
captured right after the runtime change, the row is cleared when both steps hold:

1. `parent_step` changed only the runtime: the same locked packages, scopes, advisories and
   detector, on complete captures. All three folders need a
   [context declaration](#capture-context) with the same `lineage` and `baseline_revision`.
2. `immediate` cleared the same advisory by version, and the baseline's own range clears the new
   version too.

The row names the steps in its basis, such as `replacement+runtime_steps+before_predicate`. Its strength
is never above that of the clear in `immediate`. Otherwise the row stays undecided. When a step is the
cause, `inconclusive[]` and the page list `environment_changed` and one of these reasons, with the next step:

| Reason | Meaning |
|---|---|
| `first_step_incomplete` | A capture, pass, package list or runtime version is missing, or a capture is not bound |
| `first_step_packages_changed` | The parent has another package or version, a Composer branch such as `2.x-dev` or `dev-main` at another commit, or a Python marker drops a pin on the new runtime |
| `first_step_advisories_changed` | The parent reports other advisories. A missing one never counts as fixed |
| `first_step_scope_changed` | The audit scope or the scope of a package differs |
| `first_step_detector_changed` | Another audit tool or tool version ran |
| `discovery_incomplete` | In one of the three states Audit could not read a directory and cannot say which project it holds |
| `second_step_not_cleared` | The step after the parent did not clear the advisory by version, or one of its captures is not bound |

When Audit missed another part and names it, such as a workspace member with its own lockfile, a proven
clear counts. The comparison's status then carries `discovery_incomplete` and is not complete.

`--row` and a pair without `--parent` compare two folders only, so there the row stays undecided.

### Limits and errors

Detail is bounded at 100,000 rows, 1 MiB per row and 64 MiB in all; a larger result exits 3 with
`comparison_limit` and prints nothing. The evidence object and a lookup are capped at 4 MiB:
example keys and row-ID lists are cut first, then disagreement rows, units and tracking entries,
each cut counted and named by a `section_cut` limit; tallies, deltas and claims are never cut. A
result that still does not fit, or a page over 1.2 MB with every list remainder dropped, exits 3
with `comparison_evidence_limit` and prints nothing. Both folders are read with the limits, root confinement
and digest checks of `audit query`.

| Code | Meaning |
| ---: | --- |
| 0 | Compared, including a `partial` or `incomparable` result |
| 2 | Usage error, unknown row, unreadable objective path, objective syntax or an objective that does not resolve against the baseline. `--parent`, `--advisory` or `--library` without `--format evidence` or `html`, or with `--row`. A lookup that matches in no comparison: `unknown_advisory`, `unknown_library`, or `aliases_not_enriched` when a side lacks enrichment aliases |
| 3 | Invalid, tampered, unsafe, over-limit or unsupported input: a digest mismatch, swapped companion, symbolic link, truncated file, duplicate project, unknown schema major, an objective over 1 MiB, a detail limit, an invalid `--parent` folder or `comparison_evidence_limit` |
