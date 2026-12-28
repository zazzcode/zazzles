# One access question for a stored record that the request chooses

State and approval stand in the [specification index](../spec-index.md#planned) and in [issue 645](https://github.com/zazzcode/zazzles/issues/645), which also lists the situations that this check covers and does not cover. **[The question and its measurement](645-shared-access-check-question.md)** is the second part of this contract: what the model is sent and asked, what each answer means, and phases 0A and 0B.

## What the shared access check is

Many weaknesses have one shape. A request names a stored record, for example by an id in the address, and the code changes, deletes or returns that record without making sure that it belongs to the caller. A user who changes the id then reaches the data of another user. The common names are broken object-level authorization and insecure direct object reference (CWE-639).

The **shared access check** looks for this shape:

- **Access check** is the question that it asks about an entry: what limits the caller's choice to records that this caller may use?
- **Shared** means that the rule, the facts and the question exist once, for every kind of entry and for each language that it reads. A language supplies only small readers that report facts. Today the authorization analyzers exist once for JavaScript and once for PHP, each with its own list of library calls, and not at all for Python. Python comes first, then JavaScript and TypeScript. PHP and Java are not in this contract, and the old JavaScript and PHP analyzers stay.

An example of what it would find:

```python
import anyvault                                   # a package, not code of the project
notes = anyvault.connect(DATABASE_URL).table("notes")

@router.delete("/notes/{note_id}")
def remove(note_id: int, user=Depends(signed_in_user)):
    notes.delete(note_id)
```

The caller is signed in, but nothing ties `note_id` to `user`. `notes` comes from a package, so it counts as a [store object](#what-is-a-store-object). Without that origin there is no record and no question. The scanner would send the request value (`note_id`), the call (`notes.delete`) and the check that it found (`signed_in_user`). The decision model should answer that the record is deleted and that nothing limits the choice.

**That answer becomes a finding only on two conditions:** the paid measurement passes ([gate 0B](645-shared-access-check-question.md#phase-0b--the-question-on-prototype-requests-paid)), and the owner allows it ([decision 5](#owner-decisions)). Otherwise the record stays in Review. So does `notes.delete(note_id, owner=user.id)`, where the answer should be that the record is tied to the caller: the first release gives [no Protected](#invariants).

## Capability

For each entry whose request chooses a stored record, Code Scan asks one question: what limits the choice to records that this caller may use? The scanner supplies the request values, the [record calls](#what-is-a-record-call) and the checks around them. The decision model says what happens to the record and what limits it. The question is the same for an HTTP route, a GraphQL resolver and any other entry, and for Python, JavaScript and TypeScript.

**What this is not.** It is the access check on one stored record (CWE-639). It is not a check of roles on a page, of forged identity, of written fields, of disclosed fields or of account enumeration. The [reuse table](#what-could-use-the-same-facts-later) says which of them could read the same facts.

**In terms of the code** this is no new family. It is a new form of record in the existing `authorization` family, with questions of its own ([what that touches](#where-it-lives-in-the-code)). **Order of work.** A free census comes first. A paid measurement of the question follows, on requests that a prototype builds. Nothing is built for the scanner before both pass. Then come a separate contract that repairs how Python follows calls, and the owner's choice between this contract and the earlier plan for the same subject.

### An earlier plan covers this subject

The [detection parity plan](detection-parity/README.md) is merged and not built. Its [package 2](detection-parity/package-2-records-and-access/README.md) holds the same idea: [record operations (15)](detection-parity/package-2-records-and-access/15-record-operations.md), [entry access (16)](detection-parity/package-2-records-and-access/16-entry-access.md), an [experiment on the question (17)](detection-parity/package-2-records-and-access/17-experiment-access-and-fields.md) and [record access (18)](detection-parity/package-2-records-and-access/18-record-access.md). It starts after a first package of 14 pull requests.

**The [Python checks proposal](../../proposals/python-checks.md#the-order) says something else than this draft.** It puts access checks last, in step 6, after the meaning of stored fields and after experiment 17. Its shorter version means "Python at the level that JavaScript and PHP have today". This draft [rejects that port](#why-a-port-of-the-javascript-analyzer-is-not-enough), and it would start before the other steps of that proposal. Nobody has decided between the two.

How this draft differs from the parity plan:

| Subject | Parity plan | Here |
| --- | --- | --- |
| Unit of the question | One operation | One entry, with all its record calls |
| Facts | Container, fields, operators, selectors, written values, origin of each value, where the result goes | Request values, calls, checks, and what was not read |
| What an unknown library call does | A request of its own for each call ([29](detection-parity/package-2-records-and-access/29-experiment-package-operations.md)), before the access question | Part of the one question |
| Protected | In the first release, only when experiment 17 passes and the model cites a condition or check that the scanner listed | Not in the first release |
| Not applicable | No model answer alone gives it (17, section 8) | The same ([invariant 3](#invariants)) |
| Judge of the experiment | `gpt-6-luna` | `gemini-decision-1`, the standard model of today |
| Lists in memory | Yes | Counted in the census, not built |
| Languages | Three at once | Python, then JavaScript and TypeScript. PHP later |

## Why

Three Python applications were traced offline on 2026-12-25. **[The evidence page](../../evaluation/python-sample-traces.md)** has the commits, each weakness with its number and place, the probes and what was not verified. **Of 73 real weaknesses 56 were missed. 47 of these are in families without Python code, and 24 of the 47 are access checks:** 5 in capital, 9 in pygoat, 10 in DVGA. One reader collected the weaknesses of each application. The scanner build `0c5277ac7` is not on `stage`: it belongs to draft [pull request 643](https://github.com/zazzcode/zazzles/pull/643).

### Why a port of the JavaScript analyzer is not enough

`scan/internal/langjs/authorization.go` starts from lists. For writes these are four Sequelize model methods, three instance methods and two collection methods, called in the body of an Express handler. [Small probes](../../evaluation/python-sample-traces.md#probes-in-javascript) with the same build gave no authorization record for a repository class with bound SQL, a model made by `sequelize.define(...)`, a class model in an Apollo resolver, a model loaded with CommonJS `require`, and a lookup in a middleware with the delete in the handler.

capital uses a repository class. DVGA uses models in resolvers. A port as it stands would recover none of the access weaknesses of either application, and about 2 of the 24 family misses of pygoat, both of them account enumeration. It would also be a third list to keep up. So the smallest alternative is rejected: it costs less and finds almost nothing.

### What is different from the attempts that failed

| Attempt | Why it failed | What differs here |
| --- | --- | --- |
| [Ask which records a request can reach](../../learnings/detection-generalization/record-reach.md) | 20 of 32 found on Gemini, 16 on `gpt-6-luna`. Most misses said "the code fixes the record" although the request supplied the ID | That answer does not exist. The scanner states which request values reach which call. The checks are listed. The question says that a bound value is still the caller's choice. The request holds [only what the answer depends on](645-shared-access-check-question.md#what-the-request-shows). Development records come from at least three applications |
| [Read from syntax what limits a query](../../learnings/detection-generalization/false-confirmations.md#extracting-intent-from-syntax) | Three reviews, each with one more form | The scanner reads no meaning from a filter or a check. It lists places and source |
| [Document scope 1 to 3](document-scope-2-authorization.md) | One driver in one language, with a long list of rules | No driver is named |
| [Give a middleware its routes](../../learnings/tried-and-dropped.md#middleware-and-its-routes) | About 15 kinds of wrong routes | A function registered on the entry's object is shown as registered there. The request does not say that it runs |

**This is no proof that the question works.** Two models failed on a similar one. That is why the question is measured before anything is built, with a pass rule and a weaker way to end.

## Required reading

- [Design principles](../../standards/design-principles.md), [the order of decisions](../../standards/general-detection.md#when-something-is-not-detected), [Go establishes facts, the model judges](../../standards/scan-design.md#go-establishes-facts-the-model-judges), [one rule for every language](../../standards/scan-design.md#one-rule-for-every-language), [following more code only adds records](../../standards/tracing.md#following-more-code-only-adds-records), [requests to the decision model](../../standards/decision-model-requests.md) and [analyzers](../../standards/analyzers.md#change-an-existing-analyzer).
- [Authorization guide](../../../docs/scan/analysis/authorization.md), [its coverage page](../../../docs/scan/detection-capabilities/missing-authorization.md), [recognition by SQL text](../../learnings/detection-generalization/sql-driver-independence.md#recognition-by-the-sql-text-in-the-argument), [recording by package origin](../../learnings/detection-generalization/database-package-operations.md#recording-what-worked), [tried and dropped](../../learnings/tried-and-dropped.md) and [the evidence page](../../evaluation/python-sample-traces.md).
- Code: `scan/internal/parse/sql_text.go`, `registrations.go` and `guard_climb.go`; `scan/internal/langpy/calls.go`, `input_adapters.go`, `unread_calls.go` and `function_roots.go`; `scan/internal/judge/sql_text_operation.go` and `authorization.go`.

### Code that is not on `stage`

This draft was written beside open drafts. What it names was read on `stage` at `41ec794ca`, with these exceptions:

| Name | Exists only in | On `stage` instead | When the draft does not land |
| --- | --- | --- | --- |
| `parse.GuardForms` | Draft [pull request 635](https://github.com/zazzcode/zazzles/pull/635), not yet merged | `parse.GuardLang`, with the forms in `guard_lang.go` of `langpy` and `langjs` | Use `GuardLang`. Only the name differs for this contract |
| `parse.AttachSQLTextSource`, `scan/internal/parse/sql_text_source.go` | Draft [pull request 643](https://github.com/zazzcode/zazzles/pull/643), not yet merged | `parse.SQLTextExcerpt`: for one call, the whole file up to 16,000 bytes, otherwise 60 lines on each side | Build [the source rule](645-shared-access-check-question.md#what-the-request-shows) in `record_choice.go`. No phase waits for 643 |
| `.zazz/proposals/shared-symbol-index.md` | Draft [pull request 647](https://github.com/zazzcode/zazzles/pull/647), not yet merged | Nothing | The [prerequisite contract](#the-prerequisite-following-python-calls) makes its four repairs directly |

## The five questions

1. **Pattern.** A value that the caller sends picks a stored record. The code changes, deletes or returns that record. Whether something ties the record to the caller decides if this is a weakness.
2. **Rule.** An entry is recorded when a request value reaches a call on a **store object**, or a call that receives SQL statement text. Three cases: SQL text with a bound ID; a model class that extends a class of a package; an object that a package made and that a repository class holds.
3. **Languages.** The rule is the same everywhere. Each language answers two things about its syntax: where an object comes from, and which functions stand with a handler. Python needs its reading repairs first. JavaScript has an origin search for one package only, so its reader comes in phase 3. PHP keeps its own analyzer in this contract.
4. **Simplest version.** SQL text alone. It needs no new recognition. It would record none of the access weaknesses of the three applications, because none has SQL text in the call: capital keeps it in `.sql` files, DVGA uses models. So store objects are needed in the first version. Left out: Protected, lists in memory, column names, the origin of each value.
5. **Failure.** A call that is not recognized or not followed gives no question. Where the scanner knows that it stopped, the entry gets a gap. Where it does not know, only the census shows it. Both are listed under [how it fails](#how-it-fails-and-who-sees-it).

## Invariants

1. **The scanner never judges.** It does not say that a check is enough, that a record is private, or that a check is missing.
2. **No library is named.** No package, class or method name of a data store stands in the code, the question or a table.
3. **No answer gives Protected or Not applicable in this contract.** Every answer that is no finding ends in Review ([why](645-shared-access-check-question.md#why-every-other-answer-is-review)).
4. **Existing records and requests keep their bytes.** Authorization, SQL and every other record of today stays as it is, in all languages. One status can move after judging, to Review only: [see the fourth question](645-shared-access-check-question.md#function-entries-a-fourth-question).
5. **One entry has at most one record of this kind**, and none when the entry already has an `authorization_candidate`.
6. **No threshold on noise and no cut-off by probability.**
7. **What was not read is saved as a gap.** The request does not say "unknown" or "none found".

## Design

### What is a store object

A **store object** is an object behind which state lives. The project does not define it. A project has to hold one before it can reach stored data: a connection, a client, a session, a model class. The rule reads where the object of a call comes from and no name. The object is one of these:

| # | Origin | Example | Counterexample |
| ---: | --- | --- | --- |
| 1 | The result of a call into a package, or of constructing a class of a package | `box = anyvault.connect(url)`, then `box.drop(key)` | `anyvault.quote(key)`: the object of the call is the package itself |
| 2 | A project class that extends a class of a package or a member of a store object, when the project does not define the called method | `class Order(db.Model)`, then `Order.query.filter_by(id=x)` | A method that the project defines: it is followed instead |
| 3 | A member, an element or a call result of 1 or 2 | `rows = box.table("a")`, then `rows.remove(x)` | |
| 4 | A parameter or field whose declared type is a class of a package | `def __init__(self, conn: Connection)` | A parameter without a type and without a known caller |

#### What is a record call

A **record call** is a call on stored data that meets one of these two conditions:

1. A request value reaches one of its arguments.
2. Its object is something that a record call returned, or a member or an element of that: `note = Note.objects.get(id=x)`, then `note.delete()`. It has the request values of the call that returned the object.

A chain such as `Order.query.filter_by(id=x).delete()` is one call. `body.dict()` is no record call, because its object is the request value itself. An entry gets a record only through the first condition.

Code can also change a loaded record **without a record call**: `note.title = title`, then `session.commit()`. When a record call loaded the record, that call then stands for the change, and it is the [acting call](645-shared-access-check-question.md#the-acting-call).

A record call has one of two forms:

- **`sql_text`**: a call that has a SQL record today, with the value in the text or bound beside it. SQL is a public standard, and the recognition exists. The start of the statement gives the action for `SELECT … FROM`, `UPDATE … SET` and `DELETE FROM`. Any other statement has no stated action.
- **`store_object`**: a call on a store object. The scanner states no action.

These calls are left out, because the scanner knows from structure that they are something else:

- a call that has a record of a kind other than SQL and NoSQL, such as a page output, a file, a command, an outbound request or a log line;
- a call on the object on which the entry is registered, and a call on the handler's own object, such as `self` in a view class or a resolver class;
- a call into the language's own library. Its database modules take SQL text and are found as `sql_text`.

**What the rule covers, honestly.**

| Case | Covered |
| --- | --- |
| SQL text with any driver, ORMs with model classes or model objects, query builders, document database clients, key-value clients, named statements in files | Yes, when the origin of the object is read, except for the load in the fourth row |
| A client that is no data store: a token verifier, a template engine, a mail client, a schema class with a method such as `from_orm` | Recognized too. **The rule cannot tell them apart.** The question has an answer for them |
| A data store that is used only through functions of the package, `anyvault.drop(key)` | **No.** It looks the same as `anyvault.quote(key)`. The census counts them |
| A record that a function of a package loads, and that is then changed through the loaded object or returned: `note = anyvault.fetch(Note, note_id)`, then `note.delete()` | **No.** The load is a call on the package itself, so it is no record call, and `note.delete()` has no argument. The census counts this form on its own |
| A record that a comparison in the code picks, after a call without a request value loaded all of them | **No.** No request value reaches a call. The census counts them |
| A dictionary or list of the module as store | **No.** It can be found from the language alone, but the traces met it in teaching code only. The census counts them |
| A view that a package provides whole, such as a generic delete view or a model view set | **No.** The project writes no call, so there is nothing to read. The census counts such classes |
| A service of another team behind HTTP, which is an outbound request; checks inside the database | No |

A list of stores would be the only way to separate the second row in the scanner. The [general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) forbids that list, and for MongoDB the closed question "what does this call do" was [answered for every call](../../learnings/detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not). That was measured on one known package. For unknown ones it is open, and phase 0B measures it.

### The facts

One type for every language, in `scan/internal/analysis/record_choice.go`:

```go
// RecordChoice holds the record calls of one entry and the checks around them.
// It is a list of places. It says nothing about whether a check is enough.
type RecordChoice struct {
	Values []Evidence   // the request values that reach a call of Calls, as the source reads them
	Calls  []RecordCall // in the order in which the scanner reached them
	Checks []RecordCheck
	Unread []Gap // places on the way where reading stopped, and each limit that was reached
}

// The same line reached over two paths is two calls.
type RecordCall struct {
	At     Evidence
	Path   []Evidence // calls of the project from the handler to this call, outermost first
	Values []int      // indexes into RecordChoice.Values; a call on a loaded record has those of the load
	Form   string     // sql_text | store_object
	Action string     // read | change | delete, only when the SQL statement states it
	Object []Evidence // store_object: from the import to the object, first and last step at least
}

type RecordCheck struct {
	At    Evidence
	Place string // on_path | with_handler | on_same_object
}
```

| Place of a check | What it is | What the scanner may say |
| --- | --- | --- |
| `on_path` | A condition before or around a record call, in the handler or in a function that was followed, where one side leaves or does not reach the call | "This condition stands here" |
| `with_handler` | A function that stands with this handler: a mark on the handler or its class, a function in the same registration line, a parameter that the framework fills from a function | "This function is named with this handler" |
| `on_same_object` | A function that another line hands to the object on which the entry is registered, such as a hook of the application | "This function is registered on the same object". **Not** that it runs for this entry |

`with_handler` and `on_same_object` are the ties "own line" and "same object" that `scan/internal/parse/registrations.go` computes today for every language, with no framework named. Its rows hold functions of the project only. A function of a package, such as `@login_required` from a login library, has no row today and is only counted on some objects. **New here:** the shared function in `registrations.go` lists that line too. It has no source in the project, so the line itself is the evidence. The scanner does not sort checks into login, role and ownership. It would need names for that, and the model reads the source.

At most 40 calls and 40 checks are saved for an entry. Above that the first 40 stay, and the gap `record_choice_limit` in `Unread` holds the number left out.

### Which reader supplies which fact

| Fact | Python | JavaScript, TypeScript (phase 3) | PHP |
| --- | --- | --- | --- |
| Request values that reach an argument, and the objects that a record call returned | The value flow of today, after the [prerequisite contract](#the-prerequisite-following-python-calls) | The value flow of today | Not in this contract |
| `sql_text` calls | SQL records of today: `sql.go`, `sql_text.go` | SQL records of today | Exists; read by the census only |
| Origin of the object | **New.** `boundTo` in `unread_calls.go` gives the one definition of a name, also across files. New: a call into a package, a base class of a package, a declared type, a field that the constructor sets | **New.** The origin is carried by the value. The backward search of `package_origin.go` is not widened: with all SQL packages it took 128 seconds on Juice Shop | None |
| `on_path` checks | `GuardLang` with the forms of `guard_lang.go` ([`GuardForms` in 635](#code-that-is-not-on-stage)) | The same | None |
| `with_handler`, `on_same_object` | Registration rows of today, the providers that the prerequisite contract reads, and new: lines that name a function of a package | Registration rows of today, and new: the same lines | None |

The fact is built in each language after its registration rows exist, inside the run that `scan/internal/pipeline` starts. The origin reader answers one question for the shared code: "from which import does this object come, and over which lines?" It is a [Language Adapter](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md#what-it-is). A name with two definitions, a reassigned name and a module that sets names by text give no origin, as `boundTo` decides today. The work for an entry is bounded: each definition is resolved once for a project, and a search takes at most 14 steps, the limit of `package_origin.go`.

### What is recorded, asked and grouped

- **Recorded.** One record for each entry with a call that meets the first condition of a [record call](#what-is-a-record-call). The kind is `authorization_candidate` with the new contract `record-choice-v1` and the field `record_choice`. An entry that lists everything or deletes everything without a request value has no record.
- **Place of the record.** A finding stands at the [acting call](645-shared-access-check-question.md#the-acting-call), which the model names among the listed calls. Before an answer, and in Review without a named call, the record shows the first record call. The identity of the record comes from the entry and not from the place, so an answer does not change it. The report lists all calls and checks.
- **Why one for each entry, not for each call.** The usual safe code loads a record, compares the owner, then deletes. Asked for each call, the load looks unprotected, because the check comes later. One entry of capital also makes several calls before the handler starts, among them the lookup of the signed-in user. One question for each call would multiply requests and split one weakness over several rows.
- **What this loses.** An entry with two unrelated record operations gets one answer, about the one with the weakest limit. A second open one shows only after a repair and a new scan. Phase 0A counts such entries and has a halt condition.
- **Asked.** Each record gets one request, so the number of new requests is at most the number of recorded entries. Records whose request is equal byte for byte share it, as SQL text records do. The request names no route.
- **Functions without a route.** Such an entry is recorded only when a line hands the function over or marks it (`FunctionEntryMetadata.HandedOver`), as a resolver class of a GraphQL package does. It gets [a fourth question](645-shared-access-check-question.md#function-entries-a-fourth-question). [How they are found](#functions-that-no-entry-reaches) is new work.

**Noise** has a bound that comes from the program: the number of entries that hand a request value to a store object. No number was tuned to a sample. Each of these entries is one row in the report: a finding or Review. In capital that is up to 23 of 24 routes.

#### Functions that no entry reaches

Today `dangerousFunctions` in `langpy/dangerous_calls.go` finds such functions by a list of call names, before any origin is known. A store object has no name that a list could hold. So that function stays as it is, and a second list is added in `langpy/function_roots.go`:

1. **Which functions.** Only those that a registration row hands over or marks, or whose class has a base from a package. These rows exist already. All other functions are not looked at, because they would get no record.
2. **What is read.** In these functions the origin reader looks for record calls, with the parameters as request values. A function with one joins the list.
3. **Order.** The list is read after all functions of today, also after those that only name a page. The limit of 2,000 functions is shared, and an existing function keeps its place. What no longer fits is counted in the gap `work_limit` of today.
4. **Cost.** One resolved definition for each name in these functions, with the limit of 14 steps. The scan time in gate 0A includes it.

Phase 1 reads these functions in tests only. Their entries are saved from phase 2 on, with the record. JavaScript gets the same list in `langjs/function_roots.go` in phase 3.

#### Where it lives in the code

Take the path [change an existing analyzer](../../standards/analyzers.md#change-an-existing-analyzer), in the part "only some records", and then [bind another language](../../standards/analyzers.md#bind-another-language) for Python. The questions of the family today cannot be used: they judge recorded guards and a recorded entry access, and these facts hold neither.

- **Protocol:** `authorization-record-choice-v1`, for these records only. It is chosen in `protocolVersion`, `questionsFor` and `ForUse`, registered in `meaningSources` with the answer texts, and accepted in the policy, in the report and in both saved-report readers. `authorization-components-v9` and the other protocols of the family stay.
- **Contract:** `record-choice-v1`. The name `record-access-v1` belongs to [parity 18](detection-parity/package-2-records-and-access/18-record-access.md) and is not used here, so one name never has two meanings.

### How it stays apart from the analyzers of today

- **JavaScript and TypeScript:** the new reader runs after `authorizationCandidates`. An entry that has any `authorization_candidate` gets no new record. The old record keeps its ID, request, protocol and status. A second weakness in the same entry that the old analyzer does not see stays missed, as today. The comparison run lists each entry that was left out this way.
- **PHP:** its analyzer is unchanged, and no new record is made.
- **SQL and NoSQL records on the same call stay.** They make another claim. `linkIndependentClaims` links the two, as it does today.
- **Input validation:** a field that reaches a record call stays or folds as it does today.
- **When an old analyzer may go.** On the pinned samples of its language and on the fixtures of its tests, the new question gives a record for every entry that the old one records, and no known weakness of the answer keys gets a weaker status in a paid comparison. The new question must also be able to give Protected, or the owner accepts the loss of it. The owner decides, by the [rules for removal](../../standards/analyzers.md#merge-or-remove-an-analyzer). Participation, generated endpoints and response disclosure ask something else and stay.

## How it fails, and who sees it

| Failure | Effect | Seen in |
| --- | --- | --- |
| A method of the project that receives a request value is not followed, or not to its end | A record call can be missing | New gap `record_call_unread` on the entry, with the line of the call, when the called method could not be resolved. When the depth or work limit cut a followed call, the gap `work_limit` of today. In the report under the entry, also when there is no record |
| The origin of an object is not read | The call is not listed | The same gap `record_call_unread`, when a request value goes in and the search stopped at a name of the project: a parameter without type and known caller, or a name with two definitions. A list, a text or a number that the code makes itself has a known origin and gives no gap |
| A store is used through functions of its package only, or such a function loads the record that is then changed or returned | No question about it | **Nobody sees it in a report.** Both are named limits on the coverage page. The census counts each on its own |
| A check is not listed, such as a rule in a proxy or in settings | The model answers `no_limit` for guarded code | A false finding. Accepted by [recall first](../../standards/scan-design.md#recall-first-confidence-informs), measured in phase 0B |
| A check cannot be read: a function of a package | The line is shown without source | The report lists the check |
| The scanner lists a hook that does not run for this entry | The model may take it for a limit | The answer leads to Review and not to a safe status |
| The model says that a real record is not stored, or used inside only | A weakness ends in Review with a reason that sounds harmless. **This is the worst error of this design** | Phase 0B reports how often. The row stays in the report |
| Code changes a record that a record call loaded, without a call on it, or the call is not recognized, for example because a function of the project gave the record back | The change has no line of its own. The finding stands at the load | The report shows the load, and the answer says that it changes the record |
| The model names the wrong acting call | The finding stands at the wrong line of the right entry | Gates 0B, 2 and 3 have a limit for it. The report lists all calls |
| The text that decides a check is more than two definitions away, beyond the 20th definition, or in a named statement that is not found | The model may answer `no_limit` for guarded code | A false finding. Phase 0A counts such checks. Beyond the 20th, the gap `record_source_limit` stands on the entry |
| The model says that nobody outside sets the values of a resolver | A weakness ends in Review | Phase 0B reports how often |
| The value of a check runs through many files | A large request; the failed experiment did worse above 6,000 characters | Gate 0A measures the size. When its row fails, gate 0B has a pass number for the large requests |
| An entry does two unrelated things | One is answered | Phase 0A counts them |

## The prerequisite: following Python calls

**A separate contract**, with its own pull requests, and not a slice of this one. Reasons: it changes the records of every family, since an injection behind a repository gets its route back. It is worth building alone. It has another kind of proof, a comparison of all records with the change off and on. And it touches the files that the invocation work edits now.

**It does not exist yet.** On 2026-12-25 nobody has written it, and it has no number, no owner and no branch. Whoever writes it adds it to the [specification index](../spec-index.md#planned) and links it here and in issue 645. One open question for it is how to look names up: with a shared index in `parse` ([pull request 647](#code-that-is-not-on-stage), a proposal) or with direct repairs in `langpy`.

It has to deliver these four. [The traces and probes](../../evaluation/python-sample-traces.md#probes-in-python) showed each loss:

| # | Repair | Needed for |
| ---: | --- | --- |
| 1 | Run a method of a project class when the class of the object is known: made in the function, made once in a module or in another file, held in a field that the constructor sets, a static method, or named as the declared type of a parameter | All of capital |
| 2 | Bind parameters after a bare `*` by keyword | All of capital: its repository methods are written so |
| 3 | A parameter that the framework fills from a function gets the result of that function. The function's own parameters are bound in the same way, and its calls belong to the route | capital: the comment and the article are loaded there |
| 4 | Look up a name through `from x import *`. When the imported module only brings back the same definition, the name has one definition | All of DVGA; 9 routes of pygoat |

Its rule is the measured one: [enter the function, record what is inside, and leave the value of the call as it was](../../learnings/detection-generalization/following-calls.md#what-happened). Two points for its author. A declared type can be a base class: when a project class overrides the method, nothing is followed and a gap says so. A function that gives a function back, as `Depends(get_repository(X))` does, needs the class from the declared type of the parameter, not from the returned function.

Repair 4 matters more than it looks. DVGA makes its database object with `db = SQLAlchemy(app)` and has `from core.views import *` below it. `boundTo` rightly gives nothing for a name that an `import *` after it can change, so no model class of DVGA would have an origin.

**Phase 1 waits for all four.** Without them it has almost nothing to read in the traced applications: capital needs 1, 2 and 3, and DVGA needs 4. When the contract delivers only some, phase 1 does not start, and the owner decides whether the rest is worth it. **Phases 0A and 0B do not wait:** their prototype holds a throwaway form of the four, and the census shows the counts with and without them.

## What could use the same facts later

None of these is built here. No field is added for them.

| Weakness | Would reuse | Would need as well |
| --- | --- | --- |
| A function open to every login (capital: admin page, debug page) | `Checks` with their places | A record without a stored record, and a question about who may use the function |
| Delete all, list all (DVGA, pygoat) | Store objects, `Checks` | Calls without a request value, which would add many records |
| Mass assignment (capital: `admin`) | `Values`, `Calls` | Which field a value is written to |
| Data exposure (capital: card fields; pygoat) | `Calls` | Which fields are sent, and which are sensitive |
| Account enumeration | `Calls` | Two different answers after the lookup |
| Identity that nobody verified (cookie, header, unsigned token) | `Checks` | Where the compared identity comes from. Not planned |

## Scope

| Path | New or modified | Phase | Reason |
| --- | --- | ---: | --- |
| `.zazz/evaluation/shared-access-check.md` | New | 0A to 3 | Census, labels, plans with expected answers, results. The [trace page](../../evaluation/python-sample-traces.md) stays as it is |
| This contract, both files | Modified | 0A to 3 | Frozen rules, answers to the owner decisions, the prerequisite's link |
| `scan/internal/analysis/record_choice.go`, `analysis.go` | New, modified | 1 | The fact, its `Validate`, the field on `CandidateUse` |
| `scan/internal/parse/record_choice.go` | New | 1, 2 | The shared function that builds the fact and names the gaps. In phase 2 the source of the request |
| `scan/internal/parse/registrations.go` | Modified | 1 | Lists a line that names a function of a package. The rows of today stay as they are |
| `scan/internal/langpy/` (one new adapter for the origin of objects, one producer) | New | 1 | The Python answers |
| `scan/internal/langpy/function_roots.go` | Modified | 1, 2 | The second list of functions, in tests in phase 1 and saved in phase 2. `dangerous_calls.go` does not change |
| `scan/internal/analysispacks/`, `scan/internal/judge/` (one new file each, and the places that [the path](#where-it-lives-in-the-code) names) | New, modified | 2 | Contract, protocol, questions, request, policy. `function_origin.go` for the origin answers of these records |
| `scan/internal/report/` | Modified | 2 | The finding at the acting call, CWE-639, all calls and checks, the reason of a Review row, the gaps |
| `scan/internal/analysis/saved.go`, `agent/internal/codescan/` (readers), `internal/scanmeaning/strategy.go` | Modified | 2 | Both readers and the strategy |
| `.zazz/specifications/scan/remediation-strategies/01-strategy-index.md`, section 4.2 | Modified | 2 | The selector of the new answers |
| `scan/internal/analysis/judgment.go`, `docs/scan/schema/zazzles.scan.run.v1.schema.json`, `docs/scan/interpreting-results.md` | Modified | 2 | Only with [decision 7](#owner-decisions): the wire version |
| `scan/internal/langjs/` (the same two new files, and `function_roots.go`) | New, modified | 3 | The JavaScript and TypeScript answers |
| Authorization guide, coverage page, Python support page, `.zazz/architecture/decisions.md` | Modified | 2, 3 | What is covered and what is not |

The diff stays inside these paths, their tests and fixtures.

**Out of scope.** Everything in the reuse table. PHP and Java. Protected. Lists in memory. Any change to the old authorization analyzers or their requests. Names of columns and tables. A share or cap on the number of requests. Roles and their order. Checks outside the code.

## Phases and gates

| Phase | Pull request | Branch | Base | Est. files | Paid attempts | Boundary check |
| --- | --- | --- | --- | ---: | ---: | --- |
| 0A | Census, results only | `scan-access-census` | `stage` | 2 | 0 | No scanner file changes |
| 0B | The question on prototype requests, results only | The same | `stage` | The same page | 190 | No scanner file changes |
| Prerequisite | Its own contract | Its own | `stage` | Its own | Its own | No record lost |
| 1 | Facts, Python | `scan-record-choice-python` | `stage`, after the prerequisite | 17 | 0 | Every report and request is equal byte for byte |
| 2 | Question and record, Python | `scan-record-access-python` | Phase 1 | 50 | 40 | Existing records and requests equal |
| 3 | JavaScript and TypeScript | `scan-record-access-js` | Phase 2 | 21 | 80 | The same, and no second record beside an old one |

The numbers of the gates and the paid attempts are proposals under [owner decisions 4 and 6](#owner-decisions). Phases 0A and 0B stand [beside the question](645-shared-access-check-question.md#phase-0a--census-offline). Phase 2 is at the [warning limit for files](../../standards/pr-slices.md), so its lead plans a split before the start.

**When something stops:**

- **0A or 0B fails, or 0B cannot start because records are missing:** nothing is built, neither phase 1 nor what follows. The result goes to the evaluation page and the learnings, and issue 645 says so. The Python repairs can still be worth building for other families. That is a decision of its own.
- **Phase 2 fails its gate:** phases 1 and 2 are one stack and merge together, phase 1 directly before phase 2. So phase 1 is not on `stage` as code that nothing reads. Both drafts are closed.

### Phase 1 · Facts in Python (offline)

- **AC1.1** Each origin form and both conditions of a [record call](#what-is-a-record-call) give the listed calls, and each counterexample gives none. A loaded record that is changed without a record call gives only the load. Verified by `TestRecordCallsPython` in `scan/internal/langpy`.
- **AC1.2** Checks are listed with their place, and none is called sufficient. Verified by `TestRecordChecksPython`.
- **AC1.3** A project method that receives a request value and is not followed, and an object of unknown origin that receives one, give `record_call_unread` with the line. Verified by `TestRecordCallUnread`.
- **AC1.4** Resolver methods of a class whose base comes from a package are read; a function that nothing hands over is not recorded. Verified by `TestRecordCallsFunctionEntry`.
- **AC1.5** No report and no request changes. `go test ./scan/...` passes with no golden refreshed.
- **AC1.6** The limits hold: 41 calls give 40 and a gap in `Unread`; doubling a chain of definitions at most doubles the counted steps, with room for a fixed part. Verified by `TestRecordChoiceLimits`.
- **AC1.7** A function that only the second list finds takes no place from a function of today when the limit of 2,000 is reached. Verified by `TestRecordCallsFunctionOrder`.
- **AC1.8** A line that names a function of a package is listed as a check, and the rows of today are equal. Verified by `TestPackageLinesListed` in `scan/internal/parse`.

**Halt** when a review finds a third form of one gap in the origin reader. Then the reader accepts fewer forms, and the others give `record_call_unread`.

### Phase 2 · The question in the scanner, Python (paid)

- **AC2.1** The decoded request holds the fields of [the request](645-shared-access-check-question.md#the-request) and nothing else. Only a function entry also has `function_origin` with its values, the fourth question and the sentence that ties it to the acting call. It names no route, says nothing is missing and calls no check a guard. Verified by `TestRecordAccessRequest`.
- **AC2.2** Each answer of the status table, with stubbed answers, among them the four origin answers: only `outside` leaves a finding. An old authorization record with `operator` keeps its status. No combination gives Protected or Not applicable, also with a filled `Unread` or a reached limit. Verified by `TestRecordAccessPolicy`.
- **AC2.3** An entry with an old `authorization_candidate` gets no new record. Verified by `TestRecordAccessCoexists`, with a synthetic report.
- **AC2.4** Two entries with equal requests send one. Verified by `TestRecordAccessShared`.
- **AC2.5** Both saved-report readers accept the record; answer meanings, strategy and SARIF rule exist for each finding answer. Verified by the tests that [creating an analyzer](../../standards/analyzers.md#what-a-test-tells-you-and-what-it-does-not) names.
- **AC2.6** Existing requests are byte-identical. Verified by `TestExistingFamilyRequestsUnchanged` and `TestFamilyDigestIsolation`.
- **AC2.7** The finding stands at the call that the model names. In an entry that deletes a record and then writes an audit row, the answer `c2` puts the finding at the delete and not at the last call. In an entry with a guarded change and an open read, the answer `c2` puts it at the read. In an entry that loads a record and calls `delete()` on it, `c2` puts it at the delete. Where a loaded record is changed without a record call, `c1` puts it at the load. `none_of_these` gives Review. Verified by `TestRecordAccessPlace`, with an ORM delete followed by an ORM write and by an `UPDATE` of a log table.
- **AC2.8** The report shows all calls and checks, the reason of a Review row and the gaps. The finding has CWE-639, and old records keep their CWE. Verified by `TestRecordAccessReport` in `scan/internal/report`.
- **AC2.9** The source holds each function with a listed place once, the definitions up to two steps away (a helper that compares, a named statement with and without an ending, a model class) and nothing else. With 21 definitions the 20 nearest are sent, and `record_source_limit` says 1. Verified by `TestRecordAccessSource`.

**Check through the scanner.** The wording is frozen since phase 0B. This check shows that the scanner sends what the prototype sent. It takes 20 weak and 20 other Python records of the check set, drawn by a fixed seed.

1. Compare the bytes of each request with those of the prototype. This is free.
2. Equal bytes: use the saved answer of phase 0B.
3. Other bytes: send the request, at most 40 attempts in all. The labels stay when the content is the same; otherwise both readers label again before the first send.

**Gate 2:** at least 16 of 20 weak records end as a finding, and at most 3 of 20 others do. At least 90 % of the findings on weak records, rounded up, name the labeled call: 15 of 16. When gate 0B ended in "only Review", the same numbers hold for the answers `no_limit` and `limit_can_be_changed`, with 12 of 20 in place of 16. Anything less: phase 2 does not merge, and phase 1 does not either.

### Phase 3 · JavaScript and TypeScript (paid)

- **AC3.1** The shapes that give no authorization record today give one: a repository class with bound SQL; a repository class over a model made by a call (`define`); a class model in a GraphQL resolver; a model loaded with `require`; a client object of an unknown package used in the handler. Verified by `TestRecordCallsJS`, in JavaScript and TypeScript.
- **AC3.2** Equal programs in Python and TypeScript give equal facts, apart from places. Verified by `TestRecordChoiceParity`.
- **AC3.3** Every authorization record of today is still there with its bytes, and no entry has two. Verified by `TestRecordAccessCoexistsJS` on the fixtures of the old analyzer, and on the pinned samples by `go run ./cmd/scan --analyze --json <sample>` at the base and at the head: each `authorization_candidate` of the base is in the head with equal bytes, and no `entry_id` has two. The comparison and its result stand on the evaluation page.
- **AC3.4** A lookup in a middleware whose result the handler deletes gives a record, or `record_call_unread` when the value on the request object is not followed. Following that value is not built here. Verified by `TestRecordCallsMiddlewareJS`, one case for each result.

**Paid measurement.** At most 80 attempts, one for each request: 30 weak and 30 other records that no earlier phase sent, and a neutral control on 20 of them. No new wording. Labels and synthetic records follow the rules of [phase 0B](645-shared-access-check-question.md#phase-0b--the-question-on-prototype-requests-paid). When the 30 of a side cannot be reached, nothing is sent and phase 3 stops.

**Gate 3:** at least 24 of 30 weak records end as a finding, and at most 4 of 30 others do. At least 90 % of the findings on weak records name the labeled call. How many answers the neutral sentence moves is reported. When gate 0B ended in "only Review", 18 of 30 replaces 24. A failure stops JavaScript and TypeScript only.

## Test strategy

One table for each fact. Every program exists as a weak, a safe and an unclear case where the form allows it. Names are invented and occur in no sample.

| Fact | Shapes |
| --- | --- |
| `sql_text` | Bound ID in a handler; the same two functions deep; a value inside the text; `WITH …` (no action stated) |
| `store_object`, made by a package | `crate = shelfkit.open(url)` in the handler; made in another file; held in a field of a depot class |
| `store_object`, base class of a package | Called on the class; a method that the project overrides (followed, not listed) |
| Call on a loaded record | `crate.discard()`; `crate.label = x`, then `crate.keep()`; on an element of a loaded list. Weak, and safe with a comparison before it |
| Loaded record, no call on it | `crate.label = x`, then `session.commit()`; the record only as an argument, `session.remove(crate)`. Weak, and safe with a comparison before it. When the value flow carries the record into the argument, that call is listed too |
| `store_object`, declared type | Parameter of a constructor; parameter of a handler that a provider fills; a type of the project (followed, not listed) |
| No record call | `shelfkit.quote(x)`; `body.dict()`; `Crate.all()` with no request value; a call that already is a page output; a method of the application object |
| Checks `on_path` | Load, compare, stop, delete; a condition around the delete; a comparison that only logs; a comparison after the delete |
| Checks `with_handler` | A mark defined in the project; a mark of a package; a provider that only the registration line names |
| Checks `on_same_object` | A hook registered before the route; after it; on another object (not listed) |
| Limit in the call | `filter_by(id=x, keeper=session value)`; `keeper=keeper of the loaded crate`, which must not be expected as a limit; `keeper=request value` |
| Entries | A route; a resolver method of a class with a base from a package; a job that nothing hands over (no record) |
| Place | A delete, then a write to an audit table; an ORM delete, then an SQL `UPDATE` of a log table; a load, then a return; a guarded change and an open read; a public read and an open read; one function called twice with different limits; a load, then a change with and without a record call |
| Source | A comparison in a helper; a comparison in a helper of a helper; a statement in a `.sql` file, whose name has an ending (`discard-crate!`) or none; two statements with the same name (none sent); a field of the model class; an unrelated function of the same file (not sent) |
| Origin of the values | A resolver with each of the four answers |
| Unread | A method of an object of unknown class; two classes with the method; the 41st call; `parts.append(x)` on a list of the function (no gap) |

Not tested apart: sharing of equal requests between workers and transport, which their own tests hold. **First failing test:** `TestRecordCallsPython/model_class_delete_by_id`. Then the other origin forms, the checks, the gaps and the function entries, in this order.

## Expected recovery

**5 findings expected and 8 at best, of the 47 misses in families without Python code:** capital 2 to 3 of 9, DVGA 3 to 5 of 14, pygoat none of 24. Of the 24 access misses it is the same number. This is an estimate from reading the code. It assumes the prerequisite contract, a model that answers as a careful reader would, and owner decision 5. The [evidence page](../../evaluation/python-sample-traces.md#expected-recovery-by-the-shared-access-check) has each item with its reason. This contract does not close the Python gap. It opens the family with one general question, and the [reuse table](#what-could-use-the-same-facts-later) names what the same facts can carry next.

## Decisions

- **D-1. One record for each entry.** *Why:* the check stands between two calls, and calls are many. *Rejected:* one for each call, which asks about a load whose check comes later.
- **D-2. The model says what a call does, inside the same request.** *Why:* the source is needed for both answers, and no state between two requests is needed. *Rejected:* a request for each package call first ([29](detection-parity/package-2-records-and-access/29-experiment-package-operations.md)). It can be shared between entries, so it is the way back when phase 0A shows too many requests.
- **D-3. Origin of the object, not the meaning of its methods.** *Why:* a list of methods found [0 of 30](../../learnings/detection-generalization/database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected) on code that it was not written for.
- **D-4. Checks are listed by place, not by kind.** *Why:* login, role and owner are judgments.
- **D-5. A finding is possible without a complete list of checks.** *Why:* recall first. A finding that a hidden check refutes costs a reader some minutes; a hidden weakness costs more.
- **D-6. One acting call, defined once, and every question is about it.** *Why:* a call on a store object has no stated action, so the scanner cannot know which one acts, and questions that each choose a call can describe different ones. *Rejected:* the last call, which is often an audit write; a rule of choice in each question.
- **D-7. The question is measured before the build.** *Why:* it failed before in a similar form, and the census prototype already has what the requests need. *Rejected:* measuring after more than 60 changed files.
- **D-8. Only the origin answer `outside` leaves a finding.** *Why:* the claim is that a caller chooses the record ([details](645-shared-access-check-question.md#what-each-answer-means-for-the-status)).
- **D-9. The findings are CWE-639.** *Why:* the request chooses the record. CWE-862 stays for a function without a check.
- **D-10. A call on a loaded record is a record call.** *Why:* loading and then changing is the ordinary way to write a change with an ORM. *Rejected:* only calls with a request value in an argument, which asks the model for `none_of_these` on an open delete.

D-8 to D-10 were taken by the author's lead on 2026-12-25. The owner can reverse them.

## Owner decisions

| # | Question | Choices | Recommendation |
| ---: | --- | --- | --- |
| 1 | Which specifications of the parity plan does this contract replace for Python, JavaScript and TypeScript? | **A:** 18 and part A of 17; both stay for PHP. **B:** 15, 16, 18 and part A of 17; all four stay for PHP. **C:** none; the parity plan is built and this draft is closed | **A.** Five other specifications need facts of 15 and 16 that this contract does not have. B would only move that work. That part A stays for PHP was settled by the author's lead on 2026-12-25; the owner can reverse it ([consequences](#what-decision-1-changes-in-the-parity-plan)). Note the choice in the parity plan when gate 0B passes |
| 2 | Is the repair of Python call following a separate contract that comes first? | Separate and first, or a slice of this one | **Separate and first** |
| 3 | May phase 0A start now? | Yes or no | **Yes.** It is free and changes no scanner file |
| 4 | Are the numbers of gates 0A, 0B, 2 and 3 right? | Accept or change, before the first run of each | **Accept.** The [size row](645-shared-access-check-question.md#size) is expected to fail for capital, and then the large requests have a pass number of their own. That needs 20 weak and 20 other records above 8,000 characters. **This supply is a risk:** on paper capital has 9 such entries and DVGA none, and without them phase 0B does not start |
| 5 | May the model's answer confirm a finding when gates 0B and 2 pass? | Confirmed, or Review only | **Confirmed.** Otherwise the access weaknesses stay in Review with everything else |
| 6 | Authorize at most 190 attempts for phase 0B, 40 for phase 2 and 80 for phase 3? | Yes or no, each at its phase | Ask after phase 0A, with the exact count. The numbers are the most that may be asked for |
| 7 | New wire version: the new request is a change of what is sent | New `evidence` version with phase 2, or only the new contract `record-choice-v1` | **New version with phase 2.** It is pinned in fixtures and in the Agent module, so it goes into the same pull request |
| 8 | May an answer close a record as Not applicable: `meant_for_everyone`, `used_inside_only`, `creates_only` or `no_stored_record`? | Review for all, or Not applicable for named answers when `Unread` is empty | **Review for all.** Whether a record is public is often known only to the owner of the application. The other three may be asked again with the numbers of phase 0B, as an exception to parity 17, section 8 |
| 9 | Are lists in memory added? | Leave out, or add as a third form | **Leave out** until the census finds them as stores outside teaching code |

### What decision 1 changes in the parity plan

| Specification | Needs from 15, 16 or 18 | With A | With B |
| --- | --- | --- | --- |
| [19 field writes](detection-parity/package-3-check-families/19-field-writes.md) | Written fields and models (15) | As planned | Needs its own reader for both |
| [20 credential storage](detection-parity/package-3-check-families/20-credential-storage.md) | Written fields (15), and the proof by use that 18 describes first | Takes that proof over from 18 | The same, and its own reader for written fields |
| [21 state exposure](detection-parity/package-3-check-families/21-state-exposure.md) | Operations whose result is sent, fields of a model (15) | As planned | Needs its own reader for both |
| [22 settings](detection-parity/package-3-check-families/22-settings.md) | Caller values (16) | As planned | Loses the fact that a cookie is the session cookie. Those records stay in Review |
| [24 account flows](detection-parity/package-3-check-families/24-account-flows.md) | Lookups (15), checks before the handler (16) | As planned | Needs its own reader for both |
| [23 document databases](detection-parity/package-3-check-families/23-document-databases.md) | Listed after 15, but its text only supplies facts to 15 | As planned | Loses that reader of its facts |
| [12](detection-parity/package-2-records-and-access/12-operation-names.md), [14](detection-parity/package-2-records-and-access/14-statement-columns.md) | Nothing. 20, 23, 24 and 25 use them | As planned | As planned |
| [29 package calls](detection-parity/package-2-records-and-access/29-experiment-package-operations.md) | 15 owns its request | As planned | Needs another owner for its request, or is dropped |
| Part B of 17 | Nothing. It gates 19 | Stays, and runs alone | The same |
| 18 for PHP | 15, 16 and the result of part A of 17, whose section 8 decides what 18 builds | Both stay in the parity plan, for PHP only. Gate 0B does not replace part A: it measures another request and has no PHP | The same, and 15 and 16 stay for PHP too |

**The price of A:** 15 will later read record calls that this contract reads too. When 15 starts, it takes over the reader for the origin of objects, and this contract reads its facts from 15.

## Rules for the agents

- **Topology.** One worktree, assigned by the owner. The branches and bases are in the table of phases. Drafts target `stage`; phase 2 stacks on phase 1, and the two merge together. No agent merges, tags or pushes to `stage`.
- **Models and commands.** Lead and reviewers Opus, building Sonnet or Opus; every agent's model is named in its description and in the report. Commands run from the root of the repository with the Go toolchain that it declares.
- **May decide alone:** names of functions, file split inside the listed paths, more shapes in a test table.
- **Must stop and ask:** a failed gate; a package or method name that seems needed; a third review finding of the same kind; a changed byte in an existing request; a file outside the scope; a paid attempt above the count.
- **Run log.** `.zazz/ephemeral/` holds one log: phase results with commit and command output, deviations, open points. It is not committed. Numbers that count go to the evaluation page.

```text
You lead one phase of .zazz/specifications/scan/645-shared-access-check.md and its second part,
645-shared-access-check-question.md.
Phase: <0A, 0B, 1, 2 or 3>. Worktree: <path>. Owner decisions 1 to 9: <answers>.
Read AGENTS.md, the design principles, both parts and the required reading.
Check pwd, branch, git status and git worktree list. Do not start when the phase before did not pass its gate.
Write the first failing test, then build in the order of the test strategy. Name no library in code or text.
At a halt condition, stop and report the numbers. Report agents with their models, gates, deviations and open points.
```

## Verification

```sh
go test -count=1 ./scan/... ./agent/internal/codescan/... ./internal/...
go vet ./scan/...
go run ./tools/mdlint -base stage
go test -count=1 ./tools/docguard
```

**Done** when each phase that started has passed its gate or was stopped with its numbers on the evaluation page, the acceptance criteria of the merged phases are green, the documents of the scope table are changed, and the owner has answered the decisions of the phase.

## Change log

| Date | Source | Decision |
| --- | --- | --- |
| 2026-12-25 | Owner's request, three offline traces | Drafted |
| 2026-12-25 | The author's two passes | Protected taken out of the first release. Added: views that a package provides whole as a known miss, and a gap only where the origin search stopped at a name of the project. `import *` hides the database object of DVGA, so that repair is required. A mark of a package has no registration row, so listing that line is new work |
| 2026-12-25 | Review pass 1 of pull request 646 | No answer closes a record. The question is measured in phase 0B, before any build. The model names the acting call. Unrelated operations, the pass numbers and a size target are defined. The protocol and the contract have names of their own. Names from open drafts are marked. Owner decision 1 is a closed question with its consequences. The evidence has a page |
| 2026-12-25 | Review pass 2 of pull request 646 | One acting call leads all questions. One rule says what the request shows, with a bound, and the size is estimated again. The origin question of function entries is in the status table and in the measurement. CWE-639. Phase 2 pays only for changed requests. Part A of parity 17 stays for PHP |
| 2026-12-25 | Review pass 3 of pull request 646 | A call on a loaded record is a record call. The order of limits uses the answer names, and all four questions are about the acting call. A named statement is found also when its name has an ending. The size row counts entries with a counted operation. The question and phases 0A and 0B are a second file, and the recovery tables are on the evidence page |
| 2026-12-25 | Review pass 4 of pull request 646 | A record that a function of a package loads is a named miss. Decided by the author's lead; the owner can reverse it |
