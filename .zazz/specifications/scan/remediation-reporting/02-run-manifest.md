# 02 — Bind a scan to its saved evidence

## Capability and required reading

Add opt-in run evidence and offline validation. Read [01](01-saved-reports.md#decisions-and-invariants),
[Audit run provenance](../../../../docs/audit/findings-schema.md#run-provenance)
and [WriteBundle](../../../../scan/internal/report/bundle.go).

## Scope and review shape

One producer PR. Modify `scan/cli/{main,analysis}.go` for options and dispatch,
`scan/internal/report/bundle.go` for exact-byte publishing and `docs/scan/{running-scans,findings-schema}.md`
for usage. Add `scan/internal/analysis/run.go` for types, `scan/internal/report/run.go`
for validation and output, `scan/cli/run_test.go`, `scan/internal/report/run_test.go`
and `docs/scan/schema/zazzles.scan.run.v1.schema.json`. No source acquisition or
judgment changes. No new file in ordinary runs.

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
oversize input. Use the existing 512 MiB findings ceiling and a 16 MiB
manifest limit. Never cut required rows. On success emit one JSON object with
`schema`, `manifest_sha256`, `findings_sha256`, `profile`, `limits` and exit 0.
This checks integrity only. Invalid pairs exit 1 with a stable code on stderr and
empty stdout. Wrong usage exits 2.

| Required v1 key | Type and semantics |
| --- | --- |
| `schema`, `profile` | `zazzles.scan.run/v1` and one of `report`, `inputs`, `coverage`. A profile describes recorded sections, never a verdict |
| `producer` | Object with scanner version, build revision and binary SHA-256, each a string or null with a limit. Record renderer identity separately on export |
| `artifact` | Object with `path` fixed to `findings.json`, `bytes` a nonnegative integer, `sha256`, `schema_version` 4 and `presentation_version` 7 |
| `target`, `scope` | Both null for `report`, required objects for the other profiles per [03](03-inputs-and-scope.md#observations) |
| `coverage`, `judgment`, `claims` | Null before `coverage` profile. Then two objects and one array per [04](04-coverage-and-claims.md#evidence-contract) |
| `limits` | Sorted unique reason codes, including `inputs_unrecorded` and `coverage_unrecorded` until captured |

Publish a closed `report` schema branch now. Reserve `inputs` and `coverage`.
03 and 04 each append a discriminated branch to the same schema and add
semantic checks without changing earlier valid shapes. Test each old vector
against every later reader. `report` requires both unrecorded reasons, `inputs`
only `coverage_unrecorded` of those two, `coverage` neither. Facts may be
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
Require exact sibling names under one opened trusted directory. Refuse links,
nonregular files and identity changes across open/read, bound actual streamed
bytes with a one-byte excess probe and hash the same buffer that is decoded.
Use a private immutable copy where stability cannot be assured. No reopens by
report path. Keep unexpected files inert, including temporary markers.

## Decisions and invariants

Stream the findings hash and byte count as encoded. A second serialization can
differ from the bytes consumed. Close all three existing files successfully before
publishing the manifest by private same-directory temporary file and atomic rename.
No self-digest or HTML dependency. On error exit 1 and identify an incomplete
directory. Keep the manifest absent on prepublication failure.
Allocate a fresh private
run directory as [today](../../../../scan/internal/report/bundle.go) even under
a reused output root. Never reuse an old run or overwrite a marker. Interrupted
temporary files do not count. Prevalidate the pair before rename. Rename commits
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
   forged totals, traversal, replacement during read and both size boundaries.
4. **AC4** — `TestRunPublicationFailure` injects write, flush, close, size and rename
   failures before commit, interruption, concurrent runs and a stale prior run.
   Only the failed run lacks a marker. Check post-rename stdout failure. A complete but unjudged report validates
   as `report` with explicit limits.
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
