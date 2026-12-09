# shelf-api remediation plan

Run `2026-12-09-1`. A synthetic example: the packages and files are invented.

## Summary

### Owner or committer input needed

None. Every decision in this plan has a recorded default.

### Counts

Affected copies: 12. Cleared by this plan: 11. Left open: 1.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 2 | 4 | 1 | 0 | 7 |
| dev | 0 | 1 | 4 | 0 | 5 |

### Left open

| Group | Copies | Worst severity | Reason code | Route or re-check condition |
| --- | ---: | --- | --- | --- |
| `res:.:shared:glob` | 1 | moderate | no_clearing_release | Route `none`. Dev only, reached by the `lint` script alone (record usage `script`); re-check when `rimraf` publishes a release that drops `glob` 7 |

### Phases

| # | Phase | What it does | Audit rows | Clears | Open after | Depends on | Delivery |
| --- | --- | --- | ---: | ---: | ---: | --- | --- |
| 00 | [Baseline](plan/phases/00-baseline.md) | Branch, install, record build and test results | none | 0 | 12 | None | parallel |
| 01 | [Removals](plan/phases/01-removals.md) | Remove the unreferenced `left-pad` | #1 | 2 | 10 | 00 | parallel |
| 02 | [Refresh set](plan/phases/02-refresh-set.md) | Refresh `qs`, `minimist` and `semver` in the lockfile | #2, #3 | 3 | 7 | 00 | parallel |
| 03 | [Bumps](plan/phases/03-bumps.md) | Move `axios` inside its line | #4 | 2 | 5 | 02 | stacked on 02 |
| 04 | [Major: marked](plan/phases/04-marked-major.md) | Move `marked` across a breaking line with a small refactor | #5 | 2 | 3 | 00 | parallel |
| 05 | [Overrides](plan/phases/05-overrides.md) | Pin two dev-only children past their parents | #6, #7 | 2 | 1 | 00 | parallel |
| 06 | [Final verification](plan/phases/06-final-verification.md) | Audit the result and compare with the predictions | none | 0 | 1 | 01 to 05 | none |

### Pull requests

Base branch: `main`. Branch names: `zazzles/2026-12-09-1-<nn>-<slug>`; the baseline is `zazzles/2026-12-09-1`.
Parallel, off `main`: 00, 01, 02, 04, 05, each dry-run alone (`evidence/dry-run/alone-<nn>/`). Stacks, bottom to top: 02 then 03.
Shared files: 01, 02, 03, 04 and 05 all change `package-lock.json`, and 01, 03, 04 and 05 also change `package.json`, so every merge after the first parallel one needs that phase rerun on the new base (its own commands, never a hand merge). Merge order: 04 (critical), 02, 01, 05, then 03, which retargets only by the committer after 02 merges.
Combined result: the serial run branch `zazzles/2026-12-09-1`, with every phase applied in order, is what phase 06 verifies.

## Run

| Item | Value |
| --- | --- |
| Bundle | `.zazzles/ephemeral/2026-12-09-1/audit-start/`; `digest.md` sha256 `a41c9e07d3b2`, `findings.json` `7be02c58f1d4`, `dependencies.jsonl` `0c93d6a5be71` (first 12 hex digits) |
| Plan time | 2026-12-09T10:00:00+00:00 |
| Audited revision | `4be1f20` |
| Starting commit and base branch | `4be1f20` on `main` |
| Audit binary | `/opt/zazzles/bin/audit`, audit `0.1.0-dev`, sha256 `d41f0c9a77e2` (first 12 hex digits) |
| Coverage and run conditions | Advisory sources: all selected; usage scan complete; vendored contents not inspected; no project is left out |
| Audit command | `audit run --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-start`, with `NVD_API_KEY` read from the environment and checked by `test -n "$NVD_API_KEY"` |
| Tool and runtime versions | npm 12.2.0, node 22.11.0 (the project's `.nvmrc`) |
| Release-age policy | Effective 1440 minutes (`zazzles-floor`); declared none |
| Installed framework revision | `0.1.0-dev` at `8fe211a` |
| Request mode and publication | Just do it; no draft grant ("plan only, change nothing") |
| Writes outside the checkout | The npm cache under `~/.npm`, the audit cache under `~/.cache/zazzles`, temporary files under `/tmp/zazzles-2026-12-09-1`; teardown removes the temporary folder and leaves the caches |
| Dry-run audit | [evidence/dry-run/digest.md](evidence/dry-run/digest.md), copied from `.zazzles/ephemeral/2026-12-09-1/dry-run-audit/`, saved as the prediction: 1 copy open, `res:.:shared:glob`; it agrees with Counts |

## Decisions taken on a default

Decided by the Lead on 2026-12-09 unless a row names the committer.

| Decision | Default taken | Reason |
| --- | --- | --- |
| Remove `left-pad` | Applied without asking | Unreferenced dependency (digest row 1, `Used` is `no`); the search in [evidence](evidence/search-left-pad.txt) found only the declaration |
| `marked` refactor size | Small, proceeds | Two files, four edits, no new module and no public interface change; listed in phase 04 |
| Override of `tough-cookie` and `word-wrap` | Applied without asking | Reviewed override (digest row 6); both parents are dev-only |
| `glob` copy left open | Left open | Moderate, dev only, route `none`, reached by one script (record `usage`) |
| `body-parser` major row | Not applied | Its `Clears` is 0 in the printed order and the dry-run audit after phase 02 shows its copy gone |
| Delivery | One branch, one commit per phase | Recorded default of `process/01-intake.md` |
| Retry path | Proved on phase 02: its Undo, then a second apply | [dry run](evidence/dry-run/dry-run-02.txt) |

## Copy ledger

| Line | Kind | Copies | Disposition |
| --- | --- | ---: | --- |
| `dep:package.json:left-pad` | dependency | 2 | 01 |
| `set:.:refresh` | set | 3 | 02 |
| `dep:package.json:express` | dependency | 0 | 02 |
| `dep:package.json:body-parser` | dependency | 0 | not applied: cleared by row 2 |
| `dep:package.json:axios` | dependency | 2 | 03 |
| `dep:package.json:marked` | dependency | 2 | 04 |
| `set:.:override` | set | 2 | 05 |
| `dep:package.json:jsdom` | dependency | 0 | 05 |
| `res:.:shared:glob` | residual-group | 1 | left open |

## Revisions

| Date | Change | Reason |
| --- | --- | --- |
| 2026-12-09 | First plan | Written from the bundle and the dry run |
