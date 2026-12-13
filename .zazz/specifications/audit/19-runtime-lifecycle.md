# Audit 19 — Runtime lifecycle and Python upgrade evaluation

Proposed December 12, 2026. The owner reviews this deliverable through a
draft PR. Keep concurrent work on [reviewer evidence](18-reviewer-evidence.md)
intact. Agree on shared output types through the existing branch diff.

Owner direction, December 12, 2026: integrate Audit 19 into the `agent`
module and do the wiring in this worktree. The remediation Agent consumes
Audit's lifecycle evidence for planning; Audit stays read-only.

## Outcome

A reviewer can answer three questions for Node.js, Python and PHP, even
when there are no package advisories. Which runtimes does the project
declare or use? Which have lost support or are approaching that date?
Would the proposed dependency changes work on the recommended runtime?

Audit supplies read-only, replayable evidence. The remediation agent owns
changes, installation, behavior tests and publication. Lifecycle work never
creates a synthetic advisory, adds to vulnerability counts or proves a
deployment was upgraded.

## Starting points and boundaries

Read [Audit 09](09-candidate-recommendations.md),
[real-target recommendations](10-real-target-recommendations.md),
[Audit rules](../../../docs/audit/rules.md) and
[findings schema](../../../docs/audit/findings-schema.md). Recheck the
live branch before modifying these paths.

- The maintenance path in `audit/cli/freshness.go` currently calls
  `NodeEvidence`. Extend the existing maintenance reporting contract.
- `audit/cli/recommendation_runtime.go` already reads pinned schedules,
  chooses a recommended line and evaluates Node and Composer moves.
  Python currently reports a floor and a recommendation without changing
  the evaluation environment. Preserve the original detector environment.
- Reuse the bounded readers, graph adapters, validated companion, digest,
  query and comparison code. Avoid another resolver or report pipeline.
  Keep public flags, offline replay and existing evidence contracts usable.
  Agent changes are limited to consuming Audit 19 output: intake,
  recommendation evidence, skill references and `docs/agent`. No changes
  to Scan, host workflows, target files or access grants.
  Never execute project configuration, toolchains, plugins or build hooks
  to infer a runtime. No new implicit registry or schedule requests.

## Decisions

### 1. Report lifecycle separately from package findings

Run local, bounded lifecycle discovery at intake for recognized npm, pnpm,
Python and Composer roots. Make a short runtime summary available on a
normal run even without candidate enrichment. Preserve the opt-in network
boundary of `--package-freshness`. With that flag, give Python and PHP the
same detailed declaration table as Node.js. Keep `--remediation-facts`
responsible for registry-backed recommendations and plan impact. With either
option absent, distinguish local evidence from work that was not requested.

Collect literals with file and location, project, environment, role,
declaration, normalized line, binding kind, source and confidence limits.
Use existing discovery rules for nested roots, inheritance and exclusions.
Retain each independently relevant declaration and conflicting evidence.

| Runtime | Sources to exercise |
|---|---|
| Node.js | Existing engines, version files, setup steps and container cases as regression controls |
| Python | `.python-version`, `pyproject.toml` requires-python, supported lock metadata, interpreter markers, setup-python literals and finite matrices, container stages |
| PHP | Composer require.php, config.platform.php including disabled checks, lock platform overrides, version files, setup-php literals and finite matrices, container stages and server vs CLI declarations |

Keep support promises, constraint floors, exact pins, build images, CI
versions and observed interpreter versions distinct for every runtime. An engine range can
admit an EOL release without proving it runs. Preserve exact pins over
floors in their own environment. Report a conflict rather than selecting
the newest declaration. Never infer a PHP minor from a mutable major tag,
an Ubuntu release alone or the auditor's CLI. Preserve explicit uncertainty
for unresolved variables, conflicting markers, unsupported expressions,
absent files and deployment environments with no observations. Document
vendor backports separately when sourced. Do not silently extend upstream
support on the basis of a distribution name.

### 2. Choose and evaluate a maintained line

Use the captured assessment time and the existing recommendation policy.
Expose supported, ending within twelve months, end-of-life and unknown
states, with the source and end date where known. Missing, stale or
unbound evidence must stay visible. A compatible maintained runtime may
stay. An ending line warrants a forward recommendation. For EOL, put a
required runtime prerequisite before package actions. Start with the newest
maintained Node.js LTS line, Python stable line or PHP supported branch at the
assessment time. Step down when locked requirements or the Python projection
block the newer line and record why. Report the smallest compatible maintained
fallback with at least twelve months of security support and its own impact.
Python projects at most three lines. Keep any blockers on its fallback
projection visible. The Agent uses the target by default and needs a recorded
reason to choose the fallback. Never downgrade. Explain an unavailable
destination. Keep a runtime-only result visible with zero affected packages.
Keep an unbound scenario conditional, without asserting an installed upgrade.
[Adaptive runtime target contract](19h-adaptive-runtime-target.md)

For Python, evaluate actual release constraints rather than sampling only
the .0 release of each minor. Reuse the project's PEP 440 and marker
semantics. Account for patch minima, exclusions, upper bounds, compatible
release operators, interpreter implementation, platform, extras and groups.
Report the exact tested patch or a documented range with uncertainty.
Never use an invented patch as proof of installability.

1. Retain the observed graph, environment and current-runtime assessment.
2. Build a separate proposed environment for each applicable target. Update
   version-dependent markers coherently, preserving unrelated fields.
   Re-evaluate project constraints, locked and candidate Requires-Python,
   conditional dependency edges, blockers and newly activated dependencies.
