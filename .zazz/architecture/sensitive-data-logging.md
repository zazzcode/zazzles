# Sensitive-data logging design

[Architecture overview](README.md#overview)

Product [analysis rules](../../docs/scan/analysis/sensitive-data-logging.md) own interpretation. This
internal document owns data flow and boundaries. The contract is
[sensitive-data logging](../specifications/scan/sensitive-data-logging.md).

## Data flow

Each language reader follows its own calls and supplies the common `log_sink_candidate` record.
[Java handlers](../../docs/scan/detection-capabilities/sensitive-data-logging.md#java-handlers) use
[invocation bindings](../../scan/internal/langjava/invocation.go) for named query and header strings.
The [Java logging reader](../../scan/internal/langjava/logging.go) retains the logger binding, input,
message argument and, for one helper, its call and signature. The log destination remains unresolved.

### JavaScript and TypeScript

`flow.call` asks `logSink` (in `log_sinks.go`) whether the callee is a verified logger method before considering
query or HTTP kinds. Verification is binding-based, never name-based:

- `console.<method>` requires that `console` is not shadowed by a parameter, local, or module binding.
- A winston logger requires a local or imported binding whose value is `X.createLogger(...)` with `X`
  imported from `winston`, or a default import of a relative module whose `export default` is such a call.

Arguments are evaluated by the existing value engine, so dependencies keep request-source evidence and
transfers. `log_classes.go` classifies each request dependency by field key (the source member or a
`field_projection` binding), header/cookie container, or whole container. The key is compared with the
list of sensitive field names, which is data and not code. `internal/sensitivefields` reads, checks and
matches it for Code Scan and for the Agent: the project's file, or the embedded foundation list. The
pipeline loads it once for each scan and passes it to the adapters in `parse.Inventory`. A match gives
a hint, not an established class. The credential headers of HTTP and cookies are decided by their place
in code, not by the list.

`eval` records `non_content_projection` transfers for `.length`, comparisons, `typeof`, `!`, and
`Boolean(...)`. A dependency whose transfers include one has been reduced to non-content. Any
`unknown_transfer` remains an unresolved transformation; helper bodies resolved by the existing
helper expansion keep their transfers.

The use carries `Kind: log_sink_candidate`, the call as sink evidence, logger binding evidence in
`Context` (kind `logger_binding`), and classification gaps: `log_protocol_credential`,
`log_sensitive_field_hint`, `log_request_container`, `log_non_content_only`,
`log_transform_unresolved`. Gaps carry the field key in `Detail` for reporting.

## Request-line logging

`analysis.go` resolves a destructured first handler parameter with `requestParts`; container members
(`query`, `body`, ...) become request sources in `flow.eval` unless a local rebinds the name, and other
members stay explicit as `request_projection_partial`. `flow.eval` records credential destinations on
`inputFacts`: a request value in an object `pair` whose key is credential-named, or compared with
`===`/`!==` against a credential-named member. After the handler flow, `requestLineLogs`
(`log_access.go`) looks for `<receiver>.use(morgan(format))` before the route in the same function
scope with a URL-bearing literal format and a matching path prefix. Query fields with destination
evidence produce `log_request_line_credential`; credential- or personal-data-named query fields produce
`log_request_line_hint`; conditional registration or a `skip` option adds `log_request_line_conditional`.
The claim's sink is the middleware registration; context carries the import, format and destination.

Chained calls keep their receiver's value: `flow.call` combines the evaluated inner call into the
outer call's may-dependency. This is shared engine behavior, so it also changes query evidence.

## Configured values

`parse.ConfiguredLogging` collects verified role uses and log emissions during one invocation.
The language adapters carry configuration paths independently of request and storage dependencies.
The join uses the source span, acquisition call sites and supported branch evidence. This lets a
single logger emission precede or follow the credential-relevant use in the source flow.

The configured log record has dependencies for both operand paths. The credential role comes
from the selected adapter's HTTP destination, authorization header, signing-key or driver-password
binding. Log dependencies describe content, verified non-content, URL metadata or unresolved
transformation. Source excerpts identify configuration keys and call sites. Runtime secret
values are outside the scanner's evidence.

## Semantic judgment

Both logging variants ask data_class, content_exposure, redaction and log_exposure. The existing
`log-components-v2` protocol uses request, literal or storage evidence. Configured candidates
use `log-components-v3` and add scoped guidance and the `configured_secret` data class. The judge
policy checks a verified logger, a source linked to a verified role operand, and consistent
answers that fit the recorded content states. An unresolved-only transform stays in Review.
An outbound destination by itself supplies a candidate and the blocker
`configured_destination_credential_role_unresolved`. The scheduler keeps those records in Review
without model calls. A model answer alone cannot turn a destination into a credential role.
Existing request, literal and storage questions retain their effective requests.

## Reporting

`findingTypeIDs` maps `log_sink_candidate` to `sensitive-data-logging` (coverage now bounded analysis).
`describe` applies the contract's outcome rules; guidance gives removal/allowlist/redaction actions.
Logger calls are excluded from `noteInputTouch`, so logging no longer makes validation look unresolved.

## Limits

These handler traces leave out module-level startup logs. The following limits concern JavaScript and TypeScript. Logger formats other than morgan's URL-bearing ones, transports, levels and
redaction configuration are not modeled, so destination exposure is not established offline.
Shorthand object properties (`{ password }`) are not evaluated as dependencies yet, and checked-mode
claim assembly does not use destructured request parameters.
