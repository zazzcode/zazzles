# Shared contract of the detection parity package

Every specification in this folder follows these rules. It states only what differs. Parent: [plan](README.md).

## 1. Invariants

0. **General first, names last.** A specification first uses what the language defines, then the project's own code and data model, then the
   package origin with a closed question to the model. A framework, library or driver name is the last choice and needs a reason in the section
   "What stays specific, and why". An unknown name gives a record, at least Review, with a visible note, and never silence. A new driver or library
   needs no scanner change. Where general code replaces specific code, the old code is removed in this package, after the comparison shows no lost
   record. The counts and the limits of this goal are in [specific code](specific-code.md).
1. **Define once, bind per language.** A transfer, an operation or a fact has one neutral definition in this folder and one Go
   type or table in `scan/internal/parse` or `scan/internal/analysis`. Each language package only binds its syntax to it.
   No question, policy or recommendation branches on a language, framework, driver or package.
2. **Following code only adds** ([standard](../../../standards/scan-design.md#following-more-code-only-adds-records)). Reading more code adds records and sources. Every earlier
   record stays, with the same or more sources and its gaps, and none moves closer to Protected. A call that is followed for the first time keeps the value that it had
   while it was not followed; only what is inside the function is added. Several versions of the last fix failed before this rule.
   **Precision steps** are the exception: [08](08-standard-operations.md), [11](11-fixed-choices.md) and [26](26-file-name-controls.md) make a value better known on purpose, because the code was read to its end.
   Nothing else in the package does. Each has its own pass rule and paid check, and the owner approves the exception first ([decision 9](README.md#decisions-for-the-owner)).
3. **Known safe forms only.** A rule lists forms whose effect the language or a verified contract defines. Everything else is
   unknown. No rule lists dangerous shapes.
4. **Nothing silent.** A place where analysis stops leaves a gap with its reason and position, on the record or on the entry.
   From specification 04 on, the gap also names the operations found behind it.
5. **Go establishes facts, the model judges.** Facts follow [scan design](../../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite).
   A guard that Go lists is evidence, never a verdict. An absence says what was read and within which bound.
6. **Requests stay still.** What is sent and how a question is written follows [requests to the decision model](../../../standards/decision-model-requests.md). A request whose record is not meant to change keeps its bytes. A changed question, choice, contract
   text or fact text needs a new protocol or contract version, chosen per record, and a paid measurement (section 5).
7. **Saved reports stay readable.** New saved fields are optional. The scanner's report validation and the Agent reader in
   `agent/internal/codescan` accept them in the same change. Finding IDs, Use IDs and work IDs do not move.
8. **No sample in the design.** No application name, route, helper, field or expected label in code, prompt, guide, fixture or
   specification. Only [90](90-final-validation.md) and results pages may name applications.

## 2. Performance

Performance is a requirement with numbers. [03](03-work-budget.md) builds the counter. Until it is merged, no other specification
that walks code is implemented.

| Rule | Value |
| --- | --- |
| Work counter | Every evaluated syntax node, joined member and copied dependency spends one step of the entry's budget |
| Budget per entry | The value 03 sets from measurement. New readers spend from it and never bring a counter of their own without a stated reason |
| Values | At most 64 dependencies, 64 different gaps and 128 different evidence items for one value. Equal items are kept once |
| Joins | All arms of one statement join once. A join never copies a list without removing equal items |
| Walks | Each specification names the cost of every new walk in terms of nodes, calls or arms, its bound, and what happens at the bound |
| Forbidden | A walk whose cost grows with the number of paths, of arm combinations or of nested copies of a value |
| At a bound | Keep the broad fallback and the gap, name the operations behind the stop (04), continue with the next entry. No crash, no partial report |
| Scan time | At most 10% over the base on the largest saved application and at most 1 second more on any other, same machine, best of three |
| Request size | Median and largest request of each touched family: at most 5% over base, and no record newly over the request limit |

Tests assert **counted steps**, not time, because [testing](../../../standards/testing.md#6-concurrency) forbids asserting on time. Each
specification that walks code has a hostile input test: doubling the input must not raise the steps more than 2.5 times,
and the steps stay under the budget. The measured wall time goes into the pull request, with a limit of 2 seconds for each hostile
input.

## 3. Tests

- **Parity table.** From [02](02-parity-table.md) on, every pattern has rows in one shared table test that runs the whole offline scan
  on small synthetic sources in JavaScript, TypeScript, Python and PHP. A specification changes the rows it fixes from the recorded
  loss to the wanted result in the same pull request.
- For every form and language: a **vulnerable** case, a **safe** case and an **unclear** case. A vulnerable case gives a record with the
  right source and operation. A safe case is never Protected for a wrong reason. An unclear case stays in Review and shows why.
- **Invented names.** Each family has rows for JavaScript, Python and PHP in which the framework, driver or ORM has a name that exists nowhere
  in our code. The operation must still be recorded where it can be read from the source, at least as Review. A test checks that the invented
  names do not occur in `scan/` outside test files.
- **Change off and on.** Each step that follows more code has a switch that only tests can set. A property test scans generated forms with the switch off and on and requires
  rule 1.2 for every record: it stays, with the same or more sources and gaps, and no status closer to Protected. With the switch off, the result equals the parent commit.
- A form that a language does not have is written down as "does not exist", not left out.
- Unit tests sit in the language package, beside the code. The judge is stubbed. No test calls a model.
- Negative tests prove rule 1.2: a shadowed name, a reassigned function, an unreadable part and a reached bound keep today's result.

## 4. Offline comparison

Before the review, and again after the last fix:

1. Build the scanner from the parent commit and from the head.
2. Scan all saved applications without a model and compare the records with the tool of [02](02-parity-table.md): lost, new, changed.
3. **No record may be lost.** The only accepted exception is a record that the specification names in advance: a field validation record
   whose field now reaches a query that names it, or a record whose only source is proven not to come from the request (11) or never was one (25). Each new and changed record is grouped by cause and explained.
4. Request digests of families and languages that the specification does not touch are equal.
5. Report steps, scan time and request sizes against section 2.

The lead runs this and gives the implementer the counts and a synthetic form of each problem. **An implementer does not open the
answer keys, result tables, checks or per-record results of the saved applications.**

## 5. Measurement with the model

A paid check is needed when a question, a choice, a contract text, a fact text or the bytes of an already judged request change,
and for every new kind of judged record. The rules are those of [scan design](../../../standards/scan-design.md#experiments-and-measurement) and of
[measuring a change to a request](../../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question). For this package:

- The judge is `gpt-6-luna`. One attempt for each request. The pass rule and the exact request count are written into the run log
  before the first request. A failed run is not repeated with a new rule.
- Two sides always: forms that must be found and forms that must not. Add the same requests with one neutral sentence.
- **Standard pass rule**, unless the specification has its own: every known positive of the check is a finding or stays in Review; none
  becomes Protected; no finding of the same requests before the change is lost; and wrong findings do not rise by more than the
  neutral sentence moves.
- When the rule fails, the change is reverted or ships in the fallback that its specification names. Both are recorded in
  `.zazz/learnings/detection-generalization/`.
- Requests for a typical application: each specification states how many more it adds. Go settles a point without a request when the
  record has no request value in the deciding place, when the entry can accept no request, or when the operation does not exist.
  The plan's [table](README.md#requests-to-the-decision-model) keeps the sum.

## 6. Review, commits and evidence

- One branch, one draft pull request, one independent review, then its fixes, before the next branch that builds on it.
  [PR process](../../../standards/pr-process.md#review-before-stacking).
- One implementer writes in a worktree. The owner creates worktrees. Nobody merges, force-pushes or rebases a pushed branch.
- Count the files with `go run ./tools/prsize -base <base>` before opening the draft and after each push.
- Evidence in the pull request: the commands of the [contributor guide](../../../../docs/contributing.md#verification) with results
  (`gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -race ./...`, the document checks), the offline comparison, the
  steps and times, and the paid check when one is needed.
- Documents change in the same pull request: the analysis guide of the family, its detection capability page, the language support
  page, and the [inventory](inventory.md) rows that are no longer true.

## 7. Agents

Implementers and reviewers are Opus. An implementer never reviews its own change. Every message that starts or reports agents shows a
table with agent, role and model, and every agent description begins with the model, for example `[opus] 05 implementer`. No agent
gets its own worktree or clone.

## 8. When a specification is wrong

A reader who finds that a cited line says something else stops, opens the line, corrects the specification in place and adds a dated
line to its change log. A correction that changes the behavior, the limits or the pass rule goes to the owner first.
