# Candidate recommendations on real lockfiles

## Capability

Make [candidate recommendations](09-candidate-recommendations.md) name exact target versions for
real applications, so a remediation planner can take the release to install from the report and
does no version research of its own. Evaluator version 2 runs on the lab samples, but every
real-target recommendation in the stage gallery is `unknown`: Juice Shop (npm) 49 of 49,
vuln-nextjs (pnpm) 5 of 5 and VulnerableSymfony (Composer) 24 of 24. Only the synthetic sample
produces `candidate-found`. The owner's direction (2026-12-07): fix the audit report before
remediation planning continues; version and target identification belongs in the report.

## Causes found

| ID | Cause | Effect |
| --- | --- | --- |
| A1 | pnpm v9 records only `integrity` for packages from the configured default registry. The parser required a public tarball URL. | Every pnpm copy was registry-ineligible and no releases were looked up. |
| A2 | npm lockfiles written with `omit-lockfile-registry-resolved` have no `resolved` field on registry entries (Juice Shop: 1,180 of 1,276). The parser required a public tarball URL. | The same as A1 for npm. |
| A3 | Composer releases require `php` and `ext-*`. Audit bound them only from an exact `config.platform` or `platform-overrides` version, which most projects do not set. | Every Packagist candidate was `runtime_unbound`. |
| A3n | npm releases declare `engines.node`. Audit bound Node only from an exact `.node-version` or `.nvmrc`, and read `package.json` only for single-workspace projects. | Candidates with engines were `runtime_unbound`. |
| A6 | The coordinated search allowed 500 graph visits per controller, and the candidate client allowed 100 metadata lookups and 128 MiB per run. A framework controller reaches hundreds of locked packages. | Searches ended at `recommendation_limit`, and lookups ended at `metadata_limit`. |
| A7 | Candidate evidence over 32 MiB replaced every snapshot with `metadata_limit`, and raw replay read at most 32 MiB (vuln-nextjs: 43 MiB). | Every release looked unknown, and a real bundle could not replay. |
| A8 | OSV bounds such as npm `introduced: "13.0"` and Composer `6.0.0-BETA1` failed version validation. | Every later release of `next` and of most Symfony components was `advisory_range_unknown`. |
| A9 | A plan was accepted only when every dependency of a changed release mapped to an existing lock route, and a refreshed child had to have no dependencies. | Framework upgrades, such as `next` 13 to 16, and most child refreshes stopped at `changed_dependency_route` or `child_routes_unverified`. |
| A10 | A missing optional peer, and a widened peer selector over an installed peer, held the plan. | Every `next` release stopped at `changed_dependency_route`. |
| A11 | A dependency release's published `overrides` made it incomplete or held it. npm and pnpm ignore them. | 1,307 vuln-nextjs releases could not be used. |
| A12 | Any root npm override Audit did not model, such as `lru-cache@^11` or a nested `$` reference, held the whole project. | 14 Juice Shop frontend recommendations held as `overrides_incompletely_captured`. |
| A13 | Packagist `conflict`, `provide` and `replace` made every release's dependencies unknown, and `composer-plugin-api` was never bound. | Most Symfony component refreshes and `symfony/runtime` stayed unknown. |
| A14 | The intermediate search tried every combination during the first trial and spent the whole visit budget there. | Higher controller releases were never tried (`recommendation_limit` with one trial). |
| A15 | Recommendations were per controller, and remaining copies carried only a reason. | A planner had to merge overlapping plans and research what would clear each remaining copy. |
| A16 | Audit bound the declared runtime floor but never compared it with a support schedule, and a nested project without `engines` was unbound. | Recommendations were evaluated on end-of-life runtimes, and the Juice Shop frontend stayed `runtime_unbound`. |
| A17 | The companion did not record which evaluator produced it. | A reader could not tell whether recommendation fields were absent or not computed. |
| A18 | Audit knew only the advisories found on installed copies. | A next step named `minimatch` 11.0.8, which GHSA-3924-r96c-gp9w covers; the planner found it with a native audit. |
| A19 | A parent-upgrade step was emitted whenever a parent release admitted a fix. | `rimraf` 6.1.4 was named although `flat-cache` pins `rimraf ^3.0.2`, so the step could not be carried out. |
| A20 | A bounded controller search stopped before newer releases, and held releases gave a reason without the selector. | `eslint-config-next` 16.4.5, released with the `next` target, was never tried; `eslint` 9 and 10 said only `range_excludes`. |
| A21 | Steps and refresh actions named the lowest clearing release only. | pnpm resolves `cross-spawn` 7.1.2, `dompurify` 3.5.1 and `sharp` 0.35.6, and the planner had to check those itself. |
| A22 | A copy no surviving route declared stayed `requires_resolution`. | `zod` stayed without a step although `next` 16.4.5 no longer depends on it. |
| A23 | The plan listed no-op `range-refresh` actions and dropped recommendations silently. | Planners ignored actions and read every recommendation to learn why one was missing. |
| A24 | Composer resolution ignored Symfony Flex's `extra.symfony.require` and the platform. | Symfony refreshes appeared to resolve to v7.4 in a project that Flex holds to 6.4. |
| A25 | Discovery scanned `.zazzles`, and the library table's upgrade column disagreed with the plan. | A planner preview under `.zazzles/runs/` became a project, and `next` showed 15.5.29 beside a 16.4.5 plan. |
| A26 | Audit ignored release age. pnpm 11 refuses releases younger than 1,440 minutes by default, and a day-old wait keeps newly compromised releases out. | `glob` 14.0.8, hours old, was named; pnpm would not install it. |
| A27 | Next steps were judged on the graph locked today, not the one the plan produces, and never looked above the direct parent. | `postcss` named the `next` 16.3.0 parent upgrade from 13.4.19 although the plan moves `next` to 15.5.29; a copy pinned two levels down had no refresh route. |
| A28 | A parent-upgrade step did not check the parent release against known advisories. | A `next` release that an advisory covers could be the named parent. |
| A29 | Peers that a refreshed or resolved release requires were not reported. | The planner found the unmet `@typescript-eslint/parser` and `eslint` peers of the `eslint-config-next` route itself. |
| A30 | A deprecated release could be a new target or step. | A planner had to check deprecation on every named release. |
| A31 | A copy that a changed release makes the package manager reuse as another locked, still affected copy kept its own steps. | `postcss` 8.4.14 carried steps although it becomes the locked 8.4.31 once `next` moves. |
| A32 | Plans and steps did not say when a change crosses a major. | The planner had to classify each change to decide which needed a refactor specification. |

