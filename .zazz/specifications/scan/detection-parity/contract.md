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
   The only exceptions are listed in the table below. Each has its own pass rule, its own paid check and the owner's approval in the
   decisions of its package. Nothing else may make a value better known, remove a source or move a status toward Protected.

   | Exception | Package | What it may do |
   | --- | --- | --- |
   | [08](package-1-following-code/08-standard-operations.md) standard functions | 1 | Give a read standard function a known result and remove its gap |
   | [11](package-1-following-code/11-fixed-choices.md) fixed choices | 1 | Remove a request source from a value that can only be a listed literal |
   | [25](package-3-check-families/25-service-replies.md) service replies | 3 | Cap a path whose only source is a reply from a fixed address at Review |
   | [26](package-3-check-families/26-file-name-controls.md) file name controls | 3 | Add a guard that can lead to Protected |
   | [28](package-3-check-families/28-browser-values.md) media attributes | 3 | Set a record on an attribute that runs no script to not applicable |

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
| Two tiers | Code that the scanner walks today spends from the budget and is never cut by later work. New following, added by a later specification, may start only while the steps used are below the budget minus a reserve of half the budget. Otherwise the new code is not entered, the call keeps today's value, and the entry gets an `unfollowed` stop (from 04 on) |
| Headroom | Each later specification reports the largest number of steps of any entry on all saved applications. It stays under half the budget |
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
3. **No record may be lost.** The only accepted losses are the ones a specification names in advance: a field validation record whose
   field now reaches a query that names it, and the losses of the exceptions in rule 1.2. Each new and changed record is grouped by
   cause and explained.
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
