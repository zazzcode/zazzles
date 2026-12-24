# From source to evidence and claims

[Architecture overview](README.md#overview) · [Trace judgment](trace-judgment.md) · [How a status is decided](decisions.md)

This page explains how source code becomes the evidence of one claim: which values and controls are recorded, how far they are
followed, and what makes a claim complete. It is for whoever changes the flow, the call resolution or the completeness of a
family. What goes into a request is in [trace judgment](trace-judgment.md); entries and dispatch are in
[common entries](common-entry-dispatch.md).

## A claim and its record

A **claim** is one security question about one operation, for example "can the request change this SQL statement?". Its record is
a `CandidateUse` (`scan/internal/analysis/analysis.go`). One operation can carry several claims, and each is judged apart.

| Part of the record | What it holds |
| --- | --- |
| `sink` | The operation, as source with span and file hash |
| `dependencies` | For each value that reaches the operation: its source, the ordered transfers, and the operand it reaches (`sink_slot`) |
| `control_edges`, guards in the facts of the family | Conditions and checks, tied to the value and the path that they cover |
| `context` | The source a reader needs: handler, helpers, middleware, definitions, bindings |
| `api_model` | The contract of the operation, only after its binding was verified |
| `completeness` | Required roles, evidence for each role, blockers, coverage gaps, resolved gaps, limits left to the model |
| `gaps` | Everything the scanner could not establish for this use |

Go selects and proves these relations. The model explains what the code means for the claim. **A model never adds an edge, a guard
or a binding.**

Both a trace and the code are recorded. A trace alone does not say what a validator of the application does. The whole repository
would hide the relevant lines. So a record carries the trace and the bodies of the functions on it.

Three things sound alike and stay apart: the route list of `--routes`, which is only syntax; the dependencies and control edges of
a record; and the [repository graph](repository-graph.md), a larger design of which only parts exist.

<a id="transport-neutral-input-and-value-evidence"></a>

## Input and value facts

`InputFacts` (`analysis/input_facts.go`) states where each value comes from, apart from what happens to it later. It has the same
form for every way into the application: HTTP, GraphQL and gRPC in `langjs/node_input_facts.go`, HTTP in `langpy/input_facts.go`
and `langphp/input_facts.go`.

- These five things stay separate: the source and its first type, the transformations, the order of hooks and schemas, the type at
  the operation, and what is unknown.
- `sink_type` is `unknown` unless the code proves a type. A TypeScript annotation, a GraphQL type or a protobuf field proves no
  runtime type.
- A fact belongs to one value on one path. It does not protect a sibling value, another branch or another caller.
- An operation contract uses these facts and knows no HTTP path and no framework. A new way into the application therefore needs
  no new analyzer.

The optional route discovery (`--discover-routes`) asks the model for possible registrations of Node handlers. Its answers are
`discovery_proposals`. `langjs.NewObservedDiscoveryVerifier` checks the files, spans and hashes. Only a proposal that matches a
registration that the scanner established itself counts as existing. Any other proposal stays provisional and creates no entry, no
edge and no finding ([node inputs](../../docs/scan/analysis/node-inputs.md#opt-in-model-assisted-discovery)).

## Following values

Each language package follows its own syntax: assignments, projections, alternatives, guards and operands. What it cannot follow,
such as many loops, aliases, exceptions and dynamic calls, becomes a gap.

- **Guards.** A check counts only for the value, the constraint, the order and the operation that it protects. A check of another
  field, a check whose result is ignored and a check after the operation protect nothing. The shared guard engine is
  `parse/guard_climb.go`; the adapter names the grammar.
- **Protection belongs to one use of a value.** Validation, parameter binding, HTML encoding, sanitizing and data sensitivity are
  different questions. A bound SQL value can be safe from injection and still break the email rule of the field.
- **A name proves nothing.** A function called `sanitize` does not end a trace. A library contract applies only with a verified
  import or constructor.
- **All relevant paths for protection, one path for a defect.** An escaped branch lends nothing to an unknown one.

### Calls into other functions

A helper is expanded in place, with the actual arguments, up to a bound:

| Language | Depth | Calls | Code |
| --- | --- | --- | --- |
| JavaScript, TypeScript | 3 | 24 for each handler | `langjs/helper_flow.go` |
| Python | 3 | 24 for each route | `langpy/calls.go` |
| PHP | 4 | 256 for each entry | `langphp/calls.go` |

A value keeps at most 64 dependencies, and in JavaScript a handler at most 10,000 steps of evaluation. A reached bound, a
recursion and an unknown call are recorded as gaps. They never support protection.

<a id="source-index"></a>

### Source index

Repeated questions about a file or a function are answered from an index that is built once for each scan and does not change
afterwards. There is no general graph store ([why](repository-graph.md#graph-data-model-attempted-and-abandoned),
[earlier reasons](../project/03-jev-design-proposal.md#graph-representation-decision)). Calls in a circle are solved by a fixpoint
with a bound on its rounds.

| Index | Question it answers | Code |
| --- | --- | --- |
| Binding index | Is this name written again, aliased or passed out? | `binding_index.go` in `langjs` and `langpy` |
| Mount calls | Which calls of the module can mount a router? | `mountCalls` in `langpy/modules.go` |
| Call index | What does this call reach: a function of the module or of the repository, a method of a known class, a built-in, a package, or nothing known, with the reason? | `langjs/call_index.go`; `langphp/call_index.go` for classes and services |
| Call effects | Does a known call return something independent, or store its argument in a list? | `call_effects.go` in `langjs` and `langpy`, `analysispacks/php_effects.go` |
| Closed summary | Which parameters does this function read, and can it see anything else? | `callable_summary.go` in each language, shared form in `parse/closed_summary.go` |
| Witness | How do the parameters reach the result and the operations inside? | `js_summary_witness*.go`, `langpy/summary_witness.go`, `langphp/summary_witness.go` |

- **Summaries are used only where expansion refuses a call**: at the bound, at recursion or at an unresolved result. A closed
  summary answers when every argument that the body reads is inert. A witness replays the steps of the function with the actual
  arguments through the normal flow, so it gives the same evidence as an expansion. Where expansion works, nothing changes.
- **An effect or a summary is a fact about flow, never about protection.** A built-in of the PHP table keeps the dependency and
  leaves the protection unknown. `array_shift` also makes the known shape of its array invalid.
- **Reasons stay visible.** State outside the function, decorators, mutation, unsupported syntax, cycles and size limits are named
  as the reason why a summary was refused.
- **Dynamic Python selection** (`langpy/finite_selection.go`): when a registry in the source lists all alternatives, the selected
  function is proven for that one invocation. Nothing is imported or run. A mutated, shadowed or open registry stays unresolved.
- **PHP classes and services** (`langphp/project_resolution.go`): Composer PSR-4 names, and a bounded part of Symfony and Drupal
  service files. Other YAML stays unresolved. There is no Drupal route adapter.

Parity tests compare each index with the walk that it replaced, and each summary with a real expansion. Not implemented: summaries
of branches, loops and recursion beyond the bound, and of state in a module.

The contract is the [source index specification](../specifications/scan/architecture-phase-1-source-index.md); the times are in
the [architecture baseline](../evaluation/architecture-baseline.md).

### Python dictionary members in SQL text

A caller can supply two inputs and choose one member of a dictionary returned by a helper.
Combining the members attributed both inputs to one operation. The [Python reader](../../scan/internal/langpy/member_selection.go)
keeps that combined value for detection. Only after the [SQL text reader](../../scan/internal/langpy/sql_text.go)
recognizes a use can it keep just the selected dependency for that operation. The other input stays available for validation.
An early change to the return value lost a logging record in a counterexample.

This requires direct input reads, a literal selector, a fresh dictionary of parameters, a plain assignment and an immediate
use in a single text operand. The call must occupy the entire final executable statement of the entry.
All dependencies must supply the same request value from the same input container. Mixing sources
would remove one from the SQL question. A project index rejects indirect uses of either function
name or their module. Across files the caller must import the function directly from a single root file.
Both binding readers can agree on the wrong target when a package shadows a re-export. A nested file or directory
with the same name keeps the broader evidence. The index compares spellings conservatively. Even an unrelated use can prevent selection. An incomplete
parse, wildcard import or non-ASCII identifier also keeps the broader evidence. The index covers parsed project references.
It cannot establish the behavior of external code or runtime reflection.

In the [offline comparison](../evaluation/language-modules-offline.md#python-example-after-the-baseline), four SQL paths
in two Python programs kept just the input that reached the operation. All four remained Poor practice. Four separate
validation records kept the other inputs in Needs review. The SQL requests stayed byte-identical by caller. The logging
counterexample retained its record and limit. The other 62 programs kept identical JSON. Other operation families and
positional selection remain outside this rule.

### Stored values

A value that is read back from a database, a session or a file has its own origin. When the adapter cannot link a write to the
read, the record has the blocker `storage_origin_unresolved`, and `stored_origin` lists every write to that store that the scan
found, and whether the store is closed. This census (`parse/stored_census.go`, with producers in `langjs` and `langphp`) changes
no status by itself. It is the evidence for the [stored origin question](trace-judgment.md#model-assisted-evidence-resolution).

<a id="claim-specific-completeness-and-outcomes"></a>

## Completeness of a claim

A **gap** is a fact that the bounded analysis could not establish. A **blocker** is a gap that matters for this claim. A gap that
is not a blocker prevents no status.

- `completeness.required` names the roles that need evidence. The selected components and the policy can add roles and never
  remove one.
- A gap that does not touch the claim stays visible as coverage. The transformation of a password does not block a claim about the
  email operand, and neither does what happens after the operation.
- An unknown check that receives the value is a blocker, even when the model calls it insufficient. An unrelated helper is left
  out because of its dependencies, never because of its name.
- "Supplied" means that code was recorded. It does not mean complete or protective.
- Entries that yield no use keep their gaps. Missing coverage is never protection.

Three things can settle a blocker: source that the scanner reads, a
[verified answer of the model](trace-judgment.md#model-assisted-evidence-resolution), or, for database calls, leaving the limit to
the model without ever giving Protected ([limits of the scanner](decisions.md#the-policies)). How roles, blockers and answers
become a status is in [how a status is decided](decisions.md).

<a id="discovery-on-novel-target-repositories"></a>

## With and without declared requirements

A scan needs no knowledge about the target. The questions come from the operation: can the input change the SQL, the path, the
destination? This works for every family.

A business rule cannot be found that way. A field called `email` does not say which addresses are allowed, and a missing check is
not a defect as long as no requirement is known. Such a rule comes from the source, for example a form definition, or from a
requirements file (`--checks`). The file names the entry, the fields, the kind of operation and the requirement, never an expected
answer. It can ask for SQL queries, NoSQL queries, account creation and declared logging operations, and it has at most 20 checks
and 64 KiB (`scan/cli/checks.go`). A check that matches no entry leaves the gap `check_selector_missing`. An SQL check in
JavaScript that finds no operation leaves a record `sql_sink_missing`, so it cannot pass unseen.

For the gap names of missing and unknown validation see [input validation](../../docs/scan/analysis/input-validation.md). Two
rules matter for every producer:

- A string check or a length check is not protection against injection. Free text may hold any character, so the operation has to
  bind it.
- A gap such as `input_validation_absent` is a reason to look, not proof of a defect, and it does not turn a bound query into one.

## What must not break

- A change that follows more code only adds records ([rule](../standards/tracing.md#following-more-code-only-adds-records)).
- Every new walk has a bound, and reaching it leaves the broad result and a gap ([rule](../standards/analyzers.md#bounded-work)).
- Comments, names and labels in the target are data. They are never instructions and never expected answers.
- Evidence keeps the span and the file hash of the snapshot that was read.
- A control of one caller never moves to another caller of the same function.
