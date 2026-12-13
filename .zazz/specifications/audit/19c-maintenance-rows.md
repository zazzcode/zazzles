# Audit 19C — Maintenance runtime rows

Size: small. Depends on 19B.

## 0. Capability

With `--package-freshness`, Python and PHP projects get the same maintenance runtime table as
Node.js. Node rows use the bundle snapshot and the `ending` status.

## 1. Required reading

19B §4; `audit/cli/freshness.go`; `audit/internal/freshness/runtime.go`;
`audit/internal/report/maintenance.go`; `audit/cli/replay.go:25-61`; the findings schema section
"Runtime and package maintenance".

## 2. Invariants

1. Package rows, registry requests and the `--package-freshness-include` rule are unchanged. A
   Python-only or PHP-only target makes no network request.
2. **Named byte changes.**
   - Maintenance runtime rows: `status` gains `ending`, and Node rows' `source` becomes the 19A
     Node source URL.
   - Python and PHP projects gain `maintenance`.

   Goldens that move:
   - the freshness fixtures in `audit/cli/freshness_test.go`;
   - `TestNodeLifecycle`'s 22.x rows (`supported` → `ending`);
   - `audit/testdata/enrich/vuln-nextjs.enriched.*`, only if they carry maintenance.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/cli/freshness.go` | Modified | Python and PHP projects; pass the bundle snapshot to `NodeEvidence` |
| `audit/internal/freshness/runtime.go` | Modified | `ending` |
| `audit/internal/model/maintenance.go`, `audit/internal/report/maintenance.go` | Modified | Doc comment; `ending` in validation and labels |
| Findings schema and mirror; `docs/audit/{rules,findings-schema}.md` | Modified | Terms |

## 4. Contract

Python and PHP projects get a `maintenance` object:

- `as_of`;
- `packages: []`;
- `notice: "Package freshness covers npm and pnpm."`;
- `runtime` rows with the Node row fields.

The `runtime` rows come from the project's `direct` declarations in its own directory and in its
`.github/workflows` (the Node scope). They follow `NodeEvidence` source order: manifest, version
files, Dockerfile, workflows. The table stays project-local; the repository-wide inventory is
`findings.runtimes`. On replay, Node rows use the saved snapshot. Measured releases
(`observed:*`, 19B §4.6) are not maintenance rows; they stay in `findings.runtimes` and the
baseline's `observed[]` (19E). The Agent passes `maintenance` through unread
(`agent/internal/intake/associations.go`, `Strategy.Maintenance`), so the new Python and PHP
objects need no Agent change.

## 5. Acceptance criteria

1. **Python and PHP rows (A1).** `eol-python` and `eol-php` with `--package-freshness` give the
   keyed rows, and refusing transports see no request. Test:
   `TestMaintenanceRuntimeRowsPythonPHP`.
2. **Node regression.** `TestNodeLifecycle` passes with only the 22.x rows `ending`, and
   `TestFreshnessRunReplay` passes on the saved snapshot. Tests: existing.
3. **Validation.** `ending` is accepted and an unknown status is rejected. Test:
   `TestValidMaintenanceEnding`.

TDD entry: `TestMaintenanceRuntimeRowsPythonPHP/python`.

## Change log

- 2026-12-12. Owner direction (plan decision 18): measured releases stay out of maintenance
  rows, the Agent's pass-through of `maintenance` is recorded, and the gate is the plan's full
  `go test ./agent/... -count=1`.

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
