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
  `(bundle).restoreCopies` in `audit/cli/copy_evidence.go` (today it requires the re-derived
  companion to equal the saved bytes); `readBundle` and `ingestRaw` in `audit/cli/ingest.go`;
  `restoreCandidateInputs`, `(*candidateEvidence).Releases` (which consults
  `CandidateRelease.Omitted`) and the `(*candidateEvidence).encode` method in
  `audit/cli/candidate_evidence.go`; `completeRelease` and `terminalRelease` in
  `audit/internal/facts/candidate_routes.go`;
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
| `audit/testdata/golden/*`, `audit/testdata/enrich/*`, `audit/testdata/recommendations/*` | Modified | Regenerated compact goldens; `audit/testdata/recommendations/legacy08/` stays an old-layout fixture and is not regenerated |
| `audit/internal/testgraph/` | New | Test helper that builds a deterministic lockfile-shaped graph, tool output and candidate inputs from three integers |

### Bundle layout

| Before | After |
| --- | --- |
| `findings.json` and `raw/enrichment.json` (same bytes) | `findings.json` only. `run.json` `advisory_evidence.path` is `findings.json` |
| `remediation.json` and `raw/remediation.json` (same bytes) | `remediation.json` only |
| `candidate-metadata.json` and `raw/remediation-inputs.json` (same bytes) | `raw/remediation-inputs.json.gz` only. `run.json` `candidate_inputs.path` names it; its digest covers the compressed bytes |
| Indented `findings.json`, `remediation.json` | Compact: `encoding/json` without indentation, one trailing newline. `--pretty` on `run`, `ingest` and `enrich` restores two-space indentation |
| `raw/run.json` | Unchanged, indented |

gzip output is deterministic: no file name, no modification time, default compression level.
The compressed inputs omit only fields whose value is `null` or absent, that is, unknown. A
known-empty map or list is written as `{}` or `[]` and decoded as known-empty, because the
evaluator distinguishes the two (`completeRelease` requires every dependency map to be known, and
`terminalRelease` requires them known and empty). The decoder treats an absent field as before it
treated `null`. Because known-empty values are written, `omitted_fields` is not written any more;
the decoder still honours `omitted_fields` when it reads an old file. `integrity` and `tarball`
are always kept as captured. The 256 MiB candidate-evidence limit
(`freshness.CandidateEvidenceBytes`) applies to the decompressed bytes.

Reading an old-layout bundle: when `run.json` names `raw/enrichment.json` or an uncompressed
`raw/remediation-inputs.json`, those paths are read as before. A bundle that carries both
layouts is invalid.

`--pretty` is recorded in `run.json` as `run.options.pretty`, and `ingest --raw` honours the
recorded value, so a pretty bundle replays to pretty bytes.

### Raw replay source

`audit ingest --raw <dir>` accepts the bundle directory or its `raw/` child. In both cases it
reads `run.json` from the `raw/` folder and resolves `findings.json` and `remediation.json`, which
now live only at the top level, in the bundle directory. A `raw/` folder kept alone replays tool
evidence only: when its `run.json` names `advisory_evidence` or a remediation companion at the top
level and that file is absent, ingest fails with a message naming the missing file. This amends
the [08A](../08a-run-record-and-totals.md) rule that `raw/` alone is a replay input; README
section 10 records the amendment.

**Old-layout companions.** For a bundle written before this change, `ingest --raw` cannot
reproduce the saved companion bytes, because the new build adds fields. The saved companion is
verified against its manifest digest, and the re-derived companion must equal the saved one as
decoded values after `id`, `copy`, `covered_copies`, `anchor` and `anchor_fallback` are removed
from the new one and `ledger` from the saved one. `restoreCopies` keeps its byte comparison for
new-layout bundles. The 64 MiB companion limit (`copyByteLimit`) applies to the bytes read for an
old bundle and to the compact bytes written for a new one.

### Flags

