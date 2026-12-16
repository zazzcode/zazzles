# Restrict where outbound requests and redirects go

Strategy `restrict-destination` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code chooses where the server connects or where the browser is sent. An attacker makes the
server reach internal services and return what they say, or sends users to a site that imitates this one.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** Outbound: the address of a listener the test starts on the loopback interface; assert whether it
receives a request. Redirect: `https://zq.invalid/`, `//zq.invalid` and `/\zq.invalid`; assert the host of the
`Location` header.

**Protections that count**, on the same final value on every path: an identifier mapped to fixed destinations; a parsed
URL whose scheme, host and port equal fixed values, with redirects off or each redirect checked the same way; for a
redirect, a local path, checked after the last decode, that starts with one `/` not followed by `/` or `\`, and holds no
backslash or control character; or a destination built from fixed text that starts with `/` and a letter or digit,
followed by the value. A prefix or substring test on the text, a scheme-only test, or a check of a value that is later
decoded or reassigned does not count.

## Repair

- Prefer an identifier mapped to destinations held in code or configuration: `?report=sales`, not a URL.
- Outbound: parse the value; require a listed scheme, the exact listed host and the default port (an explicit `:443`
  for `https` is the same); refuse user information; build the request from the checked parts. Turn off following
  redirects, or check each redirect target the same way. Set a timeout. Return a fixed error, not the answer received.
- Reaching any public host (webhooks, link previews) is a product decision. Without one shown, use `needs_owner`.
- Redirect: accept only a local path that starts with one `/` followed by neither `/` nor `\`, with no control
  characters or backslashes, checked after the last decode. Otherwise send the user to a fixed default page.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- A prefix test on the text: `https://api.example.com.zq.invalid/` and `https://api.example.com@zq.invalid/` pass.
- A substring or scheme-only test: `https://zq.invalid/?https://api.example.com` passes both.
- A leading `/` alone: `//zq.invalid`, `/\zq.invalid` and `/` plus a tab plus `/zq.invalid` leave the site.
- Checking the first host and then following redirects: an allowed host that answers with a redirect sends the server
  to the loopback listener.
- Checking before a decode: `%2F%2Fzq.invalid` passes and becomes `//zq.invalid`.
- An allowed set narrower than the project's own destinations: a return path with a query or fragment, such as
  `/account?tab=2#x`, stops working. That is a regression.

## Find the intended limit

- Outbound: service URLs in configuration, client wrappers and sibling routes that call the same service.
- Redirect: every place that sets the return parameter (login links, forms, pages) and every redirect in sibling routes.
- The reach question: whether a plain path or query on an allowed host can still fetch another user's data through the
  server's own credentials.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which hosts may this route
  contact?" or "Which pages may this route send users to?"

## Prove it

- Attack inputs: every input in "Looks fixed, is not". Assert that the listener receives nothing and that each
  `Location` stays on the site or is the default page.
- Ordinary inputs: every destination the project itself uses, including query strings and fragments.
- Unaffected control: a sibling route with a fixed destination behaves as before.
- Check each caller on its own. Remove the new check once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: `fetch`, `axios`, `res.redirect`. Safe form: compare the parsed URL's
`protocol`, `hostname`, `port` and user information, and pass `redirect: 'error'` to `fetch`. The decision model judges
it (judged form `ssrf.js.host-allowlist`). A redirect to `'/account/' + value` is recognized
(`redirect.js.fixed-origin`). Trap: `fetch` follows redirects by default.

```js
const ALLOWED_HOSTS = new Set(['api.example.com']);
async function fetchReport(value) {
  const url = new URL(value);
  const ok = url.protocol === 'https:' && ALLOWED_HOSTS.has(url.hostname) && url.port === '';
  if (!ok || url.username || url.password) throw new Error('not allowed');
  return fetch(url, { redirect: 'error' });
}
```

**Python.** Usual API: `requests`, `urllib.request`, a framework `redirect`. Safe form for a return path below; for
`requests`, pass `allow_redirects=False` and a `timeout`. Trap: `urlsplit("/\\zq.invalid")` finds no host, but a browser
treats the same `Location` as `//zq.invalid`.

```python
def safe_next(value, default="/"):
    ok = isinstance(value, str) and value.startswith("/") and not value.startswith("//") and "\\" not in value
    return value if ok and all(0x20 < ord(c) != 0x7F for c in value) else default
```

**PHP.** Usual API: curl, `header('Location: ...')`. Safe form: check `parse_url` parts, then build the URL from the
fixed origin; curl follows no redirects unless `CURLOPT_FOLLOWLOCATION` is set. Trap: `parse_url('/\zq.invalid',
PHP_URL_HOST)` is `null`, but a browser leaves the site.

```php
<?php
function fetch_report(string $value): string|false {
    $p = parse_url($value);
    if ($p === false || ($p['scheme'] ?? '') !== 'https' || ($p['host'] ?? '') !== 'api.example.com'
        || ($p['port'] ?? 443) !== 443 || isset($p['user']) || isset($p['pass'])) throw new ValueError('not allowed');
    $ch = curl_init('https://api.example.com' . ($p['path'] ?? '/') . (isset($p['query']) ? '?' . $p['query'] : ''));
    curl_setopt_array($ch, [CURLOPT_RETURNTRANSFER => true, CURLOPT_FOLLOWLOCATION => false, CURLOPT_TIMEOUT => 10]);
    return curl_exec($ch);
}
```
