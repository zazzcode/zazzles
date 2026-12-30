# Sensitive-data logging analysis

A sensitive-data leak requires source evidence identifying a sensitive value (credential or personal
data) and its revealing transfer into a verified log call. Whole-container logging alone is an
observed operation for Review, not an established leak. Evidence MUST distinguish the logging fact
from missing data classification; field names remain hints until their meaning is established.

[Analysis index](README.md) · [Input validation](input-validation.md) · [Calibration](calibration.md) · [Coverage and known gaps](../detection-capabilities/sensitive-data-logging.md)

## What the claim means

A sensitive-data logging finding says that a verified logging operation writes the *content* of a
credential, token, or personal-data value into log output. Logs are copied, retained, and read by
people and systems that should not receive those values. The claim is about one emission and one
value. It is not a judgment of logging in general; useful operational logs should stay.

## Evidence before judgment

Analysis MUST identify the logger binding, the argument that carries the value, the value's source,
the transfers between them, and any reduction or redaction on that path before the call.
Logger-binding evidence retains the original callee text, hash and byte span. Descriptions such as
“global console” do not replace the source excerpt; model projections use the standard comment masking.

- **Binding, not name.** `console.log` counts only when `console` is the global console. A logger
  counts when its binding is created by a supported logging library, or in Python when an installed
  package offers it as a logger. A local object named `logger` is not a logger. Unsupported
  libraries remain outside current coverage rather than guessed.
- **Data class, not variable name.** HTTP semantics establish some classes: the `Authorization` and
  `Cookie` request headers carry credentials. A request field key such as `password`, `token`, or
  `email` is a strong hint that still needs judgment. A local variable name alone is never evidence.
- **Content versus derived facts.** Logging a value's length, whether two values matched, or whether
  it is present does not expose its content. Logging any part of the value does.
