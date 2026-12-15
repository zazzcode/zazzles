# Answer the same whether an account exists

Strategy `hide-account-existence` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A response tells a caller without a login whether an account exists. An attacker learns which names or addresses have
accounts, which helps them guess passwords, target users with fake messages, or learn who uses the service.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** Two requests to the same route without a login: one with an account seeded by the test, one with
`zq-none@example.invalid`, both with the same wrong password or no password. Compare status, body, redirect target,
headers, cookies, messages stored for the next page, and the template used.

**Protections that count**: both branches give the same status, body, redirect target, headers and stored messages,
on every path including the error path, and both do comparable work, such as checking a password hash, so the time
does not differ greatly. Equal text with a different status, redirect, header or stored message, a much faster
not-found branch, or a rate limit or challenge alone do not count.

## Repair

- Make the found and not-found branches return one response, built in one place after the lookup.
- Login: one message for an unknown account and for a wrong password, such as "Invalid email or password."
- Recovery: one message for every address, such as "If an account exists for that address, we sent a message."
  Send the message only when the account exists.
- Do comparable work on both branches: when no account was found, check the password against a dummy hash made with
  the same algorithm and cost as the stored hashes, so the two answers do not differ greatly in time.
- Rate limits help, but they are a separate change.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Same text, different status: the seeded account gets `401`, the unknown one `404`.
- Same text, different redirect target or query: `/login?e=1` against `/login?e=2`.
- A message stored for the next page, or a field error, that only one branch sets.
- One route fixed while a sibling still tells: registration says "already registered" for the seeded address.
- Same response, but only the found branch checks a slow password hash: the unknown name answers much faster.
- An ordinary user who mistyped the address no longer sees a hint. That is the intended change: record it.

## Find the intended limit

- Every route that looks up an account by name or address: login, recovery, registration, invitations, profile lookups.
  Use the wording and status the project already uses on the route that is already neutral.
- Registration: telling a user that an address is taken is often a product choice. When the project shows no rule, the
  disposition is `needs_owner`. Ask: "May registration say an address is taken, or must it answer the same for every
  address and send a message to the owner instead?"
- The reach question: whether the response also returns data of the found account, such as a name. If so, see
  [keep-secrets-out-of-output](keep-secrets-out-of-output.md).

## Prove it

- Attack inputs: the request pair on every route that looks up accounts. Assert equal status, body, redirect target,
  headers and stored messages, and no large difference in time over several requests.
- Ordinary inputs: the seeded user with the right password still logs in; a recovery request for the seeded account
  still sends its message, and one for an unknown address sends none.
- Unaffected control: a logged-in route that shows the user's own account behaves as before.
- Check each caller on its own. Restore the old branch once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: a lookup, then the project's own password check, such as
`crypto.scrypt` compared with `crypto.timingSafeEqual`. Safe form: check the password against a dummy hash made with
the same function and cost when no account was found, and return the same result. Code Scan records this family only
in PHP today, so a rescan neither finds nor confirms this repair. Trap: returning before the check when the lookup
finds nothing makes the unknown name answer much faster: about 22 ms against none with `crypto.scryptSync` at N=2^14
(Node 24.21).

```js
async function checkLogin(user, password, verify, dummyHash) {
  const ok = await verify(password, user ? user.passwordHash : dummyHash);
  return user != null && ok === true;
}
module.exports = { checkLogin };
```

**Python.** Usual API: a lookup, then the project's own password check, such as `hashlib.scrypt` compared with
`hmac.compare_digest`. Safe form: the same as above, with a dummy hash made like the stored ones. Code Scan records
this family only in PHP today, so a rescan neither finds nor confirms this repair. Trap: `if user is None: return False`
before the check answers an unknown name much faster: about 24 ms against none with `hashlib.scrypt` at n=2**14
(Python 3.14).

```python
def check_login(user, password, verify, dummy_hash):
    ok = verify(password, user.password_hash if user is not None else dummy_hash)
    return user is not None and ok is True
```

**PHP.** Usual API: a lookup, then `password_verify`. Safe form: verify against a dummy hash when no account was found,
and return the same result; `PASSWORD_DEFAULT` below must match how stored hashes are made. The decision model compares
the two responses. Trap: returning before `password_verify` when the lookup fails makes the unknown name answer much
faster.

```php
<?php
function check_login(?array $user, string $password): bool {
    static $dummy = null;
    $dummy ??= password_hash('unused-dummy-password', PASSWORD_DEFAULT);
    $ok = password_verify($password, $user['password_hash'] ?? $dummy);
    return $user !== null && $ok;
}
```