## Decisions

- **Default-registry provenance.** An npm entry without `resolved`, or a pnpm integrity-only
  entry, with a registry version and package name, comes from the configured default registry.
  It counts as a public copy only when the existing configuration check finds no registry other
  than the public npm registry. That check covers the environment, user, global and project
  `.npmrc` and `pnpm-workspace.yaml`, including scope registries. Bundled copies, git, file,
  directory, link and patched sources, and tarballs from other hosts remain ineligible. The owner
  approved this policy on 2026-12-07.
- **Declared runtime floor.** Without an exact pin, Node binds to the lowest version the root
  `engines.node` admits, and PHP to the lowest version the root `require.php` admits. An
  extension the root declares, or one an installed package already requires, binds to that PHP
  version. That binding describes the current runtime. Evaluating on a newer supported line
  is the separate runtime baseline decision below.
- **Bounds sized for real graphs.** 200,000 visits per controller search, with a separate
  allowance for the resolution search; 2,000 metadata lookups and 1 GiB of metadata per run; and
  256 MiB of candidate evidence, the same cap for capture and replay. The search stays bounded
  and raw replay stays exact.
- **Evidenced routes first, then resolution.** A plan that keeps every route evidenced wins.
  Only when none exists does Audit let the package manager resolve changed dependencies
  afresh. That plan names each `dependency-resolution`, requires resolution, stays partial, and
  never installs a release that captured advisories mark as affected. The planner gets an
  exact controller target and the copies a post-resolution audit must confirm. Owner decision
  of 2026-12-09: when the evidenced plan crosses a breaking boundary and the in-place refresh
  was held only as unverified, the resolution pass also runs on the in-place trial, and a
  verified refresh that clears the same copies is preferred; the breaking release stays an
  alternative (13.06, decision 5).
