# 01 — Strategy index

Parent: [Remediation strategies](README.md). Branch `scan-strategy-index`, stacked on
[00](00-model-confidence.md) (`scan-show-model-confidence`).

## 1. Capability

Each finding names the strategy that repairs its pattern. The choice comes from the finding kind and the closed answers
the decision model already gave. The result is saved with the finding, shown in the report and carried in the
remediation packet, so an agent opens the right card without interpreting prose.

## 2. Required reading

- [Interpreting results](../../../../docs/scan/interpreting-results.md#result-statuses): statuses and recommendations.
- [08 Advice follows the judgment](../remediation-evidence/08-advice-follows-judgment.md): the recommendation is built
  after the final status.
- [01 Work-item packet](../remediation-evidence/01-work-item-packet.md#43-one-packet).
- Code: `scan/internal/analysispacks/families.go`, the question and choice functions beside it,
  `DocumentOperationQuestions`, `SQLTextOperationQuestions` and the other protocols chosen per record in
  `protocolVersion` (`scan/internal/judge/validation.go`); every `apply…Policy` in `scan/internal/judge/`;
  `scan/internal/report/findings.go` (`describe`), `sarif.go`, `report.html`; `scan/internal/analysis/findings.go`,
  `saved.go`; `agent/internal/codescan/wire_report.go`, `packet.go`, `packet_prose.go`.
- Pattern to follow for a generated file: `scan/internal/analysispacks/protection_forms_test.go` (`-update`).
- Standards: [testing](../../../standards/testing.md), [code structure](../../../standards/code-structure.md),
  [docs hygiene](../../../standards/docs-hygiene.md).

## 3. Invariants

1. No status, policy, request byte, Finding ID, Use ID or work ID changes. Work IDs derive from the digest of the
   findings file, so a report of a build that saves strategies has other work IDs than a report of an earlier build,
   as with every earlier change to the saved report; the same saved report keeps its work IDs.
2. Selection reads only the finding's kind, final status, saved answers, the closed codes of 4.1 and whether a scanner
   rule set a poor-practice status. It reads no source text, path, language, package or contract ID, and no confidence.
3. Selection is a pure function of those inputs and the catalog.
4. A finding the catalog cannot place says so. It never gets a near match.
5. A published strategy ID is never removed or given another meaning.

## 4. Semantics

### 4.1 Catalog

`scan/internal/analysispacks/strategies.go`:

```go
type Strategy struct {
	ID      string `json:"id"`      // "restrict-destination"
	Title   string `json:"title"`   // imperative, at most 60 characters
	Pattern string `json:"pattern"` // one sentence: what the request controls
}

// A selector matches when the kind is equal, every named answer is one of the
// listed values, every question in Absent has no saved answer, and Code, when
// set, is one of the finding's codes.
type Selector struct {
	Kind     string
	Order    int                 // unique within a kind; lower is tried first
	Answers  map[string][]string
	Absent   []string
	Code     string
	Strategy string
}

type StrategyInput struct {
	Kind, Status string
	Answers      map[string]string // empty unless the assessment is completed
	Codes        []string
	PracticeRule bool // poor_practice set by a scanner rule, not by the assessment
}

func Strategies() []Strategy // sorted by ID, defensive copy
func SelectStrategy(in StrategyInput) analysis.StrategyChoice
```

`StrategyChoice` is defined in `scan/internal/analysis`, because `Finding` holds it and `analysis` cannot import
`analysispacks`. Its fields are those of 4.4.

**Codes**, a closed list built by the report package from facts already saved:

| Code | Set when |
| --- | --- |
| `interpolated_query_text` | The use has the gap `query_text_interpolated` |
| `response_fields` | The authorization facts list response fields |
| `data_exposure` | The authorization facets hold `data_exposure` |

**Coverage rule.** The title and the pattern sentence of a strategy cover everything that each of its selecting
answers, codes, practice rules and kind defaults describes, in every protocol, and no more. They name no language,
framework, package or driver. A selecting answer that needs a different repair than its strategy gets another
strategy; the sentence is not widened to fit it. The sentence must be true of every record that can get the strategy,
not only of the answer descriptions: each practice rule, each kind default and each Review record, whatever the origin
of its values. A value can come from the request, from storage or from a file, so a sentence names the request only
where the kind is defined by one.

The codes are needed because the kind and the answers are the same for different repairs: an `authorization_candidate`
can be a write without an owner check or a response that returns stored credentials.

### 4.2 First strategies and their selectors

| ID | Title | Pattern |
| --- | --- | --- |
| `bind-values` | Bind outside values apart from the statement | A value from outside the code is placed inside the text of a query statement. |
| `build-structure-in-code` | Build query structure in code | A value from outside the code supplies query operators, keys, or a whole filter, stage, pipeline or command document. |
| `constrain-the-process-call` | Constrain the process call | A value from outside the code reaches a shell command, chooses the program or its shell settings, or becomes an option or code the program acts on. |
| `contain-file-paths` | Contain file paths under a fixed root | A value from outside the code chooses a file path that can leave the intended directory. |
| `copy-named-fields` | Copy only named fields | A value from outside the code chooses which fields or properties a write sets. |
| `encode-for-the-output` | Encode for the output context | Untrusted text reaches browser markup or script without the encoding its context needs. |
| `enforce-the-field-policy` | Enforce the field policy on the server | A declared rule for a request field is not enforced on the server. |
| `escape-or-compare-patterns` | Escape patterns or compare plain values | Text from outside the code supplies the syntax of a regular-expression pattern. |
| `guard-object-keys` | Keep outside keys away from object prototypes | A key from outside the code reaches a prototype lookup and a later write. |
| `hide-account-existence` | Answer the same whether an account exists | A response tells a caller without a login whether an account exists. |
| `keep-secrets-out-of-output` | Keep secrets and personal data out of logs and responses | Credentials, personal data, sensitive stored fields or internal server state reach a log or a response. |
| `limit-records-to-the-caller` | Limit records and functions to the caller | An ordinary request can act on a record or use a function meant for someone else. |
| `map-names-to-a-list` | Map names to a fixed list | A value from outside the code chooses a name the code does not list: a field, column, table, collection, database, sort order, projection or keyword. |
| `parse-plain-data` | Parse outside bytes as plain data | Bytes from outside the code reach a deserializer that can create objects whose types or behavior the data chooses. |
| `protect-account-recovery` | Protect account recovery | A recovery secret can reach a recipient that is not tied to the account, or the secret can be guessed. |
| `remove-dynamic-code` | Keep outside values out of evaluated code and expressions | A value from outside the code becomes code, a template, a database-side script, or an expression or field path that the database evaluates. |
| `restrict-destination` | Restrict where outbound requests and redirects go | A value from outside the code chooses where the server connects or where the browser is sent. |
| `restrict-stored-files` | Restrict stored upload types and names | An upload keeps a type or extension the client chose. |
| `secure-the-setting` | Secure the deployed setting | A deployed setting weakens the application. |
| `store-passwords-with-a-slow-hash` | Store passwords with a slow hash | A password is stored as a fast digest. |

| Kind | Order | Condition | Strategy |
| --- | --- | --- | --- |
| `nosql_query_candidate` | 10 | `request_control=operator` | `build-structure-in-code` |
| | 11 | `request_control=expression_text` | `remove-dynamic-code` |
| | 12 | `request_control=pattern` | `escape-or-compare-patterns` |
| | 13 | `request_control=name` | `map-names-to-a-list` |
| | 14 | `request_control=written_fields` | `copy-named-fields` |
| | 20 | code `interpolated_query_text` | `remove-dynamic-code` |
| | 30 | `injection_protection=vulnerable`, `request_control` absent | `build-structure-in-code` |
| | default | | `build-structure-in-code` |
| `sql_query_candidate` | 10 | `request_control=statement_text` | `bind-values` |
| | 11 | `request_control=name` | `map-names-to-a-list` |
| | 20 | `injection_protection=vulnerable`, `request_control` absent | `bind-values` |
| | 21 | The same condition as 20 | `map-names-to-a-list` |
| | default | | `bind-values` |
| `code_execution_candidate`, `template_injection_candidate` | 10 | `code_control` is `whole_program` or `inside_string_literal` | `remove-dynamic-code` |
| `command_execution_candidate` | 10 | `shell_syntax_protection=vulnerable` | `constrain-the-process-call` |
| | 11 | `executable_control=unsafe` | `constrain-the-process-call` |
| | 12 | `argument_control=unsafe` | `constrain-the-process-call` |
| `path_traversal_candidate` | 10 | `path_traversal=vulnerable` | `contain-file-paths` |
| `ssrf_candidate` | 10 | `destination_control` is `full_url` or `host` | `restrict-destination` |
| `open_redirect_candidate` | 10 | `destination_control` is `full_url`, `host` or `path_only` | `restrict-destination` |
| `xss_candidate` | 10 | `xss_exposure=vulnerable` | `encode-for-the-output` |
| `file_upload_candidate` | 10 | `execution_exposure=served_executable` | `restrict-stored-files` |
| `authorization_candidate` | 10 | code `response_fields` | `keep-secrets-out-of-output` |
| | 20 | `access_adequacy=inadequate` | `limit-records-to-the-caller` |
| | 30 | code `data_exposure` | `keep-secrets-out-of-output` |
| | default | | `limit-records-to-the-caller` |
| `deserialization_candidate` | 10 | `deserialization_exposure=vulnerable` | `parse-plain-data` |
| `prototype_write_candidate` | 10 | `prototype_key_control=vulnerable` | `guard-object-keys` |
| `mass_assignment_candidate` | 10 | `key_control=request_chosen` | `copy-named-fields` |
| `log_sink_candidate` | 10 | `log_exposure=vulnerable` | `keep-secrets-out-of-output` |
| `info_exposure_candidate` | 10 | `exposure_output=internal_state` | `keep-secrets-out-of-output` |
| `account_enumeration_candidate` | 10 | `existence_disclosure=discloses` | `hide-account-existence` |
| `recovery_delivery_candidate` | 10 | `recipient_control=request_controlled` | `protect-account-recovery` |
| | 11 | `secret_quality=weak` | `protect-account-recovery` |
| `password_hash_candidate` | 10 | `hash_strength=fast_digest` | `store-passwords-with-a-slow-hash` |
| `configuration_candidate` | 10 | `weakness=weakens` | `secure-the-setting` |
| `input_validation_candidate` | 10 | `validation=insufficient` | `enforce-the-field-policy` |

A kind without a default row in the table uses the strategy of its other rows as its default. `outbound_http_candidate`,
`xss_data_candidate` and `account_creation_candidate` are observations with no repair pattern. They have no selector.

Document and SQL text policies write `injection_protection` themselves beside `request_control`. `Absent` keeps that
value from adding "bind the value" to a finding about a name, which cannot be bound. A contract record has no
`request_control`, so it names both strategies: the scanner does not know whether the text is a value or a name.

The authorization policy confirms only with `access_adequacy=inadequate`, so a confirmed record with `data_exposure`
gets `limit-records-to-the-caller` first and `keep-secrets-out-of-output` in `also`. Row 30 is primary only for Review
records.

### 4.3 Selection

- **Status.** `confirmed_vulnerability`, `poor_practice`, `needs_review`, `needs_evidence` and `supported_potential` get
  a strategy. `protected_for_claim` and `not_applicable` get none, with `reason: "no_repair_for_status"`. The status is
  checked before the kind, so a protected record of a kind without selectors has this reason.
- **Established.** `established` is true for `confirmed_vulnerability` and `poor_practice`. For the others the strategy is
  the pattern to check, not an established defect.
- **Primary.** The matching selector with the lowest order. When none matches, the kind default.
- **Basis.** `practice_rule` when `PracticeRule` is true, also when an answer matched too. Otherwise `answer` when the
  primary selector names an answer, `fact` when it names only a code, and `kind` for the default.
- **Also.** Strategies of the other matching selectors, without repeats and without the primary, in order, at most two.
  The kind default is never listed here.
- **Matched.** The answers the primary selector named, with their saved values, also under `practice_rule`. Empty when
  the primary selector names no answer or is the kind default.
- **No selector for the kind.** `primary` is null with `reason: "no_strategy_for_kind"`.

`unknown`, `cannot_tell` and missing answers match nothing.

Primary, also, matched and the basis without the practice rule are one function of the kind, the answers and the codes:
`scanmeaning.SelectStrategy` (4.5). The writer adds the status and the practice rule.

### 4.4 Saved field

On the finding, next to `recommendations`:

```json
"strategy": {
  "primary": "restrict-destination",
  "also": [],
  "established": true,
  "basis": "answer",
  "matched": { "destination_control": "full_url" },
  "reason": null
}
```

It is optional and additive. The finding object in the saved schema is open and neither reader refuses an extra field, so
`schema_version` and `presentation_version` stay. `describe` sets it last, after the final status.

Both readers accept its absence. When present they reject:

- an ID that is not lowercase words joined by hyphens, at most 64 characters;
- a basis or reason outside the lists, or more than two `also`;
- `matched` answers that are not exactly the ones the selector table selects for the use: the saved answers of a completed
  assessment that the primary selector names, also under `practice_rule`, and none for a code row or the kind default;
- a basis other than `practice_rule` that is not the one the table selects: `answer`, `fact` or `kind`;
- `practice_rule` beside a status that the assessment set, or another basis beside one that a scanner rule set;
- a primary for a kind without a strategy, or `no_strategy_for_kind` for a kind that has one;
- a primary that the selector table names and does not select as primary for the use, or an `also` that the table names
  and does not select beside that primary (D-6);
- an `established` value that does not fit the status.

Each reader selects again with `scanmeaning.SelectStrategy` from its own record: the kind, the answers of a completed
assessment and the three codes. It compares basis, `matched` and each saved ID that the table names. `kind` beside a judged
repair status is right for some records (AC-1), so no rule on the saved fields alone can tell a wrong basis; the reader
needs the table.

A well-formed ID that the selector table of the reader's build does not name is accepted, as primary or in `also`, so that
a report from a build with a new strategy stays readable (D-6). An ID that the table names is held to the selection: the
primary must be the selected primary, and an `also` must be one of the selected others. So a reader never shows the card of a
known strategy for a record that does not select it. A report whose basis, `matched` or known ID does not fit this build's
table, because it was edited or another table wrote it, is refused. The Agent's message and the scanner's both name that
cause and ask for a new scan. The packet gives an unknown ID no card. SARIF export re-runs `Enrich` and therefore selects with the current catalog, as it already does for
recommendations. Invariant 5 keeps older IDs valid.

### 4.5 One catalog for both modules

The Agent cannot import `scan/internal`, and `analysis` cannot import `analysispacks`. So:

- The selector table of 4.2, the kind defaults, the three codes and the selection of 4.3 without the status and the practice
  rule live in `internal/scanmeaning` (`strategy.go`), which imports neither tool. The writer (`analysispacks.SelectStrategy`)
  and both readers call `scanmeaning.SelectStrategy`. The table decides a saved value, so it has this one owner and no copy.
- Titles and patterns stay in `analysispacks`.
- `agent/internal/codescan/strategies.json` holds ID, title and pattern. It is embedded in `remediate`.
- `go test ./scan/internal/analysispacks -run TestStrategyCatalogFiles -update` writes it. Without `-update` the same test
  fails when the file differs from the Go catalog. [02](02-strategy-cards.md) adds its index file to this test.
- The scanner's checks live in `analysis` beside the other finding checks. They need the table, not the catalog of titles
  and patterns.
- `TestSelectorsMatchSpecification` and `TestSelectorOverlayFails` hold the table to 4.2 in `internal/scanmeaning`.
  One table of 17 saved records, `internal/scanmeaning/testdata/strategy-verdicts.json`, gives the verdict of both readers:
  `TestStrategyBasisFitsTheTable` in `scan/internal/analysis` and `TestSavedStrategyFitsTheTable` in `agent/internal/codescan`.
- One report of the real scanner holds the record that no other saved report has: a scanner rule sets the exposure beside
  a completed assessment whose answer selects the strategy, so the basis is `practice_rule` and `matched` is not empty.
  `TestExposureRuleBesideAnswer` writes it with a local stub model in `scan/cli` (`testdata/data-exposure/rule-beside-answer/`)
  and reads it in `agent/cli`.
- The writer has no list of statuses: `scanmeaning.FinalStatus` says which still ask for work, as for both readers
  (`TestWriterAsksTheStatusOwner`).

### 4.6 Presentation and packet

- **HTML and SARIF.** The report names the strategy title and ID above the recommendation, with "pattern to check" when
  `established` is false. SARIF gets `scan.strategy` on the result.
- **Recommendation.** Unchanged. It stays the short version for a person reading the report.
- **Packet.** `finding.strategy` is a required field of the packet schema. It is null for an older report. Otherwise it is
  the saved object plus `cards`: for the primary and each `also`, the ID, the title and the path
  `references/strategies/<id>.md`, relative to the installed skill directory and the same in both installed copies, or a
  null path for an unknown ID. The confidence of a matched answer is in
  `model_answers` ([00](00-model-confidence.md)) under the same question. The card files arrive with 02. A build between
  the two is not installed in an application.
- **Intake.** `scan-inspect` output stays byte-identical.

### 4.7 Selection check

No model call and no repair. An isolated evaluator reads the source and the pattern sentences of 4.2, not the scanner's
choice, and names the fitting strategy for each sampled finding. The lead then compares.

- **Sample.** Every confirmed and poor-practice finding of ThreatByte and vulnerable-node (22). From DVWA 30: sort its
  confirmed and poor-practice findings by finding ID; take the first finding of each pair of kind and primary strategy,
  then the second of each pair, then the rest in order, until there are 30. From the lab, for each of the 72 vulnerable
  routes, its confirmed finding with the lowest finding ID.
- **Count.** A primary is right when it equals the evaluator's choice. A finding whose code is safe is graded by the
  pattern it claims and is also counted on its own. A route without a finding is a detection miss, reported apart.
- **Pass.** At most one wrong primary in ThreatByte and one in vulnerable-node, at least 27 of 30 in DVWA and at least 90%
  in the lab. No strategy with five or more sampled findings in one application is below 80%.
- **On failure.** Correct the selector by its general cause, and repeat on DVWA findings not sampled before.

All four applications were used in development, so this shows that selection works here, not that it generalizes.

## 5. Scope

**Allowed directories:** `internal/scanmeaning/`, `scan/internal/analysispacks/`, `scan/internal/judge/` (tests only), `scan/internal/report/`,
`scan/internal/analysis/`, `scan/cli/` (tests), `agent/internal/codescan/`, `agent/cli/`, `docs/scan/`, `docs/agent/`. One
draft pull request.

**Non-goals.** Card text (02), new questions (03), any change to recommendation text, per-language or per-driver
selectors, agent triage scope.

## 6. Decisions

- **D-1. Select by answer, not by recommendation text or finding type.** One finding type covers several repairs: a NoSQL
  finding can need a fixed list, an escape or named fields.
- **D-2. Go selects, the agent may disagree.** The agent reads the code and can choose another strategy or record that
  none fits. It names the reason. *Rejected:* asking the model to name the strategy. Added questions move other answers.
- **D-3. No language field.** The same answers occur in all three languages. Language differences live in the card.
- **D-4. Review items get a strategy too,** marked as not established. Triage starts from the same pattern, and the card's
  first section tells how to see that the code is already safe.
- **D-5. Three scanner codes beside the answers.** *Why:* without them a response that leaks credentials would be told to
  limit records. *Rejected:* reading finding types or contract IDs.
- **D-6. Accept unknown IDs.** *Why:* rejecting them would make a whole report unreadable after a catalog addition.
  Kept on 2026-12-20: the readers compare basis and `matched` with the table.
  Rule since review pass 1 of the same day: "unknown" means an ID that the selector table of the reader's build does not
  name. Such an ID is accepted wherever it stands. An ID that the table names must be the one the selection gives for the
  record: the primary as primary, another as one of `also`. *Why:* without it a judged log exposure saved with
  `bind-values` passed both readers, and the packet named the installed card of `bind-values` for a log record. The readers
  then proved the explanation and not the choice. *Not required:* that every selected `also` is saved, or their order.
  *If one more form appears:* compare the whole selection and give up D-6, not one more special case.

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | For every registered kind with a policy and every protocol chosen per record, each combination of registered choices that the policy makes `confirmed_vulnerability` or `poor_practice` gets a non-null primary. A combination whose basis is `kind` fails unless the test lists it with a one-line reason; today these are confirmations that do not read the selecting answer, such as a code sandbox advisory, a redirect prefix test and a cited path witness. The test lists each kind and protocol it ran and fails when one has no confirming combination | `TestEveryConfirmedAnswerHasOneStrategy` in `scan/internal/judge` |
| AC-2 | Each practice rule (SQL and NoSQL query text, XSS raw output, two logging rules, upload type) gets its strategy with `practice_rule`, with no judgment and with an answer that says protected | `TestPracticeRuleStrategy` in `scan/internal/report` |
| AC-3 | Every kind, question and answer in a selector is registered in some protocol. Orders are unique within a kind. No text names a language, framework, package or driver from the list in the test | `TestStrategyCatalogWellFormed` |
| AC-4 | Every row of 4.2, the five rules of 4.3, a name finding without `bind-values`, and a contract SQL finding with both | `TestSelectStrategy` in `scan/internal/analysispacks` and in `internal/scanmeaning`, `TestSelectorsMatchSpecification`, `TestWriterUsesTheSharedSelection` |
| AC-5 | Synthetic JavaScript, Python and PHP findings with the same kind and answers get the same strategy through the real scanner with a local stub judge | `TestStrategyIsLanguageNeutral` in `scan/cli` |
| AC-6 | Both readers accept new and old reports and an unknown ID, and reject each malformed case of 4.4 | `TestSavedStrategy` in both modules; for basis, `matched` and a known ID the two table tests of 4.5 (rows 13 to 17 for the IDs) and `TestExposureRuleBesideAnswer` in both modules |
| AC-7 | `strategies.json` equals the Go catalog | `TestStrategyCatalogFiles` |
| AC-8 | Request bytes, IDs, statuses and recommendation text are unchanged on the architecture baseline fixtures | `TestArchitectureBaseline`, request-byte test |
| AC-9 | The packet carries the strategy and card paths, null for an older report, and validates against its schema. `scan-inspect` goldens are unchanged | `TestScanPacketStrategy` |
| AC-10 | Coverage over the four saved reports of the series README, re-enriched offline by the new build: every confirmed and poor-practice finding has a primary. The table per application and strategy is recorded here | Lead, offline |
| AC-11 | Selection check of 4.7 passes before cards are written | Independent evaluator |

## 8. Test strategy

Table tests over the protocols instead of one test per strategy. One end-to-end test with a local HTTP stub for the three
languages. No paid call.

## 9. Execution

1. `TestEveryConfirmedAnswerHasOneStrategy` fails first. Add the catalog and selection.
2. Saved field, both readers, SARIF and HTML.
3. `strategies.json`, packet and schema. Docs.
4. AC-10 and AC-11.

Halt when a policy can confirm a combination that fits no strategy in 4.2: report it, do not stretch a strategy.

## 10. Open questions

None. The strategy list in 4.2 is a lead default that the owner may revise.

## 11. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Reviewed and corrected. Confidence moved to [00](00-model-confidence.md). Every kind now names the answers
  that select, because twelve strategies had none. Added `Absent` and three codes: without them name findings also got
  "bind the value", and credential responses and `$where` text got the wrong strategy. Split account security into three.
  Renamed `run-without-a-shell`, which did not fit program and option control. Placed tests and the shared file where the
  packages can be imported. Unknown IDs are accepted. The selection check moved here from 02, because it needs no card.
- 2026-12-15 · Independent check against every confirming policy. No confirming answer set lacks a strategy or has two
  equal ones. Real kind names replace descriptions. `StrategyChoice` lives in `analysis`, which the saved finding needs.
  AC-1 now fails on an unexplained kind-default confirmation instead of asserting "one primary", which the order already
  guarantees. Status is checked before kind. The DVWA and lab samples are fixed by a decidable rule. Card paths are
  relative to the skill directory. Row 30 is named as Review-only.
- 2026-12-15 · Implemented AC-1 to AC-9 on `scan-strategy-index`. Readings chosen where the text left room, each
  keeping the invariants:
  - AC-1 runs every combination of registered choices over every record of the language and pipeline fixture
    repositories, plus built records for the protocols chosen per record that no fixture reaches with complete
    evidence. It lists 29 kind and protocol pairs, each with a confirming combination. Two confirmations rest on the
    kind default and are listed with their reason: the code sandbox advisory and the redirect prefix test. The cited
    path witness reads `path_traversal=vulnerable`, so its basis is `answer` and it needs no listing. No confirmed
    combination fell outside 4.2.
  - Selection reads the saved answers after policy, so the Go-written `injection_protection` of the two operation
    protocols counts, as 4.2 intends. `interpolated_query_text` reads the use's own gaps. `PracticeRule` is true for
    poor practice unless a completed assessment recorded that same status, the rule of `status_from_assessment` in 00.
  - `established` follows the status alone, also without a primary. Every member of the saved object is written and
    required. Both readers also reject a primary beside a reason, a reason that does not fit the status, a basis
    without a primary, an `answer` basis with nothing matched, a `fact` or `kind` basis with something matched, a
    `practice_rule` basis on another status, an `also` that repeats, and a null `also` or `matched`.
  - Titles are written here; 4.2 gave only IDs and patterns. Patterns end with a period.
  - `TestArchitectureBaseline` takes the report and SARIF digests without strategies and pins strategies in a new
    `strategy_sha256`. The golden changed only by that added line per fixture, which shows AC-8.
  - The shared-helper reference pair stays a capture of a build before strategies, so the `scan-inspect` goldens
    that read it are unchanged. `TestSharedHelperBundle` compares the regenerated report with the pinned one after
    removing strategies, and checks that each regenerated strategy is valid. The fixture's README says so; the lead
    allowed that file in the first fix round.
  - The Agent cannot run the scanner, so `TestStrategyCapture` pins a judged report of this build, made with a local
    stub judge, under `scan/cli/testdata/strategy-capture/`. The Agent's reader and packet tests read it.
  - AC-10: `--export-sarif` re-runs `Enrich` but skips grouped members. `TestStrategyTableOfSavedReport` in
    `scan/cli` runs only with `SCAN_STRATEGY_TABLE_REPORT` and `SCAN_STRATEGY_TABLE_OUTPUT` set. It re-enriches a
    saved report offline and writes kind, status, group, primary, also, basis, matched and reason for every finding,
    then the established count per strategy. No product command was added.
  - The saved findings schema gains the optional `strategy`. The HTML line also names each `also`.
- 2026-12-15 · The first selection check failed one rule. Application totals passed (9 of 10, 12 of 12, 28 of 30 and 64
  of 70), but `remove-dynamic-code` was right for 6 of 9 findings in one application. Cause: `expression_text` also
  covers a string that the database reads as an expression or a field path, and the pattern sentence named only code,
  templates and scripts, so a reader looked for code that was not there. The sentence was wrong, not the selector. Added
  the coverage rule to 4.1 and audited all 20 strategies against the registered description of every selecting answer,
  code, practice rule and kind default. Titles and patterns were completed for `remove-dynamic-code` (database
  expression or field path), `keep-secrets-out-of-output` (personal data and sensitive stored fields),
  `parse-plain-data` (objects whose types or behavior the data chooses, not plain parsing), `map-names-to-a-list`
  (column, database, projection), `build-structure-in-code` (pipeline), `constrain-the-process-call` (shell settings,
  code the program acts on), `encode-for-the-output` (untrusted, not only request, text), `restrict-stored-files` (type
  or extension kept where the server can serve or run it), `contain-file-paths`, `guard-object-keys`,
  `escape-or-compare-patterns`, `copy-named-fields` and `hide-account-existence`. 4.2 now lists titles. IDs and
  selectors are unchanged; no answer needed a different repair. `TestSelectStrategy` had read its expectations from the
  catalog it tested; `TestSelectorsMatchSpecification` now holds the table to a literal copy of 4.2, and an overlay test
  shows that one changed row per kind fails it. Invariant 1 now says that work IDs differ between builds.
- 2026-12-15 · First fix round, after review. AC-1 lists the 29 expected kind and protocol pairs and fails on one not
  reached or one not listed. Both readers and the findings schema reject a null strategy and an unknown member inside
  it. The shared-helper README states how its older pair is compared and what replacing it would change.
- 2026-12-15 · Second fix round. Two sentences said more than some records that get them. `restrict-stored-files` said
  the server can serve or run the upload, but its practice rule fires on a client-chosen extension without a type
  control also when the assessment answers `not_served`; the title named the file's place for the same reason. The
  query and evaluation strategies said "request text", but the SQL and NoSQL practice rule reads any external origin,
  `statement_text` and the other answers also fire for stored and file values, and every Review record gets its kind
  default whatever its origin. The coverage rule in 4.1 now covers every record that can get a strategy. Every
  "request" in titles and patterns was checked: it stays only in `enforce-the-field-policy` (a validation record is a
  request field), `limit-records-to-the-caller` (an ordinary caller's request) and the title of
  `restrict-destination` (outbound requests, not their origin). `TestStrategyCatalogWellFormed` allows "request" only
  there, and `TestStrategySentenceFitsEveryOrigin` checks that stored-only and file-only records and a not-served
  upload get a sentence that names neither the request nor serving. IDs and selectors are unchanged.
- 2026-12-15 · Known limit for 02. `request_control=expression_text` also covers a field path chosen by the request,
  which `map-names-to-a-list` repairs as well as `remove-dynamic-code`. Today's answers cannot tell a field path from an
  evaluated expression, so the record gets `remove-dynamic-code`, and card 02 for it must name the fixed-list repair as
  the option for a field path.
- 2026-12-15 · **AC-10 and AC-11 recorded.** Coverage over the four saved reports: every confirmed and poor-practice finding has
  a primary.

  | Primary | Lab, 85 | DVWA, 206 | ThreatByte, 10 | vulnerable-node, 12 |
  | --- | ---: | ---: | ---: | ---: |
  | `build-structure-in-code` | 39 | 0 | 0 | 1 |
  | `remove-dynamic-code` | 12 | 2 | 0 | 1 |
  | `map-names-to-a-list` | 11 | 0 | 0 | 0 |
  | `escape-or-compare-patterns` | 6 | 0 | 0 | 0 |
  | `copy-named-fields` | 5 | 0 | 0 | 0 |
  | `encode-for-the-output` | 4 | 89 | 3 | 1 |
  | `bind-values` | 3 | 68 | 2 | 0 |
  | `restrict-destination` | 3 | 3 | 1 | 3 |
  | `contain-file-paths` | 1 | 11 | 1 | 1 |
  | `constrain-the-process-call` | 1 | 13 | 0 | 2 |
  | `store-passwords-with-a-slow-hash` | 0 | 12 | 0 | 0 |
  | `restrict-stored-files` | 0 | 4 | 2 | 0 |
  | `keep-secrets-out-of-output` | 0 | 2 | 0 | 2 |
  | `secure-the-setting` | 0 | 2 | 0 | 0 |
  | `guard-object-keys` | 0 | 0 | 0 | 1 |
  | `enforce-the-field-policy` | 0 | 0 | 1 | 0 |

  Selection check 1, 122 findings: ThreatByte 9 of 10, vulnerable-node 12 of 12, DVWA 28 of 30, lab 64 of 70. It **failed**,
  because `remove-dynamic-code` was right for 6 of 9 in the lab. The lab sample is 70, not 72: two vulnerable routes are
  Review items. Selection check 2 after the corrected sentences, 54 findings, a fresh evaluator: DVWA 30 of 30,
  `remove-dynamic-code` in the lab 11 of 12 (3 of 3 not seen before). It **passed**. DVWA has no unsampled finding of the
  corrected strategy, so the repeat added lab findings. The sentences of the second fix round came later. They were
  reviewed and not checked blind again.
- 2026-12-20 · The readers check the basis against the table (issue 350, follow-up to slice E). Before, a reader accepted
  `kind` or `fact` with an empty `matched` beside any judged status, a `matched` answer that the primary selector does not
  name, and `practice_rule` without the answer that selected. 4.3 names the one function, 4.4 the added refusals, 4.5 the new
  owner: the selector table and the selection moved from `analysispacks` to `internal/scanmeaning`, with the two tests that
  hold the table to 4.2. No saved byte, request, ID or status changes: the new check accepts all 175 choices of the 22
  tracked reports of this version. D-6 stays. A build with another table refuses the other build's reports where they differ.
  - What the larger check covered: before the change, the table was applied to the 53,746 saved choices of 165 reports of
    the comparison runs of issue 350, and none differed. All of them are scans without a model: 49,544 `kind`, 99 `fact` and
    4,103 `practice_rule`, and no `answer`. They say nothing about an answer row or a non-empty `matched`. The check ran
    once, on a development computer at the commit of the design, with a script and run folders that are not in this repository.
    It cannot be repeated from the repository and is no test.
  - What the `answer` basis rests on: the 23 `answer` choices of the tracked reports, of four kinds (log, SQL, information
    exposure and command), and the rows of the unit tables.
- 2026-12-20 · Review pass 1 of that change. (1) A saved ID that the table names is held to the selection (4.4, D-6): before,
  a known strategy that the record does not select passed both readers. The verdict table has 17 records. (2) No saved report
  held `practice_rule` beside a non-empty `matched`, the record whose rule changed most; hand-built records alone held it.
  `TestExposureRuleBesideAnswer` now writes one with the real scanner and a stub model, and both readers read it (4.5).
  (3) The scanner's refusals name the cause and the remedy, as the Agent's does. (4) The writer asks `scanmeaning` which
  statuses get a strategy and keeps no list. (5) The codes have three names for three meanings:
  `scanmeaning.StrategyCodesFrom` (from the facts), `scanmeaning.ClosedStrategyCodes` (the closed list) and
  `analysis.StrategyCodes` (of a use). No saved byte, request, ID or status changes.
