# Audit 13.03 — Per-dependency digest and detail records

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-03-digest`,
on `audit-13-02-slim`. **Size:** large. **Evaluator change:** none.

## 0. Capability

Every `run`, `ingest` and `enrich` builds `digest.md`, an ordered action table keyed by
declared direct dependency, and `dependencies.jsonl`, one self-contained record per row;
`report` re-renders `digest.md` from the stored records. Counts use one unit, each row has one
action class, one target and exact commands, and no residual route contradicts a selected
action.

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
  `RecommendationAlternative` in `recommendation_types.go`; the coordinated trial behind
  `evaluated[]` (`tryController` in `recommendations.go`, `planFor` in
  `recommendation_plan.go`) and the per-release check `evaluateRelease` in
  `audit/internal/facts/candidate_routes.go`, which `explain.go` wraps; `VersionPolicy` in
  `candidates.go`; `freshness.RuntimeLine`, which sets `RuntimeBaseline.CurrentStatus`;
  `reportCommand` in `audit/cli/report.go` and `enrichCommand` in `audit/cli/enrich.go`.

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
- The unit is the affected copy: a `copies[]` entry with `status: "affected"`. Copies with
  `status: "unknown"` are not counted anywhere; their number is a run condition.
- Every affected copy has exactly one disposition: cleared by exactly one row, or left in exactly
  one residual list. A copy with no path from a declaration is left in the project's
  `unattributed` group. The sum of `clears.copies` plus the left total equals the affected total.
- `leaves` is final and order-independent: the affected copies reachable from the subject that
  no row of the digest clears. Only `clears` and `open_after` depend on the canonical order.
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
| `audit/internal/digest/build.go` | New | Records from the companion: attribution, classes, order, the order-dependent counts `clears` and `open_after`, the final `leaves`, list caps |
| `audit/internal/digest/types.go` | New | The record types below |
| `audit/internal/digest/routes.go` | New | Route choice for left copies; the contradiction guard |
| `audit/internal/digest/commands.go` | New | Command templates per tool |
| `audit/internal/digest/markdown.go` | New | `digest.md` rendering and overflow rules |
| `audit/internal/digest/jsonl.go` | New | `dependencies.jsonl` encoding |
| `audit/internal/facts/explain.go` | New | Two exported entry points over the existing checks, which they do not alter (see "Explain entry points"): `ExplainControllerTrial`, the coordinated trial for one controller and target, used for alternatives; `ExplainRelease`, the copy-level check per (copy, action), used by `audit query release` ([05](05-audit-query.md)) |
| `audit/schema/zazzles.audit.dependency.v1.schema.json`, `docs/audit/schema/` copy | New | The record schema, a `oneOf` on `kind` |
| `audit/schema/zazzles.audit.run.v1.schema.json`, `docs/audit/schema/` copy | Modified | `digest` and `dependencies` references, `digest.over_cap`, the limit `digest_unbalanced` (02's schemas reject unknown properties) |
| `audit/schema/zazzles.audit.candidate-inputs.v1.schema.json`, `docs/audit/schema/` copy | Modified | Optional `repository` per package |
| `audit/cli/copy_evidence.go`, `output.go`, `manifest.go`, `ingest.go`, `enrich.go` | Modified | Build and publish both files on `run`, `ingest` and `enrich`; record path and digest in `run.json` as `digest` and `dependencies`; add to `managed` |
| `audit/cli/report.go` | Modified | Re-render `digest.md` from the stored `dependencies.jsonl`; build both files for a bundle that has none (see "Where the files are built") |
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
    Order     *int         `json:"order,omitempty"`     // dependency, runtime, set
    Project   ProjectRef   `json:"project"`
    Name      string       `json:"name,omitempty"`      // dependency
    Declared  string       `json:"declared,omitempty"`
    DeclaredIn string      `json:"declared_in,omitempty"`
    Installed string       `json:"installed,omitempty"`
    OwnCopyAffected *bool  `json:"own_copy_affected,omitempty"`
    InstalledDeprecated *bool `json:"installed_deprecated,omitempty"`
    Opaque    *Opaque      `json:"opaque,omitempty"`
    Scope     string       `json:"scope"`               // prod, dev, unknown
    Usage     *Usage       `json:"usage,omitempty"`
    Affected  Counts       `json:"affected"`
    Advisories *AdvisoryRefs `json:"advisories,omitempty"`
    Action    *Action      `json:"action,omitempty"`    // all kinds but residual-group
    Fallback  *Action      `json:"fallback,omitempty"`  // remove-unused only (04)
    Target    *Target      `json:"target,omitempty"`
    CodeChange *CodeChange `json:"code_change,omitempty"`
    Clears    *Cleared     `json:"clears,omitempty"`    // all kinds but residual-group
    Leaves    *Left        `json:"leaves,omitempty"`    // dependency, runtime, set
    StandaloneClears *int  `json:"standalone_clears,omitempty"` // dependency, runtime, set
    OpenAfter *int         `json:"open_after,omitempty"` // dependency, runtime, set
    Basis     string       `json:"basis,omitempty"`     // all kinds but residual-group
    Alternatives []Alternative `json:"alternatives,omitempty"`
    Residual  []ResidualCause  `json:"residual,omitempty"`
    Runtime   *RuntimeMove `json:"runtime,omitempty"`   // kind runtime
    Set       *SetInfo     `json:"set,omitempty"`       // kind set
    Package   *PackageMove `json:"package,omitempty"`   // kind package
    Group     *GroupInfo   `json:"group,omitempty"`     // kind residual-group
    EcosystemDetail map[string]any `json:"ecosystem_detail,omitempty"`
    Notes     []string     `json:"notes,omitempty"`
}

type RuntimeMove struct {
    Name           string   `json:"name"`
    Current        string   `json:"current,omitempty"`
    CurrentStatus  string   `json:"current_status"`   // supported, ending, eol, unknown
    Recommended    string   `json:"recommended,omitempty"`
    RecommendedEOL string   `json:"recommended_eol,omitempty"`
    Impact     []string `json:"impact,omitempty"`      // at most 20
    ImpactMore int      `json:"impact_more,omitempty"`
}

type SetInfo struct {
    Members     []string `json:"members"`              // package record IDs, at most 50
    MembersMore int      `json:"members_more,omitempty"`
    Packages    int      `json:"packages"`
    Locations   int      `json:"locations"`
}

type PackageMove struct {
    Name            string   `json:"name"`
    From            []string `json:"from"`
    To              string   `json:"to"`
    Locations       int      `json:"locations"`
    PredictedStatus string   `json:"predicted_status"`  // clears, affected, unknown
    Controllers     []string `json:"controllers"`       // at most 20
    ControllersMore int      `json:"controllers_more,omitempty"`
    SetID           string   `json:"set_id"`
}

type GroupInfo struct {
    By              string         `json:"by"`
    Controllers     []string       `json:"controllers"`  // at most 20
    ControllersMore int            `json:"controllers_more,omitempty"`
    Owner           *OwnerRef      `json:"owner,omitempty"`
    Packages        []PackageCount `json:"packages"`     // at most 20
    PackagesMore    int            `json:"packages_more,omitempty"`
    ByReason        map[string]int `json:"by_reason"`
    WorstBand       string         `json:"worst_band"`
    Route           Route          `json:"route"`
    Refs            []string       `json:"refs,omitempty"` // at most 20
    More            int            `json:"more,omitempty"`
}

type Route struct {
    Class   string `json:"class"`
    Package string `json:"package,omitempty"` // the package the route acts on
    Target  string `json:"target,omitempty"`  // when the step names one
    Change  string `json:"change,omitempty"`
}
```

Kind-specific fields are nested objects on the record, never top-level fields. Which common
fields each kind carries:

| Kind | Common fields carried | Absent |
| --- | --- | --- |
| `dependency`, `runtime`, `set` | All: `order`, `action`, `standalone_clears`, `clears`, `leaves`, `open_after`, `basis`, plus `project`, `scope`, `affected`, `advisories`, `notes` | none |
| `package` | `project`, `scope`, `affected`, `advisories`, `action`, `clears`, `basis`, `notes` | `order`, `standalone_clears`, `leaves`, `open_after` |
| `residual-group` | `project`, `scope`, `affected`, `advisories`, `notes`, and `group` | `order`, `action`, `clears`, `leaves`, `standalone_clears`, `open_after`, `basis` |

