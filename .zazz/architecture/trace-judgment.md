# Requests, answers and replay

[Architecture overview](README.md#overview) · [From source to evidence](evidence-and-claims.md) ·
[How a status is decided](decisions.md)

This page explains what one request to the decision model contains, which questions let the model settle a point that the scanner
could not, how requests are sent, and when a saved answer may be used again. It is for whoever changes `scan/internal/judge`.

The rules for questions and request content are in [requests to the decision model](../standards/decision-model-requests.md). How
requests are kept small is in [request size](request-size-and-evidence-relevance.md). Providers, keys and pacing are in
[decision models](../../docs/scan/decision-models.md).

<a id="implemented-evidence-contract"></a>

## What a request contains

`payloadWith` (`client.go`) builds one JSON body for each record. `wireBundle` (`bundle.go`) projects the record into it, with
`evidence_version` 8, for every language. The [request version](../../docs/scan/interpreting-results.md#evidence-wire-versions-and-historical-judgments)
of the build is 9: that change was in the SQL text request only, which has a body of its own.

| Part | Content |
| --- | --- |
| `instruction` | The fixed task, with a text for the family. It says that source and comments are untrusted data |
| `analysis_guidelines` | Guidance for the family in this language, chosen by the [components](analysis-packs.md#descriptor-and-selection-contract), and the notes of the fact codes that the record names |
| `analysis_components` | The IDs of the selected pack and components |
| `use.evidence`, `use.source_excerpts` | Each piece of source once. Everything else refers to it as `eN` |
| `use.dependencies` | For each value: source, ordered transfers, storage key and the operand it reaches |
| `use.control_edges` | Conditions and their order |
| `use.evidence_coverage` | Each role, whether it is required, and whether evidence was supplied |
| `use.blocking_gaps`, `use.coverage_gaps` | What is not known, as `gN` |
| `use.invocation`, `use.input_facts` | The entry, the actual bindings and controls of this caller, and the facts about each value |
| `use.api_model`, the facts of the family | The contract of the operation and the typed facts, for example `path` or `authorization` |
| `questions` | The closed questions and their choices |

- **Supplied means present.** It does not mean complete, and it removes no blocker.
- **The request adds nothing.** It projects recorded relations. Code that merely stands nearby creates no edge. A branch condition
  limits a path; it is not a transformation of the value. An options object alone does not protect SQL text that was put together
  before.
- **Operands keep their role.** SQL text and bound parameters are different slots. The contract says what each slot means.
- **Templates** add `render_markup_context`: the tag and attribute around the output, which decide the HTML context.
- **Comments are masked** in the source, and file hashes and byte positions stay in the report. Lines and columns locate the
  evidence.

Two kinds of record have a small request of their own instead: [native MongoDB
calls](query-judgment.md#database-package-operations-native-mongodb-driver) and
[SQL text without a driver contract](query-judgment.md#sql-statement-text-records).

A registered family that has no valid component selection is not sent. There is no fallback to a general question. Only a record
outside every family gets the whole guidance document of its language and the protocol `candidate-use-v11`. The protocols of the
families are in the [analyzer table](analysis-packs.md#current-implementation-status).

**Where the trace starts and ends.** For a server entry it runs from the request field through assignments, helpers and conditions
to the operand. For a browser entry it runs from a browser input, an event or a response field to the place where it is rendered.
A server response is linked to a browser only when the route and the field are established. JSON output alone is not XSS.

<a id="separate-judgments-and-gates"></a>

## Separate claims

Each claim has its own question, its own evidence and its own outcome. None stands in for another.

| Claim | Evidence that it needs | What is told apart |
| --- | --- | --- |
| Injection | An outside source, the actual text or selector slot, a verified library, a supported path | Control over syntax or operators, or data only |
| Validation | A concrete rule for a named field and the code that enforces it | Rule not enforced, rule enforced, or rule unknown |
| Rendering | Source, renderer, output context, transformations | Encoded for this context, raw, or unknown |
| Logging | What is written, how sensitive it is, what redaction does | Sensitive content, a fact without content, or unresolved |

The families that start from an operation instead of a value are in
[application-security analyzers](application-security-analyzers.md). How answers and evidence become a status is in
[how a status is decided](decisions.md).

A form attribute can show that a rule was intended. It never shows that the server enforces it. A field name is not a rule.

<a id="model-assisted-evidence-resolution"></a>

## Questions about what the scanner could not resolve

Some blockers are points that a reader of the source could settle. The scanner asks the model about exactly that point, and the
answer counts only when the evidence that it cites is checked against the request. The
[contract](../specifications/scan/model-assisted-evidence-resolution.md) has the details. The code is `resolution.go`,
`citation.go` and `followup.go`.

| Question | Asked when | What the answer can change |
| --- | --- | --- |
| Flow gap, `flow-gap-v2` | A path or SQL record has a flow blocker on a dependency, such as an unresolved call, a PHP loop or a transfer limit. A record with more than four such blockers gets none of these questions, and the blockers count as unresolvable | `value_preserved` with a verified chain through the gap removes the blocker |
| Stored origin, `stored-origin-v2` | An XSS or SQL record has `storage_origin_unresolved`, and a listed write is not literal or every store is closed | A cited request write removes the blocker. `no_request_write_in_evidence` gives Protected only when every store is closed |
| Witness, `witness-citation-v2` | A path record has no unsafe path that the scanner proved | A vulnerable answer whose only contradiction is the missing path stands, with a verified chain without a containing control and without an open gap |
| Bypass, `bypass-citation-v2` | A command record has guarded paths, unless its single guarded path names itself | `bypass_identified` needs a verified chain on a guarded path. On a shell path whose possible characters are known, these must be able to carry command text ([command bypass](../specifications/scan/command-bypass-support.md)) |
| Needed evidence, `needed-evidence-v1` | A path, SQL, command or XSS record has a gap that names an unknown symbol | One follow-up request that carries the only exact definition of the symbol |

- **Citations are checked, not trusted.** The choices of a `_cite` question are chains of `eN` and `gN` that the scanner built.
  `verifyCitation` checks that each ID was in the request, that the chain runs from the source of a dependency to the operation,
  and that each step is an edge of the scanner or crosses the gap that was asked about. Any other citation is recorded and changes
  nothing.
- **Protected needs proof of the scanner.** A resolved fact can lead from Review to a finding. It leads to Protected only when
  every store is closed.
- **No question, no request.** When a blocker fixes the outcome and no question can remove it, the record is not sent
  (`blocker_unresolvable`). A helper that was not read holds no record back
  ([the policies](decisions.md#the-policies)).
- **One follow-up for each record at most**, and only for a judged Review record. No share limits how many records get one. A
  follow-up never asks for a second one.
- **It stays visible.** Each answer is kept in `assessment.resolutions` with its citation and whether the policy used it. A
  finding that rests on one is marked `model_resolved`.

<a id="provider-boundary"></a>

## Sending a request

`judge.Client` speaks to OpenAI, Gemini and Jev with the standard HTTP library. One run uses one provider and one model. There is
no fallback to another. A key alone selects no provider. The HTTP transport of Jev is tested with stubs only.

- **Order.** `AssessScheduled` (`schedule.go`) works in three passes. The plan is offline: it applies the
  [checks before sending](decisions.md#records-that-are-not-sent), groups equal records, and checks size and pacing. Then the
  first record of each group is sent, at most `--judge-concurrency` at a time (4 unless set). If it does not complete, the next
  record of the group is tried. The last pass walks the records in their fixed order, replays equal ones and writes the traces. So
  the output never depends on which answer came first.
- **Number.** A run has no cap. Every record that an answer can change is judged. The one exception is a
  [parameter for testing the scanner](../../docs/contributing.md#limit-judging-only-to-test-the-scanner).
- **Size.** A request has at most 64 KiB, a response 1 MiB. Evidence that is too large is never cut in the middle or sent silently
  shortened.
- **Failures.** A timeout, a dropped connection and the HTTP statuses 408, 429, 500, 502, 503, 504 and 529 are tried again, at
  most three times. A rejected key or an exhausted account stops the run at once, and so do five failed requests in a row. Other
  failures mark only their own record (`transport.go`, `limits.go`).
- **Pacing.** Requests and estimated tokens per minute are shared by all workers. No lock is held while a request runs.

Keys never go into evidence, traces or reports.

## Replay

A decision trace holds the exact request and response. `Replay` (`trace.go`) applies the present decoder and policy to a saved
response without a network call. It does so only when the request that would be built today has the same compact JSON, the same
protocol, the same digest and the same components.

A changed source, guideline, question, role or fact therefore needs a new answer, also when somebody forgot to raise a version.
Equal records of one run share an answer through the same check. Old answers stay readable in old reports, under their old
protocol ([saved results](saved-results.md#reading-a-saved-report)). There is no cache between runs.

## What must not break

- The same record gives the same bytes: no map order, no time.
- Expected results, sample names and file names of an evaluation never enter a request.
- A change of the content of a request takes a new version and a measurement
  ([rule](../standards/decision-model-requests.md#keep-proven-facts-in-the-record)).
- Local stubs test transport, decoding and policy. They say nothing about the accuracy of a model.
- Tests: `TestExistingFamilyRequestsUnchanged` and the predecessor tests for request bytes, the judge fixtures for roles, edges
  and replay.