- **Ordering.** Redaction counts only if it happens before the emission on every path.
- **Writes before the log.** A record says that a request value is logged only when the reader met no
  write to the name or field that holds it between the request and the log. After a write, on any
  branch and whatever was written, the record stays open, in Review. The rule is the same in every
  language ([what counts as a write](../detection-capabilities/sensitive-data-logging.md#written-before-the-log)).
- **Unknown transformations.** A call whose effect is not modeled (for example a custom `mask()`
  helper) stays Inconclusive. It is neither assumed to redact nor assumed to leak.

## Rules

- Constant messages, startup banners, documentation URLs, ports, and versions are not leaks.
- A request value without a sensitive-data hint is not a sensitive-data logging claim. Logging
  arbitrary input may raise other concerns (for example log injection), assessed separately.
- Logging a whole request body, query, or header set can include credentials; it needs review
  against what the route actually receives.
- A query string containing credentials is recorded by request-line access logs whose format includes
  the URL (all of morgan's predefined formats do). Evidence that a query field is a credential comes
  from where the route sends it: storing it in a credential attribute or comparing it with a stored
  credential. The route design (credentials in a URL) and the logging both need attention.
- An error stack written to server logs is ordinary operations. Exposing it in an HTTP response is
  a different issue (information disclosure), not this claim.

## Outcomes

| Result | When |
| --- | --- |
| Confirmed data exposure, by rule | The content of a protocol credential reaches a verified logger with no unresolved transformation. Or request logging registered before the route records the URL, and a query field has credential destination evidence |
| Confirmed data exposure, by judgment | The answers on data class, content, redaction and exposure are consistent, the logger binding and a source are present (the request, a literal with personal data or verified storage), and the answers do not contradict the scanner's own non-content facts |
| Poor practice | The facts of the rule hold, but the evidence that the rule needs is incomplete, the code around the function was not read, the assessment adds a blocking gap, or a completed answer speaks against the disclosure ([when a result is Exposed](../interpreting-results.md#when-a-result-is-exposed)) |
| Review | A field name or a whole container is the only hint, the code writes to the value's name or field before the log, a mask or redaction helper has an unknown effect, a transformation is unresolved, the access log is registered only under a condition, or a configured URL has an unknown sensitivity |
| Protected | Only non-revealing facts of the hinted value are logged, such as its length or whether it is present |

A rule needs no model answer. A record that a rule establishes can show `assessment_state` `not_run` and
the check answer `not_judged`, and it still asks for a repair. For example, a handler that passes
`req.headers.authorization` to a verified logger writes `Bearer <token>` into the log. Remove it from the log
entry or log a non-revealing fact instead, such as whether it was present. For a credential in the URL
query, send it in the request body and keep the query string of that route out of access logs.

A Review record says what to establish: what the value holds, and whether redaction runs before the
log call on every path. A failed, absent or open judgment never makes it Confirmed data exposure.

### What the result does not say

A Confirmed data exposure says what the code would write or send on that path. It does not say that
production ran the path, that an unauthorized person read the data, or that a breach occurred. Review
of logs already written, their retention and credential rotation are separate work.

## Judgment questions

When semantic assessment runs, each logging record is asked four questions with fixed choices: the
data class (credential, personal data, other), whether content is exposed, whether effective
redaction runs first, and the overall exposure. A field name alone is a hint, not proof; a mask or
redact function whose body is not shown is Inconclusive. Answers that disagree with each other do
not produce a definitive result.

## Configured sources

A configured-value claim traces one acquisition separately to a verified logger and a
credential-relevant operand. Relevant uses include the destination slot of a bound outbound
client, an authentication header, or a supported signing or database credential argument.
Configuration identifiers are hints. A destination that carries its own authorization can be
sensitive. When the outbound destination is the only evidenced role, the claim stays in Review with
`configured_destination_credential_role_unresolved`. The scheduler skips the model request.

The claim keeps the source, role operation, operand and log transfers. An explicit argument
overrides a helper default. Separate mutable acquisitions and incompatible branch paths cannot
lend each other evidence. The analysis recognizes specific non-content reductions and records
verified URL metadata projections independently of raw values. An unmodeled transformation
keeps the content question open. When one log call also writes the content of a configured value
without a known use, its derived facts count as unknown content: that value can be a credential
too, so the record is not Protected. The same holds when the call writes anything else that is not
[visibly harmless](../detection-capabilities/sensitive-data-logging.md#unknown-use) in its own source. The adapter does not follow
how such a value is built. The configured assessment uses the same four facets and the
`configured_secret` data-class choice.

## Controls

Keep paired cases: authorization header logged versus its presence logged; password logged versus its
length; morgan registered before versus after the route, with and without `:url`; a query field stored
as a password versus an ordinary query field; global versus shadowed `console`; real versus fake logger object; constant versus request
message; masked by an unresolved helper versus unmasked. Positive detection is insufficient when the
paired control is also flagged. See [calibration](calibration.md) for evaluation rules.

## Library contracts

[Node.js console](https://nodejs.org/api/console.html) writes to stdout/stderr.
[winston](https://github.com/winstonjs/winston#creating-your-own-logger) loggers are created with
`createLogger`. [morgan](https://github.com/expressjs/morgan#predefined-formats) predefined formats
include the request URL with its query string.

## Java bindings

For a [supported handler](../detection-capabilities/sensitive-data-logging.md#java-handlers), use the annotated key
and HTTP role as the source. Preserve argument and parameter spans for the one permitted helper call. Verify
the final field, its factory, the receiver and the message argument. A field name gives a hint. Protocol header
semantics can establish a credential independently. Keep the destination unresolved. This adapter produces
candidates only and cannot verify a declared logging privacy check.

## PHP bindings

PSR-3 and Monolog loggers of a known class, `error_log` and `syslog` are verified. A log call of a package is also known
by its name: `debug`, `info`, `notice`, `warning`, `error`, `critical`, `alert`, `emergency`, `log`, `write` or
`record` on an object or class whose words say log or logger (`$logger->info($text)`, `Log::error($text)`), or a
function named after a log (`write_log($text)`). Such a record has the gap `operation_from_name`.

## Python sources and bindings

The [Python adapter](../python-support.md) supports unshadowed print, imported logging methods and
logging.getLogger objects, and [loggers that an installed package offers](../detection-capabilities/sensitive-data-logging.md#python-loggers).
Request credentials and personal-data hints retain their exact fields;
whole sessions and a whole request body or query remain Review. Source-backed literal email and verified database-field/result reads
can also produce logging candidates. Email syntax alone does not establish that a constant address
is private or identifies a person, so literal-address sensitivity remains a blocker. A whole result set does not establish which sensitive fields
it contains. These source kinds are eligible for the same logging questions; a model still must
establish data class, content and lack of effective redaction consistently. Length, presence and
comparison facts are separate from content. Arbitrary request logging is not automatically a PII leak.

## Symfony

In Symfony projects, verified PSR-3 LoggerInterface methods and error_log emissions use source-backed sensitive fields or protocol credentials. A resolved receiver and an actual emitted operand are required. Server status values, literal messages and untyped objects remain controls.

[Symfony analysis coverage](../symfony-support.md)
