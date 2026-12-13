# Audit 15 comparison fixtures

Synthetic, offline fixtures for `audit compare`. Package names, advisory IDs and URLs are
invented; no file holds a real project, registry address, credential or host path. The fake
package managers under `../fake-tools` replay each fixture's saved `all.json` and `prod.json`.
The answer keys below were written by hand from these files before any comparison output was
generated; the tests in `audit/cli/compare_test.go` and `audit/internal/compare` assert them.

| Path | What it is |
| --- | --- |
| `npm/base` | Root depends on `a`, `b` and `c`; `a` and `b` each nest `vuln@1.0.0`, affected by advisory A (`<1.1.0`); `c` depends on `clean@1.0.0` |
| `npm/feed-drop` | The same lock and manifest; the feed no longer reports advisory A |
| `npm/fix-one` | `a`'s nested `vuln` becomes 1.1.0; `c@1.1.0` moves `clean` to 2.0.0, affected by advisory B (`>=2.0.0`) |
| `pnpm/workspace-oracle/{before,after}` | Audit 14's workspace-services extended: dual-document lock, zero-hit importer `apps/c`, workspace link closure, a peer whose host moves, shared and exclusive copies |
| `composer/record/{before,after}` | `acme/lib` 1.1.0 → 1.2.0 past advisory `>=1.0.0,<1.2.0`; the dev advisory on `acme/devtool` stays |
| `npm/evidence-moves/{before,after}` | Audit 18B graph delta: an unaffected control `ctl`, a copy `mv` moved from under `a` to the root, `pc` whose parent changes from `a` to `b`, `a`, `b` and `rep` replaced (`rep` 1.0.0 → 1.1.0 past advisory R, `<1.1.0`), and a new `newbad@1.0.0` affected by advisory N (`<2.0.0`) |
| `npm/evidence-claims/{zero,mixed,unresolved,fix,common}/{before,after}` | Audit 18B clearance-claim cases (a) to (f), below |
| `npm/evidence-claims/{removal,unknown,absent}/{before,after}` | Audit 18B tracking cases (g) to (j), below; (k) reuses `fix` |
| `npm/evidence-aliases/{before,after}` | Audit 18B lookup: `lib-a` 1.0.0 → 1.1.0 past advisory `GHSA-c2c2-c2c2-c2c2` (`<1.1.0`); `lib-b` and `@scope/pkg` stay 1.0.0 under `GHSA-f3f3-f3f3-f3f3` and `GHSA-h4h4-h4h4-h4h4` (`<2.0.0`) |
| `npm/evidence-aliases/osv/*.json` | Synthetic OSV records the tests serve offline: `CVE-2026-10001` is an alias of both `GHSA-c2c2-c2c2-c2c2` and `GHSA-f3f3-f3f3-f3f3`; `CVE-2026-10002` of the first only; `CVE-2026-10003` of `GHSA-h4h4-h4h4-h4h4` |
| `npm/evidence-chain/{before,parent,after}` | Audit 18B chain: `p` and `r` 1.0.0 under advisories P (`<1.1.0`) and R (`<1.1.0`); the parent upgrades both to 1.1.0 and is clean; the candidate keeps `r@1.1.0` and goes back to `p@1.0.0`, which the feed reports under P again |
| `npm/evidence-partial-repair/{before,after}` | One production dependency `lib` 2.1.0 → 2.4.0 under advisories X1 (`<2.3.0`), X2 (`<3.0.0`) and X3 (`>=2.0.0 <4.0.0`); the `all` and `prod` responses are byte-identical |
| `contexts/*.json` | `--comparison-context` declarations, evidence origin `saved_outputs` |
| `contexts/frozen-one-side.{json,bin}` | A declaration naming the frozen feed fixture `frozen-one-side.bin`, with receipts for `npm/base`'s responses; used on one side only |
| `golden/*.jsonl` | Full `--format jsonl` streams of three reviewer cases (regenerate with `go test ./audit/cli -run TestCompareReviewerGoldens -update`) |
| `vectors.json` | Identity vectors computed by an independent implementation |

## Answer keys

