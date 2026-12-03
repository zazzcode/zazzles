# Sensitive data in logs coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/sensitive-data-logging.md) · [CWE-532](https://cwe.mitre.org/data/definitions/532.html)

The claim concerns sensitive content reaching a verified log emission. Source data class and the effect of redaction or reduction determine the result.
In a judged scan, select this family with `--only-family logging`.

Verified bindings include the global console, supported pino, winston and morgan bindings, Python logging and print, and PHP PSR-3 and `error_log`.

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Protocol credentials | A verified logger writes the contents of an Authorization or Cookie credential | Can produce a practice finding. A complete consistent assessment can Confirm the exposure |
| Access logging of credentials in URLs | A verified morgan format includes a query value with credential-use evidence | Can produce a finding when access logging is registered on the path |
| Content-derived facts | A verified logger records the length or presence of a credential | May be Protected for content exposure |
| Symfony PSR-3 logging | A typed PSR-3 logger emits a credential sourced from a request argument or context item | Separate emission of credential content from logs of operational values |
| Configured credentials | A configured value reaches an outbound authorization header, signing key or driver password operand and a verified logger | The scanner links the configuration read to both operands. A consistent assessment can Confirm when credential content is logged |

## Recorded in Review

| ID | Form | Example | Why it is in Review | Evidence needed |
| --- | --- | --- | --- | --- |
| `LOG-R01` | Sensitive-field hint | A log contains a whole request body or a field whose name suggests personal data | Review when the actual data class is unestablished | Confirm the field’s application role and log content |
| `LOG-R02` | Unverified masking | A custom masking helper runs before the log call | Review when the helper’s effect on content is unknown | Verify the redaction output and its enforcement on every path |
| `LOG-R03` | Unresolved PHP sensitive-data class | A typed logger emits a whole request container | Review while the sensitive value within the container is unestablished | Trace the particular emitted field and any reduction |
| `LOG-R04` | Configured outbound URL | An environment-supplied URL is used as an HTTP destination and written to a log | A destination can be an ordinary endpoint or a capability URL. This record stays in Review without a model call when the destination is the only evidenced role | Verify whether the integration URL grants access and which parts the log emits |

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `LOG-N01` | Unverified logger binding | An arbitrary object has a method named `log` | Establish the actual logger binding and emitted argument |
| `LOG-N02` | Configuration logging without credential-use evidence | A configured port reaches a logger | The configured-secret claim requires a linked use in a credential-relevant operand |

The configured-value form covers route-reachable JavaScript and TypeScript reads from
`process.env` and bound `config.get`, Python reads from `os.getenv` and `os.environ`, and PHP reads
from `getenv` and `$_ENV`. Code Scan traces values in source and never reads the runtime environment
to obtain their contents.
