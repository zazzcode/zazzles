# 06c · Candidates for the judge

Branch `registrations-candidates` · S (`scan/`) · 2026-12-22. The project owner is the deliverable owner and approved
the design on 2026-12-22. One tracked contract, one draft pull request from `registrations-candidates` to `stage`,
human merge only. It sends no request to the decision model and changes no saved byte.

This step amends [06 · Registered functions](06-middleware.md) after it was merged. It is not the 06c of the withdrawn
adapter plan, which 06 superseded.

## 0. Capability

### Why we need this

06 saves an untied line only when it has a positive sign: its object is an object of the project, or its value is a
full name in text. Every other untied line is only counted (`untied_without_object`). In the NestJS development
application that count was 649 lines, and it held 8 of its 12 real middleware functions: the guards, the exception
filter, the interceptor and the body parser. [08](08-registration-question.md) asks the decision model only about
saved rows, so it could never ask about them. The positive sign is a Go rule that guesses relevance, and it guessed
wrong where it mattered most.

A second gap: a function entry (a resolver, a gRPC method, a handler with a finding and no route reader) can never
stand behind middleware, because the entry sets of 08 list routes and other recorded entries only.

### What changes

The collector keeps, beside the rows it saves, the **candidates for the judge**: every selected line that hands a
function of the project over, outside the entries' own code, that is tied by its object only or untied, before the
positive sign. Each candidate carries the **entry sets** the model may choose from, and a function entry that a line
or a mark hands over is a member of those sets like a route. Go leaves nothing out as test support. Two facts about
the file of a candidate's line ride on it for the model and drop nothing: the **importers of the file**, from each
language reader's own module resolution, and whether the reader took the file as a **file of tests**.

The candidates live in memory only, on the report, for the judged phase that the rewritten 08 builds. The positive
sign still decides what a scan saves, so every output is byte for byte the same. The measurement listing shows the
candidates.

### Review model

One independent pull request against `stage`. No paid request. Free scans only, through the memory and time guard.

## 1. Required reading

