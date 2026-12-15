# 06 — Read-only Code Scan intake for the Agent

## Capability and required reading

Import a saved baseline into a private, reproducible work list. Read
[05](05-reviewer-view.md#decisions-and-invariants), [01](01-saved-reports.md#decisions-and-invariants),
[04](04-coverage-and-claims.md#evidence-contract), [the adapter boundary](audit-review.md#agent-boundary)
and [Agent input checks](../../../../agent/internal/input/json.go).

## Scope and review shape

One Agent PR. Add `agent/internal/codescan/{intake,wire,binding,ledger}.go`,
`agent/internal/codescan/{intake,binding}_test.go` and `agent/cli/scan_test.go`.
Keep bounded paired reads, the public Scan wire checks and passive Git
access in private same-package `pair.go`, `wire_scan.go` and `git.go` helpers.
Isolate platform-specific safe opens in `pair_open_unix.go` and
`pair_open_other.go`.
Split typed saved findings and manifest evidence semantics into
`wire_report.go`, `wire_protection.go`, `wire_manifest.go` and
`wire_judgment.go` in that package. Isolate the manifest object shape,
applied scope and coverage checks in `wire_shape.go`, `wire_scope.go` and
`wire_coverage.go`. Add `wire_shape_test.go`, `coverage_test.go` and
`ledger_test.go` for those invariants and the current job namespace.
Keep typed descriptors, nested witnesses, input observations and native
field checks in `wire_descriptor.go`, `wire_evidence.go`, `wire_inputs.go`
and `wire_native.go`.
Cover the derived facts and public projection in `descriptor_test.go`,
`evidence_test.go`, `inputs_test.go`, `judgment_test.go` and `projection_test.go`.
Use `wire_indices.go` and `wire_assessment.go` for native references
and assessment semantics. Add `indices_test.go`, `assessment_test.go` and
`fold_test.go` for reference, judgment and shared-record regressions.
Check the mode and applied selection in `request_test.go`.
Modify `agent/cli/cli.go` for dispatch, `docs/agent/{README,how-it-works}.md` for discovery.
Add `docs/agent/code-scan-evidence.md` and `docs/agent/schema/zazzles.agent.scan-intake.v1.schema.json`
for the public interface. No changes to Scan or Audit, the controller, signed
state, existing commands, installation, dependency intake or package comparison.

For per-use reporting add `agent/internal/codescan/intake_judgment.go` and
`intake_judgment_test.go`. Update the CLI, intake, wire, tests, guide and
schema above. Route the installed check through
`agent/assets/remediate/references/sources.md` and verify both copies in
`agent/install/source_navigation_test.go`. Keep the installer logic unchanged.

## Intake contract

`remediate scan-inspect REQUEST.json` reads versioned JSON. Require `schema`
`zazzles.agent.scan-intake/v1`, `bundle_dir`, and `mode` (`inspect` or `bind`).
Binding requires the full coverage profile and a trusted caller to supply `repository`, opaque `repository_id`,
`revision`, `tree`, `findings_sha256`, `manifest_sha256`, `scanner_sha256` and
`scope_sha256` from the approved run request and independently retained artifacts.
The scope pin hashes the canonical requested policy from 03, including the checks
digest. Bind actual applied scope separately. No trust is derived from the report root.
The trusted operator supplies a retained job record independently of report
content. Add `run_id`, `objective_sha256` and `expected_scope` to binding.
The objective digest pins the canonical expected full set of logical callers,
checks and component policy across the journey. Include contexts expected even
when they have zero uses. Pin the intended selection for this job separately.
A targeted run may bind to its own selection and leave full objective gaps.
A request from an unverified source has inspection value only. This CLI assumes
a trusted caller and cannot authenticate the truth of a supplied job record. The job record includes
the approved input inventory or an independently retained digest of the 03
canonical observation set, plus intended applied selection. Require the same
expectation for both readers in shared fixture tests of structural integrity.
Scan itself never qualifies a job.

An optional `carry_forward` set names each earlier item by repository, origin
run, revision/tree, manifest and report digests, policy, original Finding ID,
typed claim and caller references and optional opaque ticket reference.
Resolve against the retained origin. Reject duplicate, ambiguous or foreign
references. Preserve pending reconciliation when evidence is unavailable.

1. Read only fixed files through bounded root-relative opens. Apply 02 size and
   link rules. Check unique JSON keys including case aliases, versions, digest,
   length, references, typed field semantics and counts using the public contract.
   Never render first. Missing manifest on a saved v4/p7 report allows inspection
   with `manifest_missing`. Refer older formats to offline export. Reject malformed
   pairs atomically. Never execute report content or follow embedded file paths.
2. In bind mode compare the independently trusted repository identity, commit and
   tree against immutable Git objects. Verify each recorded target input's bytes
   or absence, clean stable state, scanner pin and expected scope. Check the
   [03 digest](03-inputs-and-scope.md#observations). Keep coverage losses visible
   even when the byte checks pass. Check repository-to-root mapping, input
   completeness against independent inventory, Git object format, immutable
   blobs, observed directory membership, missing paths and the actual selection.
   Use local read-only plumbing with hooks, filters, replacement objects and
   network fetches disabled. Unverifiable inventory or identity blocks binding.
   A submitted hash cannot authenticate itself.
3. Return `schema`, `kind: intake`, `binding`, `pins`, `items`, `counts`,
   `carry_forward`, `holds` and `next_steps`. Never echo source text or local roots.
   Use `sc-` plus SHA-256 over framed `scan-work/v1`, original report digest and
   Finding ID using the 03 framing. Retain the plain original key alongside it.
   This hash is local to one baseline. Resolve it only with the pinned
   origin above. Same bytes under different run pins can yield equal hashes
   but separate work. Reordering or regrouping changes the digest and can
   change local IDs. Preserve the original across rescans.
   Sort items by work ID. Keep selection, membership and status separate.
4. Each item references finding, use, entry, invocation, dispatch, caller and
   operation spans, claim descriptor, linked claims, independent assessment state,
   evidence blockers and original report. A grouped member remains an item.
   Reference spans by typed IDs and coordinates, omitting raw snippets and
   private paths. Keep the baseline ledger immutable. The operator retains
   original bytes, pins, ticket links and dispositions privately beyond the
   active queue. This command changes no journal or repository.

| Classification | Work list |
| --- | --- |
| `confirmed_vulnerability`, established `poor_practice` | Repair, with any holds attached |
| `needs_review`, `needs_evidence`, `supported_potential` | Investigate and list the evidence required |
| `protected_for_claim` | Preserve as a regression control |
| `not_applicable` | Retain as context outside the repair queue |
| Separate `practice_observations` | Count separately, never mint a vulnerability ID |

In both modes, flag each paired claim with an active blocker, unclassified
gap or unresolved judged limit. Also flag a claim with no coverage rows or
any directly referenced row that comparison cannot count as measured.
Use the same measurement and claim evidence predicates as comparison. Report one `coverage_incomplete` hold per affected work ID
(`sc-…`), alongside existing coverage-row diagnostics (`row:…`).
A resolved judged limit alone does not trigger that hold. These diagnostics
leave the saved classification, identities, binding and exit rules intact.

Exit 0 returns the requested inspection or a bound result. Exit 2 returns diagnostic
JSON on requested binding with a hold, including `pin_mismatch`, `unbound_tree`,
`inputs_changed`, `scope_unknown` or `profile_incomplete`. Exit 1 reports invalid
input or command use with empty stdout. Never use `qualified` or `cleared` fields
that could be mistaken for a controller receipt.

### Per-use judgment evidence

`scan-inspect --evidence REQUEST.json` adds `judgments` for a validated
coverage manifest only. Keep the default output byte-identical. Emit one
row per current Use ID in byte order, including folded members. An empty
ledger yields an empty array. Never infer a ledger from assessments or
join an earlier origin by Use ID alone. Retain outcome, reason, gate and
direct reuse origin. Set `execution_complete` only when the use and any
direct origin meet the comparison predicate for complete execution,
including all split groups and follow-ups. Count logical requests,
transport attempts and retries by use, excluding discovery. Keep the
original holds, classifications, binding, exit rules and size limits.
This projection cannot grant acceptance or change verification. Each row
also carries `api_model_id`, the use's saved `api_model.id`, or null when
absent or not a safe label. It lets triage tell apart operation contracts
of one kind ([08](../../agent/framework-rebuild/08-skills.md#triage-investigation-items)).

### Shared Agent limits and results

For 06–08 apply [02 pair rules](02-run-manifest.md#public-contract) and
the existing [request limit](../../../../agent/cli/cli.go) of 32 MiB.
Per invocation ceilings are 64 captures, 2 GiB cumulative pair bytes,
1,000,000 relation edges and 64 MiB encoded response. Count all inputs before
expansion, stream validated projections, bound fan-out before allocating,
and fail atomically with `size_limit` on excess. Never drop rows to fit.
Reject unsafe request files, unknown request fields and duplicate or aliased
keys. Reuse Agent input checks with exact field spelling. Share published
schemas and positive and negative vectors across readers. Leave Audit separate.
Each command uses its request schema identifier and discriminates results by
`kind`. Use 02 canonical encoding. Sort sets bytewise by typed ID, holds by
subject then reason, and preserve chronology. Validate before writing stdout.
Map diagnostic results to exit 2 only for new commands, preserving existing exits.

## Acceptance criteria

1. **AC1** — `TestScanInspectCorpus` recovers 772 items with the status totals
   in the measured baseline. All nine remain unbound. The shared fixture imports
   two items regardless of representative choice or array order.
2. **AC2** — `TestScanIntakeAtomic` rejects a broken final join, duplicate key,
   unsupported version, symlink and mismatched count without partial results.
   Include reciprocal but incompatible folds from 01, including outbound proof.
   Exercise exact and one-over bounds, including response and request size.
3. **AC3** — `TestScanBind` exercises valid clean Git pins, wrong repository, stale
   tree, changed report plus recomputed local digest, dirty input, different checks,
   missing auxiliary input, incomplete directory, changed applied selection
   and missing manifest. Only externally bound evidence passes binding.
4. **AC4** — `TestScanCarryForward` preserves earlier observations, linked claims
   and controls on repeated import. Isolate identical bytes under distinct
   run pins and reject foreign work references. Stable output excludes paths and raw text.
   Existing dependency CLI and signed journey tests remain green.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code scan-review-evidence...HEAD -- scan audit agent/internal/control agent/internal/intake agent/internal/comparison` and inspect
   `git diff --name-status scan-review-evidence...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

6. **AC6 — Claim evidence diagnostics.** A regression test must fail on the
   original implementation, then pass unchanged. Exercise inspection and
   successful binding, each claim evidence trigger and resolved controls.
   Cover an unmeasured row alone and one that remains after a limit resolves.
   Verify the original status and action and distinguish work from row holds.

7. **AC7 — Per-use execution.** Run `TestScanInspectJudgments`,
   `TestIntakeJudgmentExecution`, `TestIntakeJudgmentResponseLimit` and
   `TestInstallSourceNavigation`. Check both modes, standalone and empty
   evidence, invalid transport, skip gates, failed and disabled judgments,
   reuse, partial execution, retries, discovery, response limits and
   installed lookup instructions. Preserve both callers and default output.

## Test strategy and execution sequence

1. Start `TestScanInspectCorpus` with dual-reader parity on 05's portable fixture. Use independently
   computed expected IDs and a temporary Git history. Mutate private copies.
2. Implement `Inspect(Request) (Intake, error)`, `bind(Request, Manifest) []Hold`
   and `index(Report) ([]Item, error)` using typed wire fields, one pass per index
   and no cross-module internal imports. Keep 01–04 negative vectors in parity.
3. Add usage and dispatch, a schema distinguishing request and result by shape,
   recovery guidance and exit tests. Run Agent tests and compare both readers.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `agent-scan-intake` on `scan-review-evidence` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
Coordinate shared CLI hunks against the current parent. Leave unrelated Agent work untouched.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./agent/... -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/06-agent-intake.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on agent-scan-intake. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). Stable work requires an origin namespace and external expectations. Retest same-byte runs, holds, limits and 07 selection.

2026-12-13 · Implementation review · [Intake](#intake-contract) and
[limits](#shared-agent-limits-and-results). Split paired file I/O, saved wire
validation and passive Git access into private adapter helpers. Keep typed
findings and manifest semantics in separate same-package wire files. Keep the
public schema closed and preserve prior dependency handoff documentation.
Pin the full caller, check and component objective separately from
`expected_scope` and `inputs_sha256`. Applied selection retains zero-use
contexts, checks and exclusions. A targeted bound run carries objective
holds. An explicitly unavailable carry-forward origin stays pending.
The `retained` state records that a carried item resolved to its pinned
origin. Independent acceptance stays separate.
Preserve private originals and append later history outside the command.
Retest historic refusal and the separate corrected 772-item corpus, the
portable two-caller pair, malformed final joins, request and response
bounds, scope and inventory contradictions, and same-byte origin isolation.

2026-12-13 · Implementation · [Evidence validation](#intake-contract).
Keep structural checks for recorded protection evidence separate from
report indexing. Compare the two readers on positive records and on
single-field contradictions with recomputed local digests. Preserve
typed links and failure reasons. Do not reclassify saved evidence.
Use ingress to locate work, including separately registered callers at the
same logical entry. Neither an absent entry nor a different fingerprint
establishes a repair. Retest both the complete and targeted fixture.

2026-12-13 · Implementation · [Pair handling](#intake-contract).
Use the same supported hosts as the Scan pair reader. Fail closed when
the required file-open guarantees are unavailable. Retest ordinary Agent
builds independently. An interrupted publication with only a temporary
marker leaves the native report eligible for unbound inspection with
`manifest_missing`. Scan pair validation still rejects it. A malformed
final marker invalidates the pair. Check both outcomes explicitly.

2026-12-13 · Implementation · [Binding and limits](#shared-agent-limits-and-results).
Check group and job receipts against their recorded transport attempts
and declared budgets. Keep this accounting separate from evidence status
and origin binding. Require complete origin pins for pending items.
Count captures separately from references to work within a capture.
Retest transport omissions, invalid ordinals, pending carry, repeated
origin references and the per-invocation limits.

2026-12-13 · Independent review · [Evidence and origin checks](#intake-contract).
Validate closed manifest objects separately from additive findings.
Check producer grammar, repository identity and object IDs before
projecting pins. Verify that coverage accounts for the saved callers,
invocations and checks, including excluded callers. Compare the recorded
claim links, completion witnesses, status and control evidence against
the underlying records. A presentation label alone cannot remove repair
work. Reserve the current job's repository and run identity when joining
retained work, and require the requested and recorded repository to agree.
Retest malformed and missing fields, altered statuses, removed coverage,
unrelated callers, unsafe coordinates and conflicting prior pins. Preserve
legitimate same-byte executions under distinct run identities.

2026-12-13 · Implementation · [Native records and typed claims](#intake-contract).
Reconstruct the descriptor from the saved caller, entry, operation, operands
and component references. Compare absent values and derived unknowns as
well as recorded values. Keep the candidate family in `kind` and the
operation from the sink in `claim.operation_kind`. For example,
`xss_candidate` can describe `html_output` or `template_output`.
An unrecorded operation stays unknown. Check recorded file hashes and
spans for nested evidence, including control witnesses. Validate the
dispatch and both linked endpoints even for standalone inspection.
Retest changed routes, missing fields, malformed Unicode, contradictory
links, invalid support, and the optional empty findings collection.

2026-12-13 · Implementation · [Execution records](#intake-contract).
Validate distinct input observations and their ordering before computing
the full-read digest. Treat a clean state with contrary limits as invalid.
Keep question versions, analysis guidelines, limiting reasons and
scheduler decisions consistent with the saved judgment evidence.
Retest independent changes to gates, attempts, input states and provenance.
Check every projected claim field against the retained manifest and
repeat the indexed lookups on the four offline controls.

2026-12-13 · Implementation · [Native references](#intake-contract).
Apply native control and dependency checks to standalone files and all
paired profiles. Validate each reference against its owning use, evidence
list or guard list. Treat an omitted or null dispatch stage as zero and
reject negative stages. Require supported discharges, consistent groups
and evidence omissions. A saved reuse reference must agree with the
judgment ledger for every outcome. Retest missing, null, malformed and
out-of-range coordinates, skipped work and contradictory reuse records.

2026-12-13 · Implementation · [Work list and limits](#shared-agent-limits-and-results).
Derive `linked_finding_ids` only from reciprocal typed Use ID links.
Directional related findings remain available in the original evidence.
Preserve separate obligations even when several callers share a helper.
Compute shared fold evidence and source coordinates once per record.
Retest directional relationships, the original and corrected fixture
accounting, large groups, and an incompatible last member.

2026-12-13 · Implementation · [Requests and capture limits](#shared-agent-limits-and-results).
Apply the closed request contract for the requested mode before reading
a bundle. A binding field in an inspection is invalid even when empty.
Reject unsupported runner names, invalid discovery limits and malformed
exclusions as invalid requests. Preserve the binding hold for a valid
selection that differs from the approved evidence. Apply the 64-capture
limit to the current capture and distinct origin captures. Many work
references may share a single origin. Retest the request schema and CLI
with both shared references and a genuine overflow of distinct captures.

The remediation pilot exposed incomplete baseline claims only during later
comparison. [The intake contract](#intake-contract) now projects the existing
comparison predicate as a work-level diagnostic. [AC6](#acceptance-criteria)
covers both modes, including claims whose only gap is a linked row.

2026-12-14 · Pilot review · [Per-use judgment evidence](#per-use-judgment-evidence).
Two completed assessments can share one transport. Add opt-in execution
records so operators can reconcile each caller before retrying. Retest
the default and expanded forms with the same evidence under AC7.

## Declared logging evidence

Read the [logging contract](logging-privacy-checks.md) without importing Scan
in production. Match requested and applied pins, every selected invocation,
the complete call, arguments, source keys, limits and reciprocal use membership.
Reject contradictory proof, changed policy and naked completion. Preserve both
the generic finding and its holds. An observed constant without a finding
carries no repair or acceptance credit. Test both positive outcomes, unknown
operations and forged evidence through independent intake. Replay prior inputs.

2026-12-14 · Triage scope review · Judgment rows add `api_model_id` under
`--evidence` only. Default bytes, holds, exits and limits are unchanged.
