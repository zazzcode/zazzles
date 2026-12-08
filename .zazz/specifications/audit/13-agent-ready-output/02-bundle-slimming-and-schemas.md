# Audit 13.02 — Bundle slimming, stable IDs and published schemas

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-02-slim`,
on `audit-13-01-cache`. **Size:** large. **Evaluator change:** none.

## 0. Capability

A bundle holds each artifact once, in compact form, with stable IDs on copies and advisories and
a JSON Schema for every JSON file, embedded in the binary. Saved bundles from older evaluators
can be re-evaluated offline.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 3, 7 (IDs), 9 and 10.
- [08A](../08a-run-record-and-totals.md), [08B](../08b-installed-copies.md),
  [08C](../08c-candidate-evidence.md) for the artifacts this changes.
- `docs/audit/findings-schema.md`, the only schema description today.
- [Testing standards](../../../standards/testing.md), [AGENTS.md](../../../../AGENTS.md).
- Code to trace: `managed`, `publish`, `writeArtifact`, `rawFile` in `audit/cli/output.go`;
  the manifest type and its validation in `audit/cli/manifest.go` and `audit/cli/ingest.go`
  (the check that rejects a saved evaluator other than `recommendationEvaluator`);
  `deriveCopies` and the companion type in `audit/cli/copy_evidence.go`;
  `restoreCandidateInputs` and the `(*candidateEvidence).encode` method in
  `audit/cli/candidate_evidence.go`;
  `recordAdvisories` and `replay` in `audit/cli/replay.go`; `CandidateResult.Ledger` in
  `audit/internal/facts/candidate_types.go`; `EncodeCandidateSnapshot` and
  `DecodeCandidateSnapshot` in `audit/internal/freshness`; `audit/internal/report/json.go`;
  `evidenceID` in `audit/internal/facts/edge_gaps.go`.

**Evidence.** `remediation.json`, `findings.json` and `candidate-metadata.json` are each written
twice with equal SHA-256: 29.7 MB of 70.4 MB on NodeGoat and 78.3 MB of 161.5 MB on vuln-nextjs.
`remediation.json` is 16.13 MB on disk and 6.61 MB compact; 4.95 MB of the compact bytes are
`assessments[].results[].ledger` (25,208 rows, 5,009 unique), which no skill file, the HTML
template or the summary reads. Candidate inputs spend 29% of their bytes on explicit `null`
fields and `omitted_fields` lists. No JSON Schema file exists in the repository. A raw bundle
from another evaluator is rejected, so the saved vuln-nextjs bundle (evaluator 4) cannot be used
as a regression input.

## 2. Invariants

- `schema` values stay `zazzles.audit/v1`, `zazzles.audit.remediation/v1`,
  `zazzles.audit.run/v1` and `zazzles.audit.candidate-inputs/v1`. Every field a skill file names
  keeps its name, type and meaning.
- `audit ingest --raw` of a bundle written by this build reproduces `findings.json`,
  `remediation.json`, `digest.md` and `dependencies.jsonl` (once they exist) byte for byte.
- A bundle written before this change is still read by `report`, `enrich`, `ingest --raw` and
  `run --replace`.
- Every digest recorded in `run.json` covers the exact bytes of the file it names.
- IDs are deterministic functions of content. No counter, clock or map order influences them.
- A copy ID does not depend on the installed version, so a copy keeps its ID across a fix.
- No existing field is removed or changes type. New information is an added sibling field.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/schema/*.schema.json` | New | The four schemas below |
| `audit/internal/schema/schema.go`, `validate.go` | New | `//go:embed` of the schema files; a validator for the keyword subset |
| `audit/cli/output.go`, `manifest.go`, `replay.go`, `ingest.go`, `enrich.go` | Modified | Single copies; compact encoding; `--pretty`; old-layout reading; `--reevaluate` |
| `audit/cli/copy_evidence.go` | Modified | Copy IDs; omit the ledger; write the trace |
| `audit/cli/candidate_evidence.go` | Modified | Compressed inputs; trace collection |
| `audit/internal/facts/copies.go`, `candidate_types.go`, `edge_gaps.go` | Modified | `Copy.ID`; `omitempty` on `Ledger`; exported ID helper |
| `audit/internal/freshness/candidates.go` | Modified | Encode without null padding; gzip |
| `audit/internal/report/json.go` | Modified | Compact findings |
| `audit/internal/model/findings.go` | Modified | `Advisory.ID` (primary ID) |
| `docs/audit/schema/*.schema.json` | New | Published copies, byte-equal to `audit/schema/` |
| `docs/audit/findings-schema.md`, `docs/audit/README.md`, `docs/audit/how-it-works.md` | Modified | New layout, flags, schema links, ID fields |
| `audit/testdata/golden/*`, `audit/testdata/enrich/*`, `audit/testdata/recommendations/*` | Modified | Regenerated compact goldens |