| Flag | Commands | Meaning |
| --- | --- | --- |
| `--pretty` | `run`, `ingest`, `enrich` | Indent `findings.json` and `remediation.json` |
| `--evaluation-trace` | `run`, `ingest`, `enrich` (with `--remediation-facts`) | Write `raw/evaluation-trace.jsonl.gz` and record its path and digest in `run.json` as `evaluation_trace` |
| `--reevaluate` | `ingest` with `--raw` | Accept a saved bundle whose `candidate_evaluation_version` differs from the current evaluator, and re-run candidate evaluation on its saved inputs |

`ingestRaw` today accepts only `--out`, `--replace` and `--raw`; it gains `--reevaluate`. With
`--raw`, the encoding follows the recorded `run.options.pretty`, so `--pretty` is not accepted
there.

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
| `remediation.json` `projects[].copies[]` | `anchor` | The copy's anchor string, written beside `id` so a consumer can see what the ID was built from |
| `findings.json` `projects[].libraries[].advisories[]` | `id` | The advisory's primary ID: the first GHSA ID in `ids`, else the first CVE, else the first entry |
| `remediation.json` `candidates[].recommendations[]` | `id` | Unchanged (64 hex digits). Consumers may cite the first 12 |

**Copy anchor.** The anchor identifies a copy without its version, so the ID survives an upgrade
of that copy. It is the repository-relative manifest path (the project `dir` joined with the
route's `manifest`), then the edge names along the path, without versions, joined by `>`: for
example `package.json>express>body-parser>qs`. An edge name is the name the parent uses for the
dependency, taken from the graph nodes at the route's `locations`, so an alias (`"b": "npm:a@1"`)
gives a different anchor from the package it resolves to. Among the copy's `paths[]`, the path
used is the shortest, then the first in byte order of the joined string. The same rule serves
every ecosystem; where one version of a package is installed, the anchor is usually the manifest
path and one or two names.

When two copies of one project still share an anchor, each appends `#` and its locator to the
anchor and carries `anchor_fallback: true`. A copy with no path from any declaration uses
`unattributed>` plus its locator and also carries `anchor_fallback: true`. Such IDs can change
when the locator does.

Stated limit: a copy's ID changes when the path its anchor was built from disappears, or when a
shorter or byte-earlier path to the copy appears, even if the copy itself remains. The before and
after audit then show one copy gone and one new; the digest's counts are unaffected.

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
| `zazzles.audit.run.v1.schema.json` | `raw/run.json` | `false`, except the same ecosystem-input objects, which `run.json` embeds |
| `zazzles.audit.candidate-inputs.v1.schema.json` | The decompressed inputs | `false` |

Each property has a one-sentence `description`. `release_evidence[].support` and
`candidates[].groups` descriptions begin with `Deprecated:`. The validator in
`audit/internal/schema` implements exactly the keyword subset and fails on any other keyword, so
a schema cannot silently use an unchecked rule. `zazzles.audit.dependency.v1.schema.json` is
added by specification 03 and `audit query schema` by 05.

**Later specifications change the schemas they extend.** Every schema object here is
`additionalProperties: false` (except the ecosystem-input objects of `findings.json`), so a field
added without a schema change fails validation. Every later specification that adds a field, a
note code or an enum value lists the schema file it changes in its scope table, and changes the
schema, its published copy under `docs/audit/schema/` and the goldens in the same pull request.

**Old bundles.** New fields (`id`, `anchor`, `copy`, `covered_copies`, `anchor_fallback`,
`evaluation_trace`, `timings`, `cache`, `reevaluated_from`, `run.options.pretty`) are not
`required`. `ledger`, `omitted_fields` and nullable types stay in the schemas, marked
`Deprecated:`, and fields that only evaluators 3 and 4 wrote are accepted. A bundle is validated
in one of two modes chosen from its own `run.json`: **current** when the layout is the new one and
`candidate_evaluation_version` equals this build's evaluator or is absent, else **legacy**.
Legacy mode applies the same schema with `additionalProperties` treated as `true` on every object
and `required` limited to the top-level `schema` const; the types and enums of known properties
still apply. `audit query validate` (05) reports `valid`, `valid-legacy` or the
first error, and no command refuses a bundle that is valid in legacy mode.

### Re-evaluation

`audit ingest --raw <dir> --reevaluate --out <new>`:

- validates the saved manifest as today except for the evaluator equality check;
- rebuilds findings from the saved tool outputs, restores the saved candidate inputs, and runs
  the current evaluator with the saved `candidate_assessed_at` and saved options;
- makes no request; a package the current evaluator asks for that the inputs lack is answered
  with a `CandidatePackage{Reason: "metadata_limit"}` for that package only (today
  `useLimitedSnapshot` replaces every package; this is a new per-package path), and the packages
  the inputs hold are answered from them unchanged;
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
| AC2 | `findings.json` and `remediation.json` contain no newline before the final byte by default and are indented with `--pretty`; both forms decode to equal values; `--pretty` is recorded as `run.options.pretty` and `ingest --raw` of a pretty bundle reproduces the indented bytes. | `TestCompactAndPrettyEncoding` in `audit/cli/bundle_test.go` |
| AC3 | `ingest --raw` of a new bundle reproduces `findings.json` and `remediation.json` byte for byte; replay from the bundle directory and from its `raw/` child give the same bytes; a `raw/` folder copied alone fails with a message naming the missing `findings.json` or `remediation.json`; the compressed inputs are byte-identical across two runs with the same inputs. | `TestRawReplayNewLayout`, `TestCandidateInputsDeterministicGzip` in `audit/cli/bundle_test.go` |
| AC4 | The old-layout bundle `audit/testdata/recommendations/legacy08/raw/` and one built in the test are accepted by `report`, `enrich --offline` and `ingest --raw`; for each, the saved companion matches its manifest digest and the re-derived companion equals it as decoded values once `id`, `copy`, `covered_copies`, `anchor` and `anchor_fallback` are removed from the new one and `ledger` from the saved one; a bundle with both layouts is rejected. | `TestOldLayoutBundleStillRead` in `audit/cli/bundle_test.go` |
| AC5 | `remediation.json` has no `ledger` key by default. With `--evaluation-trace`, the trace exists, its digest is in `run.json`, each (project, action, package, version, result, reason, basis, integrity, edge results) appears once, and expanding it per copy and action reproduces, entry for entry, the ledger the previous build wrote for the same fixture. | `TestEvaluationTraceRoundTrip` in `audit/cli/recommendation_bundle_test.go` |
| AC6 | Every copy has a unique `id` and an `anchor` within its project, equal across two runs and across `run` and `ingest --raw`; an aliased dependency (`"b": "npm:a@1"` beside a direct `a`) gives two distinct anchors; two copies that would share an anchor append `#<locator>` and carry `anchor_fallback: true`; `remaining` and recommendation `covered` entries carry the matching `copy`; `plan.covered` is still a list of strings and `plan.covered_copies` has the same length and order. | `TestStableCopyIDs` in `audit/internal/facts` and `audit/cli` |
| AC7 | Every golden and sample JSON under `audit/testdata/` that carries one of the four schema identifiers validates against its schema; a document with an unknown property, a wrong type or a missing required field fails in current mode with the JSON pointer of the fault; an evaluator-4 fixture (built in the test from a new-layout fixture bundle by rewriting `candidate_evaluation_version` to 4 and recomputing the digests) and the pre-change `legacy08` bundle with `ledger`, explicit `null` and `omitted_fields` validate in legacy mode; in legacy mode an unknown property and a missing non-top-level field pass and a wrong type or enum value fails; a new-layout bundle with no `candidate_evaluation_version` validates in current mode. | `TestGoldensValidate`, `TestValidatorRejects` (table) in `audit/internal/schema` |
| AC8 | `docs/audit/schema/*.schema.json` are byte-equal to `audit/schema/*.schema.json`; every schema uses only the allowed keywords. | `TestPublishedSchemasMatchEmbedded`, `TestSchemaKeywordSubset` |
| AC9 | `ingest --raw --reevaluate` of the evaluator-4 fixture of AC7 succeeds offline, stamps the current evaluator and `reevaluated_from`, and makes no request; without the flag the same input fails with a message naming `--reevaluate`. | `TestReevaluateOlderBundle` in `audit/cli/bundle_test.go` (transport that fails the test on use) |
| AC10 | Size on a synthetic large graph (30 declared dependencies, 190 affected copies, 700 controller releases, built by `audit/internal/testgraph`): `remediation.json` is at most 2.0 MB and the bundle at most 10 MB. | `TestLargeGraphBundleBudget` in `audit/cli/bundle_test.go` |
| AC11 | Size on the saved bundles, when `ZAZZLES_AUDIT_SAVED_BUNDLES` names a directory holding `nodegoat/` and `vuln-nextjs/`, each a whole bundle directory (top-level files and `raw/`): NodeGoat replays offline to a bundle of at most 10 MB with `remediation.json` at most 2.0 MB and `findings.json` at most 2.0 MB; vuln-nextjs re-evaluates offline to a bundle of at most 16 MB (its inputs alone compressed to 10.2 MB before null removal in a reviewer's measurement). This is the one test skipped by default, because the bundles are not in the repository; it is skipped when the variable is unset. The lead of the implementing session runs it with the variable naming copies of the saved audits, and the pull request states the result or "not run". | `TestSavedBundleBudgets` in `audit/cli/saved_bundles_test.go`; measured values recorded in the run log |
| AC12 | ID persistence across a fix: a before and after fixture pair, for npm and for pnpm, in which one copy is upgraded in place, one is removed and an unrelated dependency is added. The upgraded copy and every untouched copy keep their IDs; the removed copy's ID is absent; no ID contains or depends on a version. A copy with no path gets `anchor_fallback`. | `TestCopyIDsPersistAcrossFix` in `audit/internal/facts` (fixtures `audit/testdata/ids/before`, `after`) |
| AC13 | A release with a known-empty dependency map and a release with an unknown one round-trip through the compressed inputs distinctly (`{}` against absent); `completeRelease` and `terminalRelease` give the same answers before encoding and after decoding; an old file with `omitted_fields` still decodes as before; replay of that fixture reproduces the companion byte for byte. | `TestCandidateInputsKeepKnownEmpty` in `audit/cli/candidate_evidence_test.go` |
| AC14 | An advisory's `id` is the first GHSA ID in `ids`, else the first CVE, else the first entry. | `TestAdvisoryPrimaryID` (table) in `audit/internal/model` |
| AC15 | `--reevaluate` answers a package the current evaluator asks for that the saved inputs lack with `metadata_limit` for that package only; every package the inputs hold is evaluated from them as without the missing one. | `TestReevaluateMissingPackageIsMetadataLimit` in `audit/cli/bundle_test.go` |

AC10's graph builder is a new test helper, `audit/internal/testgraph`, that produces a
deterministic lockfile-shaped graph, tool output and candidate inputs from three integers:
declared dependencies, affected copies and controller releases. Later specifications reuse it.

Saved-bundle tests (AC11 here, 03 AC13, 05 AC9) are run by the lead of the implementing session
with `ZAZZLES_AUDIT_SAVED_BUNDLES` naming copies of the saved audits; each pull request states the
result or "not run".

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

- [ ] AC1 to AC10 and AC12 to AC15 pass; AC11 run by the lead and recorded, or reported as
  "not run".
- [ ] `audit/testdata/recommendations/legacy08/` is unchanged and still read (AC4, AC7).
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

- 2026-12-08, third review (independent read and bundle sampling): S18 applied — compressed
  inputs omit only unknown values, known-empty maps and lists are kept, `integrity` and `tarball`
  always kept, AC13 `TestCandidateInputsKeepKnownEmpty`; S19 applied — `ingest --raw` accepts the
  bundle directory or `raw/`, `raw/` alone fails naming the missing file, 08A amended, AC3 and
  AC11 layout; S20 applied — old-layout companions compared as decoded values without the new
  fields, 64 MiB limit on bytes read or written, AC4 on `legacy08`; S21 applied — AC4 names
  `legacy08`, evaluator-4 fixture built in the test, legacy mode relaxes `required` to the
  top-level `schema` const, missing evaluator version is `current` in the new layout; S22 applied
  — `anchor` beside `id`, edge names from the graph so aliases differ, `#<locator>` fallback, alias
  case in AC6; S23 applied — AC14 `TestAdvisoryPrimaryID`, AC15
  `TestReevaluateMissingPackageIsMetadataLimit`, `run.options.pretty` honoured on replay (AC2),
  256 MiB limit on decompressed bytes, `audit/internal/testgraph` in scope with three integers,
  AC12 after AC11, saved-bundle tests run by the lead; S30 applied — later specifications list the
  schema files they change; S12 applied — a shorter or byte-earlier path also changes a copy ID.

- 2026-12-08, implementation. Measured: the synthetic large graph gives `remediation.json`
  0.90 MB and a 1.49 MB bundle (AC10). The saved NodeGoat audit replays to 9.57 MB (from
  70.4 MB), with `findings.json` 1.79 MB, `remediation.json` 1.72 MB and compressed inputs
  1.41 MB; the saved vuln-nextjs audit re-evaluates from evaluator 4 to 11.58 MB (from
  161.5 MB), of which the compressed inputs are 10.07 MB (AC11, run by the lead). Choices where
  this specification was silent:
  - The ledger is never written into `remediation.json`, with or without `--evaluation-trace`,
    so the companion has the same bytes either way. A replay writes no trace.
  - The advisory `id` is derived when findings are encoded and is not stored; decoding rejects
    an `id` that is not the primary ID of `ids`.
  - The anchor takes the byte-smallest edge name between two consecutive locations, and the
    locked package name when the graph gives no edge name. A colliding ID grows from 10 hex
    digits to 16, then to 64.
  - `copy` is omitted when a location has no assessed copy, and `plan.covered_copies` holds an
    empty string in that position to keep length and order.
  - A bundle is old-layout when `advisory_evidence` names `raw/enrichment.json`, the inputs are
    uncompressed, or `raw/remediation.json` exists; new-layout signals together with a `raw/`
    duplicate are rejected as mixed.
  - `--reevaluate` needs a saved `candidate_assessed_at`, so a bundle with no evaluator version
    is refused; it is accepted when the saved version already equals the current one; the
    `metadata_limit` answers it synthesises are written into the new inputs so the result
    replays. `--reevaluate` without `--raw`, `--evaluation-trace` without
    `--remediation-facts`, and `--pretty` with `--raw` are usage errors.
  - `enrich --pretty` rewrites `run.options.pretty` with that call's value.
  - The AC10 graph shares vulnerable packages among groups of five declared dependencies, as
    the NodeGoat graph does; with every dependency sharing every package the companion was
    2.43 MB, driven by `recommendations[].remaining`.
  - The schemas were derived from the Go types and checked against the goldens before any
    output changed. About 150 properties have hand-written descriptions; the rest are formed
    from the field's Go documentation.
  - Outside the scope table, minimally: `audit/schema/embed.go`, `audit/cli/evaluation_trace.go`,
    `audit/cli/run_record.go`, `audit/internal/model/run_record.go`,
    `audit/internal/facts/recommendation_types.go` and
    `audit/internal/freshness/candidate_encoding.go` (split from `candidates.go`).
- 2026-12-08, independent review of the pull request (no blocking finding; 4 pebbles, 1 sand),
  all fixed:
  - The 64 MiB companion limit is always measured on the compact bytes, so `--pretty` keeps or
    drops candidates exactly as a compact run does (`TestCompanionLimitIgnoresPretty`). A
    new-layout bundle recorded as pretty may therefore be read up to four times that limit.
  - The open objects of each schema are pinned by `TestSchemaOpenObjects`: `Input`,
    `PythonInput` and `PythonMarkers` in the findings and run schemas, none elsewhere.
  - `TestDeprecatedDescriptions` asserts the `Deprecated:` prefix on the four deprecated
    properties.
  - The remediation schema gains enums for the closed lists the evaluator writes (`action`,
    `status`, `result`, `resolves_status`, `change_size`, `coverage`, `eligibility`,
    `advisory_scope`). `reason` properties stay strings, because the evaluator composes them.

