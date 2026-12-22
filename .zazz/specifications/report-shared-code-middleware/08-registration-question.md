# 08 · Ask the decision model whether a registered function runs

Shared code in Code Scan results · A and B · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-registration-question` to `stage`,
human merge only. **Measured: it is merged only when its paid check passes.** Lead with bounded
contributors, local series log, no tracker.

**Owner, 2026-12-21: built together with 06 and 07.** 08 is no longer optional and is not decided
after 07. The deterministic rules of 06 keep only what the code proves; this step settles what the
code cannot prove, such as mounts, hooks on a server, provider lists and settings lists, at a high
precision bar, and filters out the noise.

## 0. Capability

### Why we need this

[06](06-middleware.md) and [07](07-middleware-report.md) show where a function is handed
over. They cannot say whether it then runs for the entries. That depends on what the
receiving code does, and Go would need to know each framework to tell. Three rows stay open.

| Row after 07 | What a person wants to know |
| --- | --- |
| `bus.before(check_token)` · 2 entries on `bus` | Does it run before both handlers? |
| `'accounts.middleware.Trace'` in a list of strings · no tie | Does it run for every request? |
| `fastify.addHook('onRequest', publicScope)` · no entry names `fastify` | Does it run for the 140 routes in the gateway's folder? |

The decision model knows many frameworks and can read the lines. The scanner asks it one
closed question for each such row. No Go code learns a name.

### What changes

In a judged scan each open row gets one request with the lines that Go collected.

```text
Line 2 hands check_token to bus.       bus = Pipeline()
Entries registered on bus:             bus.route("/orders", list_orders)   bus.route("/pay", pay)
Head of the function:                  def check_token(request): ...
Groups of entries:                     group_1 · 2 routes on bus