The pointer fields are omitted for the kinds that lack them. The schema is a `oneOf` on `kind`,
each branch with its own `required` list and `additionalProperties: false`. A package record
names its set in `package.set_id`. The other nested types carry the fields of
[README section 7](README.md#7-dependenciesjsonl) with the same JSON names. The schema file is
the written-out contract; `TestRecordTypesMatchSchema` compares the types with it by
reflection.

**File order.** Projects in directory byte order; within a project, table rows by `order`, then
package records by ID, then residual groups by ID.

### Builder rules

**Subjects.** One `dependency` record per distinct (manifest path, normalized name) among the
roots of `copies[].paths[]` of affected copies. Its ID is
`dep:<manifest path>:<normalized name>`, with the normalization of
[README section 7](README.md#7-dependenciesjsonl); the manifest path is the project directory
joined with the route's manifest, relative to the repository root. A package "is a declared
dependency" exactly when the action's or step's `location` is the target of a root edge of the
project's graph; the name alone never decides it, so a transitive copy of a declared name is
not treated as the declaration. A name declared in two sections of one
manifest is one record whose `declared_in` is the production section. Workspace members and
separate requirement files are separate manifests. `installed` is the version of the copy the
root edge points at. A root with no `range` is `opaque`, filled from the saved lockfile entry
(`resolved`, `integrity`).

**Companion states.** Each project is in one of three states, decided from the companion:

| State | Condition | Digest |
| --- | --- | --- |
| 1. Candidates present | Copies computed and `candidates[]` present for the project | Every rule of this specification |
| 2. Copies without candidates | Copies computed, no `candidates[]` for the project: a run without `--remediation-facts`, or project reason `candidate_companion_limit` | One record per declared dependency that reaches an affected copy, class `none`, `basis: "step"`, no target, no command (`command_reason: no_command_for_class`), `standalone_clears` 0, `clears.copies` 0 and `leaves` equal to its reachable affected copies; reachability from `copies[].paths[]`. Run condition `Candidate evaluation: off`, or `Candidate evaluation: limited: candidate_companion_limit` |
| 3. No copies | No companion, project reason `companion_limit`, copies `unsupported` (an ecosystem other than npm and pnpm, or an unsupported lockfile), no lockfile, or graph failure | No action table and no records for the project; the verdict and run conditions state `copies not computed (<reason>)`, for example `copies not computed (unsupported: ecosystem)` |

The affected count of a project in state 3 is the sum of `libraries[].affected_copies` over its
libraries when every one carries the field, else `unknown`; it is never `totals.copies`, which
is repository-level. When any project is in state 3 the verdict reads
`n affected copies in computed projects; <dir> not computed (<reason>)`, one clause per such
project.

**Composer and Python.** `copies[]` is `unsupported` (reason `ecosystem`) for every ecosystem
except npm and pnpm, and specifications 01 to 05 do not change the companion. Composer and
Python projects are therefore in state 3: no action table, run condition
`copies not computed (unsupported: ecosystem)`. Rows for them need copy assessment for those
ecosystems, which is a later specification. The ID function keeps PEP 503 and Composer name
normalization and is unit-tested for both, so the IDs are fixed before those rows exist.

**Partial and unknown copies.** A project whose copies assessment is `partial` (reasons
`route_limit`, `audit_incomplete`) still has an action table, and the run conditions add
`Copies: partial (<reasons>)`. A copy whose `paths[]` were cut by `route_limit` is counted under
the declarations of the paths that were recorded; it is never `unattributed`, and a removal
([04](04-usage-evidence-and-remove.md)) never counts it as cleared. Copies with
`status: "unknown"` are not counted; their number is the run condition
`Copies of unknown status: n`, and it makes `audit query summary` report `complete: false`
([05](05-audit-query.md)).

**Scope and band values.** A copy's scope is `prod`, `dev` or `unknown` (`copies[].scope`). An
`unknown`-scope copy is counted in every total and in a third verdict-table row `unknown`,
shown only when non-zero; a record's `scope` is `prod` when any reachable copy is `prod`, else
`dev` when any is `dev`, else `unknown`. Band `unknown` is the fifth figure everywhere: the
action-table column is `Affected C/H/M/L/U` and the verdict table has an `Unknown` column.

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
| `plan.actions[]` with `parent-upgrade` whose package is not a declared dependency, and whose dependents' ranges admit the target | A `package` record in the parent set `set:<project dir>:parent`, class `parent-led`, with the refresh template for that one name; `basis: plan` |
| `plan.actions[]` with `parent-upgrade` whose package is not a declared dependency, and which its dependents' ranges exclude | A `package` record in the override set `set:<project dir>:override` with the override template for that name: installing it means forcing it past those ranges; `basis: step` |
| `plan.actions[]` with `range-refresh` or `child-refresh` | A `package` record keyed by name; locations merged; member of the refresh set; `basis: plan` |
| `plan.actions[]` with `dependency-resolution` | No row; listed in the owning dependency's `ecosystem_detail.resolved_afresh` |
| A `plan.covered` location whose copy appears in the `covered[]` of a recommendation served by a selected action, with reason `removed_by_target` | Cleared by the row of that action |
| `plan.remaining[]` copy, route chosen `refresh` with `resolves_status: clears` | Joins the refresh set; `basis: step` |
| `plan.remaining[]` copy, route chosen `parent-upgrade` or `manifest-edit` naming a declared dependency that has no own action | That dependency's own action; `basis: step`. When several steps name different targets for one dependency, the highest target is the action and each lower target is an alternative of kind `minimum` |
| `plan.remaining[]` copy whose chosen step names a declared dependency that has an own action at a lower target | The copy stays left with reason `higher_step_available`; the step's target is added to the dependency's `alternatives` with `kind: "full-coverage"` |
| `plan.remaining[]` copy, route chosen `override` | A `package` record in the override set; `basis: step` |
| `plan.remaining[]` copy, route `replace`, `upgrade-blocked`, or none | Left, with the reason code |

A set row's `commands` are those of its members that have one, in member order; a member with
no command contributes none and the set row's `command_reason` is absent when at least one
member has a command.

Every `plan.covered` location and every `plan.remaining[]` entry ends in exactly one of these
rows. When a copy cannot be placed, the builder writes neither `digest.md` nor
`dependencies.jsonl`, adds `digest_unbalanced` to `run.json` `limits`, prints one console line
saying the digest was not written and why, and leaves the audit's exit code unchanged; it never
drops a copy to make the totals balance.

Route choice among a left copy's `next_steps[]` follows
[README section 5](README.md#5-action-classes). A `parent-upgrade` step whose named parent is
not a declared dependency is not chosen; the copy keeps its next candidate route.

**Contradiction guard.** The guard visits `plan.remaining[]` in file order, and each entry's
`next_steps[]` in their order, so "an earlier chosen route" has one meaning. Before a route is
chosen, a step is dropped when (a) it names a package
that a selected action or an earlier chosen route already moves, and its target is lower than
or equal to that target under the project's version ordering, or (b) its copy is covered with
`removed_by_target`, or (c) its `current` differs from the version the selected actions leave at
that location. Dropped steps are counted per project and reported in the digest's run conditions
as `Dropped contradicting steps: n` and in the first record's `notes` as
`residual_steps_dropped`. The guard is keyed by package and location. When a selected action or
a chosen route moves a step's package at that location to the same or a higher target, the copy
joins that move, whatever the file order. `route_contradicts_plan` applies only to a copy whose
steps all name a `current` that differs from what the plan leaves there.

**Class.** The ladder of [README section 5](README.md#5-action-classes) decides. In particular a
dependency with a release that clears some copies keeps that release's class; its uncleared
copies go to `residual[]` with route `replace` and note code `partial_replace`.

Rule 2 (`replace`) in companion terms: the dependency's usage is not `not-found`, and either
(a) its recommendation has `status: none-available` and every entry of its `evaluated[]` is
`none-available` or `eligibility: ineligible`, or (b) every left copy it alone controls has a
`replace` step whose `package` is the dependency's own package. A recommendation of status
`unknown` gives class `none`, never `replace`; the hold reason appears in `leaves.by_reason`.
Either form needs at least one left copy reachable from the dependency: when the refresh,
parent or override set clears every copy, rules 6 and 7 apply instead, because nothing is left
to replace.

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
   then scope (`prod`, `dev`, `unknown`), then name, then ID.
3. Walk the order once. Each row claims the copies its action clears that no earlier row
   claimed; that count is `clears`. `open_after` is the project's affected total minus all
   claims so far. After the walk, `leaves` of each row is the set of affected copies reachable
   from the subject that no row of the digest claims, so it is final and does not depend on
   the row's position; those copies are exactly the subject's copies in `## Left open`.
   `leaves.by_band` and `leaves.by_reason` each sum to `leaves.copies`. Set rows have `leaves`
   0.

The digest's order line reads: "`Clears` and `Open` hold only in this order; `Alone` holds in
any order; `Leaves` is what stays open after every row."

**Dependency rows without an own action** get class `override`, `refresh-in-range` or `none` by
the ladder, `clears.copies` 0 and `clears.via` naming the set. The flag `step` and
`basis: step` describe a row's own action only: such a row never inherits them from the set
row that clears its copies, which carries them itself. With candidates present (state 1) a row
without an own action has `basis: plan`; in state 2 it has `basis: step`.

**A set move and an own action for one package.** When the refresh or parent set moves a
declared dependency's own copy to a version at or above the target of the dependency's own
action, the dependency has no own action for that move: ladder rules 6 to 8 give its class and
the set clears its copies. When the own target is higher, the own action stays and the set does
not name that location.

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
`## Left open` and an input to the decision set. Each `residual[]` entry also records `scope`
from its own left copies by the row rule, and `## Left open` prints it.

**Route objects.** `residual[].route` and `group.route` are a `Route`: `class`, `package` (the
package the route acts on), `target` (when the chosen step names one) and `change`. They carry
no commands. The `Route` column of `## Left open` prints `<class> <package>`, or `none`.

**Reason codes.** The keys of `leaves.by_reason` and `group.by_reason`, `residual[].reason` and
the `<reason>` of a `<dependency ID>#<reason>` line ID come from one rule:

1. The copy's `reason` in `plan.remaining[]`;
2. except when the chosen route is `replace` or `upgrade-blocked`: then the chosen step's
   `reason`, cut at the first `:` (`runtime_unbound:ext-xml` gives `runtime_unbound`); a step
   reason starting `admits_` gives `admits_lower_release`;
3. builder codes, where the builder decides: `higher_step_available`, `route_contradicts_plan`,
   `unattributed`, and `other` for the entry that sums `residual[]` entries beyond the cap.

The schema checks the pattern `^[a-z0-9_]+$`, not an enum, because the evaluator owns its codes.
No reason code or ID ever holds a version or package text.

**List caps.** Every list in a record is capped and carries a sibling count of what was cut, so
no record exceeds 4,096 bytes on a large tree:

| List | Cap and order | Sibling count |
| --- | --- | --- |
| `clears.refs`, `leaves.refs`, `group.refs` | 20, copy ID order | `more` |
| `advisories.ids` | 20, worst band first | `more` |
| `group.packages`, `residual[].packages` | 20, worst band first, then name | `packages_more` |
| `package.controllers`, `group.controllers` | 20, ID order | `controllers_more` |
| `set.members` | 50, ID order | `members_more` |
| `action.commands` of a `set` record | Cut from the end until the record fits 4,096 bytes; the closing lockfile command stays last. A refresh command that does not fit is first written as commands of at most 20 names | `action.commands_more` |
| `leaves.groups` | 20, ID order | `groups_more` |
| `runtime.impact` | 20, name order | `impact_more` |
| `residual[]` | 8 entries, worst band then copies descending; the rest summed into one entry of reason `other` | the `other` entry's `copies` |
| `usage.surfaces[*].where` ([04](04-usage-evidence-and-remove.md)) | 3 for the first surface in the `Used` order, 1 for each further surface | the surface's `count` |
| `alternatives` | 3 | none |
| each list in `ecosystem_detail` | 20 | `<list>_more` |

Measured on synthetic records with real NodeGoat names (sampling T4, 2026-12-08): 103 records,
123 KB typical and 150 KB worst case; dependency records 1.3 to 3.0 KB, package records 0.77 to
1.35 KB; without the caps one record reached 4,156 bytes (six usage surfaces) and a vendored
owner with more than about 70 packages or a set with more than about 100 members would exceed
the 4,096-byte cap.

A set record's commands are the one list whose size follows member name length, so it is cut by
bytes, not by count. The whole sequence stays recoverable from the member `package` records,
each of which carries its own command, and `digest.md` always prints the set's whole command,
assembled from those records when `commands_more` is above 0.

**Byte fit.** The list caps bound counts, not name lengths, so a last step guarantees the cap.
It runs only on a record that still exceeds 4,096 bytes, cuts one item at a time from the end
of a list into its sibling count, and stops as soon as the record fits:

| Kind | Lists, in this order |
| --- | --- |
| `dependency` | `residual[].packages` (the entry listing the most first, the later entry on a tie), `residual[].refs` the same way, `leaves.refs`, `clears.refs`; then the last `residual[]` entry is folded into `other`, as the eight-entry cap does |
| `package` | `clears.refs`, `ecosystem_detail.locations`, `package.controllers`, `package.moves` |
| `set` | `action.commands`, `clears.refs`, `set.members` |
| `runtime` | `runtime.impact` |
| `residual-group` | `group.packages`, `group.controllers` |

Every copy stays counted. A record that still does not fit writes neither file and records the
limit `digest_record_over_cap`, which, like `digest_unbalanced`, is dropped when a bundle is
read (AC29).

Amended 2026-12-22: the version-scoped template `override-scoped` is removed. npm matches a
`<name>@<from>` key against the range a dependent asks for, so it also moves a copy at another
version whose dependent's range admits `<from>`; the npm 12 confirmation of 2026-12-08 is
withdrawn, and an override member gets the flat key under its guards. The rule below is the
current one; it used to write one `<name>@<from>` key per installed version with npm 12
([override commands](../../../../docs/audit/reference/rules/planning.md#override-commands);
the run is in section 13).

**Targets per location and override commands.** A package record keeps each location's target:
`package.to` when every moved location has the same target, otherwise `package.moves` (`from`,
`to`, `locations`; cap 20, `moves_more`) and no `to` or `action.target`. Set sections of
`digest.md` print one line per distinct target. An override member writes a flat
`overrides[<name>]=<to>`, which forces every installed copy of the name, so a command changes
only copies its record covers. It is written only when the member has one target, every
installed copy of the name is a member copy and no other row moves the name. A member whose key
would change an installed copy that an earlier row moves to a different version is withheld with
`command_reason: command_conflicts_earlier_row`, checked first, and the run conditions count
withheld commands; any other failed guard gives `command_reason: template_unverified`.

**A set whose commands leave members out.** A set row counts every member's copies in `clears`,
also those of a member without a command. When the set has commands and at least one member has
none, its `Commands and notes` entry and, in `report.html`, the same entry and the command list
of the step's saved assessment say after the commands:
`Partial: these commands do not clear the whole row. No command for <n> of its <m> packages:
<names> (<command_reason>); ….` Every such member is named, grouped by reason, never "and n
more". A command list cut to fit its record keeps this note, and `report.html` says that the list
is cut and that `digest.md` has the whole sequence. When no member has a command and their
reasons differ, both outputs say `No command for any of its <n> packages:` with the same groups,
in place of one reason for the whole set.

**Target facts.** `target.runtime`, `target.deprecated`, `target.published` and unmet peers come
from the release evidence of the recommendation (`release_evidence[]`, `unmet_peers`) or, for a
`step` target, from the saved candidate inputs for that package and version. `runtime_status`
compares `target.runtime` for the project's runtime with `runtime.current` and
`runtime.recommended`. `target.in_declared_range` is true when the declared range admits the
target under the project's range matcher, and absent for opaque declarations. `advisories.ids`
lists the primary IDs of advisories on copies reachable from the subject, worst band first, cut
at 20 with `more`. When `runtime_status` is `needs_recommended`, the row gets `requires` with
the runtime record's ID and the flag `needs:#n` naming the runtime row. Unmet peers set the
flag `peers`; `target.deprecated: true` sets `deprecated-target`.

**Installed deprecation.** A dependency record carries `installed_deprecated` (boolean), copied
from `recommendations[].installed_deprecated` for its recommendation and absent when that is
absent. It is the only source of the flag `deprecated-installed`.

**Runtime status.** `runtime.current_status` takes the values `RuntimeBaseline.CurrentStatus`
has in code (set by `freshness.RuntimeLine`): `supported`, `ending`, `eol`, `unknown`.

**Closed lists.** The schema holds these as enums:

| Field | Values after specifications 01 to 05 |
| --- | --- |
| `notes` | `partial_replace`, `usage_inconclusive`, `referenced_by_tooling_only`, `no_within_line_candidate`, `no_within_line_evaluated`, `alternative_leaves_unknown`, `residual_steps_dropped` |
| `alternatives[].status` | The `coverage` of that release in the code: `complete`, `partial`, `unknown` |
| `action.command_reason` | `no_command_for_class`, `template_not_implemented`, `template_unverified`, `opaque_declaration`, `command_conflicts_earlier_row` |
| `runtime.current_status` | `supported`, `ending`, `eol`, `unknown` |

A later specification that adds a note code extends the schema enum in the same pull request
(06 `projected_tree`, `introduces_affected`; 07 `joint_clears_counted_here`,
`joint_clears_counted_at_last`; 08 `vendored_owner_no_later_release`, `vendored_owner_kept`).
`alternatives[].reason` is the recommendation alternative's `reason` cut at the first `:`,
checked by the pattern `^[a-z0-9_]+$`; 06 adds `introduces_affected` and
`advisory_scope_partial`.

**Opaque declarations.** A dependency row whose declaration is opaque (git, URL or path source)
has empty `commands` and `command_reason: opaque_declaration` for every class that has a
template, because the templates write a registry version over the source; the flag `opaque`
is set. Classes without a template keep `no_command_for_class`.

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
[specification 04](04-usage-evidence-and-remove.md). The column's surface order, fixed here for
04, is `code`, `script`, `ci`, `config`, `markup`, `other`. The schema already holds the
`remove-unused` record's `fallback` action object, which 04 fills; this specification never
writes it.

**Overflow.** The overflow rules of [README section 6](README.md#overflow-rules) are applied in
their order; each application adds a line to `## Not shown` with the count and the query that
lists the collapsed rows. When the file still exceeds 32 KB it is written whole and `run.json`
records `digest.over_cap: true`.

### Where the files are built

`run`, `ingest` and `enrich` build the records and write both files. `report` does not rebuild:
it renders `digest.md` from the stored `dependencies.jsonl`. For a bundle without
`dependencies.jsonl`, `report` builds the records from the companion and `raw/`, writes both
files and records them in `run.json`; when `raw/` is missing or fails its digests, it writes
neither file, prints one notice to standard error naming the reason, and keeps its exit code.

### Decision set, exploit markers and alternatives

**Decision set.** The rule of [README section 6](README.md#decision-set). A row is in the
decision set when any of these holds:

- its class is `major`, `replace`, `none` or `override` (a dependency row whose copies are
  cleared only by forced versions);
- its class is `runtime-prerequisite` and the runtime record's `impact` is not empty;
- its flags include `code-change`, `step`, `peers`, `opaque` or `usage?`, where `step` is set
  for the row's own action only and never inherited from a set that clears its copies;
- it is the dependency named by a `higher_step_available` step, so it carries that rule's
  `full-coverage` alternative (a dependency that only reaches such a copy is not selected by
  this clause);
- its `residual[]` has an entry whose `route.class` is `replace` or `none`, or whose
  `worst_band` is `critical` or `high`.

A `residual-group` record is in the set when its `route.class` is `replace` or `none`, or its
`worst_band` is `critical` or `high`. The verdict prints
`Decision set: rows <numbers>; left-open groups <IDs>.` followed by
`Open their records; every other row is complete here.`; the groups clause is omitted when no
group is in the set, the rows clause when no row is, and `Decision set: none.` is printed when
the set is empty. For every row outside the
set, the digest row and its `Commands and notes` entry together state the class, the target,
each command and the counts, so no fact a work item needs is only in the record. A set row
prints its whole command in `### Commands and notes`, every member name included, never
"and n more"; the `## Refresh set`, `## Parent set` and `## Override set` lines may still be
collapsed by overflow rule 3, because the command alone is complete.

Measured on NodeGoat with an approximation of this builder (sampling T2, 2026-12-08): the set
holds 26 of 32 rows and 7 of 7 groups, 33 of 103 records, about 61 KB of a 123 KB detail file;
the saving is the 64 package records that are never opened. Without the `override` clause, 10
NodeGoat rows and 1 vuln-nextjs row whose prototype work order needed the record were missed.

**Exploit markers.** `advisories.kev` is the number of primary advisories affecting copies
reachable from the subject that the known-exploited catalogue lists; it is omitted when 0 or
when the catalogue was not fetched, so a consumer reads a missing `kev` together with the `kev`
fetch status in the run conditions. `advisories.epss_max` is the highest EPSS probability among
them, to three significant digits; it is omitted when no score was fetched. The flag `exploited`
is set exactly when `advisories.kev` is 1 or more.

**Alternatives.** Written only for rows of the decision set, at most three, in this order:

1. `within-line`: among the releases the recommendation evaluated (`evaluated[]`) with
   `status: candidate-found`, `eligibility: eligible` and a non-empty `target`, the one that
   crosses no breaking boundary from the record's `installed` version, judged with the
   project's `VersionPolicy`, and has the highest `covered`, the lowest such release on a tie.
   Written only when the row's own target crosses a breaking boundary. When no release of the
   installed line was evaluated at all, none is written and the record carries the note code
   `no_within_line_evaluated`; when some were and none qualified, the note code is
   `no_within_line_candidate`. Having none is the normal case: in the sampled bundles 5 of 6
   selected breaking routes had none, 3 of them because no release of the installed line was
   evaluated (sampling T3, 2026-12-08).
2. The recommendation's own `alternatives[]`: `minimum` becomes `minimum`, `full_coverage`
   becomes `full-coverage`, an entry with an empty `kind` (a same-line patch near the target) is
   skipped, an entry whose target equals the row's target is skipped, and an entry whose target
   equals a `within-line` alternative already written is skipped. Both within-line hits in the
   sample were the recommendation's `minimum` release.
3. The `full-coverage` alternative of the `higher_step_available` rule above.

Each carries `target`, `change`, `status` (the `coverage` of that release), `reason` (the
recommendation alternative's `reason` cut at the first `:`; absent for kinds 1 and 3), and
`clears` and `leaves` counted in affected copies as if that alternative were the only action
applied, and `leaves_worst`, the worst band among the copies it leaves, omitted when it leaves
none. A trial and a recommendation alternative hold only a count (`covered`), not which copies
a release clears. The builder therefore calls `ExplainControllerTrial` for that controller and
target over the saved candidate inputs: `clears` is the trial's covered copies (equal to the
stored `covered` count in 9 of 9 sampled recommendations, so no replay is needed for the
count), and `leaves` is the affected copies reachable from the subject by `paths[]` minus the
trial's covered copies. `leaves` is never taken from `recommendations[].remaining[]`: 778 of
1,058 of those entries in NodeGoat are copies the controller does not reach by `paths[]`. So
`clears + leaves = affected.copies` holds for every alternative. When the candidate inputs are
absent, `leaves` and `leaves_worst` are omitted and the record carries the note code
`alternative_leaves_unknown`. These are what the framework's severity rule reads: whether
declining a refactor leaves anything critical or high. `reason` is a code, never package text.

### Explain entry points

`audit/internal/facts/explain.go` exports two functions and changes no check:

- `ExplainControllerTrial`: the coordinated trial for one controller and one target, the search
  behind `evaluated[]` (`tryController`, which calls `planFor`). It returns the trial's status,
  coverage, covered copies and remaining copies by location. The builder uses it for
  alternatives.
- `ExplainRelease`: the copy-level check (`evaluateRelease`) for each (copy, action) pair of a
  named package release, returning per pair the result, reason and blocking edges. `audit query
  release` ([05](05-audit-query.md)) uses it.

### Command templates

Amended 2026-12-22: the template `override-scoped` is removed (see the amendment under
targets per location and override commands above).

[Audit 25](../25-pnpm-commands.md) amends the pnpm rows (2026-12-22): pnpm refresh and
override are confirmed on pnpm 11 and 12 in new forms.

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
| Composer, Python tools | all | none; `command_reason: template_not_implemented` (no row reaches it until copy assessment covers those ecosystems) | as the class implies |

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
| `package.json` `pnpm` object | Only the key `overrides`, a flat object whose keys are a package name, `name@range` or `parent>name` (either side may have a range), and whose values are a version or range in the npm grammar | Any other `pnpm` key; values that are `link:`, `file:`, `workspace:`, `npm:` aliases, URLs or `-` (removal) |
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
- Composer and Python command templates, and rows for Composer and Python projects: they need
  copy assessment for those ecosystems, a later specification.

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
   so two implementations produce the same order; the order-dependent counts `clears` and
   `open_after` follow from it.
9. **`leaves` is final.** It is what stays open after every row, so `leaves.by_band` and
   `leaves.by_reason` sum to `leaves.copies` and the framework's severity rule reads one
   number. Rejected: a cumulative `leaves`, whose by-reason split could not be stated.
10. **`report` renders, the other commands build.** `report` re-renders from stored records so
    it never changes counts; it builds only for a bundle that has no records.
11. **A parent move its dependents' ranges exclude is an override.** Installing it needs a
    forced version, so it joins the override set with `basis: step`.
7. **Group IDs name the package or owner.** A controller-set hash would change after most
   fixes; the framework carries IDs across gate audits.
8. **A hint, not a decision flag.** The audit cannot size a refactor; it reports the boundary
   crossed and whether the dependency is referenced.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | On a synthetic graph with two controllers, a shared child, a private child each and a runtime move, the records have the expected kinds, IDs, classes, targets and order, and each affected copy has exactly one disposition; `sum(clears) + left = affected`; each row's `leaves` equals the copies of its subject in `## Left open` and is the same under every input order, with `leaves.by_band` and `leaves.by_reason` each summing to `leaves.copies`; a copy with `status: unknown` is counted nowhere and appears in `Copies of unknown status: n`. | `TestDigestTwoControllersSharedChild` in `audit/internal/digest` (golden `audit/testdata/digest/two-controllers/`) |
| AC2 | Eight per-location refresh actions of one package and version become one `package` record with `locations: 8` and one refresh-set row whose single command names the package once. | `TestDigestMergesRefreshes` |
| AC3 | A left copy with a `refresh` step and `resolves_status: clears` joins the refresh set and its rows are `basis: step`; with `affected` or `unknown` it stays left. | `TestDigestPromotesVerifiedRefreshSteps` (table) |
| AC4 | A step at or below a selected target, a step for a removed copy and a step with a stale `current` are dropped and counted; a higher step for a dependency with an own action leaves its copy with `higher_step_available` and adds a `full-coverage` alternative. The guard visits `plan.remaining[]` in file order: two entries whose steps name one package at different targets, given in both file orders, keep the step of whichever comes first and the result follows that order. On Audit 11's fixture, once 11 has merged, nothing is dropped. | `TestDigestContradictionGuard` (table) |
| AC5 | Class choice follows the eight-rule ladder; one case per rule, plus an opaque root, a dependency declared in two sections, and a dependency with a clearing bump and a no-route group (class `bump`, residual route `replace`, note `partial_replace`). Rule 2 is reached by each companion form: a `none-available` recommendation whose trials are all `none-available` or ineligible, and a dependency whose solely controlled left copies all carry a `replace` step for its own package; a recommendation of status `unknown` gives `none` with its hold reason in `leaves.by_reason`. | `TestDigestActionClassLadder` (table) |
| AC6 | Route choice for a left copy follows the preference order, including "override never into a vendored copy" and "parent step naming a non-declared parent is not chosen"; a `parent-upgrade` plan action on a non-declared package becomes a parent-set member and its covered copies are cleared there, and one whose dependents' ranges exclude the target becomes an override-set member with `basis: step`, the set row listing the commands of the members that have one and naming every other member with its reason (`TestSetNamesMembersWithoutCommand`); a transitive copy that shares a declared name is not treated as the declaration (root-edge test); each `residual[].route` and `group.route` has `class`, `package`, `target` and `change` and prints as `<class> <package>`; reason codes follow the reason-code rule (a `replace` step reason `runtime_unbound:ext-xml` gives `runtime_unbound`, an `admits_` reason gives `admits_lower_release`, entries beyond eight are summed as `other`) and match `^[a-z0-9_]+$`. | `TestDigestRoutePreference` (table) |
| AC7 | `digest.md` matches the golden for each fixture: section order, the header line naming the order used and the order line stating that `Leaves` is what stays open after every row, column names including `Affected C/H/M/L/U`, the verdict table's `Unknown` column and its `unknown` scope row only when non-zero, code spans around every name, version, range, path and command, no `&#` sequence, final newline. | `TestDigestMarkdownGolden` |
| AC8 | A package whose metadata holds Markdown, a backtick, a newline or an instruction-like sentence in `repository` or its name cannot break out of a code span or appear as prose; a non-`https` or oversized repository value is not written. | `TestDigestUntrustedMetadata` (table) |
| AC9 | Every line of `dependencies.jsonl` validates against `zazzles.audit.dependency/v1`, is at most 4,096 bytes, and can be decoded alone; record types match the schema; each kind carries exactly the common fields of the kind table (a `package` record has no `order` or `leaves`, a `residual-group` no `action` or `basis`) and a package names its set in `package.set_id`; records follow the file order; `notes`, `alternatives[].status`, `action.command_reason` and `runtime.current_status` outside their closed lists fail validation. Overflow fixture: usage on six surfaces, three alternatives on a row, a vendored group of 60 packages and a set of 120 members; every list is cut at its cap with its sibling count and every record stays within 4,096 bytes. | `TestDependencyRecordsValidate`, `TestRecordTypesMatchSchema`, `TestDependencyRecordCaps` |
| AC10 | Commands are emitted only for confirmed templates, with flags chosen by `declared_in`, exact pins and workspace membership; `manifest_edit` matches the template table; a name with a dot or a scope is written in bracket form; a name or version outside the grammar yields no command; with no confirmation recorded every row is `template_unverified`; an opaque declaration of class `bump` or `major` has no command and `command_reason: opaque_declaration`. | `TestDigestCommands` (table over npm and pnpm) |
| AC11 | `ingest --raw` of a bundle reproduces `digest.md` and `dependencies.jsonl` byte for byte; `run.json` records both digests. | `TestRawReplayDigest` in `audit/cli` |
| AC12 | Size on the synthetic large graph of 02 (30 dependencies, 190 affected copies): `digest.md` at most 32 KB, with the measured size recorded against the 20 KB target, and `dependencies.jsonl` at most 150 KB. With 120 dependencies the overflow rules keep `digest.md` at or under 32 KB and every production row present. | `TestDigestSizeBudget`, `TestDigestOverflowRules` |
| AC13 | On the saved bundles (`ZAZZLES_AUDIT_SAVED_BUNDLES`, as in 02; run by the lead of the implementing session): NodeGoat yields 29 dependency rows, one runtime row, a refresh set of at least 24 package names, `sum(clears) + left = 189`, `digest.md` at most 32 KB with its size recorded against the 20 KB target; vuln-nextjs yields rows for both `next` declarations with distinct IDs and `sum(clears) + left = 11`. Skipped by default because the bundles are not in the repository; the pull request states whether it ran. | `TestSavedBundleDigests`; measured sizes recorded in the run log |
| AC14 | Composer and PyPI fixtures, whose `copies[]` is `unsupported` with reason `ecosystem`, produce no action table and no records for the project; the verdict and run conditions state `copies not computed (unsupported: ecosystem)` and the project's count is the sum of `libraries[].affected_copies` or `unknown`. The ID function normalizes names by PEP 503 and Composer rules, and two requirement files in one directory that declare the same name give two distinct IDs. | `TestDigestSingleVersionEcosystems` (existing Composer and Python recommendation fixtures), `TestDependencyIDNormalization` (table) |
| AC15 | A pnpm project whose `package.json` has `pnpm.overrides` with plain selectors and versions, or whose workspace file has `overrides` and `minimumReleaseAgeExclude`, passes the configuration gate and is audited in both scopes; an alias, link, file or URL value, or any other `pnpm` key, is still rejected with exit 3; the override commands this specification emits produce an accepted tree. | `TestConfigGateAcceptsPlanOverrides` (table) in `audit/internal/run/config_test.go` |
| AC16 | Companion states, one case each: state 2 (copies without `candidates[]`, and project reason `candidate_companion_limit`) gives one `none` row per declared dependency reaching an affected copy, `basis: step`, and the run condition `Candidate evaluation: off` or `limited: candidate_companion_limit`; state 3 (no companion, `companion_limit`, `unsupported`, no lockfile) gives no action table, `copies not computed (<reason>)`, and a count from `libraries[].affected_copies` or `unknown`, never `totals.copies`, with the verdict clause naming the project; a `partial` project (`route_limit`) has an action table and `Copies: partial (route_limit)`, and its cut copy is counted under its recorded declarations, not `unattributed`; an `unknown`-scope copy is counted in totals and the `unknown` verdict row; an affected copy with no path is in `res:<dir>:unattributed` and counted in `open_after`; totals balance in each case. | `TestDigestWithoutCompanion`, `TestDigestUnattributedCopies`, `TestDigestPartialAndUnknownCopies` |
| AC17 | Order: `standalone_clears` is the same whatever the input order of plan actions; rows sort by class, then `standalone_clears`, band, scope (`prod`, `dev`, `unknown`), name, ID; two rows of one class that share copies show equal `standalone_clears` and different `clears`; `ordering.band` value `medium` is counted as `moderate`. | `TestDigestCanonicalOrder` (table, inputs shuffled) |
| AC18 | ID persistence: for a before and after fixture pair in which one dependency is upgraded, one removed and an unrelated one added, every surviving dependency, runtime, set and residual-group ID is unchanged, a shared-package group keeps its ID although its controller list changed, and no ID contains a version. | `TestRecordIDsPersistAcrossFix` (fixtures `audit/testdata/ids/before`, `after`, shared with 02) |
| AC19 | `code_change.hint` takes each of its three values under its rule with the stated reason codes; `code-change` is set only for `likely`; no `decision` value appears in the Flags column or in any record field. | `TestDigestCodeChangeHint` (table) |
| AC20 | Decision set: on a fixture with one row of each class and one row for each of the flags `code-change`, `step`, `peers`, `opaque` and `usage?`, plus a `runtime-prerequisite` row with and one without `impact`, a `bump` row with a `higher_step_available` copy, a `bump` row whose `residual[]` entry has route `none`, a `bump` row whose only `residual[]` entry has route `override` and `worst_band` `high`, a `residual-group` with route `replace`, one with route `override` and `worst_band` `critical`, and one with route `override` and `worst_band` `moderate`, the verdict line names exactly the rows and left-open groups the rule selects (the last group not among them), and `Decision set: none.` is printed when nothing qualifies. For every row outside the set, the class, target, each command and the four counts in its record all appear in its digest row or `Commands and notes` entry. Also: a dependency row of class `override` with no command is selected; a dependency that only reaches another dependency's `higher_step_available` copy is not, while the dependency the step names is; a dependency row cleared through a step-based set carries no `step` flag; a set row outside the set prints its whole command, every member name included. | `TestDigestDecisionSet` |
| AC21 | Exploit markers: `advisories.kev` and the `exploited` flag are present exactly when a reachable advisory is in the catalogue; `epss_max` is the highest value, to three significant digits; `kev` is omitted when it is 0 or the catalogue was not fetched, and the run conditions then state the `kev` fetch status; `epss_max` is omitted when no score was fetched. | `TestDigestExploitMarkers` (table) |
| AC22 | Alternatives: a `major` row whose recommendation evaluated a `candidate-found`, `eligible` release inside the installed line (judged with the project's `VersionPolicy`) gets a `within-line` alternative with `clears`, `leaves` and `leaves_worst`, where `clears` is the covered copies of `ExplainControllerTrial` and `leaves` the reachable affected copies minus them, never read from `remaining[]` (the fixture puts an unreachable copy in `remaining[]`), and `clears + leaves = affected.copies` for every alternative; a trial with an empty `target` is never chosen; `leaves.by_band` sums to `leaves.copies` on every record; one whose installed line was evaluated but has no qualifying release gets the note `no_within_line_candidate`, and one whose installed line was not evaluated at all gets `no_within_line_evaluated`; when the best in-line release equals the recommendation's `minimum`, one alternative is written, not two; `status` is the release's `coverage` and `reason` is cut at the first `:`; recommendation alternatives of kind `minimum` and `full_coverage` become `minimum` and `full-coverage`, and one with an empty `kind` is not written; no alternative repeats the row's target; without candidate inputs, alternatives carry no `leaves` or `leaves_worst` and the record has the note `alternative_leaves_unknown`; a row outside the decision set has no `alternatives`; at most three are written in the stated order. | `TestDigestAlternatives` (table) |
| AC23 | Target facts, one case each: `target.runtime` from release evidence and, for a `step` target, from the saved candidate inputs; `runtime_status` takes each of `met_by_current`, `needs_recommended`, `exceeds_recommended` and `unknown`; `deprecated`, `published` and `in_declared_range` (absent for an opaque declaration); `requires` and the flag `needs:#n` naming the runtime row when the status is `needs_recommended`; the flag `peers` for unmet peers; `deprecated-target` from `target.deprecated`; `installed_deprecated` copied from the recommendation and `deprecated-installed` set from it alone, both absent when unknown. | `TestDigestTargetFacts` (table) in `audit/internal/digest` |
| AC24 | `enrich` builds and writes both files and records them in `run.json`; `report` on a bundle with `dependencies.jsonl` re-renders `digest.md` from it byte-identically and does not rewrite the records; `report` on a bundle without the file builds the records from the companion and `raw/`, writes both files and records them in `run.json`; with `raw/` missing, or failing its digests, it writes neither file, prints exactly one notice to standard error and returns the same exit code as without the digest. | `TestDigestOnEnrichAndReport` (table) in `audit/cli` |
| AC25 | Pointers: `code_change.crosses` lists each major line strictly above the installed line up to the target's, and each minor line for `0.x`; a `releases` pointer is written only for `github.com` and `gitlab.com`; `git+https://…/x.git` is normalized to `https://…/x`; a value with user information, a query, a fragment, a non-`https` scheme or more than 200 bytes yields no pointer. | `TestDigestPointers` (table) in `audit/internal/digest` |
| AC26 | Advisory references: native advisory IDs on copies are mapped to the primary ID through any member of a findings advisory's `ids` for the same package and version, an unmatched ID is kept as written; `advisories.ids` is ordered worst band first, cut at 20 with `more`. | `TestDigestAdvisoryRefs` (table) in `audit/internal/digest` |
| AC27 | A dependency with no own action whose left copies carry `parent-upgrade` or `manifest-edit` steps naming it at different targets gets the highest target as its action, `basis: step` and the flag `step`; each lower step target becomes an alternative of kind `minimum` when the row is in the decision set. | `TestDigestStepBecomesAction` (table) in `audit/internal/digest` |
| AC28 | Overflow: on a fixture over 32 KB, the rules apply in their stated order and stop once the file fits; `## Not shown` lists each application with its count and query; production rows, rows with a command and production residual lines remain; a fixture that still exceeds the cap is written whole with `run.json` `digest.over_cap: true`. | `TestDigestOverflowRecorded` in `audit/internal/digest` |
| AC29 | When a covered location or remaining entry cannot be placed in any row, neither `digest.md` nor `dependencies.jsonl` is written, `run.json` `limits` contains `digest_unbalanced`, the audit's exit code equals that of the same run without the digest, and the console prints one line saying the digest was not written. | `TestDigestBuildFailureIsRecorded` in `audit/cli` |
| AC30 | `finish` prints, after the existing lines, the verdict line of section 3 "Console" and the path to `digest.md`; with a project in state 3 it prints the affected copies of computed projects and names the project not computed; with no digest written it prints no verdict line. | `TestFinishPrintsVerdict` in `audit/cli` |

## 7. Verification scenarios and the template integration check

1. A planner reads only `digest.md` for a 30-dependency project and lists the work items, their
   order, targets and expected remaining counts without opening JSON.
2. A workspace with the same dependency in two members shows two rows with distinct IDs and
   `--filter` commands.
3. A run without `--remediation-facts` gets `none` rows and a digest that says candidate
   evaluation was off; a Composer project gets no action table and the run condition
   `copies not computed (unsupported: ecosystem)`.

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

The lead of the implementing session runs it with the npm and pnpm installed on that machine
and records their exact versions in the pull request. Its results set the confirmed flag per
tool and major version in the table; a template is confirmed only for a major version that was
actually run, never by extrapolation to another major. CI does not run it; it is the one test
in this specification, besides AC13, that is not run by default, because it needs installed
package managers.

## 8. Backward compatibility and migration

- The class is a recommendation with an evidence level (`basis`). The framework's planner
  confirms it and may reclassify; nothing here promises a final work type.
- Two new files; no existing file changes shape. `run.json` gains `digest` and `dependencies`
  references. Candidate inputs gain an optional `repository` per package.
- `zazzles.audit/v1` and `zazzles.audit.remediation/v1` consumers: unaffected.
- Installed skills ignore the new files. `guides/audit-recommendations.md` remains correct for
  the companion. The framework restructure switches the planner to the digest afterwards.
- Old bundles: `ingest --raw` produces the two files from old companions; `audit report` builds
  them once for a bundle that has no `dependencies.jsonl` and an intact `raw/`, and otherwise
  only re-renders; missing `repository` yields no pointers.

## 9. What the implementer must not change

`recommendationEvaluator`; `plan`, `recommendations`, `assessments` or any companion field;
`totals`; the configuration gate beyond the three accepted keys; anything under `agent/` or
`scan/`; the classes, the canonical order, flags, column names or section order of the contract without updating the initiative plan with owner sign-off.

## 10. Implementation rules, sequence and definition of done

Start with AC1 on the two-controller fixture: records first, Markdown second. Then merging,
step promotion, the guard, classes, commands, pointers, overflow and replay. Use invented
package names in fixtures. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC12 and AC14 to AC30 pass; AC13 run by the lead of the implementing session
      against the saved bundles, or reported as not run.
- [ ] The template integration check was run by hand by the lead of the implementing session,
      isolated as described; the pull request records the npm and pnpm versions run and lists
      each template as confirmed (for those major versions only) or `template_unverified`.
- [ ] The run and candidate-inputs schemas and their `docs/audit/schema/` copies carry the new
      fields in the same pull request.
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
- 2026-12-08, third review (independent read and bundle sampling): S1 applied — Composer and
  Python projects are state 3 with no action table, AC14 rewritten; S2 — three companion states
  replace "Without a companion", AC16 rewritten; S3, S4, S11 — unit is a `copies[]` entry with
  `status: affected`, unknown-status and partial copies, scope `unknown`, band column
  `Affected C/H/M/L/U`, `Used` order with `other`; S5 — `leaves` final and order-independent,
  Order step 3 and the order line rewritten; S6 — record nesting, omittable common fields per
  kind, `package.set_id`, file order; S7, Q4 — list caps with sibling counts, AC9 overflow
  fixture, T4 size figures; S8, S27 — closed lists for notes, alternative `status` and
  `reason`, `command_reason` with the `opaque_declaration` rule, `runtime.current_status`, and
  the reason-code rule; S9 — `installed_deprecated` and the route object with `package`; S10,
  Q2 — decision set gains class `override`, reworded `higher_step_available` clause, `step`
  never inherited, whole set command printed, T2 figures; S24 — `explain.go` with
  `ExplainControllerTrial` and `ExplainRelease`; Q3 — within-line rule edits and
  `no_within_line_evaluated`; S25 — `run`, `ingest`, `enrich` build and `report` renders
  (AC24); S26 — class rule 2 in companion terms; S28 — excluded parent move joins the override
  set with `basis: step`; S29 — AC23 to AC30 and AC20 additions; S30 — run and candidate-inputs
  schemas in scope; S31 — guard iteration order, root-edge test, IDs join directory and
  manifest, the lead runs the template check and confirms only majors run; S33 — `fallback`
  held in the schema for 04.

- 2026-12-08, implementation (lead decisions on points the documents left open):
  - Class rule 2 needs at least one left copy. Read literally, form (b) held vacuously for a
    dependency with no left copy, which made NodeGoat's `body-parser` and `csurf` `replace`
    rows although the sets clear them.
  - A set record's `action.commands` is cut by bytes with `action.commands_more`. Without it a
    120-member set with 13-character names measured 4,690 bytes, and NodeGoat's override set
    is 3,742 bytes.
  - A byte fit follows the list caps. With 25-character scoped names in every capped list a
    dependency record measured 20,921 bytes (eight `residual[]` entries and `other`, 20
    packages each) and a residual group 4,017 bytes.
  - With an unbound runtime, a target whose requirement the first release of every line in the
    runtime schedule satisfies is `met_by_current`; any other requirement keeps `needs:#1`,
    because the current runtime is not known.
  - Guard (a) is keyed by package and location. A step at or below a plan target is dropped;
    against an earlier chosen route only a strictly lower target is dropped, and an equal
    target joins the same move.
  - A covered location with no action at that location goes to the controller action of the
    first plan recommendation that covers it, then to that recommendation's first moving
    action. Only a covered location that still cannot be placed makes the digest unbalanced.
  - An affected copy the plan never mentions is left with `not_evaluated` when it has a path
    and `unattributed` when it has none. A candidates file from an evaluator without
    recommendations is state 2, shown as `Candidate evaluation: limited: legacy_evaluator`.
  - `ancestor-upgrade` and `bundle-owner-upgrade` plan actions are treated as `parent-upgrade`.
  - The identity line's generation time is `generated_at` of `findings.json`, so both files
    replay byte-identically whenever `findings.json` does.
  - A residual entry or group takes the route of its worst copy; the `other` entry has route
    `none`. With several projects the verdict names decision-set rows as `` `dir` n ``.
  - Unbound runtime: a requirement that admits the recommended line is `needs_recommended`,
    one that does not is `exceeds_recommended`, no requirement is `met_by_current`.
  - A package record's `clears` is its share of its set row's claim; `predicted_status` is
    `clears` for plan and refresh-step members and `unknown` for override steps.
  - An npm workspace member gets no command (`template_unverified`). `report` renders from
    stored records and, when it builds both files, rewrites `raw/run.json` in place. A
    findings-only `enrich` writes no digest and removes a stale one. `digest_unbalanced` is
    removed from limits when a bundle is read.
  - Template check (npm 12.2.0, pnpm 12.23.0, node 24.21.0, local registry stub, no foreign
    request): install confirmed on both; refresh and override confirmed on npm; pnpm refresh
    (`pnpm update` rewrote a declared range) and pnpm override (`pnpm pkg set` rejected the
    bracket form) are `template_unverified` and get no command.
  - Outside the scope table, minimally: `audit/cli/digest_output.go`,
    `audit/internal/model/clean.go` (`RepositoryURL`), `audit/internal/schema/schema.go`
    (fifth schema; `ValidateBundle` checks every record line).
  - Measured on the saved bundles: NodeGoat 102 records, `digest.md` 18,465 bytes,
    `dependencies.jsonl` 113,800 bytes, 115 cleared and 74 left of 189; vuln-nextjs 13 records,
    4,774 and 14,033 bytes, 10 and 1 of 11; vulnerable-node (state 2) 3 records, 0 and 5 of 5.
- 2026-12-08, independent review of the pull request (2 rocks, 5 pebbles), all fixed:
  - R1: override commands were flat keys and a package record kept only its highest target, so
    on NodeGoat `overrides[cross-spawn]=6.0.10` undid the refresh to 7.1.1. Targets are now
    kept per location (`package.moves`), override keys are scoped to the installed version
    (confirmed on npm 12.2.0; pnpm stays `template_unverified`), and a command that would
    change a copy an earlier row moves is withheld (`command_conflicts_earlier_row`; one on
    NodeGoat, `minimist`).
  - R2: the byte fit covers every record kind and an over-cap record has its own limit,
    `digest_record_over_cap`. A package record with 20 deep monorepo locations measured
    5,433 bytes before and 3,991 after.
  - R3: the guard's outcome no longer depends on file order; a copy joins the move that
    reaches its step's target.
  - R4: a set move at or above a dependency's own target replaces the own action (NodeGoat
    `grunt` had both).
  - R5: unbound-runtime rule as above. `node >= 0.10.0` still carries `needs:#1`, because the
    schedule lists line 0.8.
  - R6: `residual[].scope`, printed in `## Left open`. The row rule is unchanged: a
    dev-declared row is `prod` when a copy it reaches is also reached from a production
    declaration (NodeGoat: through `forever`).
  - R7: `report` renders stored records with a header built without trial replay, keeps
    `over_cap` and rewrites `digest` in `raw/run.json` with the new sha256.
  - Measured after the fixes: NodeGoat 98 records, 115 cleared and 74 left of 189, `digest.md`
    18,995 bytes, `dependencies.jsonl` 111,335 bytes, largest record 4,069 bytes (the override
    set, five commands cut).

- 2026-12-09, `ingest --raw` replay of a live bundle added `"deprecated": false` to the `target`
  of a dependency whose target comes from a step. Cause: the target's flag for a `step` target is
  read from the candidate inputs. A live run read its in-memory snapshot, where a release whose
  registry document omitted `deprecated` is recorded as omitted, so the flag was absent; the
  saved inputs write an omitted field as known-empty (`false`), so replay wrote it. The two
  paths already agreed for a target taken from `release_evidence[]`, where the evaluator reads an
  omitted `deprecated` as false. The saved file cannot tell an omitted field from an evidenced
  `false`, so replay cannot restore absence; the fix is on the live side: `candidateFacts` reads
  an omitted `deprecated` as false, as the evaluator and the saved inputs do. A step target of a
  release the registry never marked deprecated now writes `"deprecated": false`, as a
  recommendation target already did; the schema (`target.deprecated`, absent when unknown) is
  unchanged, and unknown stays absent. A bundle written before this change replays with that
  `false` added to those targets; one written after it replays byte for byte.
  `TestCandidateFactsMatchSavedInputs` holds the live and saved reads equal;
  `TestDigestRawReplayReproducesLiveRecords` compares `dependencies.jsonl` and `digest.md`
  (without the generated time) of a live run and its replay.

- 2026-12-09, diagnosis (lead request, three observations from a real npm planning run).
  - Runtime baseline. The digest printed `Runtime: node 20.0.0 (eol); targets assume 24.x` and a
    `runtime-prerequisite` row, from `engines.node` `>=20`. `readNodeTarget`
    (`audit/cli/recommendation_node_platform.go`) binds Node from an exact `.nvmrc` or
    `.node-version`, else the `engines.node` floor, else an ancestor's; `nodeBaseline` builds the
    baseline from it. That is the specified rule and is unchanged. The project's three
    Dockerfiles use `node:22-slim`; the platform inventory already records them in
    `platform.images[]` (`reference`, `repository`, `tag`, `file`), and the CI file's
    `actions/setup-node` `node-version: 22` is not captured (workflows are read only for
    `container:` and `services:` images). Fixed additively: the Run conditions runtime line names
    the images of the runtime at or under the project's directory beside the floor
    (`runtimeImages`, `Runtime: node 20.0.0 (eol); images declare node:22-slim; targets assume
    24.x`), at most four references and no schema change. `TestRuntimeConditionNamesTheImagesDeclared`,
    `TestRuntimeConditionNamesOnlyTheProjectsImages`. Proposed, not implemented (new capture):
    read `node-version` of `actions/setup-node` steps into the platform inventory.
  - Wording on a clean result. `no captured advisory lookups` came from `recordCandidateSources`,
    which states each source from the enrichment status of the advisories the project found.
    The detection tool (`npm audit`) did run; OSV, NVD, KEV and EPSS enrich the identifiers of
    advisories it found, so with none they were not consulted, and the text read like skipped
    sources and limited trust. Not a defect in what ran, and "consulted and returned nothing"
    would be false; fixed the wording: an audited project with no library now states each
    source as `none to look up: no advisories found`, counted as an answer by the report's trust
    rule; `no captured advisory lookups` stays for other cases.
    `TestAdvisorySourcesOfACleanProjectSayNothingWasLookedUp`, `TestAdvisorySourcesLimitTrust`.
  - Small. (a) `raw/run.json` `projects[].project.status` is empty by design: it holds a coverage
    decision made before parsing (`excluded`, a tool gap); the computed result is
    `projects[].outcome` (`audited`), and `findings.json` and the digest carry `audited`.
    (b) `Usage scan: not assessed` on the clean run: `scanUsage` scans only projects with an
    affected copy, so a clean project is not scanned. The skipped-directory count is the number
    of skip-list directories found (`.zazzles`, `node_modules`, `.git` and others); one more in the
    planner's copy matches an installed `node_modules` there (not verified against that tree).
    Neither is a defect.

- 2026-12-09, owner decision on usage samples (the second planning run's gap on two declarations
  of one package). One scan per project stays, with project-wide counts. `usage.Dependency`
  now records the members that declare a name (`Members`, from the npm and pnpm lock facts), and
  the scan writes `members` on a dependency result: for each declaring manifest directory, the
  `where` samples of each surface with that member's locations first (for a nested manifest, its
  own directory; for a root declaration that a nested one shares, the locations outside every
  nested declaring directory), each group in path order, only where the order differs from
  `where`. The digest reads the samples of the row's manifest directory (`usageRecord`), so two
  declarations of one package no longer print the same `Used at`. The usage schema gained the
  optional `members` property (copy in `docs/audit/schema` byte-equal); `loadUsage` validates it.
  Tests: `TestUsageSamplesListTheDeclaringMemberFirst`, `TestUsageRootSamplesSkipTheNestedDeclaringDirectory`,
  `TestUsageRootOnlyDeclarationKeepsTheProjectOrder`, `TestDigestUsageSamplesFollowTheDeclaringManifest`,
  `TestUsageFactsNameTheDeclaringMembers`. Moved: the pnpm-workspace query goldens and the
  vuln-nextjs report, run and enriched goldens (the nested `next` row shows its own manifest's
  samples). Bundles saved before this change have no `members` and replay with the old samples.

- 2026-12-09, two small defects from a third planning run.
  - In-range direct move credited as a bump. A declared `^1.10.0` with 1.12.0 installed and
    1.12.1 clearing was class `bump` with `npm install <name>@1.12.1`, which rewrites the range,
    although the recommendation's action had `manifest_edit: false`, the record
    `target.in_declared_range: true` and `audit query release` called the direct upgrade
    `rejected` (`manifest_edit_unnecessary`) and the refresh `clears`. Cause: `placePlan`
    (`audit/internal/digest/place.go`) sent every plan action at a declared location to the
    dependency row's own action (`planOwnAction`), which classes it `bump` or `major` by size and
    writes the install command; it never read `ManifestEdit`. Fix: a `direct-upgrade` of a
    declared dependency with `manifest_edit` false is a package-row refresh, so the row is
    `refresh-in-range`, in the refresh set, with the package manager's update command (pnpm uses
    the same code and its own template). A parent move that needs no edit keeps its class
    (`parent-led`); that is unchanged and noted as an open question for the owner. The digest
    fixture helper now sets `ManifestEdit` on direct and parent moves, as the evaluator does;
    `TestDigestInRangeDirectMoveIsARefresh` failed first (class `bump`). No saved expectation or
    golden moved.
  - Usage scan reading tooling. `.zazzles` was already never entered; the agent tool folders were
    scanned, so an installed skill's script counted as a `scripts` reference. The walk now also
    skips `.agents`, `.claude`, `.codex` and `.cursor` at the repository root, the folders
    `agent/install/harnesses.conf` names (`TestUsageSkipsAgentToolingFolders`, failed first); the
    same names deeper in the tree are scanned, and a link into one makes the scan incomplete, as
    a link into any skipped directory does. Direction: a dependency named only in agent tooling is
    now `not-found`, which makes it a `remove-unused` candidate rather than hiding the removal
    behind a framework file. The candidate is only a recommendation that the framework's usage
    gate and the build must confirm; making it `inconclusive` instead would need a new guard
    (closed schema list), left to the owner.
- 2026-12-22, `override-scoped` withdrawn for npm 12. A second project in the template check
  installs one copy of a package pinned exactly at 1.0.0 and another at 1.0.1 under a dependent
  that asks for `^1.0.0`; `npm pkg set 'overrides[<name>@1.0.0]=2.0.0'` moved both copies to
  2.0.0 (npm 12.2.0, node 24.21.0, local registry stub). The 2026-12-08 run passed only because
  its other copy was pinned exactly. The template and its code are removed; the check keeps the
  case as logged evidence, and `TestNoVersionScopedOverrideTemplate` keeps such a template out of
  the table. An override member gets the flat key under its guards, the conflict with an earlier
  row checked first. Members without a command are now common (any name with a second installed
  copy), so a set's entry names them with their reasons.
