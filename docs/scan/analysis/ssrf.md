# Server-side request forgery (SSRF)

[Analysis index](README.md) · [Result interpretation](../interpreting-results.md) · [Coverage and known gaps](../detection-capabilities/server-side-request-forgery.md)

An SSRF claim exists when a request value reaches the **destination operand** of a verified outbound
HTTP client. Request data sent as a body, header or query parameter to a fixed destination is not
destination control.

## Verified clients

| Contract | Binding the scanner must verify | Destination operand |
|---|---|---|
| `fetch-url-v1` | global `fetch`, not imported, declared, reassigned or shadowed in scope | argument 0 |
| `axios-url-v1` | `axios` (or `axios.default`) imported or required from `axios` | argument 0 of `axios(url)` and `get/delete/head/options/post/put/patch`; a config object stays an observation |
| `node-http-url-v1` | verified Node `http` or `https` `get` and `request` bindings | first URL argument or recognized destination fields in a literal options object |
| `python-http-url-v1` | existing `requests`, `httpx` or `urllib.request.urlopen` binding | `url` argument or keyword (`requests.request` argument 1) |
| `php-shell-url-client-v1` | a shell command whose literal program token is `curl` or `wget` | a URL position: a word that is not an option and not the value of a value-taking option. The value of `-x`, `--proxy` and `--url` is a destination with `operand` `proxy` or `url`, whether it is the next word or attached with `=` |
| `python-network-client-v1` | a network client of the Python standard library whose name does not say HTTP: `ftplib.FTP`, `smtplib.SMTP`, `poplib.POP3`, `imaplib.IMAP4` (with their TLS forms and `LMTP`), `telnetlib.Telnet`, `socket.create_connection`, `asyncio.open_connection`, `xmlrpc.client.ServerProxy`, `urllib.robotparser.RobotFileParser`, imported from the standard library and not shadowed by a module of the project | the first argument, or the `host`, `address`, `uri` or `url` keyword |
| `package-http-client-v1` | none: a client of any package, known by its name. A call such as `get`, `post` or `request` on an object that a name with `http`, `requests`, `urllib` or `fetch` made or imported; the record has the limit `operation_from_name` | the `url`, `host` or `base_url` argument or keyword |

A `package-http-client-v1` record is not verified: the scanner did not read the package. Its request shows the line that
makes or imports the client and asks one more closed question, `resolve_named_operation` (`named-operation-v1`): does this
call send a network request to the operand (`sends_request`, `not_this_operation`, `unknown`)? `not_this_operation` with a
probability of 0.95 or more gives Not applicable, "the named call is not this operation", as for a dictionary or a cache of a
client package. `unknown`, a weaker answer or no answer turns a finding into Review. When the call sends the request, the
SSRF questions below decide, and the limit keeps the record from Protected. Two kinds of names are not read as clients at
all: a name of the Python standard library outside its own clients in `http.client` and `urllib.request`, and what a request
returned, such as `requests.get(url).json()`.

## Destination origin

Every outbound record classifies the destination operand. Origins include `request`,
`external_data`, `constant`, `environment`, `configuration`, `mixed` and `unestablished`.
For verified Node calls, `outbound.destination_provenance` identifies the operand, client binding,
source paths, and destination-specific gaps. An environment or bound configuration-library read
keeps its source span through modeled aliases and helper parameters. An omitted or proved
`undefined` argument preserves the actual default binding. An explicit override keeps its own
origin. Competing paths retain their evidence independently.

