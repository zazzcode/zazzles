# Give each invocation its own question, with the code it depends on

## Capability

For every reachable pair of an invocation and an operation, the decision model gets one SQL text question whose text and supplied source identify the caller, its input, the conversion or check on that input, the helper, the receiver and the operation, and hold no unrelated function. The [measurement](../../evaluation/invocation-evidence.md) is the baseline: 44 questions identify 33 of 45 pairs, and a padded helper file brings up to 173 unused functions.

This contract follows the [measurement contract](invocation-evidence.md). Its tests are the oracle and stay fixed: a repaired defect makes its known discrepancy fail, and only then is that discrepancy deleted.

## Required reading

[Design principles](../../standards/design-principles.md), [request standard](../../standards/decision-model-requests.md), [scan design](../../standards/scan-design.md#go-establishes-facts-the-model-judges), [measurement results](../../evaluation/invocation-evidence.md), [Language Adapters](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md#where-the-border-is).

## The five questions

1. **Pattern.** One function of the project is reached more than once from one entry, or holds more than one operation. Each way to reach an operation is its own question.
2. **Rule.** A record is one operation reached through one sequence of calls. Three cases: two calls in one handler, in either order; two handlers; two calls two functions deep.
3. **Languages.** The rule is the same. Python and JavaScript each drop it in their own code, so each language package gets one correction. No new Language Adapter: the source selection asks the syntax answers that exist and a few more, all data or a plain reading: which statements only define something, which route an entry has, which node kinds are functions (`SourceFile.Functions`) and which kind is the block that holds the statements of one (`SourceFile.Block`).
4. **Simplest version.** Slice 1 alone. It loses the Python question's target (both questions would read `request.args`), and in a file over 16,000 bytes it sends only the 60 lines on each side of a place.
5. **Failure.** A missed call path gives fewer questions, which the strict measurement shows. A slice can leave out code that decides the answer. The request names it, and a slice that a limit cuts is stated in the record.

## Slices

Three stacked pull requests. The first targets `stage`, which has the measurement. Each has its own acceptance.

| Slice | Branch | Base | Counted files | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| Measurement ([contract](invocation-evidence.md)) | `sql-invocation-measure` | `stage` | 7 | none | The known discrepancies are what the scanner does today |
| 1 · A record per call path | `sql-invocation-identity` | `stage` | 37 | The measurement, merged | A1b, its reversal and the variant leave the known list in JavaScript and TypeScript |
| 2 · The question names its invocation | `sql-invocation-request` | `sql-invocation-identity` | 16 | `CallPath` | All 18 programs but B2a in JavaScript and TypeScript pass the strict measurement |
| 3 · A slice with the names of the rest | `sql-invocation-focus` | `sql-invocation-request` | 67 | `CallPath`, the order of excerpts, `evidence-v9` | The six padded copies leave the known list; the size limit of a request holds |

Slice 1 owns the shared field `CandidateUse.CallPath`, slice 2 the wire version. What `stage` does while only a part has merged:

- **Measurement only:** the scanner is unchanged.
- **After slice 1:** JavaScript and TypeScript ask about the input of each call. Python records both calls and sends two equal questions, which read `request.args` and share one answer. No question names its calls yet.
- **After slice 2:** each question names its calls and its input. A file up to 16,000 bytes is still sent whole, so unrelated functions go with it. When slice 2 is released alone, slice 3 needs wire version 10.
- **After slice 3:** the state that this contract describes.

A slice can be reverted alone only when no slice above it is on `stage`: slices 2 and 3 read `CallPath`, and slice 3 builds on the request of slice 2. Revert from the top.

### Slice 1 · A record per call path (`sql-invocation-identity`)

- `CandidateUse.CallPath` holds the calls on the way from the handler to the operation, outermost first. Each language package states it in its own way and `analysis.SameCallPath` compares two of them. It is the one meaning of a call path. It is not saved (see the owner decision below).
- `langpy`: the flow keeps the open calls in `path` and `addUse` copies them to every record. `sqlTextRecorded` counts a record as this call's only when its call path is the same. The saved context cannot serve: it also keeps the calls that have returned.
- `langjs`: the flow keeps the open calls in `path`, set where a function of the project is entered, and `addUse` gives them to every record when it is made. The text reading that `sqlTextTwin` and `sqlTextRecord` keep for a record is stored and read by the record's ID and call path. A callback that runs in a helper, such as that of `values.forEach`, keeps the path of the helper. A callback that is an entry of its own starts without one, although its context holds the calls around it (`TestSQLTextRecordInACallbackOfAHelper`, `TestCallPathOfACallbackEntryInsideAHelper`).
- `langpy`, followed methods: `followMethods` adds only the records that an entry does not have. It compares the call path too. Without it, a method that reaches an operation which the handler also reaches through a function lost its record when both had the same dependencies (`TestFollowedMethodCallPath`). `followMethods` handles every kind of record, so a followed method of any family can gain a record this way, and with it a question: a command or a log that a handler reaches through a function and through a method now has two. A command or a path that is reached twice through functions keeps one record, as before.
- **Limit for functions that the project does not call.** The search for such functions (`function_roots.go` in both packages) keeps one record for each entry and operation (`recordPicker.covered`). Two calls of a helper from a function entry still give one record, in Python, JavaScript and TypeScript. So does an operation that only this search reaches from a route.
- **Growth.** One record for each call path means more records and questions. Existing limits hold them: calls are followed three functions deep, and an entry has 24 helper calls, in Python 96 more for the later branches of an `elif` chain and 24 of its own for followed methods. Past a limit the scan leaves a gap.
- No saved field, no request text and no golden changes. Reports of programs with two such calls gain or correct a record; that is the repair.

**Who owns what** ([rule](../../standards/code-structure.md#1-package-layout)).

| Part | Owner |
| --- | --- |
| Syntax: which calls are open | `scan/internal/langjs` and `scan/internal/langpy`. `addUse` of each flow sets `CandidateUse.CallPath`, and so does the HTML output record in `langpy/templates.go`. Records made elsewhere, such as those of input validation and configuration, have none. |
| Type that crosses the boundary | `[]analysis.Evidence`: the span of each call, outermost first. It holds no syntax node and is not saved. |
| Shared identity | `scan/internal/analysis`: `CallPathKey` and `SameCallPath`. In this slice only the two language packages read them, to keep the records of two calls apart. |

`langphp` and `langjava` set no call path, so their records do not name their calls. In PHP, two calls of one helper give one SQL text record, with the input of the first call; a driver contract such as `php-mysqli-v1` records both. Java has no SQL records. Its log records are told apart by their transfers. A new reader sets `CallPath` and does not add a second identity.

**Owner decision: save the call path.** A saved Python report still cannot tell which of two calls a record belongs to, so the 64-program comparison of the Language Modules drafts, which this stack does not hold, lists `2.ambiguous` for A1b. Saving `call_path` is a schema change that touches golden reports.

Acceptance: the strict measurement passes A1b, its reversal and the variant in JavaScript and TypeScript. Python records two SQL uses with the right input each (the question stays ambiguous until slice 2). Unit tests at each owner: a second call in one handler, a helper two calls deep, the reversed order. The 64 originals and 17 variants of those drafts kept their saved relationships except where a row was wrong before; this was checked before the rebase onto `stage`.

### Slice 2 · The question names its invocation (`sql-invocation-request`)

The SQL text request gains, in `judge/sql_text_operation.go` only:

- `reached_through`: the calls of `CallPath`, each with file, line and text. Left out when the operation is in the handler itself or when no supplied excerpt holds a call: the request never names code it does not show.
- Each of `request_values` is the value as the source reads it: the text of the dependency's source, extended over the reads that directly follow it (`request.args`, then `request.args.get('shelf')`). Python records the container as the source; JavaScript records the read.
  - **What a read is.** A step of the kind `field_projection` that adds a field, one key or index in brackets, or a call of `get` (`sqlTextRead`). The rule is one for all languages. The kind alone is not enough: the scanner also records it for a slice and, in Python, for a method that it does not know, such as `request.get_data().decode()`.
  - **Where the name ends.** At the first step that is not such a read: a conversion around the read, `.strip()`, a check, a joined text, a fallback, a type assertion. A form that the list does not have makes the name shorter; it never adds a conversion.
  - **Limits.** A read through a variable or a pattern (`args = request.args`, `const { shelf } = req.query`) names the container. So does a read through a method other than `get`: `request.args.getlist('ids')[0]` is named `request.args`. For a nested read Python and PHP name the whole chain, JavaScript the first field. What is written inside the call of the read stays in the name: `request.args.get('q', type=int)`.
- Two calls on one line differ by their text. Two calls with the same text on one line get one question; that limit is recorded. A call that no excerpt shows is left out, so two records that differ only in such a call have equal questions and share one answer.
- One sentence in the task says where the calls are and that another call of the same function is a separate question. It does not claim that the list is complete or that a value passes through each call.
- Excerpts are ordered along the path: the handler's file first, then each file that a call leads into, then files that are not on the path. The operation's file is last, also when it holds a call of the path, unless it is the file of the first call.

**Who owns what.** `scan/internal/judge/sql_text_operation.go` is the one place that builds this request (`sqlTextPayload`). It reads records and no syntax tree: `call` comes from `Sink`, `reached_through` from `CallPath`, `request_values` from the source and transfer steps of each dependency. Every language package supplies the same `CandidateUse`, so a new language needs no code here. A PHP record has no call path: its request has `call` and `request_values` (`$_GET['f']['name']`) but no `reached_through` and no sentence about it. Its excerpts keep the order without a path: the handler first, then by file and place.

This is a change of request content. By the [request standard](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) it needs a new wire version and a paid measurement of the records that receive it. The fields are places in the supplied source, not conclusions. **Owner decision (approved 2026-12-25, done):** the wire version is `evidence-v9` in the scanner, the Agent module, the run manifest schema and the four judged fixture manifests, and the pinned request digests are refreshed by the tests' own commands. No other request changed, so the shared body of the other families keeps `evidence_version` 8. Both readers accept only the version of their build, as before.

Acceptance: strict measurement passes all 18 programs except B2a in JavaScript and TypeScript ([why](#tried-and-dropped)). A reviewer who sees only one decoded request names the pair.

### Slice 3 · A slice with the names of the rest (`sql-invocation-focus`)

`parse.AttachSQLTextSource` attaches the source of Python, JavaScript and TypeScript records (PHP keeps `SQLTextExcerpt`). The files are that of the operation and those of each call of the path, each source and transfer, each definition that the statement text was read through, and each piece of evidence that the request sends; also the middleware and hooks of the route, the call that registers the route and the call that mounts its router, where the record has them as evidence. The rule is the same for every file size. The unit is the top-level statement; only a function that registers the route or mounts the router is taken apart (below). A unit is sent whole, or its name is.

**Who owns what.** The two language packages read the syntax. The shared core decides which statements are sent, for every language in the same way.

| Part | Owner |
| --- | --- |
| Syntax: what is a name, what only defines, which statements are an entry and its route | `scan/internal/langjs/source_file.go` and `scan/internal/langpy/source_file.go`. Each fills in one `parse.SourceFile` per file (`sourceFile`), and `literalRoute` states the route. Python lists the entries there (`noteEntries`); JavaScript and TypeScript list them where the record is made (`sqlTextEntries` in `sql_text_record.go`). |
| Call of the shared code | `sqlTextFinish` in `langjs/sql_text_record.go` and `sqlTextSource` in `langpy/sql_text_follow.go`. |
| Shared consumer | `parse.AttachSQLTextSource` in `scan/internal/parse/sql_text_source.go`: which files, the limits, the gaps. The other files beside it have one task each: `source_file.go` (statements and names), `source_slice.go` (which are sent), `source_open.go` (a function that mounts or registers), `source_around.go` (a file with no selection), `source_excerpts.go` (excerpts from lines), `source_not_shown.go` (the line of names), `entry_route.go` (which entries a request can reach both of). |
| Reader of the result | `scan/internal/judge/sql_text_operation.go`. It reads the evidence of the record and no syntax tree. |

What crosses from a language package into `parse`: `parse.SourceFile`, `parse.EntryRoute`, `parse.EntryStatement`, and `analysis.Span` for each definition that the text was read through. `SourceFile` does hold Tree-sitter nodes: the root, the bindings, and four functions that take a node or a binding (`Name`, `Defines`, `Reads`, `WritesOuter`). `parse` is the core that may read nodes. What leaves it is `analysis.Evidence` in `CandidateUse.Context` and `analysis.Gap`: text, digest and byte ranges, no node.

- **PHP** keeps `parse.SQLTextExcerptEvidence`, which cuts with `SQLTextExcerpt`: the whole file up to 16,000 bytes, otherwise 60 lines on each side. Its callers are `sql_text_emit.go` and `sql_text_follow.go` in `langphp`.
- **Java** has no SQL text records today, so nothing calls the slice. They are [planned](java-sql-text.md) as a new reader of it.
- **A new reader** supplies for each file the root, the source, the `Bindings`, the comments, `Name`, `Reads` and `Defines`. It adds `WritesOuter` when a function can write a name of the file, `Functions` and `Block` so that a function can be opened, and `Entries`. For the record it gives the route, the definitions and a function that returns the file by name. Without `Defines` every statement counts as one that runs. Without a route every entry of the file counts as one that the request may reach. Both send more, within the same limits.

A statement is whole when one of these holds. The order is 1, 2, 3, and directly after each statement comes what 4 adds for it:

1. It has a place of the record.
2. It does more than define something, such as `app.use(check)`, `hooked = app.use(check)` or a decorated function that is no route.
3. It is another entry that the request of the record may reach too.
4. It binds or writes a file-level name that such a statement reads, and so on.

Every other statement is in one line per file, unless other evidence that is sent holds it in full: `[not shown in full in this file: clean, allowed, Item, app.use( ×3, GET /y, … +12]`.

The slice does not try to be complete: frameworks and other files call code that the file never names. It is small, it does not depend on the order of the evidence, and in a file that it covers it leaves out nothing silently. A file with no place of the record is not in the request (Known limits).

**The registration of the route is a place,** also when the handler is in another file: `app.get('/x', ctrl.read)`, `app.add_url_rule('/x', view_func=entry)`, `path('x/', digits(entry))`. The record has it as `route_registration` or `registration`. For a function whose registration the scanner does not read, `registry.add('/x', ctrl.read)`, it is `function_reference`, the code that hands that function over. Each names the handler or the path of this record, or is a route before it in the same file. A `function_reference` can also be a call that does not run the handler, such as `log.info(entry)`; see Known limits (`TestRelevantSourceOfTheRegistration`, `langjs` and `langpy`).

**A function that mounts the router or registers the route is opened.** The rule is the same for both; "mount" stands for either. The mount stays a place, but a start function that holds all middleware and all mounts is not sent whole (owner decision, 2026-12-25). The top-level statement around the mount is replaced by its parts: the first lines up to the block, each statement of the block, and what follows the block when that is more than closing signs, such as `})().catch(report)`. The rule is the same in Python, JavaScript and TypeScript. Sent are:

- the parts with a place, and always the first lines and what follows the block;
- the parts before the last mount of the record that do more than define something, such as `app.use(check)`, and the other entries there that the request may reach too;
- what binds or writes a name that these read, in the function or in the file, wherever it stands: `limit = Number` after the mount is sent when a middleware before it reads `limit`.

Every other part is in the line of names, after the name of the function. The statement stays whole when one of these holds:

- the mount is not a statement of the function's own block: it is in a condition, a `try`, a `with` or a loop;
- the mount is in a callback or inner function, or in a function that is one expression;
- two mounts of the record stand in different blocks of the statement;
- the statement holds a place of another kind too: the operation, a call of the path, a source, a handler or a helper. Middleware and hook evidence is no such place; it keeps its own part.

What follows a nested mount can run before it, so there the order in the source proves nothing. In a class whose method mounts the router, the first lines are all lines up to the block of that method.

The details of the rule:

- **What only defines.** An import, a function, a class, an assignment to a name, an export, when it calls nothing at load time. The language package answers that for a statement (`SourceFile.Defines`). A call other than `require('x')`, `new`, a write to a member of an object, a static block and a decorator of the statement do more. A value in the body of a class, `id = Column(Integer)`, is a definition. A form that is missing there stays whole.
- **Names of the file.** A member of a class, such as `__init__`, is no name of the file, so classes do not bring each other. A type in quotes, `item: 'Item'`, reads its names.
- **Another entry** means the same at file level and in an opened function, where it also has to stand before the last mount (`TestRelevantSourceOfRoutesInAFunction`, `langjs` and `langpy`). It is left out only when the methods differ, or when the language package states both paths and they are apart: another number of segments, or another literal segment at the same place (`EntryRoute`). A parameter takes any one segment. Case and a slash at an end are no difference. A catch-all, a regular expression, an optional segment, an unknown converter, a prefix, a path that is not read, or a record with no route means that it may run. Two paths with a prefix that is not read are compared only when they are on the same router. A Python function with a second mark of the application, such as `@app.before_request`, may run.
- **The name of a statement** is the names that it binds in the file or, for a part of an opened function, in that function. Without one it is the method and path of its routes, and without these its first line up to the first string, at most 60 characters. So no text of a string or comment is a name, except the path of a route. A label that stands for more than one left-out statement has their number, `app.use( ×3`.
- **The mark** is the same in every language and is no comment, because comments are blanked. It is an excerpt with no source text. One sentence of the task explains it, only when it is sent: "[not shown in full in this file: names] in source is no code: it names the statements of that file, such as functions and routes, that this request leaves out or shows only in part; a name ×N stands for N of them, and … +N counts further ones."
- **Limits.** The slice of the file of the operation gets 16,000 bytes, and all other files of a record together get as many, each excerpt counted with its file and line. A function that is also handler or helper evidence counts like any other statement. When the limit leaves it out, it is not named, because the evidence shows it (`TestRelevantSourceOfLargeEvidence`, `langpy`). Under 64 KiB the request always has that evidence. Above it the budget can drop it; then the request neither shows nor names it, and only the record lists the loss (Known limits). The names have a limit of their own, 2,000 bytes in the same two parts: 150 names of ten letters fit, and the rest is `… +N`. Names therefore never take the place of source, and more functions beside the record do not remove a statement. The order is fixed: the operation's file, the files along the call path, the rest by name.
- **When a slice does not fit,** statements are left out from the end of the order above until it does, and named: first the other entries, then what runs, then the places; in each group the last one first, and what a statement reads before the statement itself. So a hook does not lose its body while later statements stay (`TestRelevantSourceKeepsTheBodyOfAHook`). The statement of the operation, and of a place that no other evidence shows, is never left out. When these alone do not fit, or with a syntax error, each such place keeps 60 lines on each side, and `parse.RelevantClosure` adds what the places depend on by name while all that fits. The lines around a place are sent even when they exceed the limit, because a place that the request names has to be shown.
- **A limit says what it did.** Each of these steps gives the gap `evidence_omitted_for_size` in the coverage of the record when code of the file is in no excerpt; blank lines and comments are no code. The gap says "cut to fit" only when size decided, not for a file with a syntax error (`TestAttachSQLTextSourceStatesOnlyWhatIsMissing`, `parse`). It changes no status, and the SQL text request does not send gaps.
- **Above 64 KiB** the budget of the judge leaves out evidence. It never leaves out what holds the operation, a source or a transfer. When that alone is too large, the record is not judged and says `evidence_too_large` (`TestRequestWithLargeFunctionsOnThePath`, `judge`). The line of names has no source text, so nothing else holds it: it goes last and is not recorded as lossless (`TestRequestOverTheLimitKeepsTheNames`, `judge`).
- Comment prose is blanked everywhere, and a docstring of the file is no statement.

All sizes below were measured offline, with no model call. "Before" is this rule without opened functions and counted labels.

Bytes of the first request of A1a. The helper file is as it is, or padded to 14,500 and 17,500 bytes. One padding shares nothing with the record, the other reads its receiver (`TestInvocationRequestFocus`):

| Language | Unpadded | Shares nothing, 14,500 and 17,500 | Reads the receiver, 14,500 and 17,500 |
|---|---:|---:|---:|
| Python | 5,099 | 7,195 and 7,195 | 7,188 and 7,190 |
| JavaScript | 5,477 | 7,450 and 7,450 | 7,458 and 7,459 |
| TypeScript | 5,434 | 7,530 and 7,530 | 7,524 and 7,524 |

With 50, 100, 140, 150, 300 and 900 Python functions that read the receiver the request has 5,738, 6,288, 6,728, 6,838, 7,190 and 7,190 bytes (`TestInvocationRequestSharedReceiver`).

All SQL text records of three real programs. An excerpt is counted as JSON with its file, line and text. A whole request is the complete body for `gemini-decision-1` that `Client.Preview` returns, with the task, the questions and all source; the tests hold it equal to the body that is sent:

| Program | Records | Excerpts before | Excerpts now | Largest record now | Requests before | Requests now | Largest request now |
|---|---:|---:|---:|---:|---:|---:|---:|
| `vulnerable-node` | 20 | 86,578 | 72,944 | 7,292 | 198,489 | 185,005 | 15,836 |
| `vulnapp-python` | 14 | 17,344 | 17,344 | 2,094 | 78,207 | 78,585 | 6,880 |
| `capital` | 7 | 11,909 | 11,909 | 2,023 | 86,545 | 86,707 | 14,829 |

`server.js` of `vulnerable-node` mounts the routers in one function. It takes 37,452 bytes in 14 records, before 51,086, and the requests of the program are 6.8 % smaller. The two Python programs have no mount as evidence, so nothing is opened. They grow because the sentence of the task is 27 bytes longer. In all 41 records the registration, where there is one, is in a file that was sent already, so it adds nothing here. `pygoat` and `NodeGoat` have no SQL text record.

This changes saved `source_excerpt` evidence and the requests built from it. **Owner decision (approved 2026-12-25, done):** the change is part of `evidence-v9`, the version of slice 2, because both go to `stage` together. The ten tests that pinned excerpts or request digests are refreshed, and the pins that follow from them.

What the refresh shows, compared with slice 2 on 186 fixture folders (some lie inside others, so a program can count more than once):

- 95 of 127 SQL text records have another request. No request of another kind of record changed, also not when the size limit was lowered to 95, 85, 70 and 50 % of each request.
- No record, status or count of findings changed. Every operation, source and transfer that an excerpt held is still in one.
- **Another ID.** The ID of a record covers its context, so these 95 records and their findings have a new ID. A list of findings that was saved by an earlier build does not match them by ID.
- **Fewer shared answers.** Two routes that reach one operation in the file of the routes, with no call path that differs, now send different slices, each with its own route. Before, the whole file was equal for both and one answer served the two. In the fixtures one pair is affected: the two routes of `registrations/readers/blocks/node` behind the middleware `audit`, which holds the query, are now two requests instead of one. An application with such a middleware on many routes gets one request for each route.

Known limits:

- Named only: a factory that registers a check, and the check, when the record does not have the mount in it as evidence; a function that only another file calls; a decorator of the handler that is defined in another file; the handler of another route that changes shared data; an import for its effect; `exports.clean = function …` that the file uses as `self.clean(value)`; a subclass that overrides a method of the path and that no whole statement names; in the body of a class, a value or a decorated method that registers something.
- **Not in the request at all: the JavaScript file of a mount without a path in a function.** `items.js` has the router and its route, `server.js` has `function start() { const app = express(); app.use(fix); app.use(items); app.listen(1) }`. The scanner does not record such a mount, so `server.js` is neither sent nor named, and `fix` with it. A path, `app.use('/items', items)`, a route in the same function, or the same calls at file level bring the file back (`TestRelevantSourceOfAMountWithoutAPath`, `langjs`). When the mount is in the file of the route, the function is named only (`TestRelevantSourceNamesWhatItCuts`).
- **Not in the request at all: the Python file that registers the router of a decorated route.** `main.py` has `@app.before_request` and `app.register_blueprint(bp)`, `items.py` has `@bp.get('/x')`. The scanner reads the registration for the prefix and does not keep it as evidence of the route. It does so for a route that a call registers (`mount_binding`), and there the file is sent, as in JavaScript (`router_mount`). `TestRelevantSourceOfTheMount` in `langpy` pins both.
- **Not in the request either: the file of the usual Python factory,** `def create_app(): app = Flask(__name__); app.register_blueprint(bp)`. The scanner reads mounts on an application of the file level only, so there is no mount evidence and nothing to open. This was so before functions were opened. `TestSourceOfAFactory` shows what is sent once the evidence is there.
- **A hook registered after the mount in an opened function is named and not shown,** although Flask runs it for every request: `def setup(): app.register_blueprint(bp); app.before_request(check)` (`TestRelevantSourceOfAHookAfterTheMount`, `langpy`). At file level it is whole.
- A function with a nested mount stays whole, also what follows and cannot run first (`TestSliceOfANestedMount`, `TestRelevantSourceOfANestedMount`).
- About 16,000 bytes of other code that runs before a check, in file order, are enough to cut the check or its body: 20 statements of 800 bytes. This is so in each language, at file level and in an opened function. The check is named and the record has the gap (`TestRelevantSourceOfALateCheck`, `langjs`; `TestRelevantSourceOfALateHook`, `langpy`).
- Large functions on the path use up the same limit. With 17,000 bytes of them in the file of a `before_request` hook, the body of the hook is cut from a request of about 22,000 bytes. It is named and the record has the gap (`TestRelevantSourceOfLargeEvidence`, `langpy`).
- A function over 16,000 bytes that holds the handler inline is not opened: the 60 lines around the place are kept (`TestRelevantSourceFallback`, `langjs`).
- A record with no route brings every route of its file.
- In Python a call that registers another route, `app.add_url_rule('/v0', view_func=other)`, is sent as code that runs. The scanner knows such a call by its shape only, and `app.before('/admin', check)` has the same shape and decides the answer. Many such calls can use up the limit before a hook that stands after them (`TestRelevantSourceOfRegisteringCalls`, `langpy`).
- A file that only hands the handler to a logger, `log.info(entry)`, is a file of the record when the registration is not read. When it runs much and its name comes first, it takes the limit of the other files, and the file that registers the handler has only its line of names. Both files have the gap.
- The 60 lines around a place in a file with no selection can overlap a function that is evidence. That part is in the request twice (`TestRelevantSourceSentTwice`, `langpy`).
- After the budget of 64 KiB leaves out an excerpt, the line of names does not list what the excerpt held. The omission is in the record only. A small check in a third file can even be lost while the record calls it lossless: the budget leaves it out because an excerpt holds it, and then leaves out that excerpt too (`TestRequestBudgetLosesAContainedCheck`, `judge`). The code is older than this slice, whose larger excerpts reach it sooner. Its repair is a separate change, because all weakness families share the budget.
- Above 64 KiB the budget can also drop a small check of a helper file on the path before a large excerpt of unrelated code, and the request does not name the check: with three helper files of about 15,500 bytes that run, a request of 106,249 bytes is cut to 26,989 without the check of the second file. The record lists the loss, and the repair belongs to the same separate change (`TestRequestBudgetKnownLimitDropsACheckBeforeAnExcerpt`, `judge`).
- An unrelated statement between two whole ones, also inside an opened function, splits an excerpt, which costs its file and line again, about 70 bytes. In a file whose slice is that close to the limit this can leave out the last statement.
- A file that runs much when it is loaded uses up the limit of the other files before the next one.
- A file that is one very large statement, and is not opened, keeps the lines around its places.

Acceptance: the padded copies miss no fact and show no unused function. The dropped-definition mutation still fails. The source that is sent is the same for 0 to 300 functions that share a name with the record. Tests in `parse`, `langpy` and `langjs` (JavaScript and TypeScript), most with a small file and a padded one that must show the same: the counterexamples of the reviews, entries that may run and that cannot, exports, statements that run and that only define, a receiver set in another function, middleware, a request hook, the file of the mount and that of the registration, a function that mounts or registers (declared, a value, called where it stands, nested), counted labels, class members, quoted types, each step of the limits, a hook and its body under the limit, large evidence that is not named, an export with a comment behind it, a request over 64 KiB, the fallback, the gap and the order.

## Tried and dropped

**A literal argument that decides a branch (JavaScript, TypeScript).** In B2a the second caller passes `false` and the operation under `if (includeExtra)` is still asked about. Not following the branch was built and removed after review:

- Without more, the search for functions that nothing calls reads the operation again on its own and sends a larger question that names no caller.
- Marking the operation as read hides a real one: `read(value, false)` that calls `read(value, true)`, and a second call that the flow does not follow, such as `inventory.call(null, value, true)`, end with no record and no gap.

The assumption it disproved: that an entry's flow is the only reader of an operation. The pair stays a known discrepancy. A next attempt belongs in that search, or in a closed answer that lets the model say the operation is not reached on the stated path.

**Selecting only what a place reads by name (slice 3, first form).** The source of a record was the statement of each place plus, transitively, the statements that bind the names it reads. It cut the excerpts of 224 fixture records from 345,912 to about 75,000 bytes and passed the measurement. Three reviews each found ordinary code that decides the answer and that no name leads to: middleware and request hooks, a function registered on another object than the route's, a write through a member (`app.locals.db = …`, `ALLOWED.add(…)`), `from x import *`. Each repair added a form to follow. The assumption it disproved: that what an operation depends on can be listed. The rule after it removed only what was thought not to matter; see below. The name-following selection stays as the addition for a file that is too large.

**Leaving out silently what nothing kept reads (slice 3, second form).** A file of any size was sent without the functions that no kept statement reads and without other entries, and nothing in the request said so. A third review found ordinary code in which that drops what decides the answer:

- Express: `app.all('*', fix)`, `app.get('*', fix)` or `app.get(/x/, fix)` before the route is "another entry", and `fix` went with it.
- Flask: `def create_app(): app.before_request(check); app.register_blueprint(bp)` in the file of the route. Nothing reads `create_app`, so `check` went with it. The same in FastAPI with `def make(): app.middleware('http')(fix)`, and in a JavaScript function that is not exported and does `a.use(fix); a.use(router)`.
- Python: a function that only another file uses, through `from pkg import store`, `import pkg.store`, `from pkg.store import *` or an import inside a function. The search for such imports missed all four, and its cost grew with records, functions and imports together.

The assumption it disproved: that unread code can be known not to matter. This was the third review with one more form of the same problem, so the approach changed instead of the forms: omissions visible, no search for imports.

**Small files whole (slice 3, third form).** A file up to 16,000 bytes was sent whole. In a larger one a function that nothing kept read, and another entry, was cut to its first lines with the mark `[body left out]`. It lost nothing silently, but the payload grew: a helper file of 14,500 bytes gave a request of 20,606 bytes in Python, 20,918 in JavaScript and 20,856 in TypeScript, where the second form gave 4,761, 5,048 and 5,101. At 17,500 bytes the first lines of all functions made it 25,914, 23,968 and 23,832. The owner rejected it: a request has a hard limit of 64 KiB, and files that agents write keep getting larger. The assumption it disproved: that visible omissions need the whole file or a line for each function. A count is enough for code that shares no name with the record.

**First lines of what shares a name (slice 3, fourth form).** Three tiers: whole, the first lines with `[body left out]` for a statement that shares a file-level name with a whole one, and a count of the rest. A fourth review measured it:

- The limit cut whole statements before first lines. With 125 to 145 helpers that read `db`, the body of a `before_request` hook that decides the answer was gone while 145 first lines were sent. At 150 it came back.
- The size had a cliff: 9,537 bytes with 50 helpers, 18,127 with 140, 5,008 with 150. The first measurement had padding that shares nothing, which is the best case.
- In `capital` the excerpts grew from 11,738 to 23,702 bytes, about 7,500 of them the JSON around 17 to 20 short excerpts per record.
- A count says that something is missing and not what. `exports.clean`, used as `self.clean(value)`, was only counted.

The assumption it disproved: that the first line of a function tells more than its name. A name costs about 11 bytes in one excerpt, a first line about 95 in its own.

**Cutting after the operation (slice 3).** Of a function that holds the operation, only the part up to the last place was sent. It gained 0 bytes: in 41 of 41 records of the three programs that function is already sent whole as handler or helper evidence, and a cut excerpt would be sent beside it. If that evidence were cut too, requests would fall by at most 0.2 % (`vulnerable-node`), 6.1 % (`vulnapp-python`) and 7.8 % (`capital`), on an earlier count of the requests that was too low, most of all for `capital`. The failing example is `def step(row): db.execute(state.q + row); state.q = clean(state.q)`, called in a loop: the write runs before the second call and would only be named. The assumption it disproved: that the source excerpts are where the bytes of the operation's function are.

**Joining excerpts when the gap costs less than a new excerpt (slice 3).** Requests fell by 0.3 %, 1.1 % and 0.1 % in the same three programs, on the same earlier count. Four short quoted constants between two kept lines make a request 32 bytes larger, because the escapes of JSON are not counted. A short unrelated route between two kept statements is shown. Most small fixtures had to be widened. The assumption it disproved: that the JSON around short excerpts is a large share.

**Names that the sent source mentions first (slice 3).** Under the limit of the line of names, these came before the others. No program reaches the limit: the longest line has 399 of 2,000 bytes. A common word counts as a mention, such as `use` for `app.use(`. The assumption it disproved: that the order of the names matters in real code.

**Sending what runs after the mount too (slice 3).** Estimated, not built. It would show the late hook of the known limits, but it gives back nearly all of the saving, because what follows the mounts in a start function also runs: other mounts, the error handlers, `listen`.

**Measured only (slice 3).** A limit of 1,000 or 600 bytes for the names makes the padded Python request 6,151 or 5,755 bytes instead of 7,158 (counted before the sentence of the task grew) and changes no program. Trimming the blanks that masked comments leave at line ends would save about 1 % on `vulnerable-node`. Source excerpts are 39 % of its requests, 72,944 of 185,005 bytes, so further slicing gains little.

## Out of scope

PHP and Java. Families other than SQL text. The call-argument pilot. #636. Prompt wording of the two closed questions. A new saved field.

## Verification

```sh
go test -count=1 -run '^TestInvocation' ./scan/internal/judge
ZAZZLES_INVOCATION_STRICT=1 go test -count=1 -v -run '^TestInvocationRequest(s|Focus)$' ./scan/internal/judge
go test -count=1 ./scan/...
go vet ./scan/...
go test -count=1 ./tools/docguard && go run ./tools/mdlint -base stage
```

## Paid evaluation

After slices 1 to 3 pass offline and the decoded requests are reviewed, the lead may compare baseline and candidate on `gemini-decision-1` under the [ledger rules](invocation-evidence.md#conditional-paid-evaluation). Expected answers are fixed before the first send in the evaluation page.

## Change log

| Date | Source | Decision |
| --- | --- | --- |
| 2026-12-25 | Third pass on the final slice; lead | Not counting evidence that is sent anyway made requests too large, and the budget rule against that lost a check. Both were taken out again: such evidence counts for the limit, and the budget is as before except for the names. An older defect of the budget is a known limit; its repair is a separate change. A fourth pass added a second case of it, a check that is dropped before a large excerpt. The limits are stated in bytes. A check that is cut at the limit is the stated limit, not one more wrong selection. |
| 2026-12-25 | Second pass on the final slice; lead | "Another entry" has one definition, at file level and in an opened function: the exception let unrelated routes push out a middleware. If a later review finds code that is kept although it is unrelated while a deciding body is left out and the limit is NOT used up, the selection is wrong again and the order in the file stops deciding. A cut at the limit is the stated limit. |
| 2026-12-25 | First pass on the final slice; lead | The registration of the route is a place, so its file is sent when the handler is elsewhere. What a statement reads comes directly after it in the order. Evidence that is sent anyway is not named. The names are dropped last above 64 KiB. A comment behind an export changes nothing. The limit of the mount without a path is stated as it is. Request sizes measured again with `Client.Preview`. |
| 2026-12-25 | Owner, on the router mount; lead, from a comparison of slicing strategies | The mount stays a place, but the function around it is opened: what can run before the mount is sent and the rest is named. Labels are counted. Four further ways to make the slice smaller were measured or estimated and dropped. |
| 2026-12-25 | Fourth independent review of slice 3; lead | First lines dropped. A statement is whole or its name is in one line, with a limit of its own. A statement that calls something at load time is whole. Members of a class are no names of the file, quoted types are read, paths are compared by segment, and the file that mounts the router is sent where the record has the mount as evidence. |
| 2026-12-25 | Owner, on the size of the requests | Whole small files dropped. One slice in three tiers for every file size: whole, first lines, counted. Another entry is left out only when its literal path or its method says that the request cannot reach it. The padded copies show no unused function again. |
| 2026-12-25 | Third independent review of slice 3; owner | Silent subtraction dropped (stop rule). A file up to 16,000 bytes is sent whole; a larger one is cut with a visible mark; the import search is deleted; a limit is stated in the record; comments are blanked in the fallback too. The owner accepts unused functions in the padded copies. |
| 2026-12-25 | Lead, from the measurement | Three slices. Identity in each language package, request and selection shared. Wire version and golden changes left to the owner. |
| 2026-12-25 | Paid comparison, Python | The converted value of the assignment variant was answered as text at 0.70 while JavaScript and TypeScript, whose requests name the read, were right. `request_values` now names the read in every language. |
| 2026-12-25 | Slice 3 comparison on the repository fixtures | The first selection lost same-file middleware, a request hook and a receiver assigned in another function, which the whole-file excerpt showed by accident. Added as places, peers and outer writes. 224 SQL text records: excerpt bytes 345,912 to about 75,000 before these additions. |
| 2026-12-25 | Second independent review of slice 3, with probes | The subtractive rule dropped a statement that holds another entry and more (a start function that sets the receiver, a class with route methods, a condition around a hook), Python functions imported by another file, and sent handler comments unmasked; one record could pass 64 KiB; cost was quadratic in one file. All repaired with tests, except names used only as text. The measured requests did not change by a byte. |
| 2026-12-25 | Independent review of slice 3 | The name-following selection lost code the old excerpt showed and depended on route order. Third round of the same problem: approach changed to leaving out only unread functions and other entries. |
| 2026-12-25 | Independent review of slices 1 and 2 | The JavaScript literal rule could hide a reachable operation: removed, recorded above. The JavaScript call path is kept on the flow, as in Python. |
| 2026-12-25 | Owner | Wire version bump and golden refresh approved. Slice 2 is `evidence-v9`; only request digests, the version and the values derived from them changed. |
| 2026-12-25 | Owner | The refresh of slice 3 approved. Slices 2 and 3 share `evidence-v9`. If slice 2 is released alone, slice 3 needs version 10. |
| 2026-12-25 | Lead, from the refresh | No gap for a file whose code is all shown, and no "cut to fit" where size did not decide. The report shows the line of names as a note, SARIF as a message; an Agent packet does not list it. |
| 2026-12-25 | First pass on slice 1 after the rebase | A query in a callback inside a helper lost its text reading, and a helper called in such a callback got the input of the wrong call. Each JavaScript record now gets its path when it is made, as in Python. Slice table, limits and the order of a revert added. |
| 2026-12-25 | First pass on slice 2 after the rebase | `request_values` could hold a conversion, a check or a joined text that is written after the read. The name now goes by what a step is, not by where it begins. 9 of the 30 requests of the paid comparison, all TypeScript, lost the type assertion `as string` from the name. The operation's file is last also when it holds a call of the path. |
| 2026-12-25 | Second pass on slice 2 | `getlist` is no longer listed as a read. The scanner records it as one only for a container that it does not know by name, so the rule was not true for `request.args.getlist('ids')`. Such a value is named by its container. |
| 2026-12-25 | Paid comparison, TypeScript again | The five TypeScript programs were sent again from `04ee830cb`: 10 requests, 10 right, 9 of them with the new bytes. The lowest confidence is 0.73, for the converted value of A1a. With the 30 requests before it that is 40 attempts, each with one saved trace. |
| 2026-12-25 | Rework to the architecture rules on `stage` | Slice 1 names its owners and what PHP and Java do. Followed Python methods of `stage` keep a record per call path. |
| 2026-12-25 | Rework to the architecture rules on `stage` | Slice 2 names the one builder of the request, the record fields that it reads and what a PHP request holds. |
| 2026-12-25 | Rework to the architecture rules on `stage` | Slice 3 names its owners, the types that cross and what a new reader supplies. The code is split by concern and moved out of `modules.go`; no rule and no request changed. |