3. Identify incompatible pins, affected files, packages and required
   regeneration steps. Link dependent actions to the runtime prerequisite.
   Keep original advisory IDs and distinguish current compatibility from
   conditional projected coverage.
4. When inputs cannot reconstruct the new graph, retain partial results
   and require fresh resolution and installation. An absent wheel, unknown
   platform, uncertain marker or missing metadata cannot establish success.
   Do not silently drop an affected edge when a marker changes.

### 3. Keep schedules current and replay stable

Use the [Node.js release schedule](https://github.com/nodejs/Release),
[Python version status](https://devguide.python.org/versions/),
[Python release schedules](https://peps.python.org/),
[PHP supported branches](https://www.php.net/supported-versions.php)
and [PHP historical branches](https://www.php.net/eol.php).
Record the source revision or captured digest, retrieval date, covered
lines, release date, active and security end boundaries where published,
date precision and any exceptions. Define the last supported instant
consistently with each source. Preserve month-only precision and provisional
dates. Never silently substitute an exact day.

Provide a deterministic offline validation command or test and document an
explicit maintainer refresh procedure. Flag stale snapshots after a
documented interval (proposed default 90 days), unknown newer lines,
future-dated snapshots, gaps, invalid date order and conflicting rows.
A failed refresh preserves the last known snapshot and exposes its age.
Test new supported Python 3.15 and PHP 8.6 entries against authoritative
sources, including older EOL lines. Validate against the actual source on
the refresh date. The baseline tables may already have changed.

Record schedule identity, applicable evidence and assessment time so a
later binary can reproduce an older result without current network access.
Version any change to evaluation semantics. Support reading older bundles
without inventing missing fields. Distinguish replay from a fresh assessment.
Never treat a schedule-only transition as an application dependency fix.

### 4. Make the evidence usable

In HTML and text, show affected root, environment, declaration source,
current status, end date, suggested line, evaluation runtime, blockers,
and missing evidence. Use the same terms in findings, the digest and the
digest-linked recommendation companion. Make evidence queryable by
project and scope. Show an EOL or unknown runtime when package counts are
zero. Keep runtime maintenance, package deprecation, abandoned packages
and security advisories distinct. Surface limitations and recommendation
availability explicitly, including a skipped or failed provider.

Follow existing schema evolution, sanitization, size limits and stable
ordering. Inventory references must resolve to validated raw evidence.
Name no private targets in committed fixtures. Update the owning Audit
guides and schema documentation alongside implementation.

## Test-first acceptance

Begin each slice with a failing offline fixture. Use a controlled clock,
synthetic projects and local responses. Exercise actual CLI run, saved
bundle validation, replay, HTML, digest, query and comparison paths.

| ID | Case and required result |
|---|---|
| A1 | Node, Python and PHP on EOL lines with zero package findings each expose lifecycle status and evidence. Existing Node freshness still works. |
| A2 | A supported CI line, older declared floor and different final image stay separate. Nested roots and multi-stage builds keep their own provenance. |
| A3 | Missing, indirect, floating, disabled and conflicting bindings stay conditional or unknown. No guessed deployment. |
| A4 | An EOL Python line moves before the first package action. A candidate requiring the newer runtime becomes conditionally eligible. A higher minimum still blocks it. |
| A5 | Patch-only minimum, excluded minor, upper cap, changed marker and extra activate or remove edges as expected. Missing metadata never clears a finding. Owner, 2026-12-13: extras binding is a follow-up; until then an extra edge is `unknown` and never clears a finding. |
| A6 | PHP platform pin and declared range conflict with a proposed line. Report both impact and the server evidence. Existing Composer and Node recommendations retain ordering. |
| A7 | Fixed dates before, on and after support boundaries, including twelve-month and month-only cases, have deterministic outcomes. Test stale, malformed, unknown, newly released and future lines. |
| A8 | Baseline and replay agree after clock advance and schedule replacement. A fresh assessment may differ. Reject a swapped schedule digest or companion. |
| A9 | Both scopes, mixed projects, no enrichment, partial provider failures and pre-change bundles retain their limits. Package counts stay unchanged by lifecycle-only work. |
| A10 | No network in offline tests, no target execution or writes, safe handling of hostile strings, oversized declarations and symlinks. |
| A11 | The Agent's own intake and coverage read lifecycle evidence from Audit 19 bundles, including zero-finding and Python projection bundles. The runtime action comes first, dependent actions stay held until the runtime layer is verified, and an older evaluator recovers offline. |

## Execution prompt and completion

Implement this specification in the assigned Audit feature worktree.
Read repository instructions and reconcile the live reviewer-evidence
changes before editing. Start with the failing controls and schedule
provenance, then local discovery, Python projection, reporting and
Agent intake.
Keep the work in the existing Audit review lane unless the owner directs
otherwise. Preserve concurrent edits. If evidence cannot support a
conclusion, isolate that case and continue independent work. Do not weaken
replay, privacy or existing approval controls.

Run targeted tests, `go test -race ./audit/...`, `go test ./agent/...`,
`go vet ./audit/...`,
`go build ./audit/...`, changed-file formatting and Markdown checks.
Verify schema and historical replay fixtures and inspect representative
rendered reports. Record acceptance evidence and limitations. Obtain
independent standards and correctness review of the final diff, fix
findings and repeat affected checks. Keep any authorized PR in draft.
The owner decides readiness and integration.
