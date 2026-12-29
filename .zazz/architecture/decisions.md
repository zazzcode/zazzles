# How a status is decided

[Architecture overview](README.md#overview) · [Evidence and claims](evidence-and-claims.md) · [Trace judgment](trace-judgment.md)
· [Saved results](saved-results.md)

This page explains how Code Scan turns evidence and the answers of the decision model into Confirmed vulnerability, Confirmed data exposure,
Poor practice, Review, Protected or Not applicable, and which code does each step. It is for whoever changes a policy, a question, a status or a
strategy.

It does not repeat what other pages own:

- The rules: [scan design](../standards/scan-design.md), and
  [what Protected needs](../standards/analyzers.md#what-protected-needs), the order that the operation-centered families follow.
  The policies for native MongoDB calls and for SQL text differ; see below.
- The meaning for a user: [interpreting results](../../docs/scan/interpreting-results.md#how-a-result-is-decided).
- The questions and outcomes of each weakness: the [analysis guides](../../docs/scan/analysis/README.md).

## The steps and their code

| Step | What happens | Code |
| --- | --- | --- |
| 1. Record | A language package records an operation, its values, its controls and its gaps | `langjs`, `langpy`, `langphp`; types in `scan/internal/analysis` |
| 2. Send gate | A record whose status no answer can change is not sent | `sendGate` in `judge/schedule.go` |
| 3. Request | The record's protocol is chosen, then its questions and its evidence | `protocolVersion` in `judge/validation.go`, `questionsFor` in `judge/injection.go`, `payloadWith` in `judge/client.go` |
| 4. Answers | The answers are decoded. Only the listed choices are accepted, and every question of the family needs an answer. Resolution questions are optional | `decodeQuestions` in `judge/client.go`, `judge/gemini.go` |
| 5. Policy | The answers and the evidence give `assessment.finding_status`, `protection`, `blocking_gaps` and `reason` | `applyPolicy` in `judge/policy.go` |
| 6. Finding | The assessment and the scanner's own rules give the status that people see, `findings[].status` | `describe` in `report/findings.go` |
| 7. Strategy | The repair pattern is chosen from the final status and the answers | `StrategyFor` in `report/strategy.go` |
| 8. Saved check | A saved Protected result is checked again when it is read | [The two readers](saved-results.md#the-two-readers) |
| 9. Repair order | Each setting group, card and entry with problems gets one rank over the whole report and its `impact_entries`, the same on the page, in text and in the Agent | `RankRepairHomes` and `ImpactEntries` in `internal/scanmeaning/impact.go` |

Paths are below `scan/internal/` unless named. The policy is pure Go code. The model never names a status: it answers closed questions, and
steps 5 and 6 decide.

## The statuses

A record has two statuses. `uses[].assessment.finding_status` is what the policy concluded from the answers. `findings[].status`
is what is shown. They can differ, because a scanner rule can give a status without the model.

| Shown as | `findings[].status` | `record_type` | Given when |
| --- | --- | --- | --- |
| Confirmed vulnerability | `confirmed_vulnerability` | `finding` | The policy concluded it, no blocking gap is left and, for most kinds, the report knows the protocol |
| Confirmed data exposure | `confirmed_data_exposure` | `finding` | The claim is a disclosure, and the record would otherwise be a Confirmed vulnerability, or a Poor practice that a scanner rule proves by itself (`classifyExposure`) |
| Poor practice | `poor_practice` | `finding` | A scanner rule or a policy established a weak construction |
| Review | `needs_review` | `analysis` | No assessment was completed and no scanner rule applies. Records that were not sent are here, except a verified insert of a stored document |
| Review | `needs_evidence` | `analysis` | The record was judged and neither a problem nor a protection is established, or a protection was withheld |
| Review | `supported_potential` | `analysis` | A record outside every family, such as `account_creation_candidate`, was answered `insufficient` |
| Protected | `protected_for_claim` | `protection` | The policy concluded it, or a scanner rule established it for a record that was not judged |
| Not applicable | `not_applicable` | `analysis` | The claim does not apply to this operation |

A status has two words, both from `internal/scanmeaning`. `Words()` names one result, as in the table above: on the head of a
problem, on chips, in text, in SARIF and in the Agent's report. `Column()` names the column that counts it: Vulnerable and
Exposed, and the same word as the result for the other four.

`assessment.status` is something else: `not_run`, `completed` or `failed`. A failed or missing assessment is never a safe result.

## Records that are not sent

A scan has no cap on the number of requests: every record whose status an answer can change is judged. The one
exception is a [parameter for testing the scanner](../../docs/contributing.md#limit-judging-only-to-test-the-scanner).
Records left out by it stay unjudged, and the report and SARIF say that it was a test run. Equal records are judged
once: `EquivalenceSignature` (`judge/equivalence.go`) finds them, the saved answer is replayed on each of the others, and
`deduplicated_from` names the origin. The policy still runs for each record.

These records are settled without a request, and each saves its reason:

| Check | Record | Result |
| --- | --- | --- |
| `familyExclusion` | The run excludes its family | Not run |
| `analysis.StoredDocumentOnly` | A verified MarsDB insert, which has no selector | Not applicable |
| `validationGate` | A field-validation record without a field policy or another required role, unless `--checks` names it or `--only-family` names `input-validation` | Not run, `validation_evidence_missing` |
| `configuredDestinationOnly` | A logged configuration value whose only known role is an outbound destination | Not run, `configured_destination_credential_role_unresolved` |
| `resolutionGate` | A scanner blocker fixes the outcome, and no [resolution question](trace-judgment.md#model-assisted-evidence-resolution) can remove it. A helper that was not read (`input_helper_unresolved`), or an output whose code the request shows (`render_protection_unresolved`), does not hold a record back; see below | Review, `blocker_unresolvable` |
| `AssessableUse` | An outbound observation, or JSON data with no rendering | Not run |
| `overLimit` | The evidence that must be sent is over the request limit | Not run, `evidence_too_large` |

A request that fails for good, or a judge that stops, also leaves the record unassessed. A failure never turns into a verdict.

## The policies

`applyPolicy` first looks at the contract (native MongoDB calls, SQL text with no driver contract), then at the kind. Every policy
starts in Review. It stays there unless a rule for another status holds, and the last branch is always Review.

Five gaps say that something around the dangerous call was not read: `framework_unknown`, `unresolved_wrapper`, `function_origin_unread`,
`operation_from_name`, an operation of a package that is known by its name only, and `import_uncertain`, a called function that another
import of its name can replace, or a Python name that a file also binds in a way that is not read. The last one bars Protected only: a disclosure in a log that a scanner rule proves stands. `judgeUnreadAround` takes them out of the
blockers, so the record is sent and an unsafe answer can be a Confirmed vulnerability. `applyPolicy` then turns Protected into Review.

`operation_from_name` and `framework_unknown` can also mean that the dangerous call itself is known by a name or a form only.
A record of the contracts `package-http-client-v1`, `named-redirect-v1`, `unknown-framework-html-v1` and `named-page-call-v1` (`analysispacks.NamedOperation`)
gets one more question in its request: is this code the operation of its contract (`named_operation.go`, question `resolve_named_operation`,
`named-operation-v1`)? `applyNamedOperation` runs after the policy of the family. The answer that it is the operation keeps the family's
status. `not_this_operation` with a probability of at least 0.95 (`documentProtectedFloor`) gives Not applicable, "the named call is not this
operation". Every other answer, a weaker one or a response without this answer turns Confirmed vulnerability, Poor practice and Protected into Review. A poor practice that a scanner rule
gave follows the same outcome in `describe` when the record was judged: the rule took the code for the operation, so it stands only when the answer says it is
(`analysispacks.NamedOperationOutcome`, which `applyNamedOperation` reads too). A record that was not judged, or whose assessment failed, has no outcome
and keeps the rule's poor practice, as every record without a model does. Other records keep their requests.

`input_helper_unresolved` says that a call gets the request value and that the scanner did not follow what the call does with it. When it would fix the
outcome, it is a limit in the same way (`unread_helper.go`): the record is sent, an unsafe answer can be a Confirmed vulnerability, and Protected becomes Review.
Another blocker still holds the record back. `attachUnreadHelpers` adds the calls to the request before the plan, as `unread_helpers`, with the source of a helper when
the reader recorded which code the call runs (`analysis.UnreadCall`). A call that only receives the result of the operation is kept in the context as `unread_helper_around` and is not asked about. The question `resolve_unread_calls` (`unread-calls-v2`) asks what the calls let through, and `applyUnreadCalls`
keeps a Confirmed vulnerability for `value_unchanged`, and for `still_unsafe` when the code of every named call is shown; everything else gives Review with the gap `unread_call_unresolved`. The rule reads the kind of the gap only, so it is the same for every language.

`render_protection_unresolved` says that the scanner did not establish what an XSS output does with the request value. When the request shows the code that writes the value,
it is a limit in the same way (`render_output.go`). For an operation that only names a template (`analysis.TemplateRender`) that code is the source of the template, which the reader
finds with `parse.PageTemplates`. The question `resolve_render_output` (`render-output-v1`) asks what happens to the value. For `written_raw` and `escaped_not_enough`, `judgedOutput` hands the
policy of the family that output instead of the unknown one, unless a shown part of the template, its settings or its helpers was left out of the request for its size. A record whose source or content type is not known, or whose setup a limit cut (`page_setup_cut`), is not asked. The policy then needs a known place and an answer that
one path is unprotected; `unknown` about encoding or a sanitizer does not contradict it, except both beside `escaped_not_enough`. Everything else gives Review with the gap `render_output_unresolved`. Nothing is
Protected ([specification](../specifications/scan/unread-page-output.md)).

A call that no reader knows as a render, but that names exactly one page file of the project and hands request values to it, is recorded too: contract `named-page-call-v1`, with the
source of the page. A decorator or an attribute of the handler, or an earlier call on the same object, can hold the name. The shared rule is in `parse/page_calls.go`; the readers for JavaScript and TypeScript, Python and PHP
(`page_calls.go` of `langjs`, `langpy`, `langphp`) only give it the texts and the values. Such a record has the gap `operation_from_name` and gets both questions in one request: `resolve_named_operation` (does this code render that page?) and
`resolve_render_output`. Its content type is `unknown`, because only the first answer establishes that the response is a page; no other contract may have that and be asked. It is Confirmed only when the code renders the page and an
unsafe output is established, and never Protected ([specification](../specifications/scan/page-calls.md)). When the result of the call reaches an output that has its own record, `settlePageCalls` (`parse/page_objects.go`, from
`parse.AssembleXSSClaims`) keeps the record of the output and gives it the page. `pageOutput` recognizes it: it is asked both questions with its own contract. `not_this_operation` leaves its result as it is, or gives Review when the code sets no content type; an unsure answer gives Review.

A record whose value is not certain to reach the page (`page_value_unresolved`, decided in `parse/page_maps.go` by counting the mentions of the map) or whose page has more settings than a request shows (`page_setup_cut`) is not asked: `analysis.NothingToAsk` keeps it in Review, because no answer about the output
would say that the value arrives, or that nothing else decides it. The certain values of a call, each value that an earlier line gave, and the held ones have records of their own (`parse.PageRecords`).

A value that an earlier line gave the object of the page, `view.set('q', q); view.show('list')`, has one record for one name of one line (`parse/page_values.go`). A line from which the program cannot get to the page call in one run of the function is held (`parse/page_reach.go`; every doubt is a way), except in a function inside another one that uses an object from outside, which can run again (`runsAgain` in `parse/page_values.go`). Its request has all code from that line to the page call and gets the
question `resolve_page_value` (`page-value-v2`, `judge/page_value.go`): does the page still have this value? The question about the output is about this value too, and not about the least protected one of the page. `judgedOutput` takes an unsafe output only together with
`arrives`. `replaced`, `not_this_page`, `cannot_tell` and no answer give Review with the gap `render_output_unresolved` and the reason. Nothing is closed or Protected by this question ([specification](../specifications/scan/page-values-set-earlier.md)).

A redirect record whose destination can be the request's own path or URL, or has an unknown origin, gets the question whether the sender can choose the
start of the destination (`destination_start.go`, question `resolve_destination_start`, `destination-start-v4`). `applyDestinationStart` runs after the policy of the
family and reads it only for a Confirmed vulnerability: `sender_chooses_start` keeps it, everything else gives Review with the gap `redirect_start_unresolved`.
Before the answer it reads two facts that the reader recorded in the context and that the request leaves out: `redirect_literal_start`, the fixed text at the start of the destination, and
`redirect_own_address`, the full address of the request. When `analysispacks.LiteralStart` computes that no value after the text can change the host, or the destination is the own address, Confirmed becomes Review.

`function_origin_unread` marks the records below a function that the project does not call (entry kind `function`). The request of
such a record gets one more question: who can set the values of the function (`function_origin.go`). The request shows the values, the lines that hand the function over, its calls
and the lines that name it elsewhere (`function_mentions.go`, filled by the pipeline for every language), with comments masked and without the lines of test files (`lang.TestFile`). `applyFunctionOrigin` runs after the policy of the family: `outside` keeps the
status. `operator` and `project_code_only` give Not applicable only when the family's harm needs a value from outside (`HarmNeedsOutsideValues` in `analysispacks/families.go`) and the request showed
the values; the family's reason and gaps stay. Otherwise they keep the status as `outside` does. Every other answer turns Confirmed vulnerability and Poor practice into Review.
An answer with a probability below 0.50 counts as `cannot_tell`, and so does a closing answer when `outside` has more than 0.25. After the last record, `reopenFunctionRecords` gives
Review to a closed record when another record of the same function has the same value as `outside` or `cannot_tell`, whatever its entry: a value is known by
its place. Nothing is Protected ([specification](../specifications/scan/functions-called-from-outside.md)).
A record of a route known only by its form (`analysis.FormRoute`: framework `unknown` with `framework_unknown`) gets the same question and the same table about its
handler (`functionEntry`): the request names the handler and shows its whole source (`CandidateUse.CallableFacts`, bound by `BindUses`; the readers of the languages
save the whole function and its name in the callable of such a route), gives the registration as the line that hands it over and says that the route was found by its
form (`function-origin-v4`). It does not show other lines that hand the handler over ([issue 328](https://github.com/zazzcode/zazzles/issues/328)). Its limit is `framework_unknown`. Both readers check such a record once it has the answer
or the closing reason (`analysis.OriginChecked`, `codescan.originChecked`).
A closing answer closes only a record that shows every use of its function (`analysis.OriginUses`, `analysis.UsesShown`; the Agent's `codescan.usesShown`):
where the answer would close a record that does not show every use (`originCloses`), `originResolution` saves it as `cannot_tell`, and both readers refuse such a record that it closed. Where it would not
close the record, it is saved as given and the status stays. A route known only by its form carries no uses yet, so it is never closed.

| Records | Policy | Statuses it can give besides Review |
| --- | --- | --- |
| SQL and NoSQL with a driver contract | `applyPolicy` | Confirmed vulnerability, Protected, Not applicable |
| Native MongoDB calls | `applyDocumentPolicy`, `document_operation.go` | Confirmed vulnerability, Protected, Not applicable |
| SQL text with no driver contract | `applySQLTextPolicy`, `sql_text_operation.go` | Confirmed vulnerability, Protected, Not applicable |
| XSS | `applyXSSPolicy`, `xss.go` | Confirmed vulnerability, Protected |
| Command | `applyCommandPolicy`, `command.go` | Confirmed vulnerability, Protected |
| Path, SSRF | `applyPathPolicy`, `applySSRFPolicy` | Confirmed vulnerability, Poor practice, Protected |
| A call known by its name (`package-http-client-v1`, `named-redirect-v1`, `unknown-framework-html-v1`) | the family's policy, then `applyNamedOperation`, `named_operation.go` | those of the family except Protected, and Not applicable |
| Code, template, redirect | `applyInterpreterPolicy`, `code_redirect.go` | Confirmed vulnerability, Poor practice, Protected |
| Upload, deserialization, pollution | `upload.go`, `deserialization.go`, `pollution.go` | Confirmed vulnerability, Protected |
| Logging | `applyLogPolicy`, `logging.go` | Confirmed vulnerability, Protected, Not applicable |
| Exposure | `applyExposurePolicy`, `exposure.go` | Confirmed vulnerability, Protected; Not applicable for a benign rendered document |
| Authorization | `applyAuthorizationPolicy`, `authorization.go` | Confirmed vulnerability, Protected; Not applicable for a participant's own update |
| Mass assignment, account, configuration | `mass_assignment.go`, `account.go`, `configuration.go` | Confirmed vulnerability, Protected; a password hash only Confirmed vulnerability |
| Field validation | `applyValidationPolicy`, `validation.go` | Poor practice, Protected |

What a policy compares:

- **Roles.** Evidence must exist for the roles of the record, of the selected components and of the policy itself. A missing role
  is a blocking gap.
  The control flow of a JavaScript record comes from the handler of its entry, and under a `function` entry from the body of the function (`functionBody` in
  `langjs/function_claims.go`). That body must hold the operation, or the call of the helper on the way to it, and get the value itself, every statement
  of it must be followed, and every step of the value must be of a kind in the closed list `readSteps` there. In a callback, in a function inside another one, for a field that the constructor sets, and after a write of the value under a condition or by a key (`m[k] = clean(m[k])`) the
  record keeps its missing control flow. A template record and a query with a driver contract (`langjs/checks.go`) do not get
  it under a `function` entry, so they stay in Review.
- **Answers against facts.** An answer that contradicts a recorded fact gives Review with a gap whose kind ends in
  `answers_inconsistent` or that names the conflict, such as `bound_parameters_only`.
- **One unsafe path is enough for Confirmed vulnerability; Protected needs all paths.** Command, path, SSRF, code and redirect judge each path
  apart. A gap on a sibling path does not void a raw path, and a gap that touches no path blocks every status.
- **Limits of the scanner.** `completeness.judged_limits` lists code that the scanner did not follow and that the model was shown.
  Such a limit does not prevent Confirmed vulnerability and always prevents Protected.
- **Model-resolved facts.** A checked citation can remove a blocker and lead to Confirmed vulnerability. It leads to Protected only when the
  scanner itself knows that every store is closed ([rules](trace-judgment.md#model-assisted-evidence-resolution)).
- **Path groups.** An XSS record that is too large is judged in several requests. `combinePathGroups` (`xss.go`) gives Confirmed vulnerability
  when one group is a Confirmed vulnerability, Protected when every group was judged and is Protected, otherwise Review.

## From the assessment to the finding

`describe` starts from the evidence alone and then applies the assessment. Two kinds of status need no model:

- **Poor practice by a scanner rule:** a value with an external origin built into SQL text or a NoSQL `$where` expression; a
  request credential written to a log; raw or ineffectively sanitized rendering; an upload that keeps the client's extension with
  no type check on the server. An SQL value inside `Op.like` and a built query without an external origin stay in Review.
- **Protected by a scanner rule:** rendering with a modeled encoder or sanitizer; a log line that holds only facts such as a
  length.

How the two sources combine:

- An assessment that concludes Review, Protected or Not applicable does not remove a poor practice. It answers another claim.
  The exception is a judged record of a call known by its name: unless the model answered that the code is the operation, the poor practice
  becomes Review, or Not applicable after an accepted `not_this_operation`. A record that was not judged, or whose assessment failed, keeps the
  poor practice ([without a model](../../docs/scan/interpreting-results.md#how-a-result-is-decided) a rule's poor practice stands).
- An assessment that concludes Confirmed vulnerability replaces the poor practice. The record stays one finding.
- A protection whose assessment failed, or that still has a blocker or a missing role, is shown as Review (`protectionBlocked`).
- The last step before the advice and the strategy is `classifyExposure` (`report/data_exposure.go`), the only writer of
  `confirmed_data_exposure`. It reads the claim from the kind and the facts of the record: a log record, an information exposure,
  or an authorization record with `response_fields`. For these a Confirmed vulnerability becomes a Confirmed data exposure. A Poor
  practice does so only for a request credential in a log, when the claim has the evidence that the log policy requires (a verified
  logger and a request, literal personal-data or storage source; `analysis.LogEvidenceMissing` in `analysis/log_evidence.go` owns
  both for the policy and for this rule), nothing around the function is unread and no completed assessment speaks against the disclosure: by its status, or by a saved answer that the line is protected or not
  applicable, the data is not sensitive, no content is written or the content is redacted. A blocking gap of the assessment bars
  it too, unless it repeats a gap of the record itself, as the log policy does with some scanner gaps. The same record so gets the
  same result without a model and with a model that confirms it. No other status moves, and the assessment, the title and the
  type of the record stay.
- For most kinds `describe` and its helpers show Confirmed vulnerability only for a protocol that they know. SQL, NoSQL and logging have no such
  check. A new protocol that the report does not know leaves its records in Review without an error.

`explainOutcomes` (`report/p5_explain.go`) then adds the reasons of a Review record (`blocking_evidence`), the links between
independent claims on one operation (`linked_use_ids`) and the mark `model_resolved`. The title, the text and the recommendation
are built from the final status. A recommendation is advice, not a tested patch.

## Probability and confidence

The provider reports two kinds of numbers with an answer. The probability belongs to one choice. The confidence is a separate
figure for how sure the model was. `answer_details.go` and `gemini.go` check that they are in range, save them as received and
never compare them between providers.

- **Confidence decides nothing.** No code reads it to set, hide, skip, close or order a record.
- **A probability decides in two places.** The answer about the origin of a function's values counts from 0.50 (`originFloor`); below it, it is `cannot_tell`. A closing answer also
  needs `outside` at or below 0.25 (`originOutsideCeiling`). And for native MongoDB calls and SQL text with no driver contract, Protected needs a
  probability of at least 0.95 for `data_only` (`documentProtectedFloor`). A missing probability counts as below. It only
  separates Protected from Review; a finding never depends on it.
- **The readers do not check the floor of Protected.** A saved Protected record of these two kinds is checked for its contract, its protocol,
  its answers and its roles, not for the probability. A record that the origin of its values closed is checked for both limits of that answer
  ([saved results](saved-results.md#the-two-readers)).

Both numbers are shown beside the answer in HTML and in the Agent packet. Why no other floor exists is in
[confidence informs](../standards/scan-design.md#recall-first-confidence-informs).

## Native MongoDB calls and stored documents

The request asks `operation` (what the call is) and `request_control` (what the request can change in it). `applyDocumentPolicy`
reads this table from the top and stops at the first row that fits.

| Evidence and answers | Status |
| --- | --- |
| A blocker in the completeness record | Review, whatever the model answered |
| `not_database_operation` | Not applicable |
| `stores_document` and `data_only`, and no limit of the scanner | Not applicable |
| `stores_document` and `data_only`, with a limit of the scanner | Review |
| `stores_document` and `operator`, `expression_text`, `pattern` or `name` | Review: the two answers do not fit together |
| `cannot_tell` for either question | Review |
| `operator`, `expression_text`, `pattern`, `name` or `written_fields` for a query; `written_fields` for a stored document | Confirmed vulnerability |
| `data_only` with a limit of the scanner, or with a probability below 0.95 | Review |
| `data_only` | Protected |

**An unsure answer on a stored document stays in Review.** A call that only stores a document has no query that a request could
change, so Not applicable looks obvious. But the request can still choose the names of the stored fields, and a model that cannot
tell, or code that the scanner did not follow, leaves that open. Not applicable would hide it.

SQL text with no driver contract (`applySQLTextPolicy`) differs in four points. A blocker does not prevent Confirmed vulnerability, because the
request shows the code. Only stored values at the call give Review. A finding answer gives Review when every request value is a
separate argument (`bound_parameters_only`) or when the tag function of a tagged template is not in the source
(`template_tag_unresolved`).

## Answer meanings

A reader sees an answer such as `request_control = operator` together with a sentence that says what the model claimed by it.

- `analysispacks/answer_meanings.go` builds the catalog from the same functions that build the requests, one entry for each
  question version, question and answer. `meaningSources` lists the versions. Written texts in `answer_meaning_texts.go` replace a
  choice description where it says too little.
- The texts are for display. They are never sent to the model and never saved in a report. HTML reads the catalog; the Agent has
  its own copy, `agent/internal/codescan/answer_meanings.json`, which a test compares with the catalog.
- `general_form` is true when the scanner can add text of one record to the question, such as a declared requirement.
- A version, question or answer that the catalog does not know gets no sentence. There is no fallback to a similar entry.
- `injection_protection` of the MongoDB and SQL text protocols is written by the policy, not by the model. Both views leave it out
  (`scannerWrittenAnswers`).

A meaning says what was claimed. It is not proof and closes nothing. The contract is
[answer meanings](../specifications/scan/remediation-strategies/05-answer-meanings.md).

### One owner for each meaning

Code Scan defines what a saved value means once, in Go, on saved values, in `internal/scanmeaning`. The Agent calls it and never
restates it. The package imports neither tool.

| Meaning | Function |
| --- | --- |
| The answer of a record's check: protects, does not protect, not judged, and where it comes from | `ProtectionAnswer` |
| The words of that answer, and whether the status must be shown with them | `AnswerWords` |
| The outcome of a status, its words, its column name, its count key and the outcome of a saved key | `OutcomeOf`, `Words`, `Column`, `Key`, `OutcomeByKey` |
| Whether an outcome or a final status asks for a repair, and whether an outcome still asks for work | `Repair`, `RepairStatus`, `Active` |
| The urgency of an outcome, whether it is the highest, the order of two, the worst of several, and which other outcome is named beside the worst | `Priority`, `Highest`, `CompareOutcomes`, `Worst`, `Also` |
| The eight final statuses, the record type of each, and whether the answers of the assessment set one | `FinalStatus`, `ValidRecord`, `StatusFromAssessment` |
| Whether the answer of a record's validation question set its status, so its validation is decided | `ValidationSetsStatus` |
| The seven words of a raw assessment or path group | `AssessmentStatus` |
| Which assessment a final status needs, and when a Protected word may stand | `FinalSupport`, `ProtectedClaimHolds` |
| The statuses a practice rule may set | `PracticeRuleStatus` |
| The path group whose answers the scanner kept | `AnsweredPathGroup` |
| The primary type of a record and the key of its problem | `PrimaryType`, `ProblemKey`, `Located` |
| How far a setting reaches, what it holds for in its problem key, its group and the name of one without a range | `SettingHomeOf`, `SettingTarget`, `SettingGroupKey`, `SettingRecordName` |
| The order of repair work: the tier of a home item, the entries its repair affects, the one order and the rank of each item | `TierOf`, `ImpactEntries`, `Affects`, `CheckImpact`, `CompareRepairHomes`, `RankRepairHomes` |
| Which repair strategy a kind, its answers and its codes select, on what basis and with which matched answers | `SelectStrategy`, with the selector table (`StrategySelectors`, `KindDefaultStrategy`, `StrategyNamed`, `StrategyCodesFrom`, `ClosedStrategyCodes`) |

- `ProtectionAnswer` reads the assessment status first, then the saved word. It never refuses a word: one that it does not know
  reads as not judged.
- `TestProtectionWordsHaveMeaning` in `scan/internal/judge` collects every word that the code writes to the saved field
  `Assessment.Protection`, the choices of a copied model answer included. It fails on a new word without a meaning.
- The answer is about the operation, for the record's claim. It changes no status.
- `FinalSupport` and `ProtectedClaimHolds` hold the rules that pair a final status with its assessment. The facts they read are
  proved by each reader on its own records (`scanmeaning.Basis`: the practice basis, a ruled-out basis, the proof of a protection,
  the blocking gaps), so the two readers stay independent proofs of one rule. The scanner picks its message by the `Support`
  answer. Both accept `Supported` alone and refuse every other answer, one that their build does not name included
  (`TestFinalSupportRefusal` in each reader). The three facts of a protection are named fields (`scanmeaning.ProtectionFacts`).
- `TestMeaningOwners` (`internal/scanmeaning`) parses the Agent's reader and fails on a final status, a check answer, or
  `sufficient` or `insufficient` as a string literal. It passes struct tags and three places that its `allowed` list names with
  a reason: the key list of `findings_by_status` in `wire_shape.go`, the count keys of a shared place in `wire_native.go` and the
  proof check `supportedProtection`. `protected`, `vulnerable` and the other count keys are not gated, because each is also a
  lawful word of something else.
- The same test type-checks the Agent's reader and the scanner and requires that each function of this table is used by the trees
  its entry says. A name in a comment, or a method of the same name on another type, is no use. Every exported function of the
  package has a row here, or stands in the test's `notMeanings` list with the reason: the lists of the closed sets (`Outcomes`,
  `FinalStatuses`, `AssessmentStatuses`). A type error fails the test, so "not used" never means "not resolved": errors are
  passed over only in a scanner package that imports a package from outside the module.
- The same test holds the number of `Priority` to one use outside the package: an argument of `cmp.Compare`, a sort key. A
  comparison, a `switch` on it and a variable that holds it fail alike, so which outcomes share a place is asked of `Highest`,
  `Worst`, `Also` or `CompareOutcomes`. A function that needs the number otherwise stands in the test's `priorityPlaces` list
  with the reason. The list is empty: a route's records sort by the priority of the outcome whose place they take (`itemOutcome`
  in `scan/internal/report`), as a `cmp.Compare` key.
- A change to this page alone runs `TestMeaningOwners` (the documentation lane, `tools/testselect/doclane.go`). So does a
  prose-only change anywhere below `agent/` or `scan/`, because the test reads both trees whole.

## Repair strategies

A finding names the pattern that repairs it, in `findings[].strategy`.

- **Choice.** `SelectStrategy` (`analysispacks/strategies.go`) is a pure function. It reads the kind, the final status, the
  answers of a completed assessment and three closed codes: `interpolated_query_text`, `response_fields` and `data_exposure`. It
  reads no language, package, file, contract, source text or confidence. The status says whether there is a strategy
  (`scanmeaning.FinalStatus`: every status that still asks for work; the writer has no list of its own). Which
  one, with which basis and matched answers, is `scanmeaning.SelectStrategy` on the kind, the answers and the codes.
- **One table.** The selector table and that selection live in `internal/scanmeaning/strategy.go`. The writer and both
  saved-report readers call it; there is no copy. Titles and patterns stay in `analysispacks`.
- **Order.** Selectors are tried by kind and order. The first match is the primary; up to two other strategies that match are
  listed in `also`. Without a match the kind's default applies.
- **Basis.** `answer`, `fact` (a code), `kind` (the default) or `practice_rule` (a scanner rule set the Poor practice or the
  Confirmed data exposure). The basis is `practice_rule` exactly when the status asks for a repair and the assessment did not
  set it (`scanmeaning.StatusFromAssessment`). Both readers check that in both directions.
- **Readers select again.** `analysis.ValidateStrategy` and the Agent's `validSavedStrategy` select from their own record and
  refuse a saved choice whose `matched` answers, or whose basis other than `practice_rule`, are not the selected ones. They
  also refuse a primary for a kind without a strategy and `no_strategy_for_kind` for a kind that has one. A primary or an `also`
  that the table names (`scanmeaning.StrategyNamed`) must be the one the selection gives; an ID that the table does not name is
  checked for form only. `internal/scanmeaning/testdata/strategy-verdicts.json` holds 17 records with the verdict of both.
- **Established.** True for Confirmed vulnerability, Confirmed data exposure and Poor practice (`scanmeaning.RepairStatus`). For a Review record the strategy
  is the pattern to check. Protected, Not applicable and observations get no strategy, and `reason` says why.
- **It changes nothing.** The strategy is chosen last. It sets no status, ID, order or request. The recommendation text is built
  separately; for a MongoDB or SQL text record that is a Confirmed vulnerability it follows `request_control` (`report/answer_guidance.go`).
- **IDs are permanent.** A published ID is never removed or given another meaning. Readers accept a well-formed ID that they do
  not know.

The catalog and the selector table are in the
[strategy index](../specifications/scan/remediation-strategies/01-strategy-index.md). A test in `internal/scanmeaning` compares the code with a copy of that
table. The Agent has a copy of the catalog's IDs, titles and patterns, `strategies.json`. Its packet also names a card file for each strategy,
`references/strategies/<id>.md`. The cards themselves are not among the installed files in `agent/assets/remediate/`.

<a id="what-does-not-exist"></a>

## What does not exist

- **An independent Findings Review.** It is planned: a second reviewer reads the evidence without the judge's conclusion, answers
  supported, disputed or needs more evidence, and is then compared with the judge. It needs its own schema, size limits, model and
  evaluation. No report may suggest that it ran. Review as a status does not mean that a person or a second model looked at the
  record.
- **Runtime confirmation.** Confirmed vulnerability and Confirmed data exposure are conclusions from source.
- **Counting by claim.** One record can touch several concerns, and shared code repeats under several entries. Counts are records,
  not unique vulnerabilities.
- **Severity, and a severity gate in CI.**

## What must not break

- Every policy ends in Review when nothing else holds, and a new answer value is handled in the policy before it is sent.
- The rule for Protected stands in the policy and in the scanner's rules (`report/*_findings.go`), in the scanner's reader
  (`analysis/saved.go`, `saved_protection.go`) and in the Agent's reader (`agent/internal/codescan/wire_protection.go`). Change them
  together.
- A status is never changed after `describe` by the strategy, the meanings, the grouping or the shared code list.
- Raw answers and the assessment stay as they were received, also when the shown status differs.
- `confirmed_data_exposure` is never an assessment's word, and only a Confirmed vulnerability or a Poor practice becomes one. Which
  claim is a disclosure is decided in `classifyExposure` alone; the readers check the basis, not the claim.
- Tests that hold these rules: the policy tests in `scan/internal/judge`, `TestEveryConfirmedAnswerHasOneStrategy`,
  `TestFinalDataExposure`, `TestAnswerMeaningsComplete`, `TestAnswerMeaningsMatchRequests`, `TestStrategyCatalogFiles`, `TestAnswerMeaningCatalogFile`, and
  `TestModelAnswersAgreeWithHTML` in `agent/cli`.

The steps for changing a policy, a question or a protocol are in
[analyzers](../standards/analyzers.md#change-an-existing-analyzer).
