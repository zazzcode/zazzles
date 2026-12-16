# Secure the deployed setting

Strategy `secure-the-setting` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A deployed setting weakens the application. An attacker uses what the setting allows: lists files, reads session
cookies from script or over plain connections, forges requests from another site, opens a debug console, includes
remote code, or rewrites a file that a scheduled job runs.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input**, against the configuration the deployment actually loads (the item's scope evidence names it):
request a directory without an index file and look for a listing; read the attributes of each `Set-Cookie`; submit a
state-changing form from another origin without its token; trigger an error and look for a debug page.

**Protections that count**: the setting fixed in the file and scope the deployment loads, for every deployed
environment, with nothing later turning it back. For request forgery only, a token checked on every state-changing route
also counts. A change to a file the deployment does not load, to the development settings only, or one that a later
file, line or environment value overrides does not count.

## Repair

- Find the file, line and scope the deployed application reads, and change the setting there, as narrowly as it applies.
- Directory listing off. Debug pages and consoles off in every deployed environment, on only by explicit local setting.
- Session and login cookies: `HttpOnly`, `Secure` where the site is served over encrypted connections, and `SameSite`
  `Lax` or `Strict` as the project's cross-site flows allow.
- State-changing requests: a token checked on every such route, or the project's existing equivalent.
- Remote includes off. A file that a scheduled job runs is owned and writable only by the job's own user.
- One setting per change, so each can be reverted alone.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- The development file changed: the deployed configuration still lists the directory.
- A later file, line or environment value sets it back: the deployed response still shows the debug page.
- `HttpOnly` on the session cookie only: script still reads the remember-me cookie.
- Request tokens issued but not checked on one route: a cross-site form to that route still works.
- Debug off, but an error page still prints the stack: see [keep-secrets-out-of-output](keep-secrets-out-of-output.md).
- `Secure` set while some deployed site is served over plain connections: the browser drops the cookie and login
  breaks there. That is a regression.

## Find the intended limit

- Deployment files: container and server configuration, environment files, and the commands that install them.
- Environments: which ones load this file, and which are served over encrypted connections.
- Cross-site flows the project uses, such as single sign-on or payment callbacks, which can need a looser cookie rule.
- The reach question applies to the routes the setting protects: whether a plain request can still reach another
  user's data there.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which environments deploy this
  setting, and does any flow depend on the current value?"

## Prove it

- Attack inputs: the harmless input against the deployed configuration started in a test, such as its container or
  server configuration. Assert no listing, the cookie attributes, the refused cross-site form and no debug page.
- Ordinary inputs: login, forms, file downloads and every cross-site flow the project uses still work.
- Unaffected control: a sibling directory, cookie or route that the change does not cover behaves as before.
- Check each deployed environment and each caller, the routes the setting protects, on its own. Restore the old value
  once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: `express-session`. Safe form below. Trap: `express-session` sets `HttpOnly` by
default but not `Secure` or `SameSite`; with `secure: true` behind a proxy, Express also needs `trust proxy` set.

```js
const session = require('express-session');
const sessionMiddleware = session({
  secret: process.env.SESSION_SECRET,
  resave: false,
  saveUninitialized: false,
  cookie: { httpOnly: true, secure: true, sameSite: 'lax' },
});
module.exports = { sessionMiddleware };
```

**Python.** Usual API: Flask configuration. Safe form below. Trap: debug mode starts the interactive debugger, which
lets a browser run arbitrary code; never deploy with `--debug` or `debug=True`.

```python
from flask import Flask
app = Flask(__name__)
app.config.update(SESSION_COOKIE_SECURE=True, SESSION_COOKIE_HTTPONLY=True, SESSION_COOKIE_SAMESITE="Lax")
```

**PHP.** Usual API: `session_set_cookie_params`, `php.ini`. Safe form below. Trap: the parameters apply only when set
before `session_start()`, on every request.

```php
<?php
session_set_cookie_params(['httponly' => true, 'secure' => true, 'samesite' => 'Lax']);
session_start();
```
