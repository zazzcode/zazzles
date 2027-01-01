# Code Scan remediation 04 — Spec-gate workflow, target specs and skill updates

**Initiative:** [Code Scan remediation](index.md) · **Phase:** 2 · **Plan:** [Implementation plan](implementation-plan.md#the-slices)
**Drafted:** 2026-12-31 · **State:** Draft specification (not built) · **Prerequisites:** [Slice 02](02-work-record-and-cli.md), [Slice 03](03-plan-html-page.md)

[Capability](#capability) · [Skill and template contracts](#skill-and-template-contracts) · [Scope](#scope) ·
[Acceptance criteria](#acceptance-criteria) · [Incremental tests](#incremental-tests)

## Capability

Update the installed Remediation Framework skills (`agent/assets/remediate/`, `agent/assets/zazzles-spec-builder/`) and
installer (`agent/install/`) so any coding agent executing Code Scan remediation:

1. Reads the plan via `remediate scan-plan show` / `validate` (never parses HTML).
2. Writes a 1-page target-app specification directly under `.zazzles/specs/` (indexed in `.zazzles/specs/specs-index.md`)
   with the required **Decisions needed** and **Finding & Review disposition** sections.
3. Enforces the uniform **2 stacked PRs** gate in v1 (Spec PR → wait for owner approval → stacked Fix PR, no force-push).
4. **Updates `remediation-work.json` and `remediation-plan.html` via `remediate scan-plan update` at every lifecycle
   transition.**

## Skill and template contracts

### D-1 — Target-app spec template (`.zazzles/specs/` + `.zazzles/specs/specs-index.md`)
- File placement: flat under `.zazzles/specs/<unit-slug>.md` (no nested `code-scan/` subfolder), registered with a row
  in `.zazzles/specs/specs-index.md` (`ID`, `Unit`, `Scan Plan ID`, `Status: Proposed | Approved | Implemented`).
- Header explicitly states: *"Point-in-time Code Scan remediation specification (historical record; not maintained as
  living documentation after merge)."*
- Mandatory sections (≤1 page):
  1. **Decisions needed from owner** (numbered list, or `None`).
  2. **Scope and callers** (ingress contract & authz boundary; for Tier 1 middleware/shared code, full **Caller & reach
     inventory**: traced routes, registered-but-untraced routes found by tracing registrations, and non-HTTP callers).
  3. **Finding & Review disposition table** (`ID`, `Kind`, `Location`, `Disposition: Repair | No change | Defer`, `Notes`).
     Every finding and Review item in the unit MUST appear in this table.
  4. **Repairs, user-visible behavior changes, and tests** (failing test before repair; pinning test for `No change`).
- **Private-store override:** When the target's `.zazzles/standards/project-preferences.md` configures a private spec
  store outside Git ([before a change](../../../../docs/remediation/shared/before-a-change.md#write-a-design-for-a-large-change)),
  write the spec to that private store instead of opening a spec-only PR in Git, and still wait for owner approval
  before opening the Fix PR.

### D-2 — Uniform 2-PR gate and iteration rules
- Step 1 (Select): validate plan & checkout staleness (`remediate scan-plan validate`), mark chosen units selected.
- Step 2 (Spec PR): trace every finding and Review item in code, write `.zazzles/specs/<unit-slug>.md` + update
  `specs-index.md`, open the Spec PR (Markdown only), and stop — **do not edit application code before owner approval**.
  Write specs for all chosen independent units in the batch so the owner can review them together.
- Step 3 (Iterate): on owner comments, commit spec updates (never force-push). If the owner marks an item `Defer`,
  update the Disposition table and exclude it from the Fix PR.
- Step 4 (Fix PR): once the owner approves a unit's spec, branch the Fix PR on top of the Spec PR branch (or on the
  integration branch if the Spec PR already merged), implement only `Repair` items (one commit per repair) + pinning
  tests for `No change` items, run independent review & behavioral verification, and open the Fix PR as a draft.
- Review-only ("Look closer") units: if tracing finds no defect, record `no_change` in the spec/work record and open no
  Fix PR.

### D-3 — Mandatory agent status updates at every transition
The installed `remediate` skill (`SKILL.md`, `references/sources.md`, and new/updated `references/scan-plan.md`) MUST
require calling `remediate scan-plan update` at every state boundary:

| Workflow moment | Required CLI update |
|---|---|
| Units selected from owner prompt | Mark `selected=true` on chosen units |
| Spec PR opened or revised | Set `spec.{path, pr_number, pr_url, state="awaiting_approval"}`, sync `decisions[]` from **Decisions needed**, sync `dispositions[]` |
| Owner answers decisions / approves spec | Record decision answers (`unit` or `project-preferences.md`), update any `defer` dispositions, set `spec.state="approved"` (or `"merged"`) |
| Fix PR opened / tests finish | Set `fix.{pr_number, pr_url, state="open"|"ready", tests="passed"|"failed"}` |
| Unit deferred / nothing to fix | Set `spec.state` + `fix.state="not_made"` with reason note (or `no_change` dispositions) |

## Scope

- **In:** `agent/assets/remediate/SKILL.md`, `agent/assets/remediate/references/sources.md`,
  `agent/assets/remediate/references/scan-plan.md` *(new)*, `agent/assets/zazzles-spec-builder/SKILL.md`,
  `agent/install/` starter/refresh assets and tests.
- **Out:** Wave rescan orchestration & promoted shared-control workflow (Slice 05), strategy card edits (Slice 06).

## Acceptance criteria

| # | Criterion | Verification |
|---:|---|---|
| 1 | Fresh install and refresh via `agent/install` install the updated `remediate` and `zazzles-spec-builder` skills with `.zazzles/specs/` + `specs-index.md` guidance | `TestInstallAndRefreshScanPlanSkills` |
| 2 | Installed guidance contains every required rule: flat `.zazzles/specs/`, `Decisions needed` + Disposition table, uniform 2-PR gate, wait for owner approval, private-store override, no force-push, and mandatory `remediate scan-plan update` at all 5 lifecycle moments | `TestScanPlanSkillMandatoryRules` |
| 3 | Installed guidance stays within skill length/authoring standards ([remediation-skill-authoring.md](../../../standards/remediation-skill-authoring.md)) | `TestSkillAuthoringLimits` + `mdlint` |
| 4 | A dry-run script executing the documented CLI sequence from a spec PR through owner defer + fix PR passes `remediate scan-plan validate` and produces a Stage 2 HTML page matching the mockup's states | `TestDocumentedSpecGateCLIWalkthrough` |

## Incremental tests

- `go test ./agent/install/... ./agent/cli -run 'Test.*ScanPlan|TestInstall'`
- `go run ./tools/mdlint -all agent/assets`
