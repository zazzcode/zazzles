# Audit comparison capture for Python pins

## Scope and decision

[Issue #149](https://github.com/zazzcode/zazzles/issues/149) corrects the inventory in
[Audit 15, Binding two states](15-bundle-comparison.md#binding-two-states). Python discovery
and detector inputs use project-relative names. The comparison reader opens files under
the audit target, so `captureRoles` must join the owner directory exactly once. Preserve
detector paths, scopes, role names, schema, replay and runs without comparison capture.

Keep this fix in one draft PR against `stage`, which includes
[Audit 19H](19h-adaptive-runtime-target.md) from [PR #159](https://github.com/zazzcode/zazzles/pull/159).
The multi-project fixture tests the corrected path. Limit edits to this contract,
`audit/cli/compare_capture.go`, its new `compare_python_test.go`, the detector stub in
`python_test.go`, the expected path in `runtime_copier_test.go`, the opt-in
inventory in `run.go`, graph reuse in `audit/internal/run/python.go` and the
[Audit capture guide](../../../docs/audit/query.md#capture-context).

## Acceptance and offline tests

1. `TestComparisonPythonPins` checks that a nested project's only `pins` row is
   `services/api/requirements.txt`, present with the original byte count and SHA-256.
   A different root file gets its own row and cannot affect the nested digest.
2. The same test covers `requirements/base.txt` and the existing `uv.lock` pins role.
   The pass name stays project-relative. `TestComparisonContextRolesUnchanged` verifies
   the mixed-project role inventory with the corrected path.
3. A stubbed detector changing only the nested file must set `observed.inputs_stable`
   to false and preserve the initial digest. Unchanged fixtures must report true.
4. `TestComparisonPythonSources` verifies the initial digests of local includes and
   constraints read through selected requirements files. A change to either during a
   production scan must invalidate stability, including a dev-named include. Preserve
   the same detector passes and typed pins. Exclude unrelated dev files and deduplicate
   repeated paths. Reuse the bounded project-confined reader for opt-in capture only.
5. `TestComparisonPythonSourceStates` checks absent and unsupported local constraint
   targets, a missing file appearing during capture and rejected paths outside the project.
   A planned include through a symlinked directory cannot supply a digest.

## Agent implementation rules and completion

Read the linked sections and verify [standards](../../standards/index.yaml) for
[Go structure §§4–7](../../standards/code-structure.md#4-anti-slop-rules),
[testing §§1–3](../../standards/testing.md#1-principles),
[spec scope](../../standards/spec-hygiene.md#scope-and-exclusions-are-explicit) and
[links](../../standards/docs-hygiene.md#cross-document-linking). No open questions.
Stop for a scope change, missing fixtures or repeated unexplained failures.

**Implementation prompt.** From the assigned repository root, reproduce the criteria
with failing offline CLI tests, correct capture, then run the focused tests and
[Audit checks](../../../docs/contributing.md#verification). The contributor records
results for the lead's local run log. The lead integrates in the assigned checkout,
checks the diff against `stage` and arranges independent verification before publishing.
Done requires all criteria, green checks, a scoped diff and review evidence. Human merge only.

## Implementation and review change log

2026-12-13. The follow-up reproduction for Audit 15 exposed unobserved constraints
and includes filtered out as standalone roots. Scope and criteria 4–5 extend the
offline regression to files read through a selected root.
