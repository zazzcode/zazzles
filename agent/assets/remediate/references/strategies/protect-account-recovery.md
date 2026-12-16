# Protect account recovery

Strategy `protect-account-recovery` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A recovery secret can reach a recipient that is not tied to the account, or the secret can be guessed. An attacker
receives or guesses the link or code that resets another user's password, and takes over the account.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** Capture mail with the test transport. Request a reset for the seeded account and add
`zq@example.invalid` as a recipient: as a second value of the address field, as an extra field, and as the `Host`
header. Assert who received the secret and where its link points. Request two resets and compare the secrets.

**Protections that count**, on every path: the recipient read from the stored account the lookup found, and only that
one; a secret from a cryptographically secure generator, at least 16 random bytes; a link built from the configured site
address; a password step that finds the account from the secret alone. A format check of a supplied address, a check
that it belongs to some account, a check of the first list element, or a secret derived from time, a counter or account
data do not count.

## Repair

- Find the account by one submitted identifier, then send to the address stored on that account. Ignore any recipient
  in the request, and refuse a list where one value is expected.
- Make the secret with the platform's secure generator, at least 16 random bytes. Store only a hash of it, with an
  expiry and single use, and remove it when the password changes.
- The step that sets the new password finds the account from the secret alone, never from a request field.
- Build links from the configured site address, never from the request's host.
- Answer the same whether the account exists: see [hide-account-existence](hide-account-existence.md).
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Checking the address format: `zq@example.invalid` is well formed and still receives the secret.
- Checking that the address belongs to an account: the attacker's own registered address, sent with the victim's
  name, still receives the victim's secret.
- Checking the first element only: a second `zq@example.invalid` in the same field still receives the message.
- A secret derived from the address and the time: computing it for the seeded account gives a working secret.
- A secure secret in a link built from the request's host: `Host: zq.invalid` sends the link there.
- Setting the password by a request field: the secret of account A with the identifier of account B resets B.
- An identifier compared differently than at login: `User@Example.com` no longer finds the account, a regression.

## Find the intended limit

- How the project identifies an account at login, and which stored field holds the contact address.
- The configured site address, mail templates, and the expiry and length of any secret the project already issues.
- A short code that users type instead of a link needs attempt limits and a short expiry. That is the owner's choice:
  `needs_owner`.
- The reach question: whether a plain identifier at any recovery step can still act on another user's account.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which stored address receives
  recovery messages, and how long may a secret stay valid?"

## Prove it

- Attack inputs: every input in "Looks fixed, is not". Assert exactly one message, to the stored address, with a link
  to the configured site, and that the cross-account reset fails. A used secret fails a second time, and an expired
  one fails.
- Ordinary inputs: a full reset of the seeded account works, with the identifier forms ordinary users type.
- Unaffected control: login and password change for a logged-in user behave as before.
- Check each caller on its own. Restore the old recipient once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: `crypto`. Safe form below. Trap: `Math.random()` is not cryptographically
secure.

```js
const crypto = require('crypto');
function newResetSecret() {
  const secret = crypto.randomBytes(32).toString('hex');
  return { secret, secretHash: crypto.createHash('sha256').update(secret).digest('hex') };
}
module.exports = { newResetSecret };
```

**Python.** Usual API: `secrets`. Safe form below. Trap: the `random` module is not for security; its documentation
points to `secrets`.

```python
import hashlib
import secrets
def new_reset_secret():
    secret = secrets.token_urlsafe(32)
    return secret, hashlib.sha256(secret.encode()).hexdigest()
```

**PHP.** Usual API: `random_bytes`, a mailer. Safe form below. Trap: `uniqid()` must not be used for values that must be
unguessable.

```php
<?php
function new_reset_secret(): array {
    $secret = bin2hex(random_bytes(32));
    return [$secret, hash('sha256', $secret)];
}
```