### Bundle layout

| Before | After |
| --- | --- |
| `findings.json` and `raw/enrichment.json` (same bytes) | `findings.json` only. `run.json` `advisory_evidence.path` is `findings.json` |
| `remediation.json` and `raw/remediation.json` (same bytes) | `remediation.json` only |
| `candidate-metadata.json` and `raw/remediation-inputs.json` (same bytes) | `raw/remediation-inputs.json.gz` only. `run.json` `candidate_inputs.path` names it; its digest covers the compressed bytes |
| Indented `findings.json`, `remediation.json` | Compact: `encoding/json` without indentation, one trailing newline. `--pretty` on `run`, `ingest` and `enrich` restores two-space indentation |
| `raw/run.json` | Unchanged, indented |

gzip output is deterministic: no file name, no modification time, default compression level.
The compressed inputs omit fields whose value is `null`, an empty map or an empty list, and do
not write `omitted_fields`; the decoder treats an absent field as before it treated `null`.
`tarball` and `integrity` are written only when the run used `--inspect-artifacts`.

Reading an old-layout bundle: when `run.json` names `raw/enrichment.json` or an uncompressed
`raw/remediation-inputs.json`, those paths are read as before. A bundle that carries both
layouts is invalid.

### Flags

| Flag | Commands | Meaning |
| --- | --- | --- |
| `--pretty` | `run`, `ingest`, `enrich` | Indent `findings.json` and `remediation.json` |
| `--evaluation-trace` | `run`, `ingest`, `enrich` (with `--remediation-facts`) | Write `raw/evaluation-trace.jsonl.gz` and record its path and digest in `run.json` as `evaluation_trace` |
| `--reevaluate` | `ingest` with `--raw` | Accept a saved bundle whose `candidate_evaluation_version` differs from the current evaluator, and re-run candidate evaluation on its saved inputs |

### Evaluation trace

`CandidateResult.Ledger` becomes `omitempty` and is left empty unless `--evaluation-trace` is
set. With the flag, each ledger entry is written once per (project, action, package, version,
result, reason, basis, integrity, edge results) with the copy IDs that share it:

```json
{"project":".","action":"range-refresh","package":"minimatch","version":"3.0.5","result":"rejected","reason":"range_excludes","basis":"registry","integrity":"sha512-...","copies":["c-1f0a9b22d1"],"edges":[{"edge":"e-03b1","result":"rejected","reason":"range_excludes"}]}
{"edge":"e-03b1","from":"node_modules/glob","to":"node_modules/minimatch","name":"minimatch","range":"^3.0.4","kind":"prod"}
```