This file through section 13. [06](06-middleware.md) sections 2 and 4 (the cases, the ties, the save rule), section 4 of
the [08 contract](08-registration-question.md) (the groups a reach may name), the bundle
[rules](README.md#rules-for-every-implementation) and [implementation gates](README.md#implementation-gates),
[scan design](../../standards/scan-design.md), [general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
and [testing evidence](../../standards/testing.md).

## 2. Invariants and cross-branch contract

- **No saved byte changes.** `findings.json`, SARIF, HTML, text, both packets, request bytes and IDs are the same with
  and without this step, on every input. The positive sign of 06 still decides the rows a scan saves, judged or not,
  until 08 is rewritten.
- **One owner of candidate meaning.** "The candidates" are one list: `analysis.RegisteredFunctions.Candidates` on the
  report, the only list that the judged phase reads. Every rule that leaves a line out is one of these, and no reader
  and no later phase adds or drops a candidate by a rule of its own:
  - `parse.CollectRegistrations`, in the same loop that decides the saved rows: an own line, a row tied only to
    browser entries, an untied row that fails "the project never calls it", the span rule or the browser unit, a
    base, and a type thunk on a line without an object of the project. What it keeps is
    `parse.Registrations.CollectedCandidates`, which is not yet the candidates.
  - `parse.SavedRegistrations` (`savedCandidates`), because the readers place after the collection: a line that an
    existing reader placed, and a line that fails the location rule of saved rows.
  - The selection of entries (`SelectEntries`) narrows the entries and sets of a candidate and drops no candidate.
- **Go drops nothing as test support** (owner, 2026-12-22). Which files import a candidate's file, and whether the
  reader took that file as a file of tests, are facts on the candidate. Every row that a scan saves tied by its
  object only, or untied, and that no reader placed, has a candidate (06c.8).
- **No framework, queue or library name** enters the collector, the candidate file or the importer facts
  (`TestRegistrationCollectorNamesNothing`).
- **No new input.** The importer facts read only modules that the scan has already loaded.
- **How far to trace** (owner, 2026-12-16), as [06](06-middleware.md#2-invariants-and-cross-branch-contract) states it.
  Go proves the hand-over line and the sets; the model settles the role and the reach.

## 3. Scope

**Approved shape** · One pull request. M means modify and N means new. `S/` stands for `scan/internal/`.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `S/parse/registration_candidates.go` | The candidate, its function entries, its sets and the importer fact |
| M | `S/parse/registrations.go` | The collector keeps the candidates before the positive sign; `Importers` fact; `withBases` names the bases it reads; `withFilesUnread` serves rows and candidates; the saved candidates and the listing line |
| M | `S/parse/value_uses.go` | `TestFile`: the reader's own decision that a file is a test, read for the two facts only; `unreadFiles`: a file of the application was left unread |
| N | `S/analysis/registration_candidates.go` | The in-memory candidate on the report with its importer fact, its order and its selection |
| M | `S/analysis/registrations.go` | `RegisteredFunctions.Candidates`, joined by `AddRegistered`, sorted by `Canonical`, narrowed by the selection |
| M | `S/langjs/configuration.go` | `moduleSpecifiers` is a function of its own; with `dynamic` it also reads an `import()` of one literal. The configuration walk is unchanged |
| M | `S/langjs/registrations.go`, `S/langjs/value_uses.go` | The importers of a file, from loaded modules |
| M | `S/langpy/registrations.go` | The importers of a file, from the import tables |
| M | `S/langphp/registrations.go` | The importers of a file, from `use` clauses and namespaces |
| N | `scan/cli/registrations_candidates_test.go`, `S/parse/registration_candidates_test.go`, `S/analysis/registration_candidates_test.go` | Rows 06c.1 to 06c.8 |
| M | `scan/cli/registrations_test.go` | The names test reads the two candidate files |
| M | `S/pipeline/pipeline_test.go` | `TestRegistrationListing` reads the candidate lines of the listing (review pass 2) |
| N/M | This file, [06](06-middleware.md), `README.md` of this bundle, `../spec-index.md` | The contract, the amendment of 06, the delivery rows |

**Not in scope** · The two questions, their budgets and any saved row for a candidate: the rewritten
[08](08-registration-question.md). The presentation: [07](07-middleware-report.md). Workspace package names in the
JavaScript module resolution (see section 10). No saved field, no schema, no request, no page and no public guide
changes: nothing that a reader of the results can see changes.

## 4. Decisions

- **What a candidate is.** A row of 06's collection that is tied by its object only (`same_object`), or an untied row
  that passes "the project never calls it", the span rule and the browser unit, all before the positive sign. Out, as
  in 06: own lines (proven, never asked), rows tied only to browser entries, a base named in a class header and a
  function written in a mark on a line without an object of the project (a type thunk, which 06 keeps untied and
  counts). A function written in a mark that is a call on an object of the project (`@app.wrap(lambda req: ...)`) is
  a line on that object like any other: 06 saves it tied by its object, so it is a candidate. Out, new: a line that an
  existing reader placed (it knows the order). One candidate for each line and definition; the judged phase asks once
  for each definition (`CandidateFunctions`).
- **Function entries as set members** (design 2.3 and 2.5). A function entry whose function a line or a mark hands
  over (`handedAt`) is a member of the entry sets like a route. A function entry with no such line (a script helper
  with a finding) is not. A candidate's own definition is never a member of its sets.
- **The sets** (08 section 4, built from the collector's facts). In this order, each split by entry kind, an empty set
  or one equal to a set before it dropped: (1) `object`, the entries on the candidate's object and on the objects
  handed to it, to the end; (2) `named_object`, each other object that an entry's registration line in the
  candidate's folder names, in source order; (3) `folder`, the candidate's folder and each folder above it up to the
  scan root `.`. A browser entry is in no set. *Why one kind each:* a reach names one group, and 08's groups have one
  kind; a mixed set would let one answer place a hook on routes and resolvers that different code serves.
- **The chain of an object is built in memory** (review pass 2). 06 saves a `handed_to` link only for an object that
  has entries with a registration of their own. The object's set follows every call, outside the entries' own code,
  that hands one object of the project to another (the collection's call values), whether the object handed over has
  such entries or not: an object on the way without entries passes on those below it, and an object that holds only
  function entries gives them like routes. This is for the candidate only. The saved `handed_to` links and every
  saved byte stay as 06 gives them. One limit remains (section 10).
- **A file of tests is a fact, not a rule** (owner, 2026-12-22, "make it a fact"; this supersedes the decision of the
  same day that kept such a line out). Each candidate carries `InTestFile`: the language reader took the file of its
  line as a file of tests. Go leaves no line out for it, and the judged phase gives the fact to the model, whose first
  question has the answer for tests. *Why:* a reader takes a file as a file of tests by its path name (`tests`,
  `spec`, `.test.` and the like), and the collection reads such a file only when the report has an entry in it, so
  the rule could only remove lines of files whose routes and findings the report already shows. An application
  folder with such a name lost its lines, and on the two applications measured the rule removed no line. It was the
  second half of the importer rule: Go guessing relevance. Which files the collection reads (`ValueScope`) and the
  readers' own decision by path name are unchanged, and other parts of the scanner use them as before.
- **The importers are a fact, not a rule** (owner, 2026-12-22). Each candidate carries `Importers`: the files that the
  reader saw importing the file of its line, those of them that are files of tests, and whether the reader left a
  file of the language unread, whose imports it therefore did not see. "Every importer that the reader saw is a file
  of tests" is true of what the reader saw and proves nothing more, so Go drops no candidate on it; the judged phase
  gives the fact to the model. *Why:* the first build dropped a line in a file that only tests import. That holds only
  when the reader sees every importer, and it does not: an import inside a function, a module loaded by its name in
  text, a settings module, a class named in full, an include by path, an importing file with a syntax error, a start
  script of a manifest. Each of these turned an application file into test support as soon as one test imported it,
  and on the four measured applications the rule removed five lines, all of a launcher, and no test support. A list of
  the ways a file is loaded never ends (the owner's warning sign), so there is no list: one fact, and the model
  decides. The guard for "deployed" files existed only to protect the dropped rule and is gone with it.
- **The importers of a file** are each reader's module resolution, no new rule and no further form: JavaScript
  `moduleSpecifiers` and `moduleCandidates` over loaded modules, plus `import()` of one literal; Python the import
  table (`importModule`, each package of a dotted import, each module named by `from X import Y`); PHP a `use` clause
  resolved by the class index, and every file of the same namespace. What a reader does not read (the forms above)
  is missing from the fact, which is why the fact is no proof. One owner for each language reader
  (`RegistrationFacts.Importers`).
- **Location rule.** A candidate passes the rule of a saved row: a digest for its line, its definition and its object
  binding, a safe input path for a folder set. One that fails is dropped from memory, as a row would be.
- **Selection.** `SelectEntries` keeps every candidate and narrows its entries and sets to the selected entries; a set
  left empty or equal to one before it goes.
- **The listing.** `ZAZZLES_DEBUG_REGISTRATIONS=1` adds one `registration {json}` line for each candidate, with the
  labels of the entries on its object (`TestRegistrationListing`). The report stays byte-equal with the listing on
  and off.
- **Not chosen.** A saved candidate field (the answers are what 08 saves). A rule in Go that drops a line by its
  importers, direct or transitive, or by the name of its file, and more import forms to make such a rule safe. A
  `handed_to` link for an object without entries, or a new call value in the readers (both change saved bytes;
  section 10). Workspace package names in the
  module resolution (changes offline output; section 10).

## 5. Agent implementation rules

Work from the verified repository root on `registrations-candidates`. Apply `spec-driven` and the
[series gates](README.md#implementation-gates). Failing tests first. No paid request. Free scans only through the
memory and time guard, one at a time. Stop for any changed saved byte. Use explicit model labels and report the agent
table.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 06c.1 | **One object.** A hook, two routes, a start callback and a fallback on one object, in each language: the hook, the callback and the fallback are candidates, tied by their object, with the object's set; the routes' own lines and handlers are none. An own line and a line a reader placed are none; a base and a type thunk are none and stay counted. The object's set follows an object handed over that has no entries of its own, and one that holds only function entries; the saved links are those of 06. | `TestRegistrationCandidates/one_object,_*`, `TestRegistrationCandidatesLeaveOut`, `TestRegistrationCandidatesBlindFixtures`, `TestRegistrationCandidatesBrowser`, `TestRegistrationCandidatesObjectChain` |
| 06c.2 | **Settings list.** Names in a list of settings (Python and PHP full names in text, a JavaScript option list given to a package call) are candidates with the folder sets. | `TestRegistrationCandidates/settings_list,_*` |
| 06c.3 | **Class mark, no object.** A check in an option list of a class mark is a candidate (06 only counted it); the marked methods that hold a dangerous call are members of its folder sets as function entries. Fails with the positive sign before the candidate. | `TestRegistrationCandidates/class_mark,_*` |
| 06c.4 | **Two servers.** An interceptor in the list a server is made with is a candidate on that server's name; its folder set holds only the first server's service methods, and the root set both servers'. | `TestRegistrationCandidates/interceptors,_*` |
| 06c.5 | **Files of tests and importers are facts.** A line inside a file that the reader took as a file of tests is a candidate and says so (`InTestFile`), also in an application folder with such a name. A line in a file that only a test imports is a candidate like the same line in a file the application imports, in each language; its importer fact names the importers the reader saw and those that are tests, and says when a file was left unread. A file whose application importer the reader does not see stays a candidate. | `TestRegistrationCandidatesImporters`, `TestRegistrationCandidatesUnseenImporter`, `TestRegistrationCandidatesFileOfTests`, `TestRegistrationFileImporters` |
| 06c.6 | **No saved byte.** A counted line stays a count and no row is added; the full suite and its pins pass unchanged; free scans give byte-equal `findings.json` and SARIF against the parent, and the 15-application parity of the lead passes. | `TestRegistrationCandidatesChangeNoRow`, `go test ./...`, parity record in the pull request |
| 06c.7 | **Selection and order.** The languages' candidates join in source order, a selection narrows their entries and sets, and the functions asked are counted once for each definition. | `TestRegistrationCandidatesSelection` |
| 06c.8 | **Saved rows are covered.** Every row that a scan saves tied by its object only, or untied, and that no reader placed, has a candidate, with no exception: on the three blind fixtures, the two reader fixtures, a function written in a mark on an object (Python and TypeScript) and every fixture of 06c.1 to 06c.5, the files of tests included. A candidate that fails the location rule, or that a reader placed, is left out. | `TestRegistrationCandidatesCoverSavedRows`, the same check in `TestRegistrationCandidates`, `TestRegistrationCandidatesImporters`, `TestRegistrationCandidatesUnseenImporter`, `TestRegistrationCandidatesFileOfTests` and `TestRegistrationCandidatesObjectChain`; `TestRegistrationSavedCandidatesLocationRule` |
| 06c.N | No framework, queue or library name in the collector, the two candidate files (`parse` and `analysis`) or the readers' registration files. | `TestRegistrationCollectorNamesNothing` |
| 06c.P | The bar of 06.P against the parent: the median of five paired whole scans, at most 10% more time and 200 MB more peak memory on the largest sample of each language. | Cost table in the pull request |
| 06c.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) |

## 7. Test strategy

**Fixtures are synthetic**, with the invented interfaces `quill` and `wire`, three languages. No sample name enters a
fixture. One fixture needs an entry inside a file of tests, which only a route reader records; it uses the interface
of `TestRegistrationLimits`. The listing's candidate lines are read by `TestRegistrationListing` of the pipeline. Focused run: `go test ./scan/cli -run 'Registration' -count=1` and
`go test ./scan/internal/parse ./scan/internal/analysis -count=1`. The free scans read the listing for the candidate
counts of the four applications of the design (section 13 of this file records them) and compare the saved files with
the parent's.

## 8. TDD entry point and prescriptive execution sequence

1. Write `TestRegistrationCandidates`: it fails with no candidate on the report.
2. Keep the candidates in the collector, before the positive sign; the sets; the selection: green. Show 06c.3 and
   06c.4 red with the positive sign put before the candidate.
3. The importers and the importer fact with `TestRegistrationCandidatesImporters`; the line inside a file of tests
   with `TestRegistrationCandidatesFileOfTests`: red while Go leaves such a line out, or without the fact.
4. Free scans, counts and costs. Then this contract, the amendment of 06 and the gates.

## 9. Definition of done

- [ ] Every section 6 row has passing evidence. No saved byte moved.
- [ ] 06 says that the positive sign is offline only and names the two questions; 08 owns them.
- [ ] A fresh verifier reports no unresolved defect. Human acceptance stays with the owner.

## 10. Open questions

None for this step. Known limits, none of which loses a candidate:

- **The importer fact.** The readers do not see every importer (section 4), so the fact can say "only tests" of a
  file that the application loads; the JavaScript module resolution does not resolve a workspace package by its
  name; the PHP importers do not read includes by path or names written in full.
- **The file-of-tests fact** is the reader's reading of a path name. It is true of the name and does not prove that
  the application does not run the file.
- **A middle object that only passes objects on** (`NO, LIMIT`, pinned by
  `TestRegistrationCandidatesObjectChain`). The readers record a call that hands an object over only when that
  object is the receiver of a line that hands a function over. In `app.mount(api)` with `api.mount(v1)` and no
  function handed to `api`, the step from `api` to `app` is therefore not recorded, and a candidate on `app` has no
  `object` set. Its folder sets still hold the entries, so no entry is out of reach of an answer. Recording the step
  means a new call value in the three readers, which can turn a value that 06 counts as unresolved into an object and
  so move a saved count; it belongs to a step that may change saved bytes, at the latest the rewrite of 08. A middle
  object that a function is handed to, and an object that holds only function entries, are followed.

How the judged phase words the two facts for the model, and whether it orders or budgets by them, is the rewritten
08's.

## 11. Run log protocol

Read the ignored [series log convention](README.md#implementation-gates) and the latest commits before resuming. Append
under 06c after each commit: commands, results, deviations and the verifier report.

## 12. Agent implementation prompt

```text
Implement only 06c in the assigned sibling checkout on registrations-candidates. Read AGENTS.md,
.zazz/specifications/report-shared-code-middleware/06c-judge-candidates.md and the prerequisites of section 1.
Confirm path, branch, parent and scope before editing. Start with section 8. Send no paid request; scan only
through the guard, one at a time. Verify every criterion on the tip. Return scoped work, test evidence and
draft PR text. No push, PR creation, merge or following step without instruction.
```

## 13. Implementation and review change log

2026-12-22 · Owner · Approved the design of session 15 (candidates in memory, function entries as set members, the
importer fact and the rule of test support; the positive sign offline only).

2026-12-22 · Implementation · The candidates, the sets and the selection; the importers of three readers; the rule of
test support. Free scans, candidates by line and by function, against the design's probe (functions): NestJS
development application 382 lines and 265 functions (probe 272), juice-shop 174 and 159 (171), vuln-django-play-plus
62 and 44 (47), vuln-symfony 13 and 13 (13). Each probe function not here is a base or a type thunk, out by design,
or a start script of the NestJS application that only its test imports (5). Costs: the median paired time is within
+3.5% on every sample, peak memory within +7 MB.

2026-12-22 · Implementation · The free scan of juice-shop showed the rule of test support dropping the server file:
the importers read `import()` too, and a file that registers entries is deployed code.

2026-12-22 · Owner decision and review pass 1 · A line inside a file of tests stays out. "Only files of tests import
this file" no longer drops anything: it is a fact on the candidate for the model, with the importers that the reader
saw. The guard for deployed files is gone with the rule. Row 06c.8 added; section 2 names every rule that leaves a
line out; `parse.Registrations.CollectedCandidates` is named for what it holds. Free scans, candidates by line and by
function, before and after: NestJS development application 382 and 265, then 387 and 270 (the five lines of its
launcher are back; 13 lines carry the fact "only tests seen importing"); juice-shop 174 and 159, unchanged (every
candidate says that a file was left unread); vuln-django-play-plus 65 and 47, unchanged; DVWA 9 and 9, unchanged.
`findings.json` and SARIF are byte-equal with `stage` on the four.

The count of vuln-django-play-plus moved from 62 and 44 in the first entry to 65 and 47 in the entry of pass 1 because
the sample itself changed between the two measurements, not the scanner: its checkout gained two lines that hand a
service class to a server (`results/desk/servers.py`) and one more name in a list of `vuln_django/settings.py`. Every
other candidate of the first listing is in the second, at its moved line.

2026-12-22 · Owner decision ("Yes, make it a fact") and review pass 2 · "This line is in a file of tests" is a fact on
the candidate (`InTestFile`), like the importers; Go leaves nothing out as test support, and 06c.8 holds without an
exception. This supersedes the decision of pass 1 that kept such a line out. Which files the collection reads and the
readers' decision by path name are unchanged. A function written in a mark is left out only on a line without an
object of the project. The object's set follows every call that hands one object to another, in memory, also through
an object without entries and for an object that holds only function entries; the saved `handed_to` links are
unchanged. One limit is pinned and named in section 10: a middle object that only passes objects on, which the readers
do not record. Tests added for the candidate lines of the listing, the Python importer with a syntax error (its check
in the importers was dead code and is gone: the loader gives such a module no import table) and a PHP use clause of a
class that two files declare; the names test reads the candidate file of `analysis` too. Free scans, candidates by
line and by function, before and after: NestJS development application 387 and 270, juice-shop 174 and 159,
vuln-django-play-plus 65 and 47, DVWA 9 and 9, all unchanged, with the same sets on every candidate; no candidate of
the four stands in a file of tests. `findings.json` and SARIF are byte-equal with `stage` on the four.
