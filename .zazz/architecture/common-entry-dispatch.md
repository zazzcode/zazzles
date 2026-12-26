# Common entries and dispatch

[Architecture overview](README.md#overview) · [From source to evidence](evidence-and-claims.md)

This page explains the records that say where an application can be entered and which code then runs. All languages, weaknesses
and views use the same records. It is for whoever adds a framework, a kind of entry, a selector or a view.

An analysis starts at an **entry**. An entry is not the same as an HTTP route: a browser event, a GraphQL field, a gRPC method
and a function with an unread caller can also be entries. Kind of entry, way of dispatch, language and transport are four separate things. **An entry never proves that an
input is controlled by an attacker.** That needs evidence of its own.

The contract is [common entry and dispatch](../specifications/scan/common-entry-dispatch.md); measured results are in [its
evaluation](../evaluation/common-entry-dispatch-results.md#cross-entry-acceptance-2026-11-05). What users can select is in
[running scans](../../docs/scan/running-scans.md#common-entry-selection-and-tagged-checks).

<a id="2-semantic-records-and-cardinality"></a>

## The records

The types are in `scan/internal/analysis/entries.go`. `EntryCatalog` holds them, and the report serializes them as `entries`,
`registrations`, `dispatch_bindings`, `callables` and `invocation_contexts`. The top-level `registrations`
expose entries. A [shared-code registration](saved-results.md#shared-code) records a handoff and can
remain untied to any entry.

| Record | What it says | Belongs to |
| --- | --- | --- |
| Entry point | One way into an application or a function, with a `kind` and typed details. It can also carry `access` and `state_changes` ([entry access](entry-access-and-authorization.md)) | It has any number of registrations |
| Registration | The source or configuration that exposes the entry, and what it was derived from | An entry |
| Dispatch binding | One possible target: mechanism, stage, conditions and resolution | An entry and a registration; at most one callable |
| Callable | The body of one function | Shared by any number of bindings |
| Invocation context | The actual parameters, receiver, captured values and controls of one caller | One binding |
| Gap | Something that is not known | Any of the records above, or the report. It needs no use |

- **An unknown target stays unknown.** `resolution` is `resolved` (a callable), `partial` (a callable and gaps) or `unresolved`
  (gaps and no callable). `EntryCatalog.Validate` rejects a resolved binding without a callable and an unresolved one with a
  callable.
- **Order matters.** Middleware is a chain of stages. Alternatives are branches. They are not one list of possible functions.
- **Two applications are two instances.** The same method and path on two servers are two entries. Registrations are put under one
  entry only when their common owner is known.
- **A shared function has one callable and one context for each caller.** Its source and its own index can be reused. Its inputs,
  guards and protection cannot. There is no flag that marks a function or an entry as safe.

<a id="3-identity-and-candidate-association"></a>

## Identity

`SnapshotRecordID` (`analysis/entry_ids.go`) makes an ID from the kind of record, the file, the file hash, the span, the owner and
a discriminator. IDs are the same for the same source. They do not depend on answers, order or time, and they change when the file
is edited.

A use names its `entry_id` and its `invocation_context_id`. There is no second way to say which entry a use belongs to. Other
entries that matter, such as the one that stored a value, are related entries and never replace it. `EntryCatalog.Validate` and
`BindUses` check that every reference exists and fits.

<a id="8-implemented-bounded-framework-subsets"></a>

## Kinds of entries and what is read

| Kind | Details | Input roles that stay apart | Adapters |
| --- | --- | --- | --- |
| `http` | Method, path, mount, receiver, framework | Path, query, body, headers, cookies, session, response | JavaScript and TypeScript, Python, PHP, [selected Java handlers](../../docs/scan/running-scans.md#java-scan-scope-and-coverage) |
| `function` | Function name, handoffs and calls in the project | Parameter origins remain open (`function_origin_unread`) | JavaScript and TypeScript, Python, PHP |
| `browser` | Category, event, target, framework | Event input, page address and storage, response field, component | JavaScript and TypeScript |
| `graphql` | Type, field, operation | Arguments, parent object, context, execution info | JavaScript and TypeScript |
| `grpc` | Package, service, method, streaming | Request message, metadata, call context, callback | JavaScript and TypeScript |

For GraphQL and gRPC, only the arguments and the fields of the request message count as outside input. Parent, context and
metadata need evidence of their origin. Schema types, directives and message types prove neither a runtime type nor a check.

An unknown kind in a saved report stays readable and is shown with a general label. Message queues, command-line programs and
scheduled jobs have no adapter.

**Limits of the smaller adapters:**

- **Java HTTP** ([reader](../../scan/internal/langjava/http.go)) binds supported GET and POST mappings
  to an inventoried method and records named string inputs from query parameters and headers. Finding
  a method alone supplies no entry. Java does not yet bind GraphQL resolvers or gRPC methods.
- **Browser events** (`langjs/browser_events.go`): `addEventListener` on a verified DOM or window object, with a literal `click`,
  `input`, `change`, `submit` or `message`, and a callback written in place or a local named function. A check of the message
  origin is evidence, not protection from everything.
- **GraphQL** (`langjs/graphql_entries.go`): `ApolloServer` of `@apollo/server` with literal schema and resolver maps. Default
  resolvers, subscriptions, federation, dynamic composition and wrappers are gaps. Each field is analyzed alone; a value from a
  parent result is not followed.
- **gRPC** (`langjs/grpc_entries.go`): `addService` of `@grpc/grpc-js` with descriptors loaded by `@grpc/proto-loader` from a
  local proto3 file. Only unary methods are analyzed; streaming methods are visible entries with a gap. Generated code and
  interceptors are not read.
- **Generated HTTP entries in JavaScript** (`langjs/route_values.go`, `route_rows.go`, `router_mounts.go`): lists, tables and loops, mounted routers,
  and (`dynamic_registrations.go`) local factories with literal arguments.
- **Generated HTTP entries in Python** (`langpy/dynamic_registrations.go`, `dynamic_factories.go`, `entry_adapters.go`):
  registration calls, generated decorators, local factories and finite registries in the source. Nothing is imported or run.

Which frameworks and forms are covered is in [detection capabilities](../../docs/scan/detection-capabilities.md).

**Schema files** are read as text with a size limit, inside the scan root only, and with their hash. No generator runs. Syntax
that is not supported becomes a gap.

**Bounds of derived entries:**

| Bound | Value |
| --- | --- |
| Registrations derived from one place | 128 |
| Derived records in one scan | 10,000, counted by the adapter; GraphQL and gRPC share one count |
| Event callbacks in one file, and their depth | 128, and 4 |
| Steps through schema or descriptor aliases | 16 |

At a bound the adapter keeps what it has and records a gap at the place that says what was left out. It never drops the rest
silently, and it never gives up entries that were registered directly.

<a id="4-adapter-to-flow-boundary"></a>

## From the adapter to the flow

A framework adapter establishes the registration, order of controls, callable and parameter bindings
it can prove. [parse.RegisterInvocation](../../scan/internal/parse/entry_context.go) accepts handler
evidence. `parse.RegisterKnownInvocation` accepts a callable already in the inventory, as in
[Java](../../scan/internal/langjava/source.go). The language reader follows the bound inputs.
`parse.FinalizeEntries` reconciles callable identities, binds uses and validates the result.

A new framework can reuse an existing operation contract when it supplies the required facts.
Check each [language binding](../standards/analyzers.md#bind-another-language) separately.

<a id="5-claim-completeness-and-dispatch-alternatives"></a>

## What is complete, and for what

Three things can be incomplete: the list of entries, the target of an entry, and the trace of one claim.

- Gaps in the first two stay visible for entries without any use, and at the report when no entry can be named. A missing entry is
  never protection.
- One unsafe path that is supported is enough for a defect, even when another alternative is unknown. An unknown guard on that
  path still blocks the claim.
- Protected speaks about one claim of one caller. It is not a verdict about the whole entry.
- Counts are uses and claims in their context, not unique vulnerabilities.

The roles `entry_registration`, `dispatch_binding`, `invoked_callable` and `input_source` carry this into each claim
([completeness of a claim](evidence-and-claims.md#completeness-of-a-claim)).

<a id="7-selectors-and-public-compatibility"></a>

## Selecting entries

The code is `analysis/selectors.go`.

- `--entry` limits the registration files that are analyzed. `--route` matches an HTTP path, `--entry-kind` a kind and
  `--entry-id` one ID. `FilterEntries` applies them together, and no match is an error. An entry ID fits one snapshot. It is not a
  lasting name.
- A declared check (`--checks`) has either `method` and `path` or a typed `selector`, never both. A selector holds only the fields
  of its kind:

```json
{
  "id": "search-query",
  "selector": {"kind": "graphql", "type": "Query", "field": "search"},
  "kind": "sql_query",
  "fields": ["args.term"],
  "validation": "No additional business constraint supplied",
  "protection": "Input must remain separate from executable SQL structure"
}
```

- A selector can match several entries. Each caller is judged alone, and `check_matches` lists all of them. No match is a gap. The
  text of a check is an input to the question and no proof of a rule.

<a id="6-entry-specific-reporting"></a>
<a id="presentation"></a>

## How entries are shown

`report/entries.go` turns the typed details into a label, details and locations, and all views use it. It decides nothing about
detection, trust or status.

| Kind | Label |
| --- | --- |
| HTTP | `POST /accounts` |
| GraphQL | `Mutation.createAccount` |
| gRPC | `accounts.AccountService/CreateAccount` |
| Browser | Name of the event, component or script |
| Function | `name (file)` |
| Unknown | Name or ID, and "Unknown entry kind" |

A GraphQL field is not folded into the HTTP route `/graphql` that carries it. The transport is a detail of the entry. Entries
without findings stay visible with their gaps.

<a id="9-delivery-and-evidence"></a>

## What must not break

- A control or a value of one caller never reaches another caller of the same function.
- A missing fact stays missing. Reading an old report never invents a binding.
- Adding an adapter leaves the entries, IDs and requests of the others unchanged.
- Adapters have tests for a raw, a protected and an unknown case, for two callers of one function, for a name that shadows the
  framework, and for reaching a bound.
