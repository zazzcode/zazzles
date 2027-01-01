# Code Scan remediation 06 — Strategy cards and target standards

**Initiative:** [Code Scan remediation](index.md) · **Phase:** 2 · **Plan:** [Implementation plan](implementation-plan.md#the-slices)
**Drafted:** 2026-12-31 · **State:** Draft specification (not built) · **Prerequisites:** [Slice 04](04-spec-gate-workflow-and-skills.md)

[Capability](#capability) · [Updates](#updates) · [Scope](#scope) ·
[Acceptance criteria](#acceptance-criteria) · [Incremental tests](#incremental-tests)

## Capability

Align the installed strategy cards (`agent/assets/remediate/references/strategies/`) and starter target-app standards
(`agent/install/standards/`) with phased, unit-level Code Scan remediation so agents repair multiple co-located
findings coherently, systematically confirm or disprove Review findings by tracing code, and cleanly build new Tier 1
shared controls when promoted.

## Updates

### D-1 — Strategy card updates (`agent/assets/remediate/references/strategies/`)
- **Co-located ingress repairs:** Add a short *Composing with other findings on the same ingress* guidance block (in
  `sources.md` and the high-frequency strategy cards: `enforce-the-field-policy`, `bind-values`,
  `build-structure-in-code`, `restrict-destination`, `keep-secrets-out-of-output`, `limit-records-to-the-caller`) so
  when one route combines input validation + injection + logging exposure, the Agent designs **one** ingress validation
  boundary and one route test suite instead of conflicting point patches.
- **Confirming or disproving Review findings:** Each strategy card's *Pattern to check* section defines the exact code
  evidence needed to **confirm** (repair) vs. **disprove** (record `no_change` with a pinning test and negative control)
  when an item enters in Review status — including tracing `unread_call_unresolved` helpers and `storage_origin_unresolved`
  writers.
- **Shared-control creation (`limit-records-to-the-caller`, `enforce-the-field-policy`, `secure-the-setting`):** Add
  guidance for implementing a promoted Tier 1 middleware/helper safely (enumerate every mounted route, explicitly list
  public/exempt routes in the spec, add tests for both protected and exempt callers).

### D-2 — Target-app standards & starter files (`agent/install/`)
- Update starter `.zazzles/specs/README.md` and `.zazzles/specs/specs-index.md` seeded by `agent/install/specs.go` so
  Code Scan remediation specs have a documented flat naming convention (`<unit>-<slug>.md`), `Scan Plan ID` column, and
  explicit point-in-time historical status (`Proposed` | `Approved` | `Implemented`).
- Update starter `.zazzles/standards/project-preferences.md` with a clearly labeled section for **Code Scan standing
  decisions** (e.g., validation library, CORS origin policy, redirect allowlist policy, authz denial status `403`/`404`)
  consistent with `agent/owner-decisions.md`.
- Preserve existing starter-file update rules: installer refreshes managed guides and never overwrites a target team's
  edited standards or existing `specs-index.md` rows.

## Scope

- **In:** Strategy cards under `agent/assets/remediate/references/strategies/`, `agent/assets/remediate/references/sources.md`,
  starter templates in `agent/install/` (`specs.go`, `standards/`), and installer/card-corpus tests.
- **Out:** Adding new Code Scan analyzers or new strategy IDs in `scan/`.

## Acceptance criteria

| # | Criterion | Verification |
|---:|---|---|
| 1 | Every strategy ID emitted by `scan/` still has a matching installed card, and card-corpus tests pass | `go test ./agent/cli -run TestScanCardCorpus` & `go test ./scan/cli -run TestStrategy` |
| 2 | High-frequency strategy cards document both **confirm vs. disprove** Review tracing rules and co-located ingress composition | `TestStrategyCardsReviewAndComposition` |
| 3 | Fresh install seeds `.zazzles/specs/README.md`, `specs-index.md`, and `project-preferences.md` with Code Scan spec & standing-decision sections; refresh never clobbers user-edited files | `TestInstallSpecsAndPreferencesNoClobber` |
| 4 | All updated docs and skill references pass `mdlint` and `docguard` | `go run ./tools/mdlint` & `go test ./tools/docguard/...` |

## Incremental tests

- `go test ./agent/install/... ./agent/cli -run 'TestScanCard|TestStrategy|TestInstall'`
- `go test ./scan/cli -run TestStrategy`
- `go run ./tools/mdlint -all agent/assets`
