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
  version. A recommended release therefore never raises the project's declared runtime floor.
  Raising the floor is a separate migration decision.
- **Bounds sized for real graphs.** 200,000 visits per controller search, and 2,000 metadata
  lookups and 1 GiB of metadata per run. The search stays bounded and raw replay stays exact.

## Scope

| Path | Change |
| --- | --- |
| `audit/internal/parse/npm/`, `audit/internal/parse/pnpm/` | Default-registry provenance and tests. |
| `audit/internal/parse/composer/copy_graph.go`, `audit/cli/recommendation_node_platform.go` | Declared runtime floor. |
| `audit/internal/facts/`, `audit/internal/freshness/` | Search and metadata bounds; registry-configuration gate tests. |
| `audit/testdata/` | Regenerated goldens. |
| `docs/audit/`, `docs/samples/dependency-audit/` | Rules, schema notes and regenerated real-target samples. |

## Acceptance

| Criterion | Evidence |
| --- | --- |
| Provenance | Unit tests cover npm without `resolved`, pnpm integrity-only, private and scope registries in `.npmrc` and `pnpm-workspace.yaml`, bundled, git, directory and private-tarball copies. |
| Runtime binding | Unit tests cover the Node and PHP floors and extension binding. |
| Real targets | On Juice Shop `bbcf269`, vuln-nextjs `335a717` and VulnerableSymfony `086f81f`, each recommendation names exact target versions, or names a specific remaining reason that a planner can act on without version research. Before and after counts of recommendation status, coverage and reasons are recorded below. |
| Regression | `go test -count=1 ./audit/...`, `go vet ./audit/...` and Markdown lint pass. Raw replay reproduces each regenerated sample companion byte for byte. |

## Results

Recorded as iterations complete.
