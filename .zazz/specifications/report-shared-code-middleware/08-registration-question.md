# 08 · Ask the decision model whether a registered function runs

Shared code in Code Scan results · A and B · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-registration-question` to
`report-middleware`, stacked on [07](07-middleware-report.md), human merge only. **Measured: it
is merged only when its paid check passes.** Lead with bounded contributors, local series log,
no tracker.

**2026-12-23: its paid proof failed twice, so no routes are built from it ([decision](07-middleware-report.md#owner-decisions)); what stays open are
slices 0, 2 and 3 of its design: keep more lines as candidates, ask what role a function has, and save that role in words, without routes.**

**Owner, 2026-12-21: built together with 06 and 07.** 08 is not optional and is not decided
after 07. “The deterministic rules keep only what the code proves. The model settles what the
code can't prove, such as mounts, hooks on a server, provider lists and settings lists. It does
that at your precision bar and filters out the noise.” “Having all routes return Review does not
add value.”

## 0. Capability

### Why we need this

[06](06-middleware.md) saves where a function is handed over and which entries the code ties
to it. [07](07-middleware-report.md) names a function beside a route only when the code proves
the tie: the route's own line or an existing reader's record. A function registered on the
server object, or named in a list of strings, stays a count on its object. Whether it then runs
for the entries depends on the receiving code, and Go would need to know each framework to tell.

| Row after 07 | What a person wants to know |
| --- | --- |
| `bus.before(check_token)` · 2 entries on `bus`, tied only by the same object | Does it run before both handlers? |
| `app.listen(PORT, () => …)` · every route on `app`, tied only by the same object | Does it run for requests at all? |
| `'accounts.middleware.Trace'` in a list of strings · no tie | Does it run for every request? |
| `fastify.addHook('onRequest', publicScope)` · no entry names `fastify` | Does it run for the routes in the gateway's folder? |

The decision model knows many frameworks and can read the lines. The scanner asks it one
closed question for each such row. No Go code learns a name.

### What changes

In a judged scan each open row gets one request, within a budget, with the lines that Go
collected. An open row is a row tied only by the same object or an untied row, outside the
files of tests.

```text
Hand-over line (app.py:2), with its statement:   bus.before(check_token)
The object bus is created here:                  app.py:1  bus = Pipeline()
Entries tied to this line (same object bus), 2:  app.py:3  bus.route("/orders", list_orders)
                                                 app.py:4  bus.route("/pay", pay)
Head of the function handed over (auth.py:4):    def check_token(request): ...
Groups of recorded entries:                      none other than the entries tied above

