# Shared contract of the detection parity plan

Every specification in this plan follows these rules. A specification states only what differs. Parent: [plan](README.md).
"AC" in a specification means acceptance criterion.

## 1. Invariants

0. **General first, names last.** A specification first uses what the language or a public standard defines, then the project's own
   code and data model, then the package origin with a closed question to the model. A framework, library or driver name is the last
   choice and needs a reason in the section "What stays specific, and why"
   ([order of decisions](../../../standards/general-detection.md#when-something-is-not-detected)). An unknown name gives a record, at least
   Review, with a visible note, never silence. Where general code replaces specific code, the old code is removed in the same plan,
   after the comparison shows no lost record. Counts and limits are in [specific code](specific-code.md). No specification adds a
   kind of check that no language has today.
1. **Define once, bind per language.** A transfer, operation or fact has one neutral definition and one Go type or table in
   `scan/internal/parse` or `scan/internal/analysis`. Each language package binds its syntax to it. No question, policy or
   recommendation branches on a language, framework, driver or package.
2. **Following more code only adds: two walks and an add-only merge**
   ([standard](../../../standards/tracing.md#following-more-code-only-adds-records); lead default, 2026-12-15, open to the owner's
   revision). [03](package-1-following-code/03-work-budget.md) builds it; every later specification that follows more code, in any package, uses it.
   - **First walk**: today's walk, unchanged apart from the repairs of 03 that remove equal copies. Its records are today's records.
   - **Second walk**: the same entry with the new following of later specifications switched on. It has its own counters, caches and a
     scratch copy of the report and the invocation context, so nothing it does reaches the first walk. It runs only for an entry in
     which the first walk noted a form that new code handles.
   - **Merge, by operation** (owner, 2026-12-15): entry, kind, and position of the operation. A record of the first walk stays byte for
     byte, with its sources, gaps, kind and IDs. Where today has no record, the second walk's record is added and judged as any record.
     Where today has one, nothing is added: new sources go into an optional saved list `added_dependencies`, shown and not sent, and an
     added request source bars Protected and changes nothing else. **One case is judged anew:** an operation whose records of today have
     no source at all. What the second walk cannot finish is an `unfollowed` stop. Nothing is removed, replaced, settled or shortened.
     The details and what this gives up are in [03, section 4.3](package-1-following-code/03-work-budget.md#43-two-walks-and-the-merge).
   - The exceptions of [section 9](#9-exceptions-and-replaced-code) settle or rename on purpose, where they are specified, with their
     own pass rule, paid check and the owner's approval. Code that is replaced is replaced only where the comparison shows equal
     records and requests.
   - **The entry is fixed by the first walk**: its inputs, controls, gaps and IDs. What only the second walk finds there is saved apart
     and not sent. Added records come after all records of today in the report, and after those of the same priority in judging.
   - **One property test** for every later specification: with the second walk switched off, every parity fixture and saved
     application gives the parent commit's report byte for byte; switched on, every record of the first walk is still there, unchanged
     apart from `added_dependencies`, the records that had no source, and the links between records (`grouped_into`, `grouped_use_ids`,
     `linked_use_ids`). A specification with a row in section 9 runs the test against the parent plus its listed differences. Old code
     is removed only when the first walk with the general code gives equal records with the second walk off; otherwise it stays.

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
   IDs, Use IDs and work IDs do not move, except for the rows of section 9 that say so.
8. **No sample in the design.** No application name, route, helper, field or expected label in code, prompt, guide, fixture or
   specification. Only [90](90-final-validation.md), run logs and results pages may name applications.

## 2. Performance

[03](package-1-following-code/03-work-budget.md) builds the two walks, the merge and the budget. No other specification that walks code
is implemented before 03a is merged, and none that follows code in the second walk before 03b is merged.

| Rule | Value |
| --- | --- |
| First walk | Today's counters and limits (helper calls, depth, node limits) stay as they are. The budget of 03 stops only hostile code that today's walk itself cannot finish |
| Second walk | Counters of its own: 256 helper calls, depth 8, and its own budget of the same size. At a limit the followed code stops and leaves an `unfollowed` stop (from 04 on) |
| Work counter | Every evaluated syntax node, joined field and copied dependency or evidence item spends one step |
| Values | At most 64 dependencies, kept as one path for each distinct source before a second path of any source; at most 64 different gaps, keeping the first gap of every kind; at most 128 different evidence items. Equal items are kept once |
| Joins | All arms of one statement join once. A join never copies a list without removing equal items |
| Walks | Each specification names the cost of every new walk in nodes, calls or arms, its bound, and what happens at the bound |
| Forbidden | A walk whose cost grows with the number of paths, of arm combinations or of nested copies of a value |
| At a bound | Keep the broad fallback and the gap, continue with the next entry. No crash, no partial report |
| Scan time | Measured first: 03b reports the share of entries that get a second walk, and its cost, on all saved applications ([03, section 6](package-1-following-code/03-work-budget.md#share-of-the-handler-walk)). Each package: at most 20% over the commit it started from on the largest saved application, and at most 50% or 2 seconds, whichever is larger, on any other. The first specification that switches on a common form in a language gets its own limit inside that, set from the measurement; every other one at most 5% over its parent on the largest application and 1 second on any other. Same machine, best of three |
| Request size | Median and largest request of each touched family: at most 5% over the commit the package started from, and no record newly over the request limit |

Tests assert counted steps, not time, because [testing](../../../standards/testing.md#6-concurrency) forbids assertions on time. Each
specification that walks code has a hostile input test: doubling the input raises the steps of each walk at most 2.5 times, and the
steps stay under the budget. The measured wall time goes into the pull request, with a limit of 2 seconds for each hostile input.

## 3. Tests

- **Parity table.** From [02](package-1-following-code/02-parity-table.md) on, every pattern has rows in one table test that runs the
  offline scan on small synthetic sources in JavaScript, TypeScript, Python and PHP. A specification changes the rows it fixes from
  the recorded loss to the wanted result in the same pull request.
- For every form and language: a **vulnerable**, a **safe** and an **unclear** case. A vulnerable case gives a record with the right
  source and operation. A safe case is never Protected for a wrong reason. An unclear case stays in Review and shows why.
- **Invented names.** Each family has rows in which the framework, driver or ORM has a name that occurs nowhere in `scan/` outside
  test files. The operation is still recorded where the source shows it, at least as Review. A test checks that the invented names do
  not occur in `scan/` outside test files.
- **Change off and on.** The property test of rule 1.2 runs for every specification that adds following, on the parity table and the
  saved applications.
- Unit tests sit beside the code in the language package. The judge is stubbed. No test calls a model. A form that a language lacks is a
  row marked "does not exist".

## 4. Offline comparison

**Saved applications** are the pinned sources in `src/` of the evaluation folder ([90, section 2](90-final-validation.md#2-the-evaluation-folder)),
scanned without a model with its `free.sh`. The two applications of [90, section 5](90-final-validation.md#5-applications-that-nobody-has-seen)
are never opened or scanned before that section.

Before the review, and again after the last fix:

1. Build the scanner from the parent commit and from the head.
2. Scan all saved applications without a model. Compare with `tools/recorddiff` of [02](package-1-following-code/02-parity-table.md):
   lost, new, changed.
3. **No record may be lost.** The only accepted losses are a field validation record whose field now reaches a query that names it,
   and the exceptions of [section 9](#9-exceptions-and-replaced-code). Each new and changed record is grouped by cause and explained.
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

## 9. Exceptions and replaced code

Every specification was read for steps that could make a value better known, drop a source, rename an ID or remove a record. Any
following that a later specification adds runs in the second walk of rule 1.2 and cannot do so. The rest is here.

| Spec | Step | Handling |
| --- | --- | --- |
| 03 | Equal gaps and evidence kept once; limits on dependencies and gaps (section 2) | Request bytes change, no source is dropped; paid check of 03 |
| 03 | The budget stops hostile code that today's walk cannot finish: records inside helpers called after the stop are lost | Named loss, entry gap `work_limit` |
| 03b | A record for which the first walk found no source takes the sources of the second walk: candidate ID and request change | By design; counted and in the paid check of the specification that adds the following |
| [Python reading repairs](../python-reading-repairs.md) | Python methods and imports of everything are followed before 03a and 03b, in one walk with limits of their own (owner, 2026-12-25) | **Exception.** It only adds records; an entry without a handler is replaced by the one with it |
| [Python reading repairs](../python-reading-repairs.md), slice 4 | A constant of another project file becomes known, and its gap goes (owner, 2026-12-25) | **Exception,** in the first walk. Each changed line is listed and read, with a paid check |
| 08 | Read standard functions give a known result and lose their gap; the shape rule | **Exception**, applied in the first walk |
| 11 | A value that can only be a listed literal loses its request source; the tested value of PHP `match` stops being a source | **Exception**, applied in the first walk |
| 12 | A local module with a package's name is no longer that package: records it gave are removed | Named loss, each listed |
| 13a | Entries whose path or verb is wrong today get the right one: entry name, IDs and requests change | **Exception**; matched by handler position, records equal apart from IDs |
| 25 | A path whose only source is a reply from a fixed or configured address is capped at Review; PHP stops treating a request's address as its reply | **Exception** |
| 26 | A guard for file name functions that can lead to Protected | **Exception** |
| 28 | Records on media attributes set to not applicable | **Exception** |
| S7, S12 | `compile` records whose result is never run; records that came only from a dead `exports` write | Named loss, each listed |
| 06, 07, 12, 13a, 14, 15, 18 to 22, 24, S6 | Old code replaced: `modelCallback`, `noteStoreAlias`, callee text comparisons, entry readers, the three column readers, the backwards origin search and owner words, record-access recognizers, ORM lists, setters, response readers, cookie readers, finder lists, the WSGI registry name | Only where records and requests are equal; otherwise the old code stays. A record of a removed recognizer keeps its contract and request bytes; a move to a new contract is a later change with its own paid check |
