# Package 2: records and access

Part of the [detection parity plan](../README.md). Rules for every specification: [shared contract](../contract.md). Starts after
[package 1](../package-1-following-code/README.md) is merged, apart from the two experiments.

## Goal

When the request chooses which record an operation reads, changes or deletes, Code Scan shows a claim about permission, for SQL with
any driver, document databases, ORMs and lists in memory, in all three languages. Operations are recognized by the function they reach,
not by how the code names them. One experiment decides the new question; another decides whether a closed question can replace lists
of library names.

## Specifications

| # | Specification | Branch | Base | Est. files | Needs | Paid, at most | Boundary check |
| --- | --- | --- | --- | ---: | --- | ---: | --- |
| 17 | [Experiment: access and fields](17-experiment-access-and-fields.md) | `parity-experiment-access` | `stage` | results only | decision 1 | 490 | No scanner file changes |
| 29 | [Experiment: package calls](29-experiment-package-operations.md) | `parity-experiment-packages` | `stage` | results only | decision 1, after 17 | 270 | No scanner file changes |
| 14 | [Statement columns](14-statement-columns.md) | `scan-statement-columns` | `stage` | 18 | package 1 | 0 | Zero differences in records and requests |
| 16 | [Entry access](16-entry-access.md) | `scan-entry-access` | `stage` | 30 | package 1 | 0 | Every request byte-identical |
| 12 | [Operation names](12-operation-names.md) | `scan-operation-names` | `stage` | 35 | package 1 | 60 | A local module with a package's name |
| 15 | [Record operations](15-record-operations.md) | `scan-record-operations` | 12 | 40 | 12, 14, 16, result of 29 | 0 | No record or request changes |
| 18 | [Record access](18-record-access.md) | `scan-record-access` | 15 | 45 | 15, 16, result of 17 | 120 | Injection requests equal |
| | Validation of the package | | | | all above | 60 | See below |

A base given as a number means the branch of that specification; once it is merged, the base is `stage`. Paid total: 1,000. Pull requests: 5, and one result page for each experiment.

## Order

| Wave | Lane A | Lane B | Gate before the next wave |
| --- | --- | --- | --- |
| Any time after approval, also during package 1 | | 17, then 29 | Results written into the learnings and into 15 and 18 |
| 1 | 12 | 14, then 16 | No record lost; requests of 14 and 16 byte-identical |
| 2 | 15 | | Result of 29 applied; invented driver and ORM give equal facts in three languages |
| 3 | 18 | | Result of 17 applied; access records measured |
| 4 | Validation of the package | | Below |

`stage` may rest after wave 1 and after wave 3. 15 and 18 are one stack.

### What may run at the same time

- 12 edits the value-flow files (see [package 1](../package-1-following-code/README.md#what-may-run-at-the-same-time)), the package
  origin files (`langjs/package_origin*.go`) and `langjs/log_access.go`.
- 14 edits `parse/sql_text.go` and a new `parse/statement_facts.go`, and the three old column readers: `langjs/account.go`,
  `langphp/account_plain.go`, `langphp/authorization_plain.go`, `langpy/sql.go`.
- 16 edits the access readers (`langjs/express_access.go`, `langphp/symfony_access*.go`, new files for Python and plain PHP), the entry
  facts in `scan/internal/analysis` and both report readers.
- No two of them share a file, so 12 runs beside 14 and 16. Before each branch starts, the lead checks the planned files against the
  open branch of the other lane; a shared file means wait.
- 17 and 29 change no scanner file. Their paid runs do not overlap with a paid check of another branch.

## Validation of the package

On `stage` after the last merge, against the commit where the package started:

1. Offline comparison of all saved applications. Pass: no lost record except those 18 names (old recognizers replaced record by record
   with the same operation); each new record grouped by cause.
2. Scan time of the largest saved application at most 10% higher; the allowance of 03 not used up on any saved application.
3. Judged check of new and changed records only, at most 60 requests. Pass: the standard pass rule; no reachable record of the check
   set of 17 is Protected.

## Decisions for the owner

| # | Decision | Recommendation |
| --- | --- | --- |
| 1 | Approve the experiments: at most 490 requests for 17 and 270 for 29; the exact count after the requests are built | Yes, both, as soon as package 1 starts |
| 2 | If 17 passes its rule, may permission records be Confirmed? | Yes, for changing, deleting and reading a chosen record. Otherwise Review |
| 3 | If 29 passes, are lists of library names removed? | No, not in this plan. Removing a list while unknown packages stop at Review turns Confirmed records into Review. 29 adds Review records for unknown packages; lifting the cap for a kind is a later decision with its own measurement |
| 4 | Approve paid checks of at most 240 requests in the code of this package (12, 18, validation) | Yes |

## Start prompt

Paste into a new session in the worktree for this package. Replace each `<...>` first.

```text
You lead package 2 (records and access) of the detection parity plan of Zazzles Code Scan.
Worktree lane A: <path>. Worktree lane B: <path, or "none">. Evaluation folder: <path>. Integration branch: stage.
Read AGENTS.md, then .zazz/specifications/scan/detection-parity/README.md, contract.md and package-2-records-and-access/README.md.
Then only the specification you start, with its required reading.
State: package 1 merged at <commit>. Experiments: 17 <state>, 29 <state>. Owner's answers to the decisions of this package: <1 to 4>.
Check pwd, branch, status and worktree list. Compare stage with the specifications; correct a cited line that moved, as contract
section 8 says. Follow the waves and gates of the package README. Contract section 7 holds the rules for agents, money and reports.
Start: tell me the state in five sentences with the agents table for wave 1, then begin with the first open item.
```

## Change log

- 2026-12-15 · Package formed from review 1: 16 moved here from package 1; 16 writes a new field that only 17 and 18 read; experiments
  gate 15 and 18 only; pooled check set for 17.