Does this line make the function run for requests, and for which entries?
runs:   before_the_handler | after_the_handler | called_inside_handlers | is_the_handler | not_for_requests | cannot_tell
reach:  these_entries | cannot_tell
```

The answer becomes the `placement` of the row, with the source `model`. [07](07-middleware-report.md#4-decisions)
reads it: “Runs before the handler (model answer) · 2 recorded routes on `bus`”, and the two
routes name `check_token`. An answer never gives a status, never closes a finding and never
makes an entry Protected. An offline scan sends nothing and shows the rows as 07 does.

**The path to a card is built here** (owner, 2026-12-22: “No routes until 08”). In
[07](07-middleware-report.md#2-invariants-and-cross-branch-contract) no registration gives an entry to a
card. This step builds the path from a placed registration to the card of a function, in both readers:

- The row first has to say which function its line proves to run. That comes from a closed list of three
  shapes: a function named or written in the registering call, a call in that place that returns exactly
  one function, and a Python mark on the handler. Any other form is null, the default.
- Null gives no entry to a card: the problem stays at its own entry, routes not established.
- With one of the three shapes and a placement that names its entries, these entries count for that
  function's card, marked with their source and apart from the entries that tracing finds.
- A wrong route is an error, a missing one is not. The programs of the review passes of 07 are test cases.

This needs a saved fact and a change of the saved rule, so section 2 is refined before the first code.

**The paid probe of 2026-12-21** asked this question, outside the scanner, on rows of the
pinned applications in three languages. In its second round (60 rows) every one of the 16 rows
that the model said run before or after the handler did, and no row was placed beside a route
that does not run for it. Its third round asked every untied row of the build of 06 (133 rows):
at the floor of 0.6 on both answers, 11 of 12 placed rows were right, each with the right
group, and 1 of 106 rows not for requests was placed: a listener in a test harness. The probe
added the answer `called_inside_handlers` and set the bar: a row is placed beside a route only
when `runs` is `before_the_handler` or `after_the_handler` at a confidence of at least 0.6 and
`reach` names its entries at a confidence of at least 0.6. Rows in files of tests are not asked.

### Review model

One upper layer, stacked on 07 in the same lane: `report-registrations` (06), then
`report-middleware` (07), then `report-registration-question` (08). Target the immediate parent
while open and `stage` after it lands. It is the only step of the three that adds a model
request, so it is reviewed alone, with its paid check. **What lands where.** 07 owns the
closed values of a placement in rule 5 (`called_inside_handlers` included), the words and the cards
by tracing. 08 owns the asking: the candidates, the budget, the groups offered, the request, the
floor and the writing of the placement, and the accounting of the new purpose. It also owns every
use of a placement: the count of a chosen group, the route lists of settled rows and the path to a card.
The owner merges 06, 07 and 08 in that order. 07 may land before the paid check of 08 passes;
the refresh of the published samples ([352 PR 3](352-current-reports-only.md#pr-3--listed-specified-later))
waits for 08. Use the assigned sibling worktree for the whole lane. See
[branch ownership](README.md#pull-requests) for bases, estimates and propagation rules.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) and [performance](00-performance.md#7-test-strategy).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [06-middleware](06-middleware.md#4-decisions) as built (the Owner bar, the
measurement listing of section 7 and the change log) and
[07 sections 2 and 4](07-middleware-report.md#2-invariants-and-cross-branch-contract): which
entries a card has, what a route record lists, the placement table and the wording table.
Read [requests to the decision model](../../standards/decision-model-requests.md),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md), the
[decision-model user guide](../../../docs/scan/decision-models.md) and
[credentials and live model calls](../../../AGENTS.md#credentials-and-live-model-calls).
Read [registered functions](design.md#24-registered-functions) for `placement`.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold
and strategy. **Every existing model request keeps its exact bytes.** The new request has
its own purpose and is counted apart. No new finding or status. A home changes only when an
answer settles entries that raise the entries of a function to two or more, by the path of
section 0.

**The answer has its field already.** It is written into the row's `placement`,
with the source `model`, as [design 2.4](design.md#24-registered-functions) defines it: the
field, its `group` and the source `model` exist since 06, and the value
`called_inside_handlers` since 07. `placement` is no input of the `reg:v1:` ID, so every ID is
the same in an offline and a judged scan. The function that a line proves to run (section 0) is the one
new saved fact. No change to access facts or to the question about function entries.

**The one manifest change.** The run accounting gets the phase `registration` and its two counts,
`registration_attempts` and `registration_requests`, beside the phase `discovery`, in both readers
of the run manifest. [Rule 1](README.md#rules-for-every-implementation) names this step as an
exception that adds one request purpose; the accounting is closed by phase, so the purpose needs
the phase. Nothing else in `scan-run.json` changes.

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
The question, its options and the labels of its groups name kinds of entry, objects and
folders, never a framework, library or provider.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
Paths below are relative to the repository root. `A` means `scan/internal/analysis`, `R`
means `scan/internal/report`, `C` means `agent/internal/codescan`. Change the listed paths and
the unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `scan/internal/judge/{registration_question,registration_question_test}.go` | Candidates, budget and order, the groups offered, the request, the answer, the floor and the placement written into the row. |
| N | `scan/internal/guidelines/{registration.go,registration.md,registration_test.go}` | The fixed question text and options, with a version. |
| M | `scan/internal/judge/{bundle,accounting}.go` | Send and count the new purpose. Existing purposes untouched. |
| M | `A/{judgment,judgment_test}.go`, `docs/scan/schema/zazzles.scan.run.v1.schema.json`, `C/{wire_judgment,coverage_policy}.go` and their tests | The phase `registration` and its two counts in both readers of the run manifest. |
| M | `scan/internal/pipeline/pipeline.go` | A judged scan asks after the existing questions and before the report is prepared, with the file kinds of the collection for the rule on files of tests; the homes of rule 5 are then computed from the written placements. |
| N | `scan/cli/registration_question_test.go` | Stub journeys and request parity, and the saved card, both readers and SARIF after an answer that moves a home. |
| M | `agent/cli/scan_packet_v2_test.go` | The packet after stub answers equals the report. |
| M | `docs/scan/{interpreting-results,decision-models,running-scans}.md`, `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/shared-code.md` | What a model answer on a row means, what it costs and what is not asked. |
| M | `docs/scan/detection-capabilities.md`, `docs/scan/analysis/node-inputs.md`, `docs/scan/{python-support,php-support}.md` | 08.U: a hook on a server object, a provider list and a settings list can be placed in a judged scan. |

**Excluded** · No question about what a function checks. No status from an answer. No row
for a value from a package. No change to an existing request. No retry or fallback beyond
the existing transport rules. No change to the words of 07. No change to the rule that tells a
file of tests. No answer kept across scans. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **What is asked.** A saved row of rule 4, after the selection and the budgets of 06, is a
  candidate by this table and no other rule.

  | Row | Asked | Why |
  | --- | --- | --- |
  | Tied by the same object (`object_tie` not `none`), without a placement from an existing reader | Yes | The object proves registration, not running: a start callback or a catch-all handler is registered the same way (decision D-B of the 06 revision). Only an answer puts it beside a route |
  | Untied, with an object or a full name in text | Yes, when a group can be offered | The code ties it to no entry; the model may settle the group it runs for |
  | Tied only by its `entry_ids` (`object_tie` `none`) | No | The route's own line or a reader's record proves the tie, and the count is exact |
  | With a placement from an existing reader | No | The reader already knows the order |
  | Its site or its definition in a file of tests, or in a file that the project's own configuration leaves out | No | A test harness is not the deployed application. The rule is the one that exists: the two kinds of file that the collection of value uses already keeps for `FilesHidingUsesOf`, each language by its own existing rule. No new name or folder (decision D-E) |
  | Untied, with no group to offer | No | There is nothing to choose; 07 shows its count |
  | A line counted without a positive sign (`untied_without_object`) | Not in this build | The owner decides: [section 10](#10-open-questions) |

- **Budget and order.** At most 64 requests of this purpose for one scan, a starting value that
  the free count of section 7 sets. The candidates are asked in this order: first the rows whose
  definition holds a problem (a use whose sink lies in its span), because the answer can move a
  home; then the other rows tied by the same object, because the answer decides the route lists;
  then the other untied rows. Inside each, the order of the budgets of 06: rows with an object,
  then full names in text, each in source order. A row past the budget is not asked and reads as
  in an offline scan. The number of rows not asked, by reason, is in the measurement listing of
  06 and in the pull request, never in the report.
- **One request for one distinct body.** Two rows whose requests are byte for byte equal are
  asked once in a scan, and the one answer is written to both. No answer is kept from one scan
  for another: a rescan asks again. A request over the existing size limit is not sent, and its
  row reads as offline.
- **One request for one line.** The request carries the hand-over line with its statement,
  the line that creates the object when it is in the same file, at most eight registration
  lines of tied entries with the number of those cut, the lines that hand the object to
  another object, the import lines that the collector already attaches, the head of the
  function up to the existing size limit, the groups below, and each limit of the row in words.
  Nothing else. Source text is marked as data, never as instructions. The kind of each entry is
  stated in neutral words: route, resolver, service method, queue handler, function entry.
- **Groups of entries from saved facts.** Go does not decide which entries a function reaches.
  The request lists groups of recorded entries, and the closed answer picks one of them or none.
  Each group holds entries of one kind and comes from saved facts only:
  1. **The row's object**: the entries on the object the row is handed to and on objects
     handed to it through saved `handed_to` links, followed to the end, each object once. For
     `publicScope` this is the server object, which holds no entry.
  2. **Objects that entry lines name**: for each other object named by the registration
     lines of entries in files of the row's own folder, the entries on that object.
  3. **Folders**: the entries in the row's folder and in each folder above it, up to the
     scan root. A package is one of these folders. Go reads no manifest for it.

  A group holds no browser entry: code in the browser runs for no request. An empty group is
  not listed. A group with the same entries as one already listed, or as the row's own ties, is
  not listed again. The label and the saved `path` of a folder group are the deepest folder that
  holds all its entries. For a function entry's row no group of function entries is listed: two
  function entries are never counted behind each other. At most 12 groups, in the order above
  and nearest folder first, with the number cut stated. Each group is shown with its number,
  label, kind and total, and across all groups at most eight entry registration lines: the
  first of each group in list order, then in source order. The groups use no `applications` row
  of [01](01-app-wide-settings.md): a row of a scan without a proven application root is asked
  like any other. The saved group is `{"by","object_id","path","kind"}`
  ([design 2.4](design.md#24-registered-functions)); both readers count its members from it
  ([07.14](07-middleware-report.md#6-acceptance-criteria)) and never need the list that was offered.
- **The closed question.** Its text and options are fixed in `scan/internal/guidelines/` with a
  version, which the run records with the other question versions. The starting text is the
  second round of the probe. `runs` has six options:

  | Option | Meaning given in the request |
  | --- | --- |
  | `before_the_handler` | The code it is handed to runs it for every request of the entries, before their handler, or wraps the handler |
  | `after_the_handler` | The same, after their handler, on the answer or on an error from the handler |
  | `called_inside_handlers` | It runs during some requests only when code inside a handler, a template or a data model calls it, not before or after every request of the entries |
  | `is_the_handler` | The function is itself the handler of an entry |
  | `not_for_requests` | It runs at start-up or shutdown, from the command line, in tests or in a browser, or it only declares a type, a schema or a setting |
  | `cannot_tell` | The lines do not show whether or when it runs for requests |

  `reach` is `these_entries` (exactly the entries tied to the line, offered to a row tied by the
  same object only), the number of one listed group (`group_1`, `group_2`, …), or `cannot_tell`.
  No sentence argues for caution, and safe outcomes are options of their own.
- **The floor, and what is saved.** The floor is 0.6 on each key, the bar the owner set from
  the probe; it replaces the general confidence floor for this question. An answer below it
  saves `cannot_tell` for that key. A group number that was not listed, `these_entries` for an
  untied row and a malformed answer save `cannot_tell`. The row's `placement` becomes
  `{"source":"model","runs":…,"reach":…,"group":…,"order":null}`, `group` set only for a chosen
  group. Confidences are not saved. A request that fails after the transport's own retries
  leaves `placement` null: the row reads as offline, and the accounting records the failure.
  The scanner then computes the homes and the cards from the entries that tracing finds and the
  path of section 0, before the report is prepared.
- **What an answer changes.** The row's words, whether it stands beside a route, the entries
  behind it, whether its definition is a card and whether it is folded. The words are those of
  the [wording table of 07](07-middleware-report.md#4-decisions).

  | Saved `runs` | Saved `reach` | Beside a route | Entries added to the card of the function that the line proves to run (source `model`) |
  | --- | --- | --- | --- |
  | `before_the_handler` or `after_the_handler` | `these_entries` | Yes, each entry tied by the same object | The entries of its object that `object_tie` names |
  | The same | A group | Yes, each member | The group's members, less the row's own function entry |
  | The same | `cannot_tell` | No | None |
  | `called_inside_handlers`, `is_the_handler` or `cannot_tell` | Any | No | None |
  | `not_for_requests` | Any | No, and folded on its object | None |

  A chosen group or a settled object can raise the entries behind an operation inside the
  definition to two or more; its home, and so its `repair_order` item, then moves from the entry
  to the card of its function, as for `publicScope`. The Agent derives all of this from the saved
  placement and rows itself, as the report does. Settled entries expand the verification scope
  only. Follow [350 impact](350-repair-impact.md#sequence-repairs-by-impact) using evidenced entries.
- **The bar for the route lists** (owner, 2026-12-21, from the probe). A row stands beside a
  route only with `before_the_handler` or `after_the_handler` at a confidence of at least 0.6 and
  a reach that names the route at a confidence of at least 0.6. Every other answer keeps the row
  off the route lists; 07 shows it at most as a count on its object. Precision comes first: a row
  beside a route that does not run for it is the costly error; a missed row stays a count.
- **Limits are kept.** A row with `lines_left_out`, `conditional` or `object_unresolved`
  is asked with that limit stated, and 07 shows its answer with the limit beside it.
- **No answer protects.** `before_the_handler` on a function named like a login check does
  not make any entry authenticated. What the function checks is a different question, for
  the operation and its claim, and is not asked here.
- **Cost is visible.** The run accounting counts these requests apart, in the phase
  `registration`. Its attempts carry a request digest and no use ID, as those of `discovery`
  do. Both readers of the run manifest accept the phase; the Agent reconciles it by count: the
  completed requests of the phase are at most the saved rows with a model placement, and a
  report with no such row has no attempt of the phase. If the Agent's reconciliation needs to know which row a request
  belongs to, stop: that needs a saved field, which the owner decides. The guide gives the
  measured share of a scan.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Paid requests need the owner's word for this check, use `gemini` with `gemini-decision-1`
unless the owner names another, and are counted before they are sent. Only publish a draft
with owner permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the pass rules, the paid check and its count, local log and final commands |
| Labeller, before any request | Hand labels for every candidate row of the check, from the source alone |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a
changed byte in an existing request, a saved field beyond section 0, a
failed pass rule, three consecutive failures of the same test or contract drift. Record the
issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 08.1 | Candidates are exactly those of section 4 on the fixtures: a row tied by the same object and an untied row with a group are asked; a row tied only by its `entry_ids`, a row with a reader's placement, a package value, an untied row with no group and a row whose site or definition lies in a file of tests (each language's existing rule) send nothing. The order of section 4 holds, and the 65th candidate is not asked. A report with no `applications` row asks its rows with their groups. The groups of a row are those of section 4: one kind each, no browser entry, no empty or repeated group, none equal to the row's ties, no group of function entries for a function entry's row, at most 12 with the cut stated, at most eight entry lines. | `TestRegistrationCandidates` |
| 08.2 | With the local stub each answer pair gives exactly its saved `placement`: each `runs` and `reach` at 0.6 and above, each key just below 0.6 saved as `cannot_tell`, a group number not listed, `these_entries` on an untied row and a malformed answer saved as `cannot_tell`, a failed request saved as no placement. The report and the text then give the words of 07 for each. No status or finding differs from the offline scan. A home differs only where settled entries raise the entries of a function to two or more. | `TestRegistrationAnswers` |
| 08.3 | Every existing request body is byte for byte the pinned one. The new requests are counted under their own phase. Two rows with equal request bodies send one request and both get its answer. | `TestRegistrationQuestionParity` |
| 08.4 | An offline scan and a scan with a judge that is not asked give the rows, words and homes of 07 unchanged, and every `reg:v1:` ID equals that of the judged scan. | `TestRegistrationQuestionOff` |
| 08.5 | The paid check of section 7 passed, with its count of requests and its table in the pull request. | Paid check record |
| 08.6 | The held-out result passed under the rule of the held-out check, or the pull request says “held out: failed” or “not held out”. Neither of the two is a pass: acceptance then needs the owner's recorded word. | [Held-out check](00-performance.md#held-out-check) |
| 08.7 | After stub answers for a row tied by the same object, an untied row, an untied function entry's row and a report with no `applications` row, the packet's `registration_ids` of the entries, `repair_order`, and the total and its source that this step adds to a registered function, equal the report's on the same input. When an answer raises the entries of a function to two or more, the home and the `repair_order` item of its records move from the entry to the card of its function in both. Verify one problem, no duplicate work, and no increase in `impact_entries` from settled entries alone. | `TestPacketV2RegistrationAnswers` |
| 08.8 | After an answer that raises the entries of a function to two or more (`publicScope` with the group of its folder, and a flawed function tied by the same object with `these_entries`), the judged scan saves the card with its `places` row and names the source of each entry. A row whose line has none of the three shapes of section 0 gives no entry to a card, whatever the answer says. Both readers accept the report and reject it with the placement removed. SARIF has the card result with the union in its message and the earlier local key in `scan.previousProblemKeys`. | `TestRegistrationAnswerSavesCard` (`scan/cli/registration_question_test.go`) |
| 08.9 | The run manifest of a judged scan has the phase `registration` with its two counts; both readers of the run manifest accept it, and refuse counts that do not match the attempts of the phase and more completed requests of the phase than saved rows with a model placement. A scan without these requests has both counts at 0. | `TestRegistrationAccounting` (`A/judgment_test.go`), the Agent's run manifest tests |
| 08.D | A reader can tell a model answer from a fact and knows that it protects nothing. | [User guide walkthrough](README.md#user-guide-walkthrough) 08 |
| 08.U | The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table and the language pages say, per language, that a hook on a server object, a provider list and a settings list can be placed beside routes in a judged scan, with the bar, and stay counts offline. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| 08.P | Requests, input tokens, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 08.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Count first, at no cost

Before any code of this step, count the candidates of section 4 on each application of the
[free counts](README.md#rules-for-steps-10-to-13) from the rule 5 reports of 07 and the
measurement listing of 06: rows tied by the same object, untied rows, and of them the rows whose
definition holds a problem, each apart; rows of function entries apart; rows not asked because
they lie in files of tests apart. **Pass rule, written before the count:** the budget of 64
holds on every application, and on each application whose judged scan sends 100 or more requests
today, the requests of this purpose are at most a quarter of them. The other applications are
reported. Above that, lower the budget and report it. The probe asked 122 untied rows of the
build of 06 across the 15 applications; the rows tied by the same object are not yet counted.

### First evidence: the probe of 2026-12-21

The probe asked the question of section 4 outside the scanner, with groups built by the rule of
section 4 from the listing of 06, `gemini` with `gemini-decision-1`, 271 requests and about
305,000 input tokens in three rounds, no retry and no failure. Its truth was written from the
hand inventory and the analyst's classes before each round. It is evidence for the design, not
the paid check: the paid check runs the built code.

| Round | Rows | What changed | Placed beside a route | Right | False | Rows not for requests placed |
| --- | ---: | --- | ---: | ---: | ---: | ---: |
| 1 | 60 | The five `runs` options of the first contract | 15 at floor 0 | 13, and 1 a correct subset | 1 at floor 0, a template global that runs inside handlers (0.36); none at 0.5 or more | 0 of 38 |
| 2 | 60 | `called_inside_handlers` added | 12 at floor 0.6 | 11, and 1 a correct subset | 0 | 0 of 38 |
| 3 | 133 | Every untied row of the build of 06, the 10 tied rows classed not for requests and the catch-all handler | 12 at floor 0.6 | 11 | 1, a request listener in a test harness | 1 of 106 |

In round 3 every row that runs around the handlers (18) was answered before or after the handler;
11 of the 17 that a group could place were placed at the floor, and the others fell below it on
reach or runs, among them four names of a settings list. No row that runs only inside handlers,
no websocket handler, no catch-all handler and no row of code-fix data, an ORM, the browser, a
migration or a script was placed. Five of six repeats with one neutral sentence added gave the
same answers; the sixth, the catch-all handler, moved between two answers below the floor. At a
floor of 0.7 the false placement goes, and one right row with it.

### The paid check

**The pass rule, written before any request.**

1. **Labels first.** A labeller writes `runs` and `reach`, and the entries the row runs for,
   for every candidate row of the check from the source, before a request is sent. The labels
   are not changed afterwards.
2. **Right where it matters.** Of the rows labelled before or after the handler, at least nine
   of ten get a before or after answer, at any confidence. None of them gets `not_for_requests`.
3. **No invented coverage.** No row labelled `not_for_requests`, `called_inside_handlers` or
   `is_the_handler` is placed beside a route. One such row fails the rule: it would count
   entries behind a function that never runs for them.
4. **No over-count.** For every placed row, the entries it is placed beside are among its
   labelled entries. One row above fails the rule.
5. **Placed often enough.** Of the rows labelled before or after whose labelled entries are an
   offered group or the row's own ties, at least half are placed. A missed row stays a count.
6. **Unknown frameworks.** On the three blind fixtures of 06 every answer equals its label
   or is `cannot_tell`.
7. **Handlers stay handlers, hooks are counted.** The rows of `listOrders` and `pay` in the G1
   fixture of [06](06-middleware.md#7-test-strategy) are not placed. `publicScope` in the NestJS
   development application is placed with the group of the gateway's folder.
8. **Nothing else moves.** No existing request, status or finding differs from the run without
   the question.
9. **Cost.** At most 200 requests of this purpose for the whole check, a proposal and no
   authorization. Report the number sent, the input tokens, the time and the share of each scan.
   The other requests of the judged scans are counted apart.

The check uses the applications of the [06 inventory](06-middleware.md#7-test-strategy) that
have candidates, the three blind fixtures and G1. Rows that must be right include the function
handed to the server object of the NestJS development application, the two resolvers of G1, the
names in the list of strings of the Django sample, and as controls a start callback, a catch-all
handler on the server object, a receiver of a data signal and, when one is asked, a listener in
a file of tests. A failed point means the step is not merged. The facts of 07 stay.

**User guide walkthrough 08.** In the results guide show one row before and after the
answer, the words “model answer”, and why the entry is still not protected.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Use the local HTTP stub for every automated test. Pin the request bodies of the parent by
use ID before the first change, as in every step.

**Use and cost** · Requests for each application, bytes and input tokens for each request,
added scan time, answers below the floor, rows not asked by reason. Use
`go test ./scan/internal/judge ./scan/internal/guidelines ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

