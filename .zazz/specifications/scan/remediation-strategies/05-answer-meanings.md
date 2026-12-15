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
	GeneralForm bool              `json:"general_form"` // the scanner can add record-specific text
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

**General form.** A question to which the scanner can add record-specific text is marked `general_form`, and `Asks`
states its general form. The mark belongs to the question, not to a record: it never says that a given record got such
text. Today that is every question of the SQL, NoSQL and standalone validation protocols, where a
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
- Each packet item gains `question_version`, the saved question version of a completed assessment, otherwise null,
  and `model_answers_note`, the fixed line "The answers and their meanings are the model's claims, not proof; they
  never close an item.", so an item read on its own keeps the rule.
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
- **D-4. Question text once per response.** *Why:* on three saved sample reports the short question on every row took
  99 to 351 bytes per item, against 3.5 to 8.3 KB once per response for 54 to 256 items (change log).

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
- 2026-12-15 · Implemented. Readings chosen where the text left room, each keeping the invariants:
  - The catalog has 26 versions, 91 questions and 339 answers. 82 descriptions only repeat their name: the 25 of the
    cross-site scripting protocol and 57 of the code, redirect, deserialization and upload protocols, which share one
    sentence after the name. The proposal counted 25 because the scan it measured judged none of the other four. All 82
    have written meanings; the rest use their description.
  - Those four protocols and the cross-site scripting protocol describe their answers only in the question's
    instruction, often as a bare list of names. Their written meanings restate the instruction and the name. For
    `deserialization_exposure`, whose instruction defines no answer, `protected` and `not_applicable` restate the
    scanner's own consistency rule: a `protected` answer without a recorded control, or `not_applicable` on a raw request
    path, contradicts the record. Each says what the model claimed and is held by the repeat and wording tests.
  - The rendered-document and directory-listing protocols replace one question's instruction. That replacement moved
    into `renderedDocumentQuestions` and `directoryListingQuestions`, which the request path and the catalog both call.
    Request bytes are unchanged.
  - Fifteen questions are general forms: the three of the SQL protocol, the eight of the NoSQL protocol, the three of
    the standalone validation protocol and `guard_bypass`. The request comparison sees each sent with record-specific
    text, and sees no other question sent so.
  - The request comparison builds 1,566 requests offline from the fixture corpus and the built records of 01. Those
    built records get their components selected, with an HTTP entry where they lack one, so that requests exist for the
    response-disclosure, participation and configured-logging protocols; no fixture reaches them. A built record whose
    selection fails is sent as built, as the operation protocols need no selection.
  - The wording test forbids "close" only for an item or a finding: one existing description says a control closes a
    prototype lookup.
  - AC-5 is also covered by the extended `TestScanPacketFields`, which checks each row's meaning, `question_version` and
    `answer_meanings` against the embedded file.
  - **Size, D-4.** Measured by building packets offline from three saved reports of the documentation samples. A
    JavaScript lab, 54 items in 7 versions: meanings 18.7 KB (346 bytes per item); the question on every row would be
    10.1 KB, against 3.7 KB once. A larger JavaScript application, the first 256 items in 17 versions: 46.3 KB (181
    bytes per item); 25.3 KB on rows against 8.3 KB once. A Python application, 64 items in 7 versions: 42.0 KB (657
    bytes per item); 22.4 KB on rows against 3.5 KB once. Responses were 0.6 to 6.4 MB. No row of these older reports
    had a null meaning.
- 2026-12-15 · **AC-9 recorded.** `agent/install/install.sh install --detected` into a new Git repository holding only a
  `package.json`, from a temporary directory outside the checkout. The pinned strategy capture was copied into that
  repository. The installed `.zazzles/bin/remediate` ran `scan-inspect` and then `scan-packet` on it with an empty
  environment, `PATH=/usr/bin:/bin` and the repository as working directory; the launcher names no checkout path. Both
  exited 0. All three items printed `question_version`; the two judged items printed a meaning on every row, for
  example `shell_syntax_protection = vulnerable` under `command-components-v5`; `answer_meanings` carried the note and
  the questions of both versions, with `guard_bypass` as a general form.
- 2026-12-15 · Fix round 1, after review. `general_form` was shown as "the request added text for this record", which
  is false for most records: all 487 standalone validation requests of the fixtures were sent with the catalog text.
  Guide, HTML, schema and docs now say that the scanner can add record-specific text to the question, such as a
  declared requirement, and that `asks` is its general form. A changed instruction or choice, or a new version, used to
  keep an old written text silently: `reviewedDefinitions` in the hand-written text file now pins a digest of each of the
  91 definitions, and `TestWrittenTextsReviewed` fails until a person rereads the texts and pins the new digest; no
  `-update` writes it. `deserialization_exposure not_applicable` no longer reads "no request-controlled bytes reach";
  it says that the model answered that the question does not apply to this data operand. Each packet item carries
  `model_answers_note`, so the claim-not-proof rule survives when one item is extracted.
