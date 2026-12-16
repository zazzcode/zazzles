# 02 — Bind a scan to its saved evidence

## Capability and required reading

Add opt-in run evidence and offline validation. Read [01](01-saved-reports.md#decisions-and-invariants),
[Audit run provenance](../../../../docs/audit/findings-schema.md#run-provenance)
and [WriteBundle](../../../../scan/internal/report/bundle.go).

## Scope and review shape

One producer PR. Modify `scan/cli/{main,analysis}.go` for options and dispatch,
`scan/internal/report/bundle.go` for exact-byte publishing and `docs/scan/{running-scans,findings-schema}.md`
for usage. Add `scan/internal/analysis/run.go` for types, `scan/cli/run_test.go`
for CLI coverage, and `docs/scan/schema/zazzles.scan.run.v1.schema.json`. Under
the shared helper rule, use `scan/internal/report/run*.go` for validation, exact
file reading, publication and same-package tests. The split includes `run.go`,
`run_files.go`, `run_publication.go` and OS-specific exclusive rename helpers
following the [installer publication pattern](../../../../agent/install/publish.go).
Add a minimal unexported option in `scan/internal/analysis/saved_wire.go` for
pair validation to retain diagnostic priority using the existing token walker.
Preserve the default 01 reader behavior and the `saved.go` protection boundary.
See [compute once](../../../standards/code-structure.md#5-compute-once).
No source acquisition or judgment changes. No new file in ordinary runs.

## Public contract

`scan --analyze --run-manifest --output-dir DIR TARGET` uses the effective output
root, including the existing environment default. Reject a disabled root, a conflicting
mode or an extra target with exit 2 before analysis. Retain normal stdout, warnings
and judged exits. The existing private run folder gains one file, `scan-run.json`.
The existing `--strings` alias follows the same analysis path.

`scan --validate-run DIR` accepts that directory alone. Read only regular files
`scan-run.json` and `findings.json` under that root with no links or traversal.
Validate original JSON before rendering. Reject duplicate object keys, trailing
values, wrong types, unknown core versions, inconsistent references or totals and
oversize input. Use the owner-approved initial ceilings of 512 MiB for findings and 16 MiB for
the manifest ([raised later](../run-manifest-limit.md) to 128 MiB). Retain the native reader ceilings of depth 80 and 1,000,000
indexed records or references per file. Measure actual size and peak memory
against these defaults. Reject excess atomically and retain all required rows
on success. On success emit one JSON object with
`schema`, `manifest_sha256`, `findings_sha256`, `profile`, `limits` and exit 0.
This checks integrity only. Invalid pairs exit 1 with a stable code on stderr and
empty stdout. Wrong usage exits 2.

| Required v1 key | Type and semantics |
| --- | --- |
| `schema`, `profile` | `zazzles.scan.run/v1` and one of `report`, `inputs`, `coverage`. A profile describes recorded sections, and confers no judgment |
| `producer` | `scanner_version`, `build_revision` and `binary_sha256` from the producer. Each is null when unknown. The version and revision use `[A-Za-z0-9][A-Za-z0-9._+-]{0,127}`. The binary digest uses lowercase SHA-256. Record renderer identity separately on export |
| `artifact` | Object with `path` fixed to `findings.json`, `bytes` a nonnegative integer, `sha256`, `schema_version` 4 and `presentation_version` 7 |
| `target`, `scope` | Both null for `report`, required objects for the other profiles per [03](03-inputs-and-scope.md#observations) |
| `coverage`, `judgment`, `claims` | Null before `coverage` profile. Then two objects and one array per [04](04-coverage-and-claims.md#evidence-contract) |
| `limits` | A sorted set containing `coverage_unrecorded` and `inputs_unrecorded` for `report`. Add `binary_sha256_unknown`, `build_revision_unknown`, or `scanner_version_unknown` exactly when the corresponding producer value is null. |

Publish a closed `report` schema branch now. Reserve `inputs` and `coverage`.
03 and 04 each append a discriminated branch to the same schema and add
semantic checks without changing earlier valid shapes. Test each old vector
against every later reader. `report` requires both unrecorded reasons, `inputs`
only `coverage_unrecorded` of those two, `coverage` neither. All profiles retain the reason tied to each null producer value. Facts may be
explicitly unknown with a reason. Missing required keys always fail.
Until the richer profiles have semantic checks, return `unsupported_profile` for
them. Readers must reject unknown mandatory semantics. Version incompatible changes.
For this manifest and the Agent's canonical digests, encode compact UTF-8 JSON.
Sort object keys recursively by UTF-8 bytes, preserve ordered arrays and sort set
arrays by their documented keys. Use decimal integers, Go JSON string escaping
with HTML escaping disabled and no whitespace. Use one final LF for files, none
for a nested value hashed separately. Keep the existing findings encoding. Digests are lowercase 64-hex SHA-256 over exact bytes.
Never include credentials, raw environment, source snippets, local absolute paths,
provider responses or remote URLs in the manifest.

Apply [01 wire checks](01-saved-reports.md#decisions-and-invariants) to the
pair. Require canonical manifest bytes. Sort unordered scalar sets bytewise
and structured sets by their documented tuple, null first, with canonical
bytes as final tie-break. Reject duplicate identities before sorting. Use
`invalid_json`, `invalid_schema`, `invalid_reference`, `digest_mismatch`,
`size_limit`, `unsafe_file` or `incomplete_pair` as applicable. Check files,
wire, schema, binding then semantics. Return the first failure in that order.
In either sibling, the paired wire pass retains the earliest shape diagnostic
while continuing far enough to give a later case alias or structural ceiling
its wire diagnostic. Reuse the existing token walker for this priority.
Ordinary saved reports retain the 01 wire behavior.

Require exact sibling names under one opened trusted directory. Check the
directory entry spelling even on a case-insensitive volume. Refuse links,
nonregular files and identity changes across open/read. Detect a same-size
rewrite even when its modification time is restored. Allocate one bounded
buffer from the checked file size, fill it through the opened handle and
probe one extra byte. Hash the same buffer that is decoded.
Use a private immutable copy where stability cannot be assured. No reopens by
report path. Keep unexpected files inert, including temporary markers.

## Decisions and invariants

The owner approved opt-in publication and offline pair validation. Ordinary
three-file bundles, standalone exports, and judgment invocation retain their
existing behavior.

The producer's binary SHA-256 is a best-effort observation of the file at the
path returned by `os.Executable` while the scanner records its build facts.
If the file cannot be read reliably, use null and `binary_sha256_unknown`.
The recorded path observation carries no proof of the identity the operating
system loaded. The operator retains private original pairs and independent
execution records. A valid pair establishes integrity with respect to its saved
manifest. It cannot supply its own authorization or identify the exact observed
inputs.
Later [Agent binding](06-agent-intake.md#intake-contract) uses independently
retained pins, and later [verification](08-rescan-verification.md#evidence-references)
records accepted repairs in an append-only history. Keep the output compact so
an Agent can validate a pair once and use typed finding and use references
without reading rendered views. Narrow projections and eligibility decisions
are downstream of this layer.

Stream the findings hash and byte count as encoded. A second serialization can
differ from the bytes consumed. Close all three existing files successfully before
publishing the manifest by private same-directory temporary file and an atomic
rename that fails when the destination already exists. No self-digest or HTML
dependency. On error exit 1 and identify an incomplete directory. The writer
leaves an existing destination intact and creates no completion marker on failure.
Allocate a fresh private run directory as
[today](../../../../scan/internal/report/bundle.go) even under a reused output
root. Never reuse an old run. Interrupted temporary files do not count.
Prevalidate the pair before rename. A successful exclusive rename commits
the bundle. A later stdout error or judge exit leaves that publication intact. A stopped judge can leave a valid bundle
whose coverage is incomplete. A missing manifest permits investigation only.

## Acceptance criteria

1. **AC1** — `TestRunManifestCLI` checks flag combinations, default three-file
   behavior, JSON/SARIF stdout parity and no judge calls for invalid usage.
2. **AC2** — `TestRunManifestBytes` verifies exact length and digest including LF,
   0600 file in private run directory, deterministic same-input bytes, and no secret,
   absolute path or source canary in the new file.
3. **AC3** — `TestValidateRun` moves the pair offline, accepts it, then changes one
   byte, swaps versions, duplicates a key, breaks a join or adds a link. Each bad
   case fails before output with the diagnostic class named in the guide.
   Include noncanonical encoding, omitted versus null, unsupported profiles,
   forged totals, traversal, wrong-case sibling names on case-insensitive lookup,
   replacement during read, and same-size mutation with restored modification
   time. In each sibling put a field-shape violation before and after a case
   alias or structural excess, and verify the same wire diagnostic priority.
   Retest the original 01 vectors with default behavior. Use private manual
   exact-limit and one-byte-over checks for both artifact ceilings. Exercise
   the native Darwin and Linux file identity, name and publication safeguards
   on their respective platforms and check fail-closed behavior where a
   safeguard is unavailable.
   Recompute manifest size and digest for semantically invalid reports so the
   intended defect reaches the strict reader. Preserve all nine pinned originals
   and their recorded census of 772 uses, 589 representatives and 183 folded
   members. Reject the original OSS OopsSec Store before summary output. Use the
   separately named and digest-pinned test-only derivative from [01](01-saved-reports.md#acceptance-criteria)
   for positive parity. It removes only two unproved folds and gives 128 uses,
   97 representatives and 31 folded members for that report. The positive set
   with the eight unchanged originals has 772 uses, 591 representatives and
   181 folded members. Only the offline test fixture carries the correction.
4. **AC4** — `TestRunPublicationFailure` injects write, flush, close, size and rename
   failures before commit, interruption, concurrent runs, a marker destination
   collision and a stale prior run. The failed run publishes no marker and
   any existing destination retains its original bytes. Check post-rename
   stdout failure. A complete but unjudged report validates as `report`
   with explicit limits.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code scan-saved-reports...HEAD -- scan/cli/export.go scan/internal/analysis/saved.go scan/internal/report/saved.go audit agent` and inspect
   `git diff --name-status scan-saved-reports...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Start `TestRunManifestCLI` with the missing fourth file on a small offline CLI fixture. Reuse
   [bundle tests](../../../../scan/internal/report/bundle_test.go) for ordinary runs.
2. Define `type RunManifest struct` from the table. Add
   `WriteRunBundle(base string, r *analysis.AnalysisReport, m analysis.RunManifest) (string, error)`
   using the existing shared writer. Keep `WriteBundle` compatible.
3. Add `ValidateRun(dir string) (RunSummary, error)`, limited reads and negative
   fixtures. Document the schema, closed reasons and validation limits. Check
   manifest size and peak memory on the saved corpus using synthetic run inputs labeled as such.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `scan-run-manifest` on `scan-saved-reports` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
Treat a change to default output or provider invocation as a contract change.
Count deliberate red results separately from unexpected failures. Halt on
three consecutive unexpected failures of the same test.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./scan/cli ./scan/internal/report -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/02-run-manifest.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on scan-run-manifest. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). Freeze only shipped shapes and publish last to avoid stale success. Retest interruption, earlier profiles and 06 parity.

2026-12-13 · Owner launch · [Public contract](#public-contract) and
[decisions](#decisions-and-invariants). Approved opt-in flags, progressive
profiles, measured initial limits, and private operator retention of original
pairs and independent execution records. Later verification retains append-only
repair history. Retest compatibility, profile and limit boundaries, and
publication before handoff to Agent.

2026-12-13 · Owner corpus and verification decisions ·
[Acceptance criteria](#acceptance-criteria) and [execution](#agent-implementation-rules).
Retain the original census and refusal because two outbound folds lack
destination proof. Exercise a distinct digest-pinned positive derivative and
rehashed malformed vectors in pair validation and Agent intake. Treat deliberate
red checks separately so the unexpected-failure gate reflects regressions.

2026-12-13 · Implementation review · [Public contract](#public-contract).
The approved nullable producer fields each have a reason in `limits` when unknown. This makes
absent build or executable evidence explicit for operators and Agents.
Retest all eight producer presence combinations, missing or extraneous
reason codes, canonical ordering, and validation of emitted manifests.

2026-12-13 · Preview review · [Scope](#scope-and-review-shape),
[validation](#public-contract) and [publication](#decisions-and-invariants).
Split file handling and OS-specific publication helpers within the report
package. Check literal sibling spelling on case-insensitive volumes and use
exclusive atomic rename so an existing directory entry survives publication
failure. Document the executable-path digest as a best-effort observation
and require independent job pins for later qualification. Retest both
sibling spellings, link and replacement cases, destination collision and
concurrent successful publication, emitted manifest limits, and downstream
pair and Agent parity.


2026-12-13 · Independent r1 review · [Scope](#scope-and-review-shape),
[diagnostic order](#public-contract) and [acceptance](#acceptance-criteria).
Reuse the token walker with a private paired-diagnostic option so a recognizable
field-shape error cannot mask a later alias or structural cap. Retest both
orders in both siblings and the original 01 vectors. Detect same-size
rewrites with restored modification time and read through a single bounded
allocation plus excess probe. Repeat the private manual byte-limit tests and
native Darwin and Linux safeguards.

2026-12-13 · Rebase qualification · [Scope](#scope-and-review-shape).
Adjust the existing same-package saved schema test to read the schema by
its exact filename and keep dynamically selected fixtures under
`docs/samples`. The broad documentation directory previously selected
analysis tests for unrelated documentation edits. Retest the saved schema
and repository read selection with the same assertions and fixture files.