**Base.** `report-registration-question` starts on `report-middleware` after the last step of
[07 section 8](07-middleware-report.md#8-tdd-entry-point-and-prescriptive-execution-sequence):
both readers accept the placements that this step writes, and no card uses them yet.

1. Count the candidates. Check the free pass rule. Pin the parent's request bodies.
2. Fail `TestRegistrationCandidates` and `TestRegistrationQuestionParity`.
3. Build the request, the answer, the floor and the placement with the stub. Compute the homes
   from the written placements. Add the accounting phase in both readers of the run manifest.
4. Write the labels. State the count. With the owner's word, run the paid check once.
5. Update the guides. Run parity, performance and the held-out check.

**Starting shapes** · The judge reads the rule 4 rows of the report after the existing
questions, sends the candidates and writes placements before the report is prepared. Internal
names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] The free count and the paid check passed and are recorded, with the owner's word for the paid check.
- [ ] Public guidance ships with this change. The walkthrough in 08.D matches actual output.
- [ ] Every section 6 row has passing evidence. Existing request bytes are unchanged.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- **Are the lines counted without a positive sign asked too? The owner decides** (the held-out
  check of 06, 2026-12-22). The held-out application of 06 failed: of its 38 registrations by
  hand, 3 were saved rows and 28 were found as saved rows or as counted lines. Most of the
  others were counted, not saved, because their receiver is no object of the project (`$this`,
  a parameter, the result of a call, a package name). Two shapes, both valid:

  | | A · Ask counted lines too, within the budget | B · Ask saved rows only (this contract as written) |
  | --- | --- | --- |
  | What is asked | After the saved rows of section 4, the counted lines, kept in memory during a judged scan, in source order, within the same budget and the same rule on files of tests | The saved rows of section 4 |
  | What is saved | A counted line whose answer places it (before or after at the floor, with a reach) is saved as an untied row with its `placement`, and leaves `untied_without_object`. Every other line stays a count | Nothing new |
  | Offline scan | Unchanged | Unchanged |
  | What changes in 06 | The collection keeps the counted lines with their lines and groups for the judge; the saved rows of a judged scan then depend on answers. The budgets and counts of rule 4 say so | Nothing |
  | Cost | More requests per scan, bounded by the budget; the probe answered such a row (a guard in a provider list) at 0.97 on both answers | As measured |
  | Gain | Registrations in a framework that no reader knows, whose receiver is no object of the project, can be placed: the cause of most misses of the held-out check | None beyond the saved rows |
  | Held-out | A new held-out application is pinned for 08, as the one of 06 has been seen | The same is recommended |

  The lead recommends A. The fix of the PHP route reader that the held-out check also found is
  a separate small pull request in either shape.
