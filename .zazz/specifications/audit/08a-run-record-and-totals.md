# Dependency Audit 08A run provenance and reporting totals

Draft for Deliverable Owner discussion, 2026-12-05. The Project and Deliverable Owner is
zazzcode. Use the `audit-improvments` worktree and branch for one milestone draft PR into
`stage`. The [08 plan](08-remediation-facts.md#dependency-reporting-milestone) covers the full sequence.

## 0. Capability

A human or remediation agent can recover the audit's effective flags and tool provenance from
`findings.json`, recover the same provenance during raw replay, and compare the same named
findings totals in JSON, HTML and the CI summary. The contract applies across the four supported
package-manager audit families.

## 1. Required reading

- [Audit design](../../architecture/sca-design.md#findings-model), Findings model and Run folder.
- [Spec 01](01-node.md#2-invariants), §2 and [§4](01-node.md#4-decisions).
- [Spec 02](02-enrichment.md#4-decisions), §4 for severity ordering, offline and cache behavior.
- [Audit findings schema](../../../docs/audit/findings-schema.md#findings-schema).
- [Execution discipline](../../docs/agent-execution-discipline.md#execution-records) and
  [contributor verification](../../../docs/contributing.md#verification).
- [Standards index](../../standards/index.yaml), including
  [code structure](../../standards/code-structure.md#1-package-layout),
  [testing](../../standards/testing.md#4-golden-files),
  [spec hygiene](../../standards/spec-hygiene.md#acceptance-criteria-are-testable-from-the-criterion-alone),
  [docs hygiene](../../standards/docs-hygiene.md#overview) and
  [PR process](../../standards/pr-process.md).
- Relevant entry points are `audit/cli/{main,run,ingest,enrich,manifest,replay,report}.go`.
  Baseline logic lives in `audit/internal/model/{findings,order}.go` and
  `audit/internal/report/{json,html,summary}.go`.

## 2. Invariants

1. Preserve audit detection, severity ranking, scope classification, gate decisions, exit
   codes, and the meaning of the existing `projects[].counts` fields.
2. Use only existing audit passes, tool observations and saved inputs. Keep the target's
   existing trust and mutation boundaries.
3. Persist provenance from validated configuration and existing observations. Omit invocation
   paths, raw argv, environment values and credentials. Leave unobserved values absent.
4. New fields are additive to `zazzles.audit/v1` and `zazzles.audit.run/v1`. The current reader
   accepts old bundles and distinguishes missing historical provenance from observed provenance.
   Older strict readers may reject newly written bundles.
5. Compute totals from the final normalized findings after scope filtering and the applicable
   enrichment step. The JSON and report renderers share the same calculation and units.

## 3. Scope and review shape

This is the first deliverable in the milestone draft PR into `stage`. Verify provenance and
count definitions before adding copy and registry evidence to the same bundle.

| Path | Change | Purpose |
| --- | --- | --- |
| `audit/cli/` | Modify | Capture flags and observations, persist and restore provenance, and refresh totals through the existing staged publisher. |
| `audit/internal/model/` | Modify and add | Define the run and totals structures and one reusable totals calculation. |
| `audit/internal/report/` | Modify | Validate optional fields and render named units across output formats. |
| `audit/testdata/` | Add or update | Add small fictional count evidence and refresh affected report and bundle goldens. |
| `docs/audit/{findings-schema,rules,how-it-works}.md`, `.zazz/architecture/sca-design.md` | Modify | Document provenance, reconstruction, the count units and compatibility. |
| `.zazz/specifications/audit/`, `.zazz/specifications/spec-index.md` | Modify as needed | Record this contract, decisions and status. |

Keep code changes under `audit/`. Copy inventory, registry candidate metadata, new probes,
changes to the framework, and platform lifecycle reporting belong to separate deliverables.

## 4. Decisions

### D-1 Effective options and tool evidence

New `run` and external-file `ingest` bundles carry the same optional `run` object in
`findings.json` and `raw/run.json`. Use the shape below. Populate it from parsed flags and
normalized project evidence. This preserves run settings without depending on defaults in a
future binary.

| Field | Meaning |
| --- | --- |
| `command` | Originating command, `run` or `ingest` for saved external input. |
| `options` | `scope`, `ecosystems`, `fail_on`, `sources`, `offline`, `max_age`, `package_freshness`, `package_freshness_include`. Include `timeout` and `no_input` only for `run`. Preserve the validated source order and sort sets of ecosystems and package names. Use duration strings. Empty lists or strings denote the CLI's corresponding unset selection. |
| `args` | Deterministic `--flag=value` tokens in the option order above, including boolean flags. Include explicit values for defaulted options, omit unset options whose flags require a value, and repeat includes in sorted order. Supply target, output folder, overwrite permission, and external evidence and its declared tool versions separately. Validate saved tokens against the canonical encoding of typed options. Use the original binary and equivalent input evidence for comparisons. |
| `build` | `audit_version` from the running binary, with `vcs_revision` and `vcs_modified` when valid build information contains them. |
| `tools` | Stable, sorted list of distinct tool observations with `name`, optional `version`, and `origin` of `observed` or `supplied`. Include tools with a saved executed or supplied pass, including passes that failed after recording evidence. Omit unknown versions. Include optional `runtime` name and version only when existing evidence identifies the runtime used for that pass, such as Python interpreter markers with a known version. A version preflight alone and a tool version declaration without a supplied pass do not add observations. |
| `prompt_allowed` | Effective permission to offer the existing lockfile prompt for `run` after CLI and environment checks. The option `no_input` separately records the CLI flag. Existing raw project entries capture consent and action. |
| `steps` | Ordered completed `enrich` operations, each with `command`, its own `build`, `options` limited to `sources`, `offline` and `max_age`, and normalized `args`. |

The args reconstruct flags. Re-running against live sources can yield different advisory data.
Raw replay uses the stored evidence for reproduction. Use the existing per-project tool fields
for project association. Runtime declarations from manifests and lifecycle reports are distinct
from observed audit runtimes. Record registry snapshot dates with the later candidate contract,
where the snapshot and its data sources are specified.

### D-2 Enrichment and replay

An `enrich` operation appends one completed step and preserves prior origin fields. An enriched
legacy bundle can carry a steps-only `run` object with its original provenance unknown. When raw
evidence is present, keep the manifest and findings records equal and retain existing evidence
validation. Compare the saved run record with the manifest independently of the raw tool-evidence
comparison. Validate saved totals against the final findings after establishing which advisory
evidence applies. Exclude derived totals from the legacy tool-evidence comparison.

Raw replay restores recorded provenance and totals without calling tools or network sources.
Keep the existing generation time semantics for regenerated artifacts. A legacy raw replay can
compute and publish totals from saved evidence. Report regeneration renders the saved findings
and can derive totals for a legacy input without rewriting its JSON.

### D-3 Unit, identity and severity

Start with vulnerable library records in the normalized findings, including valid partial
findings retained on failed projects. A record is a project-specific package-version row with
one or more advisories. Use the npm registry advisory ID when present and the first original tool
ID otherwise, consistent with the existing per-project identity rule. Report distinct advisory
IDs based on that rule. IDs linked only by enrichment aliases remain distinct. This keeps the
identity stable when advisory enrichment is refreshed.

| `totals` field | Definition |
| --- | --- |
| `records`, `records_prod`, `records_dev` | Affected package-version records and their normalized scope breakdown. |
| `records_with_fix`, `records_without_fix` | Affected records partitioned by the existing `fix.available` value. |
| `advisories` | Repository-distinct advisory IDs by display band, using the strongest band observed for each ID. |
| `advisories_prod`, `advisories_dev` | Integer count of distinct IDs within each scope. An ID can appear in both scope totals. |
| `advisories_by_tool_severity` | Same distinct IDs using the strongest tool label observed for each ID. |
| `occurrences` | One count per record and advisory ID, by the strongest display band for the pair. |
| `project_advisory_sum` | Sum of project-distinct counts by display band. An ID recurring in multiple projects contributes once for each project. |
| `band_source` | `ordering` when advisory detail is enabled, with the existing per-advisory fallback to tool severity. Otherwise `tool`. |

Each severity breakdown is an object with integer `critical`, `high`, `moderate`, `low`,
`info` and `unknown` counts, including zeroes.
Normalize `medium` to `moderate`. Severity selection uses the order in this list, strongest
first. The existing failure gate applies its own treatment of unknown severity. Abandoned-only
libraries remain visible in their existing reporting section. Preserve the legacy project
count calculated before enrichment reorders rows. Validate that count using canonical tool
ordering when enrichment has reordered the saved rows.

### D-4 Rendering

Both repository headlines lead with distinct advisory IDs and a severity breakdown. Show
affected package-version records, production and development-only records, and occurrences
alongside it with explicit labels. Existing repository fix and scope cards use their matching
totals fields. Project rows keep their project-scoped numbers, and project coverage and advisory
detail sections continue to show their existing evidence. For legacy findings, derive the same
totals using the shared calculation and disclose that the original run options were unrecorded.

## 5. Implementation rules

Use the assigned worktree, the existing atomic bundle publisher, and repo-standard
Go and Markdown checks. Perform the phases serially and record acceptance evidence locally.
Use the human-reviewed draft PR workflow when implementation and publication are authorized.
If an implementation finding would change the contract, update the affected section through
Deliverable Owner review and record that decision in §13.

## 6. Acceptance criteria

| ID | Passing behavior | Verification |
| --- | --- | --- |
| AC-1 | A default run and a run with non-default scope, ecosystem filter, offline, source list, cache age, freshness includes, timeout and no-input persist corresponding options and parseable reconstructed flags. The raw manifest and findings carry equal run provenance. Paths, raw arguments and environment values stay outside the new object. | `TestRunRecord` |
| AC-2 | Stubbed tool versions are recorded as observed. External versions are recorded as supplied and a missing runtime stays absent. Build version matches `audit version`. VCS metadata is present when carried by the build. An existing Python runtime observation maps to the tool that made it. | `TestRunRecordTools` |
| AC-3 | Two successive enrichments append ordered steps and preserve the initial record for both raw and findings-only bundles. The offline refresh recalculates bands from tool severity. Raw replay recovers the same run record and totals with network transports and audit tools unavailable. A recomputed evidence digest cannot validate an enrichment snapshot whose run record disagrees with the manifest. | `TestReplayRunRecord`, existing raw replay coverage |
| AC-4 | The fixture in §7 yields the stated totals before and after enrichment. Repeated IDs reduce once per relevant unit. A separate case uses differing tool labels for one ID within a project and confirms that the saved legacy count survives enrichment reordering. The same findings produce the same repository totals across input traversal order. | `TestTotalsUnits`, `TestOrderedLegacyCounts` |
| AC-5 | JSON, HTML and Markdown agree on repository totals and display their units. Gate hits and exit codes match the existing behavior. Project-local counts and abandoned-only entries retain their separate presentation. | `TestReportTotalsMatch`, existing CLI gates |
| AC-6 | Legacy raw bundles and findings-only bundles load. Legacy report rendering derives totals from the saved findings and states that run options were unrecorded. Legacy enrichment records only observed steps. Invalid new field values fail schema validation, including a totals object inconsistent with the final findings. | `TestOlderFindingsLoad`, `TestRunAndTotalsValidation` |
| AC-7 | The user schema and rules document the run fields, replay semantics, count units, identity and strict-reader compatibility. The audit module builds and its tests pass. | `TestSchemaDocumented`, `TestRulesDocumented`, §9 checks |

## 7. Test strategy

Start with a fictional multi-project fixture. `A` has a production record with advisory IDs S
and T, and a development record with S. `B` has a production record with S. A third project
has one abandoned-only record. S has tool label low in A and high in B. Its display bands
are high and critical in A, high in B. T is moderate in both views. Make two affected records
fixable with existing fix evidence.

| Unit | Expected with ordering enabled |
| --- | --- |
| Affected records | 3 total, 2 prod, 1 dev, 2 with a fix, 1 without |
| Distinct advisory IDs | 2 total, 1 critical and 1 moderate |
| Distinct by scope | 2 prod, 1 dev |
| Distinct by tool label | 1 high and 1 moderate |
| Occurrences | 4 total, 1 critical, 2 high and 1 moderate |
| Sum of project-distinct counts | 3 total, 1 critical, 1 high and 1 moderate |

Without ordering, distinct IDs have 1 high and 1 moderate. Occurrences have 1 high, 1 moderate
and 2 low. The project sum has 1 high, 1 moderate and 1 low. The totals test covers a duplicate
ID in a record, the same npm registry advisory ID with a different first ID, an unknown band,
and empty findings. Reuse existing fake tools, fixed times and local enrichment transport
stubs. Stub build metadata in tests so golden outputs are independent of the test binary's
VCS state.

## 8. TDD and execution sequence

1. Add the failing `TestTotalsUnits` reference fixture and implement the pure calculation in
   `audit/internal/model/totals.go`.
2. Add failing `TestRunRecord` and `TestRunRecordTools` cases, then use typed provenance in
   `audit/internal/model/run.go` and populate it at the CLI entry points.
3. Add replay, re-enrichment and legacy cases. Validate the new fields, preserve the origin with
   each refresh and compute final totals for both publish paths.
4. Add render assertions, integrate the shared totals into report and summary, and verify legacy
   rendering, thresholds and exit status. Regenerate only affected goldens and update user docs.

The model entry points should take normalized values and remain independent of CLI flags and file I/O.

```go
type RunRecord struct {
    // Origin fields and ordered enrichment steps.
}

type Totals struct {
    // Named record units and severity breakdowns.
}

func ComputeTotals(f Findings) Totals
```

## 9. Definition of done

- [ ] Acceptance criteria have named passing tests and recorded evidence.
- [ ] Changed Go files are formatted. Audit tests, vet and build pass under the declared toolchain.
- [ ] `go test ./audit/... -count=1`, `go vet ./audit/...`,
  `CGO_ENABLED=0 go build ./audit/...` and changed-Markdown lint pass.
- [ ] The defined draft review artifact includes legacy behavior and the agreed headline count
  example. The Deliverable Owner reviews the change before integration.
- [ ] The 08 milestone records reporting parity and the count comparison from
  [unfixed NodeGoat](08-remediation-facts.md#nodegoat-acceptance-comparison).

## 10. Open questions

The Deliverable Owner chose one milestone PR and distinct advisories as the lead headline unit.
No open decisions remain for 08A.

## 11. Run log protocol

Use `.zazz/ephemeral/audit-improvments-run-log.md` with a section for 08A. Follow
[Execution Records](../../docs/agent-execution-discipline.md#execution-records) for
append-only entries covering owner decisions, standards, verification and review feedback.

## 12. Agent implementation prompt

> Implement the agreed 08A contract in the assigned `audit-improvments` worktree once
> implementation is authorized. Read `AGENTS.md`, this contract and its required references.
> Verify the worktree and record the decisions in the local run log. Follow the repository's
> spec-driven AC/TDD loop. Start with the totals fixture, run the named evidence checks and
> prepare the agreed draft PR for human review. Scope later copy and candidate changes through
> their own contracts.

## 13. Implementation and review change log

No implementation or review changes recorded.
