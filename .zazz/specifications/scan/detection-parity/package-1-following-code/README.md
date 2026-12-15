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
| 03 | [Work budget](03-work-budget.md) | `scan-work-budget` | 02 | 24 | 02 | 100 | Step growth; saved applications under half the budget |
| 05 | [Choice statements](05-branch-paths.md) | `scan-branch-paths` | 03 | 14 | 03, S5 | 30 | Old `switch` tests unchanged |
| 06a | [Elements of collections](06-functions-and-elements.md) | `scan-loop-elements` | 05 | 14 | 05 | 30 | Grown records listed and judged |
| 13a | [Handler registration](13-handler-registration.md) | `scan-handler-registration` | 03 | 32 | 03, S3, S6 | 60 | No entry twice; no value-flow file changed |
| 04 | [Visible stops](04-visible-stops.md) | `scan-visible-stops` | 06a | 40 | 06a | 30 | Both readers load old and new reports |
| 06b | [Functions as values](06-functions-and-elements.md) | `scan-function-values` | 04 | 24 | 04 | 50 | Facts of old records equal |
| 07 | [Bindings and objects](07-bindings-and-objects.md) | `scan-bindings-and-objects` | 06b | 34 | 06b | 120 | Alias path removed, records equal |
| 08 | [Standard functions](08-standard-operations.md) | `scan-standard-operations` | 07 | 28 | 07, decision 1 | 150 | Shape rule blocks Protected |
| 09 | [Helper results](09-helper-results.md) | `scan-helper-results` | 08 | 16 | 08 | 40 | 24 result forms |
| 11 | [Fixed choices](11-fixed-choices.md) | `scan-fixed-choices` | 09 | 18 | 09, decision 1 | 60 | Every removed source read to its end |
| 13b | [Unknown frameworks](13-handler-registration.md#6-13b-a-framework-nobody-knows) | `scan-unknown-frameworks` | 11 | 16 | 11, 13a | 30 | Status stops at Review |
| 13c | [Django](13-handler-registration.md#7-13c-django) | `scan-django-entries` | `stage` | 12 | 13a, the owner's Django sample | 40 | Same-file views unchanged |
| | Validation of the package | | | | all above but 13c | 100 | See below |

A base given as a number means the branch of that specification; once it is merged, the base is `stage`. Paid total: 840 (800
without 13c). Pull requests: 12, and 13c.

## Order

| Wave | Lane A (value flow) | Lane B (entries) | Gate before the next wave |
| --- | --- | --- | --- |
| 0 | Open standalone fixes S3, S5 and S6, one at a time; S9 if the owner wants it now | | Merged, or moved into this package by the owner |
| 1 | 02 | | Table runs; `recorddiff` shows zero differences on two equal scans |
| 2 | 03 | | Hostile inputs under 2 seconds; no record lost; every saved application under half the budget |
| 3 | 05, then 06a | 13a | Rows of patterns 1, 3, 12, 13 and 14 have no `now`; no record lost |
| 4 | 04, then 06b, then 07 | | Rows of patterns 2 and 4 to 8 have no `now`; no record lost |
| 5 | 08, then 09, then 11, then 13b | | Rows of patterns 9, 10 and 29 and the invented framework rows have no `now`; issue 224 criteria met |
| 6 | Validation of the package | | Below |

**Smallest useful part.** Waves 0 to 3. It stops the scan time problem (03), brings back Flask applications built in a function,
handlers in other modules, Bottle decorators, WSGI applications and route chains (13a, S3, S6), values in choice statements (05) and
loop elements (06a). `stage` may rest after wave 3, after wave 4 and after wave 5.

**13c** waits for the owner's Django sample application. It runs when no open branch edits its files (listed in 13), at any point
after 13a. If the sample is not there when the package ends, 13c stays open and blocks nothing.

### What may run at the same time

Two specifications never run at once when they edit the same file. Before a lane-B branch starts, the lead compares its planned files
with the open lane-A branch (`git diff --name-only`); a shared file means wait.

- **Value-flow files**, edited by every lane-A specification: `langjs/flow.go`, `conditional_flow.go`, `helper_flow.go`;
  `langpy/values.go`, `calls.go`, `control.go`, `join.go`, `flow.go`; `langphp/values.go`, `calls.go`, `control.go`, `flow.go`. So
  lane A is one stack.
- **13a** edits the entry files: `langjs/analysis.go`, `modules.go`, `routes.go`, `router_mounts.go`, `dynamic_registrations.go`,
  `node_http.go`; `langpy/routes.go`, `entry_adapters.go`, `dynamic_registrations.go`, `dynamic_factories.go`, `input_adapters.go`, and
  the new `langpy/framework_lines.go`.
  None is a value-flow file, so 13a runs beside 05 and 06a. If 13a needs a value-flow file, it waits until lane A is between branches.
- **13b** adds a source kind to the value-flow files, so it is the last branch of lane A and never runs beside another lane-A branch.
- **Never at the same time**: any merge during a paid check of another branch.

## Validation of the package

After the last merge of the package, on `stage`, against the commit where the package started:

1. Offline comparison of all saved applications ([contract, section 4](../contract.md#4-offline-comparison)). Pass: no lost record
   except the named losses of 08 and 11; every new and changed record grouped by cause.
2. Scan time of the largest saved application at most 10% higher; largest step count of any entry under half the budget.
3. Judged check of the changed records only: replay saved answers, send the new and changed requests, at most 100. Pass: the standard
   pass rule of the [contract](../contract.md#5-measurement-with-the-model).
4. The lead reports to the owner what is found now that was not found before, with the parity rows as evidence. Sample applications
   are not scanned with the model here; that is [90](../90-final-validation.md).

## Decisions for the owner

| # | Decision | Recommendation |
| --- | --- | --- |
| 1 | May 08 and 11 make values better known on purpose? Each has its own pass rule and paid check ([contract, rule 1.2](../contract.md#1-invariants)) | Yes. Without it, 08 ships only its missing request sources and 11 is dropped |
| 2 | Approve paid checks of at most 840 requests in this package, each specification under its own cap | Yes |
| 3 | 13c waits for the Django sample; the package may end without it | Yes, as decided on 2026-12-15 |
| 4 | The general rule of 13a also gives entries for Django views in other modules and for `include`, tested on synthetic forms only; the Django line and the real test wait in 13c | Yes. Leaving Django out of a general rule would need Django-specific code to exclude it |

## Start prompt

Paste into a new session in the worktree for this package. Replace each `<...>` first.

```text
You lead package 1 (following code) of the detection parity plan of Zazzles Code Scan.
Worktree lane A: <path>. Worktree lane B: <path, or "none">. Evaluation folder: <path>. Integration branch: stage.
Read AGENTS.md, then .zazz/specifications/scan/detection-parity/README.md, contract.md and package-1-following-code/README.md.
Then only the specification you start, with its required reading.
State: standalone fixes merged: <list>. Owner's answers to the decisions of this package: <1 to 4>.
Check pwd, branch, status and worktree list. Compare stage with the specifications; correct a cited line that moved, as contract
section 8 says. Follow the waves and gates of the package README. Contract section 7 holds the rules for agents, money and reports.
Start: tell me the state in five sentences with the agents table for waves 0 to 2, then begin with the first open item.
```

## Change log

- 2026-12-15 · Package formed from review 1 of the plan: smallest useful part first, 13a right after 03, 06 split in two, 13b last.
