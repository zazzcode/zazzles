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
| `python/{before,after}` | A resolved pip pin moves past its fix. A missing report at the old pin and a detector version change hold promotion |
| `contexts/*.json` | `--comparison-context` declarations, evidence origin `saved_outputs` |
| `golden/*.jsonl` | Full `--format jsonl` streams of three reviewer cases (regenerate with `go test ./audit/cli -run TestCompareReviewerGoldens -update`) |
| `vectors.json` | Identity vectors computed by an independent implementation |

`TestResolvedGate` exercises the saved-pair gate with npm, pnpm, pip-audit and Composer.
It checks for whole-workspace regressions outside the bounded objective, mismatched feed or
build evidence, a changed pnpm bootstrap document, a missing advisory at the same Python pin,
and a still-open Composer objective.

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

## Reproduce

```bash
go build -o ./bin/audit ./audit/cmd/audit
go test ./audit/cli -run 'TestCompare' -count=1 -v
go test ./audit/internal/compare -count=1 -v
```

The tests audit each fixture with `audit run --offline --comparison-context contexts/<case>.json`
against the fake tools, then call `audit compare`. The goldens show the three reviewer outputs
without running anything.
