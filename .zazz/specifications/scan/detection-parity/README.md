# Detection parity: one level of detection in JavaScript/TypeScript, Python and PHP

A work package of specifications for a separate session. It closes the gaps between the languages in a general way, for every application, with as little framework
specific code as possible. Nothing in this folder is implemented yet.

**Owner's request, 2026-12-15.** Level out what each language detects. Build a general list of the missed patterns, then a plan and specifications. Include Zazzles issue 224.
Solutions are general, fast, and use the decision model as the judge.

| Read | For |
| --- | --- |
| [Patterns](01-patterns.md) | What is missed, in which language, why, and whether Go or the decision model has to change |
| [Specific code](specific-code.md) | What Code Scan knows by name today, and what can replace it |
| [Shared contract](contract.md) | Rules for every specification: invariants, performance, tests, comparison, measurement, agents |
| [Inventory](inventory.md) | Facts for each family and language, with file and line |
| [Standalone fixes](standalone-fixes.md) | Small fixes that come first |
| [Start prompt](START-PROMPT.md) | The text that starts the session |

## Goal

1. **General first.** The decision model and general patterns do the work, so that a new framework, database or library needs no scanner change. Every adapter is upkeep. This is the first design rule of the package
   ([contract, rule 0](contract.md#1-invariants)). Sources: [scan design](../../../standards/scan-design.md#go-establishes-facts-the-model-judges), [rules for requests to the model](../../../standards/decision-model-requests.md), the evidence in the
   [learnings](../../../learnings/detection-generalization/README.md).
2. **Equal level.** The same code form gives the same kind of record in each language that has the form.
3. **Nothing silent.** Where analysis stops, the report says where and what lies behind it.
4. **Never less safe.** No known weakness is marked Protected, and no record is lost.

### How success is measured

| Measure | Today | Goal at the end |
| --- | --- | --- |
| Parity table rows with a known loss | filled by 02 | 0 for the forms in this package |
| Known weaknesses missed in the twelve applications | 17 | at most 3 |
| Known weaknesses outside a check's form or language | 95 | about 27: the 68 that this package covers are found |
| Known weaknesses marked Protected | 0 | 0 |
| Share of wrong findings | first round | not higher |
| Specific entries in these families | 86 | at most 71 |
| Scan time of the largest saved application | 38 to 57 seconds | not more than 10% higher |
| A handler with 40 optional filters | does not finish in Python and PHP | under 2 seconds |
| Requests for a typical application | median 27 | about 60 to 90, each new one small |

Not covered by this package: checks that exist in no language, new precise framework connectors, and the topics listed [at the end of the patterns](01-patterns.md#not-in-this-package).

## Go or decision model?

Of 37 patterns, 33 need the Go part. 21 need nothing else. 11 also need other text in the request, and 4 need a changed question or a new one. All 17 misses of the first round are Go: the model never saw them. So the plan first follows the code, then recognizes the operation, then asks.
Details are in [the patterns](01-patterns.md#the-answer-to-the-owners-question).

What the model does in this package: it judges permission for a record that the request chooses ([17](17-experiment-access-and-fields.md)), and says what a call into an unknown library does ([29](29-experiment-package-operations.md)). Both are experiments with a fixed rule, and
each has a fallback that still shows the record without a request.

## Specifications

| # | Specification | Patterns | Delivers | New question to the model |
| --- | --- | --- | --- | --- |
| 02 | [Parity table and comparison](02-parity-table.md) | all | One test table for the three languages, the record comparison, the register of specific entries | no |
| 03 | [Work budget](03-work-budget.md) | 11 | No handler runs away | no |
| 04 | [Visible stops](04-visible-stops.md) | 8, 37 | Deeper helpers; the report names what was not followed | no |
| 05 | [Choice statements](05-branch-paths.md) | 1 | `switch` and `match` | no |
| 06 | [Functions and elements](06-functions-and-elements.md) | 2, 3 | Callbacks, local functions, loops | no |
| 07 | [Bindings and objects](07-bindings-and-objects.md) | 4, 5, 6 | Fields, destructuring, project classes | no |
| 08 | [Standard functions](08-standard-operations.md) | 10 | Built-ins of each language; issue 224 | no, requests get shorter |
| 09 | [Helper results](09-helper-results.md) | 9 | Output of unmodeled calls | no |
| 10 | [Choice evidence](10-choice-evidence.md) | 1 | Evidence for each arm; issue 168 | no, evidence text |
| 11 | [Fixed choices](11-fixed-choices.md) | 29 | Selection from a literal list | no |
| 12 | [Operation names](12-operation-names.md) | 15, 16 | Imports anywhere, aliases, library objects | no |
| 13 | [Handler registration](13-handler-registration.md) | 12, 13, 14 | Factories, views in other modules, unknown frameworks | no |
| 14 | [Statement columns](14-statement-columns.md) | base | One reader for columns in SQL | no |
| 15 | [Record operations](15-record-operations.md) | base | One fact for SQL, documents, ORMs and lists | after 29 |
| 16 | [Entry access](16-entry-access.md) | 18 | Checks before an operation; who the caller is | no |
| 17 | [Experiment: access and fields](17-experiment-access-and-fields.md) | 17, 20 | Decision | **yes**, tested here |
| 18 | [Record access](18-record-access.md) | 17 | Permission for a chosen record | from 17 |
| 19 | [Field writes](19-field-writes.md) | 19, 20 | Mass assignment and sensitive fields | from 17, part B |
| 20 | [Credential storage](20-credential-storage.md) | 21 | Digest and plain passwords | one new answer |
| 21 | [State exposure](21-state-exposure.md) | 22, 23 | State, traces and credentials in responses | no |
| 22 | [Settings](22-settings.md) | 24 | Cookies, debug, CSRF, deployment files | no, neutral text |
| 23 | [Document databases](23-document-databases.md) | 25 | MongoDB in Python and PHP | no, neutral text |
| 24 | [Account flows](24-account-flows.md) | 26 | Account existence, weak recovery | no |
| 25 | [Service replies](25-service-replies.md) | 27 | Replies as a source, one status rule | no |
| 26 | [File name controls](26-file-name-controls.md) | 28 | `basename` and similar | reworded choice |
| 27 | [Library evidence](27-library-evidence.md) | 30 | Import and version in the request | no, evidence |
| 28 | [Browser values](28-browser-values.md) | 31, 32, 33 | URL attributes, router, scripts in pages | no |
| 29 | [Experiment: package calls](29-experiment-package-operations.md) | 15, 17 | Decision about name lists | **yes**, tested here |
| 90 | [Final validation](90-final-validation.md) | | Twelve applications, two unseen ones, samples, summary | no |

02, 03, 04, 14 and 17 are complete in detail, as are 05 to 07, 13 and 29. The others say where they depend on an earlier result. The lead completes such a file in place, and has it reviewed, before its branch starts.

## Order

```mermaid
flowchart LR
  S[Standalone fixes] --> A02[02 table]
  A02 --> A03[03 budget] --> A04[04 stops]
  A02 --> A14[14 columns]
  A02 --> E17((17 experiment))
  A04 --> A05[05] --> A06[06] --> A07[07]
  A04 --> A13[13a, 13b] --> A16[16]
  E17 --> E29((29 experiment))
  A07 --> A08[08] --> A09[09] --> A11[11] --> A10[10]
  A07 --> A26[26, 27]
  A10 --> A12[12] --> A15[15] --> A18[18]
  A14 --> A15
  E29 --> A15
  A16 --> A18
  E17 --> A18
  A10 --> A28[28]
  A18 --> A19[19] --> A20[20] --> A21[21] --> A22[22] --> A24[24] --> A23[23]
  A15 --> A25[25]
  A23 --> V90[90]
  A25 --> V90
  A28 --> V90
  A26 --> V90
```

### Waves and gates

| Wave | Lane A, stacked | Lane B, beside it | Gate before the next wave |
| --- | --- | --- | --- |
| 0 | [Standalone fixes](standalone-fixes.md), one at a time | | S1, S2, S3, S5 and S6 merged, or the owner moves one into this plan |
| 1 | 02 → 03 → 04 | after 02: 14. Without code: experiment 17 | Hostile inputs under 2 seconds; no lost record; the result of 17 is written down |
| 2 | 05 → 06 → 07 | 13a → 13b → 16. Without code: experiment 29 | Parity rows 1 to 8 and 12 to 14 green; the result of 29 is written down |
| 3 | 08 → 09 → 11 → 10 | 26, then 27 | Issues 224 and 168 met; no finding moved toward Protected |
| 4 | 12 → 15 → 18 | 28 | Invented driver and ORM recorded in three languages; access records measured |
| 5 | 19 → 20 → 21 → 22 → 24 → 23 | 25 | Register at most 71 entries; all families have Python rows |
| 6 | 90 | | The owner has the summary |

After waves 2, 4 and 5 `stage` is in a good state to pause: each merged piece is complete and nothing half-built is left behind. After wave 2 most known misses are gone. After wave 4 the largest group, permission for chosen records, is covered.

### What is stacked, what can run beside, and what must not

- **Stacked, because they change the same files**: 03 to 11 change the value flow of the three languages (`langjs/flow.go`, `helper_flow.go`, `langpy/calls.go`, `values.go`, `control.go`, `langphp/calls.go`, `values.go`, `control.go`). 15, 18 and 19 build on each other's facts. 19 to 24 change `judge/client.go`, `analysispacks/families.go` and the
  catalog.
- **Can run beside**: 14 (only `parse` and the three old column readers), 13 and 16 (entries and access), 26 to 28 (path, sanitizer and browser files), and both experiments, which change no code.
- **Never at the same time**: two specifications of lane A; 12 with any of 03 to 11; 13 with 12; 14 with 15 or 20; two of 19 to 24; 25 with 12; 26 or 27 with 10, because both change judged requests; any merge during a paid measurement of another branch.
- **Two lanes need two worktrees.** The owner creates them. One implementer writes in each. With one worktree the plan still works: finish lane A of a wave, then lane B.
- The owner's rule holds in both lanes: one review and its fixes for each draft before the next branch that builds on it.

## Pull requests

Counted files are estimates. Every branch meets the [shared contract](contract.md); the last column names the extra boundary check.

| # | Branch | Base | Est. files | Needs | Boundary check |
| --- | --- | --- | ---: | --- | --- |
| 02 | `scan-parity-table` | `stage` | 15 | wave 0 | Only test files and a tool |
| 03 | `scan-work-budget` | 02 | 24 | 02 | Step growth, request digests |
| 04 | `scan-visible-stops` | 03 | 45 | 03 | Both readers load old and new reports |
| 14 | `scan-statement-columns` | 02 | 18 | 02 | Zero differences in records and requests |
| 05 | `scan-branch-paths` | 04 | 14 | 04, S5 | Old `switch` tests unchanged |
| 06 | `scan-functions-and-elements` | 05 | 32 | 05 | Facts of old records equal |
| 07 | `scan-bindings-and-objects` | 06 | 34 | 06 | Alias path removed |
| 13a | `scan-handler-registration` | `stage` | 32 | 04, S3, S6 | No entry twice |
| 13b | `scan-unknown-frameworks` | 13a | 16 | 13a | Status stops at Review |
| 16 | `scan-entry-access` | 13b | 30 | 13b | Express and Symfony requests equal |
| 08 | `scan-standard-operations` | 07 | 28 | 07 | Shape rule blocks Protected |
| 09 | `scan-helper-results` | 08 | 16 | 08, S1 | 24 result forms |
| 11 | `scan-fixed-choices` | 09 | 18 | 09 | Every removed source was read to its end |
| 10 | `scan-choice-evidence` | 11 | 20 | 11 | Finding IDs equal |
| 26 | `scan-file-name-controls` | `stage` | 16 | wave 2 | Other path requests equal |
| 27 | `scan-library-evidence` | `stage` | 24 | 26 | Requests without a library equal |
| 12 | `scan-operation-names` | `stage` | 35 | wave 3 | Local module with a package's name |
| 15 | `scan-record-operations` | 12 | 40 | 12, 14, 29 | No record or request changes |
| 18 | `scan-record-access` | 15 | 45 | 15, 16, 17 | Injection requests equal |
| 28 | `scan-browser-values` | `stage` | 30 | wave 3 | Only media attributes change status |
| 19 | `scan-field-writes` | 18 | 30 | 18, 17 B | Register goes down |
| 20 | `scan-credential-storage` | 19 | 26 | 19, S2 | Hint only stays Review |
| 21 | `scan-state-exposure` | 20 | 32 | 20 | Old requests equal |
| 22 | `scan-settings` | 21 | 36 | 21 | PHP requests equal |
| 24 | `scan-account-flows` | 22 | 30 | 22 | Old requests equal |
| 23 | `scan-document-databases` | 24 | 24 | 15, 24 | JavaScript requests equal |
| 25 | `scan-service-replies` | `stage` | 24 | 12 | One status rule |
| 90 | three document branches | `stage` | see 90 | all | See 90 |

No pull request is planned at the cap. 04, 13 and 18 are the largest and name their split. The bottom branch of a stack targets `stage`; a branch whose base has merged targets `stage` too. While a wave is half merged, `stage` works as before: later parts only read facts that earlier ones save.

## Requests to the decision model

The first round judged a median of 27 records for each application, between 2 and 640. Expected additions for a typical application. All numbers here are estimates; each specification measures its own before merging:

| Specification | More requests | Go settles without a request |
| --- | ---: | --- |
| 05, 06, 07, 12 | 0 to 35 together, for operations that were invisible | Values without a request source |
| 13 | the records of entries that were missing | Nothing found means nothing sent |
| 18 | 5 to 20 | No request value selects; the entry accepts no request; equal operations share one request |
| 19 | 2 to 12 | A proven privilege role; a write without request fields |
| 20, 21, 22, 24 | 0 to 16 together | Equal answer lists; safe values of settings |
| 23 | 0 to 10, only with MongoDB | |
| 25, 26, 27, 28 | 0 to 5 together, some fewer | Media attributes; replies of fixed services |
| 15 with 29, if it passes | 5 to 25 small ones | Equal package, member and argument share one request |

Paid checks during the work: at most 840 requests for the two experiments and at most 2,100 for all other specifications together, each with its own cap. The final validation comes on top.

## How each step is verified

1. Synthetic rows in the parity table for the three languages, with a vulnerable, a safe and an unclear form, and with invented names.
2. Counted steps for hostile inputs; measured times in the pull request.
3. Offline comparison of all saved applications before and after: no lost record, every difference explained by the lead.
4. A paid check with the rule and count fixed before, where requests, questions or judged records change.
5. One independent review, then the fixes, then the owner merges.
6. At the end [90](90-final-validation.md): twelve known applications and two that nobody has seen.

## The fix queue of the earlier session

| Queue item | Where now |
| --- | --- |
| 1 module calls, 2 password rule, 3 route chains, 6 WSGI, 8 PHP joins, 10 `compile`, 11 manifest | [Standalone fixes](standalone-fixes.md). 1, 2, 3, 6 and 8 must be merged first |
| 1b output of unmodeled queries | [09](09-helper-results.md) |
| 1c work budget | [03](03-work-budget.md) |
| 3a `switch` and `match`, and 12 evidence for each path | [05](05-branch-paths.md), [10](10-choice-evidence.md) |
| 4 Python helper depth and functions as arguments | [04](04-visible-stops.md), [06](06-functions-and-elements.md) |
| 5 inline callbacks, issue 224 | [06](06-functions-and-elements.md), [08](08-standard-operations.md) |
| 7 `await import` | [12](12-operation-names.md) |
| 9 URL attributes and browser values | [28](28-browser-values.md) |
| 10, second half: filter and select from a list | [11](11-fixed-choices.md) |
| Language parity, one family each | 16 to 25 |
| Evidence wording: file names, sanitizers | [26](26-file-name-controls.md), [27](27-library-evidence.md). SQL operands in PHP stay separate |

## Risks

| Risk | Answer |
| --- | --- |
| A safe-looking conclusion from code that was half read. It caused three reviews on the last fix | Contract rule 2: following code only adds, tested with the change off and on. The three precision steps have their own paid check |
| Scan time. Each step follows more code | 03 comes first; steps are tested in every specification; the largest application is measured each time |
| Too many new Review records | Counts are limited in each specification and reported. Records are not hidden. If a count is passed, the cause is fixed or the owner decides |
| Experiment 17 fails again | 18 still shows the record, with the facts and without a request |
| Experiment 29 fails | The lists stay, unknown packages are named as stops, and the goal for specific entries is missed. Say so |
| Changed requests move other answers | New protocol for each record; unchanged requests keep their bytes; neutral control |
| The package is long | Three points where `stage` can rest; families after wave 4 are independent in value |
| No unseen application for JavaScript and PHP | Said in every result. The owner may add one |

## Decisions for the owner

| # | Decision | Recommendation |
| --- | --- | --- |
| 1 | Approve the two experiments: at most 570 and 270 requests | Yes, both in waves 1 and 2. The exact count comes after the requests are built |
| 2 | Records of an unknown framework or library stop at Review | Yes. The source cannot show which value is request data |
| 3 | If 17 passes its rule, may permission records be Confirmed? | Yes, for changing, deleting and reading a chosen record. Otherwise Review |
| 4 | Data that came only from a fixed or configured service: Review at most, in every family | Yes. It makes Python stricter for templates and milder for pages than today, and equal for all |
| 5 | Remove old framework code inside this package, once the comparison shows no loss | Yes. Otherwise both ways must be kept up |
| 6 | One or two worktrees | Two, for lanes A and B |
| 7 | Publish the report of vulnerable-python-app without a licence | No, unless its author agrees |
| 8 | Follow the code first (waves 1 to 3), families later (4 and 5) | Yes. The families stand on these facts. If permission records are wanted sooner, 12, 15 and 18 can go before 08 to 11, with more records in Review |
| 9 | May 08, 11 and 26 make values better known on purpose? The standard says that following code only adds. Issue 224 asks that safe records leave Review | Yes, for these three only, each with its own rule and paid check, and one line in the standard that names the exception. Without it, 08 ships its missing request sources only, and 11 is dropped |

## Change log

- 2026-12-15 · Package drafted at the owner's request. Analysis with synthetic offline scans; no paid request and no change in the scanner.
