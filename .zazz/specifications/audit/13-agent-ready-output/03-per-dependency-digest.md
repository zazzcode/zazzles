# Audit 13.03 — Per-dependency digest and detail records

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-03-digest`,
on `audit-13-02-slim`. **Size:** large. **Evaluator change:** none.

## 0. Capability

Every `run`, `ingest` and `report` writes `digest.md`, an ordered action table keyed by
declared direct dependency, and `dependencies.jsonl`, one self-contained record per row. Counts
use one unit, each row has one action class, one target and exact commands, and no residual
route contradicts a selected action.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 3 to 7. Those sections are the normative
  shape of both files; this specification adds the builder rules and Go types and does not
  restate the field tables.
- [Audit 10 decisions](../10-real-target-recommendations.md#decisions) and
  [Audit 11](../11-consolidated-residual-routes.md).
- `docs/audit/rules.md`, section "How targets are chosen on real graphs".
- Code to trace: `Copy`, `Route` and `Edge` in `audit/internal/facts`; `ConsolidatedPlan`,
  `PlanAction`, `RecommendationCopy`, `RecommendationStep`, `Recommendation` and
  `RuntimeBaseline` in `audit/internal/facts/recommendation_types.go` and `candidate_types.go`;
  `consolidatePlan` and `planRemaining` in `recommendation_consolidate.go`; `deriveCopies` in
  `audit/cli/copy_evidence.go`; `publish` in `audit/cli/output.go`; `CandidatePackage` in
  `audit/internal/freshness/candidates.go`; `model.Maintenance`; `RecommendationTrial` and
  `RecommendationAlternative` in `recommendation_types.go`, and the per-release checks in
  `audit/internal/facts/candidate_routes.go`, which `explain.go` wraps.

**Evidence.** NodeGoat's plan has 41 actions for 41 copies; 33 are per-location refreshes, 8 of
them the same `kind-of 6.0.2` to `6.0.3`. 11 left copies carry a refresh step with
`resolves_status: clears` and are not in the plan. One package had three targets in one run
(`fix.target` 0.3.19, `groups[].target` 4.0.10, plan 4.3.0). Left copies offered targets below
selected actions. Five counting units appear across the outputs. Planners asked for the
package-manager command, the target's runtime requirement and deprecation, and a
breaking-change pointer; none is emitted.

## 2. Invariants

- Both files are pure functions of `findings.json`, `remediation.json`, the saved declarations,
  the saved lockfile and the saved candidate inputs. Raw replay reproduces them byte for byte.
- Every affected copy has exactly one disposition: cleared by exactly one row, or left in exactly
  one residual list. A copy with no path from a declaration is left in the project's
  `unattributed` group. The sum of `clears.copies` plus the left total equals the affected total.
- A row has one class from the closed list, at most one target, and commands only from the
  template table.
- No text from package metadata appears outside a code span in `digest.md` or as a `notes`
  value in a record. Repository URLs are validated before they are written.
- The builder never upgrades the evidence level: a copy cleared through a next step makes its
  row `basis: step`.
- Nothing ecosystem-specific is required to build or read a record.
- Record IDs do not depend on installed versions or on which other dependencies exist, so a row
  keeps its ID across re-audits and across a fix.
- The audit sets no flag that decides an owner escalation. It reports a code-change hint and its
  evidence; sizing a refactor belongs to the remediation framework.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/digest/build.go` | New | Records from the companion: attribution, classes, order, cumulative counts |
| `audit/internal/digest/types.go` | New | The record types below |
| `audit/internal/digest/routes.go` | New | Route choice for left copies; the contradiction guard |
| `audit/internal/digest/commands.go` | New | Command templates per tool |
| `audit/internal/digest/markdown.go` | New | `digest.md` rendering and overflow rules |
| `audit/internal/digest/jsonl.go` | New | `dependencies.jsonl` encoding |
| `audit/internal/facts/explain.go` | New | An exported entry point that evaluates one package release against one project's copies with the existing per-release checks and returns, per copy, the result, reason and blocking edges. The builder uses it for each alternative's `leaves`; `audit query release` ([05](05-audit-query.md)) reuses it. It does not alter the checks |
| `audit/schema/zazzles.audit.dependency.v1.schema.json`, `docs/audit/schema/` copy | New | The record schema |
| `audit/cli/copy_evidence.go`, `output.go`, `manifest.go`, `report.go`, `ingest.go` | Modified | Build and publish both files on `run`, `ingest` and `report`; record path and digest in `run.json` as `digest` and `dependencies`; add to `managed` |
| `audit/internal/freshness/candidates.go`, `candidate_registries.go` | Modified | Capture `repository` per package |
| `audit/cli/main.go` | Modified | `finish` prints the verdict line and the path to `digest.md` |
| `audit/internal/run/config.go` | Modified | The read-only configuration gate accepts the keys the override set writes |
| `docs/audit/README.md`, `docs/audit/findings-schema.md`, `docs/audit/rules.md` | Modified | The two files, the unit, the classes, the route preference |
| `audit/testdata/digest/` | New | Golden `digest.md` and `dependencies.jsonl` per fixture |