Does this line make the function run for requests, and for which listed group?
runs:   before_the_handler | after_the_handler | called_inside_handlers | is_the_handler | not_for_requests | cannot_tell
reach:  these_entries | group_1 | cannot_tell
```

The answer becomes the `placement` of the row, marked as a model answer. The report then
says “Runs before the handler (model answer) · 2 recorded entries”. An answer never gives
a status, never closes a finding and never makes an entry Protected. An offline scan sends
nothing and shows the rows as 07 does.

**The paid probe of 2026-12-21** (132 requests on rows of the pinned applications, three
languages) set the bar. Of 16 rows that the answers placed beside routes, 16 were true and none
was false. It added the answer `called_inside_handlers`, for a function that handlers call
themselves rather than one that runs around them. A row shows beside a route only when `runs` is
`before_the_handler` or `after_the_handler` at a confidence of at least 0.6 and `reach` names a
group at a confidence of at least 0.6. Every other answer keeps the row off the route lists.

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
its own purpose and is counted apart. No new finding or status. A home changes only when a
chosen group raises the entries behind an operation to two or more; the scanner then saves
that card under rule 5 of [07](07-middleware-report.md#2-invariants-and-cross-branch-contract). No manifest key
unless the existing request accounting cannot hold a new purpose. In that case stop and ask.
No change to access facts, to the question about function entries or to any reader's
acceptance of rules 3 and 4: the `placement` field, its `model` source and its `group` exist since 06.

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
| M | `A/{registrations,registrations_test}.go` | Build the groups of a row and write a placement from an answer. Validation exists since 06. |
| M | `R/{registrations,registrations_test}.go` | The words “model answer”, the count of a chosen group, the “not asked” state. |
| M | `C/{registration_context,registration_context_test}.go`, `agent/cli/scan_packet_v2_test.go` | The Agent's own groups, count, `count_sources` and `repair_order` from a placement with the source `model`, equal to the report's. |
| N | `scan/cli/registration_question_test.go` | Stub journeys and request parity, and the saved card, both readers and SARIF after an answer that moves a home. |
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
  | An untied row whose definition has a problem inside | The answer can change the home and the verification scope |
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
- **Every row is asked with groups of entries from saved facts.** Go does not decide which
  entries a function reaches. The request lists groups of recorded entries, and the closed
  answer picks one of them or none. Each group holds entries of one kind (route, resolver,
  service method, queue handler, function entry) and comes from saved facts only:
  1. **The row's object**: the entries on the object the row is handed to and on objects
     handed to it through saved `handed_to` links. For `publicScope` this is the server
     object, which holds no entry.
  2. **Objects that entry lines name**: for each other object named by the registration
     lines of entries in files of the row's own folder, the entries on that object.
  3. **Folders**: the entries in the row's folder and in each folder above it, up to the
     scan root. A package is one of these folders. Go reads no manifest for it.

  An empty group is not listed. A group with the same entries as one already listed is not
  listed again. The label and the saved `path` of a folder group are the deepest folder that
  holds all its entries, their deepest common folder. For a function entry no group of
  function entries is listed: two function entries are never counted behind each other. At most 12 groups, in the order above and
  nearest folder first, with the number cut stated. Each group is shown with its number,
  label, kind and total, and across all groups at most eight entry registration lines: the
  first of each group in list order, then in source order. Eight is the bound of the tied
  lines above. **A row with no group is not asked** and keeps the count that 07 gives it.
  The groups use no `applications` row of [01](01-app-wide-settings.md), and 01 writes none
  for this step: a row of a scan without a proven application root is asked like any other.
  The report and the Agent build the same groups, in the same order, from the same saved rows.
- **Two closed answers.** `runs` is `before_the_handler`, `after_the_handler`,
  `called_inside_handlers`, `is_the_handler`, `not_for_requests` or `cannot_tell`.
  `called_inside_handlers` means that handlers call the function in their own code: it then
  runs as the handler's code, not around it. `is_the_handler` means that the
  function is itself the handler of an entry, as a resolver or a queue consumer handed to an
  unknown library is; it never gives a count. `reach` is `these_entries`, offered to a tied row only, the number of
  one listed group (`group_1`, `group_2`, …), or `cannot_tell`. A function that wraps the handler is
  `before_the_handler`. The question names kinds of entry and no framework. An answer below
  the existing confidence floor counts as `cannot_tell` for both keys. The saved `placement`
  keeps the chosen group as `{"by","object_id","path","kind"}` ([design 2.4](design.md#24-registered-functions)),
  so that both readers count its members again from the saved rows.
- **What an answer changes.** Only the row: its words, the number of entries behind it,
  whether it is a card and whether it is folded. “Before or after” means
  `before_the_handler` or `after_the_handler` at or above the floor. **A count from the model
  needs a before or after answer and a chosen group.** The pairs of `runs` and
  `reach` give this table. The words use the before answer; an after answer says “after”.

  | `runs` | `reach` | Tied row | Untied row | Card, with a problem inside | Folded, without one |
  | --- | --- | --- | --- | --- | --- |
  | Before or after | `these_entries` | “Runs before the handler (model answer)”, the count of the ties | Not offered. Read as `cannot_tell` | Tied: yes | As without an answer |
  | Before or after | A group | “Runs before the handler (model answer) · N recorded routes in `apps/gateway` (count from the model)”: the tied entries and the group's members, each once | The same words, the group's members | Yes | As without an answer |
  | Before or after | `cannot_tell` | “Runs before the handler (model answer). Which entries: not established”, the count of the ties | “Runs before the handler (model answer). Entries behind it: not established” | Tied: yes. Untied: no | As without an answer |
  | `is_the_handler` | Any of the three | “The handler of its own entry (model answer)”. No count | “The handler of its own entry (model answer). No entries behind it.” No count | Tied: yes. Untied: no | As without an answer |
  | `called_inside_handlers` | Any of the three | “Called inside the handlers (model answer)”. Off the route lists | The same | As without an answer | As without an answer |
  | `not_for_requests` | Any of the three | “Not run for requests (model answer). Entries behind it: not established” | The same | No | Yes, also when tied |
  | `cannot_tell` | Any of the three | As without an answer, with “The model could not tell” | The same | As without an answer | As without an answer |

  The count of a group is its members less the row's own function entry. Every count says
  “recorded”, and the kind of the group. The neighbors of 07 stay as they are. In the packet
  the same answer sets `entries_total` and `count_source` of the context row of
  [07](07-middleware-report.md#the-packet-shape): `model` for a group count, `ties` for the
  count of the ties, null when not established. A chosen group can raise the entries behind
  an operation inside the definition to two or more; its home, and so its `repair_order`
  item, then moves from the entry to the card of its function, as for `publicScope`, and the
  scanner saves that card under rule 5 of [07](07-middleware-report.md#2-invariants-and-cross-branch-contract). The Agent derives all of this from the saved placement, its group and the
  saved rows itself, as the report does. Group membership expands verification scope only.
  Follow [350 impact](350-repair-impact.md#sequence-repairs-by-impact) using evidenced entries.
- **The bar for the route lists** (owner, 2026-12-21, from the paid probe). A row shows beside a
  route only when `runs` is `before_the_handler` or `after_the_handler` at a confidence of at
  least 0.6 and `reach` is `these_entries` or a group at a confidence of at least 0.6. The answers
  `cannot_tell`, `called_inside_handlers`, `is_the_handler` and `not_for_requests`, and any
  answer below 0.6, keep the row off the route lists; the report shows it at most as a count on
  its object. The 0.6 replaces the general confidence floor for this question.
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
| 08.1 | Candidates are exactly those of section 4 on the fixtures. An own-line row, a package value and a row with a reader's placement send nothing. The 33rd other untied row is “not asked”, and so is a row with no group. A report with no `applications` row asks its untied rows with their groups. The groups of a row are those of section 4: one kind each, no empty or repeated group, no group of function entries for a function entry, at most 12 with the cut stated, at most eight entry lines. | `TestRegistrationCandidates` |
| 08.2 | With the local stub each of the fifteen answer pairs of the table gives exactly its words, count, card and fold, for a tied and for an untied row. `cannot_tell` with a group counts nothing. A group number that was not listed, an answer below the floor and a malformed answer give `cannot_tell`. No status or finding differs from the offline scan. A home differs only where a chosen group raises the entries behind an operation to two or more. | `TestRegistrationAnswers` |
| 08.3 | Every existing request body is byte for byte the pinned one. The new requests are counted under their own purpose. | `TestRegistrationQuestionParity` |
| 08.4 | An offline scan and a scan with a judge that is not asked give the rows of 07 unchanged. | `TestRegistrationQuestionOff` |
| 08.5 | The paid check of section 7 passed, with its count of requests and its table in the pull request. | Paid check record |
| 08.6 | The held-out result passed under the rule of the held-out check, or the pull request says “held out: failed” or “not held out”. Neither of the two is a pass: acceptance then needs the owner's recorded word. | [Held-out check](00-performance.md#held-out-check) |
| 08.7 | For each answer pair of the table, for a tied row, an untied row, an untied function-entry row and a report with no `applications` row, the packet's `entries_total`, `count_source`, wording source and `repair_order` equal the report's on the same input. Both readers build the same groups in the same order and count the same members of a saved group. When a chosen group raises the entries behind an operation to two or more, the home and the `repair_order` item of its records move from the entry to the card of its function in both. Verify one problem, no duplicate work, and no increase in `impact_entries` from group membership alone. | `TestPacketV2RegistrationAnswers` |
| 08.8 | After an answer that raises the entries behind an operation to two or more (`publicScope` with the group of 140 routes), the judged scan saves the card under rule 5 with its `places` row, `count_sources` `["model","roster"]` and `entries_by_source`. Both readers accept the report and reject it with the placement removed. SARIF has the card result with the union in its message and the earlier local key in `scan.previousProblemKeys`. | `TestRegistrationAnswerSavesCard` (`scan/cli/registration_question_test.go`) |
| 08.D | A reader can tell a model answer from a fact and knows that it protects nothing. | [User guide walkthrough](README.md#user-guide-walkthrough) 08 |
| 08.P | Requests, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 08.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Count first, at no cost

Before any code of this step, count the candidates of section 4 on each pinned application
from the rule 5 reports of 07. **Pass rule:** on every application the candidates are at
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
   must get a before or after answer and the group of the 140 gateway routes, at or above
   the floor. The controls show no over-count (point 6).
6. **No over-count.** For every row whose labels list its entries, the count shown after the
   answer does not exceed the number of labelled entries, and a chosen group holds no entry
   outside the labels. One row above fails the rule.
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

**Starting shapes** · The judge reads rule 4 rows after the existing questions, sends the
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
- Asking what a registered function checks, and whether a route gap of
  [07](07-middleware-report.md#4-decisions) leaves a claim open, is a separate Feature. It
  is close to finding missing access control and needs its own measurement. Until then a
  route gap stays Review, found by comparison and not judged by the model.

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

2026-12-17 · Review pass 3 · The application is gone from this step. Every row is asked with
groups of entries built from saved facts (its object, objects that entry lines name,
folders), one kind each, and the closed answer picks one group or none. A count from the
model needs a before or after answer and a chosen group. One table gives the fifteen answer
pairs. `publicScope` passes when the model picks the group of the 140 gateway routes. 01
writes no application row for this step.

2026-12-17 · Review pass 4 · A folder group is labelled, and saved, by the deepest folder
that holds all its entries.

2026-12-17 · Membership decision (decision 19) · A chosen group can raise the entries
behind an operation to two or more; the home then moves to the card of its function.

2026-12-17 · Review pass 5 and owner request · a chosen group that moves a home makes the scanner save the card under rule 4 of 07.

2026-12-17 · Review pass 6 · A home changes only when a chosen group raises the entries
behind an operation to two or more (section 2, 08.2). 08.8 checks the saved card, both
readers and SARIF after such an answer. Rule 4 is named where 08 read rule 3.

2026-12-19 · [Issue 350](350-result-columns.md#4-decisions) reserves rule 3 for six outcomes.
Registration checks use rule 4 and cards based on ties use rule 5. Historical review notes retain their original numbering.

2026-12-21 · Owner decisions · 08 is built together with 06 and 07, no longer optional or decided after
07. The paid probe of 132 requests (16 of 16 placed rows true, none false) adds the answer
`called_inside_handlers` and sets the bar of the route lists: before or after the handler at 0.6 and
a reach at 0.6; `is_the_handler` never gives a count.