Copy tallies are `{before affected, after affected, cleared, remaining, survivors, new}`;
transitions count each advisory on each unit.

| Pair | Key |
| --- | --- |
| `npm/base` → `npm/feed-drop` | Zero clears. Copies `{2, 0, 0, 0, 0, 0}` with 2 inconclusive (`feed_omission_same_version`); transitions 2 inconclusive; no movement |
| `npm/base` → `npm/fix-one` | `{2, 2, 1, 1, 1, 1}`: `a`'s copy cleared at copy precision, `b`'s remains, `clean@2.0.0` is new with `remediation_regression` |
| Same pair, frozen receipts for both states | Same key; source coverage `complete`. Receipts for another state's responses, or a declared fixture digest Audit did not observe from a fixture file, leave it `partial`; a fixture file that does not match its declared digest is refused at capture (exit 2) |
| `workspace-oracle` descriptive | `{6, 6, 1, 5, 5, 1}`: `zz-dup@1.0.0` (apps/a) cleared, `zz-clean` new, five remain; `zz-shared` and `zz-peer` record `reach_lost:apps/a`; the boot document is never a project row |
| `workspace-oracle`, `all` objective on `apps/a` | Whole unchanged; selected `{4, 1, 1, 3, 1, 0}`: `open` (`zz-private` remains) |
| `workspace-oracle`, `threshold` `critical` | `met_in_compared_state` (the only critical advisory is the excluded boot document) |
| `workspace-oracle`, `bounded` on the `zz-dup` copy | `met_in_compared_state`, one regression; refused (exit 2) for an unknown copy, the after side's ID, an invented member, or a threshold without a floor |
| `composer/record`, frozen fixture on both sides | Records `{2, 1, 1, 1, 1, 0}`: `acme/lib` cleared at record precision (`replacement+frozen_source`), `acme/devtool` remains; no copy totals. On a live feed the same upgrade clears on the weaker `replacement+before_predicate` |

## Comparison evidence answer keys (Audit 18B)

Written by hand before any `--format evidence` output existed. `whole_lock` counts placements
(`basis: placement`); `advisory_units` counts the comparator's units of package names with an
advisory on either side (`basis: lineage`). Every pair below uses the live `npm` context unless
it says frozen.

