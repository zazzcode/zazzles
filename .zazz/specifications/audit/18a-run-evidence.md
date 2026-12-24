# Audit 18A — Run evidence companion

Slice A of the [reviewer evidence plan](18-reviewer-evidence.md). Branch
`audit-improvements-again`, one draft PR into `stage` shared with
[18B](18b-comparison-evidence.md). Size: medium.

## 0. Capability

Every saved bundle answers three questions in one place:

- What is exposed, in which labelled unit and scope?
- Which sources support it, and in what state?
- Where do sources disagree, and which evidence does Audit not observe?

That includes a workspace member lock Audit did not audit. Audit builds `evidence.json`
(`zazzles.audit.evidence/v1`) from the validated bundle. `run`, `ingest`, `enrich` and `report`
write it.

`audit query evidence` rebuilds it. `--link DIR` links separately audited member bundles by lock
digest. `report.html` and `summary.md` render the same facts. No existing JSON output changes,
with one exception: `raw/run.json` gains an `excluded_locks` entry when discovery excludes a
member lock, and a project's `manifest_drift` when its manifests declare names its lock lacks.

## 1. Required reading

- [Reviewer evidence plan](18-reviewer-evidence.md), all sections.
- [Counting unit](13-agent-ready-output/README.md#4-the-counting-unit),
  [output contract](13-agent-ready-output/README.md#3-output-contract-files-per-run) and
  [13.09 document order and `summary.md`](13-agent-ready-output/09-decision-first-report.md#report-document-order).
- [08A units](08a-run-record-and-totals.md), [08B copies](08b-installed-copies.md),
  [02 source statuses](02-enrichment.md), [16 member lockfiles](16-member-lockfiles.md),
  [17 optional peers](17-optional-peers.md).
- User pages: [query](../../../docs/audit/query.md#summary),
  [data formats](../../../docs/audit/findings-schema.md#run-provenance),
  [rules](../../../docs/audit/rules.md#projects-and-workspaces).
- Code to trace:

  | Area | Code |
  | --- | --- |
  | Totals | `model.Totals` and `model.Count` (`audit/internal/model/totals.go`). Record scope is in `model/scope.go`. |
  | Copies | `facts.Copy`, `Edge`, `Route` and `Node` (`audit/internal/facts/copies.go`, `graph.go`) |
  | Native counts | `queryUnits` and `nativeCount` (`audit/cli/query_copies.go`) |
  | OSV ranges | `candidateSearch.osvInterval` and its version policy (`audit/internal/facts/candidate_advisories.go`) |
  | Source status | `SourceStatus` (`audit/internal/model/enrichment.go`) |
  | Manifest | `manifest`, `passRun` and `RunCache` (`audit/cli/manifest.go`, `audit/internal/model/run_record.go`) |
  | Failure reasons | `run/detect.go` (`memberLockfile`), `run/exec.go`, `run/tools.go`, `cli/run.go` |
  | Output | `managed`, `publish` and the publish name lists (`audit/cli/output.go`, `manifest.go`, `enrich.go`) |
  | Query and report | `queryBundle.validate` (`audit/cli/query_release.go`). The report is `report.html`, `html.go` and `summary.go` (`fittedSummary`). |
  | Runtime | `RecommendationRuntimeOption` and `RuntimeBaseline` (`audit/internal/facts/`), and `RunRuntime` |

- Standards: [spec hygiene](../../standards/spec-hygiene.md),
  [code structure §6](../../standards/code-structure.md#6-determinism),
  [testing](../../standards/testing.md), [verification](../../../docs/contributing.md#verification).

## 2. Invariants

1. **Existing outputs keep their bytes.** `findings.json`, `remediation.json`, `digest.md`,
   `dependencies.jsonl`, every `raw/**` file and every `audit compare` output are byte-identical to
   the base for the same inputs. The one exception is two optional `run.json` entries, each
   written only when non-empty: `excluded_locks`, when a member lock is excluded, and a project's
   `manifest_drift`. Exit codes are unchanged, and `RunPhases` is unchanged.
2. **A pure function of the bundle.** `evidence.json` depends on the validated bundle only. It
   never reads the target, cache, clock or network, and a relocated bundle rebuilds to the same
   bytes. `--link` output is printed only and never written into a bundle.
3. **No zero from a failed source.** A source that did not complete never yields a `0`. The counts
   it would support are `null` with a reason, and totals name the projects they cover.
4. **Units stay separate.** No figure adds two units, or counts from two bundles, together.
5. **Views do not compute.** Every value the report or `summary.md` shows comes from the evidence
   struct.
6. **No disclosure.** Exported text goes through the existing sanitizers. Local absolute paths,
   credentials and response bodies never appear. Member paths are target-relative.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/evidence/*.go` and tests | New | Types, builder, classifiers, linking, order, caps |
| `audit/internal/facts/candidate_advisories.go` | Modified | Export a read-only range classifier that shares `osvInterval`'s version policy. Copy decisions are unchanged. |
| `audit/internal/run/detect.go` and its types | Modified | Return each excluded member lock as a structured record (owner, member, path) alongside the existing limit text |
| `audit/cli/{output,manifest,run,ingest,enrich,report,query,query_views,query_release}.go` and `audit/cli/*_test.go` | Modified | Manifest `excluded_locks` (size, SHA-256, `declared_not_locked`) and per-project `manifest_drift`, captured through the bounded, root-confined readers. Write `evidence.json` as a managed, unbound file in every publish name list. `audit query evidence` and `--link`. Validation. |
| `audit/internal/report/{html.go,report.html,summary.go}` and a new `evidence.go` | Modified, new | Evidence section, first-screen block, `summary.md` block and its place in `fittedSummary`'s cut order. The native-count line fix. |
| `audit/internal/schema/schema.go`, `audit/schema/zazzles.audit.{evidence.v1,run.v1}.schema.json` and their `docs/audit/schema/` mirrors | Modified, new | Publish the evidence schema. Add the optional `excluded_locks` and `manifest_drift` to the run schema. |
| `audit/testdata/evidence/**`; `audit/testdata/golden/{report.html,summary.md}` and new `evidence.json` goldens | New, modified | Fixtures, answer keys and goldens |
| `docs/audit/{query,findings-schema,rules,how-it-works,README}.md`, `.zazz/architecture/sca-design.md`, `13-agent-ready-output/09-decision-first-report.md` change log | Modified | User contract. Record the 13.09 amendment. |
| This spec, the plan and the series index | Modified | Acceptance record |

Out of scope:

- Other `run.json` capture: per-pass times, enrichment response digests and new phases.
- Network or tool calls.
- An installed-inventory input.
- `digest.md` and the dependency records.
- Copy `reason` codes.

## 4. Contract

### 4.1 File, commands, validation

`evidence.json` is compact canonical JSON (§4.8). It is a managed output name, and the manifest
does not bind it. `run`, `ingest` and `enrich` write it. `report` rewrites it. `--replace` and
`enrich` remove a stale copy with the other managed names.

**`audit query evidence`.**

- **Synopsis.** `audit query evidence [--bundle DIR] [--project DIR] [--section NAME]
  [--link DIR]...`.
- **Output.** It prints the rebuilt object, or one section, as JSON. It never reads the saved
  copy. `--format` accepts only `json`.
- **`--link`.** It validates each linked bundle with the existing `audit query validate` rules,
  with exit 3 on failure.
- **Schema.** `audit query schema evidence` prints the schema.

**Validation by `audit query validate` when `evidence.json` is present.**

| Saved file | Result |
| --- | --- |
| Different `algorithm` | Valid, with notice `evidence_algorithm_differs` |
| Same algorithm, `bundle.findings_sha256` differs from the current findings | Valid, with notice `evidence_stale`. An older binary refreshed the bundle. |
| Same algorithm and findings digest, but other bytes differ | `evidence_mismatch`, exit 3 |
| Absent | Valid |

### 4.2 Header

The header fields are:

- `schema`
- `kind` (`run`)
- `algorithm` (`audit-evidence-1`)
- `bundle`, which holds `target_revision`, `generated_at`, `mode`, `audit_version`,
  `findings_sha256` and `remediation_sha256` (null when absent)
- `complete`
- `limits[]`

`complete` is computed over actionable conditions. It is false when any of these remains:

- a `null` count, native total or overlap fact whose reason is not informational
- a non-final source state
- an excluded lock
- a cut
- a limit code that is not informational

**Informational codes.** These never make the evidence incomplete. Both lists are closed and
named constants in the code:

- **Null reasons:** `record_scope_not_tracked`, by design, and `scope_not_audited`, given only for
  a scope the run did not request.
- **Limit codes:** `single_detector`, `response_not_captured:<source>` and
  `scope_not_audited:<scope>`.

Every other null reason and limit code is actionable. Projects at record precision therefore
stay incomplete, because their copies are not computed.

`limits[]` is a closed list of codes:

| Code | Meaning | Completeness |
| --- | --- | --- |
| `copies_not_computed:<dir>` | The project's copies were not computed | Actionable |
| `locations_record_precision:<dir>` | The project has record precision only, so it has no location rows | Actionable |
| `locations_cap` | The location rows reached their cap | Actionable |
| `section_cut:<name>` | A section was cut to fit the file cap | Actionable |
| `single_detector` | One detector ran per project | Informational |
| `osv_ranges_absent` | OSV details were not enriched, so no OSV range claims exist | Actionable |
| `response_not_captured:<source>` | The source's responses have no saved digest | Informational |
| `excluded_lock:<owner>:<member>` | A member lock was not audited | Actionable |
| `scope_not_audited:<scope>` | The run did not audit that scope | Informational |
| `legacy_bundle:<missing input>` | An older bundle lacks an input the builder uses | Actionable |

### 4.3 `exposure`

**Units** form a closed list. The view lists each unit's definition and never adds two of them.

| Unit | Definition |
| --- | --- |
| `affected_copies` | Distinct affected installed locations: `copies[]` with `status: affected` (npm, pnpm) |
| `advisory_associations` | Advisory × affected copy pairs at copy precision. Advisory × affected record pairs at record precision. Labelled per project. |
| `affected_records` | Distinct package name and version with an advisory |
| `distinct_advisories` | Distinct primary IDs (`Advisory.ID()`) |
| `native_records` | The native tool's own printed total, per tool, with that tool's unit (below) |

**Scope counts.** `scopes.{all,prod,dev,unknown}` hold one count per unit except `native_records`.
A count is `{value, reason, projects_covered, projects_total}`.

- **Null reasons.** `value` is null with a reason when a covered project cannot supply it. The
  reasons are `copies_not_computed`, `detector_not_complete`, `record_scope_not_tracked` and
  `scope_not_audited`.
- **Records in the `unknown` scope** are `null` with `record_scope_not_tracked`. Audit labels
  records only `prod` or `dev`.
- **A `--scope prod` run** gives `null` with `scope_not_audited` for `all`, `dev` and `unknown`,
  never 0.

**`native[]`.** One entry per project and tool: `{tool, tool_version, pass_scope, unit, value,
reason, reconciliation}`.

| Tool | Unit | Reconciliation |
| --- | --- | --- |
| npm | `vulnerable_packages` | `{advisory_entries, derived_entries}`. These count the entries whose `via` holds an advisory object, and the entries whose `via` holds only package names. When their sum differs from the metadata total, the reason is `native_total_mismatch`. |
| pnpm | `advisories` | `null`, with `native_unit_unreconciled` |
| Other tools | none | `value` null, with `native_total_absent` |

**`overlap`.** Four non-additive facts, each with the units it relates:

- `advisories_in_both_scopes`
- `records_with_several_copies`
- `copies_with_several_advisories`
- `copies_shared_by_members`

**`not_covered[]`.** Each entry is `{project, reason}`.

**`excluded_locks[]`.** These sit beside the scope totals, as required by the member-lock field
note. Each entry holds:

- `owner`, the owning project directory
- `member`, the member directory
- `path`, target-relative
- `size` and `sha256`, from the run capture. Both are null with `legacy_bundle` when the bundle
  predates the capture.
- `declared_not_locked`, the names the member's own `package.json` declares that its lock's root
  entry lacks, from the run capture. Null when the bundle predates the capture.
- `reason` (`member_lock_not_audited`)
- `deployment_gap` (`open`)
- `next_step` (`audit_member_separately`)

An excluded lock never changes the owner's counts.

### 4.4 Linked observations (`--link`)

For each excluded lock, the linker considers every project of every linked bundle with the same
target-relative directory and ecosystem. The match result is one of these:

| Result | Condition |
| --- | --- |
| `linked` | The project's lock digest equals the excluded lock's `sha256` |
| `stale_digest` | The directory matches, but the digest differs. The recovery is `reaudit_member_at_this_lock`. |
| `unmatched` | No project of a linked bundle matches the directory |

A `linked` entry adds:

- `side_id`, computed as in Audit 15
- `installation_context`, taken from the linked bundle's saved comparison capture (`resolver`,
  `runtime`, `project_roots`), or `context_not_captured` when it has none
- that project's `scopes` counts, listed separately and never added to the owner's counts
- the linked project's lock-consistency results (§4.7)

`deployment_gap` stays `open`, with reason `context_unverified_by_audit`. Audit never closes it.
The Framework owns that verification.

### 4.5 `locations`

**Rows.** There is one row per affected or unknown-status copy, in copy-companion order: `{copy,
project, package, version, scope, status, roots[], roots_total, parents[], parents_total,
advisories[], origin}`.

- **Roots and parents.** `roots` are the declarations that start the copy's `paths[]`, as
  `{manifest, name, range}`. `parents` are its `dependents[]`, as `{name, version, range}`. The
  parent version comes from the graph node of the edge's `from`. Each list is capped at five, with
  a total.
- **Origin.** `origin` is `lockfile`. It is `native_report` when only the native report names the
  location, which the `tool_location_missing` and `unmatched_advisory` cross-checks detect.
- **Cap.** At most 2,000 rows. Beyond that, the overflow is `locations_omitted` plus the
  `locations_cap` limit, and `audit query copy <id>` stays the full route.

### 4.6 `sources`

There is one row per project × pass scope × source. The sources are the detector and each
requested enrichment source: `osv`, `nvd`, `kev` and `epss`. Row fields:

- `project`
- `scope`
- `source`
- `role`
- `state` and `reason`
- `tool_version`
- `acquired`
- `feed`
- `response_sha256`
- `response_granularity`
- `gaps[]`
- `next_step`

**Separate receipts.** Rows are never merged. When the all and production passes have identical
response digests, both rows stay, as required by the partial-repair field note.

**States.** The state is a closed list. Each state is derived from saved fields. Free-text
reasons are mapped by a table of exact prefixes, pinned in the code from `run/detect.go`,
`run/exec.go`, `run/tools.go` and `cli/run.go`. One test row covers each prefix. Unmapped text
falls back to `failed` with `unclassified_failure`.

| State | Derived from | `next_step` |
| --- | --- | --- |
| `matches` | An accepted pass with records, or an enrichment lookup `fetched` or `cached` | none |
| `no_matches` | An accepted pass with zero records, or every lookup `not_found` or `not_applicable` | none |
| `missing_input` | Project status `no_lockfile`, `unsupported` or `excluded`. Failure text "tool is unavailable". A source not requested, or skipped offline. | `provide_input`, `install_tool` or `enable_source` |
| `failed` | A rejected pass, timeout, cancellation, parse error or other project failure. An enrichment `failed`. | `rerun_source` |
| `stale` | Failure text "lockfile changed during audit", or a saved comparison capture with `inputs_stable: false` | `recapture` |
| `partial` | Detector: the all pass was accepted but the production pass was not, or one of several Python inputs failed. Normalization marks that Python project `failed` and keeps the audited inputs' records, so the state derives from `python_inputs` when at least one input is `audited` or `partial`. Enrichment: details `partial` or `limit`. | `rerun_source`; `provide_input` when only requirement lines were left out ([03](03-python.md), 2026-12-23 entry) |

**Source rules.**

- **Null counts.** `failed`, `missing_input` and `stale` detectors make their project's counts
  `null`. A `partial` Python detector keeps the audited inputs' counts; its state keeps the
  evidence incomplete.
- **`acquired`.** It is `{from, to, basis}`. `to` is the bundle's `generated_at`: an upper bound,
  because a raw replay rewrites it later. The basis is `upper_bound_bundle_written`, or
  `cache_window` when `from` = `to` − `oldest_hit_age_s`. External mode gives `null` with
  `supplied_output`.
- **`feed`.** It is `{identity, snapshot, snapshot_reason}`.
  - **Identities:** `npm-registry-advisories`, `pnpm-registry-advisories`,
    `pypi-advisories-via-pip-audit`, `osv-via-osv-scanner`, `packagist-advisories`, `osv-api`,
    `nvd-api`, `kev-catalog` and `epss-api`.
  - **Snapshot:** the KEV `catalog_version`, the newest NVD `last_modified`, or a frozen-fixture
    digest from a saved comparison capture. Otherwise null with `live_source`.
- **`response_sha256`.** For a detector, it is the pass input digest (`pass` granularity). For
  enrichment it is null with `response_not_captured`, deferred by
  [owner decision 3](18-reviewer-evidence.md#owner-decisions-2026-12-12).

### 4.7 `disagreements`, `graph` and `evidence_needs`

**Disagreement rows.** There is one row per installed tuple (project, package, version, copy or
record) where saved sources do not support one claim:

- `id`, a domain-tagged SHA-256 of the key
- `claims[]`, as `{source, advisory, aliases[], range, range_state, claim}`
- `alias_basis`
- `reason`
- `state` (`open`)
- `next_step`

**Values.**

- `claim` is `affected`, `not_affected` or `unknown`.
- `range_state` is `valid`, `invalid_interval`, `unsupported_syntax` or `absent`.

| Reason | When | `next_step` |
| --- | --- | --- |
| `range_excludes_reported_version` | The same evidence as `advisory_conflict` | `source_reconciliation` |
| `range_invalid_interval` | The OSV events are unordered or structurally invalid | `supported_advisory_range` |
| `range_unsupported_syntax` | A bound that the policy cannot parse | `supported_advisory_range` |
| `advisory_absent_from_source` | Enrichment `not_found` for the detector's ID or alias | `source_reconciliation` |
| `alias_unlinked` | Two IDs on one tuple with no captured alias relation | `alias_evidence` |
| `fix_version_disagrees` | The evidence behind the existing report warning | `source_reconciliation` |

**Disagreement rules.**

- **Range classifier.** A read-only classifier separates the two undecidable `osvInterval`
  outcomes. Copy status and reason are unchanged.
- **No inference from totals.** Equal per-source totals never yield an agreement fact. With no OSV
  details, there are no OSV claims, and the limit is `osv_ranges_absent`.

**`graph`.** The graph section holds these fields:

- **`inconsistent_edges[]`.** Each is `{project, from, name, range, resolved_version, reason}`. The
  reasons are:
  - `range_unsatisfied`: the resolved target version is outside the edge's range under the
    ecosystem policy.
  - `declared_not_locked`: a root manifest declaration has no entry in the lock's root
    dependencies (npm, pnpm). The lock's own root entry gives one source. The other is the
    project's captured `manifest_drift`: the manifests of the root and each importer the lock has
    an entry for, read at run time. A name is reported once. A bundle without drift and one that
    predates the capture cannot be told apart, so `graph_validation` stays partial.
- **`unchecked_edges`.** Counts by reason: `override`, `alias_spec` (`npm:`), `local_spec`
  (`workspace:`, `link:`, `file:`), `vcs_or_tarball_spec`, `bundled`, `excluded`
  (optional peer, marker) and `unparseable_range`. None of these is ever reported inconsistent.
- **`gaps`.** The gap reason counts of the copy graph.

**`evidence_needs[]`.** Each entry is `{need, status, owner, reason}`.

- **The needs** are `installation`, `graph_validation`, `tests`, `hosted_checks`,
  `installed_inventory` and `deployment_context`. The last is present when `excluded_locks` is not
  empty.
- **Status and owner.** The status is always `not_observed_by_audit` and the owner is `framework`.
- **Graph validation.** `graph_validation` names Audit's lock-consistency counts as partial,
  lock-only evidence.

### 4.8 Order, caps, rendering

- **Order.** Rows sort bytewise on project, then section key, then ID. Sets are sorted and unique.
  The output has one trailing LF.
- **Size.** The file cap is 2 MiB. Cuts go from the end, in the order `locations`, `disagreements`
  and `graph`. Each cut is counted and gets `section_cut`. The header and `exposure` are never
  cut.
- **Limit error.** The sections that are never cut can exceed the cap alone. The builder then
  fails with `evidence_limit` and returns no bytes:
  - The writing commands skip `evidence.json` on their existing best-effort path, so their exit
    code does not change.
  - `report.html` and `summary.md` state "Evidence not written: `evidence_limit`" in place of the
    evidence block.
  - `audit query evidence` exits 3 with `evidence_limit` and prints nothing.
  - `audit query validate` sees no file, which is valid (§4.1).
- **Report section.** `report.html` gains `data-section="evidence"` in the section index:
  1. Units with their definitions and overlap
  2. Excluded locks beside the totals
  3. Sources
  4. Open disagreements
  5. Graph consistency
  6. Evidence needs

  Lists follow 13.09's 30-row rule.
- **First-screen block.** This amends 13.09 item 3, per
  [owner decision 2](18-reviewer-evidence.md#owner-decisions-2026-12-12). A compact block of
  at most 8 lines follows the run conditions, with:
  - exposure by scope in affected copies, with the projects covered
  - excluded locks
  - sources that are not final
  - open disagreements
  - inconsistent edges
  - a link to the section
- **`summary.md`.** It carries the same block before its closing line. In `fittedSummary`'s cut
  order, the block collapses to one line after development rows collapse, and before any row is
  cut.
- **Native line.** The "Native tool count" line shows `native[].value` with its unit and
  reconciliation.

## 5. Decisions

- **Derived wherever possible.** The member-lock capture is the one addition. It is written only
  when the case occurs, so every other `run.json` keeps its bytes and Audit 15 side IDs hold. Other
  capture is rejected for now: per-pass times and enrichment response digests would change
  `run.json` for every bundle. `acquired.basis` and `response_not_captured` keep those gaps
  visible.
- **Unbound file, validated by rebuild.** Gating the check on `algorithm` and the findings digest
  keeps refreshed and older bundles valid. Binding the file would change side IDs.
- **Range classes in evidence only.** A new copy reason would change `remediation/v1` meaning for
  strict readers.
- **Linking by digest, not path.** A path or basename does not prove the same lock (Audit 15). The
  linked counts stay separate, and the deployment gap stays open. An isolated member audit has
  the member directory as its target, so its project `.` matches a member whose directory name
  equals that target's name, with the same ecosystem. Only an equal digest links it.
- **Drift captured when present.** Root manifests are not saved, so a lock that predates a manifest
  addition cannot be found from saved data. The run captures names and plain ranges only, never
  file content. A path, URL, alias or repository spec keeps its name without a range.

## 6. Acceptance criteria

1. **Units.** The `testdata/evidence/units` key matches for each scope and unit:
   - npm and pnpm with nested roots, a child shared by two roots, a development-only subtree and
     an unknown-scope copy
   - a Composer project at record precision
   - a `--scope prod` run, whose `all`, `dev` and `unknown` counts are null with
     `scope_not_audited`

   Overlap facts match the key. No field equals a sum of two units. Test: `TestEvidenceUnits`.
2. **Native records.** An npm pass with advisory and derived entries gives the metadata total and
   the reconciliation. A forged mismatch gives `native_total_mismatch`. pnpm is
   `native_unit_unreconciled` with unit `advisories`. The report shows the tool's figure. Test:
   `TestEvidenceNativeRecords`.
3. **Locations.** Each affected copy names its roots, its parents with their versions, its version
   and its origin, with caps and totals. A copy known only from the native report has origin
   `native_report`. Test: `TestEvidenceLocations`.
4. **Source states.** Every state of §4.6 and every pinned failure-text prefix is a table row, with
   reason and `next_step`. The fallback is `unclassified_failure`. A failed or missing detector
   gives `null` counts and `complete: false`, never 0. Identical all and production response
   digests keep two rows. Test: `TestEvidenceSourceStates`.
5. **Feed and acquisition.** The KEV catalog version, the NVD newest `last_modified` and a
   frozen-fixture digest appear as snapshots. A live source shows `live_source`. External mode has
   `acquired: null`. A cache hit gives `cache_window`. Enrichment has `response_not_captured`.
   Test: `TestEvidenceFeedIdentity`.
6. **Disagreements.** Each reason of §4.7 has a case:
   - an unordered interval
   - an unparseable bound
   - a location outside its range
   - a `not_found` alias
   - unlinked IDs
   - disagreeing fixes

   Equal totals with different tuples give rows and no agreement fact. Without OSV details, the
   limit is `osv_ranges_absent`. Copy status and reason bytes are unchanged. Test:
   `TestEvidenceDisagreements`.
7. **Lock consistency.** A range excluding its resolved version gives `range_unsatisfied`. A root
   declaration missing from the lock gives `declared_not_locked`. Each unchecked class of §4.7
   (override, `npm:` alias, `workspace:`, `file:`, git spec, bundled, excluded optional peer,
   unparseable range) counts as unchecked, never inconsistent. All needs are present. Test:
   `TestEvidenceGraphConsistency`.
8. **Compatibility.**
   - Every golden other than `report.html` and `summary.md`, and every `run.json` without an
     excluded member lock, is byte-identical.
   - Saved legacy bundles in `audit/testdata` build evidence with `legacy_bundle` limits.
   - `validate` reports `evidence_algorithm_differs` and `evidence_stale` as valid, and a tampered
     file as `evidence_mismatch` with exit 3.
   - `--replace` removes a stale `evidence.json`.
   - The Framework consumer tests pass.

   Tests: `TestEvidenceLegacyBundles`, `TestEvidenceValidate` and the golden suites.
9. **Parity, determinism and disclosure.** The values in `evidence.json`, the report section, the
   first-screen block and `summary.md` agree. A relocated rebuild is byte-identical. Hostile
   advisory text and a local-path sentinel are escaped or redacted in every view. Test:
   `TestEvidenceParityAndDisclosure`.
10. **Size and time.** The test builds evidence for the `testgraph` multi-workspace case. It
    asserts the 2 MiB cap with the §4.8 cut order, and records size and build time with `t.Log`.
    The run log keeps the values. Test: `TestEvidenceScale`.
11. **Member lock.** On `testdata/evidence/member-lock`, a root declares one workspace whose member
    keeps its own lock, and that lock predates a manifest addition.
    - The owner bundle's JSON and HTML show the excluded lock, with owner, member, path and digest,
      beside the totals. The owner's counts are unchanged, with `complete: false` and the
      `deployment_context` need.
    - An isolated audit of the member directory shows `declared_not_locked`.
    - `query evidence --link <member bundle>` gives `linked`, with separate counts and
      `context_not_captured` or the captured context.
    - A member bundle at another lock gives `stale_digest` with its recovery step.
    - The deployment gap stays `open` in every case.

    Test: `TestEvidenceMemberLock`.
12. **Reproduction.** An independent reviewer reproduces three decisions from the saved fixture
    bundles and public docs alone, and the run log records them:
    - a null count from a failed detector
    - an invalid-interval disagreement
    - a member-lock link

## 7. Test strategy

- **Keys first.** Write the answer keys by hand in `audit/testdata/evidence/README.md` before
  generating output. Build bundles through the fake-tool harness (`auditFixture`). Reuse
  `testdata/npm`, `pnpm`, `composer` and `golden` where a case exists.
- **Tables.** AC 4, 6 and 7 are each one table, with one row per state, reason or class. The range
  classifier is covered there, not separately.
- **Parity.** One parity test covers all four views, so no per-view snapshot tests are added.
- **Goldens.** Regenerate the report and summary goldens once with `-update`, then review and log
  the diff.

## 8. TDD entry and sequence

First failing test: `TestEvidenceSourceStates/failed detector is null not zero`.

1. **Contract and keys.** Write the schema and the fixtures with their keys. Write the red tests in
   this order: AC 1–6 (proposal rows 1, 2 and 4), AC 11 (the member-lock field note), then AC 7
   (row 6).
2. **Builder.** The capture of the member lock, the builder sections in AC order, then the CLI
   file, query, link and validation.
3. **Rendering.** The report section, the first-screen block, the `summary.md` block, the cut
   order and the native line, then the goldens.
4. **Checks and docs.** Compatibility, scale and legacy checks, the docs and the 13.09 amendment
   note.

```go
package evidence

type Evidence struct {
	Schema, Kind, Algorithm string
	Bundle        Bundle
	Complete      bool
	Limits        []string
	Exposure      Exposure // scopes, native, overlap, not_covered, excluded_locks
	Locations     Locations
	Sources       []SourceRow
	Disagreements []Disagreement
	Graph         Graph
	Needs         []Need
}

type Count struct {
	Value           *int    `json:"value"`
	Reason          *string `json:"reason"`
	ProjectsCovered int     `json:"projects_covered"`
	ProjectsTotal   int     `json:"projects_total"`
}

// Input is the validated bundle; Build reads nothing else.
type Input struct {
	Findings    model.Findings
	Remediation *model.Remediation
	Manifest    ManifestView // passes, cache, mode, generated_at, excluded_locks, capture
	RawPass     func(project int, scope string) ([]byte, error) // bounded saved pass reader
	RawLock     func(project int) ([]byte, error)               // saved lock for consistency
}

func Build(in Input) (Evidence, error)
func Link(e Evidence, linked []LinkedBundle) (Evidence, error) // §4.4, printed only
func Marshal(e Evidence) ([]byte, error)                       // canonical, capped
```

## 9. Agent implementation rules

- **Branch and PR.** Work on `audit-improvements-again`. Commit at each green checkpoint after
  verifying path, branch, `git config user.name` (`zazzcode`) and the `gh` profile. Open the
  single draft PR into `stage` only after 18B passes. Never merge.
- **Scope.** `git diff stage --stat` must stay within §3 and 18B §3.
- **Gates and log.** The gates and run log follow [the plan](18-reviewer-evidence.md#implementation-and-independent-review).
- **Adaptive guidance.** Helper names, file splits and field order within a section are adaptive.
  Section names, units, states, reasons, limit codes and invariants are hard constraints.
- **Subagents.** Label each subagent with its model and pass the model explicitly.

**Halt conditions:**

- A byte change outside invariant 1's exception.
- A needed fact that is absent from the saved bundle. Do not add capture: record it in the run
  log and stop that item.
- A file outside scope.
- The same test failing three times in a row.
- An unprescribed standard matching the file list.

## 10. Definition of done

- [ ] AC 1–12 pass and are recorded in the acceptance record below
- [ ] Invariant 1 goldens unchanged; report and summary golden diffs reviewed and logged
- [ ] Gates and the Framework consumer tests pass
- [ ] Docs, architecture, schema mirrors, the 13.09 change-log note and the series index updated
- [ ] Sequential independent reviews recorded with dispositions

## 11. Open questions

None. The owner settled plan OQ 1–3 on 2026-12-12, each with its recommended default (see
[owner decisions](18-reviewer-evidence.md#owner-decisions-2026-12-12)).

## 12. Implementation prompt

```text
Implement .zazz/specifications/audit/18a-run-evidence.md, then 18b-comparison-evidence.md, in the
existing worktree audit-improvements-again on its own branch. Read AGENTS.md, the orientation
sections you need, spec-driven, the plan 18-reviewer-evidence.md and both specs in full. Verify
pwd, branch, status and worktree list before editing; verify git user zazzcode and the gh profile
before committing or pushing. Use only offline fixtures and saved bundles; no live audit or paid
call. Follow each TDD sequence, keep invariant-1 bytes, and log red/green checks, golden diffs,
scale measures, reviewer reproductions and deviations in
.zazz/ephemeral/audit-18-reviewer-evidence-run.md. Run spec, correctness and standards reviews one
at a time with fresh reviewers. Label every subagent with its model and pass an explicit model;
report an agent/role/model table. Stop on any halt condition. Open the single draft PR into stage
only after 18B passes; never merge.
```

## 13. Implementation and review change log

2026-12-12 — Initial contract.

2026-12-12 — Owner decisions recorded: link separate Audit bundles of members, with no
inventory input; the compact first-screen block; enrichment response digests deferred. No contract
change.

2026-12-12 — First spec review (opus, read-only). Changes:

- Added the member-lock field note: a narrow `excluded_locks` capture, `--link` and AC 11.
- Separate receipts for identical scope digests.
- An honest acquisition basis, and enrichment `response_not_captured`.
- A prefix table for failure text, and detector `partial`.
- `stale_digest` for linked observations.
- Record and prod-only scope nulls.
- Per-tool native units with `native_total_mismatch`.
- Lock-consistency exclusions and `declared_not_locked`.
- Validation gated on algorithm and findings digest.
- A closed `limits` list.
- The 13.09 amendment and its summary cut order.
- Missing scope files.
- Reproduction (AC 12) and the git identity check.

2026-12-12 — Implementation finding: root manifests are not saved; capture drift only when
present. `raw/run.json` gains a project's `manifest_drift` beside `excluded_locks`, each written
only when non-empty. Excluded locks carry `declared_not_locked`. Discovery returns owner, member
and path. The capture adds size and digest. `--link` matches an isolated member bundle's `.`
project by target name and ecosystem.

2026-12-12 — Rendering. The report and `summary.md` render the struct written to `evidence.json`
(after the file cap), so their values match the file. `run`, `ingest` and `enrich` write
`raw/run.json` in the stage before building the evidence, render the reports from it, then write
`raw/run.json` again with the final timings; the evidence never reads timings. The first-screen
block sits at the end of the run conditions section: six fact lines and a link, under a heading.
`summary.md` places it after the coverage lines, before the closing line; collapsed, it keeps the
exposure line and gives the other facts as counts. Disclosure fix: OSV event versions and the NVD
fixed release are sanitized one by one, because a path after `fixed:` or `<` starts no token the
path filter recognizes. `TestEnrichCache` now compares the cache refresh with the cached run,
since the evidence states each source's acquisition basis.

2026-12-12 — Review pass 1 fixes:

- §4.2: `complete` is computed over actionable conditions. The informational null reasons and
  limit codes form a closed list, and every other reason and code makes the evidence incomplete.
  Before this change, `complete` could never be true, because `unknown`-scope records are always
  null.
- §4.6: the Python detector `partial` is derived as real bundles write it: a `failed` project with
  at least one `audited` input. Its audited inputs' counts stand.
- §4.8: the `evidence_limit` error for evidence whose uncut sections exceed the cap. Before this
  change, the writer published an oversized file, which `validate` then rejected with exit 3.

## 14. Acceptance record

| AC | Tests | Result |
| --- | --- | --- |
| 1 Units | `TestEvidenceUnits` (`audit/cli`) | Pass |
| 2 Native records | `TestEvidenceNativeRecords` (`audit/internal/evidence`); report line: `TestEvidenceNativeReportLine` (`audit/cli`) | Pass |
| 3 Locations | `TestEvidenceLocations` (`audit/cli`, `audit/internal/evidence`) | Pass |
| 4 Source states | `TestEvidenceSourceStates` (`audit/cli`, `audit/internal/evidence`), `TestEvidenceSourceStateTable`, `TestEvidenceFailureText`, `TestEvidenceSeparateReceipts`; completeness: `TestEvidenceComplete` (`audit/internal/evidence`), `TestEvidenceCompleteRun` (`audit/cli`) | Pass |
| 5 Feed and acquisition | `TestEvidenceFeedIdentity` (`audit/cli`, `audit/internal/evidence`) | Pass |
| 6 Disagreements | `TestEvidenceDisagreements` | Pass |
| 7 Lock consistency | `TestEvidenceGraphConsistency` | Pass |
| 8 Compatibility | `TestEvidenceLegacyBundles`, `TestEvidenceValidate`, `TestFindingsGolden`, `TestSummaryGolden`, `TestEnrichCache` and the enriched golden; Framework consumer tests (`agent/internal/comparison`, `agent/internal/intake`). Only the `report.html` and `summary.md` goldens changed. | Pass |
| 9 Parity, determinism, disclosure | `TestEvidenceParityAndDisclosure` (with the first-screen budget on the fixture and both report goldens), `TestEvidenceSectionListCap`, `TestEvidenceBlockLines` | Pass |
| 10 Size and time | `TestEvidenceScale` (4 generated projects, 2,000 location rows: 728,132 bytes, built in about 85 ms; grown past the cap: 2,096,981 bytes after cutting every location and 2,735 disagreements), `TestEvidenceFileCap`, `TestEvidenceCutOrder`, `TestSummaryEvidenceCutOrder`, `TestEvidenceLimit` (`audit/cli`, `audit/internal/evidence`) | Pass |
| 11 Member lock | `TestEvidenceMemberLock` (JSON, HTML and `summary.md`), `TestEvidenceExcludedLocks`, `TestEvidenceManifestDrift`, `TestEvidenceLink`, `TestLockDrift` | Pass |
| 12 Reproduction | Independent reviewer, from saved fixture bundles and public docs | Pending the review phase |