### Go types

```go
package digest

type Record struct {
    Schema    string       `json:"schema"`
    Kind      string       `json:"kind"`
    ID        string       `json:"id"`
    Order     int          `json:"order,omitempty"`
    Project   ProjectRef   `json:"project"`
    Name      string       `json:"name,omitempty"`
    Declared  string       `json:"declared,omitempty"`
    DeclaredIn string      `json:"declared_in,omitempty"`
    Installed string       `json:"installed,omitempty"`
    OwnCopyAffected *bool  `json:"own_copy_affected,omitempty"`
    Opaque    *Opaque      `json:"opaque,omitempty"`
    Scope     string       `json:"scope"`
    Usage     *Usage       `json:"usage,omitempty"`
    Affected  Counts       `json:"affected"`
    Advisories *AdvisoryRefs `json:"advisories,omitempty"`
    Action    Action       `json:"action"`
    Target    *Target      `json:"target,omitempty"`
    CodeChange *CodeChange `json:"code_change,omitempty"`
    Clears    Cleared      `json:"clears"`
    Leaves    Left         `json:"leaves"`
    StandaloneClears int   `json:"standalone_clears"`
    OpenAfter int          `json:"open_after"`
    Basis     string       `json:"basis"`
    Alternatives []Alternative `json:"alternatives,omitempty"`
    Residual  []ResidualCause  `json:"residual,omitempty"`
    Runtime   *RuntimeMove `json:"runtime,omitempty"`   // kind runtime
    Set       *SetInfo     `json:"set,omitempty"`       // kind set
    Package   *PackageMove `json:"package,omitempty"`   // kind package
    Group     *GroupInfo   `json:"group,omitempty"`     // kind residual-group
    EcosystemDetail map[string]any `json:"ecosystem_detail,omitempty"`
    Notes     []string     `json:"notes,omitempty"`
}
```