| Pair | Key |
| --- | --- |
| `evidence-moves` | `whole_lock`: added 1 (`node_modules/newbad`), removed 0, replaced 3 (`node_modules/a`, `node_modules/b`, `node_modules/rep`), unchanged 1 (`node_modules/ctl`), moved 1 (`node_modules/a/node_modules/mv` → `node_modules/mv`), parent_changed 1 (`node_modules/pc`). `advisory_units` (copy): added 1 (`newbad`), replaced 1 (`rep`), nothing else. R clears on `anchor+before_predicate`; N is `new`. Unit `rep` is `fully_cleared`. Claim `partial`: `before_predicate_clears`, `live_feed_basis`, `new_transitions` |
| `npm/base` → `npm/fix-one` | `advisory_units` (copy): replaced 2 (`a`'s `vuln`, `clean`), unchanged 1 (`b`'s `vuln`) |
| `workspace-oracle` descriptive | `advisory_units` (copy): replaced 2 (`zz-dup@1.0.0` cleared, `zz-clean` upgraded into its advisory), moved 1 (`zz-peer`, whose peer host moves), unchanged 4 (`zz-dev`, `zz-dup@1.0.1`, `zz-private`, `zz-shared`) |
| `composer/record`, frozen | `advisory_units` (record): changed 1 (`acme/lib`), unchanged 1 (`acme/devtool`) |
| (a) `evidence-claims/zero` | No advisory on either side; `x` 1.0.0 → 1.1.0. Claim `no_baseline_association`; `whole_lock` replaced 1; no unit |
| (b) `evidence-claims/mixed` | `p` 1.0.0 → 1.1.0 clears P on `anchor+before_predicate`; `q` stays 1.0.0 and the feed drops Q: inconclusive `feed_omission_same_version` (`frozen_feed_replay`). Claim `partial`: `before_predicate_clears`, `inconclusive_transitions`, `live_feed_basis`, `status_partial`. Units: `p` `fully_cleared`, `q` `inconclusive` |
| (c) `evidence-claims/unresolved` | `p` moves to the prerelease 1.1.0-beta.1: inconclusive `prerelease_successor` (`stable_successor_or_frozen_feed`); `q` as in (b). Zero clears. Claim `none` with `graph_change_only` |
| (d) `evidence-claims/fix`, live | `p` 1.0.0 → 1.1.0 clears on `anchor+before_predicate`. Claim `partial`: `before_predicate_clears`, `live_feed_basis` |
| (e) `evidence-claims/fix`, frozen on both sides | The same clear on `anchor+frozen_source`. Claim `complete_for_scope` |
| (f) `evidence-claims/common` | `a`'s nested `cv` 1.0.0 → 1.1.0 clears C on `anchor+common_predicate` because `b`'s `cv` still reports C with the same range; `b`'s copy remains. Claim `partial`: `live_feed_basis`, `remaining_transitions` |
| `evidence-partial-repair` | X1 clears on `anchor+before_predicate`; X2 and X3 remain on `lib@2.4.0`. The unit is `partially_cleared` with all three IDs linked to the replacement. Each side lists two receipts, `all` and `prod`, with one digest. `runtime_floor` is null with `engine_constraint_unavailable` (no remediation facts) |
| `npm/base` → `npm/feed-drop` | Identical locks: two `same_lock_claims_differ` rows (`vuln` at `node_modules/a/node_modules/vuln` and `node_modules/b/node_modules/vuln`, advisory A, `affected` → `not_reported`); recovery `preserve_both_observations`; zero clears |
| `npm/base` (`frozen-one-side`) → `npm/feed-drop` | The same two rows; recovery `replay_on_frozen_snapshot` naming the `before` side and the fixture digest `a0e1daad194bee320991949581d66692ffa755cbc4613766d82a3805d8b3a7bf` |

## Tracking answer keys (Audit 18B §4.10)

Written by hand before any tracking output existed. Unit counts are distinct comparator units
(`basis: row_units`); `outcomes` count the key's advisory rows. Every pair uses the live `npm`
context unless it says otherwise.

| Pair | Key |
| --- | --- |
| `evidence-partial-repair` | X1 `remediated`, strength `live_feed_range`; X2 and X3 `open`, strength null, units before 1 and after 1. Library `lib` (`npm`): versions `2.1.0` → `2.4.0`, `partially_remediated`, strength `live_feed_range` |
| `npm/base` → `npm/fix-one`, key A (`GHSA-aaaa-aaaa-aaaa@npm/vuln`) | Rows: cleared 1 (`anchor+common_predicate`), remaining 1. `partially_remediated` with `remaining_units`, strength `two_sided_predicate`; units before 2, after 1 |
| Same pair, key B (`GHSA-bbbb-bbbb-bbbb@npm/clean`) | `new`: units before 0, after 1, rows new 1; strength null. Library `clean` is `new` |
| (d) `evidence-claims/fix`, live | P `remediated`, strength `live_feed_range` |
| (e) `evidence-claims/fix`, frozen on both sides | P `remediated`, strength `frozen_source` |
| (g) `evidence-claims/removal`, live and bound | `gone@1.0.0` leaves the lock; G (`GHSA-gggg-gggg-gggg`) clears on `route_removed`. `remediated`, strength `removal`; units before 1, after 0. Library `gone`: versions `1.0.0` → none |
| (h) `evidence-claims/removal`, frozen on both sides | The same clear on `route_removed` over a frozen pair: `remediated`, strength `frozen_source` |
| (i) `evidence-claims/unknown`, both sides `--scope prod` | `k` is a production dependency and is also nested under the development tool `devtool`. The production copy 1.0.0 → 1.1.0 clears K (`GHSA-jjjj-jjjj-jjjj`) on `anchor+before_predicate`; the development copy is unknown on both sides and writes no row. `unverified` with `units_unknown`, strength `live_feed_range`; units before 1, after 0, unknown before 1, unknown after 1 |
| (j) `evidence-claims/absent` | Root project `.` is unchanged and clean; project `svc` exists before only, with `s@1.0.0` under S (`GHSA-mmmm-mmmm-mmmm`). The comparator writes a `project_absent_after` scope row and no advisory row. S in `npm:svc` is `unverified` with `project_absent_after`; units before 1, after 0; every outcome 0; both scopes `all` |
| (k) `evidence-claims/fix` without a comparison context | Binding `unbound`; P still clears (the comparator adds `binding_unbound`). `remediated`, strength `live_feed_range`, reasons include `binding_not_bound` |
| `npm/base` → `npm/feed-drop` | A `unverified` with `feed_omission_same_version`; rows inconclusive 2; units before 2, after 0 |
| `evidence-moves` | N (`newbad`) `new`; R `remediated` |
| In-memory renumbering of `drift_test.go` (A and B share a title on `vuln@1.0.0`) | Both keys `unverified` with `identity_ambiguous` |