- **Scoped holds.** Overrides Audit cannot model hold only the packages they can pin. Packagist
  conflicts hold a release only when they match a locked version.
- **Supported runtime first.** The owner directed on 2026-12-07 that a runtime bump is
  acceptable when remediation needs it, that an end-of-life runtime goes first in the plan,
  and that the report recommends a supported version to build on. Audit recommends the
  oldest line with at least a year of support left at the assessment time, from schedules
  pinned in the binary (Node.js, PHP, Python). When the bound runtime is end-of-life, ends
  within a year or is unbound, recommendations are evaluated on that version and the plan
  starts with a `runtime-upgrade` action and its blast radius: the locked packages whose
  declared runtime range excludes it. Python reports status only.
- **One plan per project.** A greedy cover over the candidate recommendations, with identical
  actions merged; a recommendation whose targets conflict with an earlier pick is listed as a
  conflict, not merged. Each remaining copy names its next step (`refresh`, `manifest-edit`,
  `parent-upgrade`, `override` for npm and pnpm, `upgrade-blocked` with its blocker, or
  `replace`) with exact versions. A copy whose target depends on the package manager's
  resolution, or whose release evidence is incomplete, gets no step.
  When no release clears a copy, the remediation planner writes a refactor or replacement
  spec; that guidance belongs in the remediation framework, not Audit.
- **Every published advisory.** With OSV selected, Audit captures each looked-up package's
  published advisories with its release evidence and checks every named release against them.
- **Executable steps.** A parent-upgrade is named only when every selector of the parent admits
  the new release or is a root declaration listed for editing. Refresh steps and refresh
  actions carry `resolves_to` and its advisory status. Composer resolution skips releases the
  platform, a conflict or Flex excludes.
- **Removed copies.** A copy leaves the install, covered as `removed_by_target`, when no
  changed release declares its package and the expected subtree of every dependency resolved
  afresh is known not to declare it.
- **Search insurance.** A tenth of each controller budget is kept for the newest stable
  release, and a controller that leaves copies also tries the exact versions sibling
  controllers move to. Held trials name their excluding selectors and installed peers.
- **Highest compatible target.** Owner decision (2026-12-07): when a newer release is
  compatible, the smallest change is not the goal; compatibility and no rework are. The
  target is the highest release on the minimum's major line (minor for 0.x) that is eligible,
  covers as many copies and adds no actions, resolutions or conditional copies; the minimum
  stays an alternative. Steps follow the same line, and a refresh stays within its selectors.
- **No decision model in Audit.** Audit stays deterministic Go and spends no model tokens.
  Judgment over the named options belongs to the remediation planner.
- **Bounded intermediate search.** At most two intermediates change in one trial; the current
  declarations may spend a quarter of the remaining allowance and each controller release an
  eighth. A cut-short search leaves `minimum_known` false. Evaluator version 3 records its
  version in the companion; version 4 adds the re-plan fields (A18–A25) and version 5 the
  round-3 fields (A26–A32).
- **Release-age floor.** Owner decision (2026-12-07): never name an npm or pnpm release younger
  than one day (`--min-release-age`, default `24h`, `0` disables), recorded in the run options
  and judged against the saved assessment time. The effective minimum is the larger of the
  floor and the project's pnpm or npm minimum; the project's exclusions relax only its own
  part. A too-new lowest clearing release is `upgrade-blocked` with `release_too_new` and its
  publish time. Composer and Python are out of scope for now.
