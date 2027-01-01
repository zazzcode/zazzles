# Saved results

[Architecture overview](README.md#overview) · [How a status is decided](decisions.md) · [Common entries](common-entry-dispatch.md)

This page explains what a scan writes, how a saved report is checked when it is read, and what the run manifest proves. It is for
whoever adds a saved field, changes a view or works on one of the two readers.

The exact fields, values and diagnostic codes are the contract in [saved findings](../../docs/scan/findings-schema.md) and in the
two schemas in `docs/scan/schema/`. The rules for changing them are in
[saved records are contracts](../standards/scan-design.md#saved-records-are-contracts). Commands and folders are in
[running scans](../../docs/scan/running-scans.md#save-and-verify-a-run-bundle).

<a id="canonical-report"></a>

## One report and its views

| File | What it is | Code in `scan/internal/report` |
| --- | --- | --- |
| `findings.json` | The report: all evidence, answers, assessments and findings. Everything else is made from it | `WriteBundle` in `bundle.go`; type `AnalysisReport` in `analysis/analysis.go` |
| `findings.html` | A view for people | `html.go`, `review.go`, `report.html`, `report-sort.js` |
| `findings.sarif` | A view in SARIF 2.1.0 for other tools | `sarif.go`, `flows.go` |
| `scan-run.json` | Proof of what was read and judged; only with `--run-manifest` | `run*.go` |
| Console text | A view without files | `text.go` |

Decision traces (`--trace-dir`) are separate files with the exact requests and responses. They are never part of a report.

`Enrich` (`findings.go`) builds the readable part of the report from the uses and assessments, in this order: one finding for each
use (`describe`), links between SSRF and authorization, groups (`groupSinks`), reasons and claim links (`explainOutcomes`), and
last the shared code list. All views use the same findings. **No view runs a detector, changes a status or turns uncertainty into
protection.** A new view is added to the list of outputs in `writeBundle` (`bundle.go`).

`WriteBundle` writes into a new private folder `run-*`, with mode 0600. Reports contain source text of the target and need the
same access control as that source. Each output is written under a hidden name such as `.findings.json.partial` and appears
under its own name only when it is complete: `publishOutput` (`bundle.go`) renames it with the exclusive rename of the run marker,
so it never replaces a file already there. Where the platform or file system has no exclusive rename, a plain rename is used and
the fresh private folder is the only guard. A failed output's hidden file is removed. An interrupted scan may leave a hidden
`.findings.*.partial` file and no file under that output's name; that run is not published, so delete its folder.

## Versions

| What | Version | Where it is set |
| --- | --- | --- |
| Analysis report | `schema_version` 4 | `ReportSchemaVersion` in `analysis/analysis.go` |
| Findings in it | `presentation_version` 7 | `enrichFindings` |
| Route inventory of `--routes` | 1 | `analysis/routes.go`. It is another document, not a report |
| Run manifest | `zazzles.scan.run/v1` | `RunSchemaV1` in `analysis/run.go` |
| Shared code rule | 4 | `SharedCodeRuleVersion` in `analysis/shared_code.go`, from `reportversion.SharedCodeRule` |
| Questions of a record | `assessment.question_version` | [Analyzer table](analysis-packs.md#current-implementation-status) |

A new field of `findings.json` is optional, so the schema version stays. A reader reads the version that its own build writes.
A report of another `schema_version` or `presentation_version`, or with `source_schema_version`, a mark that no build writes any
more, gets one `OtherVersionError`. It is never converted. `internal/reportversion` owns the version numbers this build writes
and reads (`SchemaVersion` 4, `PresentationVersion` 7, `SharedCodeRule` 4), the header rule and the text of both rescan
messages, `OtherVersionError` and `OtherRuleError`. Both readers use it and it imports neither tool, so the scanner and the
Agent cannot drift on a version mark: the scanner's `ReportSchemaVersion`, `PresentationVersion` and `SharedCodeRuleVersion`
name its numbers, and the scanner writes the presentation version from it. The rescan message is only for these marks; a
judged run that does not record `follow_up_percent` 100 is a contradicting cap (`invalid_reference`) in both readers. A key
that no build writes, among them names an earlier version used, is an unknown key, which both readers accept except inside a
finding's `strategy`, which is closed in both. The message has three forms:

- A mark of another value: "this report has `<field>` `<found>`; this build reads `<field>` `<want>`: rescan the application
  with this build".
- An absent mark: "this report has no `<field>`; this build reads `<field>` `<want>`: rescan the application with this build".
- `source_schema_version`, by its presence, whatever its value: "this report has source_schema_version `<found>`; this
  build reads reports without source_schema_version: rescan the application with this build" for an integer value, and
  "this report has source_schema_version; this build reads reports without source_schema_version: rescan the application
  with this build" for any other value. The message names a mark's value only when it is an integer, so no text of the
  file reaches it.

IDs belong to one snapshot of the source. They contain hashes and positions, so an edit can change them. There is no ID that
survives edits, and no baseline built on one.

## Reading a saved report

`analysis.ReadSaved` (`analysis/saved_wire.go`) reads the original bytes in one path:

1. **The version** (`CheckReportVersion` on the header): another version stops here with `OtherVersionError`, before any other
   check, so an older file never fails on a detail that hides the reason. `--validate-run` checks the findings first in the
   same way, and the artifact versions of `scan-run.json` with the same function.
2. **The bytes** (`validateSavedWire`): one JSON value, valid Unicode, no duplicate or differently cased keys,
   required fields present, at most 80 levels and 1,000,000 indexed records and references.
3. **The relations** (`ValidateSaved`, `analysis/saved.go`): unique IDs, one finding for each use, the same entry and invocation
   on both, groups and claim links that point both ways, control indexes in range, spans and file hashes that fit, reuse of an
   answer only from an equal request, and the strategy and shared code rules.
4. **The meaning of statuses** (`validateSavedResult` in `saved.go`): a Confirmed vulnerability needs a matching completed
   assessment without blockers. A Protected result needs its answers, its recorded controls and its roles. The rules are
   `scanmeaning.FinalSupport` and `scanmeaning.ProtectedClaimHolds`; `saved.go` and `saved_protection.go` prove the facts they read.
5. **The groups** (`ValidateSavedGroups`, `report/saved.go`): each member fits its group, and a fresh presentation would not show
   a Protected that the evidence does not support.

A file over 512 MiB is refused. A problem is reported with the field and the reason, never with source text.

Every report that `ReadSaved` returns has passed steps 1 to 4. Both exports and `--validate-run` add step 5. HTML and SARIF of a saved
report read the saved findings and the saved cards as they are, without `Enrich`. Every view goes through one prepared report
(`report/prepared.go`): `PrepareFresh` after a scan runs `Enrich` once in place, and `PrepareSaved` reads a saved report. A scan's bundle, console line, JSON, SARIF and text share one prepared report, so `Enrich` and `BuildHomes` run once.
Both exports take one saved path: `--export-html` calls `HTMLSaved` and `--export-sarif` calls `SARIFPrepared` of
`PrepareSaved`, each with the report that `ReadSaved` returned. `report.HTML` and `report.SARIF` are helpers for reports built
in memory, which only tests call; they decide by the presentation alone: a report without `presentation_version` is a report
of this run and is prepared fresh, in place; any other is read as saved. No view rebuilds a saved report. A use ID and a
finding ID occur once in a report, so the views join a finding to its use by ID and give each record one anchor; a report
with a repeated use ID gets no homes.

## The two readers

| | Scanner | Agent |
| --- | --- | --- |
| Code | `analysis/saved*.go`, `report/saved.go`, `report/run*.go` | `agent/internal/codescan/wire*.go`, `pair.go` |
| Used by | `--export-html`, `--export-sarif`, `--validate-run` | `remediate` commands that take a scan bundle |
| Accepts | Reports of this build's version; another version or shared code rule gets the rescan message first, from the marks alone (`reportversion.ReadHeader`), before any key of a record is checked | The same; another version or shared code rule gets the same message under `invalid_schema`, and no inspection or packet |
| Run manifest | Needed for `--validate-run` and `--run-manifest-file` | Optional; without it, or without coverage, the import records a hold |
| Shared code | Recomputes a list of rule 5 and compares; another rule version refused first, with the one message (`ValidateSaved`). The registered functions first: `validateSavedRegistrations` in `analysis/registrations.go` | Another rule refused with the one message; checks the shape, and each card and included page against the records (`card_index.go`). The registered functions: `validateRegistrations` in `wire_registrations.go`; same rules, same corpus (`scan/cli/testdata/registrations/mutations.json`) |
| Setting scope | `ValidateSettingScopes` in `analysis/setting_scope.go` | `validateSettingScopes` in `wire_setting_scope.go`; same rules, same corpus |
| Function around an operation | `ValidateFunctions` in `analysis/functions.go` | `validateFunctions` in `wire_functions.go`; same rules, same corpus |
| Check answer (`assessment.protection_answer`) | `validateProtectionAnswer` in `analysis/saved.go`: derives the answer again with `scanmeaning.ProtectionAnswer` and the record's outcome and compares; optional, never `null` or `""` (the empty word is refused with the message of a wrong answer, which asks for a new scan). Written once by `analysis.SetProtectionAnswers` in `report.Enrich`, after the last status change | The same check after `validSavedResult` in `wire_report.go`; packet rows derive their answer and never read the key alone |
| Repair strategy | `ValidateStrategy` in `analysis/strategy.go`: selects again with `scanmeaning.SelectStrategy` and compares basis, `matched` and each ID that the table names | `validSavedStrategy` in `strategy.go`; same rules, same table of 17 verdicts |
| Package folders | `validatePackageFolders` in `analysis/saved.go`: sorted, unique clean root-relative paths (`.` for root); non-null when present (`saved_wire.go`) | `validatePackageFolders` in `wire_report.go`; non-null when present (`wire_native.go`); same rules |

<a id="what-the-readers-check"></a>

**What the readers check, and what they do not** (owner decision, 2026-12-26). A reader protects against three things: a report of
another version, a bug in the code that wrote the report, and accidental damage such as a cut-off or mixed-up record. For the
evidence of a finding it checks the structure: the contract and its operation, the owner, the role of each record, that a record
lies in the file, digest and range that its role needs, the order, and that an observation carries no decision. Each of these is
tested by changing one field of one record.

A reader does not prove that a report is true. It has only excerpts, so it MUST NOT parse the text of an excerpt to prove again
what the scanner read from the syntax tree, and it MUST accept every report that the scanner writes. A report in which someone
changed several records together so that they still agree is accepted; "accepts a consistently edited report" is no review
finding. [Why](../learnings/tried-and-dropped.md#saved-reports). Who must detect such an edit compares the excerpts with the source files at
the recorded digest, which is separate work ([what a pair does not prove](#run-manifest)).

The Agent reader shares no Go type of the report with the scanner, because the installed tools must read a bundle without the
scanner. Only module-root packages that import neither tool are shared: `internal/reportversion` for the version marks and the
rescan messages, `internal/sensitivefields`, and `internal/scanmeaning` for the meanings the Agent reads
([one owner for each meaning](decisions.md#one-owner-for-each-meaning)). So each other rule exists twice, and nothing in the compiler keeps the copies
equal:

- A new saved field is validated in both readers in the same change. Until then it passes unseen: both ignore most unknown fields
  of `findings.json`. It touches the type in `analysis/analysis.go`, `savedFieldRequired` in `saved_wire.go` when it is required, the
  schema `docs/scan/schema/zazzles.scan.findings.v4.schema.json` with `saved_schema_test.go`, the Agent's types in `wire_scan.go`
  with `wire_shape_test.go`, and `docs/scan/findings-schema.md`. Both reject an unknown key in `scan-run.json`.
- The rule for Protected is `scanmeaning.ProtectedClaimHolds`. Each reader proves the facts it reads on its own records: the
  scanner in `saved.go` with `saved_protection.go`, the Agent in `wire_protection.go`. The policy and the scanner's rules are
  beside it ([what must not break](decisions.md#what-must-not-break), [one owner for each meaning](decisions.md#one-owner-for-each-meaning)).
- Both accept a well-formed strategy ID that the selector table of their build does not name, and reject a strategy that breaks
  its rules. The selector table is not one of the rules that exist twice: both call `scanmeaning.SelectStrategy` and refuse a
  basis, `matched` answers, or a strategy that the table names, that it does not select for the record
  ([repair strategies](decisions.md#repair-strategies)). Each reader's message asks for a new scan, because a build with
  another table wrote such a report, or the file was edited.
- Neither checks the [probability floor](decisions.md#probability-and-confidence) of the two database protocols.
- Both check a record below a function that the project does not call: `validateFunctionResult` in `function_entries.go`, called from `saved.go`, and
  `validFunctionResult` in `wire_assessment.go`, called from `wire_report.go`. A record closed by the answer about who sets its values needs that answer at or
  above its floor of 0.50, `outside` at or below 0.25 when saved, no calls left out and a value; a confirmed one needs an answer that is not `cannot_tell`.
  The bound 0 to 1 of these probabilities is checked there; the schema states only the minimum, because its validator has no `maximum`.
- `strategies.json` and `answer_meanings.json` of the Agent are written by tests from the scanner's catalogs
  ([command](../standards/analyzers.md#create-a-new-analyzer)).

## Run manifest

`findings.json` says what was found. It does not prove which source was read, what was left out or whether the file was changed
later. `--run-manifest` adds `scan-run.json` for that.

| Part | What it records | Code |
| --- | --- | --- |
| `producer` | Version, build revision and hash of the scanner binary | `NewReportRunManifest` in `report/run_publication.go` |
| `artifact` | Size and SHA-256 of the exact `findings.json` | `prepare` in the same file |
| `target` | Repository identity before and after the scan, and every file that was read | `scan/cli/target.go`, `analysis/inputs.go` |
| `scope` | The requested and the applied selection, the runners, the entries and every exclusion with its reason | `buildInputsRunManifest` in `scan/cli/analysis.go` |
| `coverage` | One row for each surface, caller, check and component, and whether it is complete | `BuildCoverage` in `analysis/coverage.go` |
| `judgment` | Judge settings, the outcome of every use, and each attempt to send | `judge/accounting.go`, `analysis/judgment.go` |
| `claims` | For each finding: entry, caller, operation, operands, and its blockers | `DescribeClaims` in `analysis/claims.go` |
| `limits` | What could not be established, as fixed codes | All of the above |

New runs use the profile `coverage`. The profiles `report` and `inputs` hold less and stay readable.

**The manifest is closed.** An unknown key, a missing key or bytes that are not in canonical form make it invalid. New facts go
into `findings.json`.

**Publication order.** The scanner writes `findings.json` first, reads it back, validates it as a pair with the new manifest, then
writes the views and checks that the file did not change. `scan-run.json` comes last, through a rename that never replaces a file.
The read-back runs the checks of `--validate-run` in three passes over the one open file, each of which must read the recorded size
and digest, so the whole file is never held in memory; a file the passes do not accept is read whole and checked again, which gives
the code and message (`streamedRun` in `report/run_publication.go`).
So a folder with a manifest is complete, and a folder without one is not proof. This needs file operations that exist on macOS and
Linux only; other systems refuse.

**Repository identity.** `observeTarget` reads `HEAD`, the commit and the index from the `.git` folder without running the
target's hooks or opening its configuration. It runs before and after the scan. The worktree is `clean` only when the index equals
the commit, every tracked file was read and has the content and mode of the index, the scan met no untracked file, and nothing
changed in between. To reach that, `recordTrackedFiles` also reads tracked files that the analysis did not need. When something
cannot be observed, the state is `unknown` with a limit. `repository_id` is only a label that the operator declares.

**What it does not prove.** A valid pair is consistent in itself. Someone who can write both files can write a consistent pair.
Whoever relies on a run keeps its hashes and the job that made it apart from the bundle.

The values, limits and codes are in [run manifest](../../docs/scan/findings-schema.md#run-manifest).

## Shared code

`shared_code` lists the places that two or more entries reach: the same operation, a function that a request value passes through,
or a wrapper that the framework analysis recorded. From rule 5 it also lists an operation that one entry reaches, when it stands on
the card of its function. `analysis.SharedCode` computes it last, only from saved fields, so any reader
can compute it again.

- It is a fact about the code, not advice. It does not say that one repair is enough, or that an entry without a finding is safe.
- It changes no status, count, ID or request.
- It is not a list of all callers. Only entries with a recorded use are in it, and a scan of selected entries sees only those.
- Every change to the rule raises `SharedCodeRuleVersion`, because the scanner's reader rejects a list of its own version that it
  computes differently. Rule 3 (`SharedCodeRuleVersion = 3`) saves `cards` and `included_pages`, the homes of the eligible
  operations, and lists operation places whose records are all quiet; `ListedPlaces` keeps the filter on active records for
  the views' facts. Its place counts name each outcome of `internal/scanmeaning` and `entries_to_repair`; a combined number is
  never saved. Places stand by Vulnerable and Exposed together, then Poor practice, Review, entries and ID.
- `BuildHomes` reads the saved cards and pages of a rule 3 report and computes them for a report without the field. For a
  report of another rule it returns `OtherRuleError`, the one message that names the rule and asks for a rescan: HTML fails
  with it, SARIF writes no result and one error notification, and `--validate-run`, `--export-html` and `--export-sarif` stop
  with it. Both readers read `shared_code.version` with the report's marks (`reportversion.ReadHeader` and `Check`), before the keys of the object are
  checked, so a rule 2 report with its own count names gets this message; `shared_code` without `version` is another rule, and a `version` that is
  not an integer, `null` included, is malformed like `schema_version`. `CheckSharedCodeRule`, which `ValidateSaved` runs before its other checks,
  covers a report in memory. The counts of a place are a closed key list in both readers and both schemas. Saved and computed homes are equal for every rule 3 capture
  (`TestCardSavedEqualsComputed`).
- A report without the field was written before it existed. HTML says so in place of the list of facts.
- Rule 4 (`SharedCodeRuleVersion = 4`) adds the registered functions of step 06: `registrations`, `objects`,
  `file_digests`, `untied_left_out` and `untied_without_object`. A location is saved as one string
  (`analysis.Location`), a row saves no ID (each reader derives `reg:v1:`), and `file_digests` holds the digests of the
  files that a location names and `files` does not list. They are the only part of `shared_code` that is not computed from
  saved fields: the collector `parse/registrations.go` reads the uses of values that each language collects
  (`RunWithRegistrations` in `langjs`, `langpy`, `langphp` and `langjava`), ties each line to entries and
  objects, applies the budgets of a definition and of a file, and `parse.SavedRegistrations` interns the rows. They travel on
  `AnalysisReport.Registered`, which is not serialized: `MergeEntries` merges the languages (`AddRegistered`, one row
  and one object for each ID), `parse.Assemble` then applies the scan's budget of untied rows once for the languages
  together (`BudgetRegistered`), `SelectEntries` keeps only present entry IDs (`selectRegistered`), both keep only the
  objects that a row names (`objectsOfRows`), and `SharedCode` copies them into the list. `langjs/registrations_readers.go` is the one bridge from the Express and Next.js readers:
  a `placement` with the source `reader`, further tied entries, and the row of the site kind `reader`; it adds no
  reading rule. A row is a fact: it enters no ID, status, request, access, gap or stage, and no page, text or packet
  reads it yet (07). The scanner's reader validates the rows and objects first (`validateSavedRegistrations`), then
  recomputes the rest of the list with the saved rows copied in. The members are in
  [registered functions](../../docs/scan/findings-schema.md#registered-functions).
  For [Java](../../docs/scan/how-it-works/middleware-by-language.md#java), the handoff, method and receiver
  binding come from one file. Only source facts survive release of the syntax tree. An untied line names no
  entry. A candidate in memory alone is never evidence that a registration was saved.
- Rule 5 (`SharedCodeRuleVersion = 5`, step 07) gives one card to each function that two or more entries reach, with
  every operation inside it. `relations` in `homes.go` groups the operations by the function of their block
  (`functionBlocks`) and joins the entries that reach them; two or more give the function its card. `sharedPlaces` then
  lists an operation that one entry reaches when it stands on a card. A problem that one entry reaches keeps its key, with
  that entry, on a card too. The Agent's `cardUnits` and `validateCardIndex` apply the same rule. **No registration gives an
  entry to a card.** One view groups the rows by definition for the steps that read them: `analysis.BuildRegistrationView`
  (`registration_view.go`) in the scanner and `buildRegistrationContext`
  (`agent/internal/codescan/registration_context.go`) in the Agent, written apart and held equal by
  `scan/cli/testdata/registrations/view.json`, to which the page is held too. Packet v2 writes the Agent's view
  (`agent/internal/codescan/packet_registrations.go`). Its entries are facts about lines and objects. The one use of a row by the
  cards is the block: a callback that a row ties to entries is a function of its own.

**Homes.** `analysis.BuildHomes` (`analysis/homes.go`) gives every record one home and is the one place that decides it; HTML,
text and the console line read its index and save nothing. The order of the rule: a setting beyond one entry belongs to its
setting group; an operation that exactly two entries reach, one a page and the other opening the operation's file through a
`server_file_mapping` dispatch whose callable holds it, belongs to the page when these two are all that reach its function; an
operation in a function that two or more distinct entries reach (`CardEligible`, quiet records included, any entry kind)
belongs to that function's one card, also when one entry reaches the operation, and an operation without a function row counts
for itself; everything else stays at its entry. An operation read with two digests at a place
that two or more entries reach, a record whose place has a file and no range, and a record of an unknown entry stay at their
entry with a note (`Homes.Notes`, `NoteOf`); HTML and text print one line on that record. A setting without a range and
without a recorded scope is a group of its own, keyed by its finding ID and occurrence (`rangelessSettingNames`), never by its
index. A problem is one operation and one primary
type at one home, keyed by `ProblemKey` (`zazzlesProblem/v1`: SHA-256 of `[file,start,end,type]` and the target of a setting or
the entry: the owner's, or on a card the one entry that reaches the operation), and counted once by its worst `Outcome`. Inside a problem, records form evidence groups by raw status, check
and value origin. Every setting group, card and entry with problems of its own gets one rank over the whole report
(`Homes.Repair`, `RankOf`) by `scanmeaning.RankRepairHomes`, the rule of the Agent's `repair_rank` and `impact_entries`;
setting groups and cards stand in that order. `Homes.First` is rank 1 when it asks for a repair or an investigation; HTML's
"Start here" links it by the item's own anchor and text's `start here:` line names it (`startWords`), with the entries that
its impact counts (`RankedHome.Affected`, set where the impact is computed, by `scanmeaning.Affects`). Cards, setting groups
and entry rows carry `data-repair-rank` and `data-impact-entries`, text `rank=` and `impact=`. On a card or settings
row the report package (`report/homes.go`, `problemBody`) prints by one rule, no record stands for another and what is
printed once is linked: each record's own reason and repair (`recordReason`, built from its own fields; a saved fold's summary
is never a reason: it stays on its record, labelled, with the note that its counts are not current when they do not hold for
the records of its group, as on entry rows; its reason's summary comes from a record of its group or of its fold), each distinct one
once within a problem, with the group lines of the records that give it; a part an earlier reason gives in the same words is
linked. Every record keeps its ID and anchor. Of each list block a line of two or more records prints once the items all its
records have (`lineCommon`), and each record its other items; a later record leaves out a block that is one value and equal
to the group's first record's, IDs aside (`recordEvidence`), with one "same as" line. A group counts once in the displayed and
confirmed groups (`data-group-unit` for the filter). Each source excerpt is printed once per row (`excerptIndex`, keyed by
file, byte range and text); every later use links to it. A `source_excerpt` without text names what the excerpts of a
file leave out (`Evidence.NotShownLine`): the page prints that line as a note, SARIF gives it as the message of the related
location, and an Agent packet does not list it as evidence (`useEvidence` in `packet_locations.go`). `homes_rebuild_test.go` rebuilds every record from the page, its
blocks that are one value included, and compares it with the saved record. Text (`text.go`, `groups`) writes every record on
its own lines and compares none with another; only the summary of a reason is written once in a problem and named by number.
The same file rebuilds every record from the text. The listed places (`ListedPlaces`)
that are no line of a card stay a list of facts, with their old `review-place-` anchors.

The members and the rule are in [shared code](../../docs/scan/findings-schema.md#shared-code), the decision in
[its specification](../specifications/scan/remediation-strategies/06-shared-code.md).

## Settings

A configuration use carries `setting_scope`, and the report `applications`: the reach of a setting as the analyzer that read it
saw it. The producer sets the kind; there is no table from scope text to kind. `analysis/setting_scope.go` holds the types, the
application rows (`AddApplication`, `AssignApplications` after the merge of languages, `selectApplications` for a selection) and
`PartitionSettings`, which reports read.

- It changes no status, count, ID or request. `scan/cli/setting_scope_test.go` pins request bodies and IDs from before the field.
- Both readers check the rules with one corpus, `scan/cli/testdata/setting-scope/mutations.json`.
- A report without the field gets a derived home: a `project` or `deployment` scope is application-wide unless the check's scope
  names a place (`analysis.ScopeNamesPlace`: a listed directory), a mount stays with its entry only when the scope evidence span
  and path equal the entry's, and everything else has no recorded scope.
- A producer saves a scope through `analysis.SaveableSettingScope`: a qualifier that both readers would refuse makes the scope
  `unknown` with a report gap `setting_scope_unrecorded`, so the scanner always reads its own report.
- HTML and text build their rows from the home index: one row for each setting problem (`ProblemKey` with `SettingTarget`), in
  groups by `SettingGroupKey` and the setting order of `repair_rank`, so they count the same rows. Several checks at one place
  are details of one row.
- HTML and text show settings first. A setting that is not of kind `entry` leaves its carrier's row; a member entry counts it
  under Shared findings when its own result asks for a repair, and a carrier that is no member links to it.

Members are in [settings](../../docs/scan/findings-schema.md#settings).

## Function around an operation

A use carries `function_id`, a row of the report's `functions` table: the smallest function, method or other callable
around its operation. `analysis/functions.go` holds the row type `EnclosingFunction`, its ID, the merge of tables
(`MergeFunctions`, called by `parse.Assemble`), `selectFunctions` for a selection and `ValidateFunctions`. It is not the function
entry of `function_entries.go`; no rule ties the two.

- `parse.AttachFunctions` asks each parsed tree once per operation: from the smallest node around it, climb to the first callable.
  The adapter's classifier names it from its own syntax (`operation_function.go` of `langjs`, `langpy` and `langphp`, and `enclosing.go` of `langjava`). Code outside any
  callable gives none. A callable
  without a name ends the climb and has a row with its own range, labelled by its file and line as its function entry is
  (`analysis.UnnamedFunctionLabel`), so that two operations of one inline middleware stand on one card. One that the
  adapter reads as returned by the callable around it (`parse.Callable.Returned`, set by the one walk `parse.Returned` from the
  adapter's grammar table, `parse.ReturnGrammar`) is named after its factory: the climb goes on to that
  factory only for a label, `function returned by` the nearest labelled factory (`analysis.ReturnedFunctionLabel`), and the row
  keeps the returned callable's own range. There is no list of library methods or of call forms: a callable without a name of
  its own in a call's arguments never counts as the function around the call, whatever the call is; a function expression with its own name keeps it there.
  A registered definition without a name keeps `name` null in its registration (`parse.DefinitionLabel`).
- A callable bound by a plain assignment or declaration is named by one rule, `parse.NameTarget`: the left side's leaves, comments
  aside, must all be name tokens of the grammar, and the label joins them without white space. Each adapter gives only its
  token kinds (`jsNameToken`, `pyNameToken`, `phpNameToken`), not a list of target forms. The key of an object-literal
  property, a method or a class field is read by the same rule, so a string, number or computed key gives no name.
- A callable holds an operation only as its own code: the operation is the callable, or lies in its body, or in its parameters
  and not in a decorator attached to one of them (`parse.EnclosingCallable`). The adapter gives each callable's parameters and
  body (`parse.Callable`) and which node kind is a decorator or attribute; the climb goes on past a callable whose name,
  decorator or computed key holds the operation.
- Each adapter attaches functions last, while its trees are open. The inline scripts of templates attach their own after the
  browser adapter, from the first use it added. Java closes one tree per file. It attaches functions to the uses just
  recorded for that file and merges the rows once across the run. A Java logging operation belongs to the method
  that contains the call. Each invocation retains its own input and argument evidence even on a shared card.
- A row names the function around it (`FunctionSource.outer`): a callable without a name the one directly around it
  (`parent_id`), a returned one, also with a name, the one that returns it (`returned`). A function with a name is returned
  by one strict rule (`FunctionSource.returnsBound`), which keeps no list of the forms that bind a name again. `functionBlocks`
  (`analysis/functions.go`) and `savedBlocks` (`wire_functions.go`) each read the block of a function from these rows, the
  entries, the dispatch bindings and the ties of the registrations: a callback belongs to the function around it, unless
  it is handed to the server or returned. The card, its counts and the packet's `card_id` of a callback follow the block.
- It changes no status, ID or request, and is not sent to the model. `scan/cli/operation_function_test.go` pins records,
  request bodies and views from before the field, and the expected function of each use of its fixtures.
- Both readers check the rules with one corpus, `scan/cli/testdata/operation-function/mutations.json`. Each invalid case names
  the rule that must refuse it, and each reader test maps the rule to the error of its own check, so a case cannot pass by
  another rule.

Members are in [function around an operation](../../docs/scan/findings-schema.md#function-around-an-operation).

## A path that can lack a prefix

`entries[].http.prefix_unread` (`analysis.HTTPEntryMetadata.PrefixUnread`) is one `router_handover` evidence: the call that
hands a route's router to code that was not read, when no way to the router is read. `langjs/router_mounts.go`
(`findHandovers`) sets it by three closed rules. The call names two objects of the project that hold routes: the router
anywhere inside its arguments (`objectsIn`), and a second one there or as the object the call is made on (owner,
2026-12-21: one object alone, as in `new http.Server(app)`, gives no fact). A function of the project reads the router
only when every use of the parameter is the object of a member access (`followed`, `onlyMemberObject`). A name stands
for the router as in a read mount: a member, the variable of a loop (`rowsOf`) and a parameter, which stands for each
object that a call passes for it. A mount that is
read, and a call that the mount reader reads as a route (`routeReceiver`), do not count. `wayHandover` gives the fact to
each way whose outermost object is handed over, so a router mounted on such a router has it too. Python and PHP do not
write it yet. Known limit: a package that holds the application and gets the router alone
([issue 424](https://github.com/zazzcode/zazzles/issues/424)).

- It changes no ID, status or request. The judge builds the request from a copy of `http` without it
  (`judge/entry_context.go`); `judge/entry_prefix_unread_test.go` holds the bytes.
- The saved reader refuses `null` and anything but source evidence of that kind (`entry_validation.go`, `saved_wire.go`); the Agent's
  reader does the same (`wire_evidence.go`, `wire_native.go`). Both apply one corpus, `scan/cli/testdata/prefix-unread/mutations.json`.
- The HTML and text views show `analysis.PrefixUnreadText` beside the entry (`report/entries.go`); packet v2 shows it in the
  entry's `prefix_unread`, with the call in `locations`.

Members are in [a route whose path can lack a prefix](../../docs/scan/findings-schema.md#a-route-whose-path-can-lack-a-prefix).

## List of sensitive field names

`sensitive_fields` says which list of names the scan used: the project's file or the foundation list, with path, SHA-256,
the names in use, the problem of a file that was not used, and the foundation entries that the project's file does not have or no longer has in `credentials`.
`sensitive_field_entries` of a log record has the entries that found a name.

- The summary never has a part of a file that is invalid. An entry can have only letters, digits, `_`, `-` and the star.
- Both fields are optional in the readers. They are not in the request to the decision model.
- Both readers check the summary with `internal/sensitivefields`, the package that also makes it. It imports neither tool.

The members are in [list of sensitive field names](../../docs/scan/findings-schema.md#list-of-sensitive-field-names).

## Package folders

`package_folders` lists each relative folder of the scanned tree that holds a regular file from the closed set of package manifests (`package.json`, `pyproject.toml`, `setup.py`, `requirements.txt`, `Pipfile`, `composer.json`, `pom.xml`, `build.gradle`, `build.gradle.kts`, `go.mod`), with `"."` for the scan root. `scan/internal/walk` records the list during the repository walk so skipped directories are automatically excluded, `parse.Inventory` carries it to `pipeline.Analyze`, and `AnalysisReport.PackageFolders` serializes it with `omitzero`: absent (`nil`) in reports from builds before this field, and an array (empty `[]` when no package file exists) in fresh scans.

- Both readers validate that every entry is a clean relative POSIX folder path (`"."` or no empty, `.` or `..` segments, no backslash, colon or control characters) and that the list is strictly sorted without duplicates, and refuse `null`.
- It is not sent to the decision model and changes no status, count, ID or request.

The members are in [package folders](../../docs/scan/findings-schema.md#package-folders).

## Finding types and groups

A **finding type** names the risk that is looked at, such as SQL Injection. It is not a verdict: a Protected record has a type
too. The registry is `finding_types.go`, with account and configuration types in their own files. Each type has an ID, a label, a
description, an interpretation, a repair approach and its coverage.

- `findingTypeIDs` maps from the kind, the claim and its facts, never from file names or names of a sample. A record can have
  several types, such as SQL Injection and Input Validation, so counts by type overlap and must not be added.
- Types of the newer families are listed in a report only when a record has one. This keeps the bytes of other reports.
- A published ID keeps its meaning. A label says what is looked at, so it is "Input Validation", not "Poor Input Validation".

**Groups.** Records of one kind at one operation with one status are saved as one fold. `groupSinks` marks the members with
`grouped_into`; JSON keeps every record with its own evidence and assessment. SARIF does not follow the fold: it has one
result for each problem. HTML uses a saved group only within one
home, and text writes each of its records on its own lines: a member whose home differs from its representative's is shown at its own home and links to it, and the old anchors of a
group stay on the item that now holds its representative. Records with different statuses are never grouped,
so a finding cannot hide behind a Review row. Outbound observations also need the same proof of their destination
(`outbound_grouping.go`).

Labels for users are in the [glossary](../../docs/scan/glossary.md) and in
[counts and categories](../../docs/scan/interpreting-results.md#counts-and-categories).

## HTML

- **Untrusted text.** Source and report text goes through `html/template` and is never marked as trusted. The page is one file
  with no outside resources. Its content security policy allows exactly the built-in script, by hash.
- **Works without the script.** Rows, details and the glossary are native elements, findings come first, and the script only
  sorts, filters and opens links. The sort controls stay disabled when it cannot run.
- **One row for each entry**, grouped by entry ID and not by path. Entries without findings stay visible with their gaps and get
  no safety badge. The row shows where the entry is declared; the place of the operation is inside.
- **Colors.** Red is only for `confirmed_vulnerability`, orange for poor practice, blue for Review, green only for a final
  `protected_for_claim`. The label is always there as well. One green claim never colors another claim of the same record.
- **Three parts.** Settings (`report/settings.go`), then Shared code and middleware (`report/homes_cards.go`, one row for each card),
  then the entries. All four tables share one grid of eleven tracks, `--grid` in `:root`: three identity cells, the six outcomes in
  column order, a reach cell and the categories. The reach cell is "Entries behind it"
  in the first two and "Shared findings" in the entry tables. Every color is a variable in `:root` (`TestSettingsPalette`).
- **Two words for a result.** A column head, a count, a pill and the record line use `Column()` (Vulnerable, Exposed); one result
  uses `Words()` (Confirmed vulnerability, Confirmed data exposure). Both come from `internal/scanmeaning`; `labels_test.go`
  refuses "Confirmed" alone in what a person reads.
- **Order of the page.** Figures, the record line, whole-report totals, coverage and limitations (closed), the note on the
  six results, Start here, Settings, Shared code and middleware, the entries, Evidence with the run settings (closed). Print shows
  the content of both closed parts.
- **Figures count problems.** The five tiles at the top and every result column count problems, each
  once, at their home, by worst outcome; Findings is the three repair columns and sums per part (`TestHomeTotalsAddUpPage`).
  An entry row counts its own problems and its shared findings apart. A mixed problem adds "also Exposed" beside its count
  and `data-also` on its row, never a number (`TestMixedIndicator`).
- **Start here and the route filter.** The panel and every rank label read `Homes.Repair` (`TestStartHereImpact`). "View N
  routes" links to the card's Affected list; the script filters by `data-affected-by`, the ranks of the cards whose repair
  affects the entry, in the same pass as the other filters (`TestRouteFilterMarkup`, `TestRouteFilterScript`). The bar and the
  head of its table are one sticky block inside the table's own block; on a narrow screen the bar sticks alone. The script
  sets the page's `scroll-padding-top` to that height while a filter is on. A link's target opens the rows it holds itself
  (a card's anchor is on the element around its row; a settings group holds one row for each setting) and focus goes to
  the first row shown (`TestRevealOpensRows`). `RankedHome.Direct` holds, for an entry, the entries that open directly a
  file whose problem a page of the entry owns: outside `Total` and `Impact`, named apart on the line (`TestHomeDirectPage`).
- **Previous report.** A renderer input (`HTMLOptions`), shown only for a sibling `.html` name or a host-less project route,
  never the report itself (`TestPreviousReportLink`).
- **Callers.** A card's list of callers is a sibling of its `details`, shown by CSS when the card is open or holds the target, so
  a link reaches a caller line without the script; ten lines show, the rest behind one control, and print shows all.
- **Only results of Code Scan.** Comparisons with other tools belong to `.zazz/evaluation/`.

The entry labels of all views come from `report/entries.go` ([presentation of entries](common-entry-dispatch.md#presentation)).

## SARIF

| In the report | In SARIF |
| --- | --- |
| Confirmed vulnerability, Confirmed data exposure | `fail`, level `error` |
| Poor practice | `fail`, level `warning` |
| Review | `review`, level `note` |
| Protected | `pass`, level `none`. It holds for the named claim only |
| Not applicable | `notApplicable`, level `none` |
| Kind or check | A rule with ID, CWE and help (`ruleIdentity`) |
| Problem | One result, represented by its worst record (`OutcomeOf`, then finding ID); every record in `scan.members` with its entry, use, finding, status and rule, and `assessmentStatus` when its assessment did not complete; `scan.home`, and `scan.cardId` or `scan.ownerEntryId` and `scan.directEntryId` |
| Operation | The primary location; registration, handler, schema, the other members' entries and up to five shared places are related locations |
| Traced values | `codeFlows`, only from recorded dependencies, one for each evidence group, marked with its `scan.useId` |
| Evidence, assessment, gaps, strategy, entry | Properties that start with `scan.` |
| Gaps, unverified route proposals | Notifications of the invocation, not results |
| Unjudged record | A result with kind `review`, and a notification |

`executionSuccessful` is false when an assessment failed, when the report has gaps of its own, when a route proposal is unverified
or when findings were left unjudged by a test run. A result gets one note for each assessment status other than completed among
its members, naming the problem and counting them; which members they are stands in their `assessmentStatus`. A report without
homes, of another shared code rule, gets no result and one error notification. A result carries `zazzlesProblem/v1`, its `ProblemKey`. It is stable while
callers, statuses and the representative change, not when the file is edited or the problem moves to another home. It is the
only key: no key of an earlier build is carried. `scan.entry` and `scan.entries` are written
through `SARIFEntry`, so a new field of an entry is not added to SARIF unannounced.

`scan.assessment` is a copy of the saved assessment of the result's use. It therefore holds `protection_answer`, with the saved
word, exactly when the report saves it: always in the SARIF of a scan, and never in a SARIF exported from a report without the
key. SARIF derives no answer and adds nothing else to the property (`TestSARIFAssessmentIsTheSavedOne`, `scan/cli`).

SARIF `fixes` is never used, because no recommendation is a tested patch. Import into a particular product has not been tested.

## Exit status

Exit 0 says that the scan ran, not that the target is safe. A judge that stops, for example because the key is rejected, exits
with 1 and keeps what is done, and so does a scan that cannot read the target or write its files. Single assessments that fail are
counted on stderr, each record gives its reason, and the scan still exits with 0 (`judgedExit` in `scan/cli/analysis.go`). Wrong arguments exit
with 2. There is no gate on findings or severity.

## What must not break

- Saved reports are never rewritten or converted. A reader reads the version its own build writes and asks for a rescan of
  any other. A Protected result that a later rule no longer supports is refused, and the project is scanned again.
- The order in `Enrich`, with the shared code list last.
- Output is the same for the same report: no map order, no time, no local path beyond the recorded root.
- `scan-run.json` gets no new key.
- Both readers accept what the writer writes. Test a saved report of a new kind through both.