Lookup on `npm/evidence-aliases`, both sides enriched from `osv/` unless it says otherwise:

| Query | Key |
| --- | --- |
| `--advisory GHSA-c2c2-c2c2-c2c2` | One entry, `lib-a`, matched by ID, `remediated`; `alias_coverage` `complete` |
| `--advisory cve-2026-10002` | The same entry, `matched_by: "alias"` |
| `--advisory CVE-2026-10001` | Two entries: `lib-a` (`remediated`) and `lib-b` (`open`), both by alias, never merged |
| `--library lib-b`, `--library lib-b@npm` | Library `lib-b`, `open`; `--library lib-b@pnpm` exits 2 with `unknown_library` |
| `--library @scope/pkg@npm`, `--library @scope/pkg` | Library `@scope/pkg`, `open` |
| `--advisory GHSA-9999-9999-9999` | Exit 2, `unknown_advisory`, empty stdout |
| After side audited offline: `--advisory CVE-2026-10009` | Exit 2, `aliases_not_enriched`, empty stdout |
| After side audited offline: `--advisory CVE-2026-10003` | `@scope/pkg` by alias through the enriched before side; `alias_coverage` `incomplete` |

## Chain answer keys (Audit 18B §4.7)

Written by hand before any `--parent` output existed. `npm/evidence-chain` is audited three times
with the live `npm` context; each role is its own comparison, and no count is added across roles.

| Role | Key |
| --- | --- |
| `parent_step` (before → parent) | P and R clear on `anchor+before_predicate`: transitions cleared 2, remaining 0, new 0, inconclusive 0. Claim `partial`: `before_predicate_clears`, `live_feed_basis`. Units `p` and `r` `fully_cleared`. Tracking: P and R `remediated`, strength `live_feed_range` |
| `immediate` (parent → after) | The parent has no affected unit: claim `no_baseline_association`, no unit. P on `p@1.0.0` is `new` (transitions new 1, cleared 0). Tracking: P `new` |
| `full_stack` (before → after) | P remains on `p@1.0.0`; R clears on `anchor+before_predicate`: cleared 1, remaining 1. Claim `partial`: `before_predicate_clears`, `live_feed_basis`, `remaining_transitions`. Units: `p` `unchanged_affected`, `r` `fully_cleared`. Tracking: P `open`, R `remediated` |
| Sums | `parent_step` cleared 2 plus `immediate` cleared 0 is not `full_stack` cleared 1 |
| `all` objective on `.` (`npm`) | Applies to `full_stack` only: its whole and selected transitions are both present; the two steps stay descriptive |
| `--advisory GHSA-pppp-pppp-pppp` | Every role is listed: `parent_step` `remediated`, `immediate` `new`, `full_stack` `open` |

## Reproduce

```bash
go build -o ./bin/audit ./audit/cmd/audit
go test ./audit/cli -run 'TestCompare' -count=1 -v
go test ./audit/internal/compare -count=1 -v
```

The tests audit each fixture with `audit run --offline --comparison-context contexts/<case>.json`
against the fake tools, then call `audit compare`. The goldens show the three reviewer outputs
without running anything.