The nested types carry the fields of [README section 7](README.md#7-dependenciesjsonl) with the
same JSON names. The schema file is the written-out contract; `TestRecordTypesMatchSchema`
compares the types with it by reflection.

### Builder rules

**Subjects.** One `dependency` record per distinct (manifest path, normalized name) among the
roots of `copies[].paths[]` of affected copies. Its ID is
`dep:<manifest path>:<normalized name>`, with the normalization of
[README section 7](README.md#7-dependenciesjsonl). A name declared in two sections of one
manifest is one record whose `declared_in` is the production section. Workspace members and
separate requirement files are separate manifests. `installed` is the version of the copy the
root edge points at. A root with no `range` is `opaque`, filled from the saved lockfile entry
(`resolved`, `integrity`).

**Without a companion.** When no remediation companion exists, each declared dependency that
reaches an affected copy gets one record with class `none`, `basis: "step"`, no target, no
command, `standalone_clears` 0 and `leaves` equal to its reachable affected copies, and the run
conditions say `Candidate evaluation: off`. Reachability then comes from
`findings.json` `libraries[].paths[]`. When a project's copies are not computed (no lockfile,
unsupported layout, graph failure), the project gets no action table; the verdict and run
conditions state `copies not computed` and the reason, and its affected count is `totals.copies`
when present, else `unknown`.

**Unattributed copies.** An affected copy with no recorded path from any declaration is left in
one `residual-group` per project with `by: "unattributed"`, ID `res:<project dir>:unattributed`,
and is counted in `open_after`.

**Advisory IDs on copies.** Copies carry the tool's native advisory IDs. They are mapped to
primary IDs (02's `id`) by matching any member of a findings advisory's `ids` for the same
package and version. An unmatched ID is kept as written.

**Evidence level and source of each cleared copy.**

| Source in `remediation.json` | Becomes |
| --- | --- |
| `plan.actions[]` with `runtime-upgrade` | The `runtime` record, class `runtime-prerequisite` |
| `plan.actions[]` with `direct-upgrade` or `parent-upgrade` whose package is a declared dependency | That dependency's own action; `basis: plan` |
| `plan.actions[]` with `parent-upgrade` whose package is not a declared dependency | A `package` record in the parent set `set:<project dir>:parent`, class `parent-led`; command only when the parent's dependents' ranges admit the target (the refresh template for that one name), else no command with `command_reason: "no_command_for_class"`; `basis: plan` |
| `plan.actions[]` with `range-refresh` or `child-refresh` | A `package` record keyed by name; locations merged; member of the refresh set; `basis: plan` |
| `plan.actions[]` with `dependency-resolution` | No row; listed in the owning dependency's `ecosystem_detail.resolved_afresh` |
| A `plan.covered` location whose copy appears in the `covered[]` of a recommendation served by a selected action, with reason `removed_by_target` | Cleared by the row of that action |
| `plan.remaining[]` copy, route chosen `refresh` with `resolves_status: clears` | Joins the refresh set; `basis: step` |
| `plan.remaining[]` copy, route chosen `parent-upgrade` or `manifest-edit` naming a declared dependency that has no own action | That dependency's own action; `basis: step`. When several steps name different targets for one dependency, the highest target is the action and the others are `alternatives` |
| `plan.remaining[]` copy whose chosen step names a declared dependency that has an own action at a lower target | The copy stays left with reason `higher_step_available`; the step's target is added to the dependency's `alternatives` with `kind: "full-coverage"` |
| `plan.remaining[]` copy, route chosen `override` | A `package` record in the override set; `basis: step` |
| `plan.remaining[]` copy, route `replace`, `upgrade-blocked`, or none | Left, with the reason code |

Every `plan.covered` location and every `plan.remaining[]` entry ends in exactly one of these
rows; the builder fails the build of the digest, with a limit recorded in `run.json`, rather
than drop a copy.

Route choice among a left copy's `next_steps[]` follows
[README section 5](README.md#5-action-classes). A `parent-upgrade` step whose named parent is
not a declared dependency is not chosen; the copy keeps its next candidate route.

**Contradiction guard.** Before a route is chosen, a step is dropped when (a) it names a package
that a selected action or an earlier chosen route already moves, and its target is lower than
or equal to that target under the project's version ordering, or (b) its copy is covered with
`removed_by_target`, or (c) its `current` differs from the version the selected actions leave at
that location. Dropped steps are counted per project and reported in the digest's run conditions
as `Dropped contradicting steps: n` and in the first record's `notes` as
`residual_steps_dropped`. A copy whose every step is dropped is left with reason
`route_contradicts_plan`.

**Class.** The ladder of [README section 5](README.md#5-action-classes) decides. In particular a
dependency with a release that clears some copies keeps that release's class; its uncleared
copies go to `residual[]` with route `replace` and note code `partial_replace`.

**Order.** Three steps, in this sequence, so that no sort key depends on the order it produces:

1. Compute `standalone_clears` for every row: the affected copies the row's own action would
   clear if it were the only action applied to the audited tree. For a dependency's own action:
   the copies covered through its recommendation plus copies whose chosen step names it. For a
   removal ([04](04-usage-evidence-and-remove.md)): the copies every path of which starts at that
   declaration. For a set row: every copy any member clears. For a dependency row with no command
   of its own, and for `none`: 0.
2. Sort rows by the canonical class order of
   [README section 6](README.md#6-digestmd), then `standalone_clears` descending, then worst band
   among the affected copies reachable from the subject (critical, high, moderate, low, unknown),
   then production before development, then name, then ID.
3. Walk the order once. Each row claims the copies its action clears that no earlier row
   claimed; that count is `clears`. `leaves` counts affected copies reachable from the subject
   that no row at or above this position claims. `open_after` is the project's affected total
   minus all claims so far. Set rows have `leaves` 0.

**Dependency rows without an own action** get class `override`, `refresh-in-range` or `none` by
the ladder, `clears.copies` 0 and `clears.via` naming the set.

**Residual lists.** Left copies reachable from exactly one declared dependency go to that
record's `residual[]`, grouped by reason; each entry's line ID is `<dependency ID>#<reason>`.
Other left copies go to `residual-group` records:

| `by` | Members | ID |
| --- | --- | --- |
| `vendored-owner` | Left copies with `bundled: true`, grouped by the owner package of `bundle_owner`, whatever the number of controllers | `res:<project dir>:vendored:<owner name>` |
| `shared-package` | Left copies of one package name that more than one declared dependency reaches | `res:<project dir>:shared:<package name>` |
| `unattributed` | Left copies with no path | `res:<project dir>:unattributed` |

A group's ID names the package or owner, not the controller set or a version, so it does not
change when a controller is added, removed or upgraded. `controllers`, `packages` (name,
version, copies) and `by_reason` are fields of the group. Each `residual[]` entry and each group
records `worst_band`, the worst band among its left copies; it is the `Worst band` column of
`## Left open` and an input to the decision set.

**Target facts.** `target.runtime`, `target.deprecated`, `target.published` and unmet peers come
from the release evidence of the recommendation (`release_evidence[]`, `unmet_peers`) or, for a
`step` target, from the saved candidate inputs for that package and version. `runtime_status`
compares `target.runtime` for the project's runtime with `runtime.current` and
`runtime.recommended`. `target.in_declared_range` is true when the declared range admits the
target under the project's range matcher, and absent for opaque declarations. `advisories.ids`
lists the primary IDs of advisories on copies reachable from the subject, worst band first, cut
at 20 with `more`. When `runtime_status` is `needs_recommended`, the row gets `requires` with
the runtime record's ID.

**Code-change hint.** `code_change.hint` is one of three values, each with the evidence it
cites in `code_change.reasons`:

| Hint | Rule | Reason codes |
| --- | --- | --- |
| `likely` | The action crosses a breaking boundary (`change: major`), and usage is `referenced`, `inconclusive` or `not-assessed` | `crosses_breaking_boundary`, plus `referenced` with the surfaces, or `usage_not_assessed`, or `usage_inconclusive` |
| `unlikely` | Any other action with a known change size: `remove-unused`, a refresh, a move inside the breaking line, or a breaking move of a dependency whose usage is `not-found` | `removal`, `within_line`, `refresh`, or `crosses_breaking_boundary` with `not_referenced` |
| `unknown` | The change size is `unknown`, or the ecosystem's versions do not signal breaking changes | `change_size_unknown`, `versioning_not_semantic` |

The flag `code-change` is set exactly when the hint is `likely`. No flag marks a row for an
owner decision.

**Pointers.** `CandidatePackage` gains `repository` (string), read from the packument's
`repository` field for npm, `project_urls` for PyPI and `source.url` for Packagist. It is
written only when it parses as an `https` URL with a host, no user information, no query or
fragment and at most 200 bytes; `git+https` and `.git` suffixes are normalized. Pointers:
`repository` always; `releases` as `<repository>/releases` when the host is `github.com` or
`gitlab.com`. `code_change.crosses` lists each major line strictly above the installed line up
to the target's (for `0.x`, each minor line). No changelog file is fetched.

**Usage.** `usage.status` is `not-assessed` and the `Used` column `n/a` until
[specification 04](04-usage-evidence-and-remove.md).

### Decision set, exploit markers and alternatives

**Decision set.** The rule of [README section 6](README.md#decision-set). A row is in the
decision set when any of these holds:

- its class is `major`, `replace` or `none`;
- its class is `runtime-prerequisite` and the runtime record's `impact` is not empty;
- its flags include `code-change`, `step`, `peers`, `opaque` or `usage?`;
- it has left copies with reason `higher_step_available`, so it carries that rule's
  `full-coverage` alternative;
- its `residual[]` has an entry whose `route.class` is `replace` or `none`, or whose
  `worst_band` is `critical` or `high`.

A `residual-group` record is in the set when its `route.class` is `replace` or `none`, or its
`worst_band` is `critical` or `high`. The verdict prints
`Decision set: rows <numbers>; left-open groups <IDs>.` followed by
`Open their records; every other row is complete here.`; the groups clause is omitted when no
group is in the set, the rows clause when no row is, and `Decision set: none.` is printed when
the set is empty. For every row outside the
set, the digest row and its `Commands and notes` entry together state the class, the target,
each command and the counts, so no fact a work item needs is only in the record.

**Exploit markers.** `advisories.kev` is the number of primary advisories affecting copies
reachable from the subject that the known-exploited catalogue lists; it is omitted when 0 or
when the catalogue was not fetched, so a consumer reads a missing `kev` together with the `kev`
fetch status in the run conditions. `advisories.epss_max` is the highest EPSS probability among
them, to three significant digits; it is omitted when no score was fetched. The flag `exploited`
is set exactly when `advisories.kev` is 1 or more.

**Alternatives.** Written only for rows of the decision set, at most three, in this order:

1. `within-line`: among the releases the recommendation evaluated (`evaluated[]`) with
   `status: candidate-found` and `eligibility: eligible`, the one that crosses no breaking
   boundary from the record's `installed` version and clears the most affected copies, the
   lowest such release on a tie. Written only when the row's own target crosses a breaking
   boundary. When no evaluated release qualifies, none is written and the record carries the note
   code `no_within_line_candidate`.
2. The recommendation's own `alternatives[]`: `minimum` becomes `minimum`, `full_coverage`
   becomes `full-coverage`, an entry with an empty `kind` (a same-line patch near the target) is
   skipped, and any entry whose target equals the row's target is skipped.
3. The `full-coverage` alternative of the `higher_step_available` rule above.

Each carries `target`, `change`, `status`, and `clears` and `leaves` counted in affected copies
as if that alternative were the only action applied, and `leaves_worst`, the worst band among
the copies it leaves, omitted when it leaves none. The recommendation's trials and alternatives
hold only a count (`covered`), not which copies a release clears, so the builder computes
`leaves` and `leaves_worst` itself: for each alternative it re-runs the evaluator's per-release
check for that controller and target over the saved candidate inputs, through the exported entry
point in `audit/internal/facts/explain.go` (Scope). A copy reachable from the subject is left
when that check does not clear it; `leaves_worst` is the worst band among the left copies. When
the candidate inputs are absent, `leaves` and `leaves_worst` are omitted and the record carries
the note code `alternative_leaves_unknown`. Every record's `leaves` carries `by_band`, which sums
to `leaves.copies`. These are what the framework's severity rule reads: whether declining a
refactor leaves anything critical or high. `reason` is a code, never package text.

### Command templates

`commands.go` holds one table. A template is emitted only when its row in the table is marked
confirmed, for the tool's major version, by the integration check described in section 7.
Until a confirmation is recorded in `commands.go`, every row of that template has empty
`commands` and `command_reason: "template_unverified"`, and the planner falls back to its own
ecosystem guide. The pull request states which templates were confirmed.

| Tool | Class | Template | `manifest_edit` |
| --- | --- | --- | --- |
| npm | `remove-unused` | `npm uninstall <name>` | true |
| npm | `bump`, `parent-led`, `major` | `npm install <name>@<target>`; `--save-dev` when `declared_in` is `devDependencies`; `--save-optional` for optional; `--save-exact` when the declared range is an exact version | true: the command rewrites the declared range even when the range admits the target |
| npm | refresh set, parent set member in range | `npm update <name>...` with every member name once, sorted | false, and the check must prove it |
| npm | override set | `npm pkg set 'overrides[<name>]=<target>'` once per member, then `npm install --package-lock-only` | true |
| pnpm | `remove-unused` | `pnpm remove <name>`, with `--filter <importer>` for a workspace member | true |
| pnpm | `bump`, `parent-led`, `major` | `pnpm add <name>@<target>`; `-D` for development; `--filter <importer>` for a member; `-w` for the workspace root of a workspace | true |
| pnpm | refresh set, parent set member in range | `pnpm update <name>...`, with `-r` in a workspace | false, and the check must prove it |
| pnpm | override set | `pnpm pkg set 'pnpm.overrides[<name>]=<target>'` per member, then `pnpm install --lockfile-only` | true |
| any | `runtime-prerequisite`, `replace`, `none` | none; `command_reason: no_command_for_class` | false |
| Composer, Python tools | all | none; `command_reason: template_not_implemented` | as the class implies |

`manifest_edit` is true whenever the emitted command writes a manifest, whatever the range
admits. The bracket form of `pkg set` is used because a dot path would split a package name that
contains a dot into nested keys; the integration check includes a member whose name contains a
dot and one with a scope. If pnpm does not pass `pkg set` through, or the bracket form is not
accepted, that template stays unconfirmed.

Names and versions are inserted only when they match the ecosystem's package-name and version
grammar; anything else yields `command_reason: template_unverified`. Known hazard to settle in
the integration check: a plain `npm update <name>` rewrote a declared range in a planning trial.
If the check confirms it for the recorded npm version, the npm refresh template stays
unconfirmed for that version line and the row has no command.

### Re-auditing a tree that carries the plan's overrides

Today `safeManifest` rejects any `pnpm` key in `package.json` and `safeWorkspaceSettings` rejects
`overrides` and `minimumReleaseAgeExclude` in `pnpm-workspace.yaml`, so a tree that carries the
override set this specification recommends cannot be audited again. The gate accepts:

| Location | Accepted | Still rejected |
| --- | --- | --- |
| `package.json` `pnpm` object | Only the key `overrides`, a flat object whose keys are a package name, `name@range` or `parent>name`, and whose values are a version or range in the npm grammar | Any other `pnpm` key; values that are `link:`, `file:`, `workspace:`, `npm:` aliases, URLs or `-` (removal) |
| `pnpm-workspace.yaml` | Top-level `overrides` with the same key and value rules; top-level `minimumReleaseAgeExclude` as a list of package names | Anchors, tags and any other new key, as today |
| `package.json` `overrides` (npm) | Unchanged: already accepted for auditing | Unchanged |

Accepted overrides are captured as today by `captureCopyDeclarations` and
`audit/cli/recommendation_node_overrides.go`; a selector those readers cannot model keeps its
existing hold (`overrides_incompletely_captured`). Audit 12 owns npm `min-release-age`; this
change does not touch it.

### Console

`finish` prints, after the existing lines:

```text
189 affected copies (52 prod): 80 planned in 9 rows, 109 left. See audit-out/digest.md
```

## 4. Out of scope

- Usage scanning and `remove-unused` selection (04). The class exists in the schema and the
  renderer; no row gets it yet.
- Any change to `plan`, `recommendations` or evaluator behaviour. Merging happens in the digest.
- `audit query` (05), HTML and `summary.md` (09).
- Composer and Python command templates.

## 5. Decisions

1. **Merge refreshes in the digest, not in `plan.actions`.** No evaluator change, and old
   consumers of the plan are unaffected. Rejected: changing action identity in the evaluator,
   which would need an evaluator bump for a presentation change.
2. **Promote next steps to rows, flagged.** The planner otherwise re-derives them; the flag
   keeps the difference between an evaluated action and a step visible.
3. **Guard at the digest boundary.** A digest must not contradict itself even on a companion
   from before Audit 11.
4. **Templates are data with a confirmation flag.** A wrong command in an unattended run is
   worse than a missing one.
5. **Repository pointers, no changelog fetching.** One field already in the packument; anything
   more is planner work.
6. **Sort by an order-independent count.** `standalone_clears` is computed before any ordering,
   so two implementations produce the same order; cumulative counts follow from it.
7. **Group IDs name the package or owner.** A controller-set hash would change after most
   fixes; the framework carries IDs across gate audits.
8. **A hint, not a decision flag.** The audit cannot size a refactor; it reports the boundary
   crossed and whether the dependency is referenced.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | On a synthetic graph with two controllers, a shared child, a private child each and a runtime move, the records have the expected kinds, IDs, classes, targets and order, and each affected copy has exactly one disposition; `sum(clears) + left = affected`. | `TestDigestTwoControllersSharedChild` in `audit/internal/digest` (golden `audit/testdata/digest/two-controllers/`) |
| AC2 | Eight per-location refresh actions of one package and version become one `package` record with `locations: 8` and one refresh-set row whose single command names the package once. | `TestDigestMergesRefreshes` |
| AC3 | A left copy with a `refresh` step and `resolves_status: clears` joins the refresh set and its rows are `basis: step`; with `affected` or `unknown` it stays left. | `TestDigestPromotesVerifiedRefreshSteps` (table) |
| AC4 | A step at or below a selected target, a step for a removed copy and a step with a stale `current` are dropped and counted; a higher step for a dependency with an own action leaves its copy with `higher_step_available` and adds a `full-coverage` alternative. On Audit 11's fixture, once 11 has merged, nothing is dropped. | `TestDigestContradictionGuard` (table) |
| AC5 | Class choice follows the eight-rule ladder; one case per rule, plus an opaque root, a dependency declared in two sections, and a dependency with a clearing bump and a no-route group (class `bump`, residual route `replace`, note `partial_replace`). | `TestDigestActionClassLadder` (table) |
| AC6 | Route choice for a left copy follows the preference order, including "override never into a vendored copy" and "parent step naming a non-declared parent is not chosen"; a `parent-upgrade` plan action on a non-declared package becomes a parent-set member and its covered copies are cleared there. | `TestDigestRoutePreference` (table) |
| AC7 | `digest.md` matches the golden for each fixture: section order, the header line naming the order used, column names, code spans around every name, version, range, path and command, no `&#` sequence, final newline. | `TestDigestMarkdownGolden` |
| AC8 | A package whose metadata holds Markdown, a backtick, a newline or an instruction-like sentence in `repository` or its name cannot break out of a code span or appear as prose; a non-`https` or oversized repository value is not written. | `TestDigestUntrustedMetadata` (table) |
| AC9 | Every line of `dependencies.jsonl` validates against `zazzles.audit.dependency/v1`, is at most 4,096 bytes, and can be decoded alone; record types match the schema. | `TestDependencyRecordsValidate`, `TestRecordTypesMatchSchema` |
| AC10 | Commands are emitted only for confirmed templates, with flags chosen by `declared_in`, exact pins and workspace membership; `manifest_edit` matches the template table; a name with a dot or a scope is written in bracket form; a name or version outside the grammar yields no command; with no confirmation recorded every row is `template_unverified`. | `TestDigestCommands` (table over npm and pnpm) |
| AC11 | `ingest --raw` of a bundle reproduces `digest.md` and `dependencies.jsonl` byte for byte; `run.json` records both digests. | `TestRawReplayDigest` in `audit/cli` |
| AC12 | Size on the synthetic large graph of 02 (30 dependencies, 190 affected copies): `digest.md` at most 32 KB, with the measured size recorded against the 20 KB target, and `dependencies.jsonl` at most 150 KB. With 120 dependencies the overflow rules keep `digest.md` at or under 32 KB and every production row present. | `TestDigestSizeBudget`, `TestDigestOverflowRules` |
| AC13 | On the saved bundles (same environment variable as 02): NodeGoat yields 29 dependency rows, one runtime row, a refresh set of at least 24 package names, `sum(clears) + left = 189`, `digest.md` at most 32 KB with its size recorded against the 20 KB target; vuln-nextjs yields rows for both `next` declarations with distinct IDs and `sum(clears) + left = 11`. Skipped by default because the bundles are not in the repository; the pull request states whether it ran. | `TestSavedBundleDigests`; measured sizes recorded in the run log |
| AC14 | Composer and PyPI fixtures produce records with every neutral field, one copy per package, and `command_reason: template_not_implemented`; two requirement files in one directory that declare the same name give two records with distinct IDs; names are normalized. | `TestDigestSingleVersionEcosystems` (existing Composer and Python recommendation fixtures) |
| AC15 | A pnpm project whose `package.json` has `pnpm.overrides` with plain selectors and versions, or whose workspace file has `overrides` and `minimumReleaseAgeExclude`, passes the configuration gate and is audited in both scopes; an alias, link, file or URL value, or any other `pnpm` key, is still rejected with exit 3; the override commands this specification emits produce an accepted tree. | `TestConfigGateAcceptsPlanOverrides` (table) in `audit/internal/run/config_test.go` |
| AC16 | Without a companion every row is class `none` with `basis: step` and the run condition says evaluation was off; a project whose copies are not computed has no action table and a stated reason; an affected copy with no path is in `res:<dir>:unattributed` and counted in `open_after`; totals balance in each case. | `TestDigestWithoutCompanion`, `TestDigestUnattributedCopies` |
| AC17 | Order: `standalone_clears` is the same whatever the input order of plan actions; rows sort by class, then `standalone_clears`, band, scope, name, ID; two rows of one class that share copies show equal `standalone_clears` and different `clears`; `ordering.band` value `medium` is counted as `moderate`. | `TestDigestCanonicalOrder` (table, inputs shuffled) |
| AC18 | ID persistence: for a before and after fixture pair in which one dependency is upgraded, one removed and an unrelated one added, every surviving dependency, runtime, set and residual-group ID is unchanged, a shared-package group keeps its ID although its controller list changed, and no ID contains a version. | `TestRecordIDsPersistAcrossFix` (fixtures `audit/testdata/ids/before`, `after`, shared with 02) |
| AC19 | `code_change.hint` takes each of its three values under its rule with the stated reason codes; `code-change` is set only for `likely`; no `decision` value appears in the Flags column or in any record field. | `TestDigestCodeChangeHint` (table) |
| AC20 | Decision set: on a fixture with one row of each class and one row for each of the flags `code-change`, `step`, `peers`, `opaque` and `usage?`, plus a `runtime-prerequisite` row with and one without `impact`, a `bump` row with a `higher_step_available` copy, a `bump` row whose `residual[]` entry has route `none`, a `bump` row whose only `residual[]` entry has route `override` and `worst_band` `high`, a `residual-group` with route `replace`, one with route `override` and `worst_band` `critical`, and one with route `override` and `worst_band` `moderate`, the verdict line names exactly the rows and left-open groups the rule selects (the last group not among them), and `Decision set: none.` is printed when nothing qualifies. For every row outside the set, the class, target, each command and the four counts in its record all appear in its digest row or `Commands and notes` entry. | `TestDigestDecisionSet` |
| AC21 | Exploit markers: `advisories.kev` and the `exploited` flag are present exactly when a reachable advisory is in the catalogue; `epss_max` is the highest value, to three significant digits; `kev` is omitted when it is 0 or the catalogue was not fetched, and the run conditions then state the `kev` fetch status; `epss_max` is omitted when no score was fetched. | `TestDigestExploitMarkers` (table) |
| AC22 | Alternatives: a `major` row whose recommendation evaluated a `candidate-found`, `eligible` release inside the installed line gets a `within-line` alternative with `clears`, `leaves` and `leaves_worst`, where `leaves` equals the copies the per-release check of `explain.go` does not clear; `leaves.by_band` sums to `leaves.copies` on every record; one with no such release gets the note `no_within_line_candidate`; recommendation alternatives of kind `minimum` and `full_coverage` become `minimum` and `full-coverage`, and one with an empty `kind` is not written; no alternative repeats the row's target; without candidate inputs, alternatives carry no `leaves` or `leaves_worst` and the record has the note `alternative_leaves_unknown`; a row outside the decision set has no `alternatives`; at most three are written in the stated order. | `TestDigestAlternatives` (table) |

## 7. Verification scenarios and the template integration check

1. A planner reads only `digest.md` for a 30-dependency project and lists the work items, their
   order, targets and expected remaining counts without opening JSON.
2. A workspace with the same dependency in two members shows two rows with distinct IDs and
   `--filter` commands.
3. A project with no remediation companion gets a digest that says candidate evaluation was off.

**Template integration check.** `audit/internal/digest/commands_integration_test.go`, built only
with the tag `pmintegration` and run by hand, creates a disposable project in a temporary
directory, serves invented packages (one with a dot in its name, one scoped) from a local HTTP
registry stub, runs each template with the installed `npm` and `pnpm`, and asserts: the lockfile
changes as the class promises, the manifest changes exactly when the table's `manifest_edit` is
true, and the tree the override template produces passes the configuration gate.

Isolation, as [AGENTS.md](../../../../AGENTS.md) requires for credentials: the test sets
`npm_config_userconfig` and `npm_config_globalconfig` to empty files in the temporary directory,
`npm_config_cache` and pnpm's store and cache directories to temporary paths,
`npm_config_registry` to the stub, `HOME` to the temporary directory, passes
`--no-audit --no-fund`, and sets `npm_config_update_notifier=false`. It fails if any request
reaches an address other than the stub, and it never prints configuration values or environment
variables. It needs no credentials and contacts no public registry.

Its results set the confirmed flag per tool and major version in the table and are recorded in
the pull request. CI does not run it; it is the one test in this specification, besides AC13,
that is not run by default, because it needs installed package managers.

## 8. Backward compatibility and migration

- The class is a recommendation with an evidence level (`basis`). The framework's planner
  confirms it and may reclassify; nothing here promises a final work type.
- Two new files; no existing file changes shape. `run.json` gains `digest` and `dependencies`
  references. Candidate inputs gain an optional `repository` per package.
- `zazzles.audit/v1` and `zazzles.audit.remediation/v1` consumers: unaffected.
- Installed skills ignore the new files. `guides/audit-recommendations.md` remains correct for
  the companion. The framework restructure switches the planner to the digest afterwards.
- Old bundles: `audit report` and `ingest --raw` produce the two files from old companions;
  missing `repository` yields no pointers.

## 9. What the implementer must not change

`recommendationEvaluator`; `plan`, `recommendations`, `assessments` or any companion field;
`totals`; the configuration gate beyond the three accepted keys; anything under `agent/` or
`scan/`; the classes, the canonical order, flags, column names or section order of the contract without updating the initiative plan with owner sign-off.

## 10. Implementation rules, sequence and definition of done

Start with AC1 on the two-controller fixture: records first, Markdown second. Then merging,
step promotion, the guard, classes, commands, pointers, overflow and replay. Use invented
package names in fixtures. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC12 and AC14 to AC22 pass; AC13 measured or reported as not run.
- [ ] The template integration check was run by hand, isolated as described, and the pull request
      lists each template as confirmed or `template_unverified`.
- [ ] `docs/audit/` pages updated in the same pull request.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Override across a breaking boundary ranked below an evaluated parent move across one? | Project owner | Yes |
| Emit the npm refresh template if the integration check shows a manifest rewrite? | Project owner | No command for that tool version |

## 12. Implementation prompt

Implement the digest builder, `digest.md`, `dependencies.jsonl` and its schema from this
specification and sections 3 to 7 of the initiative plan. Do not change the evaluator or the
companion. Use synthetic fixtures and work offline. Report measured sizes and the template
integration results.

## 13. Implementation and review change log

- 2026-12-08, owner direction before implementation (agent data as a token-efficient subset
  that still carries decision content): added the decision set and its verdict line, the
  `exploited` flag with `advisories.kev` and `epss_max`, the builder rule for `alternatives`
  including `within-line`, `leaves.by_band` and `leaves_worst` for the framework's severity rule,
  and AC20 to AC22. The builder rule for `alternatives` was
  unspecified before this change apart from the `full-coverage` case.
- 2026-12-08, second review of those additions: R1 (alternative `leaves` computed by re-running
  the per-release check through `audit/internal/facts/explain.go`, moved here from 05, with the
  note `alternative_leaves_unknown`), R2 (alternative kind mapping from the code's `minimum`,
  `full_coverage` and empty kinds; no `newest`), R4, R5 and R18 (decision set covers residual
  groups, residual entries, the `higher_step_available` alternative, a runtime row with `impact`,
  and every critical or high residual line; `worst_band` on residual entries and groups), R7
  (definition of done covers AC20 to AC22), R20 (`within-line` reads `candidate-found` and
  `eligible` trials and the record's `installed`), R22 (`epss_max` to three significant digits;
  missing `kev` read with the fetch status) and R24 (AC19 wording) applied.

No implementation changes recorded.
