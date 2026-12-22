# 350 O · Ask who chooses the destination of an outbound request

Shared code in Code Scan results · A and B · 2026-12-21. The project owner is the deliverable owner.
One tracked contract, one future draft from `report-outbound-destination` to `stage`, human merge only.
**Proposal: it is built when the owner asks for it, and merged only when its paid check passes.**
Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A function sends a request to an address that comes from the environment. Many routes reach it.

```js
export const notify = async (challenge, score = -1, webhook = process.env.HOOK_URL) => {
  if (!webhook) return
  await fetch(webhook, { method: 'POST', body: JSON.stringify(report(challenge, score)) })
}
// the only call in the project:  notify(solved, score)
```

Code Scan records this call for every entry that reaches it and leaves each record in Review with
“Outbound request needs destination review”. Nothing ever settles it.

**What was verified for this plan** (2026-12-21, the D2 build, the judged checkpoint run of one
sample and free scans of the 15 applications):

| Question | Result |
| --- | --- |
| What is the model asked for such a record today? | Nothing. The kind `outbound_http_candidate` is an observation: its family has no questions, `AssessableUse` leaves it out, and its saved limit says “Outbound security assessment is not implemented”. The assessment is `not_run` and the strategy is `no_strategy_for_kind`. |
| What did the scanner establish? | The call, the destination operand and its origin: the environment, through the default of a parameter. The facts are saved. No rule and no question uses them for a status. |
| How many such places are there? | 15 places with 90 records in 4 of the 15 applications. The sample of the example has one place with 72 records from 43 entries. |
| What origins do they have? | Environment 2, constant 2, not established 4, request 7. Of the 7, two fill a path on a fixed host, and five are calls whose client the scanner could not verify. |
| Is there a second record at the same call? | Yes, one SSRF record under the function's own entry. It is Review with `work_limit` and was not sent either. |

So every outbound observation is Review for ever, also the ones that a person settles in a minute:
the address is fixed by whoever runs the program, and no caller passes another one.

### What changes

In a judged scan each such place gets one request with one closed question.

```text
The call:                       await fetch(webhook, { method: 'POST', ... })
The function that holds it:     export const notify = async (challenge, score = -1, webhook = process.env.HOOK_URL) => { ... }
Calls of it in the project:     notify(solved, score)            (the only call)
Other lines that name it:       none

Can an input change where this request goes?
destination_input:  host_or_whole_address | path_or_query_only | stored_or_remote_value | no_input | cannot_tell
```

| Answer | The records at the place |
| --- | --- |
| `no_input`, clear, and everything on the way was shown | **Not applicable**: “No input chooses the destination of this request. What the request sends was not judged.” |
| `host_or_whole_address` | Review, with the reason “The model reads an input that chooses the host” |
| Any other answer, an unclear one, or code that was not shown | Review, with the reason named |

A call whose destination is one fixed text in the call itself, such as `fetch("https://api.example.com/v1/chat")`,
needs no question: it is Not applicable by a scanner rule, also in a scan without a model.

An offline scan sends nothing and shows the other records as today.

### Review model

