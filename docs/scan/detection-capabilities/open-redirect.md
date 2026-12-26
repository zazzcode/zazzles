# Open redirect coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/open-redirect.md) · [CWE-601](https://cwe.mitre.org/data/definitions/601.html)

The claim concerns the effective redirect or navigation destination and which parts the request can select.
In a judged scan, select this family with `--only-family redirect`.

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Verified navigation destination | Express `res.redirect`, Next navigation, browser location, Python redirect helpers or PHP `Location` uses a request value | A complete raw destination that can select an external location can be a Confirmed vulnerability |
| Verified origin or relative path restriction | A check enforces a parsed allowed origin for the final unchanged destination | May be Protected when every relevant path has the restriction |
| Weak raw URL checks | A raw prefix or substring is used as the restriction | Assess the form of the check and which destination forms remain possible |
| [Java servlet response](../analysis/open-redirect.md#java-servlet-destinations) | A named query or header string supplies the only argument to `response.sendRedirect` | A complete path to a declared servlet response can support a finding when the sender controls the whole destination |
| Symfony redirects | `redirect()` and `RedirectResponse` consume a URL operand | Trace the destination and same-value controls on the path |
| Redirect known by its name | `redirect(url)` of any Python package; `redirect($url)`, `redirect()->away($url)`, `new RedirectResponse($url)`, `$this->redirector->to($url)` and a `Location` or `Refresh: 0; url=` header in PHP | The role comes from the name, and the model is asked whether the call redirects. Can be a Confirmed vulnerability or Not applicable, never Protected (`operation_from_name`). In PHP a `Location` header counts only on a call whose name or object says header or headers, or whose name says response or redirect; an array of headers can be held in a variable. A destination that a fixed name chooses, such as `redirect(route('posts.show', $post))`, is no record; that needs a call whose name says route, URL or action |

## Recorded in Review

| ID | Form | Example | Why it is in Review | Evidence needed |
| --- | --- | --- | --- | --- |
| `REDIR-R01` | Unknown redirect status | A `Location` header is set after dynamic status selection | Review where redirect behavior needs status evidence | Resolve the status and its path to the header write |
| `REDIR-R02` | Unresolved navigation chain | An unmodeled helper rewrites the destination after a check | Review when the final value or its restriction is unresolved | Follow the value through rewriting to navigation |
| `REDIR-R03` | Unresolved Symfony destination | A service returns an opaque redirect destination | Review when a transfer or control remains unresolved | Establish the effective URL and its source |
| `REDIR-R04` | Earlier Java call | A check receives the same HTTP field before the redirect | The call may change whether the redirect is reached | Establish the effect of the check on this invocation |

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `REDIR-N01` | Unsupported dynamic navigation mechanism | A destination is passed through an unmodeled renderer or navigation wrapper | Resolve the effective browser or server navigation operation |
| `REDIR-N02` | Unverified Java response | A project method has a similar name, or a different overload takes the destination | Verify the receiver declaration and the single-string servlet operation |

## Outside this claim

The claim requires request control of the destination. Constants, fixed origins and query-only or fragment-only changes fall outside it.
