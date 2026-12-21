# Server-side request forgery coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/ssrf.md) · [CWE-918](https://cwe.mitre.org/data/definitions/918.html)

The claim concerns the destination operand of a verified server-side HTTP client. Other outbound traffic is presented as an observation.
In a judged scan, select this family with `--only-family ssrf`.

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Request-controlled host or URL | A request value reaches the URL parameter of a verified `fetch`, axios, Node `http` or Python HTTP client | A complete raw destination path can be a Confirmed vulnerability |
| Parsed destination restrictions | A scheme and host check restricts the final URL on every path | May be Protected for the observed destination |
| Raw string restrictions | A prefix check runs on an unparsed destination | Can produce a practice finding. A scheme-only check leaves host control open |
| PHP URL operations and Symfony HttpClient | A URL-capable PHP function (`file_get_contents`, `fopen`, `readfile`, `file`, `copy`) or cURL receives a request destination, in any framework; in a Symfony project also a verified HttpClient call | Record the verified destination slot independently of file paths and request data. Outside Symfony the record needs outside text where the host is chosen, and `fopen` for writing is no request. In a function that nobody calls, a file function asks SSRF only for a request value or a name that says address (`$url`, `$host`), and in a joined text only the first value counts (`$cache_path . md5($uri)` is a file) |
| `curl` or `wget` through a shell | A request value is a URL argument of a literal `curl` or `wget` command (`api.php-shell-url-client-v1`) | A second record at the command sink, in plain PHP and in Symfony projects. Quoting the argument does not remove the request. The value of an option that takes one (`-o`, `-H`, `--user-agent`, `--output-document=…` and the rest of a closed list) is not a destination, except the value of `-x`, `--proxy` and `--url`. The program must be a literal `curl` or `wget`. A command passed through another call, `-K` config files, `xargs` and a URL read from a file are not covered |
| Address-guarded endpoint | An authorization record with an address check in the same report | The authorization finding links to the SSRF finding in `related_findings`. After SSRF judgment, its finding also links back. The SSRF judge request is unchanged |
| Network clients of the Python standard library | `smtplib.SMTP(host)`, `ftplib.FTP(host)`, `socket.create_connection((host, port))`, `xmlrpc.client.ServerProxy(url)` and the other clients whose names do not say HTTP (`api.python-network-client-v1`) | The host or URL is the first argument or its keyword. A module of the project with the same name is not taken for the standard library |
| Client object of any package | `httpx.AsyncClient().get(url)`, `session.post(url)` in Python; `$client->get($url)`, `Http::post($url)`, `wp_remote_get($url)` in PHP | The role comes from the names, and the model is asked whether the call sends a request. Can be a Confirmed vulnerability or Not applicable, never Protected (`operation_from_name`). A PHP function or class of PHP itself is never read by its name |

## Recorded in Review

| ID | Form | Example | Why it is in Review | Evidence needed |
| --- | --- | --- | --- | --- |
| `SSRF-R01` | Path or query control only | A modeled request value only affects the path or query portion of a destination claim | Review when host or URL control is unestablished | Resolve the URL construction and authority semantics |
| `SSRF-R02` | Unresolved wrapper or transformation | A helper returns the outbound destination, but its relevant effects are unknown | Review when the destination path or enforcing guard is incomplete | Resolve the client binding and effective destination |
| `SSRF-R03` | Unresolved PHP destination | A verified URL-capable call receives a transformed destination | Review when destination shape or guard semantics are unresolved | Establish URL construction and same-value controls |
| `SSRF-R04` | Configured Node destination | An environment or configuration value reaches a verified HTTP client through an alias or helper default | The outbound observation records the destination source and any unresolved alternate paths | Review the recorded source and its transfers. An SSRF assessment requires a modeled request path to the destination |

Equivalent outbound observations at one call site share a presented row. Distinct destination
evidence has its own row. Raw JSON retains every invocation and its operand and response evidence.
See [outbound report interpretation](../interpreting-results.md#outbound-observations-and-ssrf).

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `SSRF-N01` | Stored-only or response-only destination | An outbound destination depends solely on a stored or fetched value | The outbound observation keeps its origin. An SSRF claim needs a modeled request-to-destination path |
| `SSRF-N02` | Runtime network behavior | DNS, proxies or runtime redirects alter the actual destination | Establish runtime reachability and deployment policy independently |
| `SSRF-N03` | Unsupported client configuration | A request value appears inside an unmodeled axios config object | Model the effective destination in object-form calls |
| `SSRF-N04` | PHP destination in the path of a fixed host, or chosen by a fixed name | `file_get_contents('https://api.example.com/u/' . $_GET['id'])`, `Http::get(route('users.show', $id))` outside Symfony | No SSRF record: the request does not choose the host. The file functions still give a path traversal record when the text can be a path |
