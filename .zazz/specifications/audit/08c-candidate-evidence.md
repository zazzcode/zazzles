# Dependency Audit 08C candidate and coverage evidence

Draft for Deliverable Owner discussion, 2026-12-05. The third contract of the
[08 milestone](08-remediation-facts.md#dependency-reporting-milestone) shares its draft PR into `stage`.

## 0. Capability

With `--remediation-facts`, audit reports evidence for candidate changes that can clear
affected npm and pnpm copies, including which copies each change covers. An additional
`--inspect-artifacts` opt-in allows checking the published contents of bundled copies.

## 1. Required reading

- [08A](08a-run-record-and-totals.md#4-decisions) and [08B](08b-installed-copies.md#4-decisions)
  for persistence, effective options and copy evidence.
- [02 §4](02-enrichment.md#4-decisions) for offline, cache and public package metadata.
- [Audit network design](../../architecture/sca-design.md#network) and
  [standards](08a-run-record-and-totals.md#1-required-reading).
- Inspect `audit/internal/freshness/{registry,registry_config}.go`,
  `audit/internal/parse/npm/range.go`, and the 08B companion and replay paths.

## 2. Invariants

1. Evaluate recorded inputs deterministically. Apply existing public registry eligibility and
   cache rules. Replay and offline mode make no metadata or archive requests.
2. A candidate is a static assessment. Application compatibility, package-manager resolution
   outcomes and verification belong to the remediation workflow.
3. Missing evidence and bounded searches yield explicit unknowns. Record every affected copy
   that the evidence leaves unresolved. Separate advisory totals and failure gates from candidate
   coverage.

## 3. Scope and review shape

| Path | Change | Purpose |
| --- | --- | --- |
| `audit/internal/facts/` | Add | Evaluate ranges, mechanisms, ordered candidate evidence and exactly which copies a change covers. |
| `audit/internal/freshness/` | Modify and add | Reuse eligible public npm lookups and cache, extend saved release data, and inspect verified archives as bytes. |
| `audit/cli/`, `audit/internal/model/`, `audit/internal/report/` | Modify | Save opt-ins, snapshots and companion sections, and render the same candidate groups. |
| `audit/testdata/facts/` | Add | Frozen metadata and bundled-artifact controls with fictional names. |
| `docs/audit/{findings-schema,rules,how-it-works}.md`, `.zazz/architecture/sca-design.md` | Modify | Document evidence, network boundaries, flags and the interpretation of candidates. |

Code lives in `audit/`. Agent intake changes and automatic execution of candidate changes
are outside this milestone.

## 4. Decisions

### D-1 Requests and replay

Expose `--remediation-facts` on `run`, external-file `ingest` and raw-backed `enrich`.
`--inspect-artifacts` requires it. Both default to false. Record explicit flag values in
the applicable 08A options. Use the existing public registry client and validated package
identities only where captured lockfile and registry-configuration evidence establishes
public provenance for the specific copy or route. A public copy does not confer eligibility
on a private or unproven copy of the same name and version. Save the eligibility outcome and
reason, without saving registry configuration, credentials or custom URLs. Raw-backed
`enrich` uses those recorded decisions. If an additional package has no evidenced eligible
source, its metadata stays unknown.

Record the exact normalized candidate inputs used, with retrieval dates and field presence,
as digest-bound raw evidence at `raw/remediation-inputs.json`. Retain candidate cache
entries separately from freshness-only data within a versioned cache representation. Missing,
incomplete and expired candidate entries yield unknown when no fresh evidence is available.
In particular, a freshness-only entry cannot establish that a release has an empty dependency
list. `--offline` uses only eligible cached evidence valid at the current step. Raw replay
uses the saved historical inputs and ignores the current cache and time. The original
package freshness behavior remains in force.

Raw-backed enrichment republishes candidate results and part statuses for the current step.
A step that omits the opt-in refreshes advisory evidence, retains the local copy part and
removes former candidate results and their raw evidence in the same publish operation.
Explicitly requesting candidate recomputation without raw copy inputs returns a missing-evidence
error before rewriting the bundle. A findings-only advisory refresh keeps advisory totals and
removes stale remediation references and companions if the inputs needed to reassess them are
absent. Use [08B publication and replay](08b-installed-copies.md#d-1-companion-and-completeness)
for all replacements, including rollback behavior.

### D-2 Actions, outcomes and candidate ledger

For each affected copy, evaluate each selecting edge and its routes from controlling
manifests in the full 08B graph. Use one supported semver interpretation for advisory and
dependency constraints. Missing or unrecognized declarations yield unknown. An empty
advisory range cannot prove clearance. For a specific candidate action, a conclusive
`clears` result requires supported evidence excluding every relevant affected range or
proving removal across all applicable routes. A release can add or retain an alternate
dependency route. Evidence of removal requires complete relevant dependency, bundle,
peer and override evidence and a bounded traversal that completed. The shared consumer
contract records an `action`, `change_size` and `status` independently.

| `action` | Meaning |
| --- | --- |
| `range-refresh` | A permitted version clears the affected copy within the applicable range or override. |
| `direct-upgrade` | Upgrade the affected package itself when the application's manifest declares it and that declaration must change. |
| `parent-upgrade` | Upgrade the package that immediately depends on the affected copy. |
| `ancestor-upgrade` | Upgrade a package farther up the dependency chain to clear the affected copy. |
| `bundle-owner-upgrade` | Upgrade the package whose published archive contains the affected copy. |

`change_size` is `patch`, `minor`, or `major` for the package being changed. A
`0.x` minor counts as major. Preserve `manifest_edit` when established. A candidate
has status `candidate-found` when a concrete version has evidence of clearance for
the assessed action. Use `none-available` for a conclusive exhaustion of eligible
releases and `unknown` when evidence or a limit prevents a conclusion. Omit the action
and change size if the audit cannot establish those fields.

When a complete evaluation finds no clearing release, the audit reports `none-available`
and the supporting evidence. The remediation agent owns the follow-up decision, including
workarounds, application changes and package replacement.

Prioritize a refresh within the current ranges when it clears the copy. For a pinned or bundled
subdependency requiring a version bump, prefer the smallest evidenced upgrade to an upstream
package the application already declares. Report the exact parent or ancestor that must move
and the affected copies it covers. Keep conclusions per edge where the results differ. A
complete reachable graph may support a conclusive assessment under the
recorded candidate action and documented assumptions. Highest-admitted-version simulation
is an optional explanatory basis for multi-hop hypotheses. If the simulation is the only
evidence of clearance, the result remains `unknown` and the copy stays outside group
coverage. Keep hypothetical resolution distinct from the package manager's preview.

For each package to change, evaluate eligible stable releases in the recorded snapshot
above the installed version in ascending order. Record version, candidate result
(`clears`, `rejected` or `unknown`), reason and source evidence until the first conclusively
clearing candidate for the assessed copy or a bound. An earlier unknown leaves the minimum
unknown even if a later candidate is known to clear. Report `none-available` only after
exhausting the eligible releases for that action in a complete snapshot with conclusive
rejections throughout. Emit the evidenced release, change size, manifest edit status,
runtime and peer requirements when available.

### D-3 Published bundles

Without verified artifact evidence, a bundled child's candidate state is `unknown` with
`bundle_unverified`. A metadata change to a declaration can coexist with old code in the archive.
With the opt-in, fetch only canonical HTTPS public registry URLs for the eligible package and
release, using the shared no-redirect client. Require a matching published SHA-512, SHA-384
or SHA-256 integrity digest before trusting any result. Inspect the archive as data. Use
regular package manifest entries with safe paths. Require an unambiguous mapping of child
name, version and package path. Invalid integrity, ambiguous entries, unsupported layouts
and exceeded limits yield an explicit unknown. Claim a bundled child is absent only when
the accepted layout was checked to completion. Persist only validated package identities,
versions, archive-relative paths and inspection outcomes bound to the archive integrity.
Tests use local transport stubs with synthetic archives.

### D-4 Groups and presentation

A group identifies a single concrete change by project, ecosystem, package to change, installed
location, action and candidate target. Include a stable ID, change size, scope, assessment
basis, covered copy locations and uncovered affected copies for the same records. Include a
copy in a group's coverage only when that exact target has evidence for it. Order groups by
strongest covered advisory band, then best covered library rank, then ID. The companion file,
HTML and summary share those results and show missing and unknown evidence.

## 5. Implementation rules

Follow [08A §5](08a-run-record-and-totals.md#5-implementation-rules). Use the following
starting ceilings. Apply per-step budgets across candidate requests and inspections in
stable project, package and release order. Enforce byte ceilings while reading and return
reasoned unknowns for evidence that the limit prevents the audit from considering.

| Limit | Ceiling |
| --- | --- |
| Candidate registry metadata | 100 package lookups per step, 48 MiB per decoded response and 128 MiB total decoded data read |
| Saved normalized candidate inputs | 32 MiB per evidence file |
| Release search | 500 releases or alternative release visits per candidate ledger |
| Bundled artifact inspections | 50 per step, 16 MiB compressed per archive and 128 MiB compressed in total |
| Archive traversal | 128 MiB decompressed per archive, 512 MiB in total, 20,000 entries per archive and 1 MiB per package manifest |

Preserve the 08B companion limit. If adding candidate details would exceed it, retain the
local copy companion and mark the candidate part partial with reason `companion_limit`.
Measure package count, elapsed time and output size at pilot scale using cached inputs.
Use a benchmark or repeatable measurement for elapsed time and fixture assertions for the
resource ceilings.

## 6. Acceptance criteria

| ID | Passing behavior | Verification |
| --- | --- | --- |
| AC-1 | For a fictional narrowed dependency range, ascending releases reject the pinned versions and identify the first clearing release. Unreadable evidence or a search bound yields unknown. Exhausting a complete snapshot with conclusive rejections yields no candidate. An earlier unknown suppresses a minimum. The output records action, change size and status independently. | `TestCandidateLedger` |
| AC-2 | Metadata alone leaves a bundle unknown. With a valid archive, an old bundled child rejects the candidate and a verified fixed child clears it. Failed integrity, unsafe or ambiguous paths, and all archive ceilings yield unknown. A cached repeat makes no archive request. | `TestBundledCandidateEvidence`, `TestCandidateLimits` |
| AC-3 | A parent release clears exactly two evidenced records in one group. A different target has distinct coverage and identity. An alternate or newly introduced route that remains vulnerable, an unresolved route, and a copy supported only by the highest-admitted-version heuristic stay outside the group coverage. | `TestCandidateGroups` |
| AC-4 | With the feature disabled, no candidate request runs. Enabled results are byte-identical for the same inputs. Offline and raw replay make zero requests. A private or unproven copy remains unknown even with an eligible public copy with the same name and version. Freshness-only cache entries and missing metadata fields yield unknown when evidence is unavailable. | `TestCandidateReplayAndNetwork`, `TestCandidateCacheEvidence` |
| AC-5 | HTML and summary present identical group order, action, coverage and unknown reasons. Repository advisory totals and gates agree with the same audit without the opt-ins. Findings-only refresh clears stale references atomically, and legacy raw-backed enrichment uses an explicit missing eligibility reason. | `TestCandidateReports`, `TestCandidateEnrichInputs` |
| AC-6 | A complete candidate search with no clearing release renders `none-available` and the search reason. The audit emits no workaround or replacement recommendation. | `TestNoCandidateOutcome` |
| AC-7 | When an eligible declared parent upgrade clears a pinned subdependency, the audit leads with that parent action. A separate case with a clearing version inside the current ranges leads with a refresh. Both identify the specific copies covered. | `TestPreferDeclaredParentUpgrade` |

## 7. Test strategy

Extend the fictional parent-chain fixture used in 08B with frozen releases and bounded
archives. Compare the reported candidate ledger and coverage with checked-in expected values
independent of the resolver. Include a no-candidate case, a vulnerable direct dependency,
an override, a version that still bundles an affected child, and multiple parents or edges.
Exercise offline and public-source eligibility with a request-counting transport.

## 8. TDD and execution sequence

Start with `TestCandidateLedger` and agree on version and range evidence, per-edge results,
and the coverage join. Separate the bounded registry and archive evidence readers from the
pure candidate evaluation with stable file ownership. Test the archive reader with stubs
before integrating it. Wire the opt-ins, replay and reporting, then run the pilot-scale
measurement and document the evidence available to the consumer.

## 9. Definition of done

- [ ] Named tests, offline and replay checks and [08A verification](08a-run-record-and-totals.md#9-definition-of-done) pass.
- [ ] Record pilot-scale runtime, artifact size, archive limits and a group coverage comparison.
- [ ] Complete the milestone PR review of the schema, unknown reasons and report examples.

## 10. Open questions

- The Deliverable Owner chose the action, change size and status fields in this contract.
- Confirm whether pilot-scale measurements warrant changes to the starting ceilings before
  publishing. The Deliverable Owner approved archive verification behind a separate opt-in.

## 11. Run log protocol

Use the `08C` section of the shared [08A run log](08a-run-record-and-totals.md#11-run-log-protocol).

## 12. Agent implementation prompt

> After 08B passes and implementation is authorized, implement 08C in `audit-improvments`.
> Read the required references. Start with the ledger fixture and use the shared run log.
> Work through copy coverage, archive evidence, network-free replay and presentation, and
> review the full milestone in the same draft PR into `stage`.

## 13. Implementation and review change log

- 2026-12-05 independent specification review clarified conclusive and heuristic coverage,
  cache provenance, replay data, archive validation and measurable resource ceilings.
- 2026-12-05 Deliverable Owner adopted separate action, change size and candidate status fields in §4.
- 2026-12-05 Deliverable Owner assigned workaround and replacement decisions to the
  remediation agent when no clearing release exists.
- 2026-12-05 Deliverable Owner chose an upgrade of an existing upstream dependency when
  a pinned subdependency requires a version bump and the upgrade clears the affected copies.
