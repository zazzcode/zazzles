---
last_updated_at: 2026-12-27
---

# Analyzers

This standard governs when a Code Scan analyzer is changed, extended, created, merged or removed, and what such a change
must touch. How the analyzers work today and which ones exist is in
[analyzers and analysis packs](../architecture/analysis-packs.md). Rules for records, facts, statuses and experiments are in
[scan design](scan-design.md); rules for requests and questions are in
[requests to the decision model](decision-model-requests.md). This standard links them and does not repeat them.

Check the [family declarations](../../scan/internal/analysispacks/families.go) for enabled languages and
[FamilyBody](../../scan/internal/guidelines/families.go) for the selection of Java and PHP logging guidance.

## What an analyzer is

An **analyzer** finds and judges one weakness, such as mass assignment, in the languages with a binding for it.
A language, framework or library adapter supplies facts to the analyzers ([terms](../architecture/README.md#analyzer-terminology)). One **family** registers one analyzer, or a few weaknesses
that share a pack and a policy. `--only-family` accepts its CLI name from `FamilySlugForKind`: the family name, except
`input-validation` for the family `validation`.

| Part | What it does | Where |
| --- | --- | --- |
| Shared engine | Finds entries, follows values, records controls and gaps. No analyzer owns it | `scan/internal/parse`, `langjs`, `langpy`, `langphp`, `langjava`, `pipeline` |
| Operation record and facts | One candidate kind and one fact type for all languages | Type: `scan/internal/analysis/<weakness>.go`, field on `CandidateUse` in `analysis.go`. Producer: a file in each language package |
| Family | Name, kinds, question names, languages, entries, component IDs | `scan/internal/analysispacks/families.go` |
| Analysis pack | Operation contracts, guidance, required evidence, claim, questions and choices | `analysispacks/<weakness>.go`, `descriptors.go`, `select.go`; embedded guidance in `scan/internal/guidelines/` |
| Request | Questions for the kind, the family's instruction, the facts on the wire | `scan/internal/judge/injection.go`, `client.go`, `bundle.go`, `wire_facts.go`, `validation.go` (protocol per record) |
| Policy | Turns answers and evidence into a status | `judge/<weakness>.go`, called from `applyPolicy` in `judge/policy.go` |
| Finding | Finding type, title and text, advice, SARIF rule and CWE | `scan/internal/report/finding_types.go`, `findings.go`, `guidance.go`, `sarif.go` |
| Strategy and answer meanings | The repair pattern for each answer; what each answer claims | Which answer, code or kind selects which strategy: the selector table and the kind defaults in `internal/scanmeaning/strategy.go`, with the literal copy of the specification's table in `strategy_spec_test.go` beside it. Titles and patterns: `analysispacks/strategies.go`. Answer meanings: `analysispacks/answer_meaning_texts.go` |
| Saved-report readers | Check a saved record again | `scan/internal/analysis/saved.go`, `saved_protection.go`; `agent/internal/codescan/wire_*.go` |
| Documents | How it judges; what it covers | `docs/scan/analysis/<weakness>.md`; `docs/scan/detection-capabilities/<weakness>.md` |

A family can also record without judging. `outbound` is such an observation: it has a pack and no questions.

## Decide: change, bind, add a form, or create

Before code that names a framework or library, read [the general rule first](general-detection.md#frameworks-and-libraries-the-general-rule-first).
Then apply the [order of decisions](general-detection.md#when-something-is-not-detected). It may end in the shared engine: a missing
entry or a call that is not followed affects every analyzer and is fixed there. Otherwise take the first row that fits.

| What you see | Do |
| --- | --- |
| The operation is recorded, the result is wrong | [Change the analyzer](#change-an-existing-analyzer): its facts, request or policy |
| The operation is recorded in one language and not in another that has it | [Bind the language](#bind-another-language) |
| Same weakness and same question, but this form gives no record | [Add the form](#add-a-form) |
| A different question on different evidence | [Create an analyzer](#create-a-new-analyzer), the last choice |

A claim joins an existing family when that family's questions already ask it. Server-side request forgery through a shell
download command became a contract of `ssrf` and not a family
([extend before adding](../specifications/scan/symfony-more-analyzers.md#26-extend-before-adding)). A second claim that shares the
pack and the evidence becomes a kind of the existing family with its own questions, as `account` does with `KindQuestions`.

Before a new analyzer, its specification MUST answer (lead default, 2026-12-15, open to the owner's revision):

- What is the claim in one sentence, and which CWE names it? Has the owner asked for this weakness?
- Which existing family comes closest, and why can its questions not ask this?
- What is the operation, in words that name no language, framework or library? Which form does it have in each supported
  language, and where does the form not exist?
- What does Go establish, and what does the model judge? What are the questions and closed choices?
- What makes Protected possible, and which recorded evidence proves it? What keeps the record in Review?
- Which finding type and which existing strategy fit? Why is a new one needed, if none does?
- Which safe forms look like the weakness? How is the analyzer measured, and how many requests does it add for a typical
  application?

### Desired ✅

```text
SSRF through `curl` (branch 4) is the case: it is a new contract on `ssrf`.
# .zazz/specifications/scan/symfony-more-analyzers.md, extend before adding
```

## Tenets

### One definition, bound in each language

An operation and its facts MUST have one neutral definition and one Go type. A language package binds its syntax to them. No
question, policy, recommendation or strategy may branch on a language, framework, driver or package
([one rule for every language](scan-design.md#one-rule-for-every-language)). A fact that the policy needs is recorded by the
adapter.

#### Not desired ❌

```go
} else if use.EntryFacts != nil && use.EntryFacts.HTTP != nil && use.EntryFacts.HTTP.Framework == "express" {
	auth = analysis.AccessNone // an Express entry with no stored access record
}
// scan/internal/judge/authorization.go at 85ba6329, still there: the policy fills in what the adapter did not record.
// Remove it with the next change that lets the adapter record the missing access.
```

### Adapters bind, they do not judge

An adapter proves which operation a call is, which value reaches which operand and which controls are on the way. It MUST NOT
leave out a record because a control looks sufficient. A guard is evidence for the model.

### A new language leaves every other request unchanged

A language gets its own components: its guidance, its contracts and its own copy of an input component. Adding it MUST NOT change
the bytes of a request for another language or family. Widening a shared component changes its digest for every family that
uses it.

### What Protected needs

Protected MUST rest on the answers and the recorded evidence together. The policy checks in this order and stops at the first
that applies:

1. The record starts in Review.
2. The answers carry the protocol of this record.
3. The facts exist and are valid, the claim kind matches, and every required evidence role has evidence.
4. No answer contradicts a recorded fact.
5. No gap that matters for the claim, and no reading limit, is left.
6. The rule for Protected holds. A control that the answer names is recorded.
7. The rule for a finding holds.
8. Everything else stays in Review.

This is the [policy order](../specifications/scan/symfony-more-analyzers.md#27-protocol-and-policy-pattern-for-a-new-family) that the
operation-centered families follow. Both saved-report readers repeat the Protected rule, so a change to it is made in all three
places.

#### Desired ✅

```go
allowList := f.HasKeyGuard(analysis.KeyAllowList)
if restriction == "adequate" && allowList {
	a.FindingStatus, a.Protection = "protected_for_claim", "sufficient"
}
// shortened from scan/internal/judge/mass_assignment.go: the answer and the recorded guard, both
```

### Unknown names are never silent

An unknown framework, driver or library MUST give a record where the source shows the operation, at least as Review, or a visible
gap where it does not ([recall first](scan-design.md#recall-first-confidence-informs)). The tests use names that occur nowhere else
in the code.

### Bounded work

A new walk MUST have a bound, and MUST keep the broad result and a gap when it reaches the bound. Its cost MUST NOT grow with the
number of paths or of nested copies of a value. A precise walk over nested members once took exponential time
([following more code](../learnings/detection-generalization/following-calls.md)).

### Tests for every form and language

Each form has a vulnerable, a safe and an unclear case in every language that has the form, as synthetic sources scanned
offline. The vulnerable case gives a record with the right source and operation. The safe case records its control and is
never Protected for a wrong reason. The unclear case stays in Review and says why. A second fixture with other names and
another shape shows that no rule matches on vocabulary. The policy has a table test with one row for each rule.

### Measured before it ships

A new kind of judged record, and every change to a question, choice, contract or fact text, is measured with the model before it is
called supported ([experiments](scan-design.md#experiments-and-measurement);
[measure a change](decision-model-requests.md#measure-a-change-to-a-request-or-question)).

## Change an existing analyzer

- [ ] **Facts.** Change the type and its `Validate` in `analysis/<weakness>.go`, then every producer. Update both readers together.
  A field added within the current schema can be optional. Follow
  [saved records](scan-design.md#saved-records-are-contracts) for required or renamed fields. A new fact goes into the report first. It goes
  to the model only when the specification says so, with the version change and the paid measurement that
  [requests](decision-model-requests.md#keep-proven-facts-in-the-record) requires.
- [ ] **Question, choice, contract or instruction text.** Take a new protocol version and write its answer texts. Regenerate the
  answer meanings of the Agent ([command](#create-a-new-analyzer)), and correct the pages that name the protocol
  (`git grep -n '<old protocol>' docs`). Keep prior question protocols readable within supported reports. Which step follows depends on who gets the new text:
  - *Every record of the family:* raise the family's protocol constant, for example `AuthorizationProtocol` in
    `analysispacks/authorization.go`. `familyProtocol` and `meaningSources` pick it up.
  - *Only some records:* add a protocol of their own, as `MassAssignmentProtocolV2` is. Choose it in `protocolVersion`
    (`judge/validation.go`), choose the same questions in `questionsFor` (`judge/injection.go`) and in `ForUse`
    (`analysispacks/material.go`), and register it in `meaningSources` (`analysispacks/answer_meanings.go`). Accept it
    in the policy's protocol check (`judge/<weakness>.go`) and wherever the report compares the protocol
    (`git grep -n 'Protocol' scan/internal/report`); otherwise its records stay in Review. Check both
    saved-report readers as well: their rule for Protected can name protocols. `exposure` and `configuration` choose in
    `ExposureProtocolFor` and `ConfigurationProtocolFor`.
- [ ] **Policy.** Add a row to the policy test. When the Protected rule changes, change `saved_protection.go` and
  `agent/internal/codescan/wire_protection.go` with it.
- [ ] **Strategy.** Check the selectors when an answer is added or renamed: the table and the kind defaults in
  `internal/scanmeaning/strategy.go`, the copy in `strategy_spec_test.go` beside it, and section 4.2 of the
  [strategy index](../specifications/scan/remediation-strategies/01-strategy-index.md). A new strategy gets its title and
  pattern in `analysispacks/strategies.go`.
- [ ] **Documents.** The analysis guide and the coverage page.

## Bind another language

Language support MUST distinguish recognized files, runnable entry modes and enabled families.
A grammar test can show that a reader parses Java syntax. To claim analyzer support, the
specification for each analyzer MUST identify the supported entries and the evidence for each
binding. An independent reviewer MUST trace the producer through selection to the saved record
and check that evidence
([review passes](pr-process.md#review-passes-run-in-series)).

- [ ] **Reuse.** Compare the existing readers first. Keep shared decisions in their current owner.
  When two bindings repeat a rule, compare a shared implementation against both before changing it.
  Measure repeated work and the effect on existing requests before claiming an optimization.
- [ ] **Producer.** One file in the language package, on the shared kind and fact type, called from that package's analysis.
  A wanted operation that the engine cannot reach is an engine change, made first.
- [ ] **Family.** Add the language to `Languages` in `families.go`. Check `entryIDs` and enforce the language's entry restrictions
  in `select.go`. Check both allowed entry kinds in the example below.
- [ ] **Guidance.** Add the component that `languageID` names, in the [place for the family](#where-guidance-and-input-components-live).
  Without it the catalog is invalid and every scan fails.
- [ ] **Input component.** Only when the [test](#where-guidance-and-input-components-live) shows that one is needed.
- [ ] **Contracts.** One for the operation, not one for each library, unless the order of decisions ended at specific code.
  Use the language naming rule enforced by the family selector. For example, `select.go` checks `python-` for operand families
  and `php-` for PHP API contracts, with named Symfony exceptions and shared IDs covered by `anyLanguage`. Some policies list
  accepted contracts by name (`judge/exposure.go`, `authorization.go`, `account.go`); add the new one there.
- [ ] **Source language.** Extend `sourceLanguage` in `xss_selection.go` when the record can sit in a template or a configuration
  file.
- [ ] **Requests of the others unchanged.** `TestExistingFamilyRequestsUnchanged`, `TestFamilyDigestIsolation` and the predecessor
  tests stay green without new goldens.
- [ ] **Tests** for each enabled binding in the language package, a new entry in
  `scan/cli/testdata/architecture-baseline.json`
  (`go test ./scan/cli -run TestArchitectureBaseline -update-architecture-baseline`), and the paid check.
- [ ] **Documents.** Analysis guide, coverage page and language support page. The class table in `docs/scan/detection-capabilities.md` is
  generated: put the languages of the class into `weaknessClasses` in `scan/internal/report/docs_lists_test.go`, then run
  `go test ./scan/internal/report -run TestGeneratedLists -update`. The `Coverage` text of the finding type in `scan/internal/report/finding_types.go`.

### Desired ✅

For an entry-bound family, test both HTTP and explicit function entries when setting
`PythonHTTPOnly` or `PHPHTTPOnly`. The entry guards in `scan/internal/analysispacks/select.go` allow both.

### Not desired ❌

> Set `PythonHTTPOnly` or `PHPHTTPOnly` when only HTTP entries are read.
>
> Earlier wording in `.zazz/standards/analyzers.md` at `23f6a3f3c`. This drops the function case.

### Where guidance and input components live

| Families | Guidance |
| --- | --- |
| `sql`, `nosql`, `xss`, `logging`, `validation` | A section of `guidelines/<language>.md`, cut out by `FamilyBody` in `guidelines/families.go`. PHP and Java logging use `logging_php.md` and `logging_java.md` respectively. `nosql` refuses every language except JavaScript and TypeScript there |
| `command`, `path`, `ssrf` | `guidelines/<family>_<language>.md`, embedded and chosen in `guidelines/command.go`, `path.go` and `ssrf.go`. The component is built in `analysispacks/command_descriptors.go`, `path_descriptors.go` and `ssrf.go` |
| `pollution` | The text `PollutionGuidelines` in `guidelines/pollution.go`; the component in `analysispacks/pollution.go` |
| `exposure`, `mass-assignment`, `authorization`, `account`, `configuration` | Text written in Go, in `applicationDescriptors` and `javascriptApplicationGuidance` of `descriptors.go`. There is no Python branch yet |
| `code`, `redirect`, `upload`, `deserialization` | `interpreterDescriptors` in `code_redirect.go`, with its own list of languages |
| `outbound` | Text written in Go, in `analysispacks/outbound.go` |

**Input component: find out by a test, not by reading.** Scan a fixture of the new binding under an HTTP entry with
`scan --analyze --json <fixture>` and look at `uses[].analysis_components.failure`. When it says `component applicability conflict`, the
selected component does not accept this kind. Then give the family its own copy and its own case in `select.go`; for Python the case
belongs in the language branch, next to `operandFamily`. Never widen a shared component for a new family. Without a failure nothing is
needed.

## Add a form

- [ ] State the form as a pattern and find the lowest layer that can read it: engine, language package, then contract.
- [ ] Extend the shared definition first when the form is new for every language, then bind it.
- [ ] Keep the existing records, with the change off and on
  ([following more code](tracing.md#following-more-code-only-adds-records)).
- [ ] A new recognized control also needs a row in `analysispacks/protection_forms*.go`. That catalog covers JavaScript and TypeScript,
  and its page `docs/scan/protection-forms.md` is generated.
- [ ] Update the coverage page: what is now read, and what still is not.

## Create a new analyzer

The families added in November 2026 show the work: exposure and mass assignment
([PR #42](https://github.com/zazzcode/zazzles/pull/42)), authorization ([PR #43](https://github.com/zazzcode/zazzles/pull/43)), account
([PR #45](https://github.com/zazzcode/zazzles/pull/45)) and configuration ([PR #46](https://github.com/zazzcode/zazzles/pull/46)). Strategies,
answer meanings and the Agent reader came after them and are needed now as well.

Start from the closest family and find every place that names it:

```bash
git grep -nE 'MassAssignment|mass[-_]assignment' -- scan agent ':!*testdata*' ':!*_test.go'
```

Each hit gets a sibling, or the pull request says why not.

- [ ] **Specification** with the answers to [the questions above](#decide-change-bind-add-a-form-or-create).
- [ ] **Record.** `analysis/<weakness>.go`: kind, facts, `Validate`. The field in `analysis.go`.
- [ ] **Producers** in every language that has the operation, in the same deliverable or with the missing languages named.
- [ ] **Family.** `families.go`: the entry in `Families`, `familyProtocol`, `familyContract` and `contractIDs`. A family
  that is missing in `contractIDs` silently gets the NoSQL contracts; return `nil` when it has none.
- [ ] **Pack.** `analysispacks/<weakness>.go` with protocol, questions, choices, required roles and contracts. Its components in
  `descriptors.go`, all with their own IDs. Name the family in `applicationFamily`, or in `ownsComponents` and with a branch of its
  own in `flowID`; otherwise the shared loop builds its components and `flowID` silently gives `flow.local`.
  `select.go` when the contract is optional or the input component differs.
- [ ] **Request.** `questionsFor` in `judge/injection.go`; the instruction in `judge/client.go`; the facts in `judge/bundle.go` and
  `wire_facts.go`. A role that the policy reads and that is not a required role goes into `gateRoles` of `judge/budget.go`, so that a
  large request keeps it.
- [ ] **Policy.** `judge/<weakness>.go`, the case in `applyPolicy`, and its table test.
- [ ] **Finding.** Type and mapping in `finding_types.go`; a describe step in `findings.go`; advice in `guidance.go`; rule and CWE in
  `sarif.go`.
- [ ] **Strategy.** A selector for each answer that gives a finding, in `strategies.go`, and the same rows in the
  [strategy index](../specifications/scan/remediation-strategies/01-strategy-index.md) and its test. Prefer an existing strategy.
- [ ] **Answer meanings.** Texts in `answer_meaning_texts.go`. Write the two files of the Agent with
  `go test ./scan/internal/analysispacks -run 'TestStrategyCatalogFiles|TestAnswerMeaningCatalogFile' -update`.
- [ ] **Readers.** `saved.go` (`savedClaimEndpoint`, `savedCompletenessClaim`) and `saved_protection.go`. In `agent/internal/codescan`:
  `wire_scan.go`, `wire_evidence.go` (`validClaimEndpoint`), `wire_judgment.go` (`judgmentFamily`) and `wire_protection.go`. Test a
  saved report of the new kind through both, as `TestDocumentProtocolAcrossReaders` does for document operations.
- [ ] **Evaluation.** Rows in `.zazz/evaluation/recall-gap-inventory/`, the architecture baseline, and the paid check.
- [ ] **Documents.** Analysis guide and its index, coverage page, a row in `weaknessClasses` (`scan/internal/report/docs_lists_test.go`) for
  the generated lists, the
  [analyzer table](../architecture/analysis-packs.md#current-implementation-status) and
  [finding types](../architecture/finding-types.md).

### What a test tells you, and what it does not

On 2026-12-15 an unfinished family was registered in a build overlay, with its components and nothing else, and all Scan and Agent
tests were run. The tests for findings, readers and the class table were added after that.

| Forgotten | What happens |
| --- | --- |
| A component that the registration names | The catalog is invalid: no scan runs |
| The family in the expected list | `TestFamilyComponentSelection` fails |
| Answer meanings | `TestAnswerMeaningsComplete`, `TestWrittenTextsReviewed` and `TestAnswerMeaningCatalogFile` fail |
| A fixture that sends its questions | `TestAnswerMeaningsMatchRequests` fails |
| A fixture, policy and strategy that give a finding | `TestEveryConfirmedAnswerHasOneStrategy` fails |
| Finding type, text, advice, SARIF rule | `TestRegisteredKindsHaveTheirOwnFinding` fails |
| Either saved-report reader | `TestSavedReaderKnowsEveryRegisteredKind` or `TestReaderKnowsEveryRegisteredKind` fails |
| A row in the class table | `TestGeneratedLists` and `TestCoveragePageNamesEveryFamily` fail |
| The rule for Protected in either reader, the claim that a producer writes, the text of the guides | **No test fails.** Check them by hand |

## Merge or remove an analyzer

Merge two analyzers when they ask the same question on the same evidence. Remove specific code when a general way finds the same
records. Remove an analyzer when its weakness is covered by another one, or when the owner drops the check.

- The comparison is made record by record. No record may be lost, except one that the specification names.
- The owner decides, because the family name, the finding type and the coverage are visible to users
  (lead default, 2026-12-15, open to the owner's revision).
- Within a supported [report version](scan-design.md#saved-records-are-contracts), both readers
  keep the kind, protocol and answers readable. A published finding type or strategy ID is
  never reused for another meaning (lead default, 2026-12-15, open to the owner's revision).
- The same change removes the old code, its components, its tests and its documents. Two ways to make the same record do not stay
  side by side, unless one adds evidence that the other cannot.
