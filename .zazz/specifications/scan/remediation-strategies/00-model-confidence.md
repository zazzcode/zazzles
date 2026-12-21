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

1. Confidence never hides, skips, downgrades, closes or reorders a finding. This slice adds no threshold, in Go or in
   guidance. The existing protected floor of the two operation policies is unchanged.
2. No status, policy, request byte, ID, saved report field or `scan-inspect` byte changes.
3. A missing value is shown as missing, never as zero or as certain.

## 4. Semantics

### 4.1 Packet

`packets[].model_answers` is always present: an array with one row for each saved answer of the use, sorted by question.

```json
"status_from_assessment": true,
"model_answers_from": { "source": "record", "group_key": null },
"model_answers": [
  { "question": "request_control", "answer": "operator", "probability": 0.44, "confidence": 0.23,
    "runner_up": { "answer": "data_only", "probability": 0.41 } }
]
```

- Rows come from `assessment.answers` when the assessment is `completed`, with details from `assessment.answer_details`
  under the same question. Otherwise the array is empty. A `failed` assessment can hold answers; they are not shown.
- `probability` is the saved probability of the chosen answer, or null. `confidence` is the saved value or null.
  `runner_up` is the most probable other choice in the saved probabilities, ties broken by choice name, or null when there
  is none. The probability and the confidence are different measures and independent: every provider may return either,
  both or neither, and the saved details omit a question with neither. Values are shown as saved and are not rescaled. Values of
  different providers or models are not comparable.
- `injection_protection` is left out when the question version starts with `document-operation-` or
  `sql-text-operation-`. In those protocols Go writes it, so it is not an answer of the model.
- A reused assessment shows the answers saved on the use, which the scanner replayed from the origin's response.
- A record judged in path groups saves the answers of one judged group: the first confirmed group, otherwise the first
  completed one. A group that was not run contributes nothing. `model_answers_from.source` is `path_group` with that
  group's `group_key` for such a record, and `record` with a null key otherwise. The record's status combines every group,
  while the rows show that one group's answers.
- `status_from_assessment` is true when the assessment is `completed` and its `finding_status` equals the item's status.
  It is false when a scanner rule set the status, for example a poor-practice finding from interpolated query text, raw
  output, a logged credential or a client-chosen upload type. Then the answers did not set the status.
  Since issue 350 one function owns this rule for both readers, `scanmeaning.StatusFromAssessment`. An assessment never
  says `confirmed_data_exposure`, so for that status the field is true when the completed assessment established
  `confirmed_vulnerability` or `poor_practice` without a blocking gap, and false when only a scanner rule proved it.
- The packet schema gets the three required fields. Packets are produced on demand and not stored as input, so the version
  stays `v1`, as for earlier packet additions.

### 4.2 HTML report

Directly under the finding's summary, for a completed assessment:

> Model's answer: `xss_exposure` = vulnerable 0.44 · next: unknown 0.37 · confidence 0.23

It lists the same rows as 4.1 by the same rules, values rounded to two decimals. The answer's probability and the
runner-up's stay together and the confidence stands apart, so a reader compares probability with probability. A missing
probability is left out, and a missing confidence reads "confidence not reported". For a path-group record it adds "answers of path group <key>". When the assessment is completed and
`status_from_assessment` is false it adds "The status comes from a scanner rule, not from these answers." Without a completed assessment the line reads "No
model answer". In a group of callers, each caller's evidence shows its own line under the same rules. The existing list in
the technical section stays for the full probabilities. SARIF already carries the saved assessment in `scan.assessment`
and does not change.

### 4.3 What it means

Both views and the docs explain both numbers in plain words: the probability is the probability the provider reported
for this answer; confidence is the provider's separate figure for how sure the model was; neither is the probability
that the code is vulnerable. The installed source handoff adds one bullet under "Read the packet":

> **`model_answers`** shows how sure the model was. Use it to decide what to check first and how hard to look. A low value
> does not make code safe and a high value does not prove a weakness. Never skip, close or rank down an item because of it.
> When `status_from_assessment` is false, a scanner rule set the status and the answers did not.

Below the bullet, a short subsection "Read the model's answers" tells an agent how to read a row, because a target
application receives only the installed guides and not `docs/agent/`. It holds one worked example row, with one sentence
that reads it out, and says in plain words:

- `probability` against `runner_up.probability`: a small gap means a close call. `confidence` is the provider's separate
  figure and is never compared with the runner-up.
- null in a row's `probability`, `confidence` or `runner_up` means the provider did not report the value, not zero.
- An empty `model_answers` means there is no model answer to show and says nothing about safety.
- `status_from_assessment: false` means a scanner rule set the status, not the answers.
- `model_answers_from` with `path_group`: the rows show one group of paths and the status covers every group, so the
  agent checks the other paths in the code.
- What a question asks: the packet names each question and answer but does not define them, and no installed file does.
  The agent reads their meaning from the item's `finding` text and the cited code: `finding.use_protection` quotes the
  answers, while the summary, validation and uncertainty text is partly fixed. It records an open question instead of
  guessing. The guide holds no list of questions.

