# Shared contract of the detection parity plan

Every specification in this plan follows these rules. A specification states only what differs. Parent: [plan](README.md).
"AC" in a specification means acceptance criterion.

## 1. Invariants

0. **General first, names last.** A specification first uses what the language or a public standard defines, then the project's own
   code and data model, then the package origin with a closed question to the model. A framework, library or driver name is the last
   choice and needs a reason in the section "What stays specific, and why"
   ([order of decisions](../../../standards/scan-design.md#when-something-is-not-detected)). An unknown name gives a record, at least
   Review, with a visible note, never silence. Where general code replaces specific code, the old code is removed in the same plan,
   after the comparison shows no lost record. Counts and limits are in [specific code](specific-code.md). No specification adds a
   kind of check that no language has today.
1. **Define once, bind per language.** A transfer, operation or fact has one neutral definition and one Go type or table in
   `scan/internal/parse` or `scan/internal/analysis`. Each language package binds its syntax to it. No question, policy or
   recommendation branches on a language, framework, driver or package.
2. **Following more code only adds** ([standard](../../../standards/scan-design.md#following-more-code-only-adds-records)). Every
   earlier record stays, with the same or more sources and its gaps, and none moves closer to Protected. A call that is followed for
   the first time keeps the value it had while it was not followed; only what happens inside it is added. Where a specification
   could make a value better known, it keeps today's result and adds to it.
   Every step of this plan that could make a value better known, drop a source, rename an ID or remove a record is in the table of
   [section 9](#9-steps-that-could-settle-or-drop-something). A step marked **exception** needs its own pass rule, its own paid check
   and the owner's approval in the decisions of its package. A step marked **named loss** is accepted by `recorddiff` only in the form
   the table names. Nothing else may make a value better known, remove a source, rename an ID or move a status toward Protected.

3. **Known safe forms only.** A rule lists forms whose effect the language or a verified contract defines. Everything else is unknown.
   No rule lists dangerous shapes.
4. **Nothing silent.** A place where analysis stops leaves a gap with its reason and position, on the record or on the entry. From
   [04](package-1-following-code/04-visible-stops.md) on, the entry also names the operations found behind the stop.
5. **Go establishes facts, the model judges** ([scan design](../../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite)).
   A guard that Go lists is evidence, never a verdict. An absence says what was read and within which bound.
6. **Requests stay still** ([requests to the decision model](../../../standards/decision-model-requests.md)). A request whose record is
   not meant to change keeps its bytes. A changed question, choice, contract text or sent fact needs a new protocol or contract version,
   chosen per record, and a paid check (section 5). A new saved fact is not sent unless its specification says so.
7. **Saved reports stay readable** ([saved records](../../../standards/scan-design.md#saved-records-are-contracts)). New saved fields are
   optional. The scanner's report validation and the Agent reader in `agent/internal/codescan` accept them in the same change. Finding
   IDs, Use IDs and work IDs do not move.
8. **No sample in the design.** No application name, route, helper, field or expected label in code, prompt, guide, fixture or
   specification. Only [90](90-final-validation.md), run logs and results pages may name applications.

## 2. Performance

[03](package-1-following-code/03-work-budget.md) builds the counter. No other specification that walks code is implemented before it
is merged.

| Rule | Value |
| --- | --- |
| Work counter | Every evaluated syntax node, joined field and copied dependency or evidence item spends one step of the entry's budget |
| Two counters | Code that the scanner walks today has the whole budget and is never cut by later work. New following, from all later specifications together, spends from one shared allowance of half the budget, also for every step inside the code it enters. When the allowance is used up, the followed code stops, the call keeps today's value, and the entry gets an `unfollowed` stop (from 04 on) |
| Headroom | Each later specification reports, for all saved applications, the largest number of steps of today's walk and of the allowance for any entry. The allowance is not used up on any saved application |
| Values | At most 64 dependencies, 64 different gaps and 128 different evidence items for one value. Equal items are kept once |
| Joins | All arms of one statement join once. A join never copies a list without removing equal items |
| Walks | Each specification names the cost of every new walk in nodes, calls or arms, its bound, and what happens at the bound |
| Forbidden | A walk whose cost grows with the number of paths, of arm combinations or of nested copies of a value |
| At a bound | Keep the broad fallback and the gap, continue with the next entry. No crash, no partial report |
| Scan time | Each specification: at most 3% over its parent on the largest saved application, and at most 1 second more on any other. Each package: at most 10% over the commit it started from. Same machine, best of three |
| Request size | Median and largest request of each touched family: at most 5% over the commit the package started from, and no record newly over the request limit |

Tests assert counted steps, not time, because [testing](../../../standards/testing.md#6-concurrency) forbids assertions on time. Each
specification that walks code has a hostile input test: doubling the input raises the steps at most 2.5 times, and the steps stay
under the budget. The measured wall time goes into the pull request, with a limit of 2 seconds for each hostile input.

## 3. Tests

- **Parity table.** From [02](package-1-following-code/02-parity-table.md) on, every pattern has rows in one table test that runs the
  offline scan on small synthetic sources in JavaScript, TypeScript, Python and PHP. A specification changes the rows it fixes from
  the recorded loss to the wanted result in the same pull request.
- For every form and language: a **vulnerable**, a **safe** and an **unclear** case. A vulnerable case gives a record with the right
  source and operation. A safe case is never Protected for a wrong reason. An unclear case stays in Review and shows why.
- **Invented names.** Each family has rows in which the framework, driver or ORM has a name that occurs nowhere in `scan/` outside
  test files. The operation is still recorded where the source shows it, at least as Review. A test checks that the invented names do
  not occur in `scan/` outside test files.
- **Change off and on.** Each step that follows more code has a switch that only tests can set. A property test scans generated forms
  with the switch off and on and checks rule 1.2 for every record. With the switch off, the result equals the parent commit.
- A form that a language does not have is a row marked "does not exist", not a missing row.
- Unit tests sit beside the code in the language package. The judge is stubbed. No test calls a model.
- Negative tests prove rule 1.2: a shadowed name, a reassigned function, an unreadable part and a reached bound keep today's result.

## 4. Offline comparison

Before the review, and again after the last fix:

1. Build the scanner from the parent commit and from the head.
2. Scan all saved applications without a model. Compare with `tools/recorddiff` of [02](package-1-following-code/02-parity-table.md):
   lost, new, changed.
3. **No record may be lost.** The only accepted losses are a field validation record whose field now reaches a query that names it,
   and the exceptions and named losses of [section 9](#9-steps-that-could-settle-or-drop-something). Each new and changed record is
   grouped by cause and explained.
4. Request digests of families and languages that the specification does not touch are equal.
5. Report steps, scan time and request sizes against section 2.

The lead runs this and gives the implementer counts and a synthetic form of each problem. **An implementer does not open the answer
keys, result tables, checks or per-record results of the saved applications.**

## 5. Measurement with the model

A paid check is needed when a question, a choice, a contract text, a sent fact or the bytes of an already judged request change, and
for every new kind of judged record. The rules are those of [scan design](../../../standards/scan-design.md#experiments-and-measurement)
and [measuring a change to a request](../../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question). Here:

- The judge is `gpt-6-luna`. One attempt for each request. The pass rule and the exact request count go into the run log before the
  first request. A failed run is not repeated with a new rule.
- Replay saved answers offline first, and send only requests whose bytes changed or that are new.
- Two sides: forms that must be found and forms that must not. Add the same requests with one neutral sentence when a text changes.
- **Standard pass rule**, unless the specification has its own: every known positive of the check is a finding or stays in Review;
  none becomes Protected; no finding of the same requests before the change is lost; wrong findings do not rise by more than the
  neutral sentence moves them.
- Each specification states its cap. When the preview needs more requests than the cap, the lead sends a sample chosen by a rule
  written before: every record of the smallest families, then every third record of the others.
- When the rule fails, the change is reverted or ships in the fallback that its specification names. Both are recorded in
  `.zazz/learnings/detection-generalization/`.
- Go settles a point without a request when the record has no request value in the deciding place, when the entry can accept no
  request, or when the operation does not exist. Each specification states how many requests it adds for a typical application.

## 6. Review, commits and evidence

- One branch, one draft pull request, one independent review and its fixes before the next branch that builds on it
  ([PR process](../../../standards/pr-process.md#review-before-stacking)). Reviews of one pull request run one after another.
- Count files with `go run ./tools/prsize -base <base>` before opening the draft and after each push
  ([PR slices](../../../standards/pr-slices.md)). A specification over the warning limit names its split.
- Evidence in the pull request: the commands of the [contributor guide](../../../../docs/contributing.md#verification) with results,
  the offline comparison, steps and times, and the paid check when one is needed.
- Documents change in the same pull request: the analysis guide of the family, its detection capability page, the language support
  page, and the [inventory](inventory.md) rows that are no longer true.
- A bottom branch targets `stage`. A branch whose base has merged targets `stage` too. Later parts read only facts that earlier parts
  save, so `stage` works while a stack is half merged.

## 7. Leading a package

- One lead per package, Opus. Implementers and reviewers are Opus. Every agent call passes the model, every description begins with
  it (`[opus] 05 implementer`), and every message that starts or reports agents shows a table with agent, role and model. A brief for
  an agent that can start agents asks for the same. At most three agents at once.
- One writer in each worktree. No agent gets its own worktree or clone. The owner creates worktrees.
- An implementer never reviews its own change. Scanner implementers and reviewers do not read the evaluation folder.
- Nobody merges, pushes to `stage`, force-pushes, rebases a pushed branch or tags. Every pull request starts as a draft.
- Never print `.env` or a key. No judge other than `gpt-6-luna`, no automatic fallback.
- Paid checks run up to the cap that the specification states. Experiments and validation runs need the owner's word with the count.
- The lead keeps a run log in `.zazz/ephemeral/detection-parity-run-log.md`: decisions, pass rules before runs, results, commits. It
  lets another session continue. What is learned goes into the tracked learnings folder, also when a check fails.
- Reports to the owner: plain words, short sentences, what can be decided or used first. For each finished piece: what is found now
  that was not found before, with one small code example; what is still not found; whether anything got worse; time and requests; the
  agents table; what comes next. Small choices are decided by the documented rules and reported afterward. The owner is asked only
  when a choice changes policy and has two or three good answers.

## 8. When a specification is wrong

A reader who finds that a cited line says something else opens the line, corrects the specification in place and adds a dated line to
its change log. A correction that changes behavior, limits or a pass rule goes to the owner first.

## 9. Steps that could settle or drop something

Every specification was read once with one question: which step could make a value better known, drop a source, rename an ID or
remove a record? "Equal only" means that old code is replaced only where the offline comparison shows equal records and requests;
otherwise the old code stays.

| Spec | Step | Handling |
| --- | --- | --- |
| 02 | none (tests and a tool) | |
| 03 | Equal gaps and evidence kept once: request bytes change, no source is dropped | counted; paid check of 03 |
| 03 | At most 64 different gaps on a value: later gaps fold into `gap_limit`, which blocks Protected | named loss: folded gaps |
| 03 | Today's walk uses up the whole budget: records inside helpers called after the stop are lost | named loss: hostile code only, entry gap `work_limit` |
| 04 | Calls that today's walk does not enter (depth, call count) | none: they keep today's value |
| 05 | The state before the statement leaves the join when a default exists | none: only in Python, where today's walk keeps no such state |
| 05 | Code after arms that all leave | none: it keeps today's state |
| 06a, 06b | Loop elements and callback bodies | none: sources only grow |
| 06c | Guards found inside followed functions | none: added only to new records |
| 06b, 07 | Mongoose callbacks (`modelCallback`), the database alias path (`noteStoreAlias`) removed | equal only |
| 07 | A field overwritten with a constant | none: a read gives today's result plus the field |
| 08 | Read standard functions get a known result and lose their gap; the shape rule | **exception** |
| 09 | none (marks only add) | |
| 11 | A value that can only be a listed literal loses its request source; the tested value of PHP `match` stops being a source | **exception** |
| 12 | A local module with a package's name is no longer that package: records it gave are removed | named loss: each listed with its module |
| 12 | Comparison of callee text replaced by references | equal only |
| 13a | Entries whose path or verb is wrong today get the right one (Django `include`, Bottle verb text): entry name, IDs and requests change | **exception** and named loss: matched by handler position, records equal apart from IDs |
| 13a | Today's readers replaced by the general rule | equal only |
| 13b | none (new entries in Review) | |
| 14, 15, 16 | none (no record and no request changes) | |
| 17, 29 | none (no scanner change) | |
| 18 | Old recognizers of record access replaced by the general operation | equal only; a record that moves to `record-access-v1` keeps its old contract unless the paid check of 18 passes |
| 19, 20, 21, 22, 24 | ORM lists, model setters, whole-argument and ORM response readers, cookie readers, finder lists replaced | equal only |
| 23 | none (JavaScript keeps its contract and bytes) | |
| 25 | A path whose only source is a reply from a fixed or configured address is capped at Review; PHP stops treating the address of a request as the content of its reply | **exception** |
| 26 | A guard for file name functions that can lead to Protected | **exception** |
| 28 | Records on media attributes set to not applicable | **exception** |
| S2 | Records move away from Protected | none: allowed direction |
| S7 | `compile` records whose result is never run are removed | named loss: each listed |
| S10 | Plain PHP URL functions record SSRF; the path record of a fixed remote address stays | none |
| S11 | Deployment records in every project; PHP record IDs name file, line and check | none |
| S12 | Records that came only from a dead `exports` write are removed | named loss: each listed |
| S3, S5, S6, S8, S9 | none | |
