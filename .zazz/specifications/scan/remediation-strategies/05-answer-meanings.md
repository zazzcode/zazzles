# 05 — What a question and an answer mean

Parent: [Remediation strategies](README.md). Branch `agent-answer-meanings`, stacked on
[01](01-strategy-index.md) (`scan-strategy-index`).

**Owner decision, 2026-12-15.** Build this before the design test. A packet row says `request_control = operator`, and
nothing installed in a target application says what that means. Agents should not have to work it out.

## 1. Capability

Each model answer in the packet and in the HTML report carries what the model claimed by choosing it, in one sentence,
and the question it answered, in one short sentence. The text comes from one catalog beside the scanner's own question
definitions. It is display text: it is never sent to the model and never saved in a report, so older reports gain it.

## 2. Required reading

- [00 Model confidence](00-model-confidence.md): the `model_answers` rows, the HTML line and the agreement test.
- [01 Strategy index](01-strategy-index.md#45-one-catalog-for-both-modules): the generated-file pattern.
- Code: `scan/internal/analysispacks` (every question and choice function, `families.go`, `material.go`),
  `scan/internal/judge` (`questionsFor`, `questionChoices`, `questionInstructions`, `protocolVersion`),
  `scan/internal/report/model_answers.go`, `report.html`, `agent/internal/codescan/packet_answers.go`, `packet.go`.
- Standards: [testing](../../../standards/testing.md), [docs hygiene](../../../standards/docs-hygiene.md).

## 3. Invariants

1. No request byte, saved report, Finding ID, Use ID, work ID, status, recommendation, strategy or `scan-inspect` output
   changes.
2. A meaning is looked up by question version, question and answer only. It reads no source, confidence or status.
3. A meaning says what the model claimed. It never says that code is safe, that an item may be closed, skipped or
   ranked down, or that the claim is true.
4. An unknown question version, question or answer gives null and no error. It never gets a similar entry.
5. Meanings change no order, selection, status or wording elsewhere.

## 4. Semantics

### 4.1 Catalog

`scan/internal/analysispacks/answer_meanings.go`:

```go
type QuestionMeaning struct {
	Asks        string            `json:"asks"`         // the question, one short sentence ending in "?"
	GeneralForm bool              `json:"general_form"` // the request can add record-specific text
	Answers     map[string]string `json:"answers"`      // answer -> what the model claimed
}

func AnswerMeanings() (map[string]map[string]QuestionMeaning, error) // version -> question -> meaning
```

**Sources.** The catalog is built from the definitions the scanner sends. Each registered family protocol reads its
embedded claim material, the same material a request carries. Each protocol chosen per record reads the function that
replaces that material: configured logging, document operation, SQL text operation, the second mass-assignment
protocol, response disclosure, participation, rendered document and directory listing. A version listed twice fails.

**Answer meaning.** The choice description the request sends, unless a written meaning exists for that answer. A
written meaning is display text beside the catalog and is never sent. It is keyed by `question answer`, or by
`version question answer` where one name means something else under one version.

**Repeat rule.** A meaning only repeats its name when nothing but the answer's name, in any spelling, and the shared
interpreter sentence ("establish this from the supplied source, verified operand and independent paths; unknown when
necessary evidence is absent.") is left. The cross-site scripting answers and the code, redirect, deserialization and
upload answers repeat their names today. They get written meanings.

**Question text.** `Asks` is written display text, keyed like the answers. The full question text is up to 1.6 KB, tells
a judge how to decide and does not explain a result, so it is not used.

**General form.** A question whose request text the scanner extends per record is marked `general_form`, and `Asks`
states its general form. Today that is every question of the SQL, NoSQL and standalone validation protocols, where a
record with a declared requirement adds that requirement and its fields, and `guard_bypass` of the command protocol,
which adds the recognised guard's accepted values.

**Truth.** A written text restates the question's own definition: its instruction or its choice list. It adds no fact
and no example that the definition lacks, names no language, framework, package or driver unless the definition does,
and names no sample application. Its sentence states the claim ("Request text controls ..."); the note of 4.3 says
that it is a claim.

Resolution questions (`resolve_*`) are not saved as answers and are outside the catalog. The fallback protocol of
unregistered kinds has no judged record and is outside it too; its answers get null.

### 4.2 One catalog for both modules

`agent/internal/codescan/answer_meanings.json` holds the note of 4.3 and the catalog, keyed by version. It is embedded
in `remediate`. `go test ./scan/internal/analysispacks -run TestAnswerMeaningCatalogFile -update` writes it; without
`-update` the test fails when the file differs. The scanner reads the Go catalog directly.

### 4.3 Packet

- Each `model_answers` row gains `meaning`, and its `runner_up` gains `meaning`. Each is the catalog text, or null when
  the catalog has no entry for the item's version, the row's question or that answer.
- Each packet item gains `question_version`, the saved question version of a completed assessment, otherwise null.
- The response gains `answer_meanings`: `note`, the fixed sentence "A meaning says what the decision model claimed when
  it chose an answer. It is a reading of the evidence the model was sent, not proof, and it never closes an item.", and
  `questions`, keyed by version and question, with `asks` and `general_form` for each question that has a row in the
  response and a catalog entry.
- **Question text once per response, not on each row.** Decided by size, measured on the pinned capture (change log).

### 4.4 HTML report

Each answer line keeps its text and gains a closed note "What this answer means" with the question, the chosen answer's
meaning and the runner-up's meaning when it has one, and the note of 4.3. The line carries `data-meaning` and
`data-next-meaning` with the same text as the packet. An answer without a meaning shows "No description in this build".

### 4.5 Guide

The bullet "What a question asks" in `references/sources.md` names `meaning`, `runner_up.meaning`, `question_version`
and `answer_meanings`, says a meaning is a claim and not proof, and says what null means. The worked example row
carries the catalog meaning of its answer and runner-up under the document operation protocol. The packet schema and
[Code Scan evidence](../../../../docs/agent/code-scan-evidence.md) describe the new fields.

## 5. Scope

**Allowed directories:** `scan/internal/analysispacks/`, `scan/internal/judge/` (tests only), `scan/internal/report/`,
`agent/internal/codescan/`, `agent/cli/` (tests), `agent/install/` (tests), `agent/assets/remediate/references/`,
`docs/agent/`, this folder.

**Non-goals.** Any change to a question, a choice description or a request; meanings for resolution questions; the
item pages of the packet design proposal; card text.

## 6. Decisions

- **D-1. One catalog, not saved.** *Why:* reports, request bytes and IDs stay; older reports gain the text. *Cost:* a
  newer scanner's report read by an older installed tool shows null until the tool is refreshed.
- **D-2. Descriptions where they say something, written text where they do not.** *Why:* the descriptions are what the
  model chose from, so they are the closest reading of its claim. *Rejected:* rewriting every description, which would
  either change requests or create a second wording.
- **D-3. Written short questions.** *Why:* the request text is long and written for a judge.
- **D-4. Question text once per response.** See the change log for the measurement.

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Every registered question version, question and answer has non-empty text, for every family and every protocol chosen per record. The test lists the versions | `TestAnswerMeaningsComplete` |
| AC-2 | Over every record of the language and pipeline fixtures and the built records of 01, each sent question's name, choices and descriptions equal the catalog's sources for its version; every catalog question is sent at least once; a question sent with text other than its definition is `general_form`, and every `general_form` question is seen so | `TestAnswerMeaningsMatchRequests` in `scan/internal/judge` |
| AC-3 | No meaning only repeats its name. Written texts name no language, framework, package, driver or sample. No text says safe, false alarm, false positive, skip, close, ignore or no action. Each `Asks` ends in "?" and has at most 160 characters | `TestAnswerMeaningsWellFormed` |
| AC-4 | `answer_meanings.json` equals the Go catalog | `TestAnswerMeaningCatalogFile` |
| AC-5 | Packet rows carry the meaning of the answer and the runner-up; an unknown version, question or answer gives null; `answer_meanings.questions` holds exactly the occurring known questions; the response validates against the schema | `TestScanPacketAnswerMeanings`, `TestScanPacketSchema` |
| AC-6 | The HTML line shows the meanings and agrees with the packet over the saved report and its edited variants | `TestModelAnswersAgreeWithHTML`, `TestHTMLModelAnswers` |
| AC-7 | Request bytes, saved reports, IDs and statuses on the baseline fixtures and the `scan-inspect` goldens are unchanged | `TestArchitectureBaseline`, existing goldens |
| AC-8 | Both installed copies hold the new bullet. The worked example validates against the row schema and its meanings equal the catalog | `TestInstallPacketReading`, `TestPacketGuideExampleMatchesSchema` |
| AC-9 | A real `install` into a new Git repository, then the installed `remediate scan-packet` on a saved pair copied there, run with no Zazzles checkout on its path, prints meanings | Implementer, recorded in the change log |

## 8. Test strategy

Table tests over the catalog. One request comparison over the fixture corpus, offline. No paid call.

## 9. Execution

1. This spec. 2. Catalog tests fail, then the catalog. 3. Generated file, packet, schema. 4. HTML and agreement.
5. Guide and docs. 6. AC-9.

## 10. Open questions

None.

## 11. Change log

- 2026-12-15 · Drafted at the owner's request, from the measurements of the packet design proposal.