- **Unmet peers report, not hold.** Unmet peers on a refresh or resolution are listed for the
  planner; holding on them would hide otherwise valid routes.
- **Steps per recommendation.** Next steps use each recommendation's own planned graph, one
  ancestor level above a singly pinned parent; the combined plan is not re-judged.

## Scope

| Path | Change |
| --- | --- |
| `audit/internal/parse/npm/`, `audit/internal/parse/pnpm/` | Default-registry provenance and tests. |
| `audit/internal/parse/composer/copy_graph.go`, `audit/cli/recommendation_node_platform.go` | Declared runtime floor and Flex `extra.symfony.require`. |
| `audit/internal/run/detect.go`, `audit/internal/platform/discover.go` | Skip `.zazzles`. |
| `audit/internal/facts/`, `audit/internal/freshness/` | Search and metadata bounds, OSV bound normalization, resolution search, peers, Composer relations, and tests. |
| `audit/cli/` | Evidence cap shared with replay, dependency-release overrides, scoped root overrides, runtime baseline and ancestor binding, report rendering, and tests. |
| `audit/internal/report/`, `audit/internal/model/` | Plan, runtime baseline, next steps, runtime option and minimum alternative in `summary.md` and `report.html`. |
| `audit/testdata/` | Regenerated goldens. |
| `docs/audit/`, `docs/samples/dependency-audit/` | Rules, schema notes and regenerated real-target samples. |

## Acceptance

| Criterion | Evidence |
| --- | --- |
| Provenance | Unit tests cover npm without `resolved`, pnpm integrity-only, private and scope registries in `.npmrc` and `pnpm-workspace.yaml`, bundled, git, directory and private-tarball copies. |
| Runtime binding | Unit tests cover the Node and PHP floors and extension binding. |
| Real targets | On Juice Shop `bbcf269`, vuln-nextjs `335a717` and VulnerableSymfony `086f81f`, each recommendation names exact target versions, or names a specific remaining reason that a planner can act on without version research. Before and after counts of recommendation status, coverage and reasons are recorded below. |
| Planner fields (A14–A17) | Unit tests cover the bounded search reaching controller releases, the minimum alternative and runtime option, every next-step kind including blocked and Composer cases, plan consolidation with conflicts, the runtime move policy and schedules, ancestor binding, lockfile impact including unreadable locks, report parity, and the companion's evaluator version. |
| Re-plan fields (A18–A25) | Unit tests cover package-level advisory capture, replay and offline reasons; targets skipping a published advisory; executable parent-upgrades; `resolves_to` for npm and Composer; removal through a resolved subtree; newest-release and sibling-paired trials; range and peer blockers; controller deprecation; plan exclusions and no-op actions; Flex binding; and the library table's plan target. A Fable planner re-plans vuln-nextjs from the new report without version research. |
| Round-3 fields (A26–A32) | Unit tests cover release-age sources, units, exclusions, the floor and replay; deprecated targets; planned-graph parent steps, grandparent `through` and the parent advisory skip; unmet peers; `becomes_locked_copy`; and change size and refactor flags on actions and steps. |
| Regression | `go test -count=1 ./audit/...`, `go vet ./audit/...` and Markdown lint pass. Raw replay reproduces each regenerated sample companion byte for byte. |

## Results

Fourteen iterations ran on 2026-12-07 with `audit run --target . --scope all --remediation-facts
--no-input --sources osv,kev,epss`. NVD was left out only to avoid its unauthenticated pacing;
it does not affect recommendations. Baseline counts come from the stage samples at `95f28fc2`.

