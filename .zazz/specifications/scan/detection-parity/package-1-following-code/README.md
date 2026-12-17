# Package 1: following code

Part of the [detection parity plan](../README.md). Rules for every specification: [shared contract](../contract.md).

## Goal

Records that vanish today because the scanner stops reading come back, in JavaScript/TypeScript, Python and PHP: values set in a
choice statement, code in callbacks and loops, values stored in fields and objects, operations behind deep helpers, handlers
registered in a function or another module. No handler makes a scan run for minutes. Where reading stops, the report says so.
Everything here is the Go part; no question to the model changes, apart from the precision steps 08 and 11.

## Specifications

| # | Specification | Branch | Base | Est. files | Needs | Paid, at most | Boundary check |
| --- | --- | --- | --- | ---: | --- | ---: | --- |
| 02 | [Parity table and record comparison](02-parity-table.md) | `scan-parity-table` | `stage` | 15 | none | 0 | Only tests and a tool change |
| 03a | [Work budget](03-work-budget.md) | `scan-work-budget` | 02 | 24 | 02 | 100 | Measured table at 2 seconds; no record lost |
| 03b | [Two walks](03-work-budget.md#43-two-walks-and-the-merge) | `scan-two-walks` | 03a | 18 | 03a, its own refined specification and prototype | 0 | Second walk off: report equals the parent; test-only follower changes nothing of today |
| 05 | [Choice statements](05-branch-paths.md) | `scan-branch-paths` | 03b | 14 | 03b, S5 | 30 | Old `switch` tests unchanged |
| 13a | [Handler registration](13-handler-registration.md) | `scan-handler-registration` | 03a | 34 | 03a, S3, S6 | 60 | No entry twice; renamed entries matched |
| 06a | [Elements of collections](06-functions-and-elements.md) | `scan-loop-elements` | `stage` after 05 and 13a | 14 | 05, 13a | 30 | Property test of rule 1.2 |
| 04 | [Visible stops](04-visible-stops.md) | `scan-visible-stops` | 06a | 40 | 06a | 30 | Both readers load old and new reports |
| 06b | [Functions as values](06-functions-and-elements.md) | `scan-function-values` | 04 | 18 | 04 | 35 | Property test of rule 1.2 |
| 06c | [Producers that walk syntax](06-functions-and-elements.md) | `scan-callback-producers` | 06b | 12 | 06b | 15 | Property test of rule 1.2 |
| 07 | [Bindings and objects](07-bindings-and-objects.md) | `scan-bindings-and-objects` | 06c | 34 | 06c | 120 | Alias path removed only with equal records |
| 08 | [Standard functions](08-standard-operations.md) | `scan-standard-operations` | 07 | 28 | 07, decision 1 | 150 | Shape rule blocks Protected |
| 09 | [Helper results](09-helper-results.md) | `scan-helper-results` | 08 | 16 | 08 | 40 | 24 result forms |
| 11 | [Fixed choices](11-fixed-choices.md) | `scan-fixed-choices` | 09 | 18 | 09, decision 1 | 60 | Every removed source read to its end |
| 13b | [Unknown frameworks](13-handler-registration.md#6-13b-a-framework-nobody-knows) | `scan-unknown-frameworks` | 11 | 16 | 11, 13a | 30 | Never Protected; an unsafe answer can be Confirmed |
| | Validation of the package | | | | all above | 100 | See below |

A base given as a number means the branch of that specification; once it is merged, the base is `stage`. 03b builds the two walks and
the merge of [contract rule 1.2](../contract.md#1-invariants). Every later specification here switches
its following on in the second walk only. Paid total: 800. Pull requests: 14.

## Order

| Wave | Lane A (value flow) | Lane B (entries) | Gate before the next wave |
| --- | --- | --- | --- |
| 0 | Standalone fix S5, the one that is open (S3 is merged); S9 if the owner wants it now | | Merged, or moved into this package by the owner |
| 1 | 02 | | Table runs; `recorddiff` shows zero differences on two equal scans |
| 2 | 03a, then 03b | 13a may start after 03a | Every form of the measured table in 03 under 2 seconds; no record lost; the property test holds on all saved applications |
| 3 | 05, then 06a after 13a | 13a | Rows of patterns 1, 3, 12, 13 and 14 have no `now`; no record lost apart from the renamed entries of 13a |
| 4 | 04, then 06b, 06c, 07 | | Rows of patterns 2 and 4 to 8 have no `now`; no record lost |
| 5 | 08, then 09, then 11, then 13b | | Rows of patterns 9, 10 and 29 and the invented framework rows have no `now`; issue 224 criteria met |
| 6 | Validation of the package | | Below |

**Smallest useful part.** Waves 0 to 3. 03a alone already stops the scan time problem. The rest builds the two walks (03b), brings back Flask applications built in a function,
handlers in other modules, Bottle decorators, WSGI applications and route chains (13a, S3, S6), values in choice statements (05) and
loop elements (06a). `stage` may rest after wave 3, after wave 4 and after wave 5.

**13c** (Django) is open after the plan: it waits for the owner's Django sample application and is not counted here.

### What may run at the same time

Two specifications never run at once when they edit the same file. Before a lane-B branch starts, the lead compares its planned files
with the open lane-A branch (`git diff --name-only`); a shared file means wait.

- **Value-flow files**, edited by every lane-A specification: `langjs/flow.go`, `conditional_flow.go`, `helper_flow.go`;
  `langpy/values.go`, `calls.go`, `control.go`, `join.go`, `flow.go`; `langphp/values.go`, `calls.go`, `control.go`, `flow.go`. So
  lane A is one stack.
- **13a** edits the entry files: `langjs/analysis.go`, `modules.go`, `routes.go`, `router_mounts.go`, `dynamic_registrations.go`,
  `node_http.go`; `langpy/routes.go`, `entry_adapters.go`, `dynamic_registrations.go`, `dynamic_factories.go`, `input_adapters.go`, and
  the new `langpy/framework_lines.go`. It also edits one value-flow file, `langpy/values.go:244-246` (the names of request parts),
  which 06a edits too. So 13a runs beside 05, and 06a starts after 13a is merged.
- **13b** adds a source kind to the value-flow files, so it is the last branch of lane A and never runs beside another lane-A branch.
- **Never at the same time**: any merge during a paid check of another branch.

## Validation of the package

After the last merge of the package, on `stage`, against the commit where the package started:

1. Offline comparison of all saved applications ([contract, section 4](../contract.md#4-offline-comparison)). Pass: no lost record
   except the named losses of the [contract table](../contract.md#1-invariants) for this package; every new and changed record grouped
   by cause.
2. Scan time within the package limits of the [contract](../contract.md#2-performance).
3. Judged check of the changed records only: replay saved answers, send the new and changed requests, at most 100. Pass: the standard
   pass rule of the [contract](../contract.md#5-measurement-with-the-model).
4. The lead reports to the owner what is found now that was not found before, with the parity rows as evidence. Sample applications
   are not scanned with the model here; that is [90](../90-final-validation.md).

## Decisions for the owner

| # | Decision | Recommendation |
| --- | --- | --- |
| 1 | May 08 and 11 make values better known on purpose, and may 13a rename entries whose path or verb is wrong today? Each has its own pass rule ([contract, rule 1.2](../contract.md#1-invariants)) | Yes. Without it, 08 ships only its missing request sources, 11 is dropped, and 13a keeps today's wrong paths and verbs |
| 2 | Approve paid checks of at most 800 requests in this package, each specification under its own cap | Yes |
| 3 | The general rule of 13a also gives entries for Django views in other modules and for `include`, tested on synthetic forms only; the Django line and the real test wait in 13c | Yes. Leaving Django out of a general rule would need Django-specific code to exclude it |
| 4 | 13a counts a literal as a path only by its shape, for every package (lead default, 2026-12-15): empty, starting with `/` or `^`, containing `/`, or holding a placeholder; other texts only inside a table. It costs entries such as Django `urlpatterns.append(path("about", v))`, which no reader finds today either | Yes |

**Answers of the owner, 2026-12-16.** The package may start.

- Decision 1: yes for 13a, which may correct paths and verbs that are wrong today. 08 and 11 were not part of the question; ask before wave 5.
- Decision 2: yes, at most 800 paid requests.
- Decision 3: yes, Django included. The owner's Django sample application is in work, so 13c still waits.
- Decision 4 stays the default of the lead.
- **Release 1.1.0 waits until routes are reliable in all three languages, Node, Python and PHP. Node is built first:** Express above all, then Next.js, Hapi, Fastify and the others, with general rules
  and as little as possible for a single framework. Next.js is supported explicitly, because its routes come from files ([issue 271](https://github.com/zazzcode/zazzles/issues/271)). This is the JavaScript part of 13a with the loops of 06a that it needs.
  Before it is built, an analysis compares the approaches and says what "reliable" is measured by.
- **The same general solution is wanted for Python and PHP,** Symfony included, and is part of the release condition ([issue 272](https://github.com/zazzcode/zazzles/issues/272)). The analysis covers the three languages together, so that
  the rule is one and only its reading of the syntax differs.

## Start prompt

Paste into a new session in the worktree for this package. Replace each `<...>` first.

```text
You lead package 1 (following code) of the detection parity plan of Zazzles Code Scan.
Worktree lane A: <path>. Worktree lane B: <path, or "none">. Evaluation folder: <path>. Integration branch: stage.
Read AGENTS.md, then .zazz/specifications/scan/detection-parity/README.md, contract.md and package-1-following-code/README.md.
Then only the specification you start, with its required reading, and sections 2 and 3 of 90-final-validation.md (saved
applications, PINS.txt, bin/free.sh, bin/judged-entry.sh). Never open or scan the applications of section 5 of 90.
State: standalone fixes merged: <list>. Owner's answers to the decisions of this package: <1 to 4>.
Check pwd, branch, status and worktree list. Compare stage with the specifications; correct a cited line that moved, as contract
section 8 says. Follow the waves and gates of the package README. Contract section 7 holds the rules for agents, money and reports.
Start: tell me the state in five sentences with the agents table for waves 0 to 2, then begin with the first open item.
```

## Change log


- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
- 2026-12-15 · Review 4: 03 split into 03a and 03b. Review 5: the key of the merge; `recorddiff` matches renamed entries.
- 2026-12-15 · Review 6 and the owner's decision: the merge compares operations, not call paths; 03b is refined, prototyped and reviewed
  before it is built.
- 2026-12-16 · Owner: the package may start, with up to 800 paid requests. Routes of Express and Hapi come first (issue 271).
