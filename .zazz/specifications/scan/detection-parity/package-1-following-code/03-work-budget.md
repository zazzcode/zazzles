# 03 Work budget and two walks

Two pull requests. **03a** `scan-work-budget`, base `scan-parity-table`, package 1, wave 2: sections 4.1 and 4.2, pattern 11, fix 1c of
the queue. It ends the scan time problem alone. **03b** `scan-two-walks`, base `scan-work-budget`, wave 2: section 4.3, the mechanism of
[contract, rule 1.2](../contract.md#1-invariants) that every later specification of the plan uses.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

- Joins no longer copy equal items, and code that today's walk cannot finish stops at a fixed budget with a visible gap.
- **Two walks and an add-only merge.** Later specifications follow more code in a second walk of the entry. Its records are added to
  those of today's walk, and it can never cut, settle or rename a record of today. Nothing in this specification switches new following
  on: the second walk runs with test-only followers until 05, 06a and 04 add theirs.

## 2. Why

A handler with 40 separate `if` statements does not finish in two minutes in Python and PHP
([pattern 11](../01-patterns.md#11-work-that-doubles)). Three review passes then found, each time, one more place where new following
inside today's walk cut or settled a result of today: a shared allowance, a shared helper counter, a choice statement walked
differently, a call that today gets a fallback value. Rules against each single form do not end. Two walks make the guarantee
mechanical.

## 3. Required reading

[Shared contract, rule 1.2 and section 2](../contract.md#1-invariants) · [testing, section 6](../../../../standards/testing.md#6-concurrency) ·
[following calls](../../../../learnings/detection-generalization/following-calls.md) · [following a function called through its
module](../../js-module-member-calls.md), change log (the shared export table that its new lookup wrote). Code: the joins of section
4.1; the walks and their outside state of section 4.3; `langpy/calls.go:225-250`, `langphp/calls.go:727-873`, `langjs/helper_flow.go:14-197`.

## 4. Behavior

### 4.1 Nothing grows by joining

Every list or map that a branch merge copies or joins keeps equal items **once**, in the order of first appearance, and each copied
item costs one step. Equal means the same kind, detail and position for a gap, and the same kind and position for evidence. These are
all such structures (read on `origin/stage` at `85ba6329`):

| Language | Structure | Copied at | Joined at | Today | After 03 |
| --- | --- | --- | --- | --- | --- |
| Python | Flow: names, gaps, context, guards, imports | `clone`, `langpy/flow.go:156-175` | `merge`, `langpy/flow.go:176-196` | gaps kept once (`langpy/evidence_merge.go:8`); context not joined back; **guards appended whole for each branch** (`langpy/guards.go:43-46`), so they triple with every `if` | guards kept once for each source |
| Python | Value: dependencies, gaps, evidence, fields, returns | | `pyCombine`, `langpy/values.go:11-41`; `pyJoin`, `langpy/join.go:5-45` | dependencies kept once, at most 64; **gaps and evidence appended** (`values.go:31,37`); fields field by field, 8 levels | gaps and evidence kept once; at most 64 gaps and 128 evidence items |
| Python | Prefix states of a `try` body | `tryBlock`, `langpy/control.go:170-196` | `base.merge(prefixes...)`, `:196` | one clone for each statement of the body, then one join of all | the same, with the joins above |
| PHP | Flow: names, globals, gaps, context, constants | `clone`, `langphp/control.go:23-46` | `merge`, `langphp/control.go:48-95` | gaps kept once (`langphp/values.go:449`); context not joined back | unchanged |
| PHP | Value: dependencies, gaps, escapes, binding controls, evidence, SQL writes, literals, fields, properties | | `phpCombine`, `langphp/values.go:218-268`; `phpJoin`, `:290-312`; `phpJoinSide`, `:144` | dependencies kept once, at most 64; literals at most 16; **gaps, escapes, binding controls, evidence and SQL writes appended** (`:246-251`); fields of the first branch only (S5); properties field by field (`:270`) | all appended lists kept once; at most 64 gaps and 128 evidence items |
| JavaScript | Flow: names, context, gaps, heap writes | `fork`, `langjs/conditional_flow.go:157-167` | `conditional`, `:63-130` | gaps kept once by key (`:66-75`); context joined once (`joinArmContext`, `:170-198`); equal values not joined (`:124-128`) | unchanged |
| JavaScript | Value | | `joinConditionalValues`, `langjs/conditional_flow.go:291`; `combine`, `langjs/flow.go:924` | dependencies kept once; gaps kept once above 64 (`flow.go:916-973`); fields 8 levels | unchanged |

- Dependencies: at most 64, as today, but one path for each distinct source is kept before a second path of any source, so the limit
  never pushes out a source.
- Gaps: at most 64 different ones on a value; the first gap of every kind is always kept, because code reads gaps by kind
  (`langpy/guards.go:16-19`, `langpy/command.go:479,525`, `langpy/path_claims.go:58`, `langpy/deserialization.go:280`). Further gaps
  fold into `gap_limit`, which every family that lists `work_limit` treats as a reading limit.
- Evidence: at most 128 different items; items that a rule needs by role, such as the binding of a sink or a guard, are kept first.
- A value that reached a limit keeps `unknown`.

### 4.2 A budget for hostile code

`parse.WorkBudget` (new, `scan/internal/parse/work_budget.go`) counts steps: a syntax node evaluated, a statement walked, a field
joined, a dependency or evidence item copied. Each walk of an entry has its own.

- **First walk.** Today's counters and limits stay as they are (24 helper calls in JavaScript and Python, 256 in PHP, the node limit of
  JavaScript). The budget only stops code that today's walk itself cannot finish. Then the current expression returns its arguments'
  dependencies with `unknown` and the gap `work_limit`; no further helper or callback is entered (records inside them are a named
  loss, [contract, section 9](../contract.md#9-exceptions-and-replaced-code)); the remaining statements of the handler, with the
  bodies of branches and loops, are read once without joining states, so operations written in the handler still give a record. The
  entry gets one `work_limit` gap; it blocks Protected. Python and PHP already use `work_limit` for their helper limit
  (`langpy/calls.go:243`, `langphp/calls.go:757`), and the families treat it as a reading limit; JavaScript gets the same kind.
- **Second walk (03b).** Its own budget of the same size and its own helper counters (256 calls, depth 8). At a limit, the followed code stops
  and, from [04](04-visible-stops.md) on, leaves an `unfollowed` stop. Before 04 the run log counts these places.
- **The number.** The implementer measures the steps of each entry of all saved applications for each language. The budget is the larger
  of 200,000 and four times the largest; if that is above 2,000,000, stop and ask, because the cause is then a slow walk. The constant
  cites the measured figures.

### 4.3 Two walks and the merge

**Where the walks start.** One runner in each language wraps the creation of an entry's flow and calls it twice:

| Language | Entry walks | Records written to |
| --- | --- | --- |
| JavaScript | `analyzeHTTPHandler` (`langjs/route_analysis.go:93-109`), and the entry flows of `graphql_inputs.go:40`, `grpc_inputs.go:50`, `next_handlers.go:454`, `next_gssp.go:120`, `next_stages.go:38` | `f.uses`, then the report |
| Python | `analyze` (`langpy/flow.go:106-150`) | the report directly (`addUse`, `langpy/flow.go:200-208`) |
| PHP | `analyzeEntry` (`langphp/entries.go:62-80`), Symfony controllers (`langphp/symfony_entry.go:18,29`) | the report directly (`langphp/flow.go:70-81`) |

**Browser entries** (`newClientFlow`, `langjs/xss_client.go:166-168`) get no second walk in package 1. Package 3 decides for 28.

**The second walk runs** only for an entry in which the first walk noted a form that a later specification handles. Each later
specification adds its forms to one list (a stop at a helper limit, a function passed as a value, a choice statement, a loop element,
a method of a project class, a binding gap). The note changes nothing in the first walk.

**State outside the flow.** The first walk is today's walk and writes as today. The second walk must not reach any of it:

| State | Examples | Second walk |
| --- | --- | --- |
| Report: records, gaps, invocation inputs | `out.Uses`, `out.Gaps`; Python appends inputs to the invocation context (`langpy/input_adapters.go:21-33`) | a scratch report with a copy of the entry's invocation context; only the merge writes back, and only records |
| Tables that finishing stages read across entries | JavaScript `storageWrites`, `pollutionWrites`, `owned`, `credentialDest`, `tokenMap`, and the tables that a later stage turns into records: `disclosurePending`, `producers`, `next.clientRequests`, `ownAPI`, `signedTokens`, `sqlText` (`sqlTextTwin`, `langjs/flow.go:1253`); Python and PHP `inputs`, `responses`, `sessionWrites`, `storedOnly`, `writes`, PHP `authzChanges` | a shadow copy that nothing reads. What the second walk would add there (a stored value written in a followed callback, the SQL text twin of a record that only it finds) is not used in this plan |
| Caches and memo tables | PHP `sqlText` with `absorbed` and `statements`, kept for each invocation (`langphp/sql_text_record.go:66-70`); JavaScript `modules`, `witnessPlans`, model and origin caches; Python and PHP summary witnesses | keyed by walk, so the second walk of one entry never feeds the first walk of the next |
| Entries, registrations, IDs | created before the walks | unchanged |

**The entry and its invocation context are fixed by the first walk.** The stages after the merge read all records. `FinalizeEntries`
collects controls from the context of every record and hashes inputs, closures, controls and gaps into the invocation ID, which goes
into every candidate ID and every request (`parse/entry_context.go:93,167-224`, `judge/entry_context.go:25-86`). So:

- `FinalizeEntries` derives controls, inputs, gaps and the invocation ID from first-walk records only.
- Inputs and controls that only the second walk finds go into optional saved lists `added_inputs` and `added_controls` of the
  invocation context. They are not part of any ID and are not sent.
- Entry gaps of the second walk are not added to the entry, because entry gaps are sent with every record. From 04 on they become
  `unfollowed` stops; before 04 the run log counts them.
- Added records stand after all first-walk records in the report, and after those of the same priority in judging
  (`judge/schedule.go:84-85`), so they never lead a group of equal records. The property test runs without a limit on requests.
- Every later stage that loops over records of other entries or calls (linking, grouping, comparison of secrets in
  `langphp/recovery_delivery.go:530`) is read for this effect. The pull request lists them.

The implementer lists every write outside the flow that the race detector or a read of the code finds, and the pull request shows the
list. A test runs two entries whose second walks would change a shared table and checks that the first walks of both are unchanged.

**The merge** (`parse.MergeWalks`, one function for the three languages) runs before the IDs are final. It compares **operations, not
call paths** (owner, 2026-12-15): entry, kind, and file and position of the operation. The raw ID of a record holds entry, file and
position (`langpy/flow.go:206`, `langphp/flow.go:81`, `langjs/flow.go:1242`), so the key is raw ID and kind. Today's walk can have
several records with one key, for example when a handler calls a helper twice. The merge does not try to tell them apart.

- **Every record of the first walk stays byte for byte.**
- **The first walk has no record with the key:** the records of the second walk with it are added and judged as any record.
- **The first walk has at least one:** nothing is added. The sources that the second walk finds there and the first walk's records lack
  go into an optional saved list `added_dependencies` of each of these records. The list is shown in the HTML report and the Agent
  packet and is not sent, so the request and the answer do not change. If an added source is a request source, the record cannot be
  Protected: one check in `applyPolicy` and in both saved-report readers. It never lowers Confirmed. Reason: a value that carries more
  can move other answers ([following calls](../../../../learnings/detection-generalization/following-calls.md)).
- **One case is judged anew:** none of the first walk's records with the key has any source (no dependency, whatever its kind). Then the
  first of them takes the dependencies of the first record of the second walk that has a request source, with the family facts built
  from them (the paths that index dependencies in XSS, command, path and outbound facts, the `input_source` evidence of completeness,
  `check.fields`), and is judged with them. Sources of further records go into `added_dependencies`. Its context stays that of the first
  walk, so controls and the invocation ID do not move; context that only the second walk has goes to `added_controls`. It keeps its
  gaps and adds those of the second walk. The gained request source bars Protected as above. Its candidate ID changes, because it
  contains the dependencies ([contract, section 9](../contract.md#9-exceptions-and-replaced-code)). A practice finding that a scanner
  rule gave stays whatever the model answers.
- Nothing is removed, replaced or shortened.

**What this gives up.** A new unsafe path to an operation that already has a record does not become a finding of its own. It shows as an
added source, and a Protected record falls to Review. The pull request of every later specification lists the records that gained a
request source this way. If there are many, the owner decides whether a finer rule is worth it.

**Before 03b is built** it is refined as a specification of its own, starts with a prototype in Python on all saved applications, and
has its own independent review.

## 5. Design decisions

- **D-1. Steps, not seconds.** *Why:* the same source must give the same report on every machine. *Rejected:* a time limit.
- **D-2. Remove copies first, then limit.** *Why:* with equal items kept once, the forms of section 6 are cheap and no record changes.
- **D-3. Two walks and a merge.** *Why:* three review passes found a new way for following inside today's walk to cut or settle a
  result of today. A separate walk with its own state cannot. *Rejected:* a protected allowance inside one walk (review 2), rules for
  each form (reviews 1 and 2).
- **D-4. Added sources saved, not sent.** *Why:* a request that changes can lower a Confirmed record. *Rejected:* sending the merged
  record.
- **D-5. Compare operations, not call paths.** *Why:* three reviews found a case in which a key with the call path counts one operation
  twice: the context of a record, kinds with one record for each operation, helpers replayed from a summary. *Rejected:* raw ID, kind
  and the chain of enclosing calls.

## 6. Cost

### Times of the forms today

Wall time of one offline scan, scanner built from `origin/stage` at `85ba6329`, one handler, *n* statements of the form in a row,
each extending the operand of a command (in the second row: unrelated statements after one unresolved call). A dash means the form does
not exist. More than 40 seconds was stopped.

| Form | Python 8 / 16 / 24 | PHP 8 / 16 / 24 | JavaScript 8 / 16 / 24 |
| --- | --- | --- | --- |
| `if` | 0.25 / 0.10 / 3.05 s | 0.02 / 0.02 / 0.03 s | 0.04 / 0.07 / 0.11 s |
| One unresolved call on the value, then unrelated `if` | 0.02 / 11.6 / over 40 s | 0.01 / 0.01 / 0.01 s | 0.02 / 0.02 / 0.02 s |
| `try` with `except` or `catch` | 0.07 / 11.1 / over 40 s | 0.01 / 0.02 / 1.98 s | 0.03 / 0.07 / 0.11 s |
| `switch` with `default` | - | 0.02 / 2.98 / over 40 s | 0.04 / 0.08 / 0.15 s |
| `match` (Python: not walked as a choice today, see 05) | 0.03 / 0.06 / 0.11 s | 0.01 / 0.02 / 0.02 s | - |
| Nested `if`, *n* deep | 0.02 / 0.04 / 0.08 s | 0.02 / 0.02 / 0.02 s | 0.02 / 0.05 / 0.08 s |
| `if` around a helper call | 0.06 / 0.30 / 36.3 s | 0.01 / 0.03 / 3.41 s | 0.04 / 0.10 / 0.15 s |
| Loop over a request list | 0.04 / 1.18 / over 40 s | 0.04 / 0.02 / 0.02 s | 0.03 / 0.05 / 0.07 s |

JavaScript is linear in every form. Python doubles or triples in five forms, PHP in three. The cause is the lists of section 4.1 that
are appended at each merge: Python guards and value gaps and evidence, PHP value gaps and evidence. The times depend on the form of
the code; pattern 11 used another `if` form and saw 7.4 seconds for Python at 24. A Python `match` is fast today only because it is not
walked as a choice; after [05](05-branch-paths.md) it joins like `switch`, so 05 has its own step tests.

### Share of the handler walk

CPU profile of one offline scan, scanner built from `origin/stage` at `85ba6329`:

| Application | Language | Scan | Handler walk | Of which the value walk |
| --- | --- | ---: | ---: | ---: |
| The largest saved application | JavaScript | 36.7 s | 31% (`analyzeHTTPHandler`, with the Express access chain) | 15% (`flow.statements`) |
| A PHP application | PHP | 1.7 s | 46% (`analyzeEntry`) | 45% |
| A Python application | Python | 3.8 s | 33% (`pythonSet.analyze`) | 32% |

The second walk follows more than the first, so it can cost more than the value walk shows, and common forms (loops, functions passed
as values) will trigger it in most entries. 03b measures both with its test-only follower on all saved applications: the share of
entries that get a second walk, and its cost. It may note a form only where the form receives or encloses a value from the request.
The limits of the [contract](../contract.md#2-performance) are set from that.

### After 03

| Walk | Bound |
| --- | --- |
| *n* statements of any form above | at most *n* merges, each over at most 64 gaps, 128 evidence items and the guards of each source once |
| Helper calls | as today in the first walk; at most the budget in both |
| The second walk | at most once for each entry, only after a noted form |

## 7. Tests

Each form at three sizes; steps of each walk grow at most 2.5 times for each doubling, and the record keeps all sources up to the limits.

| Test | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| 10, 20, 40, 80 sequential `if`; nested `if`; an else-if chain of 40; 40 `if` that each assign a field | yes | yes | yes |
| One unresolved call on the value, then 10, 20, 40 unrelated `if` | yes | yes | yes |
| 16 and 32 `try`; 16 and 32 `switch` with `default`; 16 and 32 `if` around a helper call; 16 loops over a request list | yes | yes, no `switch` | yes |
| 70 dependencies, only the last from the request; 65 gaps with one `python_call_unresolved` at the end | source and gap kept | same | same |
| A handler over the whole first-walk budget, with a direct command at its end and one inside an `if` after the stop | both records, `work_limit`, not Protected | same | same |
| (03b) Second walk switched off | report equal to the parent commit, byte for byte | same | same |
| (03b) A test-only follower that, in the second walk, cleans a value, drops a record, enters 24 helpers inside a callback, and walks a choice statement another way | every first-walk record unchanged; new records and `added_dependencies` only | same | same |
| (03b) Two entries whose second walks write a shared table and a cache | first walks of both unchanged | same | same |
| (03b) A second walk that adds a record with a branch test in its context, a new input and an entry gap | every candidate ID, invocation ID and request digest of the first walk unchanged | same | same |
| (03b) A helper called twice from one handler, and a third time only in the second walk, with a request source | two records of today unchanged apart from `added_dependencies`; nothing added; neither is Protected | same | same |
| (03b) A helper past the first walk's limit (the 25th call in JavaScript and Python, depth 5 in PHP), with and without a summary witness, followed by a command in the handler | the command's record unchanged; an operation inside the helper is added only if today has none there | same | same |
| (03b) A kind with one record for each operation (SQL text and exposure in PHP, configured logging), reached first on a path that only the second walk follows | one record | same | same |
| (03b) A record without a source that has the gap `work_limit`, and gains a request source | gap kept, sent, not Protected | same | same |
| (03b) A record that gains a request source in the second walk, with stubbed answers at 0.99 | not Protected; a Confirmed stays Confirmed | same | same |

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 (03a) | Step growth of every form of section 7 at or under 2.5 for each doubling | Tests of section 7 |
| AC-2 (03a) | Each form of the table of section 6 at size 24 finishes in at most 2 seconds; the pull request repeats the table | Measured |
| AC-3 (03a) | Steps of every entry of all saved applications reported for each language; the budget constant cites them | Offline comparison |
| AC-4 (03a) | No record is lost. Records differ only in repeated gaps and evidence now kept once, and in which dependencies are kept above 64 | `recorddiff` |
| AC-5 (03a) | Requests whose text changes only by removed repetition are counted; section 9 applies if any judged request changes | `recorddiff --requests` |
| AC-6 (03a) | Scan time of every saved application is not higher than before | Offline comparison |
| AC-7 (03b) | The property test of contract rule 1.2 holds for the test-only follower on all saved applications | Property test |
| AC-8 (03b) | The list of writes outside the flow is in the pull request, and each is isolated as section 4.3 says | Review, test of section 7 |
| AC-9 (03b) | The tests marked 03b in section 7 pass in the three languages | Package tests |
| AC-10 (03b) | For every saved application: the share of entries that get a second walk with the test-only follower, and its cost in steps and time. The follower notes every entry (upper bound), then only loops and functions passed as values | Offline comparison |

## 9. Measurement

Changed requests, if any, are sent once: at most 100, including a neutral control on 20. Pass: no finding becomes Review or Protected
beyond the moves of the neutral control. If more than 100 change, keep the old order and repetition in the request projection and remove
copies only inside the flow; then no request changes.

## 10. Documents

[Python support](../../../../../docs/scan/python-support.md) and [PHP support](../../../../../docs/scan/php-support.md): the limits.
[Request size](../../../../architecture/request-size-and-evidence-relevance.md): one line in its ledger when bytes moved. Scan speed in
[running scans](../../../../../docs/scan/running-scans.md#scan-speed). [Interpreting results](../../../../../docs/scan/interpreting-results.md):
what `added_dependencies` means. The findings schema and both readers accept the field.

## 11. Size and what stays specific

03a: about 24 counted files. 03b: about 18, for the runner in three languages, the merge, the saved fields, the policy check and both
readers. 03b starts with Python, which writes its records directly, and runs the property test on all saved applications before
JavaScript and PHP follow. Nothing specific: no framework or library is named.

## 12. Change log

- 2026-12-15 · Drafted. Times measured with the scanner of `e888efd1`.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
- 2026-12-15 · Review 4: split into 03a and 03b; the entry and its context are fixed by the first walk; the key of the merge; gaps kept.
- 2026-12-15 · Review 5: the key is the chain of enclosing helper calls; the context of a record without a source stays; AC-9, AC-10.
- 2026-12-15 · Review 6 and the owner's decision: the merge compares operations, not call paths.