Assessing SSRF requires a supported request-to-destination path through a verified client, or through a client known by
its name as described above.
Observations retain configured or second-order destinations and can support other claims, such
as [configured-secret logging](sensitive-data-logging.md#configured-sources). An unresolved
response to an outbound call stays in raw evidence. The observation's destination review
uses the separate operand gap list.

Module-level `const` string literals and templates of such constants, including named imports up to
four hops, fold to a `constant` destination. A configuration read with a literal fallback
keeps both origins. A constant destination with request values only in the
headers or body is explained in the record and its blocking reasons
(`constant_destination_no_request_dependency`); its status is unchanged.

## Java fixed destinations

A supported [Java HTTP handler](../running-scans.md#java-scan-scope-and-coverage)
can contain a fixed outbound call even if it has no request parameters. The reader
follows the first and only string argument of
[RestOperations.headForHeaders](https://docs.spring.io/spring-framework/docs/6.2.x/javadoc-api/org/springframework/web/client/RestOperations.html#headForHeaders(java.lang.String,java.lang.Object...)).
The receiver must be a unique final instance field declared as
`org.springframework.web.client.RestOperations`. An explicit import or the full type
name must establish that identity. A method name alone cannot establish the client.

The observation cites the ordinary string literal, the exact destination expression
and the receiver. If one same-class helper forwards a literal, the caller's argument
and the receiving parameter connect the two locations. Another request value in the
handler does not change that origin. The observation stays `not_run` and has no questions.
It does not establish execution, a valid address or a network response.

A request value, substitution, escape, text block, extra argument or unresolved
receiver leaves a gap for this operation. A builder and a response header supply
no evidence of a destination.

The call must be a statement of its own. A call whose result is assigned or used in a
chain, a call inside a branch, a lambda or another expression, and a call after a
statement that the reader does not follow give no record and no gap. The same holds
for a helper that has no parameters, is overloaded, is neither private, final nor
static, has a parameter that is not a plain `String`, has type parameters or is
reached through a second helper.

## Assessment and outcomes

The model answers `destination_control` (`full_url`, `host`, `path_or_query`, `none`, `unknown`),
`destination_restriction` (`host_allowlist`, `scheme_and_host_check`, `prefix_only`, `none`,
`unknown`) and `protection_coverage`. Guards come from the shared guard engine and attach only to the
destination value they mention.

- **Confirmed vulnerability (CWE-918):** host or full-URL control, no restriction, a raw destination path and no
  claim blocker.
- **Poor practice:** host control restricted only by an unparsed string prefix, substring or pattern.
  When the source establishes that every raw-text URL test in the handler fixes only the scheme (for
  example `/^https?:\/\//.test(url)`; fact `url_scheme_only_test`), that test restricts no host and a
  `prefix_only` answer is treated as `none`.
- **Protected:** an allow-list or scheme-and-host check on the same value on every path, with complete
  coverage.
- **Inconclusive:** blockers, `path_or_query` only, unknown answers, or answers that contradict the facts
  (for example a restriction claimed where no guard exists).
- **Not applicable:** a call known by its name that the model answers, with a probability of 0.95 or more, is not a
  network request.

Network reachability, DNS answers, redirects at runtime, proxies and deployment policy are not inferred.
A handler reached through an unmodeled wrapper has the gap `unresolved_wrapper` and is never Protected.

A URL test is non-enforcing when the source shows it cannot stop or change the call: it runs after
the call, or its only effect is setting a flag or variable that no branch on the sink reads. Such a
test is not a supported transfer or restriction, and the path stays raw. A loop that starts after the
sink, or that precedes it without leaving the handler, assigning an outer binding or containing the
sink, no longer adds `control_flow_unresolved`; removing that blocker never records a guard.

## PHP

In every PHP framework and in plain PHP, the URL-capable functions (`file_get_contents`, `fopen`, `readfile`, `file`,
`copy`) and cURL identify the destination operand. Outside a Symfony project the record needs outside text at the
start of the URL or where its host is: a value in the path of a fixed host chooses no host, and `fopen` for writing
is no request. In a function that nobody calls, a file function asks SSRF only when its value comes from the request
or has a name that says address; in a joined text only the first value decides, since that value chooses the host. A client of a package is known by its name (`$client->get($url)`, `Http::post($url)`,
`wp_remote_get($url)`): such a record has the gap `operation_from_name` and is never Protected.

## Symfony

In Symfony projects, PHP URL-capable functions, cURL, and verified Symfony HttpClient calls identify the destination operand. A fixed local path prefix excludes the URL claim, and an HTTP-only prefix excludes the local path claim. A URL-format check establishes syntax evidence without a destination restriction.

[Symfony analysis coverage](../symfony-support.md)