- **A file of tests that the existing rule does not know.** The one false placement of the probe
  was a listener in a folder named `testing`, which the existing rule of JavaScript does not take
  as a folder of tests. This step does not change that rule. If the paid check fails only on such
  a row, the owner chooses: a floor of 0.7 for this question (in the probe one right row fewer),
  or a change to the existing rule of files of tests, in its own pull request, for every reader.
- **Reach on a settings list.** Four of the eight names of a settings list were answered right
  but below the floor on reach. A neutral hint in the request might raise it. It is tried only on
  the owner's word, measured against the labels, and it names no framework.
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
Lead only 08 in the assigned sibling checkout at its root on report-registration-question,
stacked on report-middleware. Read AGENTS.md,
.zazz/specifications/report-shared-code-middleware/08-registration-question.md, the linked
prerequisites in section 1 and the full local report-shared-code-middleware series log.
Confirm path, branch, parent, standards and scope before editing. Copy "How far to trace" from section 2 into every brief of an agent
that changes or reviews the question. Start with section 8: the free count and its pass rule.
Use the local stub for all tests. Write the labels and the paid pass rule before any paid
request, state the number of requests, and send them only with the owner's word, once, with
gemini and gemini-decision-1. Verify every criterion on the combined tip. Dispatch a fresh,
explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row. Check that no existing request
changed, that no answer gives a status, that no entry reaches a card from a row whose function is
null, and that no framework is named in Go or in the question. Return PASS or FAIL with evidence per
row. Change nothing.”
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

