# One shared analyzer for internal state and error text in a response

**Status, 2026-12-28: draft, not approved.** Nothing is built and no owner decision below is answered. The text was written on 2026-12-25 and is kept as written. Since then `stage` has changed, so correct these points before any work starts:

- The owner declined the proposed Language Adapter structure ([outcome](../../proposals/language-adapters.md#outcome)). The design here names an adapter `StateForms` and files `adapter_state.go`; it has to be restated with the existing readers and syntax helpers, and each language-specific conditional needs its justification under [one rule for every programming language](../../standards/design-principles.md#2-one-rule-for-every-programming-language).
- Weakness B has a contract of its own now: [sensitive fields of a stored record in a response](../scan/sensitive-record-fields.md). The section on B and gate 0 for B have to be reconciled with it.
- Java is read by Code Scan now and has its own planned contract for [diagnostic response output](../scan/java-exposure.md). This text covers Python, JavaScript and TypeScript and does not say how Java relates.
- The access check in `645-shared-access-check.md` is committed. The wire version is `evidence-v9`, not 8 (owner decision 3).
- The Python reader follows `import *` now (`star_imports.go`), which owner decision 6 and the row for pygoat 22 treat as missing. The statements under "What the code does today" were read at `ef38a945e` and have to be probed again.


## Capability

When the code of a route puts a stack trace, the whole environment or the text of a caught error into its response, Code Scan makes one record and asks the model about it. The rule, the record, the question and the status are written once. Python, JavaScript and TypeScript each supply only the reading. PHP keeps its analyzer of today.

**Why is the exposure analyzer language-specific today, and what should be?** It was written twice as a list of operations: `errorhandler`, prom-client and `process.env` in `langjs/exposure.go`, `phpinfo` and `print_r` in `langphp/exposure.go`. The facts, questions and status rules are already shared, but finding the operation is not, so Python has nothing. Only two things have to be language-specific: how a language binds a caught error, and which standard operations of the language give a stack trace or the environment.

**What this does not do.** Of the nine exposure weaknesses in the three Python traces, this contract can reach two. Six of the other seven are the second weakness below, which gets a census here and a contract of its own ([estimate](#estimated-recovery)).

### Two weaknesses under one name

| | A. Internal state in a response | B. Sensitive stored fields in a response |
| --- | --- | --- |
| Example | `jsonify(trace=traceback.format_exc())` | `jsonify(name=row.name, card=row.card)` |
| What is wrong | The caller gets something meant for the operator | The caller gets a field, or a record, that this caller should not have |
| Does it depend on who calls? | Hardly | Yes: the same field is right for its owner and wrong for others |
| What decides | Where the value comes from | What the field means, and who may call |
| Today | Partly, in JavaScript and PHP | JavaScript: credential fields of related records, in the authorization family. PHP: Symfony |
| Here | **Built, slices 1 to 3** | **Facts designed and counted; built under its own contract** |

B is not a slice here because it asks another question on other evidence, and the [analyzer standard](../../standards/analyzers.md#decide-change-bind-add-a-form-or-create) then asks for its own specification. It also shares its facts (the calls on stored data, the checks around them) with the access check in `.zazz/specifications/scan/645-shared-access-check.md` (a draft of the same day, not yet committed), which leaves disclosed fields to this family.

### Relation to the parity plan

[Parity 21](../scan/detection-parity/package-3-check-families/21-state-exposure.md) plans the same rule behind two packages of other work. [Python checks](../../proposals/python-checks.md#the-order) asks for a shorter version that can go first. This is that version for behaviors 1 to 4 of parity 21, with two differences: error text is included as a claim of its own ([decision D-3](#decisions)), and values travel with today's reading, without the second walk. Behavior 5 of parity 21, credential fields, stays there.

## Required reading

- [Design principles](../../standards/design-principles.md), [general detection](../../standards/general-detection.md#when-something-is-not-detected), [analyzers](../../standards/analyzers.md#bind-another-language), [requests](../../standards/decision-model-requests.md), [scan design](../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite).
- [Information exposure](../../../docs/scan/analysis/information-exposure.md): the questions, outcomes and bounds of today.
- [Language Adapters](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md#the-interface) and [tried and dropped](../../learnings/tried-and-dropped.md).
- Code: `scan/internal/analysis/exposure.go`, `scan/internal/analysispacks/exposure.go`, `scan/internal/judge/exposure.go`. The pattern to copy is `ConfigurationPaths` in `scan/internal/parse/configured_logging.go`: one shared type for a marked value, which each language carries in its own values.

## The five questions

1. **Pattern.** A value that the program has for its operator, not for its caller, arrives in a response.
2. **Rule.** Mark the value where the language creates it, let the mark travel with the value, make a record where a marked value is a response. Three cases: a caught error turned into text inside a JSON body; a stack trace returned by a helper and shown by a page; the whole environment copied into a dictionary and sent.
3. **Languages.** The same in Python, JavaScript and TypeScript. One new Language Adapter, `StateForms`: no shared code reads how a language binds a caught error, and the three grammars write it differently. PHP has the forms too and is not built here ([D-6](#decisions)).
4. **Simplest version.** Slice 1 alone: stack traces and the environment, with today's two questions. It loses error text, which is most of the places counted below.
5. **Failure.** A value that is lost on the way gives no record, and the census and the form tests are the only things that show it. A value that passes through unread code gives a record with a gap. No record of this analyzer is ever Protected.

## What the code does today

Read at `ef38a945e`. A probe with the build of `0c5277ac7` confirmed the statements marked "probed".

| Point | Finding |
| --- | --- |
| JavaScript state | `stateOperand` reads only the first argument itself. `res.send(e.stack)` gives a record (probed). `res.json({ stack: e.stack })`, `res.json({ env: process.env })` and a variable that holds `process.env` give none (probed) |
| JavaScript error middleware | `app.use((err, req, res, next) => …)` with `err.stack` in the body gives no record and no entry (probed) |
| Python | `jsonify(problem=str(err))` and `jsonify(env=dict(os.environ))` give no record (probed) |
| Caught error | Python: `tryBlock` in `langpy/control.go` runs the `except` body and binds no name. JavaScript: `langjs/try_flow.go` binds an empty value, and `enterContinuation` in `langjs/flow.go` an unresolved one for a promise callback. PHP: `langphp/control.go` binds no name |
| `finishResponseDisclosures` | It is not about errors. It turns credential fields of related ORM records into authorization records. That is weakness B. What is reusable is its shape: note an emission during the flow, build the record at the end |
| A record for errors in a response | None in any language. Parity 21 left error text out on purpose |

### Are there response sinks to reuse?

Partly. The assumption that each language already records them holds for JavaScript and PHP, not for Python.

| Language | Place in code | Covers | Missing |
| --- | --- | --- | --- |
| JavaScript, TypeScript | `responseCall` (`langjs/xss_response.go`), `nextJSONResponse` (`langjs/web_request.go`), `webResponseConstructor` (`langjs/xss_web_response.go`), `renderTemplate` | `json`, `send`, `write`, `end`, `Response.json`, `new Response`, pages | `noteDisclosureEmission` is called for `json` and `send` and for `Response.json` only |
| PHP | `diagnosticOutput` and `diagnosticTemplateOutput` (`langphp/exposure.go`) | `echo`, `print`, Symfony `Response`, Twig | A response helper such as `$this->json(…)` |
| Python | `recordXSS` at HTML responses, returned HTML and template outputs | HTML only | **JSON.** `flask.jsonify` and `JSONResponse` mark a value as JSON and record nothing; Django's `JsonResponse` is an unknown call; a returned dictionary is skipped |

Python needs no list to close this. In most Python frameworks the value that the handler of a route returns is the response. That one rule covers Flask, Django, FastAPI and an unknown framework that works the same way. Falcon and WSGI write the response in another way and are missed.

## Design

### Neutral facts

One type for the marked value, in `scan/internal/parse`, and one for the arrival. No language, framework or library name occurs in either.

| `StatePath`, field | Meaning |
| --- | --- |
| `Subject` | `stack`: the call stack or trace of an error. `environment`: all variables of the process environment. `error_text`: a caught error, or text made from it |
| `Origin` | The place where the language creates the value: the catch that binds it, or the call or attribute that gives it |
| `Source` | For a caught error, the statement whose failure it can hold: the whole `try`, or the call that `.catch` belongs to |
| `Steps` | The places the value went through, at most 48 |
| `Unread` | A step through code that was not read. The value may have been changed there |

| `ResponseEmission`, field | Meaning |
| --- | --- |
| `Entry`, `Invocation` | The route, and the call of the handler |
| `Sink`, `Operand` | The response, and the value given to it |
| `Guards` | Conditions on the way, as today. Evidence, never a verdict |
| `State` | The marks of the operand |

`ExposureFacts` keeps its shape. `Subject` gets the value `error_text`. `Operation` is one of the neutral words `stack_trace`, `process_environment`, `caught_error`. No saved field is new.

### How a mark travels

A mark joins, copies and moves with the value, as `ConfigurationPaths` does. Known operations that end it are few, and everything else keeps it:

1. A comparison, a type test or a truth test gives a new value without the mark.
2. A read of **one named** variable of the environment is a setting of today, not the environment. A read with a name that is not a constant keeps the mark.
3. A read of the trace member of an error changes the subject to `stack`. A read of any other member keeps `error_text`, because the scanner does not know what the member holds.
4. A call that is not read keeps the mark and adds an `Unread` step. This is what makes a formatting library work without its name: `pretty(err)` still holds the error.
5. A write into a part, `body["debug"] = trace`, marks that part, and the whole when the whole is used. It does so only for a local variable that the same function assigned, also from a call. A write into `self`, a parameter or a module variable marks nothing and adds the gap `exposure_part_unread`: otherwise one stored error would mark everything later read from that object. A read of another constant key has no mark.
6. A whole error object given to a JSON encoder is an `Unread` step, because its fields are defined by the code that made it.

**A mark changes nothing else.** The value keeps the dependencies, gaps, constant and "unknown" that it has today, including the gap for the unresolved name of a caught error. So no other family gets, loses or changes a record. When a mark is on a value that is otherwise empty, the joins of the module MUST treat it as empty.

A value holds at most 8 marks. At that limit, or at 48 steps, the record gets the gap `exposure_value_limited`.

### Who reads what

| Fact | Shared (`parse`) | Python (`langpy/adapter_state.go`) | JavaScript, TypeScript (`langjs/adapter_state.go`) |
| --- | --- | --- | --- |
| A caught error | Asks the adapter; makes the mark | `except E as e`, `except (A, B) as e`, `except* E as e` | `catch (e)` with or without a type; the first parameter of a function given to `.catch(…)`, or as the second argument to `.then(…)` |
| Trace of an error | Changes the subject | `traceback.format_exc`, `format_exception`, `format_tb`, `format_stack`, `extract_tb`, `extract_stack`; `inspect.stack`, `inspect.trace`; `__traceback__` | `.stack` of a caught error |
| Environment | Makes the mark | `os.environ`, `os.environb` as a whole, also after `dict(…)`, `.copy()`, `.items()`, `**` | `process.env` as a whole, also after a spread or `Object.assign` |
| Response | Builds the record | The value a route handler returns; an exit call with a value that `connector_exits.go` already knows; an output of a page | The operands of the four places in the table above |

**The adapter** is the table `StateForms`: the node kinds of a catch, a function that gives its bound name and its body, and the member that holds a trace. It returns "not read" for a form it cannot take apart, such as `catch ({ message })`; the shared code then adds a gap to the entry. It writes no record.

**The two short lists** (trace calls, environment) are acceptable because they are step 1 of the [order of decisions](../../standards/general-detection.md#when-something-is-not-detected): the language's standard library defines them, no package is in them, and each is resolved by import and scope, not by spelling. They are finite, and they are not the only way in: a trace made by a package from a caught error is still marked as `error_text`. A package that makes a trace without getting the error is missed, and the documentation says so.

**Pages.** Where the module's page reader resolves the page, the output of the name is the emission, and a name that the page does not output gives none. Otherwise there is one emission at the call that renders the page, with the gap `exposure_page_unread`.

**Not a response:** a log call, a redirect that the module already models, status and headers. Known misses: `flash` and session messages, streamed bodies, a response object that is changed after it was made, error-first callbacks (`(err, rows) => …`), and the value of a Falcon or WSGI response.

### Records, and no duplicates

One record for each invocation, sink and subject, for HTTP entries only. Two origins at one sink are evidence of one record. Where a sink has a `stack` record, it gets no `error_text` record: the error text is a second origin in the evidence, and the repair is on the same line. In slice 1 an `error_text` mark gives no record.

| Evidence role | Holds |
| --- | --- |
| `diagnostic_operation` | The origin of each mark |
| `error_source` (error text only) | The statement that can fail. It joins `gateRoles`, so a large request keeps it |
| `control_flow`, `guard` | The response, and the conditions of the kinds `branch_*` and `configuration_precondition` on the way |
| `entry`, `sink_binding` | As today |

An unread step, an unread page and a limit are coverage gaps (`exposure_value_unread`, `exposure_page_unread`, `exposure_value_limited`). They do not stop a record from being judged or confirmed. They bar Not applicable.

The old analyzers stay. The shared code runs after them. It makes no record where an old one has the same entry, sink and subject, so today's records, their IDs and their requests keep every byte. New records carry the contract `server-state-output-v1`, which names no language. Its text for the model, a first version:

> A response is sent to whoever called the entry. The recorded value was made where `diagnostic_operation` says and reaches the response through the listed steps. The trace of an error names files, functions and lines of the server. The environment of a process holds its settings, often with credentials.

For error text the last two sentences are replaced by one: "Text of an error holds what the failing code put into it." That contract is `caught-error-output-v1`. `ExposureProtocolFor` chooses the protocol by the contract.

**When can old code go?** Only the reader of whole arguments (`stateOperand` for `error.stack` and `process.env`) can be replaced. The evidence is a comparison with that reader switched off: on every fixture and pinned sample each of its records comes back with the same entry, sink and subject, and a paid check shows no worse answer. The owner then decides. `errorhandler`, prom-client and Swagger UI produce their output inside the package, so no code of the project shows it, and their code stays. The same holds for `phpinfo`.

### Questions, answers and status

**Stack and environment** use the two questions of today, `exposure_output` and `exposure_reach` (protocol `exposure-components-v1`), word for word.

| Answers | Status |
| --- | --- |
| `internal_state` and `reachable` | Confirmed data exposure |
| Everything else, also `benign` and `restricted` | Review |

`benign` contradicts the recorded fact, or rests on a step that nobody read, so it is Review. `restricted` is Review because the scanner cannot tell a check of the caller from `if request.args.get("debug")`, and a wrong Protected is the worst error. JavaScript and PHP records of the old analyzers keep their rule, which can give Protected ([owner decision 4](#owner-decisions)).

**Error text** gets one new question, under the protocol `exposure-error-text-v1`:

> `error_content`: Which text can this response hold when the recorded error is caught? Read the statements that can fail, what is caught, and every step from the catch to the response.

| Choice | Meaning given to the model | Status |
| --- | --- | --- |
| `internal_text` | The response can hold the text of an error that a library, the database, the operating system or an unexpected failure raised | Poor practice ([owner decision 2](#owner-decisions)) |
| `own_message` | Every error that can be caught here carries a message that the project's own code wrote | Review |
| `no_error_text` | The response holds none of the error's text, for example only a status number or a fixed message | Not applicable, when no step is unread. Otherwise Review |
| `unknown` | The supplied source does not show it | Review |

Beside the question stands one piece of knowledge, because the source does not show it: "When a plain JavaScript Error is encoded as JSON, its message and stack are left out; fields that a library added are written." The request says nothing about whether error text is dangerous. Reach is not asked: the record exists only below a route, and no answer about reach could clear it.

**Why `own_message` is Review.** A project error can carry library text: `raise ImportFailed(str(cause))`. To clear it, the scanner would have to find and show every place that raises the type. That is code it did not read, so the answer stays an open point with a stated reason. Phase 0 counts how often this happens.

**Why a question and not a rule.** Whether `str(e)` is a message for the caller depends on what the `try` body can raise. In code this would be a list of exceptions and libraries.

**What the request holds.** The handler, the whole `try` statement, each project function on the way of the value, each project function called directly in the `try` body, and the definitions of the project's error classes that the `catch` names. The last two are new for this family. No fact beside the source is sent that the family does not send today.

**One rule for the readers.** A record with one of the two new contracts is never Protected. The policy, `scan/internal/analysis/saved_protection.go` and `agent/internal/codescan/wire_protection.go` each state it, and a test in each fails without it. Not applicable exists for one answer only, `no_error_text`, and both readers refuse it with an unread step, an unread page or a limit.

## Weakness B: what is designed here

**Facts.** A stored record that arrives in a response: the read that got it; whether it is one record or many; what the response takes, either the whole record or the fields as written; the definition of its model; the access evidence of the entry. A field name is evidence. Whether a field is sensitive for this caller is the model's answer. The project's own [list of sensitive fields](../scan/project-sensitive-fields.md) may label a field in the record. It MUST NOT decide which records exist, because then each miss would add a word to it.

**Noise, plainly.** Most routes of a JSON API return stored records. One record for each of them would be one request and possibly one Review for each reading route. That is the main reason not to build B before it is counted.

**Not yet decided.** Whether the question is asked for each response or once for each model. Asking small questions and computing the result has [cleared weak routes before](../../learnings/tried-and-dropped.md#asking-in-another-way), so the per-response question is measured first.

## Python reading gaps: which ones matter here

| Gap | Needed here? | Where it is fixed |
| --- | --- | --- |
| The value of `except … as e` is not bound | **Yes, slice 1.** Only the mark is bound. That request values can be inside the text (an XSS claim) is another contract, because it changes other families | Here |
| A write into a part of a dictionary is lost | **For the mark only,** slice 1 | Here |
| `from .views import *` breaks route to handler | **For recovery, not for the build.** The one error-text item of the traces sits behind it | Its own small contract, before the final measurement: it changes entries for every family |
| A method of a project class is not followed | No item of A needs it. A repository that returns `str(e)` would | Parity 07 |
| Keyword-only parameters | No. A formatter with `*` is missed | Its own contract |
| A function that the framework runs before the handler | No for A. Yes for B | With B or the access check |

## Invariants

1. Every record and request that exists before a slice is byte-equal after it.
2. No record of the shared analyzer is Protected.
3. Shared code names no language, framework, library or sample. An adapter builds no record.
4. A mark never adds a dependency, a gap or a record to another family.
5. Where the reading stops at a known point (an unread form, step or page, or a limit), a gap says so, on the record, or on the entry when there is no record.

## Scope

Each slice is one draft pull request. The owner assigns worktree and branches; the names are proposals. `stage` is complete after each slice.

| Slice | Branch | Base | Est. counted files | Needs | Boundary check |
| --- | --- | --- | ---: | --- | --- |
| 1 Stack and environment | `scan-shared-exposure-state` | `stage` | 32 | Gate 0 | AC1 to AC8 |
| 2 Error text | `scan-shared-exposure-errors` | slice 1 | 30 | Gate 1, owner decision 2 | AC9 to AC12 |
| 3 Functions handed over | `scan-shared-exposure-handed` | slice 2 | 14 | Gate 2, owner decision 5 | AC13 |

| Path | Slice | Change |
| --- | --- | --- |
| `scan/internal/parse/response_state.go` and test | 1 | New: `StatePaths`, `StateForms`, `ResponseEmission`, `AssembleStateExposures` |
| `scan/internal/langpy/adapter_state.go`, `scan/internal/langjs/adapter_state.go` and tests | 1 | New: the adapters, and the two lists in `connector_state.go` beside each |
| `langpy/{flow,values,control,calls,frameworks,templates}.go`, `langjs/{flow,try_flow,xss_response,web_request,xss_web_response,analysis}.go` | 1 | Carry the mark, note emissions |
| `scan/internal/analysis/exposure.go`, `saved.go`, `saved_protection.go`; `agent/internal/codescan/wire_*.go` | 1, 2 | Subject, reader rules |
| `scan/internal/analysispacks/{exposure,families,descriptors,select,material,answer_meanings,answer_meaning_texts}.go` | 1, 2 | Contract, Python guidance, protocol, texts |
| `scan/internal/judge/{exposure,injection,validation,client,bundle}.go` | 1, 2 | Contract, policy table, question |
| `internal/scanmeaning/strategy.go` and its copy in the test; `scan/internal/report/{finding_types,findings,guidance}.go` | 2 | `internal_text` selects the existing strategy `keep-secrets-out-of-output`; title and text |
| `scan/internal/langpy/{function_roots,dangerous_calls}.go`, `scan/internal/langjs/{function_roots,exposure}.go` | 3 | Start at functions handed over |
| `docs/scan/analysis/information-exposure.md`, `docs/scan/detection-capabilities/information-exposure.md`, `docs/scan/python-support.md`, generated lists, parity 21 | each | What is read now, and what is missed |

**Out of scope.** Building B. Building PHP. The state that only the old analyzers read (process memory, metrics, `phpinfo`, API documents). Runtime versions and the working directory. Settings that switch debug pages on, which are [configuration](../scan/detection-parity/package-3-check-families/22-settings.md). XSS through error text. GraphQL resolvers in Python, which have no entry kind of their own. Removing old code.

### Skeleton

```go
// scan/internal/parse/response_state.go
type StatePaths []statePath // Subject, Origin, Source, Steps, Unread, limited

func StateOrigin(subject string, at analysis.Evidence) StatePaths
func JoinState(a, b StatePaths) StatePaths                       // equal origins once, at most 8
func (p StatePaths) Transfer(at analysis.Evidence) StatePaths    // at most 48 steps
func (p StatePaths) ThroughUnread(at analysis.Evidence) StatePaths
func (p StatePaths) Trace(at analysis.Evidence) StatePaths       // error_text becomes stack

type StateForms struct {
	Catch       map[string]bool // node kinds that catch an error
	Caught      func(catch *sitter.Node) (name, body *sitter.Node, ok bool)
	TraceMember map[string]bool // members of an error that the language defines as its trace
}

// Runs after the old analyzers. The contracts and roles come from analysispacks, which parse imports already.
func AssembleStateExposures(out *analysis.AnalysisReport, found []ResponseEmission)
```

### Slice 3: functions handed over

A function that the project hands to other code and never calls, such as an error handler or an error formatter, has no route. When it returns or sends a value marked `stack` or `environment`, it gets a record below its function entry, with `entry_served: unresolved` and the registration as evidence. Three cases with one rule: a decorator (`@app.errorhandler(500)`), an argument (`format_error=describe`), and Express error middleware. `error_text` is left out: any library function may return it, and the scanner cannot say that the receiver sends it.

The rule needs no knowledge of what an error handler is, because the trace itself is the fact. For `err.stack` the first of four parameters of a handed function counts as a caught error in JavaScript. That is the Express convention and stands in the connector. The status follows the table for stack and environment. The question about who sets the values is asked as for each function entry, and its answer cannot close a record of this family.

## Decisions

- **D-1. A mark on the value, not a search from the response.** Because values are already followed by each module, and the pattern works for configured values. A second search would follow code twice.
- **D-2. The shared producer writes the record, the module only notes the emission.** Because then subject, evidence, deduplication and limits cannot differ by language.
- **D-3. Error text is a claim of its own.** Because the reviewed labels disagree with calling it internal state: a tool's "stack trace" reports on places that send only an error's message were reviewed as [false for that claim](../../evaluation/false-positive-review-20261222.json), while exception text in an admin route is a [limited weakness](../../evaluation/vulnapp-python-detection-guide.md). One question for both would mix them.
- **D-4. The returned value is the response in Python.** Because it holds for most frameworks, known or not, and needs no list of response classes. The exceptions are named as misses.
- **D-5. Never Protected, and only one answer clears.** Because it is one rule in three places instead of conditions on kinds of guards. Lost: a trace behind an admin check stays in Review.
- **D-6. PHP is not built.** Reuse is not free: the caught variable is not bound, `getMessage` and `getTraceAsString` are not read, and the mark `phpDiagnostic` would have to be replaced in six files without changing a request. The shared type is chosen so that PHP can take it: `phpDiagnostic` is already the same idea.
- **D-7. Copying the JavaScript list to Python was considered and rejected.** It is the smallest change: about 100 lines for `os.environ` and `format_exc` as the whole body. In the probe that form is one of five shapes in JavaScript. It would find none of the nine items, and none of the three Python places counted below that send a trace or the environment from a route: each puts it inside a dictionary.

## Phases and gates

### Phase 0 · Census (offline, no product code)

A throwaway script over the syntax trees of the pinned samples, kept in `.zazz/ephemeral/`. Results go to `.zazz/evaluation/shared-data-exposure.md`, with the revision of each sample.

1. For each language and subject: how many responses hold a marked value, how many through a dictionary or object, a helper, a page or an unread call.
2. JavaScript also: how many error texts come from an error-first callback.
3. Each error-text place is labelled from source before any model is asked: `internal_text`, `own_message`, `no_error_text`. The person who labels does not implement.
4. For B: from 60 route handlers chosen by a fixed rule (every n-th by path), how many return a stored record, whole or by field, and how many of those hold a field that a reader calls sensitive for that caller.
5. How many of the nine known items are inside.

A first count was made while writing this, with a small script over the Python samples only. It looks at syntax and does not know routes, so it is a rough upper bound:

| Python sample | Error text in a returned or raised value | Stack trace | Whole environment |
| --- | ---: | ---: | ---: |
| pygoat | 19 | 0 | 0 |
| vulnerable-python-app | 7 | 2 | 1 |
| DVGA | 1 | 1 | 0 |
| vulnapp-python | 1 | 0 | 1 |
| capital, python-insecure-app, vulnpy, www-project-vulnerable-flask-app | 0 | 0 | 0 |

**Gate 0.** Go on with slices 1 and 2 when at least three applications in Python and three in JavaScript or TypeScript have a place, and no application would get more than 40 new requests. Error text goes on only if at least half of its labelled places are `internal_text` and at most a quarter are `own_message`, which end in Review; otherwise only slice 1 is built. Write a contract for B when at least one in five responses with a stored record holds a sensitive field, and at least three of the six B items are inside the forms that were read.

### Phase 1 · Slice 1

First failing test: `TestStateReachesResponse/python/trace_in_dictionary`. Order: shared type and unit tests; adapters; marks in the two modules with no emission (all baselines equal); emissions; contract, selection and policy; readers; documents.

**Gate 1.** AC1 to AC8, the offline comparison on all samples, an independent review, and the paid check of slice 1.

### Phase 2 · Slice 2

First failing test: `TestErrorTextPolicy`. Order: question and texts, policy, readers, strategy, source selection, finding text.

**Gate 2.** AC9 to AC12, a review, and the paid check of slice 2. If the check fails, error text ships as recorded and not judged, or not at all. The owner chooses.

### Phase 3 · Slice 3, then the samples

Slice 3 after its own review. Then one judged scan of the exposure family on each of three samples.

## Acceptance criteria

- **AC1 Forms.** Each cell of the form table below gives exactly one record with the right entry, sink, subject and origin. `TestStateReachesResponse` in `langpy` and `langjs`.
- **AC2 No record.** Each safe form of the table gives none. Same test.
- **AC3 Same answer in each language.** The paired programs give equal subject, operation, answer to "is a step unread" and kinds of gaps. `TestSameStateEveryLanguage` in `scan/internal/pipeline`.
- **AC4 Nothing else moves.** `TestArchitectureBaseline`, `TestExistingFamilyRequestsUnchanged`, `TestFamilyDigestIsolation`, `TestExpressExposure`, `TestPHPExposure` and `TestExposureRoundTrip` pass without a new golden for an old record.
- **AC5 No duplicate.** `res.send(e.stack)` gives the old record only. A sink with a trace and an error text gives one record.
- **AC6 Never Protected.** The policy and both readers refuse Protected for the new contracts with each combination of answers. `TestSharedExposurePolicy`, and one test in each reader.
- **AC7 Limits.** Nine marks, 49 steps and a chain of 200 `except` clauses end within the bounds, with the gap. Doubling the chain at most doubles the evaluated nodes.
- **AC8 Shared code is neutral.** `TestStateFormsSpeakGrammar`: each string in `adapter_state.go` is a node kind, a field of its grammar or a member in the short list of the test. No library name is in `parse/response_state.go`.
- **AC9 Policy of error text.** One row for each line of the status table, with and without an unread step.
- **AC10 Request.** The decoded request of each form holds the whole `try` statement, the functions on the way and the project's error classes, names no language in task or question, and holds no fact that the source does not show.
- **AC11 Texts.** Answer meanings, strategy table, finding type and generated lists are complete: `TestAnswerMeaningsComplete`, `TestEveryConfirmedAnswerHasOneStrategy`, `TestGeneratedLists`.
- **AC12 Round trip.** A saved report with a record of each subject passes the scanner's and the Agent's reader.
- **AC13 Handed over.** The three cases of slice 3 give one record each below a function entry; the same function called by the project itself gives none there; a function that returns `str(e)` gives none.

### Form table

Synthetic sources with invented names. No name from a sample. Each row exists in Python, JavaScript and TypeScript unless it says otherwise.

| Subject | Must give a record | Must give none |
| --- | --- | --- |
| Error text | In a dictionary or object: `{"problem": str(fault)}` · in a text: `f"import stopped: {fault}"` · assigned in the catch, returned after the `try` · returned by a helper in another file · through a made-up package, `prettyfault.render(fault)`, with an unread step · shown by a page · a project error that carries library text · the whole error object in JSON | A fixed text · written to a log only · only its type compared: `if fault.code == 7` · caught and raised again · a name that hides the caught one · an error kept in `self` and another field of `self` returned |
| Stack | Made in a helper, sent by the route · written into a part: `body["where"]["trace"] = …` · as one line of a list · read from the error (`.stack`, `__traceback__`) | A project function called `format_exc` · a field `stack` of an ordinary object · printed to the console |
| Environment | Copied: `dict(environ)`, `{ ...process.env }` · imported under another name · in a loop over all items · one variable whose name the request gives | One named variable · a project variable called `environ` or `process` · given to a child process |
| Response | JSON helper, returned dictionary, page, response class of a made-up framework, `HTTPException`-like exit call (Python), `Response.json` and `new Response` (JavaScript) | A function without a route (until slice 3) · browser code |

Existing coverage that is reused and not repeated: `TestExposurePolicy` for the old contracts, `TestExpressExposure` for whole-body forms.

## Paid measurement

Judge `gemini-decision-1`, no fallback. **Nothing is sent before the owner names the slice and the number of attempts.** Each probe request gets one attempt. The programs are written by a session that did not implement. The expected answers below are fixed before the first send; per-program answers are committed with the programs.

| Check | Programs | Expected | Attempts |
| --- | --- | --- | ---: |
| Slice 1 | 8 weak and 8 unclear or guarded, in Python and JavaScript | Weak: `internal_state`, `reachable`. A guard on a request flag: not `restricted` | 32 |
| Slice 2 | 10 weak, 5 own message, 5 no error text, in Python and JavaScript | `internal_text`; `own_message`; `no_error_text` | 40 |
| Slice 2, neutral control | The same 40 with one neutral sentence | The same answers | 40 |
| Slice 3 | 6 weak, 6 safe | As slice 1 | 12 |
| Samples | Exposure family only, three applications chosen before by their count | The labels of phase 0 | at most 60 |
| **Total** | | | **184** |

The sample scans use the scanner, which may repeat a request after a transport failure up to three times. Their worst case is 240 sends.

**Pass rules.** Slice 1: at least 14 of 16 weak programs Confirmed. Slice 2: at least 17 of 20 weak programs answered `internal_text`, none answered with a choice that leads to Not applicable, and at most 3 of 20 safe programs answered `internal_text`. Control: the difference to the first run is reported, and a slice 2 result that is smaller than it is no result. Samples: of the places labelled `internal_text`, none is Not applicable; at least 8 of 10 findings are real. A result names language, sample, model and denominator. All eight Python samples and the JavaScript ones were read during development, so this shows that the way works and not how accurate it is.

## How it fails, and who sees it

| Failure | What happens | Who sees it |
| --- | --- | --- |
| A form of catch is not read | No mark. Gap `caught_error_unread` on the entry | The reader of the report |
| The value is lost in a construct that drops values | No record | **Nobody in the report.** The form table and the census are the check |
| The value goes through unread code | Record with an unread step, no Not applicable | Reader and model |
| The page is not read | Record with `exposure_page_unread` | Reader |
| The route has no code (star import) | No record; the route has the gap `unresolved_handler` today | Reader |
| Many handlers with the same pattern | One Poor practice for each response | Reader. Gate 0 limits it; the shared helper is named as a step |
| The model takes a login for a restriction | Review | Reader |
| The model calls library text the project's own | Review, never cleared | Reader |
| The model says that no error text is sent, and it is | Not applicable, a wrong clearing. Possible only when every step was read | The paid check: no weak program may get this answer |

## Estimated recovery

An estimate from reading the source of each item against the rules above. Nothing was built. The implementer does not use this table.

| Item | Weakness | A or B | Slices 1 and 2 | Slice 3 | Why |
| --- | --- | --- | --- | --- | --- |
| capital CAP-03 | Card fields in a profile | B | No | No | The handler sets the fields on an object that a provider returns, and sends the whole object |
| pygoat 17 | Any project with credentials | B | No | No | Row of a module dictionary, chosen by the request |
| pygoat 18 | All users with card, number and key | B | No | No | Loop over all records |
| pygoat 19 | The same fields of one user | B | No | No | Fields named in the handler |
| pygoat 20, 21 | Collected secrets | B | No | No | A list on a project object; may stay out of B too |
| pygoat 22 | Exception text, seven places in one file | A | **Yes, after the star import is fixed** | – | `JsonResponse({… str(e)})`. Without the fix none of the nine routes of that file has code |
| DVGA 21 | Trace in an error formatter | A | No | **Likely** | The formatter is handed over as `format_error=`; the trace is written into a nested part |
| DVGA 22 | Exception text from the upload helper | A | No | No | Arrives in a GraphQL mutation, which is no route |
| **Of 9** | | A 3, B 6 | **1** | **2 in all** | capital 0, pygoat 1, DVGA 1 |

- pygoat 15 (exception text with the URL part, counted as XSS) gets an error-text record at the same line. The XSS claim stays missed.
- Outside the traces, the first count shows two traces, two whole environments and about 20 more error texts in four Python samples. At least one of the traces is in an error handler, so it waits for slice 3.
- **For the goal of more findings on capital this contract gives nothing.** Its reasons are the shared shape, and a common weakness in ordinary code. B has more of the known items.

## Halt conditions

Stop and ask the owner when: a gate fails; an old record or request changes a byte; a request would need a new fact beside the source; a third review finds one more way in which a mark is lost or kept wrongly in the same construct (then the approach changes, not the form); a name of a library is needed outside a connector; a slice passes 50 counted files; a paid send lacks the owner's word; the same test fails three times in a row.

## Working rules, evidence and done

- One lead (Opus). Implementers may be Sonnet for the adapters and documents. The implementer does not review. Each agent's model is shown.
- Commit and push only the feature branch, start as a draft to `stage`, no merge. The files changed are those of [Scope](#scope); names of helpers and the layout of tests are free, the facts, questions, statuses and invariants are not.
- Run log: `.zazz/ephemeral/shared-data-exposure-run-log.md`, append only: standards checked, decisions, phases, deviations, pass rules before a run, results. At the start of a session read this contract, then the log.

```sh
go test -count=1 ./scan/... ./agent/internal/codescan/... ./internal/scanmeaning/...
go vet ./scan/... ./agent/... ./internal/...
go test -count=1 ./tools/docguard && go run ./tools/mdlint -base <base>
go run ./tools/prsize -base <base>
```

Done for a slice: its criteria are met with evidence; the offline comparison lists lost, new and changed records for each sample, with none lost or changed; the independent review is closed; the documents say what is still missed; the paid result is recorded, passed or failed.

**Prompt for the implementer.** "Implement slice N of `.zazz/specifications/standalone/shared-data-exposure.md` in the assigned worktree. Read the contract, the run log and the standards that `.zazz/standards/index.yaml` names for your files. Check that the gate before the slice has passed and the owner decisions it needs are answered. Start with the named failing test. Do not read the answer keys or the section Estimated recovery. Send nothing to a model. Stop at a halt condition. Finish with the checks above, then ask for an independent review that checks each criterion by running its test."

## Owner decisions

1. **Which comes first?** (a) A as written, with the census of B in phase 0. (b) B first. (c) Only the census of both. *Recommended: a.* A is small and proves the shared shape. If the goal is the number of known weaknesses, B matters more, and gate 0 may move it ahead of slice 3.
2. **What is error text in a response?** (a) Poor practice. (b) Confirmed data exposure. (c) Not reported, as parity 21 says. *Recommended: a.* It asks for a repair and does not claim a proven leak. The parity plan excluded it, so this needs your word.
3. **Does a new record kind with an unchanged request format need a new wire version?** (a) No: the format stays 8, and the new contract and protocol names keep old answers apart. (b) Yes. *Recommended: a.* No existing request changes and no new field is sent. The standard asks for a new version when a new fact is sent; if review finds that one is, the answer is b.
4. **A guarded trace: Review, or Protected as in JavaScript and PHP today?** (a) Review for the shared analyzer, old records unchanged. (b) Protected with a recorded guard, everywhere. *Recommended: a.* It leaves a difference between old and new records until the old code goes.
5. **Build slice 3?** (a) Yes, after gate 2. (b) No. *Recommended: a,* unless B's census passes; then B's contract comes first.
6. **The star import.** (a) Its own small contract before the sample measurement. (b) Leave it. *Recommended: a.* It affects every family, and without it no item of the traces is recovered by slices 1 and 2.
7. **Paid attempts.** At most 184 requests in five separate steps, 364 sends in the worst case. *Recommended: approve step by step,* first 32 for slice 1.

## Tried while writing

Two first ideas were dropped in the review of the draft. (1) `own_message` led to Not applicable when every caught type is of the project; it concluded from raise sites that nobody read. With it went a saved list of caught types. (2) A write into any part marked the whole object; one error kept in `self` would have marked every later answer of the object.

## Change log

| Date | Source | Decision |
| --- | --- | --- |
| 2026-12-25 | Owner's request; three offline traces; reading of `ef38a945e`; probes with the build of `0c5277ac7` | Drafted; one pass as a hostile reviewer, one as an implementer |