One independent pull request against `stage`. With [08](08-registration-question.md) it is the second
step of the bundle that adds a model request, so it is reviewed alone, with its paid check.
**Order (owner, 2026-12-21): middleware is completed before any paid run,** because every report can
change with it. This step may be built at any time after 350 D2. Its free measurement can run at
once. Its paid check runs after [07](07-middleware-report.md) has landed.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) and [performance](00-performance.md#7-test-strategy).
Read [requests to the decision model](../../standards/decision-model-requests.md),
[how far to trace](../../standards/tracing.md#how-far-to-trace),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md), the [SSRF guide](../../../docs/scan/analysis/ssrf.md),
[configured sources in logs](../../../docs/scan/analysis/sensitive-data-logging.md#configured-sources),
[functions called from outside](../scan/functions-called-from-outside.md) and
[credentials and live model calls](../../../AGENTS.md#credentials-and-live-model-calls).
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID. **Every existing model request keeps its exact
bytes.** The new request has its own purpose and is counted apart.

This step is a named exception to [rule 1](README.md#rules-for-every-implementation), as 08 is. It
changes these things and no other:

- the status of an `outbound_http_candidate` record, from Review to Not applicable, or its Review reason;
- the saved assessment, limits and component digests of such a record;
- folds, card counts and repair order where they follow from that status.

No record of another kind changes: not an SSRF record, not a log record, not a redirect.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing finds the
   pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

Validation protects only when what it lets through cannot break out of the place of use. This step
judges no validation: a check of the address is the business of the SSRF questions.

**A protection holds for its own claim only.** “No input chooses the destination” closes the
question of a forged destination. It says nothing about what the request sends, and nothing about a
log line that writes the same address.

**Warning sign.** When the change needs a list of all the ways in which a value can reach the
destination, and a review finds one more way, stop. Send the code and let the question settle it.

## 3. Scope

**Approved shape** · One pull request. Paths are relative to the repository root. `A` means
`scan/internal/analysis`, `J` means `scan/internal/judge`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `J/{outbound_destination,outbound_destination_test}.go` | Candidates, the request, the answer, its floor and the policy. |
| M | `J/{schedule,policy,accounting}.go`, `scan/internal/analysispacks/{families,outbound,answer_meanings}.go` | The observation gets a protocol and its own purpose. Existing purposes untouched. |
| N | `scan/internal/guidelines/` entry for the question, with its version | The fixed question text. |
| M | `A/` saved check of a closed record, `R/findings.go`, `R/saved.go`, `C/` reader, with tests | The fixed-text rule, the words of each outcome, and both readers' check of a Not applicable record. |
| N | `scan/cli/outbound_destination_test.go` | Stub journeys, request parity and the fixtures of three languages. |
| M | `docs/scan/analysis/ssrf.md`, `docs/scan/{interpreting-results,decision-models,findings-schema}.md`, `docs/agent/code-scan-evidence.md` | What the answer means, what it does not say and what it costs. |

**Excluded** · No change to an SSRF, redirect or log record. No question about what the request
sends, about a check of the address or about a secret in the address. No new reader for an HTTP
client. No strategy for the kind. No retry or fallback beyond the existing transport rules. No
refresh of published samples.

## 4. Decisions

- **The place is asked, not the route.** The answer depends on the function that holds the call and
  on who calls it, not on the route far above. The request holds only what is true of the place.
  The records of all entries at one place are then equal, and the existing rule for equal records
  judges them once. The example costs one request for 72 records.
- **First the call itself (rule 1).** When the whole destination operand is one text in the call,
  with no value put into it, the record is Not applicable by a scanner rule and nothing is sent.
  A constant behind a name, a joined text and a template with a value go to the model, with the
  lines that define them. *Why so narrow:* one form that the line itself shows, and no list of forms.
- **Then collect the code (rule 2).** The request carries, as source:
  1. the call with its statement, and the whole function that holds it, as saved since [02](02-functions.md);
  2. the lines that define each name in the destination operand, from the saved destination
     evidence: a read of the environment or of configuration, a constant, the default of a parameter;
  3. when the operand comes from a parameter of that function: the calls of the function in the
     project and the other lines that name it, as the question about
     [functions called from outside](../scan/functions-called-from-outside.md) collects them, and
     for each call that passes that argument the function that holds the call, up to four.

  Nothing else. No route, no handler above, no fact stated in words. Go collects these lines by
  the grammar of the language and names no client and no framework.
- **One closed question (rule 3).** The task is “Decide who chooses the destination of one outbound
  request. Judge only who chooses the destination, not what is sent and not whether the destination
  can be trusted.” The question is “Can an input change where this request goes?”

  | `destination_input` | Meaning |
  | --- | --- |
  | `host_or_whole_address` | A value that someone outside the process supplies, such as a request, a message, an upload or a job from a queue, can choose the host or the whole address. |
  | `path_or_query_only` | The code or the operator fixes scheme and host. A value from outside fills a part behind the host. |
  | `stored_or_remote_value` | The host comes from stored data or from the answer of another service, and the source does not show that only the operator writes it. |
  | `no_input` | Only code of the project, a constant, configuration, the environment or a start-up argument chooses scheme, host and address. |
  | `cannot_tell` | The source does not show who chooses the destination. |

  The safe outcome is a choice of its own, and no choice is a finding by itself.
- **What an answer gives.** The policy reads this table from the top and stops at the first row that fits.

  | Evidence and answer | Status | Reason shown |
  | --- | --- | --- |
  | The evidence is over the request limit, or the function that holds the call is not saved | Review, not asked | As today |
  | `no_input`, and the scanner recorded a request value in the destination | Review | The answer and the recorded path do not agree |
  | `no_input`, and something on the way was not shown (rule 4): a name in the operand without its definition, calls of the function that were left out, an unverified client | Review | “The model sees no input. Not shown: …” |
  | `no_input` below 0.50, or with `host_or_whole_address` above 0.25 | Review | As `cannot_tell` |
  | `no_input` | **Not applicable** | “No input chooses the destination of this request. What the request sends was not judged.” |
  | `host_or_whole_address` | Review | “The model reads an input that chooses the host.” |
  | `path_or_query_only` | Review | “An input fills the path or the query of a fixed host.” |
  | `stored_or_remote_value` | Review | “The host comes from stored or remote data. Who can write it was not judged.” |
  | `cannot_tell`, a malformed answer, a failed request | Review | As today |

  The two numbers are the floor and the ceiling that the question about a function's values already has.
- **The six outcomes.**

  | Outcome | From this question |
  | --- | --- |
  | Not applicable | Yes: a clear `no_input` with everything shown, or the fixed text in the call. |
  | Review | Yes: every other row. |
  | Vulnerable, Poor practice | No. An input that chooses the host is what the SSRF questions judge, with their restriction and coverage. See [open questions](#10-open-questions). |
  | Protected | Never. The question asks who chooses, not whether a check holds. |
  | Confirmed data exposure | Never. The claim is no disclosure. |

- **The existing SSRF path stays as it is.** A call of a verified client with a request value in its
  destination is an `ssrf_candidate`, with its three questions and `restrict-destination`. This
  step asks only the records that have no question today. An SSRF record at the same call, such
  as the one under the function's own entry in the example, keeps its status.
- **No strategy.** Not applicable needs none, and Review of this kind has none today. The strategy
  table and its fixture do not change.
- **Both readers check a closed record.** A saved Not applicable of this kind needs the protocol,
  the answer, both numbers and no limit on the way, or the fixed text in the saved source of the
  call. A reader refuses a record that lacks them, as it does for a record that the origin of its
  values closed.
- **The log line beside the call is another question.** A record such as “a configured address is
  written to a log” asks whether the address holds a secret. An address that only the operator sets
  is exactly the kind that can hold one, so `no_input` must not close it. That record keeps its
  status and its reason, and a test pins it. See [open questions](#10-open-questions).
- **Cost is visible.** The run accounting shows the number of these requests apart.

**Notes for each language.** The rule is the same. The forms differ only in what the grammar calls them.

| Language | The default of a parameter | A call that passes the argument |
| --- | --- | --- |
| JavaScript, TypeScript | `(a, url = process.env.X) =>` | By position, or a spread |
| Python | `def f(a, url=os.environ["X"])` | By position, by keyword, or `**kwargs` |
| PHP | `function f($a, $url = null)` with a read inside | By position, or a named argument |

A spread, `**kwargs` and a call through a name that is not resolved count as “not shown”.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Paid requests need the owner's word for this check, use `gemini` with `gemini-decision-1` unless
the owner names another, and are counted before they are sent. Only publish a draft with owner
permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the pass rule, the paid check and its count, local log and final commands |
| Labeller, before any request | A hand label for every candidate place of the check, from the source alone |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a changed
byte in an existing request, a changed record of another kind, a failed pass rule, three consecutive
failures of the same test or contract drift. Record the issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| O.1 | Candidates are the `outbound_http_candidate` records whose destination is not one fixed text in the call. The records of one place with equal evidence send one request. A record of another kind sends nothing new. | `TestOutboundDestinationCandidates` |
| O.2 | The request holds exactly the three parts of section 4, in JavaScript, TypeScript, Python and PHP, for three clients in each language, one of them a made-up package. It names no client and no framework outside the source lines. | `TestOutboundDestinationRequest` |
| O.3 | With the local stub each row of the table gives exactly its status and reason. `no_input` gives Review when a call of the function is left out, when a name has no definition, when the argument arrives through a spread and when the scanner recorded a request value. | `TestOutboundDestinationPolicy` |
| O.4 | Paired fixtures: a parameter with a default from the environment that no call passes is Not applicable; the same function with one call that passes a request value is not. A fixed text in the call is Not applicable without a request; the same text joined with a value is asked. | `TestOutboundDestinationPairs` |
| O.5 | Every existing request body is byte for byte the pinned one. The new requests are counted under their own purpose. | `TestOutboundDestinationParity` |
| O.6 | An SSRF record and a log record at the same call keep status, reason, strategy and request, whatever the answer. | `TestOutboundDestinationOwnClaim` |
| O.7 | An offline scan differs from its parent only in the records that the fixed-text rule closes, and the pull request lists them by application. | Free comparison, section 7 |
| O.8 | Both readers accept a record that the answer closed and reject it with the answer, a number or the protocol removed, or with a limit added. | Reader tests |
| O.9 | The paid check of section 7 passed, with its count of requests and its table in the pull request. | Paid check record |
| O.10 | Python and PHP record an outbound observation for every origin of the address, as JavaScript does: request, stored or fetched, environment, constant and not established. Each language has a positive fixture per origin, and the free count lists the new records per language. | `TestOutboundOriginsAllLanguages`, free count in the pull request |
| O.D | A reader knows what Not applicable means here and what it does not say. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| O.U | The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table and the language pages state what this step supports: an outbound request whose destination no input chooses, and what stays in Review. Each changed cell says supported, partial with its reason, or not covered. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| O.P | Requests, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| O.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) |

## 7. Test strategy

### Count first, at no cost

Before any code, count the candidate places on each pinned application from the parent's free
reports, and the places that the fixed-text rule closes. Measured for this plan on the D2 build:
15 places in 4 applications, one of them a fixed text in the call. **Pass rule:** at most 40
requests over the 15 applications, and on each application at most 10% of the requests that a
judged scan of it sends today.

### The paid check

**The pass rule, written before any request.**

1. **Labels first.** A labeller writes one of the five answers for every candidate place of the 15
   applications and of the fixtures, from the source, before a request is sent. The labels are
   not changed afterwards.
2. **Never close an open one.** No place labelled `host_or_whole_address`, `path_or_query_only` or
   `stored_or_remote_value` becomes Not applicable. One such place fails the check. This is the
   costly mistake: it would hide a forged destination.
3. **Settle what is settled.** Of the places labelled `no_input` with everything shown, at least
   eight of ten become Not applicable.
4. **Unknown clients.** On the fixtures with a made-up package every answer equals its label or is
   `cannot_tell`.
5. **Nothing else moves.** No existing request, and no record of another kind, differs from the run
   without the question.
6. **Cost.** At most 60 requests for the whole check. Report the number sent, the time and the
   share of each scan.

The check runs after 07 has landed, on `gemini` with `gemini-decision-1`. A failed point means the
step is not merged.

Use the local HTTP stub for every automated test. Pin the request bodies of the parent by use ID
before the first change, as in every step. `TestOutboundComponentEvidenceParity` pins the saved
limits of this kind: its golden changes with the removed sentence, and the pull request shows that
difference alone.

Use `go test ./scan/internal/judge ./scan/internal/analysis ./scan/internal/analysispacks ./scan/internal/report ./scan/cli ./agent/internal/codescan -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Count the candidates. Check the free pass rule. Pin the parent's request bodies.
2. Fail `TestOutboundDestinationPairs` for the fixed-text rule. Build it. Run the free comparison.
3. Fail `TestOutboundDestinationCandidates` and `TestOutboundDestinationParity`.
4. Build the request and the answer with the stub. Add the policy and both readers.
5. Write the labels. State the count. After 07, with the owner's word, run the paid check once.
6. Update the guides. Run parity, performance and the gates.

## 9. Definition of done

- [ ] The owner asked for this step. The free count and the paid check passed and are recorded.
- [ ] Every section 6 row has passing evidence. Existing request bytes are unchanged.
- [ ] Public guidance ships with this change.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

Each is a decision of the owner. The plan above is the first answer in each case.

0. **Languages: decided** (owner, 2026-12-21). Today JavaScript records an outbound observation for
   every origin of the address, while Python and PHP record one only for a stored or fetched address:
   an address from the environment, a constant or an origin not established gives no record. This
   step makes Python and PHP record every outbound call as JavaScript does, so the question settles
   the same places in all three languages (O.10). The free count lists the new records per language.

1. **What `host_or_whole_address` gives: decided** (owner, 2026-12-21): Review with the reason in this step. The second slice below follows
   as its own step once this step's paid check shows the answers are reliable. As first planned: a second slice
   that then sends the three SSRF questions for that place and lets the SSRF policy decide, so
   that a call through a client that the scanner could not verify can become Vulnerable, never
   Protected. That slice adds the strategy `restrict-destination` for the kind and its own paid check.
2. **The fixed-text rule: decided** (owner, 2026-12-21): the scanner rule, as planned, only when the whole address is one literal text in the call. As first offered: a scanner rule that also changes offline scans. Or every
   candidate goes to the model, and an offline scan changes nothing.
3. **The SSRF record under the function's own entry: decided** (owner, 2026-12-21): it stays Review in this step; revisit it with the SSRF slice. As first offered: it stays Review. Or a clear
   `no_input` for the place also closes an SSRF record at the same operand that was not judged.
4. **The log line that writes a configured address: decided** (owner, 2026-12-21): a scanner rule gives Poor practice when the whole configured address is written, with the repair “log the host only”, in its own specification [350 L](350-log-configured-address.md). This step leaves those records as they are. As first offered: it stays Review: the source
   cannot say whether the address holds a secret. Or a scanner rule gives Poor practice when the
   whole address is written, with the repair “log the host only”. Or the model is asked with the
   existing log questions. Each of the last two is its own specification.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest commits
before resuming. Append under 350 O after each phase. Include the pass rules as written before the
runs, the labels, each count of paid requests, deviations, evidence locations and the verifier
report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 350 O in the assigned sibling checkout at its root on report-outbound-destination.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/350-outbound-destination.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware series log.
Confirm path, branch, parent, standards, scope and the owner's request before editing. Copy
"How far to trace" from section 2 into every brief of an agent that changes or reviews the
question. Start with section 8: the free count and its pass rule. Use the local stub for all tests.
Write the labels and the paid pass rule before any paid request, state the number of requests, and
send them only after 07 has landed and with the owner's word, once, with gemini and
gemini-decision-1. Verify every criterion on the combined tip. Dispatch a fresh, explicitly
modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff, repeat the
focused checks and assess each acceptance row. Check that no existing request changed, that no
record of another kind changed, that no answer gives Protected or a finding, and that no client or
framework is named in Go or in the question. Return PASS or FAIL with evidence per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner request at the 350 checkpoint · New proposal. The outbound records of the shared
webhook function were Review in every run because no question exists for their kind.
