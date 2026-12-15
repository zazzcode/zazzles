# 07b — Skip gate on the saved use

Parent: [Remediation evidence](README.md). Related: the packet judgment view in
[01 §4.5](01-work-item-packet.md#45-judgment) and the label fix in [07a](07a-judgment-incomplete-label.md).
Recommendation: **follow-up** — the packet already shows, from the manifest, why a use was not assessed; this slice
makes `findings.json`, HTML and SARIF state it without the manifest.

## 1. Capability

When the scheduler skips or cuts a use, Code Scan saves the gate code on the use as `uses[].assessment_gate` (a new
top-level use field, not inside `assessment`, so no request or Use ID changes). The finding's `uncertainty` states it
with a fixed sentence, HTML shows a "Not assessed" label and a count by gate, and SARIF carries
`scan.assessmentGate`.

## 2. Required reading

- Code: `scan/internal/judge/schedule.go` (`Client.plan`: `family_filter`, `evidence_gate`, `observation_only`
  through `rec.skip`; `request_cap`, `request_preflight` through `rec.cut`), `accounting.go`;
  `scan/internal/report/findings.go` (`describe`); `scan/internal/judge/bundle.go` (request fields are built one by
  one); `scan/internal/parse/entry_context.go` (the Use ID hash covers kind, sink, dependencies, context and check);
  `agent/internal/codescan/wire_scan.go` (`scanUse`), `wire_judgment.go` (gate validation).
- [Saved findings: coverage and judgment evidence](../../../../docs/scan/findings-schema.md#coverage-and-judgment-evidence).

## 3. Invariants

1. Scheduling, requests, statuses and Use IDs are unchanged.
2. The saved gate equals the manifest ledger's gate code for the same use; both readers validate this in the same PR.
3. Sentences come from a fixed table and describe the gate only.

## 4. Contract

- `CandidateUse.AssessmentGate string json:"assessment_gate,omitempty"`, set at the same points that record the gate
  in accounting, with the same code: `family_filter`, `evidence_gate`, `observation_only`, `request_cap`,
  `request_preflight`.
- `describe` appends "Not assessed: SENTENCE" with SENTENCE from the 01 table D meaning for that gate (without the
  quantities when they are not on the use).
- HTML: label on the finding and, in the summary, a count per gate. SARIF: `scan.assessmentGate`.
- Saved validation (`scan/internal/analysis/saved_evidence.go` and `agent/internal/codescan/wire_judgment.go`): a
  present `assessment_gate` requires a manifest row with outcome `skipped` and the same gate code, when a manifest is
  present; an unknown code is rejected.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/judge/`, `scan/internal/report/`,
`agent/internal/codescan/`, `docs/scan/`. One draft PR `scan-skip-gate` to `stage`.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysis/analysis.go`, `saved_evidence.go` | modified | Field and validation |
| `scan/internal/judge/schedule.go` | modified | Set the field beside `rec.skip` and `rec.cut` |
| `scan/internal/report/findings.go`, `html.go`, `sarif.go` | modified | Sentence, label, count, property |
| `agent/internal/codescan/wire_scan.go`, `wire_judgment.go` | modified | Decode and validate against the ledger |
| Tests | new or modified | `TestSkipGateSaved`, `TestRequestIgnoresSkipGate`, agent validation rows |
| `docs/scan/findings-schema.md`, `docs/scan/schema/zazzles.scan.findings.v4.schema.json` | modified | Field |

**Non-goals.** Changing what is skipped; making skipped uses eligible for anything.

## 6. Decisions

**D-1. A top-level use field.** **Why.** Fields inside family facts or the assessment can reach requests or the
saved-assessment checks; a top-level use field reaches neither.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). `[opus]` for the scheduler hook.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Each of the five gates is saved on a fixture use and agrees with the ledger | `TestSkipGateSaved` |
| AC-2 | Request bytes and Use IDs are unchanged | `TestRequestIgnoresSkipGate` |
| AC-3 | A saved gate contradicting the ledger is rejected by both readers | `TestSavedSkipGateContradiction` (scan and agent) |
| AC-4 | HTML label and count; SARIF property | report tests |
| AC-5 | Gates in the README pass | Run log |

## 9. Test strategy

Scheduler stubs already used by `scan/internal/judge` accounting tests; one table over the five gates.

## 10. TDD entry point and execution sequence

First failing test: `TestSkipGateSaved`. Then the field, the hook, presentation and the Agent validation.

## 11. Definition of done

- [ ] AC-1 to AC-5 verified; scope diff matches §5; independent `[opus]` review PASS.

## 12. Open questions

None.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "07b skip gate".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md and 07b-skip-gate.md in
.zazz/specifications/scan/remediation-evidence/. Act as [opus] lead on branch scan-skip-gate.
Start with TestSkipGateSaved failing. Report an agent/role/model table with explicit models.
```

## 15. Implementation and review change log

2026-12-14 · Independent review r1 · Split from the former 07. The field is top-level on the use (`assessment_gate`),
not inside `assessment`.
