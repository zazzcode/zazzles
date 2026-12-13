# 06 — Read-only Code Scan intake for the Agent

## Capability and required reading

Import a saved baseline into a private, reproducible work list. Read
[05](05-reviewer-view.md#decisions-and-invariants), [01](01-saved-reports.md#decisions-and-invariants),
[04](04-coverage-and-claims.md#evidence-contract), [the adapter boundary](audit-review.md#agent-boundary)
and [Agent input checks](../../../../agent/internal/input/json.go).

## Scope and review shape

One Agent PR. Add `agent/internal/codescan/{intake,wire,binding,ledger}.go`,
`agent/internal/codescan/{intake,binding}_test.go` and `agent/cli/scan_test.go`.
Modify `agent/cli/cli.go` for dispatch, `docs/agent/{README,how-it-works}.md` for discovery.
Add `docs/agent/code-scan-evidence.md` and `docs/agent/schema/zazzles.agent.scan-intake.v1.schema.json`
for the public interface. No changes to Scan or Audit, the controller, signed
state, existing commands, installation, dependency intake or package comparison.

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

Exit 0 returns the requested inspection or a bound result. Exit 2 returns diagnostic
JSON on requested binding with a hold, including `pin_mismatch`, `unbound_tree`,
`inputs_changed`, `scope_unknown` or `profile_incomplete`. Exit 1 reports invalid
input or command use with empty stdout. Never use `qualified` or `cleared` fields
that could be mistaken for a controller receipt.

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
