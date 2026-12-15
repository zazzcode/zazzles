# Store passwords with a slow hash

Strategy `store-passwords-with-a-slow-hash` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A password is stored as a fast digest. Whoever obtains the stored values, from a backup or through another flaw, can
test billions of guesses per second and recover most passwords, which users often reuse elsewhere.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** In a test, create an account with the password `zq-Password-1` and read the stored value. If a
plain digest of the password, with or without the salt stored beside it, equals the stored value, the effect is shown.

**Protections that count**, on every path that writes a password: a salted password hash with a work factor (Argon2id,
scrypt, bcrypt, or PBKDF2 with a high iteration count) at the recommended cost, with its own verify function. A salted
or repeated fast digest, a fast digest with a secret key, or reversible encryption do not.

## Repair

- Hash every new or changed password with the platform's password hashing function. Use at least the current
  recommended cost (Argon2id m=19456 KiB, t=2, p=1; scrypt N=2^17, r=8, p=1; bcrypt cost 10; PBKDF2-SHA256 600000).
- Verify with that function's verify call. Never compare a fresh hash with the stored one as text.
- Store the algorithm and its parameters with each hash, so old and new values can live side by side.
- Existing digests: at each successful login, verify the old digest and store a new hash. Wrapping or resetting the
  rest is a migration: follow the [refactor guide](../migration.md).
- Change every writer: registration, password change, reset, administrator tools and seed scripts.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Adding a salt to the fast digest: the digest of salt plus `zq-Password-1` still equals the stored value.
- Repeating a fast digest a few times: the same few rounds over `zq-Password-1` reproduce the stored value quickly.
- Registration changed, password change not: changing to `zq-Password-1` still stores a fast digest.
- New hashes written while login still compares digests: the seeded user can no longer log in. That is a regression.
- Comparing a fresh salted hash with the stored one as text: every login fails, because each salt differs.

## Find the intended limit

- Every place that writes or compares a password, the stored format of existing values, the password policy, and how
  long a login may take on the deployed hardware.
- The reach question: whether the password change or reset route lets a plain value set another user's password.
- Upgrading old digests only at login is a policy choice. If the project shows none, do that and set `needs_owner`.
  Ask: "Should accounts with old digests be wrapped now, reset, or upgraded only at their next login?"

## Prove it

- Attack inputs: after registration, change and reset with `zq-Password-1`, the stored value is not a digest of it, and
  two accounts with that password store different values.
- Ordinary inputs: register, log in, change and reset work; an old-digest account logs in, then holds a new hash.
- Control: a wrong password still fails. Check each caller alone; restore the old digest once and see the test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A rescan may still report a correct repair that the protection catalog does not list; behavior tests decide.

**JavaScript and TypeScript.** Usual API: `crypto`, or a password hashing package the project already has. Safe form
below, not `scryptSync`, which blocks every other request. Traps: `crypto.createHash` is a fast digest, salted or not;
and `if (verifyPassword(…))` without `await` is always true, so every password signs in.

```js
const crypto = require('crypto');
const scrypt = require('util').promisify(crypto.scrypt);
async function hashPassword(password) {
  const [N, r, p, salt] = [2 ** 17, 8, 1, crypto.randomBytes(16)];
  const hash = await scrypt(password, salt, 64, { N, r, p, maxmem: 2 ** 28 });
  return ['scrypt', N, r, p, salt.toString('hex'), hash.toString('hex')].join('$');
}
async function verifyPassword(password, stored) {
  const [alg, N, r, p, salt, hash] = String(stored).split('$');
  if (typeof password !== 'string' || alg !== 'scrypt' || !/^[0-9a-f]{128}$/.test(hash)) return false;
  const actual = await scrypt(password, Buffer.from(salt, 'hex'), 64, { N: +N, r: +r, p: +p, maxmem: 2 ** 28 });
  return crypto.timingSafeEqual(actual, Buffer.from(hash, 'hex'));
}
```

**Python.** Usual API: `hashlib`, or a password hashing package the project already has. Safe form below. Trap: with
`n=2**17` the call fails unless `maxmem` is raised above its default.

```python
import hashlib, hmac, secrets
P = {"n": 2**17, "r": 8, "p": 1, "maxmem": 2**28, "dklen": 64}
def hash_password(password):
    salt = secrets.token_bytes(16)
    digest = hashlib.scrypt(password.encode(), salt=salt, **P).hex()
    return f"scrypt${P['n']}${P['r']}${P['p']}${salt.hex()}${digest}"
def verify_password(password, stored):
    parts = stored.split("$") if isinstance(stored, str) and isinstance(password, str) else []
    if len(parts) != 6 or parts[0] != "scrypt": return False
    opts = dict(P, n=int(parts[1]), r=int(parts[2]), p=int(parts[3]))
    actual = hashlib.scrypt(password.encode(), salt=bytes.fromhex(parts[4]), **opts)
    return hmac.compare_digest(actual, bytes.fromhex(parts[5]))
```

**PHP.** Usual API: `password_hash`, `password_verify`, `password_needs_rehash`. Safe form below; it upgrades an old
digest at login, and a rescan may report that branch until it goes. Trap: default bcrypt uses only the first 72 bytes;
limit the length where a password is set, never at login.

```php
<?php
function verify_and_upgrade(string $password, string $stored, callable $save): bool {
    $ok = str_starts_with($stored, '$') ? password_verify($password, $stored) : hash_equals($stored, md5($password));
    if ($ok && password_needs_rehash($stored, PASSWORD_DEFAULT)) $save(password_hash($password, PASSWORD_DEFAULT));
    return $ok;
}
```
