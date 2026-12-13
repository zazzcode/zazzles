# 07 — Reconcile original claims across revisions

## Capability and required reading

Compare two independently pinned captures without losing original work IDs.
Read [06](06-agent-intake.md#intake-contract), [claim identity](04-coverage-and-claims.md#identity-rules),
[Audit comparison evidence](../../../../docs/audit/findings-schema.md#comparison-evidence)
and [the existing review boundary](../../agent/framework-rebuild/05-refactor-and-behavior.md#implementation-contract).

## Scope and review shape

One Agent comparison PR. Add `agent/internal/codescan/{compare,match,coverage}.go`,
`agent/internal/codescan/{compare,match}_test.go`, `agent/cli/scan_compare_test.go`
and `docs/agent/schema/zazzles.agent.scan-comparison.v1.schema.json`. Modify
`agent/cli/cli.go` and `docs/agent/code-scan-evidence.md` for this command only.
Exclude automatic patching, matching by model, signed verification, approval and
dependency clearance. Do not change the baseline reader.

## Comparison contract

`remediate scan-compare REQUEST.json` takes schema `zazzles.agent.scan-comparison/v1`,
`before` and `after` binding requests from 06, an optional sorted `work_ids` subset
(default all originals), and optional `relationships` containing original IDs,
candidate Finding IDs, mapping kind and independent review reference.
Scope all edges to both capture pins including run IDs. Verify the complete
mapping set against an independently supplied review record with reviewer,
decision, caller evidence and exact edge-set digest. Absent review leaves a hint. Reject
empty explicit selections, duplicates, foreign IDs and mappings between incompatible
claims. Never silently shrink the full regression set to the selected work.

Return schema, `kind: comparison`, versioned `algorithm`, ordered side pins, objective
IDs, a deterministic `comparison_id`, `rows`, `candidates`, `new`, `regressions`, `holds` and
separate whole and selected counts. Hash the framed schema, algorithm, ordered
manifest and report digests, both repository pins, run IDs, requested policy and objective
digests, canonical selection and reviewed mapping bytes with 03 framing.
Use [06 bounds and ordering](06-agent-intake.md#shared-agent-limits-and-results).
Order rows by original work ID, candidates by Finding ID and edges by both IDs.
Each original has exactly one row with its work ID, relation,
candidate IDs, evidence references, coverage changes, outcome, reasons and next action.
List every candidate exactly once in the candidate inventory with reverse links,
including ambiguous candidates. Do not count a merge as multiple new findings.

### Matching and outcome rules

Derive an in-memory candidate index in the reader within verified repository
lineage. Hash the 03 length-framed fields `claim/v1`, language, entry kind,
logical entry, caller context, claim kind, check, component, operation and
operand role. Encode each structured field as canonical JSON. Use typed
language-specific qualified symbols and exact case. For HTTP use uppercase
method and exact route pattern, browser event and target, GraphQL operation
and qualified field, or gRPC service and method. Preserve receiver or instance
distinctions. Unsupported kinds and missing discriminators stay uncertain.
Exclude line positions, messages, severity, status and presentation groups.
Keep component versions and evaluator policy as separate compatibility gates.
[Snapshot IDs](../../../../scan/internal/analysis/entry_ids.go) include source
coordinates and [SARIF groups](../../../../scan/internal/report/sarif.go)
can collapse callers. Neither suffices for matching after movement.

Keep every hash bucket and compare structured facts. Build the complete
compatible graph before choosing edges. Prefer a compatible exact ID only
when independent typed evidence distinguishes that occurrence on both sides.
Otherwise require unique reciprocal equivalence. A duplicate same-operand
operation without a discriminator holds all competitors even if one ID survived.
Do not persist another ID. Reconcile the union of expected and observed
contexts even when both inventories are empty. Report scope holds separately.

1. Check repository lineage and compare effective coverage for each original
   caller, check and claim. Compare policy inputs, build, enabled components,
   guidelines, model/questions, completeness, limits and actual judgment.
   A changed ID or input digest is expected after edits. A narrower scope, stale
   assessment or unknown coverage holds the affected row. A changed evaluator
   requires a fresh baseline on the original tree under the candidate policy.
   Keep the old evidence and reconcile the two baselines separately.
2. Match identical snapshot ID plus compatible claim and caller first. For changed
   IDs use a unique, reciprocal logical match with typed entry, caller, check,
   operation and operand evidence. Label `matched` or `moved` and retain the basis.
   Tied or weak candidates are `ambiguous`. An unmatched baseline is `missing`.
   Do not choose by closest line, display text, category, first match or counts.
3. Require explicit reviewed edges for `split` and `merged`. Validate each edge
   against the side pins, claim and caller evidence. Retain every original through
   a merge. Record partial success per successor. Untrusted proposed relationships
   remain review hints. All successors require evidence before an original can
   progress. A claimed intentional removal goes to independent removal review.
4. Use the following outcomes. A single actionable successor keeps the original
   open even when others improve. Keep any holds alongside that result.

| Observation | Outcome and next step |
| --- | --- |
| Same actionable issue remains | `open`, repair and rescan |
| Same claim now supported as protected with comparable coverage | `candidate_resolved`, verify intended behavior and protection |
| Independent practice claim remains despite a protected security claim | `open` for that practice |
| Missing, newly inapplicable, ambiguous, weaker coverage or failed judgment | `held`, explain what evidence or new scan is needed |
| Previously protected, now actionable or protection lost | `regressed`, investigate and restore or explicitly review the change |
| Preserved protection or unchanged out-of-scope context | `unchanged`, retain control |
| No original relationship | Inventory as `new`, classify with 06 and flag new actionable findings |

Keep relation, outcome and holds separate. Report one outcome per successor.
For multiple successors retain every reason and summarize in descending
precedence `regressed`, `open`, `held`, `candidate_resolved`, `unchanged`.
Require positive protection for every repair successor before advancing.
A Review claim needs investigation until independently disposed. A newly
actionable previously inapplicable claim enters open work. Lost evidence
alone is a hold. An ambiguous candidate is inventoried once with possible
reverse links and is never simultaneously new. Report unresolved Review items separately.
Changed coverage or a changed tool can
make an issue newly observed. Label it `introduced` only with comparable prior
coverage and evidence linking it to the change. Preserve unclassified additions.
An empty baseline yields `no_baseline_findings`, never a repair count. Exit 0 for
a computed comparison, 2 with diagnostic JSON for binding or comparability holds,
1 with no partial output for invalid input.
On invalid binding return diagnostics only for that hold. For authentic
narrower captures return all rows with local holds and exit 2. A computed
comparison with open work but no comparison hold exits 0 and stays advisory.

## Acceptance criteria

1. **AC1** — `TestScanRelations` moves a helper, duplicates a similar operation,
   then splits and merges callers. Force a hash collision, identical typed
   operations and an exact-ID competitor. Reorder sets under fixed pins for
   byte stability. Regrouped report bytes require new pins with the same links.
   Ambiguity never resolves by ordering. Duplicate or foreign mappings fail.
2. **AC2** — `TestScanPartialRepair` uses the two-caller fixture. One protected
   caller advances, one excluded caller is held. A split with one open successor
   stays open. Removing one claim cannot close a linked practice.
3. **AC3** — `TestScanComparisonDrift` holds changed checks, tool, model, cap loss,
   missing path or stale pin. An unrelated resolved gap does not hold another row.
   A same-tree evaluator change is separated from source regressions.
4. **AC4** — `TestScanWholeRegression` reports a new finding and lost protection
   outside the requested subset even when total counts fall. Include zero-to-zero,
   zero-to-new and equal-count replacement cases. No result is a signed clearance.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code agent-scan-intake...HEAD -- scan audit agent/internal/codescan/intake.go agent/internal/control` and inspect
   `git diff --name-status agent-scan-intake...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Start `TestScanPartialRepair` red on the omitted second caller. Extend the 05 fixture in temporary
   history with moved, split, merged and deliberately removed operations. Hand-label
   the relationship graph and compare sets in both directions.
2. Implement `Compare(RequestPair) (Comparison, error)`, `relate(before, after []Item) []Relation`
   and `coverageDelta(original Item, after Intake) []Hold`. Index once by identity
   and retain collisions. Keep separate relation, outcome and evidence fields.
3. Add CLI fixtures for exit behavior, deterministic receipts and invalid references.
   Document how to resolve each hold and when to take a new baseline.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `agent-scan-comparison` on `agent-scan-intake` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
Keep the baseline immutable. A smaller report never substitutes for verified resolution.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./agent/internal/codescan ./agent/cli -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/07-revision-comparison.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on agent-scan-comparison. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). A hash hit may mask a collision or split. Retest full reciprocal inventory, scope union and 08 recurrence.