2026-12-22 · Spec refresh against the built 06 and the refreshed 07 (owner decisions of 2026-12-21, decisions D-A, D-B
and D-E of the 06 revision, the paid probe in three rounds, the held-out check of 06) · The step is stacked on 07 in one
lane and no longer optional (header, sections 0 and 1). 07 owns every reading of a placement; this step only asks and
writes, adds no saved field, value or rule, and changes no reading code (sections 2, 3 and 4). Asked: rows tied only by the
same object, which only an answer can put beside a route, and untied rows with a group; not asked: rows tied by `entry_ids`,
rows with a reader's placement, rows in files of tests by the existing rule, untied rows without a group; lines counted
without a positive sign are an owner decision (section 10, shapes A and B). The question has `called_inside_handlers` and
the meanings of the probe's second round; the floor is 0.6 on each key and an answer below it saves `cannot_tell`; groups
hold no browser entry and none equal to the row's ties. A budget of 64 requests per scan in a stated order, one request per
distinct body and no answer kept across scans. The run accounting gets the phase `registration` with its two counts, the one
manifest change. Section 6: 08.1 to 08.8 follow, 08.9 (accounting) and 08.U are new. Section 7 records the probe as first
evidence and rewrites the paid check precision first, with a cap of 200 requests of this purpose. `publicScope` is checked
against the group of the gateway's folder, not 140 routes. Section 10 holds the counted-lines decision, the test harness
fork and the reach hint.

2026-12-22 · Owner: “No routes until 08” · [07](07-middleware-report.md) no longer reads a placement for a card, and the
path from a registration to a card is gone from both readers. Sections 0, 1, 2, 3, 4 and 6: this step builds that path,
from the closed list of three shapes with null as the default, and owns every use of a placement. The earlier notes that
say 07 owns the reading describe the plan of their date.
