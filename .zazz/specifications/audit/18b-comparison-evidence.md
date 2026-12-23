# Audit 18B — Comparison evidence for a reviewer

Slice B of the [reviewer evidence plan](18-reviewer-evidence.md). It follows
[18A](18a-run-evidence.md) on branch `audit-improvements-again`, in the same draft PR into
`stage`. Size: medium.

## 0. Capability

For an exact base and candidate, a reviewer sees in one object or one HTML page:

- each side's commit, lock digests and scope receipts
- what changed in the graph
- the result for each previously affected unit, linking a replacement to all of its original
  advisories
- every inconclusive reason, with the evidence that would resolve it
- disagreement between feeds over identical locks
- any runtime floor a remaining fix would raise
- the clearance claim the evidence supports
- a remediation status for each advisory (CVE or tool ID) and each library, found by
  `--advisory ID` or `--library NAME`

With `--parent`, the immediate step and the full stack from the original baseline stay separate.
`audit compare --format evidence|html` builds the view from the existing comparison, the saved
lock inventories and each side's 18A evidence. The `summary`, `jsonl` and `--row` outputs keep
their bytes.

## 1. Required reading

- [Plan](18-reviewer-evidence.md) and [18A](18a-run-evidence.md) in full.
- [Audit 15](15-bundle-comparison.md): public contract, comparison rules, size and disclosure.
  [Audit 17](17-optional-peers.md) covers graph gaps.
