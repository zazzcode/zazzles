# 08 · Optional: ask the decision model whether a registered function runs

Shared code in Code Scan results · A and B · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-registration-question` to `stage`,
human merge only. **Optional and measured: it is built only when the owner asks for it, and
merged only when its paid check passes.** Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

[06](06-middleware.md) and [07](07-middleware-report.md) show where a function is handed
over. They cannot say whether it then runs for the entries. That depends on what the
receiving code does, and Go would need to know each framework to tell. Three rows stay open.

| Row after 07 | What a person wants to know |
| --- | --- |
| `bus.before(check_token)` · 2 entries on `bus` | Does it run before both handlers? |
| `'accounts.middleware.Trace'` in a list of strings · no tie | Does it run for every request? |
| `fastify.addHook('onRequest', publicScope)` · no entry names `fastify` | Does it run for every route of the gateway application, all 140? |

The decision model knows many frameworks and can read the lines. The scanner asks it one
closed question for each such row. No Go code learns a name.

### What changes

In a judged scan each open row gets one request with the lines that Go collected.

```text
Line 2 hands check_token to bus.       bus = Pipeline()
Entries registered on bus:             bus.route("/orders", list_orders)   bus.route("/pay", pay)
Head of the function:                  def check_token(request): ...

Does this line make the function run for requests to the entries of this application?
runs:   before_the_handler | after_the_handler | is_the_handler | not_for_requests | cannot_tell
reach:  these_entries | every_entry | cannot_tell
```

The answer becomes the `placement` of the row, marked as a model answer. The report then
says “Runs before the handler (model answer) · 2 recorded entries”. An answer never gives
a status, never closes a finding and never makes an entry Protected. An offline scan sends
nothing and shows the rows as 07 does.

### Review model

One independent pull request against `stage` after 07 has landed. It is the only step of the
bundle that adds a model request, so it is reviewed alone, with its paid check.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for bases, estimates and propagation rules.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) and [performance](00-performance.md#7-test-strategy).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract)
and [07-middleware-report](07-middleware-report.md#4-decisions).
Read [requests to the decision model](../../standards/decision-model-requests.md),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md), the
[decision-model user guide](../../../docs/scan/decision-models.md) and
[credentials and live model calls](../../../AGENTS.md#credentials-and-live-model-calls).
Read [registered functions](design.md#24-registered-functions) for `placement`.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold
and strategy. **Every existing model request keeps its exact bytes.** The new request has
its own purpose and is counted apart. No new finding, status or home. No manifest key
unless the existing request accounting cannot hold a new purpose. In that case stop and ask.
No change to access facts, to the question about function entries or to any reader's
acceptance of rule 3: the `placement` field and its `model` source exist since 06.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing
   finds the pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

A protection holds for its own claim only. This question asks whether a function runs. It
does not ask what the function checks, and its answer protects nothing.

**Warning sign.** When a change needs a list of all the ways in which code can register a
function, and a review finds one more way, stop and ask whether the closed question settles it.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
Paths below are relative to the repository root. `A` means `scan/internal/analysis`, `R`
means `scan/internal/report`, `C` means `agent/internal/codescan`. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `scan/internal/judge/{registration_question,registration_question_test}.go` | Candidates, the request, the answer and its floor. |
| M | `scan/internal/judge/{bundle,accounting}.go` | Send and count the new purpose. Existing purposes untouched. |
| N | `scan/internal/guidelines/` entry for the question, with its version | The fixed question text. |
| M | `A/{registrations,registrations_test}.go` | Write a placement from an answer. Validation exists since 06. |
| M | `R/{registrations,registrations_test}.go` | The words “model answer”, the count for `every_entry`, the “not asked” state. |
| M | `C/{registration_context,registration_context_test}.go`, `agent/cli/scan_packet_v2_test.go` | The Agent's own count, `count_source` and `repair_order` from a placement with the source `model`, equal to the report's. |
| N | `scan/cli/registration_question_test.go` | Stub journeys and request parity. |
| M | `docs/scan/{interpreting-results,decision-models,findings-schema}.md`, `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/shared-code.md` | What a model answer on a row means and what it costs. |

**Excluded** · No question about what a function checks. No status from an answer. No row
for a value from a package. No change to an existing request. No retry or fallback beyond
the existing transport rules. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **Ask only where syntax leaves the row open.** A row is a candidate when it has no
  placement from an existing reader and it is one of these.

  | Candidate | Why |
  | --- | --- |
  | A function, class or inline function tied by the same object | The object tie says “registered on the same object”, not “runs for” |
  | An untied row whose definition has a problem inside | The repair order depends on the answer |
  | Other untied rows, up to 32 for one scan, in source order | The rest are shown as “not asked” |

  A row tied by an entry's own lines is not asked: the reader sees the function in that
  entry's registration, and the count is exact. The number 32 is a starting value that the
  free count of section 7 sets.
- **One request for one line.** The request carries the hand-over line with its statement,
  the line that creates the object when it is in the same file, at most eight registration
  lines of tied entries with the number of those cut, the lines that hand the object to
  another object, the import lines that the collector already attaches, and the head of the
  function up to the existing size limit. Nothing else. The kind of each tied entry is
  stated in neutral words: route, resolver, service method, function entry.
- **An untied row is asked with its application's entries.** It has no tied entry to show.
  Its request carries its own lines, its object, and the entries of its application: at most
  eight entry registration lines, chosen in source order across kinds and objects, with the
  totals by kind and by object. Eight is the bound of the tied lines above. The row's
  application is the one whose entry lines name the same object, when one does. Otherwise
  it is the application of [01](01-app-wide-settings.md) at the scanned root. The report and
  the Agent find it the same way. **When the application cannot be determined, the row is
  not asked** and its count stays “not established”.
- **Two closed answers.** `runs` is `before_the_handler`, `after_the_handler`,
  `is_the_handler`, `not_for_requests` or `cannot_tell`. `is_the_handler` means that the
  function is itself the handler of an entry, as a resolver or a queue consumer handed to an
  unknown library is. `reach` is `these_entries`, `every_entry` or
  `cannot_tell`. A function that wraps the handler is `before_the_handler`. The question
  names kinds of entry and no framework. An answer below the existing confidence floor
  counts as `cannot_tell`.
- **What an answer changes.** Only the row: its words and the number of entries behind it.
  `these_entries` keeps the tied entries. `is_the_handler` keeps the row's own entry, gives
  no count and does not move the row. `not_for_requests` folds the row. `every_entry`
  counts only entries of the same application that the row's object reaches through a line
  the scanner saved: the entries on the object and on objects handed to it through saved
  `handed_to` links, followed inside the application, without the function's own entry. The
  row says “up to N recorded entries (model answer)”, with the kinds when they are mixed.
  **An untied row, also of a function entry,** counts on `every_entry` only when `runs` is
  not `is_the_handler` and the answer is at or above the floor. The count is then the
  recorded entries of the row's application, without the function's own entry, and the row
  says “N recorded entries of the application (count from the model)”. `is_the_handler`
  keeps a resolver from counting the other resolvers. A tied row whose application is not
  known treats `every_entry` as `these_entries`.
  Every count says “recorded entries”. The neighbors of 07 stay as they are. In the packet
  the same answer sets `entries_total` and `count_source` (`model`) of the context row of
  [07](07-middleware-report.md#the-packet-shape) and moves its `repair_order` row. The Agent
  derives them from the saved placement and the saved rows itself, as the report does.
  `these_entries`, `is_the_handler` and `cannot_tell` leave the count of the ties.
- **Limits are kept.** A row with `lines_left_out`, `conditional` or `object_unresolved`
  is asked with that limit stated, and its answer is shown with the limit beside it.
- **No answer protects.** `before_the_handler` on a function named like a login check does
  not make any entry authenticated. What the function checks is a different question, for
  the operation and its claim, and is not asked here.
- **Cost is visible.** The run accounting shows the number of these requests apart. The
  guide gives the measured share of a scan.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Paid requests need the owner's word for this check, use `gemini` with `gemini-decision-1`
unless the owner names another, and are counted before they are sent. Only publish a draft
with owner permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the pass rule, the paid check and its count, local log and final commands |
| Labeller, before any request | Hand labels for every candidate row of the check, from the source alone |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a
changed byte in an existing request, a failed pass rule, three consecutive failures of the
same test or contract drift. Record the issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 08.1 | Candidates are exactly those of section 4 on the fixtures. An own-line row, a package value and a row with a reader's placement send nothing. The 33rd other untied row is “not asked”. | `TestRegistrationCandidates` |
| 08.2 | With the local stub each answer pair gives exactly its words and count. An answer below the floor and a malformed answer give `cannot_tell`. No status, home or finding differs from the offline scan. | `TestRegistrationAnswers` |
| 08.3 | Every existing request body is byte for byte the pinned one. The new requests are counted under their own purpose. | `TestRegistrationQuestionParity` |
| 08.4 | An offline scan and a scan with a judge that is not asked give the rows of 07 unchanged. | `TestRegistrationQuestionOff` |
| 08.5 | The paid check of section 7 passed, with its count of requests and its table in the pull request. | Paid check record |
| 08.6 | The held-out result passed under the rule of the held-out check, or the pull request says “held out: failed” or “not held out”. Neither of the two is a pass: acceptance then needs the owner's recorded word. | [Held-out check](00-performance.md#held-out-check) |
| 08.7 | For each answer pair, including `every_entry` with and without a known application, `is_the_handler` and an untied function-entry row, the packet's `entries_total`, `count_source`, wording source and `repair_order` equal the report's on the same input. Both readers find the same application for each row, and an untied row without one is not asked. | `TestPacketV2RegistrationAnswers` |
| 08.D | A reader can tell a model answer from a fact and knows that it protects nothing. | [User guide walkthrough](README.md#user-guide-walkthrough) 08 |
| 08.P | Requests, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 08.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Count first, at no cost

Before any code of this step, count the candidates of section 4 on each pinned application
from the rule 3 reports of 07. **Pass rule:** on every application the candidates are at
most 15% of the requests that a judged scan of it sends today, and at most 60 in absolute
number. Above that, lower the starting value of 32 or narrow the first candidate row, and
report it. Count rows of function entries apart, and state that count before any request.
Estimate from the source read for this plan: about 30 for the largest Express application,
about 20 for the NestJS development application before its function-entry rows, fewer than
10 for each other one. The function-entry rows of that application are not estimated: of its
26 function entries, those handed to an object give a row, and the free count states them.

### The paid check

**The pass rule, written before any request.**

1. **Labels first.** A labeller writes `runs` and `reach`, and the entries the row runs for,
   for every candidate row of the check from the source, before a request is sent. The labels are not changed afterwards.
2. **Right where it matters.** Of the rows labelled before or after the handler, at least
   nine of ten get that answer at or above the floor. None of them gets `not_for_requests`.
3. **No invented coverage.** Of the rows labelled `not_for_requests`, none gets a before or
   after answer at or above the floor. This is the costly mistake: it would count entries
   behind a function that never runs for them.
4. **Unknown frameworks.** On the three blind fixtures of 06 every answer equals its label
   or is `cannot_tell`.
5. **Handlers stay handlers, hooks are counted.** No row labelled `is_the_handler` gets a
   before or after answer at or above the floor. The rows of `listOrders` and `pay` in the G1
   fixture of [06](06-middleware.md#7-test-strategy) and one resolver of the NestJS
   development application must get `is_the_handler`. `publicScope` on that application
   must get `every_entry` at or above the floor. The controls show no over-count (point 6).
6. **No over-count.** For every row whose labels list its entries, the count shown after the
   answer does not exceed the number of labelled entries. One row above fails the rule.
7. **Nothing else moves.** No existing request, status or finding differs from the run
   without the question.
8. **Cost.** At most 100 requests for the whole check. Report the number sent, the time and
   the share of each scan.

The check uses the applications of the [06 inventory](06-middleware.md#7-test-strategy) that
have candidates and the three blind fixtures. Rows that must be right include the function
handed to the server object of the NestJS development application, the two resolvers of G1, the five names in the list of strings
of the Django sample, one start callback and one receiver of a data signal as controls.
A failed point means the step is not merged. The facts of 07 stay.

**User guide walkthrough 08.** In the results guide show one row before and after the
answer, the words “model answer”, and why the entry is still not protected.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Use the local HTTP stub for every automated test. Pin the request bodies of the parent by
use ID before the first change, as in every step.

**Use and cost** · Requests for each application, bytes for each request, added scan time,
answers below the floor. Use `go test ./scan/internal/judge ./scan/internal/analysis ./scan/internal/report ./scan/cli -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Count the candidates. Check the free pass rule. Pin the parent's request bodies.
2. Fail `TestRegistrationCandidates` and `TestRegistrationQuestionParity`.
3. Build the request and the answer with the stub. Write the placement. Render the words.
4. Write the labels. State the count. With the owner's word, run the paid check once.
5. Update the guides. Run parity, performance and the held-out check.

