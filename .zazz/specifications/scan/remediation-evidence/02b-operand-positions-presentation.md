# 02b — Operand positions: presentation, packet and guidance

Parent: [Remediation evidence](README.md). Depends on [02a](02a-operand-positions-record.md) (the saved record) and
[01](01-work-item-packet.md) (the packet). Branch `scan-operand-positions-view`, base: the later of the two branches,
then `stage` once both have merged. Recommendation: **1.0.0 release** with 02a — the record helps the agent only when
the packet and the recommendation show it.

## 1. Capability

HTML, SARIF and the recommendation show where each request value lands; the `scan-packet` output carries the saved
`operand_positions`; installed guidance tells the agent to read them before choosing a repair. Reports written before
02a have no record and render exactly as before.

## 2. Required reading

- [02a §4](02a-operand-positions-record.md#4-semantics) (record and vocabularies).
- [01 §4.3](01-work-item-packet.md#43-one-packet) (packet shape).
- Code: `scan/internal/report/guidance.go`, `scoped_guidance.go`, `findings.go` (`Enrich`, `describe`), `html.go`
  (`HTMLSaved` renders saved native findings without `Enrich`), `sarif.go` (runs `Enrich`);
  `agent/internal/codescan/packet.go`; `agent/assets/remediate/references/sources.md`.

## 3. Invariants

1. Presentation reads only the saved use field; nothing is recomputed from source.
2. The recommendation action is generated from a fixed table keyed by (slot, position); no other recommendation text
   changes.
3. Request bytes are unchanged.

## 4. Semantics

- **Recommendation.** `report/operand_guidance.go` appends at most one action per document use with at least one
  located entry (position not `unknown`). Fixed texts, with FILE:LINE from `at.span`:

| Slot, position | Action |
| --- | --- |
| `filter`, `field_value` | "The request value at FILE:LINE is the value of a filter field. An object there is read as an operator expression; require a scalar of the expected type before the call, or place the value under `$eq`." |
| any, `whole` | "The request value at FILE:LINE is the whole SLOT argument. Build the argument from named, typed fields instead." |
| any, `key` | "The request value at FILE:LINE is used as a key. A key can name any field or an operator; map it through a fixed list of allowed keys." |
| any, `keys_and_values` | "The request value at FILE:LINE supplies keys and values of the SLOT argument. Copy only named, allowed fields." |
| any, `code_text` | "The request value at FILE:LINE is part of code text that the database evaluates. Remove it from the code text." |
| any, `expression` | "The request value at FILE:LINE is in an aggregation expression, where a string that begins with $ is read as a field path; wrap it in `$literal` or require a non-string type." |
| any, `pattern` | "The request value at FILE:LINE is used as a pattern. Escape it or match it against a fixed pattern." |
| `field`, `field_name` | "The request value at FILE:LINE names the field. Map it through a fixed list of allowed field names." |

  `operator_value`, `literal` and `unknown` add no action. Because native saved reports render through `HTMLSaved`
  without `Enrich`, the action appears in HTML only for reports written by this build; SARIF export re-runs `Enrich`
  and shows it whenever the saved use has the record.
- **HTML evidence panel.** One line per entry: "Lands in SLOT as POSITION (KEY_PATH) at FILE:LINE", or "Not located
  (REASON)". SARIF: `scan.operandPositions` result property (the saved array without `at.text`).
- **Packet.** Each packet gains `operand_positions`: the saved entries in saved order, with `at` replaced by a 01
  location. Absent record: `[]`.
- **Installed guidance** (`sources.md`, "Choose the repair"): read the packet's `operand_positions` before choosing a
  repair. A `position` of `unknown` means the scanner did not locate the value; it says nothing about safety.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/report/`, `agent/internal/codescan/`, `agent/assets/remediate/references/`,
`agent/install/`, `docs/scan/`, `docs/agent/`. One draft PR.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/report/operand_guidance.go` | new | Action table |
| `scan/internal/report/guidance.go`, `scoped_guidance.go`, `html.go`, `sarif.go` | modified | Action, panel line, SARIF property |
| `scan/internal/report/operand_guidance_test.go` | new | Action table and absence cases |
| `agent/internal/codescan/packet.go`, `packet_test.go` | modified | Packet field |
| `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json`, `docs/agent/code-scan-evidence.md`, `docs/scan/interpreting-results.md` | modified | Field and meaning |
| `agent/assets/remediate/references/sources.md`, `agent/install/source_navigation_test.go` | modified | Guidance |

**Non-goals.** Any change to the record, roles or comparison (02a).

## 6. Decisions

**D-1. Fixed action texts keyed by slot and position.** **Why.** Each sentence follows from the position alone and
is true of the cited line; no text depends on a library or sample.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). `[sonnet]` may implement; the
lead reviews.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Each table row's action appears for its fixture and no action for `operator_value`, `literal`, `unknown` or a use without the record | `TestOperandGuidance` |
| AC-2 | A saved report from the parent commit renders byte-identical HTML | existing HTML saved-report tests |
| AC-3 | Packet carries the entries with locations; `[]` without the record | `TestScanPacketOperandPositions` |
| AC-4 | Guidance in both installed copies | `TestInstallSourceNavigation` |
| AC-5 | Gates in the README pass | Run log |

## 9. Test strategy

Use the 02a fixtures; one table for AC-1.

## 10. TDD entry point and execution sequence

First failing test: `TestOperandGuidance`. Then HTML and SARIF, the packet field, docs and guidance.

## 11. Definition of done

- [ ] AC-1 to AC-5 verified; scope diff matches §5; independent `[opus]` review PASS.

## 12. Open questions

None.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "02b operand positions view".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md, 02a and 02b in
.zazz/specifications/scan/remediation-evidence/. Branch scan-operand-positions-view after 01 and 02a.
Start with TestOperandGuidance failing. Report an agent/role/model table with explicit models.
```

## 15. Implementation and review change log

2026-12-14 · Independent review r1 · Split from the former 02. HTML of older saved reports is unchanged by
construction; action texts written here.
