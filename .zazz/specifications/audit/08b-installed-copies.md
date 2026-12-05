# Dependency Audit 08B installed copy evidence

Draft for Deliverable Owner discussion, 2026-12-05. The second contract of the
[08 milestone](08-remediation-facts.md#dependency-reporting-milestone) shares its draft PR into `stage`.

## 0. Capability

For flagged npm and pnpm package names, the audit records the locked instances, the edges
that select them, and the manifest declarations from which they can be reached. The report
bundle distinguishes a package-version record from the locations it represents.

## 1. Required reading

- [08A](08a-run-record-and-totals.md#2-invariants), §§2–4 for provenance, replay and totals.
- [01](01-node.md#2-invariants), §§2 and [4](01-node.md#4-decisions) for scope and lockfile handling.
- [Audit design](../../architecture/sca-design.md#adapter-boundary) and
  [standards](08a-run-record-and-totals.md#1-required-reading).
- Inspect `audit/internal/parse/npm/{lockfile,inventory}.go`,
  `audit/internal/parse/pnpm/inventory.go`, and `audit/cli/{manifest,ingest,replay}.go`.

## 2. Invariants

1. Make claims from saved lockfile, manifest and advisory evidence with no new network
   requests or commands against the target. Keep existing reporting paths and count semantics.
2. Keep advisory assessment scope explicit. Clearance is specific to the selected audit scope
   and its assessed advisory ranges. Missing evidence that prevents an assessment yields a
   reasoned unknown.
3. Keep each distinct lockfile identity and every evidenced edge in the internal graph.
   Show one shortest explanatory path per manifest declaration, using location keys to break
   ties. Displayed paths do not determine graph completeness or coverage.
4. Preserve the existing findings and raw schemas. Treat absent remediation data as uncomputed.
   The same saved inputs produce the same companion bytes and digest.

## 3. Scope and review shape

| Path | Change | Purpose |
| --- | --- | --- |
| `audit/internal/facts/` | Add | Shared immutable graph values, copy assessment and companion envelope. |
| `audit/internal/parse/{npm,pnpm}/` | Modify | Read supported lockfile identities, edges and evidence. |
| `audit/internal/model/`, `audit/cli/`, `audit/internal/report/` | Modify | Add companion reference and copy counts, save evidence and validate bundle lifecycle. |
| `audit/testdata/facts/` | Add | Shared fictional npm fixture and a captured pnpm workspace shape with fictional names. |
| `docs/audit/{findings-schema,rules,how-it-works}.md`, `.zazz/architecture/sca-design.md` | Modify | Describe available evidence, limits and bundle format. |

Code lives under `audit/`. Registry requests, candidate computations and readers beyond the
supported npm and pnpm lockfiles belong to later contracts.

## 4. Decisions

### D-1 Companion and completeness

Write `remediation.json` with schema `zazzles.audit.remediation/v1`. The `remediation` object
in `findings.json` carries per-project part statuses and, when a companion exists, its
fixed relative path, schema and SHA-256 digest. Identify projects by directory and ecosystem.
Each part uses `computed`, `partial`, `unsupported` or `not_requested` with reasons where
applicable. A run with no supported projects can report statuses without a companion.
A supported project with adequate evidence and zero flagged names has a computed empty
inventory. Include `totals.copies` only if each affected package-version record selected
by this audit has an evidenced, complete count of distinct affected copy keys. Show
known copy counts or missing coverage per record when appropriate.

Use audited lockfile bytes and capture scoped declarations the lockfile lacks under
`raw/projects/<index>/declarations.json` in the existing raw evidence system. Save only a
validated projection of supported dependency fields and their project-relative source, within
1 MiB per source declaration file and 4 MiB for the projection per project. Exclude scripts,
credentials and raw configuration. Report unavailable or oversized inputs as coverage gaps.
Publish the companion, findings, reports and raw manifest in the same bundle operation.
Use `raw/remediation.json` for the byte-identical raw copy and bind it through a fixed-path
manifest declaration and the same SHA-256 digest. Both publication and loading cap a companion
at 64 MiB. If the local copy inventory alone exceeds the cap, publish the original audit
outputs and mark copy coverage partial with reason `companion_limit`. Leave the companion,
its reference and the repository affected-copy total absent in that case.

Raw replay checks regular-file and path rules, verifies the digest and validates that project,
copy and record references belong to the replayed findings. Preserve the existing comparison
of original tool findings. Compare its tool fields before attaching derived copy evidence,
then validate that the saved companion and the regenerated local copy assessment agree.
Republish validated companion bytes, without rereading the source tree. Legacy bundles keep
working with absent remediation evidence. The findings-only report path loads and validates a
companion beside the input findings before staging reports. An absent or invalid companion
produces an unavailable-details notice. A declared raw companion with missing or invalid
bytes fails raw replay. Manage both companion copies as optional results so replacement
removes stale files and failed publication keeps the previous coherent bundle.

### D-2 Copy and edge evidence

Key records by project directory, ecosystem, normalized package name and version. Key copies
within the project by lockfile location or snapshot key. Preserve the canonical package identity
and each dependency alias separately. Enumerate all locked copies of names flagged by the
scope-filtered findings. A copy records its version, membership in the selected scope, and its
assessment across relevant original advisories. Mark it `affected` when exact tool location
evidence or a supported affected-range match establishes it. Mark it `clear` only when every
applicable advisory range excludes the copy's version and no positive evidence conflicts.
Use `unknown` with a reason for excluded scope, an ambiguous record join, conflicting evidence
or missing range evidence that prevents a conclusion. An empty range is missing evidence.
Record the supporting advisory IDs and the affected record key when that link is evidenced.

Retain the full internal graph, including intermediate nodes, manifest roots, forward and
reverse edges, and unresolved edges with reasons. Edges carry the source location or manifest,
declared dependency name, class and range where available. An exact declared version establishes
a pin. A resolved version alone leaves the declaration and pin unknown. Evaluate reachability
independently for each manifest and scope, with a visited set keyed by location, manifest and scope.
Keep cycles finite, retain alternate routes, and record unsupported edges that can change
coverage. Record each controlling manifest declaration and its shortest displayed location path.
Keep graph values independent of individual parser packages.

### D-3 Ecosystem boundaries

Read npm v2/v3 locations from the `packages` map. Use exact node locations from raw npm
pass evidence where available. Workspace links establish edges to local targets. A link and
its target represent one installation. Attach bundle markers and bundle owners only when
captured evidence identifies them. Preserve a supported manifest override as a declared
constraint with `verified: false` when the audit cannot establish that it produced the saved
lockfile. For npm v1 mark the copy part
unsupported with `lockfile_v1`. Read pnpm v9 from the captured `importers`, `packages`
and `snapshots` documents. Use snapshot keys so peer variants stay distinct. A pnpm audit
name-and-version match or displayed package-name chain alone does not identify a snapshot.
When such evidence is ambiguous, use supported advisory ranges and importer reachability,
and leave the assessment unknown if those cannot establish it. pnpm transitive references
can carry only a resolved version. Preserve the resolved edge and report its declaration
and pin unknown in that case. Unsupported formats preserve the audit's existing findings.

## 5. Implementation rules

Follow [08A §5](08a-run-record-and-totals.md#5-implementation-rules) and the shared run log.
Validate evidence declarations under the existing raw-file constraints. Reuse each reader's
scope, alias and workspace concepts so the new inventory joins to normalized findings.

## 6. Acceptance criteria

| ID | Passing behavior | Verification |
| --- | --- | --- |
| AC-1 | A fictional clean hoisted copy and an affected nested copy both appear. A record with 18 locations lists all 18 while the existing displayed paths keep their five-path cap. | `TestInstalledCopies` |
| AC-2 | A copy reached from multiple workspace declarations lists each one. Three incoming edges yield three edge entries. A diamond and cycle preserve alternate edges and terminate. The displayed route is the deterministic shortest path. Known exact pins, bundle owners and optional context match recorded evidence. | `TestCopyEvidence` |
| AC-3 | A pnpm v9 case with two importers and two peer variants preserves both identities and resolved edges. A transitive edge with only a resolved reference has unknown range and pin. Empty or unreadable advisory range evidence without a reported match yields unknown. An npm v1 case yields unsupported. | `TestCopyEvidenceLimits` |
| AC-4 | Run and external-file ingest publish matching provenance, copy statuses and companion digest. Raw replay reproduces companion bytes and rejects bad digests, unsafe paths and project or copy reference mismatches. A findings-only report handles an absent companion. Replacement drops stale companions alongside their references and rolls back on a failed publish. | `TestCopyCompanionReplay`, `TestCopyCompanionPublication` |
| AC-5 | The count matches evidenced affected copy keys. Identical names and versions across scopes, aliases or workspace links cannot inflate it. Ambiguous in-scope coverage and exceeding the companion bound omit the complete repository copy total. Legacy paths, counts and exit behavior still pass. | `TestCopyCoverage`, existing audit tests |

## 7. Test strategy

Keep the npm fixture self-contained under `audit/testdata/facts/`, using the fictional
parent-chain case described in the handoff. Record the expected copy, edge and route values
before implementing. Add the smallest pnpm case with repeated base versions, distinct snapshot
keys, multiple importers and a transitive resolved reference without a declaration. Use the
existing CLI fake tools and raw replay harness.

## 8. TDD and execution sequence

Start with `TestInstalledCopies`, then agree on the shared graph types and fixture assertions.
The npm and pnpm adapters can proceed with separate file ownership against those types. Once
both readers establish scope and uncertainty, connect the companion and manifest evidence
to staged publishing and replay. Update the schema and rules once these paths pass.

## 9. Definition of done

- [ ] All named tests pass and the published example shows the copy and advisory units.
- [ ] The milestone run log captures companion digest and replay evidence, supported formats
  and unknown coverage.
- [ ] The Go, Markdown and documentation checks in [08A §9](08a-run-record-and-totals.md#9-definition-of-done) pass.

## 10. Open questions

Validate the exact npm bundle marker and pnpm attribution available in the fixtures before
finalizing the supported evidence fields. The case stays unknown when the expected evidence
is absent.

## 11. Run log protocol

Use the `08B` section of the shared log in [08A §11](08a-run-record-and-totals.md#11-run-log-protocol).

## 12. Agent implementation prompt

> After 08A passes and implementation is authorized, implement 08B in `audit-improvments`.
> Read the required references and begin with the fictional copy fixture. Verify the graph,
> uncertainty cases and replay, and record acceptance evidence for the same milestone PR.

## 13. Implementation and review change log

- 2026-12-05 independent specification review clarified copy identity, complete graph evidence,
  scope and advisory joins, and companion publication and replay.
- 2026-12-05 independent implementation review identified the distinction between a declared
  override and proof it produced a locked installation. The contract now records that distinction.