**Starting shapes** · The judge reads rule 3 rows after the existing questions, sends the
candidates and writes placements before the report is prepared. Internal names are
adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] The owner asked for this step. The free count and the paid check passed and are recorded.
- [ ] Public guidance ships with this change. The walkthrough in 08.D matches actual output.
- [ ] Every section 6 row has passing evidence. Existing request bytes are unchanged.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- The owner decides whether this step is built. The recommendation is yes, after the free
  measurement of 06 has passed: it is the step that makes an unknown framework's middleware
  countable.
- Asking what a registered function checks, and comparing entries that lack it, is a
  separate Feature. It is close to finding missing access control and needs its own measurement.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 08 after each phase. Include the pass rules as
written before the runs, the labels, each count of paid requests, deviations, evidence
locations and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 08 in the assigned sibling checkout at its root on report-registration-question.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/08-registration-question.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and the owner's request for
this optional step before editing. Copy "How far to trace" from section 2 into every brief
of an agent that changes or reviews the question. Start with section 8: the free count
and its pass rule. Use the local stub for all tests. Write the labels and the paid pass
rule before any paid request, state the number of requests, and send them only with the
owner's word, once, with gemini and gemini-decision-1. Verify every criterion on the
combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row. Check that no existing request
changed, that no answer gives a status and that no framework is named in Go or in the
question. Return PASS or FAIL with evidence per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-17 · Owner direction on general detection · New optional step. It replaces what the
three withdrawn adapters would have known by name with one closed question to the decision model.

2026-12-17 · Review pass 1 · The Agent's packet files and 08.7 added, so that the packet and
the report give the same count and order after an answer. The held-out result has a pass rule.

2026-12-17 · Review pass 2 · `runs` has `is_the_handler`. `every_entry` counts only entries
that the object reaches through saved lines in the same application, never for an untied
function-entry row. An untied row is asked with a bounded list of its application's entries,
or not at all when the application is unknown. The paid check has points for handlers and
for over-count, and the free count states function-entry rows apart.

2026-12-17 · Lead decision after pass 2 · An untied row, also of a function entry, may count
on `every_entry` when `runs` is not `is_the_handler` and the answer is at or above the
floor: the entries of its application, labelled “count from the model”. The paid check
requires `every_entry` for `publicScope` and `is_the_handler` for a resolver.
