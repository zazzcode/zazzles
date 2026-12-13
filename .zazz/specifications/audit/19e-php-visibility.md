# Audit 19E — PHP visibility and ordering controls

Size: small. Depends on 19B.

## 0. Capability

- PHP baselines stay visible when the platform is disabled or declarations conflict.
- Supplied server evidence is linked with lifecycle status.
- Node and Composer recommendation ordering is proven unchanged.

## 1. Required reading

19B §4.1 and §4.3; `audit/cli/recommendation_runtime.go:141-163, 282-316`;
`audit/internal/parse/composer/copy_graph.go:275-299`; `audit/cli/platform.go:26-73`.

## 2. Invariants

1. Composer eligibility (including `disabled` → `runtime_incompatible`) and binding precedence are
   unchanged.
2. **Named byte changes (evaluator 11).**
   - The PHP `runtime` is present for a disabled platform, with `current_status: unknown` and
     `current_source: platform-disabled`.
   - New fields `conflicts[]` and `observed[]`.
   - Node and Composer actions, impact and next steps equal the slice base apart from the 19A
     fields.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/cli/recommendation_runtime.go` | Modified | Disabled baseline, conflicts, observed |
| `audit/internal/facts/candidate_types.go`, `audit/internal/model/remediation.go`, remediation schema and mirror | Modified | Fields |
| `audit/testdata/runtime/php-conflict/**` with local Packagist responses | New | Fixture and key |
| `audit/testdata/runtime/node-ordering/**` with local npm registry responses | New | Synthetic Node ordering control (AC 3) |
| `docs/audit/{rules,findings-schema}.md` | Modified | Terms |

## 4. Contract

- `conflicts[]` holds `{environment, declarations[], lines[]}` from 19B summary rows with
  `conflict`.
- `observed[]` holds `{environment, php, line, status, end}` from `php_runtime_evidence` rows. A
  server and a CLI version in different environments are listed, never treated as a conflict.
- Impact keeps the `composer.json` range and the `config.platform` pin.

## 5. Acceptance criteria

1. **Conflict and server evidence (A6).** The `runtime/php-conflict` fixture:
   - `require.php` `>=8.1 <8.3`;
   - `config.platform.php` 8.1.27;
   - lock `platform-overrides.php` 8.2.0;
   - evidence `production` 8.2.10 and `cli` 8.1.2;
   - a fix requiring `^8.2`.

   Expected:
   - The baseline's current is 8.1.27 (`platform`), `eol`; the recommended line is `8.3.x`.
   - Impact lists `composer.json` and the pin.
   - `conflicts[]` names the pin and the override.
   - `observed[]` lists both environments.
   - `runtime-upgrade` comes first.

   Test: `TestPHPRuntimeConflictImpact`.
2. **Disabled (A3).** `config.platform.php: false` gives the visible baseline with unchanged
   eligibility. Test: `TestPHPRuntimeDisabledVisible`.
3. **Ordering controls (A6).** For `vuln-nextjs`, `vuln-symfony` and the synthetic
   `audit/testdata/runtime/node-ordering`, the actions, impact and steps equal the slice base
   apart from the 19A fields. `node-ordering` is an npm project with engines `>=18` and `.nvmrc`
   18.19.0; affected `zz-server` 1.0.0 has its fix 2.0.0 declaring `engines.node >=20`.
   `TestComposerRuntimeBaselineEvaluatesOnRecommendedAndReplays` also passes. Test:
   `TestRuntimeOrderingUnchanged`.

TDD entry: `TestPHPRuntimeDisabledVisible`.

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

A slice is done when its ACs are recorded, its golden diffs are logged, the gates are green and
the docs are updated.
