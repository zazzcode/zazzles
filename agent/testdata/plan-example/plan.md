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

### Target line

| Package | Candidate | Target | Copies cleared | Overrides left | Deprecated left | Refactor size | Support end | Chosen |
| --- | --- | --- | ---: | ---: | ---: | --- | --- | --- |
| `marked` | `latest` | 14.1.0 | 2 | 0 | 0 | small (2 files, 4 edits) | not published | yes |

### Phases

| # | Phase | What it does | Audit rows | Clears | Open after | Depends on | Delivery |
| --- | --- | --- | ---: | ---: | ---: | --- | --- |
| 00 | [Baseline](plan/phases/00-baseline.md) | Branch, install, record build and test results | none | 0 | 12 | None | none |
| 01 | [Removals](plan/phases/01-removals.md) | Remove the unreferenced `left-pad` | #1 | 2 | 10 | 00 | parallel |
| 02 | [Refresh set](plan/phases/02-refresh-set.md) | Refresh `qs`, `minimist` and `semver` in the lockfile | #2, #3 | 3 | 7 | 00 | parallel |
| 03 | [Bumps](plan/phases/03-bumps.md) | Move `axios` inside its line | #4 | 2 | 5 | 02 | stacked on 02 |
| 04 | [Major: marked](plan/phases/04-marked-major.md) | Move `marked` across a breaking line with a small refactor | #5 | 2 | 3 | 00 | parallel |
| 05 | [Overrides](plan/phases/05-overrides.md) | Pin two dev-only children past their parents | #6, #7 | 2 | 1 | 00 | parallel |
| 06 | [Final verification](plan/phases/06-final-verification.md) | Audit the result and compare with the predictions | none | 0 | 1 | 01 to 05 | none |

Review status: Self-check: 2026-12-09, 0 corrected.

### Pull requests

Base branch: `main`. Branch names: `zazzles/2026-12-09-1-<nn>-<slug>`; the baseline is `zazzles/2026-12-09-1`. `Clears` and `Open after` above hold for the serial run branch only; the table gives each branch's own copies open.

| Phase | Delivery | Branch | Cut on | Reason | Expectations | Copies open | Files changed |
| --- | --- | --- | --- | --- | --- | ---: | --- |
| 00 | none | zazzles/2026-12-09-1 | main | Changes no tracked file: the plan documents stay local and the framework install is committed before planning | none | 12 | none |
| 01 | parallel | zazzles/2026-12-09-1-01-removals | main | No functional prerequisite beyond 00; dry-run alone | `alone-01` | 10 | `package.json`, `package-lock.json` |
| 02 | parallel | zazzles/2026-12-09-1-02-refresh-set | main | No functional prerequisite beyond 00; dry-run alone | `alone-02` | 9 | `package-lock.json` |
| 03 | stacked on 02 | zazzles/2026-12-09-1-03-bumps | zazzles/2026-12-09-1-02-refresh-set | Needs the refreshed lockfile of 02; the chain is not the serial order (01 intervenes) | `stacked-03-on-02` | 7 | `package.json`, `package-lock.json` |
| 04 | parallel | zazzles/2026-12-09-1-04-marked-major | main | No functional prerequisite beyond 00; dry-run alone | `alone-04` | 10 | `package.json`, `package-lock.json`, `lib/render.js`, `routes/preview.js` |
| 05 | parallel | zazzles/2026-12-09-1-05-overrides | main | No functional prerequisite beyond 00; dry-run alone | `alone-05` | 10 | `package.json`, `package-lock.json` |
| 06 | none | none | none | Changes no tracked file; verifies the serial run branch | none | 1 | none |

Shared files: 01, 02, 04 and 05 all change `package-lock.json`, and 01, 04 and 05 also change `package.json`, so every parallel merge after the first needs that phase rerun on the new base (its own commands, never a hand merge). Merge order: 04 (critical), 02 (it also unlocks 03), 01, 05, then 03, retargeted by the committer after 02 merges. The recommended order was replayed once (`evidence/dry-run/merge-order/`) and its end state equals the serial end state byte for byte; other orders have no saved expectations, and after any regenerate the phase's Verify decides. The serial run branch `zazzles/2026-12-09-1`, with every phase applied in order, is what phase 06 verifies.