- User page: [compare two saved audits](../../../docs/audit/query.md#compare-two-saved-audits).
- Code to trace:

  | Area | Code |
  | --- | --- |
  | Command | `cli/compare.go` and `compare_capture.go` |
  | Binding and comparison | `compare.Bind` (`bind.go`, including `advisoryNames`) and `Compare` (`compare.go`) |
  | Decisions | `whyFor` and the reason literals in `decide.go`, `advisories.go`, `coverage.go` and `project.go` |
  | Movement and tallies | `movement.go` (counted per package name) and the tallies in `wire.go` |
  | Lock inventory | `facts/inventory.go` |
  | Runtime | `RecommendationRuntimeOption` and `RuntimeBaseline` (`audit/internal/facts/`), and `RunRuntime` |
  | Fixtures | `audit/testdata/compare/README.md` |

- Standards: as in 18A §1.

## 2. Invariants

1. **Compare outputs keep their bytes.** For the same inputs, `audit compare` in `summary`, `jsonl`
   and `--row` forms, and every file in `audit/testdata/compare/golden`, are byte-identical to the
   base. Exit codes are unchanged.
2. **No new decisions.** The view never re-decides an outcome or adds a clearance basis. Every
   count is one of three things, and each count names its `basis`:
   - a comparator tally
   - a count of comparator rows
   - a count over the two saved lock inventories, labelled `basis: placement`
   - a count of distinct comparator units per advisory key or package, labelled
     `basis: row_units`
3. **No sums across comparisons.** No field adds deltas across comparisons. Chain steps, siblings
   and the full stack stay separate objects.
4. **Whole totals stay visible.** An objective or a selected scope never hides whole-scope totals.
5. **Read-only and bounded.** Disclosure, limits and root confinement follow Audit 15. The HTML
   goes to stdout. Compare stays read-only.
6. **Deterministic.** Every status, strength, group and lookup result comes from the fixed rule
   tables of this specification, applied in Go to saved files. There is no model call, network,
   clock or package-manager run, and identical inputs give identical bytes.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/cli/compare.go`, new `audit/cli/compare_evidence.go`, and `audit/cli/compare*_test.go` | Modified, new | Two new formats, `--parent` and a third loaded side, `--advisory` and `--library` |
| `audit/cli/query.go` | Modified | `audit query schema comparison-evidence` |
| `audit/internal/compare/*.go` | Modified: decision-neutral only | Move each reason string literal into named constants in a new `reasons.go`. Add read-only accessors for correspondences, per-row reasons, capture origin and `Pair.Frozen`, per-unit affected keys, and the per-side key of an advisory (the catalog's `keyOf`). The goldens prove there is no behavior change. |
| `audit/internal/facts/inventory.go` | Read, or a read-only accessor | Whole-lock inventories for the placement delta |
| `audit/internal/evidence/comparison*.go` and tests | New | Builder. It reads each side's `findings.json` enrichment aliases. |
| `audit/internal/report/comparison_evidence.go` and its template | New | HTML from the same struct |
| `audit/internal/schema/schema.go`, `audit/schema/zazzles.audit.comparison-evidence.v1.schema.json` and its mirror | Modified, new | Publish and register |
| `audit/testdata/compare/{README.md,npm/evidence-moves,npm/evidence-claims,npm/evidence-chain,npm/evidence-partial-repair,npm/evidence-aliases,contexts/frozen-one-side*,evidence-golden}/**` | Modified, new | Keys, fixtures and goldens |
| `docs/audit/{query,findings-schema,rules}.md`, `.zazz/architecture/sca-design.md` | Modified | User contract |

Out of scope:

- Matching, binding, outcomes and bases.
- More than three bundles, and any longer run history or timeline.
- Joining advisories by enrichment alias. Aliases are for display and lookup only (§4.10).
- Sibling aggregation.
- Any install, test or hosted check.
- The Framework.

## 4. Contract

### 4.1 Command

```text
audit compare --before DIR --after DIR [--parent DIR] [--objective FILE]
              [--format summary|jsonl|evidence|html] [--row ID]
              [--advisory ID] [--library NAME[@ECOSYSTEM]]
```

- **Formats.** `evidence` prints one JSON object (`zazzles.audit.comparison-evidence/v1`). `html`
  prints a standalone page rendered from the same object.
- **`--parent`.** It requires `evidence` or `html`. With another format, or with `--row`, it exits
  2. The parent is validated like the other sides, and exits 3 on failure.
- **`--advisory` and `--library`.** Each requires `evidence` or `html`, and they exclude each
  other and `--row`. Otherwise the command exits 2. They print the tracking lookup of §4.10.
- **Objective.** An objective applies to `full_stack`, or to the single pair, and its `before_id`
  names `--before`.
- **Order.** Everything is computed before anything is printed.

### 4.2 Object

**Header.** The header holds:

- `schema`, `kind` (`pair` or `chain`) and `algorithm` (`audit-comparison-evidence-1`)
- `comparisons[]`. A pair has one entry, with role `pair`. A chain has three: `parent_step`
  (before → parent), `immediate` (parent → after) and `full_stack` (before → after). The existing
  comparator computes each one independently.
- `complete`. It is true when both sides' 18A evidence is complete and no actionable limit
  applies. The 18A informational codes (`single_detector`, `response_not_captured:<source>` and
  `scope_not_audited:<scope>`) leave it true. `side_evidence_unavailable:<side>`, `units_cap`,
  `section_cut:<name>` and every other code make it false.
- `limits[]`, the 18A codes plus `units_cap`, `side_evidence_unavailable:<side>` and
  `section_cut:<name>`

**Each comparison entry has:**

- **`role`**, plus `comparison_id`, `status`, `status_reasons` and `binding`, copied from the
  comparator.
- **`sides`** for before and after. Each side holds:
  - `side_id`, `target_revision`, and `baseline_revision` and `lineage_present` from the capture
  - `generated_at`
  - `locks[]`, as `{project, ecosystem, path, sha256}`
  - `receipts[]`, one per project × pass scope as `{scope, response_sha256}`. These are never
    merged, even when the bytes match.
  - the 18A `exposure.scopes` and `excluded_locks`
  - `sources_by_state`
  - `open_qualifications`, the 18A disagreement IDs whose reason is `range_*`
- **`graph_delta[]`** per project, in two labelled tables:
  - **`advisory_units`** (`basis: lineage`). It covers units of package names with an advisory on
    either side. That is the comparator's own universe, from `advisoryNames`. Copy-precision
    categories are `added`, `replaced`, `removed`, `unchanged` and `moved`. Record-precision
    categories are `added`, `removed`, `changed` and `unchanged`. Both add `ambiguous` for a
    correspondence the comparator could not resolve to one lineage. They come from the
    comparator's correspondences.
  - **`whole_lock`** (`basis: placement`). It covers every locked package on both saved
    inventories, keyed by placement. The categories are `added`, `removed`, `replaced` (same
    placement, other version), `unchanged`, `moved` and `parent_changed`. `moved` is one removed and one added copy of
    the same name and version, and nothing else of that name and version changed. `parent_changed` is the same placement and version with different incoming edges.
    This table describes movement only and is never lineage evidence.

  Each category is a count with up to eight example keys. The comparator's own `movement_counts`
  are copied alongside, labelled per package name.
- **`associations`** gives the transition tallies `cleared`, `remaining`, `new` and
  `inconclusive`, whole and selected. `whole` is always present. `selected` is null with a
  reason (`selected_reason`) when no objective is given.
- **`basis_counts`** counts clears by basis: `+frozen_source`, `+common_predicate`,
  `+before_predicate`, `route_removed` and `record_removed`.
- **`units[]`** gives a per-unit result (§4.4).
- **`inconclusive[]`** groups the inconclusive rows by reason (§4.3).
- **`source_disagreement`** is §4.5.
- **`clearance_claim`** is §4.6.
- **`evidence_needs`** comes from the after side's 18A evidence.
- **`tracking`** gives the per-advisory and per-library remediation status (§4.10).

### 4.3 Inconclusive reasons and the evidence that resolves them

Group inconclusive rows by **mapped reason**. A row with several mapped reasons is counted under
each of them, and the counts are marked `non_additive`. `rows_total` gives the distinct row count.
Each group is `{reason, count, row_ids (≤ 50), evidence_needed, next_step}`.

| Reason | `evidence_needed` | `next_step` |
| --- | --- | --- |
| `binding_unbound`, `binding_bound_with_reasons`, `binding_conflict` | `comparison_context_capture` | Audit both states with one `--comparison-context` declaration |
| `detection_not_comparable` | `comparable_detection` | Re-audit both states with the same scope, passes and detector |
| `feed_omission_same_version`, `predicate_changed`, `predicate_unavailable` | `frozen_feed_replay` | Audit both states against one frozen feed fixture |
| `predicate_unsupported` | `supported_advisory_range` | Inspect the linked 18A disagreement |
| `predicate_contradicts_detector` | `source_reconciliation` | Compare the detector record with the linked range |
| `detector_version_changed` | `same_detector_version` | Re-audit one state with the other's detector version |
| `prerelease_successor` | `stable_successor_or_frozen_feed` | Choose a stable successor, or replay on a frozen feed |
| `ambiguous_lineage`, `ambiguous_replacement` | `copy_lineage_evidence` | Inspect the row's before and after sets |
| `baseline_incomplete`, `after_graph_incomplete` | `complete_lock_graph` | Resolve the listed graph gaps on that side |
| `before_unit_unknown`, `after_unit_unknown` | `unit_status` | Resolve the copy's unknown reason |
| `environment_changed`, `environment_unobserved` | `environment_capture` | Capture runtime and platform on both sides |
| `audit_python_differs` | `audit_on_application_python` | Run pip-audit on the application's Python in both states, and audit them again |
| `pin_dropped_by_marker` | `pin_removed` | Remove the pin that only its marker leaves out, and audit again |
| `first_step_incomplete`, `first_step_detector_changed`, `first_step_scope_changed`, `first_step_packages_changed`, `first_step_advisories_changed` | `runtime_only_step` | Audit right after the runtime change, with the same packages, settings and `--comparison-context` lineage, and pass that folder as `--parent` |
| `discovery_incomplete` | `complete_discovery` | Make every directory of the target readable, and audit each state again |
| `second_step_not_cleared` | `second_step_clear` | Inspect the advisory in the immediate comparison |
| `replaced_or_provided` | `provider_evidence` | Inspect the providing package |
| `alias_conflict`, `identity_ambiguous` | `alias_evidence` | Inspect the linked advisory IDs |

**Annotation reasons.** These reasons are annotations, not causes, and are not mapped:

- `successor_outside_before_predicate`
- `severity_unknown`
- `before_predicate_clears`
- `reach_gained:<dir>` and `reach_lost:<dir>`
- `enrichment_changed`, `alias_added` and `alias_removed`

**Row labels.** Reasons that only label cleared or new rows are not causes either:
`route_removed`, `new_install`, `remediation_regression`, `newly_reported`, and the objective
labels (`selected_*` and `*_to_*`).

An inconclusive row whose reasons are all annotations or row labels falls in the group
`unmapped`, and the completeness test fails on it.

**Completeness test.** Every constant in `compare/reasons.go` is mapped, an annotation, a row
label, or a reason that never reaches an advisory row (coverage, movement, binding status and
basis constants). A new reason without a decision fails the test.

### 4.4 Per-unit results

This section answers the partial-repair field note. There is one entry per baseline-affected unit:

- **Unit fields.** `{project, before_unit, after_units[], match_basis, unit_result, advisories[],
  runtime_floor}`.
- **`advisories[]`.** Each lists `{id, aliases[], outcome, basis, row_id}` for every advisory the
  unit had before, plus every advisory new on its successor.
- **`unit_result`.** One of these values:

  | Value | When |
  | --- | --- |
  | `fully_cleared` | The unit has a successor and every advisory is cleared |
  | `partially_cleared` | At least one advisory cleared and at least one remaining, on the same successor |
  | `removed` | A `route_removed` or `record_removed` clear |
  | `unchanged_affected` | No advisory cleared |
  | `inconclusive` | Any advisory inconclusive and none remaining. This includes cleared plus inconclusive. |

  A unit with a cleared advisory and an advisory new on its successor is `partially_cleared`.

- **`runtime_floor`.** Set when an advisory is still remaining on the successor and the after
  bundle's recommendations hold a `runtime_option` for the unit's controller. It holds:
  - `candidate_engines`, from that option
  - `declared_runtime`, from `RuntimeBaseline.current` and its source
  - `observed_runtime`, from the run record's tool runtime
  - `compatibility: not_inferred`

  Without remediation facts, it is `null` with `engine_constraint_unavailable`.
- **Order and cap.** Units sort by project, then baseline unit ID. The cap is 5,000 units. Beyond
  it, the overflow count goes to `units_omitted` and the limit `units_cap` is set. `--row` stays
  the full route.

### 4.5 Source disagreement over identical locks

For each project whose lock digests are equal, `rows[]` lists the tuples whose affected claim
differs between the sides:

- **Row fields.** `{project, package, version, unit, advisory, before_claim, after_claim,
  row_id}`, with reason `same_lock_claims_differ`.
- **Evidence.** `sources_differ` holds the detector versions, feed identities and snapshots, and
  the receipts.
- **No clear.** The comparator already refuses these clears (`feed_omission_same_version`).

**Recovery.**

- **Frozen fixture on one side.** When either side's saved capture names a frozen feed fixture,
  `recovery` is `replay_on_frozen_snapshot` and names that side and fixture digest.
- **No frozen fixture.** Otherwise `recovery` is `preserve_both_observations`.

Equal totals never yield an agreement statement. The after side's 18A disagreements are linked by
ID.

### 4.6 Clearance claim

`clearance_claim` is `{value, scope, reasons[]}`.

| Value | When |
| --- | --- |
| `complete_for_scope` | Both sides were audited against one frozen feed, and the binding records the same observed fixture digest on each side. Status is `complete` and binding is `bound`. Detection coverage is complete. The baseline has at least one affected unit in scope. There are zero `remaining`, `new` and `inconclusive`. Every clear is `+frozen_source`, or a removal clear on that frozen pair. |
| `partial` | At least one clear, with any condition above unmet. `reasons` names each unmet condition from the closed list: `live_feed_basis`, `before_predicate_clears`, `remaining_transitions`, `new_transitions`, `inconclusive_transitions`, `binding_not_bound`, `detection_incomplete` and `status_partial`. |
| `none` | No clears and a baseline with affected units. `graph_change_only` is added when the graph delta is non-empty. |
| `no_baseline_association` | The baseline has zero affected units in scope. The text reads "no original association available to verify", and the graph delta is still shown. |

The claim covers the compared states and scope only. It does not approve a change, a deferral or
an installation.

### 4.7 Chains

**Chain rules.**

- **Independent computation.** Each chain comparison is computed and reported on its own.
- **Runtime step.** The one exception, decided 2026-12-23: a `full_stack` row that a changed runtime
  leaves undecided takes the clear of the `immediate` step when `parent_step` changed the runtime alone.
  See the change log entry of that date.
- **`no_baseline_association` on the immediate step.** When the parent is already clean, the
  `immediate` step reads `no_baseline_association`. The full stack keeps the original baseline's
  outcome.
- **Siblings.** Two candidates from one parent are separate invocations. The documentation states
  that they must not be added together.

### 4.8 HTML

The first block shows, together:

- The after side's exposure by scope, with its excluded locks.
- Open qualifications, linked to their 18A source rows.
- Unresolved baseline transitions (`remaining` and `inconclusive`), linked to the project and the
  `--row` command.
- The clearance claim with its reasons.

The second block is the advisory tracking table (§4.10). It is ordered by status (`open`,
`partially_remediated`, `new`, `unverified`, then `remediated`), then by worst band, then by key.
Each row shows the IDs and CVE aliases, the library, the before and after unit counts, the status
and its strength. A library table follows it.

The remaining blocks are:

1. Sides, locks and receipts
2. Graph delta, both tables
3. Associations and basis counts
4. Per-unit results
5. Inconclusive groups with the evidence needed
6. Source disagreement
7. Evidence needs
8. For a chain, one section per role

Lists follow 13.09's 30-row rule, with a 1.2 MB cap. Overflow states counts and the retrieval
command.

### 4.9 Size

The JSON cap is 4 MiB, preflighted. Cuts go in this order: example keys and row-ID lists first,
then disagreement rows, then units, then tracking entries, each with counts. Lookup is computed before cuts (§4.10). Tallies, deltas and claims are never cut. A
result that cannot fit exits 3 with `comparison_evidence_limit` and prints nothing.

In a chain, each cut stage walks the comparisons in their deterministic role order
(`parent_step`, `immediate`, `full_stack`). A stage empties an earlier comparison's rows before
it trims a later one's.

### 4.10 Tracking by advisory and library

This answers "is this CVE, or this library's vulnerability, remediated?" for each comparison. It
groups the comparator's advisory rows and changes no decision. Tracking is always whole-scope. An
objective does not filter it (invariant 4). It is built from uncut data before any size cut
(§4.9).

**Identity and sources.**

- **Key and labels.** Each entry is identified by the comparator's advisory key. `ecosystem` and
  `package` come from the catalog entry and the project, never from parsing the key. npm scoped
  names contain `@` and `/`. An `alias_conflict` key carries a `#before` or `#after` suffix and
  stays a separate entry.
- **Aliases.** `aliases[]` come from each side's `findings.json`
  `advisories[].enrichment.aliases`. They are joined to the key through a read-only accessor over the
  catalog's `keyOf(side, package, advisory)`. They are used for display and lookup only, never to
  join entries.
- **Units.** Per-unit affected keys come from a read-only accessor over the comparator's units. A
  row's flattened `Before.Affected` set cannot attribute a key to one unit.

**Advisory entries.** `tracking.advisories[]` has one entry per project and key. Fields:

- `project`, `key`, `ecosystem` and `package`
- `ids[]`: the union of both sides' tool IDs, sorted
- `aliases[]`: sorted
- `band_before` and `band_after`
- `units_before` and `units_after`: distinct units the key affects on each side,
  `basis: row_units`
- `units_unknown_before` and `units_unknown_after`: units of that package whose status or version
  is unknown, which therefore carry no affected key, `basis: row_units`
- `outcomes`: row counts by outcome, which sum to the key's row count
- `basis_counts`: clears by basis suffix
- `status`, `strength` and `reasons[]`
- `row_ids` (up to 50) and `row_ids_omitted`

**Projects present on one side only.** The comparator emits a scope row with no advisory rows for
such a project. Tracking still creates an entry for each key the present side reports, with status
`unverified` and reason `project_absent_before` or `project_absent_after`. Each side's audited
scope (`all` or `prod`) is shown, so a development copy outside a `prod` run reads as not audited,
not as clear.

**Advisory status.** These rules are applied in order, and the first match wins:

| Status | When |
| --- | --- |
| `new` | `units_before` is 0, and at least one row is `new` |
| `partially_remediated` | At least one `cleared` row, and at least one `remaining` or `new` row. The reasons are `remaining_units` and `new_units`. |
| `open` | At least one `remaining` or `new` row, and no `cleared` row |
| `unverified` | At least one `inconclusive` row. Or a one-sided project. Or `units_unknown_before` or `units_unknown_after` above 0, with reason `units_unknown`. The reasons also list the rows' mapped §4.3 reasons. |
| `remediated` | Every row is `cleared`, and no unknown or one-sided units exist |

**Binding.** When the pair's binding is not `bound`, every entry with a cleared row also carries
`binding_not_bound` in `reasons[]`. The HTML status cell shows it. The comparator keeps such clears
when the successor exists, but lineage is unproven.

**Strength.** `strength` is set when at least one row is `cleared`. It is the weakest basis suffix
among the cleared rows, in this order from strongest to weakest:

| Strength | Clears it covers |
| --- | --- |
| `frozen_source` | `+frozen_source`, or a removal clear on a pair with `Pair.Frozen` set |
| `two_sided_predicate` | `+common_predicate` |
| `removal` | `route_removed` or `record_removed` on a pair that is not frozen |
| `live_feed_range` | `+before_predicate` |

The order follows §4.6. A removal on a live feed ranks below a two-sided predicate, because a
complete graph is the only evidence for it. It cannot reach the clearance claim. A `remediated`
advisory with strength `live_feed_range` is reported as remediated, and its strength tells the
reviewer that a frozen-feed replay would make the result stronger. One advisory's status never
changes the scope-wide claim of §4.6.

**Library entries.** `tracking.libraries[]` has one entry per project, ecosystem and package that
has at least one advisory entry. Fields:

- `versions_before[]` and `versions_after[]`, sorted bytewise
- `units_before`, `units_after`, `units_unknown_before` and `units_unknown_after`: distinct units
  of the package, `basis: row_units`
- `advisories[]`: `{key, status, strength}`
- `status` and `strength`

The library status follows these rules in order:

1. `new` when every advisory entry is `new`.
2. `partially_remediated` when any advisory is `open`, `partially_remediated` or `new`, and at
   least one advisory has a cleared row.
3. `open` when any advisory is `open`, `partially_remediated` or `new`, with no cleared row.
4. `unverified` when any advisory is `unverified`, or any unknown units exist.
5. `remediated` otherwise.

The library `strength` is the weakest strength among its advisories that have one. It is `null`
when none has one. Unit counts are never added across packages or advisories.

**HTML order.** The HTML table lists actionable entries first: `open`, then
`partially_remediated`, `new`, `unverified` and `remediated`. This differs from the rule order on
purpose.

**Lookup.**

- **Matching an advisory.** `--advisory ID` matches an entry when the ID equals one of its `ids[]`
  or `aliases[]`, compared case-insensitively. Python tools already report CVE IDs in `ids[]`.
  npm and pnpm report GHSA and `npm-advisory:` IDs, so a CVE matches them only through
  `aliases[]`.
- **Matching a library.** `--library NAME[@ECOSYSTEM]` splits at the last `@` when the rest is a
  known ecosystem, so scoped npm names work. The name must match exactly, except that PyPI names
  are compared in their normalized form. `pnpm` and `npm` are distinct ecosystems.
- **Output.** The lookup is computed from the uncut tracking and units, with its own 4 MiB cap.
  It prints `{schema, kind: "tracking", algorithm, query, alias_coverage, comparisons[]}`. Each
  comparison carries its `role`, `comparison_id`, `status`, `binding`, `clearance_claim`, the
  matching advisory and library entries, and the units of §4.4 that belong to them. A `new`
  advisory has no baseline units, so it lists its rows instead. With `html`, the same object
  renders as a page.
- **Matching by alias.** An entry matched only through `aliases[]` carries `matched_by: "alias"`.
  One CVE can match several keys. Every match is listed, and none is merged.
- **Alias coverage.** `alias_coverage` is `incomplete` when the query matches the CVE pattern of
  `audit/internal/enrich` and a side lacks enriched details (`!model.EnrichedDetails`). Otherwise
  it is `complete`.
- **No match.** The command exits 2 with `unknown_advisory` or `unknown_library` and prints
  nothing. When no entry matches and alias coverage is incomplete, the reason is
  `aliases_not_enriched` instead.
- **Chain.** With `--parent`, each role is reported separately. The command exits 2 only when no
  role matches.
- **Format.** The lookup flags need an explicit `--format evidence` or `--format html`.

## 5. Decisions

- **A new format, not header fields.** `comparison/v1` is strict, and Framework 11 reads it
  through `--format jsonl` only.
- **Two graph tables with named bases.** The comparator matches only names that have advisories,
  so a control copy is never one of its units. The placement table covers the whole lock without
  claiming lineage. The rejected alternative widened the comparator's universe, which would risk
  decision changes.
- **Reason constants.** A decision-neutral refactor makes the mapping enforceable. The golden lock
  proves it is neutral.
- **A complete claim needs one frozen feed.** This follows the proposal strictly. Audit 15's
  live-feed clears stay clears, but limit the claim.
- **Tracking groups comparator rows.** The per-advisory and per-library status is a grouping of
  rows the comparator already decided, keyed by the comparator's own advisory key. Joining by CVE
  alias was rejected: Audit 15 treats an alias as display data unless both sides report the ID, so
  an alias join could merge distinct advisories. Lookup by alias is allowed, and it is marked.
- **No run history in Audit 18.** The owner limited tracking to the per-advisory and per-library
  summary and the lookup (2026-12-12). A timeline over many runs would need its own specification.
- **Three comparator runs for a chain.** Deriving the full stack from the two steps is the
  summation the proposal forbids. The runtime step (2026-12-23) adds no counts: it decides single
  rows, and every tally still comes from the full stack's own rows.

## 6. Acceptance criteria

1. **Graph delta.** The `evidence-moves` pair contains, by its key:
   - an unaffected control copy unchanged in `whole_lock`
   - a moved copy
   - a parent change
   - a replaced version
   - a genuinely new affected finding

   `advisory_units` counts match the keys for `fix-one` and `workspace-oracle`, and Composer
   `record` gives record categories. Test: `TestComparisonEvidenceGraphDelta`.
2. **Inconclusive mapping.** Each §4.3 reason has a case, with its `evidence_needed` and
   `next_step`. A row with two reasons counts in both groups, and `rows_total` counts it once. The
   completeness test fails on a constant that is neither mapped nor an annotation, which a test
   build with an injected constant checks. The goldens are unchanged after the constants refactor.
   Test: `TestComparisonEvidenceInconclusiveNeeds`.
3. **Clearance claims.** `evidence-claims`, with keys:

   | Case | Claim |
   | --- | --- |
   | (a) Zero → zero with one version movement | `no_baseline_association`, movement listed |
   | (b) Two affected → zero affected, one cleared and one inconclusive | `partial` with `inconclusive_transitions` |
   | (c) Two affected → zero affected, zero cleared and two inconclusive | `none` with `graph_change_only` |
   | (d) A live-feed full fix on `+before_predicate` | `partial` with `live_feed_basis` and `before_predicate_clears` |
   | (e) The same fix with both sides on one frozen feed | `complete_for_scope` |
   | (f) A `+common_predicate` clear on a live feed. The advisory is still reported on another unit after, so a `remaining` row exists. | `partial` with `live_feed_basis` and `remaining_transitions` |

   Test: `TestComparisonEvidenceClearanceClaims`.
4. **Source disagreement.** `feed-drop` (identical lock, different feed) gives rows with
   `same_lock_claims_differ` and `preserve_both_observations`. The
   `contexts/frozen-one-side` pair gives `replay_on_frozen_snapshot`, naming that side. No clear is
   credited, and equal totals give no agreement statement. Test:
   `TestComparisonEvidenceSourceDisagreement`.
5. **Chain.** `evidence-chain` (base → parent → candidate). The key has a copy cleared in the
   parent step and reintroduced in the immediate step, so
   `parent_step.cleared + immediate.cleared ≠ full_stack.cleared`. Checks:
   - Each comparison object is byte-equal to the `evidence` output of a standalone pair invocation
     on the same two bundles.
   - An immediate step from a clean parent reads `no_baseline_association`.
   - With an objective, whole totals are present.

   Test: `TestComparisonEvidenceChain`.
6. **Compatibility.** Through the built binary:
   - Every compare golden and the summary, JSONL and row outputs are byte-identical.
   - `--parent` with `summary`, `jsonl` or `--row` exits 2.
   - An invalid parent exits 3 with empty stdout.
   - The Framework consumer tests pass.

   Test: `TestComparisonEvidenceCompatibility`.
7. **Parity, determinism, disclosure and size.** JSON and HTML values agree. A relocated
   comparison gives the same bytes. Hostile text and path sentinels are escaped or absent. On the
   large `TestComparePlannerPacket` fixture, the test asserts the cap and logs size and time. Test:
   `TestComparisonEvidenceParityAndDisclosure`.
8. **Reproduction.** An independent reviewer reproduces one `complete_for_scope`, one `partial`,
   one `no_baseline_association` and one `partially_cleared` unit from the saved fixture bundles
   and public docs alone. The run log records each.
9. **Partial repair.** `evidence-partial-repair` has one production dependency with three
   overlapping advisories whose upper bounds cross two majors. The replacement moves within its
   major, and all and production pass digests are identical. Checks:
   - The unit is `partially_cleared`, with one cleared and two remaining advisories, all three
     original IDs linked to the replacement, and the result distinct from `removed`.
   - Both scope receipts are listed.
   - A variant with a remediation-facts `runtime_option` shows `candidate_engines` beside the
     declared and observed runtimes, with `compatibility: not_inferred`. Without it, the result is
     `engine_constraint_unavailable`.

   Test: `TestComparisonEvidencePartialRepair`.

10. **Advisory and library tracking.**

    | Fixture | Expected |
    | --- | --- |
    | `evidence-partial-repair` | The cleared advisory is `remediated`. The other two are `open`. The library is `partially_remediated`. |
    | `fix-one`, key A | Cleared on `a`, remaining on `b`, so `partially_remediated` with `two_sided_predicate` |
    | `fix-one`, key B | `new` |
    | `evidence-claims` (d) | `remediated` with `live_feed_range` |
    | `evidence-claims` (e) | `remediated` with `frozen_source` |
    | `evidence-claims` (g), a new route-removal key on a live, bound pair | `remediated` with `removal` |
    | `evidence-claims` (h), the same removal on a frozen pair | `remediated` with `frozen_source` |
    | `feed-drop` | `unverified` with `feed_omission_same_version` |
    | `evidence-moves`, new finding | `new` |
    | `evidence-claims` (i), a key with one cleared unit and one unknown-version unit | `unverified` with `units_unknown` |
    | `evidence-claims` (j), a project present only before | `unverified` with `project_absent_after` |
    | `evidence-claims` (k), an unbound pair with a clear | Has `binding_not_bound` |
    | The in-memory `identity_ambiguous` case of `drift_test.go` | Both keys `unverified` with `identity_ambiguous` |

    For every entry, the `outcomes` sum to the key's row count, and the `units_*` values equal the
    distinct units the key affects. Test: `TestComparisonEvidenceTracking`.

11. **Lookup.** Through the built binary, on the npm fixture `npm/evidence-aliases`:
    - `--advisory` with a GHSA ID matches by ID.
    - The same advisory's CVE alias matches with `matched_by: "alias"`.
    - A CVE that is an alias of two keys returns both.
    - `--library NAME` and `NAME@ECOSYSTEM` match.
    - An unknown ID exits 2 with `unknown_advisory` and empty stdout.
    - A CVE query with no match where a side is unenriched exits 2 with `aliases_not_enriched`.
      A match through the enriched side only reports `alias_coverage: incomplete`.
    - A scoped name `--library @scope/pkg@npm` matches.
    - An advisory whose entries were cut from the evidence output is still found by lookup.
    - `--advisory` with `summary` or `--row` exits 2.
    - With `--parent`, every role is reported separately.
    - The `html` lookup shows the same values as the JSON.

    Test: `TestComparisonEvidenceLookup`.

## 7. Test strategy

- **Reuse.** Reuse the Audit 15 harness, contexts and frozen-feed corpus. Write each new key in
  `audit/testdata/compare/README.md` before generating output.
- **Tables.** AC 2, 3 and 10 are tables. AC 10 reuses `fix-one`, `feed-drop`, `evidence-moves`
  and `evidence-partial-repair`. It adds cases (g) to (k) to `evidence-claims` and uses the
  in-memory identity case. AC 11 adds one small fixture, `npm/evidence-aliases`: saved enrichment where one CVE is an
  alias on two packages' advisories, plus an unenriched variant. The chain is one integrated test,
  because independence across three runs is the property under test. Parity replaces per-format snapshots.
- **Golden lock.** The existing compare goldens are the byte lock. Never regenerate them, except
  in the one regeneration Audit 19 names (amendment below).
- **Audit 19 amendment.** Audit 19 records its runtime captures inline in `raw/run.json`
  (`runtime_schedules`, `runtime_lifecycle`), so new bundles with a recognized project get new
  side IDs. 19B regenerates the compare goldens once. Comparison results are unchanged apart
  from side and comparison IDs and digests of `findings.json`, which gains `runtimes`.
  `TestCompareGoldensModuloSideIDs` holds them equal to the committed normalized pre-19 copies in
  `audit/testdata/compare/golden/pre19/` and proves each side's `findings.json` differs only by
  `runtimes`.
  The side IDs of saved and pre-19 bundles keep their bytes, and `evidence.json` stays unbound.
  This reverses 18A §5 for runtime captures only.

## 8. TDD entry and sequence

First failing test: `TestComparisonEvidenceClearanceClaims/zero to zero is no baseline
association`.

1. **Contract and keys.** Write the schema, the fixtures and keys, and the red tests for AC 1–4
   and 9–11.
2. **Refactor and builder.** Do the reason-constants refactor, with the goldens green. Then add
   the accessors and the builder, in AC order.
3. **Chain.** Add `--parent` and the chain, then the HTML and parity.
4. **Checks and docs.** Compatibility, size and reproduction, then the docs.

```go
package evidence

type ComparisonEvidence struct {
	Schema, Kind, Algorithm string
	Comparisons []ComparisonView // role: pair | parent_step | immediate | full_stack
	Complete    bool
	Limits      []string
}

type ComparisonView struct {
	Role, ComparisonID, Status string
	StatusReasons      []string
	Binding            compare.Binding
	Sides              [2]SideView
	GraphDelta         []ProjectDelta // AdvisoryUnits (lineage), WholeLock (placement)
	Associations       Associations
	BasisCounts        map[string]int
	Units              []UnitResult
	Inconclusive       []InconclusiveGroup
	SourceDisagreement SourceDisagreement
	Claim              Claim
	Needs              []Need
	Tracking           Tracking // Advisories []AdvisoryTrack, Libraries []LibraryTrack
}

// Lookup selects tracking entries by ID, alias or library; it never joins by alias.
func Lookup(e ComparisonEvidence, advisory, library string) (TrackingResult, error)

func BuildComparison(role string, pair compare.Pair, d compare.Delta, before, after Evidence) (ComparisonView, error)
```

## 9. Agent implementation rules

These follow 18A §9 with the following additions:

- **Halt conditions.**
  - Any change in `audit/testdata/compare/golden`.
  - A comparator decision change.
  - A reason that has no defensible mapping or annotation status.
- **Draft PR.** After 18B passes and the reviews are recorded, open the single draft PR
  `[AUDIT] Reviewer evidence for runs and comparisons` into `stage`. Its body lists every AC of
  both slices with its test.

## 10. Definition of done

- [ ] AC 1–11 pass and are recorded below
- [ ] Compare goldens byte-identical; Framework consumer tests pass
- [ ] Docs, schema mirror, architecture and series index updated
- [ ] Sequential independent reviews recorded; draft PR open, not merged

## 11. Open questions

None. The plan records the owner's decisions of 2026-12-12.

## 12. Implementation prompt

This uses [18A §12](18a-run-evidence.md#12-implementation-prompt), one prompt for both slices.

## 13. Implementation and review change log

2026-12-12 — Initial contract.

2026-12-12 — First spec review (opus, read-only). Changes:

- `graph_delta` split into a lineage table over the comparator's universe and a placement table
  over the whole lock, and invariant 2 amended to match.
- Added `detection_not_comparable`, the annotation list, non-additive multi-reason grouping and
  enforceable reason constants.
- `complete_for_scope` now requires one frozen feed.
- AC 3 and AC 5 made exact. AC 4 uses a frozen-one-side fixture.
- `--parent` with `--row` exits 2.
- Added the partial-repair field note: per-unit results, scope receipts, the runtime floor and
  AC 9.
- Added the missing scope files.

2026-12-12 — Owner request: track each CVE or library vulnerability to see whether it was
remediated. Added §4.10 (per-advisory and per-library status with strength, and `--advisory` and
`--library` lookup), AC 10 and AC 11. The owner chose to leave a multi-run history out of Audit 18.

2026-12-12 — Focused review of the tracking addition (opus, read-only). Changes:

- Corrected the AC 10 fixture keys. `fix-one` has no route removal, and a `+common_predicate`
  clear always leaves a `remaining` row, which also fixes AC 3 (f). Added cases (g) to (k) and the
  in-memory identity case.
- One-sided projects and unknown units now make an entry `unverified`, so a missing project can no
  longer read `remediated`.
- An unbound pair adds `binding_not_bound`.
- Named the alias source and the accessors, and defined `alias_coverage` and the CVE pattern.
- Counts use `basis: row_units`, and invariant 2 is amended.
- Keys are not parsed. Scoped library names are handled.
- Lookup runs before size cuts.
- The earlier tracking entry also touched §0, §3, §4.1, §4.2, §4.8, §4.9, invariant 6, §5, §7
  and §8.

2026-12-12 — Implementation of B-1 (opus). Spec gaps resolved:

- §4.3 gains the row-label class and the never-on-a-row class for the completeness test.
- §4.4 states the cleared-plus-inconclusive and cleared-plus-new results.
- §4.2 gains the `ambiguous` category in the `advisory_units` table. `movement_counts` is per comparison,
  because the comparator tallies it only globally.
- The output adds `key` and `successor_only` to unit advisories, `runtime_floor_reason`,
  `feed_fixture` on sides, `inconclusive_rows_total`, a claim `statement`, and the limit
  `side_evidence_unavailable:<side>`.

2026-12-12 — Implementation of B-2 (opus). Spec gaps resolved:

- Tracking entries add `rows_total`, `outcomes_basis`, `units_basis`, and both sides' audited
  scope on every entry. `tracking` adds `advisories_cut`, `libraries_cut` and
  `aliases_enriched`, which the lookup reads for `alias_coverage`.
- A library's `units_before` and `units_after` count its units affected by any advisory. Its
  unknown units are counted apart.
- A key that no comparator row decided is `unverified` with `no_comparator_row`, so it never
  reads `remediated`.
- `matched_by` is `id`, `alias` or `library`. The lookup's `rows` list the row IDs of matched
  `new` advisories.
- The schema discriminates the pair, chain and tracking documents by `kind` in one file.
- Case (i) uses a development copy in a `prod` audit, whose status is unknown.

2026-12-12 — Implementation of B-3 (opus). Spec gaps resolved:

- A chain lists its roles in the order `parent_step`, `immediate`, `full_stack`. Each step loads
  its two folders afresh, and each comparison object equals the standalone pair's except for
  `role`. A chain lookup lists every role, including a role with no match.
- The HTML renders the uncut document. Lists show 30 rows with the remainder collapsed. When that
  page passes 1.2 MB, the remainders are dropped and each list states its count and a
  placeholder retrieval command without local paths. A page that still passes the cap exits 3
  with `comparison_evidence_limit`.
- The first block also shows the whole and selected transitions. Open qualifications name the
  after side's IDs and the `audit query evidence --section disagreements` command, because the
  page does not hold the 18A rows. Unresolved transitions come from `units[]`.
- `audit query schema comparison-evidence` was missing. The lead added it to `audit/cli/query.go`
  (a one-line name map entry) and widened §3 to cover that file.

2026-12-12 — Review pass 1 fixes:

- §4.2: `complete` is defined. It holds when both sides' run evidence is complete and only 18A
  informational limits apply. Before this change, it required an empty `limits[]`, which every
  run gives at least `single_detector`.
- §4.2: `associations.selected` is null with `selected_reason` when no objective is given. This
  is a wording fix to match the output.
- §4.4: `unit_result` follows the table. A remaining advisory beside an inconclusive one, with
  nothing cleared, is `unchanged_affected`. `inconclusive` requires that none remain. The code
  and `TestComparisonEvidenceUnitResults` were corrected.
- §4.9: chain cuts go in role order, as the code already did. This is documentation only.

## 14. Acceptance record

| AC | Tests | Result |
| --- | --- | --- |
| 1 Graph delta | `TestComparisonEvidenceGraphDelta` (`audit/cli`) | Pass |
| 2 Inconclusive mapping | `TestComparisonEvidenceInconclusiveNeeds` (`audit/internal/evidence`, with the injected constant), `TestComparisonEvidenceInconclusiveFixtures` (`audit/cli`); goldens: `TestCompareReviewerGoldens` | Pass |
| 3 Clearance claims | `TestComparisonEvidenceClearanceClaims` | Pass |
| 4 Source disagreement | `TestComparisonEvidenceSourceDisagreement` | Pass |
| 5 Chain | `TestComparisonEvidenceChain` (byte equality with each standalone pair, the clean-parent step, the objective on `full_stack`, the chain lookup, usage and an invalid parent) | Pass |
| 6 Compatibility | `TestComparisonEvidenceCompatibility` (built binary: both compare goldens, every `--row` line and the summary; `--parent` with `summary`, `jsonl` or `--row` exits 2; an invalid parent exits 3 with empty stdout), `TestCompareReviewerGoldens`, `TestCompareBuiltCommand`; Framework consumer tests (`agent/internal/comparison`, `agent/internal/intake`) | Pass |
| 7 Parity, determinism, disclosure and size | `TestComparisonEvidenceParityAndDisclosure` (JSON and HTML values for six pairs, a chain and a lookup; relocation; host paths; hostile text; the large planner packet: 800 units and 800 tracking entries, evidence 2,320,521 bytes built in about 40 ms, page 143,875 bytes, or 2,349,971 with collapsed remainders, rendered in about 38 ms), `TestComparisonEvidenceSizeCuts`, `TestComparisonEvidencePartialRepair` (relocated JSON) | Pass |
| 8 Reproduction | Independent reviewer, from saved fixture bundles and public docs | Pending the review phase |
| 9 Partial repair | `TestComparisonEvidencePartialRepair` (`audit/cli`), `TestComparisonEvidencePartialRepairRuntimeFloor`, `TestComparisonEvidenceUnitResults` (`audit/internal/evidence`) | Pass |
| 10 Tracking | `TestComparisonEvidenceTracking` (`audit/cli`), `TestComparisonEvidenceTrackingIdentity`, `TestComparisonEvidenceTrackingRules` (`audit/internal/evidence`) | Pass |
| 11 Lookup | `TestComparisonEvidenceLookup` (with the HTML lookup and `--parent`), `TestComparisonEvidenceLibraryQuery`, `TestComparisonEvidenceLookupErrors`; chain lookup in `TestComparisonEvidenceChain` | Pass |

2026-12-12 — Audit 19 amendment (19B, plan decision 9). §7 relaxes the golden lock for one
regeneration of the compare goldens in 19B, proved by `TestCompareGoldensModuloSideIDs` against
the normalized pre-19 copies. Runtime captures are inline in `raw/run.json`, so side IDs of new
bundles move; saved bundles keep theirs. Results are unchanged apart from side and comparison
IDs and digests of `findings.json`, which gains `runtimes`.

2026-12-23 — Runtime step of a chain, decided by the owner. The remediation flow upgrades a runtime
first and the packages after it, so a comparison of a Python or Composer project from the baseline
reported `environment_changed` for every advisory.

- A `full_stack` record row with that reason is cleared when the first step has the same locked packages,
  scopes, advisories (by primary ID) and detector version on complete captures with an observed runtime version, the second step cleared
  the same record, successor and advisory by version, and the baseline's own range clears the
  successor. The basis is `<match>+runtime_steps<suffix>`, with the weaker suffix of the two decisions, so
  strengths, `basis_counts` and the claim read it as before.
- A step whose binding is not `bound` lends no clear, also when the full stack is not bound either. An advisory that is only
  missing in the first step never counts.
- The first step is compared for the whole project, not only for the row's package. A `composer.lock` names
  every package, so gaps of its graph (platform or virtual requirements) do not make it incomplete. A gap of
  a Python graph can hide a package, so there it does. A Composer package locked on a branch
  (`2.x-dev`, `dev-main`) keeps its version when the branch moves, so its commit must be the same too.
- **Incomplete discovery, decided by the owner:** a proven fix counts although Audit missed another part of
  the repository. When a state's limits name every missed part (a member lockfile, a workspace), the row may clear, because its own
  project was audited in each state, and the status names `discovery_incomplete`, also for the middle state.
  When a directory could not be read, no limit says which project it holds, so the row stays undecided with `discovery_incomplete`.
  A `findings.json` without a recorded digest that disagrees with `raw/run.json` about these gaps is refused.
- Otherwise the row keeps `environment_changed` with one `first_step_*`, `second_step_not_cleared` or `discovery_incomplete` reason.
  Each has its row in the table of §4.3, so the document and the page show it. When both steps hold and only the
  baseline's range fails, the row has that `predicate_*` reason alone.
- No schema change: bases and reasons are free strings. A pair, `--row`, and copy-precision projects (npm, pnpm, Yarn), which
  never use this reason, are unchanged.
- Python markers with an `unknown` version and a disabled PHP platform are not an observed runtime version.
- Tests: `TestCompareChainRuntimeStep*` (`audit/internal/compare`) and `TestComparisonChainRuntimeStep*` (`audit/cli`).
