# Code Scan and mixed work

Finish [step 0](prepare-text.md) before the first scan and before you open a report.
Then read `.zazzles/standards/project-preferences.md` first. Code Scan repairs
require a separate handoff. Preserve the original fingerprint,
rule, source span, revision, affected callers, analyzer coverage and reproduction.
Plan focused behavior tests with a failing control. Check that
[your permission](../SKILL.md) covers source edits, and get an independent design review. An authorized verifier must rescan the exact
integrated revision, confirm coverage and check regressions. Missing analyzers or
excluded files keep the finding open.

## Select work from Scan evidence

When the target has a Code Scan remediation plan in `.zazzles/plans/scan/`, start with
[Code Scan remediation plan](scan-plan.md) to pick the phase, write the specification
pull request, wait for the owner's yes, and record progress with
`remediate scan-plan set`. Use the evidence rules below for reading packets, triaging
Review items, and proving repairs.

Keep the validated native report, independent job record and unmodified
`scan-inspect` output together. Pin their hashes before evaluation. For a
repair, require a bound item with `action` set to `repair`, or an eligible
investigation item that triage found needs a change, and permission for the
change. Check holds before editing. Before selecting work,
[triage eligible investigation items](#triage-investigation-items).
Keep the other investigation items open until fresh Scan evidence
supports a repair or makes them eligible. Preserve excluded callers and
protected controls. A project standard guides implementation once the
finding exists. It cannot add work to the scan.

In combined work, also take the Audit report and the dependency report. For each
[required follow-up](behavior.md#required-follow-up), and with permission for
source edits, make the dev team's part, the change in the code. Give it a draft
of its own with a test that fails before. The dev team reviews it. The owner's
part stays open. Do not start a
[replacement that was left out](substitution.md#choose-the-replacement): it stays open for
the dev team. A follow-up is no Scan item: keep it out of the Scan work list
and its counts, and report it on its own. Use the two reports only for the
follow-ups. They decide nothing about a Scan item.

### Plan and select

1. List every home with `scan-index`, schema `zazzles.agent.scan-index/v1`,
   `capture` and `kinds: ["card","route","setting"]`: settings groups,
   shared places and the routes with problems of their own. Read every page
   before planning. Each page holds up to 256 lines. Repeat `scan-index`
   with the same `capture` and `kinds`, passing `next_cursor` as `cursor`
   until `next_cursor` is null. Check that you read `lines_total` lines and
   that the ranks run from 1 without a gap. A report with
   `cards_recorded: false` still lists every route.
2. The lines are in repair order over the whole report. `repair_rank` is
   the place in that order, `worst` the top result, `impact_entries` the
   distinct entries affected at that priority (null when there is no
   repair work or the reach is not recorded, never zero) and
   `entries_total` the callers to verify. The order helps to plan; it
   decides and closes nothing. Do not score items yourself; a new capture
   needs a new index.
3. Work the lowest rank inside your selection that is not held. Keep every
   other item pending. Report ranks outside the selection as skipped, never
   as done. A held item stays pending while the next one proceeds.
4. Take the item's work IDs: a card by `card_ids`, paged until
   `next_cursor` is null; a route's or a setting's `work_ids` in sorted
   batches of at most 256. Request `scan-packet` with the schema
   `zazzles.agent.scan-packet/v2` and the same `capture`. Use v2 by
   default. Use v1 when the tool refuses v2, for a tool that reads v1, or
   to compare with an earlier v1 packet.
5. Save each response. Read `repair_order` from the files and check rank,
   `worst` and `impact_entries` against the index. Do not plan from a saved
   packet that has no `impact_entries` or that disagrees with the index:
   request it again from the same capture and never guess a rank. If it
   still disagrees, read the index again. Each work ID of the intake must
   stand in exactly one row; if one does not, the inventory is incomplete:
   read the index again and resume.

Select by work ID. Save the response and read it with `jq`; never load the
packet of a whole card into your context. `card_ids` comes in pages: repeat
the request with `next_cursor` as `cursor` until it is null. Each work ID is
in one `repair_order` row, and each is still repaired, checked and recorded
alone.

Give the implementer the `scan-packet` output for the selected `work_id`
values, `.zazzles/standards/project-preferences.md`, the applicable project
rules and ordinary behavior tests. Hand over the output as a saved file, by
its path and with the [reading rule](#read-packet-v2), never as pasted text. The
packet is the scanner hand-off and adds no work. A hold's `to_verify` text
names evidence for the operator to obtain and is not proof.
`same_operation` lists only callers the saved report has a use for. A sink
without a byte range or a file digest, such as a setting without a range, is
no operation: its `same_operation` is empty and its packet v2 `site` is null.
Keep lists of planted flaws and earlier solutions out of planning, design and
implementation. If an implementer has read one, set the attempt aside and restart in a
fresh context.

## Read the packet

- **`coverage_incomplete`** in `holds` or `blockers` means the scanner did
  not cover all the code this item depends on. Record it with your result.
  Recovering coverage is the operator's work. The hold stays in force for
  verification.
- **`group`**, **`same_operation`** and **`shared_places`** share code, not
  a repair. Members can need different repairs, or none. Read and prove
  each caller separately. When an item lists `shared_places`, open the
  [shared-code guide](shared-code.md) before changing the place.
- **`linked`** items are independent claims on the same operation, as on
  one handler. They can depend on each other: a repair of one can change
  the value, filter or result another sees. Plan them together, change them
  in order and rerun every linked item's tests after each change.
- **`model_answers`** shows what the model answered and how sure it was.
  Use it to decide what to check first and how hard to look. A low value
  does not make code safe and a high value does not prove a weakness. Never skip, close or rank
  down an item because of it. When `status_from_assessment` is false, a
  scanner rule set the status and the answers did not.

### Read the model's answers

Each `model_answers` row is one answer the decision model gave:

```json
{ "question": "request_control", "answer": "operator",
  "meaning": "Yes: a JSON object or array such as {\"$ne\": \"\"} arrives where a compared value is expected, or the request supplies a top-level key or a whole filter, stage, pipeline or command.",
  "probability": 0.44, "confidence": 0.23,
  "runner_up": { "answer": "data_only",
    "meaning": "No: on every path each request value arrives only as a compared primitive value, an operand of $eq, $in or $literal, a number, one complete literal, escaped or filtered text, or one of the alternatives the code lists.",
    "probability": 0.41 } }
```

Read it as: the model answered `operator`, the provider reported 0.44 for
that answer and 0.41 for the next choice `data_only`, so it was a close
call, and the provider's separate confidence figure was 0.23.

- **`probability`** against **`runner_up.probability`**: a small gap means
  a close call between those answers. Read the code the question is
  about before you rely on either.
- **`confidence`** is the provider's separate figure for how sure the model
  was. Never compare it with the runner-up's probability.
- **null** in a row's `probability`, `confidence` or `runner_up` means the
  provider did not report the value. It is not zero.
- **An empty `model_answers`** means there is no model answer to show. It
  says nothing about whether the code is safe.
- **`status_from_assessment: false`** means a scanner rule set the status.
  The answers did not.
- **`model_answers_from`** with `path_group` means the rows show the
  answers for one group of paths, while the status covers every group.
  Check the other paths in the code yourself.
- **What a question asks.** A row's `meaning` says what the model claimed
  by its answer, and `runner_up.meaning` what the next choice would have
  claimed. `answer_meanings.questions`, under the item's
  `question_version` and the row's `question`, gives the question in one
  short sentence. `general_form: true` means the scanner can add
  record-specific text to this question, such as a declared requirement;
  `asks` is its general form.
- **A meaning is a claim, not proof.** It is the model's reading of the
  evidence it was sent and it never closes an item. Each item repeats this
  in `model_answers_note`, so it holds when you read one item on its own. "No: on every path"
  is what the model answered, not a finding about the code. Check it
  against the code the evidence cites.
- **A null `meaning`**, or a question missing from `answer_meanings`, means
  this tool has no text for that version or answer, as for a report of an
  older or newer scanner. Read the answer from `finding.use_protection`
  and the cited code. When that does not make it clear, record an open
  question instead of guessing.

## Read packet v2

A v2 response for one record is mostly context and usually larger than v1.
Save it to a file. Read `packets` first, then only the rows that the item
names: its entry, its locations, and the callers of its place when you plan
the repair.

```sh
jq '. as $r | .packets[] | . as $p | {
  item: ($p | .holds |= map(.triggers |= map($r.hold_triggers[.]))),
  entry: ($r.entries[] | select(.id == $p.entry_id)),
  locations: ([$p.evidence[].location, $p.blockers[].at, $p.operation.location,
    $p.caller.definition, $p.caller.registration] | map(values) | unique
    | map({key: tostring, value: $r.locations[.]}) | from_entries)}' packet.json
```

- **`packets`** is the selected work. Every other table is context and
  assigns nothing. `members` says which records are `selected`.
- **Positions.** `location`, `definition`, `registration` and `at` are
  positions in `locations`; `linked`, `members` and `other_members` are
  positions in `members`; `site` and `group.roster` are positions in `sites`
  and `groups`. A hold names its triggers by position in `hold_triggers`,
  where each trigger stands once, whole; the command above resolves them.
  An item's own row is also in its site: leave it out when you read the
  others. An item's or a member's `entry_id` names a row of
  `entries`. An entry of a place without a record there, and an ID in
  `siblings_without`, can have no row: find its route by that `id` in the
  `entries` records of `findings.json`.
- **`context_complete: false`** means that the response leaves out a row of
  some list. The list's `…_omitted` count says how many. Get them by the list:
  - callers of a card (`cards`, its `places`): all pages of `card_ids`;
  - any other place, and `linked`: packet v1 for the same work ID;
  - `groups`: packet v1 for the representative, which lists its members;
  - `sites` and the item's `same_operation_omitted`: the `uses` of
    `findings.json` with the same `sink.span` file and byte range;
  - `functions[].other_members`: the `uses` with the same `function_id`;
  - entries of `applications` and `setting_groups`: `applications[].entry_ids`
    and `uses[].setting_scope.entry_ids` of `findings.json`;
  - `evidence_omitted`: the item's own `use_id` in `uses`.
- **`protection_answer`** is the answer of this record's own check, for its
  own claim: `protects`, `does_not_protect` or `not_judged`. When
  `answer_with_status` is true, say it only with the record's status and its
  reason or limit. It closes nothing.
- **`protections`** are lines recorded for an entry. Say “runs here”, never
  that the line protects or that a route is protected.
- **`home.kind: unknown`**, `cards_recorded: false` and null tables mean the
  report does not record the fact. They say nothing about the code.

## Triage investigation items

Code Scan surfaces potential vulnerabilities. Triage decides whether each
one needs a change. Decide eligibility from the saved Scan evidence only.
Run `scan-inspect --evidence` and join each item's `use_id` to its
`judgments` row. Triage needs that row. An item is eligible when all of
these hold:

- The item's `kind` and the row's `api_model_id` match an entry in the
  triage operation list below.
- The intake `binding` is `bound` and the item's `action` is `investigate`.
- Its `status` is `needs_review`, `needs_evidence` or `supported_potential`.
- Its `assessment_state` is `completed`. Its `judgments` row shows
  `completed`, or `reused` from a completed origin.

Triage operation list:

- Kind `nosql_query_candidate` with `api_model_id`
  `mongodb-document-query-v1`, a MongoDB document operation.
- Kind `nosql_query_candidate` with `api_model_id`
  `mongoose-model-query-v1`, a Mongoose model query.
- Kind `nosql_query_candidate` with `api_model_id`
  `mongoose-model-query-v2`, a Mongoose model query for a pinned version.
- Kind `nosql_query_candidate` with `api_model_id`
  `mongoose-path-id-objectid-v1`, a Mongoose `findById` of an Express route parameter.
- Kind `nosql_query_candidate` with `api_model_id`
  `mongoose-find-by-id-objectid-v1`, a Mongoose `findById` on a model with
  the default ObjectId `_id`.

This list is the only place that sets the scope. Product decisions dated
2026-12-14 limit triage to these operations. A later decision extends it by
adding an entry here. An item is eligible only when its kind and
`api_model_id` match one entry. The kind alone is not enough. The same kind
can name other operation contracts, such as an ORM filter object or a
MarsDB collection. Those items are not eligible. Neither is an item of
another kind, even when its judged Review completed, nor an item whose row
has a null `api_model_id`. Keep those open until fresh Scan evidence
supports a repair.

The assessment examined the item and did not establish protection. A
Review item is not probably safe: the scan could not settle it. The model
could not tell, the scanner did not follow code on the way, the answers
disagreed, an answer that the request can only supply a value was too weak
for Protected, or no answer was saved. For a judged item, its `blockers`
and `finding.use_protection` say which. An item with no saved answer has
`assessment_state` `not_run` or `failed`, and `finding.uncertainty` and
its `judgment` row's `outcome` and `reason` say why. A probability limit
exists only between Review and Protected, for MongoDB document and SQL
text operations. It never moves a finding to Review and sets no limit for
your own reading.

A false `execution_complete` means the judgment is partial. Verification
still treats it as inconclusive. For triage, record it as a limit and
make your own reading cover the paths the judgment did not examine.

Check `holds` and the item's `blockers` for its `work_id`, including
`coverage_incomplete`. Record each with the disposition. Holds stay in
force for verification.

An item whose assessment did not run is not eligible by default. This
covers `not_run`, `failed`, `evidence_gate`, `observation_only` and other
skip gates. Nothing has examined it yet. Keep it as an investigation.
To make it eligible, the operator resolves the recorded reason and runs
the eligible judgment within the grant. See
[Recheck the same operation](#recheck-the-same-operation).
Use the fresh capture for triage.

For each eligible item, read the caller and the code it reaches. Reach
one disposition and attach its proof:

- **`repaired`**. Apply the rules for repair items, including permission
  for the change. Write a behavior test
  that fails before and passes after. Make the smallest supported change.
  [Choose the repair](#choose-the-repair) and follow the
  [regression checklist](behavior.md).
- **`no_change`**. The code is already safe for the stated claim. Add a
  test that pins the protective behavior. Add a negative control showing
  that the test fails when the protection is removed. Write one paragraph
  explaining why, citing the protective lines. The reach answer is no.
- **`needs_owner`**. The answer depends on intended scope, ownership or
  business rules. The evidence and project standards do not state them.
  Record the question, also in the PR's
  [overview](behavior.md#start-with-the-overview). Do not guess.

For each caller, also answer the
[reach question](#check-what-a-plain-value-reaches) and record the answer
with the disposition.

Keep the original `work_id`, `status` and `action` in the triage record.
Triage never rewrites scanner evidence. It never turns an investigation
into a repair item. A `repaired` or `no_change` disposition is the agent's
claim. Every triaged item stays open in the work list, with the disposition
attached, until an independent disposition, independent verification and a
comparable rescan accept it. A scanner that still reports the item keeps it
open regardless. A missing report does not close it.

The isolation rules above still apply. Use only scan evidence, source,
project standards and ordinary behavior tests. Protected controls remain
regression controls. A missing finding or a zero count closes nothing.

## Choose the repair

In the private plan, map the affected operation and each caller to an
expected result, a control and a rollback. Keep unrelated changes separate.
For shared code or contract changes, follow the [refactor design](migration.md)
and return here for source verification. Use the [regression checklist](behavior.md)
before editing. Every item, repair or triage, ends with one of the
[triage dispositions](#triage-investigation-items): `repaired`, `no_change`
or `needs_owner`.

Open the card the packet names in `finding.strategy.cards`, or match the
pattern in the [strategy index](strategies/index.md). With more than one
caller, read the [shared-code guide](shared-code.md) first. For every item:

- Load the indexed project standard via the [settings guide](project-settings.md);
  starters: `.zazzles/standards/sensitive-data-logging.md`, `input-validation.md`,
  `query-binding.md`, `document-queries.md`, `text-output.md`. Where it would
  leave the weakness open, repair the weakness and record the conflict.
- For a new framework, use `zazzles-spec-builder` and record the choice in the
  project standard. In `source_only`, hold work requiring a new dependency
  until authorized and verified.
- Keep sensitive values out of evidence. Use benign fixtures.
- Keep independent proof for other operations. A test for one route cannot
  establish the behavior of a sibling.

### Check what a plain value reaches

For every item, repair and triage, ask for each caller whether a plain,
well-typed request value can still reach data or effects the route appears
meant to restrict, such as another user's records. Removing the injection
can leave this open.

- If it can, look for the intended limit in the project's own code before
  asking: another route on the same collection, table or resource that
  fixes the owner, a flag or the returned fields; a response shape that
  leaves a field out; a check on a sibling route. Cite it.
- The records entry of `.zazzles/standards/project-preferences.md` counts
  only as committed at the baseline revision. Apply a limit it states with
  its own failing test and cite it. When it allows more than the code, a
  comparable route or the stored data shows, or it changed in the same
  draft as the repair, it is contradictory evidence: keep the injection
  repair, the disposition is `needs_owner`, cite both. `Not decided` is no
  evidence either way. A written answer alone never makes the answer "no";
  the project must show the same somewhere other than the route under
  repair.
- When the project's code shows one consistent limit, apply it as part of
  the same repair with its own failing test, and name the route it came from.
- When the evidence is missing or contradictory, keep the injection repair.
  The disposition is `needs_owner`. State the question with the two or three
  plausible answers. Keep an expected-fail test that shows what is still
  reachable. Never report such an item as simply repaired.
- Protected controls and comparable routes are ordinary project source.
  Lists of planted flaws and earlier solutions stay off limits.

Record the answer with the item. It adds no work to the scan. When the code
is safe for the claim but a plain value reaches restricted data, applying
the project's limit makes the item `repaired`; without clear evidence it
is `needs_owner`. `no_change` needs a "no" to this question. The draft's
reviewer checks whether the records entry changed in the draft.

### Keep ordinary input working

Before limiting names, fields, stages or formats, build the allowed set
from every value the project itself sends, stores, documents or handles in
a sibling route (callers, pages, seeds, defaults). Keep all of it working,
with a test for each distinct ordinary form.

- Operators, stages, field names and names of existing things follow the
  indexed database standard: a list held in code. Never a blocklist.
- A value the caller invents, such as the name of a new output: do not
  demand a format the project never stated. Keep accepting ordinary input
  and make it harmless in code. Build the stored name from a fixed prefix
  or namespace that only this route writes, plus the caller's value limited
  to letters, digits and a few safe separators. The prefix is required:
  filtering characters alone, or checking whether the name exists, still
  lets the caller name something the application uses later. If the prefix
  changes what the route returns, return the value the caller sent, or set
  `needs_owner` when the project does not show which is expected.
- When the project does not show the full ordinary set, take the narrowest
  set it does show. The disposition is `needs_owner`; state which inputs
  you now refuse.

### Prove the result

- `no_change` is allowed on a bound repair item, with the same proof as in
  triage: a test that pins the protection, a negative control and one
  paragraph citing the protective lines. The item stays open until
  independent verification.
- Only for a poor-practice item or a value already converted, where no harmless
  input shows the weakness, a structural test that the dangerous construct is
  gone plus a behavior test of the ordinary result is enough. A confirmed
  vulnerability or a confirmed data exposure needs a behavior test that fails
  before. The structural proof never settles a confirmed data exposure.
- Before the disposition, reread your notes on the item. If the reach
  question is open or answered yes for any caller, or a note names a doubt
  you did not resolve, it is never `repaired`: repair further, or set
  `needs_owner` with the question.
- For a negative control, stash nothing and leave saved copies alone. Copy
  the working file just before, remove the protection, see the named test
  fail, restore the working file from that copy and record the result.
  Never restore from Git while uncommitted work exists.

## Limit attempts and report to the owner

Every Code Scan item goes through the [review log](review-log.md). The lead
creates it once per application and gives every agent the same directory.

- Call `review check` before any work on an item. `skip` means leave it
  alone. `recheck` means run its pinning tests and the reproduction again;
  change application code only after a new `start`.
- Call `review start` before the first edit of application code for an
  item, and `review finish` when its proof passes or the approach is given
  up. A test written alone is not an attempt.
- Protected code is not changed. A reproduction that ends in `no_change` is
  recorded with its proof and uses no attempt. A rescan that still reports
  a repair is evidence, not a reason to change the code again.
- Stop after three failed attempts for an item, over all runs and agents.
  Revert this item's own changes with the copies taken at `start`, keep
  what is proven, and record `attempts_used`. Never restore from Git.
- One failed attempt for several items counts for each. The lead decides
  again, for the group and for each item, before a second one.
- Only the owner answers a question. Enter an answer only with the owner's
  own words for that item. A question needs an answer per item, or one
  sentence that names several; only the lost-log question can be answered
  once for the whole log.
- The verifier records each result with `review record` and `verified`, and
  compares the files the branch changed since its base with the files the
  log's `start` lines name. A changed file that no attempt names is reported.
- Settle every possible match before `review report`.
- At the end of every unattended run the lead writes `review report`, also
  when nothing is waiting. Its open items and questions also stand in full in the
  [overview](behavior.md#start-with-the-overview) of the last draft.
- When a log is damaged, or existed and is missing, stop the Code Scan work,
  put the question in the overview and continue other work. Never start a new one as
  `first_log` then.

## Follow a caller through an edit

Use the installed `remediate` command for the following read-only steps. Check
`--help` for the available operations. Before editing, arrange a full
independent baseline job and a comparable candidate job. Record the job ID,
repository, revision, tree, executable, applied scope, policy and objective
digest independently of the reports. Keep job records and original reports
outside the target. Check every recorded input against its pinned revision.
If a capture is missing or stale, preserve it as history and obtain a fresh
job under the existing grant. Never backfill pins. If unavailable, name
the missing evidence and continue unaffected work.

1. Check the pinned objective. Keep each clean, self-contained Git checkout
   at its recorded HEAD and tree through verification. The reader rechecks
   every revision. A linked worktree or an archive cannot establish binding.
   Keep generated files and test output outside these checkouts.
   For combined work use the verified integrated dependency revision.
   For explicit source-only work use the requested base. Preserve all
   prior work and histories even after a queue clears.
2. Use `scan-inspect` to bind the baseline. Look up one finding, then read
   the exact invocation, operation and claim for each caller. Include folded
   members, linked work, checks, exclusions and prior decisions. Look for
   `coverage_incomplete` with the exact `work_id` (`sc-…`) as its subject.
   A subject beginning with `row:` identifies an inventory coverage row.
   `confirmed_vulnerability`, `confirmed_data_exposure` and `poor_practice`
   enter repair. An exposure enters repair also when its `protection_answer`
   is `not_judged`: a scanner rule can establish it without a model answer.
   `needs_review`, `needs_evidence` and `supported_potential` enter
   investigation. [Triage](#triage-investigation-items) the eligible
   items. Preserve protected claims as controls. A focused assessment
   on unchanged baseline source adds investigation evidence. Keep the
   original classification and use full independently bound captures for
   comparison and verification. Plan a failing regression check, normal
   behavior and an unaffected control.
3. Once authorized, make one small change. Repeat the tests and rescan the
   affected caller. Never limit how many findings are judged; to scan less,
   scan one route, GraphQL resolver or entry.
   [Check the operation and judgment](#recheck-the-same-operation).
   If its ID changed, retrieve a fresh full inventory.
   Run `scan-locate` with a private JSON request containing `schema` set to
   `zazzles.agent.scan-location/v1` and the original and current complete
   bind requests in `before` and `after`. Look up each retained origin
   separately. Omit `carry_forward` even when empty. Retain those references
   for comparison and verification. Use `current_entry_id` only to read
   current evidence. A null destination requires investigation.
4. Read `holds` on exit 2. Each reason applies to its original entry or to
   the whole inventory. For `entry_ambiguous`, retain every competing registration for review.
   For incomplete scope, recover the full run. For a missing entry, examine
   moves, removal and coverage. Never select the first candidate or close
   work because a finding disappeared. Check the equivalent method, path,
   registration, caller and claim before repeating a focused rescan.
5. Use `scan-compare` on the original and trial evidence. Preserve remaining
   callers and new observations. For each disappearance retain the original
   work ID and missing relation. Check the [original action](#review-a-missing-claim)
   before requesting a disposition.
6. Run `scan-verify REQUEST.json` in `batch` mode before integration. Set
   `work_ids` to a nonempty list of distinct original IDs sorted bytewise.
   Keep the full objective, caller inventory and history. Use independent
   job records and caller proof.
   Reserve the `final` purpose for integrated verification. For explicit
   `source_only` work, combined readiness remains unavailable.
7. Read `source.state`, `source.reasons` and `holds`. Exit 0 can mean zero
   accepted repairs. The `repairs_accepted` count covers the entire history,
   including work outside the selection. For each original `work_id`, find
   its row in `history` and count it only when its `state` is `accepted`.
   A missing row or receipt leaves the decision open. Check the same fields
   again after integration.
8. Run `scan-verify` in `final` mode on the integrated revision. Omit `work_ids`.
   Require a fresh full capture of the original objective with independently recorded
   `purpose` set to `final`, plus independent behavior and review evidence.
   For combined work require a fresh, independently accepted Audit execution
   covering both scopes (`all_dependencies` and `production`) on that exact
   commit and tree. Never reuse the integrated baseline execution.
   A recurrence requires prior acceptance and behavior
   proof under the original identity. An unaccepted repair stays open.

## Recheck the same operation

Compare the same entry, invocation, family, policy and operation on both
revisions. Preserve the original full runs. Run `scan-inspect --evidence REQUEST.json`
on each and match the item's `use_id` in `judgments`. Follow `reused_from` within
that capture. Missing rows and false `execution_complete` leave judgment
inconclusive for verification. [Triage](#triage-investigation-items)
records a false `execution_complete` as a limit instead. Check splits,
follow-ups, stop reasons and `judgment.counts` in `scan-run.json`. Join the exact use in `judgment.uses`. Read the actual
assessment in `findings.json`. Reconcile provider attempts separately.

- **Skipped.** Read the gate. Resolve `family_filter` or `request_preflight`
  within the grant. Since 2026-12-15 a `request_cap` gate comes from a limited test run;
  rescan the same entry without a limit. For `evidence_gate`, obtain the
  missing evidence first. An `observation_only` use requires separate proof.
  For failed or unrun cases resolve the recorded failure or stop. Rerun
  the same eligible use when authorized and retain both attempts. Keep
  policy changes separate and refresh the comparable pair. Never broaden
  scope, switch providers or repeatedly retry an unchanged gate.
- **No candidate.** Zero requests give no new verdict. Check the original
  claim's `coverage_row_ids`, corresponding current rows, exclusions and
  independent behavior. For a declared logging check, read
  `check_matches[].logging_privacy.outcome` in `findings.json`.
  An `approved_event` supports that event only. Retain generic coverage
  holds and follow the missing-claim review below.
- **Completed or reused.** Read the answer and its limits. Trace reuse to
  the completed origin. If the finding remains, distinguish a failed fix
  from missing evidence. Correct the affected layer, repeat the regression
  and recheck the same caller before reporting progress.

## Review a missing claim

Check coverage and lineage first. A scoped absence, ambiguous move or
unbound report leaves work open. Keep independent application test results
separate from verification credit. Follow the original intake action.

### `investigate`

A Review item needs an independent `investigation` disposition for the
exact comparison that raised it. Retain every earlier unresolved review.
If the observation simply disappears, `claim_missing` remains held even
after that disposition. A passing test and a removal record earn no repair
credit for this transition. Preserve the original classification. A
triage disposition is the agent's claim. It cannot replace this
independent disposition.

If the work later becomes actionable, retain that capture. Use it as the
before side for discriminating caller tests against observed protection.
Resolve earlier investigations, prove coverage and require independent
acceptance for every affected caller before counting a repair.

### `repair`

For an eligible removal with measured coverage, require behavior proof for
each caller and an independent `remove` disposition bound to the original
finding, exact comparison, capture pair and behavior references. Verify
any claimed replacements are protected. List continuing callers and require
a separate `retire` disposition for each discontinued caller.

A removal ready for review still needs independent `accept_repair` decisions
for each caller on that evidence. Count one accepted original work item once
every affected caller meets the evidence and acceptance requirements. Report
the verifier's accepted count and remaining holds separately. A returning
caller after an unaccepted trial cannot establish recurrence.