## Run

| Item | Value |
| --- | --- |
| Bundle | `.zazzles/ephemeral/2026-12-09-1/audit-start/`; `digest.md` sha256 `a41c9e07d3b2`, `findings.json` `7be02c58f1d4`, `dependencies.jsonl` `0c93d6a5be71` (first 12 hex digits) |
| Expected results hold for | Registry and advisory data as of the plan time (2026-12-09T10:00:00+00:00) |
| Plan time | 2026-12-09T10:00:00+00:00 |
| Audited revision | `4be1f20` |
| Starting commit and base branch | `4be1f20` on `main` |
| Audit binary | `/opt/zazzles/bin/audit`, audit `0.1.0-dev`, sha256 `d41f0c9a77e2` (first 12 hex digits) |
| Coverage and run conditions | Advisory sources: all selected; usage scan complete; vendored contents not inspected; no project is left out |
| Comparison context | `.zazzles/ephemeral/2026-12-09-1/comparison-context.json` copied from [the declaration](evidence/comparison-context.json) before capture |
| Objective 01-objective.json | `8afffadeb12563d0550b68b3690e18943807c51242084e04338804fba48e9f96` |
| Objective 02-objective.json | `8fb197dce176540658ef043fb8c8f9274cd60aa4443ac822e34060e44539f36e` |
| Objective 03-objective.json | `cd3b24fec2980f43238e81ae182f63e4eab6f2e983b853ccdaeef5b41320e468` |
| Objective 04-objective.json | `e8fe079a9ce7cc3d928fc181653c2f621ff03d859aa75f808cd41b22cbd3df7d` |
| Objective 05-objective.json | `8e7c90b2753328294b3f8cccab59d2f9508e71b0177578038a02ce6fb56b7ae3` |
| Objective 06-objective.json | `d076ce30d9bda365d3a73d09a2195946d1b51e679a28d574d3a67dfd46cd23ea` |
| Objective 06-threshold.json | `a26e264c03fb300b8c0f8b8b16ca4009d4ed0b37081b40e29c780df420bd604f` |
| Audit command | `"$ZAZZLES_AUDIT" run --comparison-context .zazzles/ephemeral/2026-12-09-1/comparison-context.json --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-start`, with `NVD_API_KEY` read from the environment and checked by `test -n "$NVD_API_KEY"` |
| Tool and runtime versions | npm 12.2.0, node 22.11.0 (the project's `.nvmrc`) |
| Release-age policy | Effective 1440 minutes (`zazzles-floor`); declared none |
| Upgrade posture | `living` (default; the config has no `upgrades` key) |
| Installed framework revision | `0.1.0-dev` at `8fe211a` |
| Request mode and publication | Just do it; no draft grant ("plan only, change nothing") |
| Writes outside the checkout | The npm cache under `~/.npm`, the audit cache under `~/.cache/zazzles`, temporary files under `/tmp/zazzles-2026-12-09-1`; teardown removes the temporary folder and leaves the caches |
| Dry-run audit | [evidence/dry-run/digest.md](evidence/dry-run/digest.md), copied from `.zazzles/ephemeral/2026-12-09-1/dry-run-audit/`, saved as the prediction: 1 copy open, `res:.:shared:glob`; it agrees with Counts |

## Decisions taken on a default

Decided by the Lead on 2026-12-09 unless a row names the committer.

| Decision | Default taken | Reason |
| --- | --- | --- |
| Remove `left-pad` | Applied without asking | Unreferenced dependency (digest row 1, `Used` is `no`); the search in [evidence](evidence/search-left-pad.txt) found only the declaration |
| `marked` target line | `latest`, the same line as `smallest` | Digest row 5 names 14.1.0, the newest line that is not a prerelease, passes the release-age policy and is not a first release; one candidate, no comparison (derived by planner from `audit query release`) |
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
