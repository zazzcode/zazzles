# 00 — Show the model's confidence

Parent: [Remediation strategies](README.md). Branch `scan-show-model-confidence`, from this specification's branch.
Independent of every other specification here. **First slice.**

## 1. Capability

An engineer and an owner see how sure the decision model was of each answer. The packet carries it, and the HTML report
shows it on the finding instead of inside a closed technical section.

### Problem

Some confirmed findings are false: the code was safe before anyone touched it. On the lab, the confidence in
`request_control` had a median of 0.45 on 13 such MongoDB findings and 0.85 on 58 true ones. The saved report holds these
values in `uses[].assessment.answer_details`. The packet drops them, so an engineer sees both findings as equally certain.

## 2. Required reading

- [01 Work-item packet](../remediation-evidence/01-work-item-packet.md#43-one-packet).
- `scan/internal/analysis/decisions.go` (`AnswerDetail`), `scan/internal/report/report.html`,
  `scan/internal/judge/document_operation.go` and `sql_text_operation.go` (the policies that write an answer themselves).
- `agent/internal/codescan/packet.go`, `packet_test.go`, `wire_assessment.go` (`savedAnswerDetail`).
- `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json`, `docs/agent/code-scan-evidence.md`,
  `agent/assets/remediate/references/sources.md` ("Read the packet").
- Standards: [testing](../../../standards/testing.md), [docs hygiene](../../../standards/docs-hygiene.md).

## 3. Invariants

1. Confidence never hides, skips, downgrades, closes or reorders a finding. There is no threshold, in Go or in guidance.
2. No status, policy, request byte, ID, saved report field or `scan-inspect` byte changes.
3. A missing value is shown as missing, never as zero or as certain.

## 4. Semantics

### 4.1 Packet

`packets[].model_answers` is always present: an array with one row for each saved answer of the use, sorted by question.

```json
"model_answers": [
  { "question": "request_control", "answer": "operator", "confidence": 0.45,
    "runner_up": { "answer": "data_only", "probability": 0.41 } }
]
```

- Rows come from `assessment.answers` when the assessment is `completed`. Otherwise the array is empty.
- `confidence` is the saved value or null. `runner_up` is the most probable other choice in the saved probabilities, ties
  broken by choice name, or null when there is none. The two are independent: a provider can return one without the other.
- `injection_protection` is left out when the question version starts with `document-operation-` or
  `sql-text-operation-`. In those protocols Go writes it, so it is not an answer of the model.
- A reused assessment and a record judged in path groups show the answers saved on the use.
- The packet schema gets the required field. Packets are produced on demand and not stored as input, so the version
  stays `v1`, as for earlier packet additions.

### 4.2 HTML report

Directly under the finding's summary, for a completed assessment:

> Model's answer: `request_control` = operator · confidence 0.45 · next: data_only 0.41

It lists the same rows as 4.1 by the same rules, with "confidence not reported" for a missing value. The existing list in
the technical section stays for the full probabilities. SARIF already carries the saved assessment in `scan.assessment`
and does not change.

### 4.3 What it means

Both views carry one sentence: "How sure the model was of its answer. It is not the probability that the code is
vulnerable." The installed source handoff adds one bullet under "Read the packet":

> **`model_answers`** shows how sure the model was. Use it to decide what to check first and how hard to look. A low value
> does not make code safe and a high value does not prove a weakness. Never skip, close or rank down an item because of it.

Earlier work found that no cut-off separates true from false
([learnings, rule 19](../../../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask)).

## 5. Scope

**Allowed directories:** `scan/internal/report/`, `agent/internal/codescan/`, `agent/cli/`, `agent/assets/`,
`agent/install/` (tests), `docs/scan/`, `docs/agent/`. One small draft pull request.

**Non-goals.** Strategies, sorting or filtering by confidence, any new saved field.

## 6. Decisions

- **D-1. All answers, not one "deciding" answer.** *Why:* a status often rests on several answers, and choosing one needs
  the catalog of [01](01-strategy-index.md). This slice must not depend on it. 01 names which answers selected a strategy.
- **D-2. Derive when shown, save nothing new.** *Why:* the report already holds the data, so older reports gain it too.

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | `model_answers` equals the saved answers and details for a judged, a reused and a path-group record, and is empty for `not_run` and `failed` | `TestScanPacketModelAnswers`, table test |
| AC-2 | Confidence only, probabilities only, neither, and a probability tie give the stated nulls and order | Same test |
| AC-3 | The Go-written `injection_protection` is absent for both operation protocols and present for a contract record | Same test |
| AC-4 | Two reports that differ only in confidence give the same items, statuses, actions, holds and order in intake and packet, and the same counts and order in HTML | `TestConfidenceChangesNothingElse` in both modules |
| AC-5 | HTML shows the line above the recommendation, says "confidence not reported" when missing, and escapes values | `TestHTMLModelAnswers` |
| AC-6 | The packet validates against its schema. `scan-inspect` goldens and saved reports are byte-identical | Existing goldens, schema test |
| AC-7 | Both installed copies of the handoff hold the bullet. Removing "Never skip, close or rank down" fails a test | `TestInstallPacketReading` |

## 8. Execution

1. `TestScanPacketModelAnswers` fails first. Add the packet field and schema.
2. HTML line. 3. Guidance and docs.

No paid call. Open questions: none.

## 9. Change log

2026-12-15 · Split out of 01 at the owner's request, as the first slice. One "deciding" answer was replaced by all
answers, which removes the dependency on the catalog.
