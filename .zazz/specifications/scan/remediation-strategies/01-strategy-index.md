# 01 — Strategy index

Parent: [Remediation strategies](README.md). Branch `scan-strategy-index`, stacked on this specification's branch.

## 1. Capability

Each finding names the strategy that repairs its pattern. The choice comes from the finding kind and the closed answers
the decision model already gave. The result is saved with the finding, shown in the report and carried in the
remediation packet, so an agent opens the right card without interpreting prose.

## 2. Required reading

- [Interpreting results](../../../../docs/scan/interpreting-results.md#result-statuses): statuses and recommendations.
- [08 Advice follows the judgment](../remediation-evidence/08-advice-follows-judgment.md): the recommendation is built
  after the final status.
- [01 Work-item packet](../remediation-evidence/01-work-item-packet.md#43-one-packet).
- Code: `scan/internal/analysispacks/families.go` (`Families`, question names), the `*Questions` and choice functions
  beside it, `scan/internal/report/findings.go` (`describe`), `answer_guidance.go`, `scoped_guidance.go`, `sarif.go`,
  `html.go`; `scan/internal/analysis/findings.go`, `saved_evidence.go`; `agent/internal/codescan/wire_report.go`,
  `packet.go`, `packet_prose.go`.
- Standards: [testing](../../../standards/testing.md), [code structure](../../../standards/code-structure.md),
  [docs hygiene](../../../standards/docs-hygiene.md).

## 3. Invariants

1. No status, policy, request byte, Finding ID, Use ID or work ID changes.
2. Selection reads only the finding's kind, final status and saved answers. It reads no source text, path, language,
   package or contract ID.
3. Selection is a pure function. The same saved finding always gives the same result, so SARIF export and the packet
   agree with the report.
4. A finding the catalog cannot place says so. It never gets a near match.

## 4. Semantics

### 4.1 Catalog

`scan/internal/analysispacks/strategies.go`:

```go
type Strategy struct {
	ID        string     `json:"id"`      // "restrict-destination"
	Title     string     `json:"title"`   // imperative, at most 60 characters
	Pattern   string     `json:"pattern"` // one sentence: what the request controls
	Selectors []Selector `json:"selectors"`
}

type Selector struct {
	Kinds    []string            `json:"kinds"`    // finding kinds
	Answers  map[string][]string `json:"answers"`  // every named question must have one of these answers; {} = any
	Priority int                 `json:"priority"` // lower wins as primary
}

func Strategies() []Strategy // sorted by ID, defensive copy
func SelectStrategies(kind, status string, answers map[string]string) StrategyChoice
```

### 4.2 First strategies

The implementer confirms each question and answer against the registered choices and records any difference. An answer
that no family offers is an error in the catalog test.

| ID | Pattern | Selected by |
| --- | --- | --- |
| `build-structure-in-code` | The request supplies operators, keys or a whole filter, stage or command document | NoSQL `request_control=operator` |
| `map-names-to-a-list` | The request chooses a field, table, collection, sort or keyword | NoSQL and SQL `request_control=name` |
| `bind-values` | Request text becomes part of a query statement | SQL `request_control=statement_text`, or `injection_protection=vulnerable` with no `request_control` answer |
| `remove-dynamic-code` | Request text becomes code, a template or a database-side script | code and template kinds; NoSQL `request_control=expression_text` |
| `escape-or-compare-patterns` | The request supplies pattern syntax | NoSQL `request_control=pattern` |
| `copy-named-fields` | The request chooses which fields are written | NoSQL `request_control=written_fields`; mass assignment `key_control=request_chosen` |
| `run-without-a-shell` | Request text reaches a shell, a program name or its options | command execution |
| `contain-file-paths` | The request chooses a file | path traversal |
| `restrict-destination` | The request chooses where the server connects or the browser goes | SSRF; open redirect |
| `encode-for-the-output` | Request text becomes markup or script | XSS |
| `restrict-stored-files` | The request chooses a stored file's type or content | file upload |
| `limit-records-to-the-caller` | An ordinary request value chooses someone else's record | authorization; [03](03-record-reach-question.md) |
| `parse-plain-data` | Request bytes are turned into objects | deserialization |
| `guard-object-keys` | The request chooses a property path | prototype pollution |
| `keep-secrets-out-of-output` | Secrets or internal state reach a log or a response | logging; information exposure |
| `protect-accounts` | Account lookup, recovery or password storage is weak | account kinds |
| `secure-the-setting` | A deployed setting weakens the application | configuration |
| `enforce-the-field-policy` | A declared field rule is not enforced on the server | input validation |

### 4.3 Selection

- **Status.** `confirmed_vulnerability` and `poor_practice` get strategies with `basis: "answer"`. Review statuses get
  them with `basis: "candidate"`: the pattern to check, not an established defect. `protected_for_claim` and
  `not_applicable` get none.
- **Match.** A selector matches when the kind is listed and every named question has one of the listed answers. A
  missing, `unknown` or `cannot_tell` answer does not match a named question.
- **Primary.** Among matching selectors the lowest priority wins; ties are a catalog error caught by a test.
- **Also.** Other matching strategies are listed as `also`, in priority order, at most two.
- **Kind default.** Each kind has one selector with no named question, at the highest priority number, so a finding
  without usable answers still gets its family's general strategy. Its basis is `kind`.
- **No match.** `primary` is null with `reason: "no_strategy_for_kind"`.

### 4.4 Saved field

On the finding, next to `recommendations`:

```json
"strategy": {
  "primary": "restrict-destination",
  "also": [],
  "basis": "answer",
  "matched": { "destination_control": "full_url" },
  "certainty": { "question": "destination_control", "answer": "full_url", "confidence": 0.93,
                 "runner_up": { "answer": "host", "probability": 0.05 } },
  "reason": null
}
```

It is optional and additive. `describe` sets it where it sets the recommendation, after the final status. SARIF export
re-runs `Enrich` and rebuilds it from saved answers. A report written before this field has none and stays readable. Both
readers accept its absence and reject an unknown strategy ID, a basis outside the list, or a `matched` answer that
differs from the saved answer. `certainty` is checked the same way. The implementer checks whether the saved finding object accepts an additive field in both
readers. If not, the field moves to the use and the change log says why.

### 4.5 Certainty travels with the strategy

Some confirmed findings are false: the code was safe before anyone touched it. On the lab, the model's confidence in the
deciding answer had a median of 0.45 on 13 such MongoDB findings and 0.85 on 58 true ones. The saved report holds that
confidence and the packet drops it, so an engineer sees both as equally certain.

`strategy.certainty` copies from `answer_details` of the deciding question: `confidence`, the chosen answer, and the
runner-up with its probability. It is null when the provider returned no detail or no question decided. The packet carries
it with the sentence: "How sure the model was of its answer. It is not a probability that the code is vulnerable."

It changes no status, hides nothing and sets no threshold. Earlier work found that no cut-off separates true from false
([learnings, rule 19](../../../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask)).
The agent uses it to decide what to check first. What stops a needless change is the reproduction step in
[02](02-strategy-cards.md#42-one-card).

### 4.6 Presentation and packet

- **HTML and SARIF.** The report names the strategy title and ID above the recommendation. SARIF gets
  `scan.strategy` on the result.
- **Recommendation.** Unchanged in this slice. It stays the short version for a person reading the report.
- **Packet.** `finding.strategy` is copied from the saved finding, plus `card`, the relative path
  `references/strategies/<id>.md`, for the primary and each `also`.
- **Intake.** `scan-inspect` output stays byte-identical.

## 5. Scope

**Allowed directories:** `scan/internal/analysispacks/`, `scan/internal/report/`, `scan/internal/analysis/`,
`agent/internal/codescan/`, `agent/cli/`, `docs/scan/`, `docs/agent/`. One draft pull request.

**Non-goals.** Card text (02), new questions (03), any change to recommendation text, per-language or per-driver
selectors, agent triage scope.

## 6. Decisions

- **D-1. Select by answer, not by recommendation text or finding type.** One finding type covers several repairs: a NoSQL
  finding can need a fixed list, an escape or named fields. *Rejected:* matching on type ID, which is what the prose
  index amounts to today.
- **D-2. Go selects, the agent may disagree.** The agent reads the code and can choose an `also` strategy or record that
  none fits. It names the reason. *Rejected:* asking the model to name the strategy. It would add a question to every
  request, and earlier measurements show that added questions move other answers.
- **D-3. No language field.** *Why:* the same answers occur in all three languages. Language differences live in the card.
- **D-4. Review items get a candidate strategy.** Triage starts from the same pattern, and the card's first section is
  how to tell that the code is already safe.

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Every kind of every registered family, under every answer set its policy can confirm, gets exactly one primary strategy. No two selectors tie | `TestEveryConfirmedAnswerHasOneStrategy` over `Families()` |
| AC-2 | Every kind, question and answer in the catalog is registered. No selector or strategy text holds a language, framework, package or driver name from a closed list in the test | `TestStrategyCatalogWellFormed` |
| AC-3 | Review gets `candidate`, missing answers fall to `kind`, protected and not applicable get none, an unknown kind gets `no_strategy_for_kind` | `TestSelectStrategies` |
| AC-4 | Synthetic JavaScript, Python and PHP findings with the same kind and answers get the same strategy through the real scanner with a local stub judge | `TestStrategyIsLanguageNeutral` |
| AC-5 | Both readers accept new and old reports and reject an unknown ID, an unknown basis and an edited `matched` answer | `TestSavedStrategy` in both modules |
| AC-6 | Request bytes, IDs, statuses and recommendation text are unchanged on the architecture baseline fixtures | `TestArchitectureBaseline`, request-byte test |
| AC-7 | The packet carries the strategy and card path and validates against its schema; `scan-inspect` goldens are unchanged | `TestScanPacketStrategy` |
| AC-8 | `certainty` equals the saved answer detail, is null without one, and a low value changes neither status nor strategy | `TestStrategyCertainty` |
| AC-9 | Offline measurement: over the four saved reports in the series README, every confirmed and poor-practice finding has a primary strategy. The table per application and strategy is recorded here | Lead, no model call |

## 8. Test strategy

Table tests over the registered families instead of one test per strategy. One end-to-end test with a local HTTP stub for
the three languages. No paid call.

## 9. Execution

1. `TestEveryConfirmedAnswerHasOneStrategy` fails first. Add the catalog and selection.
2. Saved field, both readers, SARIF and HTML.
3. Packet and schema. Docs.

Halt when a family can confirm with an answer set that fits no strategy in 4.2: report it with the answer set, do not
stretch a strategy.

## 10. Open questions

None. The strategy list in 4.2 is a lead default that the owner may revise.

## 11. Change log

2026-12-15 · Drafted.
