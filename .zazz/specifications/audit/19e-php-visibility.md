# Audit 19E — Baseline evidence, PHP visibility and ordering controls

Size: medium. Depends on 19B. 19E owns the runtime baseline fields of every runtime.

## 0. Capability

- PHP baselines stay visible when the platform is disabled or declarations conflict.
- Every runtime baseline (Node, Python, PHP) lists measured releases in `observed[]`, kept apart
  from declared floors and pins.
- Node and PHP baselines state `current_basis` with the 19D terms, so an engines or
  `require.php` floor never reads as the running release.
- Impact checks the current line as well as the recommended one against locked package
  minimums, so a recommended line below a locked minimum is visible.
- Node and Composer recommendation ordering is proven unchanged.

## 1. Required reading

- Plan decisions 11, 19 and 20; 19B §4.1, §4.3 and §4.6; 19D §4.1 (`current_basis` terms).
- `audit/cli/recommendation_runtime.go:131-176` (`nodeBaseline`, `phpBaseline`), `216-316`
  (`nodeLockImpact`, `composerLockImpact`); `audit/cli/recommendation_node_platform.go:17-30`
  (`readNodePin`); `audit/internal/parse/composer/copy_graph.go:275-299`;
  `audit/cli/platform.go:26-73`.
- [Agent 03 change log](../agent/framework-rebuild/03-audit-intake.md#implementation-and-review-change-log):
  runtime advice conflicted with a locked package minimum on a plan with no actions.

## 2. Invariants

1. Composer eligibility (including `disabled` → `runtime_incompatible`), binding precedence,
   the recommended line, the move and action order are unchanged (plan decision 11). An
   observed release never binds `current` and never changes eligibility.
2. **Named byte changes (evaluator 11).**
   - The PHP `runtime` is present for a disabled platform, with `current_status: unknown`,
     `current_source: platform-disabled` and `current_basis: unbound`.
   - New fields `conflicts[]` and `observed[]` on every runtime baseline, and `current_basis`
     on Node and PHP baselines (Python's comes from 19D).
   - `impact[]` rows gain `line` and `reason`; rows for the current line are added; the
     baseline may gain the limit `recommended_below_locked_minimum`.
   - Node and Composer actions and next steps equal the slice base apart from the 19A fields
     and the §4.4 link fields (`basis`, `prerequisite`, `prerequisite_reason`), which change
     the `recommendations/bundle` golden.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/cli/recommendation_runtime.go` | Modified | Disabled baseline, conflicts, observed, `current_basis`, current-line impact, limit |
| `audit/cli/recommendation_node_platform.go` | Modified | Return the kind of the bound Node value (pin or engines floor) |
| `audit/internal/facts/candidate_types.go`, `audit/internal/model/remediation.go`, remediation schema and mirror | Modified | Fields |
| `audit/testdata/runtime/php-conflict/**` with local Packagist responses | New | Fixture and key |
| `audit/testdata/runtime/node-ordering/**` with local npm registry responses | New | Synthetic Node ordering control (AC 3) |
| `audit/testdata/runtime/node-floor/**` with local npm registry responses | New | Basis and current-line impact fixture (AC 4–5) |
| `docs/audit/{rules,findings-schema}.md` | Modified | Terms |

## 4. Contract

### 4.1 Conflicts and measured releases

- `conflicts[]` holds `{environment, declarations[], lines[]}` from 19B summary rows with
  `conflict`.
- `observed[]` holds `{environment, version, line, status, end, end_precision}` for each 19B
  `runtime_evidence` row of the project and runtime (19B §4.6), for Node, Python and PHP. A
  server and a CLI version in different environments are listed, never treated as a conflict.
  An observed release is never copied into `current`, `current_basis` or `evaluated`.
- Impact keeps the `composer.json` range and the `config.platform` pin.

### 4.2 `current_basis` for Node and PHP

The same closed terms as 19D §4.1: `exact`, `line`, `floor`, `unbound`.

| Runtime | Bound value (binding unchanged) | `current_basis` |
| --- | --- | --- |
| Node | `.nvmrc` or `.node-version` exact pin, in the project or an ancestor (`readNodePin`) | `exact` |
| Node | `engines.node` lower bound, when no pin binds | `floor` |
| Node | Nothing binds | `unbound` |
| PHP | `config.platform.php` or lock `platform-overrides.php` | `exact` |
| PHP | `require.php` lower bound | `floor` |
| PHP | `config.platform.php: false`, or nothing binds | `unbound` |

`line` is reserved for a bound major or minor value. Node and PHP binding never yields one in
Audit 19, because binding is unchanged; the term keeps the field's value set equal across
runtimes.

### 4.3 Current-line impact and the smallest compatible move (plan decision 20)

- Impact is computed for the recommended move target, as now, and also for `current` whenever
  it is set (any basis but `unbound`), with the same lock readers and matching.
  A baseline reads the lock requirements once and matches that inventory against each version.
- Each row carries `line`, the line key it was evaluated on, and `reason`:
  - `requires_newer` when every release the package's range admits is newer than that line;
  - `requires_newer_patch` when the range admits the line, but only from a later patch than
    the bound value: the current floor or pin (`^24.15.0` against an engines floor of
    24.0.0). The move target stands for its line's newest release, so a row on the move line
    never has this reason;
  - `excludes_line` otherwise (an upper bound or exclusion removes the line).
  Composer checks numeric constraint boundaries for later patches and newer lines.
- A row for the current line is listed even when the project needs no move. With
  `current_basis: floor`, a `requires_newer_patch` row on the current line shows that the
  floor is stale within its line for a locked package, and a `requires_newer` row that the
  floor's whole line is too old.
- The baseline gains limit `recommended_below_locked_minimum` when any row on the recommended
  line has `requires_newer`. The recommended line is not raised; the limit tells the consumer
  that the smallest compatible forward move is above it. `requires_newer_patch` never sets
  the limit: the recommended line itself is admitted.
- When no line (at or above an end-of-life or ending current one, when the runtime may move)
  has twelve months of security support left, the baseline keeps the limit
  `no_line_with_twelve_months` from `Recommend`, as the lifecycle row's reasons do, and makes
  no move (lead, 2026-12-13).
- Rows sort by line, then by the existing impact order. `impact_unavailable` keeps its meaning
  for both lines.

### 4.4 Prerequisite links for Node and Composer actions

When the plan has a `runtime-upgrade` action, every Node or Composer package action is also
checked against `current` with the same range matching as §4.3 (candidate `engines.node` or
the release's `require.php` and other Composer platform constraints). The Composer check
uses the pre-move bindings, including PHP-bound extensions and independent platform pins:

- the target release declares no Node engine or Composer platform requirement:
  no `prerequisite` under any `current`, including an unset or `unbound` one, because the
  release works on any runtime;
- admitted on the current line: no `prerequisite`; the action is independent of the move.
  The current line is matched as the bound value, so a floor is matched as its own release
  (18.0.0 for `>=18`); a release that needs a later patch of the floor's line is not shown to
  work and links;
- admitted only on the evaluated line: `basis: runtime` and `prerequisite` naming the
  `runtime-upgrade` action;
- no release evidence for the target, or a requirement that cannot be matched: `basis:
  runtime`, `prerequisite` and reason `release_requirement_unknown`, because Audit cannot
  show the action works on the current line;
- `current` unset or `unbound`: `prerequisite` with reason `current_runtime_unknown`, because
  Audit cannot show the action works without the move.

The check adds fields only. Actions, their order and eligibility are unchanged.

## 5. Acceptance criteria

1. **Conflict and server evidence (A6).** The `runtime/php-conflict` fixture:
   - `require.php` `>=8.1 <8.3`;
   - `config.platform.php` 8.1.27;
   - lock `platform-overrides.php` 8.2.0;
   - `--php-runtime-evidence` records `production` 8.2.10 and `cli` 8.1.2;
   - a fix requiring `^8.2`.

   Expected:
   - The baseline's current is 8.1.27 (`platform`, `current_basis: exact`), `eol`; the
     recommended line is `8.3.x`.
   - Impact lists `composer.json` and the pin, each with `line` and `reason`.
   - `conflicts[]` names the pin and the override.
   - `observed[]` lists both environments with `version`, and neither changes `current`.
   - `runtime-upgrade` comes first.

   Test: `TestPHPRuntimeConflictImpact`.
2. **Disabled (A3).** `config.platform.php: false` gives the visible baseline with
   `current_basis: unbound` and unchanged eligibility. Test: `TestPHPRuntimeDisabledVisible`.
3. **Ordering controls (A6).** For `vuln-nextjs`, `vuln-symfony` and the synthetic
   `audit/testdata/runtime/node-ordering`, the actions and next steps equal the slice base apart
   from the 19A fields and the §4.4 link fields, and impact equals it apart from `line`,
   `reason` and current-line rows.
   `node-ordering` is an npm project with engines `>=18` and `.nvmrc` 18.19.0; affected
   `zz-server` 1.0.0 has its fix 2.0.0 declaring `engines.node >=20`.
   `TestComposerRuntimeBaselineEvaluatesOnRecommendedAndReplays` also passes. Test:
   `TestRuntimeOrderingUnchanged`.
4. **Basis and measured releases.** One table, one row each:

   | Case | Expected |
   | --- | --- |
   | Node `.nvmrc` 18.19.0 | `current_basis: exact` |
   | Node engines `>=18`, no pin (`runtime/node-floor`) | `floor`, `current` 18 as bound today |
   | Node, no engines and no pin | `unbound` |
   | PHP `require.php` `^8.1`, no platform | `floor` |
   | PHP `config.platform.php` 8.1.27 | `exact` |
   | Node floor plus `--runtime-evidence` `production` 22.11.0 | `floor`; `observed[]` 22.11.0 `ending`; `current` unchanged |
   | Python `.python-version` 3.9.18 plus `--runtime-evidence` `production` 3.12.7 | `observed[]` 3.12.7 `supported`; 19D binding unchanged |

   Test: `TestRuntimeCurrentBasis`.
5. **Current-line impact (plan decision 20).** `runtime/node-floor` at 2026-12-12: engines
   `>=18`, no pin; locked `zz-modern` declares `engines.node >=26`; locked `zz-legacy` declares
   `>=14 <20`. Expected: the recommended line is 24 as today; `zz-modern` has `requires_newer`
   rows on lines 18 and 24; `zz-legacy` has `excludes_line` on 24 and no row on 18; the limit
   `recommended_below_locked_minimum` is present; actions and order equal the slice base apart
   from the 19A fields and the §4.4 link fields. A variant whose locked `zz-modern` declares `^18.20.0 || >=20` gives one
   `requires_newer_patch` row on 18 and no limit. On `vuln-nextjs` (engines floor 24.0.0, no
   move) the rows of `jsdom` and the other packages that need `^24.15.0` are
   `requires_newer_patch` on line 24, with no limit. Tests: `TestRuntimeImpactCurrentLine`,
   `TestRuntimeImpactReasons` (the reason rules for Node.js and Composer), and the
   `vuln-nextjs` case of `TestRuntimeOrderingUnchanged`.
   `TestComposerRuntimeImpactUsesConstraintBoundaries` covers a patch beyond the earlier
   search window, a newer unscheduled line and a line exclusion.
6. **Prerequisite links (plan decision 21).** On `runtime/node-floor` with a `runtime-upgrade`
   action, a candidate whose `engines.node` admits 18 has no `prerequisite`; one that needs 20
   or newer links to the runtime action with `basis: runtime`; with `current` unbound every
   package action whose target release declares a requirement links with
   `current_runtime_unknown`, and one whose target release declares none (`zz-easy` 1.0.1
   without `engines`) has no `prerequisite`. One Composer row shows the same cases on
   `require.php`. Order and eligibility equal the slice base. Tests:
   `TestRuntimePrerequisiteLinks`, and `TestLinkPrerequisiteCases` for every §4.4 case,
   including `release_requirement_unknown` and a floor matched as its bound value.
   `TestComposerRuntimeActionChecksBoundExtensions` covers PHP-bound and independent extensions.

TDD entry: `TestPHPRuntimeDisabledVisible`.

## 6. Change log

- 2026-12-13. Sharded review SR-1, SR-4 and SR-6. §4.3 reuses lock requirements across
  tested versions and classifies Composer constraints from their boundaries. §4.4 uses the
  pre-move Composer platform for prerequisites. ACs 5 and 6 name the regression coverage.

- 2026-12-12. Owner direction (plan decision 18) and plan decisions 19 and 20: 19E owns the
  baseline fields of every runtime. Added `observed[]` for Node, Python and PHP (with `version`
  in place of `php`), `current_basis` for Node and PHP, current-line impact with `line` and
  `reason`, the limit `recommended_below_locked_minimum`, the `node-floor` fixture and AC 4–5.
  The gate is the plan's full `go test ./agent/... -count=1`.
- 2026-12-12. Lead: §4.4 and AC 6 give Node and Composer actions a real `prerequisite` from a
  current-line check, replacing the Agent's conservative "stack everything" rule, so
  independent fixes are not stacked behind the runtime move.
- 2026-12-12. Implementation (opus). Choices the contract left open, all field-only:
  - `prerequisite_reason` is a separate field (`current_runtime_unknown`); an unknown current
    runtime also sets `basis: runtime` and `prerequisite: runtime-upgrade` on every package
    action. An action whose target release has no release evidence, or whose requirement
    cannot be matched, links as `basis: runtime` (not shown to work on the current line).
    Actions without a target (override removal) stay unlinked unless the current is unknown.
    The runtime action itself carries no link.
  - The current-line impact matches the bound value itself (18.0.0 for a floor, 8.1.27 for a
    pin); the move target keeps `lineCeiling`. `requires_newer` compares the range's lowest
    admitted release (`npm.MinimumVersion`, the existing Composer floor search exported as
    `composer.MinimumPHP`) with the line's ceiling. The pin row stays a move-target row only.
  - The limit `recommended_below_locked_minimum` also applies with no move when the current
    line is the recommended line and holds a `requires_newer` row (`.nvmrc` 24.11.1 on
    `node-floor`): the contract's rule is per row on the recommended line.
  - A Node binding saved without its source (`declared`, earlier bundles) has no
    `current_basis`; there is no kind to name.
  - `conflicts[].lines` are the conflicting declarations' normalized lines; `observed[]` is
    sorted by environment, then version; both come from the inline `runtime_lifecycle` object
    at companion build and replay, derived on the bundle's saved schedule.
  - Digest and HTML report keep their bytes: both read only move-line impact rows
    (`RuntimeBaseline.MoveImpact`), and the digest leaves out a `platform-disabled` baseline
    as before it existed. The report view shows that baseline; its wording is 19F's.
  - `audit/internal/model/remediation.go` is unchanged: the report view carries no new field.
  - Golden: `audit/testdata/recommendations/bundle` (unbound Node: `current_basis: unbound`,
    empty `conflicts`/`observed`, four package actions linked with
    `current_runtime_unknown`; digests in `findings.json` and `raw/run.json` follow).

- Lead, 2026-12-12. 19CE-P1: impact reason `requires_newer_patch` for a line
  admitted only from a later patch than the bound value. On `vuln-nextjs` the current-line rows
  `^22.22.2 || ^24.15.0 || >=26.0.0` read `excludes_line` on line 24, the project's own and
  recommended line. `requires_newer` and `excludes_line` keep their meaning; the new reason
  never sets `recommended_below_locked_minimum`. §4.3 and AC 5 amended; schema enum and docs
  follow.
- Lead, 2026-12-12. Review open question (requirement-free releases): an action whose target
  release declares no runtime requirement gets no `prerequisite` under any `current`,
  including unknown; it works on any runtime. §4.4 and AC 6 amended, plan decision 21 follows.
  Golden: `audit/testdata/recommendations/bundle` (unbound Node) drops `basis`,
  `prerequisite` and `prerequisite_reason` from its four package actions,
  `zazzles-fixture-parent` 1.0.2, `zazzles-fixture-child` 1.1.0, `zazzles-fixture-second`
  1.1.0 and `zazzles-fixture-direct` 1.1.0, none of which declares `engines`; the digests in
  `findings.json` and `raw/run.json` follow.
- 2026-12-12. Review fixes 19CE-P2 and 19CE-P3 (field-only): §4.4 states that a floor is
  matched as its bound value, as the implementation does (conservative: an action needing a
  later patch of the floor's line links); the impact row's `requires_newer_patch` shows the
  same stale floor. A link for missing release evidence or an unmatched requirement now
  carries `prerequisite_reason: release_requirement_unknown`, so `basis: runtime` alone means
  "admitted only on the evaluated line". Schema enum and docs follow. Test:
  `TestLinkPrerequisiteCases`.
- 2026-12-12. Review fixes 19CE-S1 and 19CE-S2: the lifecycle object is derived once per
  assessment and both `conflicts[]` and `observed[]` are read from that one result (observed
  statuses come from the measured rows' lines, not a second schedule lookup). When it cannot
  be derived on the bundle's schedule, both stay empty and the baseline gains the limit
  `runtime_lifecycle_unavailable`, so missing evidence stays visible. Test:
  `TestLifecycleEvidenceUnavailable`.
- Lead, 2026-12-12. 19CE-P5 (logged deviation accepted): invariant 2, AC 3 and AC 5 name the
  §4.4 link fields beside the 19A fields, so spec and code agree that actions differ from the
  slice base only by those fields; the ordering control already strips them.
- 2026-12-12. Review fix 19CE-P6, files outside §3's table:
  - `audit/internal/facts/recommendation_types.go`: the plan action link fields (§4.4);
  - `audit/internal/digest/project.go` and `audit/cli/recommendation_report.go`: the digest and
    HTML report read only move-line impact (`MoveImpact`) and keep their bytes;
  - `audit/internal/parse/composer/copy_graph.go`: `MinimumPHP` exports the existing
    `require.php` floor search for the impact reasons;
  - `audit/cli/candidate_evidence.go`: the lifecycle object is cached with the baselines
    (19CE-S1);
  - `audit/cli/recommendation_runtime_evidence.go`: the evidence half of
    `recommendation_runtime.go`, split out unchanged (19CE-S5);
  - tests and keys: `audit/cli/runtime_baseline_test.go`,
    `audit/cli/recommendation_runtime_evidence_test.go`, the ordering bases in
    `audit/testdata/runtime/ordering/` and the keys in `audit/testdata/runtime/README.md`;
  - the named golden `audit/testdata/recommendations/bundle`.
- Lead, 2026-12-13. Full review 1, FR1-P7 (PR #148): the companion baseline explains an
  unavailable destination (owner Decision 2). `buildBaseline` adds `Recommend`'s reason
  `no_line_with_twelve_months` to the baseline's limits instead of discarding it, including
  when an end-of-life or ending runtime has no forward line; this supersedes the 19A note
  "returned by `Recommend` with no baseline field". The remediation schema description, its
  published mirror, `findings-schema.md` and `rules.md` name the limit. Test:
  `TestBaselineExplainsUnavailableDestination` (red before the fix). No golden moves.

## Shared agent rules

Shared agent rules for every slice:

- Work on the assigned stacked branch and commit at green checkpoints.
- Keep `git diff <slice base> --stat` inside the slice's scope.
- Pass an explicit model to every subagent and begin its description with that model.
- Halt on any of these:
  - three consecutive failures of one test;
  - a file outside the scope;
  - an unprescribed standard;
  - a byte change the slice does not name.

A slice is done when its ACs are recorded, its golden diffs are logged, the plan's gates
(including `go test ./agent/... -count=1`) are green and the docs are updated.