`action` is the `CandidateResult.action` the ledger belonged to, and each edge entry keeps the
`result` and `reason` of its `CandidateEdgeResult`. Edge objects are written once with an `e-` ID
(first 4 hex digits of the SHA-256 of the edge's JSON, extended on collision). Expanding a row
once per listed copy gives back that copy's ledger entry for that action. The trace is not read
by any command; it is for debugging and is excluded from replay comparison.

### Stable IDs

| Object | Field | Value |
| --- | --- | --- |
| `remediation.json` `projects[].copies[]` | `id` | `c-` plus the first 10 hex digits of SHA-256 of `dir`, a newline, `ecosystem`, a newline, and the copy's **anchor**. On a collision inside one project both copies use 16 digits |
| `findings.json` `projects[].libraries[].advisories[]` | `id` | The advisory's primary ID: the first GHSA ID in `ids`, else the first CVE, else the first entry |
| `remediation.json` `candidates[].recommendations[]` | `id` | Unchanged (64 hex digits). Consumers may cite the first 12 |

**Copy anchor.** The anchor identifies a copy without its version, so the ID survives an upgrade
of that copy. It is the manifest path of a declaration, then the package names, without
versions, along one path from that declaration to the copy, joined by `>`: for example
`package.json>express>body-parser>qs`. Among the copy's `paths[]`, the path used is the shortest,
then the first in byte order of the joined string. A chain of names from one declaration reaches
exactly one copy, so anchors are unique within a project. The same rule serves every ecosystem;
where one version of a package is installed, the anchor is usually the manifest path and one or
two names. A copy with no path from any declaration uses `unattributed>` plus its locator and
carries `anchor_fallback: true`; such an ID can change when the locator does.

Stated limit: when a fix removes the path the anchor was built from, the copy's ID changes even
if the copy remains. The before and after audit then show one copy gone and one new; the
digest's counts are unaffected.

`plan.remaining[]`, `recommendations[].covered[]` and `recommendations[].remaining[]` gain `copy`
(the copy ID) beside `location`. `plan.covered` stays a list of location strings; a new sibling
`plan.covered_copies` (array of copy IDs, same order) is added. No field is removed or changes
type.

### Schemas

Four files, draft 2020-12, restricted to these keywords: `$schema`, `$id`, `$defs`, `$ref`
(local only), `type`, `properties`, `required`, `additionalProperties`, `items`, `enum`, `const`,
`oneOf` (discriminated by a `const` property), `minimum`, `maxItems`, `pattern`, `description`.

| File | Describes | `additionalProperties` |
| --- | --- | --- |
| `zazzles.audit.v1.schema.json` | `findings.json` | `true` on objects that carry ecosystem inputs; `false` elsewhere |
| `zazzles.audit.remediation.v1.schema.json` | `remediation.json` | `false` |
| `zazzles.audit.run.v1.schema.json` | `raw/run.json` | `false` |
| `zazzles.audit.candidate-inputs.v1.schema.json` | The decompressed inputs | `false` |

Each property has a one-sentence `description`. `release_evidence[].support` and
`candidates[].groups` descriptions begin with `Deprecated:`. The validator in
`audit/internal/schema` implements exactly the keyword subset and fails on any other keyword, so
a schema cannot silently use an unchecked rule. `zazzles.audit.dependency.v1.schema.json` is
added by specification 03 and `audit query schema` by 05.

**Old bundles.** New fields (`id`, `copy`, `covered_copies`, `anchor_fallback`,
`evaluation_trace`, `timings`, `cache`, `reevaluated_from`) are not `required`. `ledger`,
`omitted_fields` and nullable types stay in the schemas, marked `Deprecated:`, and fields that
only evaluators 3 and 4 wrote are accepted. A bundle is validated in one of two modes chosen from
its own `run.json`: **current** when `candidate_evaluation_version` equals this build's evaluator
and the layout is the new one, else **legacy**. Legacy mode applies the same schema with
`additionalProperties` treated as `true` and `required` limited to the fields the 08A to 08C
specifications required. `audit query validate` (05) reports `valid`, `valid-legacy` or the
first error, and no command refuses a bundle that is valid in legacy mode.

### Re-evaluation

`audit ingest --raw <dir> --reevaluate --out <new>`:

- validates the saved manifest as today except for the evaluator equality check;
- rebuilds findings from the saved tool outputs, restores the saved candidate inputs, and runs
  the current evaluator with the saved `candidate_assessed_at` and saved options;
- makes no request; a package the current evaluator asks for that the inputs lack is answered
  with a `CandidatePackage{Reason: "metadata_limit"}` for that package only (today
  `useLimitedSnapshot` replaces every package; this is a new per-package path);
- writes a new-layout bundle whose `run.json` carries
  `"reevaluated_from": {"candidate_evaluation_version": 4, "run_sha256": "<digest of the saved run.json>"}`.

Without `--reevaluate` the mismatch stays an error with a message that names the flag.

## 4. Out of scope

- A v2 of either schema: a top-level advisory table, removing `groups`, `assessments` or
  `support`, or referencing `recommendations[].remaining` by ID. Listed as deferred in the
  [initiative plan](README.md#9-removed-merged-or-made-opt-in).
- `digest.md`, `dependencies.jsonl` (03) and `audit query` (05).
- Any evaluator behaviour.

## 5. Decisions

1. **Keep the top-level files, drop the `raw/` duplicates.** Skills and documentation name the
   top-level files; `run.json` already records path and digest.
2. **Compress the replay inputs instead of pruning releases.** Replay must see every release
   the evaluator saw. gzip takes the saved files from 9.87 MB and 76.0 MB to about a twelfth
   (the whole-bundle gzip measured 12 to 1).
3. **Trace instead of ledger.** The ledger answers "why was this release not chosen". Stored
   once per release it is 5,009 rows instead of 25,208, and it is off by default because nothing
   reads it. `audit query release` (05) answers the question on demand.
4. **A subset validator in the repository.** `audit/` uses the standard library only.
5. **Re-evaluation is explicit.** Exact replay stays the default meaning of `ingest --raw`.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A new bundle contains no `raw/enrichment.json`, `raw/remediation.json`, top-level `candidate-metadata.json` or uncompressed inputs; every path and digest in `run.json` resolves and matches. | `TestBundleLayoutSingleCopies` in `audit/cli/bundle_test.go` |
| AC2 | `findings.json` and `remediation.json` contain no newline before the final byte by default and are indented with `--pretty`; both forms decode to equal values. | `TestCompactAndPrettyEncoding` |
| AC3 | `ingest --raw` of a new bundle reproduces `findings.json` and `remediation.json` byte for byte; the compressed inputs are byte-identical across two runs with the same inputs. | `TestRawReplayNewLayout`, `TestCandidateInputsDeterministicGzip` |
| AC4 | An old-layout bundle (the existing `audit/testdata/golden/vuln-nextjs.run.json` fixture and one built in the test) is accepted by `report`, `enrich --offline` and `ingest --raw`; a bundle with both layouts is rejected. | `TestOldLayoutBundleStillRead` |
| AC5 | `remediation.json` has no `ledger` key by default. With `--evaluation-trace`, the trace exists, its digest is in `run.json`, each (project, action, package, version, result, reason, basis, integrity, edge results) appears once, and expanding it per copy and action reproduces, entry for entry, the ledger the previous build wrote for the same fixture. | `TestEvaluationTraceRoundTrip` in `audit/cli/recommendation_bundle_test.go` |
| AC6 | Every copy has a unique `id` within its project, equal across two runs and across `run` and `ingest --raw`; `remaining` and recommendation `covered` entries carry the matching `copy`; `plan.covered` is still a list of strings and `plan.covered_copies` has the same length and order. | `TestStableCopyIDs` in `audit/internal/facts` and `audit/cli` |
| AC12 | ID persistence across a fix: a before and after fixture pair, for npm and for pnpm, in which one copy is upgraded in place, one is removed and an unrelated dependency is added. The upgraded copy and every untouched copy keep their IDs; the removed copy's ID is absent; no ID contains or depends on a version. A copy with no path gets `anchor_fallback`. | `TestCopyIDsPersistAcrossFix` (fixtures `audit/testdata/ids/before`, `after`) |
| AC7 | Every golden and sample JSON under `audit/testdata/` that carries one of the four schema identifiers validates against its schema; a document with an unknown property, a wrong type or a missing required field fails in current mode with the JSON pointer of the fault; the existing evaluator-4-shaped fixture and a pre-change bundle with `ledger`, explicit `null` and `omitted_fields` validate in legacy mode. | `TestGoldensValidate`, `TestValidatorRejects` (table) in `audit/internal/schema` |
| AC8 | `docs/audit/schema/*.schema.json` are byte-equal to `audit/schema/*.schema.json`; every schema uses only the allowed keywords. | `TestPublishedSchemasMatchEmbedded`, `TestSchemaKeywordSubset` |
| AC9 | `ingest --raw --reevaluate` of an evaluator-4-shaped fixture succeeds offline, stamps the current evaluator and `reevaluated_from`, and makes no request; without the flag the same input fails with a message naming `--reevaluate`. | `TestReevaluateOlderBundle` (transport that fails the test on use) |
| AC10 | Size on a synthetic large graph (30 declared dependencies, 190 affected copies, 700 controller releases, built by `audit/internal/testgraph`): `remediation.json` is at most 2.0 MB and the bundle at most 10 MB. | `TestLargeGraphBundleBudget` |
| AC11 | Size on the saved bundles, when `ZAZZLES_AUDIT_SAVED_BUNDLES` names a directory holding `nodegoat/raw` and `vuln-nextjs/raw`: NodeGoat replays offline to a bundle of at most 10 MB with `remediation.json` at most 2.0 MB and `findings.json` at most 2.0 MB; vuln-nextjs re-evaluates offline to a bundle of at most 16 MB (its inputs alone compressed to 10.2 MB before null removal in a reviewer's measurement). This is the one test skipped by default, because the bundles are not in the repository; it is skipped when the variable is unset and the pull request states whether it ran. | `TestSavedBundleBudgets` in `audit/cli/saved_bundles_test.go`; measured values recorded in the run log |

AC10's graph builder is a new test helper, `audit/internal/testgraph`, that produces a
deterministic lockfile-shaped graph, tool output and candidate inputs from four integers. Later
specifications reuse it.

## 7. Verification scenarios

1. A CI job uploads the bundle as an artifact: the upload is about a seventh of its former size.
2. A developer debugging a rejected release runs with `--evaluation-trace --pretty` and reads
   the trace with `gunzip -c`.
3. An agent with an installed, unchanged skill runs intake: `findings.json` parses, the
   companion path and digest verify, and every field the skill names is present.
4. A maintainer replays the saved vuln-nextjs bundle with `--reevaluate` to compare evaluator
   results without the network.

All scenarios run offline. The saved-bundle check reads local files only.

## 8. Backward compatibility and migration

- `zazzles.audit/v1` consumers: added `id` on advisories. No removal.
- `zazzles.audit.remediation/v1` consumers: added `id` on copies, `copy` beside `location` on
  object entries, and `plan.covered_copies`; `plan.covered` keeps its type; `ledger` absent by
  default. Nothing in `agent/assets/skills/` reads `ledger`.
- Tools that read `raw/enrichment.json`, `raw/remediation.json` or `candidate-metadata.json`
  must read `findings.json`, `remediation.json` or `raw/remediation-inputs.json.gz`. The
  repository's own run tooling that produces `audit-replay.log` uses `ingest --raw` and needs no
  change.
- Installed skills: `process/01-intake.md` compares the companion's original bytes with
  `sha256`; compact bytes hash the same way. No skill text changes in this pull request.
- `docs/audit/findings-schema.md` keeps its prose and links each section to its schema file.

## 9. What the implementer must not change

`recommendationEvaluator`; any `schema` identifier; field names or meanings the skills use; the
manifest validation rules other than layout and the `--reevaluate` exception; `raw/projects/`
content; anything under `agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with AC7 and AC8 (schemas and validator against today's goldens), because they pin the
current shape before it changes. Then IDs, compact encoding, single copies and compressed
inputs, the trace, and re-evaluation. Regenerate goldens once, in one commit, and explain the
diff in the pull request. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC10 and AC12 pass; AC11 measured locally and recorded, or reported as not run.
- [ ] `docs/audit/` pages and `docs/audit/schema/` updated in the same pull request.
- [ ] No golden changed for a reason other than encoding, IDs or the absent ledger.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Commit a trimmed real bundle as test data? | Project owner | No; AC10 uses the synthetic graph and AC11 the environment variable |

## 12. Implementation prompt

Implement single-copy compact bundles, stable IDs, the four embedded schemas with their
validator, the evaluation trace and `ingest --raw --reevaluate` from this specification. Keep
every schema identifier and every field the skills read. Work offline. Report the measured
bundle sizes for AC10 and, if the saved bundles are available, AC11.

## 13. Implementation and review change log

No implementation changes recorded.