The example is the only text in "Read the packet" that may state an amount. It is pinned word for word and validated
against the packet schema's row definition, so any other amount, including a threshold beside the example, fails.

Earlier work found that no cut-off separates true from false
([scan design, confidence informs](../../../standards/scan-design.md#recall-first-confidence-informs)).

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
| AC-1 | `model_answers` equals the saved answers and details for a judged, a reused and a path-group record, and is empty for `not_run` and for a `failed` record that holds answers. `model_answers_from` names the group of a path-group record. `status_from_assessment` is false for a scanner-rule practice finding with a completed assessment and with none | `TestScanPacketModelAnswers`, table test |
| AC-2 | Confidence only, probabilities only, neither, and a probability tie give the stated nulls and order | Same test |
| AC-3 | The Go-written `injection_protection` is absent for both operation protocols and present for a contract record | Same test |
| AC-4 | Two reports that differ only in confidence give the same items, statuses, actions, holds and order in intake and packet, and the same counts and order in HTML | `TestConfidenceChangesNothingElse` in `agent/internal/codescan` and in `scan/internal/report` |
| AC-5 | HTML shows the line directly under the summary and for each grouped caller, says "confidence not reported", "No model answer", the path-group note and the scanner-rule note in their cases, and escapes values | `TestHTMLModelAnswers` |
| AC-6 | The packet validates against its schema. `scan-inspect` goldens and saved reports are byte-identical | Existing goldens, schema test |
| AC-7 | Both installed copies of the handoff hold the bullet and the reading subsection of 4.3. Removing "Never skip, close or rank down" or any reading point fails a test. Outside the pinned example the section fails on any digit, on any fraction or percent word (percent, per cent, percentage, half, quarter, third, fourth, fifth, tenth, hundredth and plurals), and on any number word from zero to twenty, the tens and hundred in a sentence or list item that names confidence, probability or score; "one answer" and "one group" stay legal. The example row validates against the packet schema's row definition | `TestInstallPacketReading`, `TestPacketReadingThresholdGuard`, `TestPacketGuideExampleMatchesSchema` |

## 8. Execution

1. `TestScanPacketModelAnswers` fails first. Add the packet field and schema.
2. HTML line. 3. Guidance and docs.

No paid call. Open questions: none.

## 9. Change log

- 2026-12-15 · Split out of 01 at the owner's request, as the first slice. One "deciding" answer was replaced by all
  answers, which removes the dependency on the catalog.
- 2026-12-15 · Independent check against the code. A scanner-rule practice finding showed unrelated answers as if they set
  the status: added `status_from_assessment`. Path-group records save one group's answers: added `model_answers_from`.
  The HTML line now covers grouped callers, unjudged records and rounding, and its position agrees between 4.2 and AC-5.
  The "no threshold" invariant now names the existing protected floor. AC-4 names its two packages, since there is one
  Go module.
- 2026-12-15 · Implemented on `scan-show-model-confidence`. Readings chosen where the text left room, each keeping the
  invariants: a completed record with path groups reports `path_group` with a null `group_key` only when no group is
  recorded as completed; a record that is not completed reports `record`, since it shows no answers. A completed
  assessment with no answer to show reads "No model answer" in HTML and gives an empty array in the packet. The packet
  and the HTML report derive rows in their own modules, which cannot share code; `TestModelAnswersAgreeWithHTML` in
  `agent/cli` renders the same saved reports with the scanner and holds every line equal to its packet. The HTML
  carries the meaning sentence in the status note and on each line. AC-4 in the Agent projects each variant under one
  findings digest, because work IDs and their order derive from that digest. AC-7 extends the existing
  `TestInstallPacketReading`, which also rejects any number in the packet guidance.
- 2026-12-15 · After independent review. Each row carries the answer's own saved `probability`, beside `confidence` and
  `runner_up`, because a line such as "vulnerable · confidence 0.23 · next: unknown 0.37" read as the runner-up beating
  the answer although confidence and probability are different measures. The HTML line keeps the two probabilities
  together and the confidence apart, and both views explain both numbers. A tie listed in reverse name order now pins
  the tie-break in the HTML tests, and the docs say that a path-group record's status combines every group while the rows
  show one group's answers.
- 2026-12-15 · Wording after the delta review. The probability is described as the probability the provider reported for
  this answer, not as a share among the choices: only one provider's adapter checks that the probabilities cover every
  choice and add up. No behavior change.
- 2026-12-15 · At the owner's request the installed guide also tells an agent how to read a `model_answers` row: a worked
  example, the probability gap, confidence apart, null, an empty list, the scanner-rule flag, path groups and where the
  meaning of a question comes from. Nothing installed defines a question or an answer; the guide says so and points to
  the finding text and the cited code. The digit guard now exempts only the pinned example. A proposed follow-up, outside
  this slice, carries each question's and answer's meaning from the judge's own question definitions into the saved
  assessment and the packet row.
- 2026-12-15 · After review: the threshold guard also rejects fraction, percent and number words that state an amount,
  as AC-7 lists; the null rule is scoped to a row's fields, since `model_answers_from.group_key` is null for a record not
  judged in path groups; and the guide says that only `finding.use_protection` quotes the answers.