| Target | Baseline | Result | Edge gaps | Remaining unknown reasons |
| --- | --- | --- | --- | --- |
| vuln-nextjs (pnpm) | 5 of 5 `unknown` | 5 of 5 `candidate-found` | 1,015 to 0 | — |
| Juice Shop (npm) | 49 of 49 `unknown` | 35 of 49 `candidate-found` | 72 to 70 | `range_excludes` 7, `no_clearing_child_release` 4, `affected_release` 2, `recommendation_limit` 1 |
| VulnerableSymfony (Composer) | 24 of 24 `unknown` | 23 of 24 `candidate-found` | 228 to 27 | `affected_release` 1 |

Every found recommendation is partial: it names the exact targets and the copies that remain,
each with a reason. Examples:

- `next` 13.4.19 to 16.4.5, which also moves `postcss` from 8.4.14 to 8.5.23. Fourteen
  `dependency-resolution` actions are listed, and `zod` 3.21.4 remains `requires_resolution`.
  Release 15.5.29 is the lowest one that clears `next`'s own advisories, but it still pins
  `postcss` 8.4.31, which is affected.
- `doctrine/doctrine-bundle`: refresh `symfony/http-kernel` and `symfony/routing` to v6.4.51,
  `symfony/http-foundation`, `config` and `filesystem` to v6.4.50, and `symfony/cache` to
  v6.4.40. All stay within the PHP 8.1 floor.
- `isomorphic-dompurify`: refresh `dompurify` from 3.4.18 to 3.5.0.

Each remaining Juice Shop reason gives the planner a next step without version research:

- `no_clearing_child_release`: no published release clears the copy (`marsdb`, `notevil`).
- `range_excludes`: another parent's selector pins the affected copy, and the selector is named.
- `runtime_unbound`: the frontend declares no `engines.node`.

### Evaluator 3 (iteration 20, after independent review)

Same command and targets, with planner-facing fields. Juice Shop rises to 38 of 49
`candidate-found` because the bounded search now reaches higher controller releases and the
frontend binds Node from the repository root.

| Target | Found | Runtime baseline | Plan | Remaining copies and next steps |
| --- | --- | --- | --- | --- |
| vuln-nextjs (pnpm) | 5 of 5 | Node 24.0.0 from `engines`, supported; no move | 4 recommendations, 34 actions, 7 covered | 4: `glob` 7.1.7 and `minimatch` 9.0.3 `override`; `glob` 7.2.3 `parent-upgrade` or `override`; `zod` `requires_resolution` with no step |
| Juice Shop (npm) | 38 of 49 | Node 22 from `engines` (frontend: `ancestor-engines:.`), support ends 2027-04-30; evaluated on 24.x, no locked package excludes it | Root: 16 recommendations, 47 actions, 22 covered; frontend: 2 recommendations | Root 27 and frontend 6. All but one root copy (`requires_resolution`) have an `override`, `parent-upgrade`, `refresh`, `manifest-edit` or `replace` step (`hbs`, `marsdb`, `notevil` deprecated, `elliptic`) |
| VulnerableSymfony (Composer) | 23 of 24 | PHP 8.1 from `require.php`, end-of-life 2025-12-31; evaluated on 8.3.x, no locked package excludes it | 13 recommendations, 25 actions, 20 covered, runtime upgrade first | 4: `symfony/polyfill-intl-idn` refresh to v1.38.1; `doctrine-bridge`, `framework-bundle` and `serializer` v6.4.51 `upgrade-blocked` by named Composer conflicts (for example `symfony/console` v6.4.22 against `<6.4.43`) |

A recommended runtime is a line, such as Node `24.x` or PHP `8.3.x`, evaluated as its newest
release. Iteration 15 evaluated on 24.0.0 and listed 34 Angular packages as excluded because
they declare `^24.15.0`. The independent review's fixes (two-way Composer conflicts, kept locked copies, installed
optional peers, `$name` overrides, conflict-free plan cover, no Composer overrides, runtime
moves never backward) left these counts unchanged. Raw replay of each regenerated sample
reproduces its companion byte for byte.

### Evaluator 4 (iteration 27, after the planner re-plan)

A Fable planner re-planned vuln-nextjs from the evaluator 3 report and recorded where it still
had to research versions (A18–A25). Evaluator 4 closes those gaps and applies the owner's
compatibility rule. Same command, targets and sources; raw replay of each regenerated sample
reproduces its companion byte for byte.

| Target | Found | Plan | Remaining copies and next steps |
| --- | --- | --- | --- |
| vuln-nextjs (pnpm) | 5 of 5 | 5 actions, 6 covered; `next` 15.0.4 → 15.5.29 (minor) instead of 16.4.x, with 16.4.6 as the full-coverage major | 5, each with a step: `glob` overrides to 14.0.8, `minimatch` to 11.0.10 (11.0.8 is inside GHSA-3924-r96c-gp9w), `postcss` override to 8.5.34 or the `next` 16.3.0 major. Refreshes name `resolves_to` (`sharp` 0.35.6, `cross-spawn` 7.1.2, `dompurify` 3.5.1) |
| Juice Shop (npm) | 38 of 49 | Root: 23 actions, 22 covered; frontend: 3 actions, 2 covered | Root 27 and frontend 6, every one with a step. `express-jwt` moves to 6.1.2 with 7.7.8 as the full-coverage major |
| VulnerableSymfony (Composer) | 23 of 24 | 21 actions, 20 covered, PHP upgrade first; refreshes resolve within Flex `6.4.*` | 4: three `upgrade-blocked` by named Composer conflicts, `symfony/polyfill-intl-idn` refresh |

On the re-plan's own target copy, `zod` is covered as `removed_by_target`, the unexecutable
`rimraf` parent-upgrade is gone, `eslint-config-next` 16.4.5 is evaluated and named as held by
the installed `eslint` 8.48.0 peer, and a preview folder under `.zazzles/runs/` is no longer
scanned.

### Evaluator 5 (iteration 29, after the round-3 re-plan)

The round-3 Fable re-plan of the vuln-nextjs fixed target found A26–A32. Evaluator 5 closes them
and adds the owner's release-age floor. Same command, targets and sources; raw replay of each
regenerated sample reproduces its companion byte for byte.

| Target | Found | Plan | Remaining copies and next steps |
| --- | --- | --- | --- |
| vuln-nextjs (pnpm) | 5 of 5 | 6 actions, 7 covered; the 13.4.19 `next` and `eslint-config-next` moves flagged `refactor_required`, three unmet peers listed | 4: `glob` override to 14.0.7 (14.0.8 is under a day old), `minimatch` to 11.0.10, `postcss` 8.4.14 `becomes` the locked 8.4.31, which gets an override to 8.5.34 or the `next` 16.4.5 parent upgrade (16.3.0 is affected). Release age from the pnpm 11 default |
| Juice Shop (npm) | 38 of 49 | Root: 22 actions, 22 covered, five flagged `refactor_required`; frontend: 3 actions, 2 covered | Root 27 and frontend 6, every one with a step; a `jws` step names the `jsonwebtoken` 9.0.3 refresh in `through`. Release age from the Zazzles floor |
| VulnerableSymfony (Composer) | 23 of 24 | Unchanged | Unchanged; Composer has no release-age floor yet |

`minimatch` keeps its override because every newer `@typescript-eslint/typescript-estree`
release is peer-incompatible with the installed TypeScript 7.0.2, so no ancestor route exists.

## Change log

- 2026-12-12. Audit 19D amends evaluator 11 for Python. The current Python value binds from
  `.python-version`, a lock record or the `requires-python` floor as written. A project on an
  end-of-life, ending or unbound line gets `runtime.projections`, and its plan starts with
  `runtime-upgrade`, with actions only the projection finds appended as `basis: projected`.
  The current assessment is unchanged.
